package templates

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

func nodeProtocols(document drafts.Document) error {
	for _, inbound := range document.Inbounds {
		if inbound.Protocol != ir.ProtocolVLESS && inbound.Protocol != ir.ProtocolHysteria2 {
			return derrors.New(derrors.CodeInvalid, "saved inbound protocol cannot be used as a node template")
		}
	}
	for _, outbound := range document.Outbounds {
		if !supportedSnapshot(outbound) {
			return derrors.New(derrors.CodeInvalid, "saved outbound protocol cannot be used as a node template")
		}
	}
	return nil
}
func nodeSnapshotFrom(source drafts.Draft, version int64) ([]byte, error) {
	if err := nodeProtocols(source.Document); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(NodeSnapshot{NodeTemplateSchema, "node", version, NodeTemplateSource{source.NodeID, source.Version, source.UpdatedAt}, source.Document})
	if err != nil {
		return nil, snapshotError(err)
	}
	return payload, nil
}
func readNodeSnapshot(v Template) (NodeSnapshot, error) {
	var snapshot NodeSnapshot
	if err := json.Unmarshal(v.Payload, &snapshot); err != nil {
		return NodeSnapshot{}, snapshotError(err)
	}
	if snapshot.SchemaVersion != NodeTemplateSchema || snapshot.Type != "node" || snapshot.Version < 1 || snapshot.Document.SchemaVersion != drafts.DocumentSchemaVersion {
		return NodeSnapshot{}, snapshotError(errors.New("unsupported node template snapshot"))
	}
	if err := nodeProtocols(snapshot.Document); err != nil {
		return NodeSnapshot{}, snapshotError(err)
	}
	return snapshot, nil
}

// Only the node arm omits singular protocol and reference fields. Legacy arms
// retain their original wire representation, including required false booleans.
func (v TemplateView) MarshalJSON() ([]byte, error) {
	type original TemplateView
	if v.Type != "node" {
		return json.Marshal(original(v))
	}
	return json.Marshal(struct {
		ID            string              `json:"id"`
		Name          string              `json:"name"`
		Type          string              `json:"type"`
		SchemaVersion string              `json:"schema_version"`
		Version       int64               `json:"version"`
		Source        NodeTemplateSource  `json:"source"`
		CreatedAt     time.Time           `json:"created_at"`
		UpdatedAt     time.Time           `json:"updated_at"`
		Counts        *NodeTemplateCounts `json:"counts"`
		Environment   []EnvironmentValue  `json:"environment"`
	}{v.ID, v.Name, v.Type, v.SchemaVersion, v.Version, NodeTemplateSource{v.Source.NodeID, v.Source.DraftVersion, v.Source.SavedAt}, v.CreatedAt, v.UpdatedAt, v.Counts, v.Environment})
}
func nodeTemplateView(v Template) (TemplateView, error) {
	snapshot, err := readNodeSnapshot(v)
	if err != nil {
		return TemplateView{}, err
	}
	d := snapshot.Document
	env := make([]EnvironmentValue, 0)
	add := func(name, value string) {
		if value == "" {
			return
		}
		if strings.Contains(value, "://") || strings.ContainsAny(value, "@?#") {
			value = "Configured; value hidden. Inspect in the original editor."
		}
		env = append(env, EnvironmentValue{name, value})
	}
	add("Core type", d.Core.CoreType)
	add("Core target version", d.Core.TargetVersion)
	add("Core APIAddress", d.Core.APIAddress)
	for n, c := range d.Inbounds {
		prefix := fmt.Sprintf("Inbound %d", n+1)
		add(prefix+" Listen", c.Listen)
		add(prefix+" port", strconv.Itoa(c.Port))
		add(prefix+" Sockopt interface", c.Sockopt.Interface)
		if h := c.Transport.Hysteria; h != nil && h.Masquerade != nil {
			if h.Masquerade.Type != nil {
				add(prefix+" Masquerade type", *h.Masquerade.Type)
			}
			if h.Masquerade.Dir != nil {
				add(prefix+" Masquerade file directory", *h.Masquerade.Dir)
			}
		}
		if r := c.Security.Reality; r != nil {
			add(prefix+" REALITY target", r.Target)
		}
		if tls := c.Security.TLS; tls != nil {
			for j, cert := range tls.Certificates {
				add(fmt.Sprintf("%s Certificate %d certificateFile", prefix, j+1), cert.CertificateFile)
				add(fmt.Sprintf("%s Certificate %d keyFile", prefix, j+1), cert.KeyFile)
			}
		}
	}
	for n, c := range d.Outbounds {
		prefix := fmt.Sprintf("Outbound %d", n+1)
		add(prefix+" send_through", c.SendThrough)
		add(prefix+" Sockopt interface", c.Sockopt.Interface)
		switch c.Protocol {
		case ir.ProtocolVLESS:
			add(prefix+" Upstream address", c.VLESS.Address)
			add(prefix+" Upstream port", strconv.Itoa(c.VLESS.Port))
			if tls := c.VLESS.Security.TLS; tls != nil {
				add(prefix+" TLS serverName", tls.ServerName)
				for j, cert := range tls.Certificates {
					add(fmt.Sprintf("%s Certificate %d certificateFile", prefix, j+1), cert.CertificateFile)
					add(fmt.Sprintf("%s Certificate %d keyFile", prefix, j+1), cert.KeyFile)
				}
			}
			if r := c.VLESS.Security.Reality; r != nil {
				add(prefix+" Reality serverName", r.ServerName)
			}
			if d := c.VLESS.DownloadSettings; d != nil {
				add(prefix+" Download address", d.Address)
				add(prefix+" Download port", strconv.Itoa(d.Port))
				if d.Sockopt != nil {
					add(prefix+" Download Sockopt interface", d.Sockopt.Interface)
				}
				if tls := d.Security.TLS; tls != nil {
					add(prefix+" Download TLS serverName", tls.ServerName)
					for j, cert := range tls.Certificates {
						add(fmt.Sprintf("%s Download Certificate %d certificateFile", prefix, j+1), cert.CertificateFile)
						add(fmt.Sprintf("%s Download Certificate %d keyFile", prefix, j+1), cert.KeyFile)
					}
				}
				if r := d.Security.Reality; r != nil {
					add(prefix+" Download Reality serverName", r.ServerName)
				}
			}
		case ir.ProtocolSocks:
			add(prefix+" Upstream address", c.Socks.Address)
			add(prefix+" Upstream port", strconv.Itoa(c.Socks.Port))
		case ir.ProtocolHTTP:
			add(prefix+" Upstream address", c.HTTP.Address)
			add(prefix+" Upstream port", strconv.Itoa(c.HTTP.Port))
		case ir.ProtocolHysteria2:
			add(prefix+" Upstream address", c.Hysteria2.Address)
			add(prefix+" Upstream port", strconv.Itoa(c.Hysteria2.Port))
			if tls := c.Hysteria2.Security.TLS; tls != nil {
				add(prefix+" TLS serverName", tls.ServerName)
				for j, cert := range tls.Certificates {
					add(fmt.Sprintf("%s Certificate %d certificateFile", prefix, j+1), cert.CertificateFile)
					add(fmt.Sprintf("%s Certificate %d keyFile", prefix, j+1), cert.KeyFile)
				}
			}
		case ir.ProtocolWireGuard:
			add(prefix+" WireGuard interface (stored hint)", c.WireGuard.Interface)
			for j, a := range c.WireGuard.Addresses {
				add(fmt.Sprintf("%s WireGuard address %d", prefix, j+1), a)
			}
			for j, p := range c.WireGuard.Peers {
				add(fmt.Sprintf("%s WireGuard endpoint %d", prefix, j+1), p.Endpoint)
			}
		}
	}
	return TemplateView{ID: v.ID, Name: v.Name, Type: "node", SchemaVersion: snapshot.SchemaVersion, Version: snapshot.Version, Source: TemplateViewSource{NodeID: snapshot.Source.NodeID, DraftVersion: snapshot.Source.DraftVersion, SavedAt: snapshot.Source.SavedAt}, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt, Counts: &NodeTemplateCounts{len(d.Inbounds), len(d.Outbounds)}, Environment: env}, nil
}
