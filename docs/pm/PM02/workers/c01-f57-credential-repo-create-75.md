# C01-F57 `CredentialRepo.Create` — Worker handoff

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM：PM02 — Node Inventory, Credentials & Repositories
- Worker issue：[#75](https://github.com/wcyws/xui/issues/75)
- PM tracking：[#38](https://github.com/wcyws/xui/issues/38)
- Function：`C01-F57 CredentialRepo.Create(ctx, credential)`，既有 2 points；没有新增 Function、points 或 active call edge
- Baseline：`f5e425e1dbb35d86b6eae3ef0b49e7c21f59a408`
- Branch：`codex/pm02-c01-f57-75`
- PR：[#76](https://github.com/wcyws/xui/pull/76)，OPEN、未合并；`Closes #75`，`Refs #38`

## Scope and public seams

实现严格限制在 `internal/controller/credentials/types.go`、
`internal/controller/store/credentials/**`、
`migrations/controller/credentials/**` 以及本 PM02 Worker/README 文档。
没有修改 PM00 core/app、HTTP、Node、SSH、Client、Draft、Xray、Bundle、
`go.mod` 或 `go.sum`。

Persistence entity：

```go
type SSHCredential struct {
    ID, Name string
    Kind CredentialKind
    Username string
    EncryptedSecret []byte
    CreatedAt, UpdatedAt time.Time
}
```

`CredentialKindPassword` 与 `CredentialKindPrivateKey` 是唯一接受的 kind。
`EncryptedSecret` 只作为 SecretCodec 输出的 opaque ciphertext；Repository
不调用 codec、不 Decode、不持有 plaintext/AuthMaterial。

Repository seam：

```go
type TxRunner interface {
    WithTx(context.Context, func(*sql.Tx) error) error
}

func NewRepository(db *sql.DB, tx TxRunner) *Repository
func (r *Repository) Create(context.Context, credentials.SSHCredential) (credentials.SSHCredential, error)
```

`NewRepository` 只绑定 caller-owned DB 与同一 DB 的 injected runner。Create 对
valid input 恰好调用一次 `WithTx`，callback 只执行一条参数化
`INSERT ... ON CONFLICT(id) DO NOTHING`；`RowsAffected()==0` 映射为
`CodeConflict`，不覆盖旧行。ID/name/username 拒绝 empty、all-whitespace 和
首尾 whitespace，不 trim 改写。Create 在事务调用前取得一次 UTC now，返回与持久化
相同的 RFC3339Nano UTC `CreatedAt`/`UpdatedAt`；输入 entity/bytes 不变，返回 bytes
独立。

Migration seam：

```go
func Definitions() []core.Migration
```

每次返回 fresh slice，唯一 definition 为 version `2001` / name
`create_ssh_credentials`。Domain `CREATE TABLE ssh_credentials` 不带
`IF NOT EXISTS`；schema 与 PM00 `schema_migrations` metadata 在同一 PM00
migration transaction 中提交。没有第二个 metadata table、runner、DB lifecycle、
global registry 或 `init()` registration。

Errors use event `CREDENTIAL_REPO_CREATE` and operation
`storecredentials.Repository.Create`. Invalid input is `CodeInvalid`; nil/typed-nil
dependencies are `CodeUnavailable`; duplicate is `CodeConflict`; context cancellation,
closed DB, begin/callback/commit/insert failures use
`credentials.repo_create_failed` and preserve the underlying cause. Diagnostics are
limited to `event`, `phase`, `credential_id`, and `kind`; no secret/ciphertext/key is
included.

## TDD and verification evidence

RED was committed before production implementation:

- `8e58354 test(pm02): add C01-F57 credential repository RED contract`
- Focused build against the frozen baseline failed because `SSHCredential` and the
  store/migration packages did not yet exist (`undefined: credentials.SSHCredential`
  and `no non-test Go files` for the two new packages).

GREEN implementation:

- `4b8d302 feat(pm02): implement C01-F57 credential create`
- `97f0f1b fix(pm02): close C01-F57 review evidence gaps` — PM review remediation:
  cancellation/deadline is rejected before entity/dependency/transaction work;
  callback INSERT failure uses a completed transaction and preserves
  `sql.ErrTxDone`; commit failure remains post-callback and distinct; the real
  credentials definition is used for schema-drift failure; exact diagnostics and
  injected transaction counts are asserted.
- Real integration path in `repository_test.go`: `OpenControllerDB` → explicit
  `core.NewMigrator(db, credentialmigrations.Definitions())` → same-DB
  `core.NewTransactor(db)` → real `SecretCodec.Encode` → `Create` → close/reopen →
  read-only SQL observation. Tests never SQL-seed a credential or substitute Get.
- Migration tests cover fresh definitions, atomic schema/metadata behavior,
  idempotent rerun, definition conflict, and schema failure. Repository tests cover
  password/private_key, validation before transaction, nil/typed-nil dependencies,
  duplicate preservation, input/return isolation, cancellation/closed DB, controlled
  transaction causes, and no-secret diagnostics.

Fresh gates at the handoff head:

```text
focused repository -count=100       PASS
focused migration -count=100        PASS
focused race                        PASS
gofmt -l (owned Go paths)            empty
git diff --check                     PASS
source audit                         22/22 PASS
source planning hashes               23/23 OK
active catalog                       541 rows / 541 IDs / 1598 points
active edges                         645 rows / 645 unique / 0 missing endpoints
go vet ./...                         PASS
go test -count=1 ./...               PASS
```

Catalog counts remain unchanged because this worker completes the existing
2-point C01-F57 only.

PM review result: Standards/Spec remediation accepted; PR #76 is Ready, OPEN and
unmerged at the reviewed code head `97f0f1b609f51f36affd6fc5404388821afc7ea6`.

## Handoff and remaining work

The Worker has not merged anything and does not claim a Credential/Node product
onboarding closure. C00-F03 composition, C01-F58..F61, C04-F01/C04-F04, Node
endpoint/repository work, SSH transport, and user-visible REST create remain
unfinished. No Reference checkout was needed; the frozen review, GitHub issues,
existing PM00 contracts, and current source were sufficient.
