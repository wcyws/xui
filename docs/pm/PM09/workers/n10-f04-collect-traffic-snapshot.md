# N10-F04 — CollectTrafficSnapshot

PM09 唯一任务；[Function #1357](https://github.com/wcyws/xui/issues/1357)、[tracking #805](https://github.com/wcyws/xui/issues/805)、协调 #1356。唯一产品分支 `codex/pm09-n10-f04-collect-traffic-snapshot-1357`；基线 `fb2552747e8e0c749e35b8d6e4bde4f65c3176f9`。PM `01a0be9d-fd76-7ff2-b980-8ad0aab8d4fe`，Supervisor `01a0be9b-a87d-7153-b70f-8f900d38a89d`。当前：N10-F04 已通过 PM 固定独立验收，原产品 [PR #1359](https://github.com/wcyws/xui/pull/1359) 已验收；合并与生命周期最终事实见 #805，Worker 已自然完成并归档，最终 merge/分支/目录事实见 #805。

## 合同与边界

新增 `TrafficSnapshotProvider` / `TrafficSnapshotCollector` / `NewTrafficSnapshotCollector(provider)`，`CollectTrafficSnapshot() (trafficcontract.TrafficContributionSnapshot,error)` 直接返回 `provider.SnapshotTraffic()`，恰好调用一次。沿 `RunningConfigSnapshotCollector` 最小风格，不 wrap/error 转换、无复制/分类/第二 DTO、新字段、缓存、重试、nil/typed-nil反射防御。来源 NodeID 与 DTO 指针/切片/error 原样保留。

caller 从同一 production Node SQLite 的 `core.NewMetaRepository(db).GetMeta(core.NodeIDMetaKey)` 取得稳定身份，构造 `traffic.NewTrafficSnapshotter(nodeID,counters.NewCounterRepo(db))`。collector 不打开/迁移/关闭 DB、不覆盖或重贴目标 NodeID。共享 DTO 永久 owner PM10，仅消费 `internal/contracts/traffic/snapshot.go`。

四 scope lifetime/cycle/逐行 UpdatedAt 保留；node 两通道为 inbound-total/outbound-total，非用户上传/下载；client本地cycle不等于中心B周期。旧行/已解绑client/缺node的client保留，不按policy/readiness90秒筛掉。正常 node:null/三个[]与错误区别保留；Source/UpdatedAt不证明Core在线、实时、完整批次或统一采样时间，不加time.Now/完整性状态。

N10-F06 外层 Snapshot/readiness/error-duration 仍 PM09 所有但本片不实施。IPC/SSH/production polling/中心持久贡献尚未接通；中心F11水位/F12资格、完整策略/Push/Apply独立，旧累计不能raw-reset ComputeDelta重加。

## 路径与职责

Worker 产品 allowlist 仅 `internal/node/metrics/traffic_snapshot.go`、`internal/node/metrics/traffic_snapshot_test.go`；测试合入同一文件即可，无额外integration文件。Worker 文档仅本文件。PM 独占 `docs/pm/PM09/README.md` 与本 task 的集成/验收部分，以及 `docs/catalog/FUNCTION_CONTRACTS.md`、`docs/catalog/active_function_ownership.csv` 的 N10-F04 input/output/state 三字段；不改其他Function/owner/paths/Calls/Caller/ID/points/module-map/call edges。

禁止改共享DTO、F07/List/采集生产及测试、state/schema、Controller/readiness、IPC、composition、go.mod、其他PM/global文档。不得删除范围外fallback/兼容业务；任何未授权业务删除先上报。无临时变通/技术债。精确越界位置/原因/最小扩展沿Worker→PM→Supervisor，普通技术查Reference后自主实现。

Worker 在 App 实际 assigned cwd detached 开发/提交；先 fetch 并 checkout PM 指定 setup SHA，禁止创建第二分支或替代worktree。PM cherry-pick到唯一产品分支并管理唯一PR。Worker自然返回代码commit、实际路径、验证与限制，不自行合并/归档/删除工作区。PM独立验收、必要原任务返修、原PR合并、Issue关闭、latest自然completed/error=null后归档回核、clean Worker目录与唯一产品分支精确回收；PM自身assigned工作区保留至Supervisor核对。

## 唯一启动链与文档责任

从 assigned cwd `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` → `docs/user/USER_DIALOGUE.md`索引 → `docs/archive/README.md`索引 → 本task route/current → fresh Role/Git/GitHub/catalog/provider；再读DELIVERY/GITHUB相关职责。旧#1303禁开发已失效，不恢复旧Role。阶段性整理本task current/必要技术证据；索引/迁移超本文件时精确交PM，不擅改PM README/global。只保留有效合同与证据，不追加失效执行状态。

正式Worker模型与reasoning按[DELIVERY当前矩阵](../../../core/DELIVERY.md#role-模型与-session-生命周期)、danger-full-access/never，当前Linux用户自有HOME/CODEX_HOME/gh/sudo；创建后PM核验实际模型/权限/cwd。继续原任务时由PM核当前配置；排队/idle/timeout不算失败、不重复创建。Worker不读取/管理/等待Zcode。c002目录/锁、六refs/pm17-preserve、旧branches和/tmp/xui-pm17-f21-preservation/old-stack.bundle严格保全，不prune/merge/rebase/delete旧stack。

按需历史：[Reviewer冻结](https://github.com/wcyws/xui/issues/1352#issuecomment-5749433315)、[PM09精确交接](https://github.com/wcyws/xui/issues/805#issuecomment-5749442208)、[F07最终包](https://github.com/wcyws/xui/issues/715#issuecomment-5749514096)、[F07 task](../../PM10/workers/n05-f07-snapshot-traffic.md)、[同类N10-F03](n10-f03-collect-slot-snapshot.md)。实际源码 `metrics/slot_snapshot.go`、`traffic/snapshot.go`、共享DTO、`state/counters/{repository,list}.go`、`state/core/meta.go`及production Node migrations。

## Reference 与最小验证

PM已实际读 Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 `app/Jobs/TrafficFetchJob.php`、`app/Services/ServerService.php:90–145`。Worker同样读固定源码；采用稳定用户身份与节点区别，拒绝可用用户过滤、增量扣账、倍率、队列拓扑。现有RunningConfigSnapshotCollector作为单provider委托模板。

一个精简真实存储用例：production `OpenStateDB`/`MigrateStateDB`；同库SetMeta/GetMeta node.id；CounterRepo真实写入并构造真实SnapshotTraffic→collector。先正常空JSON node:null/三[]；client-only旧行保留（无绑定/policy依赖），再四scope精确DTO与不同旧逐行时间；读取前后List全部字段（含raw/boot/time）相等，或reopen一致。用真实List解析错误（例如仅测试DB中不合法updated_at）证实cause仍可errors.As到time.ParseError且不变空成功。fixture可在测试库定向调整时间以证明旧累计不筛，不重跑Core/采集/F07全部测试。

必要单次委托例：带DTO及error的provider，assert一次调用、same Node pointer、same slice backing、exact error/cause，不引入防御矩阵。命令 `/usr/local/go/bin/go test ./internal/node/metrics -run TestTrafficSnapshot -count=1 -v`，gofmt、git diff --check；不跑go test ./.../全量lint。PM固定head独立读diff与重跑以上最小命令。F07已交付真实Core证据作为生产来源，不在本片复演。

## Worker current / implementation evidence (2026-09-20)

Fresh startup facts: assigned cwd `/home/capi/.codex/worktrees/88dd/xui`, detached HEAD `7e9abda7cb208b0c60df5ab072cc637f791c74a3`, clean before implementation. The PM-confirmed Worker rollout is `gpt-5.6-luna/max` with `danger-full-access/never`; Linux user is `capi`, using `HOME=/home/capi` and `CODEX_HOME=/home/capi/.codex`. `gh auth status` is authenticated as `wcyws` from the current user's configuration. `sudo -n id` returned `uid=0(root) gid=0(root) groups=0(root)` and `sudo -n -l` showed `(ALL : ALL) ALL` plus `(ALL) NOPASSWD: ALL`.

Implemented only the two allowed product paths:

- `internal/node/metrics/traffic_snapshot.go` adds the provider/collector seam and directly returns the provider DTO/error after exactly one `SnapshotTraffic()` call.
- `internal/node/metrics/traffic_snapshot_test.go` contains the two minimal proofs: exact DTO pointer/slice/error delegation and a real same-database Node state flow covering empty, client-only, all four scopes, per-row timestamps, unchanged persisted raw/boot/cycle/time fields, and a real `time.ParseError` cause.

Validation from this assigned cwd: `/usr/local/go/bin/go test ./internal/node/metrics -run TestTrafficSnapshot -count=1 -v` PASS; `gofmt` applied; `git diff --check` PASS. No full repository tests/lint, Core replay, F07 suite, or unrelated paths were run or changed. PM owns independent rerun, catalog/README integration, product PR #1359, and merge/closeout.

## PM 独立验收与最终交接

Worker 初始提交 `a28f2c65f518d8f41a3e5913803bd1560ea569f5`，最终 `bc9e3f55b04882644adf9ec251c8f9ce4c49ae61`；PM 集成后固定验收 `0b7b645acfd670de247b2f81578f50f347d2c340`。[原 PR 验收](https://github.com/wcyws/xui/pull/1359#issuecomment-5749620204)。PM首次发现2026-09-20 12:00 UTC fixture仍晚于实际运行时间，要求原Worker仅改四个日期为2020-01-01，纳秒差异/值不变；复核后两项最小用例PASS 0.019s，无SKIP。产品执行体未变。

实际命令 `/usr/local/go/bin/go test ./internal/node/metrics -run TestTrafficSnapshot -count=1 -v`。真实OpenStateDB/MigrateStateDB→同库node.id→CounterRepo.AddDelta/List→SnapshotTraffic→collector；正常空以非nil空切片及nil Node断言，shared DTO的既有JSON标签不变；旧client-only及四scope完整DTO、不同逐行时间、读前后全字段含raw/boot/cycle/time不变、真实List的time.ParseError cause均PASS。另一次委托精确验证Node指针、三个slice backing、DTO和exact error。不重演Core/F07整套终验，不跑全仓tests/lint。

固定验收与Worker最终 `internal/node/metrics` 树均 `4447bccc55dfccbd8aebf1e9547a17975b9aa91d`；后续只改PM文档。gofmt/diff-check及本地链接/锚点PASS。六文件allowlist和两个catalog逐字段比较PASS：仅N10-F04 input/output/state，其他Function/owner/paths/Calls/Caller/ID/points不变；shared DTO/provider/state/composition未改。无业务删除、workaround或技术债。

唯一Worker最新turn `01a0bea0-7b3f-7d60-b043-bfb513ba1454` 自然completed/error=null，PM原生归档并在archived list回核。PM/Worker均实际使用规定模型/权限与capi自有环境，sudo -n id成功；PM负责合并后精确回收clean88dd和唯一产品分支，在#805记录最终SHA/路径/状态。PM自身f2ea保留，不自行归档。

Zcode: none（#287无新accepted Reference ID；#288本片仅薄流量collector，无新增Dashboard/Nodes/Task provider及可选语料消费价值；#289无PM16资产brief；#292无formatter/version变动）。自然调度/收口fresh核Reserve，不为Zcode制造工作。c002/锁、六refs/pm17-preserve、旧branches/bundle保持原样。

PM09 README旧#1303禁开发已清除，修复报告保留；领域索引、DTO/逐行时间/正常空/外层边界与两catalog已同步。N10-F06外层Snapshot/readiness/error-duration、IPC/SSH/production polling、中心F11水位/F12资格、完整策略/Push/Apply独立待交付；本片不宣称整条遥测或中心持久贡献已通。Supervisor只收本PM短包并管理PM归档。
