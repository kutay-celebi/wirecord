package schedule

import (
	"encoding/xml"
	"testing"
)

func TestTasksAreValid(t *testing.T) {
	const program = `C:\Program Files\R&D <x>\wirecord-guard.exe`
	names := map[string]bool{}
	for _, task := range tasks(program) {
		data, err := task.xml()
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			User      string `xml:"Principals>Principal>UserId"`
			Command   string `xml:"Actions>Exec>Command"`
			Arguments string `xml:"Actions>Exec>Arguments"`
			Interval  string `xml:"Triggers>TimeTrigger>Repetition>Interval"`
			Event     string `xml:"Triggers>EventTrigger>Subscription"`
		}
		if err := xml.Unmarshal(data, &got); err != nil {
			t.Fatalf("%s: %v\n%s", task.name, err, data)
		}
		if got.User != "S-1-5-18" || got.Command != program || got.Arguments != task.Command {
			t.Errorf("%s: %+v", task.name, got)
		}
		if (got.Interval == "PT2M") == (got.Event != "") {
			t.Errorf("%s: triggers %+v", task.name, got)
		}
		names[task.name] = true
	}
	if len(names) != 2 {
		t.Errorf("names = %v", names)
	}
}
