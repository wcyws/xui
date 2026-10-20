package warp

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

const configuration = `{"client_id":"AQID","interface":{"addresses":{"v4":"172.16.0.8","v6":"2606:4700:110:1234::8"}},"peers":[{"public_key":"actual-peer","endpoint":{"host":"actual.example:2408"}},{"public_key":"ignored","endpoint":{"host":"ignored:1"}}]}`

func TestPrepareGenerateSameResponseAndMatchingKey(t *testing.T) {
	s := NewService()
	var public []byte
	s.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != "POST" || r.URL.String() != warpAPIBase+"/reg" || r.Header.Get("CF-Client-Version") != warpClientVer {
			t.Fatal("wrong upstream registration")
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		var err error
		public, err = base64.StdEncoding.DecodeString(body["key"])
		if err != nil || len(public) != 32 || body["type"] != "PC" || body["model"] != "x-ui" || body["tos"] == "" {
			t.Fatal("registration body differs from fixed source")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"id":"new-device","token":"new-token","account":{"license":""},"config":` + configuration + `}`))}, nil
	})
	got, err := s.PrepareWARPParameters(context.Background(), Input{Source: Generate})
	if err != nil {
		t.Fatal(err)
	}
	private, err := base64.StdEncoding.DecodeString(got.Account.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ecdh.X25519().NewPrivateKey(private)
	if err != nil || !reflect.DeepEqual(key.PublicKey().Bytes(), public) {
		t.Fatal("registered public key does not match returned private key")
	}
	if got.Account.DeviceID != "new-device" || got.Account.AccessToken != "new-token" || got.Account.ClientID != "AQID" || got.WireGuard.PrivateKey != got.Account.PrivateKey {
		t.Fatal("account association lost")
	}
	if !reflect.DeepEqual(got.WireGuard.Addresses, []string{"172.16.0.8/32", "2606:4700:110:1234::8/128"}) || !reflect.DeepEqual(got.WireGuard.Reserved, []byte{1, 2, 3}) || len(got.WireGuard.Peers) != 1 || got.WireGuard.Peers[0].Endpoint != "actual.example:2408" || !got.WireGuard.NoKernelTun || got.WireGuard.DomainStrategy != "ForceIPv4v6" || got.WireGuard.MTU != 1420 {
		t.Fatal("same-response typed mapping differs")
	}
}

func TestPrepareImportExactInputAndSafeFailure(t *testing.T) {
	s := NewService()
	input := Input{Source: Import, DeviceID: "device/with?path", AccessToken: "explicit-token", PrivateKey: " explicit-private "}
	s.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != "GET" || r.URL.EscapedPath() != "/v0a4005/reg/device%2Fwith%3Fpath" || r.Header.Get("Authorization") != "Bearer explicit-token" {
			t.Fatal("import request changed explicit credentials")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"config":` + configuration + `}`))}, nil
	})
	got, err := s.PrepareWARPParameters(context.Background(), input)
	if err != nil || got.Account.DeviceID != input.DeviceID || got.Account.AccessToken != input.AccessToken || got.WireGuard.PrivateKey != input.PrivateKey {
		t.Fatal("import changed original input")
	}
	cause := errors.New("secret-device secret-token secret-body")
	s.client.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, cause })
	failed, err := s.PrepareWARPParameters(context.Background(), input)
	if !errors.Is(err, derr.ErrUnavailable) || !errors.Is(err, cause) || strings.Contains(err.Error(), "secret-") || !reflect.DeepEqual(failed, WARPParameters{}) {
		t.Fatal("failure lost cause, leaked secrets, or returned parameters")
	}
}

func TestPrepareIncompleteResponseHasNoParameters(t *testing.T) {
	for _, body := range []string{`{"config":null}`, `{"config":{"client_id":"AQID","peers":[]}}`, strings.Replace(`{"config":`+configuration+`}`, "AQID", "AQI=", 1), `{"errors":[{"message":"secret"}]}`} {
		s := NewService()
		s.client.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})
		got, err := s.PrepareWARPParameters(context.Background(), Input{Source: Import, DeviceID: "id", AccessToken: "token", PrivateKey: "private"})
		if !errors.Is(err, derr.ErrUnavailable) || !reflect.DeepEqual(got, WARPParameters{}) {
			t.Fatal("incomplete response produced parameters")
		}
	}
}
