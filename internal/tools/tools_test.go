package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/niangao97/gemini-coder-mcp/internal/approval"
	"github.com/niangao97/gemini-coder-mcp/internal/config"
	"github.com/niangao97/gemini-coder-mcp/internal/snapshot"
)

func setup(t *testing.T) (*Registry, string, *snapshot.Store) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("GEMINI_CODER_MCP_HOME", home)
	ws := t.TempDir()
	if err := os.WriteFile(filepath.Join(ws, "hello.txt"), []byte("hello world\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.Update(func(c *config.Config) {
		c.Workspace = ws
		c.ApprovalMode = config.ApprovalAuto
	}); err != nil {
		t.Fatal(err)
	}
	snaps, err := snapshot.New(filepath.Join(home, "snapshots"))
	if err != nil {
		t.Fatal(err)
	}
	gate := approval.New(config.ApprovalAuto)
	return New(cfg, snaps, gate), ws, snaps
}

func TestEditWriteRollback(t *testing.T) {
	reg, ws, snaps := setup(t)
	res := reg.Call(context.Background(), "edit_file", json.RawMessage(`{"path":"hello.txt","old_string":"world","new_string":"gopher"}`))
	if res.IsError {
		t.Fatal(res.Text)
	}
	data, _ := os.ReadFile(filepath.Join(ws, "hello.txt"))
	if string(data) != "hello gopher\n" {
		t.Fatalf("got %q", data)
	}
	list := snaps.List()
	if len(list) == 0 {
		t.Fatal("expected snapshot")
	}
	if _, err := snaps.Rollback(list[0].ID); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(filepath.Join(ws, "hello.txt"))
	if string(data) != "hello world\n" {
		t.Fatalf("rollback got %q", data)
	}

	res = reg.Call(context.Background(), "write_file", json.RawMessage(`{"path":"new.txt","content":"created\n"}`))
	if res.IsError {
		t.Fatal(res.Text)
	}
	list = snaps.List()
	if _, err := snaps.Rollback(list[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(ws, "new.txt")); !os.IsNotExist(err) {
		t.Fatal("created file should be removed on rollback")
	}
}

func TestJailBlocksOutsideRead(t *testing.T) {
	reg, _, _ := setup(t)
	res := reg.Call(context.Background(), "read_file", json.RawMessage(`{"path":"../secret.txt"}`))
	if !res.IsError {
		t.Fatal("expected jail error")
	}
}

func TestPauseBlocksTools(t *testing.T) {
	reg, _, _ := setup(t)
	reg.gate.Pause()
	res := reg.Call(context.Background(), "workspace_info", json.RawMessage(`{}`))
	if !res.IsError || res.Text != "Paused by user" {
		t.Fatalf("got %+v", res)
	}
}

func TestSearchAndRead(t *testing.T) {
	reg, _, _ := setup(t)
	res := reg.Call(context.Background(), "read_file", json.RawMessage(`{"path":"hello.txt"}`))
	if res.IsError || res.Text == "" {
		t.Fatal(res.Text)
	}
	res = reg.Call(context.Background(), "search_code", json.RawMessage(`{"query":"hello"}`))
	if res.IsError {
		t.Fatal(res.Text)
	}
}
