# 已有普通 VLESS 上游 WebSocket / gRPC 十三字段表单 #2085

合同 v1，2026-10-17。唯一 integrating `PM16-2085` 直属稳定 `SUPERVISOR`，唯一正式 `WORKER-PM16-2085` 直属本 PM。
任务 [#2085](https://github.com/wcyws/xui/issues/2085)，领域 [#5](https://github.com/wcyws/xui/issues/5)，
上级 [#1403 本周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6230189961)。Function C29-F04/F06；复用
C14-F06/F07、C13-F06/F12、C17-F03 与原 Draft Save/Frozen，不新增 Function、调用边或永久 ownership。
PM assigned `/work/xui/.worktrees/pm16-vless-ws-grpc-form-2085`，唯一产品 branch
`codex/pm16-vless-ws-grpc-form-2085`，源基线 `ddfd7e75d796c04b85c4bb9a3ae1a63ffe5e2b8d`。
Worker 由 PM 从含本合同的冻结提交分配 `/work/xui/.worktrees/worker-pm16-vless-ws-grpc-form-2085` **detached** 树，
返回连续提交，不另建产品 branch/PR。PM 单写 tracked 文档，Worker 单写授权实现及自己的 ignored 材料。

## 可验收结果与本 Role 用户要求

管理员在正常 Xray 工作区明确选择**已有普通 VLESS 上游**，通过 WS 全五字段、gRPC 全八字段真实控件编辑，
原 Submit → 原 Save → 同 DB/key 的新 Controller/新 browser 十三实际控件回读 → 原完整 Compile 消费保存值。
Worker 随交可运行材料；PM 独立审 spec、diff、真实输入与断言并亲跑关键生产路径，负责唯一 PR review/merge、
同 PR 必要领域/current/catalog、Worker 验收/自然终态/精确归档及必要资源收口。整个目标完成才 PM delivered/final。
Supervisor 仅核能力短包、文档/Git/资源尾项，不实现、产品终验、合并或越级 Worker。

完整上级指派只读 `/work/xui/.local/supervisor-vless-ws-grpc-form-20261017/assignment.md`。
最新原文同目录 `user-direction.md`，逐字保全入口为
[本次用户手动继任原文](../../../archive/2026-10-17_USER_MANUAL_SUPERVISOR_SUCCESSOR.md)。
前轮 #2083 手动交接边界已经完成，本轮按原持续授权及 current 自然周期执行；新的显式停令优先。
rate limit 按已给授权由直接管理者沿原 thread/原配置 push 继续，不重建替代或无限重试。
最短路径，小修改；普通技术先读 Reference 自主择优，真实授权/关键业务/删除冲突沿 Worker→PM→Supervisor。
无辅助 agent，无业务/fallback/兼容删除授权，无 VM 或网络 Push 新证明。accepted Role 不恢复、不重派。

## 唯一启动与完整适用 spec

从 assigned `docs/README.md` → 完整 USER_REQUIREMENTS/适用 DELIVERY → 本 Worker route；PM 另按 PM_INDEX。
职责、配置、并发、生命周期、文档与等待只取 current；本冻结与旧验收不替代 spec。

- PRODUCT：产品定义、P0、高级配置与用户身份、中心保存与节点应用、中转入口身份与内部凭据、不可违反边界；
  Controller 生产嵌入 SPA、同 DB/key 的运行前提按其运行与交付裁决。身份/Binding 与独立 A/B、原历史均保留。
- CONFIG_FIELDS：传输与安全分层、9.2 VLESS Outbound；ARCHITECTURE：总体框架、单一生成路径、依赖方向。
- PM16 README 当前能力/领域合同、PLAN 本结果、WEB 的 API boundary 中 Draft 部分、Typed Draft workspace 的
  原 local/保存/失效合同、Production executable；STATUS 当前协调和本能力/保全边界。
- 完整相关任务：[六连接字段](outbound-vless-upstream-form.md)、[WS/gRPC 入站同类](ws-grpc-inbound-form.md)、
  [原工作区](draft-workspace-ui.md)、[普通上游 provider](../../PM05/workers/vless-upstream-draft.md)。
  只复用旧有效行为与固定版本结论，原入站 Push 矩阵不成为本片新门槛，旧资源/模型/全树打包指令不继承。
- 完整 provider：[C14-F06 五字段](../../PM06/workers/C14-F06.md)、[C14-F07 八字段](../../PM06/workers/C14-F07.md)、
  [C17-F03 Final contract/Downstream](../../PM06/workers/C17-F03.md)。按 catalog 导航核 CSV/MD 同义合同一次，
  C29-F04/F06、C13-F06/F12、C14-F06/F07、C17-F03 与原 C10-F02/F06、C01-F22、C02-F17/F18/F20 直接合同。

真实代码必须读本题相关 consumer/helper、typed transport、VLESS builder、compiler，以及原 patch/save/preview 调用。
源与方向：`texts.outbounds → C29-F06 → 原 editGroup/formsEditKey → C29-F04 Save/PATCH → PatchService/F22/SQLite`
`→ 同库 Get → CompileFrozen 同次 Draft/Binding/Client → BuildNodeIR/C13-F06/F12 → C17-F03/C14-F06/F07 → 原完整回应`。
不在 Web 构造 wsSettings/grpcSettings，不引入第二状态源或最终 JSON 路径。

## 选择、输入输出及保真合同

唯一输入是当前 `texts.outbounds`。明确选择已有 `protocol=vless`、普通 `vless` 对象、实际
`transport.Kind=ws/grpc` 且 matching `WS/GRPC` 普通对象；实际 id/tag/protocol/transport/security Kind 只读。
沿 #2083 来源边界复用 `readVLESSUpstreamObjects` 或最薄同义读取：service_uuid absent/null/空串为空来源；
非空内部、双来源或非 string 来源不能自动转换、修理或显示秘密。普通 id 缺失/null/空不能成为额外 gate，原六字段可明确修复。
坏 JSON/目标或 matching arm 不是普通对象，仅保原输入并禁该编辑，不 seed 修复、不校正其他 arm/业务组合。

只写 `outbounds[].vless.transport.WS` 下五键，或 `.GRPC` 下八键，大小写取实际 Go carrier：

| arm/键 | Set 输入 | 保存/输出与客户端提示 |
|---|---|---|
| WS Host | 原样 string，可空 | 客户端请求 Host；legacy Headers.Host 解释交原 Core |
| WS Path | 原样 string，可空 | 请求路径，Core 路径/ed 解释不回写 Draft |
| WS Headers | map[string]string | 复用现 string 行控件，保空键/值；重复键末行取值，零行显式 `{}` |
| WS AcceptProxyProtocol | 明确 bool | 仅存储/输出；不声称出站客户端消费 |
| WS HeartbeatPeriod | uint32 `0..4294967295` | 秒，0 关闭；不额外限制有效运行范围 |
| GRPC ServiceName | 原样 string，可空 | 客户端 service/stream 名，不默认或改斜杠 |
| GRPC Authority | 原样 string，可空 | 客户端 authority |
| GRPC MultiMode | 明确 bool | 客户端 stream 模式 |
| GRPC IdleTimeout | signed int32 `-2147483648..2147483647` | 保存原值；原 renderer 非正值输出 0 |
| GRPC HealthCheckTimeout | 同上 signed int32 | 保存原值；原 renderer 非正值输出 0 |
| GRPC PermitWithoutStream | 明确 bool | 客户端 keepalive 行为 |
| GRPC InitialWindowsSize | 同上 signed int32 | 保存原值；原 renderer 负值输出 0 |
| GRPC UserAgent | 原样 string，可空 | 客户端 UA，不补浏览器默认 |

默认 Keep original：不写成员；Set value：只写明确输入；Unset：仅删该键。字符串不 trim/default，
整数只检查本次 Set 的 JSON 十进制整数表示/真实 Go 范围，复用 BigInt/lossless，未编辑 token 不校验重写。
未改 absent/null/空/false/0/unknown/精确大数、小数尾零、指数 token、其他字段/对象/arm/顺序与另三组文本均保持。
取消/no-op 原文本逐字不改，局部有效改动可沿现 stringify 改排版。Headers 不迁移/删 Host；signed 负值不提前 clamp。
折叠组只改可见性，不清值。入站同类字段的客户端专属提示不可原样搬为入站解释。

新 Submit 仅交原 editGroup/formsEditKey。所有实际受影响旧/新 Submit **包括 no-op** 互相失效，
两原 REALITY 生成 guard、目标/相关文本/Node/API/pending/Save/重读/恢复及失败保 local 沿现机制，不能另造失效框架。
Submit 本地、Save 中心、Compile 只读已保存值、显式 Push 才应用；完整 response/json/maps/trace 与原真实失败保留。
security/matrix/内部 RAW+REALITY gate 不变；原九字段与普通六字段保持，无 transport/security 切换、创建或新的 backend validator。
local 词法保真、typed DB 的 unknown/零值规范化、renderer 的方向/归零以及 Core 网络效果分别说明。

## 精确单写允许路径

Worker tracked 仅以下实现/受影响测试，需要才改：

```text
web/src/features/xray/OutboundVLESSTransportEditor.tsx
web/src/features/xray/outboundVLESSTransportFields.ts
web/src/features/xray/inboundTransportFields.ts
web/src/features/xray/outboundVLESSUpstreamFields.ts
web/src/features/xray/xhttpFields.ts
web/src/features/xray/InboundXMUXFields.tsx
web/src/pages/XrayPage.tsx
web/src/styles.css
web/tests/OutboundVLESSTransportEditor.component.test.mjs
web/tests/OutboundVLESSUpstreamEditor.component.test.mjs
web/tests/InboundTransportEditor.component.test.mjs
web/tests/XrayPage.component.test.mjs
```

本片无需 Go/API/types.ts/package/lockfile、旧内部 editor 或其他产品路径改动。普通同目录命名若确需 delta 由 PM 原位明确；
真正跨路径先给反证/必要性，不默扩。共享 Reference 只读。Worker 不改 tracked 文档；交付说明/Reference/命令与资源清单写自己
assigned `.local/vless-ws-grpc-form/{materials,worker}/`，允许最小 Go preparation source/browser runner、setup/README/input/oracle/输出及正常 ignored 构建产物。
PM 单写自己 assigned `.local/vless-ws-grpc-form/{pm,source}/`；Worker 不写 PM 输入/oracle/key，不写 shared 根或上级目录。

PM tracked 文档仅 assignment 指定的 PM16 README/PLAN/WEB/REFERENCE_NOTES/本合同、STATUS/ARCHITECTURE 本能力事实、
catalog 两格式 **C29-F04/F06** 的 `input/output/responsibility/test/paths/active_worker_task`，以及本次逐字原文/archive 索引。
两格式同文，其他字段/行、ownership/points/calls/edges/通用规则/PRODUCT 不变。current 原位替换失效安排，旧 #2083 证明按原边界保留；
影响在途行为的文档发布精确 commit/路径，Worker fetch/read/integrate 并回执，不假称分支自动同步。

## Reference 实读与最薄实现

PM 已 fresh 核两个共享 checkout clean/固定 commit，并亲读必要源码：

- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，`frontend/src/pages/xray/outbounds/transport/{ws,grpc}.tsx`，
  `OutboundFormModal.tsx` onOk→`formValuesToWirePayload`，`frontend/src/lib/xray/outbound-form-adapter.ts` 真实 stream 输出。
  采用明确字段分组/map 行；不采用 trim/default/整 wire 重建。其 gRPC 三字段不缩减 XUI 八字段。
- Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`infra/conf/transport_method.go:578–660` 的完整 Config/Build，
  `transport/internet/websocket/{dialer,hub,connection}.go` 的方向。采用类型及原 renderer 语义；拒绝 Core 的原地 Headers.Host 迁移/删字段。
- XUI 原 `InboundTransportEditor/inboundTransportFields` 与 `OutboundVLESSUpstreamEditor/helper` 为直接同类。
  可最薄复用字段定义/现 XHTTPField/fieldEdits/applyFields，不造通用 editor 框架，原入站提示/行为保持。

Worker 自己核这些必要源码、实际 caller/方向与采用边界，在随交材料记 commit/路径/hash；不以 PM 摘要代读。
未改 backend/Core 的 #2081 与 #2083 已验结论按版本复用，旧证据入口仅
`/work/xui/.local/vless-upstream-form/2083/PATH_MAP.md`；不重做旧 Core/VM/Push 矩阵。

## Worker 随交最小材料与 PM 独立亲验

Worker 随交最小可运行 source（README、setup、preparation、runner、实际断言），支持
`--repo <assigned Go module> --input <owner JSON> --run <不存在的新目录>` 及必要 `--go`。
可以复用 #2083 五原 source 后定向改成本结果，必须放调用者 assigned Go module 内，不能跨模块直接编译 internal imports。
不复制全项目、依赖、旧 DB/key/结果或重打旧包。依赖准备写明，普通认证目标从原 JSON Save 建立已有基线，不用 SQL seed 或 RawPatch 注入普通认证。

输入 schema 已由 PM 封存：原 preparation 的 Node/Client/Binding/内部保全与 DB/key/port 公共字段；
`targets[]` 每项 `{outbound_id,outbound_tag,fields,security,transport,edited_transport_fields}`，其中 `fields` 是保持的六连接值，
`transport` 是 baseline matching arm，`edited_transport_fields` 是本目标完整五/八键。`default_outbound_id` 明确入口出口，
`failure_outbound_id/failure_field/failure_action` 指定原六字段 editor 的一次真实认证失败/显式恢复。Worker 用自己不同 literal，
runner 不按 role 替换任何 PM 值。若 schema 对真实调用有反证，在未验收原任务给 PM 修正，不改封存 oracle 来迎合结果。

足够完成的证据：

1. 定向公共组件证明十三字段、Headers/bool/signed/uint、明确差异、presence/unknown/token、Cancel/no-op、相关坏 shape 保输入；
   同源页面新旧受影响 Submit/no-op 相互失效与两 REALITY guard、Save 失败保 local。受影响组件、typecheck、normal production build；无覆盖率或全库专项。
2. 正常 `web/build-production.sh` 的真实嵌入 SPA/Controller、新 SQLite/key：两个已有普通 WS/gRPC 目标经十三**实际控件**编辑→原 Submit。
   未 Save 完整 Compile 仍是旧值；原 Save 只目标 Document/version/time、版本 +1；另三组/六连接/security/内部与其他产物保持。
3. 停首个 Controller/browser，以同 DB/key 启动新 Controller/新 browser，十三 action 与真实 inputValue/map 行回读，
   再走原完整 Compile。审全十二字段/config/json/maps/每个 trace 与原 warnings，不只十三目标值或 PASS。
   baseline/saved 差异仅十三字段在 streamSettings 的准确派生，reopened/recovered 完整同 saved。
4. WS/gRPC 字段没有新增业务 validator；通过原六字段 editor 对指定普通目标 Unset encryption，经原 Save 后 Compile 真实失败、无 data/完整产物且纯读；
   同原表单显式 Set 原值、Save/Compile 恢复，原十三字段保持。不为制造失败改 backend 或增加穷举。
5. 观察完整实际 schema/全部表列行/BLOB，纯读/编辑/编译/两进程重开退出零写；Save 仅上述目标三列。
   原 GlobalClient UUID/HY2Auth/stat/Binding、独立非零 A/B/账本水位历史、其他 Draft/applied/revision/Task 保持。
   preparation 与正常 polling 的真实诊断/写入披露，不禁用产品机制或声称健康外部 Node。

PM 派工前独立封存 `pm/{preselected-input.json,preselected-oracle.json,controller-secret-key.txt}`，完整 hash 入口
`pm/preselection-hashes.json`。input SHA256 `3ae86ae2400c4945bf9d883d597d53ad01e7a5c80596fe575475a593b5d41cda`，
oracle SHA256 `03d0df585aa50475437cebb1c2d58d4a43c341c60dcd523592966146eb1f5545`。
不同 Iris 双目标与 Aster 保全 Node、独立入口/普通认证、新 DB/key；WS max uint32/完整 Headers/true，gRPC int32 最小负 timeout、
最大正 health、负 window、false/true、含空白原字符串。按 `(Tag,ID)` canonical 顺序的完整 config 与三 identity maps 已预选，
包括两个真实不可达警告；PM 后续独立解析全回应/全表差异并对封存 oracle，不能只复用 Worker 断言或代跑。

原输入/hash、执行 source/hash、命令、normal build/Controller logs、真实成功失败 HTTP、DB/schema、控件/关键截图/trace、完整 Compile/断言和 cleanup 结果随交。
私钥/key/敏感截图只限本地，不打印或提交 Git/GitHub。缺约定材料由同一未 accepted Worker 补，PM 不先验收后代开发。

## 正式生命周期与结束边界

PM `gpt-6.1-sol/max`，Worker 初始 `gpt-6.1-sol/high`、never/full：provider/同类 consumer/Reference 已清楚，有界 UI 用 current 默认档。
各用 capi 自有 HOME/CODEX_HOME/认证/sudo。原 create request/result、真实 thread/非空 turn/model-effort/权限/持久列表和启动回执入口
在 PM `source/worker-*`，取得后在原 Issue/消息箱登记，不用排队 ID 冒称真实运行。
统一箱 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`；本人/上级标识如首段。
首次 fresh 核环境/assigned detached HEAD/allowlist/列表后 status，重要事件先 attention 后沿原 ID 处理；操作取 WORKFLOW 对应章节。
scope checkpoint→Supervisor、Worker 首次真实集成→PM、PM 能力集成→Supervisor；是纠偏证据，无真实 gating 继续。

Worker 完整实现、可运行材料/资源交清后 delivered 并自然 final，不建 PR/合并、不自归档或等待验收。
PM 独立审/亲验、必要返修、唯一产品 PR 的 exact-head review/merge 和全部授权文档、原 Issue/领域 current、
Worker 业务验收/自然终态/精确 archive 读回及干净 detached 树正常回收。保必要 source 与成功失败原件一次、精确资源映射，关闭本人证明进程。
全部 PM-owned 目标完成才整体 delivered/final，PM 自身 assigned 树与唯一已合本地 branch 留 Supervisor。
本片无获准未完成债；TLS/REALITY 编辑、RAW/XHTTP/DownloadSettings、完整 Relay/Copy 仍由后继 owner，不能缩减原产品需求。
旧 Relay stack、独立文档 Supervisor、c002、PM17 refs/old-stack bundles、#2056 保全树及共享资源只读保持，不进入本链。

## PM 独立审查与生产亲验

PM16-2085 已独立审完整适用 spec/Reference、最终五产品文件和五最小可运行 source、实际输入/断言与边界。
实现提交 `d7cb2c7d3269579382b1a595dd7d412a701055a9`，父提交为 PM 文档 `850c0ce7`，在唯一 PM 产品分支 fast-forward 集成；
仅新增 editor/helper/组件测试及原页面接线/测试，无 Go/API/types/schema/依赖、旧内部 editor、业务删除或新失效框架改动。
三文档取得/实际 ff 集成回执、Worker 启动及固定 Reference source/hash 只在原任务材料保存。

PM 以派工前封存的 Iris WS+gRPC 双目标、Aster 保全 Node、新 DB/key、完整 literal config/maps oracle，
将已审五 source 原样置于本人 assigned Go module，安装独立依赖后亲跑正常 `web/build-production.sh`/嵌入 SPA。
真实十三控件→原 Submit→未保存完整 Compile 保 baseline→原 Save/完整 Compile→停止首 Controller/browser→
同 DB/key 新 PID/新 browser 十三 action/inputValue/Headers 行回读→原完整 Compile，通过。
同原六字段 editor Unset encryption→Save→Compile 真实 HTTP500/ok=false/无 data，经原表单 Set 原值/Save 恢复完整回应与十三控件。
Worker 以不同 Violet WS/Birch gRPC 和 Larch 保全 Node 跑通同链；其旧失败仅材料误认空 flow 必有键，按原 typed omitempty 修正断言，原件保留，产品未变。

PM 自写只读 `audit_literal.py` 不导入 Worker audit，直接比对原 sealed oracle：五成功阶段完整十二字段、全 config/json、三 identity maps、
null warnings、两原不可达 finding 和每个精确 trace pointer 一致；baseline=unsaved，saved=reopened=recovered。
完整差异仅 WS5/GRPC8 在 streamSettings 的准确派生，六连接/security/内部 RAW+REALITY、原 API/policy/routing/stats/身份值均保持。
WS max uint32、Headers 的 legacy Host/空键值/空白值/true 与 gRPC signed 最小负 timeout、最大正 health、负 window、false/true、原空白字符串均经实际控件保存回读；
负数仍在 Draft，只有原 renderer 输出 timeout/window 0。AcceptProxyProtocol 仅存储输出，不冒客户端消费，Headers.Host 不迁移。

全 46 schema 对象/22 表/42 行含 BLOB 亲核；16 pure 操作和重开/两次退出零写，四 Save 仅目标 Draft document/draft_version/updated_at，版本 2→3→4→5→6 各 +1。
GlobalClient UUID/HY2Auth/stat/Binding、非零独立 A/B/usage/watermark/history、另 Node/Draft、applied/revision/旧 Task 保持，
原 prepared A 的完整真实 parser envelope/counters 和 B 非零各列已独立核对。正常 polling 未禁用，PM 两进程保留 4+4 条 invalid-key SSH_AUTH 诊断，
sentinel 零连接；这不是健康外部 Node。两 Controller exit0/浏览器退出及 HTTP 端口释放已核。

PM 在该产品上亲跑新 transport、原 upstream、原 inbound transport 三公共组件、25 原入口双向 Submit 含 no-op/两 REALITY guard 的原页面 seam、
typecheck 及正常 production build，全部退出0；后者包含真实嵌入生产物。未改 backend/Core 网络按 #2081 固定版本复用，无 VM/Core/Push 重验或全库专项。
local 词法保真、typed unknown/omitempty 规范化、renderer 归零和 Core 网络效果分别限界；TLS/REALITY编辑、RAW/XHTTP/DownloadSettings、完整Relay/Copy仍后继。

PM 原件根 `/work/xui/.worktrees/pm16-vless-ws-grpc-form-2085/.local/vless-ws-grpc-form/`：
`pm/{preselected-input.json,preselected-oracle.json,preselection-hashes.json,audit_literal.py,literal-audit-result.json,preservation-literals.json,review.md,focused-commands.json}`，
`pm/run-iris-01/` 保原新 DB/key 的执行/完整成功失败 HTTP、全表/控件/trace/日志，`source/worker-materials/` 仅五最小 source；
必要 Worker 成功/失败原件保全及旧路径映射取 `source/PATH_MAP.md`，不复制依赖/cache/项目树。私密 input/key/DB/图像不入 Git/GitHub。
精确产品 PR/merge、Worker 业务验收/自然终态/归档、资源与远端 head 终态取 [#2085](https://github.com/wcyws/xui/issues/2085) 和原消息箱；
本正文不预写未来 merge/accept/archive。PM 整体交付及自己的树/本地分支由 Supervisor 核接续。
