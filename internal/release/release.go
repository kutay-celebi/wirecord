// Package release finds out which version of wirecord was published last.
package release

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

// Page is where people download the published version.
const Page = "https://github.com/kutay-celebi/wirecord/releases/latest"

const tagURL = "https://github.com/kutay-celebi/wirecord/releases/tag/v"

var (
	// latestURL is asked for the version. A build that tests the updates
	// replaces it with -ldflags -X.
	latestURL = Page
	timeout   = 5 * time.Second
)

// The numbers are short, because the version is shown to the user.
var stable = regexp.MustCompile(`^(0|[1-9]\d{0,4})(\.(0|[1-9]\d{0,4})){2}$`)

// Latest returns the last published version, such as "0.2.0". GitHub redirects
// to it, and leaves out drafts and prereleases. Its API is not used, because
// the requests of everybody behind WARP would count together there.
func Latest() (string, error) {
	request, err := http.NewRequest(http.MethodHead, latestURL, nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("User-Agent", "wirecord")
	client := http.Client{
		Timeout:       timeout,
		Transport:     &http.Transport{Proxy: http.ProxyFromEnvironment, DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	_ = response.Body.Close()
	version, ok := strings.CutPrefix(response.Header.Get("Location"), tagURL)
	if response.StatusCode != http.StatusFound || !ok || !stable.MatchString(version) {
		return "", fmt.Errorf("%s did not lead to a version of wirecord (status %d)", latestURL, response.StatusCode)
	}
	return version, nil
}

// Known reports whether version is a version number. A local build has none.
func Known(version string) bool { return semver.IsValid("v" + version) }

// Newer reports whether version comes after other. Both must be known.
func Newer(version, other string) bool {
	return Known(version) && Known(other) && semver.Compare("v"+version, "v"+other) > 0
}
