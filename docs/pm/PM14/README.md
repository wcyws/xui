# PM14 — DD/Reinstall & Backup/Restore

- 范围：16 Functions / 93 Points；Role/Worker 通用规则见 `routes/PM_INDEX.md` 与 `core/DELIVERY.md`。

## 任务目标

实现 Controller/Node 备份恢复、DD 状态机、重连、重新 Bootstrap 和状态恢复。

## 边界

**负责：**
- `internal/controller/dd`
- `internal/controller/backup`
- `internal/controller/httpapi/recovery`

**不负责：**
- 常规系统升级
- 云厂商全生命周期管理
- 自动执行破坏性动作

**协作：** 消费 PM00 task/store、PM03 transport/bootstrap、PM17 import/export、PM09 telemetry/probe 与必要的 PM12 certificate restore；主要向 PM03、PM00、PM17、PM09 提供能力。精确调用边查 active catalog，Reference 查 `core/REFERENCES.md`。


## 当前状态

- 状态：C27-F01 实施中
- tracking：[#1081](https://github.com/wcyws/xui/issues/1081)
- 当前任务：C27-F01 `BackupController()`；Function Issue
  [#1082](https://github.com/wcyws/xui/issues/1082)，branch
  `pm14/C27-F01-backup-controller`，task
  [`workers/C27-F01.md`](workers/C27-F01.md)。
- Active Worker：待本 task/branch 基线提交后创建并 fresh 核验。
- 已完成能力：无
- 阻塞/待协作：无
- 下游边界：本轮只生成供后续 backup/import/export HTTP API、task handler 与 UI 下载链消费的内部
  Controller backup Artifact；不宣称这些 consumer 已接入。
- 下一项：验收 C27-F01 fixed head，完成普通产品 PR 合并与 lifecycle 收口。
