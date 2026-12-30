package diffutil

import (
	"fmt"
	"strings"
)

const maxDiffLines = 4000

// Unified produces a unified diff of old vs new for the given slash path.
func Unified(path, oldText, newText string) string {
	if oldText == newText {
		return ""
	}
	oldLines := splitLines(oldText)
	newLines := splitLines(newText)
	if len(oldLines) > maxDiffLines || len(newLines) > maxDiffLines {
		return fmt.Sprintf("--- a/%s\n+++ b/%s\n@@ file too large for full diff (%d -> %d lines) @@\n",
			path, path, len(oldLines), len(newLines))
	}
	ops := lcsDiff(oldLines, newLines)
	return formatUnified(path, ops)
}

type opKind int

const (
	opEq opKind = iota
	opDel
	opIns
)

type op struct {
	kind opKind
	line string
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return []string{""}
	}
	return strings.Split(s, "\n")
}

func lcsDiff(a, b []string) []op {
	n, m := len(a), len(b)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var ops []op
	i, j := 0, 0
	for i < n && j < m {
		if a[i] == b[j] {
			ops = append(ops, op{opEq, a[i]})
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			ops = append(ops, op{opDel, a[i]})
			i++
		} else {
			ops = append(ops, op{opIns, b[j]})
			j++
		}
	}
	for ; i < n; i++ {
		ops = append(ops, op{opDel, a[i]})
	}
	for ; j < m; j++ {
		ops = append(ops, op{opIns, b[j]})
	}
	return ops
}

func formatUnified(path string, ops []op) string {
	const ctx = 3
	type hunk struct {
		start, end int
	}
	changed := make([]bool, len(ops))
	for i, o := range ops {
		if o.kind != opEq {
			changed[i] = true
		}
	}
	var hunks []hunk
	i := 0
	for i < len(ops) {
		if !changed[i] {
			i++
			continue
		}
		start := i - ctx
		if start < 0 {
			start = 0
		}
		end := i
		for end < len(ops) {
			if changed[end] {
				end++
				continue
			}
			// look ahead for another change within 2*ctx
			look := end
			gap := 0
			for look < len(ops) && !changed[look] && gap < 2*ctx {
				look++
				gap++
			}
			if look < len(ops) && changed[look] {
				end = look
				continue
			}
			break
		}
		endCtx := end + ctx
		if endCtx > len(ops) {
			endCtx = len(ops)
		}
		if len(hunks) > 0 && start <= hunks[len(hunks)-1].end {
			hunks[len(hunks)-1].end = endCtx
		} else {
			hunks = append(hunks, hunk{start, endCtx})
		}
		i = endCtx
	}

	var b strings.Builder
	fmt.Fprintf(&b, "--- a/%s\n+++ b/%s\n", path, path)
	for _, h := range hunks {
		oldStart, newStart := 1, 1
		oldCount, newCount := 0, 0
		for i := 0; i < h.start; i++ {
			switch ops[i].kind {
			case opEq:
				oldStart++
				newStart++
			case opDel:
				oldStart++
			case opIns:
				newStart++
			}
		}
		for i := h.start; i < h.end; i++ {
			switch ops[i].kind {
			case opEq:
				oldCount++
				newCount++
			case opDel:
				oldCount++
			case opIns:
				newCount++
			}
		}
		if oldCount == 0 {
			oldStart--
			if oldStart < 0 {
				oldStart = 0
			}
		}
		if newCount == 0 {
			newStart--
			if newStart < 0 {
				newStart = 0
			}
		}
		fmt.Fprintf(&b, "@@ -%d,%d +%d,%d @@\n", oldStart, oldCount, newStart, newCount)
		for i := h.start; i < h.end; i++ {
			switch ops[i].kind {
			case opEq:
				b.WriteByte(' ')
			case opDel:
				b.WriteByte('-')
			case opIns:
				b.WriteByte('+')
			}
			b.WriteString(ops[i].line)
			b.WriteByte('\n')
		}
	}
	return b.String()
}
