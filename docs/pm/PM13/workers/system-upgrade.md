# #2035 正常 System 明确模式系统包升级

## 目标、责任与版本

Integrating PM `PM13-2035` 直属稳定 `SUPERVISOR`（本轮真实 thread `01a13383-3ec3-7e70-b841-8360919e92f7`），不是 Supervisor。授权完整原文在 [Issue #2035](https://github.com/wcyws/xui/issues/2035) 与 `/work/xui/.local/supervisor-next-capability-20261013/assignment.md`；[选择记录](https://github.com/wcyws/xui/issues/1403#issuecomment-6138389177)、tracking [#1076](https://github.com/wcyws/xui/issues/1076)。一个完整结果、一条产品分支 `codex/pm13-system-upgrade-2035`、一个 PR；永久 PM00/PM03/PM13/PM16 ownership 不变。

PM assigned `/work/xui/.worktrees/pm13-system-upgrade-2035`，初始 HEAD `6a9cabd722e162c7c8e2d34743671353997f0c5c`，产品基线 `dc84000cbf25f9fea2d07b7281a815dc896bbf1a`。PM 真实 thread `01a13392-4a30-7073-910b-71e2a87ec728`，gpt-6.1-sol/max、never/full、root 自有环境；首 turn、实际配置、完整 global/cwd 归档/非归档分页及 fresh Git/GitHub 在 `.local/system-upgrade/startup/`。冻结 v1，2026-10-13。

唯一正式 Worker `WORKER-PM13-2035` 直属 `PM13-2035`，assigned 项目内 detached `/work/xui/.worktrees/worker-pm13-system-upgrade-2035`，起点为本冻结提交，不建第二分支/PR。初始 gpt-6.1-sol/xhigh：真实退出/部分包观察、双模式确认、一次性授权/恢复及正常产品材料需要共同实现，沿现有 seam 有界处理；禁止辅助 agent。真实创建/首 turn/config 回执保存在 PM `.local/system-upgrade/worker-{request,created}.json`，未 materialize 前不声称 Active。

唯一启动链 [docs/README](../../../README.md)；本文件为 Worker route。职责与完成只取 [DELIVERY](../../../core/DELIVERY.md)，通信/创建/正常 close 只取 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md)。统一入口 `/work/xui/tools/role-mailbox/role-mailbox`，本人/直属上级标识如上；启动核本人非空 turn/config/never-full、自有环境/cwd/detached/HEAD/允许路径及完整持久分页，report status；首次真实集成 checkpoint；完成本人收尾后 delivered 并立即自然 final。PM 独占指导、返修、验收、合并和 Worker 归档，Supervisor 只高层收口。

## 产品与实际调用链

正常 `/system` 明确选择持久 Node、明确 `upgrade` 或 `dist-upgrade`、确认模式和服务影响 → 原既定 POST → 原九字段 202 Task → 同 caller-owned SQLite/TaskCreator/registry/唯一 Dispatcher → 共享认证 SSH 的标准 apt → 原 Task SQL/GET/SSE/Tasks 双流/阶段/包变化及有来源的重启提示 → 同 DB-key 新 Controller/browser 回看。

依据 [PRODUCT](../../../core/PRODUCT.md) 产品定义、Controller 运行、P0 第13/14项、中心保存/节点应用、两层流量/限制、Task API 与不可违反边界；[ARCHITECTURE](../../../core/ARCHITECTURE.md) 总体框架、Controller process/runtime、垂直领域与依赖方向。PM 已完整核适用 CSV 行及同文 MD、API/edges，直接读原 service/handler/composition/Task/SSH/System/Web；C25-F03/C02-F49 原来仅粗粒度 planned 合同，本次冻结具体行为。N02-F17/N11-F02 保持独立 planned Node IPC，SSH 实现不冒 Node IPC 交付。

复用原 Node repository、TaskCreator/HandlerRegistry/TaskRunner/Dispatcher、AptTaskStore/Feedback、shared RunStream 与 aptOutput、原 GET/events/Tasks。构造仅注入并注册 `node.system.upgrade`；StartController 在同一 Dispatcher.Start 前分类本 kind 的旧 queued/running；不增 DB/schema/migration/SSH manager/Task 平台或后台重试。执行用 process context；页面关闭不取消后台，退出取消并排空后才解绑/关原 SSH，caller 随后关 DB。业务/兼容/fallback 不删除。

## 精确 wire 与输入

`POST /api/v1/nodes/{id}/system/upgrade`，path 为原 exact persisted NodeID，Web 一次 encodeURIComponent，Go 原 PathValue。body 恰 `{"mode":"upgrade"}` 或 `{"mode":"dist-upgrade"}`；恰一个 required 非 null string，空、未知、重复字段/重复 mode、缺项、对象外 JSON、null/非 string 均 400；不 TrimSpace、不接受 alias/options/任意参数或 query 命令。沿原 common.DecodeJSON 单值/1MiB/EOF 与 WriteAPIResultContext；无新 common 行为。

有效输入才查 Node，missing 404；缺 runtime/Dispatcher 不接受 503；真实 DB/create 错误原 500、安全 envelope/request_id/cause/writer error。202 data 恰原九字段 `id/kind/node_id/payload/status/phase/progress/created_at/updated_at`，kind `node.system.upgrade`、精确 node_id、status `queued`、phase 空、raw progress 0。请求 ctx 仅用于创建；queued payload 保存本次 node/mode，执行授权只在本进程私有 admission，LoadAndDelete 一次，不从持久 payload 恢复或重发。

领域方法 `RunSystemUpgrade(ctx,nodeID,mode)` 返回原 Task；合法模式在 service 同样验证。公共 Task/status/HTTP success→succeeded 映射与 opaque payload 不变。新具名日志 source 仅 `node.system.upgrade`，原 UTF-8/URI userinfo 处理与六字段持久 sequence/UTC 复用。

## 标准命令与结果判据

模式差别依据 Debian APT 2.6.1/3.0.3 `private-upgrade.cc`：upgrade 禁新增/移除，需变化依赖的包可保留；dist-upgrade 允许调整依赖并可能移除包。不是发行版跨版本迁移；保持当前 sources、信任与索引，索引刷新仍独立显式操作，绝不自动 reboot/autoremove/purge/repair/retry。

一次升级命令只拼已验证两值之一，固定前缀：

```sh
LC_ALL=C DEBIAN_FRONTEND=noninteractive UCF_FORCE_CONFFOLD=1 NEEDRESTART_MODE=l apt-get -q=1 -y -o Dpkg::Options::=--force-confold -o APT::Update=false -o APT::Get::Upgrade-Allow-New=false -o APT::Get::AutomaticRemove=false -o APT::Get::AutomaticRemove::Kernels=false -o APT::Get::Purge=false -o APT::Get::Force-Yes=false -o APT::Get::allow-downgrades=false -o APT::Get::allow-change-held-packages=false -o APT::Get::allow-remove-essential=false -o APT::Get::AllowUnauthenticated=false -o APT::Ignore-Hold=false upgrade
```

另一模式只把末尾换为 `dist-upgrade`，不加包参数/目标发行版。quiet1 是日志输出；noninteractive 使用已配置 debconf 的默认答案；dpkg confold 和 ucf CONFFOLD 保用户修改的配置，不采用 confnew/confdef/忽略依赖或强制认证。NEEDRESTART_MODE=l 让已有 needrestart hook 只列出需重启服务；发行版 maintainer scripts/hooks 的必要服务动作仍可能中断连接/业务，确认必须说明，不禁用标准 hooks。APT3 的 UpgradeHelper 可消费 APT::Update，显式 false；已核真实 apt AutomaticRemove/Purge/force/held/downgrade/essential 配置对应本题边界，显式 false 不改节点配置文件。

升级前/后各通过原认证 RunStream 执行只读固定 `LC_ALL=C dpkg-query -W -f='${Package}\t${Version}\t${Architecture}\t${db:Status-Status}\n'`。完整四列观察，不从 apt 文案猜包变化；snapshot source 是 dpkg-query，observed_at 是 Controller 实际收到时间。普通 snapshot 可由同 RunStream 的 aggregate 输出解析，升级实时双流必须由原 sink→aptOutput→Feedback，不从 aggregate 重建日志。before 成功后先保存观察再开始 apt；before 失败停止 mutation。after 单次读取，真实非零后也尝试观察部分变化；SSH/取消不能自动重连重发升级。

payload 精确领域结构：`node_id,mode,outcome,exit_code,before,after,changes,reboot_required,reboot_observation`，适用时 `error_code`。outcome 为 queued/running/completed/failed/unknown；exit_code 为真实 int 或 null。before/after 是 null 或 `{observed_at,packages:[{name,version,architecture,status}]}`；changes 是 null（缺完整对照）或按 name/architecture 排序的 `{name,architecture,before:package|null,after:package|null}` 原状态差异。空数组仅表示两份已取得 snapshot 无差异，不表示所有包最新；未配置/部分包 status 原样保留。

仅真正 Wait nil/真实 exit 0 且 before/after 全部读取解析成功，outcome completed、phase completed、progress 100；这证明本次命令结束及实际已观察包变化，不证明所有包最新/节点 reboot/Core ready。真实非零 failed，保退出和可取得 after/changes；缺退出、SSH中断/取消或 exit0 后观察缺失 unknown，不能把 CommandResult 零值作0。稳定安全 error_code 至少区分 `upgrade.prepare_failed/upgrade.nonzero_exit/upgrade.exit_unknown/upgrade.observation_unconfirmed/upgrade.feedback_failed/upgrade.process_interrupted`，保真实 cause，公开 system 不回显任意 error/config/认证。执行中真实阶段 `upgrade_prepare/upgrade_running/upgrade_observe` raw0，不发明百分比。反馈失败保已取得执行/观察，结果/最后日志尝试在 runner 终态之前；取消后的结果持久化沿现有5秒界限。

升级后另一次只读固定 probe：

```sh
if command -v needrestart >/dev/null 2>&1; then LC_ALL=C DEBIAN_FRONTEND=noninteractive NEEDRESTART_MODE=l needrestart -b -k -r l; else printf '%s\n' 'XUI_NEEDRESTART_UNAVAILABLE'; fi
```

不安装 needrestart 作产品依赖。已取得 exit0 且唯一版本/Kernel batch 记录合法才保存 `reboot_observation={source:"needrestart.kernel",observed_at,version,kernel_status,running_kernel,expected_kernel}`；KSTA 2/3 表示 needrestart 已观察到待启用内核，reboot_required=true、明确是提示且沿当前 default/next/prev 重启安排自行核对。KSTA0/1、工具不存在/失败/缺字段均 reboot_required=null；1 只说内核检查未报告更新，不补全系统 false。未获合法观察时 reboot_observation=null，安全日志明确未知；probe失败不改已确认的 apt/包结果。提示可能早于本次升级已存在，不能归因成“本次生成”。不依赖无来源的 `/run/reboot-required` 文件或仅 uname/最新包比较。后续 reboot 须另行确认原 #2026 入口。

恢复只将本 kind 的旧 queued/running 分类 failed/unknown/process_interrupted，保原 node/mode/exit（包括真实0/非0/null）/before/after/changes/reboot观察，不 SSH、不从 payload 取得授权、不重放，终态不改。

## 正常 System 消费

新增模式 selector 初始空，要求明确选择；review/final confirm 显示 Node alias/id/host:port 与所选 mode。upgrade 说明保留需要新增/移除依赖的包；dist-upgrade 清楚说明可能安装/移除依赖、需当前正确索引、保用户修改配置、标准包服务动作可能中断、失败可能部分改变、不会自动 reboot。取消零 POST；确认一次。本页 apt/install/default/reboot/upgrade 共用局部 pending ref 至实际 POST settle。

Node/API A→B→A/Node列表换代/模式变化/Refresh/unmount 使旧确认失效，迟到不得污染当前状态；pending不提前释放，原成功 Task保正确Node/kind与 `/tasks?task_id=...`。202仅接受，payload与真实阶段/包变化/退出/重启提示由原 Tasks JSON及安全 system logs消费，不造新 Task解释器/结果cache。读取失败与业务终态分开，unknown不自动retry；原其他System动作/来源保持。

## Worker 实际允许文件子集与材料

产品/测试只写：

```text
internal/controller/systemops/system_upgrade.go
internal/controller/systemops/system_upgrade_test.go
internal/controller/httpapi/systemops/system_upgrade.go
internal/controller/httpapi/systemops/system_upgrade_test.go
internal/controller/app/controller.go
internal/controller/app/controller_test.go
internal/controller/app/start_controller.go
internal/controller/app/start_controller_test.go
internal/controller/app/system_upgrade_production_test.go
internal/controller/httpapi/router.go
internal/controller/httpapi/router_test.go
internal/contracts/task/log.go
cmd/xpanel-controller/system_upgrade_production_test.go
web/src/features/system/SystemUpgradePanel.tsx
web/src/pages/SystemPage.tsx
web/src/pages/SystemPage.test.tsx
web/src/api/ApiClient.ts
web/src/api/types.ts
web/src/api/restApiClient.ts
web/src/api/unavailableApiClient.ts
web/src/api/mockApiClient.ts
web/tests/SystemPage.component.test.mjs
web/tests/restApiClient.contract.test.mjs
```

原 `log.go` 仅新具名 source；app/router/既有测试只真实接线/计数/本题受影响期望。暂不需要 hook/styles/log_test；确有必要先给 PM 精确理由，PM 在上级已授权范围内原位补齐，不越界。Task/SSH/store/schema、Node/Agent/IPC、Docker/build脚本及其余业务只读。Worker 文档只写本文件“Worker交付”；PM单写其他授权领域/core/catalog同一产品PR。需要范围外路径/关键业务/删除代码沿原链报告。

Worker 一次性运行入口/外部input schema/browser/SQLite-SSE/SSH工具、失败原件与 manifest 放本人 `.local/system-upgrade/`，允许材料文件不表示产品新增入口。正常 `web/build-production.sh` 产物必须立即另存版本化 binary/source/hash，后续build不得覆盖唯一已验binary。复用既有browser/生产CLI/同DB-key启动及Task provider，不编长期实验室。

随固定实现交正常可运行 embeddedSPA Controller、接受外部input/fresh root 的浏览器/运行脚本、真实 Debian/原认证SSH两模式的输入/完整预期/观察和真失败/unknown/旧任务不重放、中心与Node保全材料及精确命令。PM 先审diff/provider/断言，再用自己的不同输入、新DB-key本人亲跑关键链；不能只给PASS/no-op已最新节点或让PM长期补开发约定入口。最小受影响 Go、REST/组件/TS/normalbuild 足够，原accepted矩阵按未改版本复用。

## 派工前 PM 独立输入、预期与资源

PM已真实只读核用户VM `10.1.2.22/root:22`，Debian12/apt2.6.1/dpkg1.21.23、运行52、boot `ca7561ae-0470-4d4b-9d9b-1b66f43d3c2c`。两模式原为0变化，源保持bookworm/updates/security/backports与原Signed-By；不把旧profile live_verified=false当当前事实。密码只读受限 `/work/xui/.local/user-resources/node-test-vm-20261012.json`，不输出/复制到提示/Git/GitHub或材料manifest。

PM在派工前准备独立 `libsmartcols1:amd64` 2.38.1-5+deb12u1 → 当前官方候选2.38.1-5+deb12u3，旧deb官方index SHA256 `81c54dabc8ba03116f92c5412c9e0a7bafbde9533fc08e5dc4cba19b3f3a05d8`；另为 `linux-headers-amd64` 6.1.176-1（准确50headers）→候选6.1.187-1（新的53headers）。原官方index旧meta SHA256 `e2c3c660ba8e57fce6ffe6b0f8047f0a34a3ea5039706e6cc6ad89a11cb037b0`。这组先验 expected：upgrade真实升级libsmartcols而保旧headers meta、53headers仍缺；dist-upgrade实际meta187并新增53headers，original52 boot不变。before actual准备/原完整package snapshot/source/hash与simulation存 PM `.local/system-upgrade/pm/preflight/`；模拟只是预期，不冒产品运行。

独立新 literal/Node IDs/DB-key seed 在 PM `.local/system-upgrade/pm/input.json`，不能采用Worker自有DB/IDs。PM用正常embeddedSPA明确模式/取消零POST/202→共享认证SSH→独立dpkg oracle核差异；真实 apt lock失败exit100与缺退出unknown分开，原Task SQL/GET/SSE/DOM逐值一致；同DB-key停止/新Controller-browser回看且旧queued/running保原exit/观察不重放。至少一次页面关闭仍后台完成；保全部中心schema/表/行列BLOB的非Task业务状态、原Node六表/配置/身份/账本/限制和host-key信任，正常运行计数变化按来源分列。任何read-only刷新不承担Core ready证明。

唯一远端操作者为PM；Worker先实现、不得自行写VM，待PM明确单写时段后使用同VM，准备自己的 `bsdextrautils` u1→u3/new literal。PM将自身先验包状态保存在派工前，Worker运行后PM按原预期重新准备自身输入，并fresh核真实before；不与Worker并行写。禁止新增同类VM、运行旧失效脚本/复用PID或重开accepted #2026/#2032。

宿主10.1.2.3/wcyws仅test目录可写、默认Docker/四服务只读且sudo不放宽；本题优先正常Linux Controller，不需要Docker矩阵/恢复旧daemon。54旧ack、两旧outbox/c002/PM17 refs/old-stack.bundle/1498及全部指定保全/旧失件边界不动、不重hash稳定40GB/#2026/#2032全部材料。

本题稳定保全根由PM映射为 `/work/xui/.local/pm13-system-upgrade-2035/`；仅保存本题必要原件/版本/binary/source/hash/DB-key/失败及回执，不备份整个Git/worktree/node_modules。完整产品亲验、唯一PR实际merge/Issue闭合、同PRcurrent/catalog、Worker自然final/completed-errornull/accepted/精确archive及其材料/干净detached Git资源闭合后，PM才delivered并立即自然final，上级收PM自身。setup/Ready不算交付。

## Reference 本人读取与同 PR 文档

官方 [bookworm apt-get](https://manpages.debian.org/bookworm/apt/apt-get.8.en.html)、[trixie apt-get](https://manpages.debian.org/trixie/apt/apt-get.8.en.html)，固定apt2.6.1/3.0.3完整 `apt-private/private-upgrade.cc` 与相关 `private-install.cc` 操作/选项函数；[dpkg](https://manpages.debian.org/bookworm/dpkg/dpkg.1.en.html) confold、[debconf](https://manpages.debian.org/bookworm/debconf-doc/debconf.7.en.html) noninteractive、[ucf](https://manpages.debian.org/bookworm/ucf/ucf.1.en.html) CONFFOLD。needrestart固定upstream v3.6/v3.11 的 `needrestart` batch/kernel/list-only流程与 `perl/lib/NeedRestart/Kernel.pm` constants，原SSH/currentReact seam和已有aptOutput实际源码已核。采用标准现有sources两模式/配置保留/真实dpkg与具名kernel提示；拒绝发行版迁移、猜所有最新、marker缺失false、needrestart1泛化为全系统无需重启、模拟/强制/自动repair/reboot/旁Task平台，不复制外部代码。

原件、URLs、版本/bytes/SHA256在 PM `.local/system-upgrade/pm/references/{manifest,additional-manifest,kernel-manifest}.json`；首次trixie页面SSL超时和错路径Kernel.pm的404原记录保留，后续真实成功另存，不称失败已读。Worker先实际读这些固定文件/相关官方source再实现，不通读历史/其它PM。

唯一行为落点本文件；PM13 README/REFERENCE_NOTES定位能力与来源，PM00 Task/current和PM03 shared SSH及PM16 README/PLAN/WEB/原System任务说明消费边界；PRODUCT用户含义、ARCH同库生命周期、STATUS真实缺口、DELIVERY_STAGES纵向链。PM原位替换本题已失效“升级未交”及PM13 Docker未交段，保持已交#2032 LAN/普通-p/public/TLS原证明限制，过程/验收流水落Issue/PR不堆current。

catalog只改原授权 C25-F03/C02-F49/C29-F13/C00-F04/F05/C02-F01与直接provider导航 C05-F05/C06-F01/F02/F04/F05/C01-F07/F29/F30/F31/F34/C02-F02/F03 本题字段和双方直接edge，CSV/MD/API/reference一致；不改owner/points/owned paths，不把constructor注入当业务直调。Zcode本链跨生命周期/sharedSSH/system写入/production接线，没有划算隔离包；不造旁包、不阻塞主线。

## Worker交付

Worker实现固定提交 `dc401986`（领域/HTTP/同库runtime/恢复及最小测试/fixture）与 `a7822dce7645735dd9af0b2b9733fadb1879a218`（正常System明确模式/确认、原REST/Tasks链接）；仅上述允许21产品/测试文件，无新分支/PR/agent/Task平台、schema、SSH provider或业务删除。

本人可运行结果、外部input schema/完整预期、逐值oracle/运行命令及限制统一在 assigned `.local/system-upgrade/README.md`（`/work/xui/.worktrees/worker-pm13-system-upgrade-2035/.local/system-upgrade/`）。`tools/run.py --repo SOURCE --root FRESH --input EXTERNAL --binary BINARY init` 准备真正新DB/key及非空保全状态；随后normal CLI、`browser/oracle/compare/restart/replay/seed-recovery/stop` 直接消费原SPA/HTTP/Task/SSE/sharedSSH；原件为 `worker-v1/`，必要文件hash为 `manifest.json`。源码归档为 `artifacts/v1/source.tar`；PM归档前按本任务稳定根映射保全该原包。

正常 `web/build-production.sh` 实际亲跑binary另存 `artifacts/v1/xpanel-controller`，固定clean实现后同脚本重建另存v2，逐字节相同，SHA256 `689c4f5a04400fcdda0a6271008474a647bcf02fcd2e9637c2a7c8e80e77fe37`。两份原Go版本输出/build日志保留；本机Go1.25仅识别.git目录导致embedded vcs字段记录父main `dc84000…`，完整原件及固定source/重建hash绑定见README，未伪造字段或改build脚本。

本人正常embeddedSPA/原202/同库Dispatcher/原认证SSH真机亲跑：upgrade真实bsd与smartcols u1→u3、headers176保持；dist-upgrade真实meta187和新增53headers；real apt lock exit100与真实包已改变后的Post-Invoke exit100均failed且保全观察；process取消缺退出为null/unknown、完整before/after-null/changes-null且不重放；页面关闭时原Task仍upgrade_running/raw0，后台真实bsd u1→u3后完成。原Task SQL(success→public succeeded)/GET/SSE/DOM全部字段/有序双流日志，与独立完整dpkg前后/diff逐值一致。缺needrestart真实null；明确测试准备装官方3.6后真实KSTA3/运行52/expected53，来源needrestart.kernel，提示在本次dist之前已存在，不归因升级、不自动reboot。

同DB/key新Controller/browser回看有效Task与六旧queued/running样本，保null/0/100及全部观察/reboot，failed/unknown/raw0、6新browser零POST、旧日志零且原apt history无重放。初始至最终Node六表/schema/全部行列BLOB、配置身份账本限制/hostkey/source/index、原boot与运行52保持；中心全部schema及非Task业务状态保持，首次hostkey/原polling snapshot与Task变化有来源分列。Go受影响包/normalCLI恢复、REST/组件/TS及normalbuild通过，原件和材料修正/未扩大证明边界见README。

本人normal Controller已SIGTERM自然排空停，自己临时hook/锁已收，四apt-dpkg锁可取，无在途远端命令；2026-10-13T05:39:37Z以message1322明确VM lease returned，PM已可独占准备/亲验，随后Worker仅本地收尾。远端当前bsd/smartcols u3、headers187+53、needrestart3.6及官方依赖；PM独立预先输入仍由PM重新准备。正式Worker交付返回原消息箱；PM独立验收、同PR领域/core/catalog、merge/Role/Git/稳定材料收口归下节owner。

## PM独立验收与收口

PM本人在2026-10-13亲自审固定 `dc401986+a7822dce` 实现/直接provider/断言并集成，独立来源/输入先于派工冻结。正常 `web/build-production.sh` 另存 PM v1 binary，SHA256 `c33c6f3f938323b3bbbbabeaa64858a51a32e99c6d5acb6a1adad518a5f7f394`；21产品源码与Worker固定版本一致，正常嵌入SPA/原HTTP/Task/认证SSH实跑，不替换provider。独立Node `pm132035-maintenance-new-p1` 与另一持久Node、原声明 `pm132035-unique-center-p1.sqlite3` 及派工前新key真实使用，未消费Worker DB/IDs/key。

| PM实际Task | 本人先验输入/独立观察与结果 |
|---|---|
| upgrade `0feafa249d48ae1daf12d4ea67c02c2f` | 原官方smartcols u1→u3，exit0/completed；完整345→345包恰一差异，headers meta176保持、新53headers缺。关页时原Task仍running，后台完成后原Tasks/SQL/GET/SSE/DOM一致。 |
| dist-upgrade `bfa4c78dd4c491022b63dde567ea69f7` | 标准meta176→187及新增53headers amd64/common，exit0/completed；恰三差异，运行52/原boot保持。 |
| locked apt `834fb11ec5b56740fd6e793d10e83a66` | 本人新fcntl锁/真实PID身份后标准apt exit100/failed；完整before/after和changes=[]，原Task及双流一致。锁按本人PID/start身份回收。 |
| changed-then-failed `c8135e5d4799b5b124dbeba03db44038` | 新输入smartcols u1，标准Post-Invoke测试返回43导致APT真实100/failed；实际u3与一差异和完整after保留，不以失败抹去事实。临时exact hook已移除。 |
| interrupted `c74d6e5dd7cf1527c8034918a8a06d1d` | 标准apt中原sink已观察本人Pre-Invoke marker后对本normal Controller SIGTERM；failed/unknown，真实exit缺失保持null，347包before完整、after/changes null、process_interrupted。同key新Controller/新browser回看不改旧结果。 |
| explicit follow-up `92d20e502e597a92b9826c2f7c0a3c30` | later独立dpkg确认测试准备仍为smartcols u1，本人先保存新输入/预期、fresh核锁/hook后在同key新Controller正常System另行明确确认；新Task真实u1→u3/0/completed。原unknown及六旧Task保持，不是自动retry或重放。 |

本人正常页面每轮初始mode空/取消零POST/确认一次精确body/原queued九字段202；真实反馈沿原SQL-GET-SSE-DOM全部Task字段与逐条双流日志核对。ordinary升级保依赖目标而dist新增真实依赖，不冒整发行版迁移。升级前本人只读needrestart已报告3/运行52/expected53，后续source=needrestart.kernel/true明确是已存在提示，不归因本次升级；缺工具null/四状态解析、反馈失败/exit0观察缺失等边界由固定实现与Worker原实跑/最小测试证明，不扩大本人的真机矩阵。

停normal Controller后在同DB/key加入本人六旧queued/running样本（null/0/100，保原dist完整before/after/changes/reboot），正常新启动仅failed/unknown/raw0，全部原事实逐值保持、每个日志零；前后独立dpkg、apt history、Node完整数据库/文件/boot完全相同。五有效Task与一旧Task分别新browser零POST回看，原Task保持；最终另行新确认又证明同key新Controller真实认证消费。中心全部18 schema条目/17表/所有列行BLOB核对，非Task配置/全局身份/Binding/A-B/账本/revision/template与既有trust保持，仅首次新Node真实host trust及Task/log差量有来源；原Node六表/配置身份账本限制/hostkeys/sources/indices与运行/boot不变。派工前Node完整backup与23个保护文件到Worker后/PM后也逐值/hash相同，没有以空表或计数代替保全。

PM五个受影响Go包、REST/组件、normal TS/build均通过；同PR领域/core/catalog的18行CSV/MD及8新直接edge双方一致、全部既有edge与planned N02-F17/N11-F02保持，新增行相对链接与reference YAML解析通过。旧C00-F05→C06-F03 caller字段不对称为本题前事实，保留原边且不越界修仓储/runner合同。版本/原件/真实工具读取失败、必要材料修正与Go linked-worktree VCS字段限制保留，不把退出0当所有最新/Core ready，不重跑accepted Docker/newboot或历史完整矩阵。

本题稳定材料已映射至 `/work/xui/.local/pm13-system-upgrade-2035/README.md`：Worker原181材料/manifest与源码/binary版本、PM原input/源/先验deb与Node原件、独立新DB/key/全部Task/失败/SSE/DOM/oracle/截图、正常build及逐值review；可运行同DB-key回看配置在该根 `replay/`，原路径作为历史来源保留。运行Controller均已正常SIGTERM停、本人/Worker锁/hook已收、无在途apt；最后smartcols/bsd u3、headers meta187与53、官方needrestart3.6，原52/boot保持。保必要材料不复制deps/Git/Codex-capi认证，启动全分页仅留元数据/cursor、不保preview秘密。唯一产品PR、Issue closure、正式Worker自然completed/errornull/验收archive与精确Git资源事实落[原Issue2035](https://github.com/wcyws/xui/issues/2035)及稳定终包；不另建PR补SHA。永久ownership与全部指定旧accepted/54ack/两outbox/c002/PM17refs/bundle/1498和失件边界保持。
