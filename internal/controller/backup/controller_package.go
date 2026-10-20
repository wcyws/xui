package backup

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
	"time"

	"github.com/wcyws/xui/internal/controller/credentials"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

const PackageFormat = "xui-controller-v1"

// EffectiveConfig is an explicit non-secret snapshot, never the environment
// or ControllerConfig (which also contains the selected secret key value).
// Source paths are information only. Recovery always uses target inputs.
type EffectiveConfig struct {
	DatabasePath         string `json:"database_path"`
	DatabaseBusyTimeout  string `json:"database_busy_timeout"`
	HTTPEnabled          bool   `json:"http_enabled"`
	HTTPBindAddress      string `json:"http_bind_address"`
	HTTPPort             int    `json:"http_port"`
	HTTPSEnabled         bool   `json:"https_enabled"`
	HTTPSBindAddress     string `json:"https_bind_address"`
	HTTPSPort            int    `json:"https_port"`
	HTTPSCertificateFile string `json:"https_certificate_file"`
	HTTPSPrivateKeyFile  string `json:"https_private_key_file"`
}

type PackageManifest struct {
	Format                string    `json:"format"`
	CreatedAt             time.Time `json:"created_at"`
	SourceVersion         string    `json:"source_version"`
	DatabaseSHA256        string    `json:"database_sha256"`
	ContainsSensitiveData bool      `json:"contains_sensitive_data"`
	ExternalDependencies  []string  `json:"external_dependencies"`
}

type RestorePreview struct {
	Manifest              PackageManifest `json:"manifest"`
	SourceConfig          EffectiveConfig `json:"source_config"`
	TargetConfig          EffectiveConfig `json:"target_config"`
	Compatible            bool            `json:"compatible"`
	KeyCheck              string          `json:"key_check"`
	VerifiedEncryptedRows int             `json:"verified_encrypted_rows"`
}

type PackageService struct {
	db        *sql.DB
	directory string
	config    EffectiveConfig
	version   string
}

func NewPackageService(db *sql.DB, directory string, config EffectiveConfig, version string) *PackageService {
	return &PackageService{db: db, directory: directory, config: config, version: version}
}

// BackupController consumes the original online SQLite Artifact. The outer
// HTTP consumer removes the whole artifact directory after sending it.
func (s *PackageService) BackupController(ctx context.Context) (Artifact, error) {
	snapshot, err := NewController(s.db, s.directory, storecore.BackupControllerDB).BackupController(ctx)
	if err != nil {
		return Artifact{}, err
	}
	dir := filepath.Dir(snapshot.Path)
	fail := func(err error) (Artifact, error) { return Artifact{}, errors.Join(err, os.RemoveAll(dir)) }
	digest, err := fileSHA256(ctx, snapshot.Path)
	if err != nil {
		return fail(err)
	}
	manifest := PackageManifest{Format: PackageFormat, CreatedAt: time.Now().UTC(), SourceVersion: s.version, DatabaseSHA256: digest, ContainsSensitiveData: true, ExternalDependencies: []string{
		"Original Controller SecretCodec key is an external deployment input; it is not in this package.",
		"Target database/listen configuration and explicit HTTPS PEM files remain target inputs.",
		"Optional proxy checks require the normal official Xray client and system CA certificates.",
		"Managed Nodes retain their running configuration, counters, local limits and ACME state; catch-up requires reachable SSH/Agent services.",
	}}
	path := filepath.Join(dir, "controller-state.tar.gz")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fail(err)
	}
	gz := gzip.NewWriter(file)
	tw := tar.NewWriter(gz)
	err = writePackageJSON(tw, "manifest.json", manifest)
	if err == nil {
		err = writePackageJSON(tw, "config.json", s.config)
	}
	if err == nil {
		dbFile, openErr := os.Open(snapshot.Path)
		if openErr != nil {
			err = openErr
		} else {
			info, statErr := dbFile.Stat()
			err = statErr
			if err == nil {
				err = tw.WriteHeader(&tar.Header{Name: "controller.db", Mode: 0600, Size: info.Size()})
			}
			if err == nil {
				_, err = io.Copy(tw, contextReader{ctx, dbFile})
			}
			err = errors.Join(err, dbFile.Close())
		}
	}
	err = errors.Join(err, tw.Close(), gz.Close(), file.Close())
	if err != nil {
		return fail(err)
	}
	return Artifact{Path: path, Filename: "controller-state-" + manifest.CreatedAt.Format("20060102T150405Z") + ".tar.gz", MediaType: "application/gzip"}, nil
}

func writePackageJSON(tw *tar.Writer, name string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if err = tw.WriteHeader(&tar.Header{Name: name, Mode: 0600, Size: int64(len(data))}); err != nil {
		return err
	}
	_, err = tw.Write(data)
	return err
}

type stagedPackage struct {
	directory string
	database  string
	preview   RestorePreview
}

func (s *stagedPackage) cleanup() error { return os.RemoveAll(s.directory) }

func stageControllerPackage(ctx context.Context, input io.Reader, directory string, target EffectiveConfig, supported storecore.ControllerSchema, codec credentials.SecretCodec) (*stagedPackage, error) {
	dir, err := os.MkdirTemp(directory, ".controller-restore-")
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*stagedPackage, error) { return nil, errors.Join(err, os.RemoveAll(dir)) }
	gz, err := gzip.NewReader(contextReader{ctx, input})
	if err != nil {
		return fail(err)
	}
	defer gz.Close()
	reader := tar.NewReader(gz)
	seen := map[string]bool{}
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fail(err)
		}
		if header.Typeflag != tar.TypeReg || seen[header.Name] {
			return fail(errors.New("invalid Controller package entry"))
		}
		switch header.Name {
		case "controller.db", "manifest.json", "config.json":
		default:
			return fail(errors.New("unknown Controller package entry"))
		}
		seen[header.Name] = true
		if err := saveUploadedFile(contextReader{ctx, reader}, filepath.Join(dir, header.Name)); err != nil {
			return fail(err)
		}
	}
	// Consume the gzip trailer too: tar's end marker can precede it.
	if _, err := io.Copy(io.Discard, gz); err != nil {
		return fail(err)
	}
	if len(seen) != 3 {
		return fail(errors.New("incomplete Controller package"))
	}
	var manifest PackageManifest
	if err := readPackageJSON(filepath.Join(dir, "manifest.json"), &manifest); err != nil {
		return fail(err)
	}
	if manifest.Format != PackageFormat || manifest.CreatedAt.IsZero() || manifest.SourceVersion == "" {
		return fail(errors.New("unsupported Controller package version"))
	}
	var source EffectiveConfig
	if err := readPackageJSON(filepath.Join(dir, "config.json"), &source); err != nil {
		return fail(err)
	}
	path := filepath.Join(dir, "controller.db")
	digest, err := fileSHA256(ctx, path)
	if err != nil {
		return fail(err)
	}
	if digest != manifest.DatabaseSHA256 {
		return fail(errors.New("Controller database checksum mismatch"))
	}
	db, err := storecore.ValidateControllerDB(ctx, path, supported)
	if err != nil {
		return fail(err)
	}
	verified, verifyErr := verifyPackageSecrets(ctx, db, codec)
	err = errors.Join(verifyErr, db.Close())
	if err != nil {
		return fail(err)
	}
	keyCheck := "verified"
	if verified == 0 {
		keyCheck = "no_encrypted_rows_original_key_still_required"
	}
	return &stagedPackage{directory: dir, database: path, preview: RestorePreview{Manifest: manifest, SourceConfig: source, TargetConfig: target, Compatible: true, KeyCheck: keyCheck, VerifiedEncryptedRows: verified}}, nil
}

// Adapted from saveUploadedFile/stageSQLiteUpload in MHSanaei/3x-ui
// 2730e4d071ae7d05225d44930463fccfa89b630e, internal/web/service/server.go,
// GNU GPL v3. The upload is a package entry instead of a raw DB/dump;
// private staging is unique and no PostgreSQL/dump branches are copied.
func saveUploadedFile(file io.Reader, dstPath string) error {
	dst, err := os.OpenFile(dstPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, file); err != nil {
		return errors.Join(err, dst.Close())
	}
	return dst.Close()
}

func readPackageJSON(path string, dst any) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return errors.New("invalid package JSON")
	}
	return nil
}

func fileSHA256(ctx context.Context, path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, contextReader{ctx, f}); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func verifyPackageSecrets(ctx context.Context, db *sql.DB, codec credentials.SecretCodec) (int, error) {
	count := 0
	for _, query := range []string{"SELECT encrypted_secret FROM ssh_credentials", "SELECT encrypted_token FROM dns_providers"} {
		rows, err := db.QueryContext(ctx, query)
		if err != nil {
			return count, err
		}
		for rows.Next() {
			var ciphertext []byte
			if err := rows.Scan(&ciphertext); err != nil {
				rows.Close()
				return count, err
			}
			decoded := codec.Decode(ciphertext)
			if decoded.IsErr() {
				rows.Close()
				return count, fmt.Errorf("original Controller key cannot decrypt backup: %w", decoded.Err())
			}
			clear(decoded.Value())
			count++
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return count, err
		}
	}
	return count, nil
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
