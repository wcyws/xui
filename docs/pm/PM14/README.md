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

- 状态：未启动
- 当前任务：无
- 已完成能力：无
- 阻塞/待协作：无
- 下一项：启动前 fresh 核对 active catalog、代码、Issue/PR/branch 和 Zcode ownership，再选择本领域唯一 ready leaf。
