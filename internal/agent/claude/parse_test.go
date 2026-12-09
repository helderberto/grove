package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContentText(t *testing.T) {
	cases := map[string]string{
		`"plain"`: "plain",
		`[{"type":"text","text":"a"},{"type":"text","text":"b"}]`: "a b",
		`[{"type":"tool_result","content":"x"}]`:                  "",
		`null`:                                                    "",
		`42`:                                                      "",
		``:                                                        "",
	}
	for in, want := range cases {
		assert.Equal(t, want, contentText([]byte(in)), "input %s", in)
	}
}

func TestParseFileTranscript(t *testing.T) {
	t.Parallel()
	body := strings.Join([]string{
		`{"type":"user","cwd":"/r","timestamp":"2026-01-01T00:00:00Z","message":{"content":"Fix the Parser"}}`,
		`{"type":"user","cwd":"/r","isMeta":true,"message":{"content":"meta noise"}}`,
		`{"type":"user","cwd":"/r","isSidechain":true,"message":{"content":"side noise"}}`,
		`{"type":"assistant","cwd":"/r","message":{"content":[{"type":"text","text":"Reading Config"},{"type":"tool_use","name":"Edit","input":{"file_path":"/r/a.go"}},{"type":"tool_use","name":"Read","input":{"file_path":"/r/read.go"}},{"type":"tool_use","name":"Write","input":{"file_path":"/r/b.go"}}]}}`,
		`{"type":"assistant","cwd":"/r","message":{"content":[{"type":"tool_use","name":"MultiEdit","input":{"file_path":"/r/a.go"}},{"type":"tool_use","name":"NotebookEdit","input":{"notebook_path":"/r/n.ipynb"}}]}}`,
		`{"type":"user","cwd":"/r","message":{"content":[{"type":"tool_result","content":"result noise"}]}}`,
	}, "\n")
	path := filepath.Join(t.TempDir(), "s.jsonl")
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	s, ok := parseFile(path)
	require.True(t, ok)
	assert.Equal(t, "fix the parser reading config", s.Text)
	assert.Equal(t, []string{"/r/a.go", "/r/b.go", "/r/n.ipynb"}, s.Files)
}
