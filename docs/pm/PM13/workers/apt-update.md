# 节点 apt 索引显式刷新与真实任务反馈 — #2020

## 可验收结果与责任

正常 `/system` 对明确选中的持久 Node 显式启动固定 apt 索引刷新，HTTP202 返回本次真实 queued 九字段 Task；用户从原 `/tasks?task_id=<encoded>` 持续看到实际阶段、stdout/stderr 和持久结果，同 DB/key 新 Controller/browser 仍能回看原 ID，随后用原内核列表 Refresh 读取消费新索引。无获准未完成债。

唯一 Issue [#2020](https://github.com/wcyws/xui/issues/2020)，领域 [#1076](https://github.com/wcyws/xui/issues/1076)，关联 [PM00 #17](https://github.com/wcyws/xui/issues/17)、[PM16 #5](https://github.com/wcyws/xui/issues/5)、[Supervisor #1403](https://github.com/wcyws/xui/issues/1403)。Integrating `PM13-2020` 直属 `SUPERVISOR`；本人独立验收、合并、管理唯一正式 Worker `WORKER-PM13-2020`。永久 PM00/03/13/16 ownership 不变。唯一产品分支 `codex/pm13-apt-update-2020`，PM assigned `/work/xui/.worktrees/pm13-apt-update-2020`，源基线 `85678f0de9b3d1d962fe52a217848572507cb7a8`。Worker assigned `/work/xui/.worktrees/worker-pm13-apt-update-2020`，detached 于包含本合同的冻结提交，返回原任务提交，不另建 branch/PR。

冻结 v1，2026-10-12。初始 Worker `gpt-6.1-sol/high`：既有 Task/SSH/HTTP/UI 的有界集成，合同明确，使用当前默认；实现难点是实时 UTF-8 分片、实际退出证据及同进程资源生命周期。权限 never/full，自有用户环境，无辅助 agent。真实 thread/turn 与取得版本回执保存在原 Issue 及 PM `.local/apt-update/worker-request.json`、`worker-created.json`、`worker-startup.json`，创建前不预写 Active。

共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，工具 `/work/xui/tools/role-mailbox/role-mailbox`；Worker parent `PM13-2020`。首次核真实环境、配置、cwd/detached/HEAD、原创建结果及完整持久分页后 `report status`；首次真实集成 `checkpoint`；完成本人实现、记录、随交材料和提交后 `delivered`，自然 final。PM按 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)联系、返修、验收和正常 close。

## 唯一来源与真实依赖

启动完整读 [docs/README](../../../README.md) 唯一链 → USER_REQUIREMENTS → DELIVERY → 本任务 Worker route。任务相关产品取 [PRODUCT](../../../core/PRODUCT.md) 产品定义、Controller运行、P0、中心保存/节点应用与Task列表；框架取 [ARCHITECTURE](../../../core/ARCHITECTURE.md) 总体框架、Controller process、共享内核/领域与依赖方向。完整当前 C25-F02/C05-F05/C29-F13、C00-F04/F05、C02-F01、C06-F01/F02/F04/F05、C01-F07/F28/F29/F30/F31/F34 取 [catalog](../../../catalog/README.md)，CSV与MD同文正文读一次；PM已解析核同文，不以计数替代合同。

直接链：System/ApiClient → C02-F01所属 systemops HTTP adapter → C25-F02 → 原 NodeRepo.Get、TaskCreator/Create、同 DB Task repo 与唯一 Dispatcher/registry/runner → 同一共享 SSH `RunStream` → 真实 apt；实际 producer 通过原 Feedback/TaskLog repo → 原 Task GET/events → 原 Tasks consumer。新 adapter 使用已有 planned apt-update route，不新造 Function ID。构造注入不伪记业务调用。C05-F05 源码 `run_stream.go`/`run.go`、Task `create.go`/`run.go`/`dispatcher.go`/`feedback.go`/registry及 store/HTTP events 只读复用；Task wire/schema、其它 kind 和旧 Push/Bootstrap/A-B/readiness 业务不改。

原 [Task日志合同 #2018](../../PM00/workers/task-feedback.md) 的六字段日志、sequence、读取边界和生命周期完整复用；其手动交接安排仅属于前任一轮。原 [内核provider](C25-F04.md) 与 [System子集](../../PM16/workers/c29-f13-system-page.md) 保留只读 GET 与原验证历史；后续[#2022](kernel-install.md)仅复用本题原逐流UTF-8/URI处理、同库Task/单Dispatcher与共享SSH，新增明确source的准确内核包安装。两个POST页面pending局部互斥至真实settle，原#2020验证/运行原件不重写或重跑。本题不宣称补齐 Node `system.apt-update` IPC/N11-F01；若实际源码反证必须改变方向，先报 PM，再由 PM 向 Supervisor 说明，不扩 Node 平台。

## 固定操作、Task 与结果

- 新 bodyless/queryless `POST /api/v1/nodes/{id}/system/apt-update`；path 为唯一目标，不消费命令、包名、选项或其它参数。沿原 common result/request_id/error，成功202完整 queued Task，kind 固定 `node.apt.update`，node_id 精确关联；缺 Node 404、缺运行依赖503、持久失败真实500，无成功 data。错误和 writer cause 在原可调用 handler 返回中可观察，不公开认证/任意原 error。
- 固定执行 `LC_ALL=C apt-get -q=1 --error-on=any update`，通过现共享 RunStream 每个被本进程接受的 Task 一次。`-q=1` 为 apt 官方 logging 模式，保 Get/Hit/Err/警告而省略不可靠进度指示；不用 `-qq`/`-y`、simulate、print-uris、忽略错误、取消锁或新命令输入。运行权限和源/信任按目标既有配置，真实缺apt/权限/锁/源错误直接返回，不自动修复。
- 先核持久 Node，使用原 TaskCreator/Dispatcher 接受；request context只约束接受，执行使用 process context，关闭 browser/读取不取消后台、不重发POST。新 kind 在正常 BuildController 注册，在原 StartController 启动单 Dispatcher 前分类旧 queued/running为 failed/unknown；不重建或自动重放旧 apt 操作。只更新本题 Task，历史已终态结果保持。
- 必要安全 payload 是本次 `node_id`、`outcome`、可空 `exit_code` 与适用安全 `error_code`，初始 outcome queued/exit_code null；不保存原SSH凭据、配置、命令输入或另一套完整日志。Worker可按原项目风格择定安全 DTO，不增加 rich Task。阶段至少区分实际进入 apt 执行、正常完成、已知非零失败、未证退出 unknown；progress保持原始0，不发明百分比。
- 仅正常 RunStream 返回且实际 exit0 才是完成；known非零保实际退出码/failed；连接中断、取消、sink失败或无退出证据不能使用 CommandResult 零值冒 exit0/成功。结果持久化用原 caller DB 有界、取消后可收尾的方式；Task runner最终终态位于本次最后日志尝试之后。反馈失败可观察，保真实执行与已写前缀，不重复 apt。
- apt的真实警告/错误输出保留并解释；不根据 stdout 最后一句、单个源更新或 warning 推所有索引新鲜。不做源新鲜度/包升级判断平台；结束后已有 kernel read 是独立显式只读操作。

## 实时日志与页面

TaskLog source allowlist 只新增 `node.apt.update`；原 `task.runner`/`node.push` 保持。真实 apt stdout/stderr按原双流区分，本题阶段/结果使用 system 与明确本题 source，不冒 node.push。sequence/UTC时间仍由原repo生成，消息按UTF-8字符边界不超过4096bytes，使用原≤65536bytes Feedback分片；SSH Write可能跨UTF-8字符，producer只保必要每流残片并在结束处理，不从最终 stdout/stderr补造实时历史。真正非法UTF-8需明确技术处理并保事实，不静默丢输出。

凭据不进入日志：只转固定 apt 的输出，绝不复制AuthMaterial/SSH原诊断/源文件；核 apt 官方 URI 输出去userinfo逻辑。若具体 apt 输出路径仍会暴露认证，按实际Reference证据在本题producer做最小定向处理，记录影响，不造通用脱敏平台。React按原文本渲染，不能插入原HTML/执行控制内容。

System保原明确选择及kernel GET/Refresh语义。选择显示持久alias/ID/host/port和本次“刷新 apt 索引”操作；未选/Node列表pending失败时不启动。新操作显式触发，pending防重复，真实返回同Node/kind/queued九字段才显示“任务已接受”及原Task链接；晚到返回不得写当前新目标或新API来源。保原任务与Node关联供回看，结果未知明确提示，用户只可另行显式决定，页面不自动重试或刷新索引。原 `/tasks` 持续读取/回放/错误/同库重开能力直接消费，无新events、日志接口或第二真相。

## Worker 精确允许文件

目录授权在派工前收窄为以下文件；未需改动者不改。其它文件先给 PM准确路径/必要原因，PM核原授权内则原位修订，否则一次向Supervisor补路径。

- 新增 `internal/controller/systemops/apt_update.go`、`apt_update_test.go`、`apt_update_integration_test.go`（后两者只证明本题）；如实时输出需独立文件，新增 `apt_output.go`、`apt_output_test.go`。现 `system_info.go`/`kernel_list.go`只读。
- 新增 `internal/controller/httpapi/systemops/apt_update.go`、`apt_update_test.go`；原 `handler.go`只读，必要直接适配先报PM。
- `internal/controller/app/controller.go`、`controller_test.go`、`start_controller.go`、`start_controller_test.go`，可新增 `apt_update_production_test.go`；新增 `cmd/xpanel-controller/apt_update_production_test.go` 仅确需正常命令测试时使用。
- `internal/controller/httpapi/router.go`、`router_test.go`；`internal/contracts/task/log.go`只扩本题source，可新增 `log_test.go`。
- `web/src/api/ApiClient.ts`、`types.ts`、`restApiClient.ts`、`unavailableApiClient.ts`、`mockApiClient.ts`，`web/src/hooks/useApiData.ts`，`web/src/pages/SystemPage.tsx`、`web/src/styles.css`。
- `web/tests/SystemPage.component.test.mjs`、`web/tests/restApiClient.contract.test.mjs`；可新增 `web/src/pages/SystemPage.test.tsx`、`web/src/features/system/AptUpdate.tsx`、`AptUpdate.test.tsx`（必要时）。不新增测试依赖或改build脚本，正常 `web/build-production.sh`只执行。
- 文档仅本文件“Worker交付”一节；本人 `.local/apt-update/` 保存运行输入、脚本、DB/key、browser及原失败日志，随交真实可运行材料，不提交秘密或运行缓存。

没有新增业务删除授权。原产品/275暂停及 c002/PM17/old-stack/1498/十历史heads/两accepted outbox/Serena事实保持；不复用、恢复、清理旧accepted Role或保全树。Worker不读取、管理、等待Zcode；此结果共享Task/单Dispatcher生命周期是必需主线，不拆外派。

## 派工前 PM 独立验收预期与必要材料

PM预先输入/预期在本人 `.local/apt-update/pm-input.json`，Worker使用不同输入；材料接受外部input与fresh output root，PM验收时自建新DB/key，不用Worker数据作oracle。最小真实链即可，既有日志分页/Push/Core/Bootstrap完整矩阵按未改版本复用。

1. 正常 Controller executable/embedded SPA → 持久 Node/真实认证与共享 SSH RunStream → 隔离真实 Debian apt / 可控仓库。原 kernel GET 先读旧版本，刷新后同reader能读明确新版本；保独立目标未更新。不可假apt脚本、SSH返回stub或mock PASS。运行输入、fixture版本/来源、正常build/run命令和清理方式必须随交。
2. 在实际 apt 下载等待点，正常 `/tasks`看到running/实际phase及来自 apt 的实时输出；关闭browser后释放，只有原一次操作继续并真实退出。同TaskID新browser回看全部真实双流/阶段日志。至少真实一次警告或失败输出；known非零任务真实failed/exitcode，连接中断不冒exit0或成功，任务/目标不交叉。
3. 同DB/key停止后新Controller/browser，从保存TaskURL回看相同sequence/message/time和安全结果；本题旧queued/running只分类unknown不发新apt。HTTP202与执行完成分开；POST次数、SSH命令及真实进程退出原件可追。
4. 用SQL直接取本题日志/Task对照HTTP/SSE与页面；明确任务/来源/双流/UTF-8分片。局部目标/API来源变化、pending重复触发、未知POST不自动重放用现组件/REST最小材料证明。原kernel Refresh仍只有原GET。
5. 生产窗口只允许本次Task/TaskLog及真实apt索引/正常apt cache与日志变化；既有配置、Node身份/独立A-B/已安装软件保持。保存数据库实际schema与所有业务表行/列/BLOB前后对照，polling已有合法变化按来源单列；apt源/信任配置和dpkg已安装状态前后哈希相同，不做宿主安装。必要的SSH首次trust记录作为已知准备步骤分列。
6. 受影响Go包、最小真实生产关键测试、REST/组件/TypeScript及正常build通过；保每条真实失败原件/解释，不跳过失败称全过。PM独立读fixed diff/provider及输入断言，亲跑上述关键链，不另造长期验证工程或重写同矩阵。

## PM 同 PR 文档集成

唯一新行为落点为本任务，PM13 README替换旧“仅文档修复/无产品Worker”与笼统运维缺口；PM00 README/原Task task只改本题source与消费边界，保#2018历史；PM16 README/PLAN/WEB与原System task原位同步新System Task API和剩项。STATUS只更新本能力/真实缺口，ARCHITECTURE只补同DB注册/调用/所有权，PRODUCT只更新Task来源事实不改P0，DELIVERY_STAGES只闭合本链。精确证据留原Issue/PR与本题材料，不向current追加流水。

PM单写 catalog 仅原高层许可的 C00-F04/F05、C02-F01、C25-F02、C29-F13、C06-F01/F02/F04/F05、C01-F07/F28/F29/F30/F31/F34 实际变化字段，CSV/MD两端/edges同轮同步；provider无变化只追加真实caller，永久owner/points与其它行保持。API_COMMANDS更新已有apt-update row与本题真实合同；reference_manifest仅本题Debian/SSH/React实际依据。文档完整相关正文及引用在修改前/收口时读，不能用扫描/摘要代替。

## Worker交付

`WORKER-PM13-2020` 已完成本人实现与验证，detached产品/fixture提交 `30afd6cad6a421b70439323c5d48a8d3e061faec`（基线 `150316d97019696121d7b943eac098be0408dc54`）；由PM取回到唯一分支/PR并独立验收。无获准未完成债、未决路径或业务反证；未accept/merge/close。

正常System显式选持久Node，bodyless/queryless固定apt POST返回原九字段202queued Task；同DB/原TaskCreator、唯一Dispatcher/registry/TaskRunner、shared RunStream与原持久双流/Task GET/events/Tasks闭环。固定命令按本合同；实际exit0、known非零、unknown严格区分，raw0、安全payload与取消后有界收尾。新process旧queued/running apt只分类unknown不重放，终态原样；原kernel Refresh仍独立GET。仅allowlist19产品/最小测试文件与本Worker节，未改schema、旧业务或指定保全。

最终本人输入worker-cedar/apt-worker-cedar-a/apt-worker-fir-b与独立版本6.1.0-1→2→3、全新DB/key，normal executable/embedded SPA→真实认证SSH→官方Debian bookworm apt2.6.1→原Tasks/kernel已通过。成功Task `24ea2cccc9d9d45aa2a648f338677d6d`：真下载等待期running/apt_running/stdout，关browser继续一次，真exit0和双流warning；失败 `e11748686a2f951a9d1783d3f08c64af` 真HTTP503/apt100；断连 `dd0b08ff10a6ae8243039f1760d6e34e` 真SSH断连/unknown/null。A恰3次固定apt，B0；独立B索引保持旧。同DB/key新Controller/newbrowser原ID回看，SQL六字段=SSE，source/stream/sequence/message/UTCtime与页面一致，双流拼接=真实SSH原bytes。17表完整schema/行列/BLOB保全仅tasks/task_logs差量；预备非空Client/Binding、Draft/revision、A/B/旧Task；源/keyring/dpkg hash相同，首次trust分列，default polling缺xnode真实127单列。

随交原件与可运行入口在 assigned `.local/apt-update/`：`README.md`（PM不同外部input、fresh root/DB/key及normalbuild/run/清理）、`run-production`、`prepare-debian.py`、`browser.mjs`、`input.schema.json`、Debian官方rootfs来源/hash、本地fixture依赖；`verification.md`、r11/result/DB/key/SQL/SSE/browser/SSH/保全/退出原件与初始失败日志。首次真实r8 checkpoint已沿正式消息箱交回，最终r11包含补齐独立非空保全与SQL↔SSE↔DOM。binary SHA256 `61923125b1265791c5da03be571ad99e8bf0e4553df80fade8ccd33c150b1471`。

受影响Go六包、SQLite真实sink失败/恢复最小检查、UTF8、HTTP cause、REST、System组件、TypeScript与原正常build通过；最终测试调整相关包/组件再次通过，原Vite大chunk提醒保留。sink输出seam仅作focused检查，真实执行仅取r11。r1..r10准备/权限/材料/编译原失败完整保存并在README解释，真实断连HTTP BrokenPipe对应unknown；未把假apt/SSH stub/mock PASS当真实执行，未重做#2018矩阵。实际apt/SSH/React官方Reference取证见材料；产品只定向URI userinfo处理、合法UTF8保持，非法byte显式表示，不补造汇总历史。PM本人不同input亲验、同PR current/catalog文档集成及验收合并仍由PM负责。

## PM独立验收与交付

2026-10-12，PM本人审完整产品diff、实际Task/SSH/store/HTTP与System consumer，取回Worker产品/交付两提交至唯一分支：产品 `e0f6b674c2da2f471328751676297891d84e0ddb`，交付材料 `29dea0aa1b60be416dada87445df1dab59c0beac`。冻结v1、产品与本题current/catalog在同一 [PR #2021](https://github.com/wcyws/xui/pull/2021)；最终exact head、实际merge、Issue关闭、Worker close/archive和Git回收取原[#2020](https://github.com/wcyws/xui/issues/2020)与正式消息箱验收材料，不在自身commit预写未来回执。无获准未完成债。

独立预期先于派工保存为 `pm-input.json`；本人使用新 `pm13-2020-亲验甲`/`pm13-2020-亲验乙`、包 `linux-image-6.12.2020-pm13-amd64`、版本 `1.0-pm13→2.0-pm13→3.0-pm13`，自建新DB与严格32-byte Base64 key。复用随交入口，仅将本地fixture包名改为外部输入，不改产品或预期；原Worker输入/DB/key不作oracle。正常命令顺序为 `PATH=/usr/local/go/bin:$PATH bash web/build-production.sh`，随后 `sudo -n -E .local/apt-update/run-production --input <pm-run-input.json> --root <pm-run1> --key-file <pm-fresh-key> --binary <assigned/web/xpanel-controller>`，实跑退出0。

- 正常嵌入SPA `/system` 一次真实POST/202queued → 认证SSH/真实Debian apt2.6.1下载等待 → 原Tasks `running/apt_running` 与真实stdout；关browser后原操作继续一次。成功Task `ac7f88f72d6d733f335fb76270ad9a15` 真exit0/succeeded/completed/raw0，含真实stderr warning；原kernel reader甲版本1→2、乙保持1，手动Refresh仅GET。
- 真实仓库HTTP503使apt退出100，Task `6fc493b61f9e2b127a3a22fdfcf6acd3` 为failed/exit100；切实际SSH连接，Task `b533a46fac6bbb5254779a11445576a5` 为failed/unknown/null，未冒成功。新Controller PID不同，原成功Task/日志/DOM保持；预置旧queued/running只分类unknown。SSH原件甲恰3次固定apt、乙0次，没有自动重放。
- PM另以只读SQLite直接核全部37条schema与17表columns/rows/BLOB；原非空Node、Client/Binding、Draft/immutable revision、A/B policy、凭据/trust及旧Task保持，只tasks/task_logs变化。源/keyring/dpkg已安装状态哈希同前。成功/失败/unknown每条SQL六字段与SSE相同，逐流message拼接与真实SSH原bytes相同；sequence/UTCtime/source/stream/message与页面及重开完全一致。首次trust在生产窗口前分列；default polling真实缺xnode127单列，不借此称Node IPC/Agent验收。
- 受影响Go systemops、HTTP adapter/router、Task/runtime/store/app通过；REST、System交互组件、TypeScript与原正常build通过。非法UTF-8显式表示、跨分片URI认证处理、真实SQLite sink失败/已写前缀与恢复由最小focused检查证明；sink seam不替代上述真实apt。原npm/Vite提醒与受控断连BrokenPipe保留，所有fixture Controller/私有服务正常退出。

本人binary SHA256 `8ce638579cef05964a8db9c80718afa5c99bade8d25cca945113675f0618516a`；原Worker复验包SHA256 `94aa96392c4b92f7870f05e5528d95ad087830115a989c8acc8ecf33355d1913`，177随交文件逐一核hash。最终保全入口 `/work/xui/.local/pm13-apt-update-2020/README.md`：PM独立输入/原件/audit、Worker原失败与最终原件、复验包/官方来源、exact-head review/close/Git材料均从同一入口查。DB/key仅受限本机材料保存，不提交秘密；普通收口不备份项目树/全部Git历史。原assigned地址是执行来源，回收后以该入口为准。

该验收证明两个隔离官方Debian运行根、真实认证SSH、正常Controller/SPA及原Task/kernel消费者；不扩大到生产机群、Node system.apt-update IPC、安装/升级/重启、源/信任修改或自动apt修复。其余目标与全部指定保全保持，唯一Worker及PM生命周期按原层级正常收口。
