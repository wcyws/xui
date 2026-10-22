# 正常 Xray 固定版本安装与显式运行更新（#2165）

本页是一个完整可验收结果的唯一合同。integrating PM07-2165 直属稳定 SUPERVISOR；唯一正式 Worker `WORKER-PM07-2165` 直属本 PM。永久领域 owner 不变。产品分支 `codex/pm07-core-update-2165`，Issue [#2165](https://github.com/wcyws/xui/issues/2165)，原始基线 `873414e9ca205962c9a8547d3a4bb2f999a078d5`。合同 v6，2026-10-22；原Worker执行合同v5保留，新增资源v7配对收紧，代码/验证/catalog路径与业务断言未变。Worker已完整交付，PM以事前另一组冻结输入和自己的正式构建完成完整独立现场；产品与文档同一PR收口，精确合并/Worker验收归档终态取原Issue与消息箱。

来源是 `/work/xui/.local/supervisor-core-update-20261021/pm-task.md`（SHA256 `c1f462548b0a428d98509beb660434447f121be273ed3f07bec3268dd6d7ce64`）、`pm-allowlist.json` v7（`560bfb19b17dfa7c8e6db5b34aafb790871f2561c165c909afc6a00553603a8c`），及已 accepted 的 [Reviewer2164 原完整判断](https://github.com/wcyws/xui/issues/2164#issuecomment-6315369064)（report SHA256 `c8324b912c3804e2f6906e3e27fec28bece28db4b338b165f3b30e94bd919344`）。decision2237 明确替代 decision2228 的外部测试包修复方式；decision2243 仅补原重开DB末场的资格fixture，decision2231 的准确控制路径/首写保全保持，decision2274 配对收紧之后新运行的硬限和fresh门槛。Reviewer/旧 Worker 不运行或重开，旧 Worker 私有原件不访问。公开固定 Reference 按其 JSON evidence 精确路径读取。

Worker 初始 `gpt-6.1-sol/high`、never/full：有界 Reviewer 已核清共享接缝，使用 DELIVERY 默认完成这一内聚结果；如实返回接口反证。不得辅助 agent、另建产品分支/PR或拆成无真实后续 consumer 的 provider 交付。PM 独写领域/全局文档、catalog 与验收判断；Worker 独写本合同授权代码和验证材料。

## 用户结果与明确边界

正常已保存 Node 的 Xray 工作区可读支持目标、观察官方发布、明确选版本、确认一次可信安装；安装不改变旧进程/有效配置/Draft/applied。局部 Submit 仅修改 `core.target_version`，保留 core.type/APIAddress 与全部其他已保存字段；原显式 Save 保存，原显式 Push 编译并实际切换已安装目标及当前限制。三种结果按原 Task、原 GET Draft 与 Node detail 分别回看；取消确认前零 POST，接受后关闭页面不取消后台任务。

保留 `26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`；唯一新增 `26.9.9@52a412d9e2f5c2a5142b1b4e2ab3771dacb8b120`。只接受这些 bare 值或准确 v-tag，规范化 bare。官方发布标记不推导兼容性；`26.10.17` 不纳入。没有任意 URL/arch/hash/Core/runtime 参数、自动升级/重启/Save/Push、多 Core、清包/删除版本、配置回滚、历史补允、通用版本/Node 升级/资源平台、第二安装库或 current-config/部署真相接口。已有兼容/fallback 业务代码保留；删除须沿原链取得明确用户授权。

正常 Node 需要本题 `xnode` CLI 和 Agent；交付现 `tools/release/xnode/build-artifacts.sh` 可构建版本和准确安装前提。Core 安装不得暗中更新它们；旧端 command 不支持的真实失败可见。私有证明使用同入口产物，不能手工绕开正式生产调用冒正常功能可用。

## HTTP、Task、Node 安装

| 原领域入口 | 完整输入/输出与行为 |
|---|---|
| C18-F01，GET `/api/v1/core/versions` | `{versions:[{version,tag,source_commit,prerelease,release_id}],read_at}`，两固定目标的支持元数据，无执行参数/SSH/缓存/DB。26.9.9正常生产与独立亲验已通过，实际架构/OS边界见验证记录。 |
| C18-F02，GET `/api/v1/core/versions/official` | 本次 GitHub 默认一页 `{repository:"XTLS/Xray-core",versions:[{tag,prerelease,published_at,supported}],read_at}`；supported 仅固定集合相交。手动刷新，失败 safe error，不使用缓存兜底/分页/history/latest 选择。 |
| C02-F34→C18-F04→C18-F03/C05-F04，POST `/api/v1/nodes/{id}/core/install` | body 严格只有 `{version:"26.9.9"}`。先核真实 Node/精确参数/私有依赖，再原 202 queued Task，一次 Dispatcher 与共享 authenticated/trust SSH；private plan 在受理前冻结。 |
| CLI/UDS→N07-F02 | `xnode core install --json` 从 private stdin 消费两目标 frozen plan，Node root/Debian12或13/native uname amd64/arm64自下载固定官方 archive；下载在连续 traffic owner 外。原 UDS `core.install` 薄注册调用 `slots.InstallCore`。先 SHA 后候选执行，可信实际版本后独占发布 `/opt/xui/cores/xray/<version>/xray`；相同可信文件复用，异值已有文件拒绝，旧文件保留。 |

安装 kind/log source 统一 `node.core.install`，原 Task 九字段、queued/running/success/failed 不变，不新增 schema/store/replay/retry。payload 仅 `node_id/core_type/version/release_id/source_commit/plan_id/phase/outcome/architecture/archive_sha256/binary_path/binary_sha256/actual_version/installed/ssh_exit_code/error_code`。未观察的 arch/hash/path/version/installed/exit 为 null。phase `probe/download/verify_archive/install/complete`；outcome `queued/installed/reused/failed/partial/unknown`。完整成功才确认 installed：true 新独占发布，false 可信原文件复用。缺失/错配 receipt 不确认成功；已知安装成功而反馈/持久化后失败，保安装事实及原 cause。C05-F04 `Run(ctx,nodeID,command,stdin)` 返回完整分离stdout/stderr，反馈仅据实际回包；不冒实时RunStream sink，不以缺exit的结构默认0推成功。原 stdout/stderr Feedback 按 stream/sequence，safe system 只写阶段/目标/结果，不记录 private stdin/config/policy/auth。

| 失败来源 | 稳定公开结果 |
|---|---|
| malformed JSON | 原 `API_BAD_JSON`，零 Task/SSH |
| 未知字段/非两准确版本 | 原 `INVALID_ARGUMENT`，零 Task/SSH |
| Node 不存在 | 原 `NOT_FOUND`，零 Task/SSH |
| 受理前依赖/私有 source 不可用 | 原 `UNAVAILABLE`，零 Task/SSH |
| root/OS/native arch/旧 command | probe，`core_root_required/core_os_unsupported/core_arch_unsupported/core_command_unsupported`；只据实际观察 |
| 官方下载失败 | download，`core_download_failed` |
| archive digest 不符 | verify_archive，`core_archive_digest_mismatch`，任何 candidate exec 前拒绝 |
| zip/member 或实际 version 无效 | install，`core_archive_invalid/core_version_mismatch` |
| 已有目标异值 | install，`core_existing_binary_conflict`，无覆盖 |
| 其他已知 installer/provider 失败 | 当前真实 phase，`core_install_failed`，保原内部 cause |
| receipt 缺失/身份/版本/摘要/路径错配 | 原 Task failed/unknown，`core_receipt_invalid`；transport 未知 exit=null，无重放 |
| 已发生安装后反馈/结果记录失败 | partial，`core_feedback_failed/core_result_record_failed`，保实际安装事实与原 cause |

provider 错误到这些 code 必须有唯一类型/分支映射；不能以全文 string 猜成功。范围内普通实现修正由 Worker 提反证、PM 原位明确，不以 code 表要求新通用 error 框架。

固定官方信任数据来自 accepted Reviewer 四 archive/member 只读摘要，不另从 live latest 推导。两 release ID 为旧 `360920780`、新 `385102732`，新 prerelease=true。x64 archive/binary SHA256 旧 `8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40` / `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`，新 `1eb9175d0f0a8f8149c9230a7fc5ae66ce332ed20a53155ce61fe62e3f58b7df` / `c4ae6798c38e0e5343b192406746333cd0ba7ff3eb984f8c4b9939dcb68c3f8a`。arm64 archive/binary 旧 `f5698bb218ada3b4022db26fafc39601c5f53b46b19eb76c9616325985807501` / `4b8af237444801bf17b3dc10a1c5c24581fbe3d433eba3d78c6c3a0da1df56fc`，新 `3e38d72dfc5eb65c91df0e5583e9b6676c32232041da47de6ae73946b526d66c` / `c1defe42b6db958a97c5e049a02a00a4baaedaca7b51c1c229f0830e288acef5`。

## 同次 Apply、旧 pair、限制与确认

生产 `ApplyService` 在原独占连续 owner 内复制一次 received wire，验证/read 一次完整 Bundle，按 manifest 选择两固定 trusted installed binary，核文件 hash/实际 version；使用真实 loaded `ConfigPath`。Apply 不下载。旧 `ConfiguredCore` 在变更前保留；只在跨 binary 时核其可信 loaded pair、Running 与 immutable 完整 confirmed source 精确配对。缺/不配对在 Stop/替换前沿 `node.deploy_apply_failed` 与准确 failure phase 拒绝，并显示先对原旧 target 显式 Push 建立 source 的路径；首次 Bootstrap/同旧 target 不加全局 source gate。

主链仍是候选配置 check→原 stop 且 zero PID→替换唯一 cfg→Bind/Start→F05 读取本地当前 A/最近中心 B/准确 counter/now 与完整认证→effective policy→immutable 完整原 source→Running record→原 receipt→Controller finalize/applied。不清或倒回 counter/raw/ledger/cycle/lifetime/自动计划；完整 source 保留被限制成员原 auth/email/level/maps。check/apply 阶段新增实际 `core_version/binary_path/binary_sha256`，与 Enforcement.Core/boot/requested revision 的真实同次 pair 相符才整体成功。

只有原 checker Started 且 exit0 后的失败分支调用一次现 `RestoreConfirmedConfig`；用变更前旧 pair/source、恢复时最新 A/B/准确 counter/now，不传 candidate pair 或复用接受前时间。保候选 failure cause/phase、requested 新 revision 与实际 restored 旧 revision、Task failed；unknown/unavailable 不覆盖原 confirmed/source，不将另一次成功或恢复冒新 target 成功。每独立请求 `Previous=nil`，不保 Previous cache、不扩大 unchanged 历史证明。

原 runtime_confirmation 只使用同次 private plan/真实 boot/当前限制/一次 observeUnknown；restart/restore 后旧窗口不继承，完整失败不被别窗覆盖。在线段只扩两 verified target 及对应 commit，坏段独立未知，不改采样/raw/reset/计量。原 Node detail/Task/GET Draft 足够，无新观察 writer。

## 唯一 Compiler 目标映射

在 canonical/raw 合成后、maps/trace/JSON 前集中一次两 target 映射。新目标拒绝有意义的旧 `quicParams.udpHop`（typed 根、download 子配置、final raw），只有真实全零无效 hop 可省略；拒 final raw outbound `proxySettings`；拒 freedom 配合非 None `sockopt.addressPortStrategy`。保存值与旧 target wire 精确保留。失败原子零 `CompiledNode`，稳定 typed `xray.compiler.target_version_unsupported`，context 准确 `target_version/path/reason`。

TLS `allowInsecure=true` 保原 typed unsupported，显式 false、pin/name 原值原来源，不自动生成。REALITY 无显式 minClientVer 时采用所选官方 Core 行为：旧默认26.3.27，新取消该隐式默认；说明差异，不补业务默认，显式 raw 原值保留。WG 已交完整14字段与受影响最小网络例必须实际验证；不重跑旧 WARP provisioning/现场/全矩阵。只声称本题实际验证配置支持，`-test` 通过不替代字段消费判断。

## Reference 与直接依赖

先读相关完整函数再复用。优先现 Bootstrap native/self-download 部分、InstallCore/TestConfig/GetLoadedCore/Bind/Start/Apply/Restore/source/writer。3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 GetXrayVersions JSON/list 逻辑必要直接移植，适配 context/direct HTTP/safe errors 与固定集合，不移植其15min cache/失败 fallback、任意数值 minimum、Stop-before-download/覆盖/forceRestart/StatsLastValues清空。移植保完整 GPL-3.0 license 至 `internal/controller/coreversions/LICENSE.3x-ui` 和来源/修改说明。Xray-install `e741a4f56d368afbb9e5be3361b40c4552d3710d` 的固定公开脚本只作相关 env/download/安装比较，不移植全脚本/unit/dropin/enable/retries。Xray-core 源只用于固定目标差异判断，不复制/编译 Core。

本题 catalog IDs 是 C02-F01/F10/F34/F56、C17-F01、C18-F01..04、C19-F03/F04/F06、C29-F04、N01-F03、N02-F03、N07-F02、N08-F06/F07、N10-F02；decision2247另补C05-F04/F05仅caller字段。真实直接 C02-F01→C18-F01/F02，C02-F34→C18-F04→C18-F03/C05-F04，N02-F03→N07-F02，C19-F03→C05-F05 与原 Push/Apply provider 链保留。UI 新 direct edges 只 C29-F04→C18-F01/F02/C02-F34/F10/F56；跨 SSH 不伪造 C19→Node direct edge。decision2247修正原planned SSH边：C05-F04 caller只加C18-F04，C05-F05 caller只去该项；其余provider字段/调用方保持，不改SSH代码/API或造文件通道。永久 ownership/Function 数量不变；planned C18-F07/C02-F33/C18-F08/N07-F07 仍未交。

## 单写路径与必要材料

Worker detached assigned `/work/xui/.worktrees/worker-pm07-core-update-2165`；精确代码/验证列表由 PM 在 `/work/xui/.local/pm07-core-update-2165/worker-allowlist.json` 冻结，完全属于上级 v6 上限。不得修改文档/catalog/go.mod/router 以外未列路径；现 router 等只作本题接线。Worker 私有输入/原件/产物在 assigned `.local/` 或共享新根下 `worker/`，不得读取 PM independent oracle 或旧 Worker 私有资料。新路径必要先给真实 provider/consumer 与精确项，由 PM 沿原链报告后才改。

唯一参数化生产证明入口 `tools/verification/core-update.py`、`core-update.browser.mjs`、无秘密 `core-update.example.json` 随实现交付。只读复用公开现 `tools/verification/warp.py`/`node-recovery.py`/`tools/relay-proof/proof.py` 中适用 namespace/SSH/服务/HTTP/SQLite helper 的小单元，不复制旧 raw/fixture/额度或建新实验室。参数接受新 root/端口/Node/Client/marker/A/B/expiry、本题 artifact 及受限 profile 路径；所有认证临时消费，不在输出/Git/GitHub保存。CLI/UDS/真实 provider 不可换为测试专用生产分支。

v4 decision2237 的六个既有验证路径为 `internal/node/deploy/current_bundle_source_integration_test.go`、`install_matched_bundle_config_integration_test.go`、`install_matched_bundle_failure_outcome_integration_test.go`、`install_matched_bundle_unchanged_integration_test.go`、同域 `xrayconfig/effective_core_config_test.go` 与 `internal/controller/deployment/task_feedback_test.go`。前四项保 `package deploy`、所有原断言/共享helper/unexported source路径；原第一文件外包形式撤回。只解除测试建库fixture对app composition-root的依赖：直接现 sql.Open(sqlite)、storecore Health/Migrator 与同十组现migration Definitions，tiny helper放原config integration文件供同包复用，保每连接busy_timeout=1000/foreign_keys=ON/WAL与caller关闭。不复制SQL/业务或新增生产入口/测试框架。xrayconfig同一文件最小fixture适配，旧私有binary硬编码改显式XRAY_BINARY并核旧26.7.28@5ca6f4b；使用本题独立verified公开binary，不新增缺环境skip。feedbackMatchedReceipt只为check/apply detail补core_version/binary_path/binary_sha256、配原manifest/Enforcement.Core，保三原真实SQLite Feedback失败/applied/终态顺序场景。先核setup和共享helpers，再运行原必要source/effective/recovery/strict receipt；旧失败/未执行保持，不弱化production gate或扩大矩阵。

Worker交：exact commits/changed paths，源与 license 对照、执行命令/入口/前提，真实运行输入与 safe results、before/after 与失败原件、已执行/未执行/限制、资源控制权及无活动执行。中间 commit/provider/材料准备不是 delivered。PM发现缺约定证明材料返原未accepted Worker补齐，不提前 accept 后自行长期开发表证明。

v5 decision2243 只追加 `internal/node/deploy/install_matched_bundle_running_record_integration_test.go` 末场nextInput的一行Eligibility重新绑定同reopened DB，与原Target/Counter/Reports/PolicyStore/Running一致。保全部原场景、SQLite trigger、record阶段/cause/source/F05/counter/running/pinned断言；不动其它测试/生产逻辑。setup解除后该末场真实失败已保留，修后独立核其确实抵达原record trigger再报告必要验证结果。

## PM 独立亲验（Worker前已冻结）

PM使用另一个 fresh 生产 DB/持久 key、不同 Node/Client/ports/marker/A/B/expiry、独立本地原件及远端子目录。参数与预期在 PM restricted `.local/independent-input.json`，Worker不读取。PM先独立完整对照 spec、diff、生产注册/providers 与材料断言，确认 oracle 未从实际结果复制，再亲跑：

1. 正常 UI 选/Cancel 零POST；一次真实 install/hash/version/reuse，旧 PID/loaded pair/唯一 cfg/Draft/applied/计量未改；局部 Submit 与显式 Save 精确保值；显式 Push 新实际 proc executable/version/hash/inode/loaded cfg/source/manifest/maps/Running/receipt/本次revision配对。
2. 小样例两 P0 完整认证/真实新 Core 非reset API：当前允许、最近 B 拒绝、本地过期；当前 A 耗尽再重建实际不补允，非零 cycle/lifetime/raw/ledger/计划保持，真实新增流量自然入账。
3. 真实 CompileNode 两目标/root/download/raw 兼容、精确路径/零产物、TLS/REALITY 原行为、WG完整字段；新官方 Core 配置检查及受影响最小连接，不扩大旧协议矩阵。
4. 坏 SHA 先于候选 exec、错version/异值文件/缺装，check失败零Stop保旧；一次 checker exit0 后跨binary失败，旧pair/source/恢复时当前限制恢复一次、原failed cause保留。必要 tiny provider fault injection，不对正常主服务造故障；unknown/unavailable保源。
5. Node/API/selection ABA/Cancel/unmount 隔离迟到读/accept；pending至POST实际settle，原 Task/原 Push unknown 无重放；同 DB/key 新 Controller/browser 回看，new Agent lifecycle 沿原source/currentlimits 重建、旧确认不继承。最近 observation 与当前确认区分。

## 资源条件与收口

唯一远端 `10.1.2.22` 新独占 `/run/xui-core-update-2165/`，本题新私有 namespace/holder 与现场确定空闲非保护端口。新控制路径仅 `/sys/fs/cgroup/xui-core-update-2165`：不得接管已存在的未知 child；只创建此 child 并写 `memory.max<=452984832`（432MiB）、`memory.swap.max=0`、`pids.max=96`、`cgroup.procs`（只本题新 holder/写入者/后代），读取其 current/peak/events/procs；不改 parent/subtree_control/其它 group，不迁移正常 SSH/Agent/Core 主服务或已有共享进程。PM唯一资源协调 owner，Worker和PM串行。

tmpfs 最多234881024bytes（224MiB），首写前 fresh MemAvailable 至少587202560bytes（560MiB）；与432MiB硬限配对保持128MiB启动余量，该余量不是系统硬保留。原220MiB进程估计和12MiB动态余量不减，每次用 final 产物实测字节重算文件/进程峰值。限制先设置生效，所有 tmpfs 填充/上传落盘/下载/解压写入者在首写前进入此 child，后代保持归属；实核 page charging、memory.current/peak/events 和进程归属。外部未纳管 SFTP 写入产生的 page charge 不能冒充受此硬限，不迁移共享 sshd 来补证明。

只读 preflight 已实核 Debian12/root/amd64、新root不存在、正常服务在线、source Available0；这不等于远端运行完成。运行前还须实际 fresh capacity、new root/child归属与独占、官方资产可下载、holder/私有可执行 tmpfs/端口及预算核验；条件满足自主执行，无新审批。

根盘不得写，不能全局改mount/service/network/package/DNS或停服务腾空间；正常两机Agent/Core/443/DNS/ACME私钥/counter-source/旧trees/refs/raw/public wrapper/unit/inbox/binary/config 保全。.3无新增写权；旧WARP/恢复票耗尽不重开。授权仅新资源，旧private原件不扫描。私有服务桥要明确证明其真实边界，不能冒 host systemd/正常服务验证。

预算或准确路径条件不满足只停受影响 runtime，给真实所需字节/控制范围/可选项沿原链报告，本地实现继续。释放只对本题创建资源：先完整私有证据安全持久至本地，再核PID/start/namespace/mount/端口和正常服务前后，保失败输入；实核此 child 精确归属且真正空后仅 rmdir 此 child。交唯一精确 resource ledger，无活动远端/后台执行/未交写权。

完整实现、材料、PM亲验、同一产品 PR（含全部获准 current/catalog/source镜像）、实际合并/main、Worker close 与资源保全全部完成才 PM delivered。checkpoint仅纠偏不增加审批。用户 `user-manual-handoff.md` 仅指定本 #2165 全部收口后 SUPERVISOR 不再派下一独立能力、用户手动安排其继任；此时无继任/换绑/执行权交回，稳定上级和当前任务保持，不等待用户继续。

## 当前验证与收口边界

2026-10-22，唯一Worker交付 `676136a1969d981e1066ac8ab470cf2e8aa4800d`，生产/正式构建来源 `f9430dacdf4cd091ebef879cbc60a432a5faf1b1`，其后仅授权验证材料修正。原消息箱delivery2272及自然completed/error=null、idle/无队列实核。PM集成该完整结果并独立审全部32个生产变更路径、生产注册/providers、原完整判断和材料断言，再以派前不同业务输入和自己的正常构建完成完整现场；代码、材料和全部获准current/catalog在[唯一产品PR2166](https://github.com/wcyws/xui/pull/2166)交付。实际merge/main/Worker正式验收归档的精确终态落原Issue和消息箱，不预写未来SHA或另开文档PR。

Worker run15通过正常UI Cancel零POST、一次安装与可信复用、旧运行/Draft/applied保持、精确局部Submit/原Save、显式新目标Push的真实binary/hash/proc/inode/loaded cfg/完整source/maps/Running/同次receipt、两P0认证/非reset API、当前A/B/expiry与受限重建、new Agent不继承旧确认、checker失败零Stop、checker0后的原一次旧pair恢复当前限制、同DB-key新Controller/browser回看。失败Task窗口与其后的独立owner tick分别留原调用，未重放Task。最后完整旧source/manifest与恢复时有效配置断言使用同次保留原件核过，不重写run1–14原失败。

PM已逐份核144份独有原件的archive摘要/字节/原mode与双SQLite完整读回；实际518次资源采样peak342069248bytes、max/oom/oom_kill0，全部后代在先设限的新child。原正常Agent/Core/SSH PID/start/hash/config、DNS及保护端口保持，私有holder/mount/root与实空child精确释放，远端执行归零。控制已交PM，旧票/source盘0/.3无新写保持。公开完整代码与最小材料是复现入口；受限原件映射保存在PM本地 `.local/worker-final-delivery-verification.json` 与Worker本题 `.local/final-delivery/`。

PM必要Go验证覆盖原source/effective/current limits/失败恢复/record reopen trigger及严格receipt、固定计划/Task SQLite/partial/unknown、两目标映射/精确path零产物/TLS/REALITY/新官方Core检查与tiny WG连接、可信slot失败；原CLI UDS转发、完整REST、CorePanel/XrayPage/类型/生产构建通过。PM用自己的固定tracked源快照经 `web/build-production.sh` 和 `tools/release/xnode/build-artifacts.sh` 构建正常嵌入SPA及amd64/arm64 CLI/Agent，四产物摘要与候选一致。现场只有amd64；不称arm64或Debian13现场通过。原本地root/chroot能力与长UDS等失败完整保留，不新增skip或借全局host路径冒全部CLI测试通过；Worker私有正常CLI生产链已真跑。

PM在Worker前封存的另一组Node/Client/ports/marker/A/B/expiry输入未改变。首次本人独立正常入口尝试在2026-10-22T02:43:28Z首写前实测MemAvailable591904768bytes，低于原603979776bytes，短12075008bytes；final安装/复用文件窗口195503731bytes、文件+进程预算426190451bytes虽在原限内，不替代fresh门槛。该次未建child/root/holder、远端零写，临时Controller退出0，原输入/失败/预算/source绑定/正常基线留本人 `.local/independent-originals/`，精确ledger在该目录 `resource-ledger.json`。

decision2274/v7根据实测最终产物和完整Worker峰值，将之后新运行的memory.max与fresh gate配对收紧为432MiB/560MiB，原128MiB余量及全部保全/断言不减。PM仅改现runner资源guard、example两个数值，自己的lease和新尝试资源字段/对应seal，保原业务输入和原失败；不重建不变产物、不唤醒已自然结束Worker、不重做原完整Worker现场。新限距总计划26794381bytes；原Worker448MiB结果按历史数值保留，不当作v7现场。

PM实际新场 `.local/independent-originals-v7` 从正常Controller/嵌入SPA、原Task/SSH Run(stdin)/CLI/UDS/Agent/官方Core贯通完整结果，exit0。首写fresh620556288bytes高于587202560，实际设限452984832/swap0/pids96先于所有写入者；fixture21927820bytes、setup146614419bytes、install/reuse195503731bytes、总预算426190451bytes。498真实样本peak347303936bytes，max/oom/oom_kill/oom_group_kill0，全部后代在唯一child，私有可执行mount/五canonical私有binds真实核过。Controller先退出0、原Agent owner排空、144独有原件逐份原mode/bytes/SHA及双SQLite所有表/fullschema核读和fsync后，精确holder/mount/root/实空child释放；最终只读核Worker/PM题内TCP/UDP端口空，正常服务/配置/DNS/保护监听相同，无活动远端写入。

本人完整断言通过：旧PID/唯一cfg/Running/policy/Draft/applied保持，Save仅target且大整数/false/zero/null精确保值；五次whole Push各配full14 CompiledNode/原uploaded wire与immutable完整source/auth/maps/当前限制/运行receipt；24次两P0真实正负连接、非resetAPI和14账本边界保历史/计划；新Agent受限重建且旧confirmation false/window_invalid/ID空/limitsnull；实际checker23零Stop与完整旧source/currentB0/expiry一次旧pair恢复，失败Task仍failed，Task窗口与之后原owner tick分别保留。最后新Push成功，同DB-key新Controller/browser回读保存目标和按原时间的历史观察，原fresh probe随后持久真实新26.9.9/positivePID/本次revision，不冒历史观察当前保证或重放原Task。

派前业务seal `c1b3474e5465395b8ca99a4e23624f79430a4ba5b00724e340f418e7d95b1901` 未改；新input seal `67d3096fb8c0115029016f74450fc1e975d7a14187e5a688b34c5033a91239c2` 与原输入只差两资源字段。PM archive89449bytes SHA `24f5a5c62ae8b5d8e930fd3db396cbce8adf569a27e36c4a1f54194844e4a902`，独立完整核验 `.local/independent-PM-complete-verification.json` 和实际资源终账 `.local/final-runtime-resource-ledger.json`，安全复现/原命令见原Issue的PM终包。无获准产品未完成债；原失败和未测Debian13/arm64现场如实保留，全部任务只有实际合并/正式Worker close/资源保全完成才delivered。
