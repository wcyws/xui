# System 手动 TCP 线路调优

[#2328](https://github.com/wcyws/xui/issues/2328) 属于 [#2318](https://github.com/wcyws/xui/issues/2318)。W00-2328 直属 PM00-2318。产品基线为 main `5027f884209e1a8ee359ff52512c99bf33ca19ba`，唯一产品分支为 PM 的 `codex/pm00-macvlan-2318`，Worker 在 `/work/xui/.worktrees/w00-tcp-route-2328` 从本合同提交 detached 工作，向 PM 交提交。本任务覆盖 [Controller 运行与交付裁决](../../../core/PRODUCT.md#controller-运行与交付裁决)里的手动 TCP。首次接入、DD、双核运行和整套 Compose 继续由 PM 沿 #2318 分别实证。

## 管理员操作与参数来源

在中文 System 的网络调优区保留原固定 BBR/FQ/TFO 三键入口及其 wire、行为和历史。增加线路调优。管理员指定已保存节点、直连或中转、客户端下行 Mbps 和接收窗情况、每跳 RTT(ms) 与丢包率(%)、各节点端口 Mbps 与内存(MiB)、BBR 或 CUBIC。中转须选择不同的中转和落地节点并明确程序转发或内核 DNAT。线路用管理员实际测得的 RTT/丢包，标明测量方向；缺少必要输入时可继续填，不能给出可应用的计划。无需主动测网或新增探针。选项、单位、端点和限制用简中。在真实执行前展示各目标九项具体值、推导依据、适用条件、影响范围；输入/目标变动须重新核对。预览、改输入和取消不创建 Task、不连接节点。浏览器和中心均无需访问第三方。

- 直连只有服务器。程序中转的两段 TCP 分别计算，第一跳带宽取电脑与中转端口较小者，第二跳取中转与落地端口较小者；中转机服务第一跳并接收第二跳，分别按本机内存预算给发送/接收上限，落地机按第二跳。直连或单跳服务器两方向用该跳。DNAT 只转发包，落地机才是 TCP 端点；用全程最小带宽、两跳 RTT 之和和合成丢包率 `1-(1-p1)*(1-p2)`。中转机在该模式无应用按钮。
- Omnitt V6 的实际表单、转发语义及九键输出已由 PM 核实。其公开网页把计算交给同站服务端，网页给出的配置和 shell 分开。XUI 内置可核的线路/资源算法；在预览说明算法来源，不把其结果或测速说成 Omnitt 的原数值。直接移植 MIT tcpfit 的 `calc_bdp`、`calc_buf_max` 到 Controller 的纯计算：BDP 为 Mbps × RTT(ms) × 125 的整数部分；上限为 2 × BDP + 2 MiB，取节点内存 / 32、256 MiB 两个上限，并按原实现至少 4 MiB。沿参考支持的内存（至少 128 MiB）。只移植这两个算式并附原版权和许可。每跳/每方向给出 BDP、缓冲上限及实际限制因素。丢包和接收窗用于解释线路与客户端对单流的限制，明确管理员的估算/未知；它们不改变这两个开源算式，不编造吞吐预测。接收窗可用实值给出 window/RTT 的理论上限，或按所选较小/较大/未受限说明限制和未知；不把单流估算当实测速率。两跳的输入、结果应能区分。
- 九键为 `net.core.default_qdisc=fq`、`net.ipv4.tcp_congestion_control=bbr|cubic`、`net.ipv4.tcp_wmem=4096 16384 <发送上限>`、`net.ipv4.tcp_rmem=4096 131072 <接收上限>`、`net.core.wmem_max=<发送上限>`、`net.core.rmem_max=<接收上限>`、`net.ipv4.tcp_notsent_lowat=131072`、`net.ipv4.tcp_mtu_probing=1`、`net.ipv4.tcp_slow_start_after_idle=0`。说明内核/选定算法支持、SSH 账号权限、已有连接/现用 qdisc 与持久输入的边界。所选算法不可用时报告原因，不擅自切算法、安装内核或改接口。旧预设的 TFO 不是线路算法的一项。
- 参考网页脚本的 tc、模块加载、全局加载和恢复命令不作为 XUI 远端命令。应用的数据只取中心按同一输入推导的有限参数；客户端、历史 payload、引用网页都不能指定任意命令、路径或 sysctl 项。BBR 的可用性应以节点实况判断，预览阶段只说明执行条件。

公开网页固定为 [Omnitt V6](https://omnitt.com/) 与[表单及服务端请求源码](https://omnitt.com/_next/static/chunks/3015c52a62ebab9a.js)（SHA256 `482f73ab3aea4eaae0f8c55ae21acc9088e6f17384a72342684bd5b53e75a86f`）。两份已有输入/结果和第三种 DNAT 的独立实查见原 Issue。数学实现来源为 [tcpfit 固定源码](https://github.com/Kylin010/tcpfit/blob/38fbf5af30daf87735f2ffbc5e0905033ee2b86e/tcpfit.sh#L709-L752)及[MIT 许可](https://github.com/Kylin010/tcpfit/blob/38fbf5af30daf87735f2ffbc5e0905033ee2b86e/LICENSE)。采用其纯计算，应用、远端认证和恢复直接复用 XUI。Linux 参数含义见[内核文档](https://docs.kernel.org/networking/ip-sysctl.html)。

## 明确应用与恢复

SystemPage → NetworkTuningPanel → ApiClient/REST → 原 systemops HTTP adapter、C25-F08 NetworkTuningService → 现有 NodeRepo、同库 TaskCreator/唯一 Dispatcher/一次性授权、共享认证 SSH → 原 Task/Feedback/按 ID 详情。原架构见 [Task 列表与详情](../../../core/PRODUCT.md#task-列表-api-ownership)及[三键生产合同](../../PM13/workers/network-tuning.md#产品合同与直接依赖)。不增加调度器、缓存、独立数据库或新凭据入口。生产只需同一份本地推导供预览和提交使用；查询/预览可用只读语义的 POST。用户对当前预览的一个明确端点一次确认，对第二端另行确认；两端分别记录 Task。排队 202 只代表接受，不滚动自动提交或重复写。保护原 System 共享 pending、切换/取消过期确认。

写之前按该节点保存完整九项运行原值、拟控制的 XUI 专用 sysctl.d 文件原先缺失或已属本工具的准确字节；缺项、无法确认所有权/支持或无法持久保存恢复依据时不写。保全既有三键文件和其他配置。沿旧服务的 before 持久化、分阶段真实 SSH 退出/运行回读、标记的普通文件写入及字节回读。向管理员显示原 Task ID、实际节点与前后值、持久文件原态和现态，完整匹配才报已应用。非原子失败/断连如实给 failed/partial/unknown 和已取得的观察。重开同 DB/key 可查原记录，正常启动不从旧 Task 复原写入授权。

恢复在 System 单独选择本节点、该次线路应用 Task，展示拟恢复的九个原值及文件原态，由管理员再次明确确认。中心只消费同一节点、同种原应用的完整可验证前态，不能把旧三键历史、别的节点、恢复 Task 或未知缺失前态当作授权；若当前端点身份不确定按既有信任流程处理。不要静默覆盖后续调优/非本工具文件，遇到不可归因的现态明确返回，由管理员核对。对本次明确可归因的部分写入支持按保存前态恢复。恢复创建新 Task 关联原 ID，保留原 Task 和历史；运行回读逐键验证（sysctl 向量按字段比较），持久文件须恢复为原字节或原本缺失，分别读回。恢复结果可能部分/未知，界面须准确显示；无自动回滚、重放或重启。

## 路径、材料与独验

下列生产路径由唯一 W 在 detached 树改动，永久领域 owner 保持。只改本操作直接消费范围。

- Web：`web/src/pages/SystemPage.tsx`、`web/src/features/system/NetworkTuningPanel.tsx` 及同目录新的 `RouteTuningPanel.tsx`（需要时）；`web/src/api/{ApiClient,restApiClient,types,mockApiClient,unavailableApiClient}.ts`，mock/unavailable 仅同步接口。直接测试为 `web/tests/{SystemPage.component,restApiClient.contract}.test.mjs`。
- Controller：`internal/controller/systemops/network_tuning{,_state,_test}.go`、同目录新增 `route_tuning*.go` 及从 tcpfit 移植算式所附许可；`internal/controller/httpapi/systemops/network_tuning{,_test}.go`、同目录新增 `route_tuning*.go`；`internal/controller/httpapi/router{,_test}.go`，`internal/controller/app/{controller,start_controller,network_tuning_production_test}.go` 与新增 `route_tuning_production_test.go`。只注册/接入实际新行为，原 Task、SSH、反馈、凭据/存储的现有生产者直接调用。同库可按原 Task ID 读取。确有遗漏报直属 PM 在本任务补精确路径。
- 随交材料为 `tools/pm13-network-tuning/route-{browser.mjs,example.json,README.md}`，必要时同目录 `route-run.py`。复用旧 browser 的正常导航、真实请求和 Task 链接；旧 run.py 硬编码历史地址、改属性及 seed，不能对当前现场运行。对外部样例支持只读 preview/cancel 与明确选择的单节点 apply/restore 三种动作。记录原请求、响应、页面实际显示和端点/Task ID；先保存观察再判断，PM 可换另一组输入及新目录重跑。提供准确 normal build、启动/连接和逐项命令。Worker 本地新库、开发浏览器及测试，自备正常可选的本地可恢复环境；项目现场、两库/配对和远端单写均归 PM，私有入口不转授。
- PM 先于派工独立固定不同输入、三拓扑逐端的九值/条件；不以 W 结果反算。开发入口先证真实嵌入 System 与本地推导、确认取消零执行、旧预设；归还真实节点的阶段再由 PM 用独立浏览器和获准可恢复节点，独立取原九值和文件态、一次确认、按 ID 追实际运行及持久回读、另点恢复并比对原值/原文件。真实端点多于可用时分时实测，按实际覆盖报告。独立材料与目标身份、终态/缺项由 PM 保管。只读预览不证明写入，参考生成不证明 XUI 应用。应用、恢复及当期整套发布只有各自实证后才可报告。
- PM 单写本合同、PM00 current、必要接口事实/指南、GitHub PR、与现场有关的独验和合并验收。W 交一项实现并保留原历史，无获准长期债。开发首次可运行的 System 预览及真实绑定给 PM checkpoint，继续同一任务；遇到参考/恢复前提或权限实质差异，报清确切输入、影响、owner 和仍可做的部分。

## 固定实现的独验与界面返修

`6ce9aff4` 的独立中心实测了直连服务器、程序中转机、程序落地机和 DNAT 落地机。两台实际节点分时承担四种角色。四次从 System 确认应用，四次另选同节点当次的原 Task 确认恢复。各端独立 SSH 回读九项，专用文件从缺失到 340 字节再恢复缺失；原三键文件全程缺失。同库同钥重开后，八个准确 ID 各有相同 payload 和 19 条日志，两台原 SSH、服务及两试用已还场。第二跳 ICMP 0/8，实际填入独立同方向 UDP 8/8 的 RTT 与样本丢包。DNAT 核验只作用于落地机上的线路参数。已有专用文件的逐字节恢复为本地开发检查。[直连](https://github.com/wcyws/xui/issues/2328#issuecomment-7252169557) · [两跳三端](https://github.com/wcyws/xui/issues/2328#issuecomment-7252294479)

原 Worker 在本地真实 SSH 上遇到缺少 `net.core.default_qdisc`，保存八个可读值后终止，未尝试改运行值或文件。恢复负控另在开发库构造原应用记录，验证关联和不合格来源拒绝。早期 `06dac367` 的独立预览、方向及确认失效保留原范围。综合 REST 既有命令预设断言在合同基线同样失败。

同节点误选和任务原码的[原始反馈](https://github.com/wcyws/xui/issues/2328#issuecomment-7254044071)在 `5e3ff143` 修正。变更限线路面板与 `web/src/components/taskLabels.ts` 的直接显示映射。保留原系统键、ID、payload 和日志。PM 独立构建生产内嵌页。程序中转选同一节点实际预览一次返回 400，默认说明应为一端改选另一个已存节点；前后任务、日志、SSH 信任行数和目标连接都为零。将上述两份现场库分别复制并使用原配对，在隔离网络从正常任务列表按八个 ID 打开，中文类别、状态和阶段、完整记录、各 19 条原日志及原应用关联均相符。System 的直连排队与文件中文另用两份现场原 202 作显示输入，再通过真实原 ID 读终态。四端现场执行沿用上文版本。[PM 正常页复核](https://github.com/wcyws/xui/issues/2328#issuecomment-7254178841) · [产品集成](https://github.com/wcyws/xui/pull/2329)

## 工作区间与联系

W 从 assigned [唯一入口](../../../README.md) 经 Worker route 读本文件、适用 current、上述生产合同和公开源码。W 本任到一项可运行的开发实现与材料交 PM 独验，或先出现无法用原授权解决的路径/恢复依据差异；路由或真实节点数、未知结果、重放、越权、上下文承压触发复核。依据见 [DELIVERY](../../../core/DELIVERY.md#role-的防漂移与交接)。使用 [WORKFLOW 回执与报告](../../../core/CODEX_ROLE_WORKFLOW.md#回执与报告)，消息箱在项目主根 `.local/role-mailbox/state.sqlite3`，稳定上级 PM00-2318。W 默认 Sol 6.2/max、never/full，无 helper。已定来源、计算范围和单节点执行入口，按现行默认档启动；由 PM 独验集成。精确启动、运行、接续与验收见原 Issue 和消息箱。
