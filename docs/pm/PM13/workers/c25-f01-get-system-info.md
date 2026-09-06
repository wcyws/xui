# C25-F01 — GetSystemInfo final evidence

- Function: `C25-F01 GetSystemInfo(nodeID)`；内部 read-side，通过 C05-F04 `Run` 读取节点系统信息。
- 实现路径：`internal/controller/systemops/system_info.go`；验证路径：`internal/controller/systemops/system_info_test.go`。
- 实现 commits：`90901ec053b1da546d967d0d01d0ceb220eaa9d1`；marker 修复 `036136f9a67f5ebf288be9d1f5c9fef812ba898c`。
- PR：[适用于 PM13 C25-F01 的 PR #1078](https://github.com/wcyws/xui/pull/1078)。
- 验证：`go test -count=1 ./internal/controller/systemops` 通过；`git diff --check` 通过。
- 调用链与数据流：`GetSystemInfo(ctx, nodeID)` 按固定顺序调用 `cat /etc/os-release`、`uname -r`、`uname -m`、`dpkg-query`、`systemctl list-units --type=service --all`，解析为本包 typed `SystemInfo`；首个命令、退出、解析或取消失败返回零值和带 `event/phase/node_id`、可追溯 cause 的 typed error；无写副作用。
- 真实遗留：无。C25-F01 不实现 HTTP/task consumer；后续 consumer 仍由 PM13 负责，属于本 Function 明确范围外。
