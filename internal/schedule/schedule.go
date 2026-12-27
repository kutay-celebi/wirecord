// Package schedule registers the Windows tasks of wirecord. Some protect the
// internet of other programs when WARP cannot be reached. The others let one
// user start and stop the tunnel without administrator rights.
package schedule

import (
	"bytes"
	"encoding/xml"
	"text/template"
)

const (
	// Command and NetworkCommand are the hidden wirecord commands the guard
	// tasks run: every two minutes, and when a network has just been connected.
	Command        = "guard"
	NetworkCommand = "guard-network"

	// CommandPrefix comes before the name of an action to make the hidden
	// wirecord command its task runs.
	CommandPrefix = "task-"

	// Tray opens the tray app and TrayLogon runs when the user signs in.
	Tray      = "tray"
	TrayLogon = "tray-logon"

	namePrefix = "wirecord-"
)

// Actions are the privileged actions that the user of the tunnel may start.
var Actions = []string{"up", "down", "autostart-on", "autostart-off"}

const (
	timerTriggers = `<BootTrigger/><TimeTrigger><StartBoundary>2026-01-01T00:00:00</StartBoundary>` +
		`<Repetition><Interval>PT2M</Interval></Repetition></TimeTrigger>`

	// Event 10000 means that a network was connected.
	networkTriggers = `<EventTrigger><Subscription>&lt;QueryList&gt;&lt;Query Id="0"&gt;` +
		`&lt;Select Path="Microsoft-Windows-NetworkProfile/Operational"&gt;*[System[EventID=10000]]&lt;/Select&gt;` +
		`&lt;/Query&gt;&lt;/QueryList&gt;</Subscription></EventTrigger>`

	system = "S-1-5-18"

	guardDescription  = "Pauses the wirecord tunnel while Cloudflare WARP cannot be reached."
	actionDescription = "Starts or stops the wirecord tunnel for its user."
	trayDescription   = "Shows wirecord in the notification area."
)

// Tasks that run as SYSTEM may only be read by standard users, and started by
// Starter if there is one. By default Windows would not start a task on battery
// power and would end the tray app after three days.
var definition = template.Must(template.New("task").Funcs(template.FuncMap{"xml": escape}).Parse(
	`<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
<RegistrationInfo><Description>{{.Description}}</Description><SecurityDescriptor>O:BAG:SYD:P(A;;FA;;;SY)(A;;FA;;;BA)(A;;FR;;;BU){{with .Starter}}(A;;GRGX;;;{{xml .}}){{end}}</SecurityDescriptor></RegistrationInfo>
<Triggers>{{.Triggers}}{{with .LogonOf}}<LogonTrigger><UserId>{{xml .}}</UserId></LogonTrigger>{{end}}</Triggers>
<Principals><Principal id="Author"><UserId>{{xml .RunAs}}</UserId>{{if .Interactive}}<LogonType>InteractiveToken</LogonType><RunLevel>LeastPrivilege</RunLevel>{{else}}<RunLevel>HighestAvailable</RunLevel>{{end}}</Principal></Principals>
<Settings><MultipleInstancesPolicy>{{if .Queue}}Queue{{else}}IgnoreNew{{end}}</MultipleInstancesPolicy><DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries><StopIfGoingOnBatteries>false</StopIfGoingOnBatteries><StartWhenAvailable>true</StartWhenAvailable><Hidden>true</Hidden><ExecutionTimeLimit>{{if .Interactive}}PT0S{{else}}PT5M{{end}}</ExecutionTimeLimit></Settings>
<Actions Context="Author"><Exec><Command>{{xml .Program}}</Command><Arguments>{{xml .Command}}</Arguments></Exec></Actions>
</Task>
`))

type task struct {
	name        string
	Description string
	Program     string
	Command     string
	RunAs       string
	Interactive bool // Runs on the desktop of RunAs with that user's rights.
	Starter     string
	Queue       bool
	Triggers    string
	LogonOf     string
}

func guardTasks(program string) []task {
	guard := task{Description: guardDescription, Program: program, RunAs: system}
	timer, network := guard, guard
	timer.name, timer.Command, timer.Triggers = namePrefix+Command, Command, timerTriggers
	network.name, network.Command, network.Triggers = namePrefix+NetworkCommand, NetworkCommand, networkTriggers
	return []task{timer, network}
}

// userTasks are the tasks of the user whose Discord is tunneled.
func userTasks(program, user string) []task {
	var tasks []task
	for _, action := range Actions {
		tasks = append(tasks, task{
			name: namePrefix + action, Description: actionDescription, Program: program,
			Command: CommandPrefix + action, RunAs: system, Starter: user, Queue: true,
		})
	}
	tray := task{Description: trayDescription, Program: program, RunAs: user, Interactive: true, Starter: user}
	open, logon := tray, tray
	open.name, open.Command = namePrefix+Tray, Tray
	logon.name, logon.Command, logon.LogonOf = namePrefix+TrayLogon, TrayLogon, user
	return append(tasks, open, logon)
}

func allTasks(guard, program, user string) []task {
	return append(guardTasks(guard), userTasks(program, user)...)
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
