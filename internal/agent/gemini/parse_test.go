package gemini

import "testing"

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
		if got := contentText([]byte(in)); got != want {
			t.Errorf("%s: got %q want %q", in, got, want)
		}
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
		if got := ignoredUserContent(in); got != want {
			t.Errorf("%q: got %v want %v", in, got, want)
		}
	}
}
