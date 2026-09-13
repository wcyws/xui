# 文档任务接管与集成记录

XUI 专门文档任务的接管与恢复记录，工作区 /work/xui。提交位于 [PR #1168](https://github.com/wcyws/xui/pull/1168)，是否仍有待收口项先查询该 PR 与 Issue #1167 的 live 状态；已合并时不得重复集成。先读docs/README.md、USER_REQUIREMENTS和原文索引，再读本文件、REVIEW_PROGRESS.md与REVIEW_2026-09-12_OVERALL.md；不要重新通读全部历史。

## 用户范围与最新规则

- 专门处理文档，不启动产品开发/正式PM或Worker/Zcode，不删除业务代码。
- 不仅spec，覆盖Supervisor/Reviewer/PM/Worker职责、启动/交接、文档owner、PM任务、函数/调用/API及路由索引。
- 无效、过时、错误和冗余内容直接删除，不仅标记后保留；保留用户原文、仍有效接口和必要验证来源。
- 使用明确分工的辅助agent避免上下文过长，按实际全文覆盖报告；不要把ID计数当全局审查。
- 用户要求本轮尽快收尾，不中断已派任务，手动用本提示接管。所有本轮agent均已自然完成，无活动子任务需等待。

## 已完成

- Role/技能/current及18PM职责同步；旧账号、旧Supervisor终验/合并、旧等待/blocked指令清理。
- 原88份任务全文分批读取，过时内容删除，有效接口/验证精简保留；具体覆盖见报告及DOCUMENT_COVERAGE.csv。
- 中心持久化+显式Push+节点单运行配置，配置标识与实际结果闭环。
- Node A独立、Global User B跨节点；离线继续本地服务及已下发限制，恢复补账并同步，接受可能超额——用户已明确接受，勿再问。
- 删除手工槽/第三层入站额度旧目标；集成后现行534函数、1571点、788调用边，退役13项，仅保留ID替代关系；新增贡献入账与用户资格同步2项，并保留远端4项有效Function。
- 新catalog/FUNCTION_CONTRACTS.md和API_COMMANDS.md、core/CONFIG_FIELDS.md承接有效完整合同与字段；重复旧source规划、旧角色/启动/Worker包/固定测试Gate和失效报告已删除，勿恢复。
- Node业务证书私钥本地生成已补回；健康/周期重置/重启限制重施加与评估执行分工已复核修文。
- 全部调用边/反向caller、18PM IDs/count/points独立验证通过，455处Markdown目标/锚点检查无缺失，git diff --check通过。不是业务实现或端到端验收。

## 已完成用户裁决

1. 用户 B 重置后的离线迟报用量按中心收到时间计入新周期，接受迟报占用新周期额度。
2. SSH 首次接入自动记录 host key；已记录密钥或地址变化后须由 UI 确认。

两项已写入 PRODUCT、ARCHITECTURE、PM02/03/10 与相关目录/API；本次接管按 current 权威顺序移除“尚未答复”的残留，不再次询问用户。

## 工作区与边界

共享本地 HEAD 保持 `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`；它不是远端当前代码基线。原始212项状态/patch/文件/哈希保存在 `/tmp/xui-docs-preserve-20260912-01a09617`，已有文档与前任 assigned worktree 原样保全，禁止 reset/clean 或覆盖。

集成以 fresh origin/main 为父提交，通过独立 Git index 构造纯文档树，不 checkout/merge/rebase 共享工作树。远端有效用户原文、任务合同和交付记录保留；唯一生命周期证据见 [Issue #1167](https://github.com/wcyws/xui/issues/1167)。文档变更不等于业务代码或端到端验证完成。

2026-09-13 用户指定 capi Supervisor `01a09821-6930-72f2-a5d8-9f81ae36058a` 接替因额度及账号模型错误中断的 root Supervisor `01a09617-d2f8-7d01-ad41-2b302b12d828`。当前用户自己的环境、模型和权限已核对；root 原任务与共享工作区保留。本次 214 项接管快照另存 `/home/capi/.codex/task-artifacts/xui-docs-1167-20260913`。后续先核对 STATUS 与 Issue #1167 的 live GitHub 证据；不得从此交接记录恢复旧开发派遣。
