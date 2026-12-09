package gemini

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContentText(t *testing.T) {
	cases := map[string]string{
		`"plain"`:                     "plain",
		`[{"text":"a"},{"text":"b"}]`: "a b",
		`[{"functionResponse":{}}]`:   "",
		`null`:                        "",
		`42`:                          "",
		``:                            "",
	}
	for in, want := range cases {
		assert.Equal(t, want, contentText([]byte(in)), "input %s", in)
	}
}

func TestIgnoredUserContent(t *testing.T) {
	cases := map[string]bool{
		"<session_context>\nx\n</session_context>": true,
		"  <session_context>x":                     true,
		"":                                         true,
		"   ":                                      true,
		"fix the bug":                              false,
	}
	for in, want := range cases {
		assert.Equal(t, want, ignoredUserContent(in), "input %q", in)
	}
}
