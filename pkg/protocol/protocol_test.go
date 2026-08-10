package protocol

import (
	"encoding/json"
	"testing"
)

func TestRequestID_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantValue interface{}
		wantErr   bool
	}{
		{
			name:      "string ID",
			input:     `"abc-123"`,
			wantValue: "abc-123",
		},
		{
			name:      "numeric ID",
			input:     `42`,
			wantValue: float64(42),
		},
		{
			name:      "null",
			input:     `null`,
			wantValue: nil,
		},
		{
			name:    "invalid type object",
			input:   `{"key":"value"}`,
			wantErr: true,
		},
		{
			name:    "invalid type array",
			input:   `[1,2,3]`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var id RequestID
			err := json.Unmarshal([]byte(tt.input), &id)
			if (err != nil) != tt.wantErr {
				t.Fatalf("UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && id.value != tt.wantValue {
				t.Errorf("UnmarshalJSON() value = %v, want %v", id.value, tt.wantValue)
			}
		})
	}
}

func TestRequestID_MarshalJSON(t *testing.T) {
	tests := []struct {
		name  string
		id    RequestID
		want  string
	}{
		{
			name: "string ID",
			id:   NewRequestID("abc-123"),
			want: `"abc-123"`,
		},
		{
			name: "numeric ID",
			id:   NewNumericRequestID(42),
			want: `42`,
		},
		{
			name: "null",
			id:   RequestID{},
			want: `null`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.id)
			if err != nil {
				t.Fatalf("MarshalJSON() error = %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("MarshalJSON() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestRequestID_RoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "string ID", input: `"abc-123"`},
		{name: "numeric ID", input: `42`},
		{name: "null", input: `null`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var id RequestID
			if err := json.Unmarshal([]byte(tt.input), &id); err != nil {
				t.Fatalf("UnmarshalJSON() error = %v", err)
			}
			got, err := json.Marshal(id)
			if err != nil {
				t.Fatalf("MarshalJSON() error = %v", err)
			}
			if string(got) != tt.input {
				t.Errorf("round-trip = %s, want %s", got, tt.input)
			}
		})
	}
}
