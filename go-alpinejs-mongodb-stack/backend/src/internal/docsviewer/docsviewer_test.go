package docsviewer

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMethodClass(t *testing.T) {
	tests := map[string]string{
		"GET":    "get",
		"post":   "post",
		"Put":    "put",
		"DELETE": "delete",
		"patch":  "patch",
		"other":  "",
	}
	for input, want := range tests {
		got := methodClass(input)
		if got != want {
			t.Errorf("methodClass(%q) = %q; want %q", input, got, want)
		}
	}
}

func TestDocsViewer_Handler(t *testing.T) {
	// Call handler
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	DocsViewer(w, req)
	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200; got %d", resp.StatusCode)
	}
	if ctype := resp.Header.Get("Content-Type"); !strings.Contains(ctype, "text/html") {
		t.Errorf("expected Content-Type to contain text/html; got %q", ctype)
	}
	if cache := resp.Header.Get("Cache-Control"); cache == "" {
		t.Errorf("expected Cache-Control header; got empty")
	}

	body := w.Body.String()
	if !strings.Contains(body, "<html") || !strings.Contains(body, "API Documentation") {
		t.Errorf("response body missing expected content")
	}
}

func TestRenderSchema_RefNotFound(t *testing.T) {
	var sb strings.Builder
	renderSchema(&sb, map[string]interface{}{"$ref": "#/definitions/NonExistent"}, map[string]Definition{}, 0)
	out := sb.String()
	if !strings.Contains(out, "definition not found") {
		t.Errorf("expected 'definition not found' message; got %q", out)
	}
}

func TestRenderSchema_SimpleTypes(t *testing.T) {
	var sb strings.Builder

	schema := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"foo": map[string]interface{}{
				"type": "string",
			},
		},
	}
	defs := map[string]Definition{}

	renderSchema(&sb, schema, defs, 0)
	out := sb.String()
	if !strings.Contains(out, "foo") || !strings.Contains(out, "string") {
		t.Errorf("expected rendered schema to contain property foo of type string; got %q", out)
	}
}
