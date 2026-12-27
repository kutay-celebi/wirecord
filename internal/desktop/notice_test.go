package desktop

import (
	"encoding/xml"
	"testing"
)

func TestNoticeText(t *testing.T) {
	want := Notice{Title: `<wirecord> "0.2.0"`, Text: "İndirme & menü", Open: "Aç", Close: "Kapat", Page: "https://example.com/?a=1&b=2"}
	type action struct {
		Type string `xml:"activationType,attr"`
		Text string `xml:"content,attr"`
		Page string `xml:"arguments,attr"`
	}
	var toast struct {
		Scenario string   `xml:"scenario,attr"`
		Type     string   `xml:"activationType,attr"`
		Page     string   `xml:"launch,attr"`
		Texts    []string `xml:"visual>binding>text"`
		Actions  []action `xml:"actions>action"`
	}
	if err := xml.Unmarshal([]byte(want.toast()), &toast); err != nil {
		t.Fatal(err)
	}
	if toast.Scenario != "reminder" || toast.Type != "protocol" || toast.Page != want.Page {
		t.Errorf("%+v", toast)
	}
	if len(toast.Texts) != 2 || toast.Texts[0] != want.Title || toast.Texts[1] != want.Text {
		t.Errorf("texts %q", toast.Texts)
	}
	if len(toast.Actions) != 2 || toast.Actions[0] != (action{"protocol", want.Open, want.Page}) ||
		toast.Actions[1] != (action{"system", want.Close, "dismiss"}) {
		t.Errorf("buttons %+v", toast.Actions)
	}
}
