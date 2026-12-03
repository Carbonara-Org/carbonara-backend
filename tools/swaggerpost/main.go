// Command swaggerpost post-processes the generated OpenAPI document
// (docs/swagger.json) so every response carries a per-endpoint example body.
//
// Why this exists
//
//	swag (v1.16.6) only derives the Swagger UI "Example Value" from struct
//	field `example` tags, which are GLOBAL per struct. There is no annotation
//	for a response-level example, so a shared wrapper (e.g.
//	responses.BasicSuccessResponse) can only ever show one hard-coded message
//	("Operasi berhasil") for every endpoint that uses it.
//
//	OpenAPI 2.0 responses DO support an `examples` map, and Swagger UI renders
//	it in the "Example Value" pane, overriding the schema-derived example.
//	This tool fills that map: it builds the example body from the referenced
//	definition (preserving each field's own `example` tag), then overrides the
//	top-level `message` with the response's `description` — the text you already
//	write per endpoint in the handler annotation.
//
//	Net effect: per-endpoint manual `message`, structs stay shared/reusable.
//
// Usage:
//
//	swag init -g cmd/serve.go --parseDependency --parseInternal
//	go run ./tools/swaggerpost            # defaults to docs/swagger.json
//	go run ./tools/swaggerpost path/to/swagger.json
//
// The patched file is embedded at build time (see docs/embed.go) and served by
// the /swagger/doc.json route, so `make swag` is the canonical refresh path.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const refPrefix = "#/definitions/"

func main() {
	path := filepath.Join("docs", "swagger.json")
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		fatal("read", err)
	}

	var doc map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber() // keep integers as integers, not float64
	if err := dec.Decode(&doc); err != nil {
		fatal("parse", err)
	}

	defs, _ := doc["definitions"].(map[string]any)
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		fatal("schema", fmt.Errorf("no \"paths\" object found in %s", path))
	}

	count := injectExamples(paths, defs)

	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		fatal("marshal", err)
	}
	out = append(out, '\n')
	if err := os.WriteFile(path, out, 0o644); err != nil {
		fatal("write", err)
	}

	fmt.Printf("swaggerpost: injected %d response example(s) into %s\n", count, filepath.Clean(path))
}

// injectExamples walks every path -> operation -> response and, when the
// response references an object schema that has a top-level "message" field,
// sets response.examples["application/json"] using the description as message.
func injectExamples(paths, defs map[string]any) int {
	count := 0
	for _, pathItem := range paths {
		pi, ok := pathItem.(map[string]any)
		if !ok {
			continue
		}
		for _, op := range pi {
			om, ok := op.(map[string]any)
			if !ok {
				continue
			}
			resps, ok := om["responses"].(map[string]any)
			if !ok {
				continue
			}
			for _, resp := range resps {
				rm, ok := resp.(map[string]any)
				if !ok {
					continue
				}
				schema, ok := rm["schema"].(map[string]any)
				if !ok {
					continue
				}

				body, ok := buildExample(schema, defs, map[string]bool{}, 0).(map[string]any)
				if !ok {
					continue
				}
				// Only touch standard envelopes that actually carry a message.
				if _, has := body["message"]; !has {
					continue
				}
				if desc := strings.TrimSpace(getString(rm, "description")); desc != "" {
					body["message"] = desc
				}

				rm["examples"] = map[string]any{"application/json": body}
				count++
			}
		}
	}
	return count
}

// buildExample constructs a sample value for a JSON-schema-ish node produced by
// swag. It honours field-level `example` tags, resolves `$ref`, merges `allOf`,
// and guards against reference cycles. Unresolvable nodes (e.g. a bare `any`)
// return nil so callers can omit them.
func buildExample(schema map[string]any, defs map[string]any, visited map[string]bool, depth int) any {
	if schema == nil || depth > 12 {
		return nil
	}

	if ref, ok := schema["$ref"].(string); ok {
		name := strings.TrimPrefix(ref, refPrefix)
		if visited[name] {
			return nil // cycle
		}
		visited[name] = true
		defer delete(visited, name)

		def, ok := defs[name].(map[string]any)
		if !ok {
			return nil
		}
		return buildExample(def, defs, visited, depth+1)
	}

	if allOf, ok := schema["allOf"].([]any); ok {
		merged := map[string]any{}
		for _, sub := range allOf {
			sm, ok := sub.(map[string]any)
			if !ok {
				continue
			}
			if bm, ok := buildExample(sm, defs, visited, depth+1).(map[string]any); ok {
				for k, v := range bm {
					merged[k] = v
				}
			}
		}
		return merged
	}

	switch typ, _ := schema["type"].(string); typ {
	case "object":
		props, _ := schema["properties"].(map[string]any)
		if props == nil {
			if ex, ok := schema["example"]; ok {
				return ex
			}
			return map[string]any{}
		}
		return buildObject(props, defs, visited, depth+1)
	case "array":
		items, _ := schema["items"].(map[string]any)
		el := buildExample(items, defs, visited, depth+1)
		if el == nil {
			return []any{}
		}
		return []any{el}
	}

	// Primitive: prefer an explicit example, else a typed zero value.
	if ex, ok := schema["example"]; ok {
		return ex
	}
	switch typ, _ := schema["type"].(string); typ {
	case "string":
		return ""
	case "boolean":
		return false
	case "integer", "number":
		return json.Number("0")
	}
	return nil
}

// buildObject renders each property, skipping ones that resolve to nil (bare
// `any`/interface fields such as a generic `data` payload).
func buildObject(props map[string]any, defs map[string]any, visited map[string]bool, depth int) map[string]any {
	out := map[string]any{}
	for key, val := range props {
		pm, ok := val.(map[string]any)
		if !ok {
			continue
		}
		built := buildExample(pm, defs, visited, depth+1)
		if built == nil {
			continue
		}
		out[key] = built
	}
	return out
}

func getString(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

func fatal(stage string, err error) {
	fmt.Fprintf(os.Stderr, "swaggerpost: %s: %v\n", stage, err)
	os.Exit(1)
}
