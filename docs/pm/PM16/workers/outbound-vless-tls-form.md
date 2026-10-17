# 已有普通 VLESS 上游客户端 TLS 十三字段表单 #2087

合同 v1。integrating `PM16-2087` → 唯一直属 `SUPERVISOR`；唯一正式 `WORKER-PM16-2087` → 本 PM。
任务 [#2087](https://github.com/wcyws/xui/issues/2087)，领域 [#5](https://github.com/wcyws/xui/issues/5)，
[首派前公开周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6230720599)。Function C29-F04/F06；
复用 C13-F06/F12、C15-F02/F03、C17-F03，不增 Function、调用边或永久 ownership。
唯一产品分支 `codex/pm16-vless-tls-form-2087`，产品基线 `5e95cfd65a8d7f12e3a230e39a2f4ffad6f6db9e`。
PM assigned `/work/xui/.worktrees/pm16-vless-tls-form-2087`；Worker assigned
`/work/xui/.worktrees/worker-pm16-vless-tls-form-2087`，detached 于本合同首次提交，提交返回 PM 集成，无第二产品分支/PR。

## 结果、用户要求与结束边界

正常 Xray 页面明确选择已有普通 VLESS/TLS 上游，十三客户端 TLS 成员真实控件 → 原 Submit/local → 原 Save
→ 同 DB/key 新 Controller、新 browser 十三实际控件回读 → 原完整 Compile 精确消费保存值。
`AllowInsecure=true` 可保存、原 Compile 真实失败/零产物，只有用户同表单明确 false 才恢复。
PM 独立审 spec/diff/真实链及可运行材料，亲跑关键路径，同唯一 PR 完成必要文档/catalog、review/merge、
Worker 业务验收/自然终态及必要资源收口，全部 PM-owned 目标完成才 delivered/自然 final；PM 自己的树由 Supervisor 收口。
归档机械尾项独立登记，不作为未被实际 gating 工作的等待门槛；不追加非紧密目标，无获准未完成债。

唯一能力指派只读 `/work/xui/.local/supervisor-vless-tls-form-20261017/assignment.md`，SHA256
`13e0c744307bab4ea2394cf97abce3e558c20677f549547ef07f859b6f834d43`。
短路径、小改动、普通技术先读 Reference 自主择优；没有业务/fallback/兼容删除或辅助 agent 授权。
不复制认证，不输出或提交秘密。限流由直接管理者沿原 thread/原配置 push 接续，不替代或无限重试，新显式停令优先。
旧 #2081/#2083/#2085 按未变版本复用；#1936 RAW+REALITY 五客户端成员已有入口，不能称缺失或重派。
其余 REALITY/XHTTP/gRPC 编辑、RAW/XHTTP/DownloadSettings、组合切换、完整 Relay/Copy 仍原 owner 后继，不缩减总需求。
独立文档 Supervisor、accepted Roles、共享根/c002/PM17 refs/old-stack bundles/#2056 指定树均不动。

## 唯一启动与完整适用合同

`docs/README.md` → 完整 USER_REQUIREMENTS → DELIVERY 规定范围 → 本 Worker route。
通用 Role/配置/并发/生命周期仅 current DELIVERY，提交取 GITHUB，创建/通信/收口取 WORKFLOW 对应完整动作章节。
各执行者自己读适用 spec/provider/Reference，不以本冻结或既有验收代读：

- PRODUCT 产品定义、Controller 运行交付、P0、高级配置与用户身份、中心保存与节点应用、中转入口身份与内部凭据、
  TLS allowInsecure/pinned 映射、非目标及不可违反边界；A/B/历史仅保全，不重验旧流量功能。
- CONFIG_FIELDS 传输与安全分层及 9.2 VLESS；ARCHITECTURE 总体框架、Xray 单一生成路径、依赖方向。
- catalog C29-F04/F06 本结果与完整原 local/Save/失效语义、C13-F06 两来源/F12 组合、C15-F02/F03、C17-F03；
  CSV/MD 同文核后读一次，不加载无关已验矩阵。PM06 `workers/C15-F03.md`、C17-F03 Final contract/Downstream boundary；
  PM05 `workers/vless-upstream-draft.md` 普通身份/provider 完整合同；PM16 `workers/outbound-vless-upstream-form.md` 六字段/来源/失效、
  `draft-workspace-ui.md` 完整消费行为、`outbound-hysteria-tls-form.md` 十三成员/local/renderer 合同。旧 HY2 网络与旧生命周期不成为新增门槛。
- PM16 README 当前任务/领域合同、PLAN、WEB 的 Typed Draft workspace、Draft API 与 Production executable；
  原用户要求提醒摘要取本文件，不递归加载全部 PM/历史。

## 输入、十三成员与保留行为

唯一输入当前 `texts.outbounds`。明确选择已有 `protocol=vless`、普通 `vless` 对象，沿 #2083 reader 支持的
RAW/XHTTP/WS/gRPC matching transport 对象，`security.Kind=tls` 且 `security.TLS` 普通对象。
沿原来源：`service_uuid` absent/null/空串为空来源；非空内部、双来源、非 string 不转换。
普通 `id` absent/null/空不增加打开 gate，仍可经原六字段明确恢复。
identity/实际 Kind 只读，不 seed/修 shape/切 transport-security/生成凭据；坏 JSON 或相关 shape 保输入禁本编辑，不修无关字段。

三个普通分组复用现 TLS/XHTTP 控件，不造通用 editor/schema：

| 分组 | 精确 `outbounds[].vless.security.TLS` 键与类型 |
|---|---|
| Client TLS | ServerName string、ALPN string[]、Fingerprint string |
| Certificate verification | PinnedPeerCertSHA256 string、VerifyPeerCertByName string、DisableSystemRoot bool、AllowInsecure bool |
| Advanced TLS | MinVersion string、MaxVersion string、CipherSuites string、EnableSessionResumption bool、CurvePreferences string[]、ECHConfigList string |

默认 Keep 不写；Set 只明确值；Unset 仅删所选键。string 不 trim/split/default chrome/none/pin/name。
ALPN/CurvePreferences 逐行 Add/Remove，保空/重复/顺序，零行 Set=[]；折叠及动作切换保输入。
Cancel/no-op 原文不变；局部更改沿现 lossless stringify，未改 presence/null/empty/false/0/unknown/精确 number token、
其他所有 arm、完整 stream 与另三文本保持。local 词法保真、typed DB 规范化、renderer 输出及网络含义分开。
原 server-only Certificates/RejectUnknownSNI/ECHServerKeys 只保留不编辑，SideOutbound 仍过滤。
原共同六键与客户端六键沿 renderer omitempty 输出；AllowInsecure true 仍原 typed 错误/零产物，false 无旧 wire，
不自动代填 pin/name。pin 是 Core 解释的 hex SHA256 原 string，可提示逗号多 pin，不采用参考面板 Base64 提示或 Web pin 校验。

原六连接、WS/gRPC、RAW+REALITY 九字段及其他全部表单保持。
新表单只用原 `editGroup/formsEditKey`；实际全部原新 Submit 含 no-op 双向失效，两 REALITY 生成 guard 保持。
text/目标/Node/API/pending/Save/重读/恢复/失败保 local 沿原机制。
Submit 零 HTTP/持久；Save 才持久；未保存 Compile 仍旧值；显式 Push 才应用。
不增第二状态源、API/provider/schema/依赖、自动 Save-Push、探测、失效框架或业务 validator。

## 真实链与 Reference

`C29-F06 控件 → C29-F04 texts/editGroup → 原 PATCH typed Document → PatchService/F22 Save`
`→ 同 DB/key Get → CompileFrozen 一次冻结 Draft/Binding/Client → preview 原完整 VLESS carrier`
`→ BuildNodeIR/C13-F06/F12 → C17-F03/C15-F03(SideOutbound) → C17-F01 原十二字段 config/json/maps/trace`。
PM 已实读原 Hysteria TLS editor/helper、普通来源 reader、typed security/renderer、Patch/Frozen/Save/HTTP 与直接映射。
Worker 自己读本题相关完整函数及真实 XrayPage、shared 字段/列表控件，Go/backend 全只读。

固定只读源 `/work/xui/reference_projects/Xray-core`，commit `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：
`infra/conf/transport_security.go` 完整 TLSConfig/Build 明确 allowInsecure removed、hex pin、客户端字段及原值解释。
3x-ui `/work/xui/reference_projects/MHSanaei__3x-ui`，commit `2730e4d071ae7d05225d44930463fccfa89b630e`：
`frontend/src/pages/xray/outbounds/security/{tls,reality}.tsx`，采用明确客户端分组/控件，不采用默认值、别名或 Base64 pin 提示。
旧 Core/网络证明仅按未变 #2081 和同 renderer #1922 复用，不运行旧网络/VM/Push 矩阵，不声称全部高级 TLS 运行效果。

## 精确单写路径

Worker tracked 仅需要才改：

- 新 `web/src/features/xray/OutboundVLESSTLSEditor.tsx`、`outboundVLESSTLSFields.ts`。
- `web/src/features/xray/outboundHysteriaTLSFields.ts` 仅必要字段定义复用且保 HY2 行为；
  `tlsFields.ts`、`outboundVLESSUpstreamFields.ts`、`xhttpFields.ts`、`InboundXMUXFields.tsx` 仅必要既有 helper/控件。
- `web/src/pages/XrayPage.tsx`；`web/src/styles.css` 仅本表单。
- 新 `web/tests/OutboundVLESSTLSEditor.component.test.mjs`；`XrayPage.component.test.mjs`；
  `OutboundHysteriaTLSEditor.component.test.mjs`、`OutboundVLESSUpstreamEditor.component.test.mjs`、`InboundTLSEditor.component.test.mjs` 实际受影响才改。

不用 package/lockfile、Go/backend/API/types 或旧内部 editor 改动。新测试直接 `node web/tests/...` 运行即可。
本合同及 README/PLAN/WEB/REFERENCE_NOTES/STATUS/ARCHITECTURE、catalog 两行精确六字段、用户原文索引由 PM 单写，同唯一产品 PR。
Worker 不写 tracked 文档，交付事实放自有 ignored 材料，由 PM 核后归入本合同。
实际跨路径需求先给必要性/具体反证；业务删除/真实范围或 ownership/用户取舍沿 Worker→PM→Supervisor。

ignored 新 source/input/oracle/DB/key/run/profile/cache 只各自 assigned `.local/vless-tls-form/`，正常 ignored build 输出沿原路径登记。
Worker `materials/` 为最小可运行源，`worker/` 为自身不同输入/原件；PM `source/`/`pm/` 为独立输入/亲验/生命周期，互不写对方材料。
#2085 旧源唯一入口 `/work/xui/.local/vless-ws-grpc-form/2085/PATH_MAP.md`，#2083 对应
`/work/xui/.local/vless-upstream-form/2083/PATH_MAP.md`；仅取适用五文件源到本 assigned Go module 最小适配，不改原件、复制 DB/key/旧输入或整个项目/依赖。

## Worker 随交与 PM 独立亲验的最小证据

Worker 交可运行 `materials/{README.md,setup.sh,prepare.go,audit.py,run.py}` 或同等最小入口，支持
`--repo <assigned Go module> --input <JSON> --run <不存在的新目录>`、必要 `--go`，正常 `web/build-production.sh`。
输入 `targets[]` 每项含原 `fields/transport/security` 和完整 `edited_tls_fields` 十三成员，支持一目标即可；
PM 预选一个 WS+TLS，Worker 用自己不同 gRPC+TLS。保旧 snapshot/migrations/preparation，无新实验室。
`failure_field=AllowInsecure/failure_action=set/failure_value=true/recovery_value=false`；不制造 validator。

1. 真实 production embedded SPA/Controller、生产 migrations、新 SQLite-key。预备 Node/入口 Client/Binding/内部 arm、
   非零独立 A-B/账本水位贡献历史、另一 Draft/applied/revision/Task。普通受验上游由原 JSON Save 建立，非 SQL seed/RawPatch 注入。
   准备前提、正常 polling 保持和 invalid-key/sentinel 隔离诊断分列，不伪造健康 Node 或关闭组件冒正常生产。
2. 十三实际 action/value/string-row 控件 → 原 Submit；未 Save 完整 Compile 等于 baseline；原 Save 只目标 Draft document/version/time 各 +1。
3. 正常退出第一 Controller/browser；同 DB/key 新 PID/new browser profile，十三 actual inputValue/select/每行回读，
   原完整十二字段 Compile、config/json、全部 maps/warnings/validation/trace 与 literal oracle 相符，reopened=saved。
4. 同表单 AllowInsecure true → Save → 原真实 Compile HTTP 错误/无 data、产物且零写；明确 false → Save → 完整 Compile 恢复 saved，
   不代填 pin/name。仅这一真实失败/恢复，不加旧认证/SQL/网络矩阵。
5. Read/Cancel/no-op/Submit/Compile/重开与退出全实际 schema/表/列/行/BLOB 零写；四次 Save 仅目标三列/version+1，
   其他 arm/stream/server-only/三组/身份Binding/独立 A-B 历史/其他 Draft/applied/revision/Task 保持。
6. 定向组件证明完整十三成员、Keep/Set/Unset、列表空重复顺序/零行、折叠/动作保输入、Cancel/no-op/lossless/presence/相关 shape/来源边界；
   实际受影响公共原新 Submit 含 no-op 双向失效、两 REALITY guard，typecheck/正常 production build。HTTP 组件证据与真实生产链分列。

随交 README 前提/输入/原命令/source hash/build 与 Controller log/完整成功失败 HTTP/Compile/DB 快照/actual 控件/trace/截图/退出结果；
失败 attempts 原件保留。PM 先亲读 source/input/断言并核自己的完整 oracle，再自己运行，不以 PASS 文本或数量代判断。
约定材料缺项交原未 accepted Worker 补齐，不由 PM 长期代开发证明。完成即证据够用，不扩大测试。

## PM 派工前独立输入与正式运行

PM 已在自有 assigned `.local/vless-tls-form/pm/` 封存独立 Orchid WS+TLS 十三值、Maple 保全 Node、
新入口/上游/内部三种互异认证、新 DB/key、完整 literal baseline/saved config/三 maps/validation/trace oracle。
源 `preselect.py` 不导入产品或 Worker 断言；哈希 `preselection-hashes.json`。
input SHA256 `0fc9ef4434316e063f2669b3f25df366ae338ed00df7891c640750681882db6f`；
oracle SHA256 `abced696a4fda0369f21c3e015f041be2ad8b979d4ccf398b806a1cf6c9cf135`。
参数保空白、ALPN/curves 空项重复顺序、bool、所有字符串与原 server-only，不冒网络可用性；秘密仅本地受限文件。

PM actual Sol/max；Worker 初始 `gpt-6.1-sol/high`、never/full：有界 consumer、provider/同类控件与可复用材料已清楚，默认足够。
capi 自有 HOME=/home/capi、CODEX_HOME=/home/capi/.codex、sudo；无辅助 agent。
消息箱 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`；Role/parent 如首段。
按 [通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑) 首核实际来源/env/非空 turn/model-effort/权限/assigned 基线和持久列表后 status；
Worker 首次真实集成 checkpoint→PM，PM scope/能力集成 checkpoint→Supervisor，报告不是审批，无 gating 继续。
Worker 完成完整结果/原件与进程执行权交清后 delivered/自然 final；PM 独立终验/合并/验收/精确 close/archive 及必要原件保留后回收干净 Worker 树。
只待必要下级结果且无独立工作时，登记具体依赖自然结束，由原事件接续；不循环等待维持 active。

## PM 独立审查与生产亲验

本结果在 [PR #2088](https://github.com/wcyws/xui/pull/2088)交付普通 VLESS/TLS 三组十三客户端字段 consumer；精确 merge、Worker 业务验收/原生终态/归档和资源事实沿 [#2087](https://github.com/wcyws/xui/issues/2087)/原消息箱记录。这里记录已经观察到的产品结果，不预写生命周期终态。

实际五个产品路径为新 `OutboundVLESSTLSEditor.tsx`、`outboundVLESSTLSFields.ts`、原 `XrayPage.tsx`、新组件测试和原页面定向测试。helper 直接复用未改 HY2 TLS 十三定义、普通 VLESS reader 与既有 lossless apply；页面只挂原 `texts.outbounds/editGroup/formsEditKey/pending`。没有 Go/backend/API/schema/依赖改动或业务删除。来源、相关 shape、只读身份/Kind、server-only 保存过滤和原 renderer 行为均保持。PM 完整审产品 diff、真实 provider-consumer、固定 Reference、五份材料源及实际输入/断言，未用 Worker PASS 文本代独立判断。

PM 从 assigned module 内五份最小源安装新本地依赖，使用上节派工前封存的 Orchid WS+TLS input/完整 literal oracle、新 DB/key 亲跑正常 `web/build-production.sh`，实际 production embedded SPA 和 Controller 经生产 migrations/原 HTTP/SQLite：

- 原 JSON Save 建立普通目标，真实 Cancel/no-op 保原文；十三 action/value/string-row 控件明确 Set，折叠往返保输入，原 Submit 零 HTTP/DB 写。未 Save 的完整 Compile 等于 baseline。
- 原 Save 保存十三值；同 DB/key 的不同 Controller PID、新 browser profile 从保存值打开十三实际控件并逐项读取 `inputValue/select/string rows`，空白、空行/重复/顺序、三个 bool 均与独立输入一致。
- PM 自写检查不导入产品或 Worker oracle：baseline/unsaved/saved/reopened/recovered 五份原完整十二字段响应逐字段符合派工前封存的完整 literal config/json、API/policy/routing/stats、三 identity maps、warnings、原不可达内部 finding 和完整 trace；baseline=unsaved，saved=reopened=recovered。连接/WS/完整 stream/Mux/Sockopt、内部凭据和 server-only 三成员存储保持，出站仍按原 omitempty/SideOutbound 输出。
- 同表单仅 AllowInsecure false→true，原 Save 成功，原 Compile 真实 HTTP500，通用 `INTERNAL_ERROR/internal error`，无 data/产物且零写；显式 true→false 再 Save 后恢复完整成功响应，不合成 pin/name。原 TLS renderer 的 AllowInsecure guard 未改。
- 全实际 schema（46 sqlite_master 对象）/22 表/42 行/列/BLOB 均观察。四次 Save 仅目标 document/draft_version/updated_at 且各 version+1；全 Document 允许差量仅普通基线建立、十三 TLS 键、一次 true 与一次 false。纯读取/编辑/Compile/两启动/两正常退出零写，另一 Draft/身份/Binding/独立非零 A-B 水位贡献历史/applied/revision/Task 保持。两 Controller exit0，端口释放，sentinel 零连接。

准备使用真实 migrations/配置/SecretCodec/Node/Draft/Client/Binding/revision repositories。applied/旧 succeeded Task 是明确历史前提；正常 polling 保持启用，两 Controller log 的原 `SSH_AUTH/ssh: no key found` 来自本题刻意无效的加密 SSH key、发生于拨号前，与前台保存/生成结果分列。这不证明外部 Node 健康或新应用。

本题最小入口为各 assigned `.local/vless-tls-form/` 内五源 `README.md/setup.sh/prepare.go/audit.py/run.py`。PM 只取五源并逐哈希比对，置于本人 Go module 后运行：

```sh
bash "$material/setup.sh"
PLAYWRIGHT_BROWSERS_PATH="$material/browsers" "$material/venv/bin/python" "$material/run.py" \
  --repo "$assigned_repo" --input "$sealed_input" --run "$new_run" --go /usr/local/go/bin/go
```

`--run` 和 input.db_path 必须新且不存在，key 为本人的新持久 key；source、cache/profile、DB/key 和全部成功/失败原件仅本地。PM 原件索引为 `pm/acceptance.md`、`source/material-intake.json`、`pm/run-01/commands.json`/source-material-binary manifests、完整 HTTP/*-response/DB snapshots/actual-controls/PNG/两 browser traces、`pm/run-01/pm-independent-check.json`、`pm/run-01/cleanup.json`。后续保全位置由原任务 PATH_MAP 映射，秘密不打印/提交。

PM 亲跑新 TLS、原 HY2 TLS/普通 VLESS 组件、实际页面 26 旧入口双向 Submit/no-op 和两 REALITY generation guards，以及原 Save 失败保 local、text/pending/reload/restore/Node/API 失效 seam、typecheck 和正常 production build 均通过；页面 HTTP 模拟与上面的真实链分别记证。初次并行组件的 Vite HMR 端口诊断保留，三个相关检查顺序重跑后干净通过。

PM 额外核对脚本先后正确停止于两条超出原合同的断言：要求通用 API 错误暴露内部原因、要求 typed union 不出现原非活动 null arms。实读原 API/transport.Config/SecurityConfig 后只修这两条本地断言，初版/修订版 script/log 与理由保留；产品、材料、输入、封存 oracle 和生产运行原件不变。最终独立全量检查通过，不将准备或断言修正冒充产品变化。

Worker 以不同 Juniper gRPC+TLS 输入完成同一正常 production run；PM 核过五源/全部 138 件必要原件的 hash-size-mode，重审其五阶段完整原响应、四次全库 Save 差量、十三实际控件和失败/退出原件。五份最终源与 PM 已亲读亲跑版本逐字相同；仅补强列表 Keep/Set 与无关 arm 保全测试，PM 集成后再跑该测试通过，运行时代码未变。

本片只证明真实 UI→原 typed 保存→同库实际控件→完整 Compiler 消费。未改 #2081/#2083/#2085/#1936 依版本复用；没有新 Core/VM/Push/网络矩阵或全部高级 TLS 运行效果声称。其余 REALITY、RAW/XHTTP/DownloadSettings、组合切换与完整 Relay/Copy 继续原 owner；无获准未完成产品债。
