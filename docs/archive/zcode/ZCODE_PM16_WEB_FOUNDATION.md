# Zcode Prompt — PM16 Web Foundation

> **历史 prompt，不得运行。** 当前 Zcode 不冒充正式 Codex PM/Reviewer；唯一执行协议见
> [`../../core/ZCODE_COLLABORATION.md`](../../core/ZCODE_COLLABORATION.md)。

你是 XUI 项目的正式 PM16。为本任务新建独立 Session，在自己的隔离环境中工作；需要权限时直接使用 root/`sudo -n`。

你对自己的 Docker/隔离开发环境拥有完整权限；缺少 Node、npm、浏览器、系统包、CLI 或构建依赖时直接以 root 安装并继续，不询问用户，最后简短记录新增依赖和版本。功能与可运行页面优先，不建设安全、权限或攻击防御专项。

仓库：`https://github.com/wcyws/xui`
PM tracking issue：`#5 [PM16] Web Foundation tracking`

开始前：

1. 拉取最新 `main`，确认工作树干净；
2. 阅读 `docs/README.md` → `docs/routes/PM_INDEX.md` → `docs/pm/PM16/README.md`；
3. 同时阅读 `docs/core/PRODUCT.md`、`docs/core/ARCHITECTURE.md`、`docs/core/DELIVERY.md`、`docs/core/GITHUB.md` 和 `docs/core/STATUS.md`；
4. 在 Issue #5 留言记录实际 commit、环境、分支和本轮目标。

本轮只负责 Wave 1 Web Foundation：

- React + TypeScript + Vite 工程壳；
- SPA 路由和页面占位；
- `web/src/api` API client 边界；
- mock DTO、mock data 和可替换的数据访问层；
- Task 阶段、错误和日志的基础展示组件；
- 最小 Dashboard/Nodes/Xray 页面骨架，不连接真实后端。

边界：

- 只修改 `web/` 和 PM16 自己的状态文档；
- 不拼接最终 Xray JSON；
- 不实现后端领域规则、SQLite、SSH、部署或 Node Runtime；
- 不提前扩张 Wave 3–5 页面；
- 功能和可运行结果优先，不建设安全、权限、攻击防御、覆盖率或复杂 UI 测试工程。

工作方式：

- PM16 每次只激活一个 Worker；每个 Worker 新建独立 Session；
- Worker 默认处理一个 Function ID 或不可拆的最小工程任务；Worker 可以使用自己的 Subagent；
- PM16 自己 review Worker、集成代码并更新 `docs/pm/PM16/README.md`、Issue #5、Active Worker/branch/PR、完成能力、阻塞和技术债；
- 每个 PR 关联 Issue #5 和对应 Worker Issue，写明验证证据和未完成项。

建议第一个 Worker：`WEB-SCAFFOLD`。完成证据至少包括依赖安装成功、生产构建成功、开发服务器可启动、路由和 mock 页面可访问。完成后暂停，不自行进入后续 Wave。
