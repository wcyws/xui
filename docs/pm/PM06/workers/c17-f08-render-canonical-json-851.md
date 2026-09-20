# C17-F08 — RenderCanonicalJSON

## Implementation evidence

- 状态：PM fixed-head 验收通过并已合并；implementation `a801ee432d0d03f6cd1dabcd7e2c5b1df5e679e0`，
  accepted/final `4856f90a27af6a1ba5673210593a549c60c32a76`，merge
  `d591b610c93fd30b3106c8e862b746149eab3a34`。
- 实现：`RenderCanonicalJSON(config any) ([]byte, error)` 使用标准库验证 caller-owned JSON value，保留
  `json.Number`，递归稳定对象 key 顺序，并规范化嵌套 `json.RawMessage`；任一 invalid/unsupported 输入均返回
  `nil` bytes 与 error，不返回 partial。
- 允许路径内变更：`internal/xraymodel/compiler/canonical_json.go`、
  `internal/xraymodel/compiler/canonical_json_test.go`，以及本任务文件。
- 验证：`/usr/local/go/bin/go test ./internal/xraymodel/compiler`、
  `/usr/local/go/bin/go test -race ./internal/xraymodel/compiler`、
  `/usr/local/go/bin/go vet ./internal/xraymodel/compiler`、
  `/usr/local/go/bin/go build ./internal/xraymodel/compiler` 均通过。
- PM 终验：fixed-head `go test -count=1`、`go test -count=1 -race`、`go vet`、`go build`（均限本 package）与
  `git diff --check` PASS。

当前 C17-F01 实际消费本函数；[C17-F09](c17-f09-deployment-bundle.md)直接复用同次 CompiledNode.JSON，不重复调用本函数；[PR #852](https://github.com/wcyws/xui/pull/852) / [tracking #298](https://github.com/wcyws/xui/issues/298)。它只序列化 JSON，不替代 Xray 业务校验或节点 Apply。
