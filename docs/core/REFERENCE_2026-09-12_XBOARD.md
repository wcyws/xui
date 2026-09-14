# Xboard 流量额度与配置同步源码研究（2026-09-12）

## 结论与适用边界

Xboard 可借鉴的是：用户只有一份跨节点流量余额，节点流量单独累计，中心按用户当前资格向节点分发可用用户。不能照搬其中心 HTTP/WS 拓扑、直接增量上报、商业套餐绑定，也不能把它当作“中心离线仍精确执行跨节点共享硬额度”的依据。

XUI 当前边界以 [PRODUCT](PRODUCT.md#p0-功能) 为准：配置在中心持久化并由 UI 管理，节点只运行一套配置；节点额度 A 各自独立，用户额度 B 跨节点累计。这里的 A/B 是额度名称，不是旧 Slot A/B。以下固定版本源码发现保留；XUI 存储、离线和额度裁决引用现行合同，不代表业务实现已经完成。

## 来源、版本与复现

- 第一方仓库：[cedar2025/Xboard](https://github.com/cedar2025/Xboard)。仓库 README 自称 Xboard、链接 XboardOfficial，并在安装命令指向自身（[README.md:1–34][identity]），核实为所研究项目，不是同名 Xray 节点后端。
- 固定 commit：`4f48e61a2cbc6db5338872b6bdb45ef954ec1256`，提交时间 `2026-08-30T04:50:34+08:00`，标题 `fix(order): prevent duplicate refunds and redemptions`。研究当日 `git ls-remote ... HEAD` 与独立 clone 的 `git rev-parse HEAD` 一致；这是当日默认 HEAD，未声称为发布版或 README 安装命令的 compose 分支。
- 本地只读源码：`reference_projects/xboard-20260912-4f48e61/`，已由 `git check-ignore` 核实忽略；未改已有 checkout。本报告所有外部源码链接固定到上述 commit。
- 方法：静态追踪路由→鉴权→服务→队列→数据库→同步消息；未启动 PHP/Redis/节点后端，未验证实际断流时延或节点恢复行为。插件可改写用户列表与流量，因此以下描述为仓库默认链路（[ServerService.php:90–141][server]、[UserService.php:117–131][fetch]）。
- XUI 当前边界依据：`docs/README.md` 权威顺序；`docs/user/USER_REQUIREMENTS.md`；[PRODUCT](PRODUCT.md)；`docs/core/REFERENCES.md:40–73`。SSH 主动管理、节点不回连、节点自治仍是需要保留的边界；旧按节点 Client 配额与双 Slot 不能反向覆盖本轮裁决。

## 已核实的流量链路

| 环节 | 默认源码行为 | 对 XUI 的含义 |
|---|---|---|
| 节点识别 | V1 使用 token/node_id/node_type；V2 支持 server token 或 machine token，并核对 machine 所属节点 | 借鉴稳定 node/user 身份，不引入节点主动访问中心 API |
| 接收流量 | V1 `POST push` 接收 `{用户ID:[上传,下载]}`；V2 `POST report` 的 `traffic` 字段复用相同处理 | 数据被当作增量，不是累计快照 |
| 用户累计 | 对每个 user id 原子增加 `u += upload × rate`、`d += download × rate` | 同一用户在所有节点共用同一账本，符合 B |
| 节点累计 | 将该节点所有用户原始上传/下载相加，增加 server.u/server.d，不乘倍率 | A 与 B 是不同维度，可以同时消耗，不是互相转移额度 |
| 日统计 | 用户按 user_id/rate/day 聚合；节点按 server_id/type/day 聚合，各自在 stat 队列 | 历史统计与当前额度字段分开；不能把 Xboard 用户日报误称为每节点明细 |
| 用户资格 | `u+d < transfer_enable`、未禁用、未到期、属于节点 group_ids | 中心维护一份用户资格，可分发到多个节点 |

精确证据：鉴权 [Server.php:16–55][auth1]、[ServerV2.php:17–95][auth2]；路由 [V1 ServerRoute.php:14–26][route1]、[V2 ServerRoute.php:14–26][route2]；[UniProxyController.php:24–69][uniproxy]；[V2 ServerController.php:45–76][report]；过滤数据并分派 [ServerService.php:124–141][server]；分别分发到三个队列 [UserService.php:117–131][fetch]；[TrafficFetchJob.php:20–49][trafficjob]、[StatServerJob.php:50–78][serverjob]、[StatUserJob.php:48–125][userjob]。

例如，同一用户在节点 1 用 10 GiB、节点 2 用 20 GiB，倍率都为 1，用户 B 已用 30 GiB；两个节点 A 各增加 10 和 20 GiB。用户跨节点共享的是 B 总额，并非给每个节点复制一份 B。

### 重复上报与一致性限制

`processTraffic` 只过滤二元素数字数组，`trafficFetch` 随即入队，`TrafficFetchJob` 无条件执行增量增加；这条链路没有 report_id、批次序号、累计水位或幂等表。相同 payload 再上报会再次入账。HTTP 返回成功代表处理/入队路径已走到返回，不代表三个队列都完成。[server][fetch][trafficjob][uniproxy][report]

用户额度、用户统计、节点统计分三个 job，并非一个跨表事务。`TrafficFetchJob` 只尝试一次；统计 job 允许重试，其中统计写入与节点累计更新没有包在同一外层事务内，不能宣称 exactly-once。[trafficjob][serverjob][userjob] Redis `traffic:pending_check` 的集合只合并待检查用户 ID，不去重流量。

**XUI 采用建议**：继续由节点持久化累计量，中心经 SSH 拉取“每节点、每用户累计快照”并按上次水位更新贡献值，重复拉取同一快照不能重复收费；保留节点原始 counter baseline 与历史累计。这里是在适配既有拉取架构，不建议照搬 Xboard 增量 POST 再另加复杂消息系统。周期重置必须与原始累计分离；现行 [两层流量与限制](PRODUCT.md#两层流量与限制) 已明确 B 重置后收到的离线迟报计入新周期。

## 超额后如何生效

### 用户 B：中心判断，再分发资格

HTTP `user` 返回的可用用户仅含 `id/uuid/speed_limit/device_limit`，没有用户总额度、剩余额度、到期时间供节点自行做同等判定；ETag/304 只表示列表未变。[server][uniproxy]

流量 job 将用户 ID 加入 `traffic:pending_check`；每分钟运行 `check:traffic-exceeded`，查询 `u+d >= transfer_enable`，向相关权限组的在线 WS 节点发送 `sync.user.delta {action:remove, users:[{id}]}`。HTTP 节点则在随后拉取可用列表时看到该用户消失。默认 push/pull interval 都为 60 秒，可配置；还存在队列及网络时延，不能称为每字节即时硬截止。[trafficjob]、[CheckTrafficExceeded.php:16–61][exceeded]、[Kernel.php:34–39][schedule]、[uniproxy]

用户资料/禁用/额度/重置变化另走 observer→NodeUserSyncJob→NodeSyncService；`notifyUserChanged` 根据模型 `isAvailable()` 发 add/remove。[UserObserver.php:18–38][observer]、[NodeUserSyncJob.php:30–42][syncjob]、[NodeSyncService.php:57–85][sync]。注意，模型资格额外要求 plan_id 非空，而全量 SQL 列表无此条件；不要直接抽取某一个 helper 当作完整统一业务规则。[User.php:159–171][usermodel][server]

### 节点 A：发现的关键差距

Xboard 有 server.transfer_enable，用户获取订阅节点列表时会排除 `u+d >= transfer_enable` 的节点（0/null 为节点不限额）。但 `getAvailableUsers(node)` 没有检查该节点额度，配置构建也不下发节点剩余额度；流量累计 job 不负责移除该节点全部用户。全仓 `transfer_enable` 使用点与上述默认调用链未发现“节点额度耗尽→删除该节点所有运行用户”闭环。[ServerService.php:55–111,249–396][server]、[serverjob]

因此，**隐藏订阅节点不能满足用户已明确的 A 耗尽即禁用该节点所有用户**：用户已持有的配置不会因订阅列表隐藏自动失效。XUI 必须保留节点本地 A 检测和实际运行限制，不能把这一点委托给 Xboard 式中心订阅过滤。

## 重置与倍率

Xboard 用户周期重置在数据库事务中清 user.u/d，更新 last_reset_at、reset_count、next_reset_at，并保存重置前上传/下载日志；用户访问流量接口也会触发到期重置检查，后台每分钟运行 reset:traffic。[TrafficResetService.php:22–108,197–210][reset]、[UserService.php:137–155][userinfo]、[schedule]

下一周期可依套餐选择月首/月度/年首/年度/永不/跟随系统；这与商业套餐和 expired_at 绑定。实际代码在无套餐或 expired_at 为 null 时直接返回无下一次重置，不能仅据注释声称“永久用户默认每月重置”。节点手动重置只清 server.u/d，不清用户 B。[reset]、[ManageController.php:164–181][nodereset]

倍率在接收上报时通过 `getCurrentRate()` 选取：未启用时段倍率则使用固定 rate，否则使用中心当前 `H:i` 命中的第一个区间；不按节点实际产生流量的时间拆分。迟报跨倍率边界会按收到时倍率处理。用户账本乘倍率，节点账本不乘。[Server.php:561–572][rate]、[fetch]、[trafficjob]、[serverjob]

**XUI 采用建议**：UI 直接管理用户总额度、周期已用、剩余、重置时间和启用状态，节点页面单独管理 A；手动重置 B 不重置 A，重置 A 不重置 B，也不改变 Xray raw baseline/历史累计。用户未要求倍率、套餐订购、余额、优惠券、佣金、订单或付费重置，这些不引入；默认建议原始字节 1:1 统计。跨节点重置不能简单复制“每个节点立即清零”，否则离线或迟到数据会落错周期。

## 配置存储与 Push 对 XUI 的启示

Xboard HTTP 分别拉取 config/user；WS 初次连接认证后发送 sync.config 与 sync.users，两条消息分别发送。后续配置更新通过 Redis pub/sub 转给 WS，离线节点直接跳过；NodeRegistry 的 true 仅表示找到连接并调用 send，没有 Core 应用回执。重连会重新全量同步。[UniProxyController.php:24–69][uniproxy]、[NodeWorker.php:162–201][worker]、[NodeEventHandlers.php:125–143][fullsync]、[NodeSyncService.php:25–50,110–122,150–163][sync]、[NodeRegistry.php:68–88][registry]

这是“中心配置数据库→节点后端生成/应用运行配置”的同步接口，不能据此宣称完整 JSON 原子替换、验证失败保留旧配置或正在运行版本确认。该仓库不包含本次已验证的实际节点 Core 执行链。

结合本轮要求，XUI 的最短闭环建议为：

1. 中心 UI 保存编辑内容到中心持久化存储；“保存”只更新中心配置，按 [中心保存与节点应用](PRODUCT.md#中心保存与节点应用) 显示尚未应用。
2. Push 固定本次配置快照，编译并校验，再通过现有 SSH/SFTP 下发；节点只有一套生效配置，不保留用户可管理的 A/B 运行 Slot。临时接收文件不等于第二套业务配置。
3. 节点应用时结合本地实时限制状态；A 已耗尽或用户已禁用，Push 不能把配置里静态用户重新放行，也不能顺带清零流量/重置配额。
4. 节点执行校验和应用，返回实际成功/失败及本次配置标识；中心只有确认运行结果后才标“已生效”。上传成功或消息发送成功均不足以完成任务。
5. 中心离线后节点继续运行当前配置与本地策略；恢复连接后中心读取运行状态与累计用量。Push 覆盖手工配置的既有方向保留，不引入反向配置合并。

以上是需求到执行结果必须闭合的流程建议，不是已实现结论；失败是否自动恢复旧文件/旧进程及具体生效动作，应由现有部署契约和用户接受的中断范围确定，不因参考项目自行引入多版本管理。

## 中心离线与现行 XUI 边界

Xboard 的中心失联后无法接收报告、重新判定全局余额或向节点发送移除用户消息；节点离线时 notify 系列直接跳过，重连全量同步。实际节点后端是继续旧用户、缓存流量多久、是否本地到期/断流、已有会话怎样处理，本次 panel 源码不能证明。WS 下发用户不含全局余额/到期数据，尤其不能据此承诺本地全局额度自治。[server][sync][fullsync]

XUI 仍可在节点独立执行 A，独立持久化用户在本节点的用量；但 **所有节点失去共享信息、用户仍可自由消耗同一份 B、同时在全球累计恰达 B 时立即停用** 无法同时保证。一个节点不能知道另一个离线节点刚消耗了多少。

现行 [两层流量与限制](PRODUCT.md#两层流量与限制) 已明确：中心离线继续服务，节点执行本地 A 与最近下发的用户限制；恢复后补齐贡献、汇总 B、同步限制。用户接受统计延迟及离线可能超额，不采用预算分片，也不因离线自动解禁。B 重置后的迟报按中心收到时间计入新周期。

节点沿既有计量模式展示口径；Relay 终端用户 B 只在入口认证点计入，两端 A 各自计量。入站第三层独立额度与旧双 Slot 已不属于目标，见 [P0 功能](PRODUCT.md#p0-功能)；单配置应用和失败恢复遵循 [中心保存与节点应用](PRODUCT.md#中心保存与节点应用)。这些是 XUI 用户裁决，不由 Xboard 的上报方式或本报告重新选择。

## 交付范围与检查

2026-09-12 原研究只新增本报告和 gitignored 的独立参考源码目录；未改业务代码、已有参考 checkout，未创建正式 Role、GitHub issue/PR 或执行远端写入。源码路径/行号均以固定 commit 核对，重点检查 V1/V2 上报同源、三个队列累计、全量/增量用户分发、重置、倍率和节点 A 执行缺口。本报告不是 Xboard 全仓代码审计或 XUI 实现验收。

[identity]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/README.md#L1-L34
[server]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Services/ServerService.php#L55-L396
[fetch]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Services/UserService.php#L117-L131
[auth1]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Http/Middleware/Server.php#L16-L55
[auth2]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Http/Middleware/ServerV2.php#L17-L95
[route1]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Http/Routes/V1/ServerRoute.php#L14-L26
[route2]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Http/Routes/V2/ServerRoute.php#L14-L26
[uniproxy]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Http/Controllers/V1/Server/UniProxyController.php#L24-L69
[report]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Http/Controllers/V2/Server/ServerController.php#L45-L76
[trafficjob]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Jobs/TrafficFetchJob.php#L20-L49
[serverjob]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Jobs/StatServerJob.php#L50-L143
[userjob]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Jobs/StatUserJob.php#L48-L125
[exceeded]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Console/Commands/CheckTrafficExceeded.php#L16-L61
[schedule]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Console/Kernel.php#L34-L39
[observer]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Observers/UserObserver.php#L18-L38
[syncjob]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Jobs/NodeUserSyncJob.php#L30-L42
[sync]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Services/NodeSyncService.php#L17-L163
[usermodel]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Models/User.php#L159-L213
[reset]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Services/TrafficResetService.php#L22-L210
[userinfo]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Services/UserService.php#L137-L155
[nodereset]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Http/Controllers/V2/Admin/Server/ManageController.php#L164-L181
[rate]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Models/Server.php#L561-L572
[worker]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/WebSocket/NodeWorker.php#L162-L201
[fullsync]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/WebSocket/NodeEventHandlers.php#L125-L143
[registry]: https://github.com/cedar2025/Xboard/blob/4f48e61a2cbc6db5338872b6bdb45ef954ec1256/app/Services/NodeRegistry.php#L68-L88
