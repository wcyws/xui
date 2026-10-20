package backup_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/credentials"
	core "github.com/wcyws/xui/internal/controller/store/core"
	creds "github.com/wcyws/xui/internal/controller/store/credentials"
)

func TestControllerPackagePreviewAuthenticatesAllStoredSecretsWithoutMutatingLiveDB(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(root, "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	codec := credentials.NewSecretCodec(bytes.Repeat([]byte{23}, 32)).MustGet()
	cipher := codec.Encode([]byte("own preparation secret")).MustGet()
	if _, err := creds.NewRepository(db, core.NewTransactor(db)).Create(ctx, credentials.SSHCredential{ID: "raven-credential", Name: "Raven", Kind: credentials.CredentialKindPassword, Username: "root", EncryptedSecret: cipher}); err != nil {
		t.Fatal(err)
	}
	packages := backup.NewPackageService(db, root, backup.EffectiveConfig{DatabasePath: "source path is informational"}, "fixed-source-version")
	artifact, err := packages.BackupController(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(filepath.Dir(artifact.Path))
	schema, err := core.ReadControllerSchema(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	wrong := credentials.NewSecretCodec(bytes.Repeat([]byte{24}, 32)).MustGet()
	file, err := os.Open(artifact.Path)
	if err != nil {
		t.Fatal(err)
	}
	_, previewErr := backup.NewRecoveryService(packages, wrong, schema).PreviewRestore(ctx, file)
	file.Close()
	if previewErr == nil {
		t.Fatal("a different valid key was accepted")
	}
	file, err = os.Open(artifact.Path)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := backup.NewRecoveryService(packages, codec, schema).PreviewRestore(ctx, file)
	file.Close()
	if err != nil || !preview.Compatible || preview.VerifiedEncryptedRows != 1 {
		t.Fatalf("original key preview: %+v %v", preview, err)
	}
	var tasks int
	if err := db.QueryRow(`SELECT count(*) FROM tasks`).Scan(&tasks); err != nil || tasks != 0 {
		t.Fatalf("preview created Task: %d %v", tasks, err)
	}
	var persisted []byte
	if err := db.QueryRow(`SELECT encrypted_secret FROM ssh_credentials WHERE id='raven-credential'`).Scan(&persisted); err != nil || !bytes.Equal(persisted, cipher) {
		t.Fatal("preview changed live credentials", err)
	}
	paths, err := filepath.Glob(filepath.Join(root, ".controller-restore-*"))
	if err != nil || len(paths) != 0 {
		t.Fatalf("preview staging leaked: %v %v", paths, err)
	}
}
