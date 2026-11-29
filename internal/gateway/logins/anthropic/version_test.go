package anthropic

import "testing"

func TestPickClaudeCodeVersion(t *testing.T) {
	for _, tc := range []struct{ output, want string }{
		{"2.1.332 (Claude Code)\n", "2.1.332"},
		{"2.1.280 (Claude Code)", "2.1.280"},
		{"3.0.0", "3.0.0"},
		{"2.1.257 (Claude Code)", fallbackClaudeCodeVersion},
		{"", fallbackClaudeCodeVersion},
		{"claude: command not found", fallbackClaudeCodeVersion},
		{"2.1.x (Claude Code)", fallbackClaudeCodeVersion},
		{"2.1.-3", fallbackClaudeCodeVersion},
	} {
		if got := pickClaudeCodeVersion(tc.output); got != tc.want {
			t.Errorf("pickClaudeCodeVersion(%q) = %q, want %q", tc.output, got, tc.want)
		}
	}
}
