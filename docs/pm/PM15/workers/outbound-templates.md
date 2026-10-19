# 六类保存出站模板 CRUD、版本快照与显式实例化 #1988

当前普通 VLESS 单outbound模板由[#2119](vless-outbound-templates.md)接续；本文六资格、两引用和原证明均是#1988历史版本，不重写其验收。新current/三独立引用映射/完整生产证明只取新任务；sharednode/整份模板/NodeClone仍原六outbound gate。

## 唯一能力、责任与取版

唯一 integrating `PM15-1988` 直属稳定 `SUPERVISOR`；唯一 Issue [#1988](https://github.com/wcyws/xui/issues/1988)、tracking [#1403](https://github.com/wcyws/xui/issues/1403)、产品分支 `codex/pm15-outbound-templates-1988`。PM assigned `/work/xui/.worktrees/pm15-outbound-templates-1988`，初始 `48b69413875d407cab80ddd8285bf3e3bc33a18c`。完整原派单/精确路径/镜像差异/旧候选保全在 `/work/xui/.local/supervisor-outbound-templates-20261009/{assignment.md,path-audit.json,catalog-mirror-comparison.json,legacy-stack/preservation.json}`。本文件是唯一完整冻结，current 只说明能力与入口。

交付正常 `/templates` 从明确节点的已保存六类出站建立独立模板，真实列出/查看/更新当前版本/删除定义，显式将当前模板保存成一个目标 Draft 出站，再进入原 Xray 表单编辑、Save、同 DB/key 新 Controller/新浏览器重开与原 Compile。六类仅 Freedom、Blackhole、SOCKS5（wire `socks`）、HTTP、Hysteria2、WireGuard；本期 `type` 仅 `outbound`。版本变动/删除定义不改旧实例。保完整 typed 值及原上游认证，不自动 Push、路由、Freedom、身份、Binding、账本、applied、revision 或 Task 写入。

唯一正式 `WORKER-PM15-1988` detached 完成整个产品与可运行材料，不逐 Function 派遣、不另开 PR/Issue。按 DELIVERY 选 `gpt-6.1-sol/high`、never/full：源、pure、事务 seam 和消费者已实查，主要难点是版本化完整值与正常页面状态隔离，边界已冻结，默认档适用。Worker 实际启动配置及原 request/result 由 PM 核验；运行中不借 steer 改档。PM 独占 current/catalog、产品集成/独立亲验/唯一 PR 合并、Worker accepted/archive 与必要资源回收；Supervisor 不越级管理 Worker。不使用辅助 agent。

Worker 先沿 `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` → `docs/core/DELIVERY.md` → 本任务文件作为 Worker route；所需 PM15 current 作为选定上下文读取。本人完整读取适用正文、直接 provider/consumer 与 Reference，不能把旧/上级回执当自己的阅读。首次 report 给 PM：真实非空 thread/turn/model/effort/never/full，自有 capi HOME/CODEX_HOME/auth 属主权限/socket、完整分页持久列表，assigned/detached HEAD，读到的冻结版本及实际集成提交、已交边界/剩余项/单写者/下一动作。消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`，RPC 用 `/work/xui/.local/role-mailbox/venv/bin/python`。

## 历史候选继承与保存身份

PM 本人已完整读固定末 stack 的六个实际源码及原五 PR/Issue，逐个 SHA256 与 `git show` 原对象一致；[继承登记](https://github.com/wcyws/xui/issues/1988#issuecomment-6081498170)已写回所有原项，**在新实现启动前**关闭旧重复 PR/Issue，均 closed/unmerged，原 heads 未删除：

| 原 PR / Issue | 保留 head |
|---|---|
| #227 / #226 | `018bdff31e0e65ad4e1e6b1471ebb1bdcbf4182d` |
| #229 / #228 | `44c77fe54a2ee031291bc4334ceaa76483ba3b5d` |
| #231 / #230 | `98f0ef773ba133eab3b7aec344ce6121c59521ba` |
| #233 / #232 | `46082ccd1bcfdf7a1d09ea6f46e8b86e74e89ae3` |
| #235 / #234 | `47ff23b6a00ccb0aa28057f95009170b7ad55881` |

承接 `internal/controller/templates/{doc.go,types.go}` 的五字段 entity，`internal/controller/store/templates/{repository.go,repository_test.go}` 的 CRUD/readback/时间/独立 payload/错误 cause 语义，`migrations/controller/templates/{migrations.go,migrations_test.go}` 的原 SQL。旧候选未接生产，不是 accepted 模板能力；不用旧模型，不机械 cherry-pick 旧全栈、通用反射防御或旧平台代码。文件、五 head/patch 与 hash 清单在 shared `legacy-stack/`；PM15-1988 为承接 owner，保留到新成果合并、继承证据和资源收口完成。

实际主线仅原 14 迁移、末 2014，没有模板注册；但 3006 已是公开旧候选身份。**原样注册 `3006/create_templates`，SQL 字节不变，不改变已应用身份，不新增另一张版本表**：

```sql
CREATE TABLE templates (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    payload    BLOB NOT NULL CHECK (length(payload) > 0),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
)
```

常量/原 SQL 字符串含首尾换行须取保全源码原值。正常 migrations 装配前向加入这一定义，同 DB 重开跳过已应用项，旧行/数据保留。持久 entity 为 `ID, Name string; Payload []byte; CreatedAt, UpdatedAt time.Time`，ID 主键唯一、名称不要求唯一。Create 由仓储记真实时间，Update 保 ID/created_at 并更新时间、readback；Get/List 克隆 opaque payload，List ID 升序、空实际 `[]`；不存在 NOT_FOUND，重复 ID CONFLICT，失败保原 cause。必要 GetTx/CreateTx/UpdateTx 使用 caller 的真实 tx，不另开事务；standalone Create/Update/Delete 沿原 WithTx 一次。

## 当前模板快照与 wire 冻结

配置只在原 payload BLOB 内，存一份当前独立快照：

```json
{
  "schema_version": "xui-outbound-template/v1",
  "type": "outbound",
  "version": 1,
  "source": {
    "node_id": "saved-source-node",
    "outbound_id": "saved-source-outbound",
    "draft_version": 7,
    "saved_at": "2026-10-09T00:00:00Z"
  },
  "outbound": "完整 drafts.OutboundConfig 对象，实际不是字符串"
}
```

`schema_version` 是模板载体版本，独立于 Draft 的 `xui-draft/v1`；`version` 当前模板 int64，Create=1，每次成功显式 Update=原 version+1；无历史列表、恢复、CAS、cache、同步或自动发布。`source.saved_at` 取所读保存 Draft 的 `UpdatedAt`，来源版本/时间与快照同一次 tx。模板 ID 沿现 repository/service 风格以 crypto/rand 16 字节 hex 生成一次，不生成业务身份、无 retry。Update 必须明确重新选择保存源；仅改名字也使用下列完整四字段请求，不让浏览器提交 payload/auth/final JSON。

完整 snapshot 用原 typed JSON 编解码，不投影为当前活跃 arm、不普通 JS JSON clone、不去掉 inactive VLESS/其他 arms、opaque RawMessage、最大 typed 整数、指针零值、数组顺序或上游认证。源已保存值已经过现 Draft decoder：例如 `TCPFastOpen any` 现 float64 规范化按该保存值保持，不新增 UseNumber 破坏现 validator，也不宣称恢复保存前数字词法。模板 schema/type/六协议在服务读写时明确校验；不能把旧任意 opaque payload 静默当本期模板，坏快照安全失败并保 cause，不做兼容兜底。

普通返回 `TemplateView` 仅以下白名单，绝不带完整 outbound/payload：

```json
{
  "id": "generated-template-id",
  "name": "explicit name",
  "type": "outbound",
  "schema_version": "xui-outbound-template/v1",
  "version": 1,
  "protocol": "http",
  "source": {"node_id":"saved-source-node","outbound_id":"saved-source-outbound","draft_version":7,"saved_at":"2026-10-09T00:00:00Z"},
  "created_at": "2026-10-09T00:01:00Z",
  "updated_at": "2026-10-09T00:01:00Z",
  "references": {"dependency_required":false,"dialer_proxy_required":false},
  "environment": [{"name":"Upstream address","value":"127.0.0.1"},{"name":"Upstream port","value":"32081"}]
}
```

环境 whitelist 沿原 Copy 页面：send_through、Sockopt.Interface；SOCKS5/HTTP 地址/端口；HY2 地址/端口/TLS ServerName/按序 certificateFile/keyFile；WG stored interface hint、按序 addresses/peer endpoint。只显示存在的命名字段，非敏感普通值保持实际；沿原 Copy 已有 `://` 或 `@?#` 字符的展示隐藏规则避免凭据型环境字符串进入普通响应。保 payload 实际原值，不探测/清除/部署文件或网络。无 username/password/Auth/secretKey/PSK/pin/opaque/任意 arm dump、无 secrets reveal API 或新通用 secret 框架。普通响应、错误和日志不打印配置。实例化成功返回原授权 Draft carrier，凭据仍由原目标编辑器处理；模板页面只展示成功摘要/目标链接，不渲染该 Draft dump。

六 API 复用 common envelope：成功 HTTP 200 `{ok:true,data:...,request_id}`，失败 `{ok:false,error:{code,message,...},request_id}`；API 参数无 TrimSpace/大小写/ID normalize，保原持久 ID。Create/Update 四字段均 required、non-null string，type 必须为 `outbound`，name/source IDs 非空；Instantiate 四字段均 required、non-null string，target/tag 非空，两引用可为空但服从源条件。沿原严格 pointer/raw-field map：缺字段/null/未知字段/错 type 值为 domain INVALID（wire INVALID_ARGUMENT），顶层 null 同 missing 为 INVALID_ARGUMENT，数组/标量或字段 JSON 类型不符/坏 JSON 为 API_BAD_JSON，common 单对象/1MiB 规则保持。bodyless 三路由不调 DecodeJSON，没有查询筛选参数，最小 `TemplateFilter{}`。

| Function / 路由 | 请求 | 成功 data |
|---|---|---|
| C02-F59 → C08-F01，POST `/api/v1/templates` | `{"type":"outbound","name":"HTTP snapshot","source_node_id":"source","source_outbound_id":"http-1"}` | 实际 TemplateView，version=1 |
| C02-F60 → C08-F02，PATCH `/api/v1/templates/{id}` | 同上完整四字段，显式重取所选保存源 | 实际新 TemplateView，version+1、created_at 保持 |
| C02-F61 → C08-F03，DELETE `/api/v1/templates/{id}` | 无 body | `{"template_id":"实际删除 ID"}`，只删定义 |
| C02-F63 → C08-F10，GET `/api/v1/templates` | 无 body | ID 升序 `TemplateView[]`，空 `[]` |
| C02-F64 → C08-F11，GET `/api/v1/templates/{id}` | 无 body | 实际当前 TemplateView |
| C02-F62 → C08-F04，POST `/api/v1/templates/{id}/instantiate` | `{"target_node_id":"target","tag":"new-http","dependency_outbound_id":"","dialer_proxy_outbound_id":""}` | `{"template_id":"id","template_version":1,"outbound_id":"outbound-N","draft":完整实际保存 Draft}` |

Template/source/target/所选引用缺失 NOT_FOUND；源/目标选择不唯一、原条件不符/unsupported type/protocol INVALID；新 tag/保留引用碰撞 CONFLICT。domain INVALID 在 wire 为 INVALID_ARGUMENT；沿 common 映射 HTTP 400/404/409/503/500 与原 request_id；数据库失败不得泄露秘密或假成功，返回零业务结果并保 cause。normal unavailable/mock 的六方法只返回原不可用结果，不提供 mock 成功或后台重试。

## 服务与原事务闭环

Create 一次 caller-owned WithTx：source `DraftRepository.GetTx` → 精确唯一 outbound/六协议 → 完整独立 payload（version1/source version/time）→ TemplateRepo.CreateTx/readback → safe TemplateView。缺保存源不调用 GetOrCreate、不初始化。

Update 一次同类 WithTx：TemplateRepo.GetTx/当前 schema/version → 所选 source.GetTx/唯一 outbound → 完整新 payload/version+1 → UpdateTx/readback → View。Create/Update 不改 source/target Draft。Get/List 读实际仓储并安全投影；Delete 沿仓储一次 WithTx 只删一行 definition，不访问或改实例。

Instantiate 一次现 WithTx：TemplateRepo.GetTx 读取**事务中实际当前 version** → target `DraftRepository.GetTx` → 以下集合/映射规则 → 原 `C13-F01 outbound.CreateOutbound` 深副本 → `drafts.NewPatchService(copyDraftTx{repo,tx}).PatchDraft` 仅完整 Outbounds 组 → 一次 Version+1/SaveTx/readback → actual Draft/new ID/template ID/version。模板不再读 source，源节点可与目标相同，不能沿旧跨节点 Copy 的 source!=target 校验误限模板。

- 新 ID 是首空闲 `outbound-N`，避开 target outbound IDs、每个 inbound.default_outbound_id、outbound.dependency_outbound_id，含 typed 悬空 ID。
- 新 tag 非空，避开 target outbound tags、每个 typed in/out Sockopt.DialerProxy，含悬空 tag。不解析 opaque 值、不自动 rename。
- snapshot dependency 非空时必须明确选 target 唯一 outbound ID；snapshot 空则请求必须空。snapshot Sockopt.DialerProxy 非空时另选 target 唯一 ID，取其唯一非空 tag；空则请求必须空。两字符串即使相同也不推断同对象，不克隆依赖、不改原其他引用。
- C13-F01 只覆盖新 ID/tag/dependency/dialer 四值，其余所有 typed/opaque/认证完整深副本；append 恰一个新出站，保 target 原 Outbounds 顺序和值及所有其他 Document groups、metadata、source、Client/Binding/A-B/history/applied/Task。
- 任何 mandatory 失败保 cause/零结果，WithTx rollback；没有第二 tx/DB、嵌套 tx、cache、CAS、补保存、重试或后台 consumer。失败不能宣称撤销了此前独立 GET Draft 的初始化。
- 不注入默认 Freedom、不自动改 route/排序/其他坏配置、不自动 Push。原 Normalize 可能按 tag 排序改变隐式默认出口；页面提示使用原工作区明确目标 inbound.default_outbound_id 再 Save/Compile。

BuildController 同一个 caller-owned DB、原 transactor、DraftRepo、新 TemplateRepo/Service 与真实六 handler 接线，正常 migrations + embedded SPA。原 copy/provider/renderer 文件不修改，`copyDraftTx`、`uniqueCopyOutbound` 及已有 pure seam 可直接消费，不重构抽象层或旧资源生命周期。

## 正常 Templates 页面与状态

真实 ApiClient 的 Node list、saved Draft GET、六 template 方法；从真实 Node 选择 source/target，再选保存 outbound/当前模板。没有假数据或未交类型选项。明确 Create、Update current version、Delete definition（确认）、Instantiate and save one outbound 四动作；列表/查看显示实际元数据、版本、来源与安全环境。Update/Delete 明说旧实例独立；Instantiate 成功只显示已保存 ID/version 和原目标 `/nodes/{id}/xray` 链接，不自动跳转/Push/覆盖其他工作区 local。

原 `GET /nodes/{id}/draft` 是 C10-F01 先 F21 GetOrCreate 持久化 version1 空 Draft，再独立 F08 身份读取；后者失败不回滚前者。source/target selector 若用该 GET，页面独立披露“读取可初始化空保存 Draft”，区分该 read 与模板 create/update/instantiate（这些用 GetTx、缺行失败）。source snapshot、当前 template、浏览器 local、target saved、Compile 和 run 分开。

切换 source Node/outbound、target、template、API/client、Reload、Cancel 或新编辑使旧 pending choice/error/result 失效，按现 request-token/generation 忽略迟到响应；不要只 disable 部分控件却让旧响应污染新选择。请求失败保输入/原 code/request_id，用户可明确再提交；无自动 retry/polling/fallback。target dependency/dialer 必须从实际 saved target rows 选择，各自独立。新 template 普通预览默认隐藏秘密，无 JSON dump 或“配置测试成功”暗示。

## 必须实读的产品、合同、provider/consumer 与 Reference

PM 已读原 assignment 四件、唯一 startup/current 正文，产品 definitions/P0/身份/保存应用/非目标、ARCHITECTURE 总体/单生成/依赖方向；Worker 本人按此实际取版：`docs/core/PRODUCT.md`、`ARCHITECTURE.md`、`REFERENCES.md`、`docs/catalog/README.md`、`API_COMMANDS.md` Draft/六 template 行与正文、下列全部适用 FUNCTION_CONTRACTS/CSV/edges，PM15 README/PLAN/REFERENCE_NOTES 与 [原 #1965 完整合同](cross-node-outbound-copy.md)、PM16 [Draft 工作区](../../PM16/workers/draft-workspace-ui.md)及页面 current。Worker 只取自身动作适用的 GITHUB/WORKFLOW；创建、Zcode 调度与 PM 管理职责由 PM 承担，Worker 不读、不管理、不等待 Zcode。修改前和交付时读完整适用正文/直接引用，不以目录 scan 或摘要代替；未变 accepted 证明按固定版本复用。

实际代码：templates/copy_outbound.go 与 copy_inbound.go 的 TxRunner/DraftRepository/copyDraftTx；drafts/patch.go、get.go、document.go/types.go、preview.go/frozen_compilation.go；store/drafts GetTx/SaveTx/decoder；store/core transactor/migrate；app/controller/migrations、httpapi/router/common/errors/原 copy handler；C13 outbound/create.go 及其完整 clone providers（advanced_clone、vless transport/security/finalmask、wireguard peers、hysteria_masquerade/xhttp_fields）；web ApiClient/restApiClient/types lossless 路径、CrossNodeOutboundCopyEditor、XrayPage 与选定协议原编辑器。读取采用函数及直接 provider/consumer；不重跑其未变旧网络矩阵。

共享 Reference 只读、固定 HEAD（在 reference_manifest 定位实际 checkout）：

| Reference | 本人适用函数/直接源 | 采用与拒绝 |
|---|---|---|
| remnawave/backend `b22970cc88481a7e278b5767721672a18f8b2ada` | config-profile.service.ts get/list/create/update；config-profile.repository.ts 对应 CRUD/converter、config-profile.entity.ts；prisma/schema.prisma ConfigProfiles/Users/UserTraffic | 配置定义/身份关联分开与真实持久查询；拒绝最终 JSON 源、商业 squad/cache、实时 profile 引用、排序/rename、startAllNodesByProfile 自动应用 |
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | frontend/src/pages/xray/outbounds/OutboundsTab.tsx 175–285 及实际使用的 selection provider | 明确 target tag 候选、append/原 edit；拒绝 JSON.parse/stringify clone、rename/delete 联动、首出站重排/订阅/自动应用 |
| Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | infra/conf/xray.go OutboundDetourConfig/Build；proxyman/outbound AddHandler/default；dispatcher 显式 tag 路由；transport/internet dialer 的 dialerProxy tag | 沿原 renderer 区分 ID 与 tag/显式与隐式默认，不改 Core、renderer 或既有依赖/dialer 校验 |

旧 #1965 pure/集合引用/原 Patch/原控件路径、#1978/#1980/#1982/#1984/#1986 的已交导出保持其原有效消费/CA/隔离范围，不重新验收/唤醒 accepted。完整内部 VLESS、Relay、入站/整个节点模板、NodeClone、默认 Freedom 集合、Profile、订阅刷新等未交，不借本结果改成完成。

## 精确单写 allowlist

Worker 的 33 个**最大路径**如下，只修改实际必要文件；唯一任务 doc 在 PM 冻结提交后交 Worker 写实际实读、命令、结果/限制，不并写 current。没有整目录授权：

```text
internal/controller/templates/types.go
internal/controller/templates/doc.go
internal/controller/templates/service.go
internal/controller/templates/service_test.go
internal/controller/templates/instantiate.go
internal/controller/templates/instantiate_test.go
internal/controller/store/templates/repository.go
internal/controller/store/templates/repository_test.go
migrations/controller/templates/migrations.go
migrations/controller/templates/migrations_test.go
internal/controller/httpapi/templates/templates.go
internal/controller/httpapi/templates/templates_test.go
internal/controller/httpapi/router.go
internal/controller/httpapi/router_test.go
internal/controller/app/controller.go
internal/controller/app/controller_test.go
internal/controller/app/migrations.go
internal/controller/app/migrations_test.go
internal/controller/app/outbound_template_integration_test.go
web/src/api/types.ts
web/src/api/ApiClient.ts
web/src/api/restApiClient.ts
web/src/api/unavailableApiClient.ts
web/src/api/mockApiClient.ts
web/src/api/templates.test.ts
web/src/pages/TemplatesPage.tsx
web/src/pages/TemplatesPage.test.tsx
web/src/pages/index.ts
web/src/App.tsx
web/src/styles.css
tools/outbound-templates-proof/prepare.go
tools/outbound-templates-proof/run.mjs
docs/pm/PM15/workers/outbound-templates.md
```

PM 的 15 个 current/catalog 单写路径：

```text
docs/pm/PM15/README.md
docs/pm/PM15/PLAN.md
docs/pm/PM15/REFERENCE_NOTES.md
docs/pm/PM16/README.md
docs/pm/PM16/WEB.md
docs/pm/PM17/README.md
docs/pm/PM05/README.md
docs/pm/PM00/README.md
docs/core/STATUS.md
docs/core/ARCHITECTURE.md
docs/core/DELIVERY_STAGES.md
docs/catalog/API_COMMANDS.md
docs/catalog/active_function_ownership.csv
docs/catalog/FUNCTION_CONTRACTS.md
docs/catalog/active_call_edges.csv
```

catalog 534 行、永久 owner/points/IDs 不变。C01-F40..44、C08-F01..04/F10/F11、C02-F59..64、C29-F09 仅 name/input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract；C00-F03/F04、C02-F01 仅 input/output/test/paths/active_worker_task/responsibility/state_contract 的迁移/注入/六路由事实，不伪写 constructor 业务 Calls。C01-F02/C01-F21 only called_by_or_actor 增真实写/读 caller；C13-F01 only called_by_or_actor/state_contract/responsibility 加 F04 集合 caller，pure 六类行为不变；C10-F01/C09-F08 only called_by_or_actor 去掉 planned 旧模板直调；C10-F02 only state_contract/test/active_worker_task 的原 Patch 消费，已有 F04 caller 保持；C02-F02 only called_by_or_actor 去掉 bodyless F61/F63/F64；C02-F08/C02-F17 only called_by_or_actor 增真实 F09。明确镜像例外：C10-F01 responsibility/output/state_contract/debug_event/test、C02-F17 output/state_contract 将原 MD 完整正文逐字对齐 CSV，其余不变。

edges 只本能力实际边：保六 API→domain、domain→repo、F04→C10-F02/C01-F41；F01 从 C10-F01 改 C01-F21/C01-F02；F02 加 C01-F21/C01-F41/C01-F02；F04 加 C01-F21/C01-F02/C13-F01，去 C09-F08；repo F40/F42/F44 加 C01-F02；C29-F09 加六 API/C02-F08/C02-F17；去 bodyless F61/F63/F64→C02-F02。CSV/MD 同文，其他 cells/edges 不动。Worker 给 PM 精确实现事实，PM本人对照 full body 更新，不能将未经接线的 planned 调用称生产。

## Worker 可运行材料与 PM 独立新输入亲验

Worker 提供两个最小 tracked 入口 `tools/outbound-templates-proof/{prepare.go,run.mjs}`，沿现 normal Controller/SQLite/嵌入 SPA/browser 模式；不新增通用实验室或 package/config 框架。`prepare.go` 只预备新 DB/原 14 迁移前向/新 key、真实 source/target 六 typed 保存值和明确非零其他状态；**不预造模板/实例或用直接 SQL 代替模板 API**。`run.mjs` 使用正常 `web/build-production.sh` 的二进制与 embedded SPA，接受 caller 私有输入/run dir，操控真实 Templates 与原 Xray 页，产原 HTTP/数据库/浏览器断言证据，finally 退出自己的 controller/browser。依赖/runtime/input 全在各自 assigned `.local/outbound-templates/`。参数必须允许 PM 自己新 literal 值、DB/key、端口和 output，不能把 Worker run/output 当唯一 oracle。

最小代码验证：真实 repo→payload→service/HTTP/root/SQLite 六类完整 typed roundtrip（含原上游认证、inactive arms/opaque/max typed 整数/零值/顺序）；一次 Update 新版本/旧实例不变、新实例消费当前版本；Delete 定义不改旧实例；旧14迁移 DB 正常前向与重开；明确引用/tag 保留集合与一次真实 SQL SaveTx 失败 cause/零结果/rollback；REST lossless/unknown envelope 及页面迟到响应隔离。不要写镜像实现测试，provider 未变不重跑 accepted 全矩阵。

PM 独立输入在本人 `.local/outbound-templates/pm-p2/input.json`（私有0600），选择新 source/target IDs、template name/tag、上游认证和 endpoint、新版本值与原表单 local 编辑值，均不同于 Worker；runner 交付时记录确切 input schema/命令，PM本人读 runner 与固定 diff 后填自己的值/预期。六类保真用必要真实集成断言；正常浏览器代表取 HTTP 或 HY2，足够证明下列完整生产链，不要求旧六协议网络矩阵：

1. 正常页面 source saved → Create v1/List/Get；snapshot 不泄露秘密且保原保存值。原 source 控件另改/Save 后，v1 template 不跟随；模板命令仅 templates 表，source Save 独立只改 source Draft。
2. 明确 Instantiate 到已有 target，template/current version、新 outbound ID 与实际保存 Draft；快照认证/完整值保持，目标原其他组/对象/序/metadata/typed dangling 引用保持，仅目标 Outbounds/version/time 改。原目标控件独立改/Save；Unsaved local 不进入 template/Compile。
3. 显式 Update 从新 source saved 产生 v2，旧实例完全不改；新实例消费事务中实际 v2。Delete 定义后旧实例仍在，Get template NOT_FOUND，目标不改。
4. 同 DB/key 新 Controller + 新 browser，原控件真实回读保存值/认证仍原值（模板预览隐藏）；原 Compile 与一个显式 inbound route 指向新实例。Compile/read 零业务写，保存/Compile/运行状态分开，无 Push/SSH 部署调用。
5. 一个关键 SQL 保存失败：真实 target SaveTx 中 fail，正常 command 500/原 cause 可断言且无部分 target/template 变化；页面保输入/code/request_id。独立之前 GET 初始化若有，应另记，不混入该 tx rollback。

数据库按 meaningful stage 比较：模板 Create/Update/Delete 只相关 templates 行；实例化只有 target Draft document/version/updated_at；原 form Save 只有相应 Draft；其他 Client/Binding/A-B/history/applied/Task 及原元数据保持。正常启动 polling 若独立观察失败/写 snapshot，单独披露，不能归模板写或造禁用生产机制。固定 key 内容不输出。Worker 交真实退出码、fixed commit、source/input/expected/assertion 路径和命令，PM 用自己的新输入亲跑；材料遗漏交原未 accepted Worker 补。

推荐一次相关 Go packages、HTTP/root integration、REST/page、新 TypeScript、normal SPA build；实际可运行 test 命令在 Worker 结果补齐。不改 package.json/lock 或跑无关旧网络矩阵。检查通过后仅新修改/失败/未解 concern 才扩大或复跑。PM current/catalog-only 变化不重跑产品。

## 检查点、完成与保全

PM 提交本完整冻结及必要 current、推送唯一分支，再从该精确 commit 分配 detached Worker，原 request/result 保存，实际取版/完整阅读/集成回执核后沿原链 report 能力冻结。普通 DTO/版本存储/技术已在原授权内自主冻结，不等待新审批。Worker 首次真实集成证据 report checkpoint；PM独立亲验后 report 能力检查点/差异与下一动作给 Supervisor。Zcode PM 职责在自然规划/收口核价值/依赖：本题共享 DTO/schema/tx/页面闭环在同关键链，不另拆旁包、不等 #292 或制造队列；旧候选在本题承接。

正常实现无独立工作则自然结束 turn 等事件；不得 polling/保活或以无关工作填等待。Worker 完整交付后自然 final，PM收材料/本人验证/必要返修仍归原 Worker。整个六类能力、全部适用文档、唯一产品 PR/Issue、旧候选继承/heads、Worker 自然终态/accepted/archive、必要证据 source→stable role-resources destination/hash 与干净 Worker worktree/资源回收闭合才 report delivered 并立即自然 final。精确 lifecycle/merge/resource 尾项落 #1988/消息箱，不预写未来终态或另开文档 PR；PM 自身 clean assigned/唯一 branch 和原证据留 Supervisor。

STATUS `协作与保全` 段原字节、#1498、c002、PM17 refs/old-stack.bundle、role-probe/共享 .local/历史 native/指定 heads 不动。历史 `f08-recover-relay-timeout-1`、`sup-inbound-20260928-pm10-sync` 两 accepted 未确认不 reconcile/重发；paused Worker 不调查/唤醒。旧候选资源处理只本五 heads 与本题必要保全。业务源码/fallback/历史兼容删除未授权；模板定义 DELETE 是明确产品操作，不能延伸成业务源删除权限。scope 外必要路径给 PM精确事实沿 Supervisor 窄扩，不自开整个目录。

## Worker 实际取版、实现与可运行结果

Worker 已完成整个六类产品、正常页面和可运行入口，尚未由 PM accepted。产品固定提交 `69364ba60b369b1f661619aad36fcf0a05110f03`（28 个实际产品文件）；结果正文 `1b7d1d0af4aef898a50f019f4f6a9270c7332d60` 与产品已由 PM 集成并完成独立新输入亲验，事实见下；PM 继续负责 current/catalog 和产品/Role/资源收口。

### 本人取版与安全配置

本人是唯一 `WORKER-PM15-1988`，直属 `PM15-1988`，assigned `/work/xui/.worktrees/worker-pm15-outbound-templates-1988`；始终 detached，不创建第二 branch/PR/Issue、不使用辅助 agent。原冻结 `af4b30c48d3560972665b4c0983d9a5cd37eee49`，首核 PM 集成 HEAD 同此版本。完整读 shared 四件、上述唯一 Worker route/冻结正文、适用 PRODUCT/ARCHITECTURE/catalog 双镜像/edges、直接 provider/consumer 与固定 Reference 后实现。

首 turn 与交付前实际 live 均是 thread `01a120cc-d187-7b30-9d7b-ca627cd0fa11` / turn `01a120cc-d25c-7552-a89d-aa80bb90b507`，`gpt-6.1-sol/high`；原 turn_context 明确 approval `never` / sandbox `danger-full-access`。uid 1002 capi，自有 HOME `/home/capi` 0750、CODEX_HOME `/home/capi/.codex` 0770、auth.json 0600、自有 app-server-control socket 0600，属主 capi；未输出或复制认证内容。assigned 过滤的完整持久 thread 分页已落盘，`nextCursor=null`，非空原 thread/turn；不是空新会话或来源推断。

已处理 route 指令 `pm15-1988-worker-route-001`，任务原位修正提交 `1a5b591e26954bf3185febac64f44628c9831f81`；PM 已集成为 `eea3e87233927de596120cf5ee9087c3289b67a5`。随后 fetch origin、完整实读本题 PM 文档提交 `a2e862382dcc4fbf307d9317634d83b5e0212415` 的正文/相关引用，按 `pm15-1988-doc-sync-001` 唯一机械接收授权 cherry-pick 为 `e91a0138c10491a26919003e6ed1bdc4bdee1666`，无冲突，保自己的 route 修正；两指令均 handled 并给 PM status。Worker 不编辑 current/catalog。534 行/owner/永久 IDs 保持，两镜像适用正文与 edges 已核；表格空 Calls 的 `—` 与 CSV 空字段表示差异按原约定记录，未改永久归属。

安全配置、实读 bytes/SHA256、实际 Reference commit/采用拒绝、catalog 取版和 live 证据在 assigned `.local/outbound-templates/{safe-config.json,turn-config.json,read-hashes.json,reference-receipt.json,catalog-receipt.json,runtime-delivery.json}`；shared preservation 完整解析并按 exact 相同对象去重的本人实读副本为 `preservation-complete-deduplicated.json`，不替代 shared 原件。Reference 三个实际 HEAD 与上表一致：remnawave 持久定义/身份分离、3x-ui 明确选择/append/原 edit、Xray-core ID/tag/route/dialer 语义采用；自动应用、商业/cache、浏览器 JSON clone/联动重排、改 Core/renderer 均拒绝。旧 stack 选择性适配 entity/opaque CRUD/错误 cause/SQL，未 cherry-pick 旧平台。3006 实际 SQL 字节 SHA256 为 `b4cb7f0f4c62ea19b3b9d57b1277b0d1247c5f0c73c1e8880b94e3a30b96d85b`，与固定原源码一致。

首次真实能力证据已向 PM `report checkpoint`（消息 1031）：正常 Controller/SQLite 六类 typed roundtrip、同 tx 原 SaveTx SQL 失败 cause/零结果/rollback、缺源不初始化及 root 接线；当时剩余浏览器/材料，未提前称整个产品已交。

### 最终真实方法、DTO 与消费边

- `store/templates.Repository`：`Create/Update/Delete/Get/List` 及必要 `GetTx/CreateTx/UpdateTx`，原五字段 opaque entity；3006 原身份由 `app.RunControllerMigrations` 正常加入，旧14→3006 前向和同库重开 skip，有旧 credential 非空原行保持断言。
- `templates.Service`：`CreateTemplate/UpdateTemplate/DeleteTemplate/GetTemplate/ListTemplates/InstantiateTemplate`；完整 `OutboundSnapshot` 只在原 payload，普通 `TemplateView` 白名单；`TemplateInput/InstantiateInput/DeleteReport/InstantiateResult` 的 wire 与本冻结表一致。
- `httpapi/templates.Handler.Handle/ServeHTTP` + `BuildRouter` 六真实路由（总45→51），同一 `BuildController` 的 DB/原 transactor/DraftRepo/TemplateRepo/Service。bodyless List/Get/Delete 不 DecodeJSON；其余四字段严格，domain/writer 原 cause 保留。
- Create/Update 真实边分别源 `DraftRepository.GetTx` + template `CreateTx` / 当前 `GetTx` 后源 `GetTx` + `UpdateTx`；均一 `C01-F02 WithTx`，没有 source GetOrCreate。Instantiate 当前 template `GetTx` → target `GetTx` → 两引用独立明确 target 映射/保留 ID/tag 集合 → 原 `outbound.CreateOutbound`（C13-F01）→ 原 `copyDraftTx`/`PatchDraft`（C10-F02）→ 同 tx SaveTx 一次 Version+1，只 append Outbounds。Get/List 实读，Delete 仅定义。
- `ApiClient/restApiClient` 同名六方法，沿原 lossless parse/stringify/envelope；unavailable/mock 诚实 unavailable。`TemplatesPage` 使用真实 Node list/Draft GET 与六方法；App `/templates` 实际接入，成功链接原 `XrayPage`，消费原 `OutboundProxyEditor`、`InboundBasicEditor` 的 local/Save/Compile，不改原 provider/renderer。

精确服务 Go 签名取固定 `service.go/instantiate.go`，如下（参数名 `id` 即 templateID）：

```go
func (s *Service) CreateTemplate(ctx context.Context, input TemplateInput) (TemplateView, error)
func (s *Service) UpdateTemplate(ctx context.Context, id string, input TemplateInput) (TemplateView, error)
func (s *Service) DeleteTemplate(ctx context.Context, id string) (DeleteReport, error)
func (s *Service) ListTemplates(ctx context.Context) ([]TemplateView, error)
func (s *Service) GetTemplate(ctx context.Context, id string) (TemplateView, error)
func (s *Service) InstantiateTemplate(ctx context.Context, id string, input InstantiateInput) (InstantiateResult, error)
```

`ListTemplates(ctx)` 无 filter 参数，内部仍调用 repo `List(ctx, TemplateFilter{})`；`InstantiateTemplate(ctx, templateID, input)` 的 `TargetNodeID` 位于 `InstantiateInput` 内，不另传 target 参数。DTO 原定义 `type InstantiateInput struct{ TargetNodeID, Tag, DependencyOutboundID, DialerProxyOutboundID string }` 保持。PM 单写 current/catalog 对齐实际签名，Worker 不编辑这些路径。

### 最小 checks 与 fixed 输入证明

相关 checks 全部退出 0：下面六 Go packages（包括正常 root 六类 complete typed/API/保存失败/引用/缺源/旧实例保持及迁移旧行保留）、REST/page 状态测试、TypeScript、正常 production SPA/build。日志为 assigned `.local/outbound-templates/{checks-final.log,ui-final.log,typecheck-final.log,build-fixed.log,proof-fixed.log}`。Go 六类真实集成逐字段比较原保存载体，覆盖 inactive VLESS/其他 arms、RawMessage uint64 最大整数、XMUX/XHTTP int64 最大整数、Mux int16 两端、指针零、数组顺序、Sockopt any 规范化值、HY2/TLS/masquerade、WG peer/reserved/PSK 和 SOCKS5/HTTP 上游认证；不是仅 API stub 成功。未重跑未变 accepted 网络矩阵。

```sh
PATH=/usr/local/go/bin:$PATH go test ./internal/controller/app ./internal/controller/httpapi ./internal/controller/templates ./internal/controller/store/templates ./internal/controller/httpapi/templates ./migrations/controller/templates
node tools/outbound-templates-proof/run.mjs test
npm --prefix web run typecheck
node tools/outbound-templates-proof/run.mjs build
node tools/outbound-templates-proof/run.mjs proof --input .local/outbound-templates/worker-fixed/input.json --run-dir .local/outbound-templates/worker-fixed/run --db .local/outbound-templates/worker-fixed/controller.sqlite3 --key .local/outbound-templates/worker-fixed/codec.key --port 32807
```

最后两命令在产品固定提交后实际执行，均退出 0；本结果正文变化无需重跑产品。fixed 输入 SHA256 `40627667641d8455c678099832bdf9fde91badccd901f4ca30aeaea55ea7bb50`；正常 embedded SPA binary SHA256 `bdfb46931b200ecef1b81bf11d17dbb162449abddc147df08bf05eadda031cd7`。代表为 HTTP，上游 port_v1=32195 / port_v2=32295 / 原 target local Save=32395 / unsaved local=32495；随机生产模板 ID `720263c0e58632179b66a1a4d2e965d2`，原首空闲 IDs `outbound-1`、`outbound-2`。真实全 CRUD/v1 source 不跟随/v2 old instance 不变/DELETE 实例保持；SQL target SaveTx trigger失败500、原原因保留/零结果在 Go、browser 输入/code/request_id 保持/all tables rollback；原控件独立 Save、新 Controller+新 browser 同 DB/key Compile、`target-inbound` 显式指向 v2 tag、unsaved 排除/no Push 均有断言。

原材料在 `worker-fixed/run/`：`input.json`、`expected.json`（原 fixture 数据，不用新模板 helper 产生 oracle）、`00-prepared.db.json` 至 `10-reopened-compiled.db.json`、`http.json`（含实际方法/路径）、`compiled.json`、`proof.json`、`last-page.png`、两次正常 Controller 日志。输入/DB/key/原响应含仅本次测试认证，留私有，不把 key 内容贴到报告。`proof.json` 摘要不代替可执行源码或 PM 自己亲跑。

### PM 独立新 literal 的参数与命令

两个 tracked 入口：`tools/outbound-templates-proof/prepare.go`（SHA256 `45950213d34fba038df80655f50c00415279f75fad47fab67c17d9686c880f06`）和 `run.mjs`（`30da83034a0a478c8759b1867bfdff3db5d83ac7b4230ee35dc140e96b311869`）。在 PM assigned checkout 执行，路径由该文件的实际 repo 根解析；一切输入/DB/key/run-dir/依赖/cache 位于该 checkout 自己 `.local/outbound-templates/`。需要 Node/npm、Go（默认 `/usr/local/go/bin/go`）及可运行 Chrome（默认 `/usr/bin/google-chrome`），本次实际 Node26.8.2/Go1.25.0/Chrome154.0.8037.97。`deps` 从既有 package/lock 私有 npm ci，playwright1.56.1 仅私有安装；不修改产品 package/lock。`build` 调用原 `web/build-production.sh`，私有 npm wrapper 仅把其 ci 的安装 prefix 放私有 deps/web，web/node_modules 链接该目录，原 build/typecheck/staging/embed/main 不变。Go temp/module/build cache 与 npm cache 均私有。

PM 新建自己的 0600 `pm-p2/input.json`，完整19字段如下；所有字符串填非空新 literal，source/target 不同，tag_v1/tag_v2 不同，IDs 使用普通字母数字和连字符方便 browser 路径识别，认证/名称/哨兵与 Worker 不同。选择真实格式的新 UUID、32-byte base64 WG key（仅 fixture）与 HTTP endpoint；六整数端口1..65535，前四不同，`--port` 另选空闲1025..65535。模板/实例严禁预造；不要复用 Worker DB/key/output。

| 字段 | 类型 / 用途 |
|---|---|
| source_id, target_id, client_id | string；原保存 source/target/Client fixture 身份 |
| template_name, tag_v1, tag_v2 | string；生产 API 创建名称、两次明确实例 tag |
| address, port_v1, port_v2 | string, integer, integer；原保存 HTTP/SOCKS/HY2 endpoint 和更新前后值 |
| local_port, unsaved_port | integer；原表单真实 Save 值与仅 local、不应 Compile 的值 |
| username, password | string；原 HTTP/SOCKS 上游认证，逐值断言 |
| vless_uuid, hy2_auth, wg_key | string；原 Client 身份及 HY2/WG typed fixture |
| sentinel | string；非零 UI/credential/history/Task/ledger 原状态 |
| inbound_port, api_port | integer；原 target inbound/API fixture |

```sh
node tools/outbound-templates-proof/run.mjs deps
node tools/outbound-templates-proof/run.mjs test
npm --prefix web run typecheck
node tools/outbound-templates-proof/run.mjs build
node tools/outbound-templates-proof/run.mjs proof --input .local/outbound-templates/pm-p2/input.json --run-dir .local/outbound-templates/pm-p2/run --db .local/outbound-templates/pm-p2/controller.sqlite3 --key .local/outbound-templates/pm-p2/codec.key --port 32811
```

`pm-p2/` 先存在用于写 input，`run/`、DB/key 必须不存在；可加 `--go /实际/go --chrome /实际/chrome --binary /正常构建/controller`。runner 自己 finally 关 browser/Controller，不结束他人进程。`prepare.go -mode prepare|snapshot|fail-on|fail-off -input ... -db ... -key ... -output ...` 为 runner 的有限模式；仅原 fixtures/完整 table 读取和关键 SaveTx SQL trigger，生产模板/实例完全经正常页面 API。准备非零 Client/Binding、历史 revision/applied、A=987654321/B=123456789、contribution uplink123/downlink456、success Task，作为保持哨兵，非模板自动副作用。

固定产品断言独立取原 DB 保存 source 的 `source-http` 全载体，加仅四个明确覆盖值比较新 instance；保存/source version/update/delete/route/new-process Compile 以 PM 输入及逐阶段 all SQLite tables 实际值比较。Create/Update/Delete 只 templates；instantiate 仅 target Draft/version/time；原 source/target Save 仅对应 Draft；其余 rows、metadata、source、identity、账本/history/applied/Task 不变，不排除 node_snapshots。Compile 原输出明确断言 v2 endpoint、原认证、显式 route 与 unsaved 值未进入，不靠 Worker PASS 或新模板 helper 复制预期。

### PM 独立 p2 亲验实际结果与本次读取回执

PM 已完整读固定产品 `69364ba60b369b1f661619aad36fcf0a05110f03` / 结果 `1b7d1d0af4aef898a50f019f4f6a9270c7332d60`，分别集成为 `e3dbe95bfc54ec70880537efa8cc34c6d4fb3acb` / `15c7d4e612207df97329b5a5d112a360c532f3bb`，由 PM 本人用19字段全部异于 Worker 的新 literal p2、私有新 DB/key/端口/run-dir 运行正常 Controller/SQLite/embedded SPA，退出 0。Go 六包、REST/page、build 后串行 TypeScript、normal production build 全部 0；原产品无返修项。此项是 PM 亲跑事实，Worker 本次只实际读取其直接证据摘要，没有亲跑或重跑 PM 输入。

PM evidence 根为 `/work/xui/.worktrees/pm15-outbound-templates-1988/.local/outbound-templates/pm-p2/`：`pm-capability-evidence.json` 与 `run/{expected.json,http.json,00-prepared.db.json..10-reopened-compiled.db.json,compiled.json,proof.json,last-page.png}`。摘要实读 bytes=1963、SHA256=`74203bd9a5496214de0e960ed1c0c018f3d70efa8afe0a74b5474e8b1b23838d`，`checked_at=2026-10-09T13:54:47.490612+00:00`，`fixed_integrated_head=15c7d4e612207df97329b5a5d112a360c532f3bb`。PM input SHA256=`9072439a2a97a19fa1eee9ba58f25dd3cee5aaf4aa2f306fdf51cf419848a6b1`，normal embedded binary SHA256=`d7a656f19b16bbd90de288afa175a26970f705cb21fdfeec6f465d28745c87a9`，实际 template=`c135474d6ef9ae68a2727eeb2ff81612`，新 `outbound-1` / `outbound-2`。

原意图映射 tracked19字段及原 fixture `source-http`：`port_v1=32621`、source V2 `port_v2=32622`、target 原 local Save `local_port=32623`、仅 local `unsaved_port=32624`；source V2 与 target local 仅分别改 port，原认证沿两份 snapshot 保值。秘密、私有 input/key、原 payload 不贴正文。

PM 实核全部15 SQLite tables（含 node_snapshots）逐阶段比较、独立原 saved carrier equal、完整 typed/原认证保留、Update/Delete 仅当前定义变化、SQL500 zero data/rollback、原 Save、新 Controller+browser 同 DB/key Compile 和明确 route、unsaved 排除，以及非零 identity/Binding/A-B/history/applied/Task 保持。正常 polling 是 `SSH_AUTH ssh: no key found` 在网络前失败，node_snapshots 仍纳入比较；无 Core 执行/部署/accepted 网络重验，与原证明边界一致。

`pm15-1988-final-doc-001` 本次只授权该任务文件收口：Worker 完整重读实际 HEAD `1b7d1d0af4aef898a50f019f4f6a9270c7332d60` 的本任务正文、固定服务签名/DTO，以及上述 capability-evidence 全摘要，原位补此结果、task-only 提交交回。原 thread 最新已自然完成 turn 为 `01a120cc-d25c-7552-a89d-aa80bb90b507`（completed/error=null）；本次原 thread 续跑 turn `01a120f4-fe4b-7303-aa7b-7b8325c2cd49` 读取时 inProgress/error=null，`gpt-6.1-sol/high`，不预写本次尚未发生的 completed。当前仍未 PM accepted；产品 PR/merge、Worker accepted/archive 与证据/旧候选资源收口仍由 PM 负责。

### 证明边界与剩余单写者

正常 polling 未禁用：原 fixture 用原加密 codec 的不可解析 SSH private-key 数据，真实 polling 在认证解析处失败、尚未网络连接，本次 all-table 比较无 snapshot 写；这仅让本题可控保存/Compile 证明免于环境网络变动，不宣称观察成功或模板运行成功。不执行 Core、部署文件或旧六协议网络矩阵。source/template/浏览器 local/保存/Compile/run 分别明确；`GET Draft` 独立初始化与后续 F08 失败不回滚的原边界已在页上披露，Create/Update/Instantiate 缺保存行用 GetTx 失败，不借此声称撤销独立 GET 初始化。

无 scope 外必要写路径、无业务源码/fallback/兼容删除；仅撤换原 Templates 占位页面接入点，授权 DELETE 仅定义。指定保全、两个 accepted 未确认流水与 paused Workers 未操作。Worker 补齐本次交付正文后自然 final；PM 已独立亲跑新 p2，继续单写 current/catalog，并负责唯一产品 PR/Issue 接受/合并/归档及证据/旧候选资源收口。普通技术没有待审批项，本结果不自行验收或预写 PM 终态。
