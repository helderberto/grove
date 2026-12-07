package claude

import "testing"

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
		if got := contentText([]byte(in)); got != want {
			t.Errorf("%s: got %q want %q", in, got, want)
		}
	}
}
