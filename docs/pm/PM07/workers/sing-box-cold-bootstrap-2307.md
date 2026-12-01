# #2307 · 官方 sing-box 1.14.5 冷节点管理初始化

Worker W07-singbox-cold-bootstrap-2307，直属 PM07-sing-box-2271。Assigned cwd 为 /work/xui/.worktrees/w07-singbox-cold-bootstrap-2307，detached 于本合同提交。通信使用 /work/xui/tools/role-mailbox/role-mailbox，按 docs/core/CODEX_ROLE_WORKFLOW.md 通信小节执行。 [任务 #2307](https://github.com/wcyws/xui/issues/2307) · [原 #2271](https://github.com/wcyws/xui/issues/2271) · [唯一草稿 #2273](https://github.com/wcyws/xui/pull/2273)

唯一 PM07-sing-box-2271 持 #2271、产品 draft #2273 和分支 `codex/pm07-sing-box-2271`。起始产品基线 `ca2bb64f77bfb573bd263bee8ec58e0e39605559`。本 Worker 只在其独立、冻结合同提交的 detached 工作树写入。宿主、GitHub 集成及可信发行均由直属 PM 独占。受管冷初始化沿 PM03 C07-F01/F07/F08，实际运行和同节点观察复用 PM08、PM09 的 provider。单一可验收结果是正常中心按显式选择，经原 Task 对冷节点下载、校验、启动官方 sing-box 1.14.5，并产生同次可核验的管理回执和中心观察。

- Debian amd64/arm64 采用已有 SagerNet v1.14.5 native 归档和二进制，Alpine 中心校验器按原用途选择 musl。官方 release `459694537`、源码 `a6844a780ba173e189a018d0ac62df67cd50b8e9`。复用共享版本/架构精确查找和节点冻结下载。新 Node 资格 `v0.1.7-pm07.16` 仅配 sing-box 1.14.5。保 1.14.4 原 `v0.1.7-pm07.13`、现六种历史 retry-only tag、1.14.3 安装用途及 Xray/DD 原入口。
- 原 bootstrap 目录列两版、各自匹配组件与可用性。简中菜单显式选择匹配的 Core、版本、组件和原 loopback API。缺可信发行显示不可用，配置不可提交。沿原 SSH 测试、信任、固定路由 POST/202/原 Task 终态与中心观察，保现有手动确认。
- 原 Plan 冻结同次输入、两架构资产及身份、空业务管理 JSON 与 canonical Agent。新 .5 的 plan、远程预检和 Node lock/owner、实际官件及管理回执绑定显式版本。.5 路径纳入既有预检和归属检查，保既有 .4 保护及未知安装拒绝。成功依原单一 unit、唯一配置、fresh health/snapshot 和可信同代实际进程。直接采用 #2306 已验版本观察。
- 原 Task 九字段与持久读写方式保留。原明确 failed 可手动重试，须相同准确配对、冻结资产与 Plan ID/root；旧失败原样接续，unknown 和错配继续拒绝。用独立样例核旧 .4/.13 与至少一个原历史 .4 重试的固定输入、Plan ID、选包和收据，保全部旧 tag 资格。旧留存任务保持原地。首次冷初始化业务 revision 为空，实例真实零和持久流量不可用各循原合同。

## 实现与验证范围

允许直接需要的 `internal/contracts/coreversions/{versions.json,catalog.go}`、`internal/controller/coreversions/service.go`、`internal/controller/bootstrap/{plan,verify,download,service,confirm_existing}.go`、`cmd/xnode/core_bootstrap.go`、`internal/node/install/{bootstrap_ownership,xray_unit}.go`、`internal/node/singbox/{assets,runtime}.go`、`web/src/features/nodes/NodeOnboarding.tsx`，以及这些直接对应的原测试、`internal/controller/bootstrap/bootstrap_integration_test.go`、`internal/controller/coreversions/core_update_integration_test.go`、`web/tests/NodesPage.component.test.mjs`。可执行验证和原证据存自己的 detached 树内 `.local/`，本任务合同记录入口。永久 owner 与原公开状态合同保持。其他生产路径如有必要，先给 PM 具体 provider 差异和准确路径。

按 docs/README 唯一链，读 PRODUCT Core 扩展、中心保存与应用、两层计量和节点自下载，PM03 可信 Bootstrap 的正常 Task、既有归属及冻结重试，PM08 当前运行、PM09 同 Node 持久采样与详情，PM07 原 #2271 与 #2306。采用 XUI catalog `LookupAsset`、Node 下载与 slots、原 systemd binder/Observe 和既有同节点观察。已对照上游 sing-box 固定 a6844a78 的 `release/config/sing-box.service`、`cmd/sing-box/cmd_check.go`，XTLS/Xray-install 固定 e741a4f5 的 `install-release.sh` 的先核摘要再安装。XUI 继续用自身 FHS、单配置和受管 unit，直接执行固定官方程序。

使用独立本地 Node/SSH、自有配置和端口交可运行证明。最小证据为原计划/执行链的 .5 显式输入和实际管理回执、匹配与拒绝、.5 路径保护和原明确失败/冻结重试。给定向 Go/页面验证命令、实际结果及 exact detached commit。若独立实验实需替代发行响应或服务观测，指出替代点，并保存实际官件及原始结果。PM 另以预封不同输入亲验正式公开 Node 组件、真实空库简中中心、原 Task 和两机。凭据、私料和现场归各自 owner。用户最终在役升级、持久 A/B、实际施限和同修订代理沿原 #2271。

Worker 的可执行材料、首次差异、真实回执与复跑前提均在 assigned worktree 的 `.local/2307/README.md`。该入口随 detached 提交交直属 PM 保全。

本任终点是本结果的代码、最小可执行证明和证据交唯一 PM，或保全首差并交回具体接续。精确版本/冻结重试、来源或授权、单写占用或归还、跨 owner 接线与上下文负担均提前复核。默认 `gpt-6.2-sol/max`，依据为可直接调用 PM03 生产入口和 #2306 运行/观察及可独立验证，权限 never/full。所有 Git 及 wrapper 禁 gc.auto、maintenance.auto，fetch --no-auto-maintenance，官方逐请求 TLS。

## PM 独立验收与接续

[中心 .26](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.26) 从发行资产原装至隔离 Docker 29.6.2 和官方 Alpine 3.24.4，使用空库简体中文页面建立凭据、Node 并独立验证 SSH。操作者显式选择 sing-box 1.14.5 及[公开 Node .16](https://github.com/wcyws/xui-releases/releases/tag/v0.1.7-pm07.16)，原 POST 202 只提交一次。Debian 12 amd64 同一 Node `7ab8afce6b1bdd69af57ceaa6cc5d5e0` 的原 Task `b3a288d52483a520736573f81616562b` 成功，15 步。SQLite 原状态 `success` 与公共 `succeeded` 按原映射对应，阶段 `completed`、结果 `managed`。

实际 `sing-box.service` 加载官件 1.14.5，进程代际 `45625:23553552`。独立系统观察查同一可执行 inode、官方 native SHA256、唯一回环配置与实际 API。正常中心沿原 SSH/poll 和同 Node SQLite/raw 记录从详情读回 1.14.5、实例 0 B / 0 B、节点采样 UTC `2026-11-28T01:46:15.064668879Z`。首次管理状态下业务修订为空，持久计量不可用。两机已归还，原试用的官方 1.14.4、组件、库及信任按归还收据保全。

新发行源码 `ce104e1782d2ab81ccac18d5369db28c8efb179f`，公共 Node metadata `0537154e7ef17abc85b868cb2c7c5903f0f4edb4`。两仓 3+6 件 TLS 下载逐字相符。中心安装资产 `802784145`，105,822,354 B，SHA256 `1733af26910692a14d0cec410ff606ba537532dc417e1ca504b4000915eddb23`。发行页有固定命令及浏览器入口。arm64 为选包及构建取证。原 .4/.13 实际初始化、旧 .4/.12 的明确失败同 Plan/root 重试由 Worker 独立执行，PM 对官方旧 .4/.7 冻结计划作逐字验证，保留原旧 Task。

在役业务应用及失败恢复沿 PM08，真实 A/B 和实际施限沿 PM10，同修订中心观察及代理沿 PM09，PM07 延续原 draft 做正式集成。 [原 #2271](https://github.com/wcyws/xui/issues/2271)
