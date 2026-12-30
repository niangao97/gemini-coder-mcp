package oauth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/niangao97/gemini-coder-mcp/internal/config"
)

const (
	accessTTL  = time.Hour
	refreshTTL = 365 * 24 * time.Hour
	codeTTL    = 10 * time.Minute
)

var googleRedirectPrefixes = []string{
	"https://oauth-redirect.googleusercontent.com/r/",
	"https://oauth-redirect-sandbox.googleusercontent.com/r/",
	"https://oauth-redirect-test.googleusercontent.com/r/",
	"https://oauth-redirect.googleusercontent.com/a/",
	"https://oauth-redirect-sandbox.googleusercontent.com/a/",
	"https://oauth-redirect-test.googleusercontent.com/a/",
}

type authCode struct {
	Code          string
	ClientID      string
	RedirectURI   string
	Challenge     string
	Method        string
	Scope         string
	ExpiresAt     time.Time
	WorkspaceHint string
}

type Server struct {
	cfg   *config.Store
	mu    sync.Mutex
	codes map[string]authCode
}

func New(cfg *config.Store) *Server {
	return &Server{cfg: cfg, codes: map[string]authCode{}}
}

func PublicBase(r *http.Request) string {
	proto := "http"
	if r.TLS != nil {
		proto = "https"
	}
	if xf := r.Header.Get("X-Forwarded-Proto"); xf != "" {
		proto = strings.TrimSpace(strings.Split(xf, ",")[0])
	}
	host := r.Host
	if xh := r.Header.Get("X-Forwarded-Host"); xh != "" {
		host = strings.TrimSpace(strings.Split(xh, ",")[0])
	}
	return proto + "://" + host
}

func (s *Server) HandleProtectedResource(w http.ResponseWriter, r *http.Request) {
	base := PublicBase(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"resource":                 base + "/mcp",
		"authorization_servers":    []string{base},
		"bearer_methods_supported": []string{"header"},
		"scopes_supported":         []string{"mcp"},
		"resource_name":            "gemini-coder-mcp",
	})
}

func (s *Server) HandleAuthServerMetadata(w http.ResponseWriter, r *http.Request) {
	base := PublicBase(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"issuer":                                base,
		"authorization_endpoint":                base + "/oauth/authorize",
		"token_endpoint":                        base + "/oauth/token",
		"registration_endpoint":                 base + "/oauth/register",
		"revocation_endpoint":                   base + "/oauth/revoke",
		"response_types_supported":              []string{"code"},
		"grant_types_supported":                 []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":      []string{"S256"},
		"token_endpoint_auth_methods_supported": []string{"none", "client_secret_post", "client_secret_basic"},
		"scopes_supported":                      []string{"mcp"},
		"subject_types_supported":               []string{"public"},
	})
}

func (s *Server) HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ClientName              string   `json:"client_name"`
		RedirectURIs            []string `json:"redirect_uris"`
		GrantTypes              []string `json:"grant_types"`
		ResponseTypes           []string `json:"response_types"`
		TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		oauthError(w, http.StatusBadRequest, "invalid_client_metadata", "invalid JSON")
		return
	}
	if len(req.RedirectURIs) == 0 {
		oauthError(w, http.StatusBadRequest, "invalid_redirect_uri", "redirect_uris required")
		return
	}
	for _, u := range req.RedirectURIs {
		if !allowedRedirect(u) {
			oauthError(w, http.StatusBadRequest, "invalid_redirect_uri", "redirect_uri not allowed: "+u)
			return
		}
	}
	if req.TokenEndpointAuthMethod == "" {
		req.TokenEndpointAuthMethod = "none"
	}
	if len(req.GrantTypes) == 0 {
		req.GrantTypes = []string{"authorization_code", "refresh_token"}
	}
	if len(req.ResponseTypes) == 0 {
		req.ResponseTypes = []string{"code"}
	}
	if req.ClientName == "" {
		req.ClientName = "MCP Client"
	}
	id := "gcmcp_" + randomHex(16)
	secret := ""
	if req.TokenEndpointAuthMethod != "none" {
		secret = randomHex(24)
	}
	client := config.OAuthClient{
		ID:                      id,
		Secret:                  secret,
		Name:                    req.ClientName,
		RedirectURIs:            req.RedirectURIs,
		TokenEndpointAuthMethod: req.TokenEndpointAuthMethod,
		GrantTypes:              req.GrantTypes,
		ResponseTypes:           req.ResponseTypes,
		CreatedAt:               time.Now().Unix(),
	}
	if err := s.cfg.Update(func(c *config.Config) {
		c.OAuthClients = append(c.OAuthClients, client)
	}); err != nil {
		oauthError(w, http.StatusInternalServerError, "server_error", err.Error())
		return
	}
	resp := map[string]any{
		"client_id":                  client.ID,
		"client_id_issued_at":        client.CreatedAt,
		"client_name":                client.Name,
		"redirect_uris":              client.RedirectURIs,
		"grant_types":                client.GrantTypes,
		"response_types":             client.ResponseTypes,
		"token_endpoint_auth_method": client.TokenEndpointAuthMethod,
	}
	if secret != "" {
		resp["client_secret"] = secret
		resp["client_secret_expires_at"] = 0
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) HandleAuthorize(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.showConsent(w, r)
	case http.MethodPost:
		s.submitConsent(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) showConsent(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	client, err := s.validateAuthorize(q)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	lang := s.cfg.Get().Lang
	if q.Get("lang") == "en" || q.Get("lang") == "zh" {
		lang = q.Get("lang")
	}
	ws := s.cfg.Get().Workspace
	if ws == "" {
		if lang == "en" {
			ws = "(no workspace selected yet)"
		} else {
			ws = "（尚未选择工作区）"
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(consentHTML(lang, client.Name, ws, q)))
}

func (s *Server) submitConsent(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	q := url.Values{}
	for _, k := range []string{"response_type", "client_id", "redirect_uri", "state", "code_challenge", "code_challenge_method", "scope"} {
		q.Set(k, r.Form.Get(k))
	}
	client, err := s.validateAuthorize(q)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	redirectURI := q.Get("redirect_uri")
	state := q.Get("state")
	if r.Form.Get("decision") != "approve" {
		u, _ := url.Parse(redirectURI)
		qq := u.Query()
		qq.Set("error", "access_denied")
		if state != "" {
			qq.Set("state", state)
		}
		u.RawQuery = qq.Encode()
		http.Redirect(w, r, u.String(), http.StatusFound)
		return
	}
	code := randomHex(24)
	s.mu.Lock()
	s.codes[code] = authCode{
		Code:        code,
		ClientID:    client.ID,
		RedirectURI: redirectURI,
		Challenge:   q.Get("code_challenge"),
		Method:      q.Get("code_challenge_method"),
		Scope:       q.Get("scope"),
		ExpiresAt:   time.Now().Add(codeTTL),
	}
	s.mu.Unlock()
	u, _ := url.Parse(redirectURI)
	qq := u.Query()
	qq.Set("code", code)
	if state != "" {
		qq.Set("state", state)
	}
	u.RawQuery = qq.Encode()
	http.Redirect(w, r, u.String(), http.StatusFound)
}

func (s *Server) validateAuthorize(q url.Values) (*config.OAuthClient, error) {
	if q.Get("response_type") != "code" {
		return nil, fmt.Errorf("response_type must be code")
	}
	client := s.findClient(q.Get("client_id"))
	if client == nil {
		return nil, fmt.Errorf("unknown client_id")
	}
	redirect := q.Get("redirect_uri")
	if !contains(client.RedirectURIs, redirect) {
		return nil, fmt.Errorf("redirect_uri mismatch")
	}
	if q.Get("code_challenge") == "" {
		return nil, fmt.Errorf("code_challenge required")
	}
	method := q.Get("code_challenge_method")
	if method == "" {
		method = "plain"
	}
	if method != "S256" {
		return nil, fmt.Errorf("code_challenge_method must be S256")
	}
	return client, nil
}

func (s *Server) HandleToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		oauthError(w, http.StatusBadRequest, "invalid_request", "invalid form")
		return
	}
	clientID, clientSecret, ok := clientCreds(r)
	if !ok {
		oauthError(w, http.StatusUnauthorized, "invalid_client", "client authentication failed")
		return
	}
	client := s.findClient(clientID)
	if client == nil {
		oauthError(w, http.StatusUnauthorized, "invalid_client", "unknown client")
		return
	}
	if client.TokenEndpointAuthMethod != "none" {
		if subtle.ConstantTimeCompare([]byte(client.Secret), []byte(clientSecret)) != 1 {
			oauthError(w, http.StatusUnauthorized, "invalid_client", "bad client secret")
			return
		}
	}
	switch r.Form.Get("grant_type") {
	case "authorization_code":
		s.exchangeCode(w, r, client)
	case "refresh_token":
		s.refresh(w, r, client)
	default:
		oauthError(w, http.StatusBadRequest, "unsupported_grant_type", "unsupported grant_type")
	}
}

func (s *Server) exchangeCode(w http.ResponseWriter, r *http.Request, client *config.OAuthClient) {
	code := r.Form.Get("code")
	verifier := r.Form.Get("code_verifier")
	redirect := r.Form.Get("redirect_uri")
	s.mu.Lock()
	ac, ok := s.codes[code]
	if ok {
		delete(s.codes, code)
	}
	s.mu.Unlock()
	if !ok || time.Now().After(ac.ExpiresAt) {
		oauthError(w, http.StatusBadRequest, "invalid_grant", "invalid or expired code")
		return
	}
	if ac.ClientID != client.ID || ac.RedirectURI != redirect {
		oauthError(w, http.StatusBadRequest, "invalid_grant", "code mismatch")
		return
	}
	if !verifyPKCE(verifier, ac.Challenge) {
		oauthError(w, http.StatusBadRequest, "invalid_grant", "PKCE verification failed")
		return
	}
	tok := s.issue(client.ID, ac.Scope, "")
	writeJSON(w, http.StatusOK, tokenResponse(tok))
}

func (s *Server) refresh(w http.ResponseWriter, r *http.Request, client *config.OAuthClient) {
	rt := r.Form.Get("refresh_token")
	cfg := s.cfg.Get()
	var found *config.Token
	for i := range cfg.OAuthTokens {
		if cfg.OAuthTokens[i].RefreshToken == rt && cfg.OAuthTokens[i].ClientID == client.ID {
			found = &cfg.OAuthTokens[i]
			break
		}
	}
	if found == nil || time.Now().Unix() > found.RefreshExp {
		oauthError(w, http.StatusBadRequest, "invalid_grant", "invalid refresh_token")
		return
	}
	// Persistent linking: keep the same refresh token and extend expiry.
	tok := s.issue(client.ID, found.Scope, found.RefreshToken)
	writeJSON(w, http.StatusOK, tokenResponse(tok))
}

func (s *Server) HandleRevoke(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_ = r.ParseForm()
	tok := r.Form.Get("token")
	_ = s.cfg.Update(func(c *config.Config) {
		kept := c.OAuthTokens[:0]
		for _, t := range c.OAuthTokens {
			if t.AccessToken != tok && t.RefreshToken != tok {
				kept = append(kept, t)
			}
		}
		c.OAuthTokens = kept
	})
	w.WriteHeader(http.StatusOK)
}

func (s *Server) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			s.unauthorized(w, r)
			return
		}
		token := strings.TrimSpace(auth[7:])
		if !s.validAccess(token) {
			s.unauthorized(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) unauthorized(w http.ResponseWriter, r *http.Request) {
	meta := PublicBase(r) + "/.well-known/oauth-protected-resource"
	w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer realm="mcp", resource_metadata="%s"`, meta))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
}

func (s *Server) validAccess(token string) bool {
	now := time.Now().Unix()
	for _, t := range s.cfg.Get().OAuthTokens {
		if t.AccessToken == token && now <= t.ExpiresAt {
			return true
		}
	}
	return false
}

func (s *Server) issue(clientID, scope, keepRefresh string) config.Token {
	now := time.Now()
	tok := config.Token{
		AccessToken:  randomHex(32),
		RefreshToken: keepRefresh,
		ClientID:     clientID,
		Scope:        scope,
		ExpiresAt:    now.Add(accessTTL).Unix(),
		RefreshExp:   now.Add(refreshTTL).Unix(),
	}
	if tok.RefreshToken == "" {
		tok.RefreshToken = randomHex(32)
	}
	_ = s.cfg.Update(func(c *config.Config) {
		kept := c.OAuthTokens[:0]
		for _, t := range c.OAuthTokens {
			if keepRefresh != "" && t.RefreshToken == keepRefresh {
				continue
			}
			if t.RefreshExp > now.Unix() {
				kept = append(kept, t)
			}
		}
		c.OAuthTokens = append(kept, tok)
	})
	return tok
}

func (s *Server) findClient(id string) *config.OAuthClient {
	for _, c := range s.cfg.Get().OAuthClients {
		if c.ID == id {
			cp := c
			return &cp
		}
	}
	return nil
}

func tokenResponse(t config.Token) map[string]any {
	return map[string]any{
		"access_token":  t.AccessToken,
		"token_type":    "Bearer",
		"expires_in":    int(accessTTL.Seconds()),
		"refresh_token": t.RefreshToken,
		"scope":         t.Scope,
	}
}

func verifyPKCE(verifier, challenge string) bool {
	if verifier == "" || challenge == "" {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	got := base64.RawURLEncoding.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(got), []byte(challenge)) == 1
}

func allowedRedirect(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return false
	}
	for _, p := range googleRedirectPrefixes {
		if strings.HasPrefix(raw, p) {
			return true
		}
	}
	host := u.Hostname()
	if u.Scheme == "http" && (host == "127.0.0.1" || host == "localhost" || host == "::1") {
		return true
	}
	if u.Scheme == "https" {
		return true
	}
	return false
}

func clientCreds(r *http.Request) (id, secret string, ok bool) {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(strings.ToLower(h), "basic ") {
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(h[6:]))
		if err != nil {
			return "", "", false
		}
		parts := strings.SplitN(string(raw), ":", 2)
		if len(parts) != 2 {
			return "", "", false
		}
		id, _ = url.QueryUnescape(parts[0])
		secret, _ = url.QueryUnescape(parts[1])
		return id, secret, id != ""
	}
	id = r.Form.Get("client_id")
	secret = r.Form.Get("client_secret")
	return id, secret, id != ""
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func oauthError(w http.ResponseWriter, status int, code, desc string) {
	writeJSON(w, status, map[string]any{"error": code, "error_description": desc})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func consentHTML(lang, clientName, workspace string, q url.Values) string {
	title, lead, scopeLabel, approve, deny, wsLabel := "授权 Gemini 访问本地编程工作区",
		"Gemini 正在请求通过本机 gemini-coder-mcp 连接器读写你选择的项目文件夹。请确认客户端名称与工作区范围后再批准。",
		"权限范围", "批准", "拒绝", "工作区"
	if lang == "en" {
		title = "Authorize Gemini to access your local workspace"
		lead = "Gemini is requesting access to your selected project folder through the local gemini-coder-mcp connector. Confirm the client name and workspace scope before approving."
		scopeLabel = "Scope"
		approve = "Approve"
		deny = "Deny"
		wsLabel = "Workspace"
	}
	hidden := ""
	for _, k := range []string{"response_type", "client_id", "redirect_uri", "state", "code_challenge", "code_challenge_method", "scope"} {
		hidden += fmt.Sprintf(`<input type="hidden" name="%s" value="%s">`, html.EscapeString(k), html.EscapeString(q.Get(k)))
	}
	scope := q.Get("scope")
	if scope == "" {
		scope = "mcp"
	}
	return fmt.Sprintf(`<!doctype html>
<html lang="%s"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>%s</title>
<style>
body{margin:0;font-family:ui-sans-serif,system-ui,-apple-system,Segoe UI,sans-serif;background:#f4f1ea;color:#1c1917}
.card{max-width:520px;margin:8vh auto;background:#fff;border:1px solid #e7e5e4;border-radius:16px;padding:28px;box-shadow:0 10px 30px rgba(28,25,23,.06)}
h1{font-size:22px;margin:0 0 12px}
p{line-height:1.55;color:#44403c}
.meta{background:#fafaf9;border:1px solid #e7e5e4;border-radius:12px;padding:12px 14px;margin:16px 0}
.meta div{margin:6px 0}
.k{color:#78716c;font-size:13px}
.row{display:flex;gap:10px;margin-top:18px}
button{flex:1;border:0;border-radius:10px;padding:12px 14px;font-size:15px;cursor:pointer}
.ok{background:#0f766e;color:#fff}
.no{background:#f5f5f4;color:#1c1917}
</style></head><body>
<div class="card">
<h1>%s</h1>
<p>%s</p>
<div class="meta">
<div><div class="k">Client</div><div>%s</div></div>
<div><div class="k">%s</div><div>%s</div></div>
<div><div class="k">%s</div><div>%s</div></div>
</div>
<form method="post" action="/oauth/authorize">
%s
<div class="row">
<button class="no" type="submit" name="decision" value="deny">%s</button>
<button class="ok" type="submit" name="decision" value="approve">%s</button>
</div>
</form>
</div></body></html>`,
		html.EscapeString(lang), html.EscapeString(title), html.EscapeString(title), html.EscapeString(lead),
		html.EscapeString(clientName), html.EscapeString(wsLabel), html.EscapeString(workspace),
		html.EscapeString(scopeLabel), html.EscapeString(scope), hidden, html.EscapeString(deny), html.EscapeString(approve))
}

// IsLoopbackHost reports whether a Host header refers to the local machine.
func IsLoopbackHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	switch strings.ToLower(host) {
	case "127.0.0.1", "localhost", "::1":
		return true
	}
	return false
}
