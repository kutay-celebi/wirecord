package schedule

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestTasksAreValid(t *testing.T) {
	const (
		guard   = `C:\Program Files\R&D <x>\wirecord-guard.exe`
		program = `C:\Program Files\R&D <x>\wirecord.exe`
		user    = "S-1-5-21-1-2-3-1001"
	)
	type want struct {
		program, command, user string
		starter, tray          bool
	}
	wanted := map[string]want{
		"wirecord-guard":         {guard, "guard", system, false, false},
		"wirecord-guard-network": {guard, "guard-network", system, false, false},
		"wirecord-up":            {program, "task-up", system, true, false},
		"wirecord-down":          {program, "task-down", system, true, false},
		"wirecord-autostart-on":  {program, "task-autostart-on", system, true, false},
		"wirecord-autostart-off": {program, "task-autostart-off", system, true, false},
		"wirecord-tray":          {program, "tray", user, true, true},
		"wirecord-tray-logon":    {program, "tray-logon", user, true, true},
	}
	tasks := allTasks(guard, program, user)
	if len(tasks) != len(wanted) {
		t.Errorf("%d tasks, want %d", len(tasks), len(wanted))
	}
	for _, task := range tasks {
		want, ok := wanted[task.name]
		if !ok {
			t.Errorf("%s is not expected", task.name)
			continue
		}
		data, err := task.xml()
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Security  string `xml:"RegistrationInfo>SecurityDescriptor"`
			User      string `xml:"Principals>Principal>UserId"`
			Level     string `xml:"Principals>Principal>RunLevel"`
			LogonType string `xml:"Principals>Principal>LogonType"`
			Command   string `xml:"Actions>Exec>Command"`
			Arguments string `xml:"Actions>Exec>Arguments"`
			Interval  string `xml:"Triggers>TimeTrigger>Repetition>Interval"`
			Event     string `xml:"Triggers>EventTrigger>Subscription"`
			Logon     string `xml:"Triggers>LogonTrigger>UserId"`
			Limit     string `xml:"Settings>ExecutionTimeLimit"`
			Instances string `xml:"Settings>MultipleInstancesPolicy"`
			Battery   string `xml:"Settings>DisallowStartIfOnBatteries"`
			OnBattery string `xml:"Settings>StopIfGoingOnBatteries"`
		}
		if err := xml.Unmarshal(data, &got); err != nil {
			t.Fatalf("%s: %v\n%s", task.name, err, data)
		}
		if got.User != want.user || got.Command != want.program || got.Arguments != want.command {
			t.Errorf("%s: %+v", task.name, got)
		}
		security := "O:BAG:SYD:P(A;;FA;;;SY)(A;;FA;;;BA)(A;;FR;;;BU)"
		if want.starter {
			security += "(A;;GRGX;;;" + user + ")"
		}
		if got.Security != security {
			t.Errorf("%s: security %s", task.name, got.Security)
		}
		level, logonType, limit := "HighestAvailable", "", "PT5M"
		if want.tray {
			level, logonType, limit = "LeastPrivilege", "InteractiveToken", "PT0S"
		}
		if got.Level != level || got.LogonType != logonType || got.Limit != limit || got.Battery != "false" || got.OnBattery != "false" {
			t.Errorf("%s: %+v", task.name, got)
		}
		// Only what is started by hand may wait for the run before it.
		if queued := got.Instances == "Queue"; queued != (want.starter && !want.tray) {
			t.Errorf("%s: %s", task.name, got.Instances)
		}
		if (got.Interval == "PT2M") != (task.name == "wirecord-guard") || (got.Event != "") != (task.name == "wirecord-guard-network") ||
			(got.Logon == user) != strings.HasSuffix(task.name, "-logon") {
			t.Errorf("%s: triggers %+v", task.name, got)
		}
	}
}
