# 现有出站 FinalMask 入口接入 VLESS RAW+REALITY — #1940

当前普通 VLESS RAW/XHTTP/WS/gRPC matching 扩展由唯一新 [#2107完整合同](outbound-vless-upstream-finalmask-form.md)消费原同一 FinalMask 入口；本文件原已交范围/验收证据保持，旧Role/周期不恢复。

## 结果、职责与版本

integrating `PM16-1940` 直属稳定 `SUPERVISOR`，任务 [#1940](https://github.com/wcyws/xui/issues/1940)、tracking [#5](https://github.com/wcyws/xui/issues/5)，涉及 C29-F04/F06。唯一产品分支 `codex/pm16-outbound-vless-finalmask-1940`，PM assigned `/work/xui/.worktrees/pm16-outbound-vless-finalmask-1940`，原基线 `dfd18d27c59036db8274af053ccfdebdb70b3d40`。合同 v1，冻结提交取本文件所在提交及原 Issue 启动回执。

唯一正式 `WORKER-PM16-1940` 直属 PM，在 `/work/xui/.worktrees/worker-pm16-outbound-vless-finalmask-1940` detached 于冻结提交实现并返回小步提交，不建第二产品 branch/PR。初始 `gpt-6.1-sol/high`、never/full、root 自有原 HOME/CODEX_HOME；新增 VLESS nested 目标与共享状态是难点，typed provider/完整控件现成且工作有界，默认配置适用。真实 thread/非空 turn/config/持久列表与取得版本回执落 #1940 和 PM `.local/outbound-vless-finalmask/`，不预写成功。

原指派 `/work/xui/.local/supervisor-outbound-vless-20261008/next-product-assignment.md` SHA256 `79464904ab43c992c3875426ac4ec820f9fd97333e9809d861a480ef96e4303d` 已全文读核。PM 本人 `01a11b16-e25d-75f3-9d37-9e7a96381c63`、非空 turn `01a11b16-e35c-7901-b243-23afee6fedfe` 实际 Sol/max/root 环境/assigned clean branch-HEAD/持久列表已核，全局 config 默认与本 turn 显式配置分开。通信仅用 `/work/xui/tools/role-mailbox/role-mailbox` 和 `/work/xui/.local/role-mailbox/venv/bin/python`，共享消息箱 `.local/role-mailbox/state.sqlite3` 不直读。Worker 首核 status、首次真实集成 checkpoint，完整本人交付后 delivered/final；PM 冻结及亲验 checkpoint 无阻塞继续。操作取 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)，职责及自然终态/验收取 [DELIVERY](../../../core/DELIVERY.md)。

## 启动与真实调用链

沿 [docs/README](../../../README.md) 唯一链→完整 USER_REQUIREMENTS/DELIVERY→本任务作为 Worker route；PM 另取 PM_INDEX/PM16 README 当前目标。读 WEB 的 Typed Draft workspace 有效交互和 Production executable；PRODUCT 产品定义/P0/高级身份/中心保存应用/中转入口身份与内部凭据/非目标，ARCHITECTURE 总体/唯一生成路径/依赖方向，CONFIG_FIELDS C16.2/VLESS Outbound，catalog C29-F04/F06、C13-F06/C17-F03/C16-F05/F06 完整适用合同。CSV/MD 共同字段核同文读一次；PM 同本产品对齐两行 Paths/Worker task，不改其他 owner/edge。

真实链：C29-F04 `texts.outbounds`→C29-F06 原 FinalMask 入口→原 `editGroup('outbounds',...)`/PATCH→typed `OutboundConfig.VLESS.FinalMask`→`preview.outboundCarriers`/BuildNodeIR/C13-F06→C17-F03→C16-F06/C16-F05→`streamSettings.finalmask`。现 VLESS builder 的 RAW+REALITY/internal service_uuid 限制和深复制保持，HY2 原 nested consumer 保持；无新 Go 直接边或第二最终 JSON 来源。

旧 #1936 九连接字段/#1924 HY2 FinalMask 及未改入站控件只复用已交行为，不重验、不继承旧 Role/allowlist/资源矩阵，不唤醒 accepted。完整 Relay/内部凭据创建生命周期、其他 VLESS transport/协议/advanced、WARP/Profile、创建删除复制、Core 网络/Push/Node 部署、独立治理不是本题。无获准未完成债。

## 完整产品合同

1. 最小扩展**现有一个出站 FinalMask 入口**，明确选择当前 local 已有 protocol=vless/vless 普通对象、transport.Kind=raw、security.Kind=reality 且 matching Reality 普通对象；HY2 可选与原行为保持。只写所选 `outbounds[index].vless.final_mask`，HY2 仍 `hysteria2.final_mask`，不写 outbound 同级 final_mask。不创建出站、切协议/Kind、补 VLESS/transport/security arm 或修无关 shape，不新建并列表单框架。内部命名/必要复用由 Worker 决定。
2. final_mask/quicParams/udpHop/ports/interval 默认 Keep 不写；显式 Use 复用原对象，absent/null 只建空对象，Unset 只删所选键。TCP/UDP/ports.range 默认 Keep，Use 复用列表或显式 []；Add 仅空对象、Remove 仅选中条目，稳定行保编辑及空/重复/顺序。不 trim/split/dedup/排序/seed。QUIC 未启用不实例化，折叠和动作切换保输入。
3. mask.type 原 string；TCP 提示 fragment/sudoku/header-custom/xmc，UDP 提示 salamander/mkcp-legacy/header-custom/xdns/xicmp/noise/sudoku/realm，未知原值保留，支持性归原 validator。settings 可选任意 opaque JSON，Set 只做 lossless JSON 语法检查，接受 object/array/string/number/bool/null，保内部 unknown/精确 numeric token，不解释键、不限制 object、不随 type 清值。
4. QUIC 完整十四原键：congestion/debug/bbrProfile/brutalUp/brutalDown/udpHop/initStreamReceiveWindow/maxStreamReceiveWindow/initConnectionReceiveWindow/maxConnectionReceiveWindow/maxIdleTimeout/keepAlivePeriod/disablePathMTUDiscovery/maxIncomingStreams。string 原样、bool 显式 true/false、四 windows 精确 uint64、三个 time/stream 精确 int64。udpHop.ports.range 有序 {from,to} 两端 uint32，interval.from/to 为 int32。精确十进制整数不经 JS Number 舍入，不引 wire range-string/新 udphop type/额外 flags。只检本 Set 表示/Go 范围；业务 congestion/profile/bandwidth/window/timeout/interval/streams 归原 validator/Core。
5. id/tag/protocol/send_through/dependency_outbound_id、实际 transport/security Kind 只读；service_uuid 不新增显示/编辑/生成/Client 入口。九连接字段、Reality server-only 四成员、RAW、sockopt/xmux/mux、其他 arm/组/顺序、身份/Binding/独立 A-B 政策与非零账本历史保持。未编辑 presence/null/unknown/false/0/数字 token 保持，Cancel/no-op 原 local 逐字不变。只核相关对象/list/row shape，坏 shape 保 JSON 并禁相关表单，不扫描修复其他 arm。
6. Submit 只原 editGroup 并清 validation/preview/Diff；新增 VLESS 选择共用原 formsEditKey，全部既有表单含 no-op Submit 相互失效和两个原生成 guard 保持。target/text/Node/API/pending/Save/重读/恢复沿同一入口，不能独立副本绕过。原 JSON/全部表单/history/restore/Diff 保持。Save 失败保 local，Save 才中心持久，Compile 读保存值，原显式 Push 才应用；无自动 Save/Push/探测/重试/polling 变更。
7. local lossless 词法/presence 保真不承诺 typed DB 字节相同；原 typed Go 零值/null/unknown 剔除、settings RawMessage 与 renderer 空数组/nil QUIC 省略分别如实说明。UI/持久/Compile 不证明 mask settings/Core 运行有效、QUIC/跳端口网络作用或完整 Relay。
8. 无业务/fallback/历史兼容删除授权。错误前提给直接反证及最小调整，普通技术由 PM 原位处理，跨目标/ownership 沿 Supervisor，关键业务/未授权删除才沿原链请用户。

## 精确允许路径与单写者

Worker 产品：`web/src/features/xray/OutboundHysteriaFinalMaskEditor.tsx`、`outboundHysteriaFinalMaskFields.ts`；`web/src/pages/XrayPage.tsx` 仅必要入口文案/接线。同目录 `finalMaskFields.ts`、`InboundFinalMaskLists.tsx`、`InboundFinalMaskQUICFields.tsx`、`outboundVLESSConnectionFields.ts`、`outboundProxyFields.ts`、`outboundHysteriaFields.ts`、`xhttpFields.ts`、`InboundXMUXFields.tsx` 仅必要复用、保原行为。`web/src/styles.css` 仅本入口需要。测试：现 `web/tests/OutboundHysteriaFinalMaskEditor.component.test.mjs`、`XrayPage.component.test.mjs` 及实际受影响控件原测试；`web/package.json` 仅确需注册测试，无新依赖/lockfile。全部 Go/backend/API/types.ts 及其他实现只读，不重构无关内容。

Worker 只在本任务末追加本人证据，不改 PM 正文/current/catalog；临时可运行材料只写本人 assigned `.local/outbound-vless-finalmask/` 和正常 ignored 产物。PM 单写 README/PLAN/WEB/REFERENCE_NOTES/本任务、draft-workspace-ui 仅本 consumer、旧 outbound-hysteria-finalmask-form 仅必要入口路由；STATUS/ARCHITECTURE 仅本能力/当前协调/剩余边界，CSV/MD 仅 C29-F04/F06 的 input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract。owner/points/其他 row/edges 不变。冲突键：XrayPage.local.outbounds/formsEditKey、共享 FinalMask 入口/控件、两 catalog 行。永久 PM05/PM06/PM16 ownership、独立 owner/指定保全保持。

## Reference：各自实读

共享 checkout 只读：`/work/xui/reference_projects/Xray-core` 固定 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`infra/conf/transport_finalmask.go` loaders/Mask/QuicParamsConfig/FinalMask 与 `transport_internet.go` FinalMask Build；`MHSanaei__3x-ui` 固定 `2730e4d071ae7d05225d44930463fccfa89b630e`，`frontend/src/lib/xray/forms/fields/FinalMaskField.tsx`、`schemas/protocols/stream/finalmask.ts`、`pages/xray/outbounds/OutboundFormModal.tsx` 适用打开/编辑/接线。核字节与 commit 相同后实读，PM 已完成，取舍见 [Reference notes](../REFERENCE_NOTES.md#现有出站-finalmask-入口接入-vless-rawreality-1940)。Worker 本人自读记录，不冒用上级回执、不复制源码。采用同源入口/列表/可选 QUIC，拒绝 object-only settings/default seed/新版 udphop-extra flags/range-string-number 迁移/新依赖/mount 修 Kind。

## 随交材料与独立亲验

Worker 交 `.local/outbound-vless-finalmask/source/` 的 README、run.py、browser.mjs、seed.go、snapshot.py、form-input.json 及确需 helper；说明全部真实输入、前提、可运行命令、结果/限制/相对路径。可只读最小适配共享 `.local/role-resources/01a11ad4-7c89-7ce0-b3b2-897324109b6b/task-evidence/source/` 的正常 production build/seed/快照方式和已交 FinalMask 控件材料，不解包复制旧完整 Worker 包、不复制旧 PASS、不重跑旧网络矩阵；旧 inventory/完整备份不继承。

公共组件证明新 VLESS 正确 nested 写回/全部字段/opaque JSON/精确数值/presence/稳定行/Cancel-noop/相关 shape、HY2 保持及现页面失效链；typecheck、normal production build、实际受影响测试即可。未改共享逻辑复用旧证据，不逐层扩矩阵。

PM 独立审完整 diff/provider-consumer/全部 source 输入断言后，在自身树亲跑：

```sh
/work/xui/.local/role-mailbox/venv/bin/python .local/outbound-vless-finalmask/source/run.py --repo "$PWD" --run-root "$PWD/.local/outbound-vless-finalmask/run/pm-01"
```

新 run 默认原 web/build-production.sh，正常 embedded SPA/当前 production migrations/新 SQLite/持久 SecretCodec。准备合法已有 VLESS RAW+REALITY、distinct 内部 UUID/普通 Clients、其他 Node/Draft/组/臂、Binding/独立非零 A-B 政策账本历史。通过新选择/全部 TCP-UDP type+settings/QUIC14/每个 range 与 interval 控件→原 Submit/Save；停首 Controller/browser，以同 DB/key 新 Controller 和全新 browser profile 重新选目标打开，逐项实际 inputValue 回读全部输入→原 Compile 按 tag 精准比 nested streamSettings.finalmask，完整其他产物/maps/trace 保持。一个合法超 JS 安全整数精确保持；一个原非法 congestion 真 HTTP500/INTERNAL_ERROR 无产物，同表单显式纠正 Save/Compile 恢复足够。

适用全表/schema 快照证明纯打开/Cancel-noop/Submit/Compile 不写 DB，每 Save 仅目标 Draft Document/version/updated_at 且 version+1；created_at/applied、其他 Node/Draft/组/内部身份/Binding/独立 A-B 非零账本历史及其他 compiled/maps/trace 保持。准备输入、normal polling 隔离、invalid encrypted SSH-key/sentinel 零连接和 local/typed/renderer 限制如实披露，HTTP 模拟与 production 分列。不重验旧九字段/Auth/TLS/SSH/VM。

## 自然完成与资源

小步验证提交。PM 独立验收/checkpoint、唯一产品与必要 current/catalog PR exact-head 合并、Issue/tracking；Worker 本人材料/进程收尾后 delivered/final→current close 核自然 completed/error=null/空队列、验收/fresh 精确归档原 cwd 列表读回→正常 Git 回收。只保指定资源、未提交成果和必要 source/实际输入结果/交接证据，稳定入口保一次并引用；不备份完整树/ignored/Gitadmin/全部历史、不执行已删除 preserve 两命令。1937 新裁决覆盖引用旧任务的资源矩阵，旧完整包不删不重打。整个目标及全部 PM-owned 尾项闭合才 delivered/自然 final，PM 原树/唯一本地分支留 Supervisor。

## Worker 本人证据

唯一正式 Worker 仅在此追加本人 Reference/取版/提交/source/输入/实际结果/限制/收尾，不预写 PM 验收。

### Worker 取版与首段验证

`WORKER-PM16-1940` 本人 thread `01a11b22-4626-7e42-954c-42ee9dc6b18e`、非空 turn `01a11b22-46ee-7d80-b79c-a67bfeb86c3b`，实际 `gpt-6.1-sol/high`、root 原 HOME/CODEX_HOME、never/full，assigned clean detached 冻结 `7507d94823499072a06182d099eb072a6f587bdb` 与持久列表已核。启动沿 README 完整读取 USER_REQUIREMENTS/DELIVERY、任务 v1 及适用 WEB/PRODUCT/ARCHITECTURE/CONFIG_FIELDS/catalog/provider；CSV/MD 共同正文核同文（空 calls 的 MD `—` 是展示）。首次 status 回执及原生 metadata 在本人 `.local/outbound-vless-finalmask/identity/`。

本人实读固定 Xray-core `5ca6f4b7` loaders/Mask/QUIC14/FinalMask/Stream Build、3x-ui `2730e4d0` FinalMaskField/schema/OutboundFormModal 相关打开编辑接线；五文件字节与固定 commit 相同，SHA256 记录 `identity/references.json`。采用同源单入口、可选 QUIC/有序列表；不采用默认 seed、object-only settings、range-string/number 迁移、新 udphop/flags 或 mount 修 Kind；无外部源码复制。

首段仅修改原 FinalMask editor/helper 和两个既有公共组件测试。VLESS 复用 `readVLESSObjects` 的原 RAW+REALITY/matching 检查，完整控件只写 nested `vless.final_mask`，HY2 保原 nested；XrayPage 接线/formsEditKey 无需改动。本人 typecheck、HY2/VLESS 全控件公共行为、页面全部十七表单含 no-op 相互失效及两个原生成 guard 验证通过；HTTP 模拟证据与生产证明分列。具体日志在 `.local/outbound-vless-finalmask/{component,page}.log`；生产 source/真实输入与 fresh 结果随后追加，不继承旧 PASS 或资源矩阵。

### Worker 正常生产证明与交付

产品/公共组件提交 `f4c576caa3434ccf128146f82dac2f43d5f3a380`。本人正常生产运行 `.local/outbound-vless-finalmask/run/worker-02/` 成功：原 build-production.sh 的 embedded SPA、当前 14 migrations、新 SQLite/持久 SecretCodec；初始与重开 Controller PID `1623340`/`1623548` 不同，browser runner PID `1623348`/`1623556` 及 profile 不同、DB/key 同一。准确模型/effort以原生 live Sol/high 为准，`identity/global-config.json` 的全局默认 Astra/medium 与当前显式 turn 分开；never/danger-full-access 已核。

本题全部真实值在 `source/form-input.json`：TCP 四种与 UDP 八种的 type/settings、opaque object/array/string/number/bool/null、QUIC14 全键，三条有序重复 uint32 ports.range 与 interval 双端。24 个 type/settings +13 个 QUIC scalar +6 个 range +2 个 interval，共 45 实际值控件；全部本人通过现入口填入并 Submit/Save，同 DB/key 新 Controller/new profile 再逐项 `inputValue` 回读、Cancel、原 Compile 按 tag 精准比对 nested `streamSettings.finalmask`。`9007199254740993123` 与最大 uint64 `18446744073709551615` 精确保持；opaque JSON 大数字也保持。原非法 congestion 真 HTTP500/INTERNAL_ERROR、无 response.data/网页产物，同表单显式纠正 Save/Compile 恢复。

15 次 browser 操作的完整 schema/14 表快照含 12 次 pure、3 次 Save，另有两次 shutdown pure：全部纯操作零写；每 Save 仅所选 Draft document/draft_version/updated_at，version 恰 +1、created_at/applied 不变。所选目标之外的完整 outbounds/组/RAW/security/server-only 字段/Sockopt/XMUX/Mux、HY2 原 nested FinalMask、两个 Node/Draft、内部 UUID/两个普通 Client/Binding、独立非零 A/B quota policies、两 Client 非零 watermark/lifetime/cycle 历史、revision/Task 保持；全部其他 compiled config/json/maps/trace 逐项保持。这里只准备中心已有政策与 B 账本历史，不启动或声称验证 Node 侧 A 计量。无 Go/backend/API 或 dependency/lockfile 变更。

本人材料六文件 `source/{README.md,run.py,browser.mjs,seed.go,snapshot.py,form-input.json}` 均在 assigned `.local/outbound-vless-finalmask/`。仅 `run.py/seed.go/snapshot.py` 最小适配明确指定共享 #1936 production build/seed/snapshot 方法，其他为本题真实控件材料；无 inventory/env/旧完整包或 PASS 复制。PM 在自身树复制这六个 source 后亲跑本合同原命令即可；必要交接入口为 source README、成功 run 的 `summary.json/source-sha256.json/build-inputs.json/run-input.json/seed-input.json`、实际控件/HTTP/快照/进程及 cleanup 记录。完整 source hash 与成功 run 一致。运行 worker-01 因脚本按可见文本统计已有 mask 按钮而漏删旧行，断言正确拒绝额外空行；改为实际 fieldset 行计数后 worker-02 通过。失败日志/cleanup 留原处，不冒用失败证据。

正常 polling 未变；真实 codec 加密的故意无效 SSH 私钥在 connect 前失败，sentinel 零 TCP 连接，不等同健康 polling 或部署。45 值控件回读中的 settings 按原控件 pretty-print 呈现，以 lossless JSON 精确语义比对；local lexical/presence 保真与原 typed Go 的零值/null/unknown 剔除、RawMessage settings、renderer 空列表/nil QUIC 省略分开。只证明 UI/中心持久/原 Compile 消费，不证明 mask settings/Core 运行有效、QUIC/端口跳跃网络作用、Push/完整 Relay 或旧九字段/Auth/TLS/SSH/VM 矩阵。

本人 `closeout.json` 确认成功 source 一致、所有记录的 runner/build/seed/browser/Controller 进程 PID 已不存在、两个 browser 显式 close、Controller 正常 exit0、sentinel 零连接；没有在途写入/辅助 agent。公共组件与页面 HTTP 模拟日志/typecheck、正常 production-build log 与生产结果分列。PM 正文/current/catalog 保持只读，单写者仍 PM；只交必要 source/实际输入结果/证据，不执行旧 preserve 两命令，不备份完整树/ignored/Gitadmin/历史，不删旧包或指定资源。assigned ignored 材料由 PM 在回收本树前保留至其稳定必要证据入口，不将 deps/browser/cache/binary/profile 变成保全前置。Worker 无未完成债；产品合并、独立验收及本 Role close/归档/Git 回收由 PM 执行。

## PM 独立验收与交付

PM 本人审完整产品/公共测试 diff、原 VLESS builder/preview/Compiler/FinalMask provider-consumer 与全部六份 source/真实输入/快照及浏览器断言。产品仅两份原 editor/helper；复用已有 readVLESSObjects matching RAW+REALITY 检查和原完整 FinalMask 控件，XrayPage/Go/API/types/dependency/lockfile 未改。Worker 两次小步提交在 PM 树集成为 `65e0cafb`/`c4f03918`，完整 Reference 本人及 Worker 各自实读和采用/拒绝已核，未复制外部源码。

PM 在自身 assigned 树亲跑本合同原命令，`.local/outbound-vless-finalmask/run/pm-01/` 正常生产成功：原 build-production.sh embedded SPA、当前14 migrations、全新SQLite及原持久SecretCodec。Controller PID `1628499`→`1628733`、browser runner `1628508`→`1628741` 和 profile 不同，DB/key相同。TCP4/UDP8全部type/settings与QUIC14/三条有序重复range/interval，共45实际值控件经现单入口填写、Submit/Save后，在新Controller/新browser逐项inputValue回读。原Compile按tag比较nested streamSettings.finalmask；原完整其他config/json/maps/trace在恢复该目标FinalMask后逐项一致。`9007199254740993123`/`18446744073709551615`及opaque settings大数字精确保持。非法congestion真实HTTP500/INTERNAL_ERROR且无data/网页产物，同表单显式纠正Save/Compile恢复。

全部schema/14表完整快照证明12次browser pure与两次shutdown零写，三次Save各只改变目标Draft Document/draft_version/updated_at，version恰+1、created_at/applied不变；其他Node/Draft/组/臂/顺序/RAW/server-only Reality/Sockopt/XMUX/Mux、HY2原nested FinalMask、distinct内部service_uuid/普通Clients/Binding、独立非零A-B政策、两Client非零watermark/lifetime/cycle/raw历史/revision/Task保持。源码断言及亲验实际结果共同支持此判断，不以Worker PASS替代验收。这里只准备中心已有政策和B历史，不证明Node侧A计量。

PM typecheck与两个受影响公共组件亲跑通过，日志为 `.local/outbound-vless-finalmask/pm-{typecheck,component,page}.log`；十七表单含no-op Submit双向失效/两个原生成guard/Save失败保local使用HTTP模拟，与真实production分列。首typecheck曾与normal build的npm ci重装依赖相撞，未进入组件步骤，保存为 `pm-typecheck-dependency-race.log`；依赖安装结束后顺序重跑通过，产品未变，不冒用失败证据。

精确输入/source hash/实际控件、HTTP/三Save与Compile响应、全表快照/build/进程和cleanup在pm-01；`source-review.json`与`pm-closeout.json`保存独立审查及进程均停止的读回。browser两次显式close、Controller正常exit0，normal polling未改，真实codec加密的故意无效SSH私钥在connect前失败，sentinel零TCP连接。隔离不代表健康polling/部署；settings原控件pretty-print按lossless JSON精确语义回读。local词法/presence、typedGo零/null/unknown规范化、settings RawMessage及renderer空列表/nil QUIC省略分别说明。本结果只证明UI/中心持久/原Compile消费，不计mask settings/Core运行有效、QUIC/UDP Hop网络作用、Push/完整Relay/旧九连接字段/AuthTLS/SSHVM矩阵。

Worker必要材料已保至PM assigned `.local/outbound-vless-finalmask/worker-evidence/delivery.tar.gz`（SHA256 `990be0c54347b74dad2c3a328fcf7e27d09e89e062623e5dfe1abda53cfcae9d`，原manifest和closeout同处），仅必要source/实际输入结果/失败及进程证据，无完整树/ignored/deps/profile/binary/DB-key/Gitadmin/history或旧包。PM正常剩余产品合并、原Worker close/精确归档读回及干净树/head回收，精确终态只落#1940/#5/原消息箱与最终交接；不预写merge/accept/archive，不为终态另开PR。PM原树/本地分支留Supervisor，指定资源和旧完整包保持。
