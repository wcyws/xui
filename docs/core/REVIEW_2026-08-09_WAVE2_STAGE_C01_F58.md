# Wave 2 下一切片复核：C01-F58 CredentialRepo.Get（2026-08-09）

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## Reviewer 输出摘要

- 检查范围：`main@25e40547e0625fd7366967da74ed96823376bee5` 的 canonical Reviewer 文档、最近 C01-F57/C00-F03 Stage Reviews、PM00/PM02/PM03 边界、active catalog、原始合同与真实代码；同时比较 C04-F04、Controller entrypoint、C01-F06、SSH、PM08 Slot/Apply 和 PM05/PM06 seam。
- 结论：唯一选择 PM02 `C01-F58 CredentialRepo.Get(ctx, credentialID)`；现有 entity/table/Create 和 non-empty app migration composition 已提供真实只读起点，且本 Function 直接解除 C04-F02/C04-F04/C04-F08 的 repository blocker。
- PM/Wave 建议：只启动一条 PM02 / 一个 C01-F58 Worker 链；不并行启动 ResolveAuth、NodeRepo、SSH 或其他 PM，完成并复核后再重新选择。
- 接口或路径决定：复用现有 `Repository` 和 `SSHCredential`，单次参数化只读查询；不要求/调用 `TxRunner`，不写、不迁移、不解密、不返回 view/AuthMaterial。
- C04-F04 消歧：原始合同的抽象 `SSHAuth` 在当前架构中由已合并的 `credentials.AuthMaterial` 实现；PM02 ResolveAuth 只解密并构造该内存值，PM03 `C05-F01` 才构建 transport-library signer。无需另开 Reviewer，除非后续 consumer 证明 `AuthMaterial` 不足或要求改变跨 PM ownership。
- Reference 动作：无；本裁决只需 XUI 已冻结的 SQLite、credential 和 PM02/PM03 contract，不需要外部源码。
- 真实阻塞：C01-F58 无启动 blocker；C04-F04、C04-F01、Node entity/endpoint/repository、SSH、真实 Controller process entrypoint仍未完成，禁止产品闭环声明。
- 下一步：Supervisor 在本文合并后创建独立 PM02 Session，由 PM02 创建一个 C01-F58 Worker；本 Reviewer只提交文档 PR后退出。

## 结论

从指定代码基线 `25e40547e0625fd7366967da74ed96823376bee5`（`origin/main` 随后仅增加 Active Reviewer 状态提交 `2fb5f14810e96244ad86f3bf8b7c621e37da0c10`）唯一启动 **PM02 `C01-F58 CredentialRepo.Get(ctx, credentialID)`**。

这是既有 2-point repository Function。它复用已经合并的 `credentials.SSHCredential`、version 2001 `ssh_credentials` schema、`Repository`、C01-F57 Create 和 C00-F03 app migration composition，以最小只读 seam 让三个真实 consumer 能在后续继续：C04-F02 UpdateCredential、C04-F04 ResolveAuth、C04-F08 GetCredential。

本切片不实现上述 consumer，不调用 SecretCodec，不构造 `AuthMaterial`/masked view，不启动 SSH，不创建 Node 或 Controller entrypoint。`C01-F58` 已包含在 catalog 中，完成后仍保持 **541 Functions / 1598 points / 645 active edges**。

## 现场基线与精确证据

- 环境为 Linux 隔离工作树 `/root/.codex/worktrees/stage-review-wave2-next-4/xui`、分支 `reviewer/wave2-next-slice-4`；intake 时 `HEAD` 精确为指定 `25e40547e0625fd7366967da74ed96823376bee5`，工作树干净且与 `/work/xui` 主树隔离。随后 fast-forward 吸收 `origin/main@2fb5f14` 的单行 Active Reviewer 状态，不改变代码/catalog事实。
- C01-F57 已真实提供 `credentials.SSHCredential`、`CredentialKindPassword/PrivateKey`、opaque `EncryptedSecret`、UTC timestamps，以及 `store/credentials.Repository.Create`。Create 使用同一 caller-owned DB 和 injected C01-F02 TxRunner；Get 只需其中的 DB，不应为只读查询制造 transaction。
- version 2001 `create_ssh_credentials` 已创建固定七列 table，C00-F03 已在 app composition root 显式聚合该 non-empty provider。真实测试链可以从 `OpenControllerDB -> RunControllerMigrations -> SecretCodec.Encode -> Create` 建立合法行，不需要 SQL seed、fake provider 或第二套 migration。
- C01-F58 active owner 是 PM02、implementation owner 是 Worker、2 points；direct callers 精确为 C04-F02/C04-F04/C04-F08，且无 direct callee。active ownership/call catalog 已保存这些既有边，不需要新增 edge。
- `cmd/xpanel-controller`、`internal/controller/nodes`、`internal/controller/sshtransport`、Slot state 和 PM06 compiler package仍不存在；`internal/xraymodel/ir` 只有 C11-F01/F02/F03/F05，不能把孤立候选误报成端到端 provider。
- fresh source audit、hash、catalog、vet 和全量测试证据见本文 Acceptance 与最终交接；外部 Reference 对本地 repository read contract无增量价值。

## 候选矩阵

| 候选 | 已有真实 provider | 当前缺口 / 价值 | 裁决 |
|---|---|---|---|
| PM02 `C01-F58 CredentialRepo.Get` | SSHCredential/table/Create、Open DB、C00-F03 composition | 单 Function 即可完成真实 reopen read；直接扇出 C04-F02/F04/F08 | **唯一选择** |
| PM02 `C04-F04 ResolveAuth` | SecretCodec.Decode、AuthMaterial、Create | direct callee C01-F58 尚缺；先做会迫使 fake/map/SQL直读。输出合同虽需消歧，但不阻塞先落 Get | 阻塞于 C01-F58 |
| PM00 `C00-F01` / real entrypoint | Open DB、C00-F03 | C00-F01 只有 config read，真实启动还缺 C00-F04 deps、C00-F05 的 router/polling、服务生命周期；单独做不能形成 process entrypoint integration | 暂缓 |
| PM00 `C00-F04/F05` | DB/migration seams、HTTP common | SSH、Compiler、TaskRunner、完整 router、polling和 Controller type仍缺；会吞并多个未冻结 provider | 阻塞 |
| PM02 `C01-F06 NodeRepo.Create` | Controller DB core、credential persistence | Node entity/endpoint、nodes migration、credential FK/delete policy 与 SQLite FK enforcement 均未冻结 | 暂缓 |
| PM03 `C05-F01/C05-F02` | 内存 `AuthMaterial` | Node endpoint、C01-F58/C04-F04、连接 ownership尚缺；只能手工注入 auth，不闭合产品路径 | 暂缓 |
| PM08 `N03-F06` / `N08-F03..F08` | Node DB core、Bundle v1、N08-F01/F02、production node.id | Slot schema/initial pair/single-active、staging container、policy、record/retention/IPC providers分别缺失 | 阻塞，不能机械续号 |
| PM05 C12/C13 builder / PM06 `C14-F01` | Neutral IR基础、固定 Xray-core | C11-F04仍缺多个真实 builder；孤立 transport factory没有完整 IR/compiler consumer并可能形成第二模型 | 可研究但不选 |
| PM04/PM17 repository leaf | Controller Store core | 可各自建立新领域 schema，但不如消费已经存在且有三个 consumer 的 credential read provider直接 | 不选，不跨 PM 并行 |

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
9. fresh focused `go test -count=100`、focused race、`gofmt -l`、`git diff --check`、source audit **22/22**、source manifest **23/23 hashes**、active catalog **541/1598/645/endpoints**、允许/禁止路径、`go vet ./...` 与 `go test -count=1 ./...` 全部通过。
10. PM/PR交接明确只完成 C01-F58。C04-F04 ResolveAuth、C04-F02/F08、C04-F01、Node endpoint/repository、SSH、真实 Controller entrypoint和用户可见 REST仍未完成。

## 后续 gate

C01-F58 合入后也不自动延号。新的 Stage Reviewer应基于真实 main重新比较：

1. PM02 C04-F04 是否可按本文 `AuthMaterial` contract直接实现，并为 PM03 C05-F02/C05-F01提供真实 resolver；
2. C04-F08是否应先配合 C04-F05形成首个 masked credential read service；
3. C04-F01 的 ID generator和 masked output/view是否已有 provider；
4. C01-F06 NodeRepo的 endpoint、schema、credential FK/delete policy与 SQLite FK enforcement是否已能冻结；
5. PM00真实 process entrypoint或 PM08/PM05/PM06 provider图是否出现更高价值的单 Function。

本 Reviewer停止于文档合同和裁决，不启动 PM/Worker、不实现产品代码、不合并 PR。

## Stage findings

- 产品/ownership blocker：**0**；C01-F58可按上述边界启动。
- Important 合同歧义：原始 C04-F04 `SSHAuth/signer` 与当前已合并 `AuthMaterial` handoff措辞不同；本文已裁决为当前 `AuthMaterial` 输出、PM03 transport边界构造 signer，不需另开 Reviewer。
- Remaining gates：真实 Controller process entrypoint、Node entity/endpoint/repository、ResolveAuth、SSH和用户可见 REST均不存在；C01-F58只是 credential persistence read provider。
