package approval

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/niangao97/gemini-coder-mcp/internal/config"
	"github.com/niangao97/gemini-coder-mcp/internal/danger"
)

const waitTimeout = 3 * time.Minute

type Request struct {
	ID        string    `json:"id"`
	Command   string    `json:"command"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
	Status    string    `json:"status"`
}

type pending struct {
	req    Request
	result chan bool
}

type Gate struct {
	mu      sync.Mutex
	paused  bool
	mode    string
	pending map[string]*pending
	notify  func()
	running map[int]context.CancelFunc
	runSeq  int
}

func New(mode string) *Gate {
	if mode == "" {
		mode = config.ApprovalRisky
	}
	return &Gate{
		mode:    mode,
		pending: map[string]*pending{},
		running: map[int]context.CancelFunc{},
	}
}

func (g *Gate) SetNotify(fn func()) {
	g.mu.Lock()
	g.notify = fn
	g.mu.Unlock()
}

func (g *Gate) SetMode(mode string) {
	g.mu.Lock()
	g.mode = mode
	g.mu.Unlock()
}

func (g *Gate) Mode() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.mode
}

func (g *Gate) Pause() {
	g.mu.Lock()
	g.paused = true
	for _, p := range g.pending {
		select {
		case p.result <- false:
		default:
		}
		p.req.Status = "denied"
	}
	g.pending = map[string]*pending{}
	for _, cancel := range g.running {
		cancel()
	}
	notify := g.notify
	g.mu.Unlock()
	if notify != nil {
		notify()
	}
}

func (g *Gate) Resume() {
	g.mu.Lock()
	g.paused = false
	notify := g.notify
	g.mu.Unlock()
	if notify != nil {
		notify()
	}
}

func (g *Gate) Paused() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.paused
}

func (g *Gate) CheckPaused() error {
	if g.Paused() {
		return fmt.Errorf("Paused by user")
	}
	return nil
}

func (g *Gate) Pending() []Request {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]Request, 0, len(g.pending))
	for _, p := range g.pending {
		out = append(out, p.req)
	}
	return out
}

func (g *Gate) Decide(id string, allow bool) error {
	g.mu.Lock()
	p, ok := g.pending[id]
	if !ok {
		g.mu.Unlock()
		return fmt.Errorf("approval request not found")
	}
	delete(g.pending, id)
	if allow {
		p.req.Status = "allowed"
	} else {
		p.req.Status = "denied"
	}
	notify := g.notify
	g.mu.Unlock()
	p.result <- allow
	if notify != nil {
		notify()
	}
	return nil
}

// AwaitCommand applies pause + approval policy. Returns a context that is
// cancelled if the user hits Pause while the command is running.
func (g *Gate) AwaitCommand(ctx context.Context, command string) (context.Context, context.CancelFunc, error) {
	if err := g.CheckPaused(); err != nil {
		return nil, nil, err
	}
	g.mu.Lock()
	mode := g.mode
	g.mu.Unlock()

	risky, _ := danger.Match(command)
	need := mode == config.ApprovalAll || (mode == config.ApprovalRisky && risky)
	if need {
		reason := "every command requires approval"
		if risky {
			reason = "potentially dangerous command"
		}
		if err := g.wait(ctx, command, reason); err != nil {
			return nil, nil, err
		}
	}

	runCtx, cancel := context.WithCancel(ctx)
	g.mu.Lock()
	if g.paused {
		g.mu.Unlock()
		cancel()
		return nil, nil, fmt.Errorf("Paused by user")
	}
	g.runSeq++
	id := g.runSeq
	g.running[id] = cancel
	g.mu.Unlock()

	return runCtx, func() {
		cancel()
		g.mu.Lock()
		delete(g.running, id)
		g.mu.Unlock()
	}, nil
}

func (g *Gate) wait(ctx context.Context, command, reason string) error {
	id, err := randomID()
	if err != nil {
		return err
	}
	p := &pending{
		req: Request{
			ID:        id,
			Command:   command,
			Reason:    reason,
			CreatedAt: time.Now().UTC(),
			Status:    "pending",
		},
		result: make(chan bool, 1),
	}
	g.mu.Lock()
	if g.paused {
		g.mu.Unlock()
		return fmt.Errorf("Paused by user")
	}
	g.pending[id] = p
	notify := g.notify
	g.mu.Unlock()
	if notify != nil {
		notify()
	}

	timer := time.NewTimer(waitTimeout)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		g.drop(id)
		return ctx.Err()
	case <-timer.C:
		g.drop(id)
		return fmt.Errorf("command approval timed out")
	case allow := <-p.result:
		if g.Paused() {
			return fmt.Errorf("Paused by user")
		}
		if !allow {
			return fmt.Errorf("Command denied by user")
		}
		return nil
	}
}

func (g *Gate) drop(id string) {
	g.mu.Lock()
	delete(g.pending, id)
	notify := g.notify
	g.mu.Unlock()
	if notify != nil {
		notify()
	}
}

func randomID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
