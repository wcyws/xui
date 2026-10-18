# 六种非 Relay 出站本地创建与原保存编译链 — #1946

## 结果、版本与职责

合同 v1；产品源基线 `42a27dc0c8e7a9948a5877fb8c3af87a63051500`。integrating `PM16-1946` 直属稳定 `SUPERVISOR`，唯一正式 `WORKER-PM16-1946` 直属 `PM16-1946`；任务 [#1946](https://github.com/wcyws/xui/issues/1946)、tracking [#5](https://github.com/wcyws/xui/issues/5)，唯一 branch `codex/pm16-outbound-create-1946`，一个产品 PR。永久 PM05/PM06/PM16 ownership 不变，只交 C29-F04/F06 的本地 typed Draft consumer，不实现或宣称 C13-F01。

唯一可验收结果：从当前空数组或已有 outbounds，用新增入口创建 Freedom、Blackhole、SOCKS5、HTTP、Hysteria2、WireGuard；通过已有共同/协议/高级表单补齐，原 Save 后同 DB/key 新 Controller、新 browser profile 实际控件回读，原 Compile 消费六目标。原已有入站通过基础表单显式选一个新 ID，原最小路由输出新 tag。添加本身仅本地未保存，不能以六个空壳或模拟 Compile 当交付。

PM assigned `/work/xui/.worktrees/pm16-outbound-create-1946`。Worker assigned `/work/xui/.worktrees/worker-pm16-outbound-create-1946`，PM 在本合同提交后从该 commit 创建 detached 工作树；不创建第二产品 branch/PR。精确冻结 commit、thread/turn/config、首报与持久列表记 #1946/#5 和 PM `.local/outbound-create-form/worker-created.json`。Worker 初始 `gpt-6.1-sol/high`、never/full：provider 已齐，有界 append/失效与已有保存链适合默认；普通技术由 Worker 自主，关键产品冲突沿 Worker→PM→Supervisor。PM actual Sol/max、never/full、root 自有 HOME/CODEX_HOME，禁止辅助 agent。

本人/直接上级消息箱标识如上；统一 `/work/xui/tools/role-mailbox/role-mailbox`，DB `/work/xui/.local/role-mailbox/state.sqlite3`，Python `/work/xui/.local/role-mailbox/venv/bin/python`，不直读消息箱 DB。首次核实际非空 thread/turn/config、root 环境、assigned detached/HEAD/允许路径和列表后 `report --kind status`，说明合同理解与安排。通信、checkpoint 和自然终态收口按 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)；首次真实集成 checkpoint 不等审批，继续同任务。

## 必取 current 与真实 provider

启动 [docs/README 唯一链](../../../README.md)，读 USER_REQUIREMENTS/DELIVERY，Worker route 为本完整合同。PM16 README 当前能力、WEB 的 Typed Draft workspace/Production executable；PRODUCT 的产品定义/P0/高级配置与用户身份/中心保存与节点应用/内部凭据/非目标；ARCHITECTURE 总体/单一生成路径/依赖方向；catalog C29-F04/F06 完整字段及 [原 workspace 公共消费合同](draft-workspace-ui.md#完整消费行为)。已读未变复用，不沿旧任务重新展开历史矩阵；Worker 不读或管理 Zcode。

本次直接源码：`web/src/pages/XrayPage.tsx`、现 `OutboundBasic/Direct/Proxy/Hysteria/HysteriaTLS/WireGuard` 编辑器及对应 Fields、`outboundProxyFields.ts`/`xhttpFields.ts` lossless 控件、`InboundBasicEditor.tsx`。后端只读 `internal/controller/drafts/{types,document,patch,preview,frozen_compilation}.go`、`httpapi/drafts/{handler,validate,compile}.go`、store/drafts 保存；`internal/xraymodel/ir/types.go`、outbound 六 builder、`transport/transport.go`、`security/security.go`、`compiler/{outbounds,minimal_routing}.go` 和 `BuildNodeIR`。

链：新对象→原 `editGroup('outbounds')`/formsEditKey→原 C29-F04 Save/PATCH→PM17 typed Document.Outbounds→preview.neutral/outboundCarriers→BuildNodeIR/六既有 builder→C17-F03。显式入站 `default_outbound_id`→原 C17-F04 按稳定 ID 取 tag。node_clients/Client/Binding/内部 service 身份与两层政策独立；dependency 仅 graph，不是 Relay 转发。Web 不生成最终 Xray JSON、不直接调用 Go 或另建 API/provider。

## 完整新增行为

输入为当下同一份 `texts.outbounds`、用户明确选择的六协议和 tag 原字符串。使用既有 lossless-json；沿已有 row 读法接受普通对象数组且 id/tag/protocol 是 string，不检查或修理任何协议 arm。坏 JSON/非数组/相关 row 形状显示实际编辑错误、禁新增并保原文本，不造空数组兜底。协议起始无选择；tag 起始为空，明确输入非空 string 才能提交，不 trim；空白 string 原样可提交，业务由原 Validate/Compile 判断。

ID 是 `ir.OutboundConfig` 的 node-scoped 稳定引用，不是认证凭据。明确提交时从当前 local IDs 集合取首个未占用的 `outbound-<n>`（n 从 1 起的正整数），最多检查已有数量+1 个候选；只追加一次，不依赖 crypto.randomUUID/HTTPS、时间戳、全局计数/存储或新依赖。打开/Cancel 不生成或保留业务对象，提交后 ID 沿原表单/Save/重开保持；不得重排或改已有 ID。tag 不命名、去重或扫描重写 raw/opaque 引用，重复交原 Validate/Compile，用户经原基础表单显式纠正。

新对象只有 `{id,tag,protocol,<所选arm>}`；精确 arm：

| UI 协议 / protocol | 新 arm 的完整最小结构 | 现表单补齐路径 |
|---|---|---|
| Freedom / freedom | `freedom:{}` | 原 Direct 表单可显式填 domain_strategy 等；空 Freedom 本身可编译，不自动写 AsIs |
| Blackhole / blackhole | `blackhole:{}` | 原 Direct 表单显式 Use response / Set type / 选 none 或 http |
| SOCKS5 / socks | `socks:{}` | 原 Proxy 表单输入 address/port，认证需要时明确成对填 |
| HTTP / http | `http:{}` | 原 Proxy 表单输入 address/port，认证需要时明确成对填 |
| Hysteria2 / hysteria2 | `hysteria2:{version:2,transport:{Kind:"hysteria",Hysteria:{Version:2}},security:{Kind:"tls",TLS:{}}}` | 原 Hysteria 表单输入 address/port/Auth 等，原客户端 TLS 表单输入自身 SNI/验证参数 |
| WireGuard / wireguard | `wireguard:{}` | 原 WireGuard 表单输入自身 private_key、addresses、peer endpoint/public_key；其他字段明确需要时填 |

不 seed 其他 arms、sockopt/xmux/mux、send_through/dependency、服务器/端口、认证/key/证书或可选运行参数。HY2 两个 version=2 和 hysteria/TLS 只是该协议固定结构，不默认 timeout60/ALPN/h3/pin；不补既有对象或迁移 shape。WireGuard Interface/Workers 仍仅原保留字段，无新 renderer 支持。用户参数由现表单输入，产品不生成虚假外部认证、注册 WARP、探测上游或管理证书。

明确 Add 只将一个对象追加到当前数组尾部，经原 onSubmit→editGroup 回同 local；原对象、顺序、全部 arms/unknown/null/presence/大整数 number token、其他三组保持。可以按现 stringify 格式重排空白，不承诺整份 JSON 字节不变；Cancel/仅打开必须逐字不变。UI 清楚说“本地新增，未保存；选新对象完善协议字段，再 Save Draft”，新 ID/tag/protocol 在原 selector 可选且可实际回读，不自动修改入站路由或宣称可运行/已应用。

新入口用原 formsEditKey 与 disabled/pending。相关 inbounds/outbounds 手改、任一原表单提交含 no-op、新增、Save/重读/恢复、Node/API 变化使旧编辑失效；core/raw 独立编辑沿原行为保留，提交只改 outbounds。打开后若 local 已变，旧新增不能覆盖新 local；旧协议表单不得将旧数组写回覆盖新增。新增使原两 REALITY 配对/ShortID 生成请求失效，迟到结果不改当前目标或清新状态。Cancel/打开不失效其他有效编辑。只用现控件状态机制，不重构框架。

原 Save 失败保已提交 local；Save 才写中心库，Validate/Compile 仍只读保存值；用户原显式 Push 才应用。保 backend Result/code/request_id/details、真实 valid=false、编译失败零产物；不加自动 Save/Push、poll/retry、Web 业务 validator 或新错误码。local lossless 与原 typed DB 新对象零值/其他 arms/null/unknown 规范化、renderer 默认/省略分开记录。

不做 VLESS 创建或 service_uuid/普通用户 UUID 入口；不改既有 VLESS RAW+REALITY、身份/Client/Binding/A-B/history。无删除/复制/转换、入站创建、Relay/WARP/Profile/其他 transport、Go/backend/API/schema/依赖/lockfile 或网络 Push；无业务/fallback/兼容删除授权，无未完成债。

## 允许路径与单写者

Worker 产品仅：

- 新 `web/src/features/xray/OutboundCreateEditor.tsx`、`outboundCreateFields.ts`；`web/src/pages/XrayPage.tsx` 仅挂载/失效。
- `web/src/features/xray/{outboundProxyFields.ts,xhttpFields.ts}` 仅必要复用、原行为保持；`web/src/styles.css` 仅入口样式。
- 新 `web/tests/OutboundCreateEditor.component.test.mjs`、实际受影响 `web/tests/XrayPage.component.test.mjs`；`web/package.json` 仅确需注册检查，不改依赖/lockfile。
- 本文件末尾只追加本人实际 Reference/commit/验证/可运行 source 与结果证据，不改合同/PM 正文。

PM 单写 README/PLAN/WEB/REFERENCE_NOTES/本合同正文；draft-workspace-ui 只本 consumer/剩余边界；STATUS/ARCHITECTURE 只本能力/协调/相关剩余边界；catalog CSV/MD 只 C29-F04/F06 相应 input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract，永久 owner/points/Go 调用边不变。冲突键 `XrayPage.local.outbounds/formsEditKey`、两 catalog 行。必要复用确被接口阻挡先给 PM 精确文件/理由，经 Supervisor 原位授权最小增量；不静默扩路径。#1937/#1943/其他 owner 与指定树/ref/旧包不接管、不唤醒 accepted。

每人临时 source/输入/结果只在本人 assigned `.local/outbound-create-form/`；正常 ignored Web 构建产物可用。共享指定原 assignment 和旧材料只读，不解包/复制/重打旧包。

## Worker 可运行材料与 PM 亲验入口

Worker 随结果交 `.local/outbound-create-form/source/{README.md,run.py,seed.go,snapshot.py,browser.mjs,form-input.json}`（必要最小材料可按实际调整并明确入口）。父资源 [只读参考入口](/work/xui/.local/role-resources/01a11b52-ec75-7f20-98d5-ab41730e2404/README.md) 与 `task-evidence/source/{run.py,seed.go,snapshot.py}` 可复用正常 production build/新 DB+key/进程重开/全表只读快照方法，仅作本题适配；不得照搬旧七目标 seed/browser/结果或旧包。PM 已实读该方法，不要求重建实验室/审计工具。

入口必须可在另一个 assigned checkout 运行，并默认执行原 `web/build-production.sh` 的正常 npm ci/build/Go embedded SPA、现 migrations、新 SQLite 和持久 SecretCodec key：

```sh
/work/xui/.local/role-mailbox/venv/bin/python .local/outbound-create-form/source/run.py --repo "$PWD" --run-root "$PWD/.local/outbound-create-form/run/pm-01"
```

run-root 必须新建。README 明示 Node/npm/Go/Python/实际浏览器与必要隔离；缓存和全部临时目录在 assigned，复用原 root 认证而不复制。两次 Controller、两个 fresh browser profile 使用同 DB/key，正常停进程并保失败 cleanup。记录 source hashes/完整 source、实际 form 输入/HTTP 请求与响应、逐控件 inputValue/实际 ID-tag-protocol、各阶段全 schema/table 快照及原 Compile 完整产物，不用 PASS 文本当 oracle。

准备可种已有 Node/Core/API/入站/原 VLESS/internalservice/其他 Draft、真实 repository Clients/Bindings/独立非零 A-B 政策与账本历史/applied revision/完成 Task；说明 prepared 与 normal polling 隔离（复用无效加密 SSH key 和零 TCP sentinel）。六新对象及其参数不得在 seed/直连 API/手写 JSON 预填，必须从新 UI/现协议控件输入。

最小生产运行可用两个明确准备的目标 Draft：一个空 outbounds 上新增 Freedom、一个已有合法 VLESS/入站/保留 arms 的列表上新增其余五种；同 DB/key 两进程即可。至少一个新增旁已有 unknown/null/大整数 local 内容，浏览器在追加前后以 lossless 观察验证保留；可以在必要准备时给原 local JSON 加观察用非业务 unknown，不能 seed 六新对象。typed Save 剔除 unknown 与 local 保留分列，不将二者混称。已有目标与新目标、编译顺序/fingerprint/maps/trace 合法派生变化按稳定 ID/tag 关联，完整其他产物按实际差异核对，不强求原数组位置逐字不变。

足以验收的行为：

1. 公共组件从空/已有列表逐六协议真正追加最小结构、明确协议/tag、Cancel/仅打开零写、ID stable/unique（包括原已占用 ID）、lossless/presence 与原新互相失效；真正受影响两旧生成 guard、Save 失败保 local/pending/Node/API。typecheck、正常 production build、实际受影响组件，不重跑旧全字段/网络矩阵。
2. 六目标从新入口创建，经原表单补齐必要值（Freedom 可额外显式一成员，以证确有原表单 consumer；HY2 用现 Auth/TLS 控件），原 Save；同 DB/key 新 Controller/new profile 按实际新 ID/tag/protocol 选择，回读全部本次必要输入的 inputValue，原 Compile 按 ID/tag 逐一核目标。六对象可以集中保存，不拆六套环境。
3. 先证新增未自动改入站引用，再原基础表单明确选择新 ID、Save/Compile 核最小路由新 tag。一次缺必要字段或重复 tag，经原 Validate/Compile 真实失败无产物，原相应表单显式纠正/Save/Compile 恢复；不追加异常矩阵。
4. 打开/Cancel/本地 Add 和编辑/重读/Compile/进程 shutdown 全 schema/table 零写；每次 Save 只目标 Draft Document/version/updated_at 且 version+1。created/applied、其他 Draft/Node、原 objects/arms/identity/internalservice/Binding/独立 A-B 非零账本 history/Task/revision 保持；使用原全表快照方法。明确 local/typed/renderer 与 HTTP 模拟/production 证明各自边界。

PM 独立读完整 diff、真实链与 source 实际输入/断言，再把仅必要 source 文件在本人 assigned 取得并亲跑上述入口；不以 Worker summary 代替结果，不重复旧未变矩阵。PM 自身探针错误自行修正；缺少约定 Worker 运行材料交原未 accepted Worker 修复。

## Reference 与完成边界

PM 与 Worker 各自实读：3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/{OutboundFormModal.tsx,outbound-form-helpers.ts}`；Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/{hysteria,wireguard}.go`。共享 checkout 在 `/work/xui/reference_projects/{MHSanaei__3x-ui,Xray-core}` 只读；必要时 `git -c safe.directory=...` 本次命令核版本，不改共享 config。采用显式新增→所选协议现表单、HY2 固定版本/transport/TLS；拒绝默认 VLESS/用户 UUID、协议转换、wire JSON builder、trim/自动 tag 去重、分享导入、默认运行参数/自动 key/WARP。不复制外部源码；实际文件/commit/采用取舍由本人记录，不能冒用上级阅读。

Worker 小步验证提交，首次真实集成 checkpoint 后继续完成材料，任务证据/结果全齐才 delivered、立即自然 final。PM 串行集成产品与必要 current/catalog 到同唯一 PR，独立亲验 checkpoint 无阻塞继续 exact head 合并、Issue/tracking、Worker 自然终态 close/精确 archive 读回和正常干净 Git 回收。只保指定资源、未提交成果、必要 source/实际输入结果/交接证据一次稳定引用；不备份全树/ignored/Gitadmin/全部历史，不动旧包。整个结果和 PM-owned 尾项全闭合才 PM delivered/自然 final；原 PM 树/本地分支留 Supervisor。

本周期到六种新增完整 UI/中心持久/编译及子链/Git/必要资源结束；没有 Core/隧道/上游可用/网络 Push 证明、未获准债或相邻治理工作。

## Worker 实际证据

唯一 Worker 的实际成果如下；PM 独立验收见文末。

### WORKER-PM16-1946 实际交付证据（2026-10-08）

- 首核：本人 thread `01a11ba4-e342-7d82-a204-0086ff4ebf8c`、非空 turn `01a11ba4-e421-70b0-9816-954c095d3dc5`，原生持久列表在 assigned 独立可见；自有 root/HOME `/root`/CODEX_HOME `/root/.codex`，实际 turn_context `gpt-6.1-sol/high`、`approval_policy=never`、`sandbox_policy=danger-full-access`。干净 detached 冻结 `9c0334f4f6fddfb21ebd0c0e4131f5496480aca1` 后向 PM 首报，无辅助 agent/第二 branch/PR。
- 本人实读固定 Reference：3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/OutboundFormModal.tsx`、`outbound-form-helpers.ts`；Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/hysteria.go`、`wireguard.go`，共享只读 checkout HEAD 均等于指定版本。采用明确新增后由所选协议现表单补齐，以及 HY2 固定 version2/Hysteria/TLS；不采用默认 VLESS/用户 UUID、协议转换、最终 wire builder、tag trim/去重、分享导入、自动密钥/WARP 和运行默认参数；未复制外部源码。
- 产品提交 `9964e4e903a36359bc9179c9c56de74719f92f9e`：仅新 `OutboundCreateEditor.tsx`/`outboundCreateFields.ts`、`XrayPage.tsx` 三行挂载与两个实际受影响组件测试。复用原 `readProxyOutbounds`/lossless-json 和 `editGroup/formsEditKey`；明确 Add 从当前 node-local IDs 取首个空闲 outbound-n，只尾追加合同精确最小 arm。原其他表单/Go/API/schema/依赖/lock/身份保持，无业务删除或自动 Save/Push。
- typecheck、`node web/tests/OutboundCreateEditor.component.test.mjs`、`node web/tests/XrayPage.component.test.mjs`、正常 `web/build-production.sh` 均实际通过。公共组件验证六协议从空/已有列表精确追加、明确协议/非空原 tag、空白/重复 tag、首个空闲 ID/连续 stable IDs、Cancel/open 零提交、坏 JSON/相关 row 形状保值禁新增、unknown/null/presence/精确 number token 和 lifetime；工作区验证全部原编辑器含 no-op 与新增相互失效、两原生成请求 aborted/迟到不写、Save 失败保 local、相关文本/Node/API/pending/Save/重读/恢复失效以及 core/raw 独立。后者为 HTTP 模拟公共组件证据，生产结果另列。
- 六份可运行材料及 PM 原命令入口：assigned [source README](/work/xui/.worktrees/worker-pm16-outbound-create-1946/.local/outbound-create-form/source/README.md)，同目录 `run.py/seed.go/snapshot.py/browser.mjs/form-input.json`；完整成功结果 [worker-05 summary](/work/xui/.worktrees/worker-pm16-outbound-create-1946/.local/outbound-create-form/run/worker-05/summary.json)，必要文件清单/哈希及短包取 [DELIVERY](/work/xui/.worktrees/worker-pm16-outbound-create-1946/.local/outbound-create-form/DELIVERY.md)。PM 只取必要 source 到自身 assigned，运行合同原命令且 run-root 新建。全部写入、Go/npm/浏览器缓存/profile/temp 均在本人 assigned；Chrome Unix socket 采用指向 assigned tmp 的 runner-held `/proc/<pid>/fd/<fd>` 短别名，无外部临时目录或认证复制。实跑 Node v26.8.2/npm12.0.2/Go1.25.0/Python3.12.3/Chrome154.0.8037.97/Playwright1.58.2。
- 生产 `worker-05`：正常嵌入 SPA、当前 14 migrations、新 SQLite/持久 SecretCodec key，两个正常 Controller 与两个 fresh browser profiles。同库六新对象全部由新 Add UI 创建，必要值全部由原协议/客户端 TLS 控件输入：空列表 Freedom `outbound-1`，已有合法 VLESS `outbound-1` 旁 Blackhole/SOCKS5/HTTP/Hysteria2/WireGuard 分别 `outbound-2..6`；不是 seed/直连 API/手写 JSON 新目标。原 Save 后第二进程/profile 实际选择各新 ID/tag/protocol 并回读全部 16 个必要 `inputValue`，原 Compile 按稳定 ID/tag 核六目标，重开完整 config/json/maps/trace/validation/warnings 等产物与第一进程相等。
- Add 不改入站引用，原路由仍取 prepared VLESS tag；原入站基础表单明确选择新 HTTP `outbound-4` 后 Save/Compile 路由为 `created-http`。已有产物按 ID/tag/合法排序后 trace 指针关联比较，插入六目标保其他完整内容；显式改路由只改变对应 routing tag 和原 `validation.unreachable_outbound` 的准确派生 ID/reason，全部其他产物保持。原实际重复 tag Validate HTTP200 `ok:true/valid:false`，Compile HTTP500 `INTERNAL_ERROR` 且无 data/产物；原出站基础表单显式纠正/Save 后完整 Compile 恢复，保真实 request_id/error。
- 生产 91 份全 schema/14 表快照：38 browser pure 阶段 + 两 shutdown 均零写，5 次 Save（空列表 Freedom、五新增、重复 tag、纠正、显式路由）每次仅相应目标 Draft Document/version/updated_at 且 version+1；created/applied、其他 Draft/Node、prepared VLESS 全 arms/internalservice、两真实 Clients/四 Binding、独立非零 A/B 政策与贡献账本/history、Task/revision 全部保持。实际请求记录仅原 GET/PATCH/Validate/Compile，无其他写动作；两个 Controller 均正常退出0，SSH sentinel 连接0。准备隔离仍为原 SecretCodec 加密的无效 SSH key 阻断 normal polling 到 TCP，不能据此宣称一般网络运行证明。
- local、typed、renderer 分列：既有 row 观察用 unknown/null/false/`9007199254740993123`/`1.20e+30` 在每次真实 UI append/原表单提交保持；原 typed Save 剔除 unknown、规范化所有零值 arms/null/presence，完整 Document 由原 typed serializer 对独立已检查的表单结果生成预期再全库比较。新 HY2 只固定两 v2/Hysteria/TLS，Auth/endpoint/SNI 由控件输入；UDPIdleTimeout 未输入，typed0 与 renderer60 分开，local/typed protocol=hysteria2 与原 compiled identity map/wire protocol=hysteria 分开。无 Core/隧道/上游/Push/Relay 生命周期证明，无接口阻挡或未完成债。
- 首次真实集成 checkpoint 已通过统一 mailbox 回 PM 后继续完成。材料开发先后修正了本人准备 HY2 auth 重复、Chrome socket 长度与原 compiled map/reachability findings 的探针预期；`worker-01..04` 为未完成尝试，失败记录和正常进程 cleanup 可追溯，不能作为最终成功源。最终 source/executed source 哈希一致，完整结果仅 `worker-05`。Worker 仅交付成果，PM 的独立亲验、accept/merge/archive/树回收尚由 PM 执行。

## PM 独立验收与交付

PM16-1946 本人在唯一 assigned/branch 独立核产品完整 diff、冻结 Reference/typed provider/Save/renderer/maps/minimal routing，以及六 source 的实际 UI 输入与断言。Worker 两提交集成为 `2830b304`/`d10aea8c`，在后者亲跑合同原命令，新 run-root [pm-01 summary](/work/xui/.worktrees/pm16-outbound-create-1946/.local/outbound-create-form/run/pm-01/summary.json)。默认正常 `web/build-production.sh` 的 npm ci/build/Go嵌入SPA、14 migrations、新SQLite/持久key；两个正常Controller、两个fresh profiles、同库/key。

六目标均由新Add UI生成，所有必要参数由原协议/客户端TLS表单输入，原Save后新进程/profile选择实际ID/tag/protocol并回读16项inputValue，原完整Compile一致。空列表Freedom `outbound-1`，已有合法VLESS `outbound-1`旁五种为`outbound-2..6`；初始精确最小arm与已有unknown/null/false/大整数/decimal token/全部arm/其他组三组保持已实测。HY2只新建两个v2/Hysteria/TLS，无timeout等运行默认；explicit Auth/endpoint/SNI为表单输入，typed timeout0与renderer60、typed hysteria2与原wire/maps hysteria分列。

新增不改引用，原路由仍为prepared-vless；原入站基础表单显式选新HTTP `outbound-4`，Save/Compile得到created-http。原duplicate实际Validate `ok:true/valid:false`、Compile HTTP500/INTERNAL_ERROR/真实request_id且无data/产物，经原basic表单显式纠正/Save/Compile恢复。完整其他config/json/maps/trace按稳定ID/tag及合法pointer offsets保持，只显式路由及准确reachability findings派生改变；第二Controller完整编译结果相等。

91全schema/14表快照：38browser pure+2shutdown零写，5Save每次仅目标Draft Document/version/updated_at且version+1，created/applied/其他Draft-Node、原VLESS全部arm/internalservice、两Clients/四Binding、独立非零A-B政策/贡献账本history、Task/revision保持。原typed serializer只将独立核过的本地表单结果规范化为完整expected Document，无DB/API写；Save快照与完整expected对比。两Controller正常exit0，SSH sentinel0。normal polling用无效加密SSH key在TCP前隔离，不能代表一般SSH/Core/上游/隧道运行证明。

PM typecheck、两个公共组件、正常production build均exit0，实际日志及退出记录取 `.local/outbound-create-form/verification/`；十九入口含no-op双向失效、两生成guard/迟到结果、Save失败保local/NodeAPI-pending-reload-restore为HTTP模拟公共组件证明，不代替上述production结果。精确source输入与PM审查取 [source README](/work/xui/.worktrees/pm16-outbound-create-1946/.local/outbound-create-form/source/README.md) 和 `pm-source-review.json`。Worker必要177条source/成功结果已逐sha256核后单份保留，六canonical源共用上述source，171结果与原DELIVERY/清单及路径映射在 [worker-evidence](/work/xui/.worktrees/pm16-outbound-create-1946/.local/outbound-create-form/worker-evidence/DELIVERY.md)；本节入口取代Worker旧cwd链接，回收不复制旧包/ignored/Gitadmin。

产品与必要current/catalog在同唯一PR；精确head review/merge、#1946/#5、Worker自然终态close/archive及正常Git/必要资源收口仅取原任务/消息箱的实际回执。该能力已独立亲验，无产品或材料债；不称C13-F01、内部凭据/Relay/WARP/Profile/删除复制/Go-API-schema-依赖/Core网络/Push交付。PM整结果及本人尾项闭合才delivered/立即自然final，原PM树/本地branch留Supervisor。

## 当前配置复用 consumer 路由

当前原Add普通VLESS创建由[#2109新完整合同](outbound-vless-create-form.md)补齐，明确transport/security/最小matching空arm→现普通六连接/参数控件→原Save/同DB-key新PID-browser实际回读/完整Compile与原入站明确新ID路由；新任务当前实现/独立亲验，原#1946六协议正文与已验事实不变。Copy/Delete保原六资格及所有VLESS排除，创建新增不扩配置复用、内部Relay或身份来源。

本创建合同和旧最小证明保持；当前节点六非Relay已有配置复制由 [#1957 独立合同](outbound-copy-form.md)接同local/现表单/原Save-重开-Compile与显式ID默认路由，完整源配置只改新ID/tag。#1946不因后继复制扩为其证明，跨节点C08-F07/C13-F01、VLESS内部凭据/Relay/WARP/Profile/删除及网络Push仍未由本创建consumer交付。
