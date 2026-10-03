# C01-F08 NodeRepo.Update

`Repository.Update(ctx,input nodes.Node) (nodes.Node,error)` 使用 caller-owned DB 和一次 injected TxRunner。事务内读取 stored created_at 与真实旧 host/ssh_port，保留 created_at 并更新 alias/host/ssh_port/credential_id/updated_at；忽略 caller timestamps，持久化和返回使用同一 repository UTC UpdatedAt。

#1817 同一事务在实际 host/ssh_port 变化时将既有 trust 置 confirmed=false、trust_version+1，保留旧 endpoint/key/first_seen_at；变回旧地址仍待确认。alias/credential_id 单独变化不改 key 信任，无 trust 行不造旧行。完整合同见 [Node 添加与信任确认任务](node-onboarding.md)。

missing Node 为稳定 not-found，query/parse/exec/RowsAffected/commit causes 保留，失败回滚原行。不存在的 credential 由真实 FK 失败并保持 Node/credential 状态，不在本 leaf 定义 service patch 或 SSH invalidation。

验证来源：实现 `5099bcdbdd7ab92af8afaee4ff22e24e5850c4d6`；真实 FK、close/reopen persistence、missing、transaction failure/zero-rows 等由 `go test ./internal/controller/store/nodes -run '^TestRepositoryUpdate$' -count=1` 验证通过，gofmt/diff/path checks 通过。

交付来源：[PR #618](https://github.com/wcyws/xui/pull/618)。
