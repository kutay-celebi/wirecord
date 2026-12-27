package warp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"time"

	"github.com/ViRb3/wgcf/v2/cloudflare"
	"github.com/ViRb3/wgcf/v2/wireguard"
)

const (
	TermsURL = "https://www.cloudflare.com/application/terms/"

	deviceModel   = "PC"
	answerTimeout = 20 * time.Second
)

var ErrTermsDeclined = errors.New("Cloudflare's terms were not accepted")

// RejectedError means Cloudflare answered but did not do what was asked.
// Status is 0 when the answer could not be understood.
type RejectedError struct {
	Status int
}

func (e *RejectedError) Error() string {
	if e.Status == 0 {
		return "Cloudflare sent an unexpected answer"
	}
	return fmt.Sprintf("Cloudflare rejected the request (%d)", e.Status)
}

// NetworkError means Cloudflare could not be reached.
type NetworkError struct {
	Err error
}

func (e *NetworkError) Error() string { return "cannot reach Cloudflare: " + e.Err.Error() }
func (e *NetworkError) Unwrap() error { return e.Err }

// Secret is stored in the account file but hidden from every kind of printing.
type Secret string

func (Secret) String() string   { return "[hidden]" }
func (Secret) GoString() string { return "[hidden]" }

type account struct {
	DeviceID    string `json:"device_id"`
	AccessToken Secret `json:"access_token"`
	PrivateKey  Secret `json:"private_key"`
}

func (a account) complete() bool {
	return a.DeviceID != "" && a.AccessToken != "" && wireguard.IsKey(string(a.PrivateKey))
}

// Connection is what a WireGuard profile needs to reach WARP.
type Connection struct {
	PrivateKey    Secret
	AddressV4     netip.Addr
	AddressV6     netip.Addr
	PeerPublicKey string
	Endpoint      string
}

// Files stores the account. ReadAccount returns an error matching
// fs.ErrNotExist when there is none.
type Files interface {
	ReadAccount() ([]byte, error)
	WriteAccount([]byte) error
}

// Open returns the connection of the stored account. It registers a new
// account when there is none or Cloudflare no longer knows it, and only after
// acceptTerms returns true. It never sends a second registration by itself.
func Open(files Files, acceptTerms func() (bool, error)) (Connection, error) {
	cloudflare.DefaultTransport.ResponseHeaderTimeout = answerTimeout

	stored, err := load(files)
	if err != nil {
		return Connection{}, err
	}
	if stored.complete() {
		connection, err := connect(stored)
		if !isUnknownAccount(err) {
			return connection, err
		}
	}

	accepted, err := acceptTerms()
	if err != nil {
		return Connection{}, err
	}
	if !accepted {
		return Connection{}, ErrTermsDeclined
	}
	created, err := register()
	if err != nil {
		return Connection{}, err
	}
	data, err := json.Marshal(created)
	if err != nil {
		return Connection{}, err
	}
	if err := files.WriteAccount(data); err != nil {
		return Connection{}, err
	}
	return connect(created)
}

// load returns an incomplete account when there is none or it is damaged.
func load(files Files) (account, error) {
	data, err := files.ReadAccount()
	if errors.Is(err, fs.ErrNotExist) {
		return account{}, nil
	}
	if err != nil {
		return account{}, err
	}
	var stored account
	if json.Unmarshal(data, &stored) != nil {
		return account{}, nil
	}
	return stored, nil
}

func register() (account, error) {
	key, err := wireguard.NewPrivateKey()
	if err != nil {
		return account{}, err
	}
	device, err := cloudflare.Register(key.Public(), deviceModel)
	if err != nil {
		return account{}, classify(err)
	}
	created := account{DeviceID: device.Id, AccessToken: Secret(device.Token), PrivateKey: Secret(key.String())}
	if !created.complete() {
		return account{}, &RejectedError{}
	}
	return created, nil
}

func connect(a account) (Connection, error) {
	// cloudflare.GetSourceDevice keeps the first token it sees for the whole
	// process, which breaks after a stored account is replaced.
	token := string(a.AccessToken)
	device, _, err := cloudflare.MakeApiClient(&token).DefaultAPI.
		GetSourceDevice(context.Background(), cloudflare.ApiVersion, a.DeviceID).
		Execute()
	if err != nil {
		return Connection{}, classify(err)
	}
	if device.Config == nil || len(device.Config.Peers) == 0 {
		return Connection{}, &RejectedError{}
	}
	peer := device.Config.Peers[0]
	endpoint, err := cloudflare.WireGuardEndpoint(peer.Endpoint)
	if err != nil {
		return Connection{}, &RejectedError{}
	}
	v4, errV4 := netip.ParseAddr(device.Config.Interface.Addresses.V4)
	v6, errV6 := netip.ParseAddr(device.Config.Interface.Addresses.V6)
	if errV4 != nil || errV6 != nil {
		return Connection{}, &RejectedError{}
	}
	return Connection{
		PrivateKey:    a.PrivateKey,
		AddressV4:     v4,
		AddressV6:     v6,
		PeerPublicKey: peer.PublicKey,
		Endpoint:      endpoint,
	}, nil
}

func isUnknownAccount(err error) bool {
	var rejected *RejectedError
	return errors.As(err, &rejected) &&
		(rejected.Status == http.StatusUnauthorized || rejected.Status == http.StatusNotFound)
}

// classify drops the original error of an answered request, because it can
// quote parts of the answer.
func classify(err error) error {
	var request *url.Error
	if errors.As(err, &request) {
		return &NetworkError{Err: request.Err}
	}
	var network net.Error
	if errors.As(err, &network) {
		return &NetworkError{Err: network}
	}
	if text := err.Error(); len(text) >= 3 {
		if status, err := strconv.Atoi(text[:3]); err == nil && status >= 300 {
			return &RejectedError{Status: status}
		}
	}
	return &RejectedError{}
}
