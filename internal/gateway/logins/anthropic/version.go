package anthropic

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// fallbackClaudeCodeVersion is reported when no installed claude names a newer
// one. Anthropic refuses newer models to older Claude Code versions (Opus 5.5
// needs 2.1.280), so this must never fall below that floor.
const fallbackClaudeCodeVersion = "2.1.280"

var installedClaudeVersion = func() string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, "claude", "--version").Output()
	return string(out)
}

// claudeCodeVersion is the version sent in the user agent, the billing header
// and its hash seed, read once from the installed claude.
var claudeCodeVersion = sync.OnceValue(func() string {
	return pickClaudeCodeVersion(installedClaudeVersion())
})

// pickClaudeCodeVersion takes "2.1.332 (Claude Code)" and keeps the installed
// version unless it is missing, malformed, or older than the fallback.
func pickClaudeCodeVersion(output string) string {
	fields := strings.Fields(output)
	if len(fields) == 0 {
		return fallbackClaudeCodeVersion
	}
	installed, ok := parseVersion(fields[0])
	floor, _ := parseVersion(fallbackClaudeCodeVersion)
	if !ok {
		return fallbackClaudeCodeVersion
	}
	for i := range installed {
		if installed[i] != floor[i] {
			if installed[i] > floor[i] {
				return fields[0]
			}
			return fallbackClaudeCodeVersion
		}
	}
	return fields[0]
}

func parseVersion(s string) ([3]int, bool) {
	var v [3]int
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return v, false
	}
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return v, false
		}
		v[i] = n
	}
	return v, true
}
