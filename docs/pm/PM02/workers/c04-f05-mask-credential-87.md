# C04-F05 `MaskCredential` — Worker handoff

- PM：PM02 — Node Inventory, Credentials & Repositories
- Worker issue：[#87](https://github.com/wcyws/xui/issues/87)
- PM tracking：[#38](https://github.com/wcyws/xui/issues/38)
- Function：`C04-F05 MaskCredential(SSHCredential) CredentialView`，既有 3 points；没有新增 Function、points 或 active call edge
- Baseline：`2a1f6d336b2273cfb43ddb5c445144fde60b94ed`
- Branch：`codex/pm02-c04-f05-mask-credential`
- Worktree：`/root/.codex/worktrees/worker-pm02-c04-f05/xui`

## Scope and frozen seam

本 Worker 只实现 C04-F05，产品与测试改动严格位于：

- `internal/controller/credentials/view.go`
- `internal/controller/credentials/view_test.go`

Public seam 精确为：

```go
type CredentialView struct {
    Name      string         `json:"name"`
    Type      CredentialKind `json:"type"`
    UpdatedAt time.Time      `json:"updated_at"`
}

func MaskCredential(entity SSHCredential) CredentialView
```

`MaskCredential` 逐值投影 `Name <- entity.Name`、`Type <- entity.Kind`、`UpdatedAt <- entity.UpdatedAt`。`CredentialView` 除这三个字段外不携带任何数据；不含 ID、username、encrypted secret/ciphertext 或 created_at，不嵌入 entity，不使用 `any`/map/custom marshaler/reflection sanitizer。实现不 validate、normalize、error、log、访问 DB/transaction/codec、调用 HTTP/SSH 或 mutate/alias secret。

package-external `credentials_test` 真实调用 public `MaskCredential`，将结果交给现有 PM00 `common.WriteAPIResult(rec, result.Ok(view))`；这只是 serializer compatibility evidence，不 fake 或实现 C04-F08/C02-F73。

## TDD commits

1. `f2020f7 test(credentials): define MaskCredential contract`
   - 只增加 package-external RED tests。
   - focused build 明确失败：`credentials.CredentialView` 与 `credentials.MaskCredential` 未定义。
2. `227c72e feat(credentials): add masked credential view`
   - 增加唯一三字段 `CredentialView` 与 exact value projection `MaskCredential`。

## Observable behavior evidence

- password 与 private-key entity 均覆盖 exact name/type/updated_at projection。
- serializer success envelope observed as `ok`, `request_id`, `data`；credential data keys exactly `name`, `type`, `updated_at`；timestamp observed as `updatedAt.Format(time.RFC3339Nano)`。
- JSON body 与 data 不出现 `id`、`username`、`encrypted_secret`/`secret`、`created_at` 或对应输入 values；input entity（包括 ciphertext bytes 与 created/updated timestamps）在 projection 和 serializer 前后保持 DeepEqual。
- C04-F08、C02-F73、credential CRUD/REST、router/Controller process、Node/SSH 等仍未完成。

## Fresh verification evidence

验证环境为 Linux/root、固定 worktree `/root/.codex/worktrees/worker-pm02-c04-f05/xui`：

```text
go test ./internal/controller/credentials -run '^TestMaskCredential' -count=100  PASS
go test -race ./internal/controller/credentials -run '^TestMaskCredential' -count=100  PASS
test -z "$(gofmt -l internal/controller/credentials/view.go internal/controller/credentials/view_test.go)"  PASS
git diff --check 2a1f6d336b2273cfb43ddb5c445144fde60b94ed...HEAD  PASS
python3 docs/source/planning_v2.0/tools/audit_spec.py  PASS (22/22)
(cd docs/source/planning_v2.0 && sha256sum -c ../../catalog/source_planning_v2.0.sha256)  PASS (23/23 OK)
active catalog audit  PASS (ownership 541 rows / 541 unique IDs / 1598 points / 0 missing PM; calls 645 rows / 645 unique edges / 0 missing endpoints)
allowed path/import/field/projection audit  PASS
go vet ./...  PASS
go test -count=1 ./...  PASS
```

## GitHub handoff

PR：[#88](https://github.com/wcyws/xui/pull/88)，Ready/OPEN/CLEAN/MERGEABLE/unmerged；正文关联 `Closes #87` 与 parent tracking #38。Worker 不合并；最终 PR metadata 与 `git rev-parse HEAD` 是 exact head/status 权威来源。
