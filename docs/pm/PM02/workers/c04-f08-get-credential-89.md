# C04-F08 `GetCredential` — Worker handoff

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM：PM02 — Node Inventory, Credentials & Repositories
- Worker issue：[#89](https://github.com/wcyws/xui/issues/89)
- PM tracking：[#38](https://github.com/wcyws/xui/issues/38)
- Function：`C04-F08 GetCredential(id)`，既有 3 points；没有新增 Function、points 或 active call edge
- Baseline：`c22e0385a55b53f1dcb513d2b3c0e426ddbe9d32`
- Branch：`codex/pm02-c04-f08-get-credential`
- Worktree：`/root/.codex/worktrees/worker-c04-f08/xui`

## Scope and frozen seam

本 Worker 只实现 C04-F08，产品与测试改动严格位于：

- `internal/controller/credentials/reader.go`
- `internal/controller/credentials/get_test.go`

复用 C01-F58 已有的 `CredentialGetter`，不创建第二个 getter 或 CRUD repository interface：

```go
type CredentialReader struct {
    getter CredentialGetter // unexported
}

func NewCredentialReader(getter CredentialGetter) *CredentialReader

func (r *CredentialReader) GetCredential(
    ctx context.Context,
    credentialID string,
) (CredentialView, error)
```

`CredentialView` 与 `MaskCredential` 是 C04-F05 的唯一 realization，保持不变；view 精确只有 `name`、`type`、`updated_at`，不含 ID、username、secret/ciphertext 或 `created_at`。`GetCredential` 依次检查 nil context、exact non-empty/non-whitespace/untrimmed ID、nil receiver 或 nil/typed-nil getter。局部错误使用 event `CREDENTIAL_GET`、operation `credentials.CredentialReader.GetCredential`、phase `context` / `credential_id` / `dependencies`、`credential_id` context 与 generic `invalid` / `unavailable` codes。

非 nil 的 canceled/deadline context 不预分类，按原值和原始 ID传给 getter。合法输入恰好调用 getter 一次；getter/repository error 按原 error identity 直接返回并返回 zero view。成功只调用既有 `MaskCredential`，包括 getter 返回 zero entity + nil error 的合法 zero view。实现不做 entity validation，不 wrap/inspect/log，不拥有 DB、transaction、migration、codec、write、HTTP、SSH、cache 或 state lifecycle。

## TDD commits

1. `f6b3da6 test(credentials): define CredentialReader contract`
   - 增加 package-external RED tests，覆盖真实 persistence/serializer caller path、validation/dependency order、exact getter passthrough、context/ID forwarding、zero-view success、no-write 与 forbidden DTO fields。
   - focused build 明确失败：`CredentialReader`、`NewCredentialReader` 与 `EventCredentialGet` 未定义。
2. `d028afa feat(credentials): add masked credential reader`
   - 复用既有 `CredentialGetter`、`isNilCredentialGetter`、`CredentialView` 与 `MaskCredential`，实现唯一 `CredentialReader` seam。

## Observable behavior evidence

- package-external `credentials_test` 真实走通 `OpenControllerDB -> RunControllerMigrations -> SecretCodec.Encode -> Repository.Create -> close/reopen -> Repository -> NewCredentialReader -> GetCredential -> CredentialView`，并将 exact view 交给现有 PM00 `common.WriteAPIResult`。
- real persistence path 验证 exact ID forwarding、成功只返回 `name/type/updated_at`、success envelope 及 exact JSON keys；body 不含 `id`、`username`、`encrypted_secret`/`secret`、`created_at` 或其输入 values。
- `sqlite_master`、migration rows、credential count/rows 在 reader/serializer 前后保持不变；reader 不修改 caller ciphertext。
- focused tests 验证 nil context、empty/blank/leading/trailing-space IDs、nil receiver、nil getter、typed-nil getter均返回 zero view 与结构化 diagnostics；valid path getter 恰好一次。
- package-external `TestCredentialReaderPropagatesRealRepositoryErrorIdentity` 真实创建、关闭/重开 Controller DB，使用真实 reopened `storecredentials.Repository`（经 thin recording delegator）在 closed-DB 路径产生 repository error，断言 reader 返回同一 error object 与 zero `CredentialView`。
- canceled/deadline contexts与原始 ID按原值传入 getter；getter error identity保持完全相同；getter 返回 zero entity + nil error时返回合法 zero `CredentialView`。
- 未实现或 fake C02-F73；credential CRUD/REST、router/Controller process、Node/SSH、其他 Function 仍未完成。

## Fresh verification evidence

验证环境为 Linux/root、固定 worktree `/root/.codex/worktrees/worker-c04-f08/xui`：

```text
go test ./internal/controller/credentials -run '^TestCredentialReader' -count=100  PASS
go test -race ./internal/controller/credentials -run '^TestCredentialReader' -count=100  PASS
go test ./internal/controller/credentials -count=1  PASS
test -z "$(gofmt -l internal/controller/credentials)"  PASS
git diff --check c22e0385a55b53f1dcb513d2b3c0e426ddbe9d32...fad4bfc8ee6cf2539a25ae7af992f61b1cfc999a  PASS (first-review fixed head)
git diff --check c22e0385a55b53f1dcb513d2b3c0e426ddbe9d32...66e38f8a711e69ec86fdcde7cb9558cafc4f3d20  PASS (second-review head)
git diff --name-only c22e0385a55b53f1dcb513d2b3c0e426ddbe9d32...66e38f8a711e69ec86fdcde7cb9558cafc4f3d20 | rg -v '^(docs/pm/PM02/README\.md|docs/pm/PM02/workers/c04-f08-get-credential-89\.md|internal/controller/credentials/(get_test|reader)\.go)$' | rg -q . && exit 1 || true  PASS (allowed paths at second-review head)
imports=$(go list -f '{{join .Imports "\n"}}' ./internal/controller/credentials); printf '%s\n' "$imports" | rg 'database/sql|http|ssh|xray|store|log' && exit 1 || true  PASS (imports)
if rg -n 'entity\.(ID|Username|EncryptedSecret|CreatedAt)|CredentialView\{[^}]*\b(ID|Username|EncryptedSecret|CreatedAt)\b' internal/controller/credentials/reader.go internal/controller/credentials/view.go; then exit 1; fi  PASS (no-secret projection)
test "$(rg -l '^type CredentialGetter interface' internal/controller/credentials --glob '*.go' | wc -l)" -eq 1; test "$(rg -l '^type CredentialView struct' internal/controller/credentials --glob '*.go' | wc -l)" -eq 1; test "$(rg -l '^func MaskCredential\(' internal/controller/credentials --glob '*.go' | wc -l)" -eq 1  PASS (unique getter/DTO/mask)
if awk '!/^[[:space:]]*\/\//' internal/controller/credentials/reader.go | rg -n 'ctx\.Err|slog|log\.|database/sql|sql\.|WithTx|Exec(Context)?|Query(Row)?Context|(^|[^[:alnum:]_])(Open|Close|Migrate|Decode|Encode)\b|http\.|ssh\.|cache'; then exit 1; fi  PASS (reader production no-write/lifecycle/log/cache audit)
go test ./internal/controller/credentials -run '^TestCredentialReaderRealPersistenceAndCommonSerializer$|^TestCredentialReaderPropagatesRealRepositoryErrorIdentity$' -count=100  PASS (real DB snapshot + repository-error identity)
python3 docs/source/planning_v2.0/tools/audit_spec.py  PASS (22/22)
(cd docs/source/planning_v2.0 && sha256sum -c ../../catalog/source_planning_v2.0.sha256)  PASS (23/23 OK)
python3 - <<'PY'
import csv
from pathlib import Path
root=Path('docs/catalog')
def read(name):
    with (root/name).open(newline='', encoding='utf-8-sig') as f: return list(csv.DictReader(f))
own=read('active_function_ownership.csv'); edges=read('active_call_edges.csv'); ids={r['function_id'] for r in own}
assert len(own)==541 and len(ids)==541 and sum(int(r['points']) for r in own)==1598 and not any(not r.get('pm') for r in own)
assert len(edges)==645 and len({(r['caller_function'],r['callee_function']) for r in edges})==645
assert not [(k,row[k]) for row in edges for k in ('caller_function','callee_function') if row[k] not in ids]
print('active catalog audit: 541/541 IDs, 1598 points, 645/645 edges, 0 missing PM/endpoints')
PY
go vet ./...  PASS
go test -count=1 ./...  PASS
```

## GitHub handoff

The first PM exact-head review fixed `fad4bfc8ee6cf2539a25ae7af992f61b1cfc999a` and returned Standards 3 / Spec 2 (README overlap); production behavior, scope creep, and baseline smells were accepted. The first remediation head was `66e38f8a711e69ec86fdcde7cb9558cafc4f3d20`; the second exact-head review at that immutable head had one Standards finding requiring only this note-only follow-up. PM accepted fixed head `f43eabaadc6817ca6333f33d857300b0c6e9003f` with final Standards 0 / Spec 0 and baseline smells 0; PM fresh focused x100/race/full gates passed and 4/4 native threads were resolved. The terminal docs-sync head/status are authoritative from PR #90 metadata and `git rev-parse HEAD`, without a self-referential hash in this note.

Ready PR [#90](https://github.com/wcyws/xui/pull/90) remains OPEN/CLEAN/MERGEABLE/unmerged with `Closes #89` and `Tracking #38`; PM has accepted the fixed head, the Worker is stopped, all 4/4 review threads are resolved, and no merge claim is made here.
