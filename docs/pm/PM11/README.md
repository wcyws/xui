# PM11 — Encrypted Relay & Repository

- 范围：23 Functions / 63 Points；Role/Worker 通用规则见 `routes/PM_INDEX.md` 与 `core/DELIVERY.md`。

## 任务目标

实现加密入口/落地 Relay、Relay Repository、部署顺序和 REST adapters。

## 边界

**负责：**
- `internal/controller/relay`
- `internal/controller/httpapi/relay`
- `internal/controller/store/relay`
- `migrations/controller/relay`

**不负责：**
- 公网订阅和商业中转服务
- 证书签发
- 复杂路由系统

**协作：** 消费 PM00 platform/store、PM04 client、PM17 draft、PM05 protocol、PM06 compiler 与 PM07 deployment；主要向 PM00、PM17、PM05、PM04、PM07 提供能力。精确调用边查 active catalog，Reference 查 `core/REFERENCES.md`。


## 当前状态

- 状态：未启动
- 当前任务：无
- 已完成能力：无
- 阻塞/待协作：无
- 下一项：启动前 fresh 核对 active catalog、代码、Issue/PR/branch 和 Zcode ownership，再选择本领域唯一 ready leaf。
