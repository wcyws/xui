# C17-F08 — RenderCanonicalJSON

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- 任务：C17-F08 `RenderCanonicalJSON(config)`。
- 目标：把 caller-owned JSON tree/value 稳定序列化为 deterministic canonical JSON bytes。
- 输入/输出：最小 Go JSON value/tree 输入，返回 `[]byte, error`；direct callers 为 C17-F01/C17-F09，direct
  callee 无。输入 type 与 error 文案按现有 Go 依赖和 package 风格最小收敛。
- 允许代码路径：仅 `internal/xraymodel/compiler/**`。
- 允许文档路径：仅 `docs/pm/PM06/workers/**`。
- 错误语义：等价 object 不受 key 输入顺序影响；保持 JSON 值语义；invalid JSON/tree 或 unsupported value
  返回 nil/zero bytes 与 error，不得 partial。
- 完成证明：有效 tree deterministic bytes；等价 key order 同输出；invalid/unsupported input 失败且无 partial；
  一个 package-level caller-shaped test；必要的 focused `go test -race`、`go vet` 与 build。
- 修改链路与数据流：caller-owned value → pure canonical render → returned bytes/error；不拥有外部状态。
- GitHub：PM tracking #298 保持 OPEN；Function Issue #851 已关闭；唯一产品 PR
  [#852](https://github.com/wcyws/xui/pull/852) 已合并。
- 不在本任务处理：其他 C17 Function、CompiledNode、identity maps、C23-F09、N05-F01、Bundle、Draft/deployment、
  catalog、PM05 IR、PM10 trafficpolicy、Xray 业务结构校验、patch、cache/retry/fallback。
- 删除边界：未授权删除任何业务代码、fallback、兼容、备用或降级逻辑；如确有需要，停止并向 PM 上报。
- 文档整理：本文件保存任务 current 与证据；需要修改 PM06 README/archive index 的事项精确交接 PM。
- 上下文：遵守 `docs/README.md` 唯一启动链；只展开 PM06 route/current、DELIVERY/GITHUB 与指定 C17 Review。
- 文档冲突：无；发现冲突或会改变产品行为且无 current/代码依据时，按 Worker → PM → Supervisor 上报。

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
- 范围限制：未实现其他 C17、CompiledNode、identity maps、Bundle/Draft/deployment、Xray 业务结构校验、
  cache/retry/fallback；未删除业务代码或兼容逻辑。
- PM 终验：fixed-head `go test -count=1`、`go test -count=1 -race`、`go vet`、`go build`（均限本 package）与
  `git diff --check` PASS。
- 回收：Worker Session 已归档；远端产品 branch 已删除；clean Worker worktree 与已合并本地 branch 已回收。

## 启动验收

- Worker Session：`01a05039-7113-7100-a4a9-f1dca2e3fbe1`，status active，`gpt-5.6-luna` / `max`。
- 环境：`uid=1002(capi)`；`HOME=/home/capi`；`CODEX_HOME=/home/capi/.codex`；filesystem unrestricted /
  danger-full-access；approval never；root 级能力可用；GitHub `wcyws` token 可用。
- Worktree：`/home/capi/.codex/worktrees/f1b2/xui`，clean detached
  `HEAD@f6f2d152d5dc50ecf4e299bc3ae08537388442dd`；`origin/main@50a8fe42868f556b2207ade7ecfd4f7a265c369d`。
- 唯一实现 branch：`pm06/c17-f08-render-canonical-json`；启动时无目标 PR、无第二 Worker/branch。
- PM 验收结论：通过；允许同一 Worker 开始实现。
