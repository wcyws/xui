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

- 状态：未启动
- 当前任务：无
- 已完成能力：无
- 阻塞/待协作：C25-F01 不存在用户裁决 blocker；它消费已交付 C05-F04 `Run`，不引入 Snapshot
  repository 或第二数据源。PM13 可从即时命令冻结最小 `SystemInfo`：`/etc/os-release` 的 ID/VERSION_ID、
  `uname -r`、`uname -m`、`dpkg-query` 的 package/version 列表，以及 `systemctl list-units --type=service
  --all` 的 unit/load/active/sub 列表。任一必需采集或解析失败返回零 `SystemInfo` 与保留 phase/cause 的 typed
  error；不拼装 partial success。字段、数据源和失败语义均为现有产品目标与 direct edge 的技术合同，不是
  用户业务选择。
- 下一项：启动前 fresh 核对 active catalog、代码、Issue/PR/branch 和 Zcode ownership，再选择本领域唯一 ready leaf。
