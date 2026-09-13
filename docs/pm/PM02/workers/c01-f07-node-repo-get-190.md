# C01-F07 NodeRepo.Get

`Repository.Get(ctx,nodeID) (nodes.Node,error)` 对 caller-owned 已迁移 DB 做一次 exact-ID 七列只读查询：id/alias/host/ssh_port/credential_id/created_at/updated_at。时间按现有约定 parse 为 UTC；任何失败返回 zero Node。

invalid ID/context/dependency 在查询前失败；sql.ErrNoRows 映射稳定 not-found 并保留原 cause，query/scan/timestamp/cancellation cause 可观察，event NODE_REPO_GET。不使用 TxRunner、写入、credential resolution 或 DB lifecycle。

验证来源：remediation `4cd758008a7895539c53cfc66baef7d1b852a8c6`，accepted head `bdbbbdc43ff9cc9967806262706bda6028eb81f7`。真实 migrated DB 创建→close/reopen→exact Get，controlled driver 证明 SQL/args/cause；`go test ./internal/controller/store/nodes -run '^TestRepositoryGet$' -count=1` 通过。

交付来源：[PR #191](https://github.com/wcyws/xui/pull/191)。
