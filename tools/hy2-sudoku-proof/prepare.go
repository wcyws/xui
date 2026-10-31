// Reuses tools/static-links-proof/prepare.go SSH/SFTP and certificate material.
// Business documents come only from the sealed external input, then normal UI Save.
package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"github.com/pkg/sftp"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/install"
	"golang.org/x/crypto/ssh"
	"io"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var proofNode, proofSNI, proofSSHPassword string
var proofSSHPort int

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func write(path string, data []byte) { must(os.WriteFile(path, data, 0600)) }
func writeJSON(path string, value any) {
	b, err := json.MarshalIndent(value, "", "  ")
	must(err)
	write(path, append(b, '\n'))
}

func main() {
	mode, root := os.Args[1], os.Args[2]
	if mode == "unit" {
		unit, err := install.RenderXrayUnit(os.Args[3], os.Args[4])
		must(err)
		write(filepath.Join(root, "xray.service"), []byte(unit.Content))
		return
	}
	if mode == "document-wire" {
		raw, err := os.ReadFile(os.Args[3])
		must(err)
		var documents map[string]drafts.Document
		must(json.Unmarshal(raw, &documents))
		writeJSON(filepath.Join(root, "document-wire.json"), documents)
		return
	}
	var c struct {
		NodeID    string `json:"node_id"`
		NodeAlias string `json:"node_alias"`
		Client    struct {
			ID                   string `json:"id"`
			Name                 string `json:"name"`
			Email                string `json:"email"`
			VLESSUUID            string `json:"vless_uuid"`
			HY2Auth              string `json:"hy2_auth"`
			XrayUserStatIdentity string `json:"xray_user_stat_identity"`
		} `json:"client"`
		Ports     struct{ SSH, Controller, API, HY2, Socks, Marker int } `json:"ports"`
		SecretKey string                                                 `json:"secret_key_base64"`
		Runtime   struct {
			Subject string `json:"certificate_subject_x"`
			Policy  struct {
				ClientEnabled bool                        `json:"client_enabled"`
				ClientQuota   int64                       `json:"client_quota_bytes"`
				NodeQuota     int64                       `json:"node_quota_bytes"`
				Mode          trafficpolicy.NodeUsageMode `json:"node_usage_mode"`
			} `json:"policy"`
		} `json:"runtime_rule"`
		Sources map[string]struct {
			Inbounds []struct {
				ID string `json:"id"`
			}
		} `json:"sources"`
	}
	raw, err := os.ReadFile(os.Args[3])
	must(err)
	must(json.Unmarshal(raw, &c))
	proofNode, proofSSHPort, proofSNI, proofSSHPassword = c.NodeID, c.Ports.SSH, c.Runtime.Subject, "sudoku-local-"+c.NodeID
	if mode == "ssh" {
		serveProofSSH(root)
		return
	}
	if mode == "node-init" {
		r := install.NewBootstrapper().InitNode(install.InitNodeConfig{Root: filepath.Join(root, "node"), NodeID: c.NodeID, StateDBPath: filepath.Join(root, "node/var/lib/xui/state.db"), AgentBinary: filepath.Join(root, "xnode-agent"), DryRun: true})
		must(r.Err())
		return
	}
	if mode != "init" {
		panic("init|node-init|ssh")
	}
	// The caller reserved a new run root; no existing DB/key is consumed.
	must(os.MkdirAll(filepath.Join(root, "node/var/lib/xui"), 0700))
	pin := certificates(root)
	writeJSON(filepath.Join(root, "leaf-pin.json"), map[string]any{"sha256": pin, "source": "fresh leaf DER before any exporter call"})
	key := make([]byte, 32)
	if c.SecretKey != "" {
		key, err = base64.StdEncoding.DecodeString(c.SecretKey)
		must(err)
	} else {
		_, err = rand.Read(key)
		must(err)
	}
	codec := credentials.NewSecretCodec(key)
	must(codec.Err())
	write(filepath.Join(root, "secret-key"), []byte(base64.StdEncoding.EncodeToString(key)+"\n"))
	ctx := context.Background()
	cfg := app.ControllerConfig{DatabasePath: filepath.Join(root, "controller.db"), DatabaseBusyTimeout: 5 * time.Second}
	db, err := app.OpenControllerDB(ctx, cfg)
	must(err)
	defer db.Close()
	_, err = app.RunControllerMigrations(ctx, db)
	must(err)
	tx := storecore.NewTransactor(db)
	secret := codec.Value().Encode([]byte(proofSSHPassword))
	must(secret.Err())
	cid := "sudoku-credential-" + c.NodeID
	_, err = storecredentials.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: cid, Name: "Sudoku local proof", Kind: credentials.CredentialKindPassword, Username: "static-proof", EncryptedSecret: secret.Value()})
	must(err)
	_, err = storenodes.NewRepository(db, tx).Create(ctx, nodes.Node{ID: c.NodeID, Alias: c.NodeAlias, Host: "127.0.0.1", SSHPort: c.Ports.SSH, CredentialID: cid})
	must(err)
	cr := storeclients.NewRepository(db, tx)
	_, err = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: c.Client.ID, Name: c.Client.Name, Email: c.Client.Email, VLESSUUID: c.Client.VLESSUUID, HY2Auth: c.Client.HY2Auth, XrayUserStatIdentity: c.Client.XrayUserStatIdentity})
	must(err)
	ids := []string{}
	for _, in := range c.Sources["x"].Inbounds {
		ids = append(ids, in.ID)
	}
	_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: c.NodeID, ClientID: c.Client.ID, InboundIDs: ids, Enabled: true})
	must(err)
	policy := storetraffic.NewRepository(db)
	_, err = policy.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: c.NodeID, QuotaBytes: c.Runtime.Policy.NodeQuota, Mode: c.Runtime.Policy.Mode})
	must(err)
	_, err = policy.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: c.Client.ID, QuotaBytes: c.Runtime.Policy.ClientQuota, Enabled: c.Runtime.Policy.ClientEnabled})
	must(err)
	writeJSON(filepath.Join(root, "controller.json"), map[string]any{"database": map[string]any{"path": cfg.DatabasePath, "busy_timeout": "5s"}, "http": map[string]any{"enabled": true, "bind_address": "127.0.0.1", "port": c.Ports.Controller}, "https": map[string]any{"enabled": false}, "secret_codec": map[string]any{"key_file": filepath.Join(root, "secret-key")}})
}
func certificates(root string) string {
	now := time.Now().UTC()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	must(err)
	ca := &x509.Certificate{SerialNumber: big.NewInt(2209), Subject: pkix.Name{CommonName: "XUI Sudoku proof private CA"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	must(err)
	serverKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	must(err)
	server := &x509.Certificate{SerialNumber: big.NewInt(2210), Subject: pkix.Name{CommonName: proofSNI}, DNSNames: []string{proofSNI}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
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

// This private SSH/SFTP fixture transports the original CLI requests. It does
// not fabricate command responses, observations, applied pointers or Tasks.
type proofSSH struct {
	root string
	mu   sync.Mutex
}

func (s *proofSSH) record(kind, command string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.OpenFile(filepath.Join(s.root, "transport.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	must(err)
	defer f.Close()
	must(json.NewEncoder(f).Encode(map[string]any{"at": time.Now().UTC(), "kind": kind, "command": command}))
}
func serveProofSSH(root string) {
	root, err := filepath.Abs(root)
	must(err)
	_, key, err := ed25519.GenerateKey(rand.Reader)
	must(err)
	signer, err := ssh.NewSignerFromKey(key)
	must(err)
	config := &ssh.ServerConfig{PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
		if meta.User() != "static-proof" || !bytes.Equal(password, []byte(proofSSHPassword)) {
			return nil, errors.New("authentication rejected")
		}
		return nil, nil
	}}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", proofSSHPort))
	must(err)
	defer listener.Close()
	server := &proofSSH{root: root}
	write(filepath.Join(root, "ssh-ready"), []byte("ready"))
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		go func() {
			defer conn.Close()
			_, channels, requests, err := ssh.NewServerConn(conn, config)
			if err != nil {
				return
			}
			go ssh.DiscardRequests(requests)
			for next := range channels {
				if next.ChannelType() != "session" {
					next.Reject(ssh.UnknownChannelType, "session required")
					continue
				}
				ch, requests, err := next.Accept()
				if err != nil {
					continue
				}
				go server.session(ch, requests)
			}
		}()
	}
}
func (s *proofSSH) session(channel ssh.Channel, requests <-chan *ssh.Request) {
	defer channel.Close()
	for request := range requests {
		if request.Type == "subsystem" {
			var p struct{ Name string }
			if ssh.Unmarshal(request.Payload, &p) != nil || p.Name != "sftp" {
				request.Reply(false, nil)
				return
			}
			request.Reply(true, nil)
			server := sftp.NewRequestServer(channel, sftp.Handlers{FilePut: s})
			_ = server.Serve()
			_ = server.Close()
			return
		}
		if request.Type != "exec" {
			request.Reply(false, nil)
			continue
		}
		var payload struct{ Command string }
		if ssh.Unmarshal(request.Payload, &payload) != nil {
			return
		}
		request.Reply(true, nil)
		s.record("exec", payload.Command)
		var args []string
		switch {
		case payload.Command == "mkdir -p -- /var/lib/xui/inbox":
			must(os.MkdirAll(filepath.Join(s.root, "node/var/lib/xui/inbox"), 0700))
		case payload.Command == "xnode snapshot --json":
			args = []string{"snapshot", "--json"}
		case payload.Command == "xnode traffic eligibility apply --json":
			args = []string{"traffic", "eligibility", "apply", "--json"}
		case payload.Command == "xnode traffic policy apply --json":
			args = []string{"traffic", "policy", "apply", "--json"}
		case strings.HasPrefix(payload.Command, "xnode deploy apply --json --bundle '"):
			remote := strings.TrimSuffix(strings.TrimPrefix(payload.Command, "xnode deploy apply --json --bundle '"), "'")
			args = []string{"deploy", "apply", "--json", "--bundle", filepath.Join(s.root, "node", strings.TrimPrefix(remote, "/"))}
		default:
			channel.SendRequest("exit-status", false, []byte{0, 0, 0, 127})
			return
		}
		status := uint32(0)
		if len(args) > 0 {
			command := []string{"-b", filepath.Join(s.root, "node/etc/xui/agent") + ":/etc/xui/agent", "-b", filepath.Join(s.root, "node/etc/systemd/system") + ":/etc/systemd/system", filepath.Join(s.root, "xnode")}
			cmd := exec.Command("proot", append(command, args...)...)
			cmd.Env = os.Environ()
			cmd.Stdin = channel
			cmd.Stdout = channel
			cmd.Stderr = channel.Stderr()
			if err := cmd.Run(); err != nil {
				var exit *exec.ExitError
				if errors.As(err, &exit) {
					status = uint32(exit.ExitCode())
				} else {
					status = 127
				}
			}
		}
		var raw [4]byte
		binary.BigEndian.PutUint32(raw[:], status)
		channel.SendRequest("exit-status", false, raw[:])
		return
	}
}
func (s *proofSSH) Filewrite(request *sftp.Request) (io.WriterAt, error) {
	s.record("upload", request.Filepath)
	return os.OpenFile(filepath.Join(s.root, "node", strings.TrimPrefix(request.Filepath, "/")), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
}
