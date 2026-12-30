package mcp

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/niangao97/gemini-coder-mcp/internal/activity"
	"github.com/niangao97/gemini-coder-mcp/internal/tools"
	"github.com/niangao97/gemini-coder-mcp/internal/version"
)

const (
	Protocol20241105 = "2024-11-05"
	Protocol20250326 = "2025-03-26"
	Protocol20250618 = "2025-06-18"
	LatestProtocol   = Protocol20250326
)

type session struct {
	ID              string
	ProtocolVersion string
	Initialized     bool
	CreatedAt       time.Time
}

type Server struct {
	tools    *tools.Registry
	activity *activity.Hub
	mu       sync.Mutex
	sessions map[string]*session
}

func New(reg *tools.Registry, hub *activity.Hub) *Server {
	return &Server{tools: reg, activity: hub, sessions: map[string]*session{}}
}

type rpcReq struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcErr struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResp struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcErr         `json:"error,omitempty"`
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, Mcp-Session-Id, MCP-Protocol-Version")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Expose-Headers", "Mcp-Session-Id, MCP-Protocol-Version")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	switch r.Method {
	case http.MethodGet:
		s.handleGET(w, r)
	case http.MethodDelete:
		s.handleDELETE(w, r)
	case http.MethodPost:
		s.handlePOST(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleGET(w http.ResponseWriter, r *http.Request) {
	accept := r.Header.Get("Accept")
	if !strings.Contains(accept, "text/event-stream") && accept != "" && !strings.Contains(accept, "*/*") {
		http.Error(w, "GET requires Accept: text/event-stream", http.StatusNotAcceptable)
		return
	}
	sid := r.Header.Get("Mcp-Session-Id")
	if sid != "" && !s.hasSession(sid) {
		http.Error(w, "session not found", http.StatusNotFound)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	if sid != "" {
		w.Header().Set("Mcp-Session-Id", sid)
	}
	fmt.Fprintf(w, ": connected\n\n")
	flusher.Flush()
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			fmt.Fprintf(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

func (s *Server) handleDELETE(w http.ResponseWriter, r *http.Request) {
	sid := r.Header.Get("Mcp-Session-Id")
	if sid == "" {
		http.Error(w, "missing Mcp-Session-Id", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	_, ok := s.sessions[sid]
	if ok {
		delete(s.sessions, sid)
	}
	s.mu.Unlock()
	if !ok {
		http.Error(w, "session not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handlePOST(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		http.Error(w, "read error", http.StatusBadRequest)
		return
	}
	trim := strings.TrimSpace(string(body))
	if trim == "" {
		http.Error(w, "empty body", http.StatusBadRequest)
		return
	}

	if strings.HasPrefix(trim, "[") {
		s.handleBatch(w, r, body)
		return
	}
	var req rpcReq
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, rpcResp{JSONRPC: "2.0", Error: &rpcErr{Code: -32700, Message: "parse error"}})
		return
	}
	s.dispatchOne(w, r, req, false)
}

func (s *Server) handleBatch(w http.ResponseWriter, r *http.Request, body []byte) {
	var reqs []rpcReq
	if err := json.Unmarshal(body, &reqs); err != nil {
		writeJSON(w, http.StatusBadRequest, rpcResp{JSONRPC: "2.0", Error: &rpcErr{Code: -32700, Message: "parse error"}})
		return
	}
	onlyNotes := true
	for _, req := range reqs {
		if len(req.ID) > 0 && string(req.ID) != "null" {
			onlyNotes = false
			break
		}
	}
	if onlyNotes {
		for _, req := range reqs {
			s.handleNotification(req)
		}
		w.WriteHeader(http.StatusAccepted)
		return
	}
	var out []rpcResp
	for _, req := range reqs {
		if len(req.ID) == 0 || string(req.ID) == "null" {
			s.handleNotification(req)
			continue
		}
		out = append(out, s.call(r, req))
	}
	s.writeRPC(w, r, http.StatusOK, out, "")
}

func (s *Server) dispatchOne(w http.ResponseWriter, r *http.Request, req rpcReq, _ bool) {
	if req.JSONRPC != "" && req.JSONRPC != "2.0" {
		writeJSON(w, http.StatusOK, rpcResp{JSONRPC: "2.0", ID: req.ID, Error: &rpcErr{Code: -32600, Message: "invalid jsonrpc version"}})
		return
	}
	isNotification := len(req.ID) == 0 || string(req.ID) == "null"
	if isNotification {
		if req.Method != "initialize" {
			sid := r.Header.Get("Mcp-Session-Id")
			if sid != "" && !s.hasSession(sid) {
				http.Error(w, "session not found", http.StatusNotFound)
				return
			}
		}
		s.handleNotification(req)
		w.WriteHeader(http.StatusAccepted)
		return
	}

	if req.Method != "initialize" {
		sid := r.Header.Get("Mcp-Session-Id")
		if sid == "" {
			http.Error(w, "missing Mcp-Session-Id", http.StatusBadRequest)
			return
		}
		if !s.hasSession(sid) {
			http.Error(w, "session not found", http.StatusNotFound)
			return
		}
		if ver := r.Header.Get("MCP-Protocol-Version"); ver != "" && !supportedProtocol(ver) {
			http.Error(w, "unsupported MCP-Protocol-Version", http.StatusBadRequest)
			return
		}
	}

	resp := s.call(r, req)
	sid := ""
	if req.Method == "initialize" && resp.Error == nil {
		sid = s.createSession(negotiatedVersion(req.Params))
	} else {
		sid = r.Header.Get("Mcp-Session-Id")
	}
	s.writeRPC(w, r, http.StatusOK, resp, sid)
}

func (s *Server) handleNotification(req rpcReq) {
	if req.Method == "notifications/initialized" {
		// session marked initialized lazily; nothing else required
	}
}

func (s *Server) call(r *http.Request, req rpcReq) rpcResp {
	resp := rpcResp{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		ver := negotiatedVersion(req.Params)
		resp.Result = map[string]any{
			"protocolVersion": ver,
			"capabilities": map[string]any{
				"tools": map[string]any{},
			},
			"serverInfo": map[string]any{
				"name":    version.Name,
				"version": version.Version,
			},
			"instructions": "You are connected to a local coding workspace via gemini-coder-mcp. Inspect the repo first, propose a short plan, make minimal edits, run tests, and fix failures. Stay inside the workspace. Risky shell commands wait for the user to approve them in the local dashboard.",
		}
	case "ping":
		resp.Result = map[string]any{}
	case "tools/list":
		resp.Result = map[string]any{"tools": tools.Definitions()}
	case "tools/call":
		resp.Result = s.callTool(r, req.Params)
	case "notifications/initialized":
		resp.Result = map[string]any{}
	default:
		resp.Error = &rpcErr{Code: -32601, Message: "method not found: " + req.Method}
	}
	return resp
}

func (s *Server) callTool(r *http.Request, params json.RawMessage) map[string]any {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	_ = json.Unmarshal(params, &p)
	if p.Arguments == nil {
		p.Arguments = json.RawMessage(`{}`)
	}
	start := time.Now()
	s.activity.Publish(activity.Event{
		Kind:   "tool_call",
		Tool:   p.Name,
		Status: "running",
		Args:   p.Arguments,
	})
	res := s.tools.Call(r.Context(), p.Name, p.Arguments)
	status := "ok"
	if res.IsError {
		status = "error"
	}
	s.activity.Publish(activity.Event{
		Kind:     "tool_result",
		Tool:     p.Name,
		Status:   status,
		Duration: time.Since(start).Milliseconds(),
		Detail:   truncate(res.Text, 2000),
	})
	return map[string]any{
		"content": []map[string]any{
			{"type": "text", "text": res.Text},
		},
		"isError": res.IsError,
	}
}

func (s *Server) writeRPC(w http.ResponseWriter, r *http.Request, status int, payload any, sid string) {
	if sid != "" {
		w.Header().Set("Mcp-Session-Id", sid)
	}
	if ver := r.Header.Get("MCP-Protocol-Version"); ver != "" {
		w.Header().Set("MCP-Protocol-Version", ver)
	} else {
		w.Header().Set("MCP-Protocol-Version", LatestProtocol)
	}
	accept := r.Header.Get("Accept")
	wantSSE := strings.Contains(accept, "text/event-stream") && !strings.Contains(accept, "application/json")
	data, _ := json.Marshal(payload)
	if wantSSE {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(status)
		fmt.Fprintf(w, "event: message\ndata: %s\n\n", data)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) createSession(ver string) string {
	id := randomID()
	s.mu.Lock()
	s.sessions[id] = &session{ID: id, ProtocolVersion: ver, CreatedAt: time.Now()}
	s.mu.Unlock()
	return id
}

func (s *Server) hasSession(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.sessions[id]
	return ok
}

func negotiatedVersion(params json.RawMessage) string {
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	_ = json.Unmarshal(params, &p)
	if supportedProtocol(p.ProtocolVersion) {
		return p.ProtocolVersion
	}
	return LatestProtocol
}

func supportedProtocol(v string) bool {
	switch v {
	case Protocol20241105, Protocol20250326, Protocol20250618:
		return true
	default:
		return false
	}
}

func randomID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
