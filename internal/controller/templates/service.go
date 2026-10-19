package templates

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
	"strconv"
	"strings"
)

type TemplateRepository interface {
	CreateTx(context.Context, *sql.Tx, Template) (Template, error)
	UpdateTx(context.Context, *sql.Tx, Template) (Template, error)
	GetTx(context.Context, *sql.Tx, string) (Template, error)
	Get(context.Context, string) (Template, error)
	List(context.Context, TemplateFilter) ([]Template, error)
	Delete(context.Context, string) error
}
type BindingReader interface {
	ListBindingsByNodeTx(context.Context, *sql.Tx, string) ([]clients.NodeClientBinding, error)
}
type Service struct {
	tx        TxRunner
	drafts    DraftRepository
	templates TemplateRepository
	bindings  BindingReader
}

func NewService(tx TxRunner, drafts DraftRepository, templates TemplateRepository, bindings BindingReader) *Service {
	return &Service{tx, drafts, templates, bindings}
}
func (s *Service) available() error {
	if s == nil || s.tx == nil || s.drafts == nil || s.templates == nil {
		return derrors.New(derrors.CodeUnavailable, "templates are unavailable")
	}
	return nil
}
func supported(p ir.ProtocolKind) bool {
	switch p {
	case ir.ProtocolFreedom, ir.ProtocolBlackhole, ir.ProtocolSocks, ir.ProtocolHTTP, ir.ProtocolHysteria2, ir.ProtocolWireGuard:
		return true
	}
	return false
}

// Saved snapshots accept the original six protocols or ordinary VLESS matching
// transport/security objects. Internal service credentials remain outside reuse.
func supportedSnapshot(c drafts.OutboundConfig) bool {
	if supported(c.Protocol) {
		return true
	}
	if c.Protocol != ir.ProtocolVLESS || c.VLESS.ServiceUUID != "" {
		return false
	}
	v := c.VLESS
	matching := false
	switch v.Transport.Kind {
	case transport.KindRaw:
		matching = v.Transport.Raw != nil
	case transport.KindXHTTP:
		matching = v.Transport.XHTTP != nil
	case transport.KindWS:
		matching = v.Transport.WS != nil
	case transport.KindGRPC:
		matching = v.Transport.GRPC != nil
	}
	return matching && (v.Security.Kind == security.KindNone || (v.Security.Kind == security.KindTLS && v.Security.TLS != nil) || (v.Security.Kind == security.KindReality && v.Security.Reality != nil))
}
func downloadDialer(c drafts.OutboundConfig) string {
	if c.VLESS.DownloadSettings != nil && c.VLESS.DownloadSettings.Sockopt != nil {
		return c.VLESS.DownloadSettings.Sockopt.DialerProxy
	}
	return ""
}
func readSnapshot(v Template) (OutboundSnapshot, error) {
	var snapshot OutboundSnapshot
	if err := json.Unmarshal(v.Payload, &snapshot); err != nil {
		return OutboundSnapshot{}, snapshotError(err)
	}
	if snapshot.SchemaVersion != OutboundTemplateSchema || snapshot.Type != "outbound" || snapshot.Version < 1 || !supportedSnapshot(snapshot.Outbound) {
		return OutboundSnapshot{}, snapshotError(errors.New("unsupported template snapshot"))
	}
	return snapshot, nil
}
func snapshotError(err error) error {
	return derrors.New("templates.snapshot_invalid", "template snapshot is invalid").WithWrap(err)
}
func serviceError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := derrors.CodeOf(err); ok {
		return err
	}
	return derrors.New("templates.transaction_failed", "template transaction failed").WithWrap(err)
}
func snapshotFrom(draft drafts.Draft, id string, version int64) ([]byte, error) {
	original, err := uniqueCopyOutbound(draft.Document.Outbounds, id)
	if err != nil {
		return nil, err
	}
	if !supportedSnapshot(original) {
		return nil, derrors.New(derrors.CodeInvalid, "saved outbound protocol cannot be used as a template")
	}
	// The original saved typed decoder is the source of truth. JSON owns this
	// independent payload without projecting away any inactive arm or opaque value.
	bytes, err := json.Marshal(OutboundSnapshot{OutboundTemplateSchema, "outbound", version, TemplateSource{draft.NodeID, id, draft.Version, draft.UpdatedAt}, original})
	if err != nil {
		return nil, snapshotError(err)
	}
	return bytes, nil
}
func validInput(ctx context.Context, input TemplateInput) error {
	if ctx == nil || (input.Type != "outbound" && input.Type != "inbound" && input.Type != "node") || input.Name == "" || input.SourceNodeID == "" || (input.Type == "outbound" && (input.SourceOutboundID == "" || input.SourceInboundID != "")) || (input.Type == "inbound" && (input.SourceInboundID == "" || input.SourceOutboundID != "")) || (input.Type == "node" && (input.SourceInboundID != "" || input.SourceOutboundID != "")) {
		return derrors.New(derrors.CodeInvalid, "template input is invalid")
	}
	return nil
}
func (s *Service) CreateTemplate(ctx context.Context, input TemplateInput) (TemplateView, error) {
	if err := validInput(ctx, input); err != nil {
		return TemplateView{}, err
	}
	if err := s.available(); err != nil {
		return TemplateView{}, err
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return TemplateView{}, serviceError(err)
	}
	var view TemplateView
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		source, err := s.drafts.GetTx(ctx, tx, input.SourceNodeID)
		if err != nil {
			return err
		}
		payload, err := snapshotForInput(source, input, 1)
		if err != nil {
			return err
		}
		saved, err := s.templates.CreateTx(ctx, tx, Template{ID: hex.EncodeToString(random[:]), Name: input.Name, Payload: payload})
		if err != nil {
			return err
		}
		view, err = templateView(saved)
		return err
	})
	if err != nil {
		return TemplateView{}, serviceError(err)
	}
	return view, nil
}
func (s *Service) UpdateTemplate(ctx context.Context, id string, input TemplateInput) (TemplateView, error) {
	if err := validInput(ctx, input); err != nil {
		return TemplateView{}, err
	}
	if id == "" {
		return TemplateView{}, derrors.New(derrors.CodeInvalid, "template ID is invalid")
	}
	if err := s.available(); err != nil {
		return TemplateView{}, err
	}
	var view TemplateView
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		current, err := s.templates.GetTx(ctx, tx, id)
		if err != nil {
			return err
		}
		snapshot, err := templateView(current)
		if err != nil {
			return err
		}
		if snapshot.Type != input.Type {
			return derrors.New(derrors.CodeInvalid, "template type cannot change")
		}
		source, err := s.drafts.GetTx(ctx, tx, input.SourceNodeID)
		if err != nil {
			return err
		}
		payload, err := snapshotForInput(source, input, snapshot.Version+1)
		if err != nil {
			return err
		}
		current.Name = input.Name
		current.Payload = payload
		saved, err := s.templates.UpdateTx(ctx, tx, current)
		if err != nil {
			return err
		}
		view, err = templateView(saved)
		return err
	})
	if err != nil {
		return TemplateView{}, serviceError(err)
	}
	return view, nil
}
func (s *Service) GetTemplate(ctx context.Context, id string) (TemplateView, error) {
	if err := s.available(); err != nil {
		return TemplateView{}, err
	}
	v, err := s.templates.Get(ctx, id)
	if err != nil {
		return TemplateView{}, err
	}
	return templateView(v)
}
func (s *Service) ListTemplates(ctx context.Context) ([]TemplateView, error) {
	if err := s.available(); err != nil {
		return nil, err
	}
	items, err := s.templates.List(ctx, TemplateFilter{})
	if err != nil {
		return nil, err
	}
	views := make([]TemplateView, 0, len(items))
	for _, v := range items {
		view, err := templateView(v)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, nil
}
func (s *Service) DeleteTemplate(ctx context.Context, id string) (DeleteReport, error) {
	if err := s.available(); err != nil {
		return DeleteReport{}, err
	}
	if err := s.templates.Delete(ctx, id); err != nil {
		return DeleteReport{}, err
	}
	return DeleteReport{id}, nil
}
func templateView(v Template) (TemplateView, error) {
	kind, err := snapshotType(v)
	if err != nil {
		return TemplateView{}, err
	}
	if kind == "node" {
		return nodeTemplateView(v)
	}
	if kind == "inbound" {
		return inboundTemplateView(v)
	}
	snapshot, err := readSnapshot(v)
	if err != nil {
		return TemplateView{}, err
	}
	c := snapshot.Outbound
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
	add("send_through", c.SendThrough)
	add("Sockopt interface", c.Sockopt.Interface)
	switch c.Protocol {
	case ir.ProtocolVLESS:
		add("Upstream address", c.VLESS.Address)
		add("Upstream port", strconv.Itoa(c.VLESS.Port))
		if tls := c.VLESS.Security.TLS; tls != nil {
			add("TLS serverName", tls.ServerName)
			for i, cert := range tls.Certificates {
				add(fmt.Sprintf("Certificate %d certificateFile", i+1), cert.CertificateFile)
				add(fmt.Sprintf("Certificate %d keyFile", i+1), cert.KeyFile)
			}
		}
		if r := c.VLESS.Security.Reality; r != nil {
			add("Reality serverName", r.ServerName)
		}
	case ir.ProtocolSocks:
		add("Upstream address", c.Socks.Address)
		add("Upstream port", strconv.Itoa(c.Socks.Port))
	case ir.ProtocolHTTP:
		add("Upstream address", c.HTTP.Address)
		add("Upstream port", strconv.Itoa(c.HTTP.Port))
	case ir.ProtocolHysteria2:
		add("Upstream address", c.Hysteria2.Address)
		add("Upstream port", strconv.Itoa(c.Hysteria2.Port))
		if tls := c.Hysteria2.Security.TLS; tls != nil {
			add("TLS serverName", tls.ServerName)
			for i, cert := range tls.Certificates {
				add(fmt.Sprintf("Certificate %d certificateFile", i+1), cert.CertificateFile)
				add(fmt.Sprintf("Certificate %d keyFile", i+1), cert.KeyFile)
			}
		}
	case ir.ProtocolWireGuard:
		add("WireGuard interface (stored hint)", c.WireGuard.Interface)
		for i, address := range c.WireGuard.Addresses {
			add(fmt.Sprintf("WireGuard address %d", i+1), address)
		}
		for i, peer := range c.WireGuard.Peers {
			add(fmt.Sprintf("WireGuard endpoint %d", i+1), peer.Endpoint)
		}
	}
	if d := c.VLESS.DownloadSettings; d != nil {
		add("Download address", d.Address)
		add("Download port", strconv.Itoa(d.Port))
		if d.Sockopt != nil {
			add("Download Sockopt interface", d.Sockopt.Interface)
		}
		if tls := d.Security.TLS; tls != nil {
			add("Download TLS serverName", tls.ServerName)
			for i, cert := range tls.Certificates {
				add(fmt.Sprintf("Download Certificate %d certificateFile", i+1), cert.CertificateFile)
				add(fmt.Sprintf("Download Certificate %d keyFile", i+1), cert.KeyFile)
			}
		}
		if r := d.Security.Reality; r != nil {
			add("Download Reality serverName", r.ServerName)
		}
	}
	return TemplateView{v.ID, v.Name, snapshot.Type, snapshot.SchemaVersion, snapshot.Version, c.Protocol, TemplateViewSource{NodeID: snapshot.Source.NodeID, OutboundID: &snapshot.Source.OutboundID, DraftVersion: snapshot.Source.DraftVersion, SavedAt: snapshot.Source.SavedAt}, v.CreatedAt, v.UpdatedAt, TemplateReferences{DependencyRequired: boolPointer(c.DependencyOutboundID != ""), DialerProxyRequired: c.Sockopt.DialerProxy != "", DownloadDialerProxyRequired: boolPointer(downloadDialer(c) != "")}, environment, nil}, nil
}
