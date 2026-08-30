# C14-F01 — CreateTransport(kind)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：建立 PM06-owned transport config/value 与明确的 kind/default。

目标：`CreateTransport(kind)` 对五个 canonical kind 返回一个 kind 与 settings arm 一致的内存值；未知/空 kind 明确失败。

包含的 Function IDs：仅 `C14-F01`。

输入/输出与调用接口：输入 package-owned `Kind`；输出 package-owned `Config` 与 error。支持值严格为 `raw`、`xhttp`、`ws`、`grpc`、`hysteria`。返回值携带请求 kind 且只能激活一个匹配的 typed settings arm。

默认：

- raw / WS / gRPC：各自 Xray 空 settings；
- XHTTP：mode=`auto`；后续 renderer 负责 Xray JSON 字段与 `splithttp` 映射；
- Hysteria：version=`2`、udpIdleTimeout=`60`；
- 未知或空 kind：package-local error，零 `Config`。

主要代码路径：`internal/xraymodel/transport/**`；本 note；PM06 README。

需要保持的错误/日志行为：纯内存 constructor，无日志、持久化或外部副作用；不新增 shared error code。

Reference 文件：固定 Xray-core `v26.7.28` / `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_internet.go` 与 `infra/conf/transport_method.go`。证据：官方接受 raw/xhttp/ws/grpc/hysteria 并分别规范化为 tcp/splithttp/websocket/grpc/hysteria；Hysteria Build 要求 version=2，udpIdleTimeout=0 的有效默认输出为 60；XHTTP 空 mode 规范化为 auto。采用这些 canonical/default 事实；拒绝复制 Xray renderer、validation、完整配置加载器和 extension registry。

完成后如何证明行为：一个 table-driven internal test 覆盖五类、kind/default/唯一 settings arm；一个 external-package consumer test 证明导出 seam；空/未知 kind 失败；运行 `go test -count=1 ./internal/xraymodel/transport`、`gofmt -l`、`git diff --check`。

修改链路、调用关系与数据流闭环：caller kind → `CreateTransport` → canonical `Config` + one typed settings arm；当前 active catalog 无 C14-F01 直接 call edge，PM05 `ir` 也未暴露 transport seam，因此本 Function 不伪造 compiler/IR 集成。external-package test 只证明未来调用方可消费当前 seam。

GitHub PM issue / Worker issue：[#298](https://github.com/wcyws/xui/issues/298) / [#299](https://github.com/wcyws/xui/issues/299)。Worker 创建唯一 draft PR，正文 `Closes #299`、`Refs #298`；PM fixed-head 验收后标 Ready，不合并。

允许的临时变通和后续技术债：无。

不在本任务处理：alias/case normalization、C14-F02 update、C14-F03 validation、C14-F04..F08 render/JSON、C14-F09 capabilities/version、compiler、security、advanced、PM05 IR/shared contract、schema/migration、registry/extension、UI、全量测试；不得读取、修改或依赖任何 Zcode 资产。

Worker lifecycle：正式 Session `019ff9f9-35f7-7923-8b94-4ea1abd75227`；可信 dispatch `gpt-5.6-luna` / `max`；root，`HOME=/root`、`CODEX_HOME=/root/.codex`；完全访问、approval=`never`；独立 worktree `/root/.codex/worktrees/a048/xui`；启动 status=`active`，clean detached HEAD `3d01702a43de7d05a7a161df217217f5df375c23`，其 parent 与 `origin/main` 均为 `8278a5b7d99d62dd092bdc14d25f5d94d509d2c4`；GitHub account `wcyws`，scopes `gist/read:org/repo`，repository permission `admin`。PM 于实现前验收通过并记为唯一 Active Worker。

完成与 PM 验收：Worker 在唯一分支 `codex/worker-c14-f01-create-transport-299` 交付 implementation head `1fb27657557668f1f7e9d02cb64539299b175548`、唯一 Draft PR [#300](https://github.com/wcyws/xui/pull/300)，worktree clean、无未提交 diff。PM fixed-head 复查实际代码、唯一 settings arm、错误零值路径、修改链/调用关系/数据流与允许路径；Standards 0 / Spec 0。PM fresh `go test -count=1 ./internal/xraymodel/transport` PASS（`ok ... 0.002s`），`gofmt -l internal/xraymodel/transport/*.go` 与 `git diff --check origin/main...HEAD` 无输出。无返修、阻塞或技术债；PM 接受后完成 lifecycle closeout，并将同一 PR 标 Ready、不合并。
