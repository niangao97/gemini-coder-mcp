package jail

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Jail confines filesystem access to a workspace root.
type Jail struct {
	root string
}

func New(root string) (*Jail, error) {
	if strings.TrimSpace(root) == "" {
		return nil, fmt.Errorf("workspace is empty")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, fmt.Errorf("workspace: %w", err)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("workspace is not a directory")
	}
	return &Jail{root: resolved}, nil
}

func (j *Jail) Root() string { return j.root }

// Resolve maps a user-supplied path into an absolute path inside the jail.
// The path may be relative to the workspace or absolute. Existing path
// components are evaluated with EvalSymlinks so symlink escapes are rejected.
func (j *Jail) Resolve(userPath string) (string, error) {
	if j == nil || j.root == "" {
		return "", fmt.Errorf("no workspace selected")
	}
	p := strings.TrimSpace(userPath)
	if p == "" || p == "." {
		return j.root, nil
	}
	if strings.ContainsRune(p, 0) {
		return "", fmt.Errorf("invalid path")
	}

	var candidate string
	if filepath.IsAbs(p) {
		candidate = filepath.Clean(p)
	} else {
		candidate = filepath.Clean(filepath.Join(j.root, p))
	}

	resolved, err := resolveExistingPrefix(candidate)
	if err != nil {
		return "", err
	}
	if !j.contains(resolved) {
		return "", fmt.Errorf("path escapes workspace: %s", userPath)
	}
	return resolved, nil
}

func (j *Jail) contains(resolved string) bool {
	root := j.root
	target := resolved
	if runtime.GOOS == "windows" {
		root = strings.ToLower(root)
		target = strings.ToLower(target)
	}
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return false
	}
	// Rel can return an absolute path on Windows when volumes differ.
	if filepath.IsAbs(rel) {
		return false
	}
	return true
}

func resolveExistingPrefix(candidate string) (string, error) {
	candidate = filepath.Clean(candidate)
	cur := candidate
	var missing []string
	for {
		_, err := os.Lstat(cur)
		if err == nil {
			break
		}
		if !os.IsNotExist(err) {
			return "", err
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", fmt.Errorf("path not found: %s", candidate)
		}
		missing = append([]string{filepath.Base(cur)}, missing...)
		cur = parent
	}
	resolved, err := filepath.EvalSymlinks(cur)
	if err != nil {
		return "", err
	}
	for _, part := range missing {
		if part == ".." || part == "." {
			return "", fmt.Errorf("invalid path")
		}
		resolved = filepath.Join(resolved, part)
	}
	return resolved, nil
}

// Rel returns a slash-separated path relative to the workspace root.
func (j *Jail) Rel(abs string) (string, error) {
	rel, err := filepath.Rel(j.root, abs)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("path escapes workspace")
	}
	return filepath.ToSlash(rel), nil
}
