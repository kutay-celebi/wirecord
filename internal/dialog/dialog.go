// Package dialog shows Windows dialogs.
package dialog

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Link finds web addresses, without the punctuation after them.
var Link = regexp.MustCompile(`https://[^\s<>"]*[^\s<>".,;:]`)

// withLinks marks web addresses so that they can be clicked.
func withLinks(text string) string { return Link.ReplaceAllString(text, `<a href="$0">$0</a>`) }

// longestHeading keeps whole paragraphs out of the large font of a heading.
const longestHeading = 80

// split makes the first line the heading when it is short.
func split(text string) (heading, content string) {
	heading, content, _ = strings.Cut(text, "\n")
	if utf8.RuneCountInString(heading) > longestHeading {
		return "", text
	}
	return heading, content
}
