# 已有 Hysteria2 出站客户端 TLS 十三字段 — #1922

## 结果与正式执行关系

合同 v1。完整原 assignment `/work/xui/.local/supervisor-hysteria-auth-20261008/next-product-assignment.md`，SHA256 `f46e100148a52457025479cf59ff000531b5cee8337d46a033ceaad12f07e55b`，PM/Worker 各自完整实读；本合同固定普通布局、随交材料与 PM 亲验，不替代来源。

integrating `PM16-1922` 直属 `SUPERVISOR`；唯一正式 `WORKER-PM16-1922` 直属 PM16-1922。任务 [#1922](https://github.com/wcyws/xui/issues/1922)，tracking [#5](https://github.com/wcyws/xui/issues/5)。唯一产品 branch `codex/pm16-outbound-hysteria-tls-1922`，产品源基线 `37b3bc02d4f516a9c9a17e602e77192d60210e62`；唯一 PR 由 PM 创建、独立验收及合并，永久 PM05/PM06/PM16 ownership 不变。

PM assigned `/work/xui/.worktrees/pm16-outbound-hysteria-tls-1922`；Worker assigned `/work/xui/.worktrees/worker-pm16-outbound-hysteria-tls-1922`，PM 从包含本冻结合同的提交分配 detached 树，不另开产品 branch/PR。Worker 小步验证提交，PM 串行集成；冻结 exact commit、真实 thread/turn/配置与首核回执留 #1922/#5 和本题 `.local/outbound-hysteria-tls/worker-created.json`。

Worker 初始 `gpt-6.1-sol/high`、never/full：provider 已闭合，现 lossless 控件、同页失效与原证明入口可复用，默认配置适合有界 UI 及最小材料适配。PM actual `gpt-6.1-sol/max`；root 自有 `HOME=/root`、`CODEX_HOME=/root/.codex` 原服务，不复制认证、不用辅助 agent。普通实现由 Worker 自主决定，实际难点变化按 DELIVERY 在原任务、原 thread 处理。

通信统一 `/work/xui/tools/role-mailbox/role-mailbox` 与项目 `/work/xui/.local/role-mailbox/venv/bin/python`，消息箱 `/work/xui/.local/role-mailbox/state.sqlite3` 不直读。标识与上级如上，取 [WORKFLOW 通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。首核本人实际非空 thread/turn/config、root 环境、assigned detached/HEAD/允许路径与持久列表，以 `status` 报理解及下一动作；首次真实集成报告 `checkpoint`，无阻塞继续。Worker 不接管领域文档或其他 owner。

可验收结果：当前 local 已有 Hysteria2/TLS 出站的十三成员实际控件 → 原 Submit/local → 原 Save → 同 DB/key 新 Controller、新浏览器十三实际控件回读 → 原 Compile；新表单保存编译的完整未改写产物在 pinned 官方 Core 正确叶证书 pin 取得专属 marker，仅同表单改错 pin 后新 Core/新连接证书拒绝且无 marker。全目标与必要产品/文档、唯一 Worker/Git/资源尾项完成才 PM delivered；本周期不追加非紧密目标，无未完成债。

## 唯一启动与直接合同

[docs/README](../../../README.md) 唯一链 → 完整 USER_REQUIREMENTS/DELIVERY → 本任务 Worker route；完整本 assignment、PM16 README 当前能力与 WEB 的 Typed Draft workspace、[draft-workspace-ui 完整消费合同](draft-workspace-ui.md#完整消费行为)。PRODUCT 完整取产品定义/P0/高级配置与用户身份/中心保存与节点应用/TLS allowInsecure/非目标/不可违反边界；ARCHITECTURE 总体框架/Xray 单一生成路径/依赖方向；CONFIG_FIELDS 传输与安全分层/Hysteria2 Outbound。catalog 完整 C29-F04/F06、C13-F07、C15-F02/F03、C17-F03，CSV/MD 同文核后读一次；[PM06 C15-F03](../../PM06/workers/C15-F03.md) 是有效 renderer 合同。提交/通信/收口取 GITHUB、WORKFLOW 对应动作，不加载全部旧任务或重跑已交矩阵。

真实链：C29-F04 当前 `texts.outbounds` → C29-F06 本表单 → 原 `editGroup('outbounds', value)` → PATCH typed Draft/SQLite `outbounds[].hysteria2.security.TLS` → preview.outboundCarriers/BuildNodeIR/C13-F07 → C17-F03/C15-F03(SideOutbound) → `tlsSettings`。现 provider 与 carrier 完整传递；所有 backend/API/types/renderer 只读。Web 不生成最终 Xray JSON，Compile 不连接 SSH。

直接实读源码：XrayPage、OutboundHysteriaEditor/outboundHysteriaFields、tlsFields/InboundTLSEditor、XHTTPField/xhttpFields；Draft document/types/patch/preview/frozen_compilation 与 repository/save 的相关真实输入链；outbound/hysteria2、compiler/outbounds、security/{security,tls,validation}.go 的适用完整函数。#1920 已交 endpoint/Auth/timeout 与入站身份/原产品证明按版本复用，不唤醒 accepted。

## 十三成员与普通布局

仅明确选择当前 local `protocol=hysteria2`、`hysteria2/security/TLS` 普通对象且 `security.Kind=tls` 的已有目标。身份 `id/tag/protocol/send_through/dependency_outbound_id`、相关 transport.Kind、hysteria2.version、transport.Hysteria.Version、security.Kind 只读并显示实际值含 absent/null/非法值；不 seed、修 Kind/版本、切协议或建对象替代坏 shape。只读 transport 不作为新业务 validator；原 Compile 判断组合。

沿现页面选择/打开/取消与 XHTTPField 控件，固定三个分组：

| 组 | 精确持久键与类型 |
|---|---|
| Client TLS | `ServerName` string、`ALPN` string[]、`Fingerprint` string；空 Fingerprint 显式表示 None，不默认 chrome |
| Certificate verification | `PinnedPeerCertSHA256` string、`VerifyPeerCertByName` string、`DisableSystemRoot` bool、`AllowInsecure` bool |
| Advanced TLS | `MinVersion` string、`MaxVersion` string、`CipherSuites` string、`EnableSessionResumption` bool、`CurvePreferences` string[]、`ECHConfigList` string |

分组折叠不清编辑，原值只读摘要与 Set 输入沿现控件；不新增通用框架。PinnedPeerCertSHA256 提示 pinned 官方 Core 接受 hex SHA256、逗号分隔多个 pin，由 Core 解释；仍是原 string，不引入数组/Base64 alias 或 Web 整套证书校验。版本/组合/Core 输入解释交原 provider。

1. 默认 Keep 完全不写；Set 仅明确值；Unset 仅删明确成员。string 不 trim/split/规范化/代填。ALPN/CurvePreferences 每行一个原 string、显式 Add/Remove，保空/重复/顺序、零行 Set=[]，不按逗号或空白拆分。动作切换保输入。
2. lossless 保未编辑 unknown/presence/absent/null/empty/false/0、对象顺序及精确 numeric token。Cancel/no-op 保原 local 文本。相关 hysteria2/security/TLS 坏 shape 保 JSON 并禁本表单；不扫描、修复无关字段，尤其不验证或编辑 Certificates/ECHServerKeys/RejectUnknownSNI。
3. 仅上述十三键可编辑。原 `RejectUnknownSNI/ECHServerKeys/Certificates` 保存原值、无控件、原 outbound renderer 不输出；endpoint/Auth/timeout/FinalMask、其他 arm、同级高级成员、其他出入站/组/默认绑定、身份/Binding/A-B/非零账本历史保持。
4. 原 renderer 共同六键 ALPN/min/max/CipherSuites/session/curves，加客户端六键 ServerName/Fingerprint/DisableSystemRoot/pin/name/ECHConfigList，按原 omitempty 输出。AllowInsecure=true 可 Save，原 Compile 返回真实 unsupported typed error 与零产物；同表单明确 false 恢复且无旧 wire。不得自动代填 pin/name 或放宽验证。local 词法保真与原 typed DB 零值/unknown/omitempty 规范化分别说明；不声称所有 TLS 成员均对 Hysteria 运行有效。
5. Submit 只原 editGroup，无 HTTP/持久/应用。新表单使用原 formsEditKey；十二旧表单及新 TLS 表单共十三个原新 Submit 含 no-op 双向失效，目标/text/Node/API/pending/Save/重读/恢复和旧异步生成 guard 保持。Save 失败保 local，Compile 读保存值；原 JSON/history/restore/Diff 及全部旧表单保持。无自动 Save/Push/探测/poll/retry/schema/API/依赖。

## 精确单写路径

Worker 产品路径仅 `web/src/pages/XrayPage.tsx`、新增 `web/src/features/xray/OutboundHysteriaTLSEditor.tsx`、`outboundHysteriaTLSFields.ts` 及同前缀必要子组件；现 `tlsFields.ts/xhttpFields.ts/InboundXMUXFields.tsx/outboundHysteriaFields.ts` 仅必要复用且保原行为；`web/src/styles.css` 仅本表单。测试仅 `web/tests/OutboundHysteriaTLSEditor.component.test.mjs`、`XrayPage.component.test.mjs` 与实际受影响上述共享控件原测试；`web/package.json` 只注册测试，不动新依赖/lockfile。不得写 Go/backend/API/types.ts/旧协议实现、删除业务/fallback/兼容代码。

PM 单写 `docs/pm/PM16/{README.md,PLAN.md,WEB.md,REFERENCE_NOTES.md,workers/outbound-hysteria-tls-form.md}`、`workers/draft-workspace-ui.md` 仅本 consumer；`docs/core/{STATUS.md,ARCHITECTURE.md}` 仅本能力/当前协调/剩余边界，不改独立框架/永久 ownership。catalog `active_function_ownership.csv/FUNCTION_CONTRACTS.md` 仅 C29-F04/F06 的 input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract；原 F04→F06/Go edges 未变，不改其他行/owner/points/edges。必要 current/完整合同随唯一产品 PR，不为最后 SHA 再开文档 PR。

本题全部 ignored 证明、创建/通信/材料与成功失败 source/run/DB-key/binary/cache/TMP/profile/deps/rawsymlink 仅各 assigned `.local/outbound-hysteria-tls/`；正常 build ignored 输出保原实际路径并纳入资源映射。共享 root、旧包、他人工作树/未提交成果、指定保全只读不动。冲突 keys 为 XrayPage、formsEditKey、上述共有字段控件及两 catalog 行。发现前提不成立给直接反证与最小调整，PM 决定原范围技术，跨范围/ownership/关键业务沿 PM→Supervisor，不先扩路径。

## Reference 与证明材料

PM 已亲读且核固定版本：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 TLSConfig/Build (`infra/conf/transport_security.go`)、`transport/internet/hysteria/dialer.go` TLS consumer、`transport/internet/tls/config.go` verifyPeerCert/GetTLSConfig；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/schemas/protocols/security/tls.ts`、`pages/xray/outbounds/security/tls.tsx`。共享只读源在 `/work/xui/reference_projects/{Xray-core,MHSanaei__3x-ui}`，Worker 各自实读，采用/拒绝取 [本次 Reference](../REFERENCE_NOTES.md#已有-hysteria2-出站客户端-tls-1922)，不复制参考业务代码。

旧 #1920 `pm-final/` 可读 `/work/xui/.local/supervisor-hysteria-auth-20261008/pm-final/`；原 runnable source 在该包 `pm-preserved/pm-tree.tar` 精确成员 `./.local/outbound-hysteria-auth/source/{env.sh,seed.go,snapshot.py,browser.mjs,run.py,README.md,inventory.py}`。仅选择性取 source 到本题 assigned 材料并最小适配，旧成功/失败运行资源不复跑、不全量解包、不恢复旧 Role。原 README 入口/14 migrations/全表快照/同 DB-key 新进程新 profile/完整 Compile 响应字节与新 Core 证明可复用。

Worker 随实现交自身 `.local/outbound-hysteria-tls/source/` 可运行 source/输入/脚本与 README、命令、前提、限制和每次失败 attempt。沿原项目 Python 的 `source/run.py --repo <assigned> --run-root <assigned>/.local/outbound-hysteria-tls/<new-run>` 入口；默认正常 `web/build-production.sh`、新 SQLite、持久 SecretCodec、完整 Chrome/Playwright 资源均本题 local。不硬编码 Worker 路径，不修改生产代码制造证明条件。PM 在自身新 run-root 亲跑同入口，先独立读所有 source/输入/断言。

最小证据：

1. 公共新组件与原 XrayPage 定向证明十三成员、Keep/Set/Unset、string 行空重复顺序/零行、取消/no-op/presence/numeric token、相关 shape 和十三原新表单双向 no-op 失效/原异步 guard；正常 typecheck/build 与实际受影响测试。不加旧 SQL500/Auth/入站 TLS/REALITY/SSH/VM/高级 TLS 运行矩阵。
2. 正常 production embedded SPA、现 production migrations 与全新 SQLite：十三实际控件表达 → Submit → 原 Save；正常退出首 Controller/浏览器，同 DB/key 新 Controller 与新浏览器 profile/页面，十三 actual inputValue/selectValue/逐行值回读（不是 DOM 摘要）→ 原 Compile 精确共同/客户端键与 side-filter。AllowInsecure=true 真实 Compile 失败无产物，再同表单明确 false Save/Compile 恢复。
3. Read/Cancel/no-op/Submit/Compile 全 schema/表零业务写；Save 仅目标 Draft Document/version/time 且一次版本递增。其他 Node/Draft、原 arm/高级字段、Client/Binding/A-B、准备的非零账本/历史 Task/revision/applied 保持。normal polling 的预备不可用 SSH key/零连接 sentinel 隔离与限制如实披露。
4. 全十三表达/编译与 pin 运行效果分开。新表单显式设置正确上游叶证书 hex pin，Save/Compile 的完整原响应 Compiled.JSON 字节无改写直接跑 pinned 官方 Core；经合法 managed inbound 身份、指定 HY2 outbound 与准备的证书/Auth/endpoint/路由取得本题专属 marker。必要运行参数准备变化须经本表单明确完成并披露；不要求全字段同时具有运行效果。
5. 正负 pair 之间仅同新表单把 pin 改成格式合法错误 hex，Save/Compile；新 target/probe Core 进程及新连接返回证书验证拒绝、无 marker 且 hit 不增加。比较完整正负产物仅 pin 不同，记录原响应/文件/运行前后 digest 与真实 target→HY2 upstream→marker 消费，排除直连、硬编码替代或编译后注入 TLS。不得再做错误 Auth 负控。仅证明本地完整编译产物消费，不称 Push/SSH/Node 部署、公网性能或可靠性。

PM 独立读完整固定 diff/provider-consumer 与材料输入/断言后亲跑上述关键路径；证据足够即验收/合并，缺材料由原未 accepted Worker 补齐，不由 PM 长期代开发。

## 交付与资源收口

Worker 最后交 exact head/小步 commit 顺序、actual paths、验证命令/结果、source/输入/限制/全部失败 attempts/完整资源清单，再 delivered 与自然 final，不等验收。PM 形成能力集成证据向 Supervisor checkpoint 后无阻塞继续唯一产品 PR、必要文档/catalog、#1922/#5 与独立 acceptance。

PM 核 Worker 最新自然 final/completed/error=null、无执行及空队列后才 accept；archive 前 fresh 核、精确 thread archive 并原 cwd archived 列表读回。全部成功失败资源清单须 path/type/mode/size/digest/rawsymlink，正常 build ignored 映射保全；完整原树/Git admin/bundle 与清单逐项核后正常回收干净 Worker 树及唯一产品远端/本地 branch。PM 全目标及 PM-owned 尾项闭合才 delivered/自然 final，完整 PM 原树留 Supervisor 保全回收。只等下级无独立工作时自然 final，由重要事件接续；独立 owner、保全与旧 accepted 不动。

## PM 独立验收与交付

PM 在固定产品 `b5de2b3daa5181bc64439386afbe6556a0121529` 独立完整读六路径 diff、原 Save/typed DB/preview/IR/renderer provider-consumer 与七文件 proof source/准备输入/断言，无范围或合同缺陷；产品与 Worker `5ddbd2827544e398f6f4e46e46dee9029f01cf05` 逐字节一致。Worker 已读并集成 PM 纯文档 `d5ddda7c`，精确回执保留原 instruction tls1922-doc-sync-001。

PM 自身 `.local/outbound-hysteria-tls/pm-run/fresh-01` 默认 `source/run.py --repo <PM assigned> --run-root <fresh-01>` 重新正常 npm ci/build/staging/embedded executable，未跳 build；14 production migrations/新 SQLite/持久 SecretCodec、首 Controller PID1509286 正常停止后同 DB/key 新 Controller PID1509479/新 Chrome profile。十三实际 inputValue/select/行值回读与原 Compile 精确六共同/六客户端键、server-only 三成员不输出通过；ALPN/curves 空项重复顺序、name/ECH 原空白、AllowInsecure true Save 后 HTTP500 INTERNAL_ERROR/零产物与同表单显式 false Save/Compile 恢复通过。

21 组全 schema/14 表快照比较：16 次 Read/Cancel/no-op/Submit/回读/Compile 零写、5 次 Save 仅目标 Draft Document/version/time 且版本各 +1；其他 Node/Draft、原 server-only/endpoint/Auth/timeout/FinalMask/其他 arms/组、身份 BindingA-B/准备的非零账本/历史 Task/revision/applied 保持。normal polling 未变，准备的不可用加密 SSH key 在解析阶段拒绝，TCP sentinel 零连接。

运行消费与全字段表达分开：同表单明确改为可用于本次探针的 ALPN/curves、空 Fingerprint/name/ECH 后原 Save/Compile，未改写完整响应 `data.json` 字节直接交官方 `v26.7.28@5ca6f4b7` Core（binary SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`）。正确叶 pin 新 target PID1509723/probe PID1509737 经原 managed inbound/路由→受认证 HY2 upstream 得专属 marker/curl0/hit1。仅同表单改为错误合法 hex pin、Save/Compile，新 target PID1509946/probe PID1509959/新连接原证书拒绝/curl52/无 marker，累计 hit 仍1；两完整产物仅 pin 不同，前后摘要相等。正产物 SHA256 `6d49b26696250311181f6716d96b0ff8b356522faba82398d99079649ff060ba`，负产物 `87f01ec3ac36795d3ed67aa5f144e03b7acf72e630dbcf0de1889f37d730e4c5`。无编译后 TLS 注入或产物修改、target direct bypass、旧错 Auth 重演、Push/SSH/Node 部署或全部字段运行/公网可靠性声明。

PM typecheck、`npm --prefix web run test:outbound-hysteria-tls` 与 `node web/tests/XrayPage.component.test.mjs` 通过；组件证明十三字段/presence/逐行/lossless/Cancel-no-op/相关 shape 及全部十三原新表单互相 no-op 失效、Save 失败保 local、原 text/目标/Node/API/pending/re读/恢复与旧生成 guard。HTTP 为模拟；真实 SQLite/Compile/Core 证据由上述独立默认 production run 承担。运行 source 与 Worker 成功 source 七文件逐字节相同。

准备输入是新 DB/key/证书/Auth、managed identity/Binding/路由/原 debug raw_patch、nonzero ledger/history、孤立本地 upstream/probe/marker/无效 SSH key；不能把这些当自动生成或 Node 产品行为。保全全部成功/失败 attempts/source/DB-key/binary/deps/cache/TMP/profile/ignored build/rawsymlink，Worker 完整清单 20733 项由 PM 逐项核摘要与原链接，业务进程均正常停止。原私密材料只在 assigned `.local/outbound-hysteria-tls`，公开记录只放路径、摘要、结果。独立验收证据、精确唯一 PR/review/merge、Worker accept/自然 final/archive/原 cwd 列表及完整资源/Git 收口只取 #1922/#5 终包，不另开文档 PR记录生命周期 SHA。
