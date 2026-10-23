# 既有 VLESS Encryption 静态导出与真实消费 — #2171

唯一产品 [Issue #2171](https://github.com/wcyws/xui/issues/2171)，tracking [#1403](https://github.com/wcyws/xui/issues/1403)。正式 integrating `PM15-2171` 直属稳定 `SUPERVISOR`（root thread `01a16673-de78-7863-af03-29e4f83ccc5c`）；唯一正式 `WORKER-PM15-2171` 直属本 PM。没有辅助或第二 PM/Worker。

## 当前目标、授权与执行

管理员已能在正常 Xray Basic 保存服务端 decryption，但原 RenderVLESS 拒绝所有非 none，正常 Clients 的 URI/native/Base64/ZIP 无法消费。本题只补所选 final 服务端配置到公开客户端参数的投影，原导出器、HTTP、页面和 Blob 直接消费，不建新 API、paired store、UI 或生成器。

来源为 Supervisor 原任务 `/work/xui/.local/supervisor-vless-encryption-20261023/task.md`（含逐文件授权）和同目录 issue.md；Reviewer #2170 的独立接受报告 `/work/xui/.local/supervisor-next-capability-20261023/reviewer/report.md` 已完整实读。Reviewer 判断不替代本题产品运行证明；#2165/#2168 不重开。

PM assigned `/work/xui/.worktrees/pm15-vless-encryption-export-2171`，唯一分支 `codex/pm15-vless-encryption-export-2171`，原基线 `db5eda0f7d92c9cfff19a594b16a615fe4a73b59`。PM 已核原 thread `01a1672f-319f-7501-97fe-a69ad0aa9751`、首 turn `01a1672f-3277-7fe0-b485-f52b0bee08e6`、root 自有 HOME/CODEX_HOME、Sol/max、never/full、干净 branch/HEAD 与 fresh origin/main、开放 Issue/无本题 PR。真实配置入口是原 pm-create-result.json 与消息箱 status --live；不重复创建原 ID。

Worker assigned `/work/xui/.worktrees/worker-pm15-vless-encryption-export-2171`，精确 detached 于包含本合同的 PM 冻结提交，返回连续小步提交，PM 统一集成同一产品分支/PR。detached 是本轮明确授权，不另建实现分支/Issue/PR。初始 `gpt-6.1-sol/high`、never/full：固定来源与生产链已核，有界公开派生及现 proof 适配使用默认档。创建结果、实际 turn/config/列表及首回执存 PM 本题 ignored 目录并在 Issue/消息箱引用；尚未核验的生命周期不得写为完成。

本 Role 用户提醒：最短主链、理解后优先直接复用、只做明确结果；实际 decoded bytes/官方 caller 决定解析，不猜字符串长度。不以 config-test/公钥计算/PASS 文本替代真实消费；失败阻断依赖动作，保所有失败原件。普通范围内技术修正由 PM/Worker 自主；跨 owner/allowlist/关键业务冲突给具体反证沿 Worker→PM15-2171→SUPERVISOR，不让用户重复确认。checkpoint 提供纠偏证据，不等新增审批。

## 启动、适用 spec 与真实直接依赖

从 assigned `docs/README.md` 唯一启动链，完整 USER_REQUIREMENTS、DELIVERY 全部适用正文，进入本任务 Worker route；PM route/PM15 README 的当前能力及合同必须取得同一冻结版本。Role 与模型只认 DELIVERY，Git/发布/收口只认 GITHUB，通信使用 CODEX_ROLE_WORKFLOW 的连接、回执与报告、管理者操作及必要定向核查/收口章节。

适用 PRODUCT：产品定义、P0、身份、中心保存与应用、两层 A/B、静态复用范围、非目标与不可违反边界；ARCHITECTURE：单一生成路径中完整静态导出段、Controller 装配和依赖方向。完整共享合同取 [static-links](static-links.md) 的入口/一次生成/真 provider/source/URI 子集/错误，[xray-client-json](xray-client-json.md) 的完整 wire/同文件/一次来源映射/信任边界，[all-clients-export](all-clients-export.md) 的集合/ZIP/原共享源/正常页面合同；旧 accepted 执行流水按版本复用，不读其 Worker 私有原件。

真实生产链为 `Xray typed Save → PM17 CompileFrozen → BuildNodeIR/Compiler/patch → Compiled.JSON`，F01 选择 applied 的不可变 Frozen 或 saved_draft 的原 CompileFrozen，加当前真实 Client/完整 Binding/B/A/可选观察 → F04/RenderVLESS → F05/F06/F07/F09 → 原 HTTP/Clients preview/Blob → 固定官方 Core。只读 `PreparedEndpoint.Final` 中最终所选 settings.decryption；不得改读 Draft、其他 revision 或当前随机 pair。完整 C24-F02/F06/C29-F15 CSV/MD 行及本链直接 provider/caller/edge 只读核对，永久 owner 不变。

实际 source：`internal/controller/export/{types,endpoints,static,base64,xray_client,all_clients}.go`（以实际文件名定位），原 HTTP adapter/router/BuildController 构造与 PM09 productionProbeSource、PM17 applied reader/preview、Client/Binding、A/B/observation 的完整相关方法及 caller；原 Web SubscriptionExportDialog/AllClientsExportDialog/ClientsPage/REST decoder 按真实调用读。production probe 已以 applied/xray_json 消费同 F09，本题不改选择/定时/GET，不声明新监测运行成功。

## 完整加密行为

- none 原样保留。有效 `mlkem768x25519plus` 只从 final source 派生，保 native/xorpub/random 模式及实际有序认证。
- 按固定 Core 的完整 inbound Build、实际 handler 与 ServerInstance.Init/ParsePadding 解释服务端源；32 decoded bytes 用标准 `crypto/ecdh.X25519` private→public；64 decoded bytes 用标准 `crypto/mlkem.NewDecapsulationKey768` seed→1184-byte encapsulation key。保序逐个转换，不混来源。复用最小官方片段，不自写密码算法或引整个 Xray 依赖，不改 go.mod。
- 客户端采用官方 vlessenc 默认 `0rtt`、默认 client padding。服务端 seconds/range 与响应 padding 不变成客户端 RTT/padding。解析按实际固定源码的 decoded bytes 和真实 caller 语义，不加比官方更严的词法猜测或只按 key 文本长度分类。
- 新派生文件保 MPL-2.0 适用声明、标准许可 URL 和精确 upstream commit/文件/方法来源。若实际移植确需额外完整许可证文件，先报具体新增路径，不自行扩大 allowlist。3x-ui 仅行为比较，不复制 GPL 业务/UI。
- 无效或无法完整表示的源给原 `unsupported_parameter` 和准确 `compiled.inbounds[i].settings.decryption`，原 row=unsupported、URI=null、所有格式 artifact=null；不输出半个文件、不降级 none。错误/日志/URI/native/Base64/ZIP 不带 server private key、seed 或原 decryption；原受控 Draft/Frozen 存储不在此禁止内。
- none/HY2、原 transport/TLS/mask/flow 支持子集保持。F06 已把同次 F04 URI 的 encryption 原值投影 native，无第二读源。当前身份变化只诊断；当前 Binding/A/B/历史 source、mandatory cause、unknown 分层与只读保证保持。
- Push X 后仅 Save Y：applied 永远 X Frozen 的公开参数；saved_draft 为 Y、unapplied=true。正常新 Controller/同 DB-key/新 browser 读回仍如此；不 SQL 伪造 applied，不自动 Push/同步/写账本。

## Reference 的实读与复用边界

Xray `26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 与 `26.9.9@52a412d9e2f5c2a5142b1b4e2ab3771dacb8b120`：本地 `/work/xui/reference_projects/Xray-core`，用 git show 固定对象，不切 checkout。完整读 `main/commands/all/{vlessenc,curve25519,mlkem768}.go`、`infra/conf/vless.go` 两 Build 加密分支、`proxy/vless/encryption/{server,client}.go` 的 Init、`common.go` 的 ParsePadding、实际 inbound/outbound New 的 Init caller。两版本相关方法同文，conf 唯一相关差异将 legacy vnext 字段传给 transport 检查；本 native 用 flat settings。采用标准库公开派生与原配置语义，拒绝全 Core 引入/新 generator/客户端自选 profile。

3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：`/work/xui/reference_projects/MHSanaei__3x-ui`，完整相关 `GetNewVlessEnc/deriveVlessEncModes/parseVlessEncAuths`、SubService.genVlessLink、SubJsonService.genVless 及实际 controller/UI pair caller。其正常导出消费 public encryption，但有 paired store 和 endpoint；XUI 已有 final source 与 renderer，拒绝复制该存储/接口、GPL 服务/UI、额外 Vision/transport 范围。Worker 自己实读并记录采用/拒绝；不能冒用 Reviewer/PM 的阅读结论。

## 唯一 Worker 的实现、材料与顺序

先实现最不确定接缝：final decryption → 原 RenderVLESS/F04 → 原 F06 完整 native artifact → 官方 Core 实际握手。X25519 对应旧固定 Core、ML-KEM 对应新固定 Core；两种实际来源均成功。至少一次只换 public key 的真实失败，恢复原 native 文件成功；不改认证/出口，不用 none/direct 绕过。只有实际接缝成立后再完善正常页面及同库重开证明。取得首证据 report checkpoint 给 PM，并继续本合同。

复用 `tools/static-links-proof/prepare.go` 和 `run.mjs` 增加本题参数化模式；旧 accepted fixture、常量和 expected 不修改，不复制第二套实验室。材料可接受外部 JSON，随结果提供完整参数格式和实际命令。PM 不替 Worker 长期编写缺失 Go/browser 入口，缺材料返原未 accepted Worker。

本题外部 fixture 接口 `schema=xui-ve-proof/v1, fixture_id, cases[]`；case 字段为 `case_id/core_version/node_id/node_alias/client{id,name,email,vless_uuid,hy2_auth,xray_user_stat_identity}/inbound_id/ports{ssh,http,inbound,api,marker,socks}/decryption_x/decryption_y/wrong_public_encryption/marker/document/secret_key_base64`。两 case 顺序独立运行，可各用一套新 DB-key；document 为完整最小 typed Document，原 Freedom final_rules 只允许本题 literal loopback marker。输入可含不同 mode/seconds/合法响应 padding。材料读取原输入，不从被测 renderer 生成 expected。外部 oracle `schema=xui-ve-oracle/v1,cases[case_id]{x{encryption,native},y{encryption,native},source_separation,invalid,marker}`；native 是完整配置对象。Worker 用自己的不同输入和独立 oracle；无权读/改 PM 私有 input/expected。

完整材料的最小结果：

1. 正常 Controller 自构建完整 SPA、默认 poll；正常 Xray Save/Compile、完整 Binding、显式原 Push 取得真实 applied/Frozen。正常 Clients 本次原 native preview/Blob 直接交对应固定 Core run，分别得到 literal marker。保存原 HTTP/request/result、source/Frozen/compiled、Blob 和版本/hash/命令/退出码。
2. Push X 后仅正常 Save Y；原 applied X、saved_draft Y/未应用，对比独立完整 native/public oracle。至少一次同 DB-key 新正常 Controller 与新 browser/profile 回读。保原保存及冻结来源，不能重用旧 profile/伪 SQL applied。
3. raw 与 Base64 解码和同次 rows URI 的原字节一致；native encryption 正确；ZIP 用标准 reader 解出每项 bytes，与同次 inner artifact.content 全等。至少一个真实当前 Binding/B 阻断或无效 final encryption 源仍精确 reason/artifact=null。产品/错误无服务端 secret，none/HY2 做必要定向回归即可。
4. 实际 wrong-public 失败/恢复原文件成功。trace 区分 export 请求零持久写/零 Push 与正常 poll 独立写；只看必要状态，不全库每 stage 扫描或加专项。
5. 留实际所有输入/oracle、source/断言、命令与退出、失败原件、二进制/version/hash、清理结果与限制。每个有效功能小步提交；失败命令实际阻断后续依赖，不用末尾 exit0 覆盖中途失败。

PM 派前已生成本人不同 Juniper/Saffron Node/Client/stat/key/ports/marker：X25519 用新 Core、ML-KEM 用旧 Core，对调 Worker 对应。独立 `intake/oracle.go` 仅标准 crypto/ecdh/mlkem 与显式完整 native shape，不 import XUI；input/expected/oracle SHA 封存在 PM `.local/pm15-vless-encryption-2171/intake/seal.json`，后续不改封存原件。首写 RAM/磁盘/端口证据及预算在同目录 `capacity-before-first-write.json`，不是旧资源票。

## 精确写路径、文档责任与剩余 owner

Worker 只可改：

- `internal/controller/export/vless.go`
- `internal/controller/export/vless_encryption.go`（可新增 pure 私有解析/公开派生）
- `internal/controller/export/vless_encryption_test.go`（可新增，只测 RenderVLESS/ExportRawLinks/ExportXrayClientJSON 公共 seam）
- `internal/controller/export/static_integration_test.go`
- `internal/controller/export/xray_client_test.go`
- `tools/static-links-proof/prepare.go`
- `tools/static-links-proof/run.mjs`
- 本任务 `docs/pm/PM15/workers/vless-encryption-export.md` 的实施/实际材料/Reference 阅读/命令结果与限制；既有冻结正文不得静默改业务，反证先给 PM。

Worker 私有输入/原件只写 assigned `.local/pm15-vless-encryption-2171/`；必要短别名限 `/tmp/xui-ve-2171-worker`。PM 自己只用 assigned 对应 ignored 目录和 `/tmp/xui-ve-2171-pm`。不写 Supervisor 包或他 Role 树。

PM 独占同产品 PR 的必要 current：PM15 README/REFERENCE_NOTES/static-links/xray-client-json、PM16 README/WEB、PM09 README、STATUS/ARCHITECTURE、API_COMMANDS/reference_manifest（仅原 Xray/3x-ui 条目）和三 catalog 行。CSV/MD 精确字段：C24-F02 的 input/output/state_contract/debug_event/test/paths/active_worker_task；C24-F06 的 state_contract/test/active_worker_task；C29-F15 的 test/active_worker_task。MD 对应字段同文镜像，其余列/行、owner、calls/edges/modules 不变。

不触碰其余 internal、cmd、migrations、go.mod/go.sum、全部 Web 生产代码/package、router/Services/composition、PRODUCT/CONFIG_FIELDS、治理/memory、Reference checkout、旧 accepted 原件与旧保全 refs/trees。无业务 fallback/备用流程删除授权。原 xray_client.go/Base64/ZIP/Web 真实 caller 复用；首接缝反证确需扩路径时先给最小具体缺项，由 PM 沿原链处理。

Profile 仍无明确消费合同；transport/TLS/flow 扩展、Core 升级、自动 Push/监测策略、新 API/schema/第二存储不在本结果。正式动态状态、最终 head/PR/验收归档只以原 Issue/消息箱为准，不预写未来完成。

## 新本地资源、保全和通信

仅本机新私有 Controller/SQLite-key/profile、loopback SSH → 真实 CLI/UDS Agent → 官方 Core/marker，复用原 canonical/proot/service-command bridge。隔离 /etc/xui、/opt/unit 路径，不影响宿主正常服务；不冒充宿主 systemd/Bootstrap/public trust。无 VM lease、不连接现两机、不动 443/DNS/CA/ACME/counter-source、不继承 source0/.3/.22 或旧耗用票。

首写前已核本机可用 RAM/磁盘与两套端口；总体磁盘预算 5 GiB、顺序 build RAM 3 GiB、运行 1536 MiB。Worker 用 loopback 32171..32178，PM 用 32271..32278；各为 SSH/HTTP/inbound/API/marker/SOCKS 和两个预留。每场运行前仍 fresh 核容量与 bind，明确实际短 UDS、PID/root/用途/退出条件，先记录再启动。Worker/PM 所有证明串行，前场全部退出后下一场，不留闲置服务。预算不够报准确缺项，不能停正常服务挤空间。

仅停止本题明确记录 PID/子进程，收尾重 bind 全部题内端口并核 UDS 无监听；清理只删本题新临时资源。所有原件含失败、输入/oracle/key/binary/DB 保留，Worker 完工后 PM 负责原件位置/owner/用途/解除条件及树收口；PM 树最终由 Supervisor 处理。共享根/旧 refs/trees 永不回收。无冻结 Zcode 机械任务，不派不等。

消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，统一入口 `/work/xui/tools/role-mailbox/role-mailbox`。Worker 首核配置/assigned/冻结提交后 report status，重要提醒先 attention；status/ack 不唤醒上级。首接缝 checkpoint、真实反证 decision/blocked、完整 delivered 均附原证据；普通技术独立继续，不等 checkpoint 批准。PM 独占 Worker 控制/返修/验收。

## PM 独立验收与完成边界

PM 自己完整读最终产品 diff、spec/provider/固定 Reference、全部本题 runnable source/input/assertion；亲跑上述最小集合，用派前不同输入与新 DB-key/profile/self-build。材料不全返原 Worker；不先 accept 再自行长期补入口。足够证据后同产品 PR 整理全部授权 current、准确三行字段镜像，固定 head review/merge，核 remote main/Issue、Worker delivered/accepted/自然终态/archive 和实际资源收口。尚有具体未完目标不能报告 delivered，checkpoint 不是交付。

最终给 Supervisor 短包：用户前后行为、实际首接缝/consumer、独立 input/oracle hash 和关键原件/命令、完整相关 current 正文与三行字段核对、exact 产品 head/merge/remote/Issue/Worker lifecycle、资源与树 owner/限制。原 create/指令结果未知仅核原 ID，不新建替代；原件保留。

## Worker 实施与原始证据

Worker 首核实测 thread `01a16736-7d47-75b2-afbf-32b529d67489`、非空 turn `01a16736-7e5d-7150-b5cc-dc66876c619f`、Sol/high/never/full、自有 root HOME/CODEX_HOME；clean assigned detached `aae3bdd2`，fresh fetch/Issue2171 OPEN/无本题PR。本人写入只在七代码材料路径、本节和本树 `.local/pm15-vless-encryption-2171/`。首写容量原件 `capacity-before-first-write.json`：约7.65GB可用RAM、1.92TB磁盘，32171..32178全可bind。无下级/第二branch/Issue/PR。

本人实读固定 Xray 两 commit 的 vlessenc/curve25519/mlkem768、VLessInbound/OutboundConfig.Build、inbound/outbound.New→Init、Server/ClientInstance.Init、ParsePadding。两固定对象 diff 核相关 Init/派生相同，conf差异为legacy vnext传参；采用最小 MPL 配置解析及标准 crypto/ecdh/mlkem 公钥派生，客户端跟官方 vlessenc 的0rtt/默认padding，不复制seconds/响应padding。Build先统计短padding后按字节切前缀，再由实际New解码→Init解释keys；不按文本长度猜认证，不增加比官方更严的Base64词法。新文件保MPL标准声明/URL及精确commit/文件/方法。本人实读3x-ui固定2730e4d的GetNewVlessEnc/deriveVlessEncModes/parseVlessEncAuths、controller和InboundFormModal真实pair caller、SubService.genVlessLink与SubJsonService.genVless：采用公开encryption消费形状，拒绝GPL代码/UI、paired store/endpoint/生成器及额外flow范围。读取使用git show，不改Reference checkout；3x-ui dubious ownership只用命令级safe.directory。

已将final decryption公开投影接到原RenderVLESS，原F04/F06/Base64/ZIP不改来源。公共seam测试覆盖两认证/三mode/有序多key、CRLF解码语义、无效padding/来源的精确unsupported/null、原source不变与所有文件无服务端secret；export整包通过，原none/HY2/transport/TLS/flow回归同时通过。

首接缝原件：本树私有 `seam-cedar-r5/`（X25519/26.7.28）和 `seam-indigo-r1/`（ML-KEM/26.9.9），各 `seam-proof.json`、`prepared-frozen.json`、`prepared-core.json`、`seam-result.json`、原native、wrong-native、curl命令/stdout/stderr/status、PID/log和cleanup。两个均为真实CompileFrozen最终JSON→原F01 saved_draft→F04→F06完整native，逐对象等独立oracle→官方Core实际marker；只换public的实际curl失败、恢复同一路径原native字节后marker成功。当前首证据仅直接Core服务端接缝，正常生产Save/Binding/Push/SPA Blob/重开仍在继续，未delivered。

Worker不同身份为Cedar/Indigo，ports32171..32178顺序运行。标准库独立 `.local/.../oracle.go` 无XUI import；实际输入/oracle在 `intake-v2/{input,expected}.json`、seal.sha256。第一份生成器v1的Freedom typed字段形状在执行前核出错误，原input/expected/source/seal全保；v2按真实typed contract重建且未改封存输入。第一次prepare因直接decode无JSON tags的GlobalClient漏snake_case字段失败，保 `seam-cedar/`及log，改成显式外部DTO映射后用新root成功。首runner r3/r4同步curl阻塞同Node事件循环marker而超时，失败阻断负控/成功声明且已清进程；独立线程诊断原件 `diagnostic-r3/` 实证配置可通，runner改异步后r5及Indigo通过。公共seam第一次测试误把非法Base64尾!当完整32bytes，实际解码仅30bytes，保失败log，纠正测试输入为官方接受CRLF后通过；生产解析未为此放宽。全部失败原件保留。

首接缝可复跑命令（ROOT必须是本树本任务下不存在的新目录，两case串行）：

```sh
node tools/static-links-proof/run.mjs ve-seam ROOT http://127.0.0.1:32172 INPUT_JSON ORACLE_JSON cedar-x25519
node tools/static-links-proof/run.mjs ve-seam OTHER_NEW_ROOT http://127.0.0.1:32172 INPUT_JSON ORACLE_JSON indigo-mlkem
```

每场首跑fresh容量/端口/PID-owner证据，finally退出全部本题子进程并重bind端口；原件含两官方zip/binary保在私有deps。首接缝成功不等于正常Push/浏览器验收；后续复用原serve/prepare装配继续。


正常生产材料已取得第一组 Cedar 的完整成功原件 `production-cedar-r4/`（总体退出0）：正常Xray原Save/Compile/Clients完整Binding、原Push Task succeeded、同次原native预览/Blob/官方Core marker及wrong-public56/恢复0；Save-only Y后applied X和saved_draft Y均匹配独立完整native oracle，新Controller PID/新独立browser profiles读回保持。raw/Base64解码与同次rows URI完整LF字节相等；正常Add to ZIP→同次ZIP Blob→Python标准zipfile解出逐项原artifact bytes，当前Binding disabled时三格式和ZIP全null。原trace将export请求goroutine零持久写与生产poll写分开；没有禁用poll。后续第二key组和最终原件索引仍在继续，不据第一组完整运行提前delivered。

本题原serve共享装配新增ve模式，无第二实验室；overlay仅增加HTTP边界/SQLite pre-update观察和标准SPA资产嵌入，另构建无trace正常Controller binary。旧runner固定main import/StartController anchor已过时，第一次生产r1构建失败，已按当前main真实caller只在runner选择缺失import/当前启动位置，不改cmd。r2发现新短UDS父目录默认0770被Agent真实拒绝，r3修至0700；r3随后遇JS let初始化顺序错误，runner移动首部后r4整链成功。r1/r2/r3全部原件和退出保留，失败均阻断依赖动作。短UDS通过`XUI_VE_SHORT_ROOT`仅允许 `/tmp/xui-ve-2171-worker` / `/tmp/xui-ve-2171-pm`，capacity按实际alias记录/核监听并清本题stale socket；PM可在本人assigned本题目录用自己的不同input/oracle运行，未读取或修改PM封存原件。PM的first-seam-001指令已handled回执，current/catalog仍由PM独占。


Indigo第一组正常生产原件 `production-indigo-r1/` 已完成Save/Compile/Push/原Blob/新Core marker、wrong-public56/恢复0、SaveY来源隔离/同库重开/各格式/Binding阻断/只读trace；末尾新加的只读receipt错误要求disabled Binding的saved编译仍含用户，因此该整体命令真实退出1，binary-manifest等依赖动作被阻断。按实际caller修正为applied Frozen保enabled/原成员；当前disabled saved编译clients=[]，禁用前compile-y原响应保Y/真实成员。未改产品或输入/oracle；独立`ve-receipt`在两原件root只处理已保全source文件，均退出0、各只有一次原显式deploy，补binary/source证明并核TCP/UDP八端口与实际UDS alias释放。失败原始log和source保留，不改写原失败成成功。最终材料入口还会在clean提交固定版本顺序执行两组并保本次source快照；此处不预写结果。
