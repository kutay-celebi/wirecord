package i18n

import (
	"regexp"
	"slices"
	"testing"
)

var verb = regexp.MustCompile(`%(\[\d+\])?[a-zA-Z]`)

func TestLanguagesHaveTheSameMessages(t *testing.T) {
	for lang, texts := range messages {
		for key, english := range messages[English] {
			text, ok := texts[key]
			if !ok || text == "" {
				t.Errorf("%s: %s is missing", lang, key)
				continue
			}
			if got, want := verb.FindAllString(text, -1), verb.FindAllString(english, -1); !slices.Equal(got, want) {
				t.Errorf("%s: %s has placeholders %v, English has %v", lang, key, got, want)
			}
		}
		for key := range texts {
			if _, ok := messages[English][key]; !ok {
				t.Errorf("%s: %s does not exist in English", lang, key)
			}
		}
	}
}

func TestMatch(t *testing.T) {
	tests := map[string]Lang{
		"tr-TR": Turkish,
		"tr":    Turkish,
		"TR-tr": Turkish,
		"en-US": English,
		"de-DE": English,
		"trv":   English,
		"":      English,
	}
	for name, want := range tests {
		if got := Match(name); got != want {
			t.Errorf("Match(%q) = %s, want %s", name, got, want)
		}
	}
}
