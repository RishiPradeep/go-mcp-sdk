package jsonschema

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

type mandatoryOnly struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type withOptional struct {
	Name    string `json:"name"`
	Nickname string `json:"nickname,omitempty"`
}

func requiredFields(t *testing.T, v any) []string {
	t.Helper()
	raw, err := GenerateSchemaForType(reflect.TypeOf(v))
	if err != nil {
		t.Fatalf("GenerateSchemaForType: %v", err)
	}
	var schema struct {
		Required []string `json:"required"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return schema.Required
}

func TestOmitemptyExcludedFromRequired(t *testing.T) {
	required := requiredFields(t, withOptional{})
	if slices.Contains(required, "nickname") {
		t.Errorf("omitempty field 'nickname' must not appear in required, got %v", required)
	}
	if !slices.Contains(required, "name") {
		t.Errorf("non-omitempty field 'name' must appear in required, got %v", required)
	}
}

func TestNonOmitemptyStillRequired(t *testing.T) {
	required := requiredFields(t, mandatoryOnly{})
	for _, field := range []string{"name", "age"} {
		if !slices.Contains(required, field) {
			t.Errorf("field %q must appear in required, got %v", field, required)
		}
	}
}
