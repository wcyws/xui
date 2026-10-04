# 2026-10-03 Role事件推送部署与观察

本页集中部署与运行核查证据，不是第二套操作规则；日常使用返回[CODEX_ROLE_WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)。部署与首轮观察取[#1821](https://github.com/wcyws/xui/issues/1821)，10月4日整夜核查取[#1840](https://github.com/wcyws/xui/issues/1840)，原实现与独立TEST取[#1818](https://github.com/wcyws/xui/issues/1818)。

## 用户原文

> 接下来请你全部同步/部署进去, 我会手动启动supervisor, 你持续监控一轮, 看是否还有疏漏, 或者需要优化的地方

框架实现负责人负责部署和观察；用户手动启动产品Supervisor。部署不成为接管或自动唤醒产品Role的授权。

2026-10-04用户后续原文：

> 昨天跑了一晚上, 请你再检查一下,  没有问题就把文档工作做好(按规则), 如果有优化项可以给我看看

## 部署证据

2026-10-03 14:15:54 UTC核验，共享根与实现工作区基线为`eb6d9cba`，包含已合并框架PR #1819。共享根干净；后续#1820未改框架工具。执行共享入口`/work/xui/tools/role-mailbox/setup.sh --install-check`，复用既有venv和cron服务。

- 迁移前以SQLite backup API备份。迁移后逐表、逐行比较所有原字段：149条Role、633条消息、328条指令完全相等；SQLite `integrity_check=ok`。
- 149个旧Role全部`paused=1`，SUPERVISOR原绑定不变；新增notifications为空。两条历史working Worker的直属PM均已accepted，未恢复或改写。
- 原crontab其他行完整保留，唯一项目检查项指向共享canonical入口，每十分钟执行`check --quiet`；cron服务RUNNING。
- 直接执行一次生产`check --quiet`，退出0且stdout/stderr均为空。部署前后SUPERVISOR仍是同一原生turn，没有新增turn；该turn在部署前已inProgress，本任务没有启动或中断它。

完整本机证据和备份保留在实施工作区`.local/role-framework-handoff/deployment/`的`before.sqlite3`、`before.json`、`crontab-before.txt`和`verification.json`。数据库备份不入库。

## 首轮恢复后观察

用户手动启动Supervisor并另行授权产品恢复后，原Role自行接管/解除暂停。北京时间10月3日23:42核验：Reviewer、PM09-1823与其Worker均已accepted并在精确cwd的归档列表读回；六条重要事件由正确直属上级处理，当前原生本集成pending=0。真实steer/普通ack不唤醒上级，两层管理者只等待下级时自然结束；包含完整十分钟以上正常静默。产品PR #1824已合并，部署观察#1821已关闭；[完整终包](https://github.com/wcyws/xui/issues/1821#issuecomment-5970700552)保留精确事件及验证边界。

## 10月4日整夜核查

固定核查窗口为北京时间10月3日23:42至10月4日09:47，消息范围643–694；代码基线`1ce67039`。这是事后读取持久记录和必要原生元数据，不是整夜实时录制或产品重新验收。

| 核查项 | 结果 |
|---|---|
| 业务推进 | 新增7个PM能力及各自Worker完成；产品PR #1826/#1828/#1830/#1832/#1834/#1836/#1839均MERGED，消息箱均accepted。另一个Node A Reviewer已accepted |
| 重要消息 | 40条：20 checkpoint、15 delivered、5 decision，全部handled、接收者均为直属上级；无未分配通知的重要消息 |
| 通知 | 39条承载40条事件；646/647共用一条提醒。27 retired、5 consumed、7 cancelled；7次取消对应8条已处理消息，不是漏投 |
| 普通回执 | 12条ack_handled均无notification_id；12条显式指令均transport=accepted、receipt=handled，无传输error |
| 生命周期 | 部署后已结束的18个Role全部accepted/paused、最新turn completed且error为空，并在各自精确cwd的归档列表命中；两次Supervisor换任的旧thread均归档 |
| 运行检查 | 唯一项目cron仍在，既有cron服务RUNNING，check.log为0字节；check_error/anomaly_key为空，无待处理重要消息。当前Supervisor和Reviewer原生本集成pending均为0 |
| 模型 | 实际使用Sol high/xhigh/max和Astra medium，符合各Role允许档；默认矩阵及框架工具自部署后未改，不是所有任务固定使用Astra |

核查时现任Supervisor已自然结束，现有Reviewer继续执行；后续手动交接安排取当前用户授权与Role事实，本页不冻结产品状态。

### 已证遗漏与处理

PM10-1829只有范围冻结checkpoint658和最终delivered663，缺少单独的PM能力级集成checkpoint；Worker检查点660、交付662及PM最终独立验收均已闭合。其余6个新PM均有范围冻结和能力级集成检查点。因此本窗口覆盖了应有21处检查点中的20处；这是生产者阶段报告遗漏，不是queue丢失，也不能以最终交付抹去中途纠偏机会的缺失。

该遗漏已通过[PM执行责任](../routes/PM_INDEX.md#pm-执行责任)的顺序修正处理，未补发已accepted任务。检查点规则只取[DELIVERY](../core/DELIVERY.md#能力检查点)；用户原文、批准建议与复核证据见[#1842](https://github.com/wcyws/xui/issues/1842)。

### 证据与限制

实施工作区`.local/role-framework-handoff/overnight-20261004/`保存固定数据库只读导出`database.json`、原生摘要及精确归档核对`native.json`、当次日志副本与`current-supervisor.json`；精确交付取#1840。没有扫描其他Role未提交差异、读取完整聊天或向产品Role发消息。

本次没有发现传输/生命周期故障；空日志不等于逐次cron执行审计，也不证明整夜零token或不存在未报告的语义偏移。没有在生产注入失败/重启；daemon重启、暂停原生消费竞态等边界继续按原独立TEST记录披露。
