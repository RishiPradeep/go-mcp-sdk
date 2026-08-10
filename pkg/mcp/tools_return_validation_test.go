package mcp

import (
	"testing"

	"go-mcp-sdk/pkg/protocol"
)

type dummyInput struct {
	Value string
}

func newTestServer() *Server {
	return NewServer("test", "0.0.1", protocol.ServerCapabilities{})
}

func testReg(handler interface{}) ToolRegistration {
	return ToolRegistration{
		Definition: protocol.Tool{Name: "test-tool"},
		Handler:    handler,
	}
}

// Acceptance criterion 1: zero return values must produce an error.
func TestRegisterTool_ZeroReturns_ReturnsError(t *testing.T) {
	s := newTestServer()
	handler := func(in *dummyInput) {}
	if err := s.RegisterTools([]ToolRegistration{testReg(handler)}); err == nil {
		t.Fatal("expected error for handler with no return values, got nil")
	}
}

// Acceptance criterion 2: last return not error (e.g. (string, string)) must produce an error.
func TestRegisterTool_LastReturnNotError_ReturnsError(t *testing.T) {
	s := newTestServer()
	handler := func(in *dummyInput) (string, string) { return "", "" }
	if err := s.RegisterTools([]ToolRegistration{testReg(handler)}); err == nil {
		t.Fatal("expected error when last return value does not implement error, got nil")
	}
}

// Acceptance criterion 3: func(*T) error must be accepted.
func TestRegisterTool_SingleErrorReturn_Accepted(t *testing.T) {
	s := newTestServer()
	handler := func(in *dummyInput) error { return nil }
	if err := s.RegisterTools([]ToolRegistration{testReg(handler)}); err != nil {
		t.Fatalf("expected no error for func(*T) error, got: %v", err)
	}
}

// Acceptance criterion 4: func(*T) (string, error) must be accepted.
func TestRegisterTool_ResultAndErrorReturn_Accepted(t *testing.T) {
	s := newTestServer()
	handler := func(in *dummyInput) (string, error) { return "", nil }
	if err := s.RegisterTools([]ToolRegistration{testReg(handler)}); err != nil {
		t.Fatalf("expected no error for func(*T) (string, error), got: %v", err)
	}
}
