package redact

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedact(t *testing.T) {
	t.Parallel()
	filler := strings.Repeat("a1B2", 8)
	cases := []struct {
		name, in, want string
	}{
		{"openai style", "key " + "sk" + "-" + filler + " end", "key [redacted] end"},
		{"anthropic style", "sk" + "-ant" + "-" + "api03" + "-" + filler, "[redacted]"},
		{"github classic", "ghp" + "_" + filler + " x", "[redacted] x"},
		{"github fine grained", "github" + "_pat_" + filler, "[redacted]"},
		{"slack bot", "xox" + "b-" + "123456789012-" + "abcdefghij", "[redacted]"},
		{"slack user", "xox" + "p-" + "123456789012-" + "abcdefghij", "[redacted]"},
		{"aws access key", "id=" + "AK" + "IA" + "ABCDEFGHIJKLMNOP", "id=[redacted]"},
		{"private key block", "-----BEGIN " + "RSA PRIVATE KEY-----\nabc\ndef\n-----END " + "RSA PRIVATE KEY----- after", "[redacted] after"},
		{"private key header only", "-----BEGIN " + "OPENSSH PRIVATE KEY-----\nrest", "[redacted]\nrest"},
		{"jwt", "tok " + "eyJ" + "hbGciOi" + "." + "eyJ" + "zdWIiOiIx" + "." + "sig" + "nature1", "tok [redacted]"},
		{"long hex", "sha " + strings.Repeat("deadbeef", 4) + " ok", "sha [redacted] ok"},
		{"long base64", "b " + "Qm9v" + "QmFy" + "QmF6" + "UXV4" + "MTIz" + "NDU2" + "Nzg5" + "QUJD" + "+/==", "b [redacted]"},
		{"plain text kept", "fix the parser in internal/agent/claude/parse.go", "fix the parser in internal/agent/claude/parse.go"},
		{"long path kept", "/Users/someone/workspace/project/internal/agent/claude/transcript", "/Users/someone/workspace/project/internal/agent/claude/transcript"},
		{"kebab name kept", "feat-learn-extract-knowledge-from-sessions-locally", "feat-learn-extract-knowledge-from-sessions-locally"},
		{"short hex kept", "commit abc1234", "commit abc1234"},
		{"several", "a " + "ghp" + "_" + filler + " b " + "AK" + "IA" + "ABCDEFGHIJKLMNOP", "a [redacted] b [redacted]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, Text(tc.in))
		})
	}
}
