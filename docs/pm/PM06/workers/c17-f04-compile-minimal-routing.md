# C17-F04 CompileMinimalRouting

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：C17-F04 `CompileMinimalRouting(ir)` 单 Function。

目标：把现有 `ir.NodeIR` 中已经解析的显式 inbound → outbound 映射编译为最小 Xray routing JSON tree。

输入/输出与接口：

- 冻结签名：`CompileMinimalRouting(node ir.NodeIR) (map[string]any, error)`。
- 输入只读 `node.Inbounds[].ID/Tag/ResolvedOutboundID` 与 `node.Outbounds[].ID/Tag`。
- 输出根对象只含 `rules`；每条显式映射只生成
  `{"type":"field","inboundTag":[inboundTag],"outboundTag":outboundTag}`。
- `ResolvedOutboundID == ""` 表示无显式映射，不生成 rule；全部无映射时返回 non-nil tree，且 `rules` 是
  non-nil 空数组。
- 规则采用现有 normalized IR canonical inbound 顺序 `(tag, id, port)`；实现排序自己的副本，不修改输入。
- 显式 outbound ID 无匹配项、inbound tag 为空或匹配 outbound tag 为空：返回 nil output + error；error
  必须包含 stable `inbound_id`。不得 partial、fallback、retry 或发明默认 outbound。

调用关系与数据流：C17-F01 将来调用 F04；本任务无 direct callee。测试中把成功 tree 交给现有 C17-F08
`RenderCanonicalJSON`，证明 caller-shaped 数据闭环。

允许修改的代码路径：`internal/xraymodel/compiler/**`。

允许修改的文档路径：`docs/pm/PM06/workers/**`。PM06 README、tracking、archive/index 由 PM 自己维护。

最小验证：单映射；多映射 stable order；无映射 non-nil empty rules；悬空 outbound；空 inbound/outbound tag；
输入不变；F04 → F08 caller-shaped test。完成后运行必要的 focused `go test -count=1`、race、vet、build 与
`git diff --check`，不扩张全量矩阵或 coverage。

GitHub：PM tracking #298；Function Issue #854；唯一 branch
`pm06/c17-f04-compile-minimal-routing`；产品 PR 必须关联 #854 与 #298。

不在本任务处理：C17-F01/F02/F03/F05/F06/F07/F09/F10、identity maps、C23-F09、N05-F01、C11/C12/C13
builders、Bundle、Draft/deployment、通用用户路由，以及 cache/retry/fallback。

删除边界：不得删除业务代码、fallback、兼容、备用或降级逻辑；如发现必须删除，立即停止并向 PM 说明
当前作用、删除原因和影响，等待 Supervisor 向用户取得确认。

文档整理：本文件保存当前任务合同和证据；收口时更新实际 commit/PR/验证/遗留。历史迁移建议交 PM 处理。

上下文规则：从 `docs/README.md` 唯一启动链开始，按 Worker route 只读取本任务文件、目标代码、#854/#298
与明确点名的 current；历史只按索引精确读取。使用当前 Linux 用户自己的 HOME/CODEX_HOME/认证/token，
只在创建流程分配的 cwd/worktree 工作；不得进入共享 `/work/xui`、PM worktree 或其他 Role worktree；不得
读取、列举、恢复或管理 Zcode。

文档冲突：无。发现冲突或会改变业务行为的缺口时停止实现，按 Worker → PM → Supervisor 上报，不自行猜测。

## 实施证据（2026-08-30）

- Implementation commit：`48aea18a0294a44d9596219502474d45d8ef6d13`。
- 修改路径仅为 `internal/xraymodel/compiler/minimal_routing.go` 和
  `internal/xraymodel/compiler/minimal_routing_test.go`；未修改 IR、其他 PM 或 Supervisor 文档。
- 已实现冻结签名、显式映射、`rules` non-nil 空数组、`(tag,id,port)` 副本排序、输入不变、严格
  `inbound_id` 错误和 nil-on-error；成功结果已交给 `RenderCanonicalJSON` 做 caller-shaped 验证。
- 验证通过：`go test -count=1 ./internal/xraymodel/compiler`、`go test -race -count=1
  ./internal/xraymodel/compiler`、`go vet ./internal/xraymodel/compiler`、`go build
  ./internal/xraymodel/compiler`、gofmt 与 staged `git diff --check`。
- 未删除任何业务代码、fallback、兼容、备用或降级逻辑；未扩张到合同外 Function。
- 产品 PR：[#855](https://github.com/wcyws/xui/pull/855)，由 branch head
  `040776e226e1c391b1aaf60a9c2bf0e92d69c75e` 创建；本次 docs-only 证据同步后以远端实际 head 为准。
