package wiresock

import (
	"bytes"
	"regexp"
	"strings"
)

// wingetOutput finds out from the output of winget install how far it is. The
// texts are in the language of Windows, so only what is the same in all
// languages counts: the address is in the line about the download, and the next
// line comes when the file is there.
type wingetOutput struct {
	report func(Stage)
	stage  Stage
	line   []byte
}

// wingetBar finds the progress bars that some versions print.
var wingetBar = regexp.MustCompile(`[█▒]|\d\s*([KMG]?B|%)`)

func (o *wingetOutput) Write(data []byte) (int, error) {
	for _, b := range data {
		if b != '\n' && b != '\r' {
			o.line = append(o.line, b)
			continue
		}
		o.read(string(bytes.TrimSpace(o.line)))
		o.line = o.line[:0]
	}
	return len(data), nil
}

func (o *wingetOutput) read(line string) {
	switch {
	case o.stage == Searching && strings.HasPrefix(line[strings.LastIndex(line, " ")+1:], "https://"):
		o.stage = Downloading
	// The spinner has only one character.
	case o.stage == Downloading && len(line) > 1 && !wingetBar.MatchString(line):
		o.stage = Installing
	default:
		return
	}
	o.report(o.stage)
}
