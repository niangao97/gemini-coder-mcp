package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testApp(t *testing.T) (*App, http.Handler, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("GEMINI_CODER_MCP_HOME", home)
	ws := t.TempDir()
	if err := os.WriteFile(filepath.Join(ws, "readme.txt"), []byte("alpha\nbeta\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := New(Options{Workspace: ws, Port: 8765, NoBrowser: true, Lang: "zh"})
	if err != nil {
		t.Fatal(err)
	}
	a.port = 8765
	return a, a.Handler(), ws
}

func localReq(method, path string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, path, body)
	req.Host = "127.0.0.1:8765"
	req.Header.Set("Host", "127.0.0.1:8765")
	return req
}

func TestUIAndLocalAPI(t *testing.T) {
	_, h, ws := testApp(t)

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, localReq(http.MethodGet, "/", nil))
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "gemini-coder-mcp") {
		t.Fatalf("ui status=%d body=%s", rr.Code, rr.Body.String())
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, localReq(http.MethodGet, "/app.js", nil))
	if rr.Code != 200 {
		t.Fatalf("js status=%d", rr.Code)
	}
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, localReq(http.MethodGet, "/favicon.svg", nil))
	if rr.Code != 200 || !strings.Contains(rr.Header().Get("Content-Type"), "svg") {
		t.Fatalf("favicon %d %s", rr.Code, rr.Header().Get("Content-Type"))
	}

	rr = httptest.NewRecorder()
	req := localReq(http.MethodGet, "/api/status", nil)
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("status %d %s", rr.Code, rr.Body.String())
	}

	rr = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/status", nil)
	req.Host = "demo.trycloudflare.com"
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected forbidden for tunneled dashboard, got %d", rr.Code)
	}

	rr = httptest.NewRecorder()
	req = localReq(http.MethodGet, "/api/fs/browse?path="+url.QueryEscape(ws), nil)
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("browse %d %s", rr.Code, rr.Body.String())
	}

	rr = httptest.NewRecorder()
	body := bytes.NewBufferString(`{"path":` + jsonString(ws) + `}`)
	req = localReq(http.MethodPost, "/api/workspace", body)
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("workspace %d %s", rr.Code, rr.Body.String())
	}
}

func TestOAuthPKCEAndMCP(t *testing.T) {
	_, h, _ := testApp(t)

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, localReq(http.MethodGet, "/.well-known/oauth-protected-resource", nil))
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), `"authorization_servers"`) {
		t.Fatalf("prm: %d %s", rr.Code, rr.Body.String())
	}
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, localReq(http.MethodGet, "/.well-known/oauth-protected-resource/mcp", nil))
	if rr.Code != 200 {
		t.Fatalf("prm mcp: %d", rr.Code)
	}
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, localReq(http.MethodGet, "/.well-known/oauth-authorization-server", nil))
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), `"registration_endpoint"`) || !strings.Contains(rr.Body.String(), `"S256"`) {
		t.Fatalf("as metadata: %s", rr.Body.String())
	}

	regBody := `{"client_name":"Gemini","redirect_uris":["http://127.0.0.1:9999/callback"],"token_endpoint_auth_method":"none"}`
	rr = httptest.NewRecorder()
	req := localReq(http.MethodPost, "/oauth/register", strings.NewReader(regBody))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("register %d %s", rr.Code, rr.Body.String())
	}
	var reg map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &reg)
	clientID, _ := reg["client_id"].(string)
	if clientID == "" {
		t.Fatal("missing client_id")
	}

	verifier := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~abcd"
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	authURL := "/oauth/authorize?response_type=code&client_id=" + url.QueryEscape(clientID) +
		"&redirect_uri=" + url.QueryEscape("http://127.0.0.1:9999/callback") +
		"&state=xyz&code_challenge=" + url.QueryEscape(challenge) +
		"&code_challenge_method=S256&scope=mcp"
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, localReq(http.MethodGet, authURL, nil))
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "Gemini") {
		t.Fatalf("consent %d %s", rr.Code, rr.Body.String())
	}

	plain := strings.Replace(authURL, "code_challenge_method=S256", "code_challenge_method=plain", 1)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, localReq(http.MethodGet, plain, nil))
	if rr.Code == 200 {
		t.Fatal("plain PKCE should be rejected")
	}

	form := url.Values{}
	form.Set("response_type", "code")
	form.Set("client_id", clientID)
	form.Set("redirect_uri", "http://127.0.0.1:9999/callback")
	form.Set("state", "xyz")
	form.Set("code_challenge", challenge)
	form.Set("code_challenge_method", "S256")
	form.Set("scope", "mcp")
	form.Set("decision", "approve")
	rr = httptest.NewRecorder()
	req = localReq(http.MethodPost, "/oauth/authorize", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusFound {
		t.Fatalf("approve %d %s", rr.Code, rr.Body.String())
	}
	loc := rr.Header().Get("Location")
	u, err := url.Parse(loc)
	if err != nil {
		t.Fatal(err)
	}
	code := u.Query().Get("code")
	if code == "" || u.Query().Get("state") != "xyz" {
		t.Fatalf("bad redirect %s", loc)
	}

	tokForm := url.Values{}
	tokForm.Set("grant_type", "authorization_code")
	tokForm.Set("code", code)
	tokForm.Set("redirect_uri", "http://127.0.0.1:9999/callback")
	tokForm.Set("client_id", clientID)
	tokForm.Set("code_verifier", verifier)
	rr = httptest.NewRecorder()
	req = localReq(http.MethodPost, "/oauth/token", strings.NewReader(tokForm.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("token %d %s", rr.Code, rr.Body.String())
	}
	var tok map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &tok)
	access, _ := tok["access_token"].(string)
	refresh, _ := tok["refresh_token"].(string)
	if access == "" || refresh == "" {
		t.Fatalf("tokens missing: %v", tok)
	}

	rr = httptest.NewRecorder()
	req = localReq(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
	if !strings.Contains(rr.Header().Get("WWW-Authenticate"), "resource_metadata=") {
		t.Fatalf("missing WWW-Authenticate: %s", rr.Header().Get("WWW-Authenticate"))
	}

	sid, initBody := mcpPOST(t, h, access, "", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`)
	if sid == "" || !strings.Contains(initBody, `"protocolVersion"`) {
		t.Fatalf("initialize failed sid=%s body=%s", sid, initBody)
	}

	rr = httptest.NewRecorder()
	req = mcpReq(access, sid, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusAccepted {
		t.Fatalf("initialized notify %d %s", rr.Code, rr.Body.String())
	}

	_, pingBody := mcpPOST(t, h, access, sid, `{"jsonrpc":"2.0","id":2,"method":"ping"}`)
	if !strings.Contains(pingBody, `"result"`) {
		t.Fatalf("ping %s", pingBody)
	}
	_, listBody := mcpPOST(t, h, access, sid, `{"jsonrpc":"2.0","id":3,"method":"tools/list"}`)
	if !strings.Contains(listBody, `"edit_file"`) || !strings.Contains(listBody, `"run_command"`) {
		t.Fatalf("tools/list %s", listBody)
	}
	_, callBody := mcpPOST(t, h, access, sid, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"read_file","arguments":{"path":"readme.txt"}}}`)
	if !strings.Contains(callBody, "alpha") {
		t.Fatalf("tools/call %s", callBody)
	}

	refForm := url.Values{}
	refForm.Set("grant_type", "refresh_token")
	refForm.Set("refresh_token", refresh)
	refForm.Set("client_id", clientID)
	rr = httptest.NewRecorder()
	req = localReq(http.MethodPost, "/oauth/token", strings.NewReader(refForm.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("refresh %d %s", rr.Code, rr.Body.String())
	}
	var tok2 map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &tok2)
	if tok2["refresh_token"] != refresh {
		t.Fatalf("refresh token rotated: %v", tok2["refresh_token"])
	}
}

func TestPauseMCP(t *testing.T) {
	_, h, _ := testApp(t)
	access := issueToken(t, h)
	sid, _ := mcpPOST(t, h, access, "", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`)

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, localReq(http.MethodPost, "/api/pause", nil))
	if rr.Code != 200 {
		t.Fatal(rr.Body.String())
	}
	_, body := mcpPOST(t, h, access, sid, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"workspace_info","arguments":{}}}`)
	if !strings.Contains(body, "Paused by user") {
		t.Fatalf("expected pause error, got %s", body)
	}
}

func mcpReq(access, sid, payload string) *http.Request {
	req := localReq(http.MethodPost, "/mcp", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+access)
	req.Header.Set("MCP-Protocol-Version", "2025-03-26")
	if sid != "" {
		req.Header.Set("Mcp-Session-Id", sid)
	}
	return req
}

func mcpPOST(t *testing.T, h http.Handler, access, sid, payload string) (string, string) {
	t.Helper()
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, mcpReq(access, sid, payload))
	if rr.Code != 200 {
		t.Fatalf("mcp %d %s", rr.Code, rr.Body.String())
	}
	return rr.Header().Get("Mcp-Session-Id"), rr.Body.String()
}

func issueToken(t *testing.T, h http.Handler) string {
	t.Helper()
	rr := httptest.NewRecorder()
	req := localReq(http.MethodPost, "/oauth/register", strings.NewReader(`{"client_name":"t","redirect_uris":["http://127.0.0.1:9/cb"],"token_endpoint_auth_method":"none"}`))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rr, req)
	var reg map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &reg)
	clientID := reg["client_id"].(string)
	verifier := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~abcd"
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	form := url.Values{}
	form.Set("response_type", "code")
	form.Set("client_id", clientID)
	form.Set("redirect_uri", "http://127.0.0.1:9/cb")
	form.Set("code_challenge", challenge)
	form.Set("code_challenge_method", "S256")
	form.Set("decision", "approve")
	rr = httptest.NewRecorder()
	req = localReq(http.MethodPost, "/oauth/authorize", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(rr, req)
	loc, _ := url.Parse(rr.Header().Get("Location"))
	tokForm := url.Values{}
	tokForm.Set("grant_type", "authorization_code")
	tokForm.Set("code", loc.Query().Get("code"))
	tokForm.Set("redirect_uri", "http://127.0.0.1:9/cb")
	tokForm.Set("client_id", clientID)
	tokForm.Set("code_verifier", verifier)
	rr = httptest.NewRecorder()
	req = localReq(http.MethodPost, "/oauth/token", strings.NewReader(tokForm.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(rr, req)
	var tok map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &tok)
	access, _ := tok["access_token"].(string)
	if access == "" {
		t.Fatalf("no access token: %s", rr.Body.String())
	}
	return access
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
