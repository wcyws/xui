# C01-F08 NodeRepo.Update

`Repository.Update(ctx,input nodes.Node) (nodes.Node,error)` 使用 caller-owned DB 和一次 injected TxRunner。事务内读取并保留 stored created_at，只更新 alias/host/ssh_port/credential_id/updated_at；忽略 caller timestamps，持久化和返回使用同一 repository UTC UpdatedAt。

missing Node 为稳定 not-found，query/parse/exec/RowsAffected/commit causes 保留，失败回滚原行。不存在的 credential 由真实 FK 失败并保持 Node/credential 状态，不在本 leaf 定义 service patch 或 SSH invalidation。

验证来源：实现 `5099bcdbdd7ab92af8afaee4ff22e24e5850c4d6`；真实 FK、close/reopen persistence、missing、transaction failure/zero-rows 等由 `go test ./internal/controller/store/nodes -run '^TestRepositoryUpdate$' -count=1` 验证通过，gofmt/diff/path checks 通过。

交付来源：[PR #618](https://github.com/wcyws/xui/pull/618)。
