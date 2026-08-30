# PM15 — Reuse, Static Export & Template Repository

- 范围：33 Functions / 91 Points；Role/Worker 通用规则见 `routes/PM_INDEX.md` 与 `core/DELIVERY.md`。

## 任务目标

实现 Template/Clone/Copy、Template Repository、分享链接、静态订阅和导出 REST。

## 边界

**负责：**
- `internal/controller/templates`
- `internal/controller/export`
- `internal/controller/httpapi/templates`
- `internal/controller/httpapi/export`
- `internal/controller/store/templates`
- `migrations/controller/templates`

**不负责：**
- 公网订阅服务
- 模板自动覆盖节点
- Xray 字段事实定义

**协作：** 消费 PM00 platform/store、PM02 inventory、PM04 client、PM17 draft 与 PM05 protocol；主要向 PM00、PM17、PM05、PM04、PM02 提供能力。精确调用边查 active catalog，Reference 查 `core/REFERENCES.md`。


## 当前状态

- 状态：未启动
- 当前任务：无
- 已完成能力：无
- 阻塞/待协作：无
- 下一项：启动前 fresh 核对 active catalog、代码、Issue/PR/branch 和 Zcode ownership，再选择本领域唯一 ready leaf。
