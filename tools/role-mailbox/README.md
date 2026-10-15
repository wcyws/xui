# XUI role-mailbox

XUI 附属的 Codex Role 通信工具。统一安装、使用、验证说明只在
[CODEX_ROLE_WORKFLOW](../../docs/core/CODEX_ROLE_WORKFLOW.md)，职责与模型只在
[DELIVERY](../../docs/core/DELIVERY.md)。源码随项目版本化，运行依赖和各工作树共享的消息箱在项目 `.local/role-mailbox/`。

Reviewer读取管理者控制链时取[有界只读核查](../../docs/core/CODEX_ROLE_WORKFLOW.md#reviewer有界只读核查)；
升级先migrate，既有Role不自动取得权限。status的登记目标/历史诊断与当前live事实分组见同页通信章节。

工具维护时按[验证记录](../../docs/archive/2026-10-03_ROLE_EVENT_PUSH_VALIDATION.md)定位行为测试、独立原生TEST及已知消费竞态；
跨Linux用户服务路由的复现与root/capi原生TEST证据见[#1845](https://github.com/wcyws/xui/issues/1845)。
全链跨账号继任（含Worker/Reviewer）、原指令读取及在途换绑门槛的隔离/原生TEST证据见[#1847](https://github.com/wcyws/xui/issues/1847)，行为回归位于`test_runtimes.py`。
日常Role不加载这些实验。`live_test.py`使用新独立测试目录，默认观察完整300秒正常检查；
测试和仓库交付不代表生产安装，实际启用范围与后续核查取[部署记录](../../docs/archive/2026-10-03_ROLE_EVENT_PUSH_DEPLOYMENT.md)。

正常收口/继任用统一`close`/`finish-handoff`，业务验收、绑定和归档分别返回。
`create --successor`在原ID落盘时登记接续；`defer-handoff --release --evidence`记录有权owner已交清的对应turn职责。
归档独立持久保存，由原命令或同一五分钟check核原ID/cwd/service后完成，不挡已交清职责的接管或继续；
unknown保留原提交，不恢复accepted或重放任务。参数和操作边界唯一见WORKFLOW。
`test_handoff_check.py`、`test_closeout.py`、`test_runtimes.py`覆盖接续登记、active交回、真实冲突、暂停、队列未知结果与归档分离；
原生验证及发布证据见[#2052](https://github.com/wcyws/xui/issues/2052)，协议替身测试不当作实际唤醒。
