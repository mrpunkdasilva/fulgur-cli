package mcp

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMCPStdioLifecycleAndTools(t *testing.T) {
	proj := filepath.Join(t.TempDir(), "acme")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}

	requests := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"opala_new_adr","arguments":{"project":"` + filepath.ToSlash(proj) + `","title":"Use SQLite"}}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	srv := NewServer("")
	if err := srv.ServeStdio(strings.NewReader(requests), &out); err != nil {
		t.Fatalf("ServeStdio failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 JSON-RPC responses (notification ignored), got %d: %s", len(lines), out.String())
	}

	var listResp struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[1]), &listResp); err != nil {
		t.Fatalf("unmarshal tools/list failed: %v", err)
	}
	if len(listResp.Result.Tools) != 14 {
		t.Fatalf("expected 14 MCP tools, got %d", len(listResp.Result.Tools))
	}

	if _, err := os.Stat(filepath.Join(proj, "spec", "architecture", "adr-001-use-sqlite.md")); err != nil {
		t.Fatalf("expected ADR created via MCP tool: %v", err)
	}
}
