# 从部署应用找回同一手动下发任务 #2263

[任务 #2263](https://github.com/wcyws/xui/issues/2263) · [PM16 #5](https://github.com/wcyws/xui/issues/5) · [主管 #1403](https://github.com/wcyws/xui/issues/1403)

Integrating PM `PM16-2263` 直属 `SUPERVISOR`，负责 C29-F10、既有 C29-F17 消费的独立验收、唯一产品 PR 与固定发行。唯一 Worker `WORKER-PM16-2263` 只向 `PM16-2263` 交回。产品基线 `b05e3ea223064e4c1ede364b57467a499860f66b`，唯一产品分支 `codex/pm16-deploy-task-return-2263`。Worker 在 `/work/xui/.worktrees/w16-deploy-task-return-2263` 从含本文的冻结提交 detached 启动，返回提交。模型 `gpt-6.2-sol/max`，适用于已知路由和数据合同下的小型页面修正。

按 [唯一启动链](../../../README.md) 完成 current 核对。本文是 Worker route。完整读 PRODUCT 的[中心保存与节点应用](../../../core/PRODUCT.md#中心保存与节点应用)和 [Task 列表 API ownership](../../../core/PRODUCT.md#task-列表-api-ownership)、[C29-F10](../../../catalog/FUNCTION_CONTRACTS.md#c29-f10--deploymentspage) 与 [C29-F17](../../../catalog/FUNCTION_CONTRACTS.md#c29-f17--taskspage)、[原下发合同](saved-config-push-ui.md)及其现存直接实现。用 [统一 mailbox](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑) 核实际身份、认证、cwd、HEAD、模型/权限、上下级与区间，首报 status。所有 Git 及 wrapper 带 `gc.auto=0` 和 `maintenance.auto=false`，fetch 加 `--no-auto-maintenance`。

## 可验收结果

1. 在正常 `/deployments` 显式选节点并手动点击“下发已保存配置”。HTTP 202 返回原 `TaskRecord` 后，“最近受理的任务”可直接进入 `/tasks?task_id=<编码的本次原ID>`。链接可收藏、重开，跟随最近一次实际受理的原 ID。下发受理、手动刷新和失败提示仍取原状态。
2. 从部署页离开再进入，或直接重开 `/deployments`，不用重新下发，就能看到清楚的“任务记录”入口。说明如何在原最近 20 条中按“下发节点配置”、节点 ID、时间和任务 ID 识别并打开原记录。入口可在未受理、已受理和原部署记录不可读时使用。超过最近列表范围时可用此前收藏的精确链接。
3. 两条路径回到同一原任务详情，使用原九字段、opaque payload 和独立日志。页面说明部署记录的读取失败和本次任务结果各有含义，本次任务结果只描述该次下发，节点当前运行状态另行查看。导航和读取不触发新的下发、重试或运行确认。

`/deployments` 调 `pushNodeConfig` → 原 PM07 下发入口的 `POST {}`、持久 queued ID。原 `getTaskRecord` 负责手动刷新。`/tasks` 由 C29-F17 通过 PM00 的 `GET /api/v1/tasks?limit=20` 读取近期记录，原 query 选择触发精确 GET 及独立 `/events`。生产 `listTasks` 仍为原 rich history 的 unavailable；mock、真实错误、手动刷新、读写生命周期及保存与下发的区别沿原合同。无新的 Task API、列表分页、历史写入、聚合、节点运行确认或前端存储。

## 复用和边界

复用基线 `b05e3ea2` 的 `web/src/features/relay/RelayPanel.tsx` 中 `RelayTask` 和 `web/src/pages/SystemPage.tsx` 的 `/tasks?task_id=${encodeURIComponent(id)}` 原任务链接，以及 `web/src/pages/TasksPage.tsx` 的 query 路由、原列表和原详情。3x-ui 的 `frontend/src/pages/index/IndexPage.tsx` 在固定 `2730e4d0` 与上游 `5297fd3c` 均把显式 stop/restart 与后续 refresh 分开调用；上游无适用的持久原任务导航，直接采用 XUI 已有链接和读取流程，保留 XUI 的显式手动刷新。

Worker 的 tracked 写入仅 `web/src/pages/DeploymentsPage.tsx` 与 `web/tests/DeploymentsPage.component.test.mjs`。必要临时材料只放本人 assigned `.local/`。PM 单写本文、[PM16 README](../README.md) 和 [PM00 的本次固定发行说明](../../PM00/CONTROLLER_DEPLOYMENT.md)。既有安装脚本、旧发行、#2250、VM23、两试用和旧 Worker 由原链保管。主管只收 PM 正式脱敏结果和仓库源码。

## 所需证据与本任工作区间

Worker 以原组件测试证明受理链接使用原编码 ID、重新挂载仍可进入 `/tasks`、读错和原 rich 区域保持、导航本身无额外 POST；运行定向测试和 typecheck。交回 exact commit、独立正常验证可复用的最小浏览器操作及预期、现有测试命令、实际已测与未测。首次有实际集成证据时 checkpoint。若暂无自己的实机，组件验证按原 fixture 如实标明，PM 亲跑正常生产入口的真实任务。无需搭第二个远端验证环境。

PM 用独立资源和正常嵌入式 SPA 验证一次显式下发获 202、点击精确详情读取原 ID、离开重开部署后用页面入口从原列表选择同 ID，核实际结果及找回全程新增下发为零；以原请求/结果、原日志和页面实见相互核对。复用 [#2260 固定版正式脱敏结果](https://github.com/wcyws/xui/issues/2260#issuecomment-7080179526) 对节点成功执行的证明。产品与领域说明沿唯一 PR，固定安装包沿原 `Dockerfile`、`tools/release/controller/package.sh` 和 `install.sh` 验证、发布。

本任只交上述一个导航结果。Worker 完成、正式 delivered、自然结束后由 PM 独立验收与归档。PM 本任到正常入口独验、合并、可安装固定版、直属 W 收口和向主管正式脱敏交付。北京时间 **2026 年 11 月 23 日 00:00** 是两级及所有继任共同的最迟收口点。提早留出单写交回、实际归档及主管定稿时间。涉及 Task 历史/运行确认、越权写入、原保管资源、验证材料显著增长、时间余量不足或上下文承压时立即沿直属链复核。到界未完成，留原结果、未验项、分支和单写者，依原链交回，保留原 Task 和持久证据。
