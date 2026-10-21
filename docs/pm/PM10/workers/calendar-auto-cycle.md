# A/B 显式 UTC 日历自动周期 #2160

合同 v2，2026-10-21；原 decision 2209 只补正常保存回执消费者 `PolicyResults.tsx`。唯一能力 [Issue #2160](https://github.com/wcyws/xui/issues/2160)，tracking [#1403](https://github.com/wcyws/xui/issues/1403) / [#715](https://github.com/wcyws/xui/issues/715)。Integrating `PM10-2160` 直属稳定 `SUPERVISOR`，完整承担本题集成、独立终验、返修、合并及唯一正式 `WORKER-PM10-2160` 生命周期。PM assigned `/work/xui/.worktrees/pm10-calendar-cycle-2160`，唯一分支 `codex/pm10-calendar-cycle-2160`，产品基线 `170af633865f39c516d1ad19f2f4c90bcd75cbab`。Worker 由 PM 分配 detached 工作树，返回提交，沿本 Issue/唯一 PR，不另开任务、分支或 PR。

## 用户要求与已决来源

用户要求新的正式 capi PM 完整读取并执行 `/work/xui/.local/supervisor-calendar-20261021/pm-task.md`、`pm-allowlist.json` v2（SHA256 `5764249e721025159bb48566f093717ef915b7c74b98bad24ddae66542e59561`；仅新增 `web/src/features/traffic/PolicyResults.tsx`，其余行为/权限保持），先真实 ready/status，再自动冻结、派唯一正式 Worker、独立完整交付，不等待上级或用户再批准。PM 初始 `gpt-6.1-sol/max`；Worker 初始 `gpt-6.1-sol/high`：共享合同、两原 owner 和最小证明已核清，属于有界实现。两者 `never` / full，自有 capi 配置；不复制 root 配置、不借旧模型或已消耗额度。模型、升档与生命周期只取现行 [DELIVERY](../../../core/DELIVERY.md)。

Supervisor 已接受的判断为同目录 `reviewer-result.md` 全文、`reviewer-result.json` 的 sources/integration/actual_chains、`reviewer-acceptance.md` 及原 [#2159](https://github.com/wcyws/xui/issues/2159)。接受的是判断，不是产品 PASS；其中最小证明与资源精化优先于候选建议。原 Reviewer/PM/Worker accepted 角色不重启。本题目标已选，不再扩全局选题、恢复或 WARP 全矩阵。

Worker 的唯一启动链是 assigned `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` → `docs/core/DELIVERY.md` 全部本次必读 → 本文件作为 Worker route；动作需要时读 GITHUB/CODEX_ROLE_WORKFLOW 对应单元。完整读适用 PRODUCT/ARCHITECTURE、下述 current catalog 合同、直接 provider/consumer 与固定 Reference；不递归历史任务权限。首次真实核自有用户、非空 thread/turn、实际模型权限、assigned HEAD/clean、cwd 持久列表及原任务，再 `report --kind status`，自动继续。

## 完整行为合同

共享计划是有限 kind 分支，不引入 scheduler engine、接口、额外配置、第二真相或新的 A+B 事务。优先保留原 Go carrier 和调用签名，在原验证/严格编解码/ID/Next/LatestDue 增加 kind 分派；实际必需的安全 DTO/网页 union 同交。不要为类型名字重命名全链。

| kind | 精确启用 JSON | 边界 |
|---|---|---|
| fixed | `kind/first_reset_at/interval_seconds` 三键 | 原正整数秒算法、规范 wire 与内容 ID 原样保持 |
| daily | `kind/first_reset_at` 两键 | 以明确首 UTC 的时分秒/纳秒逐 UTC 日延续 |
| weekly | 同上两键 | 保首 UTC 的星期和完整时刻，每七天 |
| monthly | 同上两键 | 每月保原首时刻的日与完整时刻；短月夹末，长月恢复原日 |

管理员明确首 UTC RFC3339Nano；首时刻自身就是首边界。日历不写 `interval_seconds:0`，不接受 interval、day、time、weekday、timezone、默认时刻或 expiry/套餐推导。月例：2027-01-31 → 2027-02-28 → 2027-03-31；闰年 → 02-29 → 03-31。严格拒绝缺/null 子字段、重复/未知字段、非法 kind、非 UTC；保现 canonical UTC 纳秒与无损整数。

新增或不同计划只在原 PolicyService 的实际合并点要求未来首边界；同当前或唯一最近内容可在首时刻过去后重复保存、关闭后恢复，保原 anchor/进度。PATCH absent 保、null 关；quota/mode/enabled/expiry 非计划编辑不改 plan ID。保存、关闭不清 cycle，manual 不移动 automatic 进度/epoch。只保原当前/最近一个计划，不新增历史列表。Clone 保原只复制 quota/mode 且无计划的规则。

A/B 两 owner 独立。A 只执行已真实收到计划；同 RunAgent 连续 owner 首个及普通 tick 在 blocked/source/collect 前经原 scheduled provider 处理。B 沿正常 Controller Start 已有立即及内部一秒 cadence，当前真实 Client 候选；无 Binding/Node/Usage、enabled/expiry 不挡中央周期，orphan policy/history 不当现身份。两者从 shared LatestDue 得到不晚于 now 的最新边界，仅严格晚于原 last 时处理一次，多遗漏只补最新，不补多份额度。

准确 cycle、边界/实际 commit/next/pending 在各自原短事务一起提交；后段真实 SQL 失败全部回滚。A counter 缺行保原错误，不 upsert 零；B Usage 缺行保 null，同时可提交进度。history/lifetime/raw/source/原时间/方向水位/身份/Binding/其他 scope 都保持。未采集 A 增量与 B 迟报按原收到/提交顺序进入当前周期，不称墙钟分桶。重复 tick/同步、重启、时钟回拨不重清已提交边界后的新量。

cycle 提交与该次实际执行/收据分列。A 提交后沿当前 A/最近 B/本地到期及原 source/blocked 规则实际 F01/F05；B 整轮中央短事务之后调用原 F12/SSH/CLI/UDS/同 Node owner，再保存 exact Client/plan/boundary 的安全有限结果。清零不能无条件解禁 disabled/expired/B0/A0 或解除未知窗口。失败、partial/unavailable/unknown 按原真实事实；已 commit 无收据不回滚、不重清、不 replay。普通后续 F11/setter/manual 同步不补写旧 automatic receipt。

正常 Nodes/Clients 均能显式选择三个日历 kind、保存并回读首 UTC；原 fixed 与全部身份/Binding/manual 入口保持。GET 策略、Node A 最近独立安全观察、B current/recent/last/failure 经原纯读链支持全部 kinds；日历值只两键，A fixed 的安全 interval 仍精确十进制 string，B 原 lossless int64 保持。未发生为 null；旧 complete 只说明历史那次，不能确认当前在线、同步或执行。读取/刷新零业务写、零 SSH、零 due；前端独立请求、失败保编辑、目标/API ABA/卸载迟到隔离按原合同，不新增 timer/retry/cache。

旧严格 Node 拒绝新 kind 时，中心 Saved 仍是真实保存，received/sync 保真实失败；不降级 fixed 或重发旧 wire 冒成功。新版本原 fixed 三键、legacy A 四字段请求/三字段 received、原内容 ID 与 absent 保计划语义保持。备份恢复仅证明新 JSON 通过原持久与状态载体：Node `events.PreserveCurrentFacts` 原 `traffic.%` 元数据与全部 counters，Controller 原数据库载体/当前周期只读及 `ReconcileControllerRecovery` 整轮纯 F11 → 原 cycle → F12 顺序。复用未改 PM14 权威/原验证，不新增恢复字段/schema/ledger/流程，不宣称新完整灾难恢复或任意混版本可恢复。

## 实际接点与适用合同

按 [catalog 唯一链](../../../catalog/README.md)完整读 18 行：`N06-F11 C23-F01 C23-F03 C23-F05 C23-F08 N03-F23 N08-F04 N01-F01 N01-F03 N02-F08 N10-F06 N10-F07 C22-F03 C03-F04 C02-F10 C02-F40 C29-F02 C29-F08`。catalog CSV 的 current 字段与 MD 镜像为同一合同；无需重复读取相同长文，但不能把任务摘要替代原合同。

直接 provider 只读核 `C00-F04/F05 C02-F01 C01-F02/F07/F12 C05-F04 C23-F11/F12 N03-F03/F14 C27-F04 N02-F21` 的适用完整单元及真实实现。关键接点已由 PM 核：

- `internal/contracts/trafficpolicy/node_cycle.go`：严格 plan codec/内容 ID/Next/LatestDue；`node_quota.go`：legacy/current wire 与 quota ID。
- `traffic/policy_service.go`：A 原 saved/sync；B 原 WithTx 写权/GetTx/当时计划合并及未来校验。两 policy repository 原 JSON 保存/读回。
- Node `quota/scheduled_resets.go`、`state/trafficpolicy/node_quota.go` / `node_cycle.go`：原准确 counter + 原 meta 事务、current/recent、结果持久与读观察；不改 scheduled 生产算法或新增 owner。
- Controller `traffic/schedule_client_cycles.go`、`store/traffic/client_cycle.go`：原 due 事务、事务外 F12/exact receipt；后者读取会用 LatestDue 检查 next/last 边界，必须同步新 kind。
- `controller/telemetry/observation_view.go` → `nodes/get.go`：A plan 二次安全投影；Web 两个 REST plan guard、B panel 和 NodeDetails 不能硬编码 fixed。
- v2 精确补项：正常 `NodeQuotaEditor` → 已有 `PolicyResults.tsx:21` 保存回执直接消费同一 union；该行显示实际 kind/明确首 UTC，仅 fixed 显示 interval 秒。原 Saved/Node 收到/执行与 fallback 保持，不加接口或组件；两处已有 API 测试的 kind 窄化在原验证候选内。
- `node/events/runtime_restore.go:PreserveCurrentFacts` 原选择 `traffic.%` 和 counters；`controller/app/production_polling.go:ReconcileControllerRecovery` 原整轮顺序与同库 cycle carrier。只读这些原业务，不重做恢复。

PM 已先运行原 `TestFixedPlanAndLegacyWire`、`TestScheduledOwnerBlockedAndOutcomeFailure`、`TestClientCycleReadStoredFactsAndParseCause`、`TestClientCyclesRealTransactionAndPolicyMerge`，全部真实 Go/SQLite PASS。它们是未改基线事实，不代替本题新日历验证。Worker 第一个实现检查点应先完成共享 codec 与 A/B 两个真实持久消费者 smoke，再继续网页/运行材料。

## 固定 Reference 与直接移植

PM live HEAD 及适用源码 scoped diff 均核净：

- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，`reference_projects/MHSanaei__3x-ui/internal/web/service/calendar_renew.go` 全文，真实 periodic job、serialized writer、client validation/query/reset、inbound autoRenew/reset 调用、模型 day/reset 持久字段与 setting/cron 时区单元。直接移植 `calendarDay`、`daysInMonth` 和 `nextCalendarRenewal` 的月候选选择；只适配明确 UTC anchor 时分秒/纳秒、原日保留及 XUI 所需有界逆向 LatestDue。源 GPLv3，保来源/固定 commit、修改日期 2026-10-21、必要差异说明与原完整 `LICENSE.3x-ui`。不复制 GORM/全局 writer/cron/联清/自动 reenable/续期/重放。
- Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256`，`TrafficResetService.php` 全文、真实 User/Plan/PlanSave/PlanController/Kernel/ResetTraffic/UserService 调用及 `config/app.php`，MIT。只比较，不移植 expiry/系统默认/Asia-Shanghai、读 GET reset/cache/hooks/Carbon 先规范 31 日的问题。
- Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada`，64 行 reset util、day/week/month cron task、interval/enqueue、144 行 processor，package 的 AGPL-3.0-only 声明。只比较，不复制进程时区、Monday/5-15-20 分钟默认、createdAt 相位/BullMQ/Redis/自动 reenable。backend SHA 不得填入 panel manifest。

## 允许路径与单写者

完整上限是 PM 原 allowlist v2 的 22 code + 17 verification；Worker 可在这 39 个候选内自主取最小实际文件，不要求建满。本文件仅末尾“Worker 实现与证据”段由 Worker 写；创建冻结提交后至 Worker 交回，PM 不并发改这个文件。其余 12 文档路径由 PM 在集成阶段独占。额外必要路径先报 PM 实际调用依赖和精确文件，再由 PM 沿原上级取授权，禁止先写后报。

禁止改 migrations/go.mod/package manifests/router/Build/Start/scheduler/manual/F11/F12/Core/restore 生产业务及原 proof helpers，不删除已有业务/fallback。必要 tests 可以消费原 seam，不因许可候选不存在就扩建生产验证框架。catalog 仅原 18 行 8 指定字段；C29-F08 name 可同步，debug_event 仅实际诊断变化。永久 owner/ID/points/calls/called_by/edges 原样保持。四个 unrelated MD mapping 漏项由 Supervisor 持有，不作本题 gate。

## 最小运行资源与保护

PM 唯一协调资源。现场源机 `10.1.2.22` `/`、`/tmp`、`/var/lib/xui` Available 0，正常 Core PID 810606/Agent PID 810558 正在运行，正常 `/etc/xui`、wrapper/unit/inbox 均已被占用。最新两机正常服务、443/DNS、私钥 ACME/counter-source、指定旧树/refs/原件保护优先；不得继承旧 WARP 两次/恢复删除或运行额度。无 `10.1.2.3` 新写权或默认 Docker cache 权限。

PM 已以独占 `/run/pm10-calendar-2160-feasibility-*` 内新 16MiB tmpfs、private mount namespace/chroot、只读 `/usr /lib /lib64`、私有 `/usr/local/bin /etc /run /tmp /var` 和独立 SSH 32660 验证：真实 SSH/SFTP/SQLite 写成功，正常两进程/启动时间不变，探针 namespace/进程/路径已释放。早先 `/dev/shm` 祖目录不满足 OpenSSH 的失败原件保在 PM `.local/runtime-feasibility-failed-shm-chroot.json`；成功原件 `.local/runtime-feasibility-run.json`，启动脚本 `.local/runtime-feasibility.sh`。不改正常祖目录权限。

Worker 新运行以同一已验私有根，精确新 `/run/pm10-calendar-2160-worker-<run>` anchor/boot/log，一场串行；独立 SSH 32660、VLESS 32761、API 127.0.0.1:32762。PM 新 run 用 `pm10-calendar-2160-pm-<run>`、32861/32862，待 Worker 真实释放后运行。tmpfs 先按实际文件库存量和进程容量计最小足够上限，不超过 256MiB；当前 MemAvailable 约 605MB、/run Available 42.9MB，tmpfs 不写源盘。复用原公开 preparation/InitNode/Draft seed/真正 Coreprobe；服务管理 adapter 从原 `tools/client-observation-proof/node_runtime.go` 原字符串取，私有 PATH 驱动真实 Core/PID/loaded file，不改宿主 systemctl、不另写管理框架。正常 unit/wrapper/config/inbox/二进制绝不覆盖，既有服务不停止。

本地一次 build，复用现 Go、`/work/xui/web/node_modules`、Playwright、官方 pinned Xray 和 Paramiko 依赖；仅建立 own symlink/cache/materials。原 profile `/work/xui/.local/user-resources/node-test-vm-20261012.json` 只临时内存读秘密，不复制 Git/GitHub/log。全部新原件在 assigned `.local/` 或 `/work/xui/.local/pm10-calendar-cycle-2160/`。原件保全只引用 `/work/xui/.local/supervisor-warp-20261021/capi-pm-acceptance-2201.md` 末节原 ledger，不打开/重 hash 旧 bundle。

资源真实不足时仅停依赖 runtime，报具体 bytes/path/写范围与最小选项，本地实现/静态检查继续，不无限容量轮询。释放只清本人这次新建 exact 路径/进程；先本地保成功失败输入、DB/key、命令/raw/HTTP/DOM/SQL/Core 输出和日志，再 stop 自有并证明正常服务/新端口/namespace/anchor 归位。失败 run 不改原 input/oracle；新 run 必须新 input/output。

## 完成材料与 PM 派工前独立 oracle

必需 shared 真实 provider：三个新 kind、31→28/29→31、跨周/年、多遗漏 latest/时钟回退，原 fixed 已知 bytes/ID。原 SQLite A/B consumer：准确 cycle+progress/pending、先有真实 write 后后段 SQL 失败 rollback，同边界新量保留，mixed fixed/calendar 关闭/同 recent 恢复及重开。HTTP strict/save/sync-failure/read 与 A safe DTO、B finite 读侧关联完整；不拿 fake counter 或全量 coverage 替代。

薄运行入口在允许的新四文件 `tools/calendar-cycle-proof/{run.py,browser.mjs,input.example.json,README.md}` 内，可更薄：接受替换输入、正常两页实际控件、原 InitNode/Push/SSH/Agent/官方 Core、新独立 root/output、正常 Controller/SPA 和释放。A 一次近期首 UTC 在 Controller 真实退出后沿原 owner 跨界；真实耗尽拒绝→周期后新连接恢复，仍有效 B/expiry/disabled 拒绝。B 另一次近期首 UTC 由正常 Start cadence/F12，真实 B 耗尽拒绝→reset 新连接恢复，A/disabled/expiry 等保限制。三种 kind 都在两页显式保存回读，同 DB/key 新 PID/新 browser 实际控件回读。日/月后继用确定 provider/原 SQLite，不改宿主时钟/生产 clock 配置，不真等日/月。

PM 在派工前选择如下不同输入，并保受限 literal 模板 `.local/pm-independent-input.template.json`。Worker 自选不同非这些值：Worker 推荐 Plover/327xx、A524288/B393216、65536 受控下载；PM 使用 Ibis/328xx、A720896/B458752、98304 受控下载，三个实际身份含明确 enabled/disabled/expiry 控制。PM NodeID `calendar-pm-ibis-2160`，ClientID 前缀 `calendar-pm-ibis-`，inbound `calendar-pm-ibis-in`；配额耗尽以真实 Core/Stats/SQLite 已收 positive 字节为准，重复新连接到超过明确额度，不通过直接写 cycle 冒耗尽。

PM 确定边界 oracle 在编程前冻结：monthly `2027-01-31T19:23:41.123456789Z`→`2027-02-28T19:23:41.123456789Z`→`2027-03-31T19:23:41.123456789Z`；leap `2028-01-31T04:17:29.987654321Z`→`2028-02-29T04:17:29.987654321Z`→`2028-03-31T04:17:29.987654321Z`；weekly `2026-12-30T05:11:37.222333444Z`→`2027-01-06T05:11:37.222333444Z`；daily `2026-12-31T07:13:43.444333222Z`→`2027-01-01T07:13:43.444333222Z`。漏多月 now `2027-06-15T00:00:00Z` 的 latest=`2027-05-31T19:23:41.123456789Z`、next=`2027-06-30T19:23:41.123456789Z`；回拨至 prior last 之前不再清，新增精确 directional/cycle 量保留。

真实近期输入仅在 build/私有资源 ready 后、该 run 业务动作之前物化：A 首边界至少 now+120 秒，B 在其实际阶段开始前另物化至少 now+120 秒；管理员输入值/物化UTC/原期望保原文件。若已过期按真实失败保存，新 run 新文件，不回改 failed oracle。PM 在 Worker 释放后本人新 DB/key/output 用上述不同 inputs 亲跑，独立审 fixed diff/spec/providers、脚本/源输入/原 SQL、HTTP/DOM/Core 与当次 commit/receipt。PM 不仅检查 PASS/result JSON；所有未核缺项留原未 accepted Worker 补，完整目标达成才 delivered。

## Worker 实现与证据

本段由唯一正式 Worker 在自己的 detached tree 单写，记录真实启动/取得冻结版本、最终修改链、实际 commands/results/原 input-output、失败与修复边界、资源释放及准确提交。PM 集成后在下段独立核验，不以本段代替 PM 判断。

唯一 `WORKER-PM10-2160` 已于本题创建并核真实 ready：assigned detached `/work/xui/.worktrees/worker-pm10-calendar-cycle-2160`，thread `01a15db3-ae9b-7943-97f4-d42763855cdb`、首非空 turn `01a15db3-af61-7643-8b66-8884e5b0d788`、实际 Sol/high never/full，自有 capi 配置及 cwd 持久列表已核；初始冻结提交 `be45e02cb926351575b64aac6bfaf14ed2e0df9f`，8 份 current/catalog 同步源 `98b12f48e17adb798f0e7df13019392a12c7263c` 已取得/read/integrate 并逐字核同。创建结果/原生回执仍在 PM `.local/worker-request.json` / `.local/worker-created.json` / `.local/worker-startup-receipt.json` 和原 Issue/消息箱。该启动事实保留；后续固定实现和完整 Worker/PM 证明取下文，不能把启动回执当验收。本次 v2 更新前 Worker 明确无 task 在途写并临时交回 PM；发布后只重交本段，不并发改整份 task。

Worker 本次实现及本人验证已完成，PM 独立产品验收仍待本人不同输入亲跑。doc-only `80013ae83b36985da48fed7a56769bf834da7546` 的实际三文件差分已取得/read/cherry-pick，产品提交共同基底为 detached `be1243f7dcf4337d8f1e17f281b8648570ce7a50`（此前 current 同步为本树 `722374bf`）。实际 allowlist v2 SHA 同首部；仅 26 个必需 code/verification 候选及本 Worker 段改变。最终提交 SHA 由原消息箱 delivered 给出，不 push、不另建 PR；交付后本段写权交回 PM。

实现链为 shared 原 carrier 严格 codec/ID/Next/LatestDue 有限分派 → 两个未改生产 owner/原 SQLite consumer → A 安全 DTO、B 原无损 reader → 正常 Nodes/Clients 显式控件及现有回执/观察展示。fixed 原三键 bytes/内容 ID 与整数算法 oracle 保持；日历仅两键，3x-ui 月候选/短月选择直接适配完整 UTC 纳秒和有界 latest，完整固定源 GPLv3 LICENSE 保留。生产 scheduler/Start/Build/manual/F11/F12/Core/restore/router/migrations、原 proof helpers 与其它 docs 未改。

原始材料根为 `/work/xui/.worktrees/worker-pm10-calendar-cycle-2160/.local/`：`startup-ready.json`、`first-integration.md`、`verification-commands.json`、`verification-inventory.json`、`scope-check.json`、`final-verification.md`。共享 Go、外部 A 原 SQLite、B 原真实事务与 reader、多遗漏/原 DB 重开、三日历 clock seam、Node blocked/pending、真实 HTTP save/read/拒绝/旧严格 Node 同步失败、safe DTO 均通过。A 的真实后段触发器见先 cycle write 后 ABORT 全回滚；原 `events.PreserveCurrentFacts` 精确保持全部 counters 和 `traffic.%` meta。B 三日历回拨是现允许测试文件的原 seam 验证，不称真实宿主时钟改动。Web typecheck、两现有组件入口测试与正常 SPA build 通过。扩大包检查原三项 migration 版本断言失败，以原 HEAD shared overlay 复跑仍同失败；旧三项 Agent production 矩阵缺环境、原 quota in-package import cycle 均保完整日志，不冒全包 PASS 或扩旧矩阵。

完整正常成功场为 `.local/runtime-worker-plover-05/`，输入 Plover/独立 ID、A524288/B393216/65536、32660/32761/32762；原 helper 的 alias/inbound 参数已由最小 preparation overlay 实际消费。`a.input.json/a.oracle.json` 的首 UTC `2026-10-21T10:06:05Z` 在 ready 后物化，原 Controller PID 真实 exit=0，原 Agent/官方 Xray 先 positive bytes 耗尽拒绝，后原本地 owner commit=`10:06:05.846677852Z`、next=`2026-10-22T10:06:05Z`、execution=complete，新连接恢复且 disabled/expired 仍拒绝。B 独立首 UTC `10:08:41Z` 沿正常 Start cadence 原事务 commit=`10:08:41.514185254Z`，原 F12 实际 add_vless_user/准确 saved/complete 收据=`10:08:42.013409706Z`，新连接恢复、disabled/expired 和随后 A0 拒绝。原输入/oracle/命令、HTTP、SQL、DOM/截图、官方 Core/Agent 日志、Node DB/active、Controller DB/key/package 与入口原源码/hash 全保在此受限根；`final-runtime-artifacts.json` 给 641 份原件索引，不把秘密材料入 Git。

`GET-window.raw.jsonl` 与四路 `pure-*.http`/`GET-before.json`/`GET-after.json` 是原 observer overlay 的完整原 SQL/SSH；四路实际 query 数为 Node detail 2、A policy 2、B cycle 1、B policy 2，均 SELECT、业务写/SSH=0。完整 DB 并非相同：原 PollNode/F11 的 contribution/history/watermark/usage/observation/snapshot 变化及两 AUTOINCREMENT seq 按具体表、列、原 INSERT 和 stack 逐项关联；原 Nodes 页面按需 traffic SSH 单列为原主动 action，未知 SSH/未归属 mutation 为零。随后已回到无 overlay 正常 binary，真实 detail 读取失败保编辑并原位恢复，两页 daily/weekly/monthly 均实际保存/读回两键。相同 DB/key，新正常 PID `2327420`→`2328292` 和新 browser 实际回读。原 Controller state package 的 preview/key verified、正常恢复 task `44f94adff81ec9f74c6446c901e10608` succeeded/complete、原贡献整轮→cycle→F12、恢复后的 current monthly 与原 B 已提交历史读回均有原 payload/日志/SQL/DOM，不扩灾难恢复矩阵。

失败场 `plover-01`（A 阶段留下 B 实际用量，后独立 B 未先走原 manual preparation）、`02`（宽泛方法 substring 混入原 NodeTraffic SSH）、`03`（薄脚本路由三元组漏 name）、`04`（原 SQLite 隐式 sequence 尚未归因）全部保原 failure/input/oracle/trace/DB 与各次 release，未回写过期 UTC/清零冒通过。04 原件离线完整归因另存 `plover-04-offline-GET-review.json`，两原 AUTOINCREMENT seq 7→8/3→4 各对应唯一 PollNode INSERT；所有变化列及全部 SSH 来源已核。最后 05 exit=0，原源盘 free=0、实际 MemAvailable625229824，按库存最小 tmpfs184549376（176MiB，≤256MiB）；`owned-core-ports-exited` 原命令 exit=0，Core pid=0、32761/32762 关闭。Agent/namespace/本地进程及 exact anchor/boot/log、32660 于 `2026-10-21T10:09:15.943278Z` 真实释放，正常 Core810606/Agent810558 与启动时间逐字不变。PM 可在已释放资源上用封存 Ibis input、新 DB/key 独立亲验。

## PM 独立验收与产品收口

PM 本人已独立核固定 Worker 产品 `630ff97d8fc22868a5f50293ff9d8366b558407c`，仅将其 26 个实现/验证路径及 Worker 段集成为 `8a61b868b0b154c577ab267256b18b90847931ef`，27 文件逐字相同；两份先前 doc-only 同步提交没有重复集成。完整适用 spec、18 行合同/直接 providers 和固定 Reference 已按原链核，源码/diff、输入、HTTP/SQL/DOM/截图和实际 Core/Agent 收据分别取证。3x-ui `daysInMonth` 原函数体及完整 GPLv3 许可逐字相同，月候选与 calendarDay 只作明确 UTC/原 anchor 纳秒的必要适配；没有新增 owner、ticker、schema、恢复 writer 或改 manual/F11/F12。

派工前封存 Ibis 模板于 `2026-10-21T09:00:13.016561Z`，SHA256 `55e525115c4de44bfadd8098eec25f10be747aa666476ca840d5ad090320e1be`；Node/Client、A720896/B458752、98304 下载和日期 literal 均不同于 Worker。PM 共享真实 provider 独立 oracle 通过 31→28/29→31、跨周/年、漏多月最新边界、完整 UTC 纳秒、严格两键和原 fixed 已知 wire/ID。原 A SQLite 同真实 counter 写入后 progress 触发器 ABORT 全回滚；same boundary/回拨后新19、关闭恢复及重开不二清，原 `events.PreserveCurrentFacts` 把全部 measured counters 与 `traffic.%` 精确带入新候选。B 原真实 SQLite/事务/ledger 的独立 quota、23/41 迟报、缺 Usage/null、孤立 Client、current/recent、manual 和实际 receipt 写错均通过；final 新增 unknown 收据重开段已在 `b-03` 新数据库上补验，不把旧 test 文件 hash 当最终相同。

PM 正常独立运行 `.local/runtime-pm-ibis-01/` 于 Worker 真释放之后执行，普通 Controller/Agent/CLI/SPA 在固定实现 head 一次构建，只有 GET 观察窗口复用原行为不变的 SQL/SSH observer overlay。TypeScript、原两组件/REST 入口和正常 SPA build 通过；正常 CLI/Agent/helper/Controller build 与原件哈希在 `.local/pm-build-ibis-01/`。运行前新 DB/key、Ibis identity/Binding/Draft 由原 helper 实际创建，alias/inbound 由薄参数 overlay 真消费。A origin=`10:19:31.230147Z`，首 UTC=`10:22:01Z`；B 在其独立阶段 origin=`10:22:07.426977Z`，首 UTC=`10:24:37Z`，分别在二进制/资源 ready 后、业务动作之前明确物化且保 input/oracle/SHA，两者均至少未来120秒。

A 原正常 Controller PID `2335155` 于 `10:19:35.021372Z` 真实 exit=0；官方 Xray 的正98304下载令准确 Node cycle 达788040≥720896，耗尽后三身份连接拒绝。中心离线时原 Agent owner commit=`10:22:01.684224525Z`、next=`2026-10-22T10:22:01Z`、execution=complete，允许身份新连接返回98304，disabled/expired 均仍拒绝；原 lifetime/其他 scope 和 source 规则保持。独立 B 正常 Start cadence 在原短事务 commit=`10:24:37.906472742Z`、next=`2026-11-21T10:24:37Z`；原 F12 `add_vless_user` 对 exact Ibis Client/inbound 的 complete 收据记录于 `10:24:38.592128897Z`。原 SQL 证明只清 B cycle868/1378202→0/0，lifetime1426/2264189、水位/source/原 received time 和 A 设置保持；新连接恢复，disabled/expired、随后当前 A0 仍拒绝，显式恢复 A 后再可用。逻辑提交与那次执行分列，不把这些历史事实当当前全局保证。

四条纯 GET 原栈分别命中 Node detail2、A policy2、B cycle1、B policy2 条 SELECT，业务写/SSH=0。74 条原 trace 和全部26表/schema/精确列/整数/BLOB 前后读取完成：正常 PollNode/F11 导致 history/usage/watermark/observation/snapshot 的具体变化，与原 SQL/stack 逐列关联；两个 AUTOINCREMENT seq7→8、2→3 各对应唯一原 INSERT 和新最大ID。原 Nodes 页按需 NodeTraffic SSH 单列为已有独立入口，未分类 SSH/未归属变更为零，不声称后台运行时全 DB 相同。真实 detail500保编辑1234567，原 table 复原后200；随后无 overlay 正常 Controller 中两页 daily/weekly/monthly 六次原 PATCH Saved/GET 与实际控件回读均通过，仅 fixed 显示秒值。

同一 DB/key，原正常 PID `2337932` exit=0 后新 PID `2338794` 与新 browser 实际回读最终 monthly 控件。原 Controller 状态包仅 manifest/config/DB，外部原 key 校验通过；原 restore Task `5be4186e3e167031c13114a94c77ad62` succeeded/complete，数据库安装后整 Node 纯 F11→原 cycle→三个实际 Client 的 F12 顺序与原日志/payload核同。恢复后 current monthly 两键、旧 B 已提交逻辑边界及 complete 收据逐字保留，迟报新增继续原当前 B。此为新增 calendar 载体在原持久/保全/恢复读链的薄证明，既有 PM14 权威保持，不扩灾损/WARP全矩阵或宣称任意混版本恢复；旧严格 Node 的拒绝语义由真实 handler/SQLite加显式失败 seam证明，未运行旧 Node 二进制。

材料根全部受限在 assigned `.local/`：`fixed-head-integration.json`、`pm-shared-oracle/`、`pm-sqlite-intake/`（首个 PM orphan SQL literal 修正的新run保留原失败；b-03补 final未知收据重开）、`pm-build-ibis-01/commands.json`、`pm-runtime-ibis-01-command.json`、`runtime-pm-ibis-01/`、`pm-independent-raw-acceptance.json`。原 failed literal/hash 检查在构建前真实阻断，已定向读出仅测试新增重开和空白，未把失败说成通过。Worker plover01–04原失败/input/oracle/DB/释放保原件，05成功原件与独立 intake 在其 assigned `.local/`；无需复制旧保全包或 root 配置。

本题针对性 shared/真实SQLite/HTTP/clock/owner/safe DTO与Web检查通过；扩大包的原三项 migration旧端点断言、旧Agent矩阵缺指定环境、quota原in-package import cycle如实保留，未称全仓/全包PASS，也未为其改越界文件。PM源码亲验及原 provider版本无变化者复用，不重跑accepted矩阵。

PM实际 source Available0、MemAvailable624336896，依据真实库存使用最小184549376字节（176MiB）私有 tmpfs，read-only系统挂载及本题私有 wrapper/unit/inbox/配置；host正常资源与两机原 refs/包只沿原 ledger保全。PM运行 exit=0，于 `2026-10-21T10:25:12.518033Z` 精确停止本题 Core/Agent/本地 Controller/source、32861/32862/32660与namespace，移除 exact anchor/boot/log；正常 Core810606/Agent810558、Active/SubState及启动时间逐字同原值。Worker五次run各自释放事实独立保留。保成功失败原件的两assigned `.local/`由本题PM持续负责证据，后续沿原Issue/消息箱交SUPERVISOR；没有运行资源或额外机器写权待办。

本轮实现及授权 current/catalog 在唯一 [PR #2161](https://github.com/wcyws/xui/pull/2161) 交付，18ID、永久owner/points/calls/callers/edges和无关MD映射保持。精确最后head/merge、Worker自然completed/error=null与accept/archive、远端分支及保全引用的最终实际状态只记原Issue/消息箱，不预写未来收口。
