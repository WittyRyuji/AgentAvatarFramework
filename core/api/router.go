// Package api provides a tiny, zero-dependency FastAPI-style typed HTTP micro-router over Go's
// standard net/http, with automatic JSON decoding, 422 validation envelopes, Bearer token auth,
// automatic OpenAPI 3.1 schema reflection (/v1/openapi.json), and an on-demand interactive tester (/v1/docs).
package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

// Validator is implemented by typed request structs to produce FastAPI-style 422 issues.
type Validator interface {
	Validate() []schema.ValidationIssue
}

// HTTPError allows handlers to return a specific HTTP status code and message cleanly.
type HTTPError struct {
	Code    int
	Message string
	Detail  []schema.ValidationIssue
}

func (e *HTTPError) Error() string { return e.Message }

type routeMeta struct {
	Method      string
	Path        string
	Summary     string
	RequireAuth bool
	ReqType     reflect.Type
	RespType    reflect.Type
}

// Router wraps http.ServeMux and collects route metadata for automatic OpenAPI 3.1 generation.
type Router struct {
	mux         *http.ServeMux
	title       string
	version     string
	token       string
	debugNoAuth bool
	routes      []routeMeta
}

// NewRouter creates a lightweight FastAPI-style API router.
func NewRouter(title, version, token string, debugNoAuth bool) *Router {
	r := &Router{
		mux:         http.NewServeMux(),
		title:       title,
		version:     version,
		token:       token,
		debugNoAuth: debugNoAuth,
	}
	r.mux.HandleFunc("GET /v1/openapi.json", r.handleOpenAPI)
	r.mux.HandleFunc("GET /v1/docs", r.handleDocs)
	return r
}

// Handler returns the http.Handler with loopback-friendly CORS and OPTIONS handling.
func (r *Router) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-AAF-Token")
		if req.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		r.mux.ServeHTTP(w, req)
	})
}

// HandleRaw registers a non-JSON streaming endpoint (e.g. SSE /v1/stream) while still documenting it in OpenAPI.
func (r *Router) HandleRaw(method, path, summary string, requireAuth bool, h http.HandlerFunc) {
	r.routes = append(r.routes, routeMeta{
		Method:      method,
		Path:        path,
		Summary:     summary,
		RequireAuth: requireAuth,
	})
	r.mux.HandleFunc(method+" "+path, func(w http.ResponseWriter, req *http.Request) {
		if requireAuth && !r.checkAuth(req) {
			writeError(w, http.StatusUnauthorized, "unauthorized", nil)
			return
		}
		h(w, req)
	})
}

// Get registers a typed GET endpoint and records its response schema for OpenAPI 3.1.
func Get[Resp any](r *Router, path, summary string, requireAuth bool, fn func(context.Context) (Resp, error)) {
	var zeroResp Resp
	r.routes = append(r.routes, routeMeta{
		Method:      http.MethodGet,
		Path:        path,
		Summary:     summary,
		RequireAuth: requireAuth,
		RespType:    reflect.TypeOf(zeroResp),
	})
	r.mux.HandleFunc("GET "+path, func(w http.ResponseWriter, req *http.Request) {
		if requireAuth && !r.checkAuth(req) {
			writeError(w, http.StatusUnauthorized, "unauthorized", nil)
			return
		}
		resp, err := fn(req.Context())
		if err != nil {
			handleErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, resp)
	})
}

// Post registers a typed POST endpoint with automatic JSON decoding, validation (422), and OpenAPI 3.1 reflection.
func Post[Req any, Resp any](r *Router, path, summary string, requireAuth bool, fn func(context.Context, Req) (Resp, error)) {
	var zeroReq Req
	var zeroResp Resp
	r.routes = append(r.routes, routeMeta{
		Method:      http.MethodPost,
		Path:        path,
		Summary:     summary,
		RequireAuth: requireAuth,
		ReqType:     reflect.TypeOf(zeroReq),
		RespType:    reflect.TypeOf(zeroResp),
	})
	r.mux.HandleFunc("POST "+path, func(w http.ResponseWriter, req *http.Request) {
		if requireAuth && !r.checkAuth(req) {
			writeError(w, http.StatusUnauthorized, "unauthorized", nil)
			return
		}
		var body Req
		dec := json.NewDecoder(http.MaxBytesReader(w, req.Body, 512*1024))
		if err := dec.Decode(&body); err != nil {
			writeError(w, http.StatusUnprocessableEntity, "invalid_json", []schema.ValidationIssue{{
				Loc:  []string{"body"},
				Msg:  err.Error(),
				Type: "json_invalid",
			}})
			return
		}
		if v, ok := any(body).(Validator); ok {
			if issues := v.Validate(); len(issues) > 0 {
				writeError(w, http.StatusUnprocessableEntity, "validation_error", issues)
				return
			}
		} else if v, ok := any(&body).(Validator); ok {
			if issues := v.Validate(); len(issues) > 0 {
				writeError(w, http.StatusUnprocessableEntity, "validation_error", issues)
				return
			}
		}
		resp, err := fn(req.Context(), body)
		if err != nil {
			handleErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, resp)
	})
}

func (r *Router) checkAuth(req *http.Request) bool {
	if r.debugNoAuth || r.token == "" {
		return true
	}
	supplied := strings.TrimSpace(req.Header.Get("X-AAF-Token"))
	if supplied == "" {
		auth := strings.TrimSpace(req.Header.Get("Authorization"))
		if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			supplied = strings.TrimSpace(auth[7:])
		}
	}
	return subtle.ConstantTimeCompare([]byte(supplied), []byte(r.token)) == 1
}

func handleErr(w http.ResponseWriter, err error) {
	var he *HTTPError
	if errors.As(err, &he) {
		writeError(w, he.Code, he.Message, he.Detail)
		return
	}
	writeError(w, http.StatusInternalServerError, err.Error(), nil)
}

func writeError(w http.ResponseWriter, code int, msg string, detail []schema.ValidationIssue) {
	writeJSON(w, code, schema.APIError{
		Code:   code,
		Error:  msg,
		Detail: detail,
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// BuildOpenAPI constructs a standard OpenAPI 3.1.0 document reflecting all registered routes & Go types.
func (r *Router) BuildOpenAPI() map[string]any {
	paths := make(map[string]map[string]any)
	for _, rt := range r.routes {
		if paths[rt.Path] == nil {
			paths[rt.Path] = make(map[string]any)
		}
		op := map[string]any{
			"summary": rt.Summary,
			"responses": map[string]any{
				"200": map[string]any{
					"description": "OK",
				},
			},
		}
		if rt.RequireAuth {
			op["security"] = []map[string][]string{{"BearerAuth": {}}}
		}
		if rt.ReqType != nil {
			op["requestBody"] = map[string]any{
				"required": true,
				"content": map[string]any{
					"application/json": map[string]any{
						"schema": reflectJSONSchema(rt.ReqType, 0),
					},
				},
			}
			op["responses"].(map[string]any)["422"] = map[string]any{
				"description": "Validation Error",
				"content": map[string]any{
					"application/json": map[string]any{
						"schema": reflectJSONSchema(reflect.TypeOf(schema.APIError{}), 0),
					},
				},
			}
		}
		if rt.RespType != nil {
			op["responses"].(map[string]any)["200"] = map[string]any{
				"description": "OK",
				"content": map[string]any{
					"application/json": map[string]any{
						"schema": reflectJSONSchema(rt.RespType, 0),
					},
				},
			}
		}
		paths[rt.Path][strings.ToLower(rt.Method)] = op
	}
	return map[string]any{
		"openapi": "3.1.0",
		"info": map[string]any{
			"title":   r.title,
			"version": r.version,
		},
		"components": map[string]any{
			"securitySchemes": map[string]any{
				"BearerAuth": map[string]any{
					"type":   "http",
					"scheme": "bearer",
				},
			},
		},
		"paths": paths,
	}
}

func reflectJSONSchema(t reflect.Type, depth int) map[string]any {
	if t == nil || depth > 5 {
		return map[string]any{"type": "object"}
	}
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Slice, reflect.Array:
		return map[string]any{
			"type":  "array",
			"items": reflectJSONSchema(t.Elem(), depth+1),
		}
	case reflect.Map:
		return map[string]any{"type": "object"}
	case reflect.Struct:
		props := make(map[string]any)
		var req []string
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			tag := f.Tag.Get("json")
			if tag == "-" {
				continue
			}
			parts := strings.Split(tag, ",")
			name := parts[0]
			if name == "" {
				name = f.Name
			}
			omitEmpty := false
			for _, p := range parts[1:] {
				if p == "omitempty" {
					omitEmpty = true
				}
			}
			s := reflectJSONSchema(f.Type, depth+1)
			if doc := f.Tag.Get("doc"); doc != "" {
				s["description"] = doc
			}
			props[name] = s
			if !omitEmpty {
				req = append(req, name)
			}
		}
		out := map[string]any{"type": "object", "properties": props}
		if len(req) > 0 {
			out["required"] = req
		}
		return out
	default:
		return map[string]any{"type": "object"}
	}
}

func (r *Router) handleOpenAPI(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, r.BuildOpenAPI())
}

func (r *Router) handleDocs(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprintf(w, docsHTMLTemplate, r.title, r.version, r.title)
}

const docsHTMLTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8"/>
<title>%s %s — API Docs</title>
<style>
  body { font-family: system-ui, sans-serif; max-width: 860px; margin: 24px auto; padding: 0 16px; background: #0f111c; color: #e8eaf4; }
  h1 { font-size: 20px; margin-bottom: 4px; }
  .sub { color: #9aa3bd; font-size: 13px; margin-bottom: 20px; }
  .ep { border: 1px solid #262b42; border-radius: 10px; padding: 12px 14px; margin-bottom: 10px; background: #161929; }
  .badge { display: inline-block; font-size: 11px; font-weight: 700; padding: 2px 8px; border-radius: 6px; margin-right: 8px; }
  .get { background: #173c2e; color: #6ef0bd; }
  .post { background: #2d2154; color: #c7a6ff; }
  code { font-family: ui-monospace, monospace; font-size: 13px; }
  pre { background: #0b0d17; padding: 10px; border-radius: 8px; overflow-x: auto; font-size: 12px; color: #b9c4e0; }
</style>
</head>
<body>
  <h1>%s</h1>
  <div class="sub">AAF Lightweight OpenAPI 3.1 Local API — <a href="/v1/openapi.json" style="color:#8ae8ff">/v1/openapi.json</a></div>
  <div id="list">Loading OpenAPI schema…</div>
  <script>
    fetch('/v1/openapi.json').then(r=>r.json()).then(spec=>{
      const el = document.getElementById('list'); el.innerHTML = '';
      for (const [p, ops] of Object.entries(spec.paths || {})) {
        for (const [m, op] of Object.entries(ops)) {
          const d = document.createElement('div'); d.className = 'ep';
          d.innerHTML = '<span class="badge '+m+'">'+m.toUpperCase()+'</span><code>'+p+'</code> — '+(op.summary||'')+
            (op.requestBody ? '<pre>'+JSON.stringify(op.requestBody.content['application/json'].schema, null, 2)+'</pre>' : '');
          el.appendChild(d);
        }
      }
    });
  </script>
</body>
</html>`
