package tests

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/docs"
	"skillsprint_back/internal/router"
)

func specDocument(t *testing.T) map[string]any {
	t.Helper()
	var spec map[string]any
	if err := json.Unmarshal(docs.Spec, &spec); err != nil {
		t.Fatal(err)
	}
	return spec
}
func schemaAt(spec map[string]any, reference string) map[string]any {
	var current any = spec
	for _, part := range strings.Split(strings.TrimPrefix(reference, "#/"), "/") {
		current = current.(map[string]any)[part]
	}
	return current.(map[string]any)
}
func validateValue(spec, schema map[string]any, value any, path string) error {
	if value == nil {
		if schema["nullable"] == true {
			return nil
		}
		return fmt.Errorf("%s: unexpected null", path)
	}
	if reference, ok := schema["$ref"].(string); ok {
		return validateValue(spec, schemaAt(spec, reference), value, path)
	}
	if all, ok := schema["allOf"].([]any); ok {
		for _, sub := range all {
			if err := validateValue(spec, sub.(map[string]any), value, path); err != nil {
				return err
			}
		}
	}
	switch schema["type"] {
	case "object":
		m, ok := value.(map[string]any)
		if !ok {
			return fmt.Errorf("%s: not an object", path)
		}
		if required, ok := schema["required"].([]any); ok {
			for _, key := range required {
				if _, ok := m[key.(string)]; !ok {
					return fmt.Errorf("%s: missing %s", path, key)
				}
			}
		}
		props, _ := schema["properties"].(map[string]any)
		for key, v := range m {
			property, ok := props[key]
			if !ok {
				return fmt.Errorf("%s: undocumented field %s", path, key)
			}
			if err := validateValue(spec, property.(map[string]any), v, path+"."+key); err != nil {
				return err
			}
		}
	case "array":
		values, ok := value.([]any)
		if !ok {
			return fmt.Errorf("%s: not an array", path)
		}
		for i, v := range values {
			if err := validateValue(spec, schema["items"].(map[string]any), v, fmt.Sprintf("%s[%d]", path, i)); err != nil {
				return err
			}
		}
	case "integer", "number":
		n, ok := value.(float64)
		if !ok || (schema["type"] == "integer" && n != math.Trunc(n)) {
			return fmt.Errorf("%s: wrong numeric type", path)
		}
		if min, ok := schema["minimum"].(float64); ok && n < min {
			return fmt.Errorf("%s: below minimum", path)
		}
		if max, ok := schema["maximum"].(float64); ok && n > max {
			return fmt.Errorf("%s: above maximum", path)
		}
	case "string":
		text, ok := value.(string)
		if !ok {
			return fmt.Errorf("%s: not a string", path)
		}
		if schema["format"] == "date" {
			if _, err := time.Parse("2006-01-02", text); err != nil {
				return fmt.Errorf("%s: invalid date", path)
			}
		}
		if schema["format"] == "date-time" {
			if _, err := time.Parse(time.RFC3339Nano, text); err != nil {
				return fmt.Errorf("%s: invalid timestamp", path)
			}
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("%s: not boolean", path)
		}
	}
	if enums, ok := schema["enum"].([]any); ok {
		match := false
		for _, v := range enums {
			if v == value {
				match = true
			}
		}
		if !match {
			return fmt.Errorf("%s: value outside enum", path)
		}
	}
	return nil
}
func assertDocumentedResponse(t *testing.T, method, path string, r *httptest.ResponseRecorder) {
	t.Helper()
	if !strings.HasPrefix(path, "/api/") && path != "/health" {
		return
	}
	path = strings.Split(path, "?")[0]
	spec := specDocument(t)
	paths := spec["paths"].(map[string]any)
	var operation map[string]any
	if item, ok := paths[path]; ok {
		if v, ok := item.(map[string]any)[strings.ToLower(method)]; ok {
			operation = v.(map[string]any)
		}
	}
	for pattern, item := range paths {
		if operation != nil {
			break
		}
		expected, actual := strings.Split(pattern, "/"), strings.Split(path, "/")
		if len(expected) != len(actual) {
			continue
		}
		match := true
		for i, part := range expected {
			if part != actual[i] && !strings.HasPrefix(part, "{") {
				match = false
			}
		}
		if match {
			if v, ok := item.(map[string]any)[strings.ToLower(method)]; ok {
				operation = v.(map[string]any)
			}
			break
		}
	}
	if operation == nil {
		t.Fatalf("undocumented route %s %s", method, path)
	}
	response, ok := operation["responses"].(map[string]any)[fmt.Sprint(r.Code)]
	if !ok {
		t.Fatalf("undocumented status %d for %s %s", r.Code, method, path)
	}
	if r.Code == 204 {
		if r.Body.Len() != 0 {
			t.Fatal("204 has a body")
		}
		return
	}
	var value any
	if err := json.Unmarshal(r.Body.Bytes(), &value); err != nil {
		t.Fatal(err)
	}
	schema := response.(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)
	if err := validateValue(spec, schema, value, "response"); err != nil {
		t.Fatalf("%s %s: %v; %s", method, path, err, r.Body.String())
	}
}
func TestSwaggerMatchesRegisteredRoutes(t *testing.T) {
	engine := gin.New()
	router.Routes(engine, nil)
	spec := specDocument(t)
	paths := spec["paths"].(map[string]any)
	actual := map[string]bool{}
	for _, route := range engine.Routes() {
		if !strings.HasPrefix(route.Path, "/api/") && route.Path != "/health" {
			continue
		}
		parts := strings.Split(route.Path, "/")
		for i, part := range parts {
			if name, ok := strings.CutPrefix(part, ":"); ok {
				parts[i] = "{" + name + "}"
			}
		}
		path := strings.Join(parts, "/")
		key := route.Method + " " + path
		actual[key] = true
		item, ok := paths[path]
		if !ok {
			t.Fatalf("missing path %s", path)
		}
		if _, ok = item.(map[string]any)[strings.ToLower(route.Method)]; !ok {
			t.Fatalf("missing operation %s", key)
		}
	}
	seenIDs := map[string]bool{}
	for path, item := range paths {
		for method, op := range item.(map[string]any) {
			key := strings.ToUpper(method) + " " + path
			if !actual[key] {
				t.Fatalf("documented route not registered: %s", key)
			}
			id := op.(map[string]any)["operationId"].(string)
			if seenIDs[id] {
				t.Fatalf("duplicate operationId %s", id)
			}
			seenIDs[id] = true
		}
	}
	var checkRefs func(any)
	checkRefs = func(value any) {
		switch v := value.(type) {
		case map[string]any:
			for k, child := range v {
				if k == "$ref" {
					if schemaAt(spec, child.(string)) == nil {
						t.Fatalf("unresolved ref %s", child)
					}
				} else {
					checkRefs(child)
				}
			}
		case []any:
			for _, child := range v {
				checkRefs(child)
			}
		}
	}
	checkRefs(spec)
}
func TestAPIValidationWithoutDatabase(t *testing.T) {
	handler := questionRoutes(nil)
	for _, tc := range []struct{ method, path, body string }{
		{"PUT", "/api/goal", `null`}, {"PUT", "/api/goal", `{}`}, {"PUT", "/api/goal", `{"unknown":true}`},
		{"PATCH", "/api/plan/tasks/1", `{}`}, {"PATCH", "/api/plan/tasks/0", `{"completed":true}`},
		{"POST", "/api/practice-sessions", `{"count":21}`}, {"POST", "/api/practice-sessions", `{} {}`},
		{"POST", "/api/interview-sessions", `{"mode":"wrong"}`}, {"POST", "/api/interview-sessions/1/answers", `{"question_id":1,"answer":" "}`},
		{"POST", "/api/interview-sessions", `{"count":0}`}, {"POST", "/api/interview-sessions", `{"count":6}`},
		{"POST", "/api/interview-sessions", `{"count":2.5}`}, {"POST", "/api/interview-sessions", `{"count":"5"}`},
		{"POST", "/api/interview-sessions", `{"count":null}`},
		{"POST", "/api/study-sessions", `{"kind":"wrong"}`}, {"PATCH", "/api/study-sessions/1", `{"sequence":1,"active_seconds":301}`},
		{"POST", "/api/questions/1/check", `{"option_id":0}`}, {"POST", "/api/questions/1/check", `{"option_id":1,"session_id":0}`},
	} {
		t.Run(tc.method+tc.path+tc.body, func(t *testing.T) {
			rec := performRequest(tc.method, tc.path, tc.body, handler)
			assertStatus(t, rec, 400)
			assertDocumentedResponse(t, tc.method, tc.path, rec)
		})
	}
}
