package run

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strings"
	"unicode/utf8"
)

// assertResponse evaluates paths in a stable order. Errors identify the failed
// check without embedding values from the response or the suite.
func assertResponse(checks map[string]any, body []byte) error {
	if !utf8.Valid(body) || !json.Valid(body) {
		return errors.New("expected a JSON response")
	}
	var root any
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&root); err != nil {
		return errors.New("expected a JSON response")
	}

	for _, expr := range slices.Sorted(maps.Keys(checks)) {
		actual := root
		if expr != "body" {
			path, ok := strings.CutPrefix(expr, "body.")
			if !ok || path == "" || strings.HasPrefix(path, ".") || strings.HasSuffix(path, ".") || strings.Contains(path, "..") {
				return fmt.Errorf("invalid JSON path %q", expr)
			}
			value, err := extractJSONPath(root, path)
			if err != nil {
				return fmt.Errorf("%q not found", expr)
			}
			actual = value
		}
		// Normalize YAML integers, floats and nested containers to JSON types.
		encoded, err := json.Marshal(checks[expr])
		if err != nil {
			return fmt.Errorf("invalid expected JSON value at %q", expr)
		}
		var expected any
		dec := json.NewDecoder(bytes.NewReader(encoded))
		dec.UseNumber()
		if err := dec.Decode(&expected); err != nil {
			return fmt.Errorf("invalid expected JSON value at %q", expr)
		}
		if !equalJSON(actual, expected) {
			return fmt.Errorf("value mismatch at %q", expr)
		}
	}
	return nil
}

// Compare JSON numbers exactly, including integers outside float64 precision.
func equalJSON(actual, expected any) bool {
	switch a := actual.(type) {
	case json.Number:
		b, ok := expected.(json.Number)
		if !ok || a == b {
			return ok
		}
		x, xOK := new(big.Rat).SetString(a.String())
		y, yOK := new(big.Rat).SetString(b.String())
		return xOK && yOK && x.Cmp(y) == 0
	case []any:
		b, ok := expected.([]any)
		return ok && slices.EqualFunc(a, b, equalJSON)
	case map[string]any:
		b, ok := expected.(map[string]any)
		return ok && maps.EqualFunc(a, b, equalJSON)
	default:
		return actual == expected
	}
}
