package templates

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

func boolPointer(v bool) *bool { return &v }
func snapshotType(v Template) (string, error) {
	var header struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(v.Payload, &header); err != nil {
		return "", snapshotError(err)
	}
	if header.Type != "inbound" && header.Type != "outbound" && header.Type != "node" {
		return "", snapshotError(errors.New("unsupported template type"))
	}
	return header.Type, nil
}
func readInboundSnapshot(v Template) (InboundSnapshot, error) {
	var snapshot InboundSnapshot
	if err := json.Unmarshal(v.Payload, &snapshot); err != nil {
		return InboundSnapshot{}, snapshotError(err)
	}
	if snapshot.SchemaVersion != InboundTemplateSchema || snapshot.Type != "inbound" || snapshot.Version < 1 || (snapshot.Inbound.Protocol != ir.ProtocolVLESS && snapshot.Inbound.Protocol != ir.ProtocolHysteria2) {
		return InboundSnapshot{}, snapshotError(errors.New("unsupported inbound template snapshot"))
	}
	return snapshot, nil
}
func snapshotForInput(source drafts.Draft, input TemplateInput, version int64) ([]byte, error) {
	if input.Type == "node" {
		return nodeSnapshotFrom(source, version)
	}
	if input.Type == "outbound" {
		return snapshotFrom(source, input.SourceOutboundID, version)
	}
	var original drafts.InboundConfig
	count := 0
	for _, v := range source.Document.Inbounds {
		if v.ID == input.SourceInboundID {
			original = v
			count++
		}
	}
	if count == 0 {
		return nil, derrors.New(derrors.CodeNotFound, "saved source inbound was not found")
	}
	if count != 1 {
		return nil, derrors.New(derrors.CodeInvalid, "saved source inbound ID is not unique")
	}
	if original.Protocol != ir.ProtocolVLESS && original.Protocol != ir.ProtocolHysteria2 {
		return nil, derrors.New(derrors.CodeInvalid, "saved inbound protocol cannot be used as a template")
	}
	payload, err := json.Marshal(InboundSnapshot{InboundTemplateSchema, "inbound", version, InboundTemplateSource{source.NodeID, original.ID, source.Version, source.UpdatedAt}, original})
	if err != nil {
		return nil, snapshotError(err)
	}
	return payload, nil
}
func inboundTemplateView(v Template) (TemplateView, error) {
	snapshot, err := readInboundSnapshot(v)
	if err != nil {
		return TemplateView{}, err
	}
	c := snapshot.Inbound
	environment := make([]EnvironmentValue, 0)
	add := func(name, value string) {
		if value == "" {
			return
		}
		if strings.Contains(value, "://") || strings.ContainsAny(value, "@?#") {
			value = "Configured; value hidden. Inspect in the original editor."
		}
		environment = append(environment, EnvironmentValue{name, value})
	}
	add("Listen", c.Listen)
	add("Sockopt interface", c.Sockopt.Interface)
	if h := c.Transport.Hysteria; h != nil && h.Masquerade != nil {
		if h.Masquerade.Type != nil {
			add("Masquerade type", *h.Masquerade.Type)
		}
		if h.Masquerade.Dir != nil {
			add("Masquerade file directory", *h.Masquerade.Dir)
		}
	}
	if r := c.Security.Reality; r != nil {
		add("REALITY target", r.Target)
	}
	if tls := c.Security.TLS; tls != nil {
		for i, cert := range tls.Certificates {
			add(fmt.Sprintf("Certificate %d certificateFile", i+1), cert.CertificateFile)
			add(fmt.Sprintf("Certificate %d keyFile", i+1), cert.KeyFile)
		}
	}
	return TemplateView{ID: v.ID, Name: v.Name, Type: snapshot.Type, SchemaVersion: snapshot.SchemaVersion, Version: snapshot.Version, Protocol: c.Protocol, Source: TemplateViewSource{NodeID: snapshot.Source.NodeID, InboundID: &snapshot.Source.InboundID, DraftVersion: snapshot.Source.DraftVersion, SavedAt: snapshot.Source.SavedAt}, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt, References: TemplateReferences{DialerProxyRequired: c.Sockopt.DialerProxy != ""}, Environment: environment}, nil
}
