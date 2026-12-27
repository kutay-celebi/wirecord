// Package schedule registers the Windows tasks that protect the internet of
// other programs when WARP cannot be reached.
package schedule

import (
	"bytes"
	"encoding/xml"
	"text/template"
)

const (
	// Command and NetworkCommand are the hidden wirecord commands the tasks
	// run: every two minutes, and when a network has just been connected.
	Command        = "guard"
	NetworkCommand = "guard-network"

	timerTask   = "wirecord-guard"
	networkTask = "wirecord-guard-network"
)

const (
	timerTriggers = `<BootTrigger/><TimeTrigger><StartBoundary>2026-01-01T00:00:00</StartBoundary>` +
		`<Repetition><Interval>PT2M</Interval></Repetition></TimeTrigger>`

	// Event 10000 means that a network was connected.
	networkTriggers = `<EventTrigger><Subscription>&lt;QueryList&gt;&lt;Query Id="0"&gt;` +
		`&lt;Select Path="Microsoft-Windows-NetworkProfile/Operational"&gt;*[System[EventID=10000]]&lt;/Select&gt;` +
		`&lt;/Query&gt;&lt;/QueryList&gt;</Subscription></EventTrigger>`
)

// The tasks run as SYSTEM, so standard users may only read them.
var definition = template.Must(template.New("task").Funcs(template.FuncMap{"xml": escape}).Parse(
	`<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
<RegistrationInfo><Description>Pauses the wirecord tunnel while Cloudflare WARP cannot be reached.</Description><SecurityDescriptor>O:BAG:SYD:P(A;;FA;;;SY)(A;;FA;;;BA)(A;;FR;;;BU)</SecurityDescriptor></RegistrationInfo>
<Triggers>{{.Triggers}}</Triggers>
<Principals><Principal id="Author"><UserId>S-1-5-18</UserId><RunLevel>HighestAvailable</RunLevel></Principal></Principals>
<Settings><MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy><DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries><StopIfGoingOnBatteries>false</StopIfGoingOnBatteries><StartWhenAvailable>true</StartWhenAvailable><Hidden>true</Hidden><ExecutionTimeLimit>PT5M</ExecutionTimeLimit></Settings>
<Actions Context="Author"><Exec><Command>{{xml .Program}}</Command><Arguments>{{xml .Command}}</Arguments></Exec></Actions>
</Task>
`))

type task struct {
	name     string
	Triggers string
	Command  string
	Program  string
}

func tasks(program string) []task {
	return []task{
		{timerTask, timerTriggers, Command, program},
		{networkTask, networkTriggers, NetworkCommand, program},
	}
}

func (t task) xml() ([]byte, error) {
	var out bytes.Buffer
	err := definition.Execute(&out, t)
	return out.Bytes(), err
}

func escape(text string) (string, error) {
	var out bytes.Buffer
	err := xml.EscapeText(&out, []byte(text))
	return out.String(), err
}
