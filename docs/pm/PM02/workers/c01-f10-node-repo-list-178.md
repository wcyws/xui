# C01-F10 NodeRepo.List

`NodeRepo.List(ctx,filter)` 的该切片只提供 unfiltered/all-node 查询，直接读取 caller-owned 已迁移 DB，按确定顺序返回每个 Node 一次；空表返回 non-nil empty slice。

没有 transaction、credential lookup、写入或 DB lifecycle。cancellation/query/scan/rows iteration/timestamp failure 保留 cause 与 NODE_REPO_LIST，返回 nil、无 partial rows。

验证来源：实现 `5703043ea6e60de31301055650ad593328a0cd68`，product-equivalent accepted head `3087e0af156cce4e79ec79697a8dd8a63ac7b37a`。真实 Create→close/reopen→List、empty/cause/read-only/exact query/order/UTC tests 通过；focused TestRepositoryList、race、affected vet 通过。该 leaf 的交付证据不等于 scheduler/telemetry 完成。

交付来源：[PR #179](https://github.com/wcyws/xui/pull/179)。
