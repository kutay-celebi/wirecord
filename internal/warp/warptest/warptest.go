// Package warptest replaces Cloudflare's API with a local server in tests.
package warptest

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ViRb3/wgcf/v2/cloudflare"
)

const (
	DeviceID   = "device-1"
	Token      = "token-that-must-stay-hidden"
	PrivateKey = "yAnz5TF+lXXJte14tji3zlMNq+hd2rYUIgJBgB3fBmk="
	Account    = `{"device_id":"` + DeviceID + `","access_token":"` + Token + `","private_key":"` + PrivateKey + `"}`
)

// ErrOffline is the cause of every failed request after Offline is set.
var ErrOffline = errors.New("no route to host")

// Server counts requests. A zero status means success.
type Server struct {
	RegisterStatus int
	DeviceStatus   func(token string) int
	DeviceBody     string
	RegisterBody   string
	Offline        bool

	Registrations int
}

func Start(t *testing.T) *Server {
	t.Helper()
	s := &Server{}
	server := httptest.NewServer(s)
	transport := cloudflare.DefaultTransport
	original := transport.DialTLSContext
	transport.DialTLSContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
		if s.Offline {
			return nil, ErrOffline
		}
		return new(net.Dialer).DialContext(ctx, "tcp", server.Listener.Addr().String())
	}
	t.Cleanup(func() {
		transport.CloseIdleConnections()
		transport.DialTLSContext = original
		server.Close()
	})
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	status, body := 0, ""
	switch {
	case r.Method == http.MethodPost:
		s.Registrations++
		status, body = s.RegisterStatus, s.RegisterBody
		if body == "" {
			body = registerBody
		}
	case strings.HasSuffix(r.URL.Path, "/"+DeviceID):
		if s.DeviceStatus != nil {
			status = s.DeviceStatus(token)
		}
		body = s.DeviceBody
		if body == "" {
			body = DeviceAnswer("172.16.0.2")
		}
	default:
		status = http.StatusNotFound
	}
	w.Header().Set("Content-Type", "application/json")
	if status != 0 {
		w.WriteHeader(status)
		// A real error page could repeat what was sent to it.
		body = fmt.Sprintf(`{"errors":[{"message":"bad token %s %s"}]}`, token, Token)
	}
	fmt.Fprint(w, body)
}

// Files keeps the account in memory.
type Files struct {
	Data []byte
	Err  error
}

func (f *Files) ReadAccount() ([]byte, error) {
	if f.Data == nil {
		return nil, fs.ErrNotExist
	}
	return f.Data, nil
}

func (f *Files) WriteAccount(data []byte) error {
	if f.Err != nil {
		return f.Err
	}
	f.Data = data
	return nil
}

const registerBody = `{"id":"` + DeviceID + `","token":"` + Token + `","key_type":"curve25519",` +
	`"tunnel_type":"wireguard","account":{"id":"account-1","account_type":"free"}}`

// DeviceAnswer is a complete device answer with the given IPv4 address.
func DeviceAnswer(addressV4 string) string {
	return `{"id":"` + DeviceID + `","account":{"id":"account-1","account_type":"free"},"config":{` +
		`"client_id":"abcd","services":{"http_proxy":"172.16.0.1:2480"},` +
		`"interface":{"addresses":{"v4":"` + addressV4 + `","v6":"2606:4700:110::2"}},` +
		`"peers":[{"public_key":"bmXOC+F1FxEMF9dyiK2H5/1SUtzH0JuVo51h2wPfgyo=",` +
		`"endpoint":{"host":"engage.cloudflareclient.com:2408","v4":"162.159.192.1:0","v6":"[2606:4700:d0::1]:0"}}]}}`
}
