package run

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nguyentin05/spectest/internal/domain"
)

func TestAssertResponse(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		expr string
		want any
		pass bool
	}{
		{"nested", `{"data":{"items":[{"id":"x"}]}}`, "body.data.items.0.id", "x", true},
		{"empty list", `{"items":[]}`, "body.items", []any{}, true},
		{"ordered array", `[1,2]`, "body", []any{2, 1}, false},
		{"object", `{"b":[true,1],"a":null}`, "body", map[string]any{"a": nil, "b": []any{true, 1}}, true},
		{"extra field", `{"x":1}`, "body", map[string]any{}, false},
		{"explicit null", `{"item":null}`, "body.item", nil, true},
		{"missing", `{}`, "body.item", nil, false},
		{"no body", "", "body", nil, false},
		{"not JSON", "abc", "body", "abc", false},
		{"trailing JSON", "true false", "body", true, false},
		{"wrong type", `{"n":"200"}`, "body.n", 200, false},
		{"number", "2.0e2", "body", 200, true},
		{"different integers", "9007199254740993", "body", int64(9007199254740992), false},
		{"wrong index", `{"items":[]}`, "body.items.0", nil, false},
		{"invalid index", `[true]`, "body.x", true, false},
		{"invalid prefix", `{}`, "header.id", nil, false},
		{"empty segment", `{"":{"a":true}}`, "body..a", true, false},
		{"trailing separator", `{"":true}`, "body.", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := assertResponse(map[string]any{tc.expr: tc.want}, []byte(tc.body))
			if (err == nil) != tc.pass {
				t.Fatalf("want pass=%t, got error %v", tc.pass, err)
			}
		})
	}
}

func TestStepAssertionsBeforeSave(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/truncated" {
			_, _ = w.Write([]byte("true" + strings.Repeat(" ", maxResponseBodyBytes)))
			return
		}
		_, _ = w.Write([]byte(`{"a":"private","z":false,"id":"example"}`))
	}))
	defer server.Close()
	scope := NewScope()
	execute := func(step domain.Step) ExecutionRecord {
		return executeSingleStep(t.Context(), server.Client(), step, nil, server.URL, scope, "sample", "Sample", false, "", "", false, nil)
	}
	step := domain.Step{Call: "GET /item", Expect: 200, Assert: map[string]any{"body.z": true, "body.a": "expected"}, Save: map[string]string{"id": "body.id"}}
	rec := execute(step)
	if rec.Passed || rec.FailReason != `response assertion failed: value mismatch at "body.a"` {
		t.Fatalf("unexpected assertion failure: %q", rec.FailReason)
	}
	if _, saved := scope.Get("id"); saved || rec.Extracted != nil {
		t.Fatal("failed step saved response data")
	}
	step.Assert = map[string]any{"body.z": false}
	if rec = execute(step); !rec.Passed || rec.Extracted["id"] != "example" {
		t.Fatalf("valid assertion should allow extraction: %v", rec)
	}
	rec = execute(domain.Step{Call: "GET /truncated", Expect: 200, Assert: map[string]any{"body": true}})
	if rec.Passed || !strings.Contains(rec.FailReason, "limit") {
		t.Fatal("truncated JSON must fail even if the prefix parses")
	}
}
