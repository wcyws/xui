package export_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"errors"
	errorsContract "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	ex "github.com/wcyws/xui/internal/controller/export"
	"github.com/wcyws/xui/internal/controller/nodes"
	sc "github.com/wcyws/xui/internal/controller/store/clients"
	core "github.com/wcyws/xui/internal/controller/store/core"
	cred "github.com/wcyws/xui/internal/controller/store/credentials"
	sd "github.com/wcyws/xui/internal/controller/store/drafts"
	sn "github.com/wcyws/xui/internal/controller/store/nodes"
	st "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/metrics"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
	"io"
	"net/url"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

type observing struct {
	calls int
	value telemetry.ReadObservation
	err   error
}

func (o *observing) ReadNodeObservation(context.Context, string) (telemetry.ReadObservation, error) {
	o.calls++
	return o.value, o.err
}

type probeRuntimeReader func(context.Context, string) (telemetry.ReadObservation, error)

func (read probeRuntimeReader) ReadRuntimeConfirmation(ctx context.Context, nodeID string) (telemetry.ReadObservation, error) {
	return read(ctx, nodeID)
}

type countingApplied struct {
	calls  int
	reader *drafts.AppliedExportSourceReader
}

func (a *countingApplied) ReadAppliedExportSource(ctx context.Context, id string) (drafts.AppliedExportSource, error) {
	a.calls++
	return a.reader.ReadAppliedExportSource(ctx, id)
}

type countingSaved struct {
	calls  int
	reader *drafts.PreviewService
}

func (a *countingSaved) CompileFrozen(ctx context.Context, id string) (drafts.FrozenCompilation, error) {
	a.calls++
	return a.reader.CompileFrozen(ctx, id)
}
func TestStaticExportRealProvidersSourcesLimitsAndReadOnly(t *testing.T) {
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	tx := core.NewTransactor(db)
	nr := sn.NewRepository(db, tx)
	cr := sc.NewRepository(db, tx)
	dr := sd.NewRepository(db, tx)
	pr := st.NewRepository(db)
	ledger := st.NewContributionRepository(db)
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	_, err = cred.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: "cred", Name: "proof", Kind: credentials.CredentialKindPassword, Username: "proof", EncryptedSecret: []byte("opaque")})
	must(err)
	_, err = nr.Create(ctx, nodes.Node{ID: "node", Alias: "用户 +%41", Host: "ssh-only.test", SSHPort: 22, CredentialID: "cred"})
	must(err)
	_, err = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: "client", Name: "proof", Email: "proof@xui.test", VLESSUUID: "11111111-1111-4111-8111-111111111111", HY2Auth: "proof:%41:@/?#+ 空格/用户", XrayUserStatIdentity: "private-stat"})
	must(err)
	binding := clients.NodeClientBinding{NodeID: "node", ClientID: "client", InboundIDs: []string{"v", "h"}, Enabled: true}
	_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, binding)
	must(err)
	_, err = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: "node", QuotaBytes: 100, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	policy := traffic.GlobalClientPolicy{ClientID: "client", QuotaBytes: 100, Enabled: true}
	_, err = pr.PutClientPolicy(ctx, policy)
	must(err)
	ins := []drafts.InboundConfig{{ID: "v", Tag: "v", Protocol: ir.ProtocolVLESS, Port: 1234, DefaultOutboundID: "direct", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}}, {ID: "h", Tag: "h", Protocol: ir.ProtocolHysteria2, Port: 2345, DefaultOutboundID: "direct", ProtocolConfig: json.RawMessage(`{"version":2}`), Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2}}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ALPN: []string{"h3"}}}}}
	outs := []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "direct", Tag: "direct", Protocol: ir.ProtocolFreedom}}}
	meta := drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:10085"}
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins, Outbounds: &outs, Core: &meta})
	must(err)
	preview := drafts.NewPreviewService(tx, dr, cr)
	frozen, err := preview.CompileFrozen(ctx, "node")
	must(err)
	rev, err := drafts.NewRevisionService(dr).CreateRevision(ctx, frozen)
	must(err)
	must(dr.SetAppliedRevision(ctx, "node", rev.RevisionID))
	applied := &countingApplied{reader: drafts.NewAppliedExportSourceReader(tx, dr, dr)}
	saved := &countingSaved{reader: preview}
	obs := &observing{}
	service := ex.NewService(cr, nr, traffic.NewClientNodeReader(cr, ledger), traffic.NewClientEligibilityService(pr, ledger), traffic.NewPolicyService(pr, nr, cr, nil, nil), applied, saved, obs)
	req := ex.ExportRequest{ClientID: "client", Format: "raw", Selection: []ex.Selection{{NodeID: "node", InboundID: "h", Advertised: ex.Advertised{Host: "::1", Port: 5432}, TLS: ex.TLSInput{ServerName: "sni.test"}}, {NodeID: "node", InboundID: "v", Advertised: ex.Advertised{Host: "public.test", Port: 4321}}}}
	evaluate := func() ex.ExportResult {
		t.Helper()
		r, e := service.ExportStaticSubscription(ctx, req)
		must(e)
		return r
	}
	r := evaluate()
	if r.Artifact == nil || r.Rows[0].InboundID != "h" || r.Rows[0].Runtime.State != "unknown" || applied.calls != 1 || saved.calls != 0 || obs.calls != 1 || !strings.HasSuffix(r.Artifact.Content, "\n") {
		t.Fatal(r)
	}
	// Native shares the same real providers and retained source authentication.
	port := 23484
	nativeReq := req
	nativeReq.Format, nativeReq.LocalSOCKSPort, nativeReq.Selection = "xray_json", &port, req.Selection[:1]
	native, nativeErr := service.ExportStaticSubscription(ctx, nativeReq)
	must(nativeErr)
	if native.Artifact == nil || native.Artifact.Filename != "xui-xray-client.json" || *native.Rows[0].URI != *r.Rows[0].URI || applied.calls != 2 || saved.calls != 0 || obs.calls != 2 {
		t.Fatal(native, applied.calls, saved.calls, obs.calls)
	}
	negative, tooLarge := -1, 65536
	for _, badPort := range []*int{nil, new(int), &negative, &tooLarge} {
		bad := nativeReq
		bad.LocalSOCKSPort = badPort
		got, err := service.ExportStaticSubscription(ctx, bad)
		if !errors.Is(err, errorsContract.ErrInvalid) || got.Rows != nil || got.Artifact != nil || applied.calls != 2 || obs.calls != 2 {
			t.Fatal(got, err)
		}
	}
	for _, selection := range [][]ex.Selection{nil, req.Selection} {
		bad := nativeReq
		bad.Selection = selection
		if got, err := service.ExportStaticSubscription(ctx, bad); !errors.Is(err, errorsContract.ErrInvalid) || got.Rows != nil || got.Artifact != nil || applied.calls != 2 || obs.calls != 2 {
			t.Fatal(got, err)
		}
	}
	checkNative := func(raw ex.ExportResult, index int) ex.ExportResult {
		t.Helper()
		input := req
		input.Format, input.LocalSOCKSPort, input.Selection = "xray_json", &port, req.Selection[index:index+1]
		beforeApplied, beforeSaved, beforeObserved := applied.calls, saved.calls, obs.calls
		got, err := service.ExportStaticSubscription(ctx, input)
		must(err)
		wantRow, gotRow := raw.Rows[index], got.Rows[0]
		// Separate reads retain their own timestamps; compare all source facts.
		if gotRow.Source != nil {
			source := *gotRow.Source
			source.ReadAt = wantRow.Source.ReadAt
			gotRow.Source = &source
		}
		gotRow.Identity.ReadAt = wantRow.Identity.ReadAt
		gotRow.Binding.ReadAt = wantRow.Binding.ReadAt
		gotRow.CenterB.ReadAt = wantRow.CenterB.ReadAt
		if gotRow.CenterA != nil {
			centerA := *gotRow.CenterA
			centerA.ReadAt = wantRow.CenterA.ReadAt
			gotRow.CenterA = &centerA
		}
		gotRow.Runtime.ReadAt = wantRow.Runtime.ReadAt
		if !reflect.DeepEqual(gotRow, wantRow) || obs.calls != beforeObserved+1 || input.Source == "saved_draft" && (saved.calls != beforeSaved+1 || applied.calls != beforeApplied) || input.Source != "saved_draft" && (applied.calls != beforeApplied+1 || saved.calls != beforeSaved) {
			t.Fatal(got, applied.calls, saved.calls, obs.calls)
		}
		return got
	}
	parsed, err := url.Parse(*r.Rows[0].URI)
	must(err)
	user := parsed.User.Username()
	if password, ok := parsed.User.Password(); ok {
		user += ":" + password
	}
	if user != "proof:%41:@/?#+ 空格/用户" || parsed.Host != "[::1]:5432" || parsed.Query().Get("insecure") != "0" {
		t.Fatal(parsed, user)
	}
	// Production read chain must work on a query-only connection, including its short transaction.
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA query_only=ON`)
	must(err)
	req.LocalSOCKSPort = &negative // raw/base64 ignore an extra decodable port.
	r = evaluate()
	if r.Artifact == nil {
		t.Fatal(r)
	}
	if checkNative(r, 0).Artifact == nil {
		t.Fatal("query-only native export")
	}
	// The new dispatcher reads the original source once and preserves raw URI bytes.
	rawContent := r.Artifact.Content
	beforeApplied, beforeObserved := applied.calls, obs.calls
	req.Format = "base64"
	encoded := evaluate()
	decoded, decodeErr := base64.StdEncoding.Strict().DecodeString(encoded.Artifact.Content)
	must(decodeErr)
	if string(decoded) != rawContent || applied.calls != beforeApplied+1 || obs.calls != beforeObserved+1 || saved.calls != 0 || encoded.Rows[0].InboundID != "h" {
		t.Fatal(encoded)
	}
	req.Format = "raw"
	_, err = db.Exec(`PRAGMA query_only=OFF`)
	must(err)
	_, err = clients.NewClientUpdater(tx, cr).UpdateClient(ctx, "client", clients.ClientPatch{VLESSUUID: str("22222222-2222-4222-8222-222222222222"), HY2Auth: str("changed:%41+ 用户")})
	must(err)
	r = evaluate()
	if r.Artifact == nil || !*r.Rows[0].Identity.ChangedSinceSource || !strings.Contains(r.Artifact.Content, "11111111-1111-4111-8111-111111111111") {
		t.Fatal(r)
	}
	if got := checkNative(r, 1); got.Artifact == nil || !strings.Contains(got.Artifact.Content, "11111111-1111-4111-8111-111111111111") {
		t.Fatal("native applied replaced historical identity", got)
	}
	req.Source = "saved_draft"
	r = evaluate()
	if r.Artifact == nil || r.Rows[0].Runtime.State != "unapplied" || r.Rows[0].Source.RevisionID != nil || r.Rows[0].Source.DraftVersion != frozen.Draft.Version || !strings.Contains(r.Artifact.Content, "22222222-2222-4222-8222-222222222222") {
		t.Fatal(r)
	}
	if got := checkNative(r, 0); got.Artifact == nil || !strings.Contains(got.Artifact.Content, "changed:%41+ 用户") {
		t.Fatal("native saved lost current authentication", got)
	}
	req.Source = "applied"
	missing := req
	missing.ClientID = "absent"
	if _, e := service.ExportStaticSubscription(ctx, missing); !errors.Is(e, errorsContract.ErrNotFound) {
		t.Fatal("missing client", e)
	}
	missing = req
	missing.Selection = []ex.Selection{{NodeID: "absent", InboundID: "v", Advertised: ex.Advertised{Host: "host.test", Port: 443}}}
	if _, e := service.ExportStaticSubscription(ctx, missing); !errors.Is(e, errorsContract.ErrNotFound) {
		t.Fatal("missing node", e)
	}
	limits := &metrics.RuntimeLimits{NodeQuotaBytes: 100, NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut, ClientEligibilities: []metrics.RuntimeEligibility{{ClientID: "client", Eligible: true}}, Decisions: []metrics.RuntimeDecision{{Scope: metrics.RuntimeScope{Type: "node", ID: "node"}, Allowed: true}, {Scope: metrics.RuntimeScope{Type: "inbound", ID: "v"}, Allowed: true}, {Scope: metrics.RuntimeScope{Type: "client", ID: "client"}, Allowed: false, Reason: "v-block"}, {Scope: metrics.RuntimeScope{Type: "inbound", ID: "h"}, Allowed: true}, {Scope: metrics.RuntimeScope{Type: "client", ID: "client"}, Allowed: true}}}
	confirmation := metrics.RuntimeConfirmation{NodeID: "node", RevisionID: rev.RevisionID, CoreType: "xray", CoreVersion: "26.7.28", ObservedAt: time.Now().UTC(), Confirmed: true, Limits: limits}
	obs.value = telemetry.ReadObservation{Observation: telemetry.NodeObservation{RuntimeConfirmation: &telemetry.NodeObservationSection[metrics.RuntimeConfirmation]{Value: confirmation}}, ReadAt: time.Now().UTC()}
	r = evaluate()
	if r.Artifact != nil || r.Rows[0].Runtime.State != "observed_allow" || r.Rows[1].Runtime.State != "observed_block" || r.Rows[1].Status != "blocked" {
		t.Fatal(r)
	}
	if checkNative(r, 1).Artifact != nil {
		t.Fatal("native allowed selected Node block")
	}
	beforeObserved, beforeApplied, dedicatedCalls := obs.calls, applied.calls, 0
	probeReader := probeRuntimeReader(func(_ context.Context, nodeID string) (telemetry.ReadObservation, error) {
		dedicatedCalls++
		if nodeID != "node" {
			t.Fatal("wrong live confirmation target", nodeID)
		}
		return obs.value, nil
	})
	for _, tc := range []struct {
		index int
		state string
		file  bool
	}{{0, "observed_allow", true}, {1, "observed_block", false}} {
		input := req
		input.LocalSOCKSPort, input.Selection = &port, req.Selection[tc.index:tc.index+1]
		got, err := service.ExportProxyProbe(ctx, input, probeReader)
		must(err)
		if len(got.Rows) != 1 || got.Rows[0].Runtime.State != tc.state || (got.Artifact != nil) != tc.file ||
			got.Rows[0].Source.RevisionID == nil || *got.Rows[0].Source.RevisionID != rev.RevisionID {
			t.Fatal("probe did not preserve applied source or original A/B decisions")
		}
	}
	if obs.calls != beforeObserved || applied.calls != beforeApplied+2 || dedicatedCalls != 2 {
		t.Fatal("probe touched full observation or read more than once", obs.calls, applied.calls, dedicatedCalls)
	}
	input := req
	input.LocalSOCKSPort, input.Selection = &port, req.Selection[:1]
	cancelCtx, cancelProbe := context.WithCancel(ctx)
	cancelled, err := service.ExportProxyProbe(cancelCtx, input, probeRuntimeReader(func(context.Context, string) (telemetry.ReadObservation, error) {
		cancelProbe()
		return telemetry.ReadObservation{}, context.Canceled
	}))
	if !errors.Is(err, context.Canceled) || cancelled.Artifact != nil || len(cancelled.Rows) != 1 ||
		cancelled.Rows[0].Source.RevisionID == nil || *cancelled.Rows[0].Source.RevisionID != rev.RevisionID {
		t.Fatal("cancelled probe failed to retain the known source revision")
	}
	limits.Decisions[2].Allowed = true
	// Change real center policies without changing the safe Node observation.
	if r = evaluate(); hasReason(r.Rows[0], "center_node_policy_pending_sync") || hasReason(r.Rows[0], "center_client_policy_pending_sync") {
		t.Fatal("equal policies warned", r)
	}
	_, err = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: "node", QuotaBytes: 200, Mode: trafficpolicy.NodeUsageModeMaxInOut})
	must(err)
	expires := time.Now().UTC().Add(time.Hour)
	policy.ExpiresAt = &expires
	_, err = pr.PutClientPolicy(ctx, policy)
	must(err)
	r = evaluate()
	if r.Artifact == nil || !hasReason(r.Rows[0], "center_node_policy_pending_sync") || !hasReason(r.Rows[0], "center_client_policy_pending_sync") {
		t.Fatal("known policy differences missing", r)
	}
	obs.value.Observation.RuntimeConfirmation.Value.Confirmed = false
	r = evaluate()
	if r.Artifact == nil || hasReason(r.Rows[0], "center_node_policy_pending_sync") || hasReason(r.Rows[0], "center_client_policy_pending_sync") {
		t.Fatal("unknown compared", r)
	}
	obs.value.Observation.RuntimeConfirmation.Value.Confirmed = true
	_, err = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: "node", QuotaBytes: 0, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	r = evaluate()
	if r.Artifact != nil || !hasReason(r.Rows[0], "center_node_policy_pending_sync") || !hasReason(r.Rows[0], "center_node_quota_zero") {
		t.Fatal("center A limit hidden by warning", r)
	}
	policy.Enabled = false
	_, err = pr.PutClientPolicy(ctx, policy)
	must(err)
	r = evaluate()
	if r.Artifact != nil || !hasReason(r.Rows[0], "center_client_policy_pending_sync") || !hasReason(r.Rows[0], "center_client_disabled") {
		t.Fatal("center limit hidden by warning", r)
	}
	if checkNative(r, 0).Artifact != nil {
		t.Fatal("native allowed center block")
	}
	policy.Enabled = true
	policy.ExpiresAt = nil
	_, err = pr.PutClientPolicy(ctx, policy)
	must(err)
	_, err = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: "node", QuotaBytes: 100, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	limits.ClientEligibilities[0].Eligible = false
	limits.ClientEligibilities[0].Reason = "disabled"
	r = evaluate()
	if r.Artifact != nil || !hasReason(r.Rows[0], "center_client_policy_pending_sync") || !hasReason(r.Rows[0], "runtime_client_ineligible") {
		t.Fatal("Node limit hidden by center eligibility", r)
	}
	limits.ClientEligibilities[0].Eligible = true
	limits.ClientEligibilities[0].Reason = ""
	limits.Decisions[0].Allowed = false
	r = evaluate()
	if r.Artifact != nil || r.Rows[0].Status != "blocked" {
		t.Fatal(r)
	}
	limits.Decisions[0].Allowed = true
	obs.value.Observation.RuntimeConfirmation.Value.Confirmed = false
	r = evaluate()
	if r.Artifact == nil || r.Rows[0].Runtime.State != "unknown" || r.Rows[0].Runtime.NodeA != nil {
		t.Fatal("unconfirmed", r)
	}
	obs.value.Observation.RuntimeConfirmation.Value.Confirmed = true
	groups := limits.Decisions
	limits.Decisions = groups[:3]
	r = evaluate()
	if r.Artifact == nil || r.Rows[0].Runtime.State != "unknown" || r.Rows[0].Runtime.Decision != nil {
		t.Fatal("missing selected group", r)
	}
	limits.Decisions = groups
	limits.ClientEligibilities[0].Eligible = false
	if evaluate().Artifact != nil {
		t.Fatal("known Node B false allowed")
	}
	limits.ClientEligibilities[0].Eligible = true
	req.Source = "saved_draft"
	limits.Decisions[0].Allowed = false
	r = evaluate()
	if r.Artifact != nil || r.Rows[0].Runtime.State != "unapplied" || r.Rows[0].Runtime.Decision != nil || r.Rows[0].Runtime.NodeA == nil {
		t.Fatal("saved uses independent Node A only", r)
	}
	req.Source = "applied"
	limits.Decisions[0].Allowed = true
	obs.value.Observation.RuntimeConfirmation.Value.RevisionID = "different"
	r = evaluate()
	if r.Artifact != nil || r.Rows[0].Runtime.State != "source_mismatch" {
		t.Fatal(r)
	}
	obs.err = errors.New("optional SSH failure")
	r = evaluate()
	if r.Artifact == nil || r.Rows[0].Runtime.State != "unknown" {
		t.Fatal(r)
	}
	if checkNative(r, 0).Artifact == nil {
		t.Fatal("native optional observation failed export")
	}
	binding.Enabled = false
	_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, binding)
	must(err)
	if evaluate().Artifact != nil {
		t.Fatal("disabled binding allowed")
	}
	binding.Enabled = true
	binding.InboundIDs = []string{"v"}
	_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, binding)
	must(err)
	if evaluate().Artifact != nil {
		t.Fatal("unassigned allowed")
	}
	binding.InboundIDs = []string{"v", "h"}
	_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, binding)
	must(err)
	policy.Enabled = false
	_, err = pr.PutClientPolicy(ctx, policy)
	must(err)
	if evaluate().Artifact != nil {
		t.Fatal("center B false allowed")
	}
	policy.Enabled = true
	_, err = pr.PutClientPolicy(ctx, policy)
	must(err)
	// REALITY must pass through the original saved source compiler, not a
	// manually substituted client configuration. The final source holds the key.
	keyBytes := make([]byte, 32)
	keyBytes[0] = 9
	key, err := ecdh.X25519().NewPrivateKey(keyBytes)
	must(err)
	secret := base64.RawURLEncoding.EncodeToString(keyBytes)
	ins[0].Security = security.SecurityConfig{Kind: security.KindReality, Reality: &security.RealitySettings{Target: "sni.test:443", ServerNames: []string{"sni.test"}, PrivateKey: secret, ShortIDs: []string{"abcd"}}}
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins})
	must(err)
	req.Source = "saved_draft"
	req.Selection = []ex.Selection{{NodeID: "node", InboundID: "v", Advertised: ex.Advertised{Host: "public.test", Port: 443}, TLS: ex.TLSInput{ServerName: "sni.test"}}}
	r = evaluate()
	if r.Artifact == nil {
		t.Fatal("compiled REALITY", r)
	}
	u, err := url.Parse(*r.Rows[0].URI)
	must(err)
	if u.Query().Get("pbk") != base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()) || u.Query().Get("sid") != "abcd" {
		t.Fatal("source-derived REALITY", u)
	}
	safe, err := json.Marshal(r)
	must(err)
	if strings.Contains(string(safe), secret) {
		t.Fatal("private key escaped source")
	}
	// The direct GECKO renderer must retain the real frozen source and work
	// through the original dispatcher on a query-only database connection.
	must(json.Unmarshal([]byte(`{"udp":[{"type":"salamander","settings":{"password":" gecko-X 雪 ","packetSize":768}}]}`), &ins[1].FinalMask))
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins})
	must(err)
	geckoFrozen, err := preview.CompileFrozen(ctx, "node")
	must(err)
	geckoRev, err := drafts.NewRevisionService(dr).CreateRevision(ctx, geckoFrozen)
	must(err)
	must(dr.SetAppliedRevision(ctx, "node", geckoRev.RevisionID))
	must(json.Unmarshal([]byte(`{"udp":[{"type":"salamander","settings":{"password":" gecko-Y 花 ","packetSize":"640-1152"}}]}`), &ins[1].FinalMask))
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins})
	must(err)
	_, err = db.Exec(`PRAGMA query_only=ON`)
	must(err)
	req.Selection = []ex.Selection{{NodeID: "node", InboundID: "h", Advertised: ex.Advertised{Host: "gecko.test", Port: 33111}, TLS: ex.TLSInput{ServerName: "gecko-sni.test"}}}
	req.Format, req.LocalSOCKSPort = "xray_json", &port
	for _, source := range []string{"applied", "saved_draft"} {
		req.Source = source
		beforeApplied, beforeSaved, beforeObserved := applied.calls, saved.calls, obs.calls
		got := evaluate()
		if got.Artifact == nil || got.Rows[0].Status != "exportable" || got.Rows[0].URI != nil || !hasReason(got.Rows[0], "standard_uri_unavailable") || obs.calls != beforeObserved+1 || source == "applied" && (applied.calls != beforeApplied+1 || saved.calls != beforeSaved) || source == "saved_draft" && (saved.calls != beforeSaved+1 || applied.calls != beforeApplied) {
			t.Fatal(got, applied.calls, saved.calls, obs.calls)
		}
		var native struct {
			Outbounds []struct {
				Stream map[string]json.RawMessage `json:"streamSettings"`
			}
		}
		must(json.Unmarshal([]byte(got.Artifact.Content), &native))
		var mask struct {
			UDP []struct {
				Settings struct {
					Password   string
					PacketSize any
				}
			}
		}
		decoder := json.NewDecoder(strings.NewReader(string(native.Outbounds[0].Stream["finalmask"])))
		decoder.UseNumber()
		must(decoder.Decode(&mask))
		settings := mask.UDP[0].Settings
		if source == "applied" && (settings.PacketSize != json.Number("768") || settings.Password != " gecko-X 雪 " || got.Rows[0].Source.RevisionID == nil || *got.Rows[0].Source.RevisionID != geckoRev.RevisionID) || source == "saved_draft" && (settings.PacketSize != "640-1152" || settings.Password != " gecko-Y 花 " || !got.Rows[0].Source.Unapplied) {
			t.Fatal("GECKO replaced frozen source", got)
		}
	}
	_, err = db.Exec(`PRAGMA query_only=OFF`)
	must(err)
	// Sudoku uses the same immutable source/member and paired Draft metadata;
	// exporting under SQLite query_only also proves no renderer writes.
	sudokuX := `{"udp":[{"type":"sudoku","settings":{"password":"短","ascii":" Entropy ","customTables":["XXPPVVVV","","XXPPVVVV"],"custom_tables":["ignored"],"padding_min":4294967295}}]}`
	sudokuY := `{"udp":[{"type":"sudoku","settings":{"ascii":"ASCII","custom_table":"ignored","paddingMax":0,"padding_max":123}}]}`
	ins[1].AdvertisedAddress, ins[1].Security.TLS.ServerName = "sudoku-x.test", "sudoku-x-sni.test"
	must(json.Unmarshal([]byte(sudokuX), &ins[1].FinalMask))
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins})
	must(err)
	sudokuFrozen, err := preview.CompileFrozen(ctx, "node")
	must(err)
	sudokuRev, err := drafts.NewRevisionService(dr).CreateRevision(ctx, sudokuFrozen)
	must(err)
	must(dr.SetAppliedRevision(ctx, "node", sudokuRev.RevisionID))
	ins[1].AdvertisedAddress, ins[1].Security.TLS.ServerName = "sudoku-y.test", "sudoku-y-sni.test"
	must(json.Unmarshal([]byte(sudokuY), &ins[1].FinalMask))
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins})
	must(err)
	_, err = db.Exec(`PRAGMA query_only=ON`)
	must(err)
	req.Selection = []ex.Selection{{NodeID: "node", InboundID: "h", EndpointSource: "hostname_binding", Advertised: ex.Advertised{Port: 33424}}}
	for _, source := range []string{"applied", "saved_draft"} {
		req.Source = source
		beforeApplied, beforeSaved, beforeObserved := applied.calls, saved.calls, obs.calls
		got := evaluate()
		if got.Artifact == nil || got.Rows[0].Status != "exportable" || got.Rows[0].URI != nil || obs.calls != beforeObserved+1 || source == "applied" && (applied.calls != beforeApplied+1 || saved.calls != beforeSaved) || source == "saved_draft" && (saved.calls != beforeSaved+1 || applied.calls != beforeApplied) {
			t.Fatal(got, applied.calls, saved.calls, obs.calls)
		}
		var config struct {
			Outbounds []struct {
				Stream struct {
					FinalMask json.RawMessage `json:"finalmask"`
				} `json:"streamSettings"`
			}
		}
		must(json.Unmarshal([]byte(got.Artifact.Content), &config))
		wantMask, wantHost := sudokuX, "sudoku-x.test"
		if source == "saved_draft" {
			wantMask, wantHost = sudokuY, "sudoku-y.test"
		}
		var actual, expected any
		must(json.Unmarshal(config.Outbounds[0].Stream.FinalMask, &actual))
		must(json.Unmarshal([]byte(wantMask), &expected))
		if !reflect.DeepEqual(actual, expected) || got.Rows[0].Endpoint.AdvertisedHost != wantHost || source == "applied" && *got.Rows[0].Source.RevisionID != sudokuRev.RevisionID || got.Rows[0].Source.Unapplied != (source == "saved_draft") {
			t.Fatal("Sudoku replaced the selected source", got)
		}
	}
	_, err = db.Exec(`PRAGMA query_only=OFF`)
	must(err)
	// HY2 UDP header-custom keeps the real immutable source and current gates.
	obs.err = errors.New("optional observation offline")
	_, err = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: "udp-second", Name: "UDP ZIP", Email: "udp-second@xui.test", VLESSUUID: "44444444-4444-4444-8444-444444444444", HY2Auth: "zip:%41+ 雨", XrayUserStatIdentity: "udp-second-stat"})
	must(err)
	_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: "node", ClientID: "udp-second", InboundIDs: []string{"h"}, Enabled: true})
	must(err)
	_, err = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: "udp-second", QuotaBytes: 100, Enabled: true})
	must(err)
	udpX := `{"udp":[{"type":"header-custom","settings":{"mode":"prefix","client":[{"transform":{"op":"le64","args":[{"u64":18446744073709551615}]}}],"server":[{"type":"str","packet":"UDP-X"}]}}]}`
	udpY := `{"udp":[{"type":"header-custom","settings":{"mode":"standalone","client":[{"packet":null}],"server":[{"type":"str","packet":"UDP-Y"}]}}]}`
	_, err = clients.NewClientUpdater(tx, cr).UpdateClient(ctx, "client", clients.ClientPatch{HY2Auth: str("UDP-X:%41+ 雪")})
	must(err)
	ins[1].AdvertisedAddress, ins[1].Security.TLS.ServerName = "udp-x.test", "udp-x-sni.test"
	must(json.Unmarshal([]byte(udpX), &ins[1].FinalMask))
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins})
	must(err)
	udpFrozen, err := preview.CompileFrozen(ctx, "node")
	must(err)
	udpRev, err := drafts.NewRevisionService(dr).CreateRevision(ctx, udpFrozen)
	must(err)
	must(dr.SetAppliedRevision(ctx, "node", udpRev.RevisionID))
	_, err = clients.NewClientUpdater(tx, cr).UpdateClient(ctx, "client", clients.ClientPatch{HY2Auth: str("UDP-Y:%41+ 花")})
	must(err)
	ins[1].AdvertisedAddress, ins[1].Security.TLS.ServerName = "udp-y.test", "udp-y-sni.test"
	must(json.Unmarshal([]byte(udpY), &ins[1].FinalMask))
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins})
	must(err)
	req.Selection = []ex.Selection{{NodeID: "node", InboundID: "h", EndpointSource: "hostname_binding", Advertised: ex.Advertised{Port: 33712}}}
	_, err = db.Exec(`PRAGMA query_only=ON`)
	must(err)
	for _, source := range []string{"applied", "saved_draft"} {
		req.Source = source
		got := evaluate()
		if got.Artifact == nil || got.Rows[0].URI != nil || got.Rows[0].Status != "exportable" || !hasReason(got.Rows[0], "standard_uri_unavailable") || got.Rows[0].Source.Unapplied != (source == "saved_draft") {
			t.Fatal(got)
		}
		wantHost, wantSNI, wantAuth, wantMask := "udp-x.test", "udp-x-sni.test", "UDP-X:%41+ 雪", udpX
		if source == "saved_draft" {
			wantHost, wantSNI, wantAuth, wantMask = "udp-y.test", "udp-y-sni.test", "UDP-Y:%41+ 花", udpY
		} else if *got.Rows[0].Source.RevisionID != udpRev.RevisionID || !*got.Rows[0].Identity.ChangedSinceSource {
			t.Fatal(got)
		}
		var config struct {
			Outbounds []struct {
				Settings struct{ Address string }
				Stream   struct {
					HY   struct{ Auth string }       `json:"hysteriaSettings"`
					TLS  struct{ ServerName string } `json:"tlsSettings"`
					Mask json.RawMessage             `json:"finalmask"`
				} `json:"streamSettings"`
			}
		}
		must(json.Unmarshal([]byte(got.Artifact.Content), &config))
		if config.Outbounds[0].Settings.Address != wantHost || config.Outbounds[0].Stream.TLS.ServerName != wantSNI || config.Outbounds[0].Stream.HY.Auth != wantAuth {
			t.Fatal(got)
		}
		var actual, expected any
		decode := func(raw string, target *any) {
			d := json.NewDecoder(strings.NewReader(raw))
			d.UseNumber()
			must(d.Decode(target))
		}
		decode(string(config.Outbounds[0].Stream.Mask), &actual)
		decode(wantMask, &expected)
		if !reflect.DeepEqual(actual, expected) {
			t.Fatal(got.Artifact.Content)
		}
	}
	req.Source = "applied"
	secondReq := req
	secondReq.ClientID = "udp-second"
	batch, err := service.ExportAllClients(ctx, ex.ExportAllClientsRequest{Clients: []ex.ExportRequest{req, secondReq}})
	must(err)
	if batch.Artifact == nil || len(batch.Clients) != 2 || batch.Clients[0].Result.Rows[0].URI != nil || batch.Clients[1].Result.Rows[0].URI != nil {
		t.Fatal(batch)
	}
	zipBytes, err := base64.StdEncoding.DecodeString(batch.Artifact.Content)
	must(err)
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	must(err)
	for i, f := range zr.File {
		reader, err := f.Open()
		must(err)
		body, err := io.ReadAll(reader)
		must(err)
		must(reader.Close())
		if string(body) != batch.Clients[i].Result.Artifact.Content {
			t.Fatal("ZIP changed original native file")
		}
	}
	secondReq.Format = "raw"
	mixed, err := service.ExportAllClients(ctx, ex.ExportAllClientsRequest{Clients: []ex.ExportRequest{req, secondReq}})
	must(err)
	if mixed.Artifact != nil || mixed.Clients[0].Result.Artifact == nil || mixed.Clients[1].Result.Artifact != nil {
		t.Fatal(mixed)
	}
	_, err = db.Exec(`PRAGMA query_only=OFF`)
	must(err)
	binding.Enabled = false
	_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, binding)
	must(err)
	if got := evaluate(); got.Artifact != nil || got.Rows[0].Status != "blocked" || !hasReason(got.Rows[0], "binding_disabled") {
		t.Fatal(got)
	}
	binding.Enabled = true
	_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, binding)
	must(err)
	policy.Enabled = false
	_, err = pr.PutClientPolicy(ctx, policy)
	must(err)
	if got := evaluate(); got.Artifact != nil || got.Rows[0].Status != "blocked" || !hasReason(got.Rows[0], "center_client_disabled") {
		t.Fatal(got)
	}
	policy.Enabled = true
	_, err = pr.PutClientPolicy(ctx, policy)
	must(err)

	chain := `{"udp":[
		{"type":"salamander","settings":{"password":" 枫 repeated ","packetSize":0}},
		{"type":"header-custom","settings":{"mode":"standalone","client":[{"type":"str","packet":"first?"}],"server":[{"type":"str","packet":"first!"}]}},
		{"type":"header-custom","settings":{"mode":"standalone","client":[{"type":"str","packet":"other?"}],"server":[{"transform":{"op":"le64","args":[{"u64":18446744073709551614}]}}]}},
		{"type":"salamander","settings":{"password":" 枫 repeated ","packetSize":0}},
		{"type":"sudoku","settings":{"customTable":null,"custom_table":"PPXXVVVV","padding_min":4294967295}}
	]}`
	must(json.Unmarshal([]byte(chain), &ins[1].FinalMask))
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins})
	must(err)
	req.Source = "saved_draft"
	got := evaluate()
	if got.Artifact == nil || got.Rows[0].Status != "exportable" || got.Rows[0].URI != nil || !hasReason(got.Rows[0], "standard_uri_unavailable") {
		t.Fatal("expected full native chain", got)
	}
	var config struct {
		Outbounds []struct {
			Stream struct {
				Mask json.RawMessage `json:"finalmask"`
			} `json:"streamSettings"`
		}
	}
	must(json.Unmarshal([]byte(got.Artifact.Content), &config))
	var actualChain, expectedChain any
	actualDecoder := json.NewDecoder(bytes.NewReader(config.Outbounds[0].Stream.Mask))
	actualDecoder.UseNumber()
	must(actualDecoder.Decode(&actualChain))
	expectedDecoder := json.NewDecoder(strings.NewReader(chain))
	expectedDecoder.UseNumber()
	must(expectedDecoder.Decode(&expectedChain))
	if !reflect.DeepEqual(actualChain, expectedChain) {
		t.Fatal("native chain changed member order or values", got.Artifact.Content)
	}

	udp := ins[1].FinalMask.UDP
	udp[3], udp[4] = udp[4], udp[3]
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins})
	must(err)
	got = evaluate()
	if got.Artifact != nil || got.Rows[0].Status != "unsupported" || got.Rows[0].URI != nil {
		t.Fatal("expected misplaced Sudoku to suppress the file", got)
	}
	misplaced := false
	for _, reason := range got.Rows[0].Reasons {
		misplaced = misplaced || reason.Code == "unsupported_parameter" && reason.Path == "compiled.inbounds[1].streamSettings.finalmask.udp[3].type"
	}
	if !misplaced {
		t.Fatal("expected actual Sudoku member path", got.Rows[0].Reasons)
	}
	must(json.Unmarshal([]byte(udpY), &ins[1].FinalMask))

	for _, maskType := range []string{"sudoku", "header-custom", "chain"} {
		obs.err = errors.New("optional observation offline")
		limits.Decisions[2].Allowed = true
		_, err = clients.NewClientUpdater(tx, cr).UpdateClient(ctx, "client", clients.ClientPatch{VLESSUUID: str("22222222-2222-4222-8222-222222222222")})
		must(err)
		// Both TCP native masks use the same real source, current identity and limits.
		vlessX := `{"tcp":[{"type":"sudoku","settings":{"password":" vless-X 枫 ","ascii":" Entropy ","customTable":"XXPPVVVV","custom_table":"ppvvxxvv","customTables":["XXPPVVVV","","XXPPVVVV"],"custom_tables":["vvxxppvv"],"paddingMin":0,"paddingMax":97,"padding_min":4294967295,"padding_max":31}}]}`
		vlessY := `{"tcp":[{"type":"sudoku","settings":{"password":"vless-Y","ascii":"prefer_entropy","customTable":null,"custom_table":"PPXXVVVV","customTables":[],"custom_tables":["VVXXPPVV"],"paddingMin":23,"paddingMax":null,"padding_min":19,"padding_max":4294967295}}]}`
		if maskType == "header-custom" {
			vlessX = `{"tcp":[{"type":"header-custom","settings":{"clients":[[{"transform":{"op":"le64","args":[{"u64":18446744073709551615}]}}]],"servers":[[{"type":"str","packet":"source-X"}]],"errors":[[{"transform":{"op":"be16","args":[{"metadata":"local_port"}]}}]]}}]}`
			vlessY = `{"tcp":[{"type":"header-custom","settings":{"clients":[[{"transform":{"op":"le64","args":[{"u64":18446744073709551613}]}}]],"servers":[[{"type":"str","packet":"source-Y"}]]}}]}`
		}

		if maskType == "chain" {
			vlessX = `{"tcp":[
				{"settings":{"clients":[[{"transform":{"args":[{"u64":18446744073709551615}],"op":"le64"}}]]},"type":"header-custom"},
				{"settings":{"ascii":"prefer_ascii","custom_table":null,"padding_min":0},"type":"sudoku"},
				{"settings":{"clients":[[{"transform":{"args":[{"u64":18446744073709551615}],"op":"le64"}}]]},"type":"header-custom"},
				{"type":"header-custom"},
				{"settings":null,"type":"sudoku"}
			]}`
			vlessY = `{"tcp":[{"settings":null,"type":"sudoku"},{"settings":{"password":"新 Y"},"type":"sudoku"}]}`
		}

		ins[0].AdvertisedAddress = "vless-x.test"
		ins[0].Security = security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "vless-x-sni.test"}}
		must(json.Unmarshal([]byte(vlessX), &ins[0].FinalMask))
		_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins})
		must(err)
		vlessFrozen, err := preview.CompileFrozen(ctx, "node")
		must(err)
		if maskType == "chain" {
			// A real final patch can leave settings absent. Typed Save uses null.
			inbounds := vlessFrozen.Compiled.Config["inbounds"].([]any)
			for _, value := range inbounds {
				inbound := value.(map[string]any)
				if inbound["tag"] == "v" {
					inbound["streamSettings"].(map[string]any)["finalmask"] = json.RawMessage(vlessX)
				}
			}
			raw, err := json.Marshal(map[string]any{"inbounds": inbounds})
			must(err)
			_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{RawPatch: &drafts.RawPatch{Present: true, Value: raw}})
			must(err)
			vlessFrozen, err = preview.CompileFrozen(ctx, "node")
			must(err)
		}

		vlessRev, err := drafts.NewRevisionService(dr).CreateRevision(ctx, vlessFrozen)
		must(err)
		must(dr.SetAppliedRevision(ctx, "node", vlessRev.RevisionID))
		_, err = clients.NewClientUpdater(tx, cr).UpdateClient(ctx, "client", clients.ClientPatch{VLESSUUID: str("33333333-3333-4333-8333-333333333333")})
		must(err)
		ins[0].AdvertisedAddress, ins[0].Security.TLS.ServerName = "vless-y.test", "vless-y-sni.test"
		must(json.Unmarshal([]byte(vlessY), &ins[0].FinalMask))
		_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins})
		must(err)
		if maskType == "chain" {
			_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{RawPatch: &drafts.RawPatch{Present: true, Value: json.RawMessage(`{}`)}})
			must(err)
		}

		req.Selection = []ex.Selection{{NodeID: "node", InboundID: "v", EndpointSource: "hostname_binding", Advertised: ex.Advertised{Port: 34512}}}
		_, err = db.Exec(`PRAGMA query_only=ON`)
		must(err)
		for _, source := range []string{"applied", "saved_draft"} {
			req.Source = source
			beforeApplied, beforeSaved, beforeObserved := applied.calls, saved.calls, obs.calls
			got := evaluate()
			if got.Artifact == nil || got.Rows[0].URI != nil || !hasReason(got.Rows[0], "standard_uri_unavailable") || obs.calls != beforeObserved+1 || source == "applied" && (applied.calls != beforeApplied+1 || saved.calls != beforeSaved) || source == "saved_draft" && (saved.calls != beforeSaved+1 || applied.calls != beforeApplied) {
				t.Fatal(got, applied.calls, saved.calls, obs.calls)
			}
			if maskType == "header-custom" {
				wantNumber := "18446744073709551615"
				if source == "saved_draft" {
					wantNumber = "18446744073709551613"
				}
				if !strings.Contains(got.Artifact.Content, wantNumber) {
					t.Fatal("uint64 source narrowed", got.Artifact.Content)
				}
			}

			var config struct {
				Outbounds []struct {
					Settings struct{ ID string }
					Stream   struct {
						FinalMask json.RawMessage             `json:"finalmask"`
						TLS       struct{ ServerName string } `json:"tlsSettings"`
					} `json:"streamSettings"`
				}
			}
			must(json.Unmarshal([]byte(got.Artifact.Content), &config))
			wantMask, wantHost, wantSNI, wantID := vlessX, "vless-x.test", "vless-x-sni.test", "22222222-2222-4222-8222-222222222222"
			if source == "saved_draft" {
				wantMask, wantHost, wantSNI, wantID = vlessY, "vless-y.test", "vless-y-sni.test", "33333333-3333-4333-8333-333333333333"
			}
			if maskType == "chain" {
				const prefix = `{"inbounds":[{"listen":"127.0.0.1","port":23484,"protocol":"socks","settings":{"auth":"noauth","udp":true},"tag":"socks"}],"outbounds":[{"protocol":"vless","settings":{"address":"`
				literal := prefix + wantHost + `","encryption":"none","id":"` + wantID + `","port":34512},"streamSettings":{"finalmask":` + wantMask + `,"network":"raw","security":"tls","tlsSettings":{"fingerprint":"chrome","serverName":"` + wantSNI + `"}},"tag":"proxy"}]}`
				var compact, want bytes.Buffer
				must(json.Compact(&compact, []byte(literal)))
				must(json.Indent(&want, compact.Bytes(), "", "  "))
				want.WriteByte('\n')
				if got.Artifact.Content != want.String() || got.Artifact.Filename != "xui-xray-client.json" || got.Artifact.MediaType != "application/json" {
					t.Fatalf("native chain differs from complete literal for %s: %s", source, got.Artifact.Content)
				}
				reasons := got.Rows[0].Reasons
				if !slices.ContainsFunc(reasons, func(reason ex.Reason) bool {
					return reason.Code == "standard_uri_unavailable" && reason.Path == "compiled.inbounds[2].streamSettings.finalmask.tcp"
				}) {
					t.Fatal("expected chain diagnostic", reasons)
				}
			}

			var actual, expected any
			must(json.Unmarshal(config.Outbounds[0].Stream.FinalMask, &actual))
			must(json.Unmarshal([]byte(wantMask), &expected))
			if !reflect.DeepEqual(actual, expected) || config.Outbounds[0].Settings.ID != wantID || config.Outbounds[0].Stream.TLS.ServerName != wantSNI || got.Rows[0].Endpoint.AdvertisedHost != wantHost || got.Rows[0].Source.Unapplied != (source == "saved_draft") || source == "applied" && (*got.Rows[0].Source.RevisionID != vlessRev.RevisionID || !*got.Rows[0].Identity.ChangedSinceSource) {
				t.Fatal(got)
			}
		}
		_, err = db.Exec(`PRAGMA query_only=OFF`)
		must(err)
		req.Source = "applied"
		for _, format := range []string{"raw", "base64"} {
			req.Format = format
			got := evaluate()
			if got.Artifact != nil || got.Rows[0].Status != "unsupported" || got.Rows[0].URI != nil {
				t.Fatal(got)
			}
		}
		req.Format = "xray_json"
		binding.Enabled = false
		_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, binding)
		must(err)
		if got := evaluate(); got.Artifact != nil || !hasReason(got.Rows[0], "binding_disabled") {
			t.Fatal(got)
		}
		binding.Enabled = true
		_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, binding)
		must(err)
		policy.Enabled = false
		_, err = pr.PutClientPolicy(ctx, policy)
		must(err)
		if got := evaluate(); got.Artifact != nil || !hasReason(got.Rows[0], "center_client_disabled") {
			t.Fatal(got)
		}
		policy.Enabled = true
		_, err = pr.PutClientPolicy(ctx, policy)
		must(err)
		_, err = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: "node", QuotaBytes: 0, Mode: trafficpolicy.NodeUsageModeSumInOut})
		must(err)
		if got := evaluate(); got.Artifact != nil || !hasReason(got.Rows[0], "center_node_quota_zero") {
			t.Fatal(got)
		}
		_, err = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: "node", QuotaBytes: 100, Mode: trafficpolicy.NodeUsageModeSumInOut})
		must(err)
		obs.err = nil
		obs.value.Observation.RuntimeConfirmation.Value.RevisionID = vlessRev.RevisionID
		limits.Decisions[2].Allowed = false
		if got := evaluate(); got.Artifact != nil || got.Rows[0].Runtime.State != "observed_block" || got.Rows[0].Status != "blocked" {
			t.Fatal(got)
		}
		if maskType == "chain" {
			req.Source = "saved_draft"
			for _, bad := range []struct{ mask, path string }{
				{`{"tcp":[{"type":"sudoku"},{"type":"fragment"}]}`, "[1].type"},
				{`{"tcp":[{"type":"header-custom"},{"type":"header-custom","settings":{"clients":[[{"reuse":"previousLayer"}]]}}]}`, "[1].settings.clients[0][0].reuse"},
			} {
				must(json.Unmarshal([]byte(bad.mask), &ins[0].FinalMask))
				_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins})
				must(err)
				got := evaluate()
				if got.Artifact != nil || got.Rows[0].Status != "unsupported" || got.Rows[0].URI != nil || !slices.ContainsFunc(got.Rows[0].Reasons, func(reason ex.Reason) bool {
					return reason.Code == "unsupported_parameter" && reason.Path == "compiled.inbounds[2].streamSettings.finalmask.tcp"+bad.path
				}) {
					t.Fatal("expected exact member failure", got)
				}
			}
		}

	}
	db.Close()
	if r, e := service.ExportStaticSubscription(ctx, req); e == nil || r.Artifact != nil || r.Rows != nil {
		t.Fatal("mandatory SQL failure hidden", r, e)
	}
	req.Format = "base64"
	if result, err := service.ExportStaticSubscription(ctx, req); err == nil || result.Artifact != nil || result.Rows != nil {
		t.Fatal("base64 mandatory error was not zero", result, err)
	}
	req.Format, req.LocalSOCKSPort = "xray_json", &port
	if result, err := service.ExportStaticSubscription(ctx, req); err == nil || result.Artifact != nil || result.Rows != nil {
		t.Fatal("native mandatory error was not zero", result, err)
	}

}
func hasReason(row ex.Row, code string) bool {
	for _, reason := range row.Reasons {
		if reason.Code == code {
			return true
		}
	}
	return false
}
func str(s string) *string { return &s }
func TestRenderFinalParametersAndRealitySecrets(t *testing.T) {
	e := ex.PreparedEndpoint{Row: ex.Row{Protocol: "vless", Status: "exportable", Label: "用户 +%41"}, Selection: ex.Selection{Advertised: ex.Advertised{Host: "public.test", Port: 443}, TLS: ex.TLSInput{ServerName: "sni.test"}}, Path: "compiled.inbounds[2]", Member: map[string]any{"id": "11111111-1111-4111-8111-111111111111"}, Final: map[string]any{"settings": map[string]any{"decryption": "none", "flow": "xtls-rprx-vision"}, "streamSettings": map[string]any{"network": "raw", "security": "tls", "tlsSettings": map[string]any{"alpn": []any{"h2", "http/1.1"}}}}}
	link, reason, err := ex.RenderVLESS(e)
	if err != nil || reason != nil {
		t.Fatal(reason, err)
	}
	u, _ := url.Parse(link)
	if u.Query().Get("flow") != "xtls-rprx-vision" || u.Query().Get("alpn") != "h2,http/1.1" {
		t.Fatal(link)
	}
	settings := e.Final["settings"].(map[string]any)
	settings["decryption"] = "mlkem"
	if _, r, _ := ex.RenderVLESS(e); r == nil || r.Path != "compiled.inbounds[2].settings.decryption" {
		t.Fatal(r)
	}
	settings["decryption"] = "none"
	raw := make([]byte, 32)
	raw[0] = 9
	key, _ := ecdh.X25519().NewPrivateKey(raw)
	secret := base64.RawURLEncoding.EncodeToString(raw)
	stream := e.Final["streamSettings"].(map[string]any)
	stream["security"] = "reality"
	reality := map[string]any{"privateKey": secret, "publicKey": "wrong-stored", "target": "wrong.target:443", "serverNames": []any{"sni.test"}, "shortIds": []any{""}, "minClientVer": "26.7.28", "maxClientVer": "26.7.28"}
	stream["realitySettings"] = reality
	link, reason, err = ex.RenderVLESS(e)
	if err != nil || reason != nil || strings.Contains(link, secret) {
		t.Fatal(reason, err)
	}
	u, _ = url.Parse(link)
	if u.Query().Get("pbk") != base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()) || !u.Query().Has("sid") {
		t.Fatal(link)
	}
	reality["shortIds"] = []any{"", "abcd"}
	if _, r, _ := ex.RenderVLESS(e); r == nil || r.Code != "reality_short_id_required" {
		t.Fatal(r)
	}
	e.Selection.TLS.RealityShortID = str("")
	reality["minClientVer"] = "26.7.29"
	if _, r, _ := ex.RenderVLESS(e); r == nil || !strings.HasSuffix(r.Path, "minClientVer") {
		t.Fatal(r)
	}
	// A selected unsupported row suppresses the entire artifact.
	result, err := ex.ExportRawLinks([]ex.PreparedEndpoint{e})
	if err != nil || result.Artifact != nil || result.Rows[0].URI != nil {
		t.Fatal(result, err)
	}
}

func TestHY2UnsupportedFinalParametersSuppressWholeFile(t *testing.T) {
	base := ex.PreparedEndpoint{Row: ex.Row{Protocol: "hysteria", Status: "exportable"}, Selection: ex.Selection{Advertised: ex.Advertised{Host: "host.test", Port: 443}, TLS: ex.TLSInput{ServerName: "sni.test"}}, Path: "compiled.inbounds[4]", Member: map[string]any{"auth": "proof:%41:@/?#+ 空格/用户"}, Final: map[string]any{"settings": map[string]any{"version": 2}, "streamSettings": map[string]any{"network": "hysteria", "hysteriaSettings": map[string]any{"version": 2}, "security": "tls", "tlsSettings": map[string]any{"alpn": []any{"h3"}}, "finalmask": map[string]any{"udp": []any{map[string]any{"type": "salamander", "settings": map[string]any{"password": " psk:%41+ 空格/用户 ", "packetSize": 0}}}}}}}
	link, r, err := ex.RenderHysteria2(base)
	if err != nil || r != nil {
		t.Fatal(r, err)
	}
	u, _ := url.Parse(link)
	if u.Query().Get("obfs-password") != " psk:%41+ 空格/用户 " {
		t.Fatal(link)
	}
	cases := []struct {
		path   string
		mutate func(map[string]any)
	}{
		{".tlsSettings.alpn", func(s map[string]any) { s["tlsSettings"].(map[string]any)["alpn"] = []any{"custom"} }},
		{".finalmask.udp[0].settings.packetSize", func(s map[string]any) {
			s["finalmask"].(map[string]any)["udp"].([]any)[0].(map[string]any)["settings"].(map[string]any)["packetSize"] = 123
		}},
		{".finalmask.udp[0].settings.other", func(s map[string]any) {
			s["finalmask"].(map[string]any)["udp"].([]any)[0].(map[string]any)["settings"].(map[string]any)["other"] = 0
		}},
		{".finalmask.udp", func(s map[string]any) {
			m := s["finalmask"].(map[string]any)
			m["udp"] = append(m["udp"].([]any), m["udp"].([]any)[0])
		}},
		{".finalmask.quicParams", func(s map[string]any) {
			s["finalmask"].(map[string]any)["quicParams"] = map[string]any{"maxIdleTimeout": 3}
		}},
	}
	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			raw, _ := json.Marshal(base.Final)
			var cloned map[string]any
			json.Unmarshal(raw, &cloned)
			e := base
			e.Final = cloned
			c.mutate(cloned["streamSettings"].(map[string]any))
			result, err := ex.ExportRawLinks([]ex.PreparedEndpoint{base, e})
			if err != nil || result.Artifact != nil || result.Rows[1].Status != "unsupported" || !strings.HasSuffix(result.Rows[1].Reasons[0].Path, c.path) {
				t.Fatal(result, err)
			}
		})
	}
}

// This fixture proves final patch/source/one Binding behavior through real
// storage and CompileFrozen. Running/applied confirmation is proved by run.mjs.
func TestVLESSTransportRealFinalPatchProvider(t *testing.T) {
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err = app.RunControllerMigrations(ctx, db)
	must(err)
	tx := core.NewTransactor(db)
	cr := sc.NewRepository(db, tx)
	dr := sd.NewRepository(db, tx)
	nr := sn.NewRepository(db, tx)
	pr := st.NewRepository(db)
	ledger := st.NewContributionRepository(db)
	_, err = cred.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: "cred1980", Name: "proof", Kind: credentials.CredentialKindPassword, Username: "proof", EncryptedSecret: []byte("opaque")})
	must(err)
	_, err = nr.Create(ctx, nodes.Node{ID: "node1980", Alias: "transport", Host: "ssh.test", SSHPort: 22, CredentialID: "cred1980"})
	must(err)
	_, err = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: "client1980", Name: "proof", Email: "proof@xui.test", VLESSUUID: "22222222-2222-4222-8222-222222222222", HY2Auth: "unused-1980", XrayUserStatIdentity: "stat1980"})
	must(err)
	_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: "node1980", ClientID: "client1980", InboundIDs: []string{"ws1980", "grpc1980", "xhttp1980"}, Enabled: true})
	must(err)
	_, err = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: "node1980", QuotaBytes: 100, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	_, err = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: "client1980", QuotaBytes: 100, Enabled: true})
	must(err)
	ins := []drafts.InboundConfig{}
	for i, id := range []string{"ws1980", "grpc1980", "xhttp1980"} {
		ins = append(ins, drafts.InboundConfig{ID: id, Tag: id, Protocol: ir.ProtocolVLESS, Port: 1234 + i, DefaultOutboundID: "direct", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}})
	}
	outs := []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "direct", Tag: "direct", Protocol: ir.ProtocolFreedom}}}
	patcher := drafts.NewPatchService(dr)
	_, err = patcher.PatchDraft(ctx, "node1980", drafts.Patch{Inbounds: &ins, Outbounds: &outs, Core: &drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:10085"}})
	must(err)
	preview := drafts.NewPreviewService(tx, dr, cr)
	frozen, err := preview.CompileFrozen(ctx, "node1980")
	must(err)
	all := frozen.Compiled.Config["inbounds"].([]any)
	for _, value := range all {
		in := value.(map[string]any)
		switch in["tag"] {
		case "ws1980":
			in["port"] = 23080
			in["streamSettings"] = map[string]any{"network": "raw", "method": "websocket", "security": "none", "wsSettings": map[string]any{"host": "outer", "path": "/final %41+"}}
		case "grpc1980":
			in["streamSettings"] = map[string]any{"network": "grpc", "security": "none", "grpcSettings": map[string]any{"serviceName": "grpc1980", "authority": "authority1980", "multiMode": true, "idle_timeout": 9}}
		case "xhttp1980":
			in["streamSettings"] = map[string]any{"network": "splithttp", "security": "none", "xhttpSettings": map[string]any{"host": "outer", "path": "/outer", "mode": "packet-up", "sessionIDKey": "shadowed", "extra": map[string]any{"host": "ignored", "path": "/ignored", "mode": "stream-one", "sessionIDPlacement": "header", "sessionIDKey": "X-Session-1980", "seqPlacement": "query", "seqKey": "seq1980"}}}
		}
	}
	raw, err := json.Marshal(map[string]any{"inbounds": all})
	must(err)
	_, err = patcher.PatchDraft(ctx, "node1980", drafts.Patch{RawPatch: &drafts.RawPatch{Present: true, Value: raw}})
	must(err)
	saved := &countingSaved{reader: preview}
	obs := &observing{}
	service := ex.NewService(cr, nr, traffic.NewClientNodeReader(cr, ledger), traffic.NewClientEligibilityService(pr, ledger), traffic.NewPolicyService(pr, nr, cr, nil, nil), drafts.NewAppliedExportSourceReader(tx, dr, dr), saved, obs)
	req := ex.ExportRequest{ClientID: "client1980", Source: "saved_draft", Format: "raw"}
	for _, id := range []string{"ws1980", "grpc1980", "xhttp1980"} {
		req.Selection = append(req.Selection, ex.Selection{NodeID: "node1980", InboundID: id, Advertised: ex.Advertised{Host: "127.0.0.1", Port: 443}})
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec("PRAGMA query_only=ON")
	must(err)
	result, err := service.ExportStaticSubscription(ctx, req)
	must(err)
	if result.Artifact == nil || len(result.Rows) != 3 || saved.calls != 1 || obs.calls != 1 {
		t.Fatal(result, saved.calls, obs.calls)
	}
	for i, row := range result.Rows {
		u, err := url.Parse(*row.URI)
		must(err)
		if u.User.Username() != "22222222-2222-4222-8222-222222222222" || !row.Source.Unapplied || !row.Binding.Selected {
			t.Fatal(row)
		}
		if i == 0 && (u.Query().Get("path") != "/final %41+" || *row.Endpoint.ListenPort != 23080) {
			t.Fatal(row)
		}
		if i == 2 && !strings.Contains(u.Query().Get("extra"), "X-Session-1980") {
			t.Fatal(row)
		}
	}
	_, err = db.Exec("PRAGMA query_only=OFF")
	must(err)
	// Unsupported effective final field leaves all rows but no partial file.
	for _, value := range all {
		in := value.(map[string]any)
		if in["tag"] == "ws1980" {
			in["streamSettings"].(map[string]any)["wsSettings"].(map[string]any)["path"] = " /trimmed"
		}
	}
	raw, err = json.Marshal(map[string]any{"inbounds": all})
	must(err)
	_, err = patcher.PatchDraft(ctx, "node1980", drafts.Patch{RawPatch: &drafts.RawPatch{Present: true, Value: raw}})
	must(err)
	result, err = service.ExportStaticSubscription(ctx, req)
	must(err)
	if result.Artifact != nil || result.Rows[0].Status != "unsupported" || !strings.HasSuffix(result.Rows[0].Reasons[len(result.Rows[0].Reasons)-1].Path, ".wsSettings.path") {
		t.Fatal(result)
	}
}

// A saved ordinary sing-box Draft cannot compile the malformed TLS shapes.
// Exercise those shapes through the real immutable-source reader and public
// exporter using explicitly synthetic stored revisions, not a successful Push.
func TestSingBoxRAWTLSFrozenNativeBoundaries(t *testing.T) {
	ctx := context.Background()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	must(err)
	defer db.Close()
	_, err = app.RunControllerMigrations(ctx, db)
	must(err)
	tx := core.NewTransactor(db)
	nr, cr, dr := sn.NewRepository(db, tx), sc.NewRepository(db, tx), sd.NewRepository(db, tx)
	pr, ledger := st.NewRepository(db), st.NewContributionRepository(db)
	_, err = cred.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: "tls-cred", Name: "fixture", Kind: credentials.CredentialKindPassword, Username: "fixture", EncryptedSecret: []byte("opaque")})
	must(err)
	_, err = nr.Create(ctx, nodes.Node{ID: "tls-node", Alias: "fixture", Host: "ssh-only.example.test", SSHPort: 22, CredentialID: "tls-cred"})
	must(err)
	const selectedUUID = "d8e0f81b-df86-4e98-a221-a60c94bd8f8d"
	_, err = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: "tls-member", Name: "fixture", Email: "member@example.test", VLESSUUID: selectedUUID, HY2Auth: "fixture-only", XrayUserStatIdentity: "tls-stat"})
	must(err)
	_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: "tls-node", ClientID: "tls-member", InboundIDs: []string{"tls-in"}, Enabled: true})
	must(err)
	_, err = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: "tls-node", QuotaBytes: 100, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	_, err = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: "tls-member", QuotaBytes: 100, Enabled: true})
	must(err)
	ins := []drafts.InboundConfig{{ID: "tls-in", Tag: "tls-in", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: 24681,
		AdvertisedAddress: "old-address.example.test", DefaultOutboundID: "direct", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`),
		Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindTLS,
			TLS: &security.TLSSettings{ServerName: "old-name.example.test", Certificates: []security.TLSCertificate{{CertificateFile: "/fixture/server.pem", KeyFile: "/fixture/server.key"}}}}}}
	outs := []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "direct", Tag: "direct", Protocol: ir.ProtocolFreedom}}}
	meta := drafts.CoreMetadata{CoreType: "sing-box", TargetVersion: "1.14.4", APIAddress: "127.0.0.1:24682"}
	patcher := drafts.NewPatchService(dr)
	_, err = patcher.PatchDraft(ctx, "tls-node", drafts.Patch{Inbounds: &ins, Outbounds: &outs, Core: &meta})
	must(err)
	preview := drafts.NewPreviewService(tx, dr, cr)
	frozen, err := preview.CompileFrozen(ctx, "tls-node")
	must(err)
	const grpcName = "ordinary/leaf +%2F"
	ins[0].Transport = transport.Config{Kind: transport.KindGRPC, GRPC: &transport.GRPCSettings{ServiceName: grpcName}}
	_, err = patcher.PatchDraft(ctx, "tls-node", drafts.Patch{Inbounds: &ins})
	must(err)
	grpcFrozen, err := preview.CompileFrozen(ctx, "tls-node")
	must(err)
	// A later saved Draft must not supply the selected historical source's
	// address or SNI, even when its native server shape is also TLS.
	ins[0].Transport = transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}
	ins[0].AdvertisedAddress = "later-address.example.test"
	ins[0].Security.TLS.ServerName = "later-name.example.test"
	_, err = patcher.PatchDraft(ctx, "tls-node", drafts.Patch{Inbounds: &ins})
	must(err)
	revisions := drafts.NewRevisionService(dr)
	service := ex.NewService(cr, nr, traffic.NewClientNodeReader(cr, ledger), traffic.NewClientEligibilityService(pr, ledger), traffic.NewPolicyService(pr, nr, cr, nil, nil), drafts.NewAppliedExportSourceReader(tx, dr, dr), preview, nil)
	socks := 24683
	req := ex.ExportRequest{ClientID: "tls-member", Source: "applied", Format: "raw", LocalSOCKSPort: &socks, Selection: []ex.Selection{{NodeID: "tls-node", InboundID: "tls-in", EndpointSource: "hostname_binding", Advertised: ex.Advertised{Port: 34681}}}}
	db.SetMaxOpenConns(1)
	setFixture := func(value drafts.FrozenCompilation) string {
		t.Helper()
		_, err := db.Exec("PRAGMA query_only=OFF")
		must(err)
		rev, err := revisions.CreateRevision(ctx, value)
		must(err)
		must(dr.SetAppliedRevision(ctx, "tls-node", rev.RevisionID))
		_, err = db.Exec("PRAGMA query_only=ON")
		must(err)
		return rev.RevisionID
	}
	firstRevision := setFixture(frozen)
	got, err := service.ExportStaticSubscription(ctx, req)
	must(err)
	if got.Artifact == nil || got.Rows[0].Source.RevisionID == nil || *got.Rows[0].Source.RevisionID != firstRevision || got.Rows[0].Source.Unapplied ||
		got.Rows[0].URI == nil || !strings.HasPrefix(*got.Rows[0].URI, "vless://"+selectedUUID+"@old-address.example.test:34681?") || !strings.Contains(*got.Rows[0].URI, "sni=old-name.example.test") || strings.Contains(got.Artifact.Content, "later-") {
		t.Fatalf("selected historical fixture borrowed current saved values: %#v", got)
	}
	grpcRevision := setFixture(grpcFrozen)
	for _, format := range []string{"raw", "base64", "xray_json"} {
		req.Format = format
		got, err := service.ExportStaticSubscription(ctx, req)
		must(err)
		if got.Artifact == nil || len(got.Rows) != 1 || got.Rows[0].Status != "exportable" || got.Rows[0].URI == nil ||
			got.Rows[0].Source.RevisionID == nil || *got.Rows[0].Source.RevisionID != grpcRevision || got.Rows[0].Source.Unapplied || strings.Contains(got.Artifact.Content, "later-") {
			t.Fatalf("%s: ordinary gRPC/TLS fixture must retain its actual selected Frozen source: %#v", format, got)
		}
		u, err := url.Parse(*got.Rows[0].URI)
		must(err)
		if u.User.Username() != selectedUUID || u.Host != "old-address.example.test:34681" || !reflect.DeepEqual(u.Query(), url.Values{
			"type": {"grpc"}, "mode": {"gun"}, "serviceName": {grpcName}, "security": {"tls"}, "encryption": {"none"}, "sni": {"old-name.example.test"}, "fp": {"chrome"},
		}) {
			t.Fatalf("%s: wrong historical gRPC/TLS URI: %s", format, *got.Rows[0].URI)
		}
	}
	for _, tc := range []struct {
		name, status, code, path string
		edit                     func(map[string]any)
	}{
		{"null TLS", "unsupported", "unsupported_parameter", ".tls", func(in map[string]any) { in["tls"] = nil }},
		{"disabled TLS", "unsupported", "unsupported_parameter", ".tls.enabled", func(in map[string]any) { in["tls"].(map[string]any)["enabled"] = false }},
		{"relative certificate path", "unsupported", "unsupported_parameter", ".tls.certificate_path", func(in map[string]any) { in["tls"].(map[string]any)["certificate_path"] = "relative.pem" }},
		{"missing key path", "unsupported", "unsupported_parameter", ".tls.key_path", func(in map[string]any) { in["tls"].(map[string]any)["key_path"] = "" }},
		{"additional TLS member", "unsupported", "unsupported_parameter", ".tls", func(in map[string]any) { in["tls"].(map[string]any)["insecure"] = false }},
		{"unsupported transport TLS", "unsupported", "unsupported_parameter", ".tls", func(in map[string]any) { in["transport"] = map[string]any{"type": "httpupgrade", "path": "/ordinary"} }},
		{"advanced gRPC TLS transport", "unsupported", "unsupported_parameter", ".transport.authority", func(in map[string]any) {
			in["transport"] = map[string]any{"type": "grpc", "service_name": "ordinary", "authority": "outside-scope.example.test"}
		}},
		{"nonliteral WS TLS path", "unsupported", "unsupported_parameter", ".transport.path", func(in map[string]any) { in["transport"] = map[string]any{"type": "ws", "path": "/ordinary?query=1"} }},
		{"advanced WS TLS transport", "unsupported", "unsupported_parameter", ".transport.max_early_data", func(in map[string]any) {
			in["transport"] = map[string]any{"type": "ws", "path": "/ordinary", "max_early_data": 2048}
		}},
		{"typed TLS but actual None", "blocked", "hostname_binding_not_tls", "", func(in map[string]any) { delete(in, "tls") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := frozen
			var native map[string]any
			must(json.Unmarshal(frozen.Compiled.JSON, &native))
			tc.edit(native["inbounds"].([]any)[0].(map[string]any))
			value.Compiled.Config = native
			value.Compiled.JSON, err = json.Marshal(native)
			must(err)
			revision := setFixture(value)
			for _, format := range []string{"raw", "base64", "xray_json"} {
				req.Format = format
				got, err := service.ExportStaticSubscription(ctx, req)
				must(err)
				wantPath := tc.path
				if wantPath != "" {
					wantPath = "compiled.inbounds[0]" + wantPath
				}
				if got.Artifact != nil || len(got.Rows) != 1 || got.Rows[0].URI != nil || got.Rows[0].Status != tc.status ||
					got.Rows[0].Source.RevisionID == nil || *got.Rows[0].Source.RevisionID != revision || len(got.Rows[0].Reasons) != 2 ||
					got.Rows[0].Runtime.State != "unknown" {
					t.Fatalf("%s: malformed/non-TLS source must not yield a file: %#v", format, got)
				}
				// Transport parameters are rejected by the existing format renderer,
				// after source/runtime observation. Native TLS guards retain
				// the original source-level reason order.
				reasons := got.Rows[0].Reasons
				if strings.HasPrefix(tc.path, ".transport.") {
					reasons = []ex.Reason{reasons[1], reasons[0]}
				}
				if reasons[0].Code != tc.code || reasons[0].Path != wantPath || reasons[1].Code != "runtime_unknown" {
					t.Fatalf("%s: incorrect source/runtime or format reason: %#v", format, got)
				}
			}
		})
	}
	// This is an intentionally persisted source fixture, not a real sing-box
	// Apply. Reuse the same actual repository and source reader to ensure the
	// new native protocol cannot export an incomplete or advanced shape.
	t.Run("ordinary HY2 native source boundaries", func(t *testing.T) {
		_, err := db.Exec("PRAGMA query_only=OFF")
		must(err)
		ins[0].Protocol = ir.ProtocolHysteria2
		ins[0].ProtocolConfig = json.RawMessage(`{"version":2}`)
		ins[0].Transport = transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2}}
		_, err = patcher.PatchDraft(ctx, "tls-node", drafts.Patch{Inbounds: &ins})
		must(err)
		hy2, err := preview.CompileFrozen(ctx, "tls-node")
		must(err)
		setFixture(hy2)
		for _, format := range []string{"raw", "base64", "xray_json"} {
			req.Format = format
			got, err := service.ExportStaticSubscription(ctx, req)
			must(err)
			if got.Artifact == nil || got.Rows[0].Protocol != "hysteria2" || got.Rows[0].URI == nil {
				t.Fatalf("%s: complete ordinary HY2 source was not exportable: %#v", format, got)
			}
			u, err := url.Parse(*got.Rows[0].URI)
			must(err)
			if u.Scheme != "hysteria2" || u.User.Username() != "fixture-only" || u.Query().Get("sni") != "later-name.example.test" {
				t.Fatalf("%s: native source used the wrong member or TLS metadata", format)
			}
		}
		for _, tc := range []struct {
			field string
			edit  func(map[string]any)
		}{
			{".tls", func(in map[string]any) { delete(in, "tls") }},
			{".udp_timeout", func(in map[string]any) { in["udp_timeout"] = "300s" }},
			{".transport", func(in map[string]any) { in["transport"] = nil }},
			{".type", func(in map[string]any) { in["type"] = "vless" }},
			{"", func(in map[string]any) { in["up_mbps"] = 10 }},
			{".users", func(in map[string]any) {
				user := in["users"].([]any)[0].(map[string]any)
				delete(user, "password")
				user["uuid"] = selectedUUID
			}},
			{".users", func(in map[string]any) {
				in["users"] = append(in["users"].([]any), map[string]any{"name": "unselected", "password": "other", "uuid": selectedUUID})
			}},
		} {
			value := hy2
			var native map[string]any
			must(json.Unmarshal(hy2.Compiled.JSON, &native))
			tc.edit(native["inbounds"].([]any)[0].(map[string]any))
			value.Compiled.Config = native
			value.Compiled.JSON, err = json.Marshal(native)
			must(err)
			setFixture(value)
			for _, format := range []string{"raw", "base64", "xray_json"} {
				req.Format = format
				got, err := service.ExportStaticSubscription(ctx, req)
				must(err)
				if got.Artifact != nil || got.Rows[0].URI != nil || got.Rows[0].Status != "unsupported" {
					t.Fatalf("%s: incomplete/non-ordinary HY2 source %s gave a file: %#v", format, tc.field, got)
				}
				found := false
				for _, reason := range got.Rows[0].Reasons {
					found = found || reason.Code == "unsupported_parameter" && reason.Path == "compiled.inbounds[0]"+tc.field
				}
				if !found {
					t.Fatalf("%s: missing precise HY2 source field %s: %#v", format, tc.field, got.Rows[0])
				}
			}
		}
	})
}

func TestMkcpLegacySQLiteSourcesZIPQualificationsReadOnly(t *testing.T) {

	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err = app.RunControllerMigrations(ctx, db)
	must(err)
	tx := core.NewTransactor(db)
	nr := sn.NewRepository(db, tx)
	cr := sc.NewRepository(db, tx)
	dr := sd.NewRepository(db, tx)
	pr := st.NewRepository(db)
	ledger := st.NewContributionRepository(db)
	_, err = cred.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: "mkcp-cred", Name: "mkcp fixture", Kind: credentials.CredentialKindPassword, Username: "worker", EncryptedSecret: []byte("opaque")})
	must(err)
	_, err = nr.Create(ctx, nodes.Node{ID: "mkcp-node", Alias: "mkcp", Host: "ssh-only.test", SSHPort: 22, CredentialID: "mkcp-cred"})
	must(err)
	for i, id := range []string{"mkcp-a", "mkcp-b"} {
		uuid := []string{"11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"}[i]
		_, err = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: id, Name: id, Email: id + "@xui.test", VLESSUUID: uuid, HY2Auth: id + ":雪X", XrayUserStatIdentity: id + "-stat"})
		must(err)
		_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: "mkcp-node", ClientID: id, InboundIDs: []string{"mkcp-in"}, Enabled: true})
		must(err)
		_, err = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: id, QuotaBytes: 100, Enabled: true})
		must(err)
	}
	_, err = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: "mkcp-node", QuotaBytes: 100, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	const chain = `{"udp":[{"type":"mkcp-legacy","settings":{"header":"","value":" AES 雪 "}},{"type":"mkcp-legacy","settings":null},{"type":"mkcp-legacy","settings":{"header":"DnS","value":"leaf\\.雪..example"}},{"type":"mkcp-legacy","settings":{"header":"","value":" AES 雪 "}},{"type":"sudoku","settings":null}]}`
	ins := []drafts.InboundConfig{{ID: "mkcp-in", Tag: "mkcp-in", Protocol: ir.ProtocolHysteria2, Port: 52333, DefaultOutboundID: "direct", ProtocolConfig: json.RawMessage(`{"version":2}`), AdvertisedAddress: "source-x.test", Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2}}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "sni-x.test", ALPN: []string{"h3"}}}}}
	must(json.Unmarshal([]byte(chain), &ins[0].FinalMask))
	outs := []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "direct", Tag: "direct", Protocol: ir.ProtocolFreedom}}}
	meta := drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:52335"}
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "mkcp-node", drafts.Patch{Inbounds: &ins, Outbounds: &outs, Core: &meta})
	must(err)
	preview := drafts.NewPreviewService(tx, dr, cr)
	service := ex.NewService(cr, nr, traffic.NewClientNodeReader(cr, ledger), traffic.NewClientEligibilityService(pr, ledger), traffic.NewPolicyService(pr, nr, cr, nil, nil), drafts.NewAppliedExportSourceReader(tx, dr, dr), preview, nil)
	port := 52334
	req := ex.ExportRequest{ClientID: "mkcp-a", Source: "saved_draft", Format: "xray_json", LocalSOCKSPort: &port, Selection: []ex.Selection{{NodeID: "mkcp-node", InboundID: "mkcp-in", EndpointSource: "hostname_binding", Advertised: ex.Advertised{Port: 52333}}}}

	frozen, err := preview.CompileFrozen(ctx, "mkcp-node")
	must(err)
	rev, err := drafts.NewRevisionService(dr).CreateRevision(ctx, frozen)
	must(err)
	must(dr.SetAppliedRevision(ctx, "mkcp-node", rev.RevisionID))
	auth := "mkcp-a:春Y"
	_, err = clients.NewClientUpdater(tx, cr).UpdateClient(ctx, "mkcp-a", clients.ClientPatch{HY2Auth: &auth})
	must(err)
	const single = `{"udp":[{"type":"mkcp-legacy","settings":{"header":null,"value":"霜"}}]}`
	ins[0].AdvertisedAddress = "source-y.test"
	ins[0].Security.TLS.ServerName = "sni-y.test"
	must(json.Unmarshal([]byte(single), &ins[0].FinalMask))
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "mkcp-node", drafts.Patch{Inbounds: &ins})
	must(err)
	readonly := func(fn func()) {
		t.Helper()
		_, err = db.Exec("PRAGMA query_only=ON")
		must(err)
		var before, after int
		must(db.QueryRow("SELECT total_changes()").Scan(&before))
		fn()
		must(db.QueryRow("SELECT total_changes()").Scan(&after))
		if before != after {
			t.Fatal("export wrote SQL", before, after)
		}
		_, err = db.Exec("PRAGMA query_only=OFF")
		must(err)
	}
	for _, source := range []string{"applied", "saved_draft"} {
		t.Run(source, func(t *testing.T) {
			req.Source = source
			readonly(func() {
				got, err := service.ExportStaticSubscription(ctx, req)
				must(err)
				if got.Artifact == nil || got.Rows[0].URI != nil || got.Rows[0].Status != "exportable" || got.Rows[0].Source.Unapplied != (source == "saved_draft") || got.Rows[0].Runtime.State != map[string]string{"applied": "unknown", "saved_draft": "unapplied"}[source] || !hasReason(got.Rows[0], "standard_uri_unavailable") {
					t.Fatal(got)
				}
				mask, host, sni, wantAuth := chain, "source-x.test", "sni-x.test", "mkcp-a:雪X"
				if source == "saved_draft" {
					mask, host, sni, wantAuth = single, "source-y.test", "sni-y.test", auth
				}
				literal := `{"inbounds":[{"tag":"socks","listen":"127.0.0.1","port":52334,"protocol":"socks","settings":{"auth":"noauth","udp":true}}],"outbounds":[{"tag":"proxy","protocol":"hysteria","settings":{"version":2,"address":"` + host + `","port":52333},"streamSettings":{"network":"hysteria","security":"tls","hysteriaSettings":{"version":2,"auth":"` + wantAuth + `"},"tlsSettings":{"serverName":"` + sni + `","alpn":["h3"]},"finalmask":` + mask + `}}]}`
				var actual, wanted any
				must(json.Unmarshal([]byte(got.Artifact.Content), &actual))
				must(json.Unmarshal([]byte(literal), &wanted))
				if !reflect.DeepEqual(actual, wanted) {
					t.Fatal(got.Artifact.Content)
				}
				if source == "applied" && (*got.Rows[0].Source.RevisionID != rev.RevisionID || !*got.Rows[0].Identity.ChangedSinceSource) {
					t.Fatal(got.Rows[0])
				}
				second := req
				second.ClientID = "mkcp-b"
				zipResult, err := service.ExportAllClients(ctx, ex.ExportAllClientsRequest{Clients: []ex.ExportRequest{req, second}})
				must(err)
				if zipResult.Artifact == nil {
					t.Fatal(zipResult)
				}
				raw, err := base64.StdEncoding.DecodeString(zipResult.Artifact.Content)
				must(err)
				zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
				must(err)
				if len(zr.File) != 2 {
					t.Fatal(zr.File)
				}
				for i, f := range zr.File {
					r, err := f.Open()
					must(err)
					b, err := io.ReadAll(r)
					must(err)
					must(r.Close())
					if string(b) != zipResult.Clients[i].Result.Artifact.Content {
						t.Fatal("ZIP differs from original artifact")
					}
				}
				second.Format = "raw"
				mixed, err := service.ExportAllClients(ctx, ex.ExportAllClientsRequest{Clients: []ex.ExportRequest{req, second}})
				must(err)
				if mixed.Artifact != nil || mixed.Clients[0].Result.Artifact == nil || mixed.Clients[1].Result.Artifact != nil {
					t.Fatal(mixed)
				}
			})
		})
	}
	req.Source = "saved_draft"
	for _, tc := range []struct{ mask, path string }{
		{`{"udp":[{"type":"mkcp-legacy","settings":{"header":" dns"}}]}`, "[0].settings.header"},
		{`{"udp":[{"type":"mkcp-legacy","settings":{"header":"dns","value":"` + strings.Repeat("a", 64) + `"}}]}`, "[0].settings.value"},
		{`{"udp":[{"type":"mkcp-legacy","settings":{"header":"dns","value":"` + strings.Repeat("a", 63) + `.` + strings.Repeat("b", 63) + `.` + strings.Repeat("c", 63) + `.` + strings.Repeat("d", 63) + `"}}]}`, "[0].settings.value"},
		{`{"udp":[{"type":"mkcp-legacy","settings":false}]}`, "[0].settings"},
		{`{"udp":[{"type":"mkcp-legacy","settings":null},{"type":"header-custom","settings":{"client":[{"transform":{"op":"be16","args":[{"metadata":"local_port"}]}}]}}]}`, "[1].settings.client[0].transform.args[0].metadata"},
		{`{"udp":[{"type":"sudoku","settings":null},{"type":"mkcp-legacy","settings":null}]}`, "[0].type"},
	} {
		must(json.Unmarshal([]byte(tc.mask), &ins[0].FinalMask))
		_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "mkcp-node", drafts.Patch{Inbounds: &ins})
		must(err)
		readonly(func() {
			got, err := service.ExportStaticSubscription(ctx, req)
			must(err)
			if got.Artifact != nil || got.Rows[0].URI != nil || got.Rows[0].Status != "unsupported" || !slices.ContainsFunc(got.Rows[0].Reasons, func(r ex.Reason) bool {
				return r.Code == "unsupported_parameter" && r.Path == "compiled.inbounds[1].streamSettings.finalmask.udp"+tc.path
			}) {
				t.Fatal(tc.path, got)
			}
		})
	}
	must(json.Unmarshal([]byte(single), &ins[0].FinalMask))
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "mkcp-node", drafts.Patch{Inbounds: &ins})
	must(err)
	_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: "mkcp-node", ClientID: "mkcp-a", InboundIDs: []string{"mkcp-in"}, Enabled: false})
	must(err)
	readonly(func() {
		got, err := service.ExportStaticSubscription(ctx, req)
		must(err)
		if got.Artifact != nil || !hasReason(got.Rows[0], "binding_disabled") {
			t.Fatal(got)
		}
	})
}
