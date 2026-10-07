# 已有 VLESS 入站 REALITY 九字段表单 — #1889

合同 v1，源基线 `231255924642b70b815699f307f0f82f9046a592`。integrating PM `PM16-1889` 直属 `SUPERVISOR`；唯一 Worker `WORKER-PM16-1889` 直属本 PM。任务 [#1889](https://github.com/wcyws/xui/issues/1889)，tracking [#5](https://github.com/wcyws/xui/issues/5)，[Supervisor 首次公开范围](https://github.com/wcyws/xui/issues/1403#issuecomment-5990886665)。原 assignment 位于 PM 树 `.local/supervisor-assignment.md`，SHA256 `43fed5bd83a208a63049a3b3dcac12a7bb97445eece5b11baa02db8d642d103c`。

PM assigned `/work/xui/.worktrees/pm16-inbound-reality-form-1889`，唯一产品 branch `codex/pm16-inbound-reality-form-1889` / 一个 PR；Worker assigned `/work/xui/.worktrees/worker-pm16-inbound-reality-form-1889`，由 PM 从包含本合同的提交分配 **detached** 树并返回连续 commits，不另建 branch/PR。冻结 exact commit、创建请求/实际 thread/turn 与配置见 PM `.local/pm16-1889/worker-created.json` 和 #1889 启动回执。

Worker 初始 `gpt-6.1-sol/high`、never/full：现有字段控件、lossless carrier 和可复用真实链入口下的有界实现适用默认；最不确定的 REALITY target/官方新连接前提先核，出现反证原任务修正。PM 实际 `gpt-6.1-sol/max`。无辅助 agent。

## 可验收结果与适用来源

用户明确选择当前 local 已有 VLESS / `security.Kind=reality` 入站，通过完整现存九字段表单提交局部差异，原 Save 持久化、同 SQLite 进程/新页面重开、原 Compile 消费保存值，再经一条原网页显式 Push 使官方 Core 接受新 ShortID、拒绝被替换的旧 ShortID，原合法 Client 新连接保持，错误身份被拒。完整能力与必要文档、唯一 PR、Worker/Git/本题资源收口为本任结束点；没有获准未完成债。

启动按 [docs/README 唯一链](../../../README.md)：完整 USER_REQUIREMENTS/DELIVERY → 本 Worker route。本合同完整读取；[PM16 README](../README.md)当前 #1889、[WEB](../WEB.md#typed-draft-workspace)原 carrier/状态、完整 [draft-workspace-ui](draft-workspace-ui.md)及 catalog C29-F04/F05 为适用 consumer 来源。PRODUCT 取“产品定义”“P0 功能”“高级配置与用户身份”“中心保存与节点应用”；CONFIG_FIELDS 取“传输与安全分层”“9.1 P0 入站协议”；ARCHITECTURE 取“总体框架”“Xray 配置有单一生成路径”“依赖方向”。原 Draft GET/PATCH/validate/compile 完整 HTTP 合同见 [API_COMMANDS](../../../catalog/API_COMMANDS.md#c02-f17-draft-get-http冻结)，保存/冻结编译见 C10-F02/F06 与上述原任务。完整 [C15-F02](../../PM06/workers/C15-F02.md)、[C15-F04](../../PM06/workers/C15-F04.md)及 PM06 对应 current 为安全 provider 合同。CSV/MD 同文只读一次，不据签名替代正文。

旧 [TLS 任务](inbound-tls-form.md#当前值与表单操作)只取公共状态/组件 consumer 语义；#1880 已全闭合，不恢复旧 Role、停派/压缩例外或重做 TLS 证明。其他历史只按本题接口问题定位，不递归读取验收流水。

## 当前生成 consumer：#1892 / #1896

本#1889已交九字段表单的后继 [PM06 #1892](../../PM06/workers/reality-keypair-form.md#pm-独立验收与交付)已按本任Supervisor正式授权接入中心配对HTTP及现表单双字段消费，完整技术/失效/材料与PM亲验在该task。新增bodyless POST `/api/v1/security/reality/keypair`只生成匹配私钥/公钥，在有效表单把两项编辑改为Set；原Submit/local/Save/Compile/显式Push与side-filter保持，失败/取消/目标或文本/pending/Node/API变化后迟到响应保原编辑与新目标。PM独立正常embedded SPA/SQLite的真实两字段生成、原Save/同DB重开/Compile与原网页一条显式Push/官方Core新配对marker和不匹配公钥拒绝通过，零隐式应用；新增失败/取消/手改/迟到隔离已定向验证。

[PM06 #1896](../../PM06/workers/reality-shortid-form.md#pm-独立验收与交付)再接入既有中心ShortID provider及真实bodyless POST，在当前表单显式追加一个服务端值，保有效列表与客户端/其他编辑；沿现guard和原Submit/local/Save/同库重开/Compile。PM独立新生产SPA/SQLite闭环通过；本#1889的provider/renderer/Push未变，复用下方原应用证明。

以下“无HTTP/无生成”“预备key”及原验证只描述#1889历史交付边界；当前consumer由#1892/#1896合同补充，旧SQL500/九字段/身份矩阵不重验。永久owner不变，无target扫描/扩字段/出站/Profile或自动Save/Push。

## 输入、操作与状态

唯一输入为 C29-F04 当前 `texts.inbounds`，props 沿现 editor 的 `inboundsText/disabled/onSubmit` 形状；输出 callback 只返回新 local 文本，无 HTTP。候选仅当前已有 `protocol=vless`、`security.Kind=reality`；用户先明确选择再打开。选中 `security`/`Reality` 必须是对象，必要 JSON/数组行/id/tag/protocol 形状失败保原文本并提示，禁止猜转换/补 arm。id、tag、protocol、transport.Kind、security.Kind 按实际只读；不修 transport/security 组合、不切 Kind。原后端矩阵仍允许 VLESS RAW/XHTTP/gRPC + REALITY，WS 等原非法组合保真实后端错误。

九成员默认 **Keep original / Set value / Unset**：Keep 完全不写，Set 只写用户明确值，Unset 只删该成员。原未编辑 absent/null/空、原非法成员、未知于本编辑器的字段、其他入站/其他对象/其他三组文本保持。字符串不 trim、不 seed、无枚举缩减或自动校正；只检查本次 Set 的 string/string[] 表示，业务合法性由原 provider/Core 决定。

`ServerNames`、`ShortIDs` 使用逐行 string[] 和明确 Add/Remove；一行为一个完整原字符串，保空值、重复和顺序，不以逗号/空白拆分。Set 零行为显式 `[]`；Keep 保原 absent/null/[]，Unset 仅移除键。对原非法成员不猜转换，保持原值或明确以用户行输入替换。折叠或切换 Keep/Set/Unset 不清本轮输入。

提交只修改选中 Reality 的明确差异并沿原 `editGroup('inbounds', text)` 返回；取消/no-op 保原文本。复用 lossless-json 及现字段编辑工具，保所有未编辑数字 token（含大整数/指数/尾零）、数组顺序及 presence；局部排版可变化，不声称数据库存储原字节。原 Go 无 tag 的 string 成员 absent/null 保存时会规范化为零值，nil/empty 数组与 renderer `omitempty` 按原实现，不改变后端存储或输出语义。

打开绑定当下文本与目标。相关 inbounds 编辑、任一原表单提交（含 no-op）、目标/Node/API 变化、workspace pending、Save/重读/恢复开始或返回均使旧编辑失效；复用现 `inboundsEditKey/disabled` 与生命周期 guard。提交清旧 validation/preview/Diff，其他三组 local 不因本表单改变。原 Save 失败保已提交 local 输入；原 Compile 仅读保存值，保存/编译零隐式 SSH/Apply，只有原显式 Push 应用。

## 完整字段与 side 边界

| 原 Go 字段 | 表单类型 | 入站原 renderer |
|---|---|---|
| Target | string | 输出 `target`；用户已有 target 输入，不扫描或生成 |
| ServerNames | string[] | 输出 `serverNames` |
| PrivateKey | string，默认隐藏原值与密码输入 | 输出 `privateKey`；仅已有合法密钥，无生成接口 |
| ShortIDs | string[] | 输出 `shortIds` |
| Fingerprint | string | 仅存储，入站不生效 |
| ServerName | string | 仅存储，入站不生效 |
| PublicKey | string | 仅存储，入站不生效 |
| ShortID | string | 仅存储，入站不生效 |
| SpiderX | string | 仅存储，入站不生效 |

前四组成服务端字段；后五置明确“Saved fields · outbound only”分组，各字段说明保存但不用于入站。不把客户端单数 ShortID 与服务端 ShortIDs 混为一项。PrivateKey 原值摘要不回显，Set 使用密码输入；无显示/复制密钥的新功能。密钥不进入日志/公开证据，必要配置/DB 私有材料限制在本题 local；浏览器截图/HTTP 摘要/断言输出须排除或遮蔽该值，Core 不开 REALITY show/masterKeyLog。

原 C15-F04 先调用 C15-F02，失败 zero typed output/error，仅 stable side/path/validation code；原 inbound 只输出前四、outbound 只输出后五。Web 不增加 backend validator、side 字段、错误码或最终 Core JSON 生成器。

## 真实 provider/consumer 与 Reference

只读源码：`internal/controller/drafts/{types,document,patch,preview,frozen_compilation}.go`及 store save；`internal/xraymodel/security/{security,reality,validation}.go`、`node.go`、`inbound/vless.go`、`compiler/inbounds.go`；实际 XrayPage/现 features/xray/公共组件测试和 lossless-json。链为新表单 → 原 local/editGroup → 原 Save/PATCH/typed Draft → CompileFrozen/BuildNodeIR/VLESS typed carrier → CompileInbounds/RenderRealitySettings(inbound) → 原显式 Push 同次 Frozen/revision/Bundle → SSH/SFTP/CLI/UDS/Agent/官方 Core。身份、Binding/A-B 沿原 PM04/PM10 来源，本表单不写。

PM 实核两个共享 Reference checkout 干净且 HEAD 如下；Worker 自己实际读必要源码并记录 commit/文件/取舍，不只引用 PM 阅读：

- `/work/xui/reference_projects/MHSanaei__3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/pages/inbounds/form/security/reality.tsx`、`frontend/src/schemas/protocols/security/reality.ts`。采用服务端 target/SNI/shortIds/key 与客户端字段分组、原 string[]；不照搬扫描、自动生成、默认 fingerprint/spiderX、trim/分隔转换、legacy dest、ML-DSA/version/fallback limits 或扩字段。
- `/work/xui/reference_projects/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`infra/conf/transport_security.go` 完整 REALITYConfig/Build；需要判断真实握手时定向读 `transport/internet/reality/reality.go`。原 target/keys/serverNames/shortIds 与客户端 Build 分支是前提依据，表单只消费 XUI 九成员，不复制 Core 额外 surface。

## 单写路径与保全

Worker 产品写入仅：

- `web/src/pages/XrayPage.tsx`；
- 新 `web/src/features/xray/InboundRealityEditor.tsx`、`realityFields.ts`；
- `web/src/features/xray/{xhttpFields.ts,InboundXMUXFields.tsx}`仅确需复用现字段控件且原行为保持；
- `web/src/styles.css`仅本表单；
- `web/tests/InboundRealityEditor.component.test.mjs`、`XrayPage.component.test.mjs`；
- `web/package.json`仅确需同风格测试入口，无新依赖/lockfile。

本任务文档由 PM 单写；Worker 在自有 `.local/pm16-1889/` 写完整实现/Reference/命令/结果与最小可运行材料，普通 ignored build 产物可写但必须列入资源清单。禁止改任何其他 tracked backend/API/旧表单源码/Reference；需要路径外修改先给 PM 精确影响，由 PM 沿原链处理。没有业务/fallback/兼容删除授权。

PM 单写 assignment 获准的 PM16 README/PLAN/WEB/REFERENCE_NOTES/本任务，draft-workspace-ui/inbound-tls-form 仅直接 consumer/剩余边界链接，PM06 README 仅 REALITY provider 新 UI 消费，STATUS/ARCHITECTURE 仅本能力事实与剩余边界，C29-F04/F05 精确 catalog 镜像字段/实际调用边；全部同唯一产品 PR，永久 ownership 不变。Worker 不代管这些 current。

所有旧 shared `.local`、保全树/ref/bundle/VM/c002/1498/PRIVATE/public H-R 及独立1871/1872/1856、1821/1840/1842/1882只读保留、不运行旧 fixture/VM。可只读借用 `/work/xui/.local/pm16-inbound-tls-form-1880-20261005/worker/proof/` 和 browser 脚本的必要入口结构；只在本题新隔离实例运行，不重跑 TLS/mode 矩阵。所有新 DB、cache、overlay、target/Node/browser 材料在本题 `.local`，不得借旧 Node 或常驻运行资源。

## Worker 材料与 PM 亲验

Worker 随表单交付 `.local/pm16-1889/{verification.md,proof/,browser/,resource-manifest.json}`及必要配置/命令。最短可运行入口支持 PM 从自己的产品 cwd 构建正常 `web/build-production.sh` executable、使用新 run root 启动/停止新 Controller/SQLite、浏览器与隔离 Node/target；overlay 仅引入本题测试入口和必要 helper/system-manager 隔离，不替换生产 Draft、Compiler、SSH/Apply/身份判断。PM 可用此入口，不能只接收 PASS 文本或 accepted 后长期重建证明。

最不确定的前提先验证：新本题隔离 TLS1.3 target（明确 SNI/curve/证书前提）、已有合法 X25519 key 与官方 pinned Core 客户端确实建立 VLESS+RAW+REALITY 新连接。prepared Node/SSH、key、target/TLS 服务、原 Client/Binding、A/B 与本地 marker 的最小 Freedom 规则如实披露；测试输入准备不算中心密钥生成、Bootstrap、宿主 systemd 或公网 target 可靠性。基线合法连接不成立时先给原假设、实际反证、影响和最小技术调整，不在假定成功上堆 UI。

足够证明仅为：

1. 公共组件验证全部九字段的 Keep/Set/Unset、string[] 空/重复/顺序、PrivateKey 隐藏、未编辑值/数字 token/其他组、取消/no-op；原 consumer/目标/pending/任一原表单提交失效隔离与真实 Save seam 保 local。必要 JSON/matching object 形状错误保输入，后端组合不另造 validator。受影响 tests、`npm run typecheck`/production build。
2. 正常嵌入 SPA、生产 migrations、真实 SQLite：通过新表单输入全部九成员，不用 JSON textarea 或 API 拦截；原 Save 成功及真实失败保 local（复用原文件 WAL write lock 入口，失败前后数据/Schema/Node 对比，解除后原 Save 恢复）；同库 Controller 进程/新浏览器页面重开再 Compile。检查保存九值，最终入站只含前四，后五只证存储/side-filter。
3. 一条代表性已有 VLESS+RAW+REALITY：ShortIDs 从合法 A 明确替换为不含 A 的合法 B，其余合法服务端参数可保持；新表单保存/编译/重开期间节点旧 A 仍可新连接且没有隐式 SSH/Apply。然后由原网页明确 Push、按 exact Task 手动读取到真实 succeeded/applied，经真实 SSH/SFTP/CLI/UDS/Agent/官方 Core；B 与原合法身份的新官方客户端连接取得 marker，A 不能取得 marker，B+错误 UUID 也不能取得。新连接必须独立于旧连接/session，客户端 fallback TLS 不算 VLESS 成功。完整任务只需这一条应用链，不扩协议或 target 矩阵。
4. Save/Compile 只改 Draft 或纯读；原身份/Binding/A-B、账本/历史/旧 Bundle 与应用标识在 Push 前保持，Push 整体成功才推进新 applied。原 JSON/basic/XHTTP/XMUX/WS-gRPC/Hysteria/TLS/history/restore/Diff 保留。材料保存安全摘要、实际固定 code head/构建 hash/关键断言、失败与纠正、正常关闭结果。

机器资源清单列本题路径/type/size/hash、symlink 原目标/空目录、源码与 runtime/prepared input/cache/ignored build 的用途、进程正常终止状态及需 PM 保全/回收对象；不用散乱目录当交付。正常关闭自己的成功/失败 run，交 final 前无在途写入。PM 独立读 diff 与真实 provider/consumer、核脚本输入/断言再亲跑上述关键路径；不足返修给同一未 accepted Worker。能力集成 checkpoint 后无明确阻塞继续唯一 PR review/merge 和必要收口，证据足够即结束。

## 通信与停止位置

唯一入口 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`；本人 `WORKER-PM16-1889`，parent `PM16-1889`。操作按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)，暂停及上下文恢复只按当前 DELIVERY；Worker 不读/管理/等待 Zcode。

Worker 首核 assigned detached/HEAD/allowlist、自有 capi 环境/认证/never-full、实际 thread/turn/model/effort/持久列表与当前来源后立即 `report --kind status`，给所读版本与理解。首个真实集成证据用 checkpoint 回本 PM，无审批等待。新指令 received/handled 明确回执；普通进度 status，不轮询或唤醒上级。

Worker 完成全部结果与材料后 `delivered` 给 exact head/连续 commits/真实路径/验证/限制，然后自然 final；未核或失败前提不写完成。PM 独占通信、返修、独立验收、唯一 PR 合并、Worker 自然终态→accept→精确 archive/list 读回及全部本题资源正常收口。只等 Worker 且无独立工作时 PM 自然结束 turn，由重要事件接续。整能力与必要尾项完成才 PM delivered/natural final，原 PM 树留 Supervisor；任何生成接口/backend字段/owner或新目标扩展前沿原链取得依据，不改名延长本题。

## PM 独立验收与交付

产品 `028130b48a76dad7c08e8cb7b512849b9b3a6536` 在 PM 唯一产品树集成为 `0cb5860e26e6d9f804651a65a6efa4c5fb967250`。独立核六个产品文件及真实 Draft → IR → C15-F04 inbound side-filter：新表单沿原同源 local/Save，未新增 API、后端字段、最终 JSON 来源或业务 validator；共享敏感摘要仅加强隐藏非法原值，Hysteria/TLS/REALITY 使用各自前缀和原 edit counter 消除同级重复 key，原行为保持。六项受影响公共组件（REALITY、XrayPage、TLS、Hysteria、WS/gRPC、XHTTP）、typecheck、正常 `web/build-production.sh` 均通过；组件 HTTP 模拟与以下生产证据分开使用。

PM 先实读 Worker 本题脚本的输入、overlay 及断言，再复制最小材料到自己的 `.local/pm16-1889`，亲跑新 `runs/t-1236254958`。正常嵌入 SPA、14 生产 migrations/SQLite，全九成员由新表单输入，没有 JSON textarea 修改或 API 拦截；原 PATCH 因现有 WAL write lock（offset120/len1）真实500，local/全部中心表/schema/Node数据与运行文件保持，解除后原 Save 成功。同库 Controller 进程与新浏览器页面重开后 Compile 精确输出四服务端成员，五客户端成员仅保存，保存编译零隐式 SSH/Apply。

在保存/编译/重开后旧A仍能新连接；一条原网页显式 Push 的 Task `7db645c7107b9a449f363a0e63b9b9b3` 真实 succeeded/applied，revision由 `caa4e5fee5d648d310055bf5be32a965` 推进到 `23c4b93de1a0980d8ff10652f6ce4d94`。真实SSH/SFTP/CLI/UDS/Agent与固定官方Core26.7.28/5ca6f4b使新B配原合法UUID的独立新客户端取得VLESS专属marker，旧A及B配错误UUID不能取得；原Client/Binding/A-B、账本历史和旧Bundle保持。Controller构建SHA256 `be0b69b45034f1837d4267e61ee9babaf49487ceae2bf83de32405fc1ead23fd`，官方Core SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。

prepared前提为本题新Node/SSH信任与凭据/AgentDB/API、已有X25519 key、新本地TLS1.3/X25519 target、ECDSA P256证书/SNI `front.reality.test`、原PM04 Client/Binding、A/B 1GiB和仅本题marker loopback allow规则。system-manager命令在每Node的wrapper/proot中隔离，Core/proc/API/Stats与整个原Push链真实执行；不证明中心密钥生成、Bootstrap、宿主systemd、公网target可靠性、出站/Profile。所有成功及失败run只用本题资源并正常停止，私钥仅私有配置/DB材料；安全摘要和日志不回显。旧1880/TLS与其他协议矩阵没有重跑。

可复现入口、断言和机器资源清单在本题local，PM短证据取 `.local/pm16-1889/acceptance.md`，生产结果取 `runs/t-1236254958/{production-proof,browser-proof,save-failure-source}.json` 与 `pm-production.log`。产品与必要current/catalog同 [PR #1890](https://github.com/wcyws/xui/pull/1890)；exact review/merge、Worker自然终态/accept/archive读回及资源最终映射随 [#1889](https://github.com/wcyws/xui/issues/1889) / [#5](https://github.com/wcyws/xui/issues/5)终包公布，不预写后续生命周期事实。完整能力与必要尾项完成才由PM delivered；永久ownership、独立owner及旧保全资源保持。
