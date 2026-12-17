package server

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"backend-template-go/internal/infrastructure"
)

type apiSchema struct {
	Ref         string               `json:"$ref"`
	Type        string               `json:"type"`
	Description string               `json:"description"`
	Default     any                  `json:"default"`
	Minimum     *int                 `json:"minimum"`
	Maximum     *int                 `json:"maximum"`
	Items       *apiSchema           `json:"items"`
	Properties  map[string]apiSchema `json:"properties"`
}

type apiOperation struct {
	Summary     string   `json:"summary"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Parameters  []struct {
		Name        string    `json:"name"`
		In          string    `json:"in"`
		Description string    `json:"description"`
		Schema      apiSchema `json:"schema"`
	} `json:"parameters"`
	Responses map[string]struct {
		Description string `json:"description"`
		Content     map[string]struct {
			Schema   apiSchema `json:"schema"`
			Examples map[string]struct {
				Value map[string]any `json:"value"`
			} `json:"examples"`
		} `json:"content"`
	} `json:"responses"`
}

type apiSpec struct {
	Paths      map[string]map[string]apiOperation `json:"paths"`
	Components struct {
		Schemas map[string]apiSchema `json:"schemas"`
	} `json:"components"`
}

func (s apiSpec) resolve(schema apiSchema) apiSchema {
	if schema.Ref != "" {
		return s.Components.Schemas[strings.TrimPrefix(schema.Ref, "#/components/schemas/")]
	}
	return schema
}

func (s apiSpec) describedField(schema apiSchema, path string) bool {
	for _, field := range strings.Split(path, ".") {
		schema = s.resolve(schema)
		if field == "[]" {
			if schema.Items == nil {
				return false
			}
			schema = *schema.Items
		} else {
			schema = schema.Properties[field]
		}
	}
	return s.resolve(schema).Description != ""
}

type routeKey struct {
	method string
	path   string
}

// contractIssues 双向比对应用路由和文档操作，忽略 Path Item 的非方法字段。
func contractIssues(routes map[routeKey]bool, spec apiSpec) []string {
	var issues []string
	for key := range routes {
		op, ok := spec.Paths[key.path][key.method]
		if !ok || op.Summary == "" || op.Description == "" || len(op.Tags) == 0 || len(op.Responses) == 0 {
			issues = append(issues, "missing or incomplete OpenAPI operation: "+key.method+" "+key.path)
		}
	}
	for path, item := range spec.Paths {
		for method := range item {
			switch method {
			case "get", "put", "post", "delete", "options", "head", "patch", "trace":
				if !routes[routeKey{method, path}] {
					issues = append(issues, "OpenAPI operation has no registered route: "+method+" "+path)
				}
			}
		}
	}
	return issues
}

func TestContractIssues(t *testing.T) {
	var spec apiSpec
	if err := json.Unmarshal([]byte(`{"paths":{"/items":{"get":{"summary":"items","description":"list","tags":["items"],"responses":{"200":{}}}}}}`), &spec); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		routes map[routeKey]bool
		want   int
	}{
		{"match", map[routeKey]bool{{"get", "/items"}: true}, 0},
		{"stale operation", nil, 1},
		{"undocumented route", map[routeKey]bool{{"get", "/items"}: true, {"get", "/other"}: true}, 1},
		{"wrong method", map[routeKey]bool{{"post", "/items"}: true}, 2},
	} {
		if issues := contractIssues(tc.routes, spec); len(issues) != tc.want {
			t.Errorf("%s: want %d issues, got %v", tc.name, tc.want, issues)
		}
	}
}

func TestKnife4xDocumentsApplicationRoutes(t *testing.T) {
	for _, prefix := range []string{"backend", "", "services/example"} {
		t.Run("prefix="+prefix, func(t *testing.T) {
			c := testConfig(t)
			c.APIPrefix = prefix
			app, err := Build(c, &infrastructure.Resources{})
			if err != nil {
				t.Fatal(err)
			}
			base := startApp(t, app)
			res, body := request(t, http.MethodGet, base+c.OpenAPIPath(), "")
			if res.StatusCode != http.StatusOK {
				t.Fatalf("OpenAPI returned %d", res.StatusCode)
			}
			var spec apiSpec
			if err = json.Unmarshal(body, &spec); err != nil {
				t.Fatal(err)
			}
			routes := make(map[routeKey]bool)
			for _, route := range app.Server.GetRoutes() {
				if !route.IsServiceHandler || c.IsDocumentationPath(route.Route) {
					continue
				}
				if !strings.HasPrefix(route.Route, c.V1Path()+"/") || !route.Handler.Info.IsStrictRoute {
					t.Errorf("application route bypasses the GoFrame v1 group: %s %s", route.Method, route.Route)
				}
				routes[routeKey{strings.ToLower(route.Method), route.Route}] = true
			}
			for _, issue := range contractIssues(routes, spec) {
				t.Error(issue)
			}

			for _, endpoint := range []struct {
				path        string
				codes       []int
				fields      []string
				probe       bool
				exampleKeys []string
			}{
				{"/health", []int{200}, []string{"data.status", "data.uptimeSeconds", "data.services", "data.memoryUsage.heapAllocBytes", "data.memoryUsage.sysBytes"}, false, []string{"nonProduction", "production"}},
				{"/example/logs", []int{200, 400, 500, 503}, []string{"data.list.[].traceId", "data.list.[].path", "data.pagination.pageSize"}, false, []string{"page", "empty"}},
				{"/example/upstream", []int{200, 501, 503}, []string{"data.statusCode"}, false, []string{"reachable"}},
				{"/livez", []int{200}, []string{"status"}, true, []string{"ok"}},
				{"/readyz", []int{200, 503}, []string{"status"}, true, []string{"ok"}},
			} {
				t.Run(endpoint.path, func(t *testing.T) {
					op := spec.Paths[c.V1Path()+endpoint.path]["get"]
					for _, code := range endpoint.codes {
						response := op.Responses[strconv.Itoa(code)]
						media := response.Content["application/json"]
						fields := []string{"code", "message", "data", "timestamp", "traceId"}
						if endpoint.probe {
							fields = endpoint.fields
							if len(spec.resolve(media.Schema).Properties) != 1 {
								t.Errorf("probe %d must document a bare status object", code)
							}
						} else if code == http.StatusOK {
							fields = append(fields, endpoint.fields...)
						}
						for _, field := range fields {
							if !spec.describedField(media.Schema, field) {
								t.Errorf("HTTP %d is missing a description for %s", code, field)
							}
						}
						if response.Description == "" || len(media.Examples) == 0 {
							t.Errorf("HTTP %d lacks a description or JSON examples", code)
						}
						for name, example := range media.Examples {
							value := example.Value
							if endpoint.probe {
								want := "ok"
								if code == http.StatusServiceUnavailable {
									want = "unavailable"
								}
								if len(value) != 1 || value["status"] != want {
									t.Errorf("probe example %q for %d: %v", name, code, value)
								}
							} else if data, ok := value["data"]; !ok || len(value) != 5 || value["code"] != float64(code) ||
								value["message"] == nil || value["timestamp"] == nil || value["traceId"] == nil ||
								(data == nil) != (code >= http.StatusBadRequest) {
								t.Errorf("invalid business response example %q for %d: %v", name, code, value)
							}
						}
					}
					for _, name := range endpoint.exampleKeys {
						if _, ok := op.Responses["200"].Content["application/json"].Examples[name]; !ok {
							t.Errorf("missing success example %q", name)
						}
					}
				})
			}

			params := spec.Paths[c.V1Path()+"/example/logs"]["get"].Parameters
			if len(params) != 2 {
				t.Fatalf("pagination must document both query parameters: %+v", params)
			}
			wantDefaults := map[string]float64{"page": 1, "pageSize": 20}
			for _, parameter := range params {
				want, ok := wantDefaults[parameter.Name]
				schema := parameter.Schema
				if !ok || parameter.In != "query" || parameter.Description == "" || schema.Type != "integer" ||
					schema.Default != want || schema.Minimum == nil || *schema.Minimum != 1 ||
					(parameter.Name == "pageSize" && (schema.Maximum == nil || *schema.Maximum != 100)) {
					t.Errorf("incomplete pagination parameter: %+v", parameter)
				}
			}

			for _, suffix := range []string{"/livez", "/readyz"} {
				probe, body := request(t, http.MethodGet, base+c.V1Path()+suffix, "")
				if probe.StatusCode != http.StatusOK || string(body) != `{"status":"ok"}` {
					t.Errorf("versioned %s returned HTTP %d %s", suffix, probe.StatusCode, body)
				}
				probe, _ = request(t, http.MethodGet, base+c.BasePath()+suffix, "")
				if probe.StatusCode != http.StatusNotFound {
					t.Errorf("legacy %s should be unregistered, got HTTP %d", suffix, probe.StatusCode)
				}
			}
		})
	}
}
