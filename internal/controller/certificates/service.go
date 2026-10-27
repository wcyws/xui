package certificates

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"sync"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
	"github.com/wcyws/xui/internal/node/cert"
)

type CloudflareRepository interface {
	CreateProvider(context.Context, Provider) (Provider, error)
	GetProvider(context.Context, string) (Provider, error)
	ListProviders(context.Context) ([]Provider, error)
	CreateHostname(context.Context, Hostname) (Hostname, error)
	GetHostname(context.Context, string) (Hostname, error)
	ListHostnames(context.Context, HostnameFilter) ([]Hostname, error)
}
type ProfileRepository interface {
	CreateProfile(context.Context, Profile) (Profile, error)
	GetProfile(context.Context, string) (Profile, error)
	ListProfiles(context.Context, string) ([]Profile, error)
}
type NodeReader interface {
	Get(context.Context, string) (nodes.Node, error)
}
type Transport interface {
	Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error)
}
type Service struct {
	cloudflare     CloudflareRepository
	profiles       ProfileRepository
	nodes          NodeReader
	codec          credentials.SecretCodec
	transport      Transport
	creator        *tasks.TaskCreator
	store          TaskStore
	dispatcher     *tasks.Dispatcher
	pending        sync.Map
	dnsPending     sync.Map
	bindingTx      drafts.TxRunner
	bindingDrafts  drafts.DraftReader
	bindingPatcher DraftPatcher
}

func NewService(cf CloudflareRepository, profiles ProfileRepository, nodes NodeReader, codec credentials.SecretCodec, transport Transport, creator *tasks.TaskCreator, store TaskStore, dispatcher *tasks.Dispatcher) *Service {
	return &Service{cloudflare: cf, profiles: profiles, nodes: nodes, codec: codec, transport: transport, creator: creator, store: store, dispatcher: dispatcher}
}
func (s *Service) CreateCloudflareProvider(ctx context.Context, in CreateProviderInput) (ProviderView, error) {
	if !present(in.Name) || !present(in.ZoneID) || !present(in.Token) {
		return ProviderView{}, invalid("name, zone_id and token are required")
	}
	id, err := newID()
	if err != nil {
		return ProviderView{}, err
	}
	encoded := s.codec.Encode([]byte(in.Token))
	if encoded.IsErr() {
		return ProviderView{}, encoded.Err()
	}
	provider, err := s.cloudflare.CreateProvider(ctx, Provider{ID: id, Name: in.Name, ZoneID: in.ZoneID, EncryptedToken: encoded.Value()})
	if err != nil {
		return ProviderView{}, err
	}
	return safeProvider(provider), nil
}
func (s *Service) ListCloudflareProviders(ctx context.Context) ([]ProviderView, error) {
	rows, err := s.cloudflare.ListProviders(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ProviderView, 0, len(rows))
	for _, p := range rows {
		out = append(out, safeProvider(p))
	}
	return out, nil
}
func safeProvider(p Provider) ProviderView {
	return ProviderView{ID: p.ID, Name: p.Name, ZoneID: p.ZoneID, HasToken: len(p.EncryptedToken) > 0, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt}
}
func (s *Service) CreateHostname(ctx context.Context, in CreateHostnameInput) (Hostname, error) {
	if !present(in.NodeID) || !present(in.ProviderID) || !cert.ValidHostname(in.FQDN) {
		return Hostname{}, invalid("explicit Node, provider and hostname are required")
	}
	if _, err := s.nodes.Get(ctx, in.NodeID); err != nil {
		return Hostname{}, err
	}
	if _, err := s.cloudflare.GetProvider(ctx, in.ProviderID); err != nil {
		return Hostname{}, err
	}
	id, err := newID()
	if err != nil {
		return Hostname{}, err
	}
	return s.cloudflare.CreateHostname(ctx, Hostname{ID: id, NodeID: in.NodeID, ProviderID: in.ProviderID, FQDN: in.FQDN})
}
func (s *Service) ListHostnames(ctx context.Context, filter HostnameFilter) ([]Hostname, error) {
	return s.cloudflare.ListHostnames(ctx, filter)
}
func (s *Service) CreateCertificateProfile(ctx context.Context, in CreateProfileInput) (Profile, error) {
	if !present(in.Name) || !present(in.HostnameID) {
		return Profile{}, invalid("name and hostname_id are required")
	}
	h, err := s.cloudflare.GetHostname(ctx, in.HostnameID)
	if err != nil {
		return Profile{}, err
	}
	provider, err := s.cloudflare.GetProvider(ctx, h.ProviderID)
	if err != nil {
		return Profile{}, err
	}
	if _, err := s.nodes.Get(ctx, h.NodeID); err != nil {
		return Profile{}, err
	}
	id, err := newID()
	if err != nil {
		return Profile{}, err
	}
	// Reuse the receiving domain's actual executable policy validation. This
	// does not decrypt or execute anything while saving center configuration.
	p := cert.Policy{ProfileID: id, NodeID: h.NodeID, Hostname: h.FQDN, ProviderID: provider.ID, ZoneID: provider.ZoneID, Token: "present", CADirectory: in.CADirectory, AccountEmail: in.AccountEmail, CertificatePath: in.CertificatePath, PrivateKeyPath: in.PrivateKeyPath}
	if err := p.Validate(); err != nil {
		return Profile{}, invalid("invalid explicit certificate policy")
	}
	return s.profiles.CreateProfile(ctx, Profile{ID: id, Name: in.Name, HostnameID: h.ID, NodeID: h.NodeID, CADirectory: in.CADirectory, AccountEmail: in.AccountEmail, CertificatePath: in.CertificatePath, PrivateKeyPath: in.PrivateKeyPath})
}
func (s *Service) ListCertificateProfiles(ctx context.Context, nodeID string) ([]Profile, error) {
	return s.profiles.ListProfiles(ctx, nodeID)
}
func (s *Service) freeze(ctx context.Context, nodeID, id string) (cert.Policy, error) {
	if !present(nodeID) || !present(id) {
		return cert.Policy{}, invalid("explicit Node and profile_id are required")
	}
	if _, err := s.nodes.Get(ctx, nodeID); err != nil {
		return cert.Policy{}, err
	}
	p, err := s.profiles.GetProfile(ctx, id)
	if err != nil {
		return cert.Policy{}, err
	}
	h, err := s.cloudflare.GetHostname(ctx, p.HostnameID)
	if err != nil {
		return cert.Policy{}, err
	}
	if p.NodeID != nodeID || h.NodeID != nodeID {
		return cert.Policy{}, invalid("certificate profile belongs to another Node")
	}
	provider, err := s.cloudflare.GetProvider(ctx, h.ProviderID)
	if err != nil {
		return cert.Policy{}, err
	}
	decoded := s.codec.Decode(provider.EncryptedToken)
	if decoded.IsErr() {
		return cert.Policy{}, decoded.Err()
	}
	policy := cert.Policy{ProfileID: p.ID, NodeID: nodeID, Hostname: h.FQDN, ProviderID: provider.ID, ZoneID: provider.ZoneID, Token: string(decoded.Value()), CADirectory: p.CADirectory, AccountEmail: p.AccountEmail, CertificatePath: p.CertificatePath, PrivateKeyPath: p.PrivateKeyPath}
	if err := policy.Validate(); err != nil {
		return cert.Policy{}, invalid("invalid stored certificate policy")
	}
	return policy, nil
}
func present(value string) bool { return strings.TrimSpace(value) != "" }
func invalid(message string) error {
	return derrors.New(derrors.CodeInvalid, message).WithOp("certificates")
}
func newID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]), nil
}
