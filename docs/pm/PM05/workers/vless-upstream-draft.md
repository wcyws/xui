# 普通 VLESS 上游 typed Draft 保存、编译与真实消费 #2081

Integrating PM：`PM05-2081`，直属稳定 `SUPERVISOR`；唯一 Worker：`WORKER-PM05-2081`，直属本 PM。
原任务 [#2081](https://github.com/wcyws/xui/issues/2081)，PM tracking [#22](https://github.com/wcyws/xui/issues/22)，上级周期 [#1403](https://github.com/wcyws/xui/issues/1403)。
Function 索引：C13-F06/C17-F03/C29-F04，既有保存及冻结消费者 C10-F06；不新增 Function 或调用边。
唯一产品分支 `codex/pm05-vless-upstream-draft-2081`，原基线 `c0f770d9938ae081d598fce00e5e7d618616a610`。
PM assigned `/work/xui/.worktrees/pm05-vless-upstream-draft-2081`；Worker 由 PM 分配到
`/work/xui/.worktrees/worker-pm05-vless-upstream-2081`，detached 于本合同首次提交，不另建产品分支/PR。

## 目标、授权与读取

管理员在现 Xray typed JSON 工作区明确填写普通 VLESS 上游，原 Save → 同 DB/key 新 Controller/新 browser
回读 → 原 Compile → 完整未改写 `Compiled.JSON` 由固定官方 Core 运行，经合法入口和真实普通上游取得
唯一 marker；只经同一正常 JSON Save/Compile 改错上游 id，新连接无法取得 marker，入口身份不变。
本结果完成后由 PM 独立终验、同一产品 PR review/merge、Worker/Issue/Git/必要资源收口，再 delivered/final；不追加别题。

上级原指派只读：`/work/xui/.local/supervisor-vless-outbound-20261017/{assignment.md,dispatch.json,cycle.md}`。
已验收 Reviewer 判断及版本：同目录 `reviewer/{findings.md,sources.md,source-evidence.json}`、
`reviewer-acceptance.md`，永久判断 [#1403](https://github.com/wcyws/xui/issues/1403#issuecomment-6224447067)。
本题普通上游认证、入口 GlobalClient、内部 RelayLink service credential 三种来源分开；普通出口需求不因内部 Relay 限制失效。
完整 Relay、丰富普通 VLESS 表单、XHTTP DownloadSettings、VLESS Copy/template 仍由原 owner 后继，不借本片扩大旧已交范围。

Worker 启动沿 `docs/README.md` → 完整 `USER_REQUIREMENTS`/`DELIVERY` → 本文件；直接读完整
`PRODUCT.md`、`ARCHITECTURE.md`、`CONFIG_FIELDS.md` 本题语义及以下合同：PM05 C13-F06/C13-F12/C11-F04，
PM06 C17-F03，PM17 C10-F02/C01-F22/C10-F06 preview/frozen，PM16 `draft-workspace-ui.md` 原 JSON 入口。
共同 catalog 正文核 CSV/MD 同文后读取对应 C13-F06/C17-F03/C29-F04/C10-F06 及实际 HTTP C02-F17/F18/F20。
本文件冻结新增行为；旧内部 F06 合同仍约束对应内部分支，历史验证不重做。规则/模型/并发只取 current DELIVERY。

## 冻结输入、输出与错误

在现 `outbound.VLESSConfig` 增加 `ID *string`（JSON `id,omitempty`）与 `Level *uint32`
（JSON `level,omitempty`），保留原 `ServiceUUID string` 及其 JSON `service_uuid`。不加 kind/凭据表/身份服务。

- 普通来源是 `ID != nil`。id 必须非空且无首尾空白；原字符串保存、clone、渲染，不 trim/case-fold、生成或从
  GlobalClient/ServiceUUID/tag 复制。不在 PM05 仿造 Core 的 UUID/文本到 UUID 转换；Core 支持的短文本和 UUID 均可作为明确上游 id，最终解析由固定 Core config-test/run 证明。
- 同一 active VLESS 出站 `ID != nil` 且 `ServiceUUID != ""` 明确 typed 失败，即使 id 是空串也不能降回内部路径。
  两来源皆无时明确 typed 失败；保原缺 ServiceUUID 的错误路径/分类即可，不另造身份来源。
- 普通 level nil（JSON absent/null）为未提供，不输出；非 nil 原 uint32 精确保存/输出，显式 0 仍输出 0，
  `4294967295` 完整承载。Go JSON decoder 对负值/越界/非整数沿原 HTTP 坏输入分类；无新 decoder/schema。
  id absent/null 无普通来源；旧 service_uuid 空/absent 保旧语义。
- 内部来源只含 ServiceUUID，继续原 RAW+REALITY 和 lowercase canonical UUID gate、encryption/endpoint 校验，
  `Level != nil` 明确失败，不暗改内部 account。旧数据和原内部 final JSON 不因新增字段变更。
- builder 第一条调用仍是真实 C13-F12，对实际 protocol/transport/security/final-mask 校验。普通路径接受既有
  RAW/XHTTP/WS/gRPC 与 None/TLS/REALITY matrix，WS+REALITY 仍拒绝；只在内部来源施加原更窄 gate。
  原 address 非空无首尾空白、port 1..65535、encryption 显式非空保持。不探测 endpoint，不引入业务 fallback。
- builder 输出同次 typed `OutboundIR.VLESS` 和原 neutral/advanced 字段。成功不修改或 alias id/level 指针和
  nested transport/security/final-mask；TLS 的 ALPN/CurvePreferences/Certificates 必须隔离，优先复用
  `cloneCopySecurity`，不改 CreateOutbound/Copy 的六协议产品范围。
- C17-F03 普通输出 flat `settings.address/port/id/encryption`、非空 flow、显式 level；内部 id 仍只来自
  ServiceUUID 且不输出 level。公共 compiler 直接消费缺/双来源或内部 level 时也返回 typed compiler error/整体 nil，
  不在 compiler 读取 DB、生成/转换认证或输出 service_uuid/source/email。
- 所有失败沿现 PM05 `xray.outbound.vless_invalid` / PM06 typed compiler 体系及原 cause/context，零完整编译产物。
  新诊断只给 outbound_id/path/stable validation code，不回显 id/address/key/certificate/body。

原 TLS allowInsecure/version mapping、flow、SNI/CA/pin 和真实 Core 组合限制保持：matrix 通过不等于 Core 网络成功。
尤其 pinned Core 对 public None+encryption=none 有既有拒绝，不能借本片放宽。原 RAW/XHTTP/WS/gRPC、TLS/REALITY、
Sockopt/FinalMask/XMUX/Mux renderer 直接复用；无 legacy vnext/reverse/testseed/新 Core 版本。

## 已核真实 provider-consumer

`web/src/pages/XrayPage.tsx` 四组 lossless JSON → 原 API PatchDraftRequest 解现 typed OutboundConfig →
`drafts.PatchService` 原 F21/F22 保存 → `store/drafts.Save` 原 UPDATE document/version/time 及同 tx readback →
新进程同库 Get → `PreviewService.CompileFrozen` 一次 tx 读 Draft/Binding/完整 Client →
`previewSnapshot.buildInput` 直接传 `persisted.VLESS` → C11-F04 `BuildNodeIR` stable ID 对齐/真实 builder dispatch →
C13-F06/C13-F12 → C17-F03/C17-F01 → 原 HTTP CompiledNode 的 json/maps/trace → 固定官方 Core。

Draft types 已按值引用 VLESSConfig，preview 已直接传完整 arm；此输入无需新 app/router/HTTP/store/migration/IR。
入口用户只从真实 PM04 GlobalClient/Binding 投影进入 inbounds，独立统计身份保持。
当前保存 service_uuid 不证明 RelayLink producer 已接通。Compile 纯读保存内容，不取浏览器未保存编辑；
local/Submit 不保存，Save 不应用，原显式 Push 和 Node applied 各自意义保持。

## 精确单写路径

Worker tracked 可写且仅写：

- `internal/xraymodel/outbound/vless.go`
- `internal/xraymodel/compiler/outbounds.go`
- `web/src/api/types.ts` 仅 DraftVLESSConfig 的新增真实 typed 字段
- `internal/xraymodel/outbound/vless_test.go`、`vless_external_test.go`
- `internal/xraymodel/compiler/outbounds_test.go`
- 新 `internal/controller/drafts/vless_upstream_integration_test.go`
- 本文件最后的「Worker 交付证据」段，其余合同由 PM 单写

Worker ignored 材料唯一根 `/work/xui/.local/vless-upstream/2081/worker/`，含 `materials/` 参数化 source、输入/日志/结果。
PM ignored 单写根 `/work/xui/.local/vless-upstream/2081/{source,pm}/`；Worker 只读，不写上级 Reviewer/assignment 或 PM oracle。
所有材料/私钥/密码/key 仅受限本地，不进 Git/GitHub/报告；不复制旧认证/旧包。
PM tracked 文档 allowlist 完整取上级 assignment「PM单写文档」：PM05 README/旧 F06/本合同，PM06 README/F03，
PM17 README，PM16 README/WEB，PRODUCT/ARCHITECTURE/STATUS，API_COMMANDS，两个 catalog 的精确授权行/字段。
永久 owner/ID/points/state/calls/callers/其他 catalog 字段与行不变；不改 call_edges/module map。
路径外必要修改先给实际反证，由 PM 原位说明并报告 Supervisor；无业务代码/fallback 删除授权。

## Reference 实读与采用

PM 已核 Reference 的实际 commit/字节；Reviewer 18 个本地源码字节匹配已验收版本，仅版本核对不冒全文研究。
本 PM 自己实读如下关键代码，Worker 也须直接读适用输入及运行 seam：

- Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`，
  `/work/xui/reference_projects/Xray-core`：`infra/conf/vless.go:238-391` flat account/uint32 level、
  `common/uuid/uuid.go` 明确短文本/UUID parsing、`proxy/vless/account.proto`，
  `proxy/vless/outbound/outbound.go:44-91,242-329` 真实远端 account/level policy，
  `infra/conf/transport_internet.go:14-117`、`infra/conf/xray.go:218-268` transport/security 实际限制。
  采用单 endpoint、显式 flat id/level 和真实上游 account；不采用 Core 认证 normalize/default、legacy vnext、
  reverse/testpre/testseed，也不以字段存在/config-test 替代 marker。
- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，
  `/work/xui/reference_projects/MHSanaei__3x-ui`：`frontend/src/lib/xray/outbound-form-adapter.ts:119-156,617-643`，
  `internal/web/service/xray_setting.go:1-85`、`xray.go:145-190,1352-1395`。
  采用普通上游保存在配置 template 的 outbounds、入口成员单独装配、保存到运行实际 caller 的结构；
  不采用默认443/none、legacy adapter、healing/Stats副作用、hot apply/fallback，丰富表单不作为本片前置。
- 其他已验收 Remnawave/X-Panel 比较按 Reviewer sources/source-evidence 原版本复用，不重跑旧研究或更改 manifest。

## 可运行材料与最小证明

唯一 Worker 承担完整实现和以下全部参数化运行材料，不把 backend/UI/环境证明拆给 PM 开发。
在 `worker/materials/` 随交一个明确 README 与入口（可 Python/Node），支持
`--repo <assigned>`、`--input <JSON>`、`--run <新目录>`、显式官方 Core/VM profile；支持 WS+TLS 和 gRPC+TLS，
全部实际输入由参数文件提供，不能覆盖 PM 预选值。依赖 setup、正常 production build/start/stop/reopen、
新 browser、普通文本编辑/Save/GET/Compile、完整响应/精确 json 提取、Core config-test/run、client/marker/负控及清理均可执行。
上游/客户端运行配置是明确测试前提；普通受验出站只能经正常 JSON 工作区，不能 SQL seed、test-only carrier 或 RawPatch 填认证。

1. 定向 public builder/compiler 证明普通四 transport 精确字段、id 原值、level absent/0/max、双来源/缺来源失败、
   WS+REALITY 仍失败、原内部 RAW+REALITY 接受/拒绝和 TLS 新输入深副本。只新增明确行为测试。
2. 真实 SQLite/migration/repositories/原 Save→close/reopen→Frozen Compile 集成测试，入口 Client/Binding/stat 独立，
   原内部配置与其他组/applied 保持；编译成功/失败纯读，失败零产物。复用既有 fixture，不改旁路产品。
3. Worker 以独立 WS+TLS 输入在正常 production embedded SPA 实跑 Save→同 DB/key 新 Controller/new browser→GET/Compile；
   审完整 json/maps/trace，保存只目标 Draft/version/time，身份/Binding/stat/内部 arm/独立A-B/账本历史/原applied保持。
   一次实际双来源或空 id 失败后仅显式纠正恢复足够，不追加全库故障矩阵。
4. 正常 Compile 返回整个 json 对象精确提取后未改写，固定官方 Xray `run -test` 和 `run` 消费该同一文件；
   合法入口 client 经该普通上游获得唯一 marker。仅通过同一 textarea 改 wrong id→Save/Compile，再以新连接
   证明不能取 marker；入口认证不变。保完整原响应、编译文件 SHA256、Core command/exit、marker 字节、负控结果。
5. PM 先审 spec/diff/真实 provider-consumer/材料输入断言，再本人以派工前已封存 gRPC+TLS 输入亲跑同一正常链，
   不以 Worker PASS 或固定 fixture 替代。其余 transport 只声明定向编译/必要 config-test，不能冒全高级参数网络效果。

PM 预选独立输入 `/work/xui/.local/vless-upstream/2081/pm/preselected-input.json`、oracle/key/证书在同受限目录；
派工前封存 hash 在 `source/pm-preselection-hashes.json`。input SHA256
`ad5f762817457af1944fd8d6ed1a17bc62d8a48f2e33a7207e2d19ad3503c8d7`，oracle SHA256
`d124ce2ea747125cb4c81641c83a3061a94f3693a493ccc0e835995424dab1c6`。
独立 gRPC+TLS、uint32 max level、不同上游短文本 id/入口 UUID/marker/新 DB-key；Worker 默认用不同 WS+TLS 输入。
私钥与 key 不打印、不发布；PM 材料必须实跑本预选值，不能为通过换 oracle。

## VM、运行与交付边界

VM `10.1.2.22` 本题由 PM 串行管理；受限 profile `/work/xui/.local/user-resources/node-test-vm-20261012.json`。
PM 已只读 preflight：Debian12/Linux6.1.0-52、原 ssh/x-ui/xray/xnode-agent active，保原 `/etc/xui`/`/var/lib/xui`。
已有业务 Xray 在 `/opt/xui/cores/xray/26.7.28/xray`，本片不停止/替换它；使用新
`/root/xui-vless-upstream-2081/{worker,pm}` 专属文件/进程及核空端口，退出只清本题进程，保旧配置/运行资源。
Worker 创建成功后取得 worker 子目录/进程写控制，PM 不同时写 VM；Worker delivered 交回具体 PID/文件/清理结果，
PM 再独占 pm 子目录亲验，完成归还 Supervisor。普通无关环境问题自主修复，新增 VM/外部重装等沿原链。
`10.1.2.3` 不需要使用，其仅 test 目录授权与本 VM 分开。

固定官方 Core 来源复用 `tools/release/controller/build-artifacts.sh --client-only` 的明确 v26.7.28 asset/digest；
不得旧 Core rebuild/fork，不重验统计/Apply矩阵。证书/端口/上游为实际前提，TLS pin/CA 值必须可和完整编译产物核对。
standalone Core 保存/编译消费不写 Node applied，不触发自动 Push。

运行登记与报告使用统一 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`。
Worker 初始 `gpt-6.1-sol/high`：已有明确 typed contract 和生产链、有界三产品文件，默认足够；后续按 current 原自然 turn 升档规则。
首次 report status 核 capi/HOME/CODEX_HOME/sudo/model/effort/never/full/cwd/detached HEAD/非空turn/持久列表及理解。
首次真实集成 checkpoint→PM；PM冻结/独立能力证据 checkpoint→Supervisor，供纠偏无阻塞继续，不等待审批。
原请求 unknown 只核原对象，不重复创建；paused 保持；不创建辅助 agent/Reviewer/Supervisor，不恢复 accepted。
Worker 完整提交实现+本段证据+可运行材料后 delivered 并自然 final；PM 未亲验及文档完成前不 accept Worker。
原Issue/PR/终包保存 actual head、最小证据与限制；PM 负责 exact-head review/merge 和文档完整正文/直接引用核对。

以下 Worker 证据保留其交回当时的记录；该时点尚未 PM 验收，当前产品结论取后文「PM 独立验收」。

## Worker 交付证据

唯一 Worker `WORKER-PM05-2081` 已完成原片实现、定向测试和独立 WS+TLS 正常生产/Core 材料；尚未 PM 产品验收。
实现提交 `62b56ed1901c37c2aa68fe21f903535b23e34fbd`，由冻结 detached HEAD
`4e0aa292c3d56a4e36fb6230a8fc4408052931e7` 直接提交。最终包含本段的 detached actual HEAD、材料源码 hash
和明确 VM 控制交回在 `/work/xui/.local/vless-upstream/2081/worker/delivery.json`；PM 独占唯一产品 branch/PR 集成。
已只读取 PM current 文档 commit `be51375d52ce66a0ebbf25e788da0fb47ca1d814` 并回执，未 rebase 或改 shared current/catalog；PM 集成时保留该文档版本。

- 产品仅本 allowlist 的三文件：`ID *string` / `Level *uint32` 原 typed JSON Save/重开/Compile 传递，普通账户 id 原值、level absent/null/0/max 语义；内部 ServiceUUID/RAW+REALITY/canonical UUID gate 和入口身份分离保持。公共 compiler 缺/双来源或内部 level 返回 typed error/整体 nil；builder id/level/TLS 新输入无 alias。无 schema/API/new form/Relay 扩展，无自动 Push。
- 独立 Reference 实读 commit/源码 hash 见 `worker/reference-read.json`；实际 provider→consumer 为原 XrayPage JSON textarea/REST Draft PATCH→PatchService/SQLite Save→同 DB/key 新 Controller/browser GET→CompilePreview/CompileFrozen→BuildNodeIR/BuildVLESSOutboundIR→CompileNode/CompileOutbounds→原 C02-F20 全字段响应。入口 GlobalClient/Binding/stat 单独装配。材料入口和完整说明 `worker/materials/README.md`、`run.py`、`prepare.go`、`audit.py`、`setup.sh`，支持 `--repo/--input/--run/--core/--vm-profile/--go` 和 WS/gRPC+TLS。
- public builder/compiler 四 transport+TLS、id 原值、level absent/0/max、flow、诊断、深副本与真实 SQLite migration/repositories/Save→close/reopen→Frozen Compile 成功/失败纯读测试全部通过；三个受影响包最终日志 `worker/final-affected-packages.log`。正常 production TypeScript/Vite/embedded SPA build 通过，`worker/run-06/production-build.log`。运行是在提交前实际工作源码构建，七个产品/测试文件逐字节匹配实现 commit，见 `worker/tested-source-commit.json` 与 run 的 `source-manifest.json`。
- 最终独立 WS+TLS 输入 `worker/execution-input.json` SHA256 `e021dd2cb457f32a630541be29434476c02e4e96236c36eb827fb3bff2b0c3d7`，显式 level0、新 DB/key/入口 UUID/上游短文本 ID/端口/marker。`worker/run-06/result.json` 全链通过；普通受验账号仅原 textarea 输入/Save，SQL 仅准备独立非零保全历史。四次 Save 仅目标 Draft document/version/time、版本+1，其他 document 组、内部 arm、GlobalClient/Binding/stat、A/B policy/账本历史/task/revision/原 applied 保持。Compile 成功及双来源失败纯读/失败零产物，显式纠正恢复；全部原请求/响应、全表快照、新浏览器 traces 和截图随交。
- 完整12字段编译响应/json/maps/trace 原件和逐 pointer/输入原值审计在 `worker/run-06/*-response.json`、`*-audit.json`；整个 `data.json` token 原字节提取，未改写。官方固定 Core binary SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`，正常 `run -test` / `run` 同文件；positive compiled SHA256 `db62f1b63ed52c54245e458ce628711117d1308cb317ba584784486ff54dd0fb` 前后不变，curl0 精确 marker SHA256 `0bcc039a790d54f228c21071e2a92d4a9e064ad9988b90d1b9991de46ed00066`。仅 textarea wrong id Save/Compile 后，wrong compiled SHA256 `eb0f29428f3b24fd965dfbadc0136850826369a4abfc3530da0f6ddb03900ef7`、curl52 无 marker；入口及其他全部编译字段相同。Core/client/upstream/marker 源码、配置、commands/exit、marker 字节和 VM 日志随交，不只 PASS 日志。
- PM flat 预选完整字段/值已只读对齐，`worker/parameter-alignment.json`。原 Base64 pin 的官方 Core 反证原件保留 `worker/run-02/positive-core-test.log`，PM 已明确等值修正另存 execution-input（SHA256 `eaf52b12e5e8ca04fb88ed86c470fa94b188ab90410d654d74731387a7da4711`），只一个 pin 的同32 bytes十六进制表示；原 input/oracle/身份/网络/marker/DB-key 不变。产品 TLS renderer、Compiled.JSON 无改写/转换/删除 pin。PM 使用该明确输入本人亲跑 gRPC+TLS；Worker 未写 PM 目录或代跑验收。
- VM `10.1.2.22` 本题 worker 最终 PID `190595`（marker）、`190597`（上游 Core）均按当前命令精确清理；专属目录七文件已删除，无本题剩余进程，所有本地测试进程 exit0。原 xray/x-ui/xnode-agent PID/active 和 `/etc/xui` hash 保持，`/var/lib/xui` 未写；`worker/run-06/vm-return.json` / `cleanup.json` 及最终交回事实见 delivery.json。Worker 完整 delivered 后正式交回 PM 串行 VM 写控制，停止 Worker VM 写入；未使用 `10.1.2.3`。

证明边界：Worker 真网络只声明 WS+TLS；gRPC+TLS 是参数材料/public chain 精确编译支持，独立真网络亲验由 PM 后续完成。
RAW/XHTTP 不声明全高级参数网络效果。standalone Core 保存/编译消费不等于 Node Push/applied；原显式 Push 保留，未重跑已验 Core/统计/Apply 矩阵。
启动及 current 文档实际版本证据在 `worker/startup.json` / `docs-acquisition.json`，早期失败和清理原件保留，最终材料索引与运行前提见 README。

材料返修（原 delivered1580 / HEAD `08c8309d2083f67a1ea1fbc4b8d46f7e35500b87` 后，尚未验收）：PM 反证指出 outbound identities 原断言写死内部/普通插入顺序，而真实 `ir/normalize.go:215-222` 和 `compiler/compile_node.go:231-249` 按 `(Tag,ID)` model 顺序输出。Worker 仅将 `materials/audit.py` 的完整 expected map 按 `(Tag,OutboundID)` 排序，保全部字段比较与每个 trace/account/TLS 断言；`run.py` 源码保持、调用同一修正版 audit。`worker/repair-map-order-01/verification.json` / `verification.log` 定向验证原三份 Worker 完整回应和 Worker/PM 标签两种 canonical 顺序，错误顺序、任一 map 字段、trace pointer、账号/pin 仍拒绝；均为本地内存 unit fixtures，原 PM 输入/oracle 及所有真实 Compiled.JSON 字节保持，不冒 PM 生产验收。原交付/source/hash 快照保存于 `worker/repair-map-order-01/original/`，当前材料源码 hash、新 actual HEAD 与版本关系更新在 `worker/delivery.json`，运行说明见 README 新增版本段。产品实现 commit/冻结合同其余正文/allowlist 未变，不重跑未变 WS/Core/Go 矩阵；本次无 VM 访问，控制继续归 PM。

## PM 独立验收

PM 独立产品终验通过。派工前能力/环境及 Reference 版本证据在 `source/`；独立预选 input/oracle/key 保持封存。
正式 Worker accept/归档、唯一产品 PR exact-head review/merge、Issue/Git 与资源终态取 [#2081](https://github.com/wcyws/xui/issues/2081)，不以运行 PASS 代替生命周期收口。

- 已审冻结 spec、真实 provider-consumer、全部产品/test diff、Worker 原始材料源码/输入断言/回应/json/maps/trace，
  最终 Worker delivered1582 detached HEAD `6f4a510789ce9bbfcc172d5410f1e34717f62756`。
  七个产品/test 文件逐字节匹配实现 `62b56ed1901c37c2aa68fe21f903535b23e34fbd`；PM 集成唯一分支 HEAD
  `3a4f5fe4c40ff4b8f50965fef0c7b2b1403f423a` 后本人执行，完整 tracked source manifest 匹配该受验版本。
  实际审查记录 `source/{product-prereview,worker-delivery-1580-review,worker-delivery-1582-review,pm-independent-run-start}.json`。
- PM 在验前发现材料 map 顺序硬编码，用真实 normalize/model→compiler 来源及预选 Orchid 顺序给同一未 accepted Worker 返修；
  修正版完整 map/account/TLS/trace 校验对齐 `(Tag,ID)`，没有更改产品或 PM 输入/oracle。
  反证 `source/material-map-order-counterexample.md`、返修原件及 hash 见 Worker 版本段；PM 实际普通优先顺序已亲跑通过。
- 唯一正常入口命令在 `source/pm-independent-acceptance-command.md`：同一 Worker 参数化 `materials/run.py`，
  `--repo` 为本 PM 集成树，`--input pm/execution-input.json`，`--run pm/production-run-01`，
  `--core pm/core/usr/local/lib/xui/xray` 为 PM 自己按原固定 release helper 下载并核 digest 的官方二进制。
  原 `web/build-production.sh` 完成 TypeScript/Vite/Go embedded SPA，受验 binary 只用嵌入资源。
- 独立 gRPC+TLS、uint32 max level、原不同入口 UUID/上游文本 id/marker/新 DB-key，经真实浏览器四组 JSON 原 Save，
  停止首个 Controller/browser 后同 DB/key 启动新 Controller/new browser，GET/textarea 完整值回读后原 Compile。
  Controller PID `438582`/`438666` 不同，两个 browser trace、HTTP 原请求/响应、最终截图及运行源码在 `pm/production-run-01/`。
  普通受验认证没有 SQL seed/RawPatch；真实 Node/Client/Binding/baseline 准备和独立非零 A-B/history/applied 保全输入分开。
- 四次 Save（ordinary、dual-source、显式 corrected、wrong-id）均只目标 Draft document/version/time、每次 version+1。
  全 schema/22 表的所有其他行列、其他 document 组、内部旧 arm、GlobalClient/Binding/stat、A-B policy/账本历史/task/revision/原 applied 保持。
  Compile 成功/失败均纯读；双来源经正常入口返回原 HTTP500/INTERNAL_ERROR、无 data/完整产物，显式纠正恢复。
  `*-before.json` / `*-after.json`、`prepared-db.json` / `final-db.json` 和 `whole-run-preservation.json` 保存原快照；
  历史 revision/applied 是保全前提，不冒本次 Node 已应用。
- 本人另按原封存 oracle 核原完整12字段编译回应、全部 maps/trace pointer、原 id/max level、gRPC/serviceName/authority、
  TLS SNI/ALPN/pin、内部 ServiceUUID 与独立入口/stat。`data.json` 整个 token 原字节提取，完整 API/policy/stats/routing/advanced 保留，
  官方 Xray v26.7.28 同文件 `run -test` 返回 Configuration OK、`run` 经真实受控上游取得原 marker（curl0）。
  positive compiled SHA256 `c4139ce6f8e357e0cae330cb96d897c995d137fb6fa4e82e5b307f46924f2164`，
  marker SHA256 `8db9d1ac1249672a54d305413bb45023786642534a3e171a608dba60ce37bbf9`；文件运行前后 hash 不变。
- 仅通过同一 JSON textarea 改 wrong upstream id→原 Save/Compile，新 Core/client/连接返回 curl52 且无 marker。
  wrong compiled SHA256 `555d87a3c3a9f6d184913de4bcab23bdf3e698137836539a6958d8b96a7dd064` 前后保持，
  与 positive/corrected 原完整回应比较，唯普通 `settings.id` 在 config/json 中不同，入口及所有其他字段/maps/trace 不变。
  `positive-network.json` / `wrong-network.json`、全部原 response/compiled JSON/Core command/exit/log 与 marker 字节随存。
  PM 独立只读核验源码 `pm/verify-independent-run.py`，原业务 oracle hash/结果在 `pm/independent-verification.json`。
- PM 已在集成产品提交正常 fresh 运行三个受影响 Go 包并通过，`pm/affected-packages.log`；gofmt/diff 检查通过。
  public 定向证据覆盖四 transport、level absent/null/0/max、id 原值、来源错误零整体产物、旧内部 gate 和新增指针/TLS 深副本。
  Worker WS+TLS/level0 真网络与 PM gRPC+TLS/max level 真网络分别保存；RAW/XHTTP 不冒全高级参数真网络效果。
  原显式 Push 没有触发，standalone Core 消费不表示 Node applied，旧统计/Apply 验收按版本复用。
- 本题六个本地 Controller/Core/client 进程全部 exit0，VM marker PID `192839` / upstream Core PID `192841` 按实际命令清理，
  专属 `/root/xui-vless-upstream-2081/pm` 七文件及目录移除，无本题剩余进程；原服务/PID/`/etc/xui` hash 保持，`/var/lib/xui` 未写。
  证据 `pm/production-run-01/{cleanup,vm-return}.json`；VM 串行控制已可归还 Supervisor，未使用 10.1.2.3。
  受限本地输入/key/证书、数据库、原材料/失败及成功日志保留供审查，不进入 Git/GitHub。

预备输入实际反证：Worker 原正常 Compile 的整个 JSON 在固定官方 Core config-test 返回 exit23，
`infra/conf/transport_security.go:364-378` 明确按 hex 解码证书 pin；PM/Worker 初选了 Base64 表示。
PM 独立核原失败日志、原 TLS renderer 原值传递及原 leaf 证书 SHA256，确认只是同一 32-byte pin 的表示错误。
原 `pm/preselected-input.json`、oracle 及派工前所有 hash 不变，另存 `pm/execution-input.json` 仅将
`upstream_pin` 等值改为 hex；身份、endpoint、gRPC、level、marker、DB-key、证书与业务 oracle 均保持。
执行输入 SHA256 `eaf52b12e5e8ca04fb88ed86c470fa94b188ab90410d654d74731387a7da4711`，
等值证明在 `pm/pin-representation-correction.json`。后续该明确输入仍经原 JSON Save/Compile，不改产品 renderer，
不改写 Compiled.JSON、不隐式删除 pin；该记录只是亲验前提纠正，产品通过取上方实际正常运行证据。
