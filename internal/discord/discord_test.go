package discord

import (
	"errors"
	"slices"
	"testing"
)

func TestFoldersCoverEveryVersion(t *testing.T) {
	want := []string{
		`C:\Users\Çağrı\AppData\Local\Discord`,
		`C:\Users\Çağrı\AppData\Local\DiscordPTB`,
		`C:\Users\Çağrı\AppData\Local\DiscordCanary`,
	}
	for _, profile := range []string{`C:\Users\Çağrı`, `C:\Users\Çağrı\`} {
		if got, err := Folders(profile); err != nil || !slices.Equal(got, want) {
			t.Errorf("Folders(%q) = %q, %v", profile, got, err)
		}
	}
}

func TestFoldersRejectComma(t *testing.T) {
	var path *PathError
	if _, err := Folders(`C:\Users\a,b`); !errors.As(err, &path) || path.Path != `C:\Users\a,b` {
		t.Errorf("err = %v, want PathError", err)
	}
}

func TestInstalled(t *testing.T) {
	folders, err := Folders(`C:\Users\a`)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range [][]string{nil, folders[:1], folders[1:], folders} {
		got := Installed(folders, func(pattern string) bool {
			return slices.ContainsFunc(want, func(folder string) bool { return pattern == folder+`\app-*` })
		})
		if !slices.Equal(got, want) {
			t.Errorf("Installed = %q, want %q", got, want)
		}
	}
}

func TestSelectTarget(t *testing.T) {
	user, administrator := User{SID: "S-1-5-21-1", Name: `PC\user`}, User{SID: "S-1-5-21-2", Name: `PC\admin`}
	if got := SelectTarget(user, user); got != (Target{User: user}) {
		t.Errorf("same user: %+v", got)
	}
	if got := SelectTarget(administrator, user); got != (Target{User: user, NeedsConfirmation: true}) {
		t.Errorf("different user: %+v", got)
	}
}
