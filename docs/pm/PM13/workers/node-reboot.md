# 正常 System 重启 Node 与真实新启动观察 — #2026

## 目标、正式关系与冻结版本

冻结 v1，2026-10-12。正常 `/system` 明确选择持久 Node 并确认断连影响，沿既定 bodyless `POST /api/v1/nodes/{id}/system/reboot` → 原 HTTP202 queued 九字段 Task → 同库单 Dispatcher、共享认证 SSH 恰一次标准 OS reboot → 有界只读恢复及真实新启动/系统信息 → 原 `/tasks` 与同 DB-key 新 Controller/browser 回看。命令接受、断连、SSH 恢复与 exit0 都不等于新启动；真实 kernel 与既有 next/prev/default 安排分开。

唯一高层授权 [#2026](https://github.com/wcyws/xui/issues/2026)，2026-10-12 已取得并读 assignment v1.1：原件 `/work/xui/.local/supervisor-node-reboot-20261012/assignment.md` 与 live Issue 正文逐字一致，SHA256 `3b9231e9d38df047ec4c522956f770e6d6d524f31796110e130dc64dd54c9295`；补授权依据 [decision1269 的公开裁决](https://github.com/wcyws/xui/issues/2026#issuecomment-6124250368)。原 v1 保存在同目录 `assignment-v1.md`，SHA256 `8bd5583ae598b38d0410b030a9f89483ec537fb8b17844cd866f8e0c41fd6626`。v1.1 只补下述两处 caller 导航权限，不变更能力、预先独立输入或验收/交接边界。tracking [#1076](https://github.com/wcyws/xui/issues/1076)，关联 PM00 [#17](https://github.com/wcyws/xui/issues/17)、PM03 [#269](https://github.com/wcyws/xui/issues/269)、PM16 [#5](https://github.com/wcyws/xui/issues/5)，Supervisor [#1403](https://github.com/wcyws/xui/issues/1403)。唯一 integrating `PM13-2026` 直属稳定 `SUPERVISOR`，assigned `/work/xui/.worktrees/pm13-node-reboot-2026`，唯一产品分支 `codex/pm13-node-reboot-2026`，基线 `a534516c9dc1242a101160201a96818ad82011d4`。

PM 本人真实 thread `01a12ff9-1a68-7693-a680-30caa2dcbfae`、首非空 turn `01a12ff9-1b2f-78b3-9f2f-eaaf659dc2de` 已核 gpt-6.1-sol/max、never/full、自有 capi 认证/socket/sudo、assigned branch/HEAD 与 global/cwd 归档及非归档完整分页；证据 `.local/node-reboot/preflight/`。独立目标与 oracle 在派工前固定于本文件及 `.local/node-reboot/pm/acceptance-input.json`，SHA256 `5a534ed67a8dde41e770ff05f8176fa2079c15da54b3d92cb83714b1b3bddfd5`。

assignment v1.1 的原任务取版/授权实际集成 commit 为 `4ba10f991fb8a0a8349a18a3d2713c1e706600e0`；本行记录该已存在提交后，再按两处 caller 补授权同步导航。普通取版回执沿 PM13-2026→稳定 SUPERVISOR，不新增审批/checkpoint或等待。

唯一正式 `WORKER-PM13-2026` 直属 PM13-2026，assigned `/work/xui/.worktrees/worker-pm13-node-reboot-2026`，detached 于本冻结文档提交，返回 commits，不另建分支/PR。初始 gpt-6.1-sol/max：一次执行与失去退出证据后的真实新启动判定、同库取消排空、磁盘经 GRUB 的可重启 Debian 与可亲跑正常 SPA 材料必须共同实现，使用 Worker 允许的 max；never/full、自有 capi，无辅助 agent、不默认 Reviewer。真实创建/首 turn/取版回执和最终生命周期只取原 Issue/消息箱及 PM `.local/node-reboot/worker-{request,created,runtime-receipt}.json`，不预写成功。

启动走 [docs/README](../../../README.md) 唯一链 → USER_REQUIREMENTS → 完整 [DELIVERY](../../../core/DELIVERY.md) → 本 Worker route。首核本人真实 thread/非空 turn/配置权限、cwd/HEAD、自有 HOME/CODEX_HOME/auth/config/gh/socket owner-mode/sudo（不输出秘密）及 global/cwd archived 与非 archived 全分页，以 `WORKER-PM13-2026` 向直属 PM report status/所取版本。消息箱工具 `/work/xui/tools/role-mailbox/role-mailbox`，运行 DB `/work/xui/.local/role-mailbox/state.sqlite3`，通信/创建/收口只取 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md)，Git 只取 [GITHUB](../../../core/GITHUB.md)。首个真实集成 checkpoint 后继续；完整交付才 delivered 并立即自然 final。普通技术自主择优；关键业务、越权路径或业务删除沿 Worker→PM→Supervisor 原链报告。

## 已读来源、接线与 owner

PM 已完整取得本题 C00-F04/F05、C02-F01/F52、C25-F07、C29-F13，以及直接 provider C25-F01、C05-F03/F04/F05/F10、C06-F01/F02/F04/F05、C01-F07/F29/F30/F31/F34 的 CSV/MD 同文合同；读取实际 SystemInfo、TaskCreator/registry/runner/Dispatcher/Feedback、Task store、Run/RunStream/CloseConnection、Controller/StartController、HTTP 与 System/ApiClient/hooks，复用原 [Task 反馈合同](../../PM00/workers/task-feedback.md)。产品取 [PRODUCT](../../../core/PRODUCT.md) P0、中心保存/应用、两层账本限制与 Task；框架取 [ARCHITECTURE](../../../core/ARCHITECTURE.md) 总体、Task 生命周期及依赖方向，缺口取 [STATUS](../../../core/STATUS.md)。

调用链：C29-F13 → C02-F01 注册 C02-F52 thin adapter → C25-F07 `RebootNode(ctx, nodeID)` → 原 C01-F07 验真实持久 Node、C06-F01 创建 Task 与原 Dispatcher admission → 原 RunTask 调已注册 handler → C25-F01/共享 C05-F04 只读前后观察，C05-F05 一次标准命令双流，C05-F03 精确 Node 失效旧连接 → C06-F04/F05、C01-F29/F30 持久阶段/事实/日志 → 原 C01-F31/Task GET/events/Tasks。C01-F34 仅恢复分类。C00-F04 同 caller-owned DB/registry/SSH/creator/Feedback/单 Dispatcher 构造并注册；C00-F05 在唯一 Dispatcher.Start 前分类旧任务，退出取消排空后解绑/关 SSH，DB 仍归 caller。

永久 PM00/PM03/PM13/PM16 ownership 不变。C05-F10 Ping 没有实现，真实恢复用原 Run，不新增 Ping；constructor 注入不当作业务调用。N02-F18/N11-F08 仍 planned，不造 Node IPC。accepted [#2020](apt-update.md)、[#2022](kernel-install.md)、[#2024](kernel-default.md) 与原 Task 反馈只读复用，不恢复旧 Role/运行根/DB-key，不重跑旧矩阵。

## 一次命令与新启动判据

仅支持本题已核 Debian 12/13、Linux `/proc/sys/kernel/random/boot_id` 和 systemd 的标准重启。固定执行一次：

```sh
LC_ALL=C SYSTEMCTL_SKIP_AUTO_KEXEC=1 SYSTEMCTL_SKIP_AUTO_SOFT_REBOOT=1 systemctl --no-ask-password --check-inhibitors=yes reboot
```

不带 force、ignore-inhibitors、dry-run、boot-loader/firmware/reboot-argument、kexec 或 soft-reboot 操作，不自动 sudo、安装包、切默认、清 env 或 repair。上述环境变量按 systemd 官方语义关闭自动 kexec/soft-reboot 优化以完成真实 kernel 启动，标准关闭及既有启动安排保持。已有 SSH 用户权限不够或 inhibitor 拒绝是本次真实失败。

执行前用原 C25-F01 取得完整 OS/version、kernel、arch、packages、services；用固定 `cat /proc/sys/kernel/random/boot_id` 在该信息前后读有效 UUID，两次必须相同且 OS 为 Debian12/13。前置失败或期间 boot 变化不执行 reboot。保存基线及安全阶段成功后再发一次命令，不把已有 Task payload 当可恢复授权。

执行用 process context，prepare 总限30秒、命令总限30秒。命令返回后恢复观察总限300秒；只读 boot_id 每次最多5秒，失败/同旧 boot 后间隔2秒，不越总 deadline。发现不同 boot_id 后用原 C25-F01 读取完整新系统信息（最多30秒且受剩余总期限限制），再读 boot_id；同一个新 boot 的完整信息才构成新启动证明。核查期间 boot 再变化或信息未完整，保已观察值并继续有界只读观察。最后事实/日志落盘使用原风格独立最多5秒的 persistence context；取消迅速退出，不把恢复脱离进程长期运行。参数为本题固定实现常量，无新用户配置或重试平台。

命令后先调用原精确 `CloseConnection(nodeID)` 使旧 pooled connection 失效；读观察出现失效连接再精确关闭，下一读重新按原 Node/credential/trust 获取连接。不得重录 trust、接受改变的 host key、改变认证或重发 reboot。相同 kernel release 可以是真重启；不同 release 或 SSH 恢复独立不足证明。systemd services 如实记录 active/inactive 等状态，不要求全 active，不据此冒 Core/应用/限制 ready。

## Task 事实、错误与日志

原九字段 Task、domain success→HTTP succeeded、HTTP/common envelope 和 Request-ID 不变。kind/source 均为 `node.reboot`。POST 只取精确 path id，无 body/query 业务输入；nil runtime unavailable、未知 Node not_found，未接受不造成功 Task。原 TaskCreator 和 Dispatcher 的原子 admission 只存本进程 taskID→准确 Node，一次 LoadAndDelete；页面/HTTP 关闭只取消请求或读侧，已接受执行仍归原进程。

本题单一安全 payload：`node_id`、`outcome`（queued/rebooted/failed/unknown）、`stage`（queued/prepare/command/recovery/verify/complete）、`command_outcome`（not_started/accepted/failed/unknown）、nullable `exit_code`、nullable `before`/`after`、可选固定 `error_code`。观察含真实 `boot_id`、UTC `observed_at`、nullable `system_info`；system_info 映射原 provider 的 os/os_version/kernel/arch/packages(name/version)/services(unit/load/active/sub)，不扩 provider。已获得 boot_id 而信息失败时也保存部分真实观察，不伪造完整 after。阶段/结构可在同一结果内按实际必要最小调整，但这组事实及语义不可丢。

- nil RunStream error 才有实际 exit0；原 `ssh.ExitError` 的无 signal 真实非负退出可保存。没有退出证据必须 null，command result 零值不可当0。已知非0为 failed/command failed；准备未执行为 failed/not_started。其它可能执行的断连、超时或 missing exit 是 unknown/command unknown。
- 保存命令结果后再只读恢复。期限内出现不同 boot_id 且完整新 system_info 同 boot：outcome rebooted；exit 若缺仍 null、command unknown，不能补造0。正常拒绝非0保 failed，不用后来的普通外部开机改写命令成功。
- 命令接受但始终旧 boot/未取得完整新信息、连接认证或信任恢复失败、取消和进程退出：unknown/明确固定原因，保真实退出及全部观察，不自动重试。原 Task terminal 可 failed 但 payload unknown 表示待确认，UI不得自动重放。
- progress 只在新启动/完整系统信息确认后100，其它阶段0。Feedback 或最终落盘失败不能隐瞒；保已取得实际事实和 cause，Task runner 按既有错误终态，不用0退出遮盖日志失败。
- RecoverInterrupted 在唯一 Dispatcher.Start 前只列本 kind 的旧 queued/running，将其 failed/unknown/process_interrupted，保 exit/null、command_outcome、before/after 与已观察 stage；不发 SSH、不恢复 admission、不重放。原 terminal/其它 kind 不改。

实际 stdout/stderr 复用现有本域输出处理和具名 SourceNodeReboot；安全 system 文案说明prepare、一次命令接受/拒绝/未知、有界恢复、不同 boot/完整观察和最终结果。公开日志不复制 credential、配置、完整远端错误或任意 payload；真实命令无输出不伪造。所有日志沿原 Feedback→TaskLog→GET/events/Tasks 的 sequence/stream/source/message/UTC 与 UTF-8/URI规则，读侧零 SSH/零写，不建第二套详情/结果缓存。

## System 交互与既有默认安排

只有来自当前 ApiClient 的持久 Node 可 review/confirm。重启区列精确 Node 与短暂断连影响，明确按节点既有启动安排；沿现有 kernel-default GET/面板独立显示真实持久 default、next_entry 与 prev_saved_entry，读取失败显示未知原因也不伪造。重启无需修改或要求存在 GRUB 默认合同，服务端基线/新 kernel 事实由原 Task payload/日志展示，默认区不冒运行状态。

`ApiClient.rebootNode(nodeId)` 返回 `Result<TaskRecord>`；REST 只 bodyless POST，必须202、九字段、queued、kind/nodeID匹配，unavailable/mock不演示成功。确认取消零 POST；确认最多一次，和 apt/install/default 共用 pending 到真实 POST settle，不提前解除。目标/API source/ABA/generation/刷新或其它选择换代、unmount 与迟到结果沿现有机制隔离，旧确认不能指向新 Node，旧 Task 保准确原 Node/kind链接；unknown 不自动retry。原 available、apt、install、default 和 Tasks 功能保持。原 `/tasks` 直接显示真实payload、阶段/原progress及日志，同DB/key新浏览器按原ID回看；无新增运行事实缓存/新详情页。

## Worker 实际文件与 PM 文档集成

Worker 冻结仅必要文件（新增标明“新”）：

| 文件 | 本题改动 |
|---|---|
| 新 `internal/controller/systemops/node_reboot.go`、`node_reboot_test.go` | 一次 admission/命令、boot/system_info、期限/分类/恢复，必要 focused 行为证明 |
| `internal/controller/systemops/system_info.go`、`system_info_test.go` | decision1274 真实Debian12/13反证：仅识别并跳过 `To show all installed unit files use 'systemctl list-unit-files'.` 准确标准展示末行；保原固定命令、完整service行、严格解析及all-or-error，必要原输出/错误近似行检查 |
| 新 `internal/controller/httpapi/systemops/node_reboot.go`、`node_reboot_test.go` | C02-F52 bodyless202/common adapter |
| `internal/controller/app/controller.go`、`controller_test.go` | 原共享资源构造注册、注入及真实接线 |
| `internal/controller/app/start_controller.go`、`start_controller_test.go` | 原恢复分类/唯一 Start/取消排空闭环 |
| `internal/controller/httpapi/router.go`、`router_test.go` | 原路由/Services 接入，仅本题新增路由 |
| `internal/contracts/task/log.go`；必要新 `log_test.go` | 仅具名 node.reboot source/验证 |
| `web/src/api/ApiClient.ts`、`restApiClient.ts`、`unavailableApiClient.ts`、`mockApiClient.ts` | reboot 方法与真实202/Task校验 |
| `web/src/pages/SystemPage.tsx`；新 `web/src/features/system/NodeRebootPanel.tsx` | 显式Node、影响确认、pending/换代隔离与原Task链接 |
| `web/src/styles.css` | 必要重启确认布局，沿既有样式 |
| `web/tests/SystemPage.component.test.mjs`、`restApiClient.contract.test.mjs` | 真实交互/REST合同的必要检查 |
| 新 `internal/controller/app/node_reboot_production_test.go` | opt-in 外部输入准备同库非空状态、启动/停止/同key重开正常二进制；不替换生产caller/SSH/Task |
| 自己 `.local/node-reboot/` | 可运行VM/浏览器/SSH脚本、外部输入、binary版本、DB-key、串口/事实/失败原件/README/manifest |

`types.ts`、`useApiData.ts` 已获上层允许，但当前原 TaskRecord/Node/default hooks 足够，默认不改；确有同题必要先在本任务给准确理由后由PM冻结。上述三个目录已授权，仅同题必要拆文件可由PM精确补表；不借目录修改其它业务。`web/build-production.sh` 只运行（命令 PATH 显式加入 `/usr/local/go/bin`；现Go1.25.0已核），执行前保存已亲跑binary/源版本/hash，禁止覆盖唯一原件。其它 Task/SSH/store/schema/migration/Node/cmd代码只读，不删除业务/fallback/兼容逻辑。

2026-10-12 Worker decision1274 的首次正常binary/原POST202 Task在prepare失败、零reboot，原C25-F01把上述systemctl展示末行误作service。PM本人从新Debian12原固定命令取得相同末行，原324包与service rows完整保留，并读 systemd stable252.39/实际Debian257.13 `src/systemctl/systemctl-list-units.c` 的 `output_units_list` 与官方manpage同文。该两文件属于原获授权systemops目录且是本题完整系统信息必需provider修正，PM按上述表精确补齐；不删远端输出、不改fixture环境来使parser通过，不扩provider职责/DTO或降低其它错误校验，旧#1078证明保持自身边界。无业务删除或新审批，继续同一Worker/产品PR与既定亲验输入。

PM 单写 assignment 所列 PM13/PM03/PM00/PM16、core 和 catalog 本题段，同一个产品PR；唯一技术落点本文件，Reference决策在 PM13 REFERENCE_NOTES，current原位替换“重启未接”与增加实际provider/source/lifecycle，原#2018/#2020/#2022/#2024证明/缺失限制不扩写。catalog仅 assignment 精确20 IDs 的 name/input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract 及对应MD、真实新增/替代直接边；永久 owner/points/owned paths 不动，C01-F28不动。v1.1 仅另授权 `docs/catalog/active_function_ownership.csv` 的 C02-F02 行 `called_by_or_actor` 删除准确分号项 `C02-F52`，以及 `docs/catalog/FUNCTION_CONTRACTS.md` 的 C02-F02 block `Caller / actor` 同项同步；与原已授权 F52.calls 删除 C02-F02 及 F52→F02 边同一产品PR闭环。C02-F02 其它字段/caller/源码/owner/points/paths/原证明和 C02-F03 保持；实际字段修改须在本取版记录集成后。Worker只能修改本文件下方“Worker 交付”段，给PM跨文档精确缺口；不直接写其它文档，不合并/自归档。

## Reference 与派工前独立亲验

实际官方源码/版本/文件及采用拒绝见 [REFERENCE_NOTES](../REFERENCE_NOTES.md#2026-标准重启与真实新启动)，原件在 PM `.local/node-reboot/references/`。已读 Debian12/13 systemctl reboot/inhibitor/非阻塞，systemd v252/v252.39及 Debian257.13 的 `src/systemctl/systemctl-start-special.c`、`systemctl-logind.c`，Linux v6.1/v6.12 `drivers/char/random.c` boot_id，现 Go x/crypto v0.54.0 `ssh/session.go` 与实际 XUI provider。Worker依实际实现补读，不把已有冻结当免读，不复制外部源码。

先交真实 OS reboot、原共享 SSH 恢复与正常生产接线 checkpoint，再推进最终 UI/完整收口；可使用新正常Controller直接原POST验证早期链，最终必须实际 embedded SPA。Worker自己使用新的 Debian13 或 Debian12、独立 Node/DB-key/输入/UUID；新可重启资源必须从磁盘经固件/GRUB/发行版 initramfs 启动，不能 `qemu -kernel`、容器重启、重启sshd、改boot_id文件或mock整个引导链。保存实际启动命令/串口、kernel、boot_id、镜像和包版本/hash；没有完整EFI/arm64/硬件矩阵声明。

Worker随交参数化最短 prepare-VM/run-production/browser/只读事实读取/停止入口与完整README。PM先审 fixed diff、provider、脚本断言及oracle，再实际运行这些材料和本人预定输入，不自造第二个证明平台、不先accept后补验收。

PM独立目标：新官方 Debian12 genericcloud amd64 `20261006-2623`，datedURL及官方SHA512在预先input，初始官方 `linux-image-6.1.0-53-cloud-amd64`/`6.1.187-1`；用正常既有 install/default UI 准备具体目标 `linux-image-6.1.0-50-cloud-amd64`/`6.1.176-1`/amd64。目标官方main Packages.xz已实际读取，`.deb` 26,484,304bytes/SHA256 `efe19f605b6f54a8352e68d85a629abb2d30b72a085faef603a9152590baa791`，image/实际菜单从该新盘独立读，不沿旧root。新 Node `pm13-2026-reboot-magnolia-A` / `pm13-2026-reboot-juniper-B`，新 `.local/node-reboot/pm/run1/` DB/key，端口23266/23267、Controller22266须先核未占用。身份 `pm13-2026/preserved-client`、配置标记 `PM13-2026-MAGNOLIA-PRESERVED`，完整非空 Draft/immutable revision/applied/Node/credential/Binding、A/B policy/ledger和原Task保全；UUID由新镜像/盘实际取得，不猜菜单ID。

本人核心案例：A normalSystem review/取消零POST，最终一次原POST202→新boot及完整info、实际运行50；B新VM真实 block shutdown inhibitor，标准命令真实非0/未新启动/failed，日志不能给强制替代；A另次真实标准关机服务 ExecStop 延迟超过300秒，使 command已接受但期限内无新启动，保 exit0或实际缺exit/oldboot、unknown/不自动重放，后续普通关机结束发生的新boot单独记录不改旧Task成功。真实延迟只在新验收VM布置标准service，不替换 systemctl/SSH，不改boot_id/默认/force来凑证明。same-kernel newboot、缺退出但已观察新boot、旧boot不能成功等最小focused检查补足边界，不代替真实案例。

每次原Task准确Node/kind/九字段、实际source双流/阶段、SQL=SSE=DOM；关闭页面后process独立执行，按原ID恢复读取。停止Controller后同DB/key新进程、新browser回看相同终态及日志，旧本kind queued/running（含真实记录null/0/non0/before/after）只分类unknown、不SSH/不重放，其它terminal保持。中心完整17表/schema/每列行及BLOB比较，只声明本题Tasks/logs、恢复分类及标准boot/真实telemetry正常推进，绝不“全部DB字节静止”凑保全。节点保SSH host keys/身份、`/etc/xui`/`/var/lib/xui`已有配置/状态/账本限制、内核/initrd/GRUB输入与持久default；GRUB自己的next消费/prev恢复、系统日志/启动状态真实变化独立说明，不能误称产品清账或承诺Core业务ready。没有现场Core时明确材料边界，不伪造Node平台。

只做受影响 Go/Web/REST/TypeScript 与正常 production build、必要真实最小矩阵。失败和原件按不同运行版本保存；PM实际亲跑 executable/source/hash在后续build前另存。本题可再生缓存与必要binary/VM/DB-key/serial/输入/脚本/原件先区分，成功保存验证后才回收；不重hash旧40GB、不执行/修改旧accepted材料。281paused/279accepted、c002、PM17 refs、old-stack.bundle、1498/历史heads、其它工作树/共享.local、两个accepted旧outbox及#2020/#2016Serena缺失与#2024早期PMbinary缺失边界保持。

PM完成fixed-head独立亲验/返修、唯一产品PR与同PR文档merge/Issue关闭、Worker最新自然final/completed-error=null/close精确归档、Git/材料收口后才完整delivered并立即自然final，由Supervisor高层收口/自然交接。未完安全交回用decision保同一任务，压缩按DELIVERY短自查继续，不追加非紧密目标。

## 用户资源补充与独立输入 v2

2026-10-12 已取得 `sup-2026-user-provided-vm-20261012` 及后续覆盖它的 `sup-2026-user-vm-unrestricted-20261012`。用户自建 `10.1.2.22`/root VM 用途及破坏性操作均已授权；中心控制台在当前开发测试中留本地，最终部署合同见下方PR2030取版记录。凭据和准确原文仅在 Git ignored、0600 的 `/work/xui/.local/user-resources/node-test-vm-20261012.json`，密码不写本任务、报告、Issue、Git或日志。PM13-2026统一安排该VM且当前唯一操作者是PM；唯一Worker只实现/提供材料，不并行连接或操作。停止新增同类自建VM；已有新题VM、真实失败和成功原件保留，类似必要新增VM先由PM给Supervisor具体规格，再找用户。

PM先只读原SSH22取得：Debian12、systemd `252.39-1~deb12u2`、真实运行 `6.1.0-53-amd64`，boot_id `4b82a919-422f-4043-aa79-72478a544d5c`；`/dev/vda1` ext4、BIOS/GRUB正常cmdline、5GiB盘，现有已安装 `linux-image-6.1.0-52-amd64`/`6.1.180-1` 和53/`6.1.187-1`，内核/initrd均存在、grubenv为空；有私网IPv4/公网IPv6，无观察到XUI路径、Node数据库或Core。只读原件 `.local/node-reboot/pm/user-vm-readonly/`；未据此宣称产品ready。第一次resource未指定SSH端口而机械参数失败原件单留，使用标准22后核验成功；未发生远端修改或秘密输出。

上述实际事实取代原“新cloud53→50”亲验假设。原 `.local/node-reboot/pm/acceptance-input.json` 与SHA256 `5a534ed67a8dde41e770ff05f8176fa2079c15da54b3d92cb83714b1b3bddfd5` 不改；资源补充后的产品操作前独立输入 `.local/node-reboot/pm/acceptance-input-v2-user-vm.json`（资源补充晚于Worker创建，不称派工前输入），SHA256 `878bc8fa5c6d2098aac5336c5cfaf332cc0fbf9be1454e44e3447fde795da5a4`，在任何用户VM产品操作前固定。目标Node `pm13-2026-reboot-user-vm22-A`；NodeB复用已建新题只读比较节点 `pm13-2026-reboot-juniper-B`，不新增VM。中心新 `.local/node-reboot/pm/run2-user-vm/` DB/key及本地22268，用户VM认证经正常Credential/Node/原共享SSH。用正常现有installed/default UI准备准确52真实full菜单ID，随后正常reboot验证新boot与实际52，不为重复accepted安装矩阵重新安装50。真实inhibitor拒绝和>300秒标准关机服务延迟在同用户VM分次明确操作，观察范围/不重放及完整中心/节点保全合同保持。

资源广泛授权不扩产品重装/命令平台，也不要求破坏既有状态；仅本题必要fixture、标准inhibitor/延迟服务和原已授权default操作。没有Core时明示仅OS/kernel及完整系统信息和declared持久账本/限制保全，不冒业务ready。已完整读并集成Supervisor已合PR2028精确文档版本 `7e5b3e398c2356799bb19d557d00841cf4dc94e3`（USER_REQUIREMENTS测试VM约定、两条遮蔽密码原文及archive入口），PM实际集成commit `410a5d61aa19018adc9ee192e01c54b79bf1c631`；独立输入v2冻结commit `6f22a7ec`。Worker已收到两次最新安排，须从原链实际fetch/read并集成同文档和本任务v2后回执，未取得前不写已取版。无新增审批/checkpoint或Role。

2026-10-12 已取得并读Supervisor PR2030 merged `a88ec4d0a733279fe2c5a9b1cb2310651387aed1` 的六精确路径及完整新增澄清原文，PM实际集成commit `4e4cd0042e71da6c89b54e5a75bced00783b831f`。正式Node是外部供应商VM，用户VM仅模拟；最终Controller/UI须支持Docker镜像/启动方式及内网/公网访问，也可直接安装Linux物理机/VM。本题材料的“中心本地”只指当前development/test，本能力不交Docker、不宣称容器部署已验；STATUS明示后继缺项。Supervisor上述全局段临时单写已结束，本题仍仅维护reboot影响段，不改部署裁决。Worker须原位实际取版/集成回执后使用，原Task及VM单写者安排保持。

## Worker 交付

2026-10-12 唯一 `WORKER-PM13-2026` 在 assigned detached worktree 交付：产品实现 `293906cd71536dbb677bd4307eabca28c8fb0455`，canonical snapshot/显式远端host与分侧凭据fixture `d31363dbb9c6bdb0f39acc5d66e487cba49808ce`，必要事实/持久失败边界测试 `91d7ee3441f92147d2c12b17ead82475f745b0a6`。不另建branch/PR/Role，不修改共享Task/SSH/store/schema或Node源码，types/hooks未改。assignment v1.1、资源v2及PR2030六文档已实际fetch/read/cherry-pick；六blob与PM的4e4cd004同一版本，原件在本树 `.local/node-reboot/preflight/deployment-a88-acquisition.json`，已正式回执。此段只记录Worker实证，不代写PM验收。

正常System明确Node及影响确认、bodyless202九字段Task、同库唯一Dispatcher与一次原认证SSH标准reboot、固定期限只读恢复/同一新boot完整C25-F01、原Tasks/SSE和同DB-key重开均已接入。原provider仅修准确systemctl展示末行；其余固定命令、完整service rows与严格解析保持。缺admission/重复handler不发SSH也不写掉已存退出/观察；旧queued/running本kind只分类unknown，不能恢复授权或重放。命令后pool精确失效，即使socket close报错仍按原trust重新只读观察；没有Core时不承诺配置或限制业务ready。

首真实接线checkpoint1277使用另存b2正常binary（SHA256 `3509faa2a1c1a3c9071b711e1d0c8b042548f33d966fd0eda2d72fc6d0b18ddd`），原Task `0070124f7917d727bef4a109b137c64c`、Node `worker13-2026-reboot-cedar-A`：标准命令一次、真实exit0，84.2029秒后boot由 `999018e3-7a70-48a5-8f22-49603e8aa283` 变为 `d0814f8e-4047-4492-a365-487cd054a9ce`，同kernel `6.12.111+deb13-cloud-amd64`，新boot包围的完整OS/version/arch/packages/services、rebooted/100。原新Debian13磁盘经BIOS/GRUB/发行版initramfs，QEMU未使用固定kernel启动；实际argv、串口、boot/菜单/hash与原POST/Task/events在本树 `.local/node-reboot/worker-run1/`。未用sshd/container restart或写boot_id代替真实重启。

b0原Task在prepare失败且零reboot；b1确有command exit0，但旧socket close中止观察，原failed/unknown、after null保留，不能称300秒unknown或成功。全部b0/b1/b2 binary、原HEAD+diff/new-files/hash及编译/fixture/浏览器失败原件保持。固定91d7ee34源在build前另存source.tar，新b3正常executable/embedded SPA SHA256 `a4b320a271389da6f3857b7aa74bc4006999382839944536a3b7ecf1038081d0`；实际同DB-key新process/新browser零POST回看b2原Task，b3没有再发OS reboot。browser早期apt/install已成功终态，资源变更时显式停止下一default/reboot，原关闭失败保存，不冒完整真实UI准备/重启通过。

canonical Node state.db按原migration准备6表非空declared身份/配置/账本/限制fixture；完整schema、每列行/BLOB、`/etc/xui`与持久文件内容/权限、SSH host-key hash前后比较通过，标准boots记录推进另列。中心原snapshot Repository补齐缺失offline历史后才建立17表全非空正式before；完整schema/各列行/BLOB比较通过，不追认早期空表。六个明确declared queued/running/exit null/0/7旧Task在同key重开后仅分类unknown，原事实与其它表/终态Task保留；这些退出来源是fixture，不冒实际命令退出。b3回看及停止后17表不变，原九字段/完整payload和七条日志SQL=GET=SSE=DOM直接比较通过，见 `controller4/sql-get-sse-dom-b3.json`；真实GRUB next/prev/default及标准boot变化与运行kernel分开。

可运行入口为本树 `.local/node-reboot/README.md`、`manifest.json` 与冻结 `materials-versions/m3-delivery/`。参数化磁盘/预下载image、正常Controller/SPA启动、原Tasks/browser、显式hosts/分侧private_key或resource_file密码、canonical Node/中心全量只读比较、原Task SQL/SSE/DOM比较、同key进程控制和精准停止工具齐备。标准block shutdown inhibitor和ExecStop sleep350/TimeoutStopSec400仅prepare/inspect/stop，从不代发reboot或替换systemctl/SSH；user VM仍PM唯一操作者，Worker未连接/操作，停止新增同类VM。PM预冻结v1/v2输入保持，installed-only准确target_package/default UI材料可直接亲跑；真实用户Debian12的52、新UI操作、拒绝和300秒unknown由PM独立记录，不预写PASS。本地中心仅development/test，最终Docker/内外网/物理VM部署目标不冒本题已验。

受影响5 Go包、必要SystemPage/REST合同、TypeScript与正常production build通过，原日志在 `.local/node-reboot/preflight/`。focused实际覆盖同kernel新boot；缺exit新boot保null而可确认、同旧boot进度0；新boot再次变化不得取跨boot完整信息；已知非0不得外部newboot洗成功；prepare/日志失败不发命令；重复/无admission零再SSH且保原事实；命令后日志与最终落盘失败保原cause，不用成功遮盖。既有同文测试复用；没有把失败Go LSP当语义证明。

收口前本人opt-in fixture自然PASS，所有自身Controller/浏览器/QEMU相关PID已不存在，原11个Task为5 success/6 failed、无在途业务写入；仅精准停止本人本题资源，保留两盘、DB/key/config、串口/Task/失败/binary/source/hash及材料版本。实际收据见 `.local/node-reboot/worker-run1/final-runtime-state.json` 与 `controller4/b3-safe-stop/`、`vm/{a,b}/safe-stop/`；不停止或销毁用户/PM资源。281paused/279accepted、旧accepted Roles/root/DB-key/outbox、shared.local、c002/PM17 refs/old-stack/其它树及旧Serena/#2024早期binary限制保持，不重hash旧40GB。完整Worker成果正式delivered后自然final；PM独立验收、集成/merge和Role归档归PM。

## PM 独立验收与收口

2026-10-12，PM本人审固定diff、原Task/SSH/provider与实际可运行材料后，使用独立输入v2在用户VM完成正常executable/embedded SPA亲验。派工前v1及其官方image/50包下载、SHA与原新盘保持原件；v2在任何用户VM产品操作前冻结，准确52目标取该VM真实已安装包及完整菜单ID，不追认v2为派工前输入。NodeA为 `pm13-2026-reboot-user-vm22-A`、NodeB为只读比较的 `pm13-2026-reboot-juniper-B`，新中心DB/key在 `.local/node-reboot/pm/run2-user-vm/`。PM是用户VM唯一操作者，Worker未连接或操作；未新增同类VM。

| 实际正常System入口与原Task | 真实结果与证明边界 |
| --- | --- |
| installed/default准备 `e192eb29040874b38c082b0b20ddda14` | 原已验default入口选真实完整52菜单ID，单POST202后有效回读默认52；此时仍运行53、boot_id不变。只变化具名default drop-in和grub.cfg，不宣称设置即运行。 |
| 显式reboot `5706626a60ae8e0fcf28e911b08eeb76` | 取消及Node A→B→A过期确认零POST；双点击仅一次bodyless原202 queued九字段Task，随后关闭页面，后台正常执行。17.625秒，真实exit0/accepted，boot `4b82a919-422f-4043-aa79-72478a544d5c` → `ab0342f1-6610-4f1a-9492-64c347ea7157`，实际 `6.1.0-52-amd64`，同一新boot包围的原完整SystemInfo为Debian12、308包/85服务，与独立原5命令逐项一致；succeeded/rebooted/100。 |
| 标准shutdown block inhibitor `62893f84b4d8cd54b91ca8f186643d46` | 原 `systemd-inhibit --what=shutdown --mode=block` 已只读核存在，产品单标准命令真实exit1，1.492秒 failed/failed/0、after null、原stderr保持；旧boot未变，没有force、替代命令或恢复观察洗成功。 |
| 标准ExecStop sleep350 `ee027b1b35c1cffb6f5467d5d36d44d3` | 单标准命令exit0/accepted，300秒内只观察旧boot，301.472秒返回failed/unknown/0及 `reboot.recovery_unconfirmed`，旧after/不完整SystemInfo保持。真实关机服务13:43:29Z开始、13:49:19Z结束；后来只读观察新boot `ca7561ae-0470-4d4b-9d9b-1b66f43d3c2c`/同52，原Task及全部日志完全不改、不重放。第一次只读SSH timeout原件保留，第二次只读成功。 |

四个原Task的九字段和完整日志逐项SQL=GET=SSE=DOM。正常结束原p0进程后，以同DB/key启动p1新Controller与四个fresh browser回看上述记录：全部零POST、字段/payload/logs保持。六个明确declared queued/running旧reboot Task覆盖exit null/0/7及旧before/after，由原StartController仅分类failed/unknown/process_interrupted，保原命令及退出/观察，不从payload重建授权；这些fixture退出不冒真实SSH证据。完整17表schema、每列行及BLOB比较，仅准确Task/log与该六旧Task分类变化，其余中心Draft/身份/绑定/credential/SSH信任、两层账本/限制保持。Node原canonical6表非空declared状态及身份/配置/SSH host keys、内核/initrd/GRUB输入在reboot前后保持，真实标准boot记录另列；B全程boot不变。这里验证OS/kernel与完整SystemInfo及持久状态保全，没有Core，不宣称配置应用、Core服务或额度业务ready。

PM实际首跑p0-integrated-b2 SHA256 `3509faa2a1c1a3c9071b711e1d0c8b042548f33d966fd0eda2d72fc6d0b18ddd`、源码tar/patch/new-files在后续build前另存；固定产品来自Worker `293906cd71536dbb677bd4307eabca28c8fb0455`，PM实际集成 `b2cf31adc3ac17766519e085dce5d2aa04481de5`。fixture `d31363db` 集成为 `254205ab64065253ecc524d79bdbfdbd9046fe6b`；PM该固定源码正常production build为p1，SHA256 `b0d9821b35f262f7e06b316ae84716d26aff609c9d3d2dbe5b5f0fe456b02c88`，源码tar SHA256 `646906d696b3f130a7447b7627e94f837a24ecfae43864d7266db2f0abfc7408`。两binary嵌入的Go VCS metadata分别显示旧base及a88ec4d0/modifiedfalse，不能当本题clean HEAD归属；实际assigned packageDir、固定源码原件与runtime blob逐项同文另证，p1没有另发OS reboot。必要边界测试 `91d7ee34` 集成 `f8eb59b9e4e33cd2e06c53546267d8c333c5e687`，Worker最终交付段 `9d4a69d1` 集成 `0bbee32e97bca23c401fba2ffdbdbe4cf1e04493`。

受影响5 Go包、fixture和必要reboot事实/反馈/持久失败cause、SystemPage/REST合同、TypeScript及正常production build通过；reuse有效原测试，不扩大旧accepted矩阵。并行Web检查的Vite端口提示、首次空snapshot失败、早期Go LSP及原编译/browser失败保持各自原件；REST顺序重跑通过。原锁定依赖build的audit/chunk提示仅记录，不扩依赖变更。

原UI默认/next/prev与实际运行kernel分别显示；用户VM实际grubenv无next/prev覆盖，本次由既有BIOS/GRUB/发行版initramfs正常引导52，不能推出其它EFI/架构或一次性覆盖矩阵。官方Reference、输入、正常启动argv/串口、真实POST/Task/events/DOM与完整状态比较入口为 `.local/node-reboot/pm/independent-verification.md`、`run2-user-vm/pm-normal-reboot-proof.json`、`pm-delay-unknown-tail-proof.json`、`sql-get-sse-dom-p1-{default,success,refusal,unknown}.json`、`controller-restart-preservation.json`、`six-interrupted-task-classification.json` 和 `controller-final-preservation.json`。

Worker正式delivered1298后已自然completed/error=null、queue0；PM已亲读/审工具、版本与原件，核71项交付文件hash及失败原件、自身PID均停止、clean detached最终 `9d4a69d1267237f06612dfd321517d06080d1066`。PR2030六文档的Worker实际取得/集成为 `bbf6362d8265d050a4136709766853118364fcbf`，本题v2边界为 `11bb04a8bd7c847755eaead0b18f4b0bfee792cd`；PM实核六blob与merged a88ec4d0及PM4e4cd004同文，回执已沿原链处理。PM所有本题Controller/browser/新题QEMU已按各自精准停止入口停止，DB/key/磁盘/串口/全部版本与失败保持；用户VM正常运行新52，inhibitor和延迟unit不enabled且inactive。必要Worker材料在回收工作树前保存至 `/work/xui/.local/pm13-node-reboot-2026/worker/` 并按全部文件/hash/权限验证；原目录映射与验收材料取同目录保全收据。

本地中心只为当前开发测试。最终Docker/内外网访问与直接Linux物理机/VM部署合同按PR2030保持，Docker交付/部署验证仍未完成，不混入本能力。281paused/279accepted、指定资源、两个accepted旧outbox、旧Serena和#2024早期PMbinary缺失界限保持，不执行/修改旧root/DB-key或重hash旧40GB。产品同PR current/catalog收口、精确PR head/merge、Issue关闭、Worker close归档及Git/材料结果只引用原[#2026](https://github.com/wcyws/xui/issues/2026)终包和消息箱；未预写merge/accepted。
