# Wave 2 下一切片复核：C04-F04 ResolveAuth（2026-08-09）

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## Reviewer 输出摘要

- 检查范围：`main@0439fcd196ccb4fe83eb4d7b979ad5f4a0eaf00b` 的 canonical Reviewer 路由、完整用户要求、PRODUCT/ARCHITECTURE/DELIVERY/REFERENCES/STATUS、最新 C01-F58 Stage Review、PM00/PM01/PM02/PM03/PM04/PM05/PM06/PM07/PM08/PM17 README、active catalog、原始 v2.0 合同以及真实 Go 代码。
- 结论：唯一选择 PM02 `C04-F04 ResolveAuth`。C01-F58 已真实合入，因此该 Function 首次同时具备 `CredentialRepo.Get`、`SecretCodec.Decode`、`CredentialRef` 与 `AuthMaterial` 四个 provider；一个 Worker 可以把 ciphertext persistence 边界接成 PM03 可消费的内存认证材料。
- PM/Wave 建议：只启动一条 PM02 / 一个 C04-F04 Worker 链；不并行启动 Credential CRUD、Node Repository、SSH、Compiler 或 Slot/Apply，完成并复核后再重新选择。
- 接口或路径决定：C04-F04 返回现有 `credentials.AuthMaterial`；PM03 在 `internal/controller/sshtransport` 边界构造 transport-library password/key signer。不得恢复新的 `SSHAuth`/signer 类型，也不得让 PM02 import SSH library。
- Reference 动作：无。该 seam 的 provider、consumer 与错误模型已经由 XUI 当前代码和 canonical 合同充分定义；外部面板或 SSH 实现不会改变 ownership。
- 真实阻塞：C04-F04 自身无启动 blocker；Node entity/endpoint/repository、PM03 Dial/GetConnection、真实 Controller entrypoint、Credential REST 与用户可见闭环仍未完成。
- 下一步：Supervisor 在本文合并后创建独立 PM02 Session，由 PM02 创建一个 C04-F04 Worker；本 Reviewer 只提交文档 PR 后退出。

## 结论

从指定基线 `0439fcd196ccb4fe83eb4d7b979ad5f4a0eaf00b` 唯一启动 **PM02 `C04-F04 ResolveAuth`**。

这不是按编号续排。真实代码现已提供：

```text
OpenControllerDB + RunControllerMigrations
  -> CredentialRepo.Create(ciphertext)
  -> CredentialRepo.Get(credential ID)
  -> SecretCodec.Decode(ciphertext)
  -> AuthMaterial{Username, exactly one of Password/PrivateKey}
  -> PM03 transport boundary (future signer construction)
```

C04-F04 是既有 3-point Function，active owner 为 PM02、implementation owner 为 Worker，直接 callees 精确为 C01-F58/C04-F07，直接 callers 为 C03-F06/C05-F02。实现不增加 Function、point 或 call edge，catalog 保持 **541 unique Functions / 1598 points / 645 unique active edges**。

## Fresh 事实与 provider/consumer graph

- `internal/controller/credentials/types.go` 已有 `CredentialRef{ID string}` 和 `AuthMaterial{Username string, Password []byte, PrivateKey []byte}`；注释已经冻结 C04-F04 读取并解密、PM03 只消费内存材料的方向。
- `SecretCodec.Decode` 已真实使用 AES-256-GCM 校验并解密；zero codec 返回 invalid-key，截断、未知版本、wrong key 与 tamper 则统一折叠为同一个安全 `credentials.secret_decode`，成功返回与 ciphertext 独立的 plaintext bytes。
- `store/credentials.Repository.Get` 已在 caller-owned DB 上用单条固定七列查询返回 `SSHCredential`，不使用 TxRunner，不写、不迁移，并保存 not-found/context/query/timestamp cause。
- version 2001 credentials migration、C01-F57 Create、C00-F03 migration composition 与真实 close/reopen integration 已合入；C04-F04 不需要新的 entity、migration、repository provider 或 DB lifecycle。
- `internal/controller/sshtransport` 与 `cmd/xpanel-controller` 仍不存在；因此本切片只能交付真实 credential-to-memory provider，不能声称 SSH 或进程闭环。
- `internal/xraymodel/ir` 仍只有 C11-F01/F02/F03/F05；PM06 compiler package、Node Slot schema/repository 和 N08-F03..F08 仍不存在，不能把孤立 factory/apply leaf当作更完整主链。

```text
C01-F58 Repository.Get ----\
                            -> C04-F04 ResolveAuth -> C05-F02 GetConnection -> C05-F01 Dial -> Run/SFTP/Bootstrap
C04-F07 SecretCodec.Decode-/                    \
                                                   -> C03-F06 TestNodeSSH -> C05-F01/C05-F04
```

本 Function 解锁下游接口，但不实现图中任何 PM03 consumer。

## 候选矩阵

| 候选 | 当前真实 provider | 单 Worker可交付性 / 下游价值 | 裁决 |
|---|---|---|---|
| PM02 `C04-F04 ResolveAuth` | C01-F58 Get、C04-F07 Decode、CredentialRef、AuthMaterial | 无新 schema/migration/跨 PM 实现；直接解除 PM03 C05-F02 的 auth provider，并与 C03-F06/C05-F01 形成下一段真实链 | **唯一选择** |
| PM02 `C04-F01 CreateCredential` | Encode、Create | ID 生成/输入 DTO 未冻结；catalog 输出为 entity但 debug/HTTP要求 masked view，若调用 C04-F05 会新增未冻结 direct edge | 暂缓 |
| PM02 `C04-F02 UpdateCredential` | Encode、Get | C01-F59 Update 未实现，SSH pool 丢弃接口也不存在 | 阻塞 |
| PM02 `C04-F05` / `C04-F08` | entity/Get | F05 可独立做 view但只解锁 read UI；F08 仍依赖 F05，杠杆低于 auth trunk | 不选 |
| PM02 `C01-F06..F10` Node Repository | Controller DB/migration core | Node entity、endpoint、nodes schema、credential FK/delete policy和 FK enforcement仍未冻结；不可把 entity+migration+repo跨成一个 Function | 暂缓 |
| PM00 real Controller entrypoint / `C00-F01/F04/F05` | DB open、migration composition、HTTP common | Build/Start 分别需要 SSH、Compiler、TaskRunner、router/polling；单个 Function不能形成真实 process lifecycle | 暂缓 |
| PM03 `C05-F01/C05-F02` | AuthMaterial type | ResolveAuth、Node endpoint、host-key/keepalive/connection ownership尚缺；手工注入 auth 只能证明库调用，不能接现有 persistence | 暂缓 |
| PM06 `C14-F01/C14-F03/C17-F01` | 最小 Neutral IR、固定 Xray-core | C11-F04及 inbound/outbound builders缺失；C17-F01还依赖八个未实现 compiler callees，孤立 transport factory可能形成第二模型 | 暂缓 |
| PM08 `N03-F06..F09` / `N08-F03..F08` | Node DB core、Bundle v1、Inspect/Validate、node.id producer | Slot entity/schema/initial pair/single-active invariant、N03-F03 state tx、policy/staging/record/IPC providers分别缺失 | 阻塞 |
| PM04/PM17 repository leaf | Controller Store core | 可新建各自 entity+migration+repository，但不如消费已完成 credential provider并解锁跨 PM SSH trunk | 不选 |

## 唯一 Function、owner 与冻结 Go seam

- Function：`C04-F04 ResolveAuth`，既有 3 points。
- PM/interface owner：**PM02**；implementation owner：**Worker**；active Worker unit只有 C04-F04。
- 产品路径：`internal/controller/credentials/resolve_auth.go`（文件名可按同包清晰性微调）与同包 focused/integration tests。
- constructor 与窄依赖接口是实现该 service 的 composition plumbing，不新增 Function ID，也不改变 direct-call graph。

冻结 public seam：

```go
type CredentialGetter interface {
    Get(context.Context, string) (SSHCredential, error)
}

type AuthResolver struct {
    // unexported dependencies
}

func NewAuthResolver(getter CredentialGetter, codec SecretCodec) *AuthResolver

func (r *AuthResolver) ResolveAuth(
    ctx context.Context,
    ref CredentialRef,
) (AuthMaterial, error)
```

- `CredentialGetter` 只表达既有 C01-F58 seam；不得扩成 CRUD repository interface、generic service locator或跨领域 registry。
- `CredentialRef.ID` 必须 non-empty、非全空白且无首尾空白，exact 传给 Get；不得 trim/normalize。
- 调用顺序固定为输入/getter依赖校验 → `getter.Get(ctx, ref.ID)` → 校验 persisted kind/username → `codec.Decode(entity.EncryptedSecret)` → 构造返回值。失败即停止。
- Password credential 返回 exact username、fresh decoded bytes置于 `Password`，`PrivateKey == nil`；private-key credential反之。不得返回 name、ID、timestamps、ciphertext、codec、repository或 signer。
- PM02 不 import `golang.org/x/crypto/ssh` 或任何 SSH transport library。PM03 C05-F01 才把 AuthMaterial 转为库原生 auth method/signer。

## Inputs、outputs、errors、幂等与副作用

### Inputs / outputs

- 输入 `ctx`、`CredentialRef`、constructor 注入的 C01-F58 getter 和现有 SecretCodec。
- 输出只使用现有 AuthMaterial。成功材料的 byte slice 归 caller 所有；caller 后续负责按既有类型注释避免日志/持久化并在生命周期结束时清理。
- repeated resolve 对未变化的 credential 返回 byte-equal但 backing-array 独立的材料；修改首次返回不得影响后续 resolve或 DB ciphertext。

### Errors / diagnostics

- nil context或 invalid ref：`errors.CodeInvalid`，operation `credentials.AuthResolver.ResolveAuth`，event `CREDENTIAL_AUTH_RESOLVE`，phase `context` / `credential_ref`；零 getter/Decode调用。
- nil resolver或 nil/typed-nil getter：`errors.CodeUnavailable`，同 operation/event，phase `dependencies`；不得 panic或访问 DB。
- getter error **原样返回**，保持 C01-F58 的 invalid/not-found/context/query/timestamp code、operation、phase和底层 cause；不得按文本重分类或用新的外层 code遮蔽。
- persisted username/kind 不可表达 AuthMaterial 时返回稳定 `credentials.auth_material_invalid`，phase `username` / `credential_kind`；在 Decode 前失败。
- Decode error **原样返回**，保持 `credentials.secret_codec_invalid_key` / `credentials.secret_decode`；zero-value codec 使用前者，wrong key、tamper、未知版本和截断统一使用后者且不可区分为泄密细节。
- 所有失败返回 zero AuthMaterial。diagnostic Context只允许 event、phase、credential_id；错误和日志不得包含 plaintext、ciphertext、key、username、name或完整 entity/material。

### Idempotency / side effects

- C04-F04 只读 DB并在内存解密；无 transaction、write、migration、cache、connection pool、SSH、signer、task、filesystem或 process side effect。
- 不修改 ref、repository entity或 ciphertext；成功 decoded buffer直接转移给 caller，resolver 不保留第二份 plaintext。
- 不主动记录成功 AuthMaterial；可选 success debug event只能包含 event与 credential_id。

## 允许与禁止路径

允许产品路径：

- `internal/controller/credentials/**`，只实现 C04-F04、窄 getter seam、resolver composition与 focused/integration tests；
- PM02 Worker note与 `docs/pm/PM02/README.md` 状态，由后续 PM/Worker按职责维护。

禁止：

- 修改 `internal/controller/store/credentials/**`、`migrations/controller/credentials/**`、PM00 core/app、`cmd/xpanel-controller`、`go.mod/go.sum`；
- `internal/controller/sshtransport/**`、Node/Client/Draft/Xray/Slot/Bundle/HTTP paths；
- C04-F01/F02/F03/F05/F08/F09、C01-F59..F61、C01-F06..F10、C05-F01/F02；
- 新 `SSHAuth`/signer 类型、SSH library import、DB lifecycle、SQL直读、fake/map persistence、cache、pool invalidation、通用 DI/crypto/security framework。

## 测试与真实 integration acceptance

1. 必须有一个位于外部测试包 `credentials_test` 的 caller-side integration test，真实调用 public resolver seam，并走通 `OpenControllerDB -> RunControllerMigrations -> NewSecretCodec -> Encode -> core.NewTransactor -> C01-F57 Create -> close/reopen -> NewRepository -> NewAuthResolver -> C04-F04 ResolveAuth`。这满足原始合同“至少一个调用方集成测试”：测试是 public API 的真实调用方；合同没有要求尚未实现的 catalog direct caller C03-F06/C05-F02 必须在本切片同时落地。不得 fake 两个 caller或宣称它们已完成。
2. 真实链覆盖 password 与 private-key 两种 kind；各自返回 exact username、只填充对应的 fresh material bytes，另一字段为 nil，且不携带 persistence metadata或 ciphertext。
3. DB schema/rows 在 resolve 前后不变；重复 resolve 结果稳定且 material bytes相互独立，修改一次返回不影响后续调用或持久化 ciphertext。
4. invalid context/ref/dependency不 panic且返回 zero material；repository errors保留既有 code/op/phase/cause，Decode 对 zero codec与 malformed/wrong-key/tamper保持既有安全分类，所有错误与日志不泄漏认证材料。
5. 无法表达 AuthMaterial 的 persisted username/kind在 Decode 前失败；不得用异常 fixture替代第 1 项真实成功链。
6. diff只包含 C04-F04 所需 PM02 credentials path、其测试以及 PM02 自有交接文档；不得出现 SSH signer、catalog caller实现、repository/schema/DB lifecycle或禁止路径变更。
7. 除第 1 项为证明 public seam 的外部 caller boundary 外，PM 依据上述可观察行为选择其余测试组织、fake/fixture细节和 RED/GREEN 工作方式，并提供足以复查的 focused 与 caller-side integration evidence；不把次数、其他测试文件布局、race/lint/coverage或辅助工具设为永久启动 Gate。
8. PM/PR交接明确只完成 C04-F04。PM03 signer/Dial/GetConnection、Node endpoint/repository、Credential CRUD/REST和真实 Controller entrypoint仍未完成，不得宣称 SSH或用户闭环。

这里没有豁免原始 required verification。原始 catalog 将 `Direct caller(s)` 与 `Required verification` 分列，后者只写“至少一个调用方集成测试”，没有写“必须同时实现一个 catalog direct caller”。当前已合入的 N03-F05/N08-F02 Stage 也把“最小调用方集成”定义为外部消费者通过 public seam 串接真实 providers，同时明确不冒充尚缺 production caller/provider。故本切片用 `credentials_test` 证明包外 caller 可消费 AuthMaterial；C03-F06/C05-F02 的产品集成仍作为明确 remaining gate。

## Remaining gates

C04-F04 合入后也不自动延号。Supervisor/PM 先依据真实 main、provider/consumer graph与当前产品链重新选择；仅在全局范围、ownership或跨 PM contract仍不清楚时，才新建阶段性 Reviewer：

1. PM03 是否已有足够 endpoint、host-key、timeout、keepalive与 connection ownership事实来冻结 C05-F01，且由 transport边界消费 AuthMaterial构造 signer；
2. C05-F02 仍需 Node ID 到 endpoint/CredentialRef 的真实 provider，不能用隐藏 map或跨 PM repository access补洞；
3. PM02 C04-F05/C04-F08 与 C04-F01 的 masked view、ID/DTO contract是否已能冻结而不新增未登记 edge；
4. Node entity/schema/repository、Controller process entrypoint、PM06 builder/compiler及 PM08 Slot/Apply provider图是否出现更高价值的单 Function；
5. 任何实际 PM03 consumer若证明 AuthMaterial无法表达 P0 password/private-key auth，停止实现并带具体 incompatibility回到新 Reviewer；不得静默把 signer ownership移回 PM02。

本 Reviewer停止于文档合同和裁决，不启动 PM/Worker、不实现产品代码、不合并 PR。

## Stage findings

- 独立双轴草稿复审：Standards 首轮 2 项（STATUS 漂移、验收清单可能被误读为永久硬 Gate），Spec 首轮 1 项（Decode 分类事实错误）；均已在 `e3bf3e1` 修复或澄清，fixed-head 复审为 **Standards 0 / Spec 0**，baseline smell judgement calls 0。
- Supervisor 对 PR #83 的独立复审追加 Standards 3 项与 Spec 1 项：已把“每个 Function 后新 Reviewer”改为 Supervisor/PM 默认重评、把 Worker 测试机械细节下放 PM、修正 completed Reviewer 状态，并明确由 `credentials_test` 真实调用 public seam满足 caller-side integration、不得 fake C03-F06/C05-F02。`9313172` fixed-head 独立复审为 **Standards 0 / Spec 0**；Spec 轴结合分列的 canonical 字段与既有最小调用方集成先例后撤回中间的严格解释 finding。
- 产品/ownership blocker：**0**；C04-F04 可按上述边界启动。
- Reviewer 纠偏：**0**；真实 consumer尚未证明 AuthMaterial不足，维持上一 Stage 的架构裁决。
- Remaining gates：真实 Node endpoint/repository、PM03 SSH transport、Controller process entrypoint、Credential REST、Compiler与 Slot/Apply 主链仍未完成；C04-F04只交付 credential ciphertext 到内存 AuthMaterial 的真实 seam。
