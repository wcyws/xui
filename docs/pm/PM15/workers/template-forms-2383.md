# 从保存来源建立模板并在所选目标保存草稿

直属 PM15-2375，#2383 → #2375/#2373。实际办理从模板清单新建、切换来源/类型/成员、保存与清单重开，到“使用此模板”、选择/切换目标、手改及明确保存，最后打开所选目标草稿。Xray 本地添加入站的标签/端口与目标草稿共用同类依据，一并办理。前两段 #2380/#2382 已合入。

用现有 TemplatesPage、TemplateView/REST → TemplateService 当前独立 snapshot/version → 原实例化事务和目标 draft。核 C29 配置模板及 Xray 编辑、C08 模板服务、C10 草稿。PRODUCT 中心运行与交付裁决、ARCHITECTURE 的 #1988/#1990/#1993/#1997/#2119 和原 Worker 合同直接控制快照、覆盖及路由语义。来源由人选，名称来自已选成员 tag 或节点别名，预填可编辑，更新保留已存名称并使用可验证的已选对象。切换刷新自动建议，人工输入（含清空）优先；不能把上个对象的映射、过时响应或已变版本源当作模板快照。标签用真实模板/成员或现有命名习惯，并与目标保存及保留的引用核冲突。入站端口按实际依据建议，区分草稿未占用与运行监听；无法确定则给灰例。整机 API 取合适的实际配置，可改；无需读取真实私料。由人决定目标、映射、覆盖、协议及安全设置。保持原未配置目标/覆盖确认、后端拒绝、GET 初始化、显式中心保存和另行下发的语义。

参考 1Panel 官方 283ce138 中文 frontend/src/views/container/template/{index.vue,operator/index.vue}、compose/index.vue、lang/modules/zh.ts。复用 XUI 已移植的清单、对象详情、独立表单和确认；按真实组件和 GPLv3 核复用来源，许可证在 web/src/LICENSE.1panel。用户原话为可推导的值放框内、无法推导给灰例、手改优先。只用自造数据；保全所有旧库/配对、用户 Docker、试用、.6 及现场，不接真实私钥，不建 VM。用户的删除规则适用。

允许 web/src/pages/TemplatesPage.tsx、web/src/features/xray/InboundCreateEditor.tsx、二者本结果专用的辅助成员与相关测试、本合同实证段。禁止跨入共享 CSS、NodesPage、SSH 凭据或改后端。PM 管理原分支上唯一 PR、README、独验和余项。Worker 单写 /work/xui/.worktrees/w15-template-forms-2383，detached 于本合同提交，返回单一 commit、真实生产嵌入浏览器路径和复跑材料。验证桌面及 390，切换 source/target、自动/手改/空态、保存重开及实际目标 SQLite；区分源、目标、模板和运行状态。确保目标变化清原映射，保留原替换确认。仅同一目标任务；到上述可交付、跨 owner、秘密或来源版本含义不清时按 DELIVERY 复议，给出证据。Worker 模型沿本事务跨层判断选 Astra medium，never/全访问；消息箱原工具，直属 PM15-2375。

## Worker 实证与接续

在「配置模板」新建时，选中成员的标签或整机来源别名直接填入名称。更新保留模板名；单成员模板仅在节点、版本、成员 ID 唯一且协议相符时预选原成员。使用模板时，标签采用可核对的成员标签或模板名。出站建议避开已有标签、普通拨号引用及下载拨号引用。入站优先沿用匹配版本的源端口，否则参考目标已有入站；从实际依据顺推草稿未占端口，无依据时留空显示示例。整机优先用目标 API 地址，其次用模板公开的 API 地址。手改或清空保留，切换目标清除路由映射及覆盖选择。普通 Xray 新入站按所选协议用现有的 `vless-in` 等命名习惯，并参考本地草稿已有端口。

沿用 1Panel 已移植的清单、详情、独立编辑及确认组件。对照官方 HEAD `283ce138757092ef1a7688589010d1a45e8dba84` 的 `template/index.vue` 行编辑、`template/operator/index.vue` 的选中行及显式提交、`compose/index.vue` 的按模板 ID 载入内容，以及 `lang/modules/zh.ts` 的名称。保留原 GPL-3.0 署名及 web/src/LICENSE.1panel。XUI 的来源核对复用原草稿 GET、只读导出及独立快照元数据。模板服务仍在显式保存时读取事务中的当前版本。

生产嵌入中心从 `/templates` 开始，1440×900 与 390×900 都完成新建、换源及成员、清空、命名、重开、更新至 v2、使用、切目标、手工选默认出站、保存，再点「打开目标草稿」，刷新后从「协议 → 编辑入站基础设置」读回。

| 宽度 | 目标 | 入站读回 | 再从本地添加并保存 | 目标草稿版本 |
| --- | --- | --- | --- | --- |
| 1440 | free | copied-1440，43440，默认出站 direct | vless-in，43441 | 2 → 3 → 4 |
| 390 | busy | copied-390，42390，默认出站 direct | vless-in，42391 | 3 → 4 → 5 |

隔离 SQLite 逐值核对原入站和目标其余配置分组、两个源及空节点草稿、应用指针和零 Task。过期源独立用例将源改到 48222，空目标显示灰例，旧模板仍可用；悬空拨号引用「待保留」使新出站建议为「待保留-2」。两宽均另核未配置目标继承快照 API、已有目标采用自身 API、完整替换确认与取消。该段只实测中心保存；现场监听、下发由后续相应流程验证。

在 assigned 树中用新目录复跑，需 Python 3、Go、Node、Playwright Chromium：

```sh
bash web/build-production.sh
npm --prefix .local/2383/browser install playwright-core@1.61.1
node .local/2383/browser/node_modules/playwright-core/cli.js install chromium
python3 web/tests/templateFormsProof.py web/xpanel-controller .local/2383/fresh .local/2383/browser/node_modules/playwright-core/index.mjs
```

也可用 `CHROME` 指定已安装的 Chromium。原始实图、两笔回执、SQLite 及读回 JSON 在本树 `.local/2383/run4/`。首次执行缺对应 Chromium；第二次已取得保存回执，但重开脚本按成员 ID 选值时发现原控件使用数组索引，改按 UI 显示的完整成员标签定位。原运行均保留。生产构建、现有 Templates REST 与五组页面回归、普通入站组件回归通过。

本任到双宽嵌入版保存、重开与 SQLite 对照交清。用户最终还要在整套中心操作并另行下发；本段独立结果由 PM15-2375 从该 detached commit 用独立数据验收，继而管理原 PR、合并及父任务后续。Worker 无下一写入段。

## PM 独验返修

65752e96 两宽模板、整机和出站、普通入站保存已独验。额外构造同一草稿的已有入站端口 41531、内核 API 地址 127.0.0.1:41532，原 Xray「添加入站」直接建议 41532。允许原 #2375 列出的 web/src/pages/XrayPage.tsx 中 InboundCreateEditor 的直接调用成员传入当下编辑的 core.api_address，复用现有辅助函数，保留手改。读取的是本地正在编辑的 Core 分组。此项在同一 #2383/#2384 修正并验收，前述实证保留。

### 本地内核 API 端口返修实证

从 PM 合同 `a621c8ba` 快进后，Xray「添加入站」把正在编辑的 Core 分组中的 API 地址传给原端口建议函数。端口框仍可手改。两次验证均使用生产嵌入浏览器、各自新建的 SQLite、同一份 `web/tests/templateFormsProof.py` 与上面的复跑命令，只需按被测版本替换 Controller 路径和新输出目录。

- 原工作区基线，1440px 目标已有入站 43440、已保存 API 43441，新入站建议 43442。本地把 API 改到 43442 后，建议变为 43441。390px 目标已有入站 42390，新入站原建议 42391；本地把 API 改到 42391 后，建议变为 42392。两次均在提交前 GET 核对 API 仍是旧值，显式保存后由 SQLite 读回对应的新 API 及入站端口。原件在本树 `.local/2383/core-port/baseline/`。
- #2379 合并版本的验证包以 `746b1011` 的源码及本次四个 #2383 前端生产文件嵌入构建，位于本树 `.local/2383/core-port/with-2379/controller`。两宽均真实保存模板目标，并在正确目标页显示「此节点待完成接入。」。脚本核对 URL、目标别名及接入链接的节点 ID，记录页面与截图；目标 GET 的完整草稿等于保存回执，并与 SQLite 完整文档和版本一致（free v3、busy v4）。本版本两次均跳过受限的工作区入站 UI；整机模板选择及替换确认仍执行。原件在本树 `.local/2383/core-port/admission/`。前次 `run4/` 双宽证据保留。

返修止于上述两版本覆盖差异和显式保存读回；用户后续真实接入、现场及原 PR 验收由 PM15-2375 接续。本任把修正交回直属 PM。
