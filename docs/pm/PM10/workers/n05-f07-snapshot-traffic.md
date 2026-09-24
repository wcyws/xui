# N05-F07 — SnapshotTraffic

PM10 / N05-F07 SnapshotTraffic 持久累计贡献出口。tracking #715，协调 #1352。

目标：一次 CounterRepo.List(CounterFilter{}) 只读导出四 scope 的持久累计。冻结依据：https://github.com/wcyws/xui/issues/1352#issuecomment-5749433315 （完整 DTO/JSON/错误/空状态），PM10 是 internal/contracts/traffic/snapshot.go 永久唯一落盘 owner；PM09 只消费该 DTO 并继续拥有外层 Snapshot/readiness。

接口：NewTrafficSnapshotter(nodeID,lister).SnapshotTraffic() (trafficcontract.TrafficContributionSnapshot,error)。caller 从同库 node.id 取得身份。source=persisted_node_counters；node 两通道 inbound_total/outbound_total；三个方向列表 scope_id/uplink_total/downlink_total/cycle_usage/updated_at 原值。正常空库 node:null 与三个 []；无统一采样时间/freshness声明。缺 node 行保留 client；已解绑行不滤。入口/身份冲突/不支持 scope/List 错误零 DTO，保 cause。raw/boot 不输出也不修改；不重新 collect/查 policy/重算 cycle。Relay producer 保证 managed service identity 不进普通 client maps，本片不扩 Relay。

产品 allowlist（唯一五文件）：internal/contracts/traffic/snapshot.go；internal/node/traffic/snapshot.go；internal/node/traffic/snapshot_test.go；internal/node/traffic/collect_once_integration_test.go、collect_once_test.go 仅加必要出口断言，旧生产采集和用例语义不改。
文档：docs/pm/PM10/README.md、workers/n05-f07-snapshot-traffic.md；PM 独占 FUNCTION_CONTRACTS.md、active_function_ownership.csv 的 N05-F07/N10-F04 input/output/state，N05-F07 paths；active_module_map.yaml PM10 owned_paths 新增 shared traffic。CSV 重复 PM10 owned_paths 仅机械一致化，其他 Function 语义与调用/owner/points不变。

验证：复用 TestCollectTrafficOnceAgainstPinnedXrayAndReopenedState 官方 pinned Xray→同次 compiler 双入站同用户→CollectTrafficOnce→production SQLite/reopen，加真实出口逐行/时间/只读/不重复断言；不接受 SKIP。原部分提交用例加新 client/旧 node 出口断言。少量纯出口空、错误保因/零整体、分组边界。PM 固定 head 独立审阅和重跑新增验证。不跑全仓 tests/lint。

禁止 F06/F11/F12、PM09/controller/composition/schema/migration/policy/enforcement；业务删除先沿 Supervisor 问用户。无 workaround/技术债。PM 管理唯一正式 Worker、独立验收、merge/close/branch 和 clean Worker worktree 回收；PM 自己 assigned 目录不删。

## Worker route / current

唯一 Function Issue [#1354](https://github.com/wcyws/xui/issues/1354)，唯一 branch `codex/pm10-n05-f07-snapshot-traffic-1354`。PM `01a0be85-5cb2-7c11-bcf8-1c33dce7c337`，Supervisor `01a0be7c-1e49-7a30-90ab-1d0b2a3f8ed5`。产品 baseline `b4fb84fb0c41fa824982117d1fd185afad01a00f`；Worker 提交 `bcf276c6` 已由 PM 集成至 `c18f99f05309b38c921839d4abbe397717db8394`，[PR #1355](https://github.com/wcyws/xui/pull/1355) 已通过 PM 独立验收；合并与分支/目录最终状态见 [tracking #715](https://github.com/wcyws/xui/issues/715)。

Worker 仅改五个产品文件和本任务文件。PM 独占 README/catalog；Worker 不改 tracking、不创建其他 Issue/branch/PR、不接触 Zcode。Worker 在 assigned cwd detached 从 PM 冻结提交开发并提交；PM cherry-pick 到唯一分支。不另建替代工作区、不回共享目录。按 README→USER_REQUIREMENTS→USER_DIALOGUE 索引→archive 索引→本任务 route/current→fresh Role/Git/GitHub/catalog/源码启动，再读 DELIVERY/GITHUB 相关职责。模型与reasoning按[DELIVERY当前矩阵](../../../core/DELIVERY.md#role-模型与-session-生命周期)、danger-full-access/never，当前用户自有 HOME/CODEX_HOME/gh/sudo；先报告真实身份/模型/权限/cwd/baseline。继续原任务时按当前矩阵核实际配置，不重复创建。阶段性整理本文件 current/证据，保留有效历史；跨路径索引/合同冲突报 PM，不自造含义。业务删除沿 PM→Supervisor→用户。

本次 Worker 实际启动核验：PM rollout fresh 确认本 Worker 为 `gpt-5.6-luna/max`、`danger-full-access/never`；当前用户 `capi`，`HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`，assigned cwd `/home/capi/.codex/worktrees/130a/xui`，detached baseline `586401482c01214d90f19ea6e13affe222637f65`；`gh` 为自身 HOME 下的 `wcyws` repo 认证；`sudo -n -l` 实际为 `(ALL : ALL) ALL` 与 `(ALL) NOPASSWD: ALL`，`sudo -n id` 实际为 `uid=0(root) gid=0(root) groups=0(root)`。已先 `git fetch origin`，未创建第二分支/工作区。

必须完整读 Reviewer 评论及 n05-f01-collect-traffic-once.md、n03-f13-counter-list.md。前两片 #1349/#1351 已交付，不继承旧采集未交付状态，不恢复旧 Role。保全 c002/锁、六 refs/pm17-preserve、旧 branches/old-stack.bundle，不 prune/merge/rebase/delete。

## 冻结 DTO

`TrafficContributionSnapshot{NodeID string, Source string, Node *NodeTrafficObservation, Clients/Inbounds/Outbounds []DirectionalTrafficObservation}`；JSON 为 `node_id/source/node/clients/inbounds/outbounds`，不 omitempty。`NodeTrafficObservation{InboundTotal,OutboundTotal,CycleUsage int64; UpdatedAt time.Time}`，JSON `inbound_total/outbound_total/cycle_usage/updated_at`。`DirectionalTrafficObservation{ScopeID string; UplinkTotal,DownlinkTotal,CycleUsage int64; UpdatedAt time.Time}`，JSON `scope_id/uplink_total/downlink_total/cycle_usage/updated_at`。time.Time wire RFC3339Nano。CounterLister 的唯一方法 `List(counters.CounterFilter) ([]counters.TrafficCounter,error)`；无 context。只按四 scope 分组并保留 List 顺序；真实 node scope ID 不等构造 nodeID 则失败。缺 nodeID/lister 为入口错误；采用已有 traffic 的简单 fmt.Errorf 包裹 cause 风格，不加校验框架、排序、缓存、事务或 duplicate 防御。

Node UpdatedAt 是本行持久写入时间，零增量写也刷新；不能说明完整采集。部分提交允许不同时间/新client旧node。Client lifetime 独立于本地 cycle 和中心 B 周期。未来 F11 只消费 nodeID+ClientID lifetime 水位，不能复用 raw-reset ComputeDelta；reset 不清 lifetime/raw/水位。未来 F04 直接搬此 DTO/error，不覆写 NodeID、不用 readiness 90s拒收累计，不扩三字段 readiness。

## 实际 Reference / 最小验证

PM 已读 Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` `app/Services/ServerService.php:90-141`、`app/Jobs/TrafficFetchJob.php:1-51`；Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` `app/dispatcher/default.go:155-183`、`app/stats/command/command.go:164-181`。Worker 同样从固定 raw.githubusercontent.com 读取实际源码。采纳稳定用户聚合及方向观察；拒绝 Xboard 可用用户过滤/直接重复增量/商业倍率/周期作为 lifetime；拒绝出口重读或清 Xray raw。

已有二进制 `/tmp/xui-pm06-c17-f02/core/xray`，SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`；Go `/usr/local/go/bin/go`。定向命令：`XRAY_BINARY=/tmp/xui-pm06-c17-f02/core/xray /usr/local/go/bin/go test ./internal/node/traffic -run 'Test(TrafficSnapshot|CollectTrafficOnceAgainstPinnedXrayAndReopenedState|TrafficCollectorNodeLanesHandleRawDropAndNodeWriteRetry)' -count=1 -v`。只新增出口必要断言：首次 collect 后 Snapshot 两次及 reopen 后、再次 CollectTrafficOnce 前 Snapshot，全行包括 raw/boot/time不变；逐行 DTO 精确映射，client 单行，node JSON方向命名；部分提交与恢复的已提交原值。不扩旧测试矩阵。真实链为主要证据，纯样本仅映射边界。最终返回提交/完整命令与 PASS/SKIP/路径/限制/文档证据，自然结束等 PM验收；不自归档或删除 assigned。

## Worker current / 实施证据（2026-09-20）

已在冻结基线实现并保持 allowlist：

- `internal/contracts/traffic/snapshot.go` 新增唯一共享 `TrafficContributionSnapshot`、Node 观察和方向观察 DTO；JSON 使用 `node_id/source/node/clients/inbounds/outbounds`，逐行 `time.Time` 使用默认 RFC3339Nano wire 表示。
- `internal/node/traffic/snapshot.go` 新增 `CounterLister`、`NewTrafficSnapshotter` 和 `SnapshotTraffic`。每次只调用一次 `List(CounterFilter{})`，保留 List 顺序，映射 node/client/inbound/outbound 四 scope；node 行只接受 caller nodeID，缺 node 行保留其他 client，未知 scope/List/入口错误返回零 DTO 并保留 cause；不读 Core、policy、raw/boot，不重算、不写状态。
- `internal/node/traffic/snapshot_test.go` 覆盖逐行映射/时间/JSON、空库 `node:null` 与三个 `[]`、client-only、List cause/零 DTO、node identity/未知 scope 和依赖边界。
- `collect_once_test.go` 仅在原部分提交位置断言新 client 与旧 node 的出口值/时间，并在恢复 collect 成功末尾断言 client/node 与已读取持久行（含 `UpdatedAt`）一致；`collect_once_integration_test.go` 仅在现有真实采集链增加首次 Snapshot 两次、生产 SQLite reopen 后且再次 CollectTrafficOnce 前 Snapshot，再 List 全字段与 `beforeSnapshotCounters` 比较、逐行 DTO、List 顺序、raw/boot/cycle/time 不变及不调用 Stats 的断言。

验证（当前 assigned cwd，Go `/usr/local/go/bin/go`，无 SKIP）：

`XRAY_BINARY=/tmp/xui-pm06-c17-f02/core/xray /usr/local/go/bin/go test ./internal/node/traffic -run 'Test(TrafficSnapshot|CollectTrafficOnceAgainstPinnedXrayAndReopenedState|TrafficCollectorNodeLanesHandleRawDropAndNodeWriteRetry)' -count=1 -v` — PASS；真实 pinned Xray `26.7.28` / commit `5ca6f4b` / SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`，全部定向用例通过。此前未设置环境变量的同一命令出现过 integration SKIP，仅作启动检查，不计入证据。

`git diff --check` — PASS。PM 在 assigned `4c4d` 独立重跑冻结命令的 6 主例/5 子例为 PASS（0.214s，无 SKIP）。未运行全仓 tests/lint，未修改 schema/migration、F01/List 生产实现、PM09/controller/composition/policy/enforcement、README/catalog/tracking 或其他兼容业务代码。PM 独占的 README/catalog 及 PR #1355 状态由 PM 维护。

## 最终交接证据（2026-09-20）

只读 review 的 Spec 轴未发现 DTO 映射、一次 List、顺序、空状态、零 DTO 错误或只读语义问题；catalog/README 差异属于 PM 独占路径并由 PM 处理。review 提到的 nil-receiver guard/用例经 PM 裁定保留为既有入口依赖失败风格，`bcf276c6` 产品树保持不变；Worker 已提交的临时 follow-up `1519d2ad` 未由 PM 集成，随后本地 `5eff6d61` 已恢复产品树。最终文档提交 `78e23272` 已集成；该往返没有进入产品 PR，产品树始终为已验收的 `bcf276c6`。


PM 独立验收固定 head `c18f99f05309b38c921839d4abbe397717db8394`，[公开命令/结果](https://github.com/wcyws/xui/pull/1355#issuecomment-5749483884)：6主例/5子例 PASS 0.214s，无 SKIP；真实 Core PID1419409/starttime78443396，client54/54/cycle108、node106/108/cycle214，逐行时间精确保留。测试进程与临时数据库目录已自然清理。固定验收、Worker最终与集成后产品树一致：`internal/node/traffic` = `e61c5a3d814a2576fda099639d09939d9f32d385`，`internal/contracts/traffic` = `644d1990ae235af5e65e1e2e05cbbdd61178ba09`。之后只改文档，无需重跑产品测试。

唯一正式 Worker `01a0be87-be89-7741-94db-405612f96777` 最新 turn 自然 `completed/error=null`，PM 已原生归档并在 archived list 回核；无待恢复 Worker。Worker干净目录130a与唯一分支最终回收事实随产品合并记录于 #715；PM自身assigned4c4d保留，归档交Supervisor。PM完成README/索引及两行catalog合同、44行重复PM10 ownership机械同步；Supervisor另精确授权N03-F13两份catalog state末句承认本PR的F07消费，F06仍待交付，旧F13 task历史证据未改。Calls/ID/points/owner不变。

## 跨 owner 交接

Supervisor 已在 [#805 评论](https://github.com/wcyws/xui/issues/805#issuecomment-5749442208) 公开精确交接。PM09 README:121–136,174–204 由 PM09 同步单一 DTO/时间/空状态/外层边界；129行旧 #1303 禁开发执行措辞须清除并保留报告。全局 STATUS/reminder/archive/user 原文由 Supervisor 更新。PM10 不越权修改。
