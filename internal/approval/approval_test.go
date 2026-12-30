package approval

import (
	"context"
	"testing"
	"time"

	"github.com/niangao97/gemini-coder-mcp/internal/config"
)

func TestRiskyCommandWaitsForAllow(t *testing.T) {
	g := New(config.ApprovalRisky)
	done := make(chan error, 1)
	go func() {
		_, cancel, err := g.AwaitCommand(context.Background(), "rm -rf /tmp/demo")
		if cancel != nil {
			cancel()
		}
		done <- err
	}()
	deadline := time.Now().Add(2 * time.Second)
	var id string
	for time.Now().Before(deadline) {
		p := g.Pending()
		if len(p) == 1 {
			id = p[0].ID
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if id == "" {
		t.Fatal("expected pending approval")
	}
	if err := g.Decide(id, true); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestDenyAndPause(t *testing.T) {
	g := New(config.ApprovalAll)
	done := make(chan error, 1)
	go func() {
		_, cancel, err := g.AwaitCommand(context.Background(), "echo hi")
		if cancel != nil {
			cancel()
		}
		done <- err
	}()
	deadline := time.Now().Add(2 * time.Second)
	var id string
	for time.Now().Before(deadline) {
		p := g.Pending()
		if len(p) == 1 {
			id = p[0].ID
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := g.Decide(id, false); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err == nil {
		t.Fatal("expected deny error")
	}

	g.Pause()
	if err := g.CheckPaused(); err == nil {
		t.Fatal("expected paused")
	}
}
