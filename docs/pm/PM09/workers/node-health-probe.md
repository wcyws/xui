# 每 Node 管理健康与逐入口真实代理检查 #2056

## HY2 UDP mask 的原导出输入

原 F09/F06 为既有执行器返回完整 applied native artifact，URI 可为 null。HY2 单 UDP header-custom 和有序组合均沿这个入口消费原文件，source、历史认证、当前资格及显式端点取同次结果。产品证据覆盖 Clients Blob 和 ZIP 的固定 Core 消费，GET、选择及调度按下文的监测合同。[单项 #2226](../../PM15/workers/hy2-udp-header-custom-native.md) · [组合 #2228](../../PM15/workers/hy2-udp-mask-chain-native.md)

## 同一导出输入扩展 #2222

[VLESS单TCP header-custom](../../PM15/workers/vless-tcp-header-custom-native.md)沿原F09/F06取得同次完整native artifact，URI-null不另造文件；source/身份/资格/显式endpoint均按原provider，客户端依赖、选择/十分钟调度和GET/观察语义不改。本题Worker RAW/TLS和PM独立Ilex WS/TLS正常链只证明原文件消费，不是本合同新增监测执行证明。

## 已有同一导出输入扩展 #2214

[VLESS单TCP Sudoku](../../PM15/workers/vless-tcp-sudoku-native.md)复用下述原exporter/app注入；F09唯一准备applied及当前资格，F06原完整native文件可URI-null，probe不从raw URI另造native。原官方固定Core/Docker客户端、选择/调度/观察语义及依赖方向保持，本题PM3457原Blob正常运行证明不替代本合同十分钟监测证据。

## 目标、来源与职责

Integrating PM09-2056 直属 SUPERVISOR；唯一正式 Worker `WORKER-PM09-2056` 直属 PM09-2056。同一 Issue #2056、tracking #805/#1403、分支 `codex/pm09-node-health-probe-2056` 与一个产品 PR。基线 `5bb2a05c8784c7a921fd5f8021fc9c8888c11a2e`；研究基线 cae239c1 仅作证据来源，产品代码未变。旧 PM09-2011 已结束，不恢复。

本Role用户要求与提醒摘要：每个需要监测的入口分别显式选择一个现有用户连接，正常计量，每连接 10 分钟，入口错开；不能自动挑用户、新身份或豁免。管理 ready 可以采用 A 管理健康；代理失败必须独立可见。既有节点卡/即时探测是实现缺口，不以修 spec 推迟。最终必须交管理 writer、逐入口真实请求、持久结果、正常 Dashboard 纯读刷新、手动真实 Task、正常 Docker/Linux 客户端依赖与最小可复跑材料。仅 A 或 PR Ready 不完成目标。 来源：[用户原文](../../../archive/2026-10-16_USER_NODE_HEALTH_PROBE.md)、[PRODUCT行为](../../../core/PRODUCT.md#dashboard-persisted-snapshot-readiness)及[规则纠正](https://github.com/wcyws/xui/issues/1403#issuecomment-6208047351)。执行直接对照完整适用spec，不等出现缺口才补读；摘要及冻结不能覆盖正文。

正式 Worker assigned `/work/xui/.worktrees/worker-pm09-node-health-probe-2056`，detached 于包含本文件的 PM 冻结提交，返回小步提交供 PM 集成，不另建产品分支/Issue/PR。初始 `gpt-6-astra/medium`：跨 Node/Controller/客户端进程/发行/Web 的同一闭环需要同时保持来源与生命周期，取允许上限；root 自有 HOME/CODEX_HOME、never/full。PM 同配置。消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，工具 `/work/xui/tools/role-mailbox/role-mailbox`。

## 启动与适用合同

唯一启动 `docs/README.md` → USER_REQUIREMENTS → DELIVERY 完整启动范围 → 本任务；完整读 PRODUCT 的产品定义/运行交付/P0/身份/保存应用/两层流量与清零/Core/Agent/Task及Dashboard/不可违反边界；ARCHITECTURE 总体、依赖方向、配置导出与 telemetry 段。PM09 README 当前 readiness、polling、parser、snapshot 合同，PM15 `workers/static-links.md` 的入口/source/限制/错误与 `xray-client-json.md` 的 wire/native/信任章节。WORKFLOW 连接、通信与收口；GITHUB。文档版本必须包含 7839373d49fa5093e9cf9efe8b0e7ac1c18b3b06（承接5bb2a05），取版回执明确实际集成commit；未变的已读合同复用。

原 assignment `/work/xui/.local/pm09-node-health-probe-20261016/assignment.md` 为完整授权。研究只取 `/work/xui/.local/supervisor-dashboard-readiness-20261015/root-probe-scope-20261016/{findings.md,delivery.json,acceptance.md}`；单 Node 样本和 30 秒代理建议已被最新裁决覆盖，其大矩阵不是 DoD。ReadAppliedExportSource 只有 draft GetTx 在事务内，随后 GetRevision 独立读取，不宣称共享事务。

## 最小生产合同

### 管理健康

在现有 snapshot 增加独立可缺的 management health 段，含真实 NodeID、UTC observed_at、原 AgentHealth 值及独立错误。RunAgent 绑定同 DB 的现有 HealthService，使用 canonical service/API；不从 traffic/runtime confirmation/命令 ok 拼 ready。缺段、坏段、目标不符、未来/缺时间或探测不能完成为 unavailable；真实 completed healthy 为 ready，真实完成的 inactive 为 not_ready。原五段、确认、node_a_cycle及错误隔离不变。

生产原 30 秒 poller 在可信 health 后写现有 UpsertLatest，独立于 traffic/F11/F12/完整 raw 保存，失败互不伪成功。未知不能写 offline/not_ready；必要时使旧 readiness 记录失效以免新未知仍绿色，保持原 DTO、schema 的三状态和 reader 全集/unknown优先/90秒/最早源时间。不要为未知增加 fake state 或放宽原 repository 校验。管理样本来源时间不能由 GET 刷新。

### 选择与执行

每 Node+Inbound 是一个监测入口；保存一个现有 ClientID 与现有导出 Selection 的 advertised host/port、TLS server_name/可空 reality_short_id/pin。复用原显式选项、真实 Client/Binding/入站来源；不存 secret URI/native JSON，不用 Node.Host 推公网入口。无选择/无 applied/不支持如实未检查。页面能看到该 Node 的已有入口及未选择范围，不能把所选成功推广到全部入口/用户。

选择只保存，不探测；后端执行时每次通过同一原 exporter 的 applied+xray_json、唯一 selection、实际本地 SOCKS port，取同次source revision和完整native artifact，不要求row URI；[#2208 GECKO native](../../PM15/workers/hy2-gecko-native.md)及[#2211 Sudoku native](../../PM15/workers/hy2-sudoku-native.md)成功可uri=null，其业务blocked/格式unsupported仍无artifact，不能清理由运行。此受影响接缝只复用原exporter，不新增监测能力或本域运行成功声明。保原 Binding/B/A/runtime mismatch、unsupported、身份历史认证和未知边界，不 Compile/Push，不改 exporter 原请求合同。现 export 已 import telemetry，禁止 telemetry 反向 import export 形成环；用 app 薄 adapter 注入最小执行输入/输出，或依现依赖方向实现，不建通用探针框架。

固定官方 Xray `v26.7.28`，由 Controller 实际网络启动一次短生命客户端，唯一 loopback SOCKS→选定 Node advertised 外部入口→其出站→`https://www.google.com/generate_204`。HTTP 正常 TLS 验证、保域名经代理侧解析，禁止重定向与直连退路；只有实际 HTTP 204 才成功。固定目标是运行依赖，失败不自动归因 Node 配置；只报告实际可知安全原因，不泄完整 config/URI/认证/Core原日志。每次整体最多 30 秒（含来源/启动/请求），单 HTTPS 最多 15 秒，子进程取消回收、敏感临时配置 0600 用后回收。固定成功条件不引入 URL/频率配置。

每个连接距最近一次尝试至少 10 分钟；失败不即时重试；串行执行并至少错开 5 秒，持久 next_due/attempt 时间防重启立即重放已检查连接。新选择安排后台首次采样并错开，手动可立即检查且重置该连接下次自动时间，避免紧随自动重复；同入口不并发。页面刷新不安排执行。结果独立 12 分钟 freshness（10 分钟加 2 分钟调度余量）；超期显示 stale/未确认，不长期绿色、不套 summary 90 秒。大量入口串行延迟时诚实 stale，不增加并发/频率配置。

持久最近一次结果：选择版本、Node/Inbound/Client、advertised与安全来源revision、Controller观测点、attempt/observed时间、状态及安全原因。success/failed为真实请求结果；unavailable/unsupported/blocked为未能执行或现有限制，分别显示。失败覆盖旧成功。变更选择后旧结果不代表新选择，迟到旧版本不能覆盖；重开保旧时间。GET卡片/选择/summary纯读 DB，不调用 exporter 的 SSH observation。

### HTTP/UI/Task与装配

新增 `GET /api/v1/dashboard/nodes` 返回所有持久 Node 卡片，含独立 management 状态/时间和各入口选择/最近检查/范围。`GET /api/v1/nodes/{id}/probe-selections` 纯读；`PUT /api/v1/nodes/{id}/probe-selections` 显式完整替换本 Node 的选择列表（空列表关闭监测），沿原 common envelope/error；拒绝重复入口和错 Node，不扩 Node PATCH。安全 DTO 不含认证。选择候选复用原真实 Node/Client/Binding/Draft 只读接口；不得自动选择第一个身份。 已存选择的入口若已离开当前草稿，仍在原设置窗显示为已勾选；用户明确取消该项并经原 Save 完整 PUT 才停止监测，保其他选择原值；最后一项可显式保存 []，取消编辑/刷新不写，不自动丢弃。见 [#2302](../../PM07/workers/sing-box-2271.md#已存监测入口离开草稿后的显式停止-2302)。

原 `POST /api/v1/nodes/{id}/probe` bodyless → C03-F07/C22-F08 同一个 `node.probe` Task admission → 同一管理 poller和本 Node 已选入口执行逻辑→同库结果。原 Task九字段/runner/单Dispatcher保持，不从旧未完 Task payload 恢复重放；按现有 interrupted 分类保真实结果。Task完成仅代表该次检查执行完毕，结果中的失败/未知仍独立显示；业务检查失败不得伪 success。HTTP 202只接受。

Dashboard 正常生产 REST consumer，每30秒纯读刷新 summary/cards，手动 Task 完成后再纯读，API切换/离开/选择变化隔离迟到结果。不因 summary503 隐去所有 Node 卡片。只展示本能力健康与代理观察，完整资源/流量/旧rich Task仍由原owner后继。执行器缺失/错误不阻断 Controller HTTP/API/SPA。正常 Docker 包含固定官方客户端；直接 Linux 正常发行材料带同版本客户端及明确安装路径，不依赖开发机器临时 binary，不运行时下载 latest。

## 精确 Worker allowlist

以下为允许新增或修改的完整文件清单；只改本能力必要部分，其他路径先向 PM 给具体理由，不能先写后报。PM独占其余授权领域/current/catalog文档。

- `internal/contracts/command/health.go`
- `internal/node/agent/health.go`
- `internal/node/agent/run.go`
- `internal/node/agent/run_test.go`（仅将原生产 snapshot 八字段断言同步为新增健康段后的九字段，并验证独立段，不削弱原五段断言；message 1447 对应实际失败）
- `internal/node/metrics/node_snapshot.go`
- `internal/node/metrics/management_health.go`（新）
- `internal/node/ipc/telemetry/snapshot_handler.go`
- `internal/controller/telemetry/parse_node_snapshot.go`
- `internal/controller/telemetry/poll_node_snapshot.go`
- `internal/controller/telemetry/management_health.go`（新）
- `internal/controller/telemetry/proxy_probe.go`（新）
- `internal/controller/telemetry/proxy_probe_scheduler.go`（新）
- `internal/controller/telemetry/proxy_probe_executor.go`（新）
- `internal/controller/store/snapshots/management_health.go`（新）
- `internal/controller/store/snapshots/proxy_probe.go`（新）
- `migrations/controller/snapshots/migrations.go`
- `internal/controller/dashboard/node_cards.go`（新）
- `internal/controller/nodes/probe.go`（新）
- `internal/controller/httpapi/dashboard/node_cards.go`（新）
- `internal/controller/httpapi/nodes/probe.go`（新）
- `internal/controller/httpapi/router.go`
- `internal/controller/app/controller.go`
- `internal/controller/app/start_controller.go`
- `internal/controller/app/production_polling.go`
- `internal/controller/app/production_probe.go`（新）
- `cmd/xpanel-controller/main.go`
- `Dockerfile`
- `.dockerignore`（仅补本能力正常镜像构建所需已授权生产文件的精确例外；另据实际TS2307和生产页面import，补现存 `web/src/features/traffic/ClientCyclePanel.tsx`、`web/src/features/system/SystemUpgradePanel.tsx`、`web/src/features/system/CustomCommandPanel.tsx`、`web/src/features/system/NetworkTuningPanel.tsx`、`web/src/features/system/ProviderCleanupPanel.tsx` 五条遗漏例外，message1457；不改这些组件、不放开目录、不纳入.local/秘密/测试）
- `web/build-production.sh`
- `tools/release/controller/build-artifacts.sh`（新，正常Linux配套客户端发行入口）
- `web/src/pages/DashboardPage.tsx`
- `web/src/components/ProbeSelections.tsx`（新）
- `web/src/hooks/useApiData.ts`
- `web/src/api/types.ts`
- `web/src/api/ApiClient.ts`
- `web/src/api/restApiClient.ts`
- `web/src/api/unavailableApiClient.ts`
- `web/src/api/mockApiClient.ts`（仅保持接口明确unavailable，禁止fake成功）
- `web/src/styles.css`
- `internal/controller/telemetry/management_health_test.go`（新）
- `internal/controller/telemetry/proxy_probe_test.go`（新）
- `internal/controller/app/node_probe_production_test.go`（新）
- `internal/controller/app/migrations_test.go`（仅同步本次3009迁移的注册/顺序/数量/重开/日志/前向保全断言；保原数据和错误断言，PM亲验已发现固定3008失败，不改生产迁移语义）
- `web/src/pages/DashboardPage.test.tsx`
- `web/src/api/restApiClient.test.ts`
- `docs/pm/PM09/workers/node-health-probe.md`（仅实现/材料/结果段，冻结修改先PM）
- `tools/verification/node-health-probe.py`（新，可复跑正常生产关键路径，接收本地受限profile路径，不存凭据）

正常Docker已进入Go编译后，message1460证明既有生产依赖未入context。PM以 `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go list -deps -json ./cmd/xpanel-controller` 独立核实，额外允许仅在 `.dockerignore` 为以下16个现存文件添加精确例外；不修改这些文件。三个本题 `management_health.go` 已在上方授权，随正常构建输入纳入。不得以此放开目录或测试/本地材料。

```text
internal/contracts/trafficpolicy/node_cycle.go
internal/controller/traffic/client_cycle.go
internal/controller/traffic/schedule_client_cycles.go
internal/controller/systemops/custom_command.go
internal/controller/systemops/custom_command_output.go
internal/controller/systemops/network_tuning.go
internal/controller/systemops/network_tuning_state.go
internal/controller/systemops/provider_cleanup.go
internal/controller/systemops/provider_cleanup_state.go
internal/controller/systemops/system_upgrade.go
internal/controller/httpapi/systemops/custom_command.go
internal/controller/httpapi/systemops/network_tuning.go
internal/controller/httpapi/systemops/provider_cleanup.go
internal/controller/httpapi/systemops/system_upgrade.go
internal/controller/httpapi/traffic/client_cycle.go
internal/controller/store/traffic/client_cycle.go
```

Worker 本地运行材料只放 assigned `.local/node-health-probe/`；共用外部 VM 写入在本人实施阶段独占，交回后 PM 独占亲验，不同时改远端。Node VM授权读 `docs/archive/2026-10-12_USER_NODE_TEST_VM.md`、受限profile `/work/xui/.local/user-resources/node-test-vm-20261012.json`；不得输出凭据。Controller宿主10.1.2.3只允许test目录内写，含Docker数据/缓存，先读对应2026-10-13原文；已有适用本地Docker可优先复用，不自行扩大宿主写入。

## Reference与取舍

PM实读 Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/observatory/observer.go`、`transport/internet/tagged/taggedimpl/impl.go`：采用经实际代理出口的有界HTTPS，不复制默认10秒/整个observer平台，且原Do成功不核204，所以本题明确核204。Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada` `node-health-check.processor.ts`：管理system stats/xrayInfo和代理业务不同，采用分层展示，不采纳BullMQ/重试/自动start。研究固定Nezha的TCP与HTTP分工仅作旁证，不增加Agent回连。Worker亲读同一固定源码及本repo原export/native，记录实际读范围。

## 最小证明与交付

Worker交正常构建产物的运行命令/脚本、受限profile入口、真实HTTP/UI/SQLite与外部VM证据；首个生产集成结果report checkpoint，继续完整目标。小步提交，不堆未验证大提交。测试只证明本能力：健康独立段与可信writer，双入口分别成功/失败/恢复，官方客户端真实HTTPS、管理仍健康但端口/协议失败，10分钟调度/12分钟过期/无选择，纯读刷新不执行，真实手动Task，同DB/key重开。重点public seam和真实migrated SQLite；调度时钟可在测试注入，正常产品不得短周期覆盖。无需重验全部旧Push/配额/导出矩阵。

PM亲自对照完整适用spec、diff和原provider/consumer，使用不同明确输入亲跑正常嵌入SPA/HTTP→真实VM双入口→结果→同库重开；检查正常Docker/Linux依赖，亲验失败归因和管理/代理独立，不能只读Worker PASS。Worker交回后PM完成current/catalog/用户原文归档索引，同一产品PR，独立验收/返修/merge/Worker close/资源收口；整个目标完成才PM delivered。新业务选择/删除业务代码沿Worker→PM→Supervisor，普通工程不等待审批。

获准未完成债：无本能力债；完整Dashboard资源/流量、events/history等原catalog未交范围仍由各原owner承担。

## Worker 实施与可复跑证据（2026-10-16）

实现已贯通真实独立管理健康、persisted writer、逐入口选择/10分钟调度、固定官方客户端HTTPS204、真实Task、卡片与正常Dashboard纯读刷新。原提交 `a0112b2b/75c4fdd5/aec2d2be` 保留；继任 `f517c63b` 修正手动/周期管理采集串行与重启后5秒间隔，`f75f7e18` 完成Web和取消/迟到验证，`bfd97e83` 提供真实复跑入口，`f6ef121b` 完成Docker/Linux依赖。规则7839373与PM摘要已取得，文档集成/allowlist同步见79592a82、81bcf290、96dbcec7。本节是实施证据，不替代上方合同或PM独立验收。

真实结果与边界：

- 正常Controller→原applied exporter/native→固定Xray26.7.28→外部VM的443与8443→Google204，两入口均success。逐个入口以测试VM临时防火墙REJECT制造故障：只有对应入口failed，另一入口success，管理ready；Task真实failed。分别恢复后双success/Task succeeded。最终正常Linux发行binary重复该关键链通过。
- 原失败已定位为测试LAN的Fake-IP DNS返回198.18.0.8，被固定官方Freedom默认规则阻断，日志确认REALITY/用户认证和路由已成功。通过正常Draft的typed Freedom final_rules明确允许本测试网络TCP443，正常Push后原native成功；执行器/原身份/计量/HTTPS验证/固定目标不变。该配置仅说明测试网络条件，不是产品直连退路或自动修复。
- summary/cards/selections GET保持结果、attempt和next_due；真实migrated SQLite/production router同时证明缺Draft不初始化、不创建Task。正常Chromium访问嵌入SPA：Cancel零写、Save仅PUT且相同选择保原时间、手动一次POST真实Task、30秒仅GET。组件验证summary503仍显示卡片、未选择不自动挑用户、API换源迟到Task隔离。
- 同DB/key停止旧Controller并启动正常Linux发行程序，原选择版本/结果/next_due完全保持。定向SQLite测试覆盖10分钟、12分钟stale/不改存储、无选择、旧版本迟到不能覆盖；真实官方child在本机挂起握手中取消0.15秒并清理临时配置。管理并发与重启错开已单独验证。已成功且未改的旧健康/Agent测试复用；旧health-tests.log不是全套PASS，不以此宣称全库测试通过。
- 正常Linux发行入口 `bash tools/release/controller/build-artifacts.sh OUTPUT_DIRECTORY` 同产物包含嵌入SPA的Controller、固定官方客户端、校验文件及安装说明。Docker用实际逐文件白名单context构建通过，镜像 `xui-controller:probe-2056` / `sha256:c44b54d1a18e2a2f3e325f0e0dbf013e47c355d7adc6e8f79d5bee3ed60fab7b`。镜像内客户端version实跑、正常LAN SPA与容器中双入口204/真实Task均通过。宿主仅test内独立wrapper/daemon；SFTP失败改SSH stdin后先核SHA256与解包，再构建；原失败从未冒充编译。

最小复跑入口 `tools/verification/node-health-probe.py`：正常运行Controller后用 `--profile <受限VM profile> --base-url <Controller URL> --out <受限证据目录> --check` 读取/手动检查，`--exercise-failures` 明确在已授权VM逐入口制造并恢复故障、断言真实Task/管理独立与GET纯读。PM亲验新DB/key及不同新用户可用 `--prepare-vm --binaries <本题xnode与xnode-agent目录>`；先备份VM原XUI状态，正常Bootstrap/升级/身份/Binding/策略/Draft/Push/选择，不伪造结果，前置失败立即停止。VM只在Worker交回后归PM使用。

完整命令、实际Reference读取、输入/状态JSON、浏览器请求与截图、Linux产物/hash、Docker路径与停机状态统一位于 assigned `.local/node-health-probe/delivery.md` 及其引用。主要证据为 `final-scenario.log`、`proof/get-only.json`、`proof/{before,after}-reopen.json`、`proof/browser*.json`、`docker-probe.log`、`docker-close.log`、`successor-go.log`、`cancel-test.log`、`final-app-test.log`。本地/容器Controller已正常停止exit0、临时规则已恢复、Node两服务active，无在途mutation，原DB/key/镜像/独立daemon保全给PM。此处只交Worker成果；PM的独立验收、current/catalog更新、合并和生命周期收口仍由PM完成。

## PM独立验收与交付

PM在本assigned原分支合入Worker `b9819c38`，对照本任务与PRODUCT完整适用行为审真实Node健康/IPC/parser/writer、原export/native/客户端、SQLite/调度、Task装配及Web consumer。新DB/key、独立新用户身份、Node别名Lantern与无观察Harbor亲跑正常生产binary及嵌入SPA：两入口均真实204；依次REJECT443/8443仅对应入口failed、另一success，管理ready，Task failed；每次恢复均success/succeeded。将第二选择改为实际可连接SSH端口22，结果failed且管理仍ready，证明TCP可达不等于代理可用；选择变更立即清旧结果。Harbor无观察使summary503，而正常浏览器仍展示Lantern真实两入口及Harbor unavailable。

正常浏览器亲点选择/Cancel零写、手动仅一次POST/真实Task、30秒仅GET；脚本比较GET前后完整selection/result/attempt/next_due不变。同DB/key正常SIGTERM/重开，原选择版本、结果、due和全部Task保持，无旧Task重放。真实migrated SQLite公共seam证明10分钟不提前claim、12分钟stale只投影、旧version迟到不覆盖、关闭监测及重启5秒错开；真实官方child取消和临时配置清理通过。未将原traffic累计套90秒过期。

PM正常fresh生产build通过；telemetry/dashboard/store-snapshots包通过，app包发现本次3009对应旧断言，交原Worker窄修 `6966e308`，PM独立审阅并集成 `5e932d3a`、全app包通过7.626s；未因此重跑未变产品矩阵。Linux发行两binary及校验/安装入口已核。PM在授权test内用固定Docker image `c44b54d1`、自己的整DB/key运行正常LAN SPA/API，官方客户端实际26.7.28，双入口204/Task成功；移开容器内客户端时API/cards仍可用、结果official_client_unavailable且Task失败，恢复后成功，容器SIGTERM退出0。本地两次正常Controller也已停止；VM两服务正常、临时防火墙规则已恢复。

测试网络DNS返回198.18地址，由正常typed Freedom final_rules仅允许该测试网段TCP443并正常Push；未修改执行器/固定目标/源身份或计量，没有直连fallback。Docker初次亲验传输/挂载前置失败即停止，校验实际DB/key hash、可用挂载与API后才继续；仅test内写，不使用默认daemon。证明范围为此真实LAN/外部VM、固定目标与官方版本，不推广为任意公网路径或所有未选择连接。

PM独立材料在 assigned `.local/node-health-probe/pm-{scenario,extra,browser,docker-check,docker-extra}.log`、`pm-proof/`及`acceptance.md`；Worker原完整材料保全入口见交付段。current/接口/API/catalog及用户原文同一产品PR，永久owner和完整Dashboard资源/流量、history等未交目标保留。精确merge/Role归档与资源终态只落#2056/#805和消息箱，不另开文档PR。
