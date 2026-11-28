# 运行总览探针节点卡 #2312

直属主管 `SUPERVISOR`，integrating PM `PM16-2312`。原任务 [#2312](https://github.com/wcyws/xui/issues/2312)、PM16 tracking [#5](https://github.com/wcyws/xui/issues/5)、用户目标 [#1403](https://github.com/wcyws/xui/issues/1403)。唯一产品分支 `codex/pm16-probe-card-2312`，正式基线 `3247122d6adbe581760ee3ae75a0a681b3dd5407`。已完整读取 [#2313 的 11 月 28 日裁决](../../../archive/2026-11-21_USER_RESUME_AUTONOMY.md#11-月-28-日的公共界面与内核优先级)及该提交更新的用户要求、产品定义和当前安排，实际集成提交就是基线 `3247122d6adbe581760ee3ae75a0a681b3dd5407`。公共中文界面优先，各可切换内核按各自产品线交付。

## 原件与产品行为

原 `proxy-card.png` 为 1067 × 1776 像素，资源与计量把检查设置和立即检查推到卡底。原独立实测 Task `320c0d1d9d24137779a832c00d69b3d3` 完成，所选连接得到 `success/http_204`，紧接保存后发起检查的卡片丢了 Task 链接。管理员从任务记录按原 ID 找回详情与日志。 [原截图包](https://github.com/wcyws/xui/releases/download/controller-2269-zh.1/console-screens-2269.zip) · [原实测与输入](ui-first-console.md#固定发行与独立验收)

- 使用 [PRODUCT](../../../core/PRODUCT.md#产品定义) 的产品定义、中心运行、节点健康及真实代理检查，[WEB](../WEB.md#api-boundary) 的 Dashboard/Tasks 消费，[C29-F01](../../../catalog/FUNCTION_CONTRACTS.md#c29-f01--dashboardpage)、[C29-F17](../../../catalog/FUNCTION_CONTRACTS.md#c29-f17--taskspage) 和 [#2056 原合同](../../PM09/workers/node-health-probe.md#最小生产合同)。从 [唯一启动链](../../../README.md) 进入，读实际 Task 页的 `task_id`、Dashboard 的生产 GET / PUT / POST 及直接调用。
- 管理员在桌面和手机从同一张卡找到节点名称和原 ID、管理状态和时间、该节点所选连接最近结果、设置代理检查和立即检查。明确所选入口及结果归属。各入口完整入口/身份/地址、原始原因码、观察时间、来源修订、下次自动检查和其余节点数据可达。未选择、无结果、失败、受限、陈旧和真实成功继续各自显示；保持原候选字段、明确选择、保存与取消、计量、固定目标、管理状态与业务观察的语义。
- 显式保存仅走原 PUT。其响应已含准确保存的 `ProbeRecord[]` 与版本。紧接点「立即检查所选连接」仍走同节点一次原 bodyless POST。卡片要保留该 POST 202 返回的原 Task ID，通过 `/tasks?task_id=…` 打开原任务详情、状态和日志。随后 GET 的同次保存版本不能清除该次在途的接受响应或已显示的链接。再次主动保存新选择、实际所选版本改变、切换 API 来源或卡片卸载时，仍按原归属隔离迟返。保留 Task 状态和每 30 秒纯读，原 GET 卡片、资源/配额、跨节点总览、Task poll 与持久记录复用。
- XUI 复用现有 `NodeList.tsx` 的标识/辅助文字、状态和行操作布局，沿 `styles.css` 的既有布局与 `ProbeSelections`、`NodeResources`、原 Task 链接。已读 Komari 固定 `11332f51e4caea768b617dedce3c7dc9c4b52888` 的 `src/components/NodeTable.tsx` 节点名、次级资料、管理状态与行内展开，比较当前 `d98b5d91c59f6d646ee319ebf97dbb257ef9ae6a` 的同文件。已读 Remnawave frontend 当前且固定 `20fabab0d788af97273d646614c6b9980f6f29d1` 的 `src/widgets/dashboard/nodes/nodes-datatable/use-nodes-table-widget.tsx`，复用 XUI 已采用的逐节点状态与成组操作位置。沿已有 XUI 组件与 CSS 适配本页的观察来源和窄屏顺序；参考项目的数据取值、表格状态查询与组件依赖不适用。

固定 Alpine `.36` 为 `b13145eac66bc18da4a78a29e23f75541a11ada3`，与正式基线的 `DashboardPage.tsx` 和 `styles.css` 相同。`ProbeSelections.tsx` 在 .36 另有已保存但不在当前草稿的入口可取消勾选并保存，合成时保留这个按原 PUT 停止监测的入口。共同祖先 `93b5aa832d0d2d2bd2414d206fab70f8163c3f3c`；.36 的已交 Node/Core/设置、发行等能力随原发行线。若新安装包须承接 .36，由主管对接 PM07 单写合入，PM16 提供可取得、经核对的最小产品提交、操作和证据。

## 唯一 Worker 范围与交付

`WORKER-PM16-2312` 直属 `PM16-2312`，分配 `/work/xui/.worktrees/w16-probe-card-2312`、本冻结提交 detached。默认 `gpt-6.2-sol/max` 足以完成已确认的 UI、REST 和 Task 边界。使用 capi 自有环境，never/full。所有 Git 及其子进程使用 `gc.auto=0`、`maintenance.auto=false`，fetch 用 `--no-auto-maintenance`。消息箱 `/work/xui/tools/role-mailbox/role-mailbox`，向直属 PM [报告与明确回执](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。产品改动和必要可运行材料限：

```text
web/src/pages/DashboardPage.tsx
web/src/components/ProbeSelections.tsx
web/src/styles.css
web/src/pages/DashboardPage.test.tsx
web/tests/probe-card.browser.mjs
```

沿现有组件测试形成最小竞态证明，使保存有新版本、发起检查后读回新版本、随后接受响应时仍能在卡找到精确链接，并覆盖一次后续实际选择变化。保留已存在的来源隔离证明。提供窄的正常浏览器脚本，输入为独立 Controller 地址、准备好的节点/候选、已有客户端及显式端点，使用正常 SPA 保存后立即点击、取原 POST 状态和 ID、跟原链接至任务详情。保留本次原响应与双尺寸截图；使用既有 Playwright 入口形式。预期状态由调用者传入或对照原任务可验证字段，记录实际代理结果与证明边界。任务材料、运行日志和临时文件放本 Worker 的 assigned `.local/probe-card-2312/`。由 PM 用不同本地输入亲跑一次生产嵌入 SPA 和实 Task；Worker 以定向组件、构建及可执行材料交付即可。既有健康/部署/内核现场证据按版本复用。

Worker 本任结束条件是本卡实现、最小验证入口与确切提交可交直接 PM，随后 `delivered` 并自然结束。发现已修、同文件冲突、外部现场或发行需要原 owner、需改关键产品行为、业务删除、扩大后端或上下文承压时沿直属链核区间。禁止写他人树、#2271/#2273、其他职责领域、三处共享改动、`undefined/` 或 PM 私料。范围内普通技术自主推进。Worker 不建第二分支或 PR，不使用 .5/.6/.7、在役或暂停现场、试用、云、采购和受限材料。官方认证只在核过公开信任根与确切主机名的原官方主机使用，认证不跟跨主机跳转。

## PM 本任验收与接续点

范围为 #2312 公共简中卡片和同一次真实检查 Task 可达，管理唯一 Worker、集成、独验及交付。结束条件为管理员能定位节点、操作和最近结果，保存后立即点开本次接受的原 Task，交可获取的固定修正、截图/步骤、唯一 PR 和子链收口。若 .36 同系安装包需要原发行 owner，先交可合入改动和精确依赖，主管协调该动作。提前核对已修、同文件冲突、PM07 候选/受限现场、关键用户行为或业务删除、后端扩大和上下文压力。用户最终目标仍是可以部署、试用整套公共中文工作流；本任负责上述卡片切片。到界由主管按 DELIVERY 承接发行或余下公共工作，本 PM 交清后不跨另一能力。
