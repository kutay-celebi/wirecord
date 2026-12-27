package release

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func serve(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(handler)
	original := latestURL
	latestURL = server.URL + "/releases/latest"
	t.Cleanup(func() { server.Close(); latestURL = original })
}

func TestLatest(t *testing.T) {
	const releases = "https://github.com/kutay-celebi/wirecord/releases"
	tests := map[string]struct {
		status   int
		location string
		want     string
	}{
		"published":          {http.StatusFound, releases + "/tag/v0.2.0", "0.2.0"},
		"long numbers":       {http.StatusFound, releases + "/tag/v10.20.30", "10.20.30"},
		"private repository": {http.StatusNotFound, "", ""},
		"nothing published":  {http.StatusFound, releases, ""},
		"too many requests":  {http.StatusTooManyRequests, "", ""},
		"no redirect":        {http.StatusOK, releases + "/tag/v0.2.0", ""},
		"other repository":   {http.StatusFound, "https://github.com/somebody/wirecord/releases/tag/v0.2.0", ""},
		"other site":         {http.StatusFound, "https://example.com/?" + releases + "/tag/v0.2.0", ""},
		"prerelease":         {http.StatusFound, releases + "/tag/v0.2.0-rc.1", ""},
		"text after it":      {http.StatusFound, releases + "/tag/v0.2.0 is out", ""},
		"line after it":      {http.StatusFound, releases + "/tag/v0.2.0%0A", ""},
		"two numbers":        {http.StatusFound, releases + "/tag/v0.2", ""},
		"leading zero":       {http.StatusFound, releases + "/tag/v0.02.0", ""},
		"endless number":     {http.StatusFound, releases + "/tag/v0.2." + strings.Repeat("1", 200), ""},
		"no version":         {http.StatusFound, releases + "/tag/latest", ""},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			serve(t, func(w http.ResponseWriter, _ *http.Request) {
				if test.location != "" {
					w.Header().Set("Location", test.location)
				}
				w.WriteHeader(test.status)
			})
			version, err := Latest()
			if version != test.want || (err == nil) != (test.want != "") {
				t.Errorf("%q, %v, want %q", version, err, test.want)
			}
		})
	}
}

func TestRequestTellsNothingAboutTheComputer(t *testing.T) {
	var request *http.Request
	serve(t, func(_ http.ResponseWriter, r *http.Request) { request = r })
	_, _ = Latest()
	if request == nil {
		t.Fatal("nothing was sent")
	}
	if request.URL.String() != "/releases/latest" || request.UserAgent() != "wirecord" || request.ContentLength != 0 {
		t.Errorf("%s from %q with %d bytes", request.URL, request.UserAgent(), request.ContentLength)
	}
	for name := range request.Header {
		if name != "User-Agent" && name != "Connection" {
			t.Errorf("the request has a header %s", name)
		}
	}
}

func TestLatestWithoutAnswer(t *testing.T) {
	original := timeout
	timeout = 100 * time.Millisecond
	defer func() { timeout = original }()
	stop := make(chan struct{})
	serve(t, func(http.ResponseWriter, *http.Request) { <-stop })
	defer close(stop)
	if version, err := Latest(); err == nil {
		t.Errorf("got %q", version)
	}
}

func TestLatestOffline(t *testing.T) {
	server := httptest.NewServer(nil)
	server.Close()
	original := latestURL
	latestURL = server.URL
	defer func() { latestURL = original }()
	if version, err := Latest(); err == nil {
		t.Errorf("got %q", version)
	}
}

func TestNewer(t *testing.T) {
	for _, test := range []struct {
		version, other string
		want           bool
	}{
		{"0.2.0", "0.1.0", true},
		{"0.10.0", "0.9.0", true},
		{"0.1.0", "0.1.0", false},
		{"0.1.0", "0.2.0", false},
		{"0.2.0", "0.2.0-rc.1", true},
		{"0.2.0-rc.1", "0.2.0", false},
		{"0.2.0", "dev", false},
		{"dev", "0.2.0", false},
		{"0.2.0", "", false},
	} {
		if got := Newer(test.version, test.other); got != test.want {
			t.Errorf("Newer(%q, %q) = %t", test.version, test.other, got)
		}
	}
}
