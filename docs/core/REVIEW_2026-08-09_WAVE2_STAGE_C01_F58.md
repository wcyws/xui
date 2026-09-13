# Wave 2 下一切片复核：C01-F58 CredentialRepo.Get（2026-08-09）

## 结论

从指定代码基线 `25e40547e0625fd7366967da74ed96823376bee5`（`origin/main` 随后仅增加 Active Reviewer 状态提交 `2fb5f14810e96244ad86f3bf8b7c621e37da0c10`）唯一启动 **PM02 `C01-F58 CredentialRepo.Get(ctx, credentialID)`**。

这是既有 2-point repository Function。它复用已经合并的 `credentials.SSHCredential`、version 2001 `ssh_credentials` schema、`Repository`、C01-F57 Create 和 C00-F03 app migration composition，以最小只读 seam 让三个真实 consumer 能在后续继续：C04-F02 UpdateCredential、C04-F04 ResolveAuth、C04-F08 GetCredential。


## 唯一 Function、owner 与冻结 API

- Function：`C01-F58 CredentialRepo.Get(ctx, credentialID)`，既有 2 points。
- PM/interface owner：**PM02**；implementation owner：**Worker**；active Worker unit只有 `C01-F58`。
- 路径：复用 `internal/controller/store/credentials/repository.go`（可按清晰性拆同包文件）和 focused tests；不改 entity/schema/codec/core/app。
- 冻结 public seam：

```go
func (r *Repository) Get(
    ctx context.Context,
    credentialID string,
) (credentials.SSHCredential, error)
```

- `Repository` 继续由 `NewRepository(db, tx)` 构造，但 Get **只消费 `r.db`**。`tx` 可为 nil/typed-nil且不得被检查或调用；不新增 read runner、repository interface、constructor重载或 DI framework。
- `credentialID` 必须非空、非全空白且无首尾空白；exact 使用，不 trim/normalize。nil context或 invalid ID 在任何 query 前失败。
- 正常路径恰好一次参数化 `QueryRowContext`，固定读取 `id, name, kind, username, encrypted_secret, created_at, updated_at FROM ssh_credentials WHERE id = ?`。不得 `SELECT *`、先 count、重试、锁表、Begin/Commit/Rollback或读取其他表。
- 返回 entity字段与该行一致；`EncryptedSecret` 仍是 opaque ciphertext，Get 不识别 codec version、不 Decode、不 Mask、不构造 signer/AuthMaterial。返回 bytes必须独立，调用方修改后不得改变 DB 或后续 Get结果。
- `created_at`/`updated_at` 必须分别以 `time.RFC3339Nano` 解析为 `time.Time`，返回值统一为 UTC instant；不得把 parse失败静默改成 zero time、保留 raw string或用当前时间修补。

## Not found、错误与诊断

- event：`CREDENTIAL_REPO_GET`；operation：`storecredentials.Repository.Get`。
- nil context或 invalid credential ID：`errors.CodeInvalid`，phase分别为 `context` / `credential_id`；零 query。
- nil repository或 nil/typed-nil DB：`errors.CodeUnavailable`，phase `dependencies`。Get不依赖 TxRunner，因此 nil tx不是 unavailable。
- pre-canceled context以及 query/scan/closed DB失败：稳定 code `credentials.repo_get_failed`，保留 `context.Canceled`、`context.DeadlineExceeded`或具体 SQLite cause；phase使用 `context`或`query`。
- `sql.ErrNoRows` 单独映射为 `errors.CodeNotFound`，phase `lookup`，并保留 `sql.ErrNoRows` cause，使 caller可同时按稳定 domain code与底层 sentinel判断。不得用 error text或预查询分类 not found。
- `created_at`/`updated_at` 解析失败：`credentials.repo_get_failed`，phase精确为 `parse_created_at` / `parse_updated_at`，保留 parse cause，返回 zero entity。
- structured diagnostics/log只携带 `event`、`phase`、`credential_id`；不得主动加入 ciphertext、plaintext、codec key、name、username、timestamp原文或完整 entity。timestamp parse failure必须保留标准 `*time.ParseError` cause供 `errors.As`，因此其 `Error()` 自带的非 secret原始 Value可随 cause chain出现；不得为隐藏它丢弃或 sanitize cause。成功可发一次 safe debug event，但不得打印 entity。
- 所有失败返回 zero `SSHCredential`；不得泄漏已部分 Scan/parse的 entity。

## 只读、副作用与隔离

- Get无 transaction、无 DB write、无 migration、无 Health/open/close、无 timestamp生成、无 cache、无 task、无 SSH或连接池副作用。
- Get不得修改 Repository、caller输入或已返回对象以外的状态；多次读取同一行结果稳定，仅 byte slices各自独立。
- no-write权威证据是 Get前后的 schema metadata、row count与row exact snapshots全部不变。`PRAGMA query_only = ON` 只能作为辅助证据；若使用，测试必须把 `*sql.DB` 固定为单物理连接（例如 `SetMaxOpenConns(1)` 并确保 pragma执行与 Get复用该连接），不得把连接池上未固定连接的 pragma误报为证明。该 pragma不进入产品实现。
- test-only malformed timestamp fixture只能在真实 Create之后窄化破坏一个 timestamp列以证明 parse error；不得用 raw INSERT/SQL seed冒充 Create provider，不得把 fixture helper放进产品代码。

## C04-F04 输出合同消歧

原始 v2.0 将 C04-F04 logical output写为抽象 `SSHAuth`，并写有“构建 password/key signer”。后续已合并的 PM02/PM03 architecture handoff已具体冻结：

```go
type AuthMaterial struct {
    Username   string
    Password   []byte
    PrivateKey []byte
}
```

后续 C04-F04 必须采用当前 `credentials.AuthMaterial` 作为 public output：读取 C01-F58 entity，调用现有 SecretCodec.Decode，并依据 `CredentialKind` 恰好填充 Password或PrivateKey之一。它不把 ciphertext、repository或persistence metadata带到 PM03，也不在 PM02 import SSH library或构造 transport-native signer。PM03 C05-F01在 transport-owned边界把 `AuthMaterial` 转为库原生 password/key signer。

这是对原始抽象名称的当前架构实现解释，不改变 Function ID、points、active calls或 ownership，**不需要再开一个 Reviewer纠偏**。若实现时发现 PM03 library必须改变字段/所有权或 `AuthMaterial` 无法表达 P0 password/private-key auth，PM02停止 C04-F04并把具体 incompatibility上报 Supervisor，再由新 Reviewer处理；不得静默改回跨 PM signer type。

本段只冻结后续消费方向；本 C01-F58 Worker禁止实现 ResolveAuth、调用 Decode或返回 AuthMaterial。

## 允许与禁止路径

允许产品路径：

- `internal/controller/store/credentials/**`，只实现 C01-F58及 focused/integration tests；
- PM02 Worker note与 `docs/pm/PM02/README.md` 状态，由后续 PM/Worker维护。

禁止：

- 修改 `internal/controller/credentials` entity/codec/AuthMaterial、`migrations/controller/credentials`、PM00 core/app、`cmd/xpanel-controller`或 `go.mod/go.sum`；
- Node、SSH、Client、Draft、Xray、Slot、Bundle、HTTP paths；
- C01-F59..F61、C04-F01/F02/F04/F05/F08/F09、C01-F06..F10；
- SQL seed/fake repository、in-memory map、decrypt/mask/signer、transaction、write/cache、第二套 DB/migration lifecycle或通用 abstraction。

## Acceptance

1. TDD RED证明 `Repository.Get` 不存在；GREEN只在现有 store credentials包实现上述 public seam。
2. 真实 success integration执行 `OpenControllerDB -> RunControllerMigrations -> SecretCodec.Encode -> core.NewTransactor -> C01-F57 Create -> close/reopen -> NewRepository(reopened, nil) -> C01-F58 Get`。不得 raw INSERT/seed/fake Create；返回七字段与 committed entity一致，timestamps解析为相同 UTC instants。
3. Get在 nil TxRunner下成功；前后 metadata、schema、row count/内容 exact snapshots保持不变，这是 no-write权威证据。若增加 SQLite `query_only` 辅助测试，必须固定单物理连接；instrumented runner若存在保持零调用，证明 no tx。
4. 输入 ID exact查询且不修改；空、全空白、首尾空白在 query前返回 invalid。missing ID返回 CodeNotFound并 `errors.Is(sql.ErrNoRows)`；不得先查再分类。
5. 返回 ciphertext bytes不与任何可观察的内部/前次返回共享：修改第一次返回 bytes后，第二次 Get与重开 DB仍返回原 ciphertext；Get不解密、不验证codec、不泄漏材料。
6. valid RFC3339Nano timestamps被解析并返回 UTC；test-only在真实 Create后破坏单个 timestamp列时精确返回对应 parse phase、保留 cause、zero entity，且 Get本身无写。不得用 SQL seed建立成功路径。
7. pre-cancel、nil context、nil/typed-nil DB、closed DB与 query/scan failure按本文分类；底层 cause保持 `errors.Is/errors.As`可见，失败均返回 zero entity。
8. error/log断言不包含 ciphertext、plaintext、codec key、name、username或完整 entity，structured Context/log不主动加入 timestamp原文；parse failure仍保留可 `errors.As` 的 `*time.ParseError`及其标准文本，不扩张成 sanitize/security framework。
10. PM/PR交接明确只完成 C01-F58。C04-F04 ResolveAuth、C04-F02/F08、C04-F01、Node endpoint/repository、SSH、真实 Controller entrypoint和用户可见 REST仍未完成。
