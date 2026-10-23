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

唯一Worker首核：thread `01a16736-7d47-75b2-afbf-32b529d67489`、非空turn `01a16736-7e5d-7150-b5cc-dc66876c619f`、实际Sol/high/never/full、自有root HOME/CODEX_HOME；assigned clean detached `aae3bdd2`，fresh fetch/Issue2171 OPEN/无本题PR。本人未建下级、第二branch/Issue/PR，未读PM私有input/oracle，未改current/catalog或范围外生产路径。PM的`pm15-2171-first-seam-001`已handled回执。

代码与材料连续提交：`9c6f8934`公开投影/公共seam/首真实Core接缝；`ffacb0d4`复用原serve的正常生产参数化材料；`e6898d23`修正disabled Binding只读证据并保当次source快照。最终两完整正常运行在clean `e6898d23d00ad322fe097d0ae858166d6a1d1682`，各proof-head.json的tracked_status为空；末尾此证据整理只改本节。实际只改五个代码材料文件和本任务：vless.go、新vless_encryption.go/test、原prepare.go/run.mjs，未改其余允许但无须修改的两个旧测试文件。

### 本人Reference与采用边界

本人用git show完整实读固定Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c`的vlessenc/curve25519/mlkem768、VLessInbound/OutboundConfig.Build、inbound/outbound.New→Init、Server/ClientInstance.Init及ParsePadding；与`52a412d9e2f5c2a5142b1b4e2ab3771dacb8b120`定向diff核上述解析/派生相同，conf相关差异为legacy vnext传参，flat native不受影响。采用最小MPL配置解析与标准crypto/ecdh/mlkem公开派生，按Build的padding字节切分再按真实New解码/Init解释认证并保序；不按key文本长度猜类型或加更严Base64词法。客户端跟官方vlessenc的0rtt/默认padding，不抄seconds/响应padding。新文件保MPL标准声明、许可URL及精确upstream commit/文件/方法；未引整Core依赖或改go.mod。

本人实读3x-ui固定`2730e4d071ae7d05225d44930463fccfa89b630e`的GetNewVlessEnc/deriveVlessEncModes/parseVlessEncAuths、controller与InboundFormModal真实pair caller、SubService.genVlessLink、SubJsonService.genVless。采用公开encryption的原URI/native消费形状，拒绝GPL业务/UI、paired store/endpoint/生成器与额外flow范围。读取未切或修改Reference checkout；dubious ownership只用命令级safe.directory。并已读本题三catalog完整CSV/MD行、实际final/source/身份/Binding/A-B/observation、原root/HTTP/REST/Clients/Blob与productionProbeSource直接链；未改变provider/永久owner或监测选择/定时/GET。

### 独立输入与完整复跑入口

所有原件相对本assigned树 `.local/pm15-vless-encryption-2171/`，不在Git。Worker不同身份为Cedar/Indigo，ports32171..32178；标准库独立`oracle.go`无XUI import。实际封存`intake-v2/input.json` SHA256 `25835f6ad4ef68865ef83e4cff730a82f40d8d6a3a9767bb1ec3ab46cf3a3aec`、`intake-v2/expected.json` SHA256 `9a0acf16eb6be31b09658e7a133e48974476931f99c198d8f2577570dfae0de2`，源与两输入seal复核均未变化。

完整参数沿上方冻结接口：input schema=`xui-ve-proof/v1`，fixture_id，cases数组；每case为case_id/core_version/node_id/node_alias、client的六个精确snake_case身份字段、inbound_id、ports六字段、decryption_x/decryption_y/wrong_public_encryption、marker、完整typed document、secret_key_base64。oracle schema=`xui-ve-oracle/v1`，cases按case_id索引；x/y各为encryption和完整native对象，另有source_separation/invalid/marker。原件生成器、input与expected可直接检查，不由被测renderer反算oracle。实际两case_id为`cedar-x25519`、`indigo-mlkem`。

从本人或PM assigned cwd运行（ROOT必须是本树本任务下不存在的新目录，前场退出后下一场；BASE与fixture实际http端口一致）：

```sh
node tools/static-links-proof/run.mjs ve-deps
XUI_VE_SHORT_ROOT=/tmp/xui-ve-2171-worker node tools/static-links-proof/run.mjs ve-seam ROOT BASE INPUT_JSON ORACLE_JSON CASE_ID
XUI_VE_SHORT_ROOT=/tmp/xui-ve-2171-worker node tools/static-links-proof/run.mjs ve-proof OTHER_NEW_ROOT BASE INPUT_JSON ORACLE_JSON CASE_ID
```

PM使用自己的input/oracle、assigned `.local/pm15-vless-encryption-2171/`、BASE与32271..32278，并明确设`XUI_VE_SHORT_ROOT=/tmp/xui-ve-2171-pm`；32271也会选PM默认alias，绝不需要复用Worker路径。仅允许两个已授权短alias。`ve-prepare/ve-node-init/ve-ssh/ve-receipt ROOT INPUT_JSON CASE_ID`是原prepare内部模式；`ve-receipt ROOT BASE INPUT_JSON ORACLE_JSON CASE_ID`的Node模式只处理已保全原source、补证明/manifest，不启动服务或重写DB。

实际完整命令与退出码在`verification-commands.json`及`final-{cedar,indigo}.log`。每场自构建正常完整SPA、无trace正常Controller和仅加HTTP/SQLite观察的Controller、真实xnode/Agent/prepare；原serve/SSH/SFTP/proot/service-command bridge复用，无第二实验室。source/、source-receipt.json保当次五源文件与hash，binary-manifest.json保全部binary/hash、官方version/commit/archive hash、input/oracle hash。

### 取得的结果与原件定位

首接缝`seam-cedar-r5/`（X25519/26.7.28）、`seam-indigo-r1/`（ML-KEM/26.9.9）已通过：真实CompileFrozen final JSON→原F01 saved_draft→F04/F06完整native逐对象等独立oracle→对应固定官方Core marker。各只换public的真实curl56且无marker，恢复同路径原native字节后curl0/marker；seam-proof.json、原source/DB-key/binary/log/命令/cleanup齐全。checkpoint2312已给PM，PMfirst-seam-001独立核首证据成立；未以首证据冒充整题完成。

最终正常生产两组均退出0：

| 原件目录 | 官方Core/认证 | 真Push revision | 每组export请求 | export持久写 | 独立生产poll写 |
|---|---|---|---:|---:|---:|
| `final-cedar/` | 26.7.28 / X25519 | `7d89138db76180f36a671b486c94ff7b` | 13 | 0 | 15 |
| `final-indigo/` | 26.9.9 / ML-KEM768 | `fadab5dc25ed7f863329d3ba1dd440f3` | 13 | 0 | 5 |

两组都经正常Xray原Save/Compile、正常Clients完整Binding、原显式Push Task succeeded；同次原native完整preview=artifact=Blob，直接运行对应官方Core得独立literal marker。只换public原文件真实curl56、恢复原字节curl0；没有更换UUID/出口、none/direct绕过。实际server、Client、source、编译、request/response、Blob、CLI/SSH与进程原件均保留。

Push X后只正常Save Y，applied仍X完整native oracle，saved_draft为Y/unapplied；同DB-key新Controller PID与每读新browser/profile再核保持。applied在SaveY后及重开可真实unknown，未伪造运行确认。raw与Base64解码逐字节等同次rows URI和末LF；正常Add to ZIP/同次ZIP Blob经Python标准zipfile解出每项bytes=同次inner artifact.content。当前Binding明确disabled后，三格式与ZIP全artifact=null，row.uri=null/blocked且精确binding_disabled；applied Frozen仍保旧enabled Binding/认证，saved禁用后clients=[]，禁用前compile-y原响应保真实Y成员。

每组最小入口索引：`save-{x,y}-request/response.json`、`compile-{x,y}-request/response.json`、`binding-save-*`、`push-accepted/result.json`；`browser-x.json`及各`*-proof.json`、`blob-consumption.json`；`after-save-*`/`reopened-*`；`format-{raw,base64}.json`、`zip-response/request.json`、`browser.zip`/`zip-reader.*`/`zip-extracted/`；`blocked-*`；`persistent-applied/saved.json`与`persistent-proof.json`（各只一次原显式deploy，完整Frozen/config/JSON、原stat-UUID/Binding与key hash）；`db-trace.jsonl/summary.json`区分零export-stack/HTTP-goroutine持久写与poll独立写，无行数据。汇总只引用原件的`final-summary.json`。

公共seam测试与原export整包退出0（`public-seam-tests-r2.log`）：两认证/三mode/有序多key、CRLF按decoded bytes、无效padding/源精准unsupported/null、final不变和原none/HY2/transport/TLS/flow回归。原F04/F06/Base64/ZIP/Web生产文件不另改写；未扩大transport/flow或绕过当前身份/限制。

### 原失败保全与资源边界

原失败均真实阻断后续依赖，未用末尾exit0掩盖：v1生成器Freedom typed字段形状在运行前核错，原input/expected/source/seal保留，v2新封存未覆盖；`seam-cedar/`首次外部Client DTO漏snake_case字段，改成显式映射后新root成功。首seam r3/r4同步curl阻塞同Node marker事件循环，保失败与`diagnostic-r3/`独立线程反证，改异步后r5成功。首次公共测试误把非法Base64尾!视作32bytes，实际仅30，保失败log后纠正为官方接受CRLF，未放宽产品解析。

生产r1旧runner main import/启动anchor过时构建失败，只在runner按当前caller注入缺失import/观察；r2短UDS父目录0770被Agent拒绝，改本题alias0700；r3 JS初始化顺序失败，移动首部修正，三原件和失败log保持。`production-cedar-r4/`整链0；`production-indigo-r1/`网络/浏览器全通过但末尾receipt误要求disabled saved成员仍存在，真实整体1，依赖manifest被阻断；按实际Binding语义修正只读断言，两旧root后续receipt均0，未改产品/input/oracle。最终两clean完整新root均0。附加Python裸TCP rebind因TIME_WAIT报98的负检查保`final-postcheck-failed.json`；ss无listener，用与Go/Node真实监听相同的SO_REUSEADDR重核TCP/UDP八端口成功，不称遗留服务已运行。

首写容量原件`capacity-before-first-write.json`，每场capacity/每场运行前capacity-before-run及PID-owner记录；总预算5GiB磁盘、顺序build3GiB RAM、运行1536MiB，实际全包约1.4GiB。只使用本人新本地loopback资源，未连接两VM、动正常服务/旧lease或读取其他Role私有材料。各场process-cleanup/cleanup记录全部本题子进程终态、TCP/UDP32171..32178重bind及UDS无监听；最后`/tmp/xui-ve-2171-worker`残余lock/Chrome scratch完整移入本任务`short-root-retained/`，短alias已移除，`short-root-cleanup.json`保映射。DB/key/input/oracle/失败/source/binary全部原件保持。

资源与树现交PM15-2171保全，目的为独立验收/必要返修/归档原件映射；解除条件由PM在验收合并及材料保全安排后精确处理本Worker树，不回收共享根/他Role资源。固定Core本地proot/service-command bridge只证明真实原链消费，不是宿主systemd/Bootstrap、公网部署、CA信任或新监测交付。PM独立验收、同产品分支/PR集成/current/catalog/merge/archive仍由PM负责，本Worker不预写其完成。

## PM 独立验收结果

PM15-2171 本人完整审最终产品、适用 spec/直接 provider、固定 Reference 相关方法及真实 caller、全部新增/改动 runnable source/input/assertion 与共同 serve/SSH/UDS/Core 路径；原 Worker 最终 clean detached `98c328ac32945f8da4552b55c77be303dc5bbb6e` 的首接缝与全部最终正常材料已逐项核对。首证据审查为 PM 本题 ignored 目录 `first-seam-review.json`，最终 Worker 原件审查为 `acceptance/worker-material-review.json`；两者不替代 PM 自己运行。

派前标准库 oracle、独立 input 与完整 native expected 原封存零修订：input SHA256 `091dcaeefe9058fe875dccbfc6885b782f0eb4a5ce722a880cf8c000190f2f09`、expected SHA256 `85d93a0bccd9259e8fc2ba779d94a00268bf44b5486d059815fc9bb38338ff9d`。PM 使用不同 Node/Client/stat/key/marker 与 32271..32278 新本地端口，对调两认证的 Core 版本，在 clean 产品 `9318738b8081898f24478e661d235bb3df6fc761` 自构建完整正常 SPA/Controller/CLI/Agent 顺序亲跑。后续只整理文档；固定 head 审查核对实际运行的五代码材料原文/hash，精确最终 head/merge/main 取原 Issue/PR/消息箱。

| PM 原件目录 | 官方 Core / 认证 | 实际 Push revision | 原 Blob SHA256 | export / 持久写 / 独立 poll 写 |
|---|---|---|---|---|
| `pm-juniper/` | 26.9.9 / X25519 | `3c2a5da61f33254ab0d3c59f14e35cba` | `8fb61abc6d922cb30da08ea182057dd614d4b70ed6cc4c68a9c37f43c7e872b5` | 13 / 0 / 11 |
| `pm-saffron/` | 26.7.28 / ML-KEM768 | `f5390eb971e685da1423112ca5c781ea` | `34e747958de5390554d7eeb92ca386aa244461c50d7d4a7de2919114973bbd31` | 13 / 0 / 16 |

两组均实际整体退出 0：正常 Xray Save/Compile、Clients 完整 Binding 与原显式 Push succeeded；完整 native 对象等独立 oracle、同次 preview/artifact/Blob 原字节相等，原 Blob 直接对应固定官方 Core 获各自 literal marker。只换 encryption 的 public key 后 curl 56 且无 marker，恢复原文件 curl 0/marker。Push X 后正常 Save Y，applied 仍 X Frozen/原 revision，saved_draft 为 Y/unapplied；同 DB-key 新 Controller PID 与每次新 browser/profile 回读仍保持。raw/Base64 与同次 URI 字节、标准 ZIP reader 解出的原 inner artifact bytes 一致；当前 Binding 禁用后所有格式/ZIP artifact 与 URI 均 null，精确 binding_disabled。每组只有一次原显式部署；export-stack 与 HTTP-goroutine 零持久写，默认 production poll 的独立写保持并单列，不用总写数推导导出副作用。服务端私钥/seed/decryption 未进入导出或诊断。

PM 实际检查 `/usr/local/go/bin/go test ./internal/controller/export ./internal/controller/httpapi/export -count=1` 与 `node --check tools/static-links-proof/run.mjs` 均退出 0；两正常 proof 自构建包含完整 SPA、Go binary 与观察构建。完整命令、开始/结束与退出取 PM `acceptance/commands.json`/各 log。复跑仍用 Worker 已交参数入口，不手造 Blob 或从 renderer 倒填预期：

```sh
XUI_VE_SHORT_ROOT=/tmp/xui-ve-2171-pm node tools/static-links-proof/run.mjs ve-proof .local/pm15-vless-encryption-2171/pm-juniper http://127.0.0.1:32272 .local/pm15-vless-encryption-2171/intake/input.json .local/pm15-vless-encryption-2171/intake/expected.json Juniper
XUI_VE_SHORT_ROOT=/tmp/xui-ve-2171-pm node tools/static-links-proof/run.mjs ve-proof .local/pm15-vless-encryption-2171/pm-saffron http://127.0.0.1:32272 .local/pm15-vless-encryption-2171/intake/input.json .local/pm15-vless-encryption-2171/intake/expected.json Saffron
```

上述是实际原运行命令；复跑须另选新输出目录并重新核本题容量/端口，不能覆盖已保原件。PM 汇总 `acceptance/pm-proof-summary.json` 逐项引用正常 Save/Compile/Binding/Push、五次原 native 与 Blob、wrong/restored 文件、immutable Frozen/saved、ZIP、trace、真实 source/binary manifest 和 cleanup；原始 input/oracle/source、失败材料、DB/key/binary/profile 全部留在各 assigned `.local/pm15-vless-encryption-2171/`。Worker/PM 题内进程均已退出，两套八 TCP/UDP 端口及 UDS 已核无本题监听；两个短 alias 的 scratch/lock 已原样移到各自 `short-root-retained/`，alias 已移除。

PM 负责原 Worker 的业务 accept、原 thread 终态/archive、唯一 [PR2172](https://github.com/wcyws/xui/pull/2172)固定 head review/merge 与原件/树 owner 收口，完成事实和资源解除条件保存在原 Issue/消息箱及 PM `delivery.json`/`resource-retention.json`，不由本文预写。保留本地 proot/service-command bridge 的真实 SSH→CLI/UDS Agent→官方 Core 证明边界；没有 VM/旧 lease、宿主 systemd/Bootstrap、公共 CA/信任或新监测执行声明，原 none/HY2/transport/TLS/flow 与 Profile 等未交边界保持。
