# PM13 — System Operations

- 范围：30 Functions / 90 Points；Role/Worker 通用规则见 `routes/PM_INDEX.md` 与 `core/DELIVERY.md`。

## 任务目标

实现 Debian apt/kernel/tuning/custom command 的 Controller/Node 垂直功能和 REST/IPC adapters。

## 边界

**负责：**
- `internal/controller/systemops`
- `internal/controller/httpapi/systemops`
- `internal/node/systemops`
- `internal/node/ipc/systemops`

**不负责：**
- DD/重装
- 任意远程命令平台
- 企业审计系统

**协作：** 消费 PM00 task、PM01 node platform、PM03 transport 与 PM09 event；主要向 PM01、PM03、PM00、PM09 提供能力。精确调用边查 active catalog，Reference 查 `core/REFERENCES.md`。


## 当前状态

- 状态：C25-F04 Ready handoff，等待 PM13 验收与合并
- PM tracking：[#1076](https://github.com/wcyws/xui/issues/1076)
- 当前任务：C25-F04 `ListAvailableKernels(nodeID)`；Worker Issue
  [#1090](https://github.com/wcyws/xui/issues/1090)，branch
  `pm13/C25-F04-list-available-kernels`，task
  [`workers/C25-F04.md`](workers/C25-F04.md)。Active Worker：Session
  `01a07695-4b00-74d2-a5ab-671b963ca13d`，branch
  `pm13/C25-F04-list-available-kernels`，commit `3669c17`，PR
  [#1091](https://github.com/wcyws/xui/pull/1091)。
- 已完成能力：C25-F01 `GetSystemInfo(nodeID)`（Issue
  [#1077](https://github.com/wcyws/xui/issues/1077)，PR
  [#1078](https://github.com/wcyws/xui/pull/1078)）通过 C05-F04 `Run` 按固定顺序读取并解析 Debian
  OS ID/version、kernel、architecture、package name/version 与 systemd service unit/load/active/sub；任一
  必需命令、解析或取消失败返回零 `SystemInfo` 和保留 phase/cause 的 typed error，不使用 partial、retry、
  fallback、cache 或 Snapshot 第二数据源。
- 阻塞/待协作：无。C25-F04 消费已实现的 C05-F04 `Run`；PR #1091 待 PM13 验收与合并；直接 consumer C02-F50 与最终 PM16 C29-F13
  尚未实现，本 Function 不宣称用户可达。
- 下一步：PM13 fresh 验收并合并 PR #1091，随后完成 Issue/branch/worktree/Session 收口。
