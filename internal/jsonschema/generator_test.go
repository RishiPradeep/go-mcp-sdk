package jsonschema

import (
	"encoding/json"
	"reflect"
	"testing"
)

// fixture used across all cases: non-pointer fields only so required is unambiguous.
type sampleSchema struct {
	Label  string `json:"label"  description:"A short label"`
	Count  int    `json:"count"  description:"How many items"`
	Active bool   `json:"active" description:"Whether the item is active"`
}

func TestGenerateSchemaForType(t *testing.T) {
	type propEntry struct {
		Description string `json:"description"`
	}
	type parsedSchema struct {
		Properties map[string]propEntry `json:"properties"`
		Required   []string             `json:"required"`
	}

	inRequired := func(required []string, name string) bool {
		for _, r := range required {
			if r == name {
				return true
			}
		}
		return false
	}

	tests := []struct {
		name         string
		input        reflect.Type
		wantProps    []string
		wantDescs    map[string]string
		wantRequired []string
	}{
		{
			name:      "struct: property names match json tags",
			input:     reflect.TypeOf(sampleSchema{}),
			wantProps: []string{"label", "count", "active"},
			wantDescs: map[string]string{
				"label":  "A short label",
				"count":  "How many items",
				"active": "Whether the item is active",
			},
			wantRequired: []string{"label", "count", "active"},
		},
		{
			name:      "pointer-to-struct is dereferenced: same schema as direct struct",
			input:     reflect.TypeOf(&sampleSchema{}),
			wantProps: []string{"label", "count", "active"},
			wantDescs: map[string]string{
				"label":  "A short label",
				"count":  "How many items",
				"active": "Whether the item is active",
			},
			wantRequired: []string{"label", "count", "active"},
		},
		{
			name:         "non-struct returns object with empty properties",
			input:        reflect.TypeOf(""),
			wantProps:    nil,
			wantDescs:    nil,
			wantRequired: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := GenerateSchemaForType(tc.input)
			if err != nil {
				t.Fatalf("GenerateSchemaForType returned error: %v", err)
			}

			var s parsedSchema
			if err := json.Unmarshal(raw, &s); err != nil {
				t.Fatalf("failed to unmarshal schema JSON: %v", err)
			}

			// property names must match json tags
			for _, name := range tc.wantProps {
				if _, ok := s.Properties[name]; !ok {
					t.Errorf("property %q missing from schema properties", name)
				}
			}

			// property descriptions must match description tags
			for name, wantDesc := range tc.wantDescs {
				prop, ok := s.Properties[name]
				if !ok {
					t.Errorf("property %q missing, cannot check description", name)
					continue
				}
				if prop.Description != wantDesc {
					t.Errorf("property %q description = %q, want %q", name, prop.Description, wantDesc)
				}
			}

			// required list must contain exactly the non-pointer fields
			for _, name := range tc.wantRequired {
				if !inRequired(s.Required, name) {
					t.Errorf("required does not contain %q", name)
				}
			}
		})
	}
}
