# 已安装内核的 GRUB 默认启动项 — #2024

## 目标、正式关系与版本

正常 `/system` 明确选择持久 Node，从该 Node 的真实已安装内核和当前有效 GRUB 菜单选中准确启动项，确认影响后执行既定默认 POST；原 HTTP202/Task/唯一 Dispatcher/共享认证 SSH 实际设置并回读，原 Tasks 与 System 显式刷新、同 DB/key 新 Controller/browser 回看真实事实。持久默认改变不表示已重启、已运行该内核或固件一定使用该配置。

唯一高层授权为 [#2024](https://github.com/wcyws/xui/issues/2024) 与 `/work/xui/.local/supervisor-kernel-default-20261012/assignment.md`（相同原字节 SHA256 `d827bd084907ef8c2ba3ff5edce1981d5ed917cf2024a7546ecf9d10f08033ea`）；领域 [#1076](https://github.com/wcyws/xui/issues/1076)、Supervisor [#1403](https://github.com/wcyws/xui/issues/1403)，关联 PM00 [#17](https://github.com/wcyws/xui/issues/17)、PM16 [#5](https://github.com/wcyws/xui/issues/5)。唯一 integrating `PM13-2024` 直属稳定 `SUPERVISOR`，assigned `/work/xui/.worktrees/pm13-kernel-default-2024`，唯一产品分支 `codex/pm13-kernel-default-2024`，原基线 `0132ef6e16a3a4bff4bd8161c76c853ec422c27d`。

冻结 v1，2026-10-12，提交 `54e5fdfdd1fbe2657014e9ce68c553d4b7ef6619`。唯一正式 `WORKER-PM13-2024` 直属 PM13-2024，assigned `/work/xui/.worktrees/worker-pm13-kernel-default-2024`，detached 于冻结提交；原thread `01a12f3b-a3ca-7360-9d11-6c102aa12ae6`、首turn `01a12f3b-a4ad-7903-9a17-176c3b20af30` 已核真实非空/持久化/native active/error=null，cwd全分页仅本人且nextCursor=null。请求/创建/实际取版回执在PM `.local/kernel-default/{worker-request.json,worker-created.json,worker-runtime-receipt.json}`与原Issue。初始 `gpt-6.1-sol/max`：准确解析标准菜单、有效默认与保全关系，以及真实文件系统上的标准 GRUB/正常 SPA 材料共同实现存在判断与实现难点，使用 Worker 允许的 max。实际never/full、自有capi，无辅助agent、不默认Reviewer。

唯一启动链 [README](../../../README.md) → USER_REQUIREMENTS → 完整 [DELIVERY](../../../core/DELIVERY.md) → Worker route 本文件。按动作读 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md) 的连接/通信/创建/正常收口，Git 与取版只取 [GITHUB](../../../core/GITHUB.md)。本人首核真实 thread/非空 turn/model/effort/权限、assigned/HEAD、自有 HOME/CODEX_HOME/auth/config/gh owner-mode/socket/sudo（不输出秘密），持久 global/cwd archived 与未 archived 全分页，向直属 PM report status。首个真实集成 checkpoint；完整 delivered 后立即自然 final，不等待 PM 验收、不自归档。普通技术按本合同和实际 Reference 自主择优；关键业务/越权路径/业务删除沿 Worker→PM→Supervisor 给证据和最小方案。

共享工具 `/work/xui/tools/role-mailbox/role-mailbox`，唯一运行 DB `/work/xui/.local/role-mailbox/state.sqlite3`。PM 唯一管理 Worker、亲验、返修、合并、文档与 Git/材料收口；Supervisor 不管理 Worker。合同/首次 scope checkpoint 完成后继续，不等阶段审批。

## 已读来源与实际链路

PM 已按唯一链读取 PRODUCT 产品定义/P0/Task、ARCHITECTURE 总体/依赖/Controller 资源、STATUS 本题缺口、PM13/current、WORKFLOW/GITHUB/ZCODE 本 PM 章节；按 catalog 正常 CSV（含 BOM）核 MD 同文，完整取 C25-F06/C29-F13/C02-F01 与实际 C00、C06、C01、C05 provider，API default 及 N11-F05 独立边界。已读 kernel list/install/apt service、HTTP/common、TaskCreator/registry/runner/Dispatcher/Feedback、TaskRepo、共享 SSH Run/RunStream、Controller/StartController 与 ApiClient/hooks/SystemPage。已 accepted [#2020](apt-update.md)、[#2022](kernel-install.md)、[#2018](../../PM00/workers/task-feedback.md) 和原 System 只读交付按版本只读复用，不重开旧 Role/实验。

读取链：C29-F13 → C02-F01 附属 bodyless/queryless `GET /api/v1/nodes/{id}/system/kernel/default` → C25-F06 只读方法 → 原 C01-F07 持久 Node、C05-F04 共享 SSH 固定读取。GET 只读，不生成配置、不写 env/Task/缓存、不运行安装命令。

执行链：C29-F13 → C02-F01 附属 `POST /api/v1/nodes/{id}/system/kernel/default` → C25-F06 `SetDefaultKernel` → 原 C06-F01/TaskCreator、C06-F02 单 Dispatcher admission/registry → 原 RunTask → 本域一次性内存授权 → C05-F04 执行准备/回读与 C05-F05 实际修改输出 → 原 C06-F04/F05、C01-F29/F30/F34 同 Task payload/phase/日志 → 原 Task GET/events/Tasks。C00-F04 只在同 DB/SSH/registry/runner/Dispatcher 构造接线并注册本 kind；C00-F05 在 Dispatcher Start 前恢复分类，构造注入不造业务调用边。Task 九字段、`success`→HTTP `succeeded`、日志读侧与原关闭资源顺序不改；不新增 DB/schema/migration/Task executor。

## 支持来源、准确默认与最小设置方案

支持真实 Debian 12/13、已配置 `/boot/grub/grub.cfg` 与标准 grub2 `00_header`/`10_linux` 菜单、发行版 `grub-mkconfig`/`update-grub`/`grub-editenv`/`grub-script-check`。普通主配置和 `/etc/default/grub.d/*.cfg`、默认 numeric/title/ID 或 `saved`、标准 submenu 与禁用 submenu 均须按实际行为处理，不能只为测试支持 saved 空环境。普通单根或独立 `/boot` 的 literal image 路径按实际来源关联；不把 `/boot` 路径假定成 GRUB 路径。不保证任意 GRUB 脚本、动态/条件自定义菜单、额外 default 重写、CMOS button 分支、重定向到其它配置或无法唯一解析的布局；真实不支持/不确定须显示明确原因且不可提交，不能默选首行或伪造菜单。

实际 installed 来自固定 dpkg-query 的 Package/Version/Architecture/db:Status-Status，仅具体 numeric-ABI signed `linux-image-…-amd64/arm64`、native 架构且 status=installed；从该包实际 image 文件和当前菜单 `linux` 命令关联独立 `release`。包版本、release、当前 `uname`、GRUB ID 是不同字段/事实。可选择的是当前 `10_linux` 中唯一且稳定、非 recovery 的版本 normal entry，准确 full ID path（含 submenu ID）；顶部 simple entry 可用于当前默认观察，但不当作锁定具体版本的持久选择。保 recovery/其它菜单；不得用包名拼出从未读到的 ID。

当前持久默认从实际生成 `00_header` 的默认分支和真实 grubenv 解析；numeric/title/ID 按 grub2 实际菜单层级取值。saved 用实际 saved_entry，而非只读值就断言有效；无法对应准确 entry 显示未知/原因。`next_entry` 的下一次覆盖与 `prev_saved_entry` 的恢复关系单独显示，不混成新持久默认。现存 env 字节及 saved/next/prev/其它变量完整保留；固定默认后 saved/history 值仍保留，但不再决定持久默认。`GRUB_SAVEDEFAULT` 原设置及生成的 savedefault 行不改，确认须说明固定选择取代“记住上次选择”作为默认来源。

采用最短可保 env 的发行版持久机制：产品唯一 `/etc/default/grub.d/zz-xui-kernel-default.cfg` 内容为具名 XUI 标识与一个准确 quoted `GRUB_DEFAULT` full ID assignment，权限0644；只创建/更新这一个 default drop-in，必要时创建标准 drop-in 目录。已有非本产品格式同名文件或按 `LC_ALL=C` 源顺序位于其后的 drop-in 是明确冲突，不覆盖用户内容/不随意改名绕过。原主配置、其它 drop-in/生成器/菜单/内核/启动参数保持。

Task 在修改前重新读取当前状态，精确匹配前端确认 snapshot 和选择；无匹配拒绝执行，不换新目标。先用标准 `LC_ALL=C grub-mkconfig` 无 `-o` 生成一次只供私有准备解析的真实预览，真实 exit0、目标仍有效且所有非 `00_header` 菜单生成内容与当前菜单保持才继续；不向公开日志输出整份配置。标准 `10_linux` 随旧式标题 default 生成的、已按两版本源码验证的标题兼容重写行，在切换准确 full ID 后可正常消失；只排除这些准确语法行比较，其它菜单项、命令和参数必须保持，不据此放开任意 default 重写。必要末次读取防止准备期间来源换代。写唯一 drop-in 后一次固定 `LC_ALL=C update-grub`，标准工具生成真实 `/boot/grub/grub.cfg`。所有用户值只取当前服务候选并引用成单个受约束参数/字面量，无 shell/路径/URL/命令输入。

完成后必须固定读取 actual config/menu/env/installed，与当前 menu 的实际持久 default 解析结果核对所选 full ID/包/release；核其它菜单、启动参数与 env 保持。标准工具 exit0 只是一项退出事实，不是设置完成。持久 default 匹配而 next_entry 仍指其它项时报告“持久默认已设置、现有下一次覆盖仍优先”，不声称下一次实际运行一定为目标。读取/生成期间真实变化、部分写入、非0、断连或回读失败如实保存，不自动回滚/repair/retry。具体固定读命令、解析分工和 Go 接口由 Worker 在上述真实支持与边界内最小实现。

## Wire、Task 与反馈

GET common envelope 的 `data` 固定为 `KernelDefaultState`：`node_id`、`status=ready|unsupported`、`reason`（可选安全 code）、`snapshot`（ready 时非空 SHA256，不支持时 null）、`installed`、`entries`、`default`（可解析观察或 null）、`next_entry`（可解析观察或 null）、`prev_saved_entry`（原 selector 或 null）、`save_default`、`observed_at`。installed 每行保 `name/version/architecture/status/release`；entries 每行保 full `entry_id`、完整 `title`、`release`、`package={name,version,architecture}`。default/next_entry 观察为 `{selector,entry_id,title,release,mode}`，mode 仅实际 `fixed|saved|once`；不能解析时明确 reason/unsupported。可选项和 current default 可以分别显示，不能把空列表冒作默认已设置。真实 Node 缺404、依赖503/实际读取失败按原 common 保 cause；目标未配 GRUB/已知支持外环境为200 unsupported，前端显示原因。具体源码布局若反证以上机械 DTO，先给 PM 小范围事实修订，不自扩产品。

snapshot 由该次实际 installed/menu/env/有效配置输入的确定字节指纹组成，仅用于确认过期判定，不是持久成功缓存/执行授权；GET 每次原 SSH 真实读取。用户 POST JSON 恰为两个 required 非 null string：`{"entry_id":"实际返回的 full ID","snapshot":"该次确认 SHA256"}`。路径 Node ID 精确，禁止 TrimSpace/代换；未知键/缺项/null/类型/重复或尾随 JSON 沿原错误拒绝。领域约束与当前候选完全匹配，原 Task 返回202 queued且 Node/kind 匹配，未知 POST 不自动 retry。

新 kind/source 唯一 `node.kernel.default`。接受前核输入、依赖与原 Node；Task 保存不可变选择和 snapshot，Dispatcher admission 内登记一次性私有执行授权。执行只用 process context/原 Node，不能从持久 payload 重建命令或授权。payload 最小保存 `node_id`、`selection={entry_id,snapshot}`、`outcome=queued|set|failed|unknown`、`stage`、`exit_code`（该次明确记录的实际修改/生成阶段退出或 null）、`before`、`after`（真实默认状态观察或 null）、`error_code?`；必要真实阶段退出分开记录，不能以后一查询的0覆盖失败退出。已写配置但未确认有效项为 unknown/failed 的真实阶段；只有有效持久默认确认才 outcome=set/progress100。失败/未知不发明中间百分比或事务回滚。

通过原 Feedback 同 SQL 记录 prepare/write/generate/readback/结果安全 system 与实际修改、update-grub stdout/stderr；复用本域既有 UTF-8/URI userinfo 分片处理，不放开任意 source，不复制私有完整配置/错误/凭据。失败 cause 上抛；反馈失败仍尝试保存必要真实结果与最后观察，不能重执行或吞成成功。payload 保存后及最后日志尝试后才由原 runner 写 Task 终态。

旧本 kind queued/running 在原 Dispatcher Start 前按 `RecoverInterrupted` 分类 failed/unknown/process_interrupted，保原 taskID/Node/selection、已有真实 exit/前后观察；无原退出记录保 null。终态保持，旧 payload 不授予新执行权，不重放。原 Task source/sequence/stream/time/GET/events/Tasks 不改语义。

## 正常 System 行为

原 available kernel list/Refresh、apt update 与 kernel install 保持；新增独立已安装/GRUB 状态区，同源明确 Node 后 bodyless GET，未选 Node 零请求。显示 installed 的包版本/架构/release、当前实际默认来源/菜单和下一次/恢复覆盖；选择准确 entry 后确认 Node/包/release/full menu、当前来源和上述固定默认影响，明确无重启/运行保证。确认前零 POST，取消零 Task；未 ready、错误/刷新后不可提交旧选择。设置接受后保原 Node/kind 的 `/tasks?task_id=…`，不把202显示成成功；System 显式刷新真实状态，不从 Task 的旧成功缓存填值。

原 apt/安装/默认 POST 本页局部共用真实 pending，直到实际 POST settle 才释放；来源/Node（含 ABA）、候选列表/选择换代/unmount 隔离迟到结果，不写错对象/确认。刷新原 apt available 列表不能触发设置；本题状态刷新不自动安装、设置或重试。关闭页面只停读取，不取消原后台 Task，不新建全局调度/轮询平台。mock/unavailable/production 同步最小 API，原 Tasks opaque payload/日志页直接消费，无新 rich Task 通道。

## 精确允许实现文件与 PM 单写文档

Worker 只写必要本题文件：

- 新 `internal/controller/systemops/kernel_default.go`、`kernel_default_state.go`、`kernel_default_test.go`、`kernel_default_state_test.go`；如需进一步同域最小分文件先给 PM 具体理由，目录已获授权，不扩其它操作。
- 新 `internal/controller/httpapi/systemops/kernel_default.go`、`kernel_default_test.go`。
- `internal/controller/app/controller.go`、`controller_test.go`、`start_controller.go`、`start_controller_test.go`；`internal/controller/httpapi/router.go`、`router_test.go`；`internal/contracts/task/log.go` 仅新 source，必要新增 `log_test.go`。
- `web/src/api/ApiClient.ts`、`types.ts`、`restApiClient.ts`、`unavailableApiClient.ts`、`mockApiClient.ts`；`web/src/hooks/useApiData.ts`、`web/src/pages/SystemPage.tsx`、`web/src/styles.css`；`web/tests/SystemPage.component.test.mjs`、`restApiClient.contract.test.mjs`。
- 必要新增 `internal/controller/app/kernel_default_production_test.go`、`cmd/xpanel-controller/kernel_default_production_test.go`、`web/src/pages/SystemPage.test.tsx`、`web/src/features/system/` 最小组件；`web/build-production.sh` 只执行。
- 自己 assigned `.local/kernel-default/` 的一次性材料、完整交付 `verification.md` 与 README。Worker 不写 docs/catalog/current 或本合同，不建第二分支/PR，不合并/归档自己。

Task/SSH/store/schema/migration/Node/cmd 其它代码只读；确需新路径沿原链精确补授权后才改。PM 单写 assignment 全部允许的 PM13/PM00/PM16/core/catalog 文档，同一产品 PR 原位修受影响 current/后继边界，保持 #2018/#2020/#2022 原证明。catalog 仅 C00-F04/F05、C02-F01/F02/F03、C25-F06、C29-F13、C06-F01/F02/F04/F05、C01-F07/F28/F29/F30/F31/F34、C05-F04/F05 的实际 name/input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract 及 MD 对应内容；永久 owner/points/其它字段与其它行不动，直接 edges 两端同轮一致，已有 planned 边不重复，不强改未使用 provider。N11-F05/N02 独立 IPC 未实现留真。

不安装/卸载内核或引导器、不改固件/引导安装位置/源/信任、不升级/重启主机/Core/Agent/清旧内核/DD/任意命令。保中心 Draft/Node/凭据/身份/Binding/A-B/账本/applied/旧 Task 和原共享资源。保原279暂停、277accepted、两个 accepted outbox（不重发）、c002/显式锁、PM17六 refs/old-stack.bundle、1498/native-managed/role-probe/shared.local/十历史 heads；#2020三份 Worker Serena 原字节/hash未保全及 #2016 独立缺失继续如实，不用新副本补称恢复。

## Reference 决策

只读 Supervisor 官方 bookworm grub2 `2.06-13+deb12u2` 已下载 set-default/00_header/10_linux/mkconfig 原件与 manifest；PM 补读其相关完整脚本、trixie `2.12-9+deb13u2` 的 00_header/10_linux/mkconfig/mkconfig_lib、两版本 `grub-core/normal/menu.c` 实际 numeric/title/ID 和 submenu 路径机制，以及两个发行版 grub2-common `.deb` 内实际 update-grub（exec grub-mkconfig -o /boot/grub/grub.cfg）。URL/版本/字节/hash在 PM `.local/kernel-default/references/manifest.json` 和原 Supervisor manifest，具体实读/采用取 [REFERENCE_NOTES](../REFERENCE_NOTES.md)。

set-default 最后显式 exit0，要求 saved，清 next/prev；不采用它清无关安排或只写 saved_entry 冒成功。00_header 先 next_entry、再有效默认，prev 另恢复 saved；10_linux 实际稳定版本/device IDs、simple/normal/recovery 与 submenu，mkconfig 实际 shell source 主配置/按序 drop-ins/执行标准生成器。采用当前实际生成菜单和 env 观察、末位产品固定 ID drop-in、标准生成/有效回读、原 Task/SSH；不造通用 GRUB interpreter/新引导安装/事务回滚。未知自定义布局清楚不可用。apt/dpkg、SSH/React 已验接口按版本复用，只读原件，未复制外部源码进产品。

## 必须随交的可运行材料及 PM 独立预期

Worker 同交最短入口/README/外部 JSON/正常 executable 和 embedded SPA/build命令/真实 SSH/浏览器驱动/原件/hash；PM 不另造第二套实验工程，不接受 PASS 为本人证据。官方 Debian rootfs、真实已配置的两份官方具体内核包及 image/initrd、标准 grub2 包和多 entry 菜单，来源/版本/hash/真实 dpkg/file/readback保留。准备属于新隔离环境，产品操作只能正常 System/HTTP→原 Dispatcher/SSH，不旁路调用 setter。

采用隔离 QEMU TCG VM 的真实 ext4/root 与发行版工具，不挂宿主 boot/root/固件、不在宿主设置默认或重启。host 无 KVM/loop/mount namespace，已有 qemu/mkfs.ext4 -d/debugfs 可准备普通 image；Worker 自主完成最短可运行 VM 材料，不建设全启动兼容平台。可用新 official rootfs/已验官方包源码的只读副本，不能运行/修改旧安装 root/DB/key/Role。VM 可直接加载其已安装官方内核以提供真实挂载文件系统和标准 grub-probe；证明默认配置无须 reboot 到目标，准确披露该启动方式。

Worker Debian13 trixie 使用两个真实官方包 `linux-image-6.12.107+deb13-cloud-amd64`/`6.12.107-1` 与 `linux-image-6.12.94+deb13-cloud-amd64`/`6.12.94-1`，amd64，默认从前者改到后者；若官方当前不可得先给 PM 固定来源证据和最小等价材料选择。正常 saved 模式与 submenu、真实 next/prev 保全至少在 Worker 真实或必要 focused 标准样本证明；不得只做新空 env。其 Node IDs/UUID/DB/key/根与 PM 区别。

PM 派工前独立声明 `.local/kernel-default/pm/acceptance-input.json`：新 Debian12 Bookworm 两个独立 Node `pm13-2024-grub-orchid-A` / `pm13-2024-grub-cobalt-B`，真实已安装 `linux-image-6.1.0-50-cloud-amd64`/`6.1.176-1` 与目标 `linux-image-6.1.0-47-cloud-amd64`/`6.1.170-3`，amd64。A 普通 GRUB_DEFAULT=0 初始实际 simple entry 指 release50，目标准确 submenu version normal entry47；A root UUID `4d2460df-013d-46ef-8450-207e20241012`，预期 full ID 为 `gnulinux-advanced-4d2460df-013d-46ef-8450-207e20241012>gnulinux-6.1.0-47-cloud-amd64-advanced-4d2460df-013d-46ef-8450-207e20241012`（标准源与实际菜单仍须独立核）。目标官方 `.deb` 26429640 bytes/SHA256 `139e51253b0d93db1ba3eb87707f76f3c5a7d83a50a5e5aacbda010ad21bd73a`；其中真实 image 14145472 bytes/SHA256 `039bbfec6cae08dea0e6763b31b3880e620bf351ff13d2f2966b1ebf99f0d375`。已验50包/image只读取新副本并核 hash，不复用旧执行根。

本人独立亲跑自己的新 DB/key、上述 Node/包/UUID/预期：正常 System 选择/取消零POST/最终确认→原202queued Task→认证 SSH 标准预览/设置/生成/有效回读→原 Task/真实双流/System 显式刷新。A 初始 next_entry 指原50、prev_saved_entry 保原安排，完成时原 env字节/下一次优先关系、非header菜单/参数及两个 image保持；持久default47且不冒运行47。B新root UUID `9c2d405f-c514-46ef-9054-207e20241012`，候选确认后在 VM 内将同一 drop-in目录 bind/remount只读，真实写入失败、非0/原状态保持（不替换 grub 成功脚本）；A不能错写B。

停止正常 Controller 后同 DB/key 新进程、新 browser 按原 Task ID 回看相同 SQL/SSE/DOM/log与新 GET 的实际默认，旧本 kind queued/running分类 unknown不重放、已 recorded真实事实保留。中心完整 schema/表/行/BLOB对照只本题 Task/task_logs发生预期变化，独立身份/Draft/applied/A-B/ledger/原Task不改，正常polling真实背景来源分清不隐藏。

必要 focused Go/Web/REST/typecheck/正常 build及关键链通过即可；针对 stale selection、非0/无exit/回读未确认、反馈失败及旧任务不重放作最小有意义证明，不复制所有历史失败矩阵。Worker 交付固定 commits、实际脚本/前提/退出与清理、早期失败原件和准确限制。PM 完整审 fixed diff/provider/材料/断言，再本人运行上述独立输入，完成授权同PR current/catalog与产品合并。唯一 Worker 最新 delivered/非async自然final/completed-error=null/无在途/空queue才正常 close/archive；必要原件先成功保存并全项 hash 验证再回收其干净 Git工作树。PM工作树留给Supervisor；全目标完成才 PM delivered并立即自然final，未完安全交回按decision/原子链，不假完成。

## Worker 交付与 PM 验收

尚未交付。实际固定产品提交、可运行材料、Worker自然交付与PM独立验收/merge/生命周期事实由PM按原Issue和消息箱更新本节，不提前写成功。
