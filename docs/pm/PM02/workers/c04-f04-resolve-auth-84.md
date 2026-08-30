# C04-F04 ResolveAuth 交付说明

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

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

## Implementation handoff

实现 commit：`3feaa9e` `feat(credentials): resolve persisted auth material`。

已落地的 public seam 只有本任务冻结的四项：`CredentialGetter`、
`AuthResolver`、`NewAuthResolver` 和 `(*AuthResolver).ResolveAuth`。Resolve 顺序为
context/ref/dependency 校验、exact `CredentialGetter.Get`、persisted username/kind
校验、`SecretCodec.Decode`、`AuthMaterial` 构造。getter 与 Decode error 原样返回；
resolver-owned invalid/unavailable/material-invalid error 使用固定 operation/event/
phase/credential_id diagnostics；所有失败返回 zero material。成功时只填充 Password
或 PrivateKey 一项，decoded bytes 直接转移给 caller，resolver 不保留 plaintext 副本。

测试位于外部包 `credentials_test`。`TestAuthResolverRealPersistenceReturnsExactExclusiveFreshMaterial`
真实走通 `OpenControllerDB -> RunControllerMigrations -> SecretCodec.Encode ->
core.NewTransactor/Create -> close/reopen -> NewRepository -> NewAuthResolver ->
ResolveAuth`，覆盖 password/private_key、exact username、exclusive fields、repeated
fresh bytes、mutation isolation、ciphertext preservation 和 schema/row no-write。
其它 focused tests 覆盖 nil context/ref、typed-nil getter、nil resolver、getter
passthrough、zero/wrong/tampered codec、persisted username/kind before Decode、zero
material 和 diagnostics no-secret 行为。没有实现或伪造 C03-F06/C05-F02 caller。

## Fresh verification evidence

验证环境为 Linux/root、固定 worktree `/root/.codex/worktrees/worker-pm02-c04-f04/xui`。

```text
go test ./internal/controller/credentials -run '^TestAuthResolver' -count=100  PASS
go test -race ./internal/controller/credentials -run '^TestAuthResolver' -count=1  PASS
test -z "$(gofmt -l internal/controller/credentials/resolve_auth.go internal/controller/credentials/resolve_auth_test.go)"  PASS
git diff --check 1c6230a7b591bb950ba1098ea9ac3384c5139e9d...HEAD  PASS (pinned product-main fixed-point diff check)
python3 docs/source/planning_v2.0/tools/audit_spec.py  PASS (22/22)
(cd docs/source/planning_v2.0 && sha256sum -c ../../catalog/source_planning_v2.0.sha256)  PASS (23/23 OK)
active catalog audit  PASS (541 rows / 541 unique IDs / 1598 points / 645 unique edges / 0 missing endpoints)
allowed/forbidden path + production import/no-write/no-secret audit  PASS
go vet ./...  PASS
go test -count=1 ./...  PASS
```

PR #85: https://github.com/wcyws/xui/pull/85；当前为 OPEN、Ready (`isDraft=false`)、
CLEAN、MERGEABLE、unmerged，base 为 `main`。`26076fdcc930942c418d29e4542532725c7f30f5`
是 remediation 前已验证的 code/test handoff head；后续 `b6b32f25a33449d3afda61f36d99e8a1946839a7`
及本次提交均为 note-only remediation。当前 PR head 的权威值以 GitHub PR metadata
或 worktree 中的 `git rev-parse HEAD` 为准，不在本文件中自引用最终 commit。正文已关联
`Closes #84` 与 tracking #38，并明确只有 C04-F04 已完成。PM03 signer/
Dial/GetConnection、Node endpoint/repository、Credential CRUD/REST、Controller
entrypoint 及 C03-F06/C05-F02 真实 production callers 仍是 remaining work。

Supervisor fixed-head review `08b3f1b17ca23bb643c83b3569f874cc549dd03c` found one
P2 documentation-truth issue: PM02 README used future tense for the already-delivered
C04-F04 Repository Get + Decode seam. The README carries the product-truth correction;
the Worker note records this review chronology. The native thread was replied to and
resolved before this final docs sync; this update only records that terminal chronology.
No product or test files and no prior verification evidence are changed. Final exact-head
acceptance remains authoritative in GitHub PR metadata / `git rev-parse HEAD`.
