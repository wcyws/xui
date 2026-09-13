# 2026-09-13 Zcode 异步入口与 Supervisor 交接提醒

来源：Supervisor 任务 01a09af2-cdaa-7fe0-9c10-942574f87528。以下保全用户原文，不替代 current 协议。

> 现在zcode什么情况, 你之前针对zcode做过一轮调整优化了对吧?

> 继续

> zcode应该是异步交接? 我只需要写固定提示词给zcode即可对吗, 然后你也是异步验收?

> 你是否应该交接了? 而且当前zcode提示词怎么是这个? 不应该是文档记录的吗

处理：固定启动提示唯一引用 core/ZCODE_COLLABORATION.md 的“启动独立 Zcode 执行端”，不维护另一版；双方通过 GitHub 异步交接，Supervisor 自然检查并交对应 PM 验收。此前回复复制的是文档文本、仅调整换行，但漏标出处。全部已派 PM 返回后立即完成已开始的正式 Supervisor 交接，不再启动 Function。

## 返回发现责任补充

来源：Supervisor 任务 01a09b40-cf12-7fe0-bab8-0e2f940c572d。

> zcode已返回,  现在是怎么异步交互的, 有保证能及时发现吗

> 我不希望由我来每次提醒你

处理：Supervisor 对主动发现和安排验收负责，不把用户提醒当触发条件。持续履职中等待 PM 的正常监控轮次也检查公开返回队列；正式交接明确待验收项、固定 head 和 owning PM。现有工具没有 Zcode 到 Codex 的实时唤醒通道，不声称已建立后台定时通知。本次 #291/#1265 已核对 codex-review 和 fixed head，验收责任 PM06；不能以 Zcode 自报检查代替 PM 独立验收。
