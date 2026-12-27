package wiresock

import (
	"fmt"
	"slices"
	"testing"
)

func TestWingetOutput(t *testing.T) {
	const (
		found    = "Found WireSock Secure Connect CLI [NTKERNEL.WireSockVPNClientCLI] Version 3.10.1\r\nMicrosoft is not responsible for packages.\r\n"
		download = "Downloading https://wiresock.net/_api/download-release.php?version=3.10.1.0&channel=winget\r\n"
	)
	for name, test := range map[string]struct {
		output string
		want   []Stage
	}{
		"nothing":         {"", nil},
		"not found":       {"No package found\r\n", nil},
		"no download":     {found, nil},
		"half a line":     {found + "Downloading https://wire", nil},
		"downloading":     {found + download, []Stage{Downloading}},
		"another address": {"See https://a.example for the terms\r\n" + found, nil},
		"all":             {found + download + "Kurucu karması başarıyla doğrulandı\r\nInstalling\r\nDone\r\n", []Stage{Downloading, Installing}},
		"with bars": {found + "   - \r   \\ \r" + download + "\r  ██████▒▒▒▒  1024 KB / 4.68 MB\r  ██████████  100%\r\n   | \r",
			[]Stage{Downloading}},
	} {
		for _, size := range []int{1, 7, 10000} {
			var got []Stage
			out := &wingetOutput{report: func(stage Stage) { got = append(got, stage) }}
			for part := range slices.Chunk([]byte(test.output), size) {
				fmt.Fprintf(out, "%s", part)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("%s in parts of %d: %v, want %v", name, size, got, test.want)
			}
		}
	}
}
