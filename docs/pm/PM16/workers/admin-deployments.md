# 公共部署核对与同机回访

PM16-2342 集成 C29-F10，回访复用 C29-F17。唯一 W16-2368 在 /work/xui/.worktrees/w16-admin-deployments-2368 detached，基线 cdae0474 加本合同；唯一产品分支 codex/pm16-admin-workspace-2342。按 docs/README.md 唯一入口、本域 WEB 的部署和任务合同、PRODUCT 的中心保存与节点应用、Task 列表与 Controller 交付以及 12-02 中文交互、12-01 安装原文执行。配置 Astra 6.2 medium。通过 role-mailbox 向直属 PM 首报、交回。[研发任务](https://github.com/wcyws/xui/issues/2368) · [公共工作区](https://github.com/wcyws/xui/issues/2342)

从公共清单或旧 /deployments?node_id= 进入所选机器，像节点编辑器一样读取生产 reviewPush，展示同机目标、内核版本、完整最终 JSON。允许取消，无任务；显式确认只用本次已展示 review 的节点和 digest，保持后端重新核对/冲突语义。切换或迟返回不串目标，受理后重开原 Task 及日志、同机部署记录、运行观察和既有总览代理检查。保原来的手动精确刷新和合法调用、旧深链、rich history 原合同。正常生产查询走 listTaskRecords。参考并直接复用 XrayPage 核对/确认、NodeDeploymentResults、已有管理模板与原列表/确认控件。保既有实现和兼容，需调整共享读侧/组件时经 PM 向主管协调。现场来源见 #2342/7365376628、#2341/7365059852 与 7365117611。

W 可写 web/src/pages/DeploymentsPage.tsx、必要的直接部署专用 web/src/features/deployments/ 组件、web/tests/DeploymentsPage.component.test.mjs 和本合同的实际接线与验证。W 只用自己新建的本地中心和输入。在 1440 与 390 经实际内嵌页选机、核 JSON 与当次响应、确认体/原 ID、取消前后、换机和历史；保存实图、原请求/回执与 PM 用独立输入重走的方法。首次检查点为生产选机→核对→取消/确认，阻塞保原失败。实际版本和适用上游差异记在本任务。保留现有调用和全部业务，未决业务删除经直属处理。PM 自管真正 SSH/Agent/Core、运行修订和同来源实际代理；Worker 不占现场、不用前任资料。按 DELIVERY 到界交回固定提交、证据与写权；依赖或来源变化沿直属上报。PM 在独验后更新本段领域事实及获准的 STATUS，验收合入、归还单写。整套冷装重建发行沿 #2357，DD 来源沿既有决定。
