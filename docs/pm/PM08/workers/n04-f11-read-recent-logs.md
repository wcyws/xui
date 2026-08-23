# N04-F11 — ReadRecentLogs

## Current

- 状态：实现与本地验证完成；唯一正式 Worker，PR #702 已开放并等待 PM08 review/返修。
- exact Session/task ID：`01a02f29-16cb-7223-aab1-e5c6f5abc54b`
- 模型：`gpt-5.6-luna`；reasoning：`max`
- Linux 用户/HOME：`capi` / `/home/capi`
- 权限事实：filesystem `unrestricted`；approval `disabled/never`
- 产品分支：`pm08/n04-f11-read-recent-logs-701`
- cwd/worktree：`/home/capi/.codex/worktrees/ff1f/xui`
- 产品 baseline：启动时 HEAD/local branch/`origin/main` 均为 `b17be6afb056efb116b687ba043aa8b1a2bfb334`；当前
  `origin/main` 仍为该 baseline，本地与远端产品 head 为 `140c802554159def3016a612ed61cd19f61164a8`。
- upstream：`origin/pm08/n04-f11-read-recent-logs-701` 已建立。
- 工作树：本任务四个允许路径已提交并 push，当前 clean。
- Function Issue：[#701](https://github.com/wcyws/xui/issues/701)，OPEN
- PM tracking：[#41](https://github.com/wcyws/xui/issues/41)，OPEN
- fresh GitHub uniqueness：#701/#41 均为 OPEN；唯一产品 PR 为 [#702](https://github.com/wcyws/xui/pull/702)，
  状态 OPEN、Ready-for-review、head 为 `140c802554159def3016a612ed61cd19f61164a8`。

## 任务与目标

只实现 N04-F11 `ReadRecentLogs(lines)`：通过 `journalctl` 精确读取固定
`xray.service` 最近调用者请求的行数，返回最小真实 `LogChunk`；生产行为只读，不触碰真实 host service。

## 输入、输出与调用关系

- 输入：`lines`；只做功能必要的边界校验。
- 输出：最小 `LogChunk{Content string}`，原样保留 journal 输出。
- direct callees：active catalog 标记为 none；`active_call_edges.csv` 无 N04-F11 记录；生产边界直接执行 `journalctl`。
- 消费者：仅作未来调用方，本任务不 wiring production consumer。
- 延续现有 `RuntimeStatusProvider`/runner seam 与包风格；focused test 必须断言 exact
  `journalctl -u xray.service -n <lines> --no-pager` 命令参数。

## 允许路径与文档责任

- 产品与测试：`internal/node/xray/**`
- 文档：本文件、`docs/pm/PM08/README.md`
- 本文件保存 current、阶段事实、实现/测试/提交/PR 证据；无 archive 迁移。
- 若需跨出允许路径、迁移历史或更新 archive/index，只精确报告给 PM08，不自行越权修改。

## 错误与边界

- `journalctl` 真实命令失败必须保留原始 cause，并包含
  `module=xray/function=ReadRecentLogs/unit=xray.service/phase` context。
- `lines <= 0` 在执行命令前失败，使用 `phase=validate`；正数直接作为 `-n` 参数，不额外限制上限。
- 成功输出必须形成最小 `LogChunk`；错误输入不能执行命令。
- 不加入分页、持久化、fallback、retry、复杂校验、抽象框架或配置项。
- 不实现 HTTP/UI、IPC、streaming、task 日志库、start/stop/restart、stats、slot/deployment、
  Agent wiring、compiler、sing-box、第三 Core 抽象；不修改 shared contract/global schema。

## 证明与验证

- focused unit tests：exact 命令、成功 `LogChunk`、功能必要 `lines` 边界、错误 cause/context；不得执行真实 `journalctl`。
- 完成后运行 gofmt、focused tests（含重复与 race）、affected vet、`go test ./...`、
  `git diff --check` 和严格允许路径检查。
- 自查调用链、数据流、只读副作用和禁止范围；提交后以同一分支 push 并创建唯一产品 PR。

### 阶段证据

- 已加入 focused tests，先记录 RED（`ReadRecentLogs`/`LogChunk` 未实现导致 build failure），再实现后 GREEN：
  `go test ./internal/node/xray -run 'TestRuntimeStatusProviderReadRecentLogs' -count=1` 通过。
- `go test ./internal/node/xray -count=100`、`go test -race ./internal/node/xray -count=1`、
  `go vet ./internal/node/xray`、`go test ./...`、`go vet ./...`、gofmt 检查和 `git diff --check` 均通过。
- 当前实现路径：`internal/node/xray/recent_logs.go`、`internal/node/xray/recent_logs_test.go`；提交范围
  `f866365..140c802`，已 push 到 PR #702。

## GitHub 与交付

- PR：[ #702](https://github.com/wcyws/xui/pull/702) 已创建为 Ready-for-review；标题含 `[PM08][N04-F11]`，
  body 关联 `Closes #701` 和 tracking `#41`，列出验证与边界。
- 不合并 PR、不关闭 Issue；完成后等待 PM08 review/返修，不自行开始下一 Function。
- 任一 current、代码、Git、GitHub 或产品语义冲突，立即报告 PM08，不自行猜测。

## 历史读取边界

只按 `N04-F11`/Xray runtime 冲突精读 `docs/archive/README.md` 索引；当前索引无命中，未展开历史。
