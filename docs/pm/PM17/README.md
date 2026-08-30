# PM17 — Drafts, Revisions & Configuration Workspace

- 范围：23 Functions / 65 Points；Role/Worker 通用规则见 `routes/PM_INDEX.md` 与 `core/DELIVERY.md`。

## 任务目标

实现 Node Draft/Revision 生命周期、校验/编译预览/差异及 Draft Repository/REST adapters。

## 边界

**负责：**
- `internal/controller/drafts`
- `internal/controller/httpapi/drafts`
- `internal/controller/store/drafts`
- `migrations/controller/drafts`

**不负责：**
- 全局 Client 身份管理
- 最终 Xray 字段事实
- 部署执行

**协作：** 消费 PM00 platform/store、PM05 IR 和 PM06 compiler；向 PM15、PM07、PM11、PM04、PM14 等提供 Draft/Revision 能力。Repository/patch 可先行，preview/final JSON/Diff 再接 compiler；精确调用边查 active catalog，Reference 查 `core/REFERENCES.md`。


## 当前状态

- 状态：未启动
- 当前任务：无
- 已完成能力：无
- 阻塞/待协作：无
- 下一项：启动前 fresh 核对 active catalog、代码、Issue/PR/branch 和 Zcode ownership，再选择本领域唯一 ready leaf。
