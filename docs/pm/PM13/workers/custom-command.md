# 单次非交互用户命令 — #2041

## 唯一结果与版本

冻结 v2（2026-10-13），integrating `PM13-2041` 直属 `SUPERVISOR`；[能力授权 #2041](https://github.com/wcyws/xui/issues/2041)、[PM tracking #1076](https://github.com/wcyws/xui/issues/1076)、[Supervisor 周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6141531816)。v2 按原 Issue 的唯一写者澄清修正分工，并依据实际 SSH 库收紧输出完整性证据；目标和允许路径保持。这是新独立能力，不恢复 accepted #2035 或任何旧 Role。

正常嵌入 System 明确选择已保存 Node，输入并最终确认完整命令，经原 `POST /api/v1/nodes/{id}/commands` → C02-F53 → C25-F11 → 同库原 Task/单 Dispatcher/共享认证 SSH RunStream 单次非交互执行。原 Tasks 显示并持久回看真实 stdout、stderr、退出或 unknown；同 DB/key 新 Controller/browser 回看，不重放旧命令。202 仅接受，exit0 只证命令实际退出，不证明 Core、配置、限额或系统 ready。

唯一产品分支 `codex/pm13-custom-command-2041`，PM assigned `/work/xui/.worktrees/pm13-custom-command-2041`，产品基线 `d14247c97f2bb3a7f80f136cdfc164ac6610fa7b`。Worker assigned `/work/xui/.worktrees/worker-pm13-custom-command-2041`，从本冻结提交 detached 返回提交，不另建产品 branch/PR。唯一正式标识 `WORKER-PM13-2041`，parent `PM13-2041`；初始 `gpt-6.1-sol/high、never/full`：合同有界且 provider/装配已核，默认配置足够。后续配置只按 DELIVERY，在原 thread 自然结束后的必要新 turn 生效。

完整启动只走 assigned `docs/README.md` → USER_REQUIREMENTS → DELIVERY 规定范围 → 本任务 route；读本页全合同、PRODUCT 的产品定义/P0/Controller部署/Task ownership/非目标/不可违反边界及产品裁决，ARCHITECTURE 总体/依赖方向/System装配，catalog 本题主合同与直接 provider/consumer、API /commands。相同 CSV/MD 已核同文，读一次正文；变化补读。通信/创建/收口动作分别完整读 CODEX_ROLE_WORKFLOW 对应章节；统一入口 `/work/xui/tools/role-mailbox/role-mailbox`，共享 DB `/work/xui/.local/role-mailbox/state.sqlite3`。首次核真实 cwd/detached/HEAD/环境/config/权限后 status；取得本题冻结与 PM 集成版本时明确回执。无辅助 agent。

## 产品输入、执行和结果

- HTTP 输入恰一个 required、非 null string `command`，不接受重复或未知字段、其他 JSON 值；沿原 DecodeJSON 单 JSON/1MiB/EOF。仅拒绝空或全空白命令与无法传给 exec 的 NUL；检查不 trim/重写实际文本。path 为唯一精确 Node，先核持久存在；命令不拆成固定动作或白名单，不添加 sudo、环境前缀、重试、PTY 或交互 stdin。
- OpenSSH 使用已保存 SSH 用户的 shell `-c` 原命令，允许引号、管道、重定向、多行及通常 shell 语义；stdin 为 EOF。权限就是该账号实际权限，用户自带 sudo 等命令按自身语义执行。当前测试 VM 是 root/bash，不把它推为生产所有账号都 root、固定 /bin/sh 或完整系统可用。
- 成功接受为原 common envelope/no-store/request_id 下 HTTP202 原九字段 queued Task，kind/source 固定 `node.custom.command`，`node_id` 必须为确认目标。错误输入400、缺 Node404、runtime/Dispatcher未接受503、真实创建失败500沿原 common，不输出凭据/任意 dependency error，cause 与 writer error 保原链。
- 领域持久 payload 至少含 `node_id, command, outcome, exit_code, output_complete`，可有固定安全 `error_code`。queued/执行未确认的 exit 为 null，确认命令原文是结果来源；SSH认证材料不注入命令、payload、日志或诊断。普通 stdout/stderr 是用户选择运行的命令输出，不用 apt URI 变换改写任意命令，也不复制认证 profile 或把真实 secret 当测试输入。
- 本进程私有一次性 admission 固定 Node/command，创建挂接和原 Dispatcher 接受同一窗口；handler LoadAndDelete 后至多调用一次 RunStream。执行用 Controller process context，浏览器关闭只取消读侧。无 admission 的旧 Task 不解释 payload 执行；不增加持久授权、成功cache、第二数据库/迁移、runner/Dispatcher 或 SSH manager。
- RunStream nil 才有真实 exit0 与流排空依据；真实无 signal 的 ssh.ExitError 保实际非0。断连、取消、缺退出或只有 SSH signal 无实际 exit-status 不能从 CommandResult 零值/合成 signal status 造0，保存 unknown/null。outcome completed/failed/unknown 表示命令证据，Task runner failed 也可能是反馈失败；真实退出和输出完整性分开。`output_complete` 仅在 RunStream nil 且本题所有输出分块/收尾持久成功时 true。实际 x/crypto Session.Wait 优先返回非0 waitErr，可能遮蔽双流 copyError；原 RunStream 无独立 EOF 证明，因此非0保真实 exit 与已持久双流，完整性保守为 false，不改 SSH provider。反馈失败保已提交前缀及真实退出/unknown，不能报完整输出或再执行。阶段/原始progress不伪造百分比。
- 最后输出/result/log 尝试先于原 runner 终态；取消后沿已有5秒有界持久收尾模式保事实，不新增重试框架。StartController 在同一 Dispatcher.Start 之前只分类本 kind 的旧 queued/running 为 failed/unknown，保原 command、已录真实 exit、输出完整性和日志，不恢复授权或重放；已终态不改。原退出取消/排空、解绑、SSH关闭及 caller DB 所有权不变。

## 完整输出的真实边界

既有 aptOutput 缓冲至换行并移除 URI userinfo，是 apt 专用；本题独立轻量 producer 直接按流处理收到的字节，不等整行，不从 aggregate CommandResult 重建或重复日志。合法 UTF-8 原文保全，包括空白、换行、无末尾换行、长行和普通 URI；跨 Write 的 UTF-8 字符只保必要的不足4字节尾部。非法/最终不完整 UTF-8 字节可见显示为 `\xNN`，固定 system 文案解释表示；这是文本回看，不冒称二进制原件逐字节下载。实现方法由 Worker 自主选择。

通过原 Feedback 输入≤65536 bytes、单记录≤4096 UTF-8 bytes、同库 Task 内 sequence 有序追加。没有本题总输出截断；磁盘/反馈失败明确不完整，原 SSH provider 的 aggregate 内存缓冲保持、不在本题重写。两流只各自保序，不承诺跨流原生时间的全序。原 GET/events 每批256/连接1024，原 Tasks 每页1024，Next释放旧页、Read from start归零、Reconnect保cursor；用户显式分页可回看所有已持久记录。先复用原 Tasks/TaskLog wire，不新建日志平台或通用下载能力。

## System 确认与既有行为

新增独立命令输入区和确认区，初始空，无预填自动执行。最终确认展示准确 alias/id/host:port 和完整原命令，说明账号权限、非交互及命令可能造成的服务/连接影响；仅明确 Confirm 发一次 POST，Cancel零POST。

review 固定当前 API source、Node对象/列表版本、generation 与 command；Node/API含A→B→A、list/Refresh、命令改后又改回、Cancel和unmount均失效旧确认和迟到结果。执行后保原 Task 的 Node/kind/链接，不用当前选中 Node 替换旧关联；unknown不自动重发。与 apt/install/default/reboot/upgrade 共用现本页 pending，锁直到实际 POST settle；互相失效旧确认，保其它已交操作合同、独立读取和原关联。202 后经原 Tasks 看结果，不建前端执行状态cache。

## 直接 provider/consumer 与写入分工

完整适用合同：C25-F11/C02-F53/C29-F13；C00-F04/F05/C02-F01装配；C05-F05及其C05-F02认证信任链；C06-F01/F02/F03/F04/F05与C01-F27/F28/F29/F30/F31；C01-F07原Node.Get确认已保存目标、C01-F34原Task.List分类旧任务；C02-F02/F03/F05/F56/F57、C06-F10、C29-F17原Task消费者。原合同和源码均已核；原 commands 已实际注册并接正常 System，生产 Task/SSH 和原 Tasks 消费由下方独立亲验证明。

唯一 Worker 直接写全部已授权产品实现、装配、接线与证明材料，PM 实现期间不并写这些文件：

- `internal/controller/systemops/custom_command.go`、`custom_command_output.go` 及本能力同目录测试；复用既有窄 Node/Task/RunStream接口，不改其它操作。
- `internal/controller/httpapi/systemops/custom_command.go` 及本能力测试。
- `web/src/features/system/CustomCommandPanel.tsx` 及本能力必要新测试；`internal/controller/app/custom_command_production_test.go`（新增，证明真实root/Task与SSH关键接法）。
- `internal/controller/app/controller.go/start_controller.go`、`internal/controller/httpapi/router.go/router_test.go`、`internal/contracts/task/log.go` 及本能力必要同目录测试；同库、单 Dispatcher、原 SSH ownership 的服务注入、kind 注册、启动分类与 HTTP route 一并完成。`SourceCustomCommand` 已在初始提交 `df5c0178ac79460ed3265eb5b43cca96462c8fc8` 加入，Worker沿该版本继续。
- `web/src/pages/SystemPage.tsx`、`web/src/api/ApiClient.ts/restApiClient.ts/unavailableApiClient.ts/mockApiClient.ts/types.ts`、`web/tests/SystemPage.component.test.mjs/restApiClient.contract.test.mjs`；完成原 System 共用 pending/确认失效与真实 REST provider 接线。
- 随交材料 `tools/pm13-custom-command/`，本任务私有开发/运行区 `/work/xui/.local/pm13-custom-command-2041/worker/`。允许准备脚本、普通Go/浏览器/SSH辅助材料；凭据只在运行时从profile读取，不含示例真值或进入证据。
- 本 task 的 Worker交付与证据段。Worker不改本页冻结业务含义、PM tracking/README、global或catalog。

Worker在原 assigned tree 完成可运行的完整产品结果，自行跑正常生产接线和本题必要证明，再交固定提交与材料给PM。无需逐个共享文件交 patch、等PM落盘或另设接线中间关口；PM读取已提交结果、独立亲验、最终集成/合并并管理资源收口。本题只有一个Worker，所有产品共享文件由它单写；永久owner不变，不另建Role、Issue/PR或验证专项。

沿现成 provider 的最小公共接法为 `CustomCommandTaskKind`、`NewCustomCommandService(nodes, runner, creator, store, dispatcher)` / `RunCustomCommand(ctx,nodeID,command)` / `HandleTask` / `RecoverInterrupted`；日志常量 `contracttask.SourceCustomCommand`。HTTP `CustomCommandRunner` 同签名、`NewCustomCommandHandler(service)`。Web `runCustomCommand(nodeId,command):Promise<Result<TaskRecord>>`；`CustomCommandPanel` 可沿原 panel 模式接 `node: NodeSummary|undefined` 和 `control:CustomCommandControl{command,pending,confirming,error,task,onCommand,onReview,onCancel,onConfirm}`（回调均void；onCommand接string）。Worker对完整调用链负责，普通内部方法和组件接法自主选择；这些接法不设PM落盘依赖。

PM同一产品PR原位整理 `docs/pm/PM13/README.md`、本task，PM00/PM16 README本链，STATUS本能力/缺口、ARCHITECTURE System装配、DELIVERY_STAGES System链、REFERENCES本题依据。另按原Issue精确授权，`docs/pm/PM16/WEB.md` 仅API boundary的runCustomCommand /commands方法行、同节System提交/原Task输出摘要及Tech debt中本单次命令/对应输出缺口；同句与已交#2035两模式升级冲突的旧待办一起校正，保简短当前含义和唯一task链接、不复制完整合同/测试流水，其余Web正文保持。catalog源 `active_function_ownership.csv` 与镜像 `FUNCTION_CONTRACTS.md` 仅授权ID（包括C02-F02/F03）实际受影响 input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract；C01-F07/F34仅CSV called_by_or_actor和对应MD Caller / actor追加C25-F11，与C25-F11.calls及两条direct edge同轮同步，两个provider其他字段/代码/行为保持。不改owner/points/粒度。`active_call_edges.csv`只本接线/日志/Task直接边；`API_COMMANDS.md`只/commands完整合同及本System现状。唯一完整行为落本task；现行摘要替换“任意命令未接”旧结论，保优化/模板/独立NodeIPC及旧rich/其它输出缺口；无变化provider不为形式累加历史验收流水。直接引用一起核，不另建附属文档PR或改通用Role政策。

## Reference 与取舍

按 REFERENCES 实际读取，源码原件/hash在本题 `.local/reference/`：OpenSSH `V_9_2_P1@6dfb65de949cdd0a5d198edee9a118f265924f33` 与 `V_10_0_P2@2593769fb291fe6c542173927698c69e9f9a08b9` 的 `session.c` do_setusercontext/do_child shell `-c`；Debian bookworm bash/dash manpage的-c、管道、重定向与exit。采用原账号shell语义；拒绝自动sudo、固定shell覆盖、PTY/交互、白名单和额外远控平台。本次VM实读Debian12、OpenSSH9.2、root/bash、/bin/sh→dash，源码阅读不宣称Debian13实跑。

`golang.org/x/crypto@v0.54.0/ssh/session.go` 的 Start/Wait/wait/stdin/stdout/stderr：一次exec、EOF stdin、流复制排空、实际exit-status/ExitMissingError与signal合成值分别成立；采用原RunStream/真实exit判据，拒绝零值假成功和重放。React官方 `react.dev@046f17d04295ba047bb5739026b4ac3110f17028` 的 `src/content/reference/react/useEffect.md#fetching-data-with-effects`：cleanup隔离乱序回包；结合现System generation/ref，不引入通用cache层。1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` 的 `frontend/src/views/terminal/terminal/index.vue` executeCommand/batchInput及`terminal/command/operate/index.vue`：采用明确host与textarea文本核对思路，拒绝其PTY/WebSocket、多tab批量、快捷模板/AI与分行trim语义。不复制外部代码；只定向读适用函数，无默认项目不免查。

## 随交材料、PM预先oracle与最小亲验

Worker交一个可运行入口及README/外部input例子到 `tools/pm13-custom-command/`；运行需真实VM、当前normal `web/build-production.sh`生成的新嵌入SPA Controller、freshDB/key和真实browser。Go工具链`/usr/local/go/bin/go`（当前shell PATH无go，命令显式加PATH）、Node/npm可用，Chromium在capi缓存；普通依赖放本题.local，不改变产品dependency。材料接受PM独立外部manifest和新run目录，保存Task/HTTP/SSE/DB/DOM/远端可观察效果原件，不仅输出PASS文本。不要复制历史apt/kernel/Docker大矩阵、旧binary/DB-key或整仓库。

PM在派工前已独立冻结 `/work/xui/.local/pm13-custom-command-2041/pm-inputs-frozen.json`（sha256 `b809612563fcde81c1ff34807ba7f45cae966f2cee3c205aae5aef22bcf525a0`）：新Node alias与远端 `/tmp/xui-pm13-custom-command-2041-pm/`，成功命令包括shell引号/多行、普通含userinfo URI、1700个“界”的无换行长行和stderr无末尾换行；退出23双流；仅本命令SSH子进程断连；真实running/queued在Controller中断后回看。输入不得由Worker替换成其fixture，PM直接观察并判定。

最低亲验：

1. 正常SPA选Node、review/Cancel零POST，再明确确认一次有文件计数效果的命令；原HTTP202/同库Task/真实认证SSH，SQL/SSE/原Tasks逐流连接与独立expected一致，真实exit0及效果恰一次。
2. 另一命令真实exit23双流；一次真实SSH断连有已发生效果但null/unknown，不能报成功/完整输出或自动重试。非法UTF-8/分片完整性以必要producer测试证明，不为形式新增大量远端案例。
3. 原正常提交产生真实running和queued命令，停止旧Controller后同DB/key新Controller/newbrowser回看；旧记录unknown保已录stdout/exit，running效果一次、queued效果零，重开/GET/Tasks无POST或重放。任务/日志以外状态及现schema、原Node/credential/独立配置账本保持，仅本题有意effects变化。
4. 定向Go服务/HTTP/root、REST和System组件测试与正常生产build证明新接线、strict body、shared pending和迟到确认隔离；原Tasks未改，历史已验分页/SSH/其他操作按版本复用。PM读actual diff/provider/consumer、检查材料断言并亲跑以上必要链，证据足够即收口。

Worker首次真实集成用checkpoint给PM，完整材料/提交与明确远端写者移交后delivered并简短自然final。PM独立亲验后能力级checkpoint给Supervisor，完成领域/current/catalog、产品PR验收合并、Worker最新自然completed/error=null/close精确archive与任务树/分支回收，再整体delivered；Supervisor只收PM，不替验Worker。

## 资源和未完成边界

VM `10.1.2.22` 任意用途含破坏/重装已授权，认证只读 `/work/xui/.local/user-resources/node-test-vm-20261012.json`，其ssh_port=0按已核实际默认22使用，不回显或复制profile。Worker开发验证期间是唯一远端写者，交付消息1347已明确停止其Controller/browser/远端执行并移交；随后PM独占写入亲验，亲验执行也已全部停止。不同新run目录与远端效果保旧原件，精确Role/Git收口取原Issue及消息箱。

STATUS指定c002/锁/refs、PM17保全refs/old-stack.bundle、1498、历史树/shared.local和旧已验binary/DB-key/必要原件保持，原失件事实不改写。不需新VM或Docker宿主写入；当前Controller本地只为测试，最终Docker/LAN已有成果按原证明边界复用。

不做优化/模板、N02-F19/N11-F09 Node IPC、终端/PTY、交互stdin、批量/计划、自动重试、通用日志/远控平台或新Task系统；无获准未完成债。未批准额外业务删除；发现关键业务冲突/授权外删除沿Worker→PM→Supervisor报告，其他独立工作继续。普通细节由PM/Worker依据Reference与实际provider解决，不要求用户代设计。

## Worker交付与PM验收

唯一 Worker 从 `df5c0178ac79460ed3265eb5b43cca96462c8fc8` 启动，thread `01a13477-8e89-7673-b9bb-1426992bfdd0`、首turn `01a13477-8f40-7983-8bc8-b6d8d9480b11`；实际核 assigned detached、启动链和 gpt-6.1-sol/high、never/full。创建原件仍在本题 `.local/worker-request.json` 与 `worker-created.json`。已实际获取并集成 v2 `7b9e1aedc65a3e2f0067fd26b86b4a0f3225cbfe`、caller文档 `7f634e18647495e12586b379b7ac6aa210dfc229`；最新PM文档 `279833965754ddd673a9bede60dff5dd87785163` 已完整读变化并 merge 为 `e1b504b4602292f18844aa5db126d6a2419a0891`，原指令均明确handled，产品证明未因纯文档取版重做。

Worker 完整产品提交 `72b57da7`，可运行材料修订 `711054b1bf0e7a65826223f10328dbfc1585b772`：领域service/output、严格HTTP handler、同库单Dispatcher生产装配/启动旧Task分类、System panel/确认失效/共用pending、REST及必要测试全部已完成。[随交入口](../../../../tools/pm13-custom-command/README.md)接受独立外部manifest；Worker 示例与PM原oracle分开，PM hash仍为本页冻结值。无独立branch/PR、无provider重写或其它业务删除。

必要Go四包、System component、REST contract和CustomCommand竞态检查通过；原 `web/build-production.sh` 生成的新嵌入SPA正常包通过。首真实全链 `worker/run-03` 已用原mailbox checkpoint消息1343报告。最终 `worker/run-final-05/result.json` 对固定干净源码 `711054b1bf0e7a65826223f10328dbfc1585b772` 的正常包证明exit0/23、断连unknown、真实running/queued中断后同DB/key/newbrowser从原Tasks回看；SQL/GET/SSE/DOM一致，普通URI/长UTF-8/双流/无末尾换行保留，效果前三各一次、queued零次。独立Node/credential/Draft/Client政策/Node配额/贡献账本及schema前后相等。包sha256 `8915faa02b212a40571ce91366a4c78a94fdb3ecead06b91aaace36da32480eb`，manifest sha256 `78e41be87a56ae597db13c49353274266afde68a11fd29457c4d0ae04d53e0a7`。全部运行原件仅 `/work/xui/.local/pm13-custom-command-2041/worker/`，总入口 `verification.json`，不含认证；旧binary/DB/key、失败运行原件与远端效果目录保留。

本次VM为Debian12/root/bash；真实非0仅保exit与收到的双流、完整性false。`run-final-04`立即杀SSH父进程未传出预期前缀，正确unknown/null，失败原件保留；Worker最终示例留0.2秒发送窗口再杀，PM冻结输入不改，未知只保实际收到输出。断连后原pool可保dead transport，材料正常重开Controller取得新pool，不重放旧命令。最终Controller/browser/本命令及子进程全部已停止，`local-execution-after-stop.json`、`all-worker-remote-execution-after-stop.json` 和最终run远端停止前后原件可核；Worker不再远端写并明确移交PM。固定交付9e31c40f与原消息1347的自然completed/error=null已实际核，验收归档及资源回收事实只记原Issue/消息箱。

PM本人已集成Worker产品与材料、完整检查实际provider/consumer及原Task日志边界，并以派工前冻结manifest直接跑新normalbuild、新DB/key与正常嵌入System/原Tasks。原件在 `/work/xui/.local/pm13-custom-command-2041/pm-run-01/`；包sha256 `e643e1f2343aafa4caddfc688b34844c64cc2b2224eabdacae9ee99e02ce90ee`，运行源码HEAD `f433b177421856bbe2a3c0338859e027fa1743b9`，当时未提交变化仅本题授权文档，internal/web/tools产品树与Worker固定交付一致。PM正常build、Go服务/HTTP/root四包、System组件与REST合同检查通过；Worker竞态和未改的原Tasks分页/SSH及其它操作按已有版本复用。

独立成功命令原stdout5179 bytes（1700个“界”、普通含userinfo URI、无末尾换行）、stderr21 bytes精确一致，exit0/output_complete=true且效果一次；另一条双流原stdout22/stderr21 bytes、真实exit23/complete=false。PM原立即断连命令实际保收到的25-byte前缀及效果一次，结果unknown/null/false；真实running/queued在Controller中断后，同DB/key新Controller和newbrowser回看分别保26-byte原前缀/零输出、unknown/null/false，running效果一次、queued零次。Cancel零POST，五条Confirm各一次202，所有新browser回读零POST；无重试或旧授权重建。

PM独立直接查真实SQLite并核HTTP请求/原GET/SSE/Tasks DOM：九字段经原既有SQL/domain `success`→HTTP `succeeded` 映射一致，payload/有序逐流日志完全一致且单记录≤4096 bytes。15个Task/log外独立表的完整行列/BLOB与完整schema前后保持；Node/credential/Draft/Client政策/Node配额/贡献账本未变。原始输入hash仍为预先冻结值，实际Controller/browser及本命令远端子进程已全停；复核结果为本题 `.local/pm-independent-check.json`。产品PR、合并、Worker精确accept/archive与Git资源尾项沿[原Issue #2041](https://github.com/wcyws/xui/issues/2041)同轮记录，不在current预写未来收口或补独立能力。
