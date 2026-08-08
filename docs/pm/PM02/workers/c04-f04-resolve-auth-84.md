# C04-F04 ResolveAuth 交付说明

任务：C04-F04 `ResolveAuth`

目标：把已持久化的 SSH credential 通过 C01-F58 `Get` 与 C04-F07 `Decode` 转为只存于内存的 `AuthMaterial`，供未来 PM03 transport boundary 消费。

包含的 Function ID：只有 C04-F04。

输入/输出与调用接口：

```go
type CredentialGetter interface {
    Get(context.Context, string) (SSHCredential, error)
}

type AuthResolver struct { /* unexported dependencies */ }

func NewAuthResolver(getter CredentialGetter, codec SecretCodec) *AuthResolver

func (r *AuthResolver) ResolveAuth(ctx context.Context, ref CredentialRef) (AuthMaterial, error)
```

主要代码路径：`internal/controller/credentials/**`。另允许本说明与 `docs/pm/PM02/README.md`。

行为与错误：

- 顺序固定为 input/dependencies -> exact `Get` -> persisted username/kind validation -> `Decode` -> material。
- `CredentialRef.ID` 必须非空、无首尾空白且不做 trim/normalize。nil context 与 invalid ref 返回 `invalid`；nil resolver 或 nil/typed-nil getter 返回 `unavailable`。
- getter error 与 Decode error 原样返回。persisted username/kind 无法表达 material 时在 Decode 前返回 `credentials.auth_material_invalid`。所有失败返回 zero material。
- Password/PrivateKey 仅填一项；成功 bytes 为 caller-owned fresh slice，resolver 不保留副本。diagnostic 只允许 event/phase/credential_id。

完成后如何证明行为：

- 至少一个外部包 `credentials_test` 通过 public API 走真实 `OpenControllerDB -> RunControllerMigrations -> Encode -> Transactor/Create -> close/reopen -> Repository -> Resolver`。
- 真实链覆盖 password/private-key、排他 material、repeated fresh bytes、修改首次返回不影响后续解析与 DB ciphertext，且 resolve 前后 schema/rows 不变。
- 覆盖 invalid context/ref/dependency、getter passthrough、zero/wrong/tampered/malformed codec、persisted invalid username/kind before Decode、zero material 与 no secret diagnostics。
- 交接时提供 fresh focused/integration、race、format/diff/scope/import/no-write/no-secret、canonical 22/22、23 hashes、541/1598/645/endpoints、vet 与 full-test 证据。

GitHub PM issue / Worker issue：[#38](https://github.com/wcyws/xui/issues/38) / [#84](https://github.com/wcyws/xui/issues/84)。

允许的临时变通和后续技术债：无。

不在本任务处理：`internal/controller/store/credentials/**`、migrations、core/app/cmd、`go.mod/go.sum`、SSH transport/library/signer、Node/HTTP/Client/Draft/Xray/Slot/Bundle、write/transaction/cache、C03-F06/C05-F02 实现或 fake。
