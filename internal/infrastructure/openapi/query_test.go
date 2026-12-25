package openapi

import (
	"strings"
	"testing"
)

func TestNormalize_QueryOperation(t *testing.T) {
	const raw = `openapi: 3.2.1
info: {title: Search, version: "1"}
paths:
  /items:
    get:
      responses:
        "200": {description: List items}
    query:
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [term]
              properties:
                term: {type: string}
      responses:
        "200": {description: Matching items}
`
	apis := normalizeOK(t, "api", raw)
	if len(apis) != 2 {
		t.Fatalf("got %d operations, want both GET and QUERY", len(apis))
	}
	findAPI(t, apis, "GET {api}/items")
	query := findAPI(t, apis, "QUERY {api}/items")
	if query.Request == nil || !query.Request.Required || !query.Request.JSON {
		t.Fatalf("expected a required JSON request, got %+v", query.Request)
	}
	if got := query.Sig.Request["term"]; got != "string!" {
		t.Errorf("term signature = %q, want string!", got)
	}
	changed := normalizeOK(t, "api", strings.Replace(raw, "type: string", "type: integer", 1))
	if query.Hash == findAPI(t, changed, query.Key).Hash {
		t.Error("changing the QUERY request schema should change the operation hash")
	}
}
