package main

import (
	"time"

	"wirecord/internal/desktop"
	"wirecord/internal/i18n"
	"wirecord/internal/release"
)

const (
	// firstSearch lets the tunnel connect first, which interrupts DNS.
	firstSearch  = time.Minute
	searchPeriod = 24 * time.Hour
	searchRetry  = time.Hour
)

// pageError means that the download page could not be opened.
type pageError struct{ err error }

func (e *pageError) Error() string { return "open the download page: " + e.err.Error() }
func (e *pageError) Unwrap() error { return e.err }

// updates knows about versions that came out after this one. The tray app asks
// for them from time to time.
type updates struct {
	found     chan foundVersion
	searching bool
	next      time.Time // Zero when this wirecord has no version.
	newer     string    // Empty when there is none.
	notified  string    // Also when it could not be saved.
}

type foundVersion struct {
	version string
	err     error
}

func newUpdates() updates {
	u := updates{found: make(chan foundVersion, 1)}
	if release.Known(version) {
		u.wait(firstSearch)
	}
	return u
}

// wait also counts the time that the computer sleeps, which only the clock on
// the wall does.
func (u *updates) wait(d time.Duration) { u.next = time.Now().Round(0).Add(d) }

func (t *trayApp) searchUpdate() {
	u := &t.updates
	if u.searching || u.next.IsZero() || time.Now().Before(u.next) {
		return
	}
	u.searching = true
	go func() {
		latest, err := t.computer.LatestVersion()
		u.found <- foundVersion{latest, err}
	}()
}

// finishSearch says nothing about an error. The next search is soon enough.
func (t *trayApp) finishSearch(found foundVersion) {
	u := &t.updates
	u.searching = false
	if found.err != nil {
		u.wait(searchRetry)
		return
	}
	u.wait(searchPeriod)
	u.newer = ""
	if release.Newer(found.version, version) {
		u.newer = found.version
	}
	t.refresh()
	if u.newer == "" {
		// The user can have updated without a click on the notice.
		t.computer.CloseNotice()
		return
	}
	if u.newer == u.notified || u.newer == t.computer.NotifiedVersion() {
		return
	}
	notice := desktop.Notice{
		Title: t.lang.Text(i18n.UpdateTitle, u.newer),
		Text:  t.lang.Text(i18n.UpdateText),
		Open:  t.lang.Text(i18n.UpdateOpen),
		Close: t.lang.Text(i18n.UpdateClose),
		Page:  release.Page,
	}
	if t.computer.ShowNotice(notice) == nil {
		u.notified = u.newer
		// Without it the user sees the notification once more after a restart.
		_ = t.computer.SetNotifiedVersion(u.newer)
	}
}

// updateLabel is what the menu offers.
func (t *trayApp) updateLabel() string {
	if t.updates.newer == "" {
		return ""
	}
	return t.lang.Text(i18n.TrayUpdate, t.updates.newer)
}

func (t *trayApp) openDownloads() {
	if err := t.computer.OpenPage(release.Page); err != nil {
		t.finish(&pageError{err})
		return
	}
	t.computer.CloseNotice()
}

// checkUpdate is only information. An older wirecord can work without a problem.
func (d *diagnosis) checkUpdate() {
	if !release.Known(version) {
		d.line(i18n.DoctorSkipped, i18n.CheckUpdate, i18n.DoctorLocalBuild)
		return
	}
	latest, err := d.computer.LatestVersion()
	switch {
	case err != nil:
		d.line(i18n.DoctorInfo, i18n.CheckUpdate, i18n.DoctorNoAnswer, version)
	case release.Newer(latest, version):
		d.line(i18n.DoctorInfo, i18n.CheckUpdate, i18n.DoctorNewVersion, latest, version, release.Page)
	default:
		d.line(i18n.DoctorOK, i18n.CheckUpdate, i18n.DoctorCurrent, version)
	}
}

// confirmReplacement asks before this program replaces the installed one.
func (a *app) confirmReplacement() (bool, error) {
	// Without a version the question only says that the files are different.
	installed, _ := a.computer.InstalledVersion()
	switch {
	case release.Newer(version, installed):
		return a.confirm(i18n.NewerQuestion, version, installed)
	case release.Newer(installed, version):
		return a.confirm(i18n.OlderQuestion, version, installed)
	default:
		return a.confirm(i18n.UpdateQuestion)
	}
}
