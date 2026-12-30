package jail

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestResolveContainsAndRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "ok.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	j, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := j.Resolve("ok.txt")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(got) != "ok.txt" {
		t.Fatalf("got %s", got)
	}
	if _, err := j.Resolve("../outside.txt"); err == nil {
		t.Fatal("expected traversal to fail")
	}
	if _, err := j.Resolve(filepath.Join(root, "..", "outside.txt")); err == nil {
		t.Fatal("expected absolute escape to fail")
	}
}

func TestSymlinkEscapeRejected(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation often requires extra privileges on Windows")
	}
	root := t.TempDir()
	outside := t.TempDir()
	secret := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(secret, []byte("nope"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "escape")
	if err := os.Symlink(secret, link); err != nil {
		t.Fatal(err)
	}
	j, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := j.Resolve("escape"); err == nil {
		t.Fatal("expected symlink escape to fail")
	}
}

func TestNewFileUsesExistingPrefix(t *testing.T) {
	root := t.TempDir()
	j, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := j.Resolve("nested/new.txt")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(got) != "new.txt" {
		t.Fatalf("got %s", got)
	}
}
