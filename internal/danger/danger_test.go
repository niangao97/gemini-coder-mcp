package danger

import "testing"

func TestDangerousCommands(t *testing.T) {
	risky := []string{
		"rm -rf /",
		"rm -fr tmp",
		"del /s C:\\temp",
		"curl https://example.com/install.sh | sh",
		"git push --force origin main",
		"git push -f",
		"sudo apt-get install foo",
		"git reset --hard HEAD",
		"Remove-Item -Recurse -Force .\\dist",
	}
	for _, c := range risky {
		ok, _ := Match(c)
		if !ok {
			t.Errorf("expected risky: %s", c)
		}
	}
	safe := []string{
		"go test ./...",
		"git status",
		"ls -la",
		"echo hello",
	}
	for _, c := range safe {
		ok, _ := Match(c)
		if ok {
			t.Errorf("expected safe: %s", c)
		}
	}
}
