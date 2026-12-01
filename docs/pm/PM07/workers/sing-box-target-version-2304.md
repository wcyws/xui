# #2304 · 同节点保存 sing-box 1.14.5 目标并按版校验

直属 `PM07-sing-box-2271`，稳定主管决定 5702。同一 [#2271](https://github.com/wcyws/xui/issues/2271)／[draft #2273](https://github.com/wcyws/xui/pull/2273)／`codex/pm07-sing-box-2271`。Worker `W07-singbox-target-2304` 使用分配 cwd `/work/xui/.worktrees/w07-singbox-target-2304` 和含本合同的 detached 提交。产品基线 `2bf6c996470b00a7d50cb4f73dd5a9b7cf43dfb9`。Sol 6.2/max、never/full，适合使用既有端到端链的有界实现。全程 Git（含 wrapper）禁 `gc.auto`、`maintenance.auto`，fetch 加 `--no-auto-maintenance`，官方 HTTPS 逐请求验证 TLS。启动从 [docs/README](../../../README.md) 唯一链，按 Worker route 读本合同、适用 USER_REQUIREMENTS、DELIVERY、PRODUCT、WORKFLOW 及直接实现。

## 用户行为与直接依赖

1. 在同一已纳管节点的正常中文「内核配置」里，管理员可明确选择 sing-box `1.14.5`。改本地目标后仍由本人点原「保存草稿」，同库重开按原 GET 读回该节点和精确目标。继续允许 `1.14.4`，已有 `v1.14.4` 兼容与默认选择按原行为保全。`.3` 的官方安装和已装文件读取照常，不能用作草稿目标。复用现有选择交互和原「将目标版本加入本地草稿」直接消费者，保留既有 Xray 控件和流程。保留合法已保存和暂不可编译的历史 Draft，校验不改 Draft 保值语义。
2. 沿 C29-F04、C10-F01/F02 同一 Draft 载体，C10-F06 原冻结读 Draft/现有身份 Binding 后交 C17-F01 编译。让相同选定版传到 `CompiledNode.target_version` 及原 consumer，普通配置沿实际官件确认兼容，保留绑定身份、API 地址、原普通/高级区分和全字段。无新的目标或运行权威。拒绝不存在的目标版继续走 `core.target_version` 的既有字段错误。涉及原历史已保存输入时保留原值；保存本身不按远端安装状态选择运行版本。
3. C10-F05 仍从实际已保存 Draft 同次冻结/编译后官校。无 TLS 使用中心所选版官方 musl `check`，TLS（含普通 Hysteria2）使用所选节点的同版官方 native 文件及原 SSH 认证/信任，送同次编译 JSON 原件。按用途、版本及架构核对实际官方文件摘要和版本，前者 `.4` 既有有效条件仍可用。官件不可用和真实官方拒绝沿原 HTTP/报告错误，不调用别版来代替，不向外输出配置、证书私钥或原官件诊断。保留既有接口响应和判定语义，页面以实际保存、编译和校验各自来源表达；请求之间无原子快照保证。既有 Xray 校验及中心探针客户端照常。
4. 保留官方目录的 Xray 与 Node 安装／引导配对。由 PM 发布私有固定非 latest 中心 `.24`，复用 Alpine、原安装打包和真实版本核验。公开 Node `.13` 继续复用，正式 Push/Node Apply、计量、运行观察及私有来源照旧。正常页面能分开读保存目标、已装 `.5` 文件、采样实际 `.4` 和原业务修订。编译或校验无安装、Task、业务 revision、Apply 或改策略的副作用。PM08、PM10、PM09 分别持有 Node Apply、计量及运行观察和探针的后继；PM17、PM16、PM06 永久 ownership 保持。

## 复用与官件事实

复用 `CoreVersionPanel` 与 `coreVersionFields.ts` 已生产使用的版本精确匹配、局部提交及原 Save；Go 复用 `compileSingBox`、`validateSingBox` 两官校路径、`coreversions` 单目录与原构建脚本。现 [Xray #2165](normal-core-update.md#唯一-compiler-目标映射) 区分安装、显式保存、编译和运行确认；`CompileNode` 使用精确目标别名归一。Xray 有自己的目标渲染行为，当前只改 sing-box 普通兼容范围。查明其生产入口与直接消费者后再设计。

上游未修改官方版本 `v1.14.4` 源 `c005f35300ce76427dc285481ec5695f5b179cd2`，`v1.14.5` 源 `a6844a780ba173e189a018d0ac62df67cd50b8e9`，`cmd/sing-box/cmd_check.go` 实取两版逐字相同，按 `readConfigAndMerge → box.New → Close` 检查。直接使用正式发行程序，两 native 已在 catalog，公开 .13 原件由 PM 独验。两件 `.5` musl 实取核验如下；amd64 实际自报 `1.14.5`/上述源修订/with_musl，arm64 核 ELF 架构及归档内二进制原字节。按 URL、归档和二进制 SHA256 复用现有打包核验。使用实际对应的官方源及许可说明。[官方 1.14.5 发行](https://github.com/SagerNet/sing-box/releases/tag/v1.14.5) · [实际 check 源](https://github.com/SagerNet/sing-box/blob/a6844a780ba173e189a018d0ac62df67cd50b8e9/cmd/sing-box/cmd_check.go)

| 架构 | 官方资产 ID | 归档 SHA256 | 二进制 SHA256 |
|---|---|---|---|
| amd64 musl | 796878348 | `936cc80d53a2129ff0cdfba8226030ceae9e0499e6dfc3b79bcab741e9021982` | `9cf4d31acb76696c64b4c3214854bc72a68c703482781ddd2158dbf95ab9d06a` |
| arm64 musl | 796878407 | `ecf99d2f0d3a5506f5ac54c818794a4932d3eeedef8c80578ad9e15b261e7342` | `ddab5e6420048f84281851b31e5af4c10dbeb87af8c233c74d64360f713ebc7d` |

## 单写、检查点与独验

Worker tracked 路径限 `web/src/features/xray/{CoreSettingsForm.tsx,CoreVersionPanel.tsx,coreVersionFields.ts}`、`web/src/pages/XrayPage.tsx`、`web/tests/{XrayPage,CoreVersionPanel}.component.test.mjs`；`internal/controller/drafts/` 直接 sing-box/validate/frozen 路径及定向测试；`internal/xraymodel/compiler/singbox*.go`；`internal/contracts/coreversions/`；`internal/controller/app/` 对应装配或定向测试；`internal/controller/coreversions/core_update_integration_test.go`；`tools/release/controller/{build-artifacts.sh,THIRD_PARTY.md}`、必要时 `Dockerfile`；本合同实际实现简记。若发现其他直接消费者有硬编码需要改，先送原调用、必要性和拟路径给 PM。只在 assigned cwd 写 tracked 路径和自己的 `.local/` 材料；PM 的现场、发布、工具链缓存及独验私料不作为 Worker 资源。Worker 保有实现工作树单写，PM 保有唯一产品分支/发布/现场单写。使用现有正常 provider 和本地独立运行条件。测试使用非现场另备输入，原有覆盖沿直接变动选最小回归。

本任为一个可验收实现。首次生产真实链取得 Save、同已存 Compile 和所选官件校验证据后向 PM 发 checkpoint，结束条件为完整本片实现、可执行验证材料交 PM 并自然结束；发现版本或 native 配置兼容冲突、真实搭建前提、允许路径或上下文变化时先发精确反证。最小材料给原命令、配置来源、后台/浏览器操作入口、实际 HTTP/SQLite 同存储目标和编译结果、调用路径及 checker 退码；至少实际核过 `.5` 与 `.4` 两版本、无 TLS 中心与 TLS 原目标侧、一次不可用或拒绝及原 Xray 定向。覆盖实证以直接需要为准。PM 独立在可取得固定 `.24` 与 `.13` 已管节点上使用不同输入，亲自从简中真实页面明确 Save、关闭重开、Compile/Validate 与目标和实际运行读回，核 Docker 固定命令、官件和两端归还。依据 [用户要求](../../../user/USER_REQUIREMENTS.md#当前接管与文档维护) · [产品](../../../core/PRODUCT.md#中心保存与节点应用) · [消息箱操作](../../../core/CODEX_ROLE_WORKFLOW.md#回执与报告)。

## Worker 实现简记

原 `CoreVersionPanel` 精确匹配和局部提交仍经 `XrayPage` 的原 Save 持久化。Web 与 Draft 编译从同一 `coreversions/versions.json` 取得 `.4`／`.5` 资格。`compileSingBox` 对同库冻结的目标规范化裸值或 v-tag，并由原 `CompileSingBox` 将其写到 `CompiledNode.target_version`。对应两版继续使用同一普通 native 结构。校验消费该次已编译目标和字节：无 TLS 用固定中心 musl，有 TLS 用原认证 SSH 及目标架构 native。两端按版本核程序摘要和自报版本。校验响应沿原报告合同，页面显示本次通过或失败，以及独立返回的编译目标。中心沿原打包入口保留 `.4` 的文件路径并加入 `.5`，Node `.13` 仍消费原安装计划及 native 目录。

Worker 可执行材料位于本 assigned cwd 下的 `.local/target-2304/proof/run.sh`，先读相邻 `README.md`。本地独立证明使用生产嵌入中心、真实认证 SSH 和公开 `.13` Agent/CLI，实际管理进程为官版 `.4`，历史修订是明示的合成前置。Worker 真实首结果见直属 checkpoint 5705。固定 `.24` 集成、发行及独立现场由 PM 接续。

## PM 独立验收与固定发行

产品 `700a317934452840cfd3078ae25b20c142b8e4d2` 原样集成 draft #2273。三件 `.24` 资产由官方 HTTPS 完整取回并与本地发布原件逐字相同。发行命令实装于 xnode-1 的 Docker 29.6.2 默认 containerd 存储，继续同一数据库和密钥。与发布的 Node .13 来源分列，不重发 Node 或改变任一仓正式 latest。 [固定 .24](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.24) · [公开 Node .13](https://github.com/wcyws/xui-releases/releases/tag/v0.1.7-pm07.13)

PM 的独立 Rowan RAW VLESS/Direct 在同一个节点经中文工作区和持久库验证。原 .4 草稿为版本 2。把 .5 加入本地草稿时独立 GET 仍为 .4，明确保存后版本 3，新浏览器读回 .5。非 TLS .4 与 .5 均成功编译，普通 native 和所选既有身份逐值符合预定输入。随后用原表单明确保存节点的证书与私钥路径，版本 4 在新浏览器重开，TLS 原生引用与预期相同。中心 .4/.5 和选定 Node .5 三次真实 Validate 200，由真实执行文件观察独立归属。旧 .3 仍可安装但本地目标提交禁用。保留所选节点已安装文件，页面的新保存观察与独立 SSH 都读到实际 1.14.4、同运行代际和空业务修订。停库 `integrity_check` 均通过，原密钥、节点、信任、身份／绑定、两个 Task 及六条日志逐值一致。xnode-3 原 .7/.4 试用已复位，xnode-1 原服务、隔离 daemon、防火墙、转发及 SSH 逐项归还。

Worker 的独立真实目标验证另证 .4 TLS 可用、错配私钥退出 1、缺对应程序返回 503，两版及应用不可用边界。整页组件有一项原 Xray Basic 断言在冻结前和候选均失败，相关 Go、版本面板、TLS 页面及实际嵌入生产构建通过。PM 更正了首个构建的 VCS 标记，保留失败收据，随后以原干净提交构建并发行。PM 独立浏览器的 TLS 标签定位首次失败时，.5 已存步骤已成功；从同一实际保存态继续，未重复选择保存动作。全部真实步骤和原始收据留 PM 本次受限目录。PM07 后继沿 #2271 和稳定 Supervisor 的有限安排。
