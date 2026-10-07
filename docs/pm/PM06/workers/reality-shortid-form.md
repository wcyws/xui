# 既有 REALITY 表单显式追加中心 ShortID — #1896

合同 v1，原产品基线 `12e3355ad6ec6ffb7df050f274f90dd63d745202`。integrating PM `PM06-1896` 直属稳定 `SUPERVISOR`；唯一 Worker `WORKER-PM06-1896` 直属本 PM。正式 [Issue #1896](https://github.com/wcyws/xui/issues/1896) / [tracking #298](https://github.com/wcyws/xui/issues/298)，原授权只读 `/work/xui/.local/supervisor-reality-shortid-20261007/assignment.md`。

PM assigned `/work/xui/.worktrees/pm06-reality-shortid-form-1896`，唯一产品 branch `codex/pm06-reality-shortid-form-1896` / 一个 PR；Worker assigned `/work/xui/.worktrees/worker-pm06-reality-shortid-form-1896`，从含本合同的冻结提交分配 detached 树并返回连续 commits，不另建 branch/PR。冻结提交和真实创建/配置/启动回执在 PM 自有 `.local/pm06-reality-shortid/worker-created.json` 与 #1896。Worker 初始 `gpt-6.1-sol/high`、never/full：复用已交 provider、薄 HTTP 和既有请求生命周期，不涉及新算法或部署，有界实现及最小生产浏览器材料适用默认。PM 实际 `gpt-6.1-sol/max`；root 自有 HOME=/root、CODEX_HOME=/root/.codex、原服务认证。无辅助 agent，不运行旧账号模型、不复制认证。

## 可验收结果与来源

显式操作生成一个中心随机 ShortID，加入当前有效 VLESS/REALITY 表单的服务端 ShortIDs 编辑；保已有项、客户端 ShortID 和全部其他编辑。沿原 Submit/local → Save → 同一真实 SQLite 的进程及新页面重开 → Compile，保存和最终服务端 JSON 含该值及原列表。完整产品/必要文档、PM 独立亲验、唯一 PR 合并及 Worker/Git/本题资源收口为自然结束点；无本题未完成债，不追加独立目标。

启动按 [docs/README](../../../README.md)：完整 USER_REQUIREMENTS/DELIVERY → 本 Worker route。本合同全文；PM06 README 当前 #1896/PLAN、[provider 合同](c15-f06-generate-reality-short-id-305.md)、catalog C15-F06/C00-F04/C02-F01/C29-F04/F05 与原 Save/Compile C10-F02/F06。CSV/MD 同文只读一次。PRODUCT 取产品定义/P0/高级配置与用户身份/中心保存与节点应用；ARCHITECTURE 取总体框架/单一生成路径/依赖方向；CONFIG_FIELDS 取传输与安全分层。HTTP 原保存/编译合同取 [API_COMMANDS](../../../catalog/API_COMMANDS.md#c02-f18-draft-patch-http冻结)。[原配对合同](reality-keypair-form.md#附属生成-http-与实际装配)仅复用 HTTP/现表单失效语义，不继承旧验收矩阵或旧停派。[九字段原合同](../../PM16/workers/inbound-reality-form.md#输入操作与状态)取逐行数组/Keep-Set-Unset/词法与 side 边界，旧 #1892/#1889/#1880 及其 Role/VM/fixture 已 accepted，不唤醒、不重跑。

## Provider、HTTP 与真实装配

只读复用 `internal/xraymodel/security/reality_short_id.go` 的 `GenerateRealityShortID() (string,error)`：crypto/rand 精确8字节→16字符 lowercase hex；失败空串和原 cause。无业务输入、重试、浏览器随机、缓存、概率唯一性或新生成函数；不改原 provider/renderer/validator。

唯一附属入口 **bodyless POST `/api/v1/security/reality/short-id`**，无 Node/target/seed/选项，不解码或消费 body/query。成功 HTTP200 沿 `common.WriteAPIResultContext` 原 envelope：

```json
{"ok":true,"request_id":"<id>","data":{"short_id":"<16 lowercase hex characters>"}}
```

`Cache-Control: no-store`；缺 generator 沿现 `UNAVAILABLE`/503，真实生成失败沿 `INTERNAL_ERROR`/500，失败无 data，handler 保 provider cause/必要 writer error。其他方法沿 ServeMux405，API 不落 SPA。无新 common 错误码、请求 DTO/default、日志体系或生成值/私钥日志。

`httpapi/security` 新 `RealityShortIDGenerator func() (string,error)` / `NewRealityShortIDHandler`，Services 加同名 generator seam；`BuildController` 直接绑定真实 `security.GenerateRealityShortID`，只注入、不在构建时生成。`BuildRouter` 注册附属 handler，route_count40→41。无 controller service/新 Function ID/DB/资源/Dispatcher；原 Save/Compile/Push/lifecycle 不变。

Web 新 `RealityShortID { short_id: string }` 和 `ApiClient.generateRealityShortID(signal?: AbortSignal): Promise<Result<RealityShortID>>`。REST 每次显式操作一次同源 bodyless POST，沿原 backend error/code/request_id/details；成功检查现 envelope、200 与非空 string DTO，网络/abort/畸形响应返回现 Result 错误。mock/unavailable 明确 unavailable，不返回 fake ShortID 或改用浏览器随机。

catalog 仅既有 ID：C15-F06 的附属 HTTP 注册依赖为 C02-F01，表单 consumer 为 C29-F05；C29-F04 仍挂 C29-F05；C00-F04 只记真实函数注入，不虚构构建执行生成。永久 owner/owned_paths 不变。

## 表单追加与失效

只有用户已明确选中并打开当前有效 VLESS/Kind=reality/Reality对象表单才能操作。按钮文案 **Generate and add one server ShortID**，提示只加入服务端编辑列表，仍须 Submit、Save 和显式 Push。成功仅把 ShortIDs action 置 Set，并按点击时当前动作取有效列表再追加一个结果：

- Keep original：使用原 ShortIDs string[]；absent/null 为无项。切回 Keep 后不采用此前未生效的 Set 行。
- Set value：使用当前逐行编辑值。
- Unset：使用空列表，显式生成建立含一个值的 Set 列表。

原有效项保空值、重复、顺序和原字符串，不 trim/split/dedup/重置列表。若 Keep 的原成员为非null且不是 string[]，不猜转换或静默丢原值：本新增按钮不可用，用户仍可显式 Set/Unset 选择替换；不检手填 hex 内容或复制后端业务 validator。其他八项编辑（含客户端单数 ShortID、私钥配对）、未提交动作/目标/local 和其他三组完全保持。

复用现一个 request/lifetime guard：等待时禁两种 Generate 和 Submit，保 Cancel/手动编辑。任一成员手动编辑使在途请求失效并 abort，保用户编辑；成功只消费当前请求。失败保全部原编辑/local/目标并沿现安全 Result 显示，可再次显式操作，不自动重试。Cancel/关闭、目标或相关 inbounds 文本变化、任一原表单 Submit含no-op、Node/API/pending/Save/重读/恢复使旧请求失效；底层忽略abort的迟到成功/失败也不得改新目标、新请求或新错误。不增加通用并发框架。

成功生成仍不写 local；原 Submit 通过 submitRealityFields/editGroup 只回写明确差异并清旧 preview/validation/Diff，原 Save 才持久，Compile 只读保存值，原显式 Push 才应用。保原 JSON/全部表单/history/restore/Diff、PM04 身份/Binding/A-B/账本历史；客户端字段仍只存储，原 inbound side-filter 保持。无自动 Save/Compile/Push/SSH。

## 唯一 Worker 单写路径

仅以下 tracked 产品文件（可不修改不必要项）：

- `internal/controller/httpapi/security/reality_short_id.go`、`reality_short_id_test.go`；
- `internal/controller/httpapi/router.go`、`router_test.go`；
- `internal/controller/app/controller.go`、`controller_test.go`、必要新增 `reality_short_id_integration_test.go`；
- `web/src/api/ApiClient.ts`、`types.ts`、`index.ts`、`restApiClient.ts`、`mockApiClient.ts`、`unavailableApiClient.ts`；
- `web/src/features/xray/InboundRealityEditor.tsx`、`realityFields.ts`；`web/src/pages/XrayPage.tsx`；
- `web/tests/restApiClient.contract.test.mjs`、`InboundRealityEditor.component.test.mjs`、`XrayPage.component.test.mjs`。

Worker 不写 tracked 文档、styles/package/lock/dependency 或其他源码。PM 单写本 task/README/PLAN/REFERENCE_NOTES、原 provider task 的已消费事实，以及 assignment 精确授权的 PM16 consumer、PM00、STATUS/ARCHITECTURE、catalog 五行/镜像/直接边/API导航和账号原文归档/索引。全在同唯一产品 PR，永久 owner 不变。需要超路径先给 PM 具体原因/影响，不先改。

没有业务/fallback/历史兼容删除权；无 schema/migration/DB/SSH/Agent/Core/renderer 改动、扩字段/target扫描/其他协议/出站/Profile/Bootstrap/历史重放/自动周期。共享 Reference/旧资源只读，独立 owner 和全部保全不变。

## 必要材料与 PM 亲验

本题所有材料仅在 Worker 或 PM 各自 assigned 树 `.local/pm06-reality-shortid/`。Worker 输入/证明源码精确允许：`verification.md`、`proof/run.sh`、`proof/production-proof_test.go`、`proof/production-overlay.json`、`browser/production-browser.mjs`、必要仅本地 `browser/package.json`/`browser/package-lock.json`、`resource-manifest.json`；生成的运行输入/结果放 `runs/<new-run>/`，任务专有 Go/npm/browser 缓存及临时输出放 `cache/`、`tmp/`。正常构建另允许 ignored `web/node_modules/`、`web/dist/`、`web/xpanel-controller`、`internal/controller/app/spa/dist/`，都列资源清单。新材料确需其他源文件先给 PM 精确路径/原因。

`proof/run.sh` 从当前产品 cwd 可亲跑：正常 `web/build-production.sh` 的嵌入 SPA executable、生产 migrations、新真实 SQLite、本次最小预备 Node/原 Client/Binding 与合法 REALITY Draft。启动正常 Controller；网页明确选既有目标，点击真实生成（不拦截成功），证明仅一个服务端值和其他编辑/客户端值保持，取消和生成本身不落 DB。再重新生成、原 Submit/local/Save，关闭 Controller/浏览器后同DB新进程/新页面重开，原 Compile JSON 和保存列表保生成值及既有项。检查 generation/Submit 不写库，Save只改变原Draft，Compile纯读，Task/revision/applied/身份Binding/A-B保持；本次全程没有 Push/SSH/Apply。无新Node/Agent/target/官方Core运行、VM或SSH部署需求，不搭全表/SQL500/TLS/九字段/身份矩阵。

Go/browser材料仅承载本题正常生产入口及最小输入/断言；overlay只增加本题测试，不替换真实 provider/HTTP/Save/Compile。现成 test helper 可只读复用；不得假成功、shadow装配或直接塞入生成结果取代表单动作。亲跑支持 PM 在自己同名目录独立新 run；所有成功/失败 run 正常停进程，无在途写入。运行包明示 prepared inputs/命令/结果/限制，资源清单列路径、用途、进程停止及本题需要保全/回收的对象；公开摘要不含私钥或生成值。

最小证明为新 handler成功格式/envelope/no-store、缺注入503/真实失败500保cause、真实 route/生产函数注入；REST普通请求/Result与表单 Keep/Set/Unset追加/其他编辑保持、失败和取消/迟到隔离的定向行为验证。受影响 Go/Web tests、typecheck和正常production build。最不确定的 provider→production HTTP→真实表单链先完成并向PM checkpoint；不穷举失效矩阵、不测试原随机算法或重复旧证明。

PM 先读固定 diff、实际 provider/consumer 和材料输入/断言，再从自己 cwd **亲跑新增 embedded SPA/SQLite 生成→保存→同DB重开→Compile关键链**，作独立判断。provider/renderer/Push不改时，仅引用一次[#1889原应用证明](../../PM16/workers/inbound-reality-form.md#pm-独立验收与交付)；本次不执行旧证明。新证据确有应用影响时给具体反证并确定最小关键验证。材料缺失或合同遗漏交同一未accepted Worker原位返修，不先accept后补造证明。

## 通信与完成

唯一入口 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`，RPC用项目venv/python和root原服务。本人 `WORKER-PM06-1896`，parent `PM06-1896`；[通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)，全部Role取证走授权入口、不直读mailbox DB或全量会话。先核自己实际 thread/非空turn/model/effort/权限/环境/assigned detached/HEAD/列表/allowlist，首次 `report status` 给理解、版本和下一动作。重要事项先 attention/逐条handle；普通进度status，第一次真实集成checkpoint。新指令明确received/handled；无阻塞不等审批。

Worker交完整产品/可运行材料、exact连续提交及边界后 delivered/natural final，不等待PM。PM独占联系/返修/终验，独立亲验能力级checkpoint后继续唯一PR review/merge、Issue/tracking/consumer、Worker自然终态→独立accept→精确archive及原cwd服务archived列表读回、分支/本题全部资源尾项。仅等待Worker且无独立工作自然结束turn，重要事件接续，不轮询。整个目标和必要尾项完成才PM delivered/natural final；PM自身assigned树/完整包由Supervisor最后保全回收。周期到界不追加新目标/Role或续任。

## PM 独立验收与交付

Worker交付message 781，clean detached `76195f47d5da5c44395171322ed787214912a035`，三连续提交及完整可运行材料均在冻结v1路径内。PM cherry-pick后固定产品 `c3e89d979e002b63968543eb8330056d30767f8e`；16个tracked产品blob逐项相同。PM独立读全diff、既有provider/真实装配/REST/现guard与XrayPage原Submit/Save/Compile consumer；provider/renderer/Save/Compile/Push/DB未改，普通HTTP和UI择优取舍沿本合同。

PM先读Worker生产输入/断言、核resource manifest源码hash，再仅复制原proof/browser输入到本人assigned树，未复制DB/cache或旧fixture。亲跑 `bash .local/pm06-reality-shortid/proof/run.sh`，正常Vite构建/嵌入生产Controller、14生产migrations、新SQLite与无success interception真实浏览器通过。本人运行 `.local/pm06-reality-shortid/runs/run-20261007T071616-1261887/production-proof.json`，生产可执行SHA256 `9fa29960ab06674121c702603e1b388eae5c5e2a739be7cb860f86689263da8b`。真实HTTP消费既有生成器、200/no-store、一个16位lowercase hex；生成/取消/原Submit时全DB不变，原Save仅inbounds/node_drafts及version，其他组/applied/原身份Binding/A-B/账本历史/Task保持。停原Controller/browser，同DB新进程/新页面重开后原Compile保新值与原空/重复/顺序列表、私钥及已保存客户端编辑，Compile纯读。成功四进程normal_exit、记录PID absent，日志无私钥/生成值。

本人定向Go三包、REST合同、REALITY公共组件、XrayPage原consumer及typecheck通过；正常production build由上述亲跑完成。最小HTTP/Result失败无data/原cause保留，表单Keep/Set/Unset有效列表、缺/null/非法列表、其他编辑/shared pending/取消/手改及迟到成功失败隔离已验证。组件HTTP模拟与真实browser/SQLite证据分开，源码、完整命令/输入/结果和实际判断在本人 `.local/pm06-reality-shortid/pm-acceptance.md` 与原Issue。

预备中心Node/合法Client/Binding/REALITY Draft、私钥及合成旧applied/账本/历史只作输入保全，不称本次节点应用。正常production polling保持开启；预备synthetic SSH key不可用，正常auth解析在TCP前失败，sentinel证明零Node连接，未执行真实SSH命令/Push/Apply。没有部署Node/Agent/Core/VM。provider/renderer/Push未变，应用语义复用一次 [#1889原亲验](../../PM16/workers/inbound-reality-form.md#pm-独立验收与交付)，不重跑旧SQL500/TLS/九字段/身份矩阵。该范围与限制随材料保留。

获准current/catalog及原文归档随唯一产品PR集成，永久owner/独立任务/保全不变。整个PR、Worker自然终态/实际accept/精确archive读回、Git与资源收口的真实终态以 [#1896终包](https://github.com/wcyws/xui/issues/1896) 和 [tracking #298](https://github.com/wcyws/xui/issues/298) 为准；PM自身树/完整包交Supervisor最后保全回收，不追加独立目标。
