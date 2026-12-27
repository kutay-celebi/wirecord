package desktop

import (
	"encoding/xml"
	"strings"
)

// Notice is a notification that stays on the screen until the user closes it.
// A click on it opens Page in the browser.
type Notice struct {
	Title, Text string
	Open, Close string // The buttons.
	Page        string
}

// toast is what Windows calls a notification and how it wants to get one.
func (n Notice) toast() string {
	escape := func(text string) string {
		var escaped strings.Builder
		_ = xml.EscapeText(&escaped, []byte(text))
		return escaped.String()
	}
	page := escape(n.Page)
	// Only a reminder stays, and only when it has a button. Windows opens the
	// page itself, so wirecord does not have to run for that.
	return `<toast scenario="reminder" activationType="protocol" launch="` + page + `">` +
		`<visual><binding template="ToastGeneric"><text>` + escape(n.Title) + `</text><text>` + escape(n.Text) + `</text></binding></visual>` +
		`<actions><action activationType="protocol" content="` + escape(n.Open) + `" arguments="` + page + `"/>` +
		`<action activationType="system" content="` + escape(n.Close) + `" arguments="dismiss"/></actions></toast>`
}
