package tray

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"wirecord/internal/i18n"
)

type testSetup struct {
	*setupPanel
	chosen   []int
	followed []string
}

func openSetupPanel(look SetupLook) *testSetup {
	p := &testSetup{}
	p.setupPanel = newSetupPanel(1, func(i int) { p.chosen = append(p.chosen, i) }, func(link string) { p.followed = append(p.followed, link) })
	p.setLook(look)
	p.wait()
	return p
}

func (p *testSetup) wait() {
	for range 200 {
		p.step(0.02)
	}
}

func (p *testSetup) in(b box) point {
	return point{(b.left + b.right) / 2, (b.top + b.bottom) / 2}.add(p.corner())
}

func (p *testSetup) click(at point) {
	p.press(at)
	p.release(at)
}

func setupLook(lang i18n.Lang, running int, details ...string) SetupLook {
	look := SetupLook{Title: lang.Text(i18n.SetupRunning)}
	for i, name := range []i18n.Key{i18n.StepAdmin, i18n.StepFiles, i18n.StepWiresock, i18n.StepAccount, i18n.StepService, i18n.StepConnect} {
		step := SetupStep{Name: lang.Text(name)}
		if i < len(details) {
			step.Detail = details[i]
		}
		if i < running {
			step.State = StepDone
		} else if i == running {
			step.State = StepRunning
		}
		look.Steps = append(look.Steps, step)
	}
	return look
}

func question(lang i18n.Lang) SetupLook {
	look := setupLook(lang, 2, "", lang.Text(i18n.FilesReady))
	look.Text = lang.Text(i18n.WiresockQuestion, "https://wiresock.net/license/wiresock_eula")
	look.Choices = []string{lang.Text(i18n.ChoiceYes), lang.Text(i18n.ChoiceNo)}
	return look
}

func TestSetupButtons(t *testing.T) {
	p := openSetupPanel(question(i18n.English))
	yes, no := p.in(p.button(0)), p.in(p.button(1))
	if yes.x <= no.x || !p.active(yes) || !p.active(no) || p.active(p.corner().add(point{10, 10})) {
		t.Errorf("yes at %v, no at %v", yes, no)
	}
	p.move(yes)
	if p.buttonAt(p.hand) != 0 {
		t.Error("the button does not react to the pointer")
	}
	p.leave()
	if p.buttonAt(p.hand) != -1 {
		t.Error("the button still reacts after the pointer has left")
	}
	p.press(yes)
	p.release(no)
	if len(p.chosen) != 0 {
		t.Errorf("a slip chose %v", p.chosen)
	}
	p.click(yes)
	p.click(no)
	if !slices.Equal(p.chosen, []int{0}) {
		t.Errorf("chosen %v, want only the first click", p.chosen)
	}
}

func TestSetupLink(t *testing.T) {
	p := openSetupPanel(question(i18n.English))
	for _, piece := range p.text.pieces {
		if piece.link == "" {
			continue
		}
		top := p.textTop() + piece.top
		p.click(p.in(box{setupPadding + piece.x, top, setupPadding + piece.x + piece.width, top + sheetLine}))
	}
	if !slices.Equal(p.followed, []string{"https://wiresock.net/license/wiresock_eula"}) || len(p.chosen) != 0 {
		t.Errorf("followed %q, chosen %v", p.followed, p.chosen)
	}
}

func TestSetupKeys(t *testing.T) {
	for name, test := range map[string]struct {
		keys []key
		want []int
	}{
		"nothing is chosen in advance": {[]key{keyChoose}, nil},
		"yes":                          {[]key{keyDown, keyChoose}, []int{0}},
		"no":                           {[]key{keyDown, keyDown, keyChoose}, []int{1}},
		"round and back":               {[]key{keyDown, keyUp, keyChoose}, []int{1}},
		"escape":                       {[]key{keyClose}, []int{1}},
		"only once":                    {[]key{keyClose, keyClose}, []int{1}},
	} {
		p := openSetupPanel(question(i18n.English))
		for _, k := range test.keys {
			p.typed(k)
		}
		if !slices.Equal(p.chosen, test.want) {
			t.Errorf("%s: chosen %v, want %v", name, p.chosen, test.want)
		}
	}
	p := openSetupPanel(setupLook(i18n.English, 2))
	p.typed(keyDown)
	p.typed(keyChoose)
	p.typed(keyClose)
	p.dismiss()
	if len(p.chosen) != 0 || p.closed {
		t.Error("running work was interrupted")
	}
}

func TestSetupTime(t *testing.T) {
	p := openSetupPanel(setupLook(i18n.English, 2))
	if p.worked < 3.9 || !p.moving() {
		t.Errorf("worked %v, moving %t", p.worked, p.moving())
	}
	p.setLook(question(i18n.English))
	before := p.worked
	p.wait()
	if p.worked != before || p.moving() {
		t.Errorf("a question counted: %v after %v, moving %t", p.worked, before, p.moving())
	}
	p.setLook(setupLook(i18n.English, 3))
	if p.worked != 0 {
		t.Errorf("the next step starts at %v", p.worked)
	}
	p.close()
	p.wait()
	if !p.gone() {
		t.Error("the window stays")
	}
}

func TestSetupWithoutAnimations(t *testing.T) {
	p := openSetupPanel(setupLook(i18n.English, 1))
	p.still = true
	p.setLook(question(i18n.English))
	if p.sheet != p.sheetHeight() || p.done[1] != 1 || p.moving() {
		t.Errorf("sheet %v of %v, done %v", p.sheet, p.sheetHeight(), p.done)
	}
	p.close()
	if !p.gone() {
		t.Error("the window stays")
	}
}

func TestLayout(t *testing.T) {
	c := newCanvas(10, 10, 1)
	const width = 200
	text := "See https://a.example/terms. ok\n\n" + `C:\Users\a\AppData\Local\Some Tool\with\a\very\long\path\that\never\ends\wgcf.conf`
	got := c.layout(sheetStyle, text, width, sheetLine)
	var joined string
	for _, piece := range got.pieces {
		joined += piece.text
		if piece.x+piece.width > width {
			t.Errorf("%q is too wide", piece.text)
		}
		if link := "https://a.example/terms"; piece.link != "" && (piece.link != link || piece.text != link) {
			t.Errorf("link %q, text %q", piece.link, piece.text)
		}
	}
	if want := `Seehttps://a.example/terms.okC:\Users\a\AppData\Local\SomeTool\with\a\very\long\path\that\never\ends\wgcf.conf`; joined != want {
		t.Errorf("got %q", joined)
	}
	last := got.pieces[len(got.pieces)-1].top
	if got.pieces[0].top != 0 || last < 3.5*sheetLine || got.height != last+sheetLine {
		t.Errorf("height %v, last line at %v", got.height, last)
	}
}

// setupLooks are the looks that need the most room.
func setupLooks(lang i18n.Lang) map[string]SetupLook {
	yes, no, ok := lang.Text(i18n.ChoiceYes), lang.Text(i18n.ChoiceNo), lang.Text(i18n.ChoiceOK)
	details := []string{"", lang.Text(i18n.FilesReady), lang.Text(i18n.WiresockInstalled, "3.10.1.0"), lang.Text(i18n.AccountOpened),
		lang.Text(i18n.ServicesReady), ""}
	title, result, _ := strings.Cut(lang.Text(i18n.SetupFinished), "\n")
	notes := "\n\n" + lang.Text(i18n.DiscordMissing) + "\n\n" + lang.Text(i18n.AppAutoConnect) + "\n\n" + lang.Text(i18n.OpenFromStart)

	first := setupLook(lang, -1)
	first.Title, first.Text, first.Choices = lang.Text(i18n.SetupQuestion), lang.Text(i18n.DNSNotice), []string{yes, no}

	newer, older := first, first
	newer.Title, newer.Text, _ = strings.Cut(lang.Text(i18n.NewerQuestion, "10.20.30", "10.20.30-rc.1"), "\n")
	older.Title, older.Text, _ = strings.Cut(lang.Text(i18n.OlderQuestion, "10.20.30", "10.20.31"), "\n")

	admin := setupLook(lang, 0, lang.Text(i18n.AdminNotice))
	loading := setupLook(lang, 2, append(details[:2:2], lang.Text(i18n.WiresockDownloading))...)

	service := setupLook(lang, 4, details[:4]...)
	service.Text = lang.Text(i18n.ServiceQuestion, `C:\Users\somebody\AppData\Local\Another Tool\profiles\wgcf-profile.conf`)
	service.Choices = []string{yes, no}

	masking := setupLook(lang, 5, append(details[:5:5], lang.Text(i18n.MaskingTry, i18n.MaskingJunk, i18n.MaskingQUIC))...)
	masking.Text = lang.Text(i18n.DiscordMissing)

	failed := setupLook(lang, 5, details[:5]...)
	failed.Title, failed.Steps[5].State = lang.Text(i18n.SetupFailed), StepFailed
	tried := lang.Text(i18n.MaskingPlain) + ", " + lang.Text(i18n.MaskingJunk) + ", " + lang.Text(i18n.MaskingQUIC)
	failed.Text = lang.Text(i18n.SetupStopped, i18n.StepConnect, lang.Text(i18n.ConnectFailed, tried)) + "\n\n" + lang.Text(i18n.SetupRetry)
	failed.Choices = []string{ok}

	finished := setupLook(lang, 6, details...)
	finished.Title, finished.Text, finished.Choices = title, result, []string{ok}
	finishedNotes := finished
	finishedNotes.Text += notes

	return map[string]SetupLook{
		"1 first": first, "2 admin": admin, "3 question": question(lang), "4 loading": loading, "5 service": service, "6 masking": masking,
		"7 finished": finished, "8 failed": failed, "9 finished with notes": finishedNotes,
		"10 newer": newer, "11 older": older,
	}
}

func TestSetupFits(t *testing.T) {
	for _, lang := range i18n.Languages {
		for name, look := range setupLooks(lang) {
			p := openSetupPanel(look)
			t.Logf("%s %s: %v", lang, name, p.height())
			if p.height() > setupMaxHeight {
				t.Errorf("%s %s: %v is too high", lang, name, p.height())
			}
			if p.canvas.width(p.titleStyle(), look.Title) > setupTextWidth {
				t.Errorf("%s %s: the title is too long", lang, name)
			}
			p.draw()
			if folder := os.Getenv("WIRECORD_PICTURES"); folder != "" {
				file, err := os.Create(filepath.Join(folder, string(lang)+" "+name+".png"))
				if err != nil {
					t.Fatal(err)
				}
				if err := png.Encode(file, p.canvas.image); err != nil {
					t.Fatal(err)
				}
				_ = file.Close()
			}
		}
	}
}

func BenchmarkSetup(b *testing.B) {
	p := openSetupPanel(setupLook(i18n.English, 2))
	p.canvas = newCanvas(setupWindowWidth, setupWindowHeight, 1.5)
	for b.Loop() {
		p.step(0.016)
		p.draw()
	}
}
