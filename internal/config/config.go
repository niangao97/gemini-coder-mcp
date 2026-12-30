package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

const (
	ApprovalRisky = "risky"
	ApprovalAll   = "all"
	ApprovalAuto  = "auto"

	TunnelQuick  = "quick"
	TunnelNamed  = "named"
	TunnelCustom = "custom"
)

// OAuthClient is a dynamically registered OAuth client.
type OAuthClient struct {
	ID                      string   `json:"id"`
	Secret                  string   `json:"secret,omitempty"`
	Name                    string   `json:"name"`
	RedirectURIs            []string `json:"redirect_uris"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
	CreatedAt               int64    `json:"created_at"`
}

// Token is an issued access/refresh token pair.
type Token struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ClientID     string `json:"client_id"`
	Scope        string `json:"scope"`
	ExpiresAt    int64  `json:"expires_at"`
	RefreshExp   int64  `json:"refresh_exp"`
}

// TunnelSettings persist tunnel mode and credentials.
type TunnelSettings struct {
	Mode          string `json:"mode"`
	NamedToken    string `json:"named_token,omitempty"`
	NamedHostname string `json:"named_hostname,omitempty"`
	CustomURL     string `json:"custom_url,omitempty"`
}

// Config is persisted to ~/.gemini-coder-mcp/config.json.
type Config struct {
	Workspace      string         `json:"workspace"`
	Port           int            `json:"port"`
	Lang           string         `json:"lang"`
	ApprovalMode   string         `json:"approval_mode"`
	CommandTimeout int            `json:"command_timeout_seconds"`
	Tunnel         TunnelSettings `json:"tunnel"`
	OAuthClients   []OAuthClient  `json:"oauth_clients"`
	OAuthTokens    []Token        `json:"oauth_tokens"`
}

// Store is a concurrency-safe config holder.
type Store struct {
	mu   sync.Mutex
	path string
	cfg  Config
}

func HomeDir() (string, error) {
	if v := os.Getenv("GEMINI_CODER_MCP_HOME"); v != "" {
		return v, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".gemini-coder-mcp"), nil
}

func Default() Config {
	return Config{
		Port:           8765,
		Lang:           "zh",
		ApprovalMode:   ApprovalRisky,
		CommandTimeout: 60,
		Tunnel: TunnelSettings{
			Mode: TunnelQuick,
		},
		OAuthClients: []OAuthClient{},
		OAuthTokens:  []Token{},
	}
}

func Load() (*Store, error) {
	dir, err := HomeDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(dir, "bin"), 0o700); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(dir, "snapshots"), 0o700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "config.json")
	s := &Store{path: path, cfg: Default()}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if err := s.saveLocked(); err != nil {
				return nil, err
			}
			return s, nil
		}
		return nil, err
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &s.cfg); err != nil {
			return nil, err
		}
	}
	s.normalizeLocked()
	return s, nil
}

func (s *Store) Path() string { return s.path }

func (s *Store) Get() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return clone(s.cfg)
}

func (s *Store) Update(fn func(*Config)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.cfg)
	s.normalizeLocked()
	return s.saveLocked()
}

func (s *Store) normalizeLocked() {
	d := Default()
	if s.cfg.Port <= 0 {
		s.cfg.Port = d.Port
	}
	if s.cfg.Lang != "en" && s.cfg.Lang != "zh" {
		s.cfg.Lang = d.Lang
	}
	switch s.cfg.ApprovalMode {
	case ApprovalRisky, ApprovalAll, ApprovalAuto:
	default:
		s.cfg.ApprovalMode = d.ApprovalMode
	}
	if s.cfg.CommandTimeout <= 0 {
		s.cfg.CommandTimeout = d.CommandTimeout
	}
	if s.cfg.CommandTimeout > 300 {
		s.cfg.CommandTimeout = 300
	}
	switch s.cfg.Tunnel.Mode {
	case TunnelQuick, TunnelNamed, TunnelCustom:
	default:
		s.cfg.Tunnel.Mode = TunnelQuick
	}
	if s.cfg.OAuthClients == nil {
		s.cfg.OAuthClients = []OAuthClient{}
	}
	if s.cfg.OAuthTokens == nil {
		s.cfg.OAuthTokens = []Token{}
	}
}

func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(s.cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func clone(c Config) Config {
	out := c
	out.OAuthClients = append([]OAuthClient(nil), c.OAuthClients...)
	out.OAuthTokens = append([]Token(nil), c.OAuthTokens...)
	for i := range out.OAuthClients {
		out.OAuthClients[i].RedirectURIs = append([]string(nil), c.OAuthClients[i].RedirectURIs...)
		out.OAuthClients[i].GrantTypes = append([]string(nil), c.OAuthClients[i].GrantTypes...)
		out.OAuthClients[i].ResponseTypes = append([]string(nil), c.OAuthClients[i].ResponseTypes...)
	}
	return out
}
