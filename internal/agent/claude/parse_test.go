package claude

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
