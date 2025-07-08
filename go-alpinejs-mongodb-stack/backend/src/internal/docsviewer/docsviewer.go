package docsviewer

import (
	"backend/src/docs"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"strings"
	"sync"
)

type Property struct {
	Type    string                 `json:"type"`
	Example interface{}            `json:"example"`
	Items   map[string]interface{} `json:"items,omitempty"`
}

type Definition struct {
	Type       string              `json:"type"`
	Properties map[string]Property `json:"properties"`
}

var (
	cachedHTML string
	cacheOnce  sync.Once
)

func buildHTML() string {
	raw := docs.SwaggerInfo.ReadDoc()
	var parsed struct {
		Paths       map[string]map[string]struct {
			Summary     string                 `json:"summary"`
			Description string                 `json:"description"`
			Tags        []string               `json:"tags"`
			Produces    []string               `json:"produces"`
			Responses   map[string]struct {
				Description string                 `json:"description"`
				Schema      map[string]interface{} `json:"schema"`
			} `json:"responses"`
		} `json:"paths"`
		Definitions map[string]Definition `json:"definitions"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return fmt.Sprintf("<h1>Error parsing swagger spec: %v</h1>", err)
	}
	var sb strings.Builder
	sb.WriteString(`<!DOCTYPE html><html lang="en"><head><meta charset="UTF-8"><title>API Routes</title>
<style>
  body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;background:#000;color:#ddd;margin:2rem;-webkit-font-smoothing:antialiased}
  h1{color:#0af;margin-bottom:.5rem;text-align:center}
  .summary-center{font-size:1.3em;margin-bottom:1rem;color:#0af;font-weight:700;text-align:center}
  ul{list-style:none;padding:0;max-width:900px;margin:auto}
  li{background:#111;margin:1rem 0;padding:1rem;border-radius:6px;box-shadow:0 1px 8px rgba(0,170,255,.3);transition:background .3s}
  li:hover{background:#222}
  code,pre{background:#222;padding:.2rem .4rem;border-radius:3px;font-size:.9em;color:#fff}
  .method{display:inline-block;min-width:60px;font-weight:700;padding:.2rem .5rem;border-radius:3px;text-transform:uppercase;font-size:.9em;margin-right:1rem;user-select:none}
  .get{background:#28a745}.post{background:#007bff}.put{background:#ffc107;color:#212529}.delete{background:#dc3545}.patch{background:#17a2b8}
  .summary{font-weight:700;font-size:1.1em;margin-top:.5rem}.desc{margin:.5rem 0;white-space:pre-wrap;color:#aaa}.tags{font-style:italic;color:#666;font-size:.9em}
  .responses{margin-top:.5rem}.response-code{font-weight:700}.schema{margin-left:1rem;font-family:monospace;white-space:pre-wrap;background:#111;padding:.5rem;border-radius:4px;overflow-x:auto}
</style>
</head><body>
<h1>API Endpoints</h1>`)
	total := 0
	for _, m := range parsed.Paths {
		total += len(m)
	}
	sb.WriteString(fmt.Sprintf(`<div class="summary-center">%d endpoints</div><ul>`, total))
	for path, methods := range parsed.Paths {
		for method, info := range methods {
			sb.WriteString(fmt.Sprintf(`<li><span class="method %s">%s</span><code>%s</code>`,
				methodClass(method), strings.ToUpper(method), html.EscapeString(path)))
			if info.Summary != "" {
				sb.WriteString(fmt.Sprintf(`<div class="summary">%s</div>`, html.EscapeString(info.Summary)))
			}
			if info.Description != "" {
				sb.WriteString(fmt.Sprintf(`<div class="desc">%s</div>`, html.EscapeString(info.Description)))
			}
			if len(info.Tags) > 0 {
				sb.WriteString(fmt.Sprintf(`<div class="tags">Tags: %s</div>`, html.EscapeString(strings.Join(info.Tags, ", "))))
			}
			if len(info.Produces) > 0 {
				sb.WriteString(fmt.Sprintf(`<div>Produces: <code>%s</code></div>`, html.EscapeString(strings.Join(info.Produces, ", "))))
			}

			sb.WriteString(`<div class="responses"><strong>Responses:</strong><ul>`)
			for code, resp := range info.Responses {
				sb.WriteString(fmt.Sprintf(`<li><span class="response-code">%s</span>: %s`,
					html.EscapeString(code), html.EscapeString(resp.Description)))
				if len(resp.Schema) > 0 {
					sb.WriteString(`<div class="schema"><pre>`)
					renderSchema(&sb, resp.Schema, parsed.Definitions, 1)
					sb.WriteString(`</pre></div>`)
				}
				sb.WriteString(`</li>`)
			}
			sb.WriteString(`</ul></div></li>`)
		}
	}

	sb.WriteString("</ul></body></html>")
	return sb.String()
}

func DocsViewer(w http.ResponseWriter, r *http.Request) {
	cacheOnce.Do(func() { cachedHTML = buildHTML() })
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	fmt.Fprint(w, cachedHTML)
}

func methodClass(m string) string {
	switch m {
	case "get":
		return "get"
	case "post":
		return "post"
	case "put":
		return "put"
	case "delete":
		return "delete"
	case "patch":
		return "patch"
	default:
		return ""
	}
}

func renderSchema(sb *strings.Builder, schema map[string]interface{}, defs map[string]Definition, indent int) {
	indentStr := strings.Repeat("  ", indent)
	if ref, ok := schema["$ref"].(string); ok {
		key := ref[strings.LastIndex(ref, "/")+1:]
		def, ok := defs[key]
		if !ok {
			sb.WriteString(fmt.Sprintf("%s%s (not found)\n", indentStr, key))
			return
		}
		sb.WriteString(fmt.Sprintf("%s%s {\n", indentStr, key))
		for name, prop := range def.Properties {
			sb.WriteString(fmt.Sprintf("%s  %q: %s", indentStr, name, prop.Type))
			if prop.Example != nil {
				sb.WriteString(fmt.Sprintf(" // example: %v", prop.Example))
			}
			if prop.Type == "array" && prop.Items != nil {
				sb.WriteString(" [\n")
				renderSchema(sb, prop.Items, defs, indent+2)
				sb.WriteString(fmt.Sprintf("%s  ]\n", indentStr))
			} else {
				sb.WriteString("\n")
			}
		}
		sb.WriteString(fmt.Sprintf("%s}\n", indentStr))
		return
	}
	if t, ok := schema["type"].(string); ok {
		sb.WriteString(fmt.Sprintf("%stype: %s\n", indentStr, t))
		switch t {
		case "object":
			if props, ok := schema["properties"].(map[string]interface{}); ok {
				sb.WriteString(fmt.Sprintf("%sproperties {\n", indentStr))
				for k, v := range props {
					if m, ok := v.(map[string]interface{}); ok {
						sb.WriteString(fmt.Sprintf("%s  %q: ", indentStr, k))
						renderSchema(sb, m, defs, indent+2)
					} else {
						sb.WriteString(fmt.Sprintf("%s  %q: unknown\n", indentStr, k))
					}
				}
				sb.WriteString(fmt.Sprintf("%s}\n", indentStr))
			}
		case "array":
			if items, ok := schema["items"].(map[string]interface{}); ok {
				sb.WriteString(fmt.Sprintf("%sitems:\n", indentStr))
				renderSchema(sb, items, defs, indent+1)
			}
		}
	} else {
		b, _ := json.MarshalIndent(schema, "", "  ")
		sb.WriteString(indentStr + string(b) + "\n")
	}
}
