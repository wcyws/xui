# 明确选择的节点组件清理 — #2046

## 结果、责任与版本

冻结 v1.1，2026-10-13；Supervisor `sup-2046-freeze-owning-package-service-01` 纠偏同组件 stop→remove 的阶段事实，范围和材料规模不变。正常 System 明确一个持久 Node，以及准确服务/软件包；只读准备实际状态和影响，用户最终确认后，经原 planned `POST /api/v1/nodes/{id}/system/services/remove`、同 SQLite Task/单 Dispatcher/共享认证 SSH 执行 stop/remove。原 Tasks 保存实际前后、阶段、退出和 failed/partial/unknown。同 DB-key 新 Controller/browser 仅回看，不恢复授权或重放。

Integrating `PM13-2046` 直属 `SUPERVISOR`，能力 [#2046](https://github.com/wcyws/xui/issues/2046)，tracking [#1076](https://github.com/wcyws/xui/issues/1076)。唯一合同授权 `/work/xui/.local/supervisor-provider-cleanup-20261013/assignment.md`；PM assigned `/work/xui/.worktrees/pm13-provider-cleanup-2046`，唯一分支 `codex/pm13-provider-cleanup-2046`，基线 `29b95bf7ed024ed912d087164d765a4164d0251e`。[2026-10-14 用户故障换任原文与本任周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6158622321)授权失败旧 Role 无需恢复旧 turn，由新 Role 续原 #2046。当前 PM thread `01a137f6-915b-7f72-ba25-8a34d9d00fce`，上级稳定 `SUPERVISOR` 绑定 `01a137f2-eae4-7fa1-89ba-ae7dcf3868f4`；配置沿已核 `gpt-6.1-sol/max`、never/full、自有 capi 环境。实际 ready、唯一 create result、finish-handoff、精确归档读回取 `/work/xui/.local/supervisor-provider-cleanup-20261013/recovery-20261014/`。原 PM `01a1358c-a7fb-7810-a47e-0dfd118353d7` 的 failed/invalid_encrypted_content 与原 `/work/xui/.local/pm13-provider-cleanup-2046/startup-verification.json` 保留，不改写为 completed。

唯一正式 Worker 标识 `WORKER-PM13-2046`，直属本 PM；assigned `/work/xui/.worktrees/worker-pm13-provider-cleanup-2046` 使用原 detached 成果，不建第二产品分支/PR。当前 thread `01a13814-8bf8-7012-97f1-e6c2d8bb8142`，配置沿旧任最新已核 `gpt-6.1-sol/max`、never/full、自有 capi；原 Worker `01a135ae-32bf-7ce3-a237-9a3e96d0d769` 真实 failed 与成果、失败运行原件均保留。唯一 `worker-successor-result.json`、本人 ready、finish-handoff 和原 Worker 精确归档读回在同一 recovery 目录；不要求失败旧模型补交接。无辅助 agent 授权，不创建辅助会话，不恢复旧 accepted Role。

消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，统一 `/work/xui/tools/role-mailbox/role-mailbox`；本人/上级 `WORKER-PM13-2046` / `PM13-2046`。从 assigned [docs/README](../../../README.md) 唯一链启动，本文件是 Worker route；职责/模型/周期取 [DELIVERY](../../../core/DELIVERY.md)，通信取 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。首次实际核验后 status，首次真实集成 checkpoint；完成本人实现、材料和资源退出后 delivered 并立即自然 final。只有 PM 管理/独立验收/返修/产品合并和 Worker 收口。本周期只此完整能力，无获准债。

## 产品和真实依赖

核心 `C25-F09 RemoveProviderBloat`，准备读侧为同 Function 附属；原 `C02-F01` 领域 adapter、`C29-F13 SystemPage`。完整适用 [PRODUCT](../../../core/PRODUCT.md) 产品定义、Controller 运行/P0、中心保存与节点应用、两层流量/清零、Task；[ARCHITECTURE](../../../core/ARCHITECTURE.md) 总体/Controller process、共享内核/垂直领域/依赖方向。Task 完整 wire/反馈/日志和 SSE/页面取 [PM00 Task-feedback](../../PM00/workers/task-feedback.md#持久日志与生产写入合同) 及紧接的 SSE 章节；旧 #2018 Session/手动交接不适用于本题。

原 PM 冻结时已实读 `apt_update.go`、`custom_command.go/output`、`network_tuning.go`、`system_upgrade.go`、真实 Node/TaskCreator/Feedback/runner/registry/Dispatcher、SSH Run/RunStream、HTTP adapter/router、BuildController/StartController、SystemPage/hooks/ApiClient 和既有正常生产材料。构造只注入/注册；Start 原顺序分类旧 queued/running 后一次 Dispatcher.Start，退出取消排空、解绑后关共享 SSH，caller 关 DB。无新 DB/迁移/依赖/队列/执行平台/Node IPC。

真实链：System 准备 GET → 原 NodeRepo.Get/共享认证 SSH 只读观察与 APT simulation → 显示完整确认 → 原 remove POST → TaskCreator/Create/Enqueue → 原 registry/RunTask → 本进程不可变 admission 只消费一次 → 共享 Run/RunStream stop/remove/after → 原 Feedback/TaskRepo payload/log → 原 GET/events/Tasks。原七操作和 Tasks 按未改版本复用，不重做旧全矩阵。

## 有限输入、准备与最终确认

用户手工逐行输入完整 `.service` 单元名，以及准确 `package:architecture`，不自动发现/推荐/全选厂商组件。服务和包可以独立选择；每类最多 16 项，合计至少一项，重复拒绝。服务仅 ASCII `A-Za-z0-9_.@-`、完整 `.service`、明确实例，拒绝 glob/路径/转义/空模板；实际 `systemctl show Id` 必须等于输入，不将 alias 自动换成另一目标。包取 Debian 精确名称和已装 Architecture，必须逐一匹配 dpkg 的 name/architecture，拒绝版本表达式、安装 +/- 修饰、glob/路径/附加命令。原 opaque Node ID 不 trim/猜测。

附属只读 `GET /api/v1/nodes/{id}/system/services/remove?service=<exact>&package=<name:arch>`，重复 query key 表示列表，只接受这两个 key；无 body、无 Task/配置/执行授权，Cancel 零 POST。仅支持 Debian ID=debian/VERSION_ID=12 或 13、systemd/APT/dpkg 实际可读取的前提，其他实际环境返回 unsupported；读取错误保持原错误，不能空列表冒 ready。服务/包仅观察明确目标与判断实际影响所需的依赖，不形成可供自动选择的组件目录。

准备 DTO：

```ts
type CleanupSelection = { services: string[]; packages: { name: string; architecture: string }[] };
type CleanupService = { id: string; load_state: string | null; active_state: string | null; sub_state: string | null; main_pid: number | null; result: string | null; unit_file_state: string | null; fragment_path: string | null; unit_file_exists: boolean | null; provided_by: CleanupPackage | null; stop_targets: string[] };
type CleanupPackage = { name: string; architecture: string; version: string; status: string };
type CleanupAction = { action: 'remove' | 'install' | 'configure'; name: string; architecture: string; version: string };
type CleanupObservation = { observed_at: string; source: 'systemctl/dpkg-query'; complete: boolean; services: CleanupService[]; packages: CleanupPackage[] };
type CleanupPlan = { node_id: string; selection: CleanupSelection; status: 'ready' | 'blocked' | 'unsupported'; reasons: string[]; before: CleanupObservation | null; apt_actions: CleanupAction[]; snapshot: string | null };
```

实际缺字段保 null，不把空字符串或缺字段冒有效状态。准备阶段真实缺退出/必需字段时不造 complete。服务 `provided_by` 仅来自真实 dpkg 文件归属与所选包的精确身份，不凭名称或输入推断；保存该关联及 unit 文件存在事实供卸载后解释。`snapshot` 为确定性 SHA256，绑定准确 Node、选择、服务状态/影响及包版本/身份/求解动作，排除采集时间；不是成功 cache/持久执行许可。blocked 显示实际多出的包/单元和原因，用户可自行修订明确输入后重新准备。本题只接“全部实际删除包都是用户明确选择的 installed 包，且没有 install/configure”，不建立一般包管理器；APT 求解额外删除时保完整实际计划，不能隐藏、自动加入或只展示用户输入。prepare 使用真实 dpkg 完整必要状态和 `LC_ALL=C apt-get -s -q=1 -y ... remove -- <exact name:arch>`；simulation 不锁定系统，仅证明当时计划。

POST 恰三个 required 非 null 字段 `{services: string[], packages: {name: string, architecture: string}[], snapshot: string}`，严格结构/重复/字段/type/边界拒绝走原 invalid400，missing Node404、unavailable503、其他原 common 安全错误。成功原 no-store/envelope 202，原 queued 九字段 Task，`kind="node.provider.cleanup"` 且准确 node_id；202 只接受，不冒完成。

确认完整显示 Node alias/id/host:port、每项 stop/remove、实际前态、APT 每个具体删除包/版本/架构、已知服务传播影响、已保存 SSH 账号实际权限（可能需要 root；不自动 sudo），stop 不禁自启、remove 保配置、标准 unit/maintainer/hooks 可能产生服务动作及部分/未知结果。禁止附带 disable/mask/purge/autoremove/upgrade/reboot、自动 rollback/retry。stop 不能保证不被 socket/timer/其它外部管理再次启动；remove 不保证任意包脚本之外无副作用，不以 OS 状态冒 Core/config/limit ready。

八操作共用原 pending ref 至实际 POST settle，准备读取有独立 reading 状态。source/Node 包括 ABA、Node-list/Refresh、服务或包输入改后改回、重新准备、Cancel/unmount及其它操作选择/确认立即失效本題旧 plan/review/迟到响应；不能从旧 GET 结果恢复 Confirm。旧 Task 保原 Node/kind。关页仅终止读侧，后台继续；不自动重发。

## 管理保全、实际执行与结果

XUI/Xray/xnode/xpanel/x-ui、SSH、核心运行/包管理、network/boot 和身份/配置/额度账本不是清理对象。拒绝对应单元/包（canonical ID 和实际 Names 均检查）：xui/x-ui/xray/xnode/xpanel families、ssh/sshd/openssh、systemd/udev/dbus、网络管理/resolver/firewall、内核/GRUB/shim/initramfs及基础 APT/dpkg/sudo；包另拒绝 Essential/Protected=yes、Priority required/important。服务必须 loaded；active 目标 KillMode 应能管理整个 service cgroup，process/none 不冒完全停止。依据实际 unit/pkg 元数据检查直接已知管理影响，不增加通用风险平台或危险 force 参数。

systemd 已知 stop 传播按实际 `RequiredBy/RequisiteOf/BoundBy/ConsistsOf/PropagatesStopTo`，以及 forward dependencies 的 active `StopWhenUnneeded=yes` 判断；可能停止未明确选择的活动单元就 blocked，不为用户自动扩大范围。上述关系由固定 Reference 和真实 show 支持；普通 Wants/Requires 的 inactive 基础依赖不当清理对象，不遍历无关历史目录。标准 ExecStop/包脚本的任意副作用是明确限制，不能承诺完整事务或永久停止。

Task 先完整只读 reprepare、比较原 snapshot/实际影响，过期或新越界失败且零 mutation；前态持久化成功后才执行。一调用 `LC_ALL=C systemctl --no-ask-password --job-mode=fail stop -- <exact selected services>`，随后如实读取服务状态；非零仍观察实际变化。stop 后独立读取并保存 `after_stop`：实际 inactive、MainPID0、Result success、UnitFileState 与前态保持才证明 stop 已完成，非零/缺证据如实保失败/partial/unknown；此时尚未 remove。服务 stop 未完整确认时不继续卸包。服务成功且有包时，一次标准 `apt-get -q=1 -y ... remove -- <exact package:architecture>`；命令明确 `APT::Update=false`、AutomaticRemove/Kernels/Purge/Force-Yes/allow-downgrades/allow-change-held-packages/allow-remove-essential/AllowUnauthenticated/Ignore-Hold=false、Pattern-Only=true，保原 sources/trust/标准 hooks，使用 noninteractive 与 NEEDRESTART_MODE=l。不增加绕 essential/protected/held 或强制卸包的参数。

**APT actual plan 必须在 dpkg 前核准**：使用官方 `DPkg::Pre-Install-Pkgs` Version=3/InfoFD 协议的本次临时专属 hook，解析全部动作并校验 name/old architecture/version 与最终确认相同、只含 REMOVE、无 install/configure/额外目标。不能只在 simulate 和真实 apt 之间比较而放任后者求解变化；失败 hook 返回非零、真实 apt100，不调用 dpkg。helper 仅本次 private 临时目录/参数，不持久改 APT 配置，不输出 hook 中的配置空间，不覆盖既有 hooks；header/动作不能取得则如实失败。维护脚本/triggers仍是已告知标准包作用，非本题额外命令。不同当前 APT 版本支持源已核，Worker自己读/验证实际 hook 与参数。

结果为原 opaque payload：`node_id/selection/snapshot/outcome/exit_code/before/after_stop/after/apt_actions/stages/error_code`；before/after_stop/after 为上述观察或 null，after_stop只证明stop阶段，after只保存remove后实际状态；stages 为实际执行的 `{name,exit_code}`，阶段只用 prepare/stop_services/observe_services/remove_packages/observe_after，各阶段 raw progress0，实际 complete 为100。exit_code 为最后实际 mutation 的真实退出（或缺失 null），所有先前退出保 stages；失败前零 mutation 不造 exit0。outcome `queued/completed/failed/partial/unknown`：完整 command 实际0、after_stop已证明全部所选服务停止且stop未改启用状态、所选包全部已非 installed，remove后观察按实际包/服务关联完整才 completed。仅stop任务用最终after证明相同停止判据。所选包实际提供所选服务时，已确认remove可能移走该unit文件并改变LoadState/UnitFileState/FragmentPath或可读字段：最终after如实保not-found、实际存在状态或字段null；有原真实provided_by、已确认包remove和unit文件已移除事实时，不要求该service继续符合卸载前结构，不把此已确认作用误报failed/unknown。systemd可能暂保已卸载unit的loaded缓存，亦保真实读值，不冒永久服务缺失保证。非所选包提供或文件仍在时仍核准确停止事实；真正缺退出、包/文件/剩余状态不可确认或额外未确认变化仍保持unknown/partial；已观察变化但没有全部完成为 partial；已确认未变的拒绝为 failed；缺退出/after/断连/取消或已不能确认真实效果为 unknown。exit0不是准确结果的替代。非零也必须保 before/after/已改变事实，不回滚。

沿原 Feedback/TaskRepo 写实际阶段、双流和结果，新增唯一合法 `SourceProviderCleanup="node.provider.cleanup"`，不改 Task/TaskLog wire/存储。apt 使用原 aptOutput 的 UTF8/URI 处理，服务固定输出使用现合法文本 producer，失败保真实cause/退出；无凭据/核心配置/账本原文进入公开 log。前态在 mutation 前持久，末次结果日志尝试先于 runner terminal；反馈失败不伪造 success 或回滚。Start 前只分类本 kind旧 queued/running 为 failed/unknown/process_interrupted，保已有 selection/exit/前后/stages/log，不从 payload重建 admission，不SSH/重执行。

## Worker 允许文件与单写者

以下仅本题必要变动，未用文件不强改；新文件已冻结，新增依赖先交 PM 核授权，不绕原链自造平台：

- 新 `internal/controller/systemops/provider_cleanup.go`、`provider_cleanup_state.go`、`provider_cleanup_test.go`、`provider_cleanup_state_test.go`；可只读复用现 apt/task/output，不改其它运维行为。若拆文件需仍为同目录 `provider_cleanup_*.go` 并说明本题用途。
- 新 `internal/controller/httpapi/systemops/provider_cleanup.go`、`provider_cleanup_test.go`。
- `internal/controller/app/controller.go`、`http_server.go`、`start_controller.go`、`controller_test.go`；新 `provider_cleanup_production_test.go`。只本题注入/分类/必要真实 seed，不扩其它业务。
- `internal/controller/httpapi/router.go`、`router_test.go`，`internal/contracts/task/log.go` 仅本 source/ValidInput 成员。
- `web/src/pages/SystemPage.tsx`、新 `web/src/features/system/ProviderCleanupPanel.tsx`、`web/src/hooks/useApiData.ts`；`web/src/api/{ApiClient.ts,restApiClient.ts,types.ts,unavailableApiClient.ts,mockApiClient.ts}`；`web/tests/{SystemPage.component.test.mjs,restApiClient.contract.test.mjs}`。仅本题 DTO/真实入口/确认/pending/来源失效，mock同步接口且仍 unavailable，不进入生产。
- 新 `tools/pm13-provider-cleanup/{run.py,browser.mjs,example-input.json,README.md}`，可加本入口必需的本题 helper；复用已有正常 build/真实 seed方式。运行原件共享 `/work/xui/.local/pm13-provider-cleanup-2046/worker/` 下新独立目录，不覆盖旧 binary/DB/key/失败。

**PM 单写全部 docs**，包括本完整合同、PM13 README/REFERENCE_NOTES 和授权 current/catalog。Worker 不改 docs，交独立 `.local/.../worker/delivery.md` 的真实提交、Reference、材料命令/前提/限制和文档变更精确建议。Worker detached commit返回，不创建或合并 PR、不改 tracking。PM继续自己的文档判断并与Worker单写代码/VM分离，契约改变按exact commit提供取版回执。

## 随交材料、PM 预先独立亲验与资源

Worker必须同时交实现和上述外部输入可运行入口：在集成checkout fresh `PATH=/usr/local/go/bin:$PATH web/build-production.sh`，保存本题正常 embedded SPA binary；`run.py --input <external> --run <fresh shared root> --binary <saved normal binary> --playwright <existing module> --chromium <existing executable>`，生成独立新 DB及32-byte持久key，真实 Node/加密认证/协商hostkey seed仅在新 app test；正常 browser点击 System GET/Review/Cancel/Confirm→原HTTP202/Task/共享SSH→原Tasks。同DB/key新进程和新browser按原Task URL回看，不造fake执行provider。

必须有一个明确无害真实 service，由同一个待卸载测试包实际安装提供（unit文件真实属于该包），该包同时提供conffile；另一个真实反向依赖测试包。只输入主包时实际 APT多删反向依赖的 blocked准备可见；用户显式添加反向包才 ready。本次combined成功直接证明同组件stop→remove：after_stop真实inactive且启用保持，随后所选包全部removed、该包提供的unit文件实际移除/LoadState或字段变化如实保留，conffile内容保持，原Tasks完整结果completed；不增加独立场景或平台。另一次combined让服务真实停止后目标包的真实 prerm拒绝（或实际APT拒绝），证明实际apt100/partial与停止事实保留；失败不是mock。unknown用本题真实阻塞ExecStop时停止Controller，或真实SSH缺退出路径，保存已取得事实与同key恢复不重放。只seed本新kind queued/running各一，不复制七旧能力全矩阵；已有completed Tasks/原logs重开不变，保执行计数/remote状态证明旧授权不重放。

入口必须接受不同 Node/client/服务/包/版本/fixture目录literal，不硬编码Worker oracle。PM派工前独立输入在 `/work/xui/.local/pm13-provider-cleanup-2046/pm-input.json`：`cleanup-pm-cedar-2046` Node、`cleanup-pm-heron-2046` Client、`provider-pm-cedar-2046.service`、`provider-pm-cedar-2046` 主包、`provider-pm-cedar-dependent-2046` 反向包、`provider-pm-heron-2046.service` 和 `provider-pm-heron-2046` 失败包、版本 `2.4.6`/`2.4.7`、Architecture=all；unknown独立 `provider-pm-cormorant-2046.service`。Worker用不同literal与fresh run。PM独立审diff/provider-consumer和材料输入/断言，亲跑此同一正常关键链，并从直接SQL对照GET/SSE/Tasks DOM完整payload/log。

资源仅用户 NodeVM `10.1.2.22`，受限 profile `/work/xui/.local/user-resources/node-test-vm-20261012.json`只本机读取、不复制或打印凭据，ssh_port0按22。PM已本人只读实核 Debian12/6.1.0-52-amd64/systemd252.39/APT2.6.1、原ssh/x-ui运行、xnode实际缺失与`/etc/xui`/`/var/lib/xui`保留；证据 `vm-preflight.json`/`debian-read-shapes.json`。原Node实际限制不是最终部署约束。**Worker运行时独占VM写入；交回并退出后PM才亲验，Worker运行期间PM只读/不写VM。绝不操作10.1.2.3。**

材料记录全部真实工具双流/exit、正常binary/hash、源head、选择/确认/202、Task IDs、before/after、GET/SSE/DOM、失败原件及资源退出。独立新DB中seed非空Draft/Client/Binding/A-B/贡献/历史revision-applied和旧Task；完整schema/列/行/BLOB只本题tasks/task_logs及正常启动真实后台贡献事实允许变化，后者分列，不改独立配置/身份/限额/认证/trust。远端核本题之外 `/etc/xui`、`/var/lib/xui`、Core配置、SSH/management/network/boot输入和非目标组件前后必要byte/hash/状态，原件保留而不打印内容。

测试fixture具有明确独占前提（新路径/新包/新unit），只恢复/清理本题创建的fixture、锁/标志/临时目录/阻塞子进程，完成后退出正常Controller/browser、确认无本题在途执行；旧unit/config/包、VM原管理、共享根/.local、c002/PM17 refs/bundle和#1498保全不动。测试结束的恢复与产品自动rollback不同，不扩大到卸现有业务代码。

最小相关Go `systemops/httpapi/systemops/httpapi/app`、TS、原System/REST定向检查、normalbuild；必要失败/未知与计划越界证明，未改旧矩阵不重跑。若缺约定材料原位交原Worker补齐，不在accepted之后由PM长期另造实验平台。

## Reference 本人实读及文档收口

原 PM 冻结时实际读固定 systemd v252 `e8dc52766e1fdb4f8c09c3ab654d1270e1090c8d` `man/systemctl.xml` stop/show/disable/job-mode/dry-run、`man/systemd.unit.xml`关系和StopWhenUnneeded、`src/systemctl/systemctl-start-unit.c`、`src/core/transaction.c`、`unit-dependency-atom.c`；stop有传播、不能用unsupported stop dry-run冒实际计划，ExecStop错误不足从systemctl0判断成功。采用精确stop/必要关系与真实after，拒绝disable/ignore-dependencies/force、永久停止保证。systemd v257 `70bae7648f2c18010187c9cf20093155eaa26029` atom源码核同stop/关系及graceful变化；未现场运行Debian13不冒实跑。

原 PM 冻结时实际读 APT2.6.1 `a626a66fece0a7d680e40b9e35b66e29fe9ae12c` `doc/apt-get.8.xml` remove/purge/simulate/y、`apt-private/private-install.cc` InstallPackages/DoAutomaticRemove/DoInstall/DoRemove、`apt-pkg/deb/dpkgpm.cc` SendPkgsInfo/RunScriptsWithPkgs/Go、`doc/apt.conf.5.xml` Pre-Install-Pkgs V3。simulation无锁；真实dpkg前官方hook可否决不同求解动作，V3含old/new架构、脚本非0使apt中止；不得输出配置空间。APT3.0.3 tag解引用 `45bebdfb891535d15e66e860aab1ee7c7b2ecaab`相同实际关键源码已读，v3 hook/危险检查保持。采用一次真实remove、显式false选项与本题临时范围hook，拒绝purge/autoremove/install/force/第二包管理平台。源码原件和URL/hash分别 `/work/xui/.local/supervisor-provider-cleanup-20261013/references/` 与本题 `/references/{intake.json,trixie-intake.json}`；Worker自行实读并记录，不冒PM或Supervisor回执，不复制外部实现进产品。 本次继任复用这些未变固定来源，已逐文件核本题 intake 的SHA256；本人定向补读 APT SendPkgsInfo/RunScriptsWithPkgs/Pre-Install-Pkgs Version3 与实际dpkg前中止点、systemd stop依赖atom及PartOf/PropagatesStopTo/StopWhenUnneeded语义，并核本次真实provider-consumer/Task/SSH/UI和材料。原前置读取、Debian13源码比较与本任Debian12实际亲验分开，不冒旧回执。

合同唯一落点本文件；PM13 README/REFERENCE_NOTES仅本题当前能力和入口。PM单写授权 PM00/PM03/PM16 README与System task、STATUS/ARCHITECTURE/DELIVERY_STAGES/PRODUCT真实Task事实：原位替换“七操作/其它运维待交”本题部分，保原能力和限制，不堆阶段流水或变产品定义/治理。catalog仅assignment点名ID/字段：核心F09、真实注入/adapter/消费者与Task/SSH调用，C06-F03仅calls/Calls增F09；CSV/MD同文、双端calls/caller和active edges同步，unused行不强改，owner/points/owned paths不变。API仅本题prepare/remove route，Reference manifest仅实际固定来源。

完整实现、PM亲验、产品和必要current/catalog同PR合并、Worker自然终态/验收/归档和其干净detached树/本题材料资源退出均完成后，本PM才delivered并立即自然final。PM自身clean树和唯一分支留Supervisor在本人自然结束后精确收口，旧保全不动。首次freeze与能力集成checkpoint供纠偏无审批；普通status后继续可执行工作。关键业务、越权或未授权业务代码删除沿PM→Supervisor，不自行决定。


## Worker交付与PM独立亲验

2026-10-14，唯一Worker已交回clean detached `69960768a2f88adc187a60f719f6dd3351194031` 并自然completed/error=null，PM实核空queue后才取得VM单写权。父 `50fe7200` 是产品实现，69960768仅将真实route_count从63改65；本任Worker没有重做旧实现或重跑矩阵。完整随交 `/work/xui/.local/pm13-provider-cleanup-2046/worker/delivery.md` 保原失败与中间运行原件及后续版本，原run-04的167份原件hash匹配；旧三结果 `7b681cdb0479d537de625cbf7a31f218` completed、`f3bff7b8810f6d1921112a038fc4a2a6` partial/100、`feae34bd18bd1a9fa99d392ca432493f` unknown/null仅按50fe实际版本复用。相关Go、TS、System/REST检查取该固定材料，不重跑已交旧七能力。本任Worker另核fixed Reference/材料及资源退出，fresh normal build exit0的binary SHA256 `0f35e36402559a018b764a9bf333fc3117086bfd5a27ac8c0c90d9728554960f`、实际tracked source SHA256 `293ed2c6671c5e5aa0d6be16574efdf7d9eff694448316dae39746a48525bff0` 取 `worker/normal-build-69960768/provenance.json`。

本任PM独立审真实diff/provider-consumer、DTO、单Task/SSH链和材料输入/断言，在集成HEAD `96478e9a5acb045a2a9a48996f3e24606fb102d0` 的文档WIP树亲跑 `PATH=/usr/local/go/bin:$PATH web/build-production.sh` exit0；25个产品路径与Worker69960768逐字节相同。该次实际tracked source SHA256 `25fca380c24e840cf620ca05387ba41a3e48deb0a2e7ea88caa7ac93edfe74be`、normalbinary SHA256 `06ed21e43aa7e8116a026c3a05fb960577fd7e06ceb84380e09ecb989cb3a2a3` 与命令/源清单/前后不变核验取 `/work/xui/.local/pm13-provider-cleanup-2046/pm-build-01/`。后续仅收口授权文档。Go在linked-worktree可能嵌入外层main的vcs revision，不能以该值冒实际产品checkout；实际head、完整源指纹与正常build命令单独记录，没有改构建链或以试验构建冒normalbinary。

派工前独立输入 `/work/xui/.local/pm13-provider-cleanup-2046/pm-input.json` 的SHA256 `d53e2f2bfbfdd02a39520d45b5977454f44bcfe1148bbeb469aaba8993be60cd` 未变，Node/client、Cedar/Heron/Cormorant服务、2.4.6/2.4.7包和新fixture目录均不同于Worker。实际命令在PM assigned cwd运行，exit0；结构化命令与完整双流取同根 `pm-run-01-command.json`、`pm-run-01.log`、`pm-run-01-exit.json`：

```sh
/work/xui/.local/pm13-provider-cleanup-2046/worker/venv/bin/python tools/pm13-provider-cleanup/run.py \
  --input /work/xui/.local/pm13-provider-cleanup-2046/pm-input.json \
  --run /work/xui/.local/pm13-provider-cleanup-2046/pm-run-01 \
  --binary /work/xui/.local/pm13-provider-cleanup-2046/pm-build-01/xpanel-controller \
  --playwright /work/xui/.local/pm13-custom-command-2041/pm-browser-deps/node_modules/playwright/index.mjs \
  --chromium /home/capi/.cache/ms-playwright/chromium-1237/chrome-linux64/chrome
```

正常embedded Controller/SPA、新SQLite及受限DB-key、真实Node/凭据加密与原认证SSH执行的PM结果如下；DB-key只本地0600保留，不输出或发布凭据。

| 原Task ID | 实际结果 | 原持久日志 |
|---|---|---:|
| `ae93e44ded95c866e7232fb9aa544203` | completed/exit0/progress100；原Task DB success、wire succeeded | 36 |
| `9793737e427d9dc60feed4c7a6432352` | 原failed/partial、prerm真实100、progress0，保已停止但包仍installed | 25 |
| `8edd05fcfbbbc9a47482d71939a14614` | 原failed/unknown、exit=null、progress0；阻塞ExecStop期间真实SIGKILL/-9后由新Controller分类 | 3 |

Cedar样本的主包真实拥有所选unit；before active/PID>0/enabled，after_stop inactive/PID0/Result success且仍enabled、unit仍在，包尚installed。实际remove两个已确认包后，主包config-files、依赖包not-installed，unit文件已移走，after LoadState=not-found、UnitFileState/FragmentPath=null。这是已确认卸包的作用，不能机械判failed。after.provided_by保before的已核归属快照，当前包状态取after.packages；快照旧installed不代表当前仍安装。主conffile在remove后仍存在且hash保持，stop计数一次。Heron真实prerm拒绝时只有remove_packages exit100，其余已执行阶段为0；服务已停/启用保持、unit与包仍在、conffile不变，prerm尝试一次。Cormorant仅有prepare0和stop_services null、已取得before，after_stop/after保持null；之后测试释放自有阻塞fixture不回填Task未知事实，也不冒产品rollback。

PM实际逐项读原件并独立以只读SQLite对照：Task九字段/完整opaque payload与GET及SSE task一致，全部六字段TaskLog与SSE逐条相同，Tasks DOM的完整payload和五个展示日志字段/UTC一致；sequence连续，三SSE分别有36/25/3个log与唯一end。Cancel零POST、Confirm各一次no-store/envelope202 queued；实际extra反向依赖prepare blocked不自动增加目标，官方V3真实执行范围hook以74拒绝并使APT100，dpkg前没有Removing。三种只读/取消/阻断前后完整DB和远端fixture观察都相同。

同一个DB-key新Controller/browser只回看，三个stop计数与prerm尝试各一次，成功/partial行和日志未变。预存本kindqueued `fb48537d21002692c43f7f8c99ff732e` 与running `d856ae2654b2f95c1ee639e1571a6496` 只分类failed/unknown/cleanup.process_interrupted，原selection、已录退出/完整前后、stages、created_at和日志保持，不恢复admission/SSH。直接最终SQLite与保存快照相同，17表schema/列完整保持，15个非Task表的全部行/BLOB及旧terminal Task/日志零变；10个关键配置/身份/Binding/A-B/贡献/历史/认证-trust表有非空保全fixture。705个远端文件项、原ssh/x-ui、Core配置、管理/网络/boot输入、内核/boot_id与非目标包状态保持。地址仅排除真实valid/preferred lifetime倒计时，包inventory仅排除三个明确自有fixture包，raw原件都保留，未扩大比较排除。

PM本人复核167原件hash匹配、原数据与真实结果的记录在同根 `pm-acceptance-review.json`，原件在 `pm-run-01/`。亲验后另只读实核 `pm-resource-exit.json`：Worker/PM的六unit均not-found/inactive/PID0、六包absent、26个声明路径absent，本机Controller/browser/材料和VM fixture进程0、临时hook目录0，SSH已close；只清理测试新建fixture，原管理/保全不动。Worker交回/空queue及亲验前资源核查取recovery目录 `pm-worker-return-verified.json`、`pm-proof-resource-preflight.json`。

本任现场仅Debian12/systemd252.39/APT2.6.1/dpkg1.21.23；Debian13是固定源码比较，未现场运行。原xnode真实缺失及正常polling诊断单列，不能以独立表零写冒Node IPC或Core全健康。stop不disable/永久停止，remove保conffile但标准scripts可有自身影响；真实partial/unknown、不扩大目标/重放/重试/回滚和计划外产品目标保持。产品和全部必要current/catalog沿唯一PR2047；精确merge、Issue/1076和Worker accept/archive/Git资源终态只取原Issue与消息箱最终包，不为自写merge SHA追加PR。PM自身树/分支留Supervisor核本人自然终态后收口。
