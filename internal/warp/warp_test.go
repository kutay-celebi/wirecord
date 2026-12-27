package warp_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"wirecord/internal/warp"
	"wirecord/internal/warp/warptest"
)

func accept() (bool, error)  { return true, nil }
func decline() (bool, error) { return false, nil }

func neverAsk(t *testing.T) func() (bool, error) {
	return func() (bool, error) {
		t.Error("the terms were shown again")
		return false, nil
	}
}

func TestAcceptedTermsCreateAnAccount(t *testing.T) {
	server := warptest.Start(t)
	files := &warptest.Files{}
	connection, err := warp.Open(files, accept)
	if err != nil {
		t.Fatal(err)
	}
	if server.Registrations != 1 {
		t.Errorf("%d registrations, want 1", server.Registrations)
	}
	var saved map[string]string
	if err := json.Unmarshal(files.Data, &saved); err != nil {
		t.Fatal(err)
	}
	if saved["device_id"] != warptest.DeviceID || saved["access_token"] != warptest.Token || saved["private_key"] != string(connection.PrivateKey) {
		t.Errorf("saved account does not match: %v", saved)
	}
	if connection.AddressV4.String() != "172.16.0.2" || connection.AddressV6.String() != "2606:4700:110::2" ||
		connection.Endpoint != "engage.cloudflareclient.com:2408" || connection.PeerPublicKey == "" {
		t.Errorf("connection = %+v", connection)
	}
}

func TestEveryInstallationGetsItsOwnKey(t *testing.T) {
	warptest.Start(t)
	first, err1 := warp.Open(&warptest.Files{}, accept)
	second, err2 := warp.Open(&warptest.Files{}, accept)
	if err := errors.Join(err1, err2); err != nil {
		t.Fatal(err)
	}
	if first.PrivateKey == second.PrivateKey {
		t.Error("two installations share a private key")
	}
}

func TestDeclinedTermsSendNothing(t *testing.T) {
	server := warptest.Start(t)
	files := &warptest.Files{}
	if _, err := warp.Open(files, decline); !errors.Is(err, warp.ErrTermsDeclined) {
		t.Errorf("err = %v, want ErrTermsDeclined", err)
	}
	if server.Registrations != 0 || files.Data != nil {
		t.Errorf("%d registrations, saved %q", server.Registrations, files.Data)
	}
}

func TestStoredAccountIsReused(t *testing.T) {
	server := warptest.Start(t)
	connection, err := warp.Open(&warptest.Files{Data: []byte(warptest.Account)}, neverAsk(t))
	if err != nil || connection.PrivateKey != warptest.PrivateKey {
		t.Errorf("err = %v, same key = %t", err, connection.PrivateKey == warptest.PrivateKey)
	}
	if server.Registrations != 0 {
		t.Errorf("%d registrations, want 0", server.Registrations)
	}
}

func TestUnusableAccountIsReplacedAfterAsking(t *testing.T) {
	const removed = "removed-token"
	accounts := map[string]string{
		"damaged file":       `{"device_id":`,
		"incomplete file":    `{"device_id":"device-1"}`,
		"unknown to the API": strings.Replace(warptest.Account, warptest.Token, removed, 1),
	}
	for name, data := range accounts {
		t.Run(name, func(t *testing.T) {
			server := warptest.Start(t)
			server.DeviceStatus = func(token string) int {
				if token == removed {
					return http.StatusUnauthorized
				}
				return 0
			}
			files := &warptest.Files{Data: []byte(data)}
			if _, err := warp.Open(files, accept); err != nil {
				t.Fatal(err)
			}
			if server.Registrations != 1 || !strings.Contains(string(files.Data), warptest.Token) {
				t.Errorf("%d registrations, new account saved: %t", server.Registrations, strings.Contains(string(files.Data), warptest.Token))
			}
		})
	}
}

func TestFailedRegistrationIsNotRepeatedOrSaved(t *testing.T) {
	tests := map[string]struct {
		prepare func(*warptest.Server)
		check   func(error) bool
		sent    int
	}{
		"rejected":   {func(s *warptest.Server) { s.RegisterStatus = http.StatusTooManyRequests }, rejectedWith(http.StatusTooManyRequests), 1},
		"unexpected": {func(s *warptest.Server) { s.RegisterBody = `{"id":1}` }, rejectedWith(0), 1},
		"offline":    {func(s *warptest.Server) { s.Offline = true }, isNetworkError, 0},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			server := warptest.Start(t)
			test.prepare(server)
			files := &warptest.Files{}
			if _, err := warp.Open(files, accept); !test.check(err) {
				t.Errorf("err = %v", err)
			}
			if server.Registrations != test.sent || files.Data != nil {
				t.Errorf("%d registrations, saved %d bytes", server.Registrations, len(files.Data))
			}
		})
	}
}

func TestAccountSurvivesFailureAfterRegistration(t *testing.T) {
	server := warptest.Start(t)
	server.DeviceStatus = func(string) int { return http.StatusInternalServerError }
	files := &warptest.Files{}
	if _, err := warp.Open(files, accept); !rejectedWith(http.StatusInternalServerError)(err) {
		t.Fatalf("err = %v", err)
	}
	server.DeviceStatus = nil
	if _, err := warp.Open(files, neverAsk(t)); err != nil {
		t.Error(err)
	}
	if server.Registrations != 1 {
		t.Errorf("%d registrations, want 1", server.Registrations)
	}
}

func TestStoredAccountIsKeptOnOtherFailures(t *testing.T) {
	for name, prepare := range map[string]func(*warptest.Server){
		"offline": func(s *warptest.Server) { s.Offline = true },
		"blocked": func(s *warptest.Server) { s.DeviceStatus = func(string) int { return http.StatusForbidden } },
		"address": func(s *warptest.Server) { s.DeviceBody = warptest.DeviceAnswer(`1.1.1.1\nPostUp = calc`) },
	} {
		t.Run(name, func(t *testing.T) {
			server := warptest.Start(t)
			prepare(server)
			files := &warptest.Files{Data: []byte(warptest.Account)}
			if _, err := warp.Open(files, neverAsk(t)); err == nil {
				t.Error("no error")
			}
			if string(files.Data) != warptest.Account || server.Registrations != 0 {
				t.Error("the stored account was replaced")
			}
		})
	}
}

func TestPrintingHidesSecrets(t *testing.T) {
	connection := warp.Connection{PrivateKey: warptest.PrivateKey}
	for _, format := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x"} {
		if text := fmt.Sprintf(format, connection); strings.Contains(text, warptest.PrivateKey[:10]) ||
			strings.Contains(text, fmt.Sprintf("%x", warptest.PrivateKey[:10])) {
			t.Errorf("%s shows the private key", format)
		}
	}
}

func rejectedWith(status int) func(error) bool {
	return func(err error) bool {
		var rejected *warp.RejectedError
		return errors.As(err, &rejected) && rejected.Status == status
	}
}

func isNetworkError(err error) bool {
	var network *warp.NetworkError
	return errors.As(err, &network) && errors.Is(err, warptest.ErrOffline)
}
