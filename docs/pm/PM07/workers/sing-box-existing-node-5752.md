# #2309 · 已纳管 .7 节点从简中中心更新管理组件并安装官版 1.14.6

直属 PM07-sing-box-2271，能力目标 [#2271](https://github.com/wcyws/xui/issues/2271)，唯一产品分支 `codex/pm07-sing-box-2271` 和 [draft #2273](https://github.com/wcyws/xui/pull/2273)。本任务 [#2309](https://github.com/wcyws/xui/issues/2309) 沿 N00-F06、C00-F04、C02-F01、C18-F03/F04。完整用户路径依原 #2271；本片以前态明确可判定的在役管理更新及显式文件安装为限。按 [唯一启动链](../../../README.md) 读 [原管理更新和安装合同](sing-box-managed-install-5734.md)、其 PRODUCT 和 ARCHITECTURE、PM01 安装基础、PM03 可信发布和 SSH、PM07 安装与 API_COMMANDS 的直接段落。原 .16/.5 的现场前态缺项由 PM 续保。

## 冻结行为

从真实已纳管 Node 自有原闭库/key 的一致副本启动固定 .27。中心中文确认仅呈现 `.16 → management-v0.1.7-pm07.17`，取消零 POST。中心实际新观察为官版 1.14.4。严格 SSH 验证原 CLI、已加载 Agent 的二进制与同 inode，官版 1.14.4 的实际 PID、代际和配置。同真实 UDS `command.xui/v1` 的 socket peer 即原 Agent MainPID，`snapshot.xui/v1` 的 `sing_box` 和 `management_health` 字段满足现有 peer 验证读取。当前中心冻结 .16 源，候选也硬约束 .16 程序与 1.14.5。旧 .7 的公开资产可继续严格验证。

- 沿原 `POST /api/v1/nodes/{id}/management/update`，用户在同一节点的「内核配置 → 内核版本」明确选择固定管理配对，核对该 Node、CLI 和 Agent 原版及目标后确认一次。取消和换目标无 POST。原 POST body 继续只有精确 `node_release`，旧 `management_update` 读侧和 `.16/1.14.5 → management-v0.1.7-pm07.17` 继续可用，增加一项 `.7/1.14.4 → management-v0.1.7-pm07.18` 给正常中文入口。用户可核对并明确选匹配项，实际资格以执行前独立验证为准。无需依赖旧安装历史或猜测保存的版本。兼容读侧只加必要字段，复用原页面、查询路由和状态来源。
- 固定目标唯一决定源 Node tag、private source commit 和当前官 Core 版本。原 `.16` 来源仍为 `ce104e1782d2ab81ccac18d5369db28c8efb179f`。`.7` 来源为 `c71dec65709e8374673db64ee56186e75e7e12c4`，公开 release `457629666`，metadata ref `beceffcb5ef9c1bfdb498abf738de8a25eedda73`。直接复用现有 resolver 严格验证 tag、metadata 绑定及两架构四件摘要。目标 `.18` 从原公仓待发表的专用 tag 读，普通 Bootstrap/DD 受理与候选 CLI 自身写前继续用途隔离。原 `.17` 资产、普通 Bootstrap/retry/安装目录和 Xray 路径保原。候选 Center、Node `.18` 为原两仓非 latest 固定版本，正式发布由 PM 负责。
- 同计划先核原已确认 SSHTrustSnapshot，与真实 pool 连接相符后发一次。远端继续核 `amd64/arm64`、固定官方 HTTPS 与跳转 TLS、两新件摘要，通过后才调用候选 CLI。候选自己的 build tag 决定精确旧源和 Core，验证旧两程序实际版本和 SHA，当前 systemd Agent 实际 inode 与磁盘一致，旧 `.7` 原 UDS 主体和健康、当下官 1.14.4/PID/boot/配置可信。复用既有锁、预备文件、Agent 原同路径和单 unit 的替换/加载顺序，核新 Agent 后发布 CLI。成功发回原 `node.management.update` 的完整同一 ID/plan/Node 前后观察。中心依计划独立按该官版的实际架构/hash 核同 Core 与新 Agent 重载。片外值、错误 source/目标/进程或信任拒绝，已知失败/部分/unknown 沿原结果语义。保 Node DB、身份、SSH 信任、Core 服务/配置和原有效运行。无自动重试、新 migration、持久状态、用户命令或信任例外。
- 管理就绪后独立使用原安装确认和 `node.core.install`，原冻结计划、CLI 和真实运行 Agent、节点自下载官版 1.14.6、同路径文件读回。此版本继续只有安装和文件核验资格。两份新的 Task 之外原 bootstrap、既有 Task/日志、中心数据和原运行读数可复核。可恢复 A/B、实际施限、同 applied 业务修订及代理归原 owner。

## Worker 执行权、最小交付与 PM 独验

直属 `W07-singbox-existing-node-2309` 在 `/work/xui/.worktrees/w07-singbox-existing-node-2309` 按原结果的 exact detached HEAD 执行，产品 commit、GitHub 集成/发版、全局及领域 current 由 PM。允许下列 tracked 路径及各自现有直接测试。

- `internal/contracts/coreversions/catalog.go` 中管理固定配对及同目录直属定向测试。管理配对独立于现 bootstrap 资格和旧 Plan。
- `internal/controller/bootstrap/{management_update.go,releases.go}`、`internal/controller/app/{controller.go,management_update_production_test.go}`、`internal/controller/coreversions/{releases.go,core_update_integration_test.go}` 及相应同包管理更新定向测试。直接调用原 router、SSH trust、Task 和现有同架构下载。新路径必要性先给直属 PM。
- `cmd/xnode/{management_update.go,management_update_test.go,core_bootstrap.go}` 候选的精确 source/Core 与管理用途拒绝。现有 `install`、snapshot、UDS、singbox sampler 和 install plan 仅调用。若锁定旧 `.7` 有可证 wire 缺口再用实证报 PM。
- `web/src/features/xray/CoreVersionPanel.tsx`、`web/src/api/types.ts` 与同组件直接测试。给原中文面板两项明确选择，保持旧页面可用。`tools/release/xnode/publish.sh` 仅允许两个精确用途标签走同原发表机制，执行发表归 PM。
- 同树 `.local/` 放 Worker 自有合成材料和证据。现场、SSH/VM/NAS、PM 私有库/key 和其它树 `.local` 由 PM 保管。可按正常 TLS 使用公开 .7 源、官方文件。保全既有业务或兼容流程。Worker 在 detached 交付，保持原唯一集成分支/PR。

交货为一份可集成的 commit 及可复核的生产链材料。从正常中文选择与 body 到真实路由、同库持久 Task 冻结、严格 SSH 与候选 CLI 的实际配对拒绝，呈现源/Core 不匹配时写前拒绝。至少最小定向证明覆盖 `.7/.4` 的冻结新选项、`.16/.5` 正常和具体非法输入、以及 `1.14.6` 用原路径产生的可观察结果。现有定向用例可直接复用。真实候选与替身各依自身结果，PM 实机另用不同配对。给 PM 独验所需的正常 UI 操作、最小命令、预期字段和失败解读。Git auto gc/maintenance 停用，fetch 用 `--no-auto-maintenance`，所有官方请求正常 TLS。参考 Xray-install `9d3ad49a` 的 `download_xray`、3x-ui `dad258e4` 的 `update.sh` 固定件下载和准备顺序，复用本项目实际 resolver、安装和进程代码，沿原强制 SHA 算法。

Worker 首次核验后报状态，首个真实生产接线证据报 checkpoint，独立可复核 commit、局限和材料交付后 delivered 并自然 final。PM 用不同真实配对、固定发行、中文操作和原 Task 读回独验，核原 Core 同代、两新组件现役、实物、中心、文档和成套归还。Worker 发现越界需求或实证首差沿 PM 处理，按 DELIVERY 到界接续。原 #2307、#2308 的证据按版本复用。

## 固定发行与实机结果

[中心 .28](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.28) 及 [管理专用 .18](https://github.com/wcyws/xui-releases/releases/tag/management-v0.1.7-pm07.18) 均取源码 `5e505bc68809416f8d63204a0bce38b0ea1ba022` 的固定预发行。Linux amd64 Docker 主机可按发行页一条命令安装。PM 在 Debian 12 amd64、Docker 29.6.2 与官方 Alpine 3.24.4 从实际固定包正常 load 并打开简中节点页。随后用同一生产二进制的 Linux 入口和原闭库/key 的一致副本，从同已纳管节点确认管理更新 `0646b51c4fb3f5a4a870f09b6da07f92`。真实 .18 CLI/Agent 已安装并核新的 systemd Agent 加载。随后明确安装 Task `f8d54e6aa51fad0af5ec9339e69a6055`，成功安装官版 1.14.6。中文中心同节点读到已核验的 .4/.6 文件与新鲜的 1.14.4 运行，独立 SSH 核原 1.14.4 PID、代际、二进制和配置完全相同。原初始化 Task、Node、信任和旧闭库/key 保全。新旧 Node 前态与返回配对各有成套受限材料，两处现场已归还。arm64 已构建并核官件。

原 `.16/1.14.5 → .17` 继续用 [#2308 的既有证据](sing-box-managed-install-5734.md) 和自己的待恢复配对。当前运行没有 applied 业务修订。正式应用、可恢复 A/B、实际施限及同修订中心代理沿 [#2271](https://github.com/wcyws/xui/issues/2271)。
