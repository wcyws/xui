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

- 状态：C02-F50 Active
- PM tracking：[#1076](https://github.com/wcyws/xui/issues/1076)
- Active Worker：C02-F50 `HandleKernelList(w,r)`；Issue
  [#1092](https://github.com/wcyws/xui/issues/1092)，branch
  `pm13/C02-F50-handle-kernel-list`，task [`workers/C02-F50.md`](workers/C02-F50.md)。目标是把已验收的
  C25-F04 接成 production `GET /api/v1/nodes/{id}/system/kernels`；router/app 共享集成面由本任务单一落盘并通知 PM00。
- 已完成能力：C25-F01 `GetSystemInfo(nodeID)`（Issue
  [#1077](https://github.com/wcyws/xui/issues/1077)，PR
  [#1078](https://github.com/wcyws/xui/pull/1078)）通过 C05-F04 `Run` 按固定顺序读取并解析 Debian
  OS ID/version、kernel、architecture、package name/version 与 systemd service unit/load/active/sub；任一
  必需命令、解析或取消失败返回零 `SystemInfo` 和保留 phase/cause 的 typed error，不使用 partial、retry、
  fallback、cache 或 Snapshot 第二数据源。
- 已完成能力：C25-F04 `ListAvailableKernels(nodeID)`（Issue
  [#1090](https://github.com/wcyws/xui/issues/1090)，PR
  [#1091](https://github.com/wcyws/xui/pull/1091)）通过 C05-F04 `Run` 按固定顺序读取 Debian 12/13 的
  可用内核包，返回排序去重的 typed non-nil 结果；无效输入、OS/provider/non-zero/cancel/parse 失败返回
  零结果并保留 typed phase/cause，操作保持只读。
- 阻塞/待协作：无。C02-F50 完成前，最终 PM16 C29-F13 仍未实现。
- 下一项：由唯一正式 Worker 完成 C02-F50，实现与证据经 PM13 验收后合并收口。
