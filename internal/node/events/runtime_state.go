//go:build linux

// Package events owns the complete Node runtime package. It does not own the
// Agent, Core, certificate jobs or database lifetime; their original owners
// grant the short capture window and the CLI performs the offline switch.
package events

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/contracts/traffic"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	nodetraffic "github.com/wcyws/xui/internal/node/traffic"
	"github.com/wcyws/xui/internal/node/xray"
)

const NodePackageFormat = "xui-node-v1"

type RuntimeLayout struct {
	StateDBPath      string              `json:"state_db_path"`
	AgentConfigPath  string              `json:"agent_config_path"`
	APIAddress       string              `json:"api_address"`
	Core             xray.ConfiguredCore `json:"core"`
	AgentBinary      string              `json:"agent_binary"`
	CLIBinary        string              `json:"cli_binary"`
	ServiceFiles     []string            `json:"service_files"`
	Dependencies     []string            `json:"dependencies"`
	CertificateFiles map[string]string   `json:"certificate_files,omitempty"`
}
type PackageEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Purpose string `json:"purpose"`
	Mode    uint32 `json:"mode"`
	SHA256  string `json:"sha256"`
	Size    int64  `json:"size"`
}
type PackageMember struct {
	ClientID             string `json:"client_id"`
	InboundID            string `json:"inbound_id"`
	Protocol             string `json:"protocol"`
	StatIdentity         string `json:"stat_identity"`
	AuthenticationSHA256 string `json:"authentication_sha256"`
}
type PackageServiceMember struct {
	LinkID               string `json:"link_id"`
	ServiceID            string `json:"service_id"`
	Version              int64  `json:"version"`
	Role                 string `json:"role"`
	InboundID            string `json:"inbound_id,omitempty"`
	OutboundID           string `json:"outbound_id,omitempty"`
	StatIdentity         string `json:"stat_identity,omitempty"`
	AuthenticationSHA256 string `json:"authentication_sha256"`
}

type RuntimeManifest struct {
	Services              []PackageServiceMember `json:"services,omitempty"`
	Format                string                 `json:"format"`
	NodeID                string                 `json:"node_id"`
	CreatedAt             time.Time              `json:"created_at"`
	CutAt                 time.Time              `json:"cut_at"`
	CoreStoppedAt         time.Time              `json:"core_stopped_at"`
	Architecture          string                 `json:"architecture"`
	AgentVersion          string                 `json:"agent_version"`
	CLIVersion            string                 `json:"cli_version"`
	CoreVersion           string                 `json:"core_version"`
	RevisionID            string                 `json:"revision_id"`
	Layout                RuntimeLayout          `json:"layout"`
	Schema                core.NodeSchema        `json:"schema"`
	Members               []PackageMember        `json:"members"`
	Entries               []PackageEntry         `json:"entries"`
	ContainsSensitiveData bool                   `json:"contains_sensitive_data"`
}

type RuntimePackage struct {
	Directory string
	Manifest  RuntimeManifest
	Database  string
	SHA256    string
}

func (p *RuntimePackage) Cleanup() error                  { return os.RemoveAll(p.Directory) }
func (p *RuntimePackage) EntryPath(e PackageEntry) string { return filepath.Join(p.Directory, e.Name) }

// CaptureRuntimeState directly adapts XUI controller_package.go's private
// staging/copy/digest sequence. Its caller holds the original traffic owner,
// has drained certificate jobs and has stopped the real Core. Compression is
// deliberately a separate call after that window has been released.
func CaptureRuntimeState(ctx context.Context, db *sql.DB, layout RuntimeLayout, source deploy.CurrentBundleConfig, certPaths []string, cut, stopped time.Time) (*RuntimePackage, error) {
	dir, err := os.MkdirTemp(filepath.Dir(layout.StateDBPath), ".node-capture-")
	if err != nil {
		return nil, err
	}
	p := &RuntimePackage{Directory: dir}
	fail := func(err error) (*RuntimePackage, error) { return nil, errors.Join(err, p.Cleanup()) }
	p.Database = filepath.Join(dir, "node.db")
	if _, err := core.BackupNodeDB(ctx, db, p.Database); err != nil {
		return fail(err)
	}
	schema, err := core.ReadNodeSchema(ctx, db)
	if err != nil {
		return fail(err)
	}
	members, err := PackageMembers(source)
	if err != nil {
		return fail(err)
	}
	serviceMembers, err := PackageServices(source)
	if err != nil {
		return fail(err)
	}
	p.Manifest = RuntimeManifest{Services: serviceMembers, Format: NodePackageFormat, NodeID: source.NodeID, CreatedAt: time.Now().UTC(), CutAt: cut, CoreStoppedAt: stopped, Architecture: runtime.GOARCH, CoreVersion: source.CoreVersion, RevisionID: source.RevisionID, Layout: layout, Schema: schema, Members: members, ContainsSensitiveData: true}
	paths := map[string]string{layout.AgentConfigPath: "agent-config", layout.Core.ConfigPath: "config", layout.Core.Binary: "dependency", layout.AgentBinary: "dependency", layout.CLIBinary: "dependency", filepath.Join(layout.StateDBPath+".bundles", hex.EncodeToString([]byte(source.RevisionID))+".json"): "source"}
	for _, path := range append(append([]string{}, layout.ServiceFiles...), layout.Dependencies...) {
		paths[path] = "dependency"
	}
	for _, path := range layout.CertificateFiles {
		paths[path] = "config-file"
	}
	for _, path := range certPaths {
		if err := filepath.WalkDir(path, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				paths[path] = "certificate"
			}
			return nil
		}); err != nil {
			return fail(err)
		}
	}
	// Exact referenced PEM/key/files are part of the package even when they
	// were installed outside the certificate profile root.
	var config any
	if err := json.Unmarshal(source.CompleteConfig, &config); err != nil {
		return fail(err)
	}
	for _, path := range ReferencedFiles(config) {
		if _, exists := paths[path]; !exists {
			paths[path] = "config-file"
		}
	}
	keys := make([]string, 0, len(paths))
	for path := range paths {
		keys = append(keys, path)
	}
	sort.Strings(keys)
	for _, path := range keys {
		info, err := os.Stat(path)
		if err != nil {
			return fail(err)
		}
		if !info.Mode().IsRegular() {
			return fail(errors.New("runtime package requires regular file content"))
		}
		name := fmt.Sprintf("files/%06d", len(p.Manifest.Entries))
		dest := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
			return fail(err)
		}
		if err := CopyPrivate(ctx, path, dest, info.Mode().Perm()); err != nil {
			return fail(err)
		}
		digest, err := FileSHA256(ctx, dest)
		if err != nil {
			return fail(err)
		}
		p.Manifest.Entries = append(p.Manifest.Entries, PackageEntry{Name: name, Path: path, Purpose: paths[path], Mode: uint32(info.Mode().Perm()), SHA256: digest, Size: info.Size()})
	}
	dbHash, err := FileSHA256(ctx, p.Database)
	if err != nil {
		return fail(err)
	}
	info, err := os.Stat(p.Database)
	if err != nil {
		return fail(err)
	}
	p.Manifest.Entries = append(p.Manifest.Entries, PackageEntry{Name: "node.db", Path: layout.StateDBPath, Purpose: "database", Mode: 0600, SHA256: dbHash, Size: info.Size()})
	return p, nil
}

func PackageMembers(source deploy.CurrentBundleConfig) ([]PackageMember, error) {
	var p policy.TrafficPolicyDocument
	if err := json.Unmarshal(source.TrafficPolicyJSON, &p); err != nil {
		return nil, err
	}
	if err := p.ValidateFull(); err != nil {
		return nil, err
	}
	var root struct {
		Inbounds []struct {
			Tag      string `json:"tag"`
			Protocol string `json:"protocol"`
			Settings struct {
				Clients []struct {
					Email string `json:"email"`
					ID    string `json:"id"`
					Auth  string `json:"auth"`
				} `json:"clients"`
			} `json:"settings"`
		} `json:"inbounds"`
	}
	if err := json.Unmarshal(source.CompleteConfig, &root); err != nil {
		return nil, err
	}
	tags := map[string]string{}
	emails := map[string]string{}
	for _, t := range p.InboundIdentities {
		tags[t.ObjectID] = t.XrayTag
	}
	for _, c := range p.ClientIdentities {
		emails[c.ClientID] = c.XrayUserStatIdentity
	}
	members := []PackageMember{}
	for _, m := range p.InboundMemberships {
		for _, id := range m.ClientIDs {
			found := false
			for _, in := range root.Inbounds {
				if in.Tag != tags[m.InboundID] || in.Protocol != m.Protocol {
					continue
				}
				for _, c := range in.Settings.Clients {
					if c.Email != emails[id] {
						continue
					}
					auth := c.ID
					if m.Protocol == "hysteria" {
						auth = c.Auth
					}
					if auth == "" {
						return nil, errors.New("package member authentication missing")
					}
					digest := sha256.Sum256([]byte(auth))
					members = append(members, PackageMember{ClientID: id, InboundID: m.InboundID, Protocol: m.Protocol, StatIdentity: c.Email, AuthenticationSHA256: hex.EncodeToString(digest[:])})
					found = true
				}
			}
			if !found {
				return nil, errors.New("complete Bundle member missing from configuration")
			}
		}
	}
	return members, nil
}

func ReferencedFiles(value any) []string {
	paths := map[string]bool{}
	var walk func(any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			for k, x := range v {
				if s, ok := x.(string); ok && (k == "certificateFile" || k == "keyFile" || k == "file") {
					if filepath.IsAbs(s) {
						paths[s] = true
					}
				}
				walk(x)
			}
		case []any:
			for _, x := range v {
				walk(x)
			}
		}
	}
	walk(value)
	out := []string{}
	for path := range paths {
		out = append(out, path)
	}
	sort.Strings(out)
	return out
}

// WriteRuntimePackage reuses the existing tar/gzip and context reader pattern;
// it runs without holding the traffic owner or a maintenance window.
func WriteRuntimePackage(ctx context.Context, p *RuntimePackage) (command.StateExportResult, error) {
	path := filepath.Join(p.Directory, "node-state.tar.gz")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return command.StateExportResult{}, err
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	raw, err := json.Marshal(p.Manifest)
	if err == nil {
		err = tw.WriteHeader(&tar.Header{Name: "manifest.json", Mode: 0600, Size: int64(len(raw))})
	}
	if err == nil {
		_, err = tw.Write(raw)
	}
	for _, e := range p.Manifest.Entries {
		if err != nil {
			break
		}
		var src *os.File
		src, err = os.Open(p.EntryPath(e))
		if err != nil {
			break
		}
		err = tw.WriteHeader(&tar.Header{Name: e.Name, Mode: 0600, Size: e.Size})
		if err == nil {
			_, err = io.Copy(tw, contextReader{ctx, src})
		}
		err = errors.Join(err, src.Close())
	}
	err = errors.Join(err, tw.Close(), gz.Close(), f.Close())
	if err != nil {
		return command.StateExportResult{}, err
	}
	return command.StateExportResult{Path: path, CreatedAt: p.Manifest.CreatedAt, CutAt: p.Manifest.CutAt, CoreStoppedAt: p.Manifest.CoreStoppedAt, CertificateJobsDrained: true}, nil
}

// StageRuntimePackage ports the same strict tar member/private upload flow as
// XUI stageControllerPackage/saveUploadedFile, originating in 3x-ui
// 2730e4d071ae7d05225d44930463fccfa89b630e (GNU GPL v3). Only this Node format
// and exact schema are accepted; no GORM, global state or dump branch is used.
func StageRuntimePackage(ctx context.Context, input io.Reader, directory string) (*RuntimePackage, error) {
	dir, err := os.MkdirTemp(directory, ".node-preview-")
	if err != nil {
		return nil, err
	}
	p := &RuntimePackage{Directory: dir, Database: filepath.Join(dir, "node.db")}
	fail := func(err error) (*RuntimePackage, error) { return nil, errors.Join(err, p.Cleanup()) }
	gz, err := gzip.NewReader(contextReader{ctx, input})
	if err != nil {
		return fail(err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	seen := map[string]bool{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fail(err)
		}
		if h.Typeflag != tar.TypeReg || seen[h.Name] || (h.Name != "manifest.json" && h.Name != "node.db" && !(strings.HasPrefix(h.Name, "files/") && len(h.Name) == 12 && filepath.Clean(h.Name) == h.Name && strings.Trim(h.Name[6:], "0123456789") == "")) {
			return fail(errors.New("invalid Node package member"))
		}
		seen[h.Name] = true
		dst := filepath.Join(dir, h.Name)
		if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
			return fail(err)
		}
		f, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return fail(err)
		}
		_, err = io.Copy(f, contextReader{ctx, tr})
		err = errors.Join(err, f.Close())
		if err != nil {
			return fail(err)
		}
	}
	if _, err := io.Copy(io.Discard, gz); err != nil {
		return fail(err)
	}
	if err := ReadJSON(filepath.Join(dir, "manifest.json"), &p.Manifest); err != nil {
		return fail(err)
	}
	m := p.Manifest
	if m.Format != NodePackageFormat || m.NodeID == "" || m.CreatedAt.IsZero() || len(seen) != len(m.Entries)+1 {
		return fail(errors.New("incomplete or unsupported Node package"))
	}
	declared := map[string]bool{}
	targets := map[string]bool{}
	for _, e := range m.Entries {
		if !seen[e.Name] || declared[e.Name] || !filepath.IsAbs(e.Path) || filepath.Clean(e.Path) != e.Path || targets[e.Path] {
			return fail(errors.New("Node package entry association mismatch"))
		}
		declared[e.Name] = true
		targets[e.Path] = true
		digest, err := FileSHA256(ctx, p.EntryPath(e))
		if err != nil {
			return fail(err)
		}
		info, err := os.Stat(p.EntryPath(e))
		if err != nil {
			return fail(err)
		}
		if digest != e.SHA256 || info.Size() != e.Size {
			return fail(errors.New("Node package checksum mismatch"))
		}
	}
	if !declared["node.db"] {
		return fail(errors.New("Node package database missing"))
	}
	db, err := core.ValidateNodeDB(ctx, p.Database, m.Schema)
	if err != nil {
		return fail(err)
	}
	node, err := core.NewMetaRepository(db).GetMeta(core.NodeIDMetaKey)
	if err == nil && node != m.NodeID {
		err = errors.New("Node package identity mismatch")
	}
	if err == nil {
		_, err = nodetraffic.NewTrafficSnapshotter(node, counters.NewCounterRepo(db)).WithRecovery(statepolicy.NewRecoveryStore(core.NewMetaRepository(db))).SnapshotTraffic()
	}
	if err == nil {
		err = validateCertificatePairs(p, db)
	}
	err = errors.Join(err, db.Close())
	if err != nil {
		return fail(err)
	}
	return p, nil
}

func validateCertificatePairs(p *RuntimePackage, db *sql.DB) error {
	raw, err := core.NewMetaRepository(db).GetMeta(cert.CertificateInstallationsMetaKey)
	if err != nil { // A missing certificate association is valid for non-TLS nodes.
		var count int
		if scanErr := db.QueryRow(`SELECT COUNT(*) FROM node_meta WHERE key=?`, cert.CertificateInstallationsMetaKey).Scan(&count); scanErr != nil {
			return scanErr
		}
		if count == 0 {
			return nil
		}
		return err
	}
	var records cert.CertificateInstallations
	if err := json.Unmarshal([]byte(raw), &records); err != nil {
		return err
	}
	for _, r := range records {
		if err := cert.ValidateRecoveryPair(p.PathFor(r.CertificatePath), p.PathFor(r.PrivateKeyPath)); err != nil {
			return err
		}
	}
	return nil
}
func (p *RuntimePackage) PathFor(target string) string {
	for _, e := range p.Manifest.Entries {
		if e.Path == target {
			return p.EntryPath(e)
		}
	}
	return ""
}
func SnapshotPackage(p *RuntimePackage) (traffic.TrafficContributionSnapshot, error) {
	db, err := sql.Open("sqlite", "file:"+p.Database+"?mode=ro")
	if err != nil {
		return traffic.TrafficContributionSnapshot{}, err
	}
	defer db.Close()
	return nodetraffic.NewTrafficSnapshotter(p.Manifest.NodeID, counters.NewCounterRepo(db)).WithRecovery(statepolicy.NewRecoveryStore(core.NewMetaRepository(db))).SnapshotTraffic()
}
func FileSHA256(ctx context.Context, path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, contextReader{ctx, f}); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func CopyPrivate(ctx context.Context, source, dest string, mode os.FileMode) error {
	src, err := os.Open(source)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, contextReader{ctx, src})
	err = errors.Join(err, dst.Chmod(mode), dst.Close())
	return err
}
func ReadJSON(path string, value any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	d := json.NewDecoder(f)
	d.DisallowUnknownFields()
	if err := d.Decode(value); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return errors.New("invalid single JSON value")
	}
	return nil
}
func WriteJSON(path string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".state-result-")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	_, err = f.Write(raw)
	err = errors.Join(err, f.Close())
	if err != nil {
		return err
	}
	return os.Rename(name, path)
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}

// PackageServices keeps the landing member AND the source credential
// association, independently of ordinary Client/B membership.
func PackageServices(source deploy.CurrentBundleConfig) ([]PackageServiceMember, error) {
	var p policy.TrafficPolicyDocument
	if err := json.Unmarshal(source.TrafficPolicyJSON, &p); err != nil {
		return nil, err
	}
	if err := p.ValidateFull(); err != nil {
		return nil, err
	}
	var root struct {
		Inbounds []struct {
			Tag, Protocol string
			Settings      struct{ Clients []struct{ Email, ID string } }
		}
		Outbounds []struct {
			Tag, Protocol string
			Settings      struct{ ID string }
		}
	}
	if err := json.Unmarshal(source.CompleteConfig, &root); err != nil {
		return nil, err
	}
	services := map[string]policy.ServiceTrafficIdentity{}
	tags := map[string]string{}
	for _, v := range p.ServiceIdentities {
		services[v.ServiceID] = v
	}
	for _, v := range p.InboundIdentities {
		tags[v.ObjectID] = v.XrayTag
	}
	var result []PackageServiceMember
	for _, m := range p.InboundMemberships {
		for _, id := range m.ServiceIDs {
			service := services[id]
			auth := ""
			for _, in := range root.Inbounds {
				if in.Tag == tags[m.InboundID] && in.Protocol == "vless" {
					for _, c := range in.Settings.Clients {
						if c.Email == service.XrayUserStatIdentity {
							if auth != "" {
								return nil, errors.New("package service member is duplicated")
							}
							auth = c.ID
						}
					}
				}
			}
			if auth == "" {
				return nil, errors.New("complete Bundle service member is missing")
			}
			digest := sha256.Sum256([]byte(auth))
			result = append(result, PackageServiceMember{LinkID: service.LinkID, ServiceID: service.ServiceID, Version: service.Version, Role: "landing", InboundID: m.InboundID, StatIdentity: service.XrayUserStatIdentity, AuthenticationSHA256: hex.EncodeToString(digest[:])})
		}
	}
	outTags := map[string]string{}
	for _, v := range p.OutboundIdentities {
		outTags[v.ObjectID] = v.XrayTag
	}
	for _, v := range p.RelayOutbounds {
		auth := ""
		for _, out := range root.Outbounds {
			if out.Tag == outTags[v.OutboundID] && out.Protocol == "vless" {
				if auth != "" {
					return nil, errors.New("package relay outbound is duplicated")
				}
				auth = out.Settings.ID
			}
		}
		if auth == "" {
			return nil, errors.New("complete Bundle relay outbound authentication is missing")
		}
		digest := sha256.Sum256([]byte(auth))
		result = append(result, PackageServiceMember{LinkID: v.LinkID, ServiceID: v.ServiceID, Version: v.Version, Role: "source", OutboundID: v.OutboundID, AuthenticationSHA256: hex.EncodeToString(digest[:])})
	}
	return result, nil
}
