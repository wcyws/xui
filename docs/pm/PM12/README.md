# PM12 — Domain, Cloudflare & Certificate Autonomy

- 范围：39 Functions / 109 Points；Role/Worker 通用规则见 `routes/PM_INDEX.md` 与 `core/DELIVERY.md`。

## 任务目标

实现域名、Cloudflare、证书 Profile/Repository、Node ACME 自治和 REST/IPC adapters。

## 边界

**负责：**
- `internal/controller/certificates`
- `internal/controller/httpapi/certificates`
- `internal/controller/store/cloudflare`
- `internal/controller/store/certificates`
- `migrations/controller/certificates`
- `internal/node/cert`
- `internal/node/ipc/certificates`

**不负责：**
- 中心代替 Node 自治续签
- 通用 DNS 托管平台
- 中转编排

**协作：** 消费 PM00/PM01/PM02/PM03、PM17 draft、PM05/PM06 Xray 与 PM08 reload；主要向 PM01/PM09 及对应 Controller adapters 提供能力。精确调用边查 active catalog，Reference 查 `core/REFERENCES.md`。


## 当前状态

- 状态：未启动
- 当前任务：无
- 已完成能力：无
- 阻塞/待协作：无。Controller HTTPS 已冻结为显式 PEM JSON/env 输入；PM12 的 Node ACME 自治不是其隐式来源，也不得生成或信任 fake certificate。
- 下一项：启动前 fresh 核对 active catalog、代码、Issue/PR/branch 和 Zcode ownership，再选择本领域唯一 ready leaf。
