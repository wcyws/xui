# 从已保存模板到另一台节点的草稿
公共管理 #2342 / #2341，独立结果 [#2359](https://github.com/wcyws/xui/issues/2359)，C29-F09。PM16-2342 冻结、独验、集成和合并，一条实现分支 codex/pm16-template-workspace-2359。唯一 W16-2359 在 /work/xui/.worktrees/w16-template-workspace-2359 的 detached 合同提交实现，产品基线 2ef1995a。正式请求、实际配置及回执在原 role-mailbox，Worker 初配 Sol 6.2 max，此段有既有领域服务和明确业务界限。

管理员从一级「配置模板」到能按名称定位的已保存模板清单。参照 [1Panel 编排模板](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/views/container/template/index.vue) 的查找、点名称打开详情和独立操作，以及同版 container/compose 下从模板创建的交互；用 XUI 中文、原生数据和现有公共界面。清单到已选定义，再到指定目标办理一件事。识别类型、模板当前保存版本、来源节点与成员（整机只需节点）和保存来源时的草稿版本；不得从当前源草稿重造保存快照。目标选择后只显示本类型所需的真实参数与依赖，提交前能看清目标及影响。显式实例化即保存到中心目标草稿；从原结果重开该目标、核到实际新增成员。其他操作按需进入：原三种类型的创建、更新、删除，整节点的空目标与完整替换、确认与取消、已有依赖引用、错误、反馈和关联用户入口全部保留。

沿 TemplatesWorkspace、ApiClient 原模板 CRUD / instantiateTemplate、getDraftView、原 /nodes/:id/xray；直接 provider 见 internal/controller/templates 与 httpapi/templates。语义见 PRODUCT 的中心保存与节点应用、PM15 workers/inbound-templates、outbound-templates、node-templates、node-template-replace 对应合同。源草稿、既有实例、用户绑定、已应用修订与部署不随目标保存变化。遇版本或来源混用、部署/绑定变化、共享路由冲突或上下文负担及时交 PM 定界。允许 web/src/pages/TemplatesPage.tsx 和直接对应测试、直接涉及的现有路由/API/组件/公共样式成员；领域文档限本文件和本题实图。普通技术自行择优；领域行为变化先给 PM 具体 spec 与冲突。原页和深链、现有兼容业务保持。

在独立 loopback 新库、两台各自可辨认的测试节点从真实 UI 完成桌面和 390px 行为，保存可公开画面与可复跑材料，核来源、目标、成员、版本及无隐式下发。独立数据与程序放本人工作树 .local；公开图放 docs/pm/PM16/workers/assets/template-workspace/ 下分 Worker/PM。首次真实集成时报告结果或反证。固定提交与证据交 PM 后结束，PM 用另组输入独验并收口。用户整站最终需绿联空项目单 YAML 启动并从另一台设备管理；NAS/旧机是 PM00-2357 的现场。余页留 #2342 同岗后段，无批准债。

## 实际接线

采用 1Panel 的名称搜索、点名称进入详情、独立编辑和按所选来源填写创建表单的结构。采用合同固定的 `e7ef3574`，核对上游 `5645ea47f` 时，相关新变化是搜索状态恢复和编排日志，原查看及选模板流程仍相同。XUI 在已有完整清单中按名称过滤，沿 React 和现有公共确认框及样式，详情消费安全 TemplateView，提交走原草稿事务。编排文件编辑器和部署动作属于 1Panel 的消费方式。[模板清单](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/views/container/template/index.vue#L34) · [模板详情](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/views/container/template/detail/index.vue) · [从模板创建](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/views/container/compose/index.vue#L420) · [移植与署名](../../../../web/src/pages/TemplatesPage.tsx) · [GPL-3.0](../../../../web/src/LICENSE.1panel)

已有 `/templates`、`/nodes/:nodeId/xray` 和 `/clients` 入口直接消费原接口。模板详情从 `getTemplate` 取当前定义和保存来源。选择目标后才从该节点的 `getDraft` 读取可用出站和草稿版本。新建及显式更新时单独读取所选来源的保存草稿。实例化结果显示服务端实际使用的模板版本、目标草稿版本和成员，版本用无损十进制文本比较。并发更新时按回执标识及版本显示。整机回执的合法空分组显示零项。

## Worker 验据

在本人工作树 `.local/template-workspace/run-06/` 使用生产构建嵌入的 Controller SPA、新 SQLite 与两条 loopback 节点记录。浏览器从主导航进入，完成名称搜索、定义详情、目标选择、保存、从回执重开及在原 Xray 控件读回。

| 浏览器 | 模板与保存来源 | 目标读回 | 实图 |
| --- | --- | --- | --- |
| 1440 × 900 | 青枫 HTTP 模板版本 2，青枫草稿版本 3，出站 `template-source-http`。当前青枫草稿已到版本 4，目标仍获得版本 3 的端口。 | 海棠草稿 3 → 4，新增 `outbound-1`。 | [清单](assets/template-workspace/worker/desktop-list.png) · [来源](assets/template-workspace/worker/desktop-source.png) · [目标](assets/template-workspace/worker/desktop-target.png) · [保存](assets/template-workspace/worker/desktop-saved.png) · [重开](assets/template-workspace/worker/desktop-reopened.png) |
| 390 × 844 | 青枫 VLESS 模板版本 1，青枫草稿版本 4，入站 `template-source-vless`。分别选择目标默认出站和拨号代理。 | 海棠草稿 4 → 5，新增 `inbound-1`，标签与端口在原入站编辑器读回。 | [清单](assets/template-workspace/worker/mobile-list.png) · [来源](assets/template-workspace/worker/mobile-source.png) · [目标](assets/template-workspace/worker/mobile-target.png) · [保存](assets/template-workspace/worker/mobile-saved.png) · [重开](assets/template-workspace/worker/mobile-reopened.png) |

两条主流程各发一个实例化 POST。来源草稿和原绑定读回一致，目标绑定为空。最终 SQLite 读回仍只有来源的原绑定，最近应用指针为空，Task 和修订表均为零行。三类模板通过网页创建，HTTP 定义通过网页更新。整机空目标保存通过。已有目标的空目标模式返回真实 409，保留输入与请求标识。替换确认前取消零写，显式确认后保存四组配置。删除定义前取消保持原定义，确认后目标保存稿和来源草稿仍可读。部署和节点运行属于后续显式操作。

复跑材料在本工作树 `.local/template-workspace/`，包括 `prove.mjs`、`components.mjs`、`worker-input-final.json` 及各轮原始记录。PM 在自己的工作树用自己的新输入和输出目录。准备 PATH 中的 Go、Node、Playwright Chromium 与中文字体，实际使用 Go 1.26.3、Node 26.13.1、Playwright 1.61.1。运行命令如下。

```sh
proof="$PWD/.local/template-workspace"
npm --prefix "$proof/browser" install --no-save playwright-core@1.61.1
export PLAYWRIGHT_BROWSERS_PATH="$proof/browser/browsers"
node "$proof/browser/node_modules/playwright-core/cli.js" install chromium
GOFLAGS=-mod=readonly bash web/build-production.sh
node "$proof/prove.mjs" "$proof/worker-input-final.json" "$proof/fresh-run" \
  "$proof/browser/node_modules/playwright-core/index.mjs"
node "$proof/components.mjs"
node web/tests/DraftImport.component.test.mjs
npm --prefix web run typecheck
go test ./internal/controller/templates ./internal/controller/httpapi/templates
```

`components.mjs` 执行真实 REST 解码测试及 TemplatesPage 的现有四组交互和回执回归。回执覆盖两次解码同版本、相邻大整数不同版本及整机空分组。DraftImport 脚本保留同一批空分组、显式选择和零写断言。早期记录保留在原目录，分别记录模板类型控件定位、任务查询缺少 `limit` 及窄屏编辑器截图定位失败。

## 接续点

本任区间以固定实现、两宽实图和复跑证据交到 PM16-2342 为结束。原实现与证据连续核到了目标草稿读回，所用原合同、目标字段和写入边界清楚。PM16-2342 接续固定提交，用另一组输入独立走同一正常链，再判断验收和产品 PR。用户的整站操作仍沿 #2341 与 #2357 的单 YAML 交付链对照。

## PM 独立验收

PM 从集成提交 `92aca86e` 的生产嵌入式 SPA、独立 SQLite 和两台 loopback 节点进入一级「配置模板」。新库中预先保存两份模板 v2，各取自来源草稿 v3，随后将来源监听分别改为 `127.0.3.1` 和 `127.0.3.2`。浏览器按名称找到模板，核来源节点、入站和版本，显式保存一次，然后从结果打开目标草稿。在原协议表单和重启同库 Controller 后的新浏览器分别读到下列值。

| 浏览器 | 来源与目标 | 新增成员及重开实值 | 实图 |
| --- | --- | --- | --- |
| 1440 × 860 | 春汀入站，墨竹 → 白鹭 | 白鹭草稿 v4 → v5，`inbound-1`、`spring-river`、`127.0.2.1:34571`、`direct-lu` | [清单](assets/template-workspace/pm/list-1440.png) · [保存](assets/template-workspace/pm/receipt-1440.png) · [重开](assets/template-workspace/pm/target-1440.png) |
| 390 × 860 | 秋浦入站，白鹭 → 墨竹 | 墨竹草稿 v4 → v5，`inbound-1`、`autumn-marsh`、`127.0.2.2:34582`、`direct-zhu` | [改版前](assets/template-workspace/pm/before-390.png) · [来源](assets/template-workspace/pm/detail-390.png) · [保存](assets/template-workspace/pm/receipt-390.png) · [重开](assets/template-workspace/pm/target-390.png) |

两笔各有一次实例化 POST。前后三次逐字段比对两份模板安全视图、完整草稿和绑定。每笔只增加所选目标的一个入站并更新该草稿的版本和时间，原成员、源监听及两条绑定均保留。任务、任务日志和修订各为零行，最近应用指针保持为空。桌面第一笔保存与目标回访后，PM 脚本新开来源页时遇到 Playwright 单页上下文限制；改用明确浏览器上下文从已保存结果纯读续核，保留首笔 POST 与现场，随后完成手机反向保存。重启后两侧回读再次通过。REST 解码、五组 TemplatesPage 组件、DraftImport 回归及生产构建通过。

本机原件和复跑入口在 `/work/xui/.local/pm16-admin-2342/templates/pm`。以该目录的脚本在独立空目录生成新库：`serve.sh <已构建的 Controller 绝对路径>`，随后 `python3 seed.py`、`python3 bindings.py`、`node accept.cjs <新输出目录>`。同库同钥重启后，`node accept.cjs <另一个新输出目录> 2` 只重开两组草稿、核对原绑定和记录。原版、新版与重启读回分别存于 `baseline`、`candidate-01`、`restart-readback`。场外节点和 NAS 沿原岗保管。
