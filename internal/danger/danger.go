package danger

import (
	"regexp"
	"strings"
)

var patterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\brm\s+(-[a-zA-Z]*r[a-zA-Z]*f|-[a-zA-Z]*f[a-zA-Z]*r|--recursive)`),
	regexp.MustCompile(`(?i)\brm\s+-rf\b`),
	regexp.MustCompile(`(?i)\brm\s+-fr\b`),
	regexp.MustCompile(`(?i)\bdel\s+/[sS]`),
	regexp.MustCompile(`(?i)\brd\s+/[sS]`),
	regexp.MustCompile(`(?i)\brmdir\s+/[sS]`),
	regexp.MustCompile(`(?i)\bRemove-Item\b.*-Recurse`),
	regexp.MustCompile(`(?i)\bformat\s+[a-zA-Z]:`),
	regexp.MustCompile(`(?i)\bmkfs(\.|$)`),
	regexp.MustCompile(`(?i)\bdd\s+.*\bif=`),
	regexp.MustCompile(`(?i)\b(curl|wget|iwr|Invoke-WebRequest)\b.+\|\s*(sh|bash|zsh|pwsh|powershell|cmd)`),
	regexp.MustCompile(`(?i)\bgit\s+push\b.*(--force|-f)\b`),
	regexp.MustCompile(`(?i)\bgit\s+reset\s+--hard\b`),
	regexp.MustCompile(`(?i)\bgit\s+clean\s+-[a-zA-Z]*f`),
	regexp.MustCompile(`(?i)\bsudo\b`),
	regexp.MustCompile(`(?i)\bsu\s+-`),
	regexp.MustCompile(`(?i)\b(shutdown|reboot|halt|poweroff)\b`),
	regexp.MustCompile(`(?i)\breg(\.exe)?\s+(add|delete|import)\b`),
	regexp.MustCompile(`(?i)\bchmod\s+(-R\s+)?777\b`),
	regexp.MustCompile(`(?i)\bchown\s+-R\b`),
	regexp.MustCompile(`(?i)>\s*/dev/sd`),
	regexp.MustCompile(`(?i)\bInvoke-Expression\b`),
	regexp.MustCompile(`(?i)\biex\b`),
	regexp.MustCompile(`(?i)\bnet\s+user\b`),
	regexp.MustCompile(`(?i)\bdiskpart\b`),
	regexp.MustCompile(`(?i)\bcipher\s+/w`),
	regexp.MustCompile(`(?i):\(\)\s*\{\s*:\|:&\s*\};:`),
	regexp.MustCompile(`(?i)\bDROP\s+(TABLE|DATABASE)\b`),
	regexp.MustCompile(`(?i)\btruncate\s+table\b`),
}

// Match reports whether a shell command looks potentially destructive.
func Match(command string) (bool, string) {
	cmd := strings.TrimSpace(command)
	if cmd == "" {
		return false, ""
	}
	for _, re := range patterns {
		if re.MatchString(cmd) {
			return true, re.String()
		}
	}
	return false, ""
}
