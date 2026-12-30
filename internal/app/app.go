package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/niangao97/gemini-coder-mcp/internal/activity"
	"github.com/niangao97/gemini-coder-mcp/internal/approval"
	"github.com/niangao97/gemini-coder-mcp/internal/browser"
	"github.com/niangao97/gemini-coder-mcp/internal/config"
	"github.com/niangao97/gemini-coder-mcp/internal/mcp"
	"github.com/niangao97/gemini-coder-mcp/internal/oauth"
	"github.com/niangao97/gemini-coder-mcp/internal/snapshot"
	"github.com/niangao97/gemini-coder-mcp/internal/tools"
	"github.com/niangao97/gemini-coder-mcp/internal/tunnel"
	"github.com/niangao97/gemini-coder-mcp/internal/version"
	"github.com/niangao97/gemini-coder-mcp/web"
)

type Options struct {
	Workspace string
	Port      int
	NoBrowser bool
	Lang      string
}

type App struct {
	cfg     *config.Store
	snaps   *snapshot.Store
	gate    *approval.Gate
	hub     *activity.Hub
	tools   *tools.Registry
	mcp     *mcp.Server
	oauth   *oauth.Server
	tunnels *tunnel.Manager
	home    string
	port    int
	opts    Options
}

func New(opts Options) (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	if opts.Lang == "zh" || opts.Lang == "en" {
		_ = cfg.Update(func(c *config.Config) { c.Lang = opts.Lang })
	}
	if opts.Workspace != "" {
		abs, err := filepath.Abs(opts.Workspace)
		if err != nil {
			return nil, err
		}
		_ = cfg.Update(func(c *config.Config) { c.Workspace = abs })
	}
	home, err := config.HomeDir()
	if err != nil {
		return nil, err
	}
	snaps, err := snapshot.New(filepath.Join(home, "snapshots"))
	if err != nil {
		return nil, err
	}
	hub := activity.New()
	gate := approval.New(cfg.Get().ApprovalMode)
	reg := tools.New(cfg, snaps, gate)
	a := &App{
		cfg:     cfg,
		snaps:   snaps,
		gate:    gate,
		hub:     hub,
		tools:   reg,
		mcp:     mcp.New(reg, hub),
		oauth:   oauth.New(cfg),
		tunnels: tunnel.New(home),
		home:    home,
		opts:    opts,
	}
	gate.SetNotify(func() {
		hub.Publish(activity.Event{Kind: "approval", Status: "update", Message: "approval state changed"})
	})
	reg.SetOnChange(func() {
		hub.Publish(activity.Event{Kind: "change", Status: "update", Message: "workspace files changed"})
	})
	return a, nil
}

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/.well-known/oauth-protected-resource", a.oauth.HandleProtectedResource)
	mux.HandleFunc("/.well-known/oauth-protected-resource/mcp", a.oauth.HandleProtectedResource)
	mux.HandleFunc("/.well-known/oauth-authorization-server", a.oauth.HandleAuthServerMetadata)
	mux.HandleFunc("/.well-known/openid-configuration", a.oauth.HandleAuthServerMetadata)
	mux.HandleFunc("/oauth/register", a.oauth.HandleRegister)
	mux.HandleFunc("/oauth/authorize", a.oauth.HandleAuthorize)
	mux.HandleFunc("/oauth/token", a.oauth.HandleToken)
	mux.HandleFunc("/oauth/revoke", a.oauth.HandleRevoke)
	mux.Handle("/mcp", a.oauth.Middleware(a.mcp))
	mux.Handle("/mcp/", a.oauth.Middleware(a.mcp))

	mux.HandleFunc("/api/", a.localOnly(a.handleAPI))
	mux.HandleFunc("/", a.handleIndex)
	return mux
}

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/", "/index.html", "/app.css", "/app.js", "/favicon.svg":
	case "/favicon.ico":
		http.Redirect(w, r, "/favicon.svg", http.StatusFound)
		return
	default:
		http.NotFound(w, r)
		return
	}
	if !isLocalRequest(r) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, publicLanding(a.port))
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" {
		path = "index.html"
	}
	data, err := fs.ReadFile(web.FS, path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	switch {
	case strings.HasSuffix(path, ".css"):
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case strings.HasSuffix(path, ".js"):
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	case strings.HasSuffix(path, ".svg"):
		w.Header().Set("Content-Type", "image/svg+xml")
	default:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	}
	_, _ = w.Write(data)
}

func (a *App) localOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !isLocalRequest(r) {
			http.Error(w, "local dashboard API is only available on localhost", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func isLocalRequest(r *http.Request) bool {
	if xfh := r.Header.Get("X-Forwarded-Host"); xfh != "" && !oauth.IsLoopbackHost(xfh) {
		return false
	}
	return oauth.IsLoopbackHost(r.Host)
}

func (a *App) handleAPI(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/")
	switch {
	case path == "status" && r.Method == http.MethodGet:
		a.writeStatus(w)
	case path == "config" && r.Method == http.MethodGet:
		writeJSON(w, a.publicConfig())
	case path == "config" && r.Method == http.MethodPost:
		a.updateConfig(w, r)
	case path == "workspace" && r.Method == http.MethodPost:
		a.setWorkspace(w, r)
	case path == "pause" && r.Method == http.MethodPost:
		a.gate.Pause()
		a.hub.Publish(activity.Event{Kind: "pause", Status: "paused", Message: "Paused by user"})
		writeJSON(w, map[string]any{"paused": true})
	case path == "resume" && r.Method == http.MethodPost:
		a.gate.Resume()
		a.hub.Publish(activity.Event{Kind: "pause", Status: "running", Message: "Resumed"})
		writeJSON(w, map[string]any{"paused": false})
	case path == "fs/browse" && r.Method == http.MethodGet:
		a.browse(w, r)
	case path == "activity" && r.Method == http.MethodGet:
		writeJSON(w, a.hub.Recent())
	case path == "events" && r.Method == http.MethodGet:
		a.sse(w, r)
	case path == "changes" && r.Method == http.MethodGet:
		writeJSON(w, a.snaps.List())
	case strings.HasPrefix(path, "changes/") && strings.HasSuffix(path, "/rollback") && r.Method == http.MethodPost:
		id := strings.TrimSuffix(strings.TrimPrefix(path, "changes/"), "/rollback")
		ch, err := a.snaps.Rollback(id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		a.hub.Publish(activity.Event{Kind: "rollback", Status: "ok", Message: ch.Path})
		writeJSON(w, ch)
	case path == "approvals" && r.Method == http.MethodGet:
		writeJSON(w, a.gate.Pending())
	case strings.HasPrefix(path, "approvals/") && r.Method == http.MethodPost:
		parts := strings.Split(strings.TrimPrefix(path, "approvals/"), "/")
		if len(parts) != 2 {
			http.NotFound(w, r)
			return
		}
		allow := parts[1] == "allow"
		if parts[1] != "allow" && parts[1] != "deny" {
			http.NotFound(w, r)
			return
		}
		if err := a.gate.Decide(parts[0], allow); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	case path == "tunnel/start" && r.Method == http.MethodPost:
		a.startTunnel(w, r)
	case path == "tunnel/stop" && r.Method == http.MethodPost:
		a.tunnels.Stop()
		writeJSON(w, a.tunnels.Snapshot())
	case path == "tunnel/download-cloudflared" && r.Method == http.MethodPost:
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
		defer cancel()
		dest, err := a.tunnels.DownloadCloudflared(ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		writeJSON(w, map[string]any{"path": dest})
	case path == "prompt" && r.Method == http.MethodGet:
		lang := a.cfg.Get().Lang
		if r.URL.Query().Get("lang") == "en" || r.URL.Query().Get("lang") == "zh" {
			lang = r.URL.Query().Get("lang")
		}
		writeJSON(w, map[string]any{"prompt": RecommendedPrompt(lang)})
	default:
		http.NotFound(w, r)
	}
}

func (a *App) writeStatus(w http.ResponseWriter) {
	cfg := a.cfg.Get()
	st := a.tunnels.Snapshot()
	localMCP := fmt.Sprintf("http://127.0.0.1:%d/mcp", a.port)
	mcpURL := localMCP
	if st.MCPURL != "" {
		mcpURL = st.MCPURL
	}
	writeJSON(w, map[string]any{
		"version":   version.Version,
		"name":      version.Name,
		"port":      a.port,
		"lang":      cfg.Lang,
		"workspace": cfg.Workspace,
		"paused":    a.gate.Paused(),
		"approval":  cfg.ApprovalMode,
		"local_url": fmt.Sprintf("http://127.0.0.1:%d", a.port),
		"local_mcp": localMCP,
		"mcp_url":   mcpURL,
		"tunnel":    st,
		"pending":   a.gate.Pending(),
		"os":        runtime.GOOS,
		"arch":      runtime.GOARCH,
	})
}

func (a *App) publicConfig() map[string]any {
	c := a.cfg.Get()
	return map[string]any{
		"workspace":               c.Workspace,
		"port":                    c.Port,
		"lang":                    c.Lang,
		"approval_mode":           c.ApprovalMode,
		"command_timeout_seconds": c.CommandTimeout,
		"tunnel": map[string]any{
			"mode":            c.Tunnel.Mode,
			"named_hostname":  c.Tunnel.NamedHostname,
			"custom_url":      c.Tunnel.CustomURL,
			"has_named_token": c.Tunnel.NamedToken != "",
		},
	}
}

func (a *App) updateConfig(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Lang           *string `json:"lang"`
		ApprovalMode   *string `json:"approval_mode"`
		CommandTimeout *int    `json:"command_timeout_seconds"`
		TunnelMode     *string `json:"tunnel_mode"`
		NamedToken     *string `json:"named_token"`
		NamedHostname  *string `json:"named_hostname"`
		CustomURL      *string `json:"custom_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err := a.cfg.Update(func(c *config.Config) {
		if req.Lang != nil {
			c.Lang = *req.Lang
		}
		if req.ApprovalMode != nil {
			c.ApprovalMode = *req.ApprovalMode
		}
		if req.CommandTimeout != nil {
			c.CommandTimeout = *req.CommandTimeout
		}
		if req.TunnelMode != nil {
			c.Tunnel.Mode = *req.TunnelMode
		}
		if req.NamedToken != nil && *req.NamedToken != "" {
			c.Tunnel.NamedToken = *req.NamedToken
		}
		if req.NamedHostname != nil {
			c.Tunnel.NamedHostname = *req.NamedHostname
		}
		if req.CustomURL != nil {
			c.Tunnel.CustomURL = *req.CustomURL
		}
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.gate.SetMode(a.cfg.Get().ApprovalMode)
	writeJSON(w, a.publicConfig())
}

func (a *App) setWorkspace(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	abs, err := filepath.Abs(req.Path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		http.Error(w, "workspace must be an existing directory", http.StatusBadRequest)
		return
	}
	if err := a.cfg.Update(func(c *config.Config) { c.Workspace = abs }); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{"workspace": abs})
}

func (a *App) browse(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("path")
	type entry struct {
		Name  string `json:"name"`
		Path  string `json:"path"`
		IsDir bool   `json:"is_dir"`
	}
	if p == "" {
		if runtime.GOOS == "windows" {
			var entries []entry
			for _, d := range "ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
				root := string(d) + `:\`
				if _, err := os.Stat(root); err == nil {
					entries = append(entries, entry{Name: root, Path: root, IsDir: true})
				}
			}
			writeJSON(w, map[string]any{"path": "", "parent": "", "entries": entries})
			return
		}
		p = string(os.PathSeparator)
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		http.Error(w, "not a directory", http.StatusBadRequest)
		return
	}
	dirents, err := os.ReadDir(abs)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	entries := []entry{}
	for _, e := range dirents {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		entries = append(entries, entry{Name: name, Path: filepath.Join(abs, name), IsDir: true})
	}
	parent := filepath.Dir(abs)
	if parent == abs {
		parent = ""
	}
	writeJSON(w, map[string]any{"path": abs, "parent": parent, "entries": entries})
}

func (a *App) startTunnel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode          string `json:"mode"`
		NamedToken    string `json:"named_token"`
		NamedHostname string `json:"named_hostname"`
		CustomURL     string `json:"custom_url"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	_ = a.cfg.Update(func(c *config.Config) {
		if req.Mode != "" {
			c.Tunnel.Mode = req.Mode
		}
		if req.NamedToken != "" {
			c.Tunnel.NamedToken = req.NamedToken
		}
		if req.NamedHostname != "" {
			c.Tunnel.NamedHostname = req.NamedHostname
		}
		if req.CustomURL != "" {
			c.Tunnel.CustomURL = req.CustomURL
		}
	})
	local := fmt.Sprintf("http://127.0.0.1:%d", a.port)
	if err := a.tunnels.Start(a.cfg.Get(), local); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, a.tunnels.Snapshot())
}

func (a *App) sse(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "stream unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	ch, cancel := a.hub.Subscribe()
	defer cancel()
	fmt.Fprintf(w, "event: hello\ndata: {\"ok\":true}\n\n")
	flusher.Flush()
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case ev, ok := <-ch:
			if !ok {
				return
			}
			b, _ := json.Marshal(ev)
			fmt.Fprintf(w, "event: activity\ndata: %s\n\n", b)
			flusher.Flush()
		case <-ticker.C:
			fmt.Fprintf(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

func (a *App) ListenAndServe() error {
	want := a.opts.Port
	if want <= 0 {
		want = a.cfg.Get().Port
	}
	if want <= 0 {
		want = 8765
	}
	ln, port, err := listenFallback(want)
	if err != nil {
		return err
	}
	a.port = port
	_ = a.cfg.Update(func(c *config.Config) { c.Port = port })
	local := fmt.Sprintf("http://127.0.0.1:%d", port)
	a.tunnels.SetLocalBase(local)
	fmt.Printf("%s %s\n", version.Name, version.Version)
	fmt.Printf("dashboard: %s\n", local)
	fmt.Printf("mcp:       %s/mcp\n", local)
	if !a.opts.NoBrowser {
		go func() {
			time.Sleep(250 * time.Millisecond)
			_ = browser.Open(local)
		}()
	}
	srv := &http.Server{Handler: a.Handler(), ReadHeaderTimeout: 10 * time.Second}
	return srv.Serve(ln)
}

func listenFallback(start int) (net.Listener, int, error) {
	var last error
	for p := start; p < start+30; p++ {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
		if err == nil {
			return ln, p, nil
		}
		last = err
	}
	return nil, 0, fmt.Errorf("no free port near %d: %v", start, last)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func publicLanding(port int) string {
	return fmt.Sprintf(`<!doctype html><html><head><meta charset="utf-8"><title>gemini-coder-mcp</title>
<style>body{font-family:sans-serif;max-width:640px;margin:12vh auto;padding:0 20px;color:#1c1917}code{background:#f5f5f4;padding:2px 6px;border-radius:6px}</style>
</head><body>
<h1>gemini-coder-mcp</h1>
<p>This public URL exposes the MCP endpoint and OAuth pages for Gemini. The local dashboard is only available on this computer at <code>http://127.0.0.1:%d</code>.</p>
<p>MCP: <code>/mcp</code></p>
</body></html>`, port)
}

func RecommendedPrompt(lang string) string {
	if lang == "en" {
		return `You are a local coding agent working inside the user's selected workspace through gemini-coder-mcp tools.

Follow this Antigravity-style workflow:
1. Inspect first: call workspace_info, list_dir, search_code, and read_file to understand the repo before editing.
2. Propose a short plan (3-6 steps), then implement it.
3. Make minimal edits. Prefer edit_file over rewriting whole files.
4. After changes, run the relevant tests or build with run_command.
5. If tests fail, read the error, fix the cause, and retry until they pass or you can clearly explain the blocker.
6. Never attempt to read or write outside the workspace. Risky commands wait for the user to Allow or Deny in the local dashboard.
7. Finish with a concise summary of changes and verification.`
	}
	return `你是一个通过 gemini-coder-mcp 工具在用户所选本地工作区中工作的编程助手。

请按 Antigravity 风格执行：
1. 先检查：调用 workspace_info、list_dir、search_code、read_file，弄清仓库结构后再改代码。
2. 提出一个简短计划（3-6 步），然后开始实现。
3. 做最小必要修改，优先使用 edit_file，避免无必要的整文件重写。
4. 修改后用 run_command 运行相关测试或构建。
5. 如果测试失败，阅读错误、修复原因并重试，直到通过或能明确说明阻塞原因。
6. 不要读取或写入工作区以外的路径。危险命令会等待用户在本地面板点击允许或拒绝。
7. 完成后用简洁中文总结改动与验证结果。`
}

func Doctor() error {
	home, err := config.HomeDir()
	if err != nil {
		return err
	}
	fmt.Printf("gemini-coder-mcp %s\n", version.Version)
	fmt.Printf("os/arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("home:    %s\n", home)
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("config:  ERROR %v\n", err)
	} else {
		c := cfg.Get()
		fmt.Printf("config:  %s\n", cfg.Path())
		fmt.Printf("workspace: %s\n", empty(c.Workspace, "(not set)"))
		fmt.Printf("lang:    %s\n", c.Lang)
		fmt.Printf("approval:%s\n", c.ApprovalMode)
	}
	checkBin("git")
	checkBin("rg")
	name := "cloudflared"
	if runtime.GOOS == "windows" {
		name = "cloudflared.exe"
	}
	local := filepath.Join(home, "bin", name)
	if _, err := os.Stat(local); err == nil {
		fmt.Printf("cloudflared: %s\n", local)
	} else {
		checkBin("cloudflared")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:8765")
	if err != nil {
		fmt.Printf("port 8765: busy (%v)\n", err)
	} else {
		_ = ln.Close()
		fmt.Printf("port 8765: free\n")
	}
	return nil
}

func checkBin(name string) {
	if p, err := exec.LookPath(name); err == nil {
		fmt.Printf("%s: %s\n", name, p)
	} else {
		fmt.Printf("%s: not found\n", name)
	}
}

func empty(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}
