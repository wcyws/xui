# 已有七 P0 出站共同基础表单 #1942

## 结果与执行身份

合同 v1（2026-10-08）：在当前 local 已有 freedom/blackhole/vless/hysteria2/socks/http/wireguard 上显式编辑共同 `tag` 与可选 `send_through`，原 Submit→Save→同 DB/key 新 Controller、新 browser 实际控件回读→原 Compile，并证明默认入站按稳定 outbound ID 消费新 tag。只交 UI/中心持久/原编译消费，不证明主机源地址绑定、网络转发或 Push。

任务 [#1942](https://github.com/wcyws/xui/issues/1942)，tracking [#5](https://github.com/wcyws/xui/issues/5)。唯一 integrating `PM16-1942` 直属 `SUPERVISOR`，唯一产品 branch `codex/pm16-outbound-basic-1942`，PM assigned `/work/xui/.worktrees/pm16-outbound-basic-1942`，原基线 `0e657ad13cb6ee90e14e8f193bdf14324add3117`。永久 PM05/PM06/PM16 ownership 不变。

唯一正式 Worker `WORKER-PM16-1942` 直接上级 `PM16-1942`。PM 提交本合同/PLAN 后从冻结 commit 分配 `/work/xui/.worktrees/worker-pm16-outbound-basic-1942` detached；Worker 返回小步提交，不创建分支/PR。初始 `gpt-6.1-sol/high`、never/full，root 自有 HOME=/root、CODEX_HOME=/root/.codex 原服务。难点为 lossless 同源写回、共享失效与七协议可运行证明，provider/两字段边界已核清，默认配置适用。准确冻结 commit/thread/非空 turn/config/持久列表和取版回执只取 #1942 启动评论及 PM `.local/outbound-basic-form/`。无辅助 agent、无获准未完成债。

统一通信入口 `/work/xui/tools/role-mailbox/role-mailbox`，Python 用 `/work/xui/.local/role-mailbox/venv/bin/python`；消息箱按 [WORKFLOW 通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑) 使用，不直接读 DB。首次 report status 说明实际环境、来源、证明边界、谁可写及安排。重要提醒先 attention；首次真实集成报 checkpoint 后无阻塞继续，只有 PM 管理 Worker。

## 应读范围与真实链

启动按 [docs/README 唯一链](../../../README.md)，完整适用用户要求/DELIVERY，本页是 Worker route。产品取 [PRODUCT](../../../core/PRODUCT.md) 产品定义、P0、高级身份、中心保存应用、内部凭据和非目标；架构取 [ARCHITECTURE](../../../core/ARCHITECTURE.md) 总体、唯一生成路径及依赖方向；[WEB](../WEB.md#typed-draft-workspace) 有效交互/Production executable，catalog C29-F04/F06 与 provider C17-F03/F04（CSV/MD 同文正文读一次）。旧任务只取本页明确引用的现行为，不继承旧 Role/allowlist/备份要求；已读未变复用。

直接链：C29-F04 `texts.outbounds`→C29-F06 OutboundBasicEditor→原 editGroup/formsEditKey→原 PATCH Save/typed Draft OutboundConfig（嵌入 ir.OutboundConfig）→preview.neutral/outboundCarriers→BuildNodeIR/七原 typed builder→C17-F03 共同 tag/sendThrough。默认路由为原 inbound.default_outbound_id→ResolvedOutboundID→C17-F04 以 ID 查新 tag。Web 不调用 Go renderer、不重建最终 JSON/第二配置源；Go edges/owner/points 不改。dependency_outbound_id 仅 graph validation/fingerprint，不构造 relay/route/转发。

PM/Worker 各自实读固定源码：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/xray.go` OutboundDetourConfig/Build SendThrough；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/OutboundFormModal.tsx` tag/sendThrough 及 `frontend/src/lib/xray/outbound-form-adapter.ts` rawOutboundToFormValues/formValuesToWirePayload。shared Reference 只读，git 可用 `-c safe.directory=<精确路径>` 读该 commit。采用共同基础分组；不采用 trim、强制非空 tag、保留前缀、targetStrategy、协议切换、最终 JSON 重建或默认值；Core origin/srcip/CIDR/源地址解释不复制为 UI validator。本人源码取舍追加任务证据，不冒用上级回执。

## 完整表单行为

本段保留 #1942 原共同字段合同与下方原验收。当前 [#2099 普通 VLESS 组合 consumer](outbound-combination-form.md)在同一原 Basic 目标/dialog/Submit增加明确两轴，不另建入口：共同字段仍按本段，只有最终实际改组替换已知 arms；身份/内部来源/未改侧/高级值及聚合DownloadSettings保持，原父XHTTP失败和现下载表单明确Unset恢复取新合同。其他六P0及专用参数表单不扩Kind编辑。

1. 输入仅当前 `texts.outbounds`，显式选择七 P0 中已有目标；不创建/删除/复制/改协议。id/protocol/dependency_outbound_id 显示真实只读值；内部 service_uuid 无新显示/编辑/生成/Client 控件。原协议 arm/transport/security/sockopt/xmux/mux/final_mask 保持，无关协议/子树不扫描修复。
2. tag 是原必有 string：默认 Keep，明确 Set 才写原 string，无 Unset/删键动作。空字符串仍为明确 string，不 trim、默认命名或自动去重；原 Validate/Compile 决定是否合法。
3. send_through 原 string 默认 Keep 不写，Set 原 string（含空/空白）原样，Unset 只删除此键；未编辑 absent/null/unknown 表示保持。不当网卡选择器/探测主机/自造 IP 校验。相关 shape 不支持时保 JSON 并禁相关表单，不修其他字段。
4. Submit 只写目标两字段明确差异，沿现 lossless parse/apply/stringify；Cancel/no-op local 逐字不变。变更保非目标对象、原顺序、全部协议/高级子树、unknown/absent/null/其他 numeric token，其他三组文本逐字保持，无整对象重建。
5. 挂现 XrayPage/editGroup/formsEditKey；所有原新表单 Submit 含 no-op 双向失效，两原 REALITY 生成 guard 保持。原目标/文本/Node/API/pending/Save/重读/恢复失效保持，动作切换保输入。原 Save 失败保 local，Save 才持久，Validate/Compile 只读保存值，无自动 Save/Push/重试/polling。
6. tag 改名保稳定 id、inbound.default_outbound_id、Client/Binding/internal credential/独立 A-B 政策账本历史，原 C17-F04 输出新 tag。raw patch/opaque 自写 tag 引用不扫描改名，提示须自行保持一致；原重复 tag/空被引用 tag 失败不修复，不新增通用路由/Relay。
7. local 保真与原 typed DB string 零值 omitempty、null/unknown 规范化及 renderer 非空 tag/sendThrough 输出分开：空 send_through 可本地 Set，但原 typed Save 省略该零值，renderer 不输出。原 normalize 排序/fingerprint/maps/trace 派生允许变化，不承诺数组位置不变/DB 原文字节/所有 Core 网络行为。
8. 原 JSON/所有专用高级表单/history/restore/Diff/显式 Push 保持。无 backend/API/schema/依赖/renderer/业务 validator 修改，无业务/fallback/兼容删除授权。错误前提交 PM 带反证和最小调整；跨目标/ownership 由 Supervisor 判断，关键业务/未授权删除沿链询问。

## 精确允许路径与单写者

Worker 产品仅：

- 新 `web/src/features/xray/OutboundBasicEditor.tsx`、`outboundBasicFields.ts`；`web/src/pages/XrayPage.tsx` 必要挂载/失效接线。
- `web/src/features/xray/outboundProxyFields.ts`、`xhttpFields.ts`、`InboundXMUXFields.tsx` 仅必要复用且保持原行为；`web/src/styles.css` 仅本表单需要。
- 新 `web/tests/OutboundBasicEditor.component.test.mjs`、原 `web/tests/XrayPage.component.test.mjs` 及实际受影响原公共组件测试；`web/package.json` 仅确需注册测试，无依赖/lockfile变更。
- 本页末追加本人实际实现/Reference/验证/source结果证据，不改 PM 正文、其他文档/catalog。全部 Go/API types.ts/其他产品实现只读。
- assigned `.local/outbound-basic-form/` 必要源码/输入/结果/临时材料和正常 ignored 构建产物；shared/其他树只读，旧 Worker 包不复制/解包，不接管1937或指定保全。

PM 单写 `docs/pm/PM16/{README.md,PLAN.md,WEB.md,REFERENCE_NOTES.md,workers/outbound-basic-form.md}`；`workers/draft-workspace-ui.md` 仅本 consumer/剩余边界；`docs/core/{STATUS.md,ARCHITECTURE.md}` 仅本能力/当前协调/剩余边界；catalog CSV/MD 仅 C29-F04/F06 input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract 同文，原 Go edges/owner/points/其他行保持。冲突键 XrayPage.local.outbounds/formsEditKey、两catalog行；必要current随唯一产品PR，不为最终SHA/归档另开文档PR。

## 随交材料与 PM 亲验

公共组件最小证明：七目标共同层两字段正确写回、原 string/optional presence/lossless/Cancel-no-op/相关 shape；tag 无 Unset；十八原新表单含 no-op 双向失效、两原生成 guard。typecheck/normal production build/实际受影响公共组件足够，未变共享逻辑按版本复用，不加旧45控件/Auth/TLS/SSH/VM矩阵。

Worker 交 assigned `.local/outbound-basic-form/source/README.md`、可运行 `run.py`、必要 production seed/快照入口、实际 `browser.mjs`/明确七目标 `form-input.json` 与实际命令/结果。PM 独立入口：

```sh
/work/xui/.local/role-mailbox/venv/bin/python .local/outbound-basic-form/source/run.py --repo "$PWD" --run-root "$PWD/.local/outbound-basic-form/run/pm-01"
```

run root 必须新建，默认实际运行原 `web/build-production.sh`/normal embedded SPA、现 migrations/新 SQLite/真实 repositories/持久 SecretCodec，不 mock server/skip-build。准备七合法已有 protocol 目标/必要身份、至少一个默认入站ID指向改名目标；两个 Nodes/Drafts、实际 Client/Binding/internal service身份、独立非零 A-B 政策/贡献/raw/cycle/lifetime/history、原 Task/revision/applied 作保持对象。可只读最小适配 `/work/xui/.local/role-resources/01a11b16-e25d-75f3-9d37-9e7a96381c63/task-evidence/source/` 的 build/seed/snapshot 方法，父README解释历史路径。仅复用方法/必要源，旧PASS不作本题证据，旧包不动。

实际动作：共同表单逐个改七目标 tag/send_through→原一次 Save→停原 Controller/浏览器→同 DB/key 新 Controller/全新 profile，逐个打开同表单实际 inputValue 回读全部14值及动作；原 Compile 按稳定 id 对应新 tag/协议断言七结果，至少一个默认路由ID未改且 outboundTag为新tag。至少一个新tag使原排序可变，按ID/tag关联，不按数组位置。一例重复tag原Validate/Compile真实失败/无产物，经同表单明确纠正再Save/Compile恢复即可。

快照证明打开/Cancel/no-op/Submit/GET/回读/Compile/正常shutdown零中心DB写；每Save只变目标Draft Document/version/updated_at且+1，created_at/applied不变。全schema/表其他行、其他Draft、身份Binding/internalservice/非零A-B账本history保持。Document只许七目标共同两字段差异；compiled只许两字段、相应routing tag与原规范化排序/fingerprint/maps/trace派生差异，保其他业务内容，不为断言改产品或预设全部maps/trace逐字相同。

source hashes/实际seed-config/七目标输入-重开inputValue/HTTP-Compile-Validate response/全表快照-差异断言/build-process-失败-cleanup证据保留。normal polling不改，沿原无效SSH key解析失败/零TCP sentinel方式隔离，披露准备条件；不运行Core/网络/Push。HTTP模拟公共组件与normalproduction分列，deps/cache/DB-key/binary/profile可重建，不作保全前置。

PM独立审完整diff/provider-consumer/全部source实际输入断言后在本人树亲跑，材料缺失由原未验收Worker原位补齐，证据满足即收口。唯一产品与必要current同PR，Issue/tracking、Worker自然终态current close/精确归档、正常无force Git回收与必要source/实际结果/交接证据一次稳定引用闭合后才PM delivered/自然final，PM原树留Supervisor。1937取消所有旧完整树/ignored/Gitadmin/历史矩阵，旧包不删不复制解包重打。

## Worker 实际证据（仅末追加）

2026-10-08，正式 WORKER-PM16-1942 本人完成。产品提交 `9432c48218617e8f010b55e69d42adc39ebe3a51`，冻结 detached `19a9a35c8eded693a1d12de7dd04395158e1ec84`；原 thread `01a11b5c-3959-76a3-93fb-3003ffd5db48`、非空 turn `01a11b5c-3a4c-7592-918d-67bc64e09cd2`、native live/list/root配置证明集中在 assigned `.local/outbound-basic-form/{startup-status,startup-list,startup-request-config,environment}.json`。本人无分支/PR/辅助 agent；PM 仍为唯一集成与验收者。

本人沿 docs/README 实读 USER_REQUIREMENTS/DELIVERY、本 route v1、PRODUCT 指定章节、ARCHITECTURE 总体/唯一生成路径/依赖方向、WEB Typed Draft/Production executable；C29-F04/F06/C17-F03/F04 的 CSV/MD 对应合同字段同文核对在 `.local/outbound-basic-form/catalog-comparison.json`（F04 MD 未列 Paths/Worker task，未将缺行伪作相反合同）。真实 provider 实读 `drafts/types.go/preview.go`、`ir/types.go`、原七 outbound builder、`compiler/outbounds.go/minimal_routing.go/compile_node.go/compile_trace.go`；直接共同字段与稳定 ID 消费复用，Go/API/types/dependencies 未修改。

固定 Reference 本人实读 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c:infra/conf/xray.go` OutboundDetourConfig/Build SendThrough，以及 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 两指定文件的共同控件/rawOutboundToFormValues/formValuesToWirePayload。采用共同基础分组，不采用 trim/非空规则/保留前缀/targetStrategy/协议切换/默认值/最终 JSON 重建/Core 源地址 validator；精确文件 hash 与取舍在 `.local/outbound-basic-form/reference-read.json`，shared checkout 只读。

新 OutboundBasicEditor 只取当前 texts.outbounds 的已有七 P0 目标，tag Keep/Set、send_through Keep/Set/Unset，通过原 lossless applyFields 与 editGroup/formsEditKey 返回明确共同字段差异。id/protocol/dependency 只读，内部 service_uuid 无新增入口。复用 XHTTPField 仅新增默认 true 的 allowUnset，以 tag 禁止删除动作；旧控件行为保持。原专用表单、JSON/history/restore/Diff/原 Save/Compile/显式 Push 保持，raw/opaque 自写 tag 不扫描改名。

本人命令通过：`npm run typecheck --prefix web`；`node web/tests/OutboundBasicEditor.component.test.mjs`；`node web/tests/XrayPage.component.test.mjs`；实际受影响共享 `OutboundMuxEditor.component.test.mjs` 与 `InboundXHTTPEditor.component.test.mjs`；正常 `web/build-production.sh` 在下方原 run 默认实际运行成功。公共组件证明七协议共同字段、空/空白 string、presence/lossless tokens/非目标原样/Cancel-no-op/相关 shape/动作输入保持，十八编辑器双向 no-op、VLESS/HY2 同一 FinalMask 两选择、两 REALITY 迟到生成、原 Save 失败与目标/text/Node/API/pending/Save/重读/恢复失效；此部分为 HTTP 模拟，不称生产结果。

必要可运行 source 与真实结果唯一入口为本 assigned 的 `.local/outbound-basic-form/`：`source/{README.md,run.py,seed.go,snapshot.py,browser.mjs,form-input.json}`、最终 `source-sha256.json`、`handoff.json` 及 `run/worker-01/`。只最小适配本页允许的旧 build/seed/full-schema snapshot 方法，没有复制/解包旧 Worker 包或复用旧 PASS。PM 按上方入口在自身树默认 build 亲跑；这些 ignored 材料可直接审 source 与实际输入断言，产品 Git diff 供完整复核。

本人实际命令：`/work/xui/.local/role-mailbox/venv/bin/python .local/outbound-basic-form/source/run.py --repo "$PWD" --run-root "$PWD/.local/outbound-basic-form/run/worker-01"`。原 production build/embedded SPA、14 migrations/新 SQLite/真实 repositories/持久 SecretCodec 成功；七合法目标实际共同控件一次原 Save，同 DB/key 新 Controller/新 browser profile 全部14 inputValue 与原 Keep 动作回读通过（`actual-control-readbacks.json`）。原 Compile 按 ID/tag 核七协议/tag/sendThrough，稳定 `default_outbound_id=upstream-vless` 保持，routing outboundTag 为 `a-relay-renamed`；改名确实改变 canonical 排序，trace 指向新产物，其他完整 config/json/maps/trace 仅归回允许两字段/对应 routing tag/顺序索引后与 baseline 相等。

`duplicate-validate-response.json` 原 valid=false/validation.duplicate_tag，`duplicate-response.json` 原 HTTP500/INTERNAL_ERROR 且无 data/页面无编译产物；同一表单明确纠正，再 Save/Compile 恢复。25 browser pure 加2正常 shutdown 的全 schema/14表逐行零写，3次 Save 仅目标 Draft Document/version/updated_at 且各+1；created_at/applied、其他 Draft、所有协议/高级 arm、Client/Binding/internal service、独立非零 A-B 政策/贡献/raw/cycle/lifetime/history、原 Task/revision 保持。

实际 summary、seed/config/input、HTTP/Compile/Validate/full-table snapshots/断言/build-process/browser-process/cleanup 均在 `run/worker-01/`，两个 Controller 正常退出码0、browser 正常关闭、SSH sentinel 零连接。未运行 Core/网络/Push；normal polling 保持，预备 invalid SSH key 在 TCP 前解析失败作隔离。send_through 原空 string 本地明确 Set，但原 typed Save omitempty/renderer 省略，重开真实 value 为空；其余 arbitrary/空白 string 仅证明保存/输出，不声称主机绑定。local unknown/null/token 保真与原 typed 规范化分开；旧网络/45控件矩阵及保全包未触碰。checkpoint 已发 PM，未构成审批或验收。本人产品与约定材料已齐，PM 继续完整 diff/source 审查、自身亲跑、accept/merge/current/Role/Git 收口。

## PM 独立验收与交付

2026-10-08，PM16-1942 本人独立审全部产品差异与允许路径、原 provider-consumer、六份可运行 source/实际七目标输入及所有断言。Worker产品 `9432c48218617e8f010b55e69d42adc39ebe3a51` 和末证据 `eb6f9efb2272064cb9c644b38c612965f156fa08` 已集成本分支；未改 Go/API/types/schema/dependency 或业务/fallback/兼容逻辑，永久 owner/points/Go calls 保持。Worker 自然 completed/error=null/idle 的实际取证在 PM `worker-final-live.json`。#1943 source `2f2acfb6` 的等待/机械检查新规则已实读，正常 merge main `9cbcc712` 于 PM `5d2468b60c7cc09491e1f0e9773d89f2300f792d`；Worker 产品材料已全部交回，无在途规则/工具动作依赖，未重新唤醒或覆盖 Worker，精确回执见 [#1943](https://github.com/wcyws/xui/issues/1943#issuecomment-6059549801)。

本人亲跑上方默认命令于自身新 `run/pm-01`，tested head `5d2468b60c7cc09491e1f0e9773d89f2300f792d`；原 `web/build-production.sh`/embedded SPA、14 current migrations/新 SQLite、真实 repositories 与持久 SecretCodec 成功。七个实际目标同时通过原 Submit/一次 Save，停原 Controller/browser 后，同 DB/key 新 Controller/全新 browser profile 逐一重开共同表单，全部14实际 value inputValue 与默认 Keep 动作回读一致。实际输入如下（string 不 trim）：

| 稳定 outbound ID / 协议 | 新 tag | 明确 Set send_through |
|---|---|---|
| upstream-freedom / freedom | zz-direct-renamed | `127.0.0.2` |
| upstream-blackhole / blackhole | a-block-renamed | `""` |
| upstream-vless / vless | a-relay-renamed | `origin` |
| upstream-hysteria2 / hysteria2 | zz-hy2-renamed | `srcip` |
| upstream-socks / socks | b-socks-renamed | `" source-as-authored "` |
| upstream-http / http | z-http-renamed | `127.0.0.3` |
| upstream-wireguard / wireguard | a-wg-renamed | `10.19.42.2/32` |

原 Compile 逐稳定 ID/tag核七协议/common output；inbound.default_outbound_id 仍为 upstream-vless，原 routing.outboundTag 为 a-relay-renamed。新 tag 确实改变原 canonical 排序，各 trace pointer 实际指向新产物；仅归回明确两字段/对应路由 tag/排序和索引后，完整其他 config/json/outbound_identities/maps/trace 与 baseline 相等。dependency 仍只是 graph，未推断转发能力。

同表单将 VLESS tag 明确设为 zz-direct-renamed 后 Save，原 Validate HTTP200/valid=false/validation.duplicate_tag，原 Compile HTTP500/INTERNAL_ERROR 无 data且页面无编译产物；同表单明确改回 a-relay-renamed，再 Save/Compile 恢复。25 browser pure 加2正常 shutdown 对全 schema/14表逐行零写；3次 Save 仅目标 Draft Document/version/updated_at 且各+1，合计+3，created_at/last_applied_revision/其他 Draft与所有其他表行保持。七对象除共同两字段外原序/协议arms/sockopt/xmux/mux/final_mask不改，内部service_uuid不同于两Client UUID、Binding/独立非零A-B政策/贡献/raw-cycle-lifetime/原Task-revision历史保持。

PM 本人 `npm run typecheck --prefix web`、`node web/tests/OutboundBasicEditor.component.test.mjs`、`node web/tests/XrayPage.component.test.mjs`、实际受影响 `OutboundMuxEditor.component.test.mjs` 与 `InboundXHTTPEditor.component.test.mjs` 全部通过。公共组件覆盖 local词法/presence/无Unset tag/原string/相关shape/Cancel-noop、十八表单双向含no-op失效、两个迟到REALITY生成guard/原Save失败与Node/API/pending/文本/Save重读恢复隔离；HTTP为模拟，与上述normal production证明分列，不重验旧网络矩阵。

PM必要材料统一入口为本人 assigned `.local/outbound-basic-form/`：`source/` 六文件与 `independent-review.json` 的最终hash；`run/pm-01/` source hash、实际seed/config/form-input/14值回读/HTTP-Compile-Validate/全表快照和断言/build-process-退出/cleanup；`pm-component-checks.json` 与日志；`pm-acceptance.json` 本人结果复核。Worker必要新输入/结果/61全表快照及Reference/config/自然终态来源逐hash只保一次在 `worker-evidence/retained-manifest.json`，其可执行source复用已核同hash的PM source，不复制旧包/完整树/cache/deps/DB-key/binary/profile。具体资源引用与回收只取Issue/最终交接入口。

两个 Controller 正常退出0、browser均关闭，sentinel零SSH连接；normal polling保持，预备加密但不可解析SSH key在TCP前失败用于隔离。send_through空string本地明确Set，原typed Save omitempty/renderer省略，重开实际输入为空；任意空白/source string只证明存储输出，不声称主机绑定/Core接受。local unknown/null/numeric词法与typedDB规范化分开。原身份/协议/所有advanced/专用表单保持，仅UI/中心持久/原Compile和稳定ID路由，无Core网络/Push/Relay/WARP/Profile声明或获准未完成债。

产品与必要current/两catalog行同唯一PR；精确PR/merge、原Worker自然终态current close/accept/fresh archive读回、正常无force Git回收、必要材料稳定引用以及Issue/tracking终态取[#1942](https://github.com/wcyws/xui/issues/1942)/[#5](https://github.com/wcyws/xui/issues/5)/原消息箱。不预写这些尾项；全部完成才PM delivered，PM原树和本地唯一branch留Supervisor。
