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

- 状态：N09-F06 已 Ready，等待 PM12 对固定 PR head 验收。
- Active/Ready Worker：N09-F06（Issue #1031）；分支 `pm12/n09-f06-reload-xray-after-renew`；PR #1032；实现提交 `61403c011c71eb1e4dc2359e6943b6b3498526bb`，固定验收 head 以 PR #1032 的 live `headRefOid` 为准。
- 当前能力：`internal/node/cert` 已提供 `ReloadXrayAfterRenew(ctx)`，一次调用 PM08 `RestartActive(ctx)` 并保留下层错误；尚未接入 N09-F03 或 composition root。
- 依赖：已交付的 PM08 N04-F04 `RuntimeStatusProvider.RestartActive`。无 blocker，无授权未完成债。Controller HTTPS 仍只接受显式 PEM JSON/env 输入，不以本能力作为隐式来源。
