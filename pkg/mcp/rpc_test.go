package mcp

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-mcp-sdk/pkg/protocol"
)

func newTestServer() *Server {
	return NewServer("test", "0.0.1", protocol.ServerCapabilities{})
}

func doRequest(t *testing.T, s *Server, method string, sessionID string) *protocol.Response {
	t.Helper()
	body, _ := json.Marshal(map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
	})
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if sessionID != "" {
		req.Header.Set("Mcp-Session-Id", sessionID)
	}
	rr := httptest.NewRecorder()
	s.handleMCPRequest(rr, req)

	var resp protocol.Response
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	return &resp
}

func doInitialize(t *testing.T, s *Server) string {
	t.Helper()
	body, _ := json.Marshal(map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"clientInfo":      map[string]string{"name": "test-client", "version": "0.1"},
			"capabilities":    map[string]interface{}{},
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	s.handleMCPRequest(rr, req)
	return rr.Result().Header.Get("Mcp-Session-Id")
}

func TestToolsListNoSessionReturns32600(t *testing.T) {
	s := newTestServer()
	resp := doRequest(t, s, "tools/list", "")
	if resp.Error == nil {
		t.Fatal("expected error response, got success")
	}
	if resp.Error.Code != -32600 {
		t.Errorf("expected error code -32600, got %d", resp.Error.Code)
	}
}

func TestToolsCallUnknownSessionReturns32600(t *testing.T) {
	s := newTestServer()
	resp := doRequest(t, s, "tools/call", "unknown-session-id")
	if resp.Error == nil {
		t.Fatal("expected error response, got success")
	}
	if resp.Error.Code != -32600 {
		t.Errorf("expected error code -32600, got %d", resp.Error.Code)
	}
}

func TestValidSessionFromInitializeAllowsSubsequentCalls(t *testing.T) {
	s := newTestServer()
	sessionID := doInitialize(t, s)
	if sessionID == "" {
		t.Fatal("initialize did not return a session ID")
	}
	resp := doRequest(t, s, "tools/list", sessionID)
	if resp.Error != nil {
		t.Errorf("expected success but got error: code=%d message=%s", resp.Error.Code, resp.Error.Message)
	}
}
