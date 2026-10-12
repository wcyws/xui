# 正常 System 显式安装具体内核包 — #2022

## 目标、责任与冻结版本

用户在正常 `/system` 选择持久 Node 和原可用内核列表中的具体包，核对包名、版本、架构及安装影响后显式确认；原 POST 返回202/queued Task，后台经共享认证 SSH 运行真实 Debian apt/dpkg，原 `/tasks` 显示真实输出和安装事实，同 DB/key 新 Controller/browser 按原 ID 回看。安装完成只表示该包已安装，不表示已经运行新内核。

完整原授权见 [Issue #2022](https://github.com/wcyws/xui/issues/2022) 与 `/work/xui/.local/supervisor-kernel-install-20261012/assignment.md`；领域 [#1076](https://github.com/wcyws/xui/issues/1076)，Supervisor [#1403](https://github.com/wcyws/xui/issues/1403)。Integrating PM `PM13-2022` 直属稳定 `SUPERVISOR`，assigned `/work/xui/.worktrees/pm13-kernel-install-2022`，唯一产品分支 `codex/pm13-kernel-install-2022`，原基线 `07163b82c27738c18c824589afbff5470cf10a0b`。

冻结 v1，2026-10-12；v1.1仅把原“禁止强制降级/改hold”落实为apt显式false选项，并明确恢复保已记录退出事实，目标/路径不变。本题唯一正式 Worker 为 `WORKER-PM13-2022`，直属 PM13-2022，assigned `/work/xui/.worktrees/worker-pm13-kernel-install-2022`，由 PM 分配 detached 于v1提交；真实创建结果及取版回执在 PM `.local/kernel-install/pm/` 与原 Issue，不复用 accepted Role。初始 `gpt-6.1-sol/high`：原 Task/apt/SSH 已连通，本题准确包选择、dpkg 证明和页面确认的边界已核清，使用 Worker 默认档。never/full、自有 capi、无辅助 agent；唯一产品 PR 由 PM 独立验收及合并。

共享工具 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`。完整沿 [README](../../../README.md) 唯一链进入 Worker route；职责、模型和生命周期只取 [DELIVERY](../../../core/DELIVERY.md)，创建、通信、自然 close 取 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md)。首 turn 核本人真实环境/配置、thread/非空 turn、assigned/HEAD、持久 global/cwd 全分页后向 PM report status；首次真实集成 checkpoint、具体 blocked/decision、完整 delivered 按 current。普通进度不唤醒。工具前置失败立即停止依赖动作，保原请求及真实结果，不重复创建。

## 已读来源、真实 provider 与 consumer

PM 已核 [PRODUCT](../../../core/PRODUCT.md) 产品定义/P0/Task、[ARCHITECTURE](../../../core/ARCHITECTURE.md) 总体/依赖/Controller 资源、[STATUS](../../../core/STATUS.md) 本题能力，以及 [catalog 导航](../../../catalog/README.md) 的下列适用 active 行与对应 MD；两份内容一致。直接读原 `KernelListReader`、`AptUpdateService`/`apt_output`、HTTP/common、Controller/StartController、TaskCreator/registry/单 Dispatcher/RunTask/Feedback、TaskRepo、共享 SSH Run/RunStream 和 SystemPage/ApiClient/hooks。旧 [#2020](apt-update.md)、[Task 日志 #2018](../../PM00/workers/task-feedback.md)、[System #1095](../../PM16/workers/c29-f13-system-page.md) 复用已验生产能力，不重做旧矩阵。

生产链为 C29-F13 → C02-F51 `POST /api/v1/nodes/{id}/system/kernel/install` → C25-F05 → 原 C06-F01→C01-F27 同 caller DB Task 创建、C01-F28 原读侧 → 原 C06-F02 registry/唯一 Dispatcher/RunTask → 本域一次性执行授权 → 原 C05-F05 共享 SSH → 原 C06-F04/F05、C01-F29/F30/F31/F34 payload/phase/日志 → 原 Task GET/events/Tasks。执行前本域消费原 C01-F07 NodeReader、C25-F04 列表（原 `cat /etc/os-release`、`apt-cache dumpavail`）、C05-F04 固定只读架构/安装状态查询；provider 保原语义，只增加真实直接 caller。C00-F04 同库构造并注册本 kind；C00-F05 恢复后才启动原 Dispatcher；构造注入不是业务 calls。

原 Task 九字段和 `success`→HTTP `succeeded` 映射不变。SSH manager、TaskRepo、registry、runner、Dispatcher、DB/migrations 和日志读取各只有原资源；不建第二存储、全局调度或另一 Task executor。未列 Task/SSH/store/Node 实现只读。C25-F05→C05-F05 已有 planned edge，不能重复造边。

## 精确输入、执行与结果

- HTTP body 恰为三个必填 string：`{"name":"linux-image-6.1.0-50-cloud-amd64","version":"6.1.176-1","architecture":"amd64"}`；未知键、null、缺字段、类型错误及非单一 JSON 明确拒绝。Node ID 沿原 path 精确使用；不 TrimSpace、替换目标或接收命令/路径/URL/额外 apt 参数。
- 包名是原列表中的数字 ABI 具体 `linux-image-…-amd64` 或 `…-arm64`，字符采用 Debian binary package name 的小写字母/数字/`+.-`，ABI 首字符为数字；不选 meta、headers、unsigned 别名或任意表达式。version 采用 `[epoch:]` 加数字开头的 Debian 版本字符 `A-Za-z0-9.+~-`，没有 glob、斜杠或 shell 字符；architecture 仅原 provider 的 amd64/arm64，并与名字后缀一致。三个值原样保存、原样匹配，不能把用户选择的版本换成 candidate/latest。
- 接受前核依赖、输入和原持久 Node，创建 kind `node.kernel.install`、准确 Node 的 queued Task，再在原 Dispatcher admission 临界区登记内存中的不可变选择；202只证明这一点，不证明 apt 已运行。执行使用 process context，消费一次性内存授权；不得从持久 payload 重建安装命令或重放授权。
- 真正 apt 之前重新用原 C25-F04 核 Debian ID/12或13和完整三字段的当前可用选择，再用固定 `dpkg --print-architecture` 核 native architecture。无法匹配或准备读取失败是该 Task 明确未执行安装的失败，exit_code=null；不退到别的包/版本，不偷偷 update 或 repair。页面选择旧了可以形成明确失败 Task，不暗换选择。
- apt 固定前缀 `LC_ALL=C DEBIAN_FRONTEND=noninteractive apt-get -q=1 -y --no-remove --no-install-recommends -o APT::Cmd::Pattern-Only=true -o APT::Get::Force-Yes=false -o APT::Get::allow-downgrades=false -o APT::Get::allow-change-held-packages=false -o APT::Ignore-Hold=false install --`，只追加一个经过上述约束且作为单个 shell 参数引用的 `name:architecture=version`。禁用隐式 regex 回退，精确版本；明确不继承目标全局apt配置中的force/downgrade/held开启值。允许所选包的必需依赖及标准 Debian maintainer/initramfs/hooks。不得加入启用force/allow-downgrades/allow-change-held-packages/ignore-hold、upgrade/dist-upgrade、autoremove/remove、源/信任变化、修依赖/删锁、自动重试或自定义 hook。正常 apt `-y` 的 downgrade/held 拒绝及 `--no-remove` 失败如实呈现；若实际配置/provider 反证这一边界，先给 PM 事实和最小方案。
- 只有真实 apt exit0 后，以固定 `dpkg-query -W` 的 showformat 核 `${Package}`、`${Version}`、`${Architecture}`、`${db:Status-Status}`，目标仍是准确 `name:architecture`；只有三字段完全匹配且 status=`installed` 才能报告安装完成。此查询是本题真实只读确认，不把 apt 退出零值或文件下载作安装事实。已取得 apt0但确认失败/不匹配时报告安装未确认，保 exit_code=0；不回滚、不重试。真实 apt 非0报告 failed/实际 exit；未取得退出、连接/进程中断报告 unknown/exit_code=null，不能零值冒成功。
- Task payload 为 `{node_id, package:{name,version,architecture}, outcome, exit_code, installed, error_code?}`；outcome 为 queued/installed/failed/unknown，exit_code 为实际整数或 null，installed 为 null 或真实 dpkg 观察 `{name,version,architecture,status}`。只有已确认安装的 outcome=installed/progress=100；其余不发明中间百分比。失败/unknown可有已发生包/依赖变化，真实日志及观察保留，不宣称原子回滚。安装事实与 Task/日志持久失败分清，错误保 cause，不能把反馈失败吞成成功。
- 本 kind 的旧 queued/running 在原 Dispatcher Start 前 `RecoverInterrupted` 分类为 failed Task、payload outcome=unknown/process_interrupted；没有已记录退出时exit_code=null，已有真实退出及dpkg观察原样保留，不以进程重开抹掉事实。保原 taskID/Node/所选三字段，不增加执行授权，不重放；终态 Task 保持。最后结果落盘与最后日志尝试后才由原 runner 写终态，反馈错误仍上抛，不能再次运行 apt。

## 输出、确认与页面状态

新增唯一 source `node.kernel.install`，实际 apt stdout/stderr 及固定安全 system 阶段使用原 Feedback→同 SQL→原 SSE→Tasks。sequence、UTC、stream、UTF-8 分块、部分 append 失败等语义不变；直接复用 systemops 原逐流完整行 UTF-8/URI userinfo 处理，不冒用 `node.apt.update`，不建设通用日志平台。保所选包及安装观察在原 opaque payload，原 Tasks 显示真实 payload/log 即可，不扩 Tasks DTO/页面权限。

System 使用原持久 Node 和当前 API/source 的原 kernel list。页面明确选中的完整三字段；显式确认中再次列 Node/包名/版本/架构，说明将安装所需依赖、生成 initramfs/运行标准 hooks，可能更新启动菜单，当前运行内核不因安装自动改变。确认前不 POST；取消不创建 Task。选择/来源/目标或列表刷新后失效确认，未就绪/错误列表不能安装旧行。接受 Task 给原 `/tasks?task_id=…` 入口，保持原 Node/kind；刷新列表仍是原 GET，不触发安装。

apt 刷新与安装的 POST pending 按本页明确目标/来源和真实请求 settle 相互排斥；不增加全局调度或轮询安装控制。返回202后执行归原单 Dispatcher，浏览器关闭只停止本页读取，不取消后台；真实 apt 锁冲突失败直接显示，未知 POST 不自动 retry。迟到响应、Node/API/list/选择换代及 unmount 不覆盖当前选择/当前结果。mock/unavailable 与 production API 同步最小接口；不删除旧业务流程。

中心 Draft/Node/凭据/身份/独立 A-B/账本、旧 Task/applied 和共享运行资源保持；远端包管理自身必须变更的依赖/包文件按真实记录。不得显式设置默认启动项、重启主机/Core/Agent、改变它们策略、清旧内核、全系统升级或 DD。Node IPC 的 N11/N02 安装缺口留给后续独立任务。 独立后续[#2024默认设置](kernel-default.md#worker-交付与-pm-验收)现消费已安装成果并取得真实有效GRUB默认/原Task结果；它不改变本#2022原安装操作未显式切换默认项的合同和证明。

## 精确允许路径与单写者

Worker 仅本题实现/相关测试可写：

- `internal/controller/systemops/`、`internal/controller/httpapi/systemops/`，不触碰其它系统操作。
- `internal/controller/app/controller.go`、`controller_test.go`、`start_controller.go`、`start_controller_test.go`；`internal/controller/httpapi/router.go`、`router_test.go`；`internal/contracts/task/log.go`、`log_test.go`。
- `web/src/api/ApiClient.ts`、`types.ts`、`restApiClient.ts`、`unavailableApiClient.ts`、`mockApiClient.ts`；`web/src/hooks/useApiData.ts`、`web/src/pages/SystemPage.tsx`、`web/src/styles.css`；`web/tests/SystemPage.component.test.mjs`、`restApiClient.contract.test.mjs`。
- 真实材料需要才新增 `internal/controller/app/kernel_install_production_test.go`、`cmd/xpanel-controller/kernel_install_production_test.go`、`web/src/pages/SystemPage.test.tsx`、`web/src/features/system/`；`web/build-production.sh` 只执行不修改。
- 自己 assigned `.local/kernel-install/` 的一次性输入/脚本/官方包/运行原件；本文件仅下方“Worker 交付”段，不改 PM 冻结/验收段，不写其它 docs，不自行创建产品分支/第二 PR、合并或归档自己。

PM 单写且同产品 PR 原位同步：`docs/pm/PM13/{README.md,REFERENCE_NOTES.md,workers/kernel-install.md}`；`workers/apt-update.md` 只本题真实共享影响；`docs/pm/PM00/{README.md,workers/task-feedback.md}`；`docs/pm/PM16/{README.md,PLAN.md,WEB.md,workers/c29-f13-system-page.md}`；`docs/core/{STATUS.md,ARCHITECTURE.md,DELIVERY_STAGES.md}`；`docs/core/PRODUCT.md` 仅 Task 当前 source；`docs/catalog/{FUNCTION_CONTRACTS.md,active_function_ownership.csv,active_call_edges.csv,API_COMMANDS.md,reference_manifest.yaml}`。

catalog只核本题实际变化的 C00-F04/F05，C02-F01/F02/F03/F51，C25-F04/F05，C29-F13，C06-F01/F02/F04/F05，C01-F07/F28/F29/F30/F31/F34，C05-F04/F05；仅 name/input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract 及 MD 对应内容，两端 calls 同轮一致；永久 owner/points、其它行及共享持久语义不改。不为覆盖允许集合强改未使用 ID。

未列路径只读。关键业务/路径冲突或业务代码删除先沿 Worker→PM→Supervisor 给当前作用、原因、影响和最小方案；普通技术在本冻结和真实 Reference 内自主择优。原277暂停、c002及锁、PM17六 refs、old-stack、1498/native-managed/role-probe/shared `.local`、十历史 heads、两个 accepted outbox、Serena缺失事实与#2020已验成果/旧收尾缺失保持，不读写旧数据造新证明，不恢复、重建或重发 accepted。

## 必需随交材料与 PM 本人亲验

Worker 实现并随交最短可运行材料，PM不代写第二套实验工程：

1. 从本题固定提交构建正常 Controller executable/embedded production SPA，使用外部输入 JSON 的真实包三字段/Node IDs/运行目录；Go production fixture 只准备同库真实数据/可信 SSH 和读取证据，实际产品操作通过正常 HTTP/浏览器及原 Dispatcher，不能绕过 C25-F05 直接装包。
2. 新隔离的官方 Debian root、真实认证 SSH、官方 apt/dpkg/真实内核 `.deb` 与必要依赖；记录来源/版本/SHA256、安装前 dpkg 无包、安装后准确已配置三字段、真实镜像文件大小/原包 hash、initramfs/hooks 及依赖变化。保护宿主 root/boot：在新 chroot/namespace 内执行，宿主 boot 不挂入；不直接在宿主 apt 安装内核，不启动新内核、不重启。不能假 apt、临时空同名包或重用旧运行根/数据库/密钥。
3. 一次真实 apt 非零/未完成的可复现输入；旧本 kind queued/running 恢复不重放；明确 Node/API/列表/选择未串线的必要组件证据；成功与失败原 Task 的202、SQL/log/SSE/正常 Tasks 页面、同 DB/key 新 Controller/browser 按原 ID 回看的原件。
4. 保中心独立状态和另一目标未被 A 错写，必要 focused Go/Web 与正常 build 命令/实际输出。提供材料 README（运行前提/准确命令/外部参数/隔离与收尾范围）、脚本/fixture/浏览器驱动/原始证据/hash manifest和固定提交；不得只交 PASS 或宣称材料以后补。

Worker 真包目标采用 Debian13 trixie `linux-image-6.12.107+deb13-cloud-amd64` / `6.12.107-1` / `amd64`（或先给 PM 当前官方库证据再换当时真实可得精确包）；输入与 PM 区分。已读官方包参考可只读 `/work/xui/.worktrees/pm13-kernel-install-2022/.local/kernel-install/pm/references/`，复制新原件到自己的任务材料并核 hash，禁止在该 PM 目录写入或执行旧状态。

PM在派工前已独立声明 `.local/kernel-install/pm/acceptance-input.json`：新 Debian12 bookworm 根，Node `pm13-2022-real-A` / `pm13-2022-real-B`，包 `linux-image-6.1.0-50-cloud-amd64` / `6.1.176-1` / `amd64`，两根初始均未安装；镜像 `/boot/vmlinuz-6.1.0-50-cloud-amd64` 14149568 bytes，官方 `.deb` 内镜像 SHA256 `3d616aa853fe11b1c0ea99a1cdb4fb6ddc9010ba7c4562de700ad94264989654`。A经正常 System 选择/确认/POST202→共享SSH真apt/dpkg→原Task真双流/installed→同DB-key新进程/新browser；B的真实锁失败保非零/未安装，无自动重试；旧queued/running不重放，原独立中心行和B不被A写错。

PM亲跑前完整审固定 diff、实际 direct provider/consumer、Worker脚本/输入/断言，使用上述自己的 Node/包/预期和新 DB/key/运行根；复用已交可运行材料而不接受 Worker PASS 为本人证据。核心证据成立和必要回归通过即收口，不重跑旧Push/Bootstrap/Core网络/历史全失败矩阵。

## Reference 决策

本题定向实读 Debian bookworm APT2.6.1/trixie APT3.0.3 `apt-get(8)` install/精确版本/必需依赖/`-y`/no-remove，固定 `apt-private/private-install.cc` 和 `apt-pkg/cacheset.cc`：准确 `name:arch=version`、拒绝删除/降级/held、Pattern-Only禁用隐式 regex。dpkg-query(1) 的 Package/Version/Architecture/db:Status-Status 提供已配置事实。已下载 Debian bookworm/trixie 官方 Packages 和上述两个真实 signed kernel `.deb`，对官方索引 hash后直接读各 image postinst、linux-base/linux-run-hooks、initramfs-tools maintainer；bookworm hooks在 `/etc/kernel`，trixie还在 `/usr/share/kernel`，都属标准发行版安装流程。Debian Kernel Handbook 的 kernel包/标准hooks说明只作语义依据，目标行为以这两个版本实际 `.deb` 为准，不把手册较新版本的包拆分硬套旧发行版。

采用精确三字段、正常依赖/hooks、真实dpkg确认、原Task/SSH双流及已有UTF-8/URI处理；不采用 meta/latest、任意 apt 表达式、自定义 hooks、模拟安装、强制/修复/自动重放。URL/版本/文件/hash见 PM `.local/kernel-install/pm/references/` 与 [REFERENCE_NOTES](../REFERENCE_NOTES.md)；不声称远程Git checkout/commit，不复制 Debian 源码进产品。

## Worker 交付

Worker 实现 fixed commit `ae8ae338b5cf23b1f41ed06e43af99e7f0a47f72`；v1.1 原纯 docs `57fbe93905f2b5b9f2192f91f47c171d27196f2e` 实际集成为 `df2dd9527c319f5cecc3d24d6bf771ea3752a7e1`。正常 System 精确三字段选择/影响确认→POST202 原 queued Task→原唯一 Dispatcher/一次性内存授权→共享 SSH 真实 apt/dpkg→原双流/system SQL/SSE/Tasks，恢复保已录 exit/installed 且不重放。未改原 store/Task/SSH/schema/migrations；普通准备/安装失败均保真实语义。

必需可运行材料位于 Worker assigned `.local/kernel-install/`：`README.md` 的外部 input/rootfs/root/key/binary 命令，`run-production`、`prepare-debian.py`、`browser.mjs`、固定 `fixture/kernel_install_production_test.go`、`normal-controller`、官方镜像/参考及16个新装真包（含内核及必要依赖）`.deb`、实际 initramfs/hooks/dpkg 原件，详见 `verification.md`。正常 executable SHA256 `c01a580fb6f65279bb7266fb322a30029ccdad69b68b930809164641f3a5ae68`；完整材料选定原件 `SHA256SUMS`（5622项）SHA256 `bacb4f165795f9d7c177e170f20e73ebe733d3367887a372bd277e89c3a2afb8`，范围在 `manifest.json`，可直接 `sha256sum -c SHA256SUMS`。

真实 Debian13 run3 为新根/DB/key，与前次密钥不同，binary与fixed正常build完全一致：Task `ae16ad78d0648630872599b5bfcdd9ab` apt0且精确三字段 installed，Task `f930f9c875b8dd14e02253721492dfda` 真实锁 apt100且未安装。原 queued/running恢复不重放；同DB/key新Controller及新browser回看两原Task，SQL/SSE/DOM逐条相等。中心schema/独立行及B dpkg不被A写错；源/keyring与同一官方rootfs独立安装前原件hash相等，具体比较基础和原件见 `run3/source-keyring-independent-proof.json`。镜像11708352 bytes与官方deb内hash吻合，真实initrd17748969 bytes/标准hooks保留。

Go相关包、四个真实repo/Dispatcher focused用例（prepare拒绝、apt0未确认、无exit、SQL写失败）、恢复已录事实、Web组件/REST、typecheck及正常production build通过；原始输出随交。首次真实集成checkpoint消息1228。早期准备/build/browser失败原件保留；额外final-run官方下载超过旧材料180秒观察期，收尾后原Task `427c7dd324ae633549947d9085b716dc` failed/unknown/null，未重试；材料观察期现600秒，产品无重试。fixed-run错误复用key已在准备阶段停止，无DB/产品POST。容器不允许mount namespace，采用独立chroot且未挂宿主root/boot/block设备；真实标准hooks/initramfs成立，不等于运行/启动新内核。

三条PM指令均handled；交付消息ID以本段提交后正式mailbox `delivered` 回执和Worker自然final为准（避免发送后再修改材料）。PM已独立集成产品为 `cd8d5a57` 并开始自己的Bookworm亲验，Worker不以此宣称accepted，不等待亲验结束；PM独立验收、current/catalog、review/merge/close职责保持。

原交付1233尚未accepted；按 `pm2022-material-observation-return` 仅补材料观察期限。固定补充commit `d38b054ea51f7c17504c2e144ccf493181411d67` 只改opt-in fixture context12m→70m；实际 `run-production`/`browser.mjs` 每Task观察1800秒、B真实锁2100秒、Go test75m，两次完整观察加控制余量均落fixture期限内，业务命令/正常binary不变。PM原两次下载超时的Task/failed/unknown/null和原输出/DB/key/shutdown仍保留，原Task不重放。PM实测26.2MB/600s，较大的Worker41.8MB下载约958秒，30分钟单Task期限容纳该速度下载及安装/hooks。未重跑Worker完整安装或旧矩阵，仅脚本语法/期限关系检查及fixture编译（未提供root，执行SKIP）。

补充脚本/fixture/patch/检查/准确外部参数命令见 `.local/kernel-install/observation-supplement/README.md`；下一独立运行先将d38b054e集成到执行材料的assigned，再以原 `--input/--root/--key-file/--binary/--rootfs` 新根/DB/key命令运行。原1233脚本/docs/hash归档保在自己的 `original-delivery-1233/`，未写PM材料目录。新完整 `SHA256SUMS` 5641项均校验通过，SHA256 `a6d225f8cb5ca595c7681c3aa702666f5b11525b2b3cbcf3b799560ac98825ec`；补充run-production hash `bd465cd741cb8257f2cc45858eb186f6a43ebe9390ccb2a87499cf5adf2460f1`、browser hash `8346f1eadc8ec017ec02445f9af2f676219c1a69cbb5bd1fc7c695faf3bfa473`。新delivered回执仍以本段完整提交后正式mailbox及自然final为准，独立亲验仍由PM继续。

## PM 独立验收与收口

PM13-2022 已独立产品验收通过。派Worker前冻结本人外部输入/镜像oracle `.local/kernel-install/pm/acceptance-input.json`（SHA256 `a54a0b47b47eb8dc7af92b8fa5c29dc9264006ecf46fa1fd31a1e5f37408cf5d`）：官方Debian12 Bookworm amd64，独立目标 `pm13-2022-real-A/B`，准确 `linux-image-6.1.0-50-cloud-amd64` / `6.1.176-1` / `amd64`，两新根初始均无该包。独立官方OCI layer SHA256 `7fd1ebe418b5079d4aa36f416af9b143d127bc75b0155d71cb5fd559b5e04d39`；PM正常production build和嵌入SPA二进制SHA256 `1c973bfd959a65578a34b5136d13cf46b07cf32e9226c7b99c0016789f2afbf0`。产品集成 `cd8d5a57`，v1.1 `57fbe939`，观察材料fixture补充 `9f8ca3f0`（原Worker `d38b054e`，只改opt-in context，正常二进制不变）；本人用新 `real-run3`/DB/key跑原材料，原输入及失败环境均未复用。

正常System实际选择A原列表三字段→影响确认/取消零POST→最终确认一次原POST/202 queued九字段Task `27f898f448e96be21460674d777c6247`→同库单Dispatcher/共享认证SSH真实apt退出0→dpkg精确四字段installed，Task为success/installed/progress100，96条真实双流及system日志。真实官方内核deb SHA256 `efe19f605b6f54a8352e68d85a629abb2d30b72a085faef603a9152590baa791`；实际镜像14149568 bytes/SHA256 `3d616aa853fe11b1c0ea99a1cdb4fb6ddc9010ba7c4562de700ad94264989654`匹配先验；实际11个新包（含所选内核与10个必要依赖）的官方索引/.deb/hash、dpkg差量和标准hooks保原件。initramfs真实生成14403065 bytes/SHA256 `899bbb5fcefafa03caba6101095262e8c45b955f6f20e5b8b8fc27e108c058f9`。没有用假包或apt脚本，标准安装只证明已安装，不证明运行/启动该内核；无宿主root/boot/块设备挂载，容器限制使目标采用独立chroot。

B同样明确选择/确认一次原Task `54433080eb85927d2af9aaf55dee6663`，另一进程真实POSIX dpkg frontend锁导致apt退出100；Task failed、payload failed/exit100/installed=null，6条实际stderr/system，B安装前后dpkg完全一致。原正常Controller PID3019991→同DB/key正常重启PID3027175；旧queued/running本kind分类failed/unknown/null，不重放。之后再次启动同一正常binary的Controller PID3027451，两个新浏览器回看上述两个原ID，SQL=SSE=DOM六字段、按sequence和逐流SSH原bytes相等；任务独立行全等。中心17表/37条完整schema前后核过，仅tasks/task_logs变化，Draft/revisions/applied/身份/凭据/Binding/A-B/ledger/history及其它表保持；两个目标etc/apt和keyrings完整本次前后hash保持。四个实际apt全局true配置被生产显式false选项覆盖也在真实目标核过。

原首轮180秒、次轮600秒材料观察不足使两个独立Task `6e39ea03dda8ec9f41597cda44c306d8` / `2fbed338d86050c5c96533fbf2906919` 正常shutdown后failed/unknown/exit=null，真实下载/输出/DB/key与未完成事实保留；没有重放原Task。唯一原Worker未accepted时只补每Task1800秒、B锁2100秒、fixture70分/Go75分，产品命令不变；第三个全新环境完成上述关键链。四个真实repo/Dispatcher focused（准备拒绝零安装、apt0但dpkg未确认、无退出证明、真实SQL日志append失败）及保已记录事实恢复已核；PM必要五Go包、System组件/REST、typecheck与正常build退出0，不复制旧任务矩阵。

可运行原件和PM自查入口为 `.local/kernel-install/pm/{real-run3,independent-runtime-audit.json,catalog-audit.json,supplement-receipt.json}`；材料已成功保全到 `/work/xui/.local/pm13-kernel-install-2022/pm/`（3438项SHA256SUMS `8891e8a0a8d4c21a6b2c0079cbf5fb1f64d27b554b37f4837b79b1aad204957e`），唯一Worker原1233及最新1237分别保到同根 `worker/`、`worker-final/`（5622/5641项，完整SHA256SUMS分别 `bacb4f165795f9d7c177e170f20e73ebe733d3367887a372bd277e89c3a2afb8` / `a6d225f8cb5ca595c7681c3aa702666f5b11525b2b3cbcf3b799560ac98825ec`），三份全项hash再次核对后才回收Worker assigned。复跑用新绝对root/DB/key及这里保全的正常binary/官方rootfs，不重放原数据：

```sh
sudo -n -E .local/kernel-install/run-production \
  --input /absolute/pm-new-input.json \
  --root /absolute/assigned/.local/kernel-install/new-run \
  --key-file /absolute/new-key \
  --binary /absolute/assigned/web/xpanel-controller \
  --rootfs /absolute/official-bookworm-rootfs.tar.gz
python3 .local/kernel-install/readback-existing.py /absolute/assigned/.local/kernel-install/new-run
```

同一产品PR[#2023](https://github.com/wcyws/xui/pull/2023)原位同步本题PM00/PM13/PM16/core/current及17个真实变化catalog行/10条新直调边，其它行/永久owner/points保持。产品merge、唯一Worker最新交付1237对应非async自然final/completed-error=null/空queue的close与精确archive、必要材料hash保全及本题干净Git资源终态只取原[#2022](https://github.com/wcyws/xui/issues/2022)/正式mailbox。全部成立后PM才report delivered并立即自然final；Supervisor接管PM accept/archive及同Role自动交接。原277暂停、指定PM17refs/old-stack/c002/历史heads/两accepted outbox、#2020已验成果与收尾缺失事实保持。
