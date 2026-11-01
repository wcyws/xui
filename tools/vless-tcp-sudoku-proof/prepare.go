// Private fixture preparation reuses the normal repositories, SecretCodec,
// typed Document wire and Node bootstrap/unit renderer. It never saves a
// business Draft, creates a revision, marks applied or changes SSH trust.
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
	sc "github.com/wcyws/xui/internal/controller/store/clients"
	core "github.com/wcyws/xui/internal/controller/store/core"
	cred "github.com/wcyws/xui/internal/controller/store/credentials"
	sn "github.com/wcyws/xui/internal/controller/store/nodes"
	st "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/install"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func write(path string, b []byte) { must(os.WriteFile(path, b, 0600)) }
func writeJSON(path string, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	must(err)
	write(path, append(b, '\n'))
}

type identity struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	UUID  string `json:"vless_uuid"`
	Auth  string `json:"hy2_auth"`
	Stat  string `json:"xray_user_stat_identity"`
}

func main() {
	mode, root := os.Args[1], os.Args[2]
	if mode == "unit" {
		unit, err := install.RenderXrayUnit(os.Args[3], os.Args[4])
		must(err)
		write(filepath.Join(root, "xray.service"), []byte(unit.Content))
		return
	}
	raw, err := os.ReadFile(os.Args[3])
	must(err)
	if mode == "document-wire" {
		var documents map[string]drafts.Document
		must(json.Unmarshal(raw, &documents))
		writeJSON(filepath.Join(root, "document-wire.json"), documents)
		return
	}
	var c struct {
		NodeID    string                     `json:"node_id"`
		Alias     string                     `json:"node_alias"`
		Client    identity                   `json:"client"`
		ZIPClient identity                   `json:"zip_client"`
		Ports     struct{ Controller int }   `json:"ports"`
		Key       string                     `json:"secret_key_base64"`
		Sources   map[string]drafts.Document `json:"sources"`
		Runtime   struct {
			Subject string `json:"certificate_subject_x"`
			Policy  struct {
				Enabled     bool                        `json:"client_enabled"`
				ClientQuota int64                       `json:"client_quota_bytes"`
				NodeQuota   int64                       `json:"node_quota_bytes"`
				Mode        trafficpolicy.NodeUsageMode `json:"node_usage_mode"`
			} `json:"policy"`
		} `json:"runtime_rule"`
	}
	must(json.Unmarshal(raw, &c))
	if mode == "node-init" {
		r := install.NewBootstrapper().InitNode(install.InitNodeConfig{Root: filepath.Join(root, "node"), NodeID: c.NodeID, StateDBPath: filepath.Join(root, "node/var/lib/xui/state.db"), AgentBinary: filepath.Join(root, "xnode-agent"), DryRun: true})
		must(r.Err())
		return
	}
	if mode != "init" {
		panic("init|node-init|unit|document-wire")
	}
	if _, err := os.Stat(filepath.Join(root, "controller.db")); !os.IsNotExist(err) {
		panic("new database required")
	}
	must(os.MkdirAll(filepath.Join(root, "node/var/lib/xui"), 0700))
	writeJSON(filepath.Join(root, "leaf-pin.json"), map[string]any{"sha256": certificates(root, c.Runtime.Subject), "basis": "fresh leaf DER before Save/Compile/export"})
	key, err := base64.StdEncoding.DecodeString(c.Key)
	must(err)
	codec := credentials.NewSecretCodec(key)
	must(codec.Err())
	write(filepath.Join(root, "secret-key"), []byte(c.Key+"\n"))
	ctx := context.Background()
	cfg := app.ControllerConfig{DatabasePath: filepath.Join(root, "controller.db"), DatabaseBusyTimeout: 5 * time.Second}
	db, err := app.OpenControllerDB(ctx, cfg)
	must(err)
	defer db.Close()
	_, err = app.RunControllerMigrations(ctx, db)
	must(err)
	tx := core.NewTransactor(db)
	secret := codec.Value().Encode([]byte("pending-explicit-original-key"))
	must(secret.Err())
	cid := "w15-credential-" + c.NodeID
	_, err = cred.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: cid, Name: "W15 original supplied key", Kind: credentials.CredentialKindPassword, Username: "root", EncryptedSecret: secret.Value()})
	must(err)
	_, err = sn.NewRepository(db, tx).Create(ctx, nodes.Node{ID: c.NodeID, Alias: c.Alias, Host: "154.36.144.141", SSHPort: 22, CredentialID: cid})
	must(err)
	cr, policy := sc.NewRepository(db, tx), st.NewRepository(db)
	ids := []string{}
	for _, in := range c.Sources["x"].Inbounds {
		ids = append(ids, in.ID)
	}
	for _, id := range []identity{c.Client, c.ZIPClient} {
		_, err = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: id.ID, Name: id.Name, Email: id.Email, VLESSUUID: id.UUID, HY2Auth: id.Auth, XrayUserStatIdentity: id.Stat})
		must(err)
		_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: c.NodeID, ClientID: id.ID, InboundIDs: ids, Enabled: true})
		must(err)
		_, err = policy.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: id.ID, QuotaBytes: c.Runtime.Policy.ClientQuota, Enabled: c.Runtime.Policy.Enabled})
		must(err)
	}
	_, err = policy.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: c.NodeID, QuotaBytes: c.Runtime.Policy.NodeQuota, Mode: c.Runtime.Policy.Mode})
	must(err)
	writeJSON(filepath.Join(root, "controller.json"), map[string]any{"database": map[string]any{"path": cfg.DatabasePath, "busy_timeout": "5s"}, "http": map[string]any{"enabled": true, "bind_address": "127.0.0.1", "port": c.Ports.Controller}, "https": map[string]any{"enabled": false}, "secret_codec": map[string]any{"key_file": filepath.Join(root, "secret-key")}})
}

func certificates(root, subject string) string {
	now := time.Now().UTC()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	must(err)
	ca := &x509.Certificate{SerialNumber: big.NewInt(2215), Subject: pkix.Name{CommonName: "W15 Maple private CA"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	must(err)
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	must(err)
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2216), Subject: pkix.Name{CommonName: subject}, DNSNames: []string{subject}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, leaf, ca, &key.PublicKey, key)
	must(err)
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	must(err)
	write(filepath.Join(root, "proof-ca.crt"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}))
	write(filepath.Join(root, "node/var/lib/xui/proof-server.crt"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	write(filepath.Join(root, "node/var/lib/xui/proof-server.key"), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}))
	h := sha256.Sum256(der)
	return hex.EncodeToString(h[:])
}
