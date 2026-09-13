# Wave 2 下一切片复核：C04-F04 ResolveAuth（2026-08-09）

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
