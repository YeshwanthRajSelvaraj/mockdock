package mock

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

type Media struct{ Example json.RawMessage }
type Response struct{ Content map[string]Media }
type Operation struct{ Responses map[string]json.RawMessage }
type Spec struct {
	OpenAPI string
	Paths   map[string]map[string]json.RawMessage
}
type route struct {
	method string
	parts  []string
	status int
	body   string
	vars   int
}
type Router struct{ routes []route }

func Compile(raw string) (*Router, error) {
	var s Spec
	if json.Unmarshal([]byte(raw), &s) != nil || !strings.HasPrefix(s.OpenAPI, "3.") {
		return nil, errors.New("expected an OpenAPI 3 JSON document")
	}
	r := new(Router)
	for path, methods := range s.Paths {
		if !strings.HasPrefix(path, "/") {
			return nil, fmt.Errorf("invalid path %s", path)
		}
		parts := strings.Split(path, "/")
		v := 0
		for _, p := range parts {
			if variable(p) {
				v++
			}
		}
		for method, data := range methods {
			switch method {
			case "get", "post", "put", "delete", "patch":
			default:
				continue
			}
			var op Operation
			if json.Unmarshal(data, &op) != nil {
				return nil, fmt.Errorf("invalid operation %s", path)
			}
			status := 0
			body := ""
			for i := 200; i < 300; i++ {
				value, ok := op.Responses[fmt.Sprint(i)]
				if !ok {
					continue
				}
				var res Response
				if json.Unmarshal(value, &res) != nil {
					return nil, fmt.Errorf("invalid response %s", path)
				}
				status = i
				if i != 204 && i != 205 {
					body = string(res.Content["application/json"].Example)
					if body == "" {
						return nil, fmt.Errorf("%s %s needs an application/json example for %d", method, path, i)
					}
				}
				break
			}
			if status == 0 {
				return nil, fmt.Errorf("%s %s needs a numeric 2xx response", method, path)
			}
			r.routes = append(r.routes, route{strings.ToUpper(method), parts, status, body, v})
		}
	}
	if len(r.routes) == 0 {
		return nil, errors.New("no supported operations")
	}
	sort.Slice(r.routes, func(i, j int) bool {
		a, b := r.routes[i], r.routes[j]
		if a.vars != b.vars {
			return a.vars < b.vars
		}
		return strings.Join(a.parts, "/") < strings.Join(b.parts, "/")
	})
	return r, nil
}
func variable(s string) bool { return len(s) > 2 && s[0] == '{' && s[len(s)-1] == '}' }
func (r *Router) Reply(method, path string) (int, string) {
	path, _, _ = strings.Cut(path, "?")
	parts := strings.Split(path, "/")
	found := ""
	for _, rt := range r.routes {
		if len(parts) != len(rt.parts) {
			continue
		}
		match := true
		for i, p := range rt.parts {
			if (variable(p) && parts[i] == "") || (!variable(p) && p != parts[i]) {
				match = false
				break
			}
		}
		if !match {
			continue
		}
		pattern := strings.Join(rt.parts, "/")
		if found != "" && found != pattern {
			break
		}
		found = pattern
		if rt.method == method {
			return rt.status, rt.body
		}
	}
	if found != "" {
		return 405, `{"error":"method not allowed"}`
	}
	return 404, `{"error":"no matching route"}`
}
