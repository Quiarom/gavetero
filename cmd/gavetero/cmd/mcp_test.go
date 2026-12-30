package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

type fakeMCPBackend struct {
	mode      string
	responses map[string]string
}

func (f *fakeMCPBackend) Mode() string { return f.mode }

func (f *fakeMCPBackend) Detect(host string) routerProbe {
	if host == "" {
		host = "192.168.1.1"
	}
	return routerProbe{
		Host:             host,
		Reachable:        true,
		ManagementUI:     "TP-Link login page",
		FamilyHint:       "tplink-userrpm",
		AdapterAvailable: "tplinkwr841v8, sercomm",
	}
}

func (f *fakeMCPBackend) Doctor() string {
	return "Gavetero doctor: ok"
}

func (f *fakeMCPBackend) Fetch(_ context.Context, path string) (int, json.RawMessage, error) {
	if body, ok := f.responses[path]; ok {
		return 200, json.RawMessage(body), nil
	}
	return 404, json.RawMessage(`{"state":"unsupported_or_unverified","reason":"not verified","provenance":"fixture","data":null}`), nil
}

func (f *fakeMCPBackend) Close() {}

func TestServeMCP_LifecycleAndReadOnlyAnnotations(t *testing.T) {
	backend := &fakeMCPBackend{
		mode: "mock",
		responses: map[string]string{
			"/v0/device":       `{"state":"mock","provenance":"fixture","data":{"vendor":"TP-Link","model":"TL-WR841N/ND"}}`,
			"/v0/status":       `{"state":"mock","provenance":"fixture","data":{"wanStatus":"connected"}}`,
			"/v0/capabilities": `{"state":"mock","provenance":"fixture","data":{"clients":"mock","wps":"unsupported_or_unverified"}}`,
			"/v0/clients":      `{"state":"mock","provenance":"fixture","data":[{"ip":"192.168.1.50","mac":"AA:BB:CC:DD:EE:01"}]}`,
		},
	}

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","clientInfo":{"name":"test","version":"1.0"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"inspect_router","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"list_clients","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"check_security_surface","arguments":{"check":"wps"}}}`,
		`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"detect_router","arguments":{"host":"192.168.1.1"}}}`,
		`{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"doctor_local_env","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"nonexistent","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":10,"method":"unknown/method"}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := serveMCP(context.Background(), strings.NewReader(input), &out, backend); err != nil {
		t.Fatalf("serveMCP: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	// 11 input lines minus 1 notification = 10 JSON-RPC responses.
	if len(lines) != 10 {
		t.Fatalf("got %d responses, want 10:\n%s", len(lines), out.String())
	}

	// Verify initialize instructions and capabilities.
	var initResp struct {
		Result struct {
			ProtocolVersion string `json:"protocolVersion"`
			Instructions    string `json:"instructions"`
			ServerInfo      struct {
				Name string `json:"name"`
			} `json:"serverInfo"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &initResp); err != nil {
		t.Fatalf("unmarshal initialize: %v", err)
	}
	if initResp.Result.ServerInfo.Name != "gavetero" || !strings.Contains(initResp.Result.Instructions, "read-only") {
		t.Fatalf("unexpected initialize response: %+v", initResp)
	}

	// Verify all tools declare readOnlyHint=true and destructiveHint=false.
	var listResp struct {
		Result struct {
			Tools []mcpToolDef `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[2]), &listResp); err != nil {
		t.Fatalf("unmarshal tools/list: %v", err)
	}
	if len(listResp.Result.Tools) != 5 {
		t.Fatalf("got %d tools, want 5", len(listResp.Result.Tools))
	}
	for _, tool := range listResp.Result.Tools {
		if !tool.Annotations.ReadOnlyHint || tool.Annotations.DestructiveHint || !tool.Annotations.IdempotentHint {
			t.Errorf("tool %q has unsafe annotations: %+v", tool.Name, tool.Annotations)
		}
	}

	// Verify security check preserves unsupported_or_unverified and never fabricates safe.
	if !strings.Contains(lines[5], "unsupported_or_unverified") {
		t.Errorf("expected unsupported_or_unverified in security response: %s", lines[5])
	}

	// Verify unknown tool returns isError: true.
	if !strings.Contains(lines[8], `"isError":true`) {
		t.Errorf("expected isError:true for nonexistent tool: %s", lines[8])
	}

	// Verify unknown method returns JSON-RPC -32601.
	if !strings.Contains(lines[9], `-32601`) {
		t.Errorf("expected -32601 for unknown method: %s", lines[9])
	}
}
