任务：C01-F55 — `CertificateRepo.CreateProfile(ctx, profile)`（stacked on C01-F54，新 store/certificates repo）
Worker：Zcode subagent（GLM）／PM：Zcode（PM12）
代码分支：`zcode/pm12-c01-f55-certificate-repo-create-profile`（基于 `zcode/pm12-c01-f54-cloudflare-repo-list-hostnames`，stacked）。

## 目标

新建 `store/certificates` 包的 `CertificateRepo.CreateProfile`（首个 certificate repository 切片）。新 CertificateProfile entity + certificate_profiles 表。模式对齐 C01-F50 CreateProvider。Profile 配置（hostname/CA/mode/path）作 opaque payload。**追加 entity/migration + 新建 store/certificates。**

## Contract（C01-F55）

- input/output `CertificateProfile`；callee none；caller service（不实现）；事件 `CERTIFICATE_REPO_CREATE_PROFILE`；code `certificates.repo_create_profile_failed`。
- 验证：SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。

## 字段契约（PM freeze）

实体 `internal/controller/certificates` 追加：

```go
type CertificateProfile struct {
    ID        string
    Name      string
    Payload   []byte    // opaque JSON：hostname/CA/mode/path（spec CreateCertificateProfile input）
    CreatedAt time.Time
    UpdatedAt time.Time
}
```

表 `certificate_profiles`（`migrations/controller/certificates` 追加 version `3010` name `create_certificate_profiles`，保留 3008/3009）：

```sql
CREATE TABLE certificate_profiles (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    payload    BLOB NOT NULL CHECK (length(payload) > 0),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
)
```

## Create 语义（参照 CreateProvider）

- `INSERT INTO certificate_profiles (id, name, payload, created_at, updated_at) VALUES (?,?,?,?,?) ON CONFLICT(id) DO NOTHING`，单次 WithTx。
- `now := time.Now().UTC()`；payload 克隆；RowsAffected==0→conflict。
- 校验：ctx==nil/Err、validate（id/name 非空无前后空白、payload 非空）、r/db/tx nil-like→unavailable。
- 返回 `CertificateProfile{ID, Name, Payload: <克隆>, CreatedAt: now, UpdatedAt: now}`。
- 诊断 op/event/phase/profile_id（opaque，不输出 payload）。

## 主要代码路径

- `internal/controller/certificates/types.go` 追加 `CertificateProfile`
- `migrations/controller/certificates/migrations.go` Definitions 追加 3010 entry（不改 3008/3009）
- `migrations/controller/certificates/migrations_test.go` 随 3010 更新数量断言（保留 3008/3009）
- `internal/controller/store/certificates/repository.go` **新建**（package `certificates` store 侧，Repository/NewRepository/CreateProfile；import `certificate "github.com/wcyws/xui/internal/controller/certificates"`；TxRunner/校验/诊断 helper，参照 store/cloudflare 的 CreateProvider）
- `internal/controller/store/certificates/repository_test.go` 新建（真实 SQLite 临时库测试）

## 必须参照模板

- `internal/controller/store/cloudflare/repository.go`（C01-F50 CreateProvider，本分支已含，opaque payload 同模式）
- `internal/controller/store/credentials/repository.go`（Create 主模板基线）
- `internal/controller/store/cloudflare/repository_test.go`（测试范式：app.OpenControllerDB + storecore.NewMigrator）

## 测试要求（最小集，真实 SQLite 临时库）

- Create 一条 → 重开库后读回字段/payload/时间戳一致
- 同 id 二次 → Conflict
- invalid（空 id/name、空 payload）→ invalid
- nil ctx → invalid；nil/typed-nil tx → unavailable
- 事务失败不落库

## 边界
- 只追加 types.go(CertificateProfile) + migrations.go(3010 entry) + migrations_test.go(数量断言) + **新建** store/certificates/{repository.go,repository_test.go}。**不改** store/cloudflare 与 3008/3009 entry。
- Payload opaque，不解析（留 service）。
- stacked：PR base 为 `zcode/pm12-c01-f54-cloudflare-repo-list-hostnames`。
