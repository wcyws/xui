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

- 状态：领域 current，无 Active Worker
- tracking：[#1081](https://github.com/wcyws/xui/issues/1081)
- 当前任务：无
- Active Worker：无
- 已完成能力：C27-F01 `BackupController()` 已提供内部 Controller SQLite backup Artifact leaf：为每次调用
  创建唯一临时输出，恰好调用一次 C01-F03，一致性快照可由后续 consumer 读取；成功 Artifact 保留供调用方
  消费后清理，失败返回零值、保留 provider cause 并回收临时输出。实现证据见
  [`workers/C27-F01.md`](workers/C27-F01.md) 与 [PR #1083](https://github.com/wcyws/xui/pull/1083)。
- 阻塞/待协作：无
- 下游边界：backup/import/export HTTP API、task handler、artifact registry 与 UI 下载尚未接入；Restore、DD、
  配置文件打包和 archive 格式也未包含在 C27-F01。
- 下一项：下一次恢复时 fresh 核对 catalog、代码、Issue/PR/branch 和 Zcode ownership，再选择本领域唯一
  ready leaf。
