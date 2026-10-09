// prepare creates a fresh, private fixture through the existing repositories
// and compiler. It never creates a revision or marks a Draft applied.
package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	proofNode   = "static-proof-node-1978"
	proofClient = "static-proof-client"
	proofUUID   = "11111111-1111-4111-8111-111111111111"
	proofAuth   = "proof:%41:@/?#+ 空格/用户"
	proofPSK    = " psk:%41+ 空格/用户 "
	proofSNI    = "static-links-1978.xui.test"
)

func main() {
	if len(os.Args) != 2 {
		panic("usage: go run ./tools/static-links-proof/prepare.go NEW_PRIVATE_ROOT")
	}
	root, err := filepath.Abs(os.Args[1])
	must(err)
	cwd, err := os.Getwd()
	must(err)
	rel, err := filepath.Rel(cwd, root)
	must(err)
	if rel == "." || rel == ".." || filepath.IsAbs(rel) || len(rel) >= 3 && rel[:3] == "../" {
		panic("fixture root must be inside this assigned tree")
	}
	if _, err := os.Lstat(root); !os.IsNotExist(err) {
		panic("fixture root must be new")
	}
	must(os.MkdirAll(filepath.Join(root, "node/var/lib/xui"), 0700))
	ctx := context.Background()
	pin := certificates(root)
	key := make([]byte, 32)
	_, err = rand.Read(key)
	must(err)
	write(filepath.Join(root, "secret-key"), []byte(base64.StdEncoding.EncodeToString(key)+"\n"))
	codecResult := credentials.NewSecretCodec(key)
	must(codecResult.Err())
	codec := codecResult.Value()
	cfg := app.ControllerConfig{DatabasePath: filepath.Join(root, "controller.db"), DatabaseBusyTimeout: 5 * time.Second}
	db, err := app.OpenControllerDB(ctx, cfg)
	must(err)
	defer db.Close()
	_, err = app.RunControllerMigrations(ctx, db)
	must(err)
	tx := storecore.NewTransactor(db)
	secret := codec.Encode([]byte("static-proof-ssh-1978"))
	must(secret.Err())
	_, err = storecredentials.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: "static-proof-credential-1978", Name: "static proof", Kind: credentials.CredentialKindPassword, Username: "static-proof", EncryptedSecret: secret.Value()})
	must(err)
	_, err = storenodes.NewRepository(db, tx).Create(ctx, nodes.Node{ID: proofNode, Alias: "Static proof", Host: "127.0.0.1", SSHPort: 21878, CredentialID: "static-proof-credential-1978"})
	must(err)
	cr := storeclients.NewRepository(db, tx)
	_, err = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: proofClient, Name: "Static proof user", Email: "proof@xui.test", VLESSUUID: proofUUID, HY2Auth: proofAuth, XrayUserStatIdentity: "static-proof-stat"})
	must(err)
	_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: proofNode, ClientID: proofClient, InboundIDs: []string{"vless-proof-1978", "hy2-proof-1978"}, Enabled: true})
	must(err)
	pr := storetraffic.NewRepository(db)
	_, err = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: proofNode, QuotaBytes: 1073741824, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	_, err = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: proofClient, QuotaBytes: 1073741824, Enabled: true})
	must(err)
	tls := func(alpn []string) security.SecurityConfig {
		return security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ALPN: alpn, Certificates: []security.TLSCertificate{{CertificateFile: "/var/lib/xui/proof-server.crt", KeyFile: "/var/lib/xui/proof-server.key"}}}}
	}
	mask, err := json.Marshal(map[string]any{"password": proofPSK})
	must(err)
	rawMask := json.RawMessage(mask)
	inbounds := []drafts.InboundConfig{
		{ID: "vless-proof-1978", Tag: "a-vless-proof", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: 23077, DefaultOutboundID: "direct-proof-1978", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: tls([]string{"http/1.1"})},
		{ID: "hy2-proof-1978", Tag: "b-hy2-proof", Protocol: ir.ProtocolHysteria2, Listen: "127.0.0.1", Port: 23178, DefaultOutboundID: "direct-proof-1978", ProtocolConfig: json.RawMessage(`{"version":2}`), Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 60}}, Security: tls([]string{"h3"}), FinalMask: advanced.FinalMaskConfig{UDP: []advanced.UDPMask{{Type: "salamander", Settings: &rawMask}}}},
	}
	outbounds := []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "direct-proof-1978", Tag: "direct-proof", Protocol: ir.ProtocolFreedom}}}
	dr := storedrafts.NewRepository(db, tx)
	patcher := drafts.NewPatchService(dr)
	_, err = patcher.PatchDraft(ctx, proofNode, drafts.Patch{Inbounds: &inbounds, Outbounds: &outbounds, Core: &drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:23278"}})
	must(err)
	preview := drafts.NewPreviewService(tx, dr, cr)
	frozen, err := preview.CompileFrozen(ctx, proofNode)
	must(err)
	// RFC7396 replaces arrays. Preserve the original management entries and
	// identities while explicitly changing the chosen port and inherited flow.
	all := frozen.Compiled.Config["inbounds"].([]any)
	for _, value := range all {
		in := value.(map[string]any)
		if in["tag"] == "a-vless-proof" {
			in["port"] = 23078
			in["settings"].(map[string]any)["flow"] = "xtls-rprx-vision"
		}
	}
	patch, err := json.Marshal(map[string]any{"inbounds": all})
	must(err)
	_, err = patcher.PatchDraft(ctx, proofNode, drafts.Patch{RawPatch: &drafts.RawPatch{Present: true, Value: patch}})
	must(err)
	frozen, err = preview.CompileFrozen(ctx, proofNode)
	must(err)
	if frozen.Draft.LastAppliedRevision != "" {
		panic("preparation must not mark applied")
	}
	writeJSON(filepath.Join(root, "controller.json"), map[string]any{"database": map[string]any{"path": cfg.DatabasePath, "busy_timeout": "5s"}, "http": map[string]any{"enabled": true, "bind_address": "127.0.0.1", "port": 21978}, "https": map[string]any{"enabled": false}, "secret_codec": map[string]any{"key_file": filepath.Join(root, "secret-key")}})
	writeJSON(filepath.Join(root, "request.json"), map[string]any{"client_id": proofClient, "format": "raw", "selection": []any{selection("vless-proof-1978", 23078, pin), selection("hy2-proof-1978", 23178, pin)}})
	writeJSON(filepath.Join(root, "expected.json"), map[string]any{"node_id": proofNode, "client_id": proofClient, "vless_uuid": proofUUID, "hy2_auth": proofAuth, "salamander_password": proofPSK, "host": "127.0.0.1", "vless_port": 23078, "hy2_port": 23178, "server_name": proofSNI, "vless_flow": "xtls-rprx-vision", "vless_alpn": []string{"http/1.1"}, "hy2_alpn": []string{"h3"}, "pin_sha256": pin, "marker": "xui-static-links-proof-1978", "marker_url": "http://127.0.0.1:23378/marker", "filename": "xui-links.txt", "media_type": "text/plain; charset=utf-8", "source": "applied"})
	write(filepath.Join(root, "prepared-core.json"), frozen.Compiled.JSON)
	fmt.Println("prepared existing-provider fixture; no revision/applied/Push; root=" + root)
}

func selection(id string, port int, pin string) map[string]any {
	return map[string]any{"node_id": proofNode, "inbound_id": id, "advertised": map[string]any{"host": "127.0.0.1", "port": port}, "tls": map[string]any{"server_name": proofSNI, "pin_sha256": pin}}
}
func write(path string, data []byte) { must(os.WriteFile(path, data, 0600)) }
func writeJSON(path string, value any) {
	b, err := json.MarshalIndent(value, "", "  ")
	must(err)
	write(path, append(b, '\n'))
}
func must(err error) {
	if err != nil {
		panic(err)
	}
}
func certificates(root string) string {
	now := time.Now().UTC()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	must(err)
	ca := &x509.Certificate{SerialNumber: big.NewInt(1978), Subject: pkix.Name{CommonName: "XUI static proof private CA"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	must(err)
	serverKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	must(err)
	server := &x509.Certificate{SerialNumber: big.NewInt(1979), Subject: pkix.Name{CommonName: proofSNI}, DNSNames: []string{proofSNI}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	serverDER, err := x509.CreateCertificate(rand.Reader, server, ca, &serverKey.PublicKey, caKey)
	must(err)
	keyDER, err := x509.MarshalPKCS8PrivateKey(serverKey)
	must(err)
	write(filepath.Join(root, "proof-ca.crt"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}))
	write(filepath.Join(root, "node/var/lib/xui/proof-server.crt"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: serverDER}))
	write(filepath.Join(root, "node/var/lib/xui/proof-server.key"), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}))
	h := sha256.Sum256(serverDER)
	return hex.EncodeToString(h[:])
}
