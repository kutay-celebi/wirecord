package wiresock

import (
	"errors"
	"testing"
)

func answer(yes bool, asked *int) func() (bool, error) {
	return func() (bool, error) { *asked++; return yes, nil }
}

type fakeInstaller struct {
	installed bool
	err       error
	broken    bool
	installs  int
}

func (f *fakeInstaller) Find() (Client, bool, error) {
	if !f.installed {
		return Client{}, false, nil
	}
	return Client{Path: "client", Version: "3.10.1.0"}, true, nil
}

func (f *fakeInstaller) Install(func(Stage)) error {
	f.installs++
	f.installed = f.err == nil && !f.broken
	return f.err
}

func TestEnsure(t *testing.T) {
	failure := &InstallError{Code: 1}
	tests := map[string]struct {
		system    fakeInstaller
		accept    bool
		installed bool
		asked     int
		installs  int
		err       error
	}{
		"already installed": {system: fakeInstaller{installed: true}},
		"accepted":          {accept: true, installed: true, asked: 1, installs: 1},
		"declined":          {asked: 1, err: ErrLicenseDeclined},
		"no winget":         {system: fakeInstaller{err: ErrWingetMissing}, accept: true, asked: 1, installs: 1, err: ErrWingetMissing},
		"winget failed":     {system: fakeInstaller{err: failure}, accept: true, asked: 1, installs: 1, err: failure},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			asked := 0
			client, installed, err := Ensure(&test.system, answer(test.accept, &asked), nil)
			if !errors.Is(err, test.err) || installed != test.installed {
				t.Errorf("installed = %t, err = %v", installed, err)
			}
			if (client.Path != "") != (test.err == nil) {
				t.Errorf("client = %+v", client)
			}
			if asked != test.asked || test.system.installs != test.installs {
				t.Errorf("asked %d times, installed %d times", asked, test.system.installs)
			}
		})
	}
}

func TestEnsureChecksThatTheClientExists(t *testing.T) {
	asked := 0
	var failure *InstallError
	if _, installed, err := Ensure(&fakeInstaller{broken: true}, answer(true, &asked), nil); installed || !errors.As(err, &failure) {
		t.Errorf("installed = %t, err = %v", installed, err)
	}
}

const (
	ownConfig   = `C:\ProgramData\wirecord\private\wirecord.conf`
	ownCommand  = `"C:\Program Files\WireSock Secure Connect\sdk\wiresock-client.exe" service -config "` + ownConfig + `" -log-level "error" -network-lock "disabled"`
	otherConfig = `C:\Users\a\AppData\Local\Other Tool\wgcf.conf`
)

func TestServiceOwner(t *testing.T) {
	tests := map[string]struct {
		command string
		config  string
		own     bool
	}{
		"own":               {ownCommand, ownConfig, true},
		"own, other case":   {`x service -CONFIG c:\programdata\WIRECORD\private\wirecord.conf`, `c:\programdata\WIRECORD\private\wirecord.conf`, true},
		"other":             {`"C:\x\wiresock-client.exe" service -config "` + otherConfig + `"`, otherConfig, false},
		"own only fallback": {`x service -fallback-config "` + ownConfig + `" -config "` + otherConfig + `"`, otherConfig, false},
		"own as part":       {`x service -config "` + ownConfig + `.bak"`, ownConfig + ".bak", false},
		"no configuration":  {`C:\x\other.exe`, `C:\x\other.exe`, false},
	}
	for name, test := range tests {
		service := ServiceInfo{Exists: true, Command: test.command}
		if got := service.Config(); got != test.config {
			t.Errorf("%s: config = %q, want %q", name, got, test.config)
		}
		if got := service.Uses(ownConfig); got != test.own {
			t.Errorf("%s: own = %t, want %t", name, got, test.own)
		}
	}
	if (ServiceInfo{}).Uses("") {
		t.Error("a missing service belongs to nobody")
	}
}

func TestClaim(t *testing.T) {
	other := ServiceInfo{Exists: true, Command: `x service -config "` + otherConfig + `"`}
	tests := map[string]struct {
		found  ServiceInfo
		accept bool
		shown  string
		err    error
	}{
		"missing":         {},
		"own":             {found: ServiceInfo{Exists: true, Command: ownCommand}},
		"other, replaced": {found: other, accept: true, shown: otherConfig},
		"other, kept":     {found: other, shown: otherConfig, err: ErrServiceKept},
	}
	for name, test := range tests {
		shown := ""
		err := Claim(test.found, ownConfig, func(config string) (bool, error) { shown = config; return test.accept, nil })
		if !errors.Is(err, test.err) || shown != test.shown {
			t.Errorf("%s: err = %v, shown = %q", name, err, shown)
		}
	}
}

type fakeApp struct {
	state, after AppState
	disconnects  int
}

func (f *fakeApp) State() AppState { return f.state }

func (f *fakeApp) Disconnect() error {
	f.disconnects++
	f.state = f.after
	return nil
}

func TestReleaseApp(t *testing.T) {
	tests := map[string]struct {
		app         fakeApp
		accept      bool
		asked       int
		disconnects int
		released    bool
		err         error
	}{
		"absent":              {app: fakeApp{state: AppAbsent}},
		"disconnected":        {app: fakeApp{state: AppDisconnected}},
		"connected, accepted": {app: fakeApp{AppConnected, AppDisconnected, 0}, accept: true, asked: 1, disconnects: 1, released: true},
		"connected, declined": {app: fakeApp{AppConnected, AppDisconnected, 0}, asked: 1, err: ErrAppKept},
		"unknown, accepted":   {app: fakeApp{AppUnknown, AppUnknown, 0}, accept: true, asked: 1, disconnects: 1, released: true},
		"unknown, declined":   {app: fakeApp{AppUnknown, AppUnknown, 0}, asked: 1, err: ErrAppKept},
		"stays connected":     {app: fakeApp{AppConnected, AppConnected, 0}, accept: true, asked: 1, disconnects: 1, err: ErrAppConnected},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			asked, before := 0, test.app.state
			released, err := ReleaseApp(&test.app, func(shown AppState) (bool, error) {
				asked++
				if shown != before {
					t.Errorf("asked about state %d, want %d", shown, before)
				}
				return test.accept, nil
			})
			if released != test.released || !errors.Is(err, test.err) {
				t.Errorf("released = %t, err = %v", released, err)
			}
			if asked != test.asked || test.app.disconnects != test.disconnects {
				t.Errorf("asked %d times, disconnected %d times", asked, test.app.disconnects)
			}
			if errors.Is(err, ErrAppKept) && test.app.state != before {
				t.Error("the app changed although the user declined")
			}
		})
	}
}

func TestReadAppState(t *testing.T) {
	const list = "Kullan\x8dlabilir profiller:\r\n - wgcf-profile\r\n - i\x9f\r\n"
	tests := map[string]struct {
		list, status string
		want         AppState
	}{
		"Turkish, connected":     {list, "Profil wgcf-profile kullan\x8dlarak sunucuya ba\xa7lan\x8dld\x8d\r\n", AppConnected},
		"English, connecting":    {list, "Establishing connection using profile wgcf-profile\r\n", AppConnected},
		"second profile":         {list, "Connected to server using profile i\x9f\r\n", AppConnected},
		"Turkish, not connected": {list, "Ba\xa7l\x8d de\xa7il\r\nA\xa7 kilitlendi (Kill Switch)\r\n", AppDisconnected},
		"English, not connected": {list, "Not connected\r\n", AppDisconnected},
		"no profiles":            {"Available profiles:\r\n", "Not connected\r\n", AppUnknown},
		"no list":                {"", "Not connected\r\n", AppUnknown},
		"no status":              {list, "\r\n", AppUnknown},
	}
	for name, test := range tests {
		if got := readAppState(test.list, test.status); got != test.want {
			t.Errorf("%s: %d, want %d", name, got, test.want)
		}
	}
}
