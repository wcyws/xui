# XUI role-mailbox

XUI 附属的 Codex Role 通信工具。统一安装、使用、验证说明只在
[CODEX_ROLE_WORKFLOW](../../docs/core/CODEX_ROLE_WORKFLOW.md)，职责与模型只在
[DELIVERY](../../docs/core/DELIVERY.md)。源码随项目版本化，运行依赖和各工作树共享的消息箱在项目 `.local/role-mailbox/`。

创建与继任的模型版本、默认值及上限由创建者按 DELIVERY 选定，操作见[创建与启动](../../docs/core/CODEX_ROLE_WORKFLOW.md#创建与启动)。工具传递请求中的 model/effort 并核实际配置，不自动替换既有对话或历史请求；规则发布本身不触发换模。

Reviewer读取管理者控制链时取[有界只读核查](../../docs/core/CODEX_ROLE_WORKFLOW.md#reviewer有界只读核查)；
升级先migrate，既有Role不自动取得权限。status的登记目标/历史诊断与当前live事实分组见同页通信章节。

工具维护时按[验证记录](../../docs/archive/2026-10-03_ROLE_EVENT_PUSH_VALIDATION.md)定位行为测试、独立原生TEST及已知消费竞态；
跨Linux用户服务路由的复现与root/capi原生TEST证据见[#1845](https://github.com/wcyws/xui/issues/1845)。
全链跨账号继任（含Worker/Reviewer）、原指令读取及在途换绑门槛的隔离/原生TEST证据见[#1847](https://github.com/wcyws/xui/issues/1847)，行为回归位于`test_runtimes.py`。
日常Role不加载这些实验。`live_test.py`使用新独立测试目录，默认观察完整300秒正常检查；
测试和仓库交付不代表生产安装，实际启用范围与后续核查取[部署记录](../../docs/archive/2026-10-03_ROLE_EVENT_PUSH_DEPLOYMENT.md)。

收口与继任分别取[close](../../docs/core/CODEX_ROLE_WORKFLOW.md#收口与自动交接)和[同任务继任](../../docs/core/CODEX_ROLE_WORKFLOW.md#同任务继任与账号切换)；参数与行为不在此重复。
`test_handoff_check.py`、`test_closeout.py`、`test_runtimes.py`覆盖接续登记、active交回、真实冲突、暂停、队列未知结果与归档分离；
原生验证及发布证据见[#2052](https://github.com/wcyws/xui/issues/2052)，协议替身测试不当作实际唤醒。

创建请求的本任区间及续任提醒取[创建与启动](../../docs/core/CODEX_ROLE_WORKFLOW.md#创建与启动)；
`test_work_interval.py`覆盖缺区间时零创建、首turn/原结果传递和消息入口提示，语义判断仍归Role。

顶层接续、真实本地等待及通知不自循环由`test_supervisor_continuation.py`覆盖；对应独立原生验证取[工具维护与验证](../../docs/core/CODEX_ROLE_WORKFLOW.md#工具维护与验证)。
