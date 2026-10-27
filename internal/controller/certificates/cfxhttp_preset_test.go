package certificates_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/certificates"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
)

type savedHostnames struct {
	certificates.CloudflareRepository
	h   certificates.Hostname
	err error
}

func (s savedHostnames) GetHostname(context.Context, string) (certificates.Hostname, error) {
	return s.h, s.err
}

type savedProfiles struct {
	certificates.ProfileRepository
	p    certificates.Profile
	read *string
}

func (s savedProfiles) GetProfile(_ context.Context, id string) (certificates.Profile, error) {
	*s.read = id
	return s.p, nil
}

type savedNode struct{}

func (savedNode) Get(context.Context, string) (nodes.Node, error) {
	return nodes.Node{Host: "ssh.test"}, nil
}

func TestCFXHTTPPresetSavedSourceAndIndependentValue(t *testing.T) {
	h := certificates.Hostname{ID: "hostname", NodeID: "node", FQDN: "proxy.test"}
	p := certificates.Profile{ID: "explicit-second", HostnameID: h.ID, NodeID: h.NodeID, CertificatePath: "/node/second.pem", PrivateKeyPath: "/node/second.key"}
	read := ""
	// No codec, transport or task dependencies: any accidental use fails here.
	s := certificates.NewService(savedHostnames{h: h}, savedProfiles{p: p, read: &read}, savedNode{}, credentials.SecretCodec{}, nil, nil, nil, nil)
	in := certificates.CFXHTTPPresetInput{HostnameID: h.ID, ProfileID: p.ID, InboundID: "new", Tag: "explicit", Port: 443, Listen: "::", DefaultOutboundID: "direct", Decryption: "enabled-value", Path: "/path", Mode: "packet-up", ALPN: []string{"http/1.1", "h2"}, MinVersion: "1.2", MaxVersion: "1.3"}
	got, err := s.BuildCFXHTTPPreset(context.Background(), "node", in)
	if err != nil {
		t.Fatal(err)
	}
	i := got.Inbound
	if read != p.ID || got.NodeID != "node" || got.ProfileID != p.ID || got.HostnameID != h.ID || got.FQDN != h.FQDN || i.ID != in.InboundID || i.Tag != in.Tag || i.Port != in.Port || i.Listen != in.Listen || i.DefaultOutboundID != in.DefaultOutboundID {
		t.Fatal("saved source/explicit target differs")
	}
	if i.Protocol != "vless" || string(i.ProtocolConfig) != `{"decryption":"enabled-value"}` || i.ProfileRefs != nil || i.Transport.Kind != "xhttp" || *i.Transport.XHTTP.Host != h.FQDN || *i.Transport.XHTTP.Path != in.Path || i.Transport.XHTTP.Mode != in.Mode {
		t.Fatal("protocol/transport/source differs")
	}
	tls := i.Security.TLS
	if i.Security.Kind != "tls" || !reflect.DeepEqual(tls.ALPN, in.ALPN) || tls.MinVersion != in.MinVersion || tls.MaxVersion != in.MaxVersion || tls.ServerName != "" || len(tls.Certificates) != 1 || tls.Certificates[0].CertificateFile != p.CertificatePath || tls.Certificates[0].KeyFile != p.PrivateKeyPath || tls.Certificates[0].Usage != "encipherment" {
		t.Fatal("TLS source differs")
	}
	got.Inbound.Security.TLS.ALPN[0] = "changed"
	if in.ALPN[0] != "http/1.1" {
		t.Fatal("F01 did not detach mutable input")
	}
	in.Flow = "explicit-flow"
	in.ALPN = nil
	in.MinVersion, in.MaxVersion, in.Listen, in.DefaultOutboundID = "", "", "", ""
	got, err = s.BuildCFXHTTPPreset(context.Background(), "node", in)
	if err != nil || got.Inbound.Security.TLS.ALPN != nil || string(got.Inbound.ProtocolConfig) != `{"decryption":"enabled-value","flow":"explicit-flow"}` {
		t.Fatal("optional values were changed", err)
	}
	for _, change := range []func(*certificates.CFXHTTPPresetInput){func(v *certificates.CFXHTTPPresetInput) { v.Tag = "" }, func(v *certificates.CFXHTTPPresetInput) { v.ProfileID = "" }, func(v *certificates.CFXHTTPPresetInput) { v.Decryption = "none" }, func(v *certificates.CFXHTTPPresetInput) { v.Port = 65536 }, func(v *certificates.CFXHTTPPresetInput) { v.Mode = "" }} {
		bad := in
		change(&bad)
		zero, err := s.BuildCFXHTTPPreset(context.Background(), "node", bad)
		var domain *derr.DomainError
		if !errors.As(err, &domain) || domain.Code != derr.CodeInvalid || !reflect.DeepEqual(zero, certificates.CFXHTTPPreset{}) {
			t.Fatal("invalid input was accepted")
		}
	}
	p.HostnameID = "other"
	s = certificates.NewService(savedHostnames{h: h}, savedProfiles{p: p, read: &read}, savedNode{}, credentials.SecretCodec{}, nil, nil, nil, nil)
	if _, err := s.BuildCFXHTTPPreset(context.Background(), "node", in); err == nil {
		t.Fatal("mismatched Profile accepted")
	}
	original := derr.New(derr.CodeNotFound, "saved hostname missing")
	s = certificates.NewService(savedHostnames{err: original}, savedProfiles{p: p, read: &read}, savedNode{}, credentials.SecretCodec{}, nil, nil, nil, nil)
	if _, err := s.BuildCFXHTTPPreset(context.Background(), "node", in); err != original {
		t.Fatal("provider error changed")
	}
}
