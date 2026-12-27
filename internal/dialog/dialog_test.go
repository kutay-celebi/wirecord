package dialog

import (
	"strings"
	"testing"
)

func TestWithLinks(t *testing.T) {
	for text, want := range map[string]string{
		"Terms: https://a.example/x?y=1\nAccept?": "Terms: <a href=\"https://a.example/x?y=1\">https://a.example/x?y=1</a>\nAccept?",
		"See https://a.example.":                  `See <a href="https://a.example">https://a.example</a>.`,
		"no link":                                 "no link",
	} {
		if got := withLinks(text); got != want {
			t.Errorf("got %q", got)
		}
	}
}

func TestSplit(t *testing.T) {
	long := strings.Repeat("ş", longestHeading+1)
	for text, want := range map[string][2]string{
		"Continue?":            {"Continue?", ""},
		"Ready\nFirst\nSecond": {"Ready", "First\nSecond"},
		long + "\nContinue?":   {"", long + "\nContinue?"},
		long[2:]:               {long[2:], ""},
	} {
		if heading, content := split(text); [2]string{heading, content} != want {
			t.Errorf("got %q and %q", heading, content)
		}
	}
}
