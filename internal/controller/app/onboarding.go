package app

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	"github.com/wcyws/xui/internal/controller/tasks"
	"golang.org/x/crypto/ssh"
)

// Reuse the standalone writers on one caller-owned SQLite transaction,
// following store/relay's suppliedTx adapter.
type onboardingTx struct{ tx *sql.Tx }

func (t onboardingTx) WithTx(_ context.Context, write func(*sql.Tx) error) error { return write(t.tx) }

type onboardingAdmission struct {
	db    *sql.DB
	codec credentials.SecretCodec
}

func (a onboardingAdmission) Admit(ctx context.Context, ip netip.Addr, input bootstrap.OnboardingRequest) (node nodes.Node, task contracttask.Task, publicKey []byte, err error) {
	err = storecore.NewTransactor(a.db).WithTx(ctx, func(tx *sql.Tx) error {
		existing, err := onboardingTarget(ctx, tx, ip.String(), input.Port)
		if err != nil {
			return err
		}
		if existing != "" {
			var id string
			err := tx.QueryRowContext(ctx, "SELECT id FROM tasks WHERE node_id = ? AND kind = ? ORDER BY created_at DESC LIMIT 1", existing, bootstrap.OnboardingKind).Scan(&id)
			if errors.Is(err, sql.ErrNoRows) {
				return derrors.New(derrors.CodeConflict, "该目标已有节点 "+existing+"，请从节点列表管理该节点并核对 SSH 主机信任。")
			}
			if err != nil {
				return err
			}
			return &bootstrap.ExistingOnboarding{TaskID: id}
		}

		bound := onboardingTx{tx}
		credentialID, parsed, err := a.managementKey(ctx, tx, input)
		if err != nil {
			return err
		}
		publicKey = ssh.MarshalAuthorizedKey(parsed)
		node, err = nodes.NewNodeCreator(storenodes.NewRepository(a.db, bound)).CreateNode(ctx,
			nodes.CreateNodeInput{Alias: input.Alias, Host: ip.String(), Port: input.Port, Credential: credentialID})
		if err != nil {
			return err
		}
		result := bootstrap.NewOnboardingResult()
		if input.PrivateKey != "" || input.CredentialID != "" {
			result.LoginMethod = "publickey"
		}
		result.OriginalKey = &bootstrap.OnboardingKey{CredentialID: credentialID, Fingerprint: ssh.FingerprintSHA256(parsed)}
		payload, err := json.Marshal(result)
		if err != nil {
			return err
		}
		task, err = tasks.NewTaskCreator(storetasks.NewRepository(a.db, bound)).CreateTask(ctx, bootstrap.OnboardingKind, &node.ID, payload)
		return err
	})
	return
}

// Bind the selected private key and its public fingerprint to the Node and Task
// in the same admission transaction. A saved credential retains its original ID.
func (a onboardingAdmission) managementKey(ctx context.Context, tx *sql.Tx, input bootstrap.OnboardingRequest) (string, ssh.PublicKey, error) {
	var encoded []byte
	switch {
	case input.CredentialID != "":
		var kind, user string
		var sealed []byte
		err := tx.QueryRowContext(ctx, "SELECT kind, username, encrypted_secret FROM ssh_credentials WHERE id = ?", input.CredentialID).Scan(&kind, &user, &sealed)
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil, derrors.ErrNotFound
		}
		if err != nil {
			return "", nil, err
		}
		if kind != string(credentials.CredentialKindPrivateKey) || user != "root" {
			return "", nil, derrors.New(derrors.CodeInvalid, "请选择 root 的 SSH 私钥凭据。")
		}
		decoded := a.codec.Decode(sealed)
		if decoded.IsErr() {
			return "", nil, decoded.Err()
		}
		encoded = decoded.Value()
	case input.PrivateKey != "":
		encoded = []byte(input.PrivateKey)
	default:
		_, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return "", nil, err
		}
		defer clear(priv)
		block, err := ssh.MarshalPrivateKey(priv, "")
		if err != nil {
			return "", nil, err
		}
		defer clear(block.Bytes)
		encoded = pem.EncodeToMemory(block)
	}
	defer clear(encoded)
	signer, err := ssh.ParsePrivateKey(encoded)
	if err != nil {
		return "", nil, derrors.New(derrors.CodeInvalid, "需要可用于 SSH 认证的未加密私钥。")
	}
	if input.CredentialID != "" {
		return input.CredentialID, signer.PublicKey(), nil
	}
	creator := credentials.NewCredentialCreator(storecredentials.NewRepository(a.db, onboardingTx{tx}), a.codec)
	credential, err := creator.CreateCredential(ctx, credentials.CreateCredentialInput{
		Name: "节点 " + input.Alias, Type: credentials.CredentialKindPrivateKey, Username: "root", Secret: encoded,
	})
	return credential.ID, signer.PublicKey(), err
}

func (a onboardingAdmission) CheckRecoveryTarget(ctx context.Context, node nodes.Node) error {
	id, err := onboardingTarget(ctx, a.db, node.Host, node.SSHPort)
	if err != nil {
		return err
	}
	if id != node.ID {
		return derrors.New(derrors.CodeConflict, "目标端点与原节点不匹配。")
	}
	return nil
}

// Compare the original trust endpoint as well as the current Node endpoint.
// A Node whose address was edited must keep ownership of its pending trust.
func onboardingTarget(ctx context.Context, reader interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, targetHost string, targetPort int) (string, error) {
	rows, err := reader.QueryContext(ctx, "SELECT n.id, n.host, n.ssh_port, COALESCE(t.endpoint, ''), COALESCE(t.trust_version, 0), COALESCE(t.confirmed, 0) FROM nodes n LEFT JOIN node_ssh_host_keys t ON t.node_id = n.id")
	if err != nil {
		return "", err
	}
	defer rows.Close()
	targetIP, ipErr := netip.ParseAddr(strings.Trim(targetHost, "[]"))
	portText := strconv.Itoa(targetPort)
	matches := func(host string) bool {
		if ipErr != nil {
			return strings.EqualFold(host, targetHost)
		}
		other, err := netip.ParseAddr(strings.Trim(host, "[]"))
		return err == nil && other.Unmap() == targetIP.Unmap()
	}
	var found string
	for rows.Next() {
		var id, host, trusted string
		var port, version int
		var confirmed bool
		if err := rows.Scan(&id, &host, &port, &trusted, &version, &confirmed); err != nil {
			return "", err
		}
		savedHost, savedPort, _ := net.SplitHostPort(trusted)
		if !(port == targetPort && matches(host)) && !(savedPort == portText && matches(savedHost)) {
			continue
		}
		if found != "" {
			return "", derrors.New(derrors.CodeConflict, "目标地址匹配多个节点，请核对节点 "+found+" 和 "+id+" 的原身份。")
		}
		if port != targetPort || !matches(host) || (version > 0 && (!confirmed || savedPort != portText || !matches(savedHost))) {
			return "", derrors.New(derrors.CodeConflict, fmt.Sprintf("节点 %s 的原 SSH 信任版本 %d 需要核对，请从该节点测试 SSH 并确认指纹。", id, version))
		}
		found = id
	}
	return found, rows.Err()
}
