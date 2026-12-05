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
		if input.NodeID != "" && existing != input.NodeID {
			return derrors.New(derrors.CodeConflict, "选定节点的地址已变化，请重新打开连接资料。")
		}
		if existing != "" {
			var removed bool
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM removed_node_registrations WHERE node_id=?)", existing).Scan(&removed); err != nil {
				return err
			}
			var id, status, phase string
			var payload []byte
			err := tx.QueryRowContext(ctx, "SELECT id,status,phase,payload FROM tasks WHERE node_id=? AND kind=? ORDER BY created_at DESC,id DESC LIMIT 1", existing, bootstrap.OnboardingKind).Scan(&id, &status, &phase, &payload)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if !removed && input.NodeID == "" {
				if id == "" {
					return derrors.New(derrors.CodeConflict, "此地址已登记，请从清单打开该节点的连接资料。")
				}
				return &bootstrap.ExistingOnboarding{TaskID: id}
			}
			if input.NodeID != "" && (removed || id != input.AfterTask) {
				return derrors.New(derrors.CodeConflict, "登记或接入任务已变化，请重新读取原节点。")
			}
			if id != "" {
				var prior bootstrap.OnboardingResult
				if err := json.Unmarshal(payload, &prior); err != nil {
					return err
				}
				if status != "failed" || (phase != "password_login" && phase != "key_login") || prior.InitialLogin != "failed" || prior.Management != "pending" || prior.Trust != nil {
					return derrors.New(derrors.CodeConflict, "请从原节点核对接入结果与主机信任。")
				}
			}
			managed, err := managementEvidence(ctx, tx, existing)
			if err != nil {
				return err
			}
			if managed {
				return derrors.New(derrors.CodeConflict, "此节点已有管理记录，请回到节点工作区。")
			}
			if removed {
				if _, err := tx.ExecContext(ctx, "DELETE FROM removed_node_registrations WHERE node_id=?", existing); err != nil {
					return err
				}
			}
		}

		bound := onboardingTx{tx}
		credentialID, parsed, err := a.managementKey(ctx, tx, input)
		if err != nil {
			return err
		}
		publicKey = ssh.MarshalAuthorizedKey(parsed)
		repo := storenodes.NewRepository(a.db, bound)
		if existing == "" {
			node, err = nodes.NewNodeCreator(repo).CreateNode(ctx,
				nodes.CreateNodeInput{Alias: input.Alias, Host: ip.String(), Port: input.Port, Credential: credentialID})
		} else {
			node, err = repo.GetTx(ctx, tx, existing)
			if err != nil {
				return err
			}
			node.CredentialID = credentialID
			node.Alias = input.Alias
			node, err = repo.Update(ctx, node)
		}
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

// Read only durable reports produced by this node's management chain.
func managementEvidence(ctx context.Context, reader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, id string) (bool, error) {
	var managed bool
	err := reader.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM node_observations WHERE node_id=?1)
      OR EXISTS(SELECT 1 FROM node_snapshots WHERE node_id=?1 AND state IN ('ready','not_ready'))
      OR EXISTS(SELECT 1 FROM tasks WHERE node_id=?1 AND
        ((kind='node.bootstrap' AND status='success' AND json_extract(payload,'$.outcome')='managed'
           AND json_extract(payload,'$.receipt.node_id')=?1 AND json_extract(payload,'$.receipt.outcome')='managed')
        OR (kind IN ('node.onboard','node.onboard.download-recovery') AND json_extract(payload,'$.management')='managed'
           AND json_extract(payload,'$.bootstrap.receipt.node_id')=?1 AND json_extract(payload,'$.bootstrap.receipt.outcome')='managed')))`, id).Scan(&managed)
	return managed, err
}

func (a onboardingAdmission) ManagedWorkspace(ctx context.Context, id string) (bool, error) {
	return managementEvidence(ctx, a.db, id)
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
