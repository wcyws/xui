# 已有七 P0 出站 Mux / XUDP 四字段表单 — #1930

## 目标、版本与执行者

合同 v1。原指派基线 `697f80926331c2b4fbbd11022da3469e0ac1006b`；按直属上级指令 `supervisor-pm1930-enable1928-1699d0b1` 已实际读取并快进集成 `1699d0b1f9455da2d9583e96c0eb1f429b1e2a1a` 的 DELIVERY 空闲等待与唤醒 / WORKFLOW 收尾短等，产品范围不变。Worker 从含本合同及该版本的冻结提交分配，精确提交和真实启动回执在 [#1930](https://github.com/wcyws/xui/issues/1930) / [tracking #5](https://github.com/wcyws/xui/issues/5) 与 PM `.local/outbound-mux-form/worker-created.json`。

唯一 integrating `PM16-1930` 直属稳定 `SUPERVISOR`；唯一正式 `WORKER-PM16-1930` 直属 `PM16-1930`。PM assigned `/work/xui/.worktrees/pm16-outbound-mux-form-1930`，唯一产品 branch `codex/pm16-outbound-mux-form-1930`；Worker assigned `/work/xui/.worktrees/worker-pm16-outbound-mux-form-1930`，由 PM 从冻结合同提交分配 detached 树，返回小步已验证 commits，不建第二分支或 PR。PM 独占 Worker 联系、指导返修、独立验收、唯一产品 PR 合并与完整子链/Git/资源收口；永久 PM05/PM06/PM16 ownership 不变。

一个可验收结果：用户明确选择当前 local 的已有 Freedom/Blackhole/VLESS/Hysteria2/SOCKS5/HTTP/WireGuard 出站，通过同级 `outbounds[index].mux` 四控件编辑，原 Submit/local → Save → 同 DB/key 新 Controller 与新 browser profile 全部实际控件回读 → 原 Compile 按 tag 输出顶层 mux。无需手写这四字段 JSON。只证明 UI、中心持久和原 Compiler 消费；不声称七协议/flow 的运行兼容、上游支持、复用/UDP443效果、性能或 Node 部署。无获准未完成债。

Worker 初始 `gpt-6.1-sol/high`、never/full：主要难点为原 lossless 控件的 int16 表示及同 local 状态接线，成熟 provider 和可复用生产材料使任务有界，采用 DELIVERY 默认档；实际难点变化按原 thread 自然新 turn 处理并记录，不中断重建。PM 实际 `gpt-6.1-sol/max`，root 自有 `HOME=/root CODEX_HOME=/root/.codex` 原服务，不复制认证、不用辅助 agent。

通信仅 `/work/xui/tools/role-mailbox/role-mailbox`，解释器 `/work/xui/.local/role-mailbox/venv/bin/python`；消息箱 `/work/xui/.local/role-mailbox/state.sqlite3` 不直读。本人/直接上级标识如上，操作取 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。首核真实非空 thread/turn/config/权限、root 环境、assigned detached/HEAD/allowlist 与持久列表后 status 返回理解/安排及实际所读/集成的 1699d0b1/冻结合同版本。首次真实集成证据 checkpoint 报 PM，无阻塞继续。普通实现等待自然结束；收尾取已启用的 [收尾短等](../../../core/CODEX_ROLE_WORKFLOW.md#收尾短等)，不能用于等待 checkpoint。

## 完整适用来源与真实调用链

原始只读指派 `/work/xui/.local/supervisor-outbound-sockopt-20261008/next-product-assignment.md`，不写共享根。启动唯一为 assigned [docs/README](../../../README.md) → 完整 USER_REQUIREMENTS/DELIVERY → 本 Worker route；PM current/WEB Typed Draft workspace 与 Production executable、PRODUCT 产品定义/P0/高级配置与用户身份/中心保存与节点应用/中转入口身份与内部凭据/非目标、ARCHITECTURE 总体框架/单一生成路径/依赖方向、CONFIG_FIELDS 传输分层/相关七出站完整适用内容。

catalog C29-F04/F06、C16-F09、C17-F03 的 CSV/MD 共同字段核同文后完整读一次；F09 MD 原无 paths/Worker task，不当作差异。PM 已核 `.local/outbound-mux-form/catalog-same-text.json`。具体 provider 合同取 PM06 `workers/C16-F09.md` 与 `C17-F03.md` 的有效合同、PM05 各七 typed builder 的适用字段/边界及实际源码。原同源编辑完整消费行为取 [draft-workspace-ui](draft-workspace-ui.md#完整消费行为) 与 [outbound-sockopt-form](outbound-sockopt-form.md#全字段表示与冻结交互)，只复用有效交互，不继承旧矩阵/派遣或范围。

真实链：C29-F04 当前 `texts.outbounds` → C29-F06 新 consumer → 原 `editGroup('outbounds',...)` / PATCH → typed `drafts.OutboundConfig.Mux` → `preview.outboundCarriers` → `BuildNodeIR` / 原七协议 builder 保 Mux → C17-F03 在协议分支之后统一调用 C16-F09 → 原顶层 `mux`。没有 Web 最终 JSON、第二生成路径、API/schema/backend/renderer 改动；Mux 不是 XMUX，不放 streamSettings 或协议 arm。

既有合法协议输入为证明前提。VLESS 仍 RAW+REALITY 与系统内部 `service_uuid`，不生成、替换或暴露为普通 Client 身份。所有 endpoint/Auth/security/FinalMask/Sockopt/XMUX、未选目标/其他协议 arm/其他三组保持，不扫描修复无关 arm；id/tag/protocol/send_through/dependency_outbound_id 实际原值只读，不创建、删除、复制、重排或切协议。

## 四字段与完整交互

| 精确同级 mux 成员 | 本次 Set 表示 |
|---|---|
| enabled | bool，明确 true 或 false |
| concurrency | 精确 signed int16：-32768..32767，十进制 JSON 整数 |
| xudpConcurrency | 精确 signed int16：-32768..32767，十进制 JSON 整数 |
| xudpProxyUDP443 | 原 string；提示 reject/allow/skip，允许显式任意字符串与空字符串 |

- Mux 对象默认 Keep，原 absent/null/对象完全不写；Use 只复用原对象或从 absent/null 建空 `{}`；Unset 只移除本目标 mux。四成员各默认 Keep/Set/Unset：Keep 不写，Set 仅本次明确值，Unset 仅删所选键。Use 不 seed enabled/8/16/reject，不因 enabled=false 删除其他成员。
- int16 沿原十进制 JSON integer/BigInt 范围/LosslessNumber 输入，不接受加号、空白、小数、指数或前导零，不截断范围、不归零。仅本次 Set 检查表示和范围；未编辑非法 scalar/unknown/presence/false/0/null、所有数值 token 保持。字符串不 trim、规范化、替换未知值或 seed；空 policy 在 local 和已保存 Draft 保空，仅原 renderer 输出 reject。
- 原 mux 非对象时保原 JSON 并禁相关表单、明确说明，不自动修复/删除。对象/成员动作切换及折叠保暂存输入；Cancel 和 Submit no-op 保 local 原文逐字不变。明确差异经 lossless 局部回写，仅所选同级 mux；原列表顺序、未知成员、全部未编辑字段/其他三组保持。
- Submit 只原 editGroup，清旧 validation/preview/Diff。新表单纳入原 formsEditKey，全部十五原表单与本题共十六编辑器 Submit 含 no-op 双向失效；原异步 REALITY 两生成 guard 及 target/text/Node/API/pending/Save/重读/恢复失效保持，迟到输入/响应不覆盖新目标。原 JSON/history/restore/Diff 继续可用，core/raw 独立编辑边界保持。
- 原 Save 失败保 local；Save 才中心持久，Compile 读取后端保存值，显式 Push 才应用。无自动 Save/Push、polling/retry/上游探测、通用表单框架或新依赖。界面简短说明实际使用取决于目标 Core、协议及上游，保存/编译不表示已应用。
- local 词法保真与原 typed 保存区分：scalar 零值填充、unknown 剔除、null 归零及 absent/null mux 值型对象化仍原 provider；不冒称 DB 原文保真。原 RenderMux 输出全部四字段且 disabled 保原其他值，只空 policy 输出归一 reject，不回写 Draft；非法 policy 仍 typed error/C17-F03 整体 nil 产物/HTTP 真实失败，通过同表单显式纠正合法值恢复。

无业务/fallback/历史兼容删除授权。前提错误须给原假设、反证、影响与最小调整；原范围技术由 PM 原位决定，跨目标/ownership 交 Supervisor，关键业务/未授权删除经上级请用户。

## 精确允许路径与冲突

Worker 产品仅 `web/src/pages/XrayPage.tsx`；新 `web/src/features/xray/OutboundMuxEditor.tsx`、`outboundMuxFields.ts`；现 `xhttpFields.ts`、`InboundXMUXFields.tsx` 仅四字段 int16 支持/原控件复用，`outboundProxyFields.ts` 仅必要已有解析复用；`web/src/styles.css` 仅本表单；新 `web/tests/OutboundMuxEditor.component.test.mjs`、现 `XrayPage.component.test.mjs` 及实际受影响原控件测试；`web/package.json` 仅注册测试。无新依赖/lockfile，所有 Go/backend/API/types.ts 及其他实现只读。Worker tracked 文档仅本页末本人证据，其他文档 PM 单写。

PM 单写 `docs/pm/PM16/{README.md,PLAN.md,WEB.md,REFERENCE_NOTES.md,workers/outbound-mux-form.md}`；`workers/draft-workspace-ui.md` 仅本 consumer；`docs/core/{STATUS.md,ARCHITECTURE.md}` 仅本能力/当前协调/剩余边界。catalog CSV/FUNCTION_CONTRACTS 仅 C29-F04/F06 的 input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract，C16-F09 仅 test 新增间接 UI 证据入口。共同字段同文；C29-F04→F06 和 C17-F03→F09 直接边不变，不改 edges/owner/points/其他行。精确 SHA/生命周期在 Issue，不另开文档 PR。

冲突键：XrayPage local.outbounds/formsEditKey、共享 xhttpFields int16 表示及上述 current/catalog 字段；无同题 writer。所有新材料在各自 assigned `.local/outbound-mux-form/`，正常 ignored build 产物列实际映射；共享根/旧包/STATUS 指定保全与独立 #1927/PR1928、#1919/#1918 及其他 owner 不接管。#1926 和全部旧能力/完整资源不重验解包，accepted 不唤醒。

## Reference 起点与取舍

PM 实读本地固定源码；Worker 独立实读适用内容并在本人证据记录 commit/文件/采用和拒绝理由，不能冒用原回执或复制外部源码。Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`infra/conf/xray.go` 的 MuxConfig/Build、OutboundDetourConfig/MuxSettings 消费；`app/proxyman/outbound/handler.go` 初始化与 Dispatch。采用四字段 bool/int16/int16/string、出站同级位置及真实行为边界；运行初始化和 UDP443 分支只说明不应把编译成功称运行兼容，不引入网络矩阵。

3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/pages/xray/outbounds/transport/mux.tsx`、`OutboundFormModal.tsx` 接入、`outbound-form-helpers.ts` 的 isMuxAllowed、`frontend/src/lib/xray/outbound-form-adapter.ts` 的 muxFromWire/muxAllowed/保存条件。采用独立 Mux 四字段分组；拒绝默认 8/16、-1..1024 截断、unknown 替 reject、disabled/协议/flow 下隐藏或丢 mux。保 XUI 七 typed provider/原 renderer 合同，表单不推断兼容矩阵。

## 随交材料、最小证明与收口

Worker 随交 `.local/outbound-mux-form/source/{README.md,run.py,env.sh,seed.go,browser.mjs,form-input.json,snapshot.py,inventory.py}` 及本题必要轻量辅助 source、product-paths/attempts/delivery/inventory 入口。只读复用 `/work/xui/.local/supervisor-outbound-sockopt-20261008/pm-final/source/` 的八份轻量源码并在新任务路径最小适配；不拷旧 DB/key/cache/binary/PASS，不解包旧大 tar。交清输入、断言、实际命令/结果和失败尝试、所有资源映射。PM 审 source/输入/断言后只复制必要 source 到本人同名目录，亲跑：

```sh
/work/xui/.local/role-mailbox/venv/bin/python .local/outbound-mux-form/source/run.py --repo "$PWD" --run-root "$PWD/.local/outbound-mux-form/run/pm-01"
```

默认 normal `web/build-production.sh` → compile-time embedded SPA/正常 Controller、当前生产 migrations、新 SQLite/持久 SecretCodec；不替生产装配、不拦截 HTTP 制造成功。normal polling 保持，预备 Node/Core/API/身份/协议输入、不可用 SSH key 与 TCP sentinel 的隔离及其限制如实披露，无 Core/Push/SSH/VM/网络矩阵要求。HOME/CODEX_HOME 仍 root 原环境，所有 task cache/tmp/profile/deps 留 assigned，正常 ignored build 输出列实际位置。

公共组件最小证明：七种已有目标同级正确写回、全部四字段/完整 signed int16/原 policy/对象与成员 presence/token/Cancel-noop/相关 shape、十六新旧编辑器 Submit 含 no-op 双向失效与旧生成隔离；normal typecheck/build 和实际受影响组件。HTTP 模拟与真实 production 分列，不追加旧 TLS/Auth/SQL500/网络矩阵。

Production 一次七目标持久场景：在同一合法 Draft 逐个用实际四控件修改，再一次原 Save；覆盖 bool 两态，int16 正/负/0/-32768/32767，reject/allow/skip 与空 policy。两 process/browser 正常退出后，同 DB/key 新 Controller、新 profile 逐目标打开新表单，用全部实际值控件 `inputValue` 或 `checked` 回读并记录（不能从 Original 摘要/JSON 推定）；原 Compile 按 tag 精确核每个顶层 mux，其他完整产物/maps/trace 保持。一次非法 policy 经同表单 Save 后原 Compile 必须真实失败、无产物，显式同表单改回合法值 Save/Compile 恢复。

复用全表/schema 快照：纯打开/Cancel/no-op/Submit/Compile 与 normal shutdown 零 DB 写；每次 Save 仅目标 Draft Document/version/updated_at 且 +1，created_at/applied、其他 Node/Draft、全部协议 arm/内部身份、Client/Binding、独立 A/B 政策与两 Client 非零账本/历史/Task/revision 保持。local token/presence、typed DB 和 renderer 输出三个边界分别断言。必要证据足够立即收口。

Worker 完成本人实现/验证/source/全部资源清单及进程收尾，提交本人证据后 delivered，随即简短自然 final。PM 独立完整 diff/provider-consumer/材料断言审查、亲验能力 checkpoint 无阻塞继续，必要 current/catalog 与产品同唯一 PR；PM 合并/Issue/tracking 后核最新自然终态/error=null/无在途或续跑队列 → accept → 再次 fresh → 精确 archive/root 原 cwd archived 列表读回。须等 delivered 退出时，仅原消息 ID 一次 settle，超时保留原待办由既有检查接续，不轮询/重派。

完整保全 Worker 原树全部成功失败 source/run/DB-key/binary/cache/tmp/profile/deps/ignored/raw symlink/空目录及 Gitadmin/fullhistory，逐项核 path/type/mode/文件 size-digest/rawlink 后 normal 无 force 回收。整个能力与 PM-owned 尾项闭合才 PM delivered/简短自然 final，PM 完整原树留 Supervisor 保全回收。

## Worker 证据

唯一正式 `WORKER-PM16-1930` 已在指定 clean detached `c44d6c18` 核真实持久 thread/非空 turn、Sol/high、never/full/root 原环境，完整任务 v1 与已集成 `1699d0b1` 收尾规则实际取读；产品提交 `3171d698`。新增已有七 P0 同级 Mux 四字段表单，只复用原 lossless/XHTTPField、十进制 BigInt 范围与 formsEditKey，原 Submit/local、Save、Compile/显式 Push 分工保持。无 backend/API/schema/依赖/身份变更、业务删除或未完成债。

Worker 独立实读 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/xray.go` MuxConfig/Build/OutboundDetourConfig 消费与 `app/proxyman/outbound/handler.go` 初始化/Dispatch，以及 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 Mux 控件、OutboundFormModal 接入、isMuxAllowed 和 outbound-form-adapter 的 muxFromWire/muxAllowed/保存条件。采用出站同级四字段独立分组，拒绝默认 seed、窄范围截断、未知替换和 disabled/协议/flow 隐藏丢值。原 Draft→preview.outboundCarriers→BuildNodeIR/七 builder→C17-F03/C16-F09 实链保持；Reference 与当前链/CSV-MD 共同字段核验入口在本人 `.local/outbound-mux-form/checkpoint.md`、`startup/`。

公共组件（HTTP 模拟）与 typecheck 通过：七目标/四成员、完整 int16 表示范围、任意/空 policy、对象成员 presence/未编辑 token/Cancel-no-op/相关 shape/暂存输入；XrayPage 全十六表单双向 no-op、两种 REALITY 旧生成隔离及原 Save 失败保 local、Node/API/pending/重读恢复。实际受影响的原 XHTTP/出站 Sockopt 组件通过。首次工作区测试因新增测试回调错误等待故意挂起的生成请求，由 Worker 终止该次测试，修正回调后完整重跑通过；原日志保留，未改产品或伪报成功。

Worker 仅一次默认正常 `web/build-production.sh`/embedded SPA/生产 14 migrations/新 SQLite 验证通过：同一合法七协议 Draft 的七组四字段实际表单共同一次 Save→同 DB/key 新 Controller/全新 browser profile 的 28 实际值控件和 35 动作控件全部 inputValue 回读→按 tag 精确顶层 Mux Compile；bool 两态、int16 正负/零/边界、三 policy/空 policy 仅输出 reject、一次原非法 policy HTTP500/无产物与同表单显式纠正恢复通过。39 浏览器比较中 36 pure/3 Save，另两次正常 shutdown 全 schema/14 表精确保全；每 Save 仅目标 Document/version/updated_at 且 +1，七出站原顺序/完整其他产物 maps/trace/协议 arm/internal service 身份/其他 Node Draft/Client-Binding/A-B 非零账本及历史保持。生产在实现已写入但尚未提交的原工作树运行，原 summary 真实观察 HEAD=c44d6c18；随后产品原样提交为3171d698，未篡改旧观察。PM 亲跑源另增加构建前源摘要，Worker 对最终有序目标断言回放全部41对持久快照通过。

本人 assigned `.local/outbound-mux-form/source/` 随交八份可运行源码与 form-input（仅指定旧轻量源码适配，不复制旧 DB/key/cache/binary/PASS）；实际入口 `/work/xui/.local/role-mailbox/venv/bin/python .local/outbound-mux-form/source/run.py --repo "$PWD" --run-root "$PWD/.local/outbound-mux-form/run/pm-01"`。`delivery.md`、`attempts.json`、`product-paths.json`、`inventory-summary.json`/`inventory.jsonl` 为命令/所有尝试/全部资源及 normal ignored build 映射入口；`run/worker-01/` 保留实际执行源码/原结果/私有 DB-key/profile/cache/deps，原两 Controller 和 browser 正常退出、无本人验证进程，树交 PM 保全。只证明 UI/中心持久/原编译消费，不称七协议/flow 运行兼容、上游或 Mux/XUDP 网络效果/性能/Node 应用；normal polling 与无效 SSH key/TCP sentinel 隔离及 typed/local/renderer 边界见 source/README。首次集成 checkpoint 已经由统一消息箱交 PM，无阻塞继续；PM 独立验收/产品 PR/完整资源收口尚归 PM，不由 Worker 声称完成。

## PM 独立验收与交付

PM 独立完整审查 Worker 九个产品路径及本人证据路径、原七 builder/Draft carrier/C17-F03/C16-F09 调用链和八份 runnable source/准备输入/真实断言。仅共享控件增加 int16 表示、导出原对象判断及新增同级表单，未改 provider、Go/API/schema/types/lockfile/依赖/协议或身份；未删除业务。PM 与 Worker 分别实际读取并集成获准 `1699d0b1` 章节，前者先冻结合同后分配唯一 Worker，后者的真实取读/环境回执已核，未以共享部署或通知替代全链证据。

PM 在本人 assigned 树以本合同命令默认构建，一次 `run/pm-01` normal production 亲验通过。构建前真实 HEAD 与六产品 source 摘要、normal binary 摘要落 `build-inputs.json`/`summary.json`；八 source 复制字节与 Worker 最终 canonical source 相同。七个合法准备目标的 actual 四控件共同 Save，同 DB/key 新正常 Controller/新 browser profile 的 28 实际值及 35 动作控件逐一 `inputValue` 回读，截图与 `actual-control-readbacks.json` 留存；bool 两态、int16 正负/零/完整边界、reject/allow/skip/空 policy 和 disabled 保成员通过。原 Compile 按七 tag 精确输出顶层 mux，恢复这些 mux 子树后完整 config/json/maps/warnings/validation/trace 与基线精确相同；空 policy 在 local/DB/实际控件保空，仅输出 reject。非法 policy 经同表单 Submit/Save 后原 HTTP500 INTERNAL_ERROR 无 data/UI 产物，同表单显式改回合法值 Save/Compile 恢复。

36 次浏览器 pure 与两次正常 shutdown 保完整 schema/14 表精确不变；三次 Save 仅目标 Draft Document/version/updated_at 且 version 每次 +1。created_at/applied、另一 Node/Draft、Clients/Bindings、独立非零 A/B policy 与两 Client 非零账本/watermark、history/Task/revision、七出站原顺序/协议 arm/内部 service 身份/advanced sibling 均保持。全部输入是合法预备配置，normal polling 未替换；本题生成无效加密 SSH key 在 TCP 前失败，sentinel 零连接，两正常 Controller 返回 0、两 browser 关闭。此隔离不计 Bootstrap/Core/Push/SSH/VM/Node 应用或运行网络证据。

PM typecheck/正常 production build、新 Mux/原 XHTTP/出站 Sockopt 与 XrayPage 公共组件通过。十六表单双向 Submit/no-op、原两 REALITY 生成隔离、Save 失败保 local 和 target/text/Node/API/pending/Reload/Restore 的证据使用 HTTP 模拟，与 production 分列。PM 首次旧 XHTTP 测试名写反为不存在路径，原日志保留，按真实路径补跑 exit 0；不将该批末行退出码当全部通过，未重跑已通过无变化项。Worker 首次测试回调停滞、原生产运行未提交时 HEAD 及后续 source 差异保留其本人记录，不冒用旧成功。

PM 证据统一在本人 `.local/outbound-mux-form/pm-{product-review.md,source-review.json,acceptance.md,proof.json,attempts.json}`、组件日志、`source/` 与 `run/pm-01/`；Worker 原最终包与完整资源入口按上段取读。能力 checkpoint 已沿直属链提交，后续不等审批；必要 current/catalog 与产品同唯一 PR。精确 PR/合并、Worker 最新自然终态/accept/再次 fresh archive/root cwd archived 读回、全树/Gitadmin-fullhistory 逐项保全及 normal 回收事实只落 [#1930](https://github.com/wcyws/xui/issues/1930) / [#5](https://github.com/wcyws/xui/issues/5) 和 PM task 材料。整个能力与 PM-owned 尾项闭合才 delivered，自身完整 PM 树留 Supervisor。只证明新 UI、中心持久与原 Compiler 消费，不称所有协议或 flow 运行兼容、上游支持或 Mux/XUDP 网络/性能效果。
