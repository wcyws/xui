# Worker 任务说明 — WEB-SCAFFOLD

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

> 本任务当时允许 mock 作为 scaffold 默认 provider 的合同已被后续 production-honesty 交付取代。当前 production 默认只使用真实 REST 或明确 unavailable；mock 仅可显式注入 dev/test/demo。

- PM：PM16
- PM tracking issue：#5
- Worker issue：#9
- 分支：`pm16/web-scaffold-shell`
- 不占 Function ID（历史最小内聚工程任务）

## 任务

建立 XUI web 的 React + TypeScript + Vite 工程壳，包含路由、API client 边界、mock 数据层和最小页面骨架。不连接真实后端。

## 包含的 Function IDs

无（工程壳任务）。后续 C29-F01/F02/F04 在里程碑 A 由独立 Worker 接入。

## 允许路径

仅 `web/`（PM16 owned）。`web/package.json` 由 PM16 维护。

## 输入/输出与调用接口

- 对外：一个可 `npm install`、`npm run dev`、`npm run build` 的 Vite 工程。
- 内部边界：
  - `web/src/api`：REST DTO 的 TypeScript 类型；一个可替换的 data-access interface（`ApiClient` / repository 形态）；一个 mock 实现作为默认 provider。真实 REST 接入留到后续里程碑。
  - 路由：Dashboard / Nodes / Xray / NotFound 占位页；可在路由表中为 Wave 3–5 页面预留空槽，但不实现内容。
  - 基础展示组件：Task 阶段、错误、日志的最小展示组件，供后续页面复用。
- 页面骨架：Dashboard、Nodes、Xray 三页，消费 mock 数据，可访问、可渲染。

## 需要保持的错误/日志行为

- API client 边界统一返回结构化错误（足以在 UI 展示阶段/原因），不吞错误。
- mock 层模拟可观察的 Task 阶段与日志条目，供基础展示组件演示。

## Reference 文件

无。XUI web 只消费 REST DTO，不拼 Xray JSON；本轮不查 reference_projects。

## 完成后如何证明行为

- `web/` 下 `npm install` 成功；
- `npm run build` 生产构建成功；
- `npm run dev` 可启动 dev server；
- 路由可解析，Dashboard/Nodes/Xray 可访问且渲染 mock 数据；
- TypeScript 无类型错误。

## 当时限定范围（已被后续 production 合同覆盖）

- 仅 mock 数据层；真实 REST 接入延后。
- 最小样式，暂不引入设计系统。

## 不在本任务处理

- Xray JSON 拼接；
- 后端领域规则、SQLite、SSH、部署、Node Runtime；
- Wave 3–5 页面（clients/templates/export/deployments/statistics/certificates/system/dd）的实质内容；
- 安全/权限/攻击防御/覆盖率/复杂 UI 测试工程。
