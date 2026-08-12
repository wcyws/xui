任务：C01-F50 — `CloudflareRepo.CreateProvider(ctx, provider)`（PM12 repository 起步，从 main 切独立 PM）
Worker：Zcode subagent（GLM）／PM：Zcode（PM12）
代码分支：`zcode/pm12-c01-f50-cloudflare-repo-create-provider`（从 `main` 切）。本任务文件在 `zcode/docs-mirror`。

## 目标

PM12 未开垦区首个切片：CloudflareProvider repository `Create`。模式对齐 `C01-F40 TemplateRepo.Create` / `C01-F57 CredentialRepo.Create`。Provider 配置（name/token/zone）作 **opaque payload** 持久化，repository 不解析。纯代码低推理。

## PM12 owned paths（README 裁定）与 entity 归属（PM freeze）

PM12 README owned：`internal/controller/certificates`（domain）、`store/cloudflare`、`store/certificates`、`migrations/controller/certificates`。**无独立 cloudflare domain**。故 PM12 所有 entity（CloudflareProvider/Hostname/CertificateProfile）定义在 `internal/controller/certificates`（合并 domain，store 分 cloudflare/certificates import 它）。

实体（`internal/controller/certificates`，package `certificates`）：

```go
type CloudflareProvider struct {
    ID        string
    Name      string
    Payload   []byte    // opaque JSON：token/zone（spec CreateCloudflareProvider input name/token/zone）
    CreatedAt time.Time
    UpdatedAt time.Time
}
```

表 `dns_providers`（`migrations/controller/certificates`，version `3008`，name `create_dns_providers`）：

```sql
CREATE TABLE dns_providers (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    payload    BLOB NOT NULL CHECK (length(payload) > 0),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
)
```

## Contract（C01-F50）

- input/output `CloudflareProvider`；callee none；caller `C21-F01`（不实现）；事件 `CLOUDFLARE_REPO_CREATE_PROVIDER`；code `cloudflare.repo_create_provider_failed`。
- 验证：SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。

## Create 语义（参照 TemplateRepo.Create / CredentialRepo.Create）

- `INSERT INTO dns_providers (id, name, payload, created_at, updated_at) VALUES (?,?,?,?,?) ON CONFLICT(id) DO NOTHING`，单次 `WithTx`。
- `now := time.Now().UTC()`；payload 克隆；RowsAffected==0→conflict（id 重复）。
- 校验：ctx==nil/Err、validate（id/name 非空无前后空白、payload 非空）、r/db/tx nil-like→unavailable。
- 返回 `CloudflareProvider{ID, Name, Payload: <克隆>, CreatedAt: now, UpdatedAt: now}`。
- 诊断 op/event/phase/provider_id（opaque，不输出 payload/token）。

## 主要代码路径（新建）

- `internal/controller/certificates/doc.go` + `types.go` — CloudflareProvider 实体（包注释：PM12 domain/cloudflare/cert boundary）
- `internal/controller/store/cloudflare/repository.go` — Repository/NewRepository/CreateProvider（import `certificate "github.com/wcyws/xui/internal/controller/certificates"`）
- `internal/controller/store/cloudflare/repository_test.go` — 真实 SQLite 临时库测试
- `migrations/controller/certificates/migrations.go` — Definitions()，version 3008
- `migrations/controller/certificates/migrations_test.go` — 最小 migration 证明

## 必须参照模板（main 上已合入）

- `internal/controller/store/credentials/repository.go`（Create 主模板）
- `internal/controller/store/templates/repository.go`（C01-F40 opaque payload 同模式，但 templates 在 zcode branch；main 上参照 credentials/nodes）
- `migrations/controller/credentials/migrations.go`（Definitions 范式）
- `internal/controller/store/credentials/repository_test.go`（测试范式）

## 测试要求（最小集，真实 SQLite 临时库）

- Create 一条 → 重开库后读回字段/payload/时间戳一致
- 同 id 二次 → Conflict
- invalid（空 id/name、空 payload）→ invalid
- nil ctx → invalid；nil/typed-nil tx → unavailable
- 事务失败（begin/callback/commit）不落库
- **诊断不泄漏 token**（error/日志不含 payload 内容）

## 边界

- 只新建 PM12 owned paths（certificates domain + store/cloudflare + migrations/certificates）。**不改任何现有文件**，不注册 PM00 composition。
- Payload opaque，不解析 token/zone（留 service C21）。
- PR base 为 `main`（PM12 独立 PM）。**只提交不合并**，等 Codex。
- 不实现 ListProviders/Hostname/CertificateProfile（后续切片）；不 commit/push 由 PM 处理。

## 待 Codex 确认

- CloudflareProvider entity 归 `internal/controller/certificates`（PM12 无独立 cloudflare domain，按 README owned paths freeze）。若 Codex 期望独立 `internal/controller/cloudflare` domain，可在审核调整。
