package cert

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/state/core"
)

func TestPolicyPersistenceAndIndependentSafeResult(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, "state.db")
	db := openMigratedStateDB(t, dbPath)
	defer db.Close()
	service := NewService(context.Background(), dbPath, "node", NewCertificateInstaller(core.NewMetaRepository(db)), nil)
	p := Policy{ProfileID: "profile", NodeID: "node", Hostname: "cedar.invalid", ProviderID: "provider", ZoneID: "explicit-zone", Token: "private-cf-token", CADirectory: "https://acme-staging-v02.api.letsencrypt.org/directory", CertificatePath: filepath.Join(root, "fullchain.pem"), PrivateKeyPath: filepath.Join(root, "key.pem")}
	receipt, err := service.ApplyCertificatePolicy(context.Background(), p)
	if err != nil || !receipt.Received {
		t.Fatal(receipt, err)
	}
	dir := profileDirectory(service.root, p.ProfileID)
	assertMode(t, service.root, 0700)
	assertMode(t, dir, 0700)
	assertMode(t, filepath.Join(dir, "policy.json"), 0600)
	// A new service reads the same files. Receipt and public observation do not
	// contain the token even though the private persisted policy does.
	reopened := NewService(context.Background(), dbPath, "node", NewCertificateInstaller(core.NewMetaRepository(db)), nil)
	view, err := reopened.CollectCertificateAutonomy(context.Background())
	if err != nil || len(view.Profiles) != 1 || view.Profiles[0].ReceivedAt != receipt.ReceivedAt {
		t.Fatal(view, err)
	}
	raw, _ := json.Marshal(view)
	if strings.Contains(string(raw), p.Token) {
		t.Fatal("token exposed")
	}
	result, err := reopened.RenewCertificates(context.Background(), time.Now(), p.ProfileID, false)
	if err != nil || result.Outcome != "skipped" || result.SkipReason != "not_installed" {
		t.Fatal(result, err)
	}
	p.CertificatePath = filepath.Join(root, "another.pem")
	if _, err := reopened.ApplyCertificatePolicy(context.Background(), p); err == nil {
		t.Fatal("accepted changed association")
	}
	data, err := os.ReadFile(filepath.Join(dir, "policy.json"))
	if err != nil || !strings.Contains(string(data), "fullchain.pem") {
		t.Fatal("old policy lost", err)
	}
}
