package tools

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/niangao97/gemini-coder-mcp/internal/approval"
	"github.com/niangao97/gemini-coder-mcp/internal/config"
	"github.com/niangao97/gemini-coder-mcp/internal/diffutil"
	"github.com/niangao97/gemini-coder-mcp/internal/jail"
	"github.com/niangao97/gemini-coder-mcp/internal/snapshot"
)

const (
	maxReadBytes   = 1 << 20
	maxWriteBytes  = 2 << 20
	maxOutputBytes = 100 << 10
	defaultListDep = 3
	maxListDepth   = 8
	defaultReadLim = 200
	maxReadLim     = 2000
	maxSearchHits  = 200
)

var defaultSkip = map[string]struct{}{
	".git": {}, "node_modules": {}, "dist": {}, "build": {}, ".venv": {},
	"__pycache__": {}, ".idea": {}, ".next": {}, "vendor": {},
}

// Result is an MCP tool result payload.
type Result struct {
	Text    string
	IsError bool
}

type Registry struct {
	cfg      *config.Store
	snaps    *snapshot.Store
	gate     *approval.Gate
	onChange func()
}

func New(cfg *config.Store, snaps *snapshot.Store, gate *approval.Gate) *Registry {
	return &Registry{cfg: cfg, snaps: snaps, gate: gate}
}

func (r *Registry) SetOnChange(fn func()) { r.onChange = fn }

func (r *Registry) jail() (*jail.Jail, error) {
	ws := r.cfg.Get().Workspace
	if strings.TrimSpace(ws) == "" {
		return nil, fmt.Errorf("no workspace selected; open the local dashboard and choose a project folder")
	}
	return jail.New(ws)
}

func (r *Registry) Call(ctx context.Context, name string, args json.RawMessage) Result {
	if err := r.gate.CheckPaused(); err != nil {
		return errResult(err)
	}
	switch name {
	case "workspace_info":
		return r.workspaceInfo(ctx)
	case "list_dir":
		return r.listDir(args)
	case "search_code":
		return r.searchCode(ctx, args)
	case "read_file":
		return r.readFile(args)
	case "edit_file":
		return r.editFile(args)
	case "write_file":
		return r.writeFile(args)
	case "delete_file":
		return r.deleteFile(args)
	case "run_command":
		return r.runCommand(ctx, args)
	case "git_status":
		return r.gitStatus(ctx)
	case "git_diff":
		return r.gitDiff(ctx, args)
	case "git_log":
		return r.gitLog(ctx, args)
	default:
		return errResult(fmt.Errorf("unknown tool: %s", name))
	}
}

func Definitions() []map[string]any {
	return []map[string]any{
		tool("workspace_info", "Return workspace root, OS, shell, and a git branch/status summary.", map[string]any{
			"type": "object", "properties": map[string]any{},
		}),
		tool("list_dir", "List a directory tree inside the workspace. Skips .git, node_modules, dist, build, and .venv by default.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":  map[string]any{"type": "string", "description": "Directory relative to workspace (default .)"},
				"depth": map[string]any{"type": "integer", "description": "Max depth (default 3, max 8)"},
			},
		}),
		tool("search_code", "Search workspace files with a literal or regex query. Uses ripgrep when available.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query":          map[string]any{"type": "string"},
				"path":           map[string]any{"type": "string"},
				"regex":          map[string]any{"type": "boolean"},
				"case_sensitive": map[string]any{"type": "boolean"},
				"max_results":    map[string]any{"type": "integer"},
			},
			"required": []string{"query"},
		}),
		tool("read_file", "Read a text file with line numbers. Supports offset/limit pagination.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":   map[string]any{"type": "string"},
				"offset": map[string]any{"type": "integer", "description": "1-based start line"},
				"limit":  map[string]any{"type": "integer"},
			},
			"required": []string{"path"},
		}),
		tool("edit_file", "Exact-match search-and-replace in a file. Saves a snapshot for rollback and returns a unified diff.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":        map[string]any{"type": "string"},
				"old_string":  map[string]any{"type": "string"},
				"new_string":  map[string]any{"type": "string"},
				"replace_all": map[string]any{"type": "boolean"},
			},
			"required": []string{"path", "old_string", "new_string"},
		}),
		tool("write_file", "Create or overwrite a file. Saves a snapshot for rollback and returns a unified diff.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":    map[string]any{"type": "string"},
				"content": map[string]any{"type": "string"},
			},
			"required": []string{"path", "content"},
		}),
		tool("delete_file", "Delete a file inside the workspace after saving a snapshot for rollback.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{"type": "string"},
			},
			"required": []string{"path"},
		}),
		tool("run_command", "Run a shell command in the workspace with timeout and output truncation. Risky commands may wait for local approval.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"command":         map[string]any{"type": "string"},
				"timeout_seconds": map[string]any{"type": "integer"},
			},
			"required": []string{"command"},
		}),
		tool("git_status", "Show git status for the workspace (read-only).", map[string]any{
			"type": "object", "properties": map[string]any{},
		}),
		tool("git_diff", "Show git diff for the workspace (read-only).", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":   map[string]any{"type": "string"},
				"staged": map[string]any{"type": "boolean"},
			},
		}),
		tool("git_log", "Show recent git commits (read-only).", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"max_count": map[string]any{"type": "integer"},
			},
		}),
	}
}

func tool(name, desc string, schema map[string]any) map[string]any {
	return map[string]any{
		"name":        name,
		"description": desc,
		"inputSchema": schema,
	}
}

func (r *Registry) workspaceInfo(ctx context.Context) Result {
	j, err := r.jail()
	if err != nil {
		return errResult(err)
	}
	shell := detectShell()
	branch, status := gitSummary(ctx, j.Root())
	info := map[string]any{
		"workspace":  j.Root(),
		"os":         runtime.GOOS,
		"arch":       runtime.GOARCH,
		"shell":      shell,
		"git_branch": branch,
		"git_status": status,
	}
	b, _ := json.MarshalIndent(info, "", "  ")
	return Result{Text: string(b)}
}

func (r *Registry) listDir(raw json.RawMessage) Result {
	j, err := r.jail()
	if err != nil {
		return errResult(err)
	}
	var args struct {
		Path  string `json:"path"`
		Depth int    `json:"depth"`
	}
	_ = json.Unmarshal(raw, &args)
	if args.Depth <= 0 {
		args.Depth = defaultListDep
	}
	if args.Depth > maxListDepth {
		args.Depth = maxListDepth
	}
	root, err := j.Resolve(args.Path)
	if err != nil {
		return errResult(err)
	}
	info, err := os.Stat(root)
	if err != nil {
		return errResult(err)
	}
	if !info.IsDir() {
		return errResult(fmt.Errorf("not a directory: %s", args.Path))
	}
	var b strings.Builder
	rel, _ := j.Rel(root)
	if rel == "." {
		rel = filepath.Base(j.Root())
	}
	fmt.Fprintf(&b, "%s/\n", rel)
	if err := walkList(j, root, "", 1, args.Depth, &b); err != nil {
		return errResult(err)
	}
	return Result{Text: b.String()}
}

func walkList(j *jail.Jail, dir, prefix string, depth, max int, b *strings.Builder) error {
	if depth > max {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		name := e.Name()
		if _, skip := defaultSkip[name]; skip {
			fmt.Fprintf(b, "%s%s/  [skipped]\n", prefix, name)
			continue
		}
		full := filepath.Join(dir, name)
		resolved, err := j.Resolve(full)
		if err != nil {
			fmt.Fprintf(b, "%s%s  [blocked]\n", prefix, name)
			continue
		}
		if e.IsDir() {
			fmt.Fprintf(b, "%s%s/\n", prefix, name)
			if err := walkList(j, resolved, prefix+"  ", depth+1, max, b); err != nil {
				return err
			}
		} else {
			fmt.Fprintf(b, "%s%s\n", prefix, name)
		}
	}
	return nil
}

func (r *Registry) searchCode(ctx context.Context, raw json.RawMessage) Result {
	j, err := r.jail()
	if err != nil {
		return errResult(err)
	}
	var args struct {
		Query         string `json:"query"`
		Path          string `json:"path"`
		Regex         bool   `json:"regex"`
		CaseSensitive bool   `json:"case_sensitive"`
		MaxResults    int    `json:"max_results"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return errResult(err)
	}
	if strings.TrimSpace(args.Query) == "" {
		return errResult(fmt.Errorf("query is required"))
	}
	if args.MaxResults <= 0 {
		args.MaxResults = 50
	}
	if args.MaxResults > maxSearchHits {
		args.MaxResults = maxSearchHits
	}
	root, err := j.Resolve(args.Path)
	if err != nil {
		return errResult(err)
	}
	if text, ok := searchRipgrep(ctx, j, root, args.Query, args.Regex, args.CaseSensitive, args.MaxResults); ok {
		return Result{Text: text}
	}
	text, err := searchPureGo(j, root, args.Query, args.Regex, args.CaseSensitive, args.MaxResults)
	if err != nil {
		return errResult(err)
	}
	return Result{Text: text}
}

func searchRipgrep(ctx context.Context, j *jail.Jail, root, query string, regex, caseSensitive bool, max int) (string, bool) {
	rg, err := exec.LookPath("rg")
	if err != nil {
		return "", false
	}
	args := []string{"--line-number", "--no-heading", "--color", "never", "--max-count", fmt.Sprintf("%d", max)}
	if !regex {
		args = append(args, "--fixed-strings")
	}
	if !caseSensitive {
		args = append(args, "-i")
	}
	for skip := range defaultSkip {
		args = append(args, "--glob", "!"+skip)
	}
	args = append(args, "--", query, root)
	cmd := exec.CommandContext(ctx, rg, args...)
	cmd.Dir = j.Root()
	out, err := cmd.CombinedOutput()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 {
			return "no matches", true
		}
		return "", false
	}
	text := strings.TrimSpace(string(out))
	if text == "" {
		return "no matches", true
	}
	// rewrite absolute paths to workspace-relative
	lines := strings.Split(text, "\n")
	if len(lines) > max {
		lines = lines[:max]
	}
	for i, line := range lines {
		if rel, err := filepath.Rel(j.Root(), strings.SplitN(line, ":", 2)[0]); err == nil {
			rest := ""
			if idx := strings.Index(line, ":"); idx >= 0 {
				rest = line[idx:]
			}
			lines[i] = filepath.ToSlash(rel) + rest
		}
	}
	return strings.Join(lines, "\n"), true
}

func searchPureGo(j *jail.Jail, root, query string, regex, caseSensitive bool, max int) (string, error) {
	var re *regexp.Regexp
	if regex {
		pat := query
		if !caseSensitive {
			pat = "(?i)" + pat
		}
		var err error
		re, err = regexp.Compile(pat)
		if err != nil {
			return "", err
		}
	}
	needle := query
	if !caseSensitive {
		needle = strings.ToLower(query)
	}
	var hits []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if _, skip := defaultSkip[info.Name()]; skip && path != root {
				return filepath.SkipDir
			}
			if _, err := j.Resolve(path); err != nil {
				return filepath.SkipDir
			}
			return nil
		}
		if _, err := j.Resolve(path); err != nil {
			return nil
		}
		if info.Size() > maxReadBytes {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil || !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			return nil
		}
		rel, _ := j.Rel(path)
		sc := bufio.NewScanner(bytes.NewReader(data))
		lineNo := 0
		for sc.Scan() {
			lineNo++
			line := sc.Text()
			matched := false
			if re != nil {
				matched = re.MatchString(line)
			} else if caseSensitive {
				matched = strings.Contains(line, needle)
			} else {
				matched = strings.Contains(strings.ToLower(line), needle)
			}
			if matched {
				hits = append(hits, fmt.Sprintf("%s:%d:%s", rel, lineNo, line))
				if len(hits) >= max {
					return io.EOF
				}
			}
		}
		return nil
	})
	if err != nil && err != io.EOF {
		return "", err
	}
	if len(hits) == 0 {
		return "no matches", nil
	}
	return strings.Join(hits, "\n"), nil
}

func (r *Registry) readFile(raw json.RawMessage) Result {
	j, err := r.jail()
	if err != nil {
		return errResult(err)
	}
	var args struct {
		Path   string `json:"path"`
		Offset int    `json:"offset"`
		Limit  int    `json:"limit"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return errResult(err)
	}
	abs, err := j.Resolve(args.Path)
	if err != nil {
		return errResult(err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return errResult(err)
	}
	if info.IsDir() {
		return errResult(fmt.Errorf("path is a directory"))
	}
	if info.Size() > maxReadBytes {
		return errResult(fmt.Errorf("file too large (%d bytes)", info.Size()))
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return errResult(err)
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return errResult(fmt.Errorf("binary files are not supported"))
	}
	if args.Offset <= 0 {
		args.Offset = 1
	}
	if args.Limit <= 0 {
		args.Limit = defaultReadLim
	}
	if args.Limit > maxReadLim {
		args.Limit = maxReadLim
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	start := args.Offset - 1
	if start > len(lines) {
		start = len(lines)
	}
	end := start + args.Limit
	if end > len(lines) {
		end = len(lines)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s  lines %d-%d of %d\n", args.Path, start+1, end, len(lines))
	for i := start; i < end; i++ {
		fmt.Fprintf(&b, "%6d|%s\n", i+1, lines[i])
	}
	return Result{Text: b.String()}
}

func (r *Registry) editFile(raw json.RawMessage) Result {
	j, err := r.jail()
	if err != nil {
		return errResult(err)
	}
	var args struct {
		Path       string `json:"path"`
		Old        string `json:"old_string"`
		New        string `json:"new_string"`
		ReplaceAll bool   `json:"replace_all"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return errResult(err)
	}
	if args.Old == "" {
		return errResult(fmt.Errorf("old_string is required"))
	}
	abs, err := j.Resolve(args.Path)
	if err != nil {
		return errResult(err)
	}
	before, err := os.ReadFile(abs)
	if err != nil {
		return errResult(err)
	}
	src := string(before)
	count := strings.Count(src, args.Old)
	if count == 0 {
		return errResult(fmt.Errorf("old_string not found"))
	}
	if count > 1 && !args.ReplaceAll {
		return errResult(fmt.Errorf("old_string found %d times; pass replace_all or use a more specific match", count))
	}
	var next string
	if args.ReplaceAll {
		next = strings.ReplaceAll(src, args.Old, args.New)
	} else {
		next = strings.Replace(src, args.Old, args.New, 1)
	}
	if len(next) > maxWriteBytes {
		return errResult(fmt.Errorf("resulting file too large"))
	}
	rel, _ := j.Rel(abs)
	diff := diffutil.Unified(rel, src, next)
	if err := os.WriteFile(abs, []byte(next), 0o644); err != nil {
		return errResult(err)
	}
	ch, err := r.snaps.Record(abs, rel, snapshot.KindEdit, before, true, diff)
	if err != nil {
		return errResult(err)
	}
	r.notify()
	return Result{Text: fmt.Sprintf("edited %s (change %s)\n\n%s", rel, ch.ID, diff)}
}

func (r *Registry) writeFile(raw json.RawMessage) Result {
	j, err := r.jail()
	if err != nil {
		return errResult(err)
	}
	var args struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return errResult(err)
	}
	if len(args.Content) > maxWriteBytes {
		return errResult(fmt.Errorf("content too large"))
	}
	abs, err := j.Resolve(args.Path)
	if err != nil {
		return errResult(err)
	}
	var before []byte
	existed := false
	if data, err := os.ReadFile(abs); err == nil {
		before = data
		existed = true
	} else if !os.IsNotExist(err) {
		return errResult(err)
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return errResult(err)
	}
	if err := os.WriteFile(abs, []byte(args.Content), 0o644); err != nil {
		return errResult(err)
	}
	rel, _ := j.Rel(abs)
	kind := snapshot.KindCreate
	old := ""
	if existed {
		kind = snapshot.KindEdit
		old = string(before)
	}
	diff := diffutil.Unified(rel, old, args.Content)
	ch, err := r.snaps.Record(abs, rel, kind, before, existed, diff)
	if err != nil {
		return errResult(err)
	}
	r.notify()
	return Result{Text: fmt.Sprintf("wrote %s (change %s)\n\n%s", rel, ch.ID, diff)}
}

func (r *Registry) deleteFile(raw json.RawMessage) Result {
	j, err := r.jail()
	if err != nil {
		return errResult(err)
	}
	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return errResult(err)
	}
	abs, err := j.Resolve(args.Path)
	if err != nil {
		return errResult(err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return errResult(err)
	}
	if info.IsDir() {
		return errResult(fmt.Errorf("refusing to delete a directory"))
	}
	before, err := os.ReadFile(abs)
	if err != nil {
		return errResult(err)
	}
	if err := os.Remove(abs); err != nil {
		return errResult(err)
	}
	rel, _ := j.Rel(abs)
	diff := diffutil.Unified(rel, string(before), "")
	ch, err := r.snaps.Record(abs, rel, snapshot.KindDelete, before, true, diff)
	if err != nil {
		return errResult(err)
	}
	r.notify()
	return Result{Text: fmt.Sprintf("deleted %s (change %s)\n\n%s", rel, ch.ID, diff)}
}

func (r *Registry) runCommand(ctx context.Context, raw json.RawMessage) Result {
	j, err := r.jail()
	if err != nil {
		return errResult(err)
	}
	var args struct {
		Command string `json:"command"`
		Timeout int    `json:"timeout_seconds"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return errResult(err)
	}
	if strings.TrimSpace(args.Command) == "" {
		return errResult(fmt.Errorf("command is required"))
	}
	timeout := r.cfg.Get().CommandTimeout
	if args.Timeout > 0 {
		timeout = args.Timeout
	}
	if timeout > 300 {
		timeout = 300
	}
	runCtx, cancel, err := r.gate.AwaitCommand(ctx, args.Command)
	if err != nil {
		return errResult(err)
	}
	defer cancel()
	runCtx, tcancel := context.WithTimeout(runCtx, time.Duration(timeout)*time.Second)
	defer tcancel()

	shell, flags := shellInvocation()
	cmd := exec.CommandContext(runCtx, shell, append(flags, args.Command)...)
	cmd.Dir = j.Root()
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err = cmd.Run()
	out := buf.String()
	truncated := false
	if len(out) > maxOutputBytes {
		out = out[:maxOutputBytes]
		truncated = true
	}
	var b strings.Builder
	fmt.Fprintf(&b, "$ %s\n", args.Command)
	b.WriteString(out)
	if truncated {
		b.WriteString("\n[output truncated]\n")
	}
	if err != nil {
		if runCtx.Err() == context.DeadlineExceeded {
			return Result{Text: b.String() + "\n[timed out]", IsError: true}
		}
		if runCtx.Err() == context.Canceled {
			return Result{Text: b.String() + "\n[cancelled]", IsError: true}
		}
		return Result{Text: b.String() + "\n" + err.Error(), IsError: true}
	}
	return Result{Text: b.String()}
}

func (r *Registry) gitStatus(ctx context.Context) Result {
	return r.git(ctx, "status", "--short", "--branch")
}

func (r *Registry) gitDiff(ctx context.Context, raw json.RawMessage) Result {
	j, err := r.jail()
	if err != nil {
		return errResult(err)
	}
	var args struct {
		Path   string `json:"path"`
		Staged bool   `json:"staged"`
	}
	_ = json.Unmarshal(raw, &args)
	gitArgs := []string{"diff"}
	if args.Staged {
		gitArgs = append(gitArgs, "--staged")
	}
	if args.Path != "" {
		abs, err := j.Resolve(args.Path)
		if err != nil {
			return errResult(err)
		}
		rel, _ := j.Rel(abs)
		gitArgs = append(gitArgs, "--", rel)
	}
	return r.git(ctx, gitArgs...)
}

func (r *Registry) gitLog(ctx context.Context, raw json.RawMessage) Result {
	var args struct {
		MaxCount int `json:"max_count"`
	}
	_ = json.Unmarshal(raw, &args)
	if args.MaxCount <= 0 {
		args.MaxCount = 20
	}
	if args.MaxCount > 100 {
		args.MaxCount = 100
	}
	return r.git(ctx, "log", fmt.Sprintf("-%d", args.MaxCount), "--oneline", "--decorate")
}

func (r *Registry) git(ctx context.Context, args ...string) Result {
	j, err := r.jail()
	if err != nil {
		return errResult(err)
	}
	git, err := exec.LookPath("git")
	if err != nil {
		return errResult(fmt.Errorf("git not found on PATH"))
	}
	cmd := exec.CommandContext(ctx, git, args...)
	cmd.Dir = j.Root()
	out, err := cmd.CombinedOutput()
	text := string(out)
	if len(text) > maxOutputBytes {
		text = text[:maxOutputBytes] + "\n[output truncated]\n"
	}
	if err != nil {
		return Result{Text: text + err.Error(), IsError: true}
	}
	if strings.TrimSpace(text) == "" {
		text = "(empty)"
	}
	return Result{Text: text}
}

func (r *Registry) notify() {
	if r.onChange != nil {
		r.onChange()
	}
}

func errResult(err error) Result {
	return Result{Text: err.Error(), IsError: true}
}

func detectShell() string {
	s, _ := shellInvocation()
	return s
}

func shellInvocation() (string, []string) {
	if runtime.GOOS == "windows" {
		if p, err := exec.LookPath("pwsh"); err == nil {
			return p, []string{"-NoProfile", "-Command"}
		}
		if p, err := exec.LookPath("powershell"); err == nil {
			return p, []string{"-NoProfile", "-Command"}
		}
		if p, err := exec.LookPath("cmd"); err == nil {
			return p, []string{"/C"}
		}
		return "cmd", []string{"/C"}
	}
	if p, err := exec.LookPath("bash"); err == nil {
		return p, []string{"-lc"}
	}
	return "sh", []string{"-c"}
}

func gitSummary(ctx context.Context, root string) (string, string) {
	git, err := exec.LookPath("git")
	if err != nil {
		return "", "git not found"
	}
	branchCmd := exec.CommandContext(ctx, git, "rev-parse", "--abbrev-ref", "HEAD")
	branchCmd.Dir = root
	branchOut, err := branchCmd.Output()
	branch := strings.TrimSpace(string(branchOut))
	if err != nil {
		branch = ""
	}
	stCmd := exec.CommandContext(ctx, git, "status", "--short", "--branch")
	stCmd.Dir = root
	stOut, _ := stCmd.CombinedOutput()
	return branch, strings.TrimSpace(string(stOut))
}
