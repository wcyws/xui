# Wave 2 下一切片复核：C01-F57 CredentialRepo.Create（2026-08-09）

## 结论

从精确基线 `5abd92e36113ed550d5b00d34d028c0841e7410f` 唯一启动 **PM02 `C01-F57 CredentialRepo.Create(ctx, credential)`**。PM02 创建一个 Worker，只完成这个既有 2-point Function，以及让它能够在真实 Controller SQLite 上运行所不可分离的 `SSHCredential` persistence entity 和 credentials 领域 migration provider。

这不是机械延续 N08 编号，也不是把 migration 伪装成第二个 Function。当前 N08-F03..F08 分别缺 staging/container、PM10 policy state、Slot lifecycle、deployment record/IPC 等 provider；相反，C01-F57 已有 PM00 DB/migration/transaction core 和 PM02 SecretCodec，能够落下第一个真实 Controller 领域 migration，直接解除 C04-F01 的 repository blocker，并为后续 C01-F58 -> C04-F04 -> PM03 SSH auth 链建立真实持久化起点。


## 唯一 Function、owner 与最小内聚边界

- Function：`C01-F57 CredentialRepo.Create(ctx, credential)`，既有 2 points。
- PM/interface owner：**PM02**；implementation owner：**Worker**；active Worker unit：`C01-F57`。
- supporting entity、table definition 和 migration export 是本 Function 在真实 SQLite 上可编译、可执行、可重开验证的必要组成，不是新的 catalog Function，也不实现 C01-F58/F59/F60/F61 或 C04-F01。
- migration/schema 和 Repository 都由 PM02 credentials vertical slice 唯一落盘；PM00 只提供 runner/transaction core。未来 C00-F03 在 app composition root 显式汇总 domain definitions，领域包不得 `init()` 自注册。

## 冻结 entity 与 ciphertext boundary

PM02 在 `internal/controller/credentials` 增加唯一 persistence entity：

```go
type CredentialKind string

const (
    CredentialKindPassword   CredentialKind = "password"
    CredentialKindPrivateKey CredentialKind = "private_key"
)

type SSHCredential struct {
    ID              string
    Name            string
    Kind            CredentialKind
    Username        string
    EncryptedSecret []byte
    CreatedAt       time.Time
    UpdatedAt       time.Time
}
```

- `ID` 由调用方提供并逐字节保存；本 Function 不生成 UUID。拒绝空值、全空白或首尾空白，不 trim 后改写。
- `Name`、`Username` 同样非空且不得靠 trim 改值；`Kind` 仅接受上述两个 P0 值。
- `EncryptedSecret` 是 `SecretCodec.Encode` 的 opaque non-empty output。Repository 不识别 codec version、不 Encode/Decode、不构造 signer/AuthMaterial，也不接收 plaintext 字段。
- Create 不信任或保留调用方 timestamps；Repository 在事务前取得一次 UTC `now`，返回副本的 `CreatedAt`/`UpdatedAt` 均设为该 exact instant，并以 RFC3339Nano UTC 文本持久化。调用方 input 和其 byte slice不得被修改；返回的 `EncryptedSecret` 不与 input backing array共享。
- 不在本切片增加 mask/view/DTO、key management、credential rotation、Node foreign key或 SSH endpoint。

## 冻结 schema 与 migration provider

`migrations/controller/credentials` 导出一个 fresh slice：

```go
func Definitions() []core.Migration
```

本切片唯一 definition 固定为 version `2001`、name `create_ssh_credentials`。`2001` 只冻结本条全局 Controller migration ID，不建立可变 registry，也不预先占用整套编号治理。它创建：

```sql
CREATE TABLE ssh_credentials (
    id               TEXT PRIMARY KEY,
    name             TEXT NOT NULL,
    kind             TEXT NOT NULL CHECK (kind IN ('password', 'private_key')),
    username         TEXT NOT NULL,
    encrypted_secret BLOB NOT NULL CHECK (length(encrypted_secret) > 0),
    created_at       TEXT NOT NULL,
    updated_at       TEXT NOT NULL
)
```

- SQL 不创建第二个 `schema_migrations`，不 open/close DB，不调用 runner，不 seed credential，不使用 `IF NOT EXISTS` 掩盖 metadata/schema漂移。
- `Definitions()` 每次返回独立 slice；无 package `init()`、全局 mutable registry或 PM00 core 反向 import。
- migration provider与 C01-F57 同一任务不可拆：没有表时 Create 无法真实运行；只建表而无 Function 又只会留下不可消费 schema。它不增加 Function计数。
- 本 Worker 的 integration test显式执行 `core.NewMigrator(db, credentialmigrations.Definitions()).Migrate(ctx)`。**不得实现 C00-F03**；该 app composition seam在本切片后才首次拥有非空 provider，可由下一轮重新裁决。

## Repository API、输入输出与 transaction ownership

`internal/controller/store/credentials` 冻结最小 seam：

```go
type TxRunner interface {
    WithTx(context.Context, func(*sql.Tx) error) error
}

type Repository struct { /* caller-owned DB and TxRunner */ }

func NewRepository(db *sql.DB, tx TxRunner) *Repository
func (r *Repository) Create(ctx context.Context, credential credentials.SSHCredential) (credentials.SSHCredential, error)
```

- constructor 只绑定 caller-owned DB/runner；不 open、migrate、Health、close 或创建默认 transactor。app/PM composition 必须显式传入同一 DB上的 `core.NewTransactor(db)`。nil 和 interface 内的 typed-nil runner都必须安全识别为 unavailable，不得穿透后 panic；只允许包内一个最小 nil-like helper，不建立通用 DI/reflection framework。
- Create 在任何写入前校验 context、repository/DB/runner 和 entity；只调用一次 C01-F02 `WithTx`，在该 callback 内执行一条参数化 `INSERT ... ON CONFLICT(id) DO NOTHING`，以 `RowsAffected()==0` 稳定映射 duplicate-ID conflict。不得自行 `Begin/Commit/Rollback`、重试、先查再插或使用 `DO UPDATE`；该 conflict clause 只拒绝覆盖，不是 update/upsert语义。
- C01-F02 是 STATUS 冻结的 repository implementation infrastructure seam（`docs/core/STATUS.md:75-78`），不把原始 C01-F57 的 catalog product call从 leaf改写为新 active edge；因此 active edge仍为645。
- 成功返回字段与已提交行一致；byte slice独立。失败不返回“半成功”entity。
- duplicate `id` 稳定映射为 `errors.CodeConflict`，不得覆盖旧 row；Create **不是** upsert/replay-idempotent。migration重跑是 no-op；Create重放同一 ID仍是 conflict。
- context cancellation、validation、begin/callback/commit failure均不留下新 row；已有同 ID row不变。Repository 不拥有 DB close。

## Errors、diagnostics、idempotency 与副作用

- event：`CREDENTIAL_REPO_CREATE`；operation：`storecredentials.Repository.Create`。
- nil context或 invalid entity：`errors.CodeInvalid`；nil repository、nil/typed-nil DB或 runner：`errors.CodeUnavailable`；duplicate ID：`errors.CodeConflict`；canceled context、closed DB、begin/callback/commit以及其他 INSERT/transaction failure统一为 `credentials.repo_create_failed` 并保留 cause。Repository不得解析 driver error string来猜 closed/duplicate类别，也不修改 PM00 core以制造新分类。
- 所有底层 DB/context/transaction cause保持 `errors.Is/errors.As` 可见。context只可带 `event`、`phase`、`credential_id`、`kind`；任何 error/log不得包含 `EncryptedSecret`、plaintext、codec key、整份 entity或可重建认证材料。
- 唯一写副作用是一行 `ssh_credentials` insert及 transaction log；不得写 Node、Draft、Client、task或连接池状态，不触发 SSH，不清连接，不生成/解密 secret。

## 允许与禁止路径

允许产品路径：

- `internal/controller/credentials/types.go` 及其最小测试，只用于上述 entity/kind；现有 codec/AuthMaterial 行为不得改变；
- `internal/controller/store/credentials/**`；
- `migrations/controller/credentials/**`；
- PM02 Worker note和 `docs/pm/PM02/README.md` 状态。

禁止：

- `internal/controller/app/**`、`internal/controller/store/core/**`、`migrations/controller/core/**`、`cmd/xpanel-controller/**`；
- `internal/controller/nodes/**`、`migrations/controller/nodes/**`、PM03 SSH、PM04 Client、PM17 Draft、Node/Slot/Xray/Bundle；
- C00-F03、C01-F06..F10、C01-F58..F61、C04-F01/F02/F04/F05/F08/F09、HTTP route；
- `go.mod/go.sum`、global registry、`init()` registration、第二套 migration/transaction/DB lifecycle；
- plaintext column/field、Repository codec调用、SQL seed/fake registry/stub composition。

## Acceptance

1. TDD RED证明 entity/store/migration seam缺失；GREEN 使用真实 `OpenControllerDB`、显式非空 `Definitions()`、`core.NewMigrator` 和 `core.NewTransactor` 完成 Create。
2. migration首次只增加 `schema_migrations` 与 `ssh_credentials`，metadata精确记录 `(2001, create_ssh_credentials)`；同 definitions重跑 no-op；定义冲突或 schema失败由 PM00 runner原样分类且不留下版本记录。
3. 使用真实 SecretCodec Encode得到 stored bytes，再以 C01-F57 Create；关闭并重开 DB 后直接只读检查所有字段与 ciphertext exact 持久化、timestamps为同一 UTC instant。测试 SQL只作观察，不 seed数据，也不冒充 C01-F58。
4. password/private_key均成功；invalid ID/name/kind/username/empty ciphertext在 transaction前失败且零 row。nil与typed-nil runner安全返回 unavailable、不 panic且不启动 transaction。输入 entity和 byte slice不变，返回 bytes独立。
5. duplicate ID由单条 INSERT 的 no-op conflict结果稳定返回 `CodeConflict` 并保持原 row exact不变；取消、closed DB、forced callback/commit failure统一返回 `credentials.repo_create_failed`、保留 cause且无部分 row。Repository恰好消费一次 injected TxRunner，不自行管理 transaction，也不依据 SQLite error text分类。
6. 断言错误和日志不包含 plaintext、ciphertext、key或完整 entity；不为了此项扩张安全框架。
8. PM/PR交接明确只完成 C01-F57；C00-F03、C01-F58、C04-F01/C04-F04、Node endpoint、SSH和用户可见 REST create仍未完成。不得因 migration/provider落地声称 Credential或Node onboarding闭环。
