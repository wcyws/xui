# 技术合同：C04-F04 ResolveAuth（2026-08-09）

```text
OpenControllerDB + RunControllerMigrations
  -> CredentialRepo.Create(ciphertext)
  -> CredentialRepo.Get(credential ID)
  -> SecretCodec.Decode(ciphertext)
  -> AuthMaterial{Username, exactly one of Password/PrivateKey}
  -> PM03 transport boundary (signer construction)
```

## Provider/consumer graph

- `internal/controller/credentials/types.go` 已有 `CredentialRef{ID string}` 和 `AuthMaterial{Username string, Password []byte, PrivateKey []byte}`；注释已经冻结 C04-F04 读取并解密、PM03 只消费内存材料的方向。
- `SecretCodec.Decode` 已真实使用 AES-256-GCM 校验并解密；zero codec 返回 invalid-key，截断、未知版本、wrong key 与 tamper 则统一折叠为同一个安全 `credentials.secret_decode`，成功返回与 ciphertext 独立的 plaintext bytes。
- `store/credentials.Repository.Get` 已在 caller-owned DB 上用单条固定七列查询返回 `SSHCredential`，不使用 TxRunner，不写、不迁移，并保存 not-found/context/query/timestamp cause。
- version 2001 credentials migration、C01-F57 Create、C00-F03 migration composition 与真实 close/reopen integration 已合入；C04-F04 不需要新的 entity、migration、repository provider 或 DB lifecycle。

```text
C01-F58 Repository.Get ----\
                            -> C04-F04 ResolveAuth -> C05-F02 GetConnection -> C05-F01 Dial -> Run/SFTP/Bootstrap
C04-F07 SecretCodec.Decode-/                    \
                                                   -> C03-F06 TestNodeSSH -> C05-F01/C05-F04
```

本 Function 解锁下游接口，但不实现图中任何 PM03 consumer。

## 冻结 Go seam

- Function：`C04-F04 ResolveAuth`，既有 3 points。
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

## 测试与真实 integration acceptance

1. 外部测试包 `credentials_test` 通过 public resolver seam 串接 `OpenControllerDB -> RunControllerMigrations -> NewSecretCodec -> Encode -> core.NewTransactor -> C01-F57 Create -> close/reopen -> NewRepository -> NewAuthResolver -> C04-F04 ResolveAuth`，证明包外 caller 能消费真实 providers；该验证与 catalog direct caller 的产品集成分开。
2. 真实链覆盖 password 与 private-key 两种 kind；各自返回 exact username、只填充对应的 fresh material bytes，另一字段为 nil，且不携带 persistence metadata或 ciphertext。
3. DB schema/rows 在 resolve 前后不变；重复 resolve 结果稳定且 material bytes相互独立，修改一次返回不影响后续调用或持久化 ciphertext。
4. invalid context/ref/dependency不 panic且返回 zero material；repository errors保留既有 code/op/phase/cause，Decode 对 zero codec与 malformed/wrong-key/tamper保持既有安全分类，所有错误与日志不泄漏认证材料。
5. 无法表达 AuthMaterial 的 persisted username/kind在 Decode 前失败；不得用异常 fixture替代第 1 项真实成功链。
