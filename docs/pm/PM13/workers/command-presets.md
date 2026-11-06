# System 自存快捷命令 — #2235

## 目标、委任与本任区间

管理员在正常 System 页面保存常用命令，重新打开后可以查看、完整编辑和删除保存项。选择一条并点「载入编辑框」后，原执行编辑框取得完整文本副本。管理员可以再编辑，然后用原页面核对当前 Node、命令和影响，显式确认才执行一次。执行结果沿原 Tasks 查看。

这是 `C29-F13` 的中心保存和 `C25-F11` 的文本入口。 `C25-F10 RunCommandTemplate(nodeID, templateID, params)` 与计划的 `/api/v1/nodes/{id}/command-templates/{template}/run` 仍未交，原 params 合同独立。范围只含用户自存文本、CRUD 和载入。预置目录、插值或 secret 参数、按预设 ID 执行、计划/批量、PTY、执行器及 Node IPC 属于范围外。

唯一 integrating owner 为 `PM13-2235`，直属 `SUPERVISOR` 当前 `01a1b122-0ed4-7691-a2f2-1bf2b0b5b90c`（登记 3910）。唯一产品分支 `codex/pm13-command-presets-2235`，assigned `/work/xui/.worktrees/pm13-command-presets-2235`，基线 `58b908b573127d7d9484d53989f7a6529dbd39d4`。完整委任和选题取 `/work/xui/.local/supervisor-independent-capability-20261106/{assignment.md,capability-decision.md}`。同目录 `pm2235-request.json`、`pm2235-result.json` 与实际首 input 两个 text 已核一致。实际配置为 root 自有环境、独立持久非 fork、`gpt-6.1-sol/max`、never/full。已有单次执行及确认链，新增部分是有界中心文本和生产页面接线。 [#2235](https://github.com/wcyws/xui/issues/2235) · [PM13 tracking #1076](https://github.com/wcyws/xui/issues/1076)

SUP 已核首冻结 checkpoint 3905、首本地生产 3909 和 Worker 真实远端证据 3916。当前 `sup3910-2235-maple-closeout`（回执 3917）授权同一 #2235 的 PM 独立亲验与产品、文档、Worker、资源收口。

启动按 [docs/README](../../../README.md#唯一启动链) → USER_REQUIREMENTS/DELIVERY → PM_INDEX → PM13 current。完整适用 [PRODUCT](../../../core/PRODUCT.md) 的产品定义、Controller 运行、P0、Task 列表 ownership、非目标/产品边界及裁决，以及 [ARCHITECTURE](../../../core/ARCHITECTURE.md) 的总体、垂直领域、System 装配、HTTP 注册和依赖方向。读 [当前 catalog](../../../catalog/FUNCTION_CONTRACTS.md) 的 C29-F13、C25-F11、C02-F53、C02-F01、C00-F02/F03/F04、C01-F01/F02、C02-F02/F03/F04 与 C25-F10 区分项，查实际调用边和 [API 合同](../../../catalog/API_COMMANDS.md)。旧执行链的完整适用合同取 [#2041](custom-command.md#产品输入执行和结果)，按本版本实际 provider/consumer 复核。Role 创建、通信、交接及提交动作按 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md) 与 [GITHUB](../../../core/GITHUB.md)。统一入口为 `/work/xui/tools/role-mailbox/role-mailbox`。

## 中心状态与 HTTP

`CommandPreset` 是 Controller 全局记录，字段为 `id`、`name`、`command`、`created_at`、`updated_at`。id 由服务生成并以主键保证唯一，创建后固定。时间沿现有仓储的 UTC RFC3339Nano，创建时两个时间同值，PUT 保创建时间并记录本次更新时间。只存管理员明确保存的文字和元数据，无 Node、凭据字段或执行许可。

- `name` 必须含非空白内容。只在校验时判断空白，保存原值，按原字符串精确唯一，区分大小写及首尾空白。同一 ID 编辑时可以沿用自己的名字。 `command` 直接调用 `systemops.ValidCustomCommand`，空、全空白或含 NUL 失败。合法 UTF-8 原值含引号、空白、换行和无末 LF 原样写入、读回、载入，保持 shell 文本的原含义。
- POST/PUT 请求恰为一个对象 `{"name":string,"command":string}`，两个字段均必填且非 null，未知、重复、别名、非字符串和非对象均为 400。复用 common 单 JSON、1 MiB、尾部 EOF 的规则。对象字段次序不限。
- 用 `/api/v1/system/command-presets` 作为集合路径，单条变更仅取精确 path ID。网页编码该 path segment，服务端用 `PathValue("id")`，原 ID 不改写。集合 GET 直接返回全量，分页、单条 GET 和执行 ID API 均在范围外。

| 方法和路径 | 成功 data 和状态 |
|---|---|
| GET 集合 | 200，完整五字段记录数组，`name`、`id` 依原值稳定排序。空库为 `[]`。纯读中心库。 |
| POST 集合 | 201，提交后返回完整五字段新记录。 |
| PUT 集合 `/{id}` | 200，完整替换该行的 name 和 command，返回同 id、同 created_at 和最新更新值。 |
| DELETE 集合 `/{id}` | 请求体为空，有请求体为 400。提交后 200，data 恰为 `{"preset_id":原id}`。只删该记录，已经复制的文本及既有 Task 独立保留。 |

四条路由均沿 common envelope、`X-Request-Id`/body `request_id` 与 `Cache-Control: no-store`。请求无效 400（common `API_BAD_JSON` 或 `INVALID_ARGUMENT`），PUT/DELETE 缺行 404 `NOT_FOUND`，精确重名 409 `CONFLICT`，provider 缺失 503 `UNAVAILABLE`，其他 SQL/内部失败 500 `INTERNAL_ERROR`。客户端只见安全 message，原 cause/写响应错误留在原错误链。日志只需沿现 Router/迁移/事务与安全诊断定位，无命令文本、凭据或新增审计记录。

在既有 caller-owned SQLite 新增 `system_command_presets`，使用五列，id 主键、name 精确唯一、其余保存值均非 NULL。参数绑定，列表 `ORDER BY name, id` 用 SQLite BINARY 的原值比较。POST/PUT 在现 `Transactor.WithTx` 里写入并读回，提交成功才返回记录。数据库唯一约束负责并发重名判定。DELETE 对 exact ID 核真实受影响行数。写入或读回失败零部分提交。网络响应未知和数据库提交是独立事实，网页不自动重发。

唯一前向 migration 为 `3015/create_system_command_presets`。本题基线 app 真实迁移 27 项，分别为 `2001–2018`、`3006–3014`，最高 `3014/create_relay_links`。当前 app 注册 28 项，最高 3015。前向迁移保留旧身份、SQL 和业务行，同库重开按已应用记录零新增迁移。使用同库和现 migrator，新版本的完整 SQLite 备份包包含新表。正常启动把旧运行库前向迁移和导入旧备份包是两个入口。恢复预检的 `ReadControllerSchema` 比对 table/index SQL 与 migration version/name，`ValidateControllerDB` 要求精确相等，因此新增表前的包无法直接通过新版本预检。沿用既有恢复版本边界，兼容旧包和重跑 DD/恢复矩阵在范围外。 [#2133 包和预检](../../PM14/workers/controller-recovery.md#包http-与-ui)

## 正常 System 消费

1. 快捷库在 System 内随当前 ApiClient 加载，Node 未选、Node 列表出错时也可管理。列表展示名称和完整已存文本，有独立 loading/error 与回读。新建和完整编辑只在显式 Save/Update 时写库，删除须先向用户展示准确目标再明确确认。取消删除零 DELETE。失败保当前输入，提交未知可明确回读库，再由用户决定下一动作。
2. 列表、编辑、删除确认和迟到写回只属于当前 API/读取代际。切源含 A→B→A、重新读取和卸载失效旧代际，旧结果不能回填新源的列表、成功状态或选择。用组件本地状态和现有 cleanup/代际做法。库读失败单独展示，原手填命令可正常使用。
3. 选中一条已保存记录只选定文本。单独点击「载入编辑框」才从该已读记录复制原 `command`，未保存的库编辑不是载入来源。按钮仅在有当前有效 Node、原编辑框可编辑且本次列表仍有效时可用。点击沿原 `onCommand` 处理，实际点击时仍受原 shared `pending.current` 和当前 source/Node/list 约束。复制用读回的字符串，保引号和换行，无需从 DOM 反读。相同文字也走原失效路径，必须重新核对。
4. 用户可在原编辑框继续编辑。库更新/删除和重新读库不会改已复制文本，编辑执行文本也不写库。命令 review 保原 Node alias/id/host:port、完整命令、账号权限、非交互和影响。原 Node/API（含 ABA）、Node 列表、System Refresh、文本改后改回、Cancel、其它操作和卸载的确认/迟到隔离沿原规则。Cancel 零 commands POST。Confirm 只走原 `runCustomCommand(review.node.id, review.command)`，共享 pending 直到实际提交 settle。
5. 原 `POST /api/v1/nodes/{id}/commands` 接受仅含 command 的原请求，202 仍为原匹配 Node 的 `node.custom.command` queued Task。原 admission 一次，经单 Dispatcher 和共享认证 SSH。原 Tasks 显示同 ID 的九字段和持久日志/真实退出。库 CRUD、选择、载入和 Cancel 本身零 Task/SSH。新 Controller/browser 以同 DB/key 回读库和原 Task，无执行重放。

## 直接调用与首段实证

| 实际接点 | 本题用法 |
|---|---|
| `internal/controller/systemops/custom_command.go` 的 `ValidCustomCommand` | 保存入参直接调用原校验，检查与保存值分开。原 `RunCustomCommand` 仍通过 `Node.Get`、`Dispatcher.Enqueue` 和 `LoadAndDelete` 的一次性 admission，调用共享 `RunStream`。 |
| `internal/controller/httpapi/systemops/custom_command.go` 与 common | 沿 `DecodeJSON` 到 `json.RawMessage` 再用局部严格对象检查的模式，普通 struct/map 解码会吞重复字段。所有响应经 `WriteAPIResultContext`，201 只对成功状态沿现 `aptAcceptedWriter` 的薄 writer 做法适配。原 commands 路由保持自己的 C02-F53/C25-F11。 |
| `app.OpenControllerDB`、`RunControllerMigrations`、`store/core.NewMigrator` 与 `NewTransactor.WithTx` | 直接复用 caller DB/事务/迁移组合。 `store/templates/repository.go` 的 `writeTx` 已有绑定 SQL、同事务 readback 和 UTC 格式。冲突分类沿 `store/clients/update.go` 识别 SQLite UNIQUE 的方式。 |
| `internal/controller/templates/service.go` 与现模板页 | `CreateTemplate/UpdateTemplate` 取已存 Node Draft 构造 typed snapshot。 `ListTemplates` 对全表逐行调用 `templateView`，按 node/inbound/outbound snapshot 解码。把 shell 文本混入原表会使正常模板列表失败。新的 System 表只表达自存文本。 |
| `web/src/pages/SystemPage.tsx`、原 `CustomCommandPanel.tsx` | 将现 `CustomCommandControl.onCommand` 接给库的显式 Load，保留其 `invalidateCommand`、其它联动失效和原 generation 的 `setCommandInput`。 `invalidateCommand` 同步清 `commandCurrent.current`，同值载入也消除旧 review。现 `confirmCommand` 用 review 的 Node、source、generation 和完整 command，保 `runCustomCommand`、原 REST wire 和 Tasks link。库可在 `SystemPageView` 作为相邻区域接入，原 panel 源码可直接复用。 |
| `web/src/api/restApiClient.ts`、ApiClient 和原 Tasks | 新四方法沿现 REST 状态与 envelope 解码，GET/POST/PUT 校完整五字段，PUT 与 DELETE 校回包 exact ID，DELETE 无 body。mock/unavailable 返回真实 unavailable。原 `runCustomCommand` 与 Tasks nine-field/opaque payload、独立 log/event wire 由原实现直接消费。 |

固定和 fresh 1Panel 已逐文件核实际源码、调用及差量。采用命名保存、按名列表及显式选择文本。两版本终端在选择时附加 LF 并直接发 PTY，XUI 采用原编辑/确认边界。代码复用优先取上述 XUI 真实调用，1Panel 源码只作行为对照。 [Reference 证据](../REFERENCE_NOTES.md#2235-system-自存快捷命令)

首段在 assigned `.local/command-presets/` 用一次性 `sqlite-text-probe.go` 调真实 `app.OpenControllerDB`、`RunControllerMigrations`、`systemops.ValidCustomCommand` 与 `storecore.NewTransactor(db).WithTx`。隔离表 `text_probe` 绑定写入带首尾空白/引号/UTF-8 的 name，以及含单双引号、CRLF、Tab、无末 LF 的 command。同事务读取和关库重开读取均逐字节等于输入，空、全空白和 NUL 均被原校验拒绝。实测 27 条原迁移及最高 3014，原始结果 `.local/command-presets/seam-OspeNm/result.json`，SHA256 `9ec40d9df8545f76a74ffd9b6ab83d77287b3fc03b8c1be8ab51a8172f09ff4f`。Reference blob 对照在同目录 `reference/blobs.tsv`。该探针只证明原校验与 SQLite 文本接缝，网页接法当前为代码核对。新增 schema、HTTP、浏览器和远端结果留待实际集成。

基线定向迁移测试中，`TestRunControllerMigrations_RealCallerBoundaryIsIdempotentAcrossReopen` 通过。`TestTemplateMigrationForwardFromOriginal14PreservesOldRows` 的旧断言预期 7 个追加项，实际成功应用 13 项、最高 3014，在基线已失败。原输出在 `.local/command-presets/baseline-migrations-test.log`。本题从 3014 的正常已迁移库证明仅追加 3015 且既有数据保留。

## 精确路径与单写

三个 PM13 文档只由 PM 写入，`docs/pm/PM13/README.md` 作 current 路由，`REFERENCE_NOTES.md` 落源码取舍，本 task 是唯一完整行为合同。PM 的启动、接缝和独立输入原件留 assigned `.local/command-presets/`。唯一正式 Worker 标识为 `WORKER-PM13-2235`，直属 `PM13-2235`，assigned `/work/xui/.worktrees/worker-pm13-command-presets-2235`。它从含本区间的确切冻结提交 detached 开始，返回固定提交。初始 `gpt-6.1-sol/high`、never/full，既有校验/确认链已核，新增持久及本地生产行为有明确可观察证据，按 Worker 默认档。实际创建和启动核验入口在 PM assigned `.local/command-presets/{worker-request.json,worker-result.json}`。PM 持唯一产品分支和 PR、全部 current/catalog 以及最终验收。产品共享文件由该 Worker 单写，永久 owner 保持。

| Worker 合同写入范围 | 直接用途 |
|---|---|
| 新 `internal/controller/systemops/command_presets.go`、`command_presets_test.go` | 自存文本服务，复用原命令校验。 |
| 新 `internal/controller/store/systemops/command_presets.go`、`command_presets_test.go` | 精确行和已提交读回。 |
| 新 `migrations/controller/systemops/migrations.go`、`migrations_test.go` | PM13 领域 migration 3015。 |
| 新 `internal/controller/httpapi/systemops/command_presets.go`、`command_presets_test.go` | 四条薄 HTTP adapter。 |
| 现 `internal/controller/app/migrations.go`、`migrations_test.go`、`controller.go`，新 `command_presets_integration_test.go` | 现组合追加 migration，同 DB/transactor 构造、Services 注入和真实 root 集成。StartController、Task registry 与 SSH lifecycle 无本题修改。 |
| 现 `internal/controller/httpapi/router.go`、`router_test.go` | C02-F01 只追加四个 method/path，从基线 route_count 99 增至实测 103。原 commands 保其路径和 handler。 |
| 新 `web/src/features/system/CommandPresetsPanel.tsx`，现 `web/src/pages/SystemPage.tsx` | 同页库 consumer、原编辑器相邻嵌入与同一个 onCommand 处理。 `CustomCommandPanel.tsx` 此接法只读复用。 |
| 现 `web/src/api/ApiClient.ts`、`restApiClient.ts`、`unavailableApiClient.ts`、`mockApiClient.ts`、`types.ts`，新 `web/src/api/command-presets.test.ts` | 四种方法、五字段类型和最小 REST 合同证明。 |
| 新 `web/tests/CommandPresetsPanel.component.test.mjs`，现 `web/tests/SystemPage.component.test.mjs`、`web/tests/restApiClient.contract.test.mjs` | 库 CRUD/失败、现页面载入与确认、现 REST test loader 接线。 |
| 新 `tools/command-presets-proof/{README.md,run.py,browser.mjs,example-input.json}` | 可运行正常生产证明，支持不同外部输入和新 run。 |

表中同目录测试路径只为实现所需的证明保留，优先真实 root/HTTP、REST 和组件入口，薄 adapter 的行为在一处证实即可。Worker 只操作获分配树/本题私有运行目录。额外路径、写入交集或业务代码删除先带作用、原因和影响给 PM。业务代码删除由 PM→SUP 向用户确认。

首本地证据区间的 PM 文档限 PM13 current 和本任务。PM 独立亲验合格后按下表更新实际产品和验收事实，与产品同一个 PR。

| PM 单写文件 | 该文件的必要变化 |
|---|---|
| `docs/pm/PM13/{README.md,REFERENCE_NOTES.md,workers/command-presets.md}` | 领域 current、真实复用和本能力唯一验收。 |
| `docs/pm/PM00/README.md`、`docs/pm/PM16/{README.md,WEB.md}` | 同库迁移/装配事实。System 入口、ApiClient 和 C25-F10 未交边界。 |
| `docs/core/{STATUS.md,ARCHITECTURE.md,DELIVERY_STAGES.md,PRODUCT.md}` | System 当前缺口、装配和纵向链。PRODUCT 只补自存库和原显式执行的分界。 |
| `docs/core/REFERENCES.md`、`docs/catalog/reference_manifest.yaml` | 本题固定/fresh 1Panel、实际采用和必要差异。 |
| `docs/catalog/active_function_ownership.csv`、`docs/catalog/FUNCTION_CONTRACTS.md` | 仅 C00-F03/C00-F04/C02-F01/C29-F13 的 `input/output/responsibility/state_contract/paths/debug_event/test/active_worker_task` 相关事实。C25-F11/C02-F53 只记必要 caller/consumer。C00-F02 是原 DB open 只读依赖。C00-F03 原 current 26 项是旧计数，按实际 MigrationReport 修正。 |
| `docs/catalog/{active_call_edges.csv,API_COMMANDS.md,active_module_map.yaml}` | 只记实际新直接边，构造注入不记业务 call。API 只补新 CRUD 与 C25-F10 未交。模块表只补 PM13 领域 store/migrations 路径及 Reference，永久 owner/ID/kind/points 保持。 |

## Worker 随交与 PM 独立亲验

### Worker 随交

给本题一个可运行入口和 README，输入由外部 JSON 提供，运行写独立新目录。使用现 `web/build-production.sh` 构建正常嵌入 SPA 的 Controller，原 API、SQLite、真实浏览器和后续获分配的认证 SSH。复用原 `tools/pm13-custom-command/` 中正常 build、Controller 重开、浏览器与 Tasks 的实际接点。其 `run.py` 是带五个旧执行用例的顶层 runner，随交入口只取本题必要链。凭据从获分配的受限 profile 在运行时取得，输入例子和证据只含安全字段。

1. 新 DB/key 正常 System 创建带引号、多行、无末 LF 的记录，HTTP 201 与 SQLite 原文一致。更新后核同 ID、创建时间、精确新值。库读取/CRUD/载入单独标记请求和 Task/log 增量，区分既有选 Node 触发的其它读侧。在无 Node 时先证明库管理成立。
2. 同 DB/key 新 Controller、新 browser 经正常页面回读。有效 Node 上旧 review 遇到同值载入也失效。明确载入、编辑，Cancel 前后零 commands POST 和效果，再重新核对与 Confirm 一次原 POST/202。核原 Task 的 Node/kind/命令、实际 SSH 双流/退出、一个预先声明的唯一效果和原 Tasks/日志回看。独立库编辑/删除及重开不会重放。
3. 明确删除一个已保存目标，只该记录消失。另一记录、已载入副本和原 Task/日志均可查。一例精确重名与一例真实 SQLite 故障证 409/500 和零部分提交。定向迁移验证覆盖旧库前向数据保留、新库和同库重开，原运行失败、unknown、分页和输出限制的证明按 #2041 未改版本复用。
4. 交 exact commit、正常 build 命令、必要定向 Go/REST/组件结果、SQLite/HTTP/DOM/原 Tasks 日志、效果次数及资源状态原件。首份真实集成用 `checkpoint` 给 PM，完整结果和写入权交清才 `delivered`，随后自然结束。

### PM 派前输入与判断

预先独立保存 `.local/command-presets/pm-input.json`，SHA256 `95cbdbc0b77111bb05d718834d8b55e6a98c5220df8043b55a36f4a572a9907a`。Maple 的创建、替换、另一个精确不同名记录、载入后编辑文本与双流、exit0、单行效果预期均在该文件，供 PM 使用自己的输入/目录。Worker 样例另选名称、文本和效果目录，PM oracle 不以 Worker 输出改写。

PM 亲读适用 spec、实现和随交材料，再用本人新 build、新 DB/key、新 browser 和独占已分配的 VM22 运行该输入。核 SQLite 和 HTTP 的逐字节同值、更新与同库重开、Load/编辑/Cancel、单次 Confirm/原 Task/真实双流和单次效果、删除及同库回看不重放。固定头审查须确认数据流、权限、错误、最小验证、实质复用和文档都闭合。Worker 证据与 PM 亲验分开保存。PM 负责同唯一 PR 实际合并/main、Worker 验收/精确归档、资源交回与文档闭环。无获准未完成债。

## 保全与本任接续

#2232/mask 维持用户停令及原暂停，`seam.py` 和既有执行不复跑。本题只复用现已交 System 入口。VM22 在 Worker Larch 后以 writer=null 交回 SUP。SUP 另分配 PM 为独立 Maple 的唯一实际写者。PM 已完成原认证、服务和 Maple 路径的前后核对，运行退出后再次以 writer=null 交 SUP，原 SSH、Agent 和 Xray 服务 active。VM23 保持 SUP 保管、writer=null，历史认证只作历史。NAS 仅中心 UI 官方 Docker 自建 test 最小权限、可保留，禁止 privileged/等价扩权及额外宿主影响，154 已过期。VM23/NAS 在本段范围外。原九/21/W/PM21/Alder 九/140、DB-key/input/expected/seals/refs/trees 和 #2230/#2228/#2226 原件沿原入口保全。

### 已完成的本地生产证据区间

- 当时 `origin/main` 为 `58b908b5`，#2235 开放且唯一产品分支无 PR，3015 空闲。公开 open PR 中七个旧迁移 PR 仅写其它领域文件。该段建立并核验唯一 Worker，PM 亲读固定头和本地材料后给 SUP 首本地证据 checkpoint。
- Worker 本段在 assigned detached 树实现完整能力的获准产品和随交路径，验证正常构建和本地 Controller/SQLite/HTTP/嵌入 SPA。使用 Worker 自己的输入、新 DB/key 与浏览器，证明 Save、Update、同 DB/key 新 Controller/browser 重开、显式 Load、同值使旧 review 失效、重新核对后 Cancel 零 commands POST。通过正常 Controller API 注册本地有效 Node 即可进入原确认，现场只用本地测试目标，无远端命令或 SSH 执行。组件/定向 Go 可覆盖确认入口契约，线上 Task/SSH 效果留后续。
- SUP 已允许在 `internal/controller/app/migrations_test.go` 修正 `TestTemplateMigrationForwardFromOriginal14PreservesOldRows` 的过时计数和索引。按真实追加 identity 序列断言，保原 credential 哨兵和关库重开证明，保留基线失败原件。把修复该旧断言与从 3014 库只追加 3015、原数据保留的实际证明分列。
- 到本地证据完整时，Worker 以 `checkpoint` 报 PM，给 exact commit、正常 build、原始输入输出、行为判据及剩余边界。本区间到此交清，Worker 在原线程等待有权接续。PM 亲读并核对原件后给 SUP checkpoint，本地证据只用于纠偏。真远端、PM 独立全链验收、合并和归档取后续明确区间。
- 实际 spec/Reference 反证、关键裁决/删除、共享路径/3015 冲突、原字节/原确认反证、材料或返修增长、unknown、新输入及上下文可靠性下降时提前沿原链反思。续任收益来自把首冻结已实测的 SQLite/字节和已核的 onCommand/旧备份边界落到同一生产入口。到本段结束重新判断，缺可靠续任依据时交原任务。

### 首份本地生产证据与 PM 核读

唯一 Worker 从 `135461d033ce5db88891e0ce7dd7b8c6ceae1d11` 取得合同和三区间，原生首轮、配置和独立持久列表均已核，Worker 回执同头。产品实施为 `59cf344f5516fb2f5b37e765de4f3cf7f20c03ab`，含随交入口的证据头为 `739e4f179a6357505ededfdcd1fb26ce84f95c6a`。25 个变更文件全在获准路径。Worker checkpoint 3907 后原 turn 自然 completed、error=null、空队列，assigned clean detached 保留。此时 PM 的唯一分支只持合同/current。

原件根为 Worker assigned `.local/command-presets/`，索引 `checkpoint.md`。 `production-build-exact.log` 显示从 assigned tree 显式设置 `GIT_DIR`、`GIT_WORK_TREE` 后运行原 `web/build-production.sh`，exit 0。PM 读了实际二进制，内嵌 exact head、`vcs.modified=false`，SHA256 `72516d15406f1919fbb8e08031e132a647f61a18b85829f84bcaf9596170c551`。首次构建的 VCS 字段指到外层 main，原件保留在 `production-build-final.log`，此处引用的是已纠正构建。

- PM 对照不同于 Maple 的 Larch 输入、`save-http.json`、`update-http.json`、`reopen-http.json` 和 SQLite 字节。无 Node 的正常页面成功 POST 201、PUT 200，更新保同 id/created_at。新 Controller PID 与新 Chromium 回读同一 DB/key 的两条不同精确名称。GET 按名称读回完整记录。DELETE 200 只删明确 ID，已载入副本仍可核对。
- `reopen-dom.json` 原确认区保载入的 CRLF，Chromium textarea 的浏览器值显示为 LF。已存文本直接进入原 `onCommand`，同值载入关掉旧确认，重新核对与编辑后 Cancel 各自零 commands POST，原列表保已存文字。PM 复核了各阶段请求、拦截空记录与保全 SQLite/WAL 的只读副本，末态 Task 和 TaskLog 皆 0。原 Node 内核/default GET 和到本地不监听端口的轮询拒绝单列，无真实 SSH 会话。
- `3014-to-3015.log` 实证真实 27 项旧库只追加 3015，旧 schema/identity 与原 relay 行字节保持，再重开零追加。新生产库 28 项，同库新进程零新增。 `old-migration-assertion-fixed.log` 单列已修的 Original14 断言及原哨兵测试，原失败仍保留。定向 Go 实查原 common/真实 SQL 回滚和重名等契约，REST/组件均通过。

上述运行原件在 Worker `local-production-739e4f17/`。PM 核读汇总为自己 assigned `.local/command-presets/pm-local-evidence-739e4f17.json`。该段只核 Worker 本地原件。原 KernelPackage 注释已在 `eb10dddf` 复位。既有执行链和 C25-F10 边界未改。

### VM22 真实远端证据区间

PM fresh 核 main 仍为 `58b908b5`、#2235 开放且无 PR，原 Worker `739e4f17` clean detached，原 turn 自然 completed、空队列。沿原线程和固定产品头复用本地已验接线，补全 `tools/command-presets-proof/` 已授权文件中的最小远端材料，并将 `web/src/api/types.ts` 中原 KernelPackage 注释放回其类型。Worker 在依赖前实际取得本 PM 文档提交并回执所读版本与集成头。PM 持产品分支及文档，Worker 持材料和获准修正单写。

- VM22 管理与实际写入分开。PM 以项目受限 profile 现有专用密钥和固定 host pin fresh 认证成功，保全前态为 PM assigned `.local/command-presets/vm22-before-worker.txt`。SSH、xnode-agent、xray 均 enabled/active，记录 boot、PID、unit、监听、Agent socket 和 SSH key 材料的安全对照。PM 通过 `vm22-writer.json` 与原 Worker 指令交实际写入权。PM 在 Worker 持有期间不写 VM，Worker 交回后 PM 只读核验并以 writer=null 交 SUP。
- 实际远端效果限预声明且已核不存在的 `/tmp/xui-pm13-2235-worker-larch` 和其中一份标记文件。Worker 用自身不同输入和期待，提前记录后以原 Controller/共享 SSH 执行。现有服务与旧文件不属于实验目标。先保原输出和一次标记字节，再清理本次创建的准确文件/空目录，保退出和范围证据。遇占用或结果 unknown 先保现场、原 Task 与输入，避免重放或清理未知对象。
- 从正常嵌入 SPA 显式载入并编辑，先 Cancel 零 POST，再明确 Confirm 一次。核原 POST 202 九字段与同一 Node/Task，真实认证 SSH stdout/stderr、实际 exit 和一次标记。原 GET/events/Tasks 与 SQLite 保留同一记录，domain `success` 与 HTTP `succeeded` 分列。用同 DB/key 的新 Controller 和 Chromium 回读库与原 Task，执行次数保持。给 PM 固定提交、原正常构建和实际二进制身份、输入、HTTP/DOM/SQLite/Task 日志、效果原件、保全及写入权交回。达此点报 `checkpoint` 并结束本段。
- PM 亲读上述原件，核写入权和现场退出，给 SUP 精确版本、已验边界和 writer=null 交回。PM 独立 Maple 输入 SHA256 `95cbdbc0b77111bb05d718834d8b55e6a98c5220df8043b55a36f4a572a9907a`，后续在明确区间内用新 build/DB-key/browser 亲验和收口。

同一 PM/Worker 直接承接已核原字节、review 代际、固定 binary 和本地重开证据，只补 Confirm 到真实共享 SSH 接缝。原始材料、单写者及已验/未验边界仍清楚。若出现授权/共享 writer、认证、路径/schema、原文本/确认/执行反证、unknown、新输入、明显返修增长或上下文压力，提前保原证据并沿直属链反思。到本段的远端证据和资源交回点重新决定，下一段需 SUP 明确接续。

### Worker 真实远端证据与 VM22 交回

唯一 Worker 依 `pm13-2235-vm22-larch-01` 在原线程新 turn `01a1b12e-b50e-7073-a1cf-0dff16ebbdd6` 取 `279e199f`，在 detached `580a7bda` 实际集成，回执 3913。最终固定头为 `eb10dddf27d9976da0e6bc9ebc87912cdbb7c21b`，仅新增本能力远端证明与原 KernelPackage 注释复位。首本地头和 PM 文档头均为祖先。Checkpoint 3914 后原 turn 自然 completed、error=null、完整空队列。PM 仍持唯一产品分支和文档。

Worker 原件根为其 assigned `.local/command-presets/`，总索引 `remote-checkpoint.md`，运行在 `remote-production-eb10dddf/`。原生产构建 exit 0，PM 实际核二进制内嵌 exact head、`vcs.modified=false` 和 SHA256 `440d62f4b91e38918e6cd8ac62c2618bbee4ef808ac07e4dbaa1e6d8ea43976d`。定向 Go、REST、组件和本地回归均有通过原件。

- Worker 的 Larch 预封输入与 PM Maple 不同。正常新库、Controller 和 Chromium 先保存、更新、重开、载入及编辑。PM 亲读原确认/Cancel 和 POST/202，核同一 Node `b2fdaef4f0c88b7f7758e540f660e115`、Task `bf8d6ebbe31d2de5b6404054e9aa76d9`、request ID `5f1c87dd58897eaa840336b290a6a65b`。载入、编辑及 Cancel 窗口零 commands POST、标记未出现，只有重核后的一次 Confirm 提交。原 private_key 凭据和 Node trust 经原 test-ssh 成立，数据库中的 host key 指纹与固定 pin 一致。
- PM 交叉核原 GET、SSE、正常 Tasks DOM 与 SQLite 中同一九字段 Task 和六条日志，SQLite `success`、HTTP `succeeded` 分列。退出 0、`output_complete=true`，stdout 与无末 LF 的 stderr 均等于预封字节。同 DB/key 新 Controller/Chromium 回读库和原 Task，精确删除另一条已存记录后，已载入文本及 Task 保留。再开前后的标记字节各为同一行，命令 POST 与 Task 总量各为 1。PM 只读核保全的 SQLite 原件，汇总 `.local/command-presets/pm-remote-evidence-eb10dddf.json`。
- Worker 三个 Controller 均退出。先保存标记后只清准确文件和自有空目录，`vm22-worker-release.json` 明确释放写入权。PM 在其后用原 pin/key 严格只读复核，前后原件逐字节相同，boot、三服务/PID、unit、SSH 材料、监听和 Agent socket 保持，`/tmp/xui-pm13-2235-worker-larch` 确认空缺。PM 原始前/后态 `.local/command-presets/{vm22-before-worker.txt,vm22-pm-after-worker.txt}` 同 SHA256 `0788f71ef91341b26655f473f7d5c8121ac9fd7f3e1d7402ac3d59d4cdf14250`。PM 以 writer=null 交 SUP，交接取 `.local/command-presets/vm22-writer.json`。

### PM 独立亲验与收口区间

- **范围**。保持原 PM/Worker、唯一分支与 Issue。PM 亲读固定 `eb10dddf` 实现、spec 和证明源，用自己新 build/DB-key/browser 与封存 Maple 独立亲跑 Save、Update、同库重开、原值载入和同值失效、编辑/Cancel 零 POST、一次 Confirm/202/Task/认证 SSH 双流和 exit、单次效果、原 Tasks、精确删除和同库再开。随交 runner 的 `other`、`remote` 由封存 `other_record`、`remote_directory`、`expected` 字段逐值映射，保原封和输入对照。PM 单写 VM22 的唯一 Maple 临时路径，先后严查原 pin、服务、路径与保全，退出后以 writer=null 交 SUP。Worker 只在 PM 另明确顺序交权时可以写 VM。
- **结束条件**。PM 独验合格后在唯一分支集成固定产品，按授权原位更新 current/catalog，完成唯一 PR 固定头审查、实际合并/main、Issue/tracking，以及原 Worker 完整 delivered 后的验收和精确归档。核实际 head、工作树用途、证据和资源保全，PM assigned 保留待 SUP 核完整交付。PM 独验 checkpoint 用于纠偏，继续已授权收口。按实际结果整体 delivered，单列尚在办理的机械尾项。
- **提前反思信号**。独验反证、unknown、需改封存业务值或期待、关键裁决或删除、授权/writer/路径冲突、材料或返修增长、新输入或上下文可靠性下降。保原请求与结果，不盲重放。原 Worker 如需随交或返修，从原线程先取确切当前文档。若不能可靠承担，沿原任务交回。

同一 PM 可直接消费已核产品接点、Larch 原件、VM22 前后态以及独立 Maple 期待，在下一次写入前核准确目标并比较实际差异。固定头、来源、单写归还和已验/未验边界均可复核。续任止于同一能力亲验及收口。

### PM 独立亲验结果

PM 在自己 assigned 的私有构建目录从 clean detached `eb10dddf27d9976da0e6bc9ebc87912cdbb7c21b` 运行原 `web/build-production.sh`，明确指定该构建目录的 `GIT_DIR` 与 `GIT_WORK_TREE`。正常 build exit 0，实读二进制 VCS revision 相同、`modified=false`，SHA256 `7c3b84a1c69238cae847f14cebd2391f51aebb4d7a0d057bd69a10d2e8d60a37`。PM 用自己的 Playwright/新 Chromium、全新 DB 和 key 运行一次正常生产证明，运行记录和原始 SQLite/HTTP/DOM/SSE/标记在 assigned `.local/command-presets/maple-production-eb10dddf/`。

- 预封 Maple SHA256 保持 `95cbdbc0b77111bb05d718834d8b55e6a98c5220df8043b55a36f4a572a9907a`。运行映射逐字段同值，`maple-input-map.json` 记录源和目标，映射输入 SHA256 `8ac545750e82607cf2ad83ead7ec7becca41becbebdb416c5f659a976875e139`。此次名称、命令、Node、预期双流和效果均独立于 Larch。
- 正常页面无 Node 时 Save 201、完整 Update 200，保持 id 和 created_at。两个准确不同名称、带引号/UTF-8/多行/无末 LF 的值从同库的新 Controller/Chromium 回读。显式 Load 与同值失效、执行框编辑和 Cancel 均实证，Cancel 前后命令 POST 和标记皆零。原确认发一次 POST，HTTP 202 返回同 Node `5dfa4e511fd930255c7a3a3c6329ecc8` 与原 Task `9c5f1e5bba02659fc59b563c4a9aaaf5`，request ID `376b7281c8c76ef938e15349d4b114e3`。
- 原 SSH 认证和持久 Node trust 与已钉住主机指纹吻合。真实 exit 0、stdout 和无末 LF 的 stderr 分别与封存字节全等，`output_complete=true`。SQLite `success`，原 HTTP/SSE/Tasks `succeeded`，同一 Task 与六条日志逐项相合。同 DB/key 再开新 Controller 和 Chromium 回看，原 Task、一次标记与两流保留。精确删除另一库记录保已复制副本和原 Task。新库 28 项/最高 3015，随后两次启动零新增，实测 route_count=103。
- 三个 PM Controller PID 2987115、2987932、2989507 已退出。只清理本次标记与空目录。PM 以原专用 key 和固定 pin 只读前后检，`vm22-maple-before.txt` 与 `vm22-maple-after.txt` 的 SHA256 同为 `315d098f357ce8606db8bcb49ffa66d427254e4d8a3ef532b11566ce21ef0273`，覆盖 boot、服务/PID、SSH 材料、监听和 Agent socket，Maple 与 Larch 路径均空缺。VM22 以 writer=null 交 SUP，取 `vm22-maple-writer.json`。PM 实查摘要为 `pm-maple-evidence.json`，Worker 证据和原失败均另按固定版本保留。

PM 审查了完整原 provider/consumer、产品 diff 和随交脚本后亲跑上述生产链。指定 #2235 的唯一产品 PR 按与该已验源码无差异的 fixed head 收口。真实 merge/main、Issue/tracking、原 Worker 完整交付/验收/归档及必要保全取原 Issue 和 role-mailbox 最终结果。
