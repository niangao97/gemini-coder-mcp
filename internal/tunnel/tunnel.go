package tunnel

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/niangao97/gemini-coder-mcp/internal/config"
)

var tryCloudflare = regexp.MustCompile(`https://[a-zA-Z0-9-]+\.trycloudflare\.com`)

type Status struct {
	Mode            string `json:"mode"`
	Running         bool   `json:"running"`
	PublicURL       string `json:"public_url"`
	MCPURL          string `json:"mcp_url"`
	CloudflaredPath string `json:"cloudflared_path"`
	CloudflaredOK   bool   `json:"cloudflared_ok"`
	Message         string `json:"message"`
	LogTail         string `json:"log_tail"`
}

type Manager struct {
	mu     sync.Mutex
	home   string
	cmd    *exec.Cmd
	cancel context.CancelFunc
	status Status
	logBuf []string
	local  string
}

func New(home string) *Manager {
	m := &Manager{home: home, status: Status{Mode: config.TunnelQuick, Message: "idle"}}
	m.refreshBinaryLocked()
	return m
}

func (m *Manager) SetLocalBase(base string) {
	m.mu.Lock()
	m.local = base
	m.mu.Unlock()
}

func (m *Manager) Snapshot() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refreshBinaryLocked()
	st := m.status
	st.CloudflaredPath = m.binaryPathLocked()
	st.CloudflaredOK = st.CloudflaredPath != ""
	st.LogTail = strings.Join(m.logBuf, "\n")
	if st.PublicURL != "" && st.MCPURL == "" {
		st.MCPURL = strings.TrimRight(st.PublicURL, "/") + "/mcp"
	}
	return st
}

func (m *Manager) Start(cfg config.Config, localBase string) error {
	m.Stop()
	m.mu.Lock()
	m.local = localBase
	mode := cfg.Tunnel.Mode
	m.status = Status{Mode: mode, Message: "starting"}
	m.logBuf = nil
	m.mu.Unlock()

	err := m.startMode(cfg, localBase, mode)
	if err != nil {
		m.mu.Lock()
		m.status.Running = false
		m.status.Message = err.Error()
		m.mu.Unlock()
	}
	return err
}

func (m *Manager) startMode(cfg config.Config, localBase, mode string) error {
	switch mode {
	case config.TunnelCustom:
		url := strings.TrimSpace(cfg.Tunnel.CustomURL)
		if url == "" {
			return fmt.Errorf("custom HTTPS URL is empty")
		}
		if !strings.HasPrefix(url, "https://") {
			return fmt.Errorf("custom URL must start with https://")
		}
		m.mu.Lock()
		m.status.Running = true
		m.status.PublicURL = strings.TrimRight(url, "/")
		m.status.MCPURL = m.status.PublicURL
		if !strings.HasSuffix(m.status.MCPURL, "/mcp") {
			m.status.MCPURL += "/mcp"
		}
		m.status.Message = "using custom HTTPS URL"
		m.mu.Unlock()
		return nil
	case config.TunnelNamed:
		return m.startNamed(cfg, localBase)
	default:
		return m.startQuick(localBase)
	}
}

func (m *Manager) startQuick(localBase string) error {
	bin := m.BinaryPath()
	if bin == "" {
		return fmt.Errorf("cloudflared not found; download it from the dashboard")
	}
	ctx, cancel := context.WithCancel(context.Background())
	// HTTP/2 is used because some networks block the default QUIC/UDP path.
	cmd := exec.CommandContext(ctx, bin, "tunnel", "--url", localBase, "--no-autoupdate", "--protocol", "http2")
	return m.spawn(ctx, cancel, cmd, true)
}

func (m *Manager) startNamed(cfg config.Config, localBase string) error {
	bin := m.BinaryPath()
	if bin == "" {
		return fmt.Errorf("cloudflared not found; download it from the dashboard")
	}
	token := strings.TrimSpace(cfg.Tunnel.NamedToken)
	host := strings.TrimSpace(cfg.Tunnel.NamedHostname)
	if token == "" || host == "" {
		return fmt.Errorf("named tunnel requires token and hostname")
	}
	host = strings.TrimPrefix(host, "https://")
	host = strings.TrimPrefix(host, "http://")
	host = strings.TrimRight(host, "/")
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, bin, "tunnel", "run", "--token", token, "--protocol", "http2")
	if err := m.spawn(ctx, cancel, cmd, false); err != nil {
		return err
	}
	m.mu.Lock()
	m.status.PublicURL = "https://" + host
	m.status.MCPURL = m.status.PublicURL + "/mcp"
	m.status.Message = "named tunnel running"
	m.mu.Unlock()
	_ = localBase
	return nil
}

func (m *Manager) spawn(ctx context.Context, cancel context.CancelFunc, cmd *exec.Cmd, parseQuick bool) error {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return err
	}
	if err := cmd.Start(); err != nil {
		cancel()
		return err
	}
	m.mu.Lock()
	m.cmd = cmd
	m.cancel = cancel
	m.status.Running = true
	m.status.Message = "waiting for tunnel URL"
	m.mu.Unlock()

	go m.consume(stdout, parseQuick)
	go m.consume(stderr, parseQuick)
	go func() {
		_ = cmd.Wait()
		m.mu.Lock()
		if m.cmd == cmd {
			m.status.Running = false
			if m.status.Message == "waiting for tunnel URL" || m.status.PublicURL == "" {
				m.status.Message = "tunnel exited"
			} else {
				m.status.Message = "tunnel stopped"
			}
			m.cmd = nil
		}
		m.mu.Unlock()
	}()

	if parseQuick {
		deadline := time.Now().Add(25 * time.Second)
		for time.Now().Before(deadline) {
			st := m.Snapshot()
			if st.PublicURL != "" {
				return nil
			}
			if !st.Running {
				return fmt.Errorf("cloudflared exited before publishing a URL")
			}
			time.Sleep(200 * time.Millisecond)
		}
		// leave running; UI can poll
	}
	_ = ctx
	return nil
}

func (m *Manager) consume(r io.Reader, parseQuick bool) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		m.mu.Lock()
		m.logBuf = append(m.logBuf, line)
		if len(m.logBuf) > 80 {
			m.logBuf = m.logBuf[len(m.logBuf)-80:]
		}
		if parseQuick {
			if u := tryCloudflare.FindString(line); u != "" {
				m.status.PublicURL = u
				m.status.MCPURL = u + "/mcp"
				m.status.Message = "quick tunnel ready"
			}
		}
		m.mu.Unlock()
	}
}

func (m *Manager) Stop() {
	m.mu.Lock()
	cancel := m.cancel
	cmd := m.cmd
	m.cancel = nil
	m.cmd = nil
	m.status.Running = false
	if m.status.Mode != config.TunnelCustom {
		m.status.PublicURL = ""
		m.status.MCPURL = ""
	}
	m.status.Message = "stopped"
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

func (m *Manager) BinaryPath() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.binaryPathLocked()
}

func (m *Manager) binaryPathLocked() string {
	name := "cloudflared"
	if runtime.GOOS == "windows" {
		name = "cloudflared.exe"
	}
	local := filepath.Join(m.home, "bin", name)
	if st, err := os.Stat(local); err == nil && !st.IsDir() {
		return local
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	if runtime.GOOS == "windows" {
		if p, err := exec.LookPath("cloudflared"); err == nil {
			return p
		}
	}
	return ""
}

func (m *Manager) refreshBinaryLocked() {
	p := m.binaryPathLocked()
	m.status.CloudflaredPath = p
	m.status.CloudflaredOK = p != ""
}

func (m *Manager) DownloadCloudflared(ctx context.Context) (string, error) {
	asset, archive, err := releaseAsset()
	if err != nil {
		return "", err
	}
	url := "https://github.com/cloudflare/cloudflared/releases/latest/download/" + asset
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed: HTTP %d", resp.StatusCode)
	}
	binDir := filepath.Join(m.home, "bin")
	if err := os.MkdirAll(binDir, 0o700); err != nil {
		return "", err
	}
	destName := "cloudflared"
	if runtime.GOOS == "windows" {
		destName = "cloudflared.exe"
	}
	dest := filepath.Join(binDir, destName)
	tmp := dest + ".tmp"
	if archive {
		if err := extractCloudflaredTGZ(resp.Body, tmp); err != nil {
			return "", err
		}
	} else {
		f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			return "", err
		}
		_, copyErr := io.Copy(f, resp.Body)
		closeErr := f.Close()
		if copyErr != nil {
			return "", copyErr
		}
		if closeErr != nil {
			return "", closeErr
		}
	}
	if err := os.Rename(tmp, dest); err != nil {
		return "", err
	}
	_ = os.Chmod(dest, 0o755)
	m.mu.Lock()
	m.refreshBinaryLocked()
	m.mu.Unlock()
	return dest, nil
}

func releaseAsset() (name string, tgz bool, err error) {
	switch runtime.GOOS {
	case "windows":
		switch runtime.GOARCH {
		case "amd64":
			return "cloudflared-windows-amd64.exe", false, nil
		case "arm64":
			return "cloudflared-windows-arm64.exe", false, nil
		}
	case "darwin":
		switch runtime.GOARCH {
		case "amd64":
			return "cloudflared-darwin-amd64.tgz", true, nil
		case "arm64":
			return "cloudflared-darwin-arm64.tgz", true, nil
		}
	case "linux":
		switch runtime.GOARCH {
		case "amd64":
			return "cloudflared-linux-amd64", false, nil
		case "arm64":
			return "cloudflared-linux-arm64", false, nil
		}
	}
	return "", false, fmt.Errorf("unsupported platform %s/%s", runtime.GOOS, runtime.GOARCH)
}

func extractCloudflaredTGZ(r io.Reader, dest string) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		base := filepath.Base(hdr.Name)
		if hdr.Typeflag == tar.TypeReg && (base == "cloudflared" || strings.HasPrefix(base, "cloudflared")) {
			f, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(f, tr)
			closeErr := f.Close()
			if copyErr != nil {
				return copyErr
			}
			return closeErr
		}
	}
	return fmt.Errorf("cloudflared binary not found in archive")
}
