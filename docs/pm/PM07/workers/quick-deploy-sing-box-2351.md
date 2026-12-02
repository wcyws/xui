# 所选节点首次配置 sing-box

[执行任务 #2351](https://github.com/wcyws/xui/issues/2351) · [PM #2343](https://github.com/wcyws/xui/issues/2343)。W07-2351 直属 PM07-2343，工作树由 PM 分配。沿原 PM 产品分支集成。

## 用户操作与实现边界

从节点行进入原 /nodes/:nodeId/xray，在空草稿能选 sing-box、读取这个节点已核验的安装版本，使用可编辑的普通入站和 Direct，填真实必需参数，保存并重开。按 sing-box 实际协议显示基本、相关设置及高级入口，原有草稿、TLS/传输、手动和 YAML 导入导出保持可操作。身份与绑定取原生产接口。组件只用于所选节点内部。沿已有 ReviewPush、ConfirmPush、PrepareFrozenDeployment、Task 与节点回访使用同次真实配置；保留未具资格及配置变化的真实结果，无影子 JSON。不改用户接入或 SSH 策略。采用 #2346 已移植的 GPL 模板与许可，优先复用当前 SingBoxInboundForm/CoreSettingsForm 及其字段构造，核现有 provider/consumer 后再决定是否需适配。中心跨节点选择、清单与返回按 PM16 真正入口及原 Task.node_id 联通。1Panel、妙妙屋 X、X-Panel 的中心行为见直属主管参考资料，3x-ui 只用于节点内部。

Worker 写路径限 web/src/pages/{XrayPage,DeploymentsPage}.tsx、web/src/features/xray 和直接部署特性、必要 web/src/api 自有成员及聚焦测试、确需的 controller/drafts、deployment、直接 httpapi/app、compiler，以及本文件。全局导航/节点清单归 PM16。保留已有业务，删除须先沿直属链确认。使用独立本地库及测试身份；xnode-1 由 PM 单写，其他 VM 也不交 Worker。正式 commit、可复跑的正常浏览器材料与实际证据交 PM。无另开产品分支或 PR。

## 最小证明与区间

Worker 本任到可运行的空草稿 → 编辑 → 保存重开 → 同源核对/应用入口及高级回访，实查模板复用和窄屏；提交后交回 PM。接口、运行资格或实际输入与预期不符时复核。PM 用独立输入从节点行亲测已获配 xnode-1 的实际 sing-box 版本和 Agent 持久计量，保存/核对/明确应用，比对原 Task、目标、运行修订和实际上传的完整 Core JSON，回访原节点并恢复现场。两者共用实际注册的生产链。先前 Xray 和旧 Worker 验收保留。

## Worker 本地交付与复验

本任已在原 detached 基线上取得 #2352（PM 集成 01aceacb）。首次配置从所选节点行进入，选择 sing-box，读取该节点的已安装文件。只有服务端按官方摘要及实际版本判定为 verified 的文件会标成已核验。一个适用版本自动选中，多个可手选；管理员也可显式填写受支持的目标。填写与 Agent 一致的回环 API 地址，编辑 VLESS/TCP 或 Hysteria2/QUIC、监听地址、端口和直接出站。Hysteria2 必填节点证书及私钥路径。点“使用这组设置”后仍须保存。VLESS 的传输及安全分区可继续编辑 WS/gRPC 与 TLS。

首次默认值与分区直接沿用 #2346 移植的 3x-ui InboundFormModal 与 EditorTabs.css（267379456ae3bcedbd148d4b158cb72b792ddfc2，本次核上游 HEAD 相同；许可在 web/src/LICENSE.3x-ui）。FirstCoreSetup 复用原 sing-box 表单与 appendInbound/appendOutbound，切页共用一组未提交字段。手动 CoreSettingsForm、既有 JSON/YAML、已保存绑定均沿原入口。ReviewPush 取 CompileFrozen 的持久草稿及真实身份；ConfirmPush 按摘要重编核对后将同次 frozen 交 PrepareFrozenDeployment。节点名、地址来自该 Node ID 的中心记录。受理后的原 Task.node_id 回指节点详情；任务抽屉显名/地址由 PM16 接续。

### 本地复跑

使用独立中心和库。以仓库根为当前目录，Go、npm、Playwright 与其 Chromium 已安装。先执行以下命令启动中心；第二个终端设置相同 run 目录，运行浏览器脚本。脚本在该中心创建独立测试身份、绑定和一个仅指向回环端口 1 的节点。实际复跑命令中的 PLAYWRIGHT_MODULE 指向 Playwright 的 index.mjs。

```bash
umask 077
mkdir -p .local
run=$(mktemp -d "$PWD/.local/w07-2351-XXXXXX")
openssl rand -base64 32 > "$run/key"
bash web/build-production.sh
XUI_CONTROLLER_DB_PATH="$run/center.db" XUI_CONTROLLER_SECRET_KEY_FILE="$run/key" \
  XUI_CONTROLLER_HTTP_BIND_ADDRESS=127.0.0.1 XUI_CONTROLLER_HTTP_PORT=28351 \
  XUI_CONTROLLER_HTTPS_ENABLED=false web/xpanel-controller

node web/tests/first-sing-box.browser.mjs http://127.0.0.1:28351 "$run/browser" "$PLAYWRIGHT_MODULE"
```

实测材料在原工作树 `.local/w07-2351/final/`。浏览器从节点行进入并读到名称、地址、ID；版本核验实际返回 503，随后显式选定本地测试目标 1.14.6。核 Hysteria2/QUIC/TLS 必填关系，切回 VLESS，修改监听端口为 35351、直接出站为 direct-local，在传输分区填入 /w07-local。保存重开、在高级编辑读回、下载 YAML 并原件导入后比对完整草稿。用生产 REST 为该入站绑定独立 UUID，页面渲染的完整 JSON 与 review 响应相等。取消、改身份确认得 409，再核对读到新 UUID，明确应用因本地无合格 Agent 得 503，查询原 Task 列表为零条本节点 Push。桌面及 390px 截图为 desktop-first.png、mobile-transport.png，窄屏文档宽度实测 390px。result.json 记录本次 ID 和结果。正式嵌入构建、SingBoxInboundForm 原组件回归及 TestReviewedPushRejectsChangedIdentity 均通过。

本任到可集成代码、本地正常流程与材料交回。下一接续点为 PM07-2343 持有的 xnode-1。PM 使用独立身份、实际初始化 API 地址、已核验的同节点 1.14.6 和具备持久计量能力的 Agent，核对成功受理 Task、完整上传 Core、运行修订、回访及还场。Worker 本地 503 未创建可回访的成功 Task。

### 从原下发任务返回筛选清单

按 PM16 的 `630170ef`，从节点清单进入内核配置时，`nodeWorkspaceUrl` 将搜索词、状态、行和滚动位置（q/status/row/y）带入地址。确认下发成功后，编辑器按本次受理 ID 打开原 Task，同时以 `state.fleet = location.search` 传递来路。TasksPage 使用该 Task 的 `node_id` 与上述参数生成节点回访链接。原交付 6657 及本地材料保留；本次补接线后，由 PM07-2343 在整合候选从带筛选的清单下发，核原 Task、回访节点及返回清单的位置。

## PM 独立实机验收

PM 在 xnode-1 独占时段用可信 SSH 核 Debian 12 amd64、原 Xray/Agent、System 入口和恢复通道，停原内核与 Agent 后保全原件。隔离安装使用项目已发 .24 双件及上游 sing-box 1.14.6，核发布件、官方归档和二进制摘要，经管理安装后真实 Agent health 回报 sing-box、DB 与 Core 健康、persistent_traffic=true。中心使用独立库、密钥、节点登记、客户端与真实 SSH。接入初始化及 SSH 策略归 #2348。

1. PM 在集成头 70c2e5df 构建嵌入 SPA 的 Controller，从节点行进入「青枫 · sing-box 独验」，选 sing-box、读取已装 1.14.6；修改默认入站为 pm07-field-sb / 34785，保存、刷新和 YAML 下载/显式导入后，完整草稿一致。通过中心接口建立 Client、同节点入站绑定和 A/B 额度。取消后零 node.push，再核对并明确应用。原 Task e0c3582f20c01b0dfa13bd7b3c77c7cf 成功，中心与远端运行修订均为 cfa42422d2c39c5c4d00b9affe483c9f。独立读取节点 inbox 和 running_config，与页面完整 Core JSON、目标、版本及原 Task 逐项匹配。浏览器第一轮标签全文定位超时，发生于保存和提交前；改用实际标签后完成这笔应用。
2. 将本片 c531abde 与 PM16 #2348 候选 e85b2458 独立合成构建，沿同一中心库与原 Node 操作。搜索「青枫」→ 点击机器 →「内核配置与快速部署」→ 协议改为端口 34786 → 保存、核对并明确应用。原 Task a4cacd176a93845f8a59e9cfcaa994ab、节点 8b6a254b476cce59d27b72abe6c53970、修订 2c7e1a6c2e0ddd159052bd693a44e21d 和完整上传 Core 再次匹配。刷新原 Task 后看到真实名称与 SSH 地址，回到同机运行确认，再回节点清单；q、row、y 分别恢复为原搜索词、同一 ID 和 0。此笔未选状态筛选。两次应用分别有明确确认。
3. 关闭测试中心，恢复原目录 inode、原数据库及 unit、配置与二进制摘要，撤销专钥并核原 authorized_keys 摘要。原管理密钥另起连接成功，Agent 返回 Xray、DB 和 Core 健康，两原服务 enabled，SSH 和原试用服务 active。System HTTP 200，页面摘要与进场前相同。远端本次暂存已清。原 SSH 仍允许密码，依主管指令，已有节点统一密钥由 #2348 沿正式产品入口协调执行。

[桌面首次设置](quick-deploy-sing-box-2351/first-desktop.png) · [手机回到原筛选](quick-deploy-sing-box-2351/returned-mobile.png)。完整核对、上传与还场记录在 PM 受限材料 sing-accept。首段 Xray 独验沿 #2350。
