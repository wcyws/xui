# 2026-10-03 Role事件推送部署与观察

本页是一次部署证据，不是第二套操作规则；日常使用返回[CODEX_ROLE_WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)。任务与后续观察只取[#1821](https://github.com/wcyws/xui/issues/1821)，原实现与独立TEST取[#1818](https://github.com/wcyws/xui/issues/1818)。

## 用户原文

> 接下来请你全部同步/部署进去, 我会手动启动supervisor, 你持续监控一轮, 看是否还有疏漏, 或者需要优化的地方

框架实现负责人负责部署和观察；用户手动启动产品Supervisor。部署不成为接管或自动唤醒产品Role的授权。

## 部署证据

2026-10-03 14:15:54 UTC核验，共享根与实现工作区基线为`eb6d9cba`，包含已合并框架PR #1819。共享根干净；后续#1820未改框架工具。执行共享入口`/work/xui/tools/role-mailbox/setup.sh --install-check`，复用既有venv和cron服务。

- 迁移前以SQLite backup API备份。迁移后逐表、逐行比较所有原字段：149条Role、633条消息、328条指令完全相等；SQLite `integrity_check=ok`。
- 149个旧Role全部`paused=1`，SUPERVISOR原绑定不变；新增notifications为空。两条历史working Worker的直属PM均已accepted，未恢复或改写。
- 原crontab其他行完整保留，唯一项目检查项指向共享canonical入口，每十分钟执行`check --quiet`；cron服务RUNNING。
- 直接执行一次生产`check --quiet`，退出0且stdout/stderr均为空。部署前后SUPERVISOR仍是同一原生turn，没有新增turn；该turn在部署前已inProgress，本任务没有启动或中断它。

完整本机证据和备份保留在实施工作区`.local/role-framework-handoff/deployment/`的`before.sqlite3`、`before.json`、`crontab-before.txt`和`verification.json`。数据库备份不入库。

## 观察边界

上述证明安装、数据保留和暂停期间的静默检查，不冒充恢复后完整产品链验证。用户手动启动后按当前操作文档接管/解除当前任务暂停，框架实现会话只观察实际绑定、必要原生turn摘要、消息与投递记录；不替代产品管理、验收或自动启动。首轮实际事件、处理、静默及发现的问题记录在#1821，避免为每次观察复制current状态。
