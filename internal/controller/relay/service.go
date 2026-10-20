package relay

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const Mode = "vless_raw_reality"

type TxRunner interface {
	WithTx(context.Context, func(*sql.Tx) error) error
}
type Repository interface {
	CreateTx(context.Context, *sql.Tx, RelayLink) (RelayLink, error)
	GetTx(context.Context, *sql.Tx, string) (RelayLink, error)
	UpdateTx(context.Context, *sql.Tx, RelayLink) (RelayLink, error)
	ListTx(context.Context, *sql.Tx, RelayFilter) ([]RelayLink, error)
	DeleteTx(context.Context, *sql.Tx, string) error
}
type DraftRepository interface {
	GetTx(context.Context, *sql.Tx, string) (drafts.Draft, error)
	SaveTx(context.Context, *sql.Tx, drafts.Draft) (drafts.Draft, error)
}
type BindingReader interface {
	ListBindingsByNodeTx(context.Context, *sql.Tx, string) ([]clients.NodeClientBinding, error)
}

// Connection is explicit proxy addressing, independent of SSH management.
type Connection struct {
	LandingAddress string `json:"landing_address"`
	LandingListen  string `json:"landing_listen"`
	LandingPort    int    `json:"landing_port"`
	RealityTarget  string `json:"reality_target"`
	ServerName     string `json:"server_name"`
	Fingerprint    string `json:"fingerprint"`
	Flow           string `json:"flow"`
}
type CreateInput struct {
	SourceNodeID     string   `json:"source_node_id"`
	LandingNodeID    string   `json:"landing_node_id"`
	SourceInboundIDs []string `json:"source_inbound_ids"`
	Mode             string   `json:"mode"`
	Connection
}
type UpdateInput struct {
	LandingAddress *string `json:"landing_address,omitempty"`
	LandingListen  *string `json:"landing_listen,omitempty"`
	LandingPort    *int    `json:"landing_port,omitempty"`
	RealityTarget  *string `json:"reality_target,omitempty"`
	ServerName     *string `json:"server_name,omitempty"`
	Fingerprint    *string `json:"fingerprint,omitempty"`
	Flow           *string `json:"flow,omitempty"`
}

// credential is protocol-discriminated private link state. Other protocols
// are not authorized; it is never projected through Relay HTTP or Task data.
type credential struct {
	Protocol  string `json:"protocol"`
	VLESSUUID string `json:"vless_uuid"`
}
type linkPayload struct {
	Version           int64            `json:"version"`
	Mode              string           `json:"mode"`
	ServiceID         string           `json:"service_id"`
	StatIdentity      string           `json:"stat_identity"`
	Credential        credential       `json:"credential"`
	RealityPair       security.KeyPair `json:"reality_pair"`
	ShortID           string           `json:"short_id"`
	SourceInboundIDs  []string         `json:"source_inbound_ids"`
	SourceOutboundID  string           `json:"source_outbound_id"`
	LandingInboundID  string           `json:"landing_inbound_id"`
	LandingOutboundID string           `json:"landing_outbound_id"`
	Connection        Connection       `json:"connection"`
}

type View struct {
	ID                string     `json:"id"`
	SourceNodeID      string     `json:"source_node_id"`
	LandingNodeID     string     `json:"landing_node_id"`
	Mode              string     `json:"mode"`
	Version           int64      `json:"version"`
	SourceInboundIDs  []string   `json:"source_inbound_ids"`
	SourceOutboundID  string     `json:"source_outbound_id"`
	LandingInboundID  string     `json:"landing_inbound_id"`
	LandingOutboundID string     `json:"landing_outbound_id"`
	Connection        Connection `json:"connection"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}
type SavedNode struct {
	NodeID              string `json:"node_id"`
	DraftVersion        int64  `json:"draft_version"`
	LastAppliedRevision string `json:"last_applied_revision"`
	RequiresPush        bool   `json:"requires_push"`
}
type MutationResult struct {
	Link  View        `json:"link"`
	Saved []SavedNode `json:"saved"`
}

type Service struct {
	tx       TxRunner
	links    Repository
	drafts   DraftRepository
	bindings BindingReader
}

func NewService(tx TxRunner, links Repository, docs DraftRepository, bindings BindingReader) *Service {
	return &Service{tx: tx, links: links, drafts: docs, bindings: bindings}
}
func relayError(code derrors.Code, message, nodeID, path string) error {
	return derrors.New(code, message).WithOp("relay.Service").WithContext("node_id", nodeID, "path", path)
}
func connectionValid(c Connection) bool {
	return c.LandingAddress != "" && strings.TrimSpace(c.LandingAddress) == c.LandingAddress && c.LandingListen != "" && c.LandingPort > 0 && c.LandingPort <= 65535 && c.RealityTarget != "" && c.ServerName != "" && c.Fingerprint != "" && (c.Flow == "" || c.Flow == "xtls-rprx-vision")
}
func decodePayload(link RelayLink) (linkPayload, error) {
	var p linkPayload
	if err := json.Unmarshal(link.Payload, &p); err != nil {
		return p, derrors.New("relay.payload_invalid", "saved relay is invalid").WithWrap(err)
	}
	if p.Mode != Mode || p.Version < 1 || p.ServiceID == "" || p.StatIdentity == "" || p.Credential.Protocol != "vless" || p.Credential.VLESSUUID == "" || p.RealityPair.PrivateKey == "" || p.RealityPair.PublicKey == "" || p.ShortID == "" || p.SourceOutboundID == "" || p.LandingInboundID == "" || p.LandingOutboundID == "" || len(p.SourceInboundIDs) == 0 || !connectionValid(p.Connection) {
		return linkPayload{}, derrors.New("relay.payload_invalid", "saved relay is invalid")
	}
	return p, nil
}
func view(link RelayLink, p linkPayload) View {
	return View{ID: link.ID, SourceNodeID: link.SourceNodeID, LandingNodeID: link.LandingNodeID, Mode: p.Mode, Version: p.Version, SourceInboundIDs: slices.Clone(p.SourceInboundIDs), SourceOutboundID: p.SourceOutboundID, LandingInboundID: p.LandingInboundID, LandingOutboundID: p.LandingOutboundID, Connection: p.Connection, CreatedAt: link.CreatedAt, UpdatedAt: link.UpdatedAt}
}
func saved(d drafts.Draft, changed bool) SavedNode {
	return SavedNode{NodeID: d.NodeID, DraftVersion: d.Version, LastAppliedRevision: d.LastAppliedRevision, RequiresPush: changed}
}

// copyDraftTx is transplanted from templates/copy_inbound.go. PatchDraft owns
// the existing complete-group replacement and Version+1 behavior.
type copyDraftTx struct {
	repo DraftRepository
	tx   *sql.Tx
}

func (a copyDraftTx) GetOrCreate(ctx context.Context, id string) (drafts.Draft, error) {
	return a.repo.GetTx(ctx, a.tx, id)
}
func (a copyDraftTx) Save(ctx context.Context, d drafts.Draft) (drafts.Draft, error) {
	return a.repo.SaveTx(ctx, a.tx, d)
}

func (s *Service) ends(ctx context.Context, tx *sql.Tx, sourceID, landingID string) (drafts.Draft, drafts.Draft, error) {
	source, err := s.drafts.GetTx(ctx, tx, sourceID)
	if err != nil {
		return drafts.Draft{}, drafts.Draft{}, err
	}
	landing, err := s.drafts.GetTx(ctx, tx, landingID)
	if err != nil {
		return drafts.Draft{}, drafts.Draft{}, err
	}
	for _, d := range []drafts.Draft{source, landing} {
		if d.Document.Core.CoreType == "" || d.Document.Core.TargetVersion == "" || d.Document.Core.APIAddress == "" {
			return drafts.Draft{}, drafts.Draft{}, relayError(derrors.CodeInvalid, "configure and save the node Core and API first", d.NodeID, "document.core")
		}
	}
	return source, landing, nil
}

// ownedConfigs calls the existing typed providers. The ordinary outbound Copy
// gate deliberately remains unchanged: its ServiceUUID exclusion is correct.
func ownedConfigs(link RelayLink, p linkPayload) (drafts.InboundConfig, drafts.OutboundConfig, drafts.OutboundConfig, error) {
	raw := transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}
	serverSecurity := security.SecurityConfig{Kind: security.KindReality, Reality: &security.RealitySettings{Target: p.Connection.RealityTarget, ServerNames: []string{p.Connection.ServerName}, PrivateKey: p.RealityPair.PrivateKey, ShortIDs: []string{p.ShortID}}}
	protocol, err := json.Marshal(map[string]string{"decryption": "none", "flow": p.Connection.Flow})
	if err != nil {
		return drafts.InboundConfig{}, drafts.OutboundConfig{}, drafts.OutboundConfig{}, err
	}
	created, err := inbound.CreateInbound(link.LandingNodeID, inbound.CreateInput{Source: inbound.InboundConfig{Protocol: ir.ProtocolVLESS, Listen: p.Connection.LandingListen, ProtocolConfig: protocol, Transport: raw, Security: serverSecurity}, ID: p.LandingInboundID, Tag: p.LandingInboundID, Port: p.Connection.LandingPort, DefaultOutboundID: p.LandingOutboundID})
	if err != nil {
		return drafts.InboundConfig{}, drafts.OutboundConfig{}, drafts.OutboundConfig{}, err
	}
	proxy := drafts.OutboundConfig{OutboundConfig: ir.OutboundConfig{ID: p.SourceOutboundID, Tag: p.SourceOutboundID, Protocol: ir.ProtocolVLESS}, VLESS: outbound.VLESSConfig{Address: p.Connection.LandingAddress, Port: p.Connection.LandingPort, ServiceUUID: p.Credential.VLESSUUID, Encryption: "none", Flow: p.Connection.Flow, Transport: raw, Security: security.SecurityConfig{Kind: security.KindReality, Reality: &security.RealitySettings{ServerName: p.Connection.ServerName, Fingerprint: p.Connection.Fingerprint, PublicKey: p.RealityPair.PublicKey, ShortID: p.ShortID}}}}
	if _, err := outbound.BuildVLESSOutboundIR(outbound.ResolvedOutbound{ResolvedOutbound: ir.ResolvedOutbound{OutboundConfig: proxy.OutboundConfig}, VLESS: proxy.VLESS}); err != nil {
		return drafts.InboundConfig{}, drafts.OutboundConfig{}, drafts.OutboundConfig{}, err
	}
	direct := drafts.OutboundConfig{OutboundConfig: ir.OutboundConfig{ID: p.LandingOutboundID, Tag: p.LandingOutboundID, Protocol: ir.ProtocolFreedom}}
	if _, err := outbound.BuildFreedomOutboundIR(outbound.ResolvedOutbound{ResolvedOutbound: ir.ResolvedOutbound{OutboundConfig: direct.OutboundConfig}, Freedom: direct.Freedom}); err != nil {
		return drafts.InboundConfig{}, drafts.OutboundConfig{}, drafts.OutboundConfig{}, err
	}
	return drafts.InboundConfig(created), proxy, direct, nil
}

func (s *Service) CreateRelayLink(ctx context.Context, input CreateInput) (MutationResult, error) {
	if input.Mode != Mode || input.SourceNodeID == "" || input.LandingNodeID == "" || input.SourceNodeID == input.LandingNodeID || len(input.SourceInboundIDs) == 0 || !connectionValid(input.Connection) {
		return MutationResult{}, relayError(derrors.CodeInvalid, "relay creation input is invalid", "", "input")
	}
	link := RelayLink{ID: uuid.NewString(), SourceNodeID: input.SourceNodeID, LandingNodeID: input.LandingNodeID}
	pair, err := security.GenerateRealityKeyPair()
	if err != nil {
		return MutationResult{}, err
	}
	short, err := security.GenerateRealityShortID()
	if err != nil {
		return MutationResult{}, err
	}
	p := linkPayload{Version: 1, Mode: Mode, ServiceID: uuid.NewString(), StatIdentity: uuid.NewString(), Credential: credential{Protocol: "vless", VLESSUUID: uuid.NewString()}, RealityPair: pair, ShortID: short, SourceInboundIDs: slices.Clone(input.SourceInboundIDs), SourceOutboundID: "relay-" + link.ID + "-out", LandingInboundID: "relay-" + link.ID + "-in", LandingOutboundID: "relay-" + link.ID + "-direct", Connection: input.Connection}
	in, proxy, direct, err := ownedConfigs(link, p)
	if err != nil {
		return MutationResult{}, err
	}
	var result MutationResult
	err = s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		source, landing, err := s.ends(ctx, tx, input.SourceNodeID, input.LandingNodeID)
		if err != nil {
			return err
		}
		links, err := s.links.ListTx(ctx, tx, RelayFilter{})
		if err != nil {
			return err
		}
		chosen := map[string]bool{}
		for _, id := range p.SourceInboundIDs {
			if id == "" || chosen[id] {
				return relayError(derrors.CodeInvalid, "source inbound selection is invalid", source.NodeID, "source_inbound_ids")
			}
			chosen[id] = true
		}
		for _, other := range links {
			op, err := decodePayload(other)
			if err != nil {
				return err
			}
			if other.SourceNodeID == source.NodeID {
				for _, id := range op.SourceInboundIDs {
					if chosen[id] {
						return relayError(derrors.CodeConflict, "source inbound already belongs to a relay", source.NodeID, "inbounds[id="+id+"]")
					}
				}
			}
			if other.LandingNodeID == source.NodeID && chosen[op.LandingInboundID] {
				return relayError(derrors.CodeConflict, "a managed landing inbound cannot become a source", source.NodeID, "source_inbound_ids")
			}
		}
		bindings, err := s.bindings.ListBindingsByNodeTx(ctx, tx, landing.NodeID)
		if err != nil {
			return err
		}
		for _, b := range bindings {
			if slices.Contains(b.InboundIDs, p.LandingInboundID) {
				return relayError(derrors.CodeConflict, "landing ID is reserved by a Binding", landing.NodeID, "bindings")
			}
		}
		for _, v := range landing.Document.Inbounds {
			if v.ID == in.ID || v.Tag == in.Tag || v.Port == in.Port {
				return relayError(derrors.CodeConflict, "landing inbound ID, tag or port is occupied", landing.NodeID, "inbounds")
			}
		}
		for _, d := range []struct {
			draft drafts.Draft
			owned drafts.OutboundConfig
		}{{source, proxy}, {landing, direct}} {
			for _, v := range d.draft.Document.Outbounds {
				if v.ID == d.owned.ID || v.Tag == d.owned.Tag {
					return relayError(derrors.CodeConflict, "owned outbound ID or tag is occupied", d.draft.NodeID, "outbounds")
				}
			}
		}
		sourceIns := slices.Clone(source.Document.Inbounds)
		found := map[string]bool{}
		for i := range sourceIns {
			if chosen[sourceIns[i].ID] {
				sourceIns[i].DefaultOutboundID = proxy.ID
				found[sourceIns[i].ID] = true
			}
		}
		if len(found) != len(chosen) {
			return relayError(derrors.CodeInvalid, "selected saved source inbound was not found", source.NodeID, "source_inbound_ids")
		}
		sourceOuts := append(slices.Clone(source.Document.Outbounds), proxy)
		landingIns := append(slices.Clone(landing.Document.Inbounds), in)
		landingOuts := append(slices.Clone(landing.Document.Outbounds), direct)
		patcher := drafts.NewPatchService(copyDraftTx{s.drafts, tx})
		source, err = patcher.PatchDraft(ctx, source.NodeID, drafts.Patch{Inbounds: &sourceIns, Outbounds: &sourceOuts})
		if err != nil {
			return err
		}
		landing, err = patcher.PatchDraft(ctx, landing.NodeID, drafts.Patch{Inbounds: &landingIns, Outbounds: &landingOuts})
		if err != nil {
			return err
		}
		link.Payload, err = json.Marshal(p)
		if err != nil {
			return err
		}
		link, err = s.links.CreateTx(ctx, tx, link)
		if err != nil {
			return err
		}
		result = MutationResult{Link: view(link, p), Saved: []SavedNode{saved(landing, true), saved(source, true)}}
		return nil
	})
	if err != nil {
		return MutationResult{}, err
	}
	return result, nil
}

// ReadRelaysTx is the sole production provenance reader. It checks the actual
// saved owned objects at both ends, not a prefix or a Draft service_uuid.
func (s *Service) ReadRelaysTx(ctx context.Context, tx *sql.Tx, nodeID string) ([]xraymodel.RelayProjection, error) {
	links, err := s.links.ListTx(ctx, tx, RelayFilter{})
	if err != nil {
		return nil, err
	}
	result := []xraymodel.RelayProjection{}
	for _, link := range links {
		if link.SourceNodeID != nodeID && link.LandingNodeID != nodeID {
			continue
		}
		p, err := decodePayload(link)
		if err != nil {
			return nil, err
		}
		source, landing, err := s.ends(ctx, tx, link.SourceNodeID, link.LandingNodeID)
		if err != nil {
			return nil, err
		}
		if err := checkOwned(link, p, source, landing); err != nil {
			return nil, err
		}
		bindings, err := s.bindings.ListBindingsByNodeTx(ctx, tx, link.LandingNodeID)
		if err != nil {
			return nil, err
		}
		for _, b := range bindings {
			if b.Enabled && slices.Contains(b.InboundIDs, p.LandingInboundID) {
				return nil, relayError(derrors.CodeConflict, "managed landing cannot accept ordinary Client bindings", link.LandingNodeID, "bindings")
			}
		}
		r := xraymodel.RelayProjection{LinkID: link.ID, ServiceID: p.ServiceID, Version: p.Version, SourceNodeID: link.SourceNodeID, LandingNodeID: link.LandingNodeID, SourceInboundIDs: slices.Clone(p.SourceInboundIDs)}
		if nodeID == link.LandingNodeID {
			r.Role = "landing"
			r.InboundID = p.LandingInboundID
			r.OutboundID = p.LandingOutboundID
			r.InboundTag = p.LandingInboundID
			r.OutboundTag = p.LandingOutboundID
			r.Member = inbound.ServiceMember{ServiceID: p.ServiceID, LinkID: link.ID, Version: p.Version, UUID: p.Credential.VLESSUUID, StatIdentity: p.StatIdentity}
		} else {
			r.Role = "source"
			r.OutboundID = p.SourceOutboundID
			r.OutboundTag = p.SourceOutboundID
		}
		result = append(result, r)
	}
	return result, nil
}
func checkOwned(link RelayLink, p linkPayload, source, landing drafts.Draft) error {
	if err := checkOwnedObjects(link, p, source, landing); err != nil {
		return err
	}
	for _, id := range p.SourceInboundIDs {
		i := slices.IndexFunc(source.Document.Inbounds, func(v drafts.InboundConfig) bool { return v.ID == id })
		if i < 0 || source.Document.Inbounds[i].DefaultOutboundID != p.SourceOutboundID {
			return relayError(derrors.CodeConflict, "saved source inbound no longer selects this relay", source.NodeID, "inbounds[id="+id+"].default_outbound_id")
		}
	}
	return nil
}

func checkOwnedObjects(link RelayLink, p linkPayload, source, landing drafts.Draft) error {
	in, proxy, direct, err := ownedConfigs(link, p)
	if err != nil {
		return err
	}
	for _, item := range []struct {
		d    drafts.Draft
		want drafts.OutboundConfig
	}{{source, proxy}, {landing, direct}} {
		i := slices.IndexFunc(item.d.Document.Outbounds, func(v drafts.OutboundConfig) bool { return v.ID == item.want.ID })
		if i < 0 || !reflect.DeepEqual(item.d.Document.Outbounds[i], item.want) {
			return relayError(derrors.CodeConflict, "saved relay owned outbound differs", item.d.NodeID, "outbounds[id="+item.want.ID+"]")
		}
	}
	i := slices.IndexFunc(landing.Document.Inbounds, func(v drafts.InboundConfig) bool { return v.ID == in.ID })
	if i < 0 || !reflect.DeepEqual(landing.Document.Inbounds[i], in) {
		return relayError(derrors.CodeConflict, "saved relay owned inbound differs", landing.NodeID, "inbounds[id="+in.ID+"]")
	}

	return nil
}
func (s *Service) ListRelayLinks(ctx context.Context, filter RelayFilter) ([]View, error) {
	result := []View{}
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		links, err := s.links.ListTx(ctx, tx, filter)
		if err != nil {
			return err
		}
		for _, link := range links {
			p, err := decodePayload(link)
			if err != nil {
				return err
			}
			result = append(result, view(link, p))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
func (s *Service) GetRelayLink(ctx context.Context, id string) (View, error) {
	var result View
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		link, err := s.links.GetTx(ctx, tx, id)
		if err != nil {
			return err
		}
		p, err := decodePayload(link)
		if err != nil {
			return err
		}
		result = view(link, p)
		return nil
	})
	return result, err
}

func (s *Service) UpdateRelayLink(ctx context.Context, id string, patch UpdateInput) (MutationResult, error) {
	var result MutationResult
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		link, err := s.links.GetTx(ctx, tx, id)
		if err != nil {
			return err
		}
		p, err := decodePayload(link)
		if err != nil {
			return err
		}
		source, landing, err := s.ends(ctx, tx, link.SourceNodeID, link.LandingNodeID)
		if err != nil {
			return err
		}
		if err := checkOwned(link, p, source, landing); err != nil {
			return err
		}
		old := p.Connection
		c := old
		for _, field := range []struct {
			p      *string
			target *string
		}{{patch.LandingAddress, &c.LandingAddress}, {patch.LandingListen, &c.LandingListen}, {patch.RealityTarget, &c.RealityTarget}, {patch.ServerName, &c.ServerName}, {patch.Fingerprint, &c.Fingerprint}, {patch.Flow, &c.Flow}} {
			if field.p != nil {
				*field.target = *field.p
			}
		}
		if patch.LandingPort != nil {
			c.LandingPort = *patch.LandingPort
		}
		if !connectionValid(c) {
			return relayError(derrors.CodeInvalid, "relay connection input is invalid", "", "connection")
		}
		if c == old {
			result = MutationResult{Link: view(link, p), Saved: []SavedNode{saved(landing, false), saved(source, false)}}
			return nil
		}
		p.Connection = c
		p.Version++
		in, proxy, _, err := ownedConfigs(link, p)
		if err != nil {
			return err
		}
		si := slices.IndexFunc(source.Document.Outbounds, func(v drafts.OutboundConfig) bool { return v.ID == p.SourceOutboundID })
		li := slices.IndexFunc(landing.Document.Inbounds, func(v drafts.InboundConfig) bool { return v.ID == p.LandingInboundID })
		for _, v := range landing.Document.Inbounds {
			if v.ID != in.ID && v.Port == in.Port {
				return relayError(derrors.CodeConflict, "landing port is occupied", landing.NodeID, "inbounds")
			}
		}
		sourceChanged := !reflect.DeepEqual(source.Document.Outbounds[si], proxy)
		landingChanged := !reflect.DeepEqual(landing.Document.Inbounds[li], in)
		patcher := drafts.NewPatchService(copyDraftTx{s.drafts, tx})
		if sourceChanged {
			out := slices.Clone(source.Document.Outbounds)
			out[si] = proxy
			source, err = patcher.PatchDraft(ctx, source.NodeID, drafts.Patch{Outbounds: &out})
			if err != nil {
				return err
			}
		}
		if landingChanged {
			ins := slices.Clone(landing.Document.Inbounds)
			ins[li] = in
			landing, err = patcher.PatchDraft(ctx, landing.NodeID, drafts.Patch{Inbounds: &ins})
			if err != nil {
				return err
			}
		}
		link.Payload, err = json.Marshal(p)
		if err != nil {
			return err
		}
		link, err = s.links.UpdateTx(ctx, tx, link)
		if err != nil {
			return err
		}
		result = MutationResult{Link: view(link, p), Saved: []SavedNode{saved(landing, true), saved(source, true)}}
		return nil
	})
	if err != nil {
		return MutationResult{}, err
	}
	return result, nil
}

func (s *Service) DeleteRelayLink(ctx context.Context, id string) (MutationResult, error) {
	var result MutationResult
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		link, err := s.links.GetTx(ctx, tx, id)
		if err != nil {
			return err
		}
		p, err := decodePayload(link)
		if err != nil {
			return err
		}
		source, landing, err := s.ends(ctx, tx, link.SourceNodeID, link.LandingNodeID)
		if err != nil {
			return err
		}
		if err := checkOwnedObjects(link, p, source, landing); err != nil {
			return err
		}
		// Do not use checkOwned here: normal explicit detachment is a prerequisite
		// for Delete, and must not be repaired back to the link's old route.
		for _, d := range []struct {
			doc     drafts.Draft
			out     string
			ownedIn string
		}{{source, p.SourceOutboundID, ""}, {landing, p.LandingOutboundID, p.LandingInboundID}} {
			if err := deleteReferences(d.doc, d.out, d.ownedIn); err != nil {
				return err
			}
		}
		bindings, err := s.bindings.ListBindingsByNodeTx(ctx, tx, landing.NodeID)
		if err != nil {
			return err
		}
		for _, b := range bindings {
			if slices.Contains(b.InboundIDs, p.LandingInboundID) {
				return relayError(derrors.CodeConflict, "landing inbound is referenced by a Binding", landing.NodeID, "bindings")
			}
		}
		si := slices.IndexFunc(source.Document.Outbounds, func(v drafts.OutboundConfig) bool { return v.ID == p.SourceOutboundID })
		li := slices.IndexFunc(landing.Document.Inbounds, func(v drafts.InboundConfig) bool { return v.ID == p.LandingInboundID })
		lo := slices.IndexFunc(landing.Document.Outbounds, func(v drafts.OutboundConfig) bool { return v.ID == p.LandingOutboundID })
		if si < 0 || li < 0 || lo < 0 {
			return relayError(derrors.CodeConflict, "relay owned object is missing", "", "owned_objects")
		}
		out := slices.Delete(slices.Clone(source.Document.Outbounds), si, si+1)
		ins := slices.Delete(slices.Clone(landing.Document.Inbounds), li, li+1)
		direct := slices.Delete(slices.Clone(landing.Document.Outbounds), lo, lo+1)
		patcher := drafts.NewPatchService(copyDraftTx{s.drafts, tx})
		source, err = patcher.PatchDraft(ctx, source.NodeID, drafts.Patch{Outbounds: &out})
		if err != nil {
			return err
		}
		landing, err = patcher.PatchDraft(ctx, landing.NodeID, drafts.Patch{Inbounds: &ins, Outbounds: &direct})
		if err != nil {
			return err
		}
		if err := s.links.DeleteTx(ctx, tx, id); err != nil {
			return err
		}
		result = MutationResult{Link: view(link, p), Saved: []SavedNode{saved(landing, true), saved(source, true)}}
		return nil
	})
	if err != nil {
		return MutationResult{}, err
	}
	return result, nil
}
func deleteReferences(d drafts.Draft, outboundID, ownedInbound string) error {
	tag := ""
	for _, o := range d.Document.Outbounds {
		if o.ID == outboundID {
			tag = o.Tag
		}
	}
	block := func(path string) error {
		return relayError(derrors.CodeConflict, "explicit live reference must be changed and saved before relay deletion", d.NodeID, path)
	}
	for _, in := range d.Document.Inbounds {
		if in.ID == ownedInbound {
			continue
		}
		path := "inbounds[id=" + in.ID + "]"
		if in.DefaultOutboundID == outboundID {
			return block(path + ".default_outbound_id")
		}
		if tag != "" && in.Sockopt.DialerProxy == tag {
			return block(path + ".sockopt.dialer_proxy")
		}
	}
	for _, out := range d.Document.Outbounds {
		if out.ID == outboundID {
			continue
		}
		path := "outbounds[id=" + out.ID + "]"
		if out.DependencyOutboundID == outboundID {
			return block(path + ".dependency_outbound_id")
		}
		if tag != "" && out.Sockopt.DialerProxy == tag {
			return block(path + ".sockopt.dialer_proxy")
		}
		if tag != "" && out.VLESS.DownloadSettings != nil && out.VLESS.DownloadSettings.Sockopt.DialerProxy == tag {
			return block(path + ".vless.download_settings.sockopt.dialer_proxy")
		}
	}
	return nil
}
