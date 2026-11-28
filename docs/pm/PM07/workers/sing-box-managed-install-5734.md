# #2308 · 已纳管 sing-box 节点的可信组件更新与 1.14.6 安装

直属 `PM07-sing-box-2271` → `SUPERVISOR`，父能力 #2271，产品唯一 `codex/pm07-sing-box-2271` / draft #2273。产品起点 `97d851f98bc69339f2205d1fb7c40b1d6877d1f9`，固定 .26/.16 源 `ce104e1782d2ab81ccac18d5369db28c8efb179f`。本任务适用 N00-F06、C00-F04、C02-F01、C18-F03/F04，沿 [5734 原指派](/work/xui/.local/sup5677-capi/pm07-5734-managed-node-install.md) 和 [主管的用户路径](https://github.com/wcyws/xui/issues/1403#issuecomment-7232086312)。永久 owner 取原 catalog。按 [唯一启动链](../../../README.md) 进入，正文适用 [PRODUCT](../../../core/PRODUCT.md) 的 Core 扩展、保存/应用、两层计量、节点自下载，[PM01 安装基础](../../PM01/workers/node-install-foundation.md)、[PM03 可信发布与已有节点](../../PM03/workers/bootstrap-managed-node.md)、[PM07 现行安装链](sing-box-2271.md#从中心显式安装官方内核版本)、[PM00 同目录停止和替换](../../PM00/CONTROLLER_DEPLOYMENT.md#正常控制停止和替换) 及原 [API_COMMANDS](../../../catalog/API_COMMANDS.md)。

## 用户行为与受理

管理员按原 PM00 部署路径替换固定中心，保原目录 data/key、节点、信任、凭据及已有 Task；在简中「内核配置 → 内核版本」对同一已由 .26/公开 .16 管理并实际运行官方 1.14.5 的 Node 明确核对更新所需 CLI 与 Agent 的固定候选，然后确认一次。面板显示原接受的更新 Task、真实阶段/失败/结果未知，链接可打开原 Tasks；取消没有网络写操作，节点或上下文改变不提交旧目标，提交后按原 Task 读回。安装本身继续由独立的原「确认安装」及其原 Task 完成，操作中保持原 1.14.5 的有效进程、绑定和配置，草稿与业务 applied 各从原来源读取。

管理更新仅公开 `POST /api/v1/nodes/{id}/management/update`，无额外 selector，严格 `{"node_release":"management-v0.1.7-pm07.17"}`，节点路径取原 ID。用户确认前的 sing-box 支持版本读侧可用 `management_update` 字段公开固定候选标签；没有该字段的旧中心兼容。发布 tag 带现有普通解析器不接受的 `management-` 前缀。固定 .26 与现版的普通 Bootstrap 和 DD 在建 Task、更改目标前即拒绝该用途。现版仅原管理更新路径以精确 tag 执行与标准公开发布同样的来源校验；候选自身在 bootstrap 分支的任何写入前也按所运行程序的精确版本拒绝此用途。HTTP 202 返回同节点原持久 `node.management.update`，使用单一原 Dispatcher 和可读结果，HTTP 调用不等待现场。选错标签、额外 JSON 字段、缺节点或缺可信发布不得新建 Task。目标 .17 限本管理更新，.16 以及 .4/.13、历史 retry 原行为保持。没有 latest、任意 URL/摘要、传用户命令、冷热初始化复用、后台更新或失败自动重试。正常 Core 安装仍是原 `POST /api/v1/nodes/{id}/core/install?core=sing-box` `{"version":"1.14.6"}` 和 `node.core.install`。1.14.6 只有两 native 官件的显式安装和已装文件核验资格；不进入草稿、官校、运行/引导选项。原 Xray 和 DD 手续不变。

## 可信执行与回读

- 同时核 `.16` 源和 `.17` 目标发布。Controller 使用 PM03 `GitHubResolver` 的同一查验实现，仅在本入口准入固定用途 tag，复用固定公开仓 tag、metadata commit/private source、四个 native 程序 asset 的 manifest/摘要。单次受理冻结输入，原 SSH 已确认身份执行，节点仅按自身 Linux 原生架构分支，HTTPS 与 SHA 检查两份目标程序均须在执行或替换前完成。原封存 .16 源可读但 Worker 无发行权限，不需要真实 .17 已存在才能实现和交可运行验证。将已验证的候选 CLI 在受限 staging 启动一个内部固定 JSON 更新入口，可从旧 .16 引导更新；禁止让 .16 执行它不支持的子命令或通过直接 shell 手写替换替代正式产品。任意未核文件不能冒作可信源。
- 落盘前核既有 `xnode`、`xnode-agent` 真实精确路径及 .16 资产摘要，当前已加载 Agent 真正使用同 inode 的原固定路径；通过原本地 UDS 获取 Node 身份及健康，实际 sing-box 1.14.5、PID/代际、二进制/配置以 `singbox.Observe` 和原 snapshot 为准。复用安装布局、同目录原子替换和 Agent 生命周期，运行中 Agent 需实际重新加载所选版本。只影响管理程序与其服务生命周期；不触碰 Core unit、配置、原 Node DB、bootstrap 归属、信任或 Core 进程。先预检两件及版本；若出现已知执行部分/结果未知，保留实际阶段和能独立确认的落盘/运行信息，后续自动零次。优先让旧 CLI 保留到新 Agent 健康，以维持直接管理读取；兼容范围内保 .16 旧安装/观察调用。
- 成功收据含原 Node、操作/计划、固定目标发行与原架构、两目标路径/实际版本/SHA、systemd 已加载 Agent 的 PID/inode 和实际使用版本、原 Core 实际代际与配置摘要、来自该 systemd MainPID 的 UDS 真实应答及同 Node 新鲜管理健康。Controller 要核保同 Node/架构/冻结 release 与目标 digest，拿不到可信回执则保持 unknown。已有工作在 Controller 停止/断线时按原启动分类，不能从库恢复执行。保持老 Task 的原结果和日志。必要 argv/inode 验证用现 `verifyAgentExecutable` 组合，原 snapshot 提供实际身份。受理取已确认的原 `SSHTrustSnapshot`，执行核同一池中实际连接对应的完整冻结配对，再发一次固定命令。信任改变返回可明确判断的零远端执行并交原确认入口。
- 1.14.6 `SagerNet/sing-box` release 460843657, source `a713aee3058f97f3facc98e85244a3e73c82dca1`。`amd64` asset 801232137、archive `273e16c1c7881bee94d71e2e38f5bbb5e14971995fd8dd4e145394bf6d23311b`、binary `b25ff28e2c9e90e1d2f201736d156200f2d5cd22ce98578e40bdbb6c2cfc31d2`；`arm64` asset 801229336、archive `7c38264607307de3d2d715f231833b329d84720da4cfd820400ff7ec7ca0d5ea`、binary `81d8832df1ff9b1bcc6a20edbd7e61507293537d950a03dc7b8e1bd50c18af22`。复用原 `InstallPlan`、CLI 的 Node 自下载校验、运行中 Agent 的再核、原 slot/sing-box 文件安装、installed GET 和原 Node 观察。不得改动旧 Plan 的字节与资格。官件无 `with_v2ray_api`；正式业务切换/失败恢复、A/B 和到期/施限、同修订代理分别沿 PM08/10/09。

## 实施与单写

Worker `W07-singbox-managed-install-2308` 在 `/work/xui/.worktrees/w07-singbox-managed-install-2308`、由 PM 分配的冻结 HEAD detached，才开始实现。单写允许植入必要的新同包文件和直接用例：

- `internal/contracts/coreversions/{versions.json,catalog.go,install_plan.go}` 及本目录直接测试，`internal/controller/bootstrap/{releases.go,download.go,plan.go,verify.go,service.go}` 与一个本结果管理更新实现/直接测试，`internal/controller/coreversions/{releases.go,service.go,plan.go}` 与定向测试，`internal/controller/app/{controller.go,start_controller.go}` 与本产品生产测试，`internal/controller/httpapi/{router.go,bootstrap/handler.go}` 与定向测试。已有生产/回读函数够用处只调用。优先复用原 bootstrap 恢复注册点并保持旧 Task 识别。无新迁移、新状态库或共享独立机制。
- `internal/controller/sshtransport/{run.go,run_test.go}` 只增管理更新按原冻结配对执行的窄入口与回归，继续复用 `GetConnection`、实际 pool snapshot 与原 session runner。
- `cmd/xnode/{bootstrap.go,core_bootstrap.go,version.go,snapshot.go,snapshot_test.go}` 与一个本结果更新 command 及直接测试，`internal/node/install/{upgrade.go,layout.go,agent_install.go,bootstrap_ownership.go,units.go}` 与定向测试，仅必要处增加同包更新实现/调用。下游 core.install/slots/sing-box/runtime 先复用，若确需改在上级已给的 `cmd/xnode/core.go`、`internal/node/{ipc/deployment/core_install_handler.go,agent/singbox_management.go,slots/core_install.go,slots/core_install_singbox.go,singbox/assets.go,singbox/runtime.go}` 看实际差异，不触其他行为。
- `web/src/features/xray/{CoreVersionPanel.tsx,coreVersionFields.ts}`，`web/src/api/{ApiClient.ts,types.ts,restApiClient.ts,mockApiClient.ts,unavailableApiClient.ts}`，`web/src/components/taskLabels.ts`，以上的直接页面/API测试。选新管理组件只服务原 Node 与 sing-box 路径；无新工作区或泛升级设置。`web/src/components/taskLabels.ts` 仅中文同 Task 展示直接边。产品之外仅更新本任务合同及同树 `.local/` 验证材料。其他跨路径实际必要差异沿 PM 说明，需要永久 owner 协调由直属处理。继承已有功能、不删已有业务或 fallback。
- PM 独占原产品分支和唯一 draft、PM07 current 和 API/catalog 的原精确字段、影响本题的 PM01/PM03 合同、公开 `management-v0.1.7-pm07.17` 与私有 `.27` 必要非 latest 固定发行、两 VM 和任何保全原件。Worker 只在 detached 写，禁止 release、push、改远端、SSH/VM/System 试用及 NAS 动作，不读 PM 私有前态/期望。无需用固定现场才能交。只有找到已纳管 1.14.5/.16 的严格原配对或可还原的已有现场，PM 才分时写、独验与归还。不因缺旧配对再次冷初始化。原 #2307 Worker/Task 和旧现场收据复用。

## 必须跟产品一起交的最小证据

通过正常 Controller HTTP/实际路由、同库 Task/冻结结果和被调用的固定命令，观察当前目标、取消零 POST、一次明确提交、错误前提零节点替换，以及成对源/目标摘要和 Agent 实际加载成立的路径。提供不写现有 VM 的测试/验证材料，明示生产 provider、测试替身或现场各自范围。节点更新的后果须可观察，包含旧组件/旧运行对照、同 Node、真实 Task 终态、两边成功或已知/未知差异；旧 plans `.4/.13`（明确失败历史 retry）与 `.5/.16` 相容，已有 Xray plans 不变。1.14.6 原正常安装的独立场地证据由 PM 用不同预封预期实际亲验，核旧 .5 实际 PID/boot+配置、两新管理组件运行路径、原能找到的旧 Task/配置/信任、原 Core 安装一次及原持久 Task/日志、官件/真实同代 observation/中文 UI 和归还。可运行材料须提供明确命令/输入及只读原件；脱离实际目标的单测合格不记实机完成。

复用 `bootstrap.GitHubResolver/CommandRunner`、原下载脚本架构/固定 URL/SHA 片段、安装 package 的 stage/rename、`singbox.Observe`、`verifyAgentExecutable` 与 Core Install provider。外部对照读 [XTLS/Xray-install `download_xray`/`install_file`](https://github.com/XTLS/Xray-install/blob/9d3ad49a3294d4c1d042f1fb6a16360b4d1befd1/install-release.sh#L498) 和 [3x-ui `update.sh`](https://github.com/MHSanaei/3x-ui/blob/dad258e487c1bd288ce0c96e95cd809da4f77d96/update.sh#L553)。已核正式版本/先验摘要、候选准备和重启边；未采用外部安装、旧文件删除或缺摘要降级，因为 XUI 现有发布与运行身份已有完整 provider。全程 Git 与 wrapper 禁 `gc.auto`、`maintenance.auto` 并加 `fetch --no-auto-maintenance`；官方请求含跳转用正常 TLS。Worker 通过 role-mailbox 给 PM 报首次真实集成及最终对应 commit、scope、命令/产物和可复核局限，交付后自然结束。PM 管理独验、集成、发版与现场；无法按本段收口依 DELIVERY 先登记接续。完整 #2271 维持 open/draft。

## 产品与验证状态

实测固定 .26 的正常目录和浏览器不提供 1.14.6，安装 POST 400，管理更新 404。定向从隔离的原闭库验证普通 Bootstrap 和 DD 均在受理前拒绝专用 `management-` 标签。固定 .16 的两个实际程序分别拒绝 1.14.6 冻结计划，.5 对照通过其 Agent 计划校验。

原 Worker 提交 `eeeac2087a1952cb51334b92bfd83d2f8c37b37e` 已集成。隔离 amd64 上用候选 CLI/Agent，经生产中心、真实认证 SSH、原 Task 和 UDS 正常下载及安装 1.14.6，文件读取核对两版摘要，实际 1.14.5 PID、启动代际与配置保原。管理更新的正向接线证据使用测试回执；真实旧 .16/.5 的候选更新在 PRoot 内读取 `/proc/<PID>/exe` 前置失败，两文件未被替换。正式 systemd 下同一已管 Node 的管理更新、随后安装和实际运行中心观察，仍待找到同配对的在役目标或可恢复 Node 侧原件。保留原 .26 闭库和 key。 [#2308 原任务](https://github.com/wcyws/xui/issues/2308)
