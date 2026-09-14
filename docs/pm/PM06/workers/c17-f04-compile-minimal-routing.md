# C17-F04 CompileMinimalRouting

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

调用关系：C17-F01 已实际调用本函数；本函数无 direct callee。测试将成功 tree 交 C17-F08 RenderCanonicalJSON 验证。追踪：[Function #854](https://github.com/wcyws/xui/issues/854) / [PR #855](https://github.com/wcyws/xui/pull/855) / [PM #298](https://github.com/wcyws/xui/issues/298)。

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
  `040776e226e1c391b1aaf60a9c2bf0e92d69c75e` 创建，已合并为 `93d3160c1bda7d2e4597baee6211057f30ae0d34`。
