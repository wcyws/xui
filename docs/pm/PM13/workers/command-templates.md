# 正常 System 参数化受控命令模板 — #2250

## 完整能力目标与 owner

管理员在正常 System 选择明确模板及当前 Node、填写参数，核对最终命令（secret 除外）和实际影响，显式确认后单次执行；原 Tasks 显示真实输出、退出或 unknown，同 DB/key 重开可以回看但不重放。实现、接线、必要可运行材料、PM 独立亲验及文档共同构成完整结果，不以 renderer/helper 或自存文本库代替能力。

## 当前产品集成与验收边界

集成版 `57eddd99` 将两模板接回当前 Controller、路由与 System。W 与 PM 在独立真实节点 xnode-3 分时用各自预封的服务名和日志验证。正常 System 预览后取消均零执行，随后各确认一次收到 202。W 的原 Task `4363ee4976ecd77da4cd6c7b6dacf41d` 回读三行日志，PM 的 `4da5f48e651ddcef4f3e4475503443ad` 回读两行；stderr 均为空，真实退出 0。各自同 DB/key 重开 Controller 并用新浏览器回看，SQLite、GET、SSE 与页面对应原 ID，五条日志保留，零重放。PM 核回 27 表结构及预置独立行，两场均验证原节点身份、原服务、数据库及新 SSH 登录并还场。旧六例的 HTTPS 与中断证据仍对应下列原版本。两场使用 Xray 配置的测试 Agent；sing-box 管理 Agent 当前未注册 `system.command`。可运行材料见[本次真实节点入口](../../../../tools/pm13-command-templates/README.md#pr-2334-on-assigned-xnode-3)。

xnode-2 原服务已归位，非冲突排期交主管，两条信任链接的历史归属未知。保留两组原件、冷快照及完整写权归还字段 false。[原机受限保管](https://github.com/wcyws/xui/issues/2250#issuecomment-7298374767)。下列为此前各版、各现场记录。

稳定 `SUPERVISOR` 管理 `PM13-2250`。PM 负责产品集成、独立终验、合并和 VM23 资源管理，直属 `W13-command-templates-2251` 是 VM23 唯一写入者。当前绑定查 role-mailbox 的对应 Role；交接决定 4957、4959 及回执 4968、4969 记录了两次换绑和逐字段保管核回。

**5229 中断恢复验证。** 原唯一 W 仅在 `tools/pm13-command-templates/run.py` 修正中断前的接收判定：从本场事前输入与独立预期核对 held 的准确请求目标和成功记录，按完整记录匹配。带查询的 /held、相似 URL、错误状态及重复实收须可区分。保留原受理 ID、完整实收和同库重开日志比较。PM 复用 `40311863` 包，在另行隔离的 VM22 来宾执行现有完整公开入口，保留原线上服务及测试数据，原机验收沿原门。

**5229 独立恢复实测。** 正式入口 `f31f220e` 复用原 `40311863` 包。VM22 外层实测可用 179 MiB 且正在承载试用，PM 取本人已归还的来宾盘作只读底盘，在 PM 本机使用独立写时复制盘和回环 SSH。新封六例在同一场执行。接收器先记相似路径的 200 和 401；held 受理后准确新增 `request /held?sample=1 status 200`。持久前态为 running（`6adc7dc3f6b7d092f1946bd04d28e131`）和 queued（`abc8ff5caf6b16acba1e1a375e57fedb`）。旧 Controller 退出到新进程启动之间的事务保存 2/0 条已提交日志；同库/key 新 PID 304706→306288，两原 ID 均 failed/unknown、exit_code=null，日志逐条相等。最终 held 实收一次、queued 零次，无重放。未取得 held 远端退出码。新增 6 Task、23 日志；27 张产品表结构、15 张原非空表原行与运行 Node 身份/A 的原合同比较通过。

首次整条命令在归还阶段等待 SSH 读取超过 60 秒，退出 1，已保存原错误。来宾同一归还进程随后写出两步原始收据；PM 独立取回，核静止十组路径和 state.db、信任成员、标准服务/身份、UDS 与新 SSH。还原本场临时登录、正常关机、核回端口关闭、写时复制盘与底盘归档，11:28:23Z 完成本场归还。两在线用户入口仍可读；VM22 继续承载试用，VM23 原门和原机终验继续按原合同。

**5220 已上线并独验。** [System 试用](http://10.1.2.5:18252/system) 的生产源为 `40311863`，公开准备入口为 `91c3d075`，冻结合同为 `b39b6cca`。选 **Journal Demo → 读取 HTTPS 状态**，输入 `https://127.0.0.1:32515/pm5220-larch-[1-2]`、演示账号 `demo` 和公开演示密码 `DemoStatus-2250`。核对框显示版本 2、含 `--globoff` 的完整命令、原 URL 和遮盖的密码。明确确认一次后点“查看原模板任务”。PM 正常浏览器一次预览、一次 run、一次 202；独立接收器只记录一次字面路径的成功 GET，两个展开路径各零。详情同号，succeeded/completed、stdout 为 `200` 加换行、stderr 空、exit_code 0、output_complete=true，全库 Task 2→3。[本次真实 HTTPS v2 Task](http://10.1.2.5:18252/tasks?task_id=360f91f07993161eab23b1a05fb4f915)

PM 与 W 分别在实施前封存本次独立预期。PM 从干净入口新制包，六程序内置源与摘要、四项嵌入资源、Chromium 141 实启校验通过。实际包内 Controller 与接收端已在原试用来宾运行；数据库与 key 原位保留。旧 HTTPS v1 preview/run 与仅端口的空主机分别返回 400，拒绝阶段零新增 Task；DNS 与 IPv6 合法目标预览分别返回 200。旧 HTTPS 与 journal 原 ID 均经 GET 和页面详情核回原版本 1 与原结果。旧 HTTPS、两套来宾及原机六步沿各自版本和场地记录。VM22 继续承载试用，临时部署通道已关闭；VM23 两门和原机终验沿原合同。

**5220 当前合同与版本。** HTTPS 模板 ID 仍为 `https-basic-status`，当前版本改为字符串 `2`；`journal-unit` 继续为 `1`。HTTPS v2 的固定 shell 只在首参数 `-q` 后插入 `--globoff`，其余命令字节、两行 stdin、public/secret 投影、TLS、输出与退出规则均沿用下文历史 v1 首合同。一次确认只对核对的字面 URL 发一次 Basic GET，URL 必须有非空 hostname。新目录、预览、执行、System 与新 Task 均取对应模板版本；HTTPS v1 请求须在受理前拒绝。原 v1 Task 依原 ID、当时版本、命令和结果回看。线上版本以实际部署收据为准。

原唯一 W 在原有产品、测试及运行材料路径完成同一修正，按实际依赖更新 API、领域、System、目录解析、材料与相应定版；原 PM 负责集成、核包和 VM22 独立试用升级。两位作者分别在新位置、实施前由本合同独立封存预期，旧原件按版本保留。核正常页面、单次明确确认与独立接收端原 URL 的唯一 GET、Task 遮盖及真实结果、旧版拒绝、原 v1 历史和空主机。VM23 保管及原机关口见下文。

**5217 试用与交付基线。** 评审范围为 main 合并基点 `7d56105b` 至 `a11768eb`，共 46 个差量路径。产品目录与 `756754bc` 相同，运行入口为 `e25269f0`。管理员可在 [System 试用页](http://10.1.2.5:18252/system) 选 Journal Demo，预览、确认后点击原任务链接。已核 [journal 实际日志和退出](http://10.1.2.5:18252/tasks?task_id=070ad5f2eddfd1b838be36f2c6f75c9a) 与 [HTTPS 状态和退出](http://10.1.2.5:18252/tasks?task_id=1758ccba53ac03b5c56b17e3c2627050)。完整输入及遮盖见本节 5212、5215；六例、重开与独立来宾归还见 5209。VM23 的原对象归属、两步归还、W/PM 原机六步及 PM 终验合并仍待原链。

**Standards。** 复用 5015 在 `70b2e807` 对生产注册、Task 调度、SSH→CLI→Agent、退出分类及同库回看的独核。后续生产差量限于 SystemPage、CommandTemplatesPanel 和 CommandPresetsPanel；当前 client 按 ID 读取目标，有效核对使旧确认及回调失效。快捷面板两个接点分别有 5115、5128 的分工。差量中没有新迁移或第二套执行链。PM 在评审版重跑公开投影、受理与反馈、严格请求解码、生产组合四项 Go 测试，三个包均通过。对 main 的全差量空白检查通过。

**Spec。** HTTPS v1 的单次目标约束与固定命令冲突。领域层接受带方括号区间的查询串，原字节进入两行 curl 配置。固定 shell 未关闭 URL 展开，curl 的 GLOBBING 规则会将区间解释成多个请求目标，无法保证只向所示 URL 发一次 GET。此结论来自产品源和 curl 语义；现有固定演示 URL 实收一次。首合同冻结完整 shell 和两行 stdin，正常入口逐字比较独立预期的 display_command。建议稳定主管裁定加入 `--globoff` 的版本衔接，保留旧包与两位作者原封预期，由原 W 实施、PM 独验。另有独立可修缺项：Go 将仅有端口的 authority 解析为非空 Host、空 Hostname，当前校验接受该值，违反 host 必填。PM 委任原唯一 W 在既有 `internal/controller/systemops/command_templates.go` 与同目录 `command_templates_test.go` 修正此校验，核有效普通主机及 IPv6。原 PR 表单待 Submit，按当前 head 查询 GitHub 全状态尚无 PR 编号。

产品提交 `b039348cf2d61ad21460d51af56bde163c93dac5` 已发布到 `codex/pm13-command-templates-2250`。其 28 个有差量的产品或测试文件和 5 项运行材料已集成，合同的 36 个产品、测试与材料路径均与修正版 `03597f63` 一致。草稿 PR 原请求待 Submit。

管理员在 System 选择已保存的 Node 和模板，核对命令、公开 stdin、执行账号与影响后可取消或确认。确认接入原 Task，结果及日志从 Tasks 回看。normal04 原停点是模板选择超时。修正六字段目录校验后，PM 在本地生产页面实际读到两种模板，HTTPS 预览后取消，秘密输入清空，模板 run 请求和新增 Task 均为 0。原失败和独审出处见下方 SUP4739、4741、4746 记录。

PM 随后用独立的本地 Node 从正常 System 页面确认了一次服务日志模板。请求返回 202，创建一条任务。自有回环端口拒绝 SSH 连接，远端命令没有运行；Tasks 显示失败、结果未知、无退出码。同库同密钥重启后，新浏览器从历史页找回同一任务和四条日志。重启时的另一次连接来自节点轮询，模板没有重放。真实节点的日志输出和命令退出码仍待验证。完整用例及与事前预期的差异见 role-mailbox 回执 4983。

PM 在另行分配的 VM22（10.1.2.5）核实了第一个部署缺项。标准路径的 `xnode version` 返回 `v0.1.6`，查询 `xnode system command --help` 返回 `unknown command "system"`，退出码为 1。现有 CLI 无法把模板命令交给 Agent。本次没有提交网页任务、创建测试服务或读取远端测试日志。SSH、Agent、Xray 的服务状态、进程号与已核文件前后相同，PM 已向稳定 SUP 交回该独立时段。

在随后单独分配的 4988 维护时段，PM 临时装入由产品提交 `b039348c` 构建的 CLI，在标准路径核实帮助中已有 `system command --json`。在役 Agent 的进程文件与安装文件摘要一致，其构建提交 `ccb31c88` 未注册 `system.command`。VM22 有已应用的 Xray 配置、对应配置包和当前策略。新版 Agent 启动即核对这些资料，核对及候选配置检查通过后会停止 Xray、替换活动配置并重启。此次只允许中断 Agent，PM 在切换前停止。网页确认和新增 Task 均为 0，远端日志及退出码仍待验证。PM 已恢复同一原 CLI，复核三个服务的启用、运行状态及进程号、Agent socket 和已核文件，14:28:52 UTC 交回 VM22。

决定 4991 随后分配 VM22 承载独立的 Debian 12.15 来宾。PM 在来宾安装产品版 CLI、Agent 和 Xray 26.7.28，自建服务产生两行已知日志。生产 System 页面预览后只确认一次，返回 202，创建唯一 Task `83578ba56902043bff8a90e9096e6331`。Tasks 页回看同一记录，stdout 按顺序完整显示 `PM4991-journal-first` 和 `PM4991-journal-second`，远端子命令退出码为 0，输出完整。页面状态为 `succeeded`，检查脚本事前预期为 `success`，首次断言失败保留；PM 从首次记录独立核回，没有重跑。来宾已关机，PM 封存系统盘，关闭转发并核回 VM22 外层原服务，14:45:33 UTC 交回本段写权。这是单独的真实日志用例。

决定 4995 的独立 HTTPS 用例使用上述来宾盘的副本。生产 System 页对正确凭据、错误凭据、连接被拒各预览并确认一次，各生成一条 Task。Tasks 页的状态输出和远端 curl 退出码依次为 `200 / 0`、`401 / 0`、`000 / 7`，三次输出均完整。接收端实收两次请求；第三条 Task 的 stderr 只有 `HTTPS request exited 7`。公开预览及 Task 的密码位置均已遮盖；核对页面、任务事件、数据库和 Controller 日志，未见所查密码及其变体或测试响应正文。PM 已封存首次结果，关闭来宾和连接，核回外层原服务，15:07:53 UTC 交回 VM22 本段写权。本组独立记录不计入两套完整六步。

回执 5000 核实了三个 HTTPS 终态在同库同密钥的新进程和新浏览器中均可回看。原四条 Task、21 条日志逐行一致。一次 SSH 节点快照轮询连接被拒；工作副本中快照表从一行变零，原因未核。该轮接收端已关，新请求数不可观察。

回执 5064 在另一座 PM 自建测试库核实了一次普通轮询的影响。同库同密钥重开后，指定 Node 的回环连接被拒，生产轮询按 node_id 撤销最新就绪样本。`node_snapshots` 中该 Node 的唯一 ready 行由一行变零；本地 AFTER DELETE 观察表新增一行，节点 ID、原状态和观测时间与删除前完全相符。同节点的一行原始观察、两行含 BLOB 的历史、节点配置、凭据及其他产品表逐行一致。节点卡片在缺样本时显示 unavailable 的依据仅为源码。5000 场其余 27 张表一致，但缺少当时写入与被删行的对应证据，确切原因仍未知。正式六步第 5 步遇到非空快照前态变化，仍按原全行比较记录首个分歧，同时保留其他独立表的实测结果。

回执 5003 记录了另一次在途用例的首个分歧。第一次网页确认返回 202，创建 Task `3c4e9625144e4de6c7337e45ca95c1cf`。约八秒内本地未读到接收回执，第二条未提交。随后接收端原记录确认第一条已认证到达一次，写回时连接断开，第二条零次。Task 最终为 `failed/unknown`、无退出码、输出不完整。该场没有取得同期双任务前态，也未做强制中断或重开。VM22 已于 15:42:18 UTC 归还稳定 SUP，本次未知请求保留原状。

回执 5013 记录了接任 PM 在独立来宾用新输入执行的第 4、5 步。正常 System 页面各确认一次，同一 Tasks 列表显示 `a7597c15753d3d5c6090e3a4097ccfcb` 为 running、`09b87bb95d47163613b54e77264daa12` 为 queued。接收端仍持有第一条已认证请求，分项实收为 1、0。PM 强制中断本题 Controller，用同一 DB/key 启动新进程、新浏览器，按两个原 ID 回看：均为 failed/unknown、command.process_interrupted，无退出码，输出不完整；第一条已提交的两条日志逐条保留，第二条日志为零。接收端结束持有后实收仍为 1、0，第一条远端子命令的实际退出码未知。28 张表结构一致，除 tasks 外其余 27 张表全部行一致。该库尚缺完整六步所需的非空独立业务数据。VM22 于 16:11:38 UTC 核回并交还稳定 SUP。

回执 5024 核实第 2 步的两项正常页面操作，运行材料版为 `e34a9137`。在本地生产 System 中，预览后修改 HTTPS 用户名再改回，或切换到另一个已保存 Node，旧确认均不可用。每项实得一次预览、零模板 run，Tasks API 及 SQLite 全表均核回零新增任务。准备时首次读取 Tasks 遗漏 limit 的 HTTP 400 已保留。生产 AppShell 采用同一模块级 restApiClient；同一挂载页面更换实例只有组件注入证据。刷新和重挂不计入此次覆盖。

第 5 步的中心库比较覆盖 Draft、Binding、已应用 revision、加密凭据 BLOB、执行 Node 的 host trust、保护 Node 的 A 配额配置及关联 client 的 B 水位、用量、贡献历史和旧 Task/日志。原材料只在安装后单读测试 Node 身份，缺少该 Node 身份与 A 实际计数的前后比较。材料版 `ba255555` 通过生产仓库在临时 Node 库给同一身份写入上行 120、下行 80、周期用量 200。在首次 Controller 启动前及新进程回看后，normal 核对临时 Agent 实际打开的数据库，保存并比较身份、该计数行及原始计数基准。原安装的静止回置与恢复启动仍分别取证。

W 在新本地库以生产 Agent 跨一次定时检查，两次采集一致。PM 用独立新库运行同一 seed、采集和比较，修改无关元数据后比较通过；在两个副本分别改身份、改周期用量，两次都检出变化。PM 的持库进程是本地 SQLite 进程。两组结果只覆盖本地数据保全接线，现场同库重开仍随各自完整六步验证。5000 的快照少一行原因仍未知。

回执 5035 记录了现任 W 自有的六例本地准备。W 于 2026-11-21 17:06:46 UTC 封存输入和手写预期。旧入口先拒绝当前身份；首批构建虽退出 0，三个程序却记录了外层仓库版本，W 已保留该批。合格批次于 17:10:58 UTC 完成。安全收据逐个记录六个程序的 SHA256、Go 1.25.0 和源版 `2f37142f`，另有 Controller 内四项生产 SPA 资源及 Playwright 1.56.1 实际启闭 Chromium 1194（141.0.7390.37）的记录。PM 核了收据、时序、源树及公开补丁。安装摘要来自公开样例，现场匹配仍待核。

首次集成核验发现 prepare-only 入口的源版本冲突。W 采用本地适配副本构建。若把同一补丁直接合入原路径，未提交时工作树检查会拒绝，提交后新的 HEAD 又不等于写死的 `2f37142f`。该提交内的原脚本仍要求旧 W 身份。W 已有本地准备包；这份差量尚不能作为干净提交上的公开复用入口发布。PM 将该来源冲突交稳定 SUP 决定下一段。原现场运行门和归还条件另依原合同。

回执 5041 已解决上述入口版本冲突。集成提交 `59419fb1` 纳入 W 提交 `6e008bda` 和固定构建提交 `2f37142f` 的历史。公开入口 blob 为 `c0cb8bf6`，五份材料树为 `51081f89`。从原分支干净检出，按材料 README 调用 `--prepare-only`。任务私有父目录须为本人所有、权限 0700，并与原 assigned 一样在本地 Git 排除 `/.local/`（普通新克隆可在 `.git/info/exclude` 添加此行）。入口先核本提交与固定版的产品、seed、SPA、依赖和测试材料对象，再按实际作者、合同与产物版本检查本人准备包。

W 从干净提交首次复用 5035 原包，退出 0；六件产物的内置版本和摘要、Controller 内四项页面资源、浏览器文件和既有启闭记录均核回。本轮没有重新构建或启动浏览器。PM 在无共享对象库的独立单分支检出，首次因默认克隆显示未跟踪的 `.local/` 被干净检查拒绝；采用原 assigned 的本地排除后，公开入口拒绝不完整包，新根从固定提交检出完整源码，在首次 npm ci 安装前按验证设计停止。此项采用公开示例核调用，不计入两套独立六步。5035 首错、原 VM23 两步归还及现场权限另依原合同。

回执 5048 补齐第 4、5 步的中断日志保存点，材料版 `c8ed5311`。旧 Controller 退出后、新 Controller 启动前，入口按网页实际接受的两个原 ID，在同一只读事务中保存持久任务状态及全部日志行，核 running/queued。新进程启动后，按同两 ID 保存 failed/unknown 状态，依序比较每行的任务 ID、序号、流、来源、消息及创建时间，原空列表也须保留。中断前两次 HTTP 读取和接收端观察各记各自的时间。

W 在新本地库调用实际恢复函数，两个任务前后均为 3/0 条。PM 独立新库在写入进程退出后读到最后提交的第 3 条，未提交的第 4 条未进入保存点；用本地 SQL 设置恢复后的状态后，完整行和空列表比较通过。分别删除末条、改时间戳、改序号顺序、向原空历史追加日志，四项均被检出。上述条数是各自本地实测值。5013 来宾场原有 2/0 条另行保留；本段未进行整场或 VM 操作。

回执 5054 订正 5049 对 Tasks 页面编号的说明。旧材料把用于导航的输入 ID 写入回看 JSON，空日志时也没有 log 事件可供核号。材料版 `f542f80c` 在每例回看时从已保存的生产详情 HTML 取可见 id 项，并从 SSE 取每条 task 事件的 id。前者必须恰有一个，后者至少有一条，两处均须与该例原 ID 相符。

PM 在新本地生产 Controller 数据库写入两条已知 ID 的测试记录，使用原浏览器 read 路径打开嵌入式 Tasks 页面。对第一条 `5d6e69f48c3f4c8c9ab9d06065e13d3f`（一条日志）和第二条 `20742f27169c402d86b9db164ac48233`（零日志），集成入口均从真实详情和 SSE task 事件各读出一次预期编号。本轮仅验证回看，未执行模板或现场中断；5048 的日志保存点及其独立结果沿原记录。

回执 5059 补齐历史 Task 的参数和终态校验，材料版 `3a3fd514`。原浏览器逐项核过九个预览字段才确认。新入口将其中八个应持久的公开字段与同一原 ID 的受理及终态记录逐项比较，SSH 用户名只用于预览。终态分别核任务行状态及 payload 的 outcome、exit_code、output_complete、error_code；具体错误码按原产品的用例分类核实，保留独立封存原件。SQL、GET、详情和 SSE 的实际值及双流输出先保存再比对。

PM 用本地 SQL 测试记录、生产 Controller 和真实浏览器验证。401／退出 0 的记录在库为 success，对外为 succeeded，领域结果 completed；拒连／退出 7 为 failed、command.nonzero_exit；中断排队记录为 failed/unknown、无退出码、输出不完整、command.process_interrupted。对同一原 ID 分别注入共同错 URL 和与 completed 冲突的失败状态，即使各读面一致，集成比较仍分别拒绝。首个测试库误写公开状态 succeeded，SSE 未收尾并超时；已留存首错，在新根以正确持久状态取证。本次读面证明不计作模板执行或独立六步。

决定 5068 分配的 VM22 独立来宾场使用产品 `b039348c` 和 PM 在 5015 事前封存的六例、非空库及密钥副本。正常 System 页面取消、参数改回及换 Node 后均无模板 run，首个确认前全库任务数及接收端计数不变。六例各确认一次，各得一个不同的 202 原 Task。服务日志两行与预期逐字节相符；HTTPS 正确认证显示 200、退出 0，错认证显示 401、退出 0，拒连显示 000、退出 7，安全 stderr 相符。每例的公开参数、状态、结果和原有双流日志均从 SQLite、GET、SSE 及真实页面按各自实际字段核回。

在同一 Tasks 列表，`4e29b93511908fff940eb3be160f98c5` 为 running、`cff8af0b12a79d570a72a84bf5e1b7ef` 为 queued。接收端实收分别为 1、0，来宾观察到 root curl。强制结束本场 Controller 后，同一读事务取得原 ID 的 2、0 条有序日志；同 DB/key 的新 Controller 和新浏览器核回六条原 Task。两条中断记录均为 failed/unknown、无退出码、输出不完整，已提交日志逐项保留。接收端最终只有正确认证、错认证、held 各一次。原 curl 后来已消失，其退出码未知。

中心库 27 张产品表结构及列相同，原 15 张非空表的独立行、关系和 BLOB 均保全，旧 Task/日志仍在；新 Task 6 条、日志 23 条。原为空的轮询观察、就绪快照、流量历史分别新增 1、1、2 行。测试 Agent 实际打开的 Node 库身份及 A 计数前后一致。106 份公开读面取证及 SQLite Task/日志核过秘密原值和编码变体。来宾原库经静止回置、摘要和文件属性核对，恢复后原 Node 身份、SSH、Agent、Xray 和 UDS 均核回。来宾已关机；2026-11-22 01:19:06 UTC 外层三服务、进程和监听核回后交还 VM22。

本场实际连接为经 VM22 转发的隔离来宾，使用来宾原已标准安装的产品副本及本次测试密钥。封存指定的 VM23 地址、原安装和现场认证仍待原场；同挂载 client 换代沿用组件证据，取消期间的 SSH 未独立逐次计数。原合同的 W、PM 两套 VM23 六步及 PM 终验合并仍待完成。VM23 两条 trust link 的最终位置未知，恢复执行门、写门及 `writer_returned` 均为 false，全部历史 held 和首失败继续保全。归还顺序仍为先比对静止数据回置，再核标准服务恢复与写权交回。

回执 5073 记录了 W 在 VM22 新建 Debian 12.15 来宾的独立六例。W 使用本人 5035 封存的输入和预期，在来宾实际执行标准安装；复用五件原构建产物，另编连接本场来宾的 Controller seed。来宾临时 Agent 单元保留标准启动命令，测试期间移除了自动带起 Core 的依赖。W 用本场私有驱动调用原公开浏览器步骤和比较函数。PM 核实 W 的 `480fb64e` 与正式 Task 基线 `e26ad42b` 的五份材料相同；此次没有发布通用的来宾 normal 入口。

六个原 ID 各一次确认和 202。W 的服务日志三行逐字相符，三个 HTTPS 结果分别为 200/0、401/0、000/7。W 分别 GET 到在途和排队状态；旧 Controller 退出后、新进程启动前，同一读事务取得原 ID 及有序日志 2、0 条，复开后逐字段相同，两项均为 failed/unknown。接收端三次请求中在途一次、排队零次；远端在途命令退出码未知。新增六条任务、23 条日志；27 张产品表结构、原 15 张非空表的独立数据和 BLOB 均核回。运行 Agent 的 Node 身份及 A 行相同，上行 120、下行 80、周期 200。取消时的 SSH 未逐次归因；同挂载切换 ApiClient 沿用组件证据。

首次外层软件源连接失败、首次来宾初始化盘未被识别等准备差异已保留，均早于首个业务请求。W 核回静止安装的十组路径及原库，恢复原服务、Node 身份、SSH 和 UDS，再关机、归档两张停机盘、移除临时目录与转发。外层三项原服务、监听和十一项文件核回。W 于 2026-11-22 01:38:49 UTC 向 PM 交回 VM22。PM 依据具名收据复核并向稳定主管交回本场使用权。两套独立来宾结果分别留在 5070、5073；VM23 原机保护条件、两步归还及产品终验仍沿原合同。

决定 5074 之后，独立来宾正常入口已在材料提交 `83465c01`、归还修正 `e554488d` 集成。按 [运行材料 README 的独立来宾说明](../../../../tools/pm13-command-templates/README.md)，从干净提交调用 `run.py --guest-profile PROFILE --prepared PREPARED --case-file CASE --run NEW_LOCAL_ROOT`。调用者须持有本场单写分配、自有固定 SSH host key 的回环转发、已标准安装并运行 SSH/Agent/Xray 的独立来宾、可核准备包及事前封存的新预期。归还外层资源由本场持有者执行。历史 VM23 入口仍取原身份、原账和现场门。

PM 从干净的 W 提交 `042a1e0e` 首用该命令。六个新原 ID 各获一次 202，从同库新 PID/新浏览器按各读面核回。两行服务日志逐字节匹配；HTTPS 为 200/0、401/0、000/7。在途 `c500c959f3c032a0d7921be9782e1fe3`、排队 `ca76922beaa8cb5b466bd794c62c1bb0` 在停机保存点为 running/queued、已提交日志 2/0，重开后均为 failed/unknown，日志逐行相符，退出码未知。实收三次，在途一次、排队零次。新增六条任务和 23 条日志，全部原独立业务行/BLOB 及运行 Node 的身份/A 行核回。

本次整条命令首次退出 1，发生在六例完成后的归还比较。Debian 刷新信任库时删除了入场时已悬空的两个原链接，成员集合出现差异。PM 保留失败日志与原运行根，在同一来宾从干净修正 `57dc42d5` 单独续行原 `GuestVM.restore()`；修正依据原目录清单、已缺失的链尾及链接自身属性接回两个原名，再通过完整比较。静止十组路径及原库、原服务/身份、SSH 和 UDS 均核回。仅 PM 写入本次 VM22，来宾关机、盘和串口归档核摘要、转发及外层临时目录清理完毕，01:55:26 UTC 核回外层原基线并交还主管。本次证据分为同一场的首次六例和修正后归还两段；最终材料的六例主流程沿首次实测，无第二次整场。VM23 原机、两步归还和产品终验另循原合同。

5088 后，PM 在本地生产 System 复现两条重启确认残留的操作顺序。在 `febf24bd` 对应页面先核对重启影响，再选择日志模板；或先选模板、核对重启影响，再编辑服务名。两次均在再次核对模板前观察到一个可见、可用的旧重启确认按钮。产品修正 `c5dc7d9b` 在两个模板处理器同步使旧重启回调失效，并清除渲染的确认状态。PM 从该提交重建生产 SPA、嵌入 Controller，在新的本地测试 Node 上实测，两条顺序的旧按钮均从 1 变 0。两版各例均能继续核对模板，只有一次 preview POST，取消后零新增 Task；重启与模板 run 请求均为零。定向组件测试通过，包括旧回调失效和反向操作覆盖。较广的 SystemPage 测试在修改前后都因旧正则 `late` 匹配 `template` 而失败。

既有来宾准备包固定源仍为 `2f37142f`，其中的 System 页面早于此修正。PM 在修正版直接调用材料的构建输入比较，实际返回 `current build inputs differ from the pinned source`。已发布的 `febf24bd` 自带原版本入口与既有实测；修正版准备包和来宾入口的固定源更新交主管决定。本次只验本地页面。

决定 5092 将公开准备包固定到已实测的产品源 `c5dc7d9b`，准备合同为 `b958ea4d`。PM 从已发布的干净入口 `5b08d2ac` 使用本人封存输入和全新私有目录运行 `--prepare-only`，首次退出 0。六件 Go 程序的内置版本均为该固定源、工作树干净，文件摘要与清单一致；其中已审 Controller seed 源对象为 `00f9392b`，来宾入口直接消费包内该程序。实际 Controller 中的 HTML、JS、CSS 和 favicon 四项均与本次构建字节相同。包内 Playwright 1.56.1 启闭 Chromium 141.0.7390.37 成功。

PM 直接启动该包内 Controller，在新本地库保存测试 Node。两张独立页面各先核到一个可用的重启确认；选择日志模板后，或编辑已选模板的服务名后，旧确认均变为零。两次均可继续核对模板并取消，各只有一次 preview POST，重启请求、模板 run 与新增 Task 均为零。旧包和六例、归还结果仍归各自已记录版本；本次新版包验证覆盖准备和上述两项本地页面行为。

决定 5101 的修前实测使用上段新包：在正常 System 核对升级影响后选择模板，或核对升级影响后编辑已选模板参数，两次均留下可见且启用的旧升级确认。PM 另实测自定义命令核对后编辑模板参数，旧命令确认也仍可用。各次在再次核对模板之前 POST 为零。正式产品 `d82d3001` 在这两个事件同步清除当前确认的引用和页面确认状态。选择模板补齐升级、内核安装、默认内核；编辑参数还补齐自定义命令、网络调优、清理和 DD。定向组件测试覆盖十个新增组合和同次更新内的旧回调，保留正常表单输入与模板核对。PM 从该产品提交重建嵌入 Controller，上述三条页面路径的旧确认均从 1 个变为 0 个，随后各一次模板 preview 并取消，零执行、零新增 Task。

公开入口 `9c0c4e5f` 固定构建源 `d82d3001`，准备合同 `b92a82e1`。PM 从已发布入口的干净检出首次在新目录实际运行 `--prepare-only`，六件程序的内置提交和摘要、完整构建输入清单、已审 seed 对象及四份嵌入页面资源均核回。直接启动新包内的 Controller，以新本地 Node 再验升级确认后的选模板、编辑参数，两次原确认均消失，各一次正常 preview 可取消，升级及模板 run 请求、全库新增 Task 均为零。本次为本地确认交互与包验证，旧六例、归还、现场条件及未知按原场记录。

5108 后，PM 用公开入口 `9c0c4e5f` 所制的 `d82d3001` 包内 Controller，在本地正常 System 对 `https-basic-status` 做了一次预览和一次取消。新 Node 的回环 SSH 端点逐次记录 TCP 接受与 SSH 客户端标识；独立 TLS 端点按路径计数。页面前分别用一次 SSH 标识和一次 HTTPS 对照 GET 验证计数有效。核对前、核对对话框显示后、取消前、对话框关闭后，SSH 接受累计均为 4，业务 URL 实收累计均为 0，全库 Task 数均为 0。约 111 毫秒的预览窗口只有一次 preview POST（200），约 57 毫秒的取消窗口没有 POST，密码栏已清空。两段的模板 run、SSH 连接增量和新增 Task 分别均为 0。

四次 SSH 接受均早于预览：一次为对照，两次发生在页面就绪前、具体调用来源未定，最后一次在预览前约 37 毫秒，和同一 Node、端口的后台轮询握手 EOF 日志对应。端点只读客户端标识即关闭。四个边界数据落盘后，观察器等待 Node 浏览器驱动退出超时，未取得原拟的下一轮轮询和末次对照；已核 Controller 关闭及三个本地监听解除。首次交互未重做。此结果补充本包此场的第 2 步，旧来宾取消期间的 SSH 归属仍按各自原记录。

决定 5113 的首份正常页面观察使用包内 `d82d3001` Controller、新本地库及 PM 自建的一条快捷命令。选择该记录后，核对日志模板前两个最终按钮均不存在；模板 preview 返回 200 后，“确认执行模板”可见且启用，“确认删除”仍不存在。点击“删除快捷命令”打开记录的删除核对后，两个最终按钮各一个，同时可见且启用。PM 依次取消删除核对和模板核对，两按钮均消失。观察段只收到一次 preview POST，打开删除核对与取消均未新增请求，模板 run、DELETE、全库新增 Task 均为零，原快捷命令仍在。

此顺序与本 Task 要求的确认互斥冲突。`web/src/features/system/CommandPresetsPanel.tsx` 在选中记录后自行设置 `deleting`，当前对父页面只提供载入命令的 `onLoad`。`web/src/pages/SystemPage.tsx` 持有模板确认及其失效函数。要在进入删除核对时可靠撤销旧模板确认，需要子面板通知父页面，并由父页面同步使模板确认失效，配现有定向组件测试。子面板原归 #2235（集成 owner `PM13-2235`），未列入本题 31 个产品/测试路径。已交稳定主管裁定这一文件的写入分工；截至本次观察未修改产品。

决定 5115 的单文件增授已随 `17d39b72` 发布并由原 W 取得。集成产品 `a460c08e` 在快捷命令子面板实际进入所选记录的删除核对时通知 SystemPage，父页面调用原模板失效函数。定向组件测试核到旧确认回调立即失效，迟到的 preview 在取消删除核对后也不会恢复确认；原选择、记录及重新核对模板的操作均保留。

PM 从干净的 `a460c08e` 重建嵌入生产 Controller，在新本地库自建一条快捷命令，沿 5113 同一顺序复核。按“确认执行模板 / 确认删除”计，可见且启用的按钮依次为 0/0、1/0、0/1、取消后 0/0。唯一请求为模板 preview POST（200）；打开删除核对及取消未新增请求，模板 run 和 DELETE 均为零。快捷命令完整数据库行前后一致，全库 Task 数 0→0。公开准备入口仍固定于 `d82d3001`；修正产品上的构建输入校验实际报告与固定源不同。本次修后实测使用从集成源重建的 Controller。

决定 5120 将公开准备入口定版为 `d68f69e9`，产品源为 `a460c08e`，准备合同为 `17d39b72`。产品源与准备合同的正式 Task 对象同为 `62f8aa29`，Controller seed 对象为 `00f9392b`。PM 从已发布入口的干净检出，在本人新目录首次运行 `--prepare-only`。六件程序的文件摘要均与清单相符，均带产品源 revision 和干净标记；包内 Controller 实含四项 SPA 资源。完整构建输入清单 SHA256 为 `01b5fa0b11409f2ee66ba38993e8d2fba45284d890e7e4d540d93c0a9e8767ef`。

PM 实启该包内 Controller，以 Chromium 141.0.7390.37 在新本地库先核对模板，再打开所选快捷命令的删除核对并取消。“确认执行模板／确认删除”可见且可用的按钮数依次为 0/0、1/0、0/1、0/0；一次模板 preview POST 返回 200，打开删除核对及取消各新增零请求，模板 run 和 DELETE 各零次。全库 Task 0→0，唯一快捷命令整行相同。本场仅覆盖上述顺序；旧包首败、旧场六例及原机归还各依原场记录。

决定 5126 首次反向实测复用 `d68f69e9` 入口的 `a460c08e` 包。PM 在新本地库先打开已选快捷命令的删除核对，再核对模板。删除框显示的名称和 ID 与创建收据及库中所选行一致。按“确认执行模板／确认删除”记录可见且可用按钮：起点 0/0，打开删除 0/1，模板 preview 返回 200 后 **1/1**，取消模板 0/1，取消删除 0/0。四段新增请求依次为零、一次 preview POST、零、零；零模板 run、零 DELETE，全库 Task 0→0，原快捷命令整行相同。首差异是模板核对成功后原删除确认仍有效。SystemPage 的 `reviewTemplate` 建立新模板确认，子面板仍持有所选记录的 `deleting`，两者仅在打开删除核对方向有失效通知。反向接点需由主管裁定子面板单文件分工，5115 许可仅含原方向。本场止于观察及取消。

决定 5128 的反向接点授权 `0caf5bd7` 已由原 W 取得，修正集成到产品 `2ce8be59`。有效模板核对在发起 preview 前撤销当前快捷命令删除核对；每次打开删除核对有独立的确认对象。组件回归验证：同一次更新、预览在途及重开同一条记录时，旧删除回调均不会写入；原选择、未保存草稿和一次读库保留。原正向失效及 #2235 的取消、按选中 ID 删除后回读测试均通过。

PM 从干净的 `2ce8be59` 独立重建嵌入 Controller，在新库先打开准确名称及 ID 的删除核对，再核对模板并取消。“确认执行模板／确认删除”可见可用按钮依次为 0/0、0/1、1/0、0/0。一次 preview POST 返回 200，打开删除核对和取消模板各新增零请求，零模板 run、零 DELETE；全库 Task 0→0，快捷命令整行一致。旧公开入口 `d68f69e9` 的固定产品源仍为 `a460c08e`，其反向 1/1 首败保留。本次验证用单独重建的 Controller；新版公开准备包尚未制作。

决定 5134 的公开准备入口 `4e0d5a0d` 固定产品 `2ce8be59` 和准备合同 `0caf5bd7`，两者正式 Task 对象为 `4ed3984b`，Controller seed 为 `00f9392b`。PM 从已发布的干净入口在本人新目录首次运行 `--prepare-only`，核回六件程序各自的摘要、源版本和干净标记，并在包内 Controller 中逐项核回四项嵌入 SPA 资源。完整构建输入清单 SHA256 为 `f0785de05a59c70c20121c7a9c220025dda46cbb4f0392b46743b505cfe96068`。

PM 在新本地库直接启动包内 Controller（SHA256 `4ae7ddee0729990471668224fab24303b58c6523fa283e2ee1bd8db3bdb015c1`），用 Chromium 141.0.7390.37 打开所选快捷命令删除核对，再核对模板并取消。删除框名称及 ID 对应所选整行；“确认执行模板／确认删除”可见可用按钮为 0/0→0/1→1/0→0/0。三段依次新增零请求、一次 preview POST（200）、零请求，模板 run 和 DELETE 均为零，全库 Task 0→0，唯一快捷命令整行相同。旧包反向 1/1 首败与先前独立重建所验结果各依原版本保留。

决定 5140 核预览目标整行。在 `4e0d5a0d` / `2ce8be59` 包内正常 System 中，PM 先保存目标行，再与独立预设 alias、建 Node 受理 ID、host 及非默认 SSH 端口 24471 比较，整行相等。一次 preview 200、取消零请求、零 run、全库 Task 0→0。原浏览器只检查 host 后的冒号，材料未核端口。原唯一 W 在既有 `run.py`、`browser.mjs` 范围内，接入两种正常入口实际交给 Controller seed 的 SSH 端口，按精确目标整行核对；保持公开业务输入。浏览器属于固定构建输入，发布时须核原固定源兼容性，来源变化交主管裁定。

5140 的目标整行检查已在 `f9700340` 集成。历史 VM23 的 seed 与浏览器同取 SSH 端口 22，独立来宾同取连接配置的 `ssh_port`；Controller 监听端口仅用于访问页面。完整固定输入相对 `2ce8be59` 仅变更 `browser.mjs`。旧来源检查按预期拒绝；正式入口 `3f53d7bb` 固定 `f9700340` 及准备合同 `4469e693`，原 seed 对象 `00f9392b`。PM 在干净检出和新目录首次制包成功。六件程序的摘要与 VCS 源版本、Controller 中四项嵌入资源均已独核；构建输入 SHA256 为 `a0a6aa2ee706272f1d5e87d963ae52dcf9354c88d67fdc308c5c7e71c7d96a09`。

PM 用该包内 Controller、新本地库和正式 browser 的 cancel 路径，以另一组独立 Node 输入验证。预期端口 25379 与页面目标整行相符，浏览器退出 0，取消零请求；同一行仅改预期端口为 25380，浏览器在确认前以目标行不符退出 1。两次各一次 preview 200、零 run，全库 Task 0→0。初次采集误取建 Node 响应的小写 id，在打开页面前停止；保留该根后按实际 ID 字段完成首场。两种现场入口的传参由源码核实，本场只运行本地生产页面。

决定 5149 复用 `3f53d7bb` / `f9700340` 包。PM 在新本地库预设 SSH 端口 A=26471、B=27489，保持原 System 页面挂载，在第二个正常 Nodes 页面仅修改同一 ID 的端口。首次预览 A 返回 200；Nodes 的一次 PATCH 仅含 `ssh_port: 27489`，返回 200、原 ID 及 B。刷新前原 System 仍显示 A，显式 Refresh 后 GET 列表返回同一 ID 的 B，旧核对框及最终按钮均由一个变为零，选中 ID 保留。重新预览返回 200，先存可见原文再核同一别名、ID、host 及 B 整行相符，取消零请求。System 本场只有首次页面导航，各段模板 run 均为零，初始、A、保存、刷新、B、取消六处 SQLite 全库 Task 计数均为零。

决定 5151 复用同一公开包 `3f53d7bb` / `f9700340`，在新本地库先于 System 选好 Node 和日志模板，尚未预览。第二个 Nodes 页面仅 PATCH 同一 ID 的 SSH 端口 28431→29547；HTTP 200 和预览前 SQLite 已保存行均核到 29547。原 System 保持挂载且未点 Refresh，此时才首次核对。一次 preview POST 返回 200，首次确认框的完整目标行仍显示 28431，“确认执行模板”可见且可用。该行先保存，再核别名、受理 ID、host 均一致，仅端口与已保存目标不符。仅取消，零取消请求、零 run，四个阶段全库 Task 均为零。此时服务端 preview 投影九字段，无 host/SSH port，页面目标行使用原 System 列表中的 Node。管理员主动核对时会看到过期端口；实际执行端口未测。首差交稳定主管处理。

决定 5154 的集成产品 `91ae4926` 在每次有效主动核对时先用当前 client 的 listNodes 按所选 ID 取回保存目标，再取同次九字段 preview；两者齐备且原核对仍有效才显示确认。目标行来自新读取，账号来自 preview，原选择及列表用于代际隔离。定向组件覆盖同 ID 的新目标、读错、缺 ID、读取期间编辑失效和旧回调。PM 从干净发布入口 `7b8f7363`（准备合同 `d64f05c2`）真实制包，核六程序源版本和摘要、四项实际嵌入资源及原 seed，完整输入 SHA256 为 `ad63cf1861ef046598e57d1fbfd268574c125b3d970fbcfd6ae3e6fe1bd57139`。

包内 Controller 的正常两页独验：PM 在新库预设 A=30241、B=31643，System 选好 Node 与模板；另一页仅 PATCH 原 ID 的端口，响应及 SQLite 均为 B。保持 System 挂载，无刷新或重新导航，首次核对先 GET /api/v1/nodes（200，同 ID、B），再 POST preview（200，九字段）。先保存可见整行和按钮，后核精确目标等于 B，确认可用。仅取消，零取消请求、零模板 run，选择、保存、预览、取消四个边界全库 Task 均为零。旧包首次显示 28431 的实证按原版本保留。

决定 5163 的单文件测试修订已集成到 `b18d9df6`。原完整 SystemPage 组件测试退出 1，原第 141 行广匹配命中模板文字。PM 从干净集成提交独立运行整文件：双击仅一次 apt 请求，切离 Node 后迟到结果的受理段落和原 ID 链接均不存在；同一返回记录交给真实 SystemPageView 时，两项均出现，链接为 `/tasks?task_id=late`。上述断言全部通过。下一独立首错在当前第 169 行（基线第 146 行）：更换 client、Node 列表尚在读取时，断言所有 select 数应为 0，实际为 1；保留的是 `command-template`。整文件退出 1，尚未处理第 170 行旧来源返回，文件末尾 PASS 未到达。命令模板定向组件整文件退出 0。该 select 数断言来自 PM13 apt #2020 / PR #2021，System 永久领域 PM16；交主管裁定。仅测试变化也使本提交的原固定源检查拒绝，历史入口 `7b8f7363` 仍对应 `91ae4926`。

决定 5168 已以 `315215de` 修订 System 来源切换用例。新 client 的一次 Node 列表读取保持未决时，页面没有 `#system-node` 或 apt 启动按钮。旧 `old-source` 受理返回后，页面仍不能启动 apt，受理段落和指向该 ID 的链接均不存在；切换前后的 apt 请求总数均为两次。PM 从正式提交独立运行完整 SystemPage 文件，已越过此前第 169 行首错，完成第 671 行所报 DD/recovery/System 共用请求窗口、迟到隔离，打印第 673 行 PASS 后退出 0；命令模板定向测试也退出 0。并行首次运行有 WebSocket 端口占用提示，单独复跑整文件退出 0、无该提示。

公开准备入口 `92aaebd6` 固定源 `315215de`、合同 `88c89282`。相对 `91ae4926` 的完整构建输入仅 SystemPage 测试改变，生产、两 seed、浏览器驱动相同。PM 从干净发布入口首次构建并核六程序实际 VCS revision、摘要和四项嵌入资源，再用相同作者、输入及根调用，实际复用且清单一致。完整输入 SHA256 为 `25752f6f90cb7aac610b6fe8638b85830f14bb3ae8856d2e8e12fa8821fe59b3`。此前首败与 NodeDD #2184 各沿原记录。

决定 5177 的普通 journal 提交材料已在 `4234a75f` 接入真实链接点击。公开入口 `3ed99f5c` 固定该源与合同 `722156b3`，相对 `315215de` 的构建输入仅 browser.mjs 改变。PM 从干净入口运行一次 submit journal，复用本人 `315215de` 包内生产 Controller 与嵌入页。System 一次 preview、一次 run，202 ID 为 `b47a7ba9f1e189d48be5ccc2ee395e1d`。保存受理响应和 System 页后，点击“查看原模板任务”。渲染 href、浏览器实际同源落点和详情 id 均对应该原 ID。提交前全库零条，点击前后列表各只有这条，结束时全库一条；点击期间新增 run、Task 各零。回环拒连后该任务为 failed/unknown，退出码为空、输出不完整、四条 system 日志。本次只运行普通 journal；同库重开 read 与 held/queued 时序沿各自原版收据。

回执 5190 核实了 PM 新制的本地包（公开入口 `3ed99f5c`、固定源 `4234a75f`、合同 `722156b3`）。首次克隆漏设本地 `/.local/` 排除，放入封存输入后洁净检查退出 1，原根保留。另一独立检出按本 Task 的约定放入同一输入，制包退出 0，`reused=false`；六件程序内置版本均为固定源，四项页面资源均已核实嵌入 Controller。

回执 5194 在该包的生产 System 页验证了页面未收到受理响应的情形。初始没有任务链接；一次预览、一次明确确认后，观察端取得真实 Controller 的 202 和 Task ID `249745c81728c0b31c0eaf37d9c9a910`，随后中断向该页交付响应。页面收到 `net::ERR_CONNECTION_RESET`，显示“未确认模板结果”，原任务链接数为零。刷新原页、关闭标签并在同一浏览器上下文重新打开 System，各有 7 个 GET、零 POST；全程 run 一次，全库 Task 从零变为一条并保持同一 ID。正常 Tasks 详情显示原 ID、`failed/unknown`、退出码为空、输出不完整，四条 system 日志的序号、流和正文与 SQLite 相符。

回执 5196 用 `f6f96014` 的正式 SystemPage 和命令模板面板，在同一次挂载中经组件测试 client 提交两个不同的 journal unit。A 返回 queued 和样例 ID `pm5194-accepted-A`，B 返回网络未知、无 ID。B 的表单仍显示 B 的 unit，错误块显示“未确认模板结果”，其后仍有“任务已接受”和唯一指向 A 的链接。两段文字没有标明哪一项是先前操作，用户可能把 A 的链接当作 B 的受理凭据。两项各调用一次预览和一次 run 回调，真实 HTTP run 为零。该样例只证明显示归属；B 的服务端受理及退出均未知。建议给保留的 A 链接标明“上一次已受理”，继续显示 B 的未知提示；该段已于首次呈现差异到界。

决定 5199 撤销此前的等待，按原合同纠正这处显示归属。原唯一 W 实取本段正式版本后，在 `web/src/features/system/CommandTemplatesPanel.tsx` 和定向测试 `web/tests/CommandTemplatesPanel.component.test.mjs` 实施，确有需要时可用 `web/src/pages/SystemPage.tsx`。本次未知时明确区分当前提示与先前已受理的 A，保留 A 的准确链接；普通受理和首次未知分别保持各自含义。PM 独验后集成。正式产品源确定后，原 W 仅在 `tools/pm13-command-templates/run.py` 两项准备版本与同目录 `README.md` 同步定版，PM 核公开入口和本地包。

决定 5199 的修正已集成至 `756754bc`。原 W 的定向回归在旧面板因取到“任务已接受：”退出 1，修正后模板及 SystemPage 组件测试、类型检查通过。PM 从该正式提交在 Chromium 中挂载实际 SystemPage，使用测试 client 提供两个 journal unit 的不同回执。A 成功时显示“任务已接受：”；同页 B 返回未知时，显示“未确认模板结果”，唯一 A 链接所在段落改为“先前任务已接受：”，实际 href 仍为 `/tasks?task_id=fixture-A-5199`。新页首次未知只有错误提示，零链接。三次输入分别只调用一次预览与提交回调，浏览器 HTTP POST 为零。真实传输和原任务终态沿用回执 5194。

公开准备入口 `e25269f0` 使用产品源 `756754bc`、准备合同 `11825bae`。PM 在单独干净检出使用本人既有封存输入新制包，公开 `--prepare-only` 退出 0、`reused=false`。六件程序逐项核内置 VCS 与文件摘要，四项 SPA 资源通过包内 Controller 嵌入校验，Playwright 1.56.1 实启关闭 Chromium 141.0.7390.37。构建输入清单 SHA256 为 `33a1ddd69cd2b159af4687818e4479b1b56d917fbbba740aa71ce11530a105d4`。

决定 5209 已用干净公开入口 `e25269f0`、当前包 `756754bc`、准备合同 `11825bae` 在 PM 独立来宾完成一整场，含两步恢复，整条命令退出 0。六个新用例各一次确认和 202。journal 原链接点击至同号详情，实际输出两行；三项 HTTPS 为 200/0、401/0、000/7。原 held/queued 在两 Controller 进程间同一数据库事务中的已提交日志为 2/0，原 ID 重开均为 failed/unknown，日志逐行保留。接收器实收三次，排队零次；在途远端退出码未知。27 张产品表结构、15 张原非空表原行/BLOB、运行 Node 身份与 A 行已核。新增 Task/日志 6/23，原空三种轮询表新增 1/1/2。静止十组路径、原数据库与身份，再启动标准服务、UDS 与新 SSH 均通过；盘、种子与串口日志归档核回，VM22 外层于 2026-11-22 09:10:09Z 核回。VM23 原机归还及最终验收仍沿各自合同。

决定 5212 的内网试用实例使用 `e25269f0` 入口所制 `756754bc` 包。用户从 `http://10.1.2.5:18252/system` 选独立 Debian 来宾节点 **Journal Demo**，选“读取准确服务日志”，填 `xui-demo-journal.service` 和行数 `8`，核对目标后确认一次，再点“查看原模板任务”。PM 从另一台机器用 Chromium 实际取得 202，Task `070ad5f2eddfd1b838be36f2c6f75c9a` 的详情同号、succeeded/completed、退出 0、输出完整；stdout 中有 `XUI demo: this line came from the isolated Node`。本次分配的 VM22 继续承载在线来宾，控制器新库内唯一 Node 是该来宾自身。经 VM22 读取独立 Clients 试用页 `http://10.1.2.4:18250/clients`，浏览器显示“XUI 体验用户”。

决定 5215 在同一试用页及 **Journal Demo** 节点开放“读取 HTTPS 状态”。HTTPS URL 填 `https://127.0.0.1:32515/status`（从所选来宾访问），公开演示用户名 `demo`、演示密码 `DemoStatus-2250`。点击“核对模板命令”可见 URL 和 `user = "demo:<secret>"`；确认一次后点“查看原模板任务”。独立 LAN 浏览器实测原 202 和详情同号 `1758ccba53ac03b5c56b17e3c2627050`，接收端记一次 /status，任务 stdout 仅为 HTTP 状态 `200`，真实退出码 0，输出完整。预览及受理响应、可见 Task payload 和日志均已核密码遮盖。TLS 使用来宾自身信任的演示证书。原 journal 服务保持运行，上一条 journal Task 可继续回看。

决定 4975 已关闭 4971 本地核查段。PM 静态独核发现，原观察与分类未共同证明同一实际文件对象，原保护判定仍为未知。W 该轮以 `failed/cyberPolicy` 结束，无技术交回。本段现场操作为零，完整 G 及其三遍预算仍待证明，该方向不再重派。截至 5064，VM23（10.1.2.6）仍缺能对应原受保护对象及观察时点的独立归属凭据，或载明对象、时间及实际交回范围的正式维护交回凭据。前者由有权持有并披露该归属记录的一方提供，后者由有权交回该资源的实际维护方提供；具体提供者身份未知。凭据到达后，`PM13-2250` 先核来源、原对象、时点和覆盖范围，将有据可执行的下一动作交稳定 `SUPERVISOR` 裁定。若用户明确变更具体恢复条件，PM 按该条款核实后沿同链办理。主管裁定相应动作可执行后，由原 PM 管理、原唯一 W 依原门执行上述两步归还。

### 历史控制沿革

历史控制沿革（当前actual以本页当前入口为准）：唯一 integrating PM 为 `PM13-2250`，直属稳定 `SUPERVISOR`；首授权 SUP actual 为 `01a1dde8-f89b-7402-8eba-fb03b5975d61`，稳定 parent 曾换绑为 `01a1de5c-1d43-7912-9497-4121fc7d3985`（原指令 `sup4148-pm2250-same-task-succession`），经 `sup4191-actual-takeover-original-pm-interval` 换绑为 `01a1df25-f794-7842-889e-fd2eebc96465`，其后真实 `sup4222-actual-takeover-sixth-product-interval` 绑定SUP actual `01a1df94-432f-7292-a931-2207c83ecff3`，原SUP1df25 archive.complete；2026-11-16用户手动恢复后稳定SUP已真实takeover为 `01a1e21f-0b31-7d73-9833-6ded53a669bb`（Astra/high、capi/never-full、assigned `/work/xui`），旧SUP最新1e21e自然completed/error=null/完整queue0后换绑，归档独立。PM 对完整产品实现委任、终验、合并和唯一 Worker 管理负责，职责不转给 SUP。全局优先级与跨 owner 范围归 SUP。 [任务 #2250](https://github.com/wcyws/xui/issues/2250) · [领域 #1076](https://github.com/wcyws/xui/issues/1076) · [SUP #1403](https://github.com/wcyws/xui/issues/1403)

历史分配与前任记录（assigned/分支仍有效，actual已接续）：assigned `/work/xui/.worktrees/pm13-command-templates-2250`，唯一分支 `codex/pm13-command-templates-2250`，产品基线 `da4532e722b2c494681972da6e52f35eed3fd9e4`，首冻结与历任成果全部保留。现唯一PM04 actual `01a1e2e7-2a19-7010-bdcf-f534796e2ce8`，按SUP4287选择 `gpt-6-astra/medium`、capi自有HOME/CODEX_HOME、never/full；原PM03因入口预算/relay负担登记4286，06:02:45Z真实release对应turn1e29f-8606，随后自然completed/error=null/fullqueue0。本任沿checkpoint-4287唯一pm2250-successor-04-result于06:03:50Z实际finish-handoff，正确旧1e29f archive.complete独立成立。原Role/Issue/assigned/branch保持，不create/register新Role、W/helper、树或分支。

## 当前安全未归还：动作当次完整内容与两link条件窗口

以下为各次决定当时的证据与授权。决定4729已沿原result实际换绑。当时直属稳定SUP actual01a1f794-a58b-70a1-a0fc-4da6a1fe6c2b，PM13-2250 actual01a1f7c8-9cbd-7aa1-966b-2580557b73e9，原assigned/branch，capi、gpt-6.2-astra/medium、never/full。前任1e992自然completed/error=null、队列空，原ID归档complete。原resource只窄转owner_thread，完整核回86273/SHA50dd1c4ed4689e5b8b9d4051c74052b453674cc381f6318706d8e0bcda214034；W1e998仍唯一writer、既有Sol/high，detached9530e3e2，产品冻结474ad2d8。接管报告4731、原W核回4732及保管事项4733已落实。#2255原两级取得已结清。前任交接包P/pm4730-PM-handoff.md与6e4340e5版本保留。

SUP4722本任首离线独审到界。PM在获准的原四件及全窗预算上核对最短无新FD方式：一次statx可将本次引用属性与mount ID绑定，但原先读取并关闭的observer mountinfo既不包含全部异域引用挂载，也不固定所读行的挂载代际。固定v6.4源码显示表按指定namespace/root迭代，mount销毁后ID可再分配，前后PID/ns相同不足以建立行与引用的同代性。只在同一观察中取得ID仍不足以把旧表类型赋给该对象；仅有FS类型、D外设备、共享FS或低PID也不足以排除受保护底层引用。旧公开材料的f9b3a753是v6.4标签对象，解引用commit为6995e2de，本次使用的六份相关缓存与该commit逐字相同。首结果P/pm4731-mount-generation-review.md（SUP_read_allowed=true/private=false），接口/保护/预算及失败前缀均有出处。

三次样本的附加单调用模型最多101376次、每次成功返回缓冲256字节，仍须占同一1048576调用/402653184字节及原phase/绝对时间界；不把静态上界或4N当新额度。实际保留原异mnt gap，运行时差量零。PID20的cwd/FD/exe未采、两link最后位置未知，全部原G、两恢复门false、returnedfalse、六1/1/1/1/0/0、所有旧失败和新旧held保持。无候选/合成/现场/恢复/normal或产品验收。原完整六步、53路径92表及三Issue原pending仍按原合同。

SUP4734原已持有目录的离线独审已到界。phase 0 打开的保护根 R 在观察者 dir_cache 中持续至最终清理；原 sample 枚举观察者自己的 FD 时，可凭同进程持续持有的缓存槽位及现有 fstat 核对，识别该条受保护目录引用。原例外限观察者自身。异 mnt 目标首先需要核对的 cwd 只经 readlink 和 stat 与保护记录匹配，缺少把它与已持有的特定非保护目录及挂载路径对应起来的证据。bind 别名可保留相同 dev/ino；即使一个 cwd 可排除，其他 FD（含可能持有下层保护文件的 overlay 引用）和存在的 exe 仍须分别成立。PID20 后续引用未知。完整依据见 P/pm4734-held-directory-review.md。PM直接静态核查，正常/失败/partial运行时差量均为零，原保护与预算、单W保管、两门及returned=false保持。首具体缺项交稳定SUP复议，未扩新接口、现场或产品验收。

现直属稳定SUP已换绑actual01a1f7de-62d6-7bf3-beeb-c7bfffe28f71。SUP4739本任区间仅从冻结474ad2d8静态归因normal04首个产品停点，原PM/W及保管不变。原PM安全记录定位browser.mjs:30的 #command-template，前一行Node选择已返回；首Cancel用例https-success按公开合同选择https-basic-status。Controller目录参数按原GET合同输出name、label、type、required、secret、help六键；restApiClient.ts:1847却要求每个参数恰七键，因此合规响应也会被整目录拒绝，SystemPage保留null，面板只有空占位项。原GET实际状态与响应形状未观察，未回填旧现场或宣称Cancel零执行已经验证。首份实质结论和精确blob见P/pm4739-normal04-template-selection.md，交稳定SUP复议该校验的后续处置。本段无源修或运行，六步产品和环境归还均待原链，原保护及冻结保持。

SUP4741两路径本地修正首份PM独审已成。授权版bd9ab703由原唯一W取得（4743），在原detached父9530e3e2提交03597f635ba23ca362ed86a4ad237eb291141ab6。完整产品源差量只改web/src/api/restApiClient.ts嵌套参数键数7→6；web/tests/restApiClient.contract.test.mjs原模板入口增加正常目录与第七键拒绝两项。PM核完整diff，独立用原Go目录真实序列化结果经成功信封送实际listCommandTemplates：原客户端拒绝合规目录，修后按序读得journal-unit/https-basic-status，单个参数加第七字段仍拒绝。PM另跑修正提交的原局部检查通过。SystemPage→option按来源核，未运行浏览器。详见P/pm4741-catalog-independent-review.md。产品基点474ad2d8、其余29+5和所有旧失败/seals保全。首实质结论交稳定SUP连同原环境责任复议：两link位置unknown、旧held与后代未证、两恢复门和returned=false；原PM/唯一W保管继续，W和PM的完整产品证明仍待原链。无产品PR/合并、W验收或现场。

SUP4746首个实际本地网页结果已到界。PM从03597f63 Git对象构建生产embedded SPA/Controller，用新本地DB/key、loopback Node和真实浏览器按正常System完成HTTPS模板预览与取消。真实目录GET 1/200、两模板option可选；真实preview 1/200，完整公开命令/遮罩stdin、影响、SSH登录名与HTTPS用户名符合事前预期。仅点击Cancel，确认框消失、秘密输入清空、模板run 0、Task前0后0；还有四个独立页面GET。PM首个浏览器环境的本机地址解析错误已保留，修正仅放行数字loopback，原预期不变。自有进程和连接已收尾，准确证据P/pm4746-system-cancel-independent-review.md。该结论交稳定SUP复议，原环境归还及W六步、PM独立完整证明和所有原held仍待原链。

SUP4750由现稳定SUP actual01a1f800-01dd-7010-a067-b9acf1ce4daf授原PM直接离线核引用生命周期。首结论：跟随proc引用取得的O_PATH在存活期间可使fstat/fstatfs针对同一mount/dentry，能判特定对象命中，但原保护是R等前缀及其成员/子挂载，登记表并未覆盖全部。R/fixture.pid有原读取和独立元数据，未按该路径登记；即使补这一项，前缀内另一普通ext4文件也可通过bind别名被持有且未命中登记行。引用端固定对象和类型仍不足以排除它。原io在调用预算耗尽时可在close前拒绝，最终dir_cache清理未含临时FD。原guard维持，PID20后续引用未知，运行差量零。本段首保护缺项和固定Linux依据见P/pm4750-pinned-reference-review.md，交稳定SUP复议覆盖前提；原保管、所有held、两恢复门及returned=false保持。

SUP4797 原 PM 独审决定搁置 pidfd 申请。完整 G 第 180、182 行可在同一 proc 目录两次身份读取之间夹取句柄，但原数字 observer 未独证调用者查号视图。须在 383 前完成同一对象绑定、视图及 cgroup/namespace 核对，并在零等待查询当时收到组终态；事件不说明退出原因或退出码。后两遍仍完整枚举，复用 PID 按新条目检查。4776 无该时点退出证据，失败关闭和全窗余量也未经验证。原保护与保管继续，首结论交稳定 SUP 复核。

SUP4795动作级离线结论：若完整G当轮先把退出通知句柄绑定到确切目标代际，随后内核明确报告该线程组自然退出，其自身cwd占用可结清，其他持有者及全部G仍独立核验。现有记录无此通知，始终活着或绑定不清仍停；固定目标pidfd_open/零等待poll/close及相应入口接线须原链另裁。无新增许可、实现、现场或资源改动。

SUP4791原PM核一项简单布局：普通ext4真根及已知非根runtime bind可给出结构判据，但固定内核mountinfo的poll只比较int事件值，不能把完整来源分类正向绑定到cwd观察时刻。全局序号亦不受本窗调用界约束；需可核的同期拓扑代际/快照及相关范围覆盖。维持4530第3项，无实现、现场或新许可。

SUP4789原PM从4530第3/5/6项独核两link动作。已有根FD与目标cwd可在同一活挂载根上低成本确证本体；保护侧还缺同时有效的别名/底层排除，当前不可据此放行。若专为两link允许一个归属未清cwd继续，实际改变共同G，须由原管理链另裁；仍可能出现相对目录访问、并发变化及首项已移的部分归还。无现场或保护变更，原合同持续。

SUP4785离线具名对照为完整G核定的运行时挂载端点 /run/xui 本体。若当轮端点绑定成立，同时持有端点与目标cwd，两者同一活挂载号且均明确为其挂载根，可正向确定为同一受保护目录，非观察者命中即按related_resource_holder拒绝。未命中仍未知。未接入原383或开现场，原保护、预算和保管保持。

SUP4783原PM离线复核4776已接受的cwd投影。实存目录类型、绝对链接形态、两次元数据相等及两个空匹配列表；11行历史对象全是普通文件，无法匹配目录。缺当次cwd与已知目录在同一时点的挂载及保护树位置对应，完整G仍不能据此进入两link归还。原合同先静止回置并比较，再标准active；本次无现场、无资源状态变化。

SUP4776原PM独核一次原对象现场结果并关窗。PID20/start9、21:12555、类型与四ns前后相符；cwd为目录、登记未命中且当前保护归属未知；FD本次完整枚举为空，exe按原ENOENT/type1/同代门不导出。实际1/1/1/1/0/0，begin/end接受，各层退出0、SSH已关。原4767六0、旧held、后代未证、两门false、returned=false及完整产品/环境责任保留。本次观察不回填原383。

SUP4772已恢复原W同一线程的原生目录。新本地保管turn 01a1f852-58e4-7310-a86f-f8b6ce67b104中PM核原生assigned，W核默认pwd、capi原socket、Sol/high及原detached03597f63；回执4774，随后自然完成、队列空。原4767窗关闭且六0，原PM/唯一W保管和两恢复门false、returned=false、旧held保持，原PID20/start9仍未观察。

SUP4767单对象窗已在入口前关闭。调度turn中断，后续turn原生cwd为/work/xui，与原W登记assigned有实质差异。PM核W实际终态及空队列、许可材料和once/入口收据均未创建。入口/连接/认证/远端批次均0；PID20/start9的身份、cwd、FD、exe仍无本窗观察。原许可关门及六0已登记，旧held、两恢复总门false、returned=false和环境/产品责任保持。就原thread控制恢复及下一接续交稳定SUP复议。

SUP4759原PM已独核单对象离线入口。相同封存输入经原版、首修、最终版；末版保住257已枚举/256已观察、最后成功项和未到的exe，安全接收原样gap/fd_capacity，41项通过。可提一次针对原PID20/start9的严格只读观察，是否许可由稳定SUP裁决，现场数量、身份及引用仍未知。原两门false、returned=false、全部held、环境归还和03597f63完整六步及两套独立输入责任保持。

SUP4753首份PM离线独审已到界。旧phase2/383未采PID20/start9的cwd、FD或exe。新入口遇第257个FD名称时产生fd_capacity，安全接收字段表遗漏此原因，整份末帧被拒；同一分支还把上一已观察项标成读取失败。真实目标数量未知。保留原材料，交稳定SUP复议，W仅保管。原两恢复门false、returned=false、旧失败与held、环境归还及03597f63完整产品六步/两套独立输入责任保持。

以下4708现场窗口及其收尾按原历史时点保留。

本次授权来源为稳定SUP actual01a1ea91-61bd-7710-bd4b-a9671af302bd（Astra/high、capi/never-full、原/work/xui）已实际发送的sup4692-journal-full-G-once-20261118；该一次新条件窗现已执行消耗并关闭，不续旧permit。原PM/W/assigned/branch-detached474ad及owner/writer保持。

PM4708已独核SUP4692新journal_full_G4692唯一完整G条件窗的首实际结果，本任技术终点已到并交稳定SUP actual01a1ea91-61bd-7710-bd4b-a9671af302bd。原PM1e992/Astra-medium、唯一W1e998/Sol-high、assigned/PM原branch/W detached474ad和owner/writer不变；SUP按用户明确“完成本任任期后我会手动交接”准备手动接续，不自动新建下任或续第二窗。PM当前仅结清本首结果发布、原W准确版本及关闭保管；无新调查/源修/guard策略/样本/permit/现场/normal/acceptmerge授权。旧df80b59/8109a032及本次24b7887完整合同实际取得均已成，不重做迁移。

PM4704独审21项准备许可/完整入口caller-consumer/G及正常失败partial预算后，原resource只加journal_full_G4692六0独立门、真实读回再签1055bytes/SHA00788b07738df07575251a014e4d384087d941b0641f1198cd9fade971054b61正式permit，固定执行令pm4692-journal-full-G-execute-once已唯一派原W。新root仅W原assigned/.local/command-templates/sup4692-journal-full-G-once/，candidate/result-once及正式P/pm4692-journal-full-G-once-permit.json均已消耗保全；source reader35068/5e5aaef1、remote63123/68d75a1b、schema13787/d526f5b7、directwait2281/404644f6，expected81564/024111e8和CONTROL/G不变。06:41:27.861952Z实际entry早于06:51:18Z最迟进入/06:55:43Z截止，绝无延窗/reset/reuse/第二认证。首结果11项显式PM可读/privatefalse原件逐bytes-SHA全文核，SUP只读PM独立高层。

本次真实entry/strict连接/auth/remote batch/mkdir/rename=1/1/1/1/0/0；phase1 journal index3按原窄谓词not_found接受，实际六键还是七键仍unknown，stdout94bytes不推字段，不反填旧缺键/目标版本。SSH index2 MainPID341/active符合专用合同。首gap phase2 namespace_conflict/guard383/seq2717，related readlink PID20/start9/anchor21:12555的mnt；前3 namespace哈希同observer，mnt49e12dca…与observer1139a342…不同。完整sample在后续cwd/FD/exe及末尾重复身份前停止；该PID类型/差异原因未在safe保留，不凭PID或14个正常exe缺失累计/唯一PID2代表猜kernel，不豁免namespace。

accepted begin/end及consumer协议成功，只证明gap框架有效；完整G=false/phase9未到。7partial内容108585bytes、read427673/syscalls2718/metadata218129/names1420，phase0 content_readfalse不冒全窗零读；完整15项/全G未成。receiver当次phase0缺席检查成立、动作state=not_attempted，无后续位置复核；mkdir0/rename0不证明两link最终在原位，最后位置/inode仍unknown。reader3266358、observer3266359均父wait/exit1，remote47186/start18916356经SSH exit-status1，四工具47187–47190均remote父wait/exit0/无signals；SSH6610/0双流排空关闭、client/socket/transport已关，directwait自身工具exit0不冒成功。新observerheldfalse但新后代unproven，全owned/环境归还未证。

PM单写关闭新窗permitfalse/same_unexecutedfalse、六1/1/1/1/0/0完整读回；原resource现86273/SHAe419089db6a4ce68e9313fe402e8794ab533999fdd44a5de51cdcf41c4f76bb8。移除新键可逐字重建旧82276/5970de28，所有旧字段/owner-writer/两恢复门false/returnedfalse和held均不变。原fresh4556旧acceptedbegin-endnull/observerheld、stat_full_G4662六1/1/1/1/0/0和7partial108585历史、旧stat observerheldfalse但后代unproven、4480/local2061771-start9303339全后代孤儿exe-only33551保留；本次新退出不能销旧账。

本任接回首结果前三依据仍有效：刚亲核同一候选/consumer/G预算与原单writer，直接耦合本次准确结果；当前源码/许可原件及完整保管、W最新turn1ed61自然completed/errornull/原配置明确，无在途写源/现场；首独立实质结果即依据失效点，不能以产品未完扩段。PM4708首独立高层/permission-hash/facts/关闭收据保存在原P。最短下一建议为由有权可靠SUP界定原namespace保护语义与既有已返回反证的关系，尚不授权新调查或实现；PM普通发布/保管不挡SUP手动职责交清。

准确journal政策仍仅index3且实际LoadState=not-found、精确七键ExecStart空或精确六键唯一缺ExecStart，其余六字段/rc0或1/MainPID0/inactive/dead/ControlGroup空/UnitFileState空全成立；缺行不补空，其他缺/多/重复/非空拒绝，其他unit原七键/flags/enabled、SSH index2 MainPID>0 active保持，原not-found不加stderr0、不加--all。stat字段9/tail6/PF_KTHREAD0x00200000仍唯一类型来源。现场旧缺键/状态/目标systemd及内核补丁unknown，公共语义/合成不是现场根因修复证明，不设版本/旧stdout取样门。

完整G及保护仍同machine be4e98330343492b8d0a653f87155e4c/boot b276a5c3-c410-43df-b721-4087e1ba20aa、原R、11保护/四保管五unmoved-runtime/canonical9/unit-tree-flags-enabled、无live/residual/DBwriter/fixture-journal/32551–32550/namespace-FD。15对象单遍173514600不等regular全窗174291069/29，第三tls1151 cap和原CA SHA、metadata/身份/xattrs/成员不变；仅nofollow/noatime内存摘要不解析复制内容/SQL。MAX_IO402653184/syscalls1048576/remote180-SSH240-local265、32KiB/64KiB及工具176/FD178/end179/observer245/reader255绝对时钟/partial账全保。完整G、trust恰多原两link、07:37 metadata-target-xattrs和receiver父同FS/nonredirect/空缺成立才依原source逐link本体rename：ce30036d.0 inode2289及xui-pm13-2250-w.pem inode2288，receiver仅R/new-objects/trust-links-return-01；非事务首冲突保partial不重试/回滚，后trust/phase11unit/无干扰复核仍完整。

上述原类型/表示政策、完整G/保护/预算是保全合同及后续判断基线，不是本已耗窗口续用许可。原精确两link及receiver、07:37 metadata-target-xattrs、11保护/四保管五unmoved-runtime与全部原件不降；无四moved/runtime/start、stop-kill-resetfailed/CA-update-hooks/normal/PM不同输入终验acceptmerge/delivered。不打开原SQLite补metadata、不DBtar回灌/删sidecar/回滚合法active数据，VM.5/NAS/Corebinary/SSH keys/私料/失败/seals/refs/cache原址保全。31+5冻结/17文档PM单写/53paths92表及完整六步合同保持，每git禁gc.auto/maintenance.auto、fetch no-auto-maintenance，不新树branch/helper。以下离线及历史阶段完整保留，当前收尾以上述已耗首结果为准。

PM4692已完成SUP4685唯一journal not-found离线候选首份独立实质审查。28项明确PM许可/privatefalse/bytes-SHA全核，W已实际取得df80b59完整Task/README和从ae2ca9a的完整差量；新root专属收据、完整差量/实际unit/main phase1/5/11/sample/cleanup/consumer/预封输入断言结果亲核。仅remote.unit增加180bytes，新remote63123/SHA68d75a1b160107f3932c776e7b880d89428e2639b66cc2bfcb7a4a8c6eb95d29；其他remote顶层AST、reader/schema/entry/expected逐字保持。完整谓词符合授权：仅index3且实际LoadState=not-found，精确七键空ExecStart或精确六键唯一缺ExecStart，原returncode0or1/MainPID0/inactive/dead/ControlGroup空/UnitFileState空全成立；不补缺键成空、不放其他缺/多/重复键，其他unit/状态七键和原flags/SSH active保持，原not-found未新增stderr0门。

预封17:06:59Z inputs2362/e42d11f1与expected2496/00566810，首次17:09:31Z八case实际unit/unique/io/account/cleanup和既有consume/safeRemote通过：七键空/六键缺行接受，非空/错unit/非not-found/其他缺键/extra/duplicate拒绝；合法六键仍返回缺失字段，consumer精确end==frame/protocoltrue/firstfailnull。无候选失败/修正/重跑，PM只读核原代码输入断言结果，局部gap envelope不冒main/全G。PM比较命令括号语法错误和摘录尾LF约定差已保留并定向纠正，不改候选/期待且不冒候选失败。实际静态payload31249→31304/command31550→31605均符合原界；纯内存差量无新增IO/退出，完整正常失败partial/G预算按PM4638/4672/4676准确版复用。

首独审结论P/pm4692-journal-offline-independent-review.md、independent-comparisons-safe、W-acquisition-independent-review明确SUP_read_allowed=true/private=false，W原件权限不外扩。该候选符合离线表示政策；现场缺键/状态、目标systemd版本补丁、D-Bus空数组/根因仍unknown，完整G和两link最后位置未证。reader/entry仍原已关闭sup4662 RUN/许可，新pins不是现场授权。resource82276/5970de28、六1/1/1/1/0/0/所有旧耗窗、两恢复门false/returnedfalse、新observerheldfalse但后代unproven和全部旧held不变，7partial content108585不冒零读；无新现场/permit/normal/产品acceptmerge/delivered。

本任三依据对应的同源打印语义→状态谓词→consumer/预算离线闭环已完成，首独立实质结果使本段依据失效。以decision交稳定SUP actual1ea57当turn复议下一有限安排或唯一接续，不自动第二策略/窗口。最短建议由SUP据已审候选和保留unknown决定是否另授必要入口/pins适配及一次新完整G条件窗，本PM未签许可、不先设版本/旧stdout探针门。原W仅保管并取得必要本结果正文，普通收口不挡SUP决定；完整原产品合同/53paths/92表、31+5冻结、17文档PM单写和全部原件保全。以下原授权和历史结果原文保留，当前执行状态以上述首独审到界为准。

当前明确接续为稳定SUP1ea57的sup4685-journal-not-found-offline-20261117：原PM1e992/Astra-medium管理唯一W1e998/Sol-high，仅在W原assigned自有.local/command-templates/sup4685-journal-not-found-offline/形成一个保全旧版的离线候选。执行owner先核准确目录专属/不存在，冲突原址保留交回，不换路径盲试；原sup4662 candidate/result-once/所有旧版不动。仅改remote.unit状态相关键形状/not-found次序与必要pins/manifest，原fixedexpected81564/024111e8、CONTROL业务值、safe schema/consumer、resource82276/5970de28保持。

新表示合同准确为：仅index3准确journal且真实LoadState=not-found，允许精确原七键且ExecStart空，或精确原六键且唯一缺ExecStart；无其他缺键、额外/重复键，原returncode0或1、MainPID0、inactive/dead、ControlGroup空、UnitFileState空全成立。存在非空ExecStart仍拒绝；index0–2及journal非not-found仍原七键及所有值/flags/SSH active检查。不得缺行补成“观测到空串”、全局get-default/跳unit或删guard；原UTF8/逐行unique、双流wait/cleanup/错误策略保持，不给原not-found加stderr0门。公共v255仅支持此特定表示政策；现场具体缺键/状态、目标版本/补丁仍unknown，不声称根因修复，不新增raw/键集输出或取样前置门。

离线证明在执行前固定安全systemctl文本/index/returncode输入和期待，走候选真实字段解析/状态检查及既有safe consumer接缝，不另写替代解析器。最小覆盖七键空/六键唯一缺行接受，以及非空ExecStart、错误unit或非not-found、其他缺键、额外/重复键拒绝；依受影响分支合并，不重跑旧8类型、七fixture20wait、全G或normal矩阵。首失败与当次源码/输入/断言/结果保留，允许同差量必要最小离线修正，不改期待凑绿。PM按新明确PM_read_allowed/private=false manifest逐项核bytes/SHA，完整差量/unit/main的phase1/5/11及consumer/投影/实际输入断言结果独审；未变G/预算按PM4638/4672/4676准确版复用，无新增采样、调用、漏计或退出改变，需其他guard/读集/schema/consumer/权限变化即交回。

本任首动作三依据：fresh本人actual1e992/原assigned/Astra-medium/parent、无pause-handoff；原W actual1e998/Sol-high/原assigned clean detached474ad、idle/latest completed-errornull及原单writer/owner和82276/5970de28未变。连续收益为刚完整核同源unit/真实argv/公共打印返回链及safe保留，直接耦合该唯一表示差量；可靠性为原源、unknown、全部新旧held、无在途写入或现场清楚。本PM有限终点为该离线候选及必要合成首份独立实质结论或更早准确冲突/可靠性变化，届时本依据失效，以安全高层交稳定SUP当turn复议，不自动第二策略或现场。当前正文/三Issue先发布，再经原链由实际W取得完整新合同及必要差量，旧ee912a/ae2ca9a回执不冒新授权。

本段无entry/SSH/认证、本机或VM proc/systemctl样本、新permit或版本probe；旧新once不可复用/reset/延窗。全部G/15对象、单遍173514600与全窗regular174291069/29、MAX_IO402653184/syscalls1048576/180-240-265秒/64KiB及正常失败partial账保持。六计数1/1/1/1/0/0、accepted新begin/end、7partial content108585、完整G未成、两link位置unknown，新observerheldfalse/后代unproven及旧acceptedendnull/observerheld/4480/local2061771-start9303339全后代孤儿exe-only33551不变。两恢复门false/returnedfalse、四moved/runtime/start及全部原件责任不降；31+5冻结，17文档PM单写/53paths92表/完整六步产品合同保持；无normal/终验/acceptmerge/delivered。此前只读“不唤醒W”属于已结束阶段，本次仅按上述新离线范围向原唯一W派工，不重做已成保管/迁移。以下保留既有结论和完整合同。

PM4684已完成稳定SUP actual01a1ea57-75ca-7822-b548-866a96dee7fb的sup4678-unit-output-contract-readonly-20261117有限只读核对，首份独立实质结论到界。原准确argv七属性--property并不保证七行：固定systemd v255/commitdb11bab38ccf1ed257f310d29070843d4c58ea01实现中--property已置SHOW_EMPTY，但ExecStart空结构数组专用打印不出行并返回已处理，通用打印不补行；单加--all不能修复该分支。原remote line663七键guard先于index3 not-found分支，存在公开实现支持的表示不匹配。现存safe只保unit_shape/line663/related wait unit3、stdout94/stderr0/exit0，没有实际键集/缺多键/LoadState；现场具体缺键与状态仍unknown，目标systemd版本/发行补丁unknown，公共来源不反填现场。SSH index2 MainPID341/active仍符合原源专门条件。

首份安全结论P/pm4684-unit-output-contract-independent-conclusion.md、pm4684-public-source-manifest.json明确SUP_read_allowed=true/private=false；实际原source许可/pins及raw内存→解析→safe落盘链已独核复用。仅建议SUP另定一段journal not-found状态相关键形状的离线候选：其余六键完整及原全部not-found值/returncode条件成立、无额外或重复键时，仅允许ExecStart空或该唯一键不出行；其他unit/状态/缺键拒绝保持。它是明确替换原七键/ExecStart直接空值证明的表示合同，不声称已证目标空数组或现场根因；本段没有实施、合成、测试或新现场。建议不预设目标样本门槛，后续若执行仍须新明确许可，原once和permit不可复用。

本任三依据与结束动作：首业务动作fresh核ae2ca9a Task165570/9f8c98b9、README71961/5cbe5acb、原resource82276/5970de28及PM actual1e992/Astra-medium/assigned/parent无pause-handoff；PM4680普通W收尾已独核且无在途源写/现场。连续性收益为同一a54365bf源/consumer/13safe首结果直接对应公开输出合同，不重建历史；可靠性为unknown、partial/完整G、新acceptedend/全部旧held及原件许可清楚分列。本次source→公开语义→safe保留链的首结论已满足终点，原续任依据到此失效，不自动第二调查/修源/窗口；以decision交稳定SUP1ea57当turn复议下一有限段或唯一接续。待决提供者是稳定SUP，恢复动作为原Role明确安排，无需用户重派。

原PM/W、owner/writer保持；原W本段不派工/不唤醒、不重做ae2ca9a/676cebf取得，新当前正文无需作为普通ACK门。原source/expected/CONTROL/pins冻结，resource无写入必要；新窗六计数1/1/1/1/0/0、旧窗已耗、两恢复门false/returnedfalse及全部新旧held保持。无源码/合成或测试/systemctl/本机proc/VM采样/SSH/新permit，无normal/产品终验/acceptmerge/delivered。以下原窗口首结果、历史阶段和完整合同原文保留；当前后续安排以上述首结论待稳定SUP裁定为准。

新stat_full_G4662窗口首结果已由PM4676独核并关闭：UTC16:14:05.943仅entry1/connection1/auth1/remote batch1/receiver mkdir0/link rename0。13项明确PM许可/bytes-SHA及全部必要safe原件、准确源完整unit/main/links_action调用已核。accepted begin/end成立、consumer protocol_successtrue/first_failurenull；首remote gap为phase1 unit_shape，line663七props键集guard、related wait unit3（journal unit），具体缺/多键unknown，不读raw猜因或修guard。unit2=ssh.service的MainPID341/active符合原源index2专门要求，不是新的停机冲突或unit3原因。phase0的11保护/9canonical/runtime_equal及7partial content108585bytes已记录，完整G/15内容/后续干扰覆盖未成；phase9未到，两link本次没有rename，但最后位置/inode未独立采证unknown，不追加probe。

reader1452141/start20653748、observer1452142/start20653753真实wait/exit1、cleanup空；remote32379/start13712144 accepted end gap/exit1，4实际工具全wait/exit0/no signals，SSH4241/0双流排空及channel/client/socket/transport关闭已证。wrapper0只包装返回；本新observerheldfalse、后代unproven仍true，旧observerheld及4480/local2061771-start9303339全后代孤儿exe-only33551不消责。16:20:41Z PM只在原resource新record记真实六计数1/1/1/1/0/0、permitfalse/same_unexecuted_windowfalse和准确首结果，完整readback82276bytes/SHA5970de28030abc7930314cbc0d38a7bae04e6cbff833ec089699696ab82d3c8f；所有旧字段与9b1ee424仍全等，owner/writer/两恢复门false/returnedfalse不变。签发permit原件保留作执行证据，gate关闭和once消耗不准复用延窗。

本次首独立实质结果到界：P/pm4676-first-stat-full-G-result-independent-review.md、first-result-independent-facts及window-close-resource-receipt明确SUP_read_allowed=true/private=false交稳定SUP1ea29。连续性是精确源/许可/唯一W/原件链；可靠性是完整相关源和实际计数退出已核、unit3键未知及SSH active含义清楚；结束条件实际满足使本任依据失效，不自动第二修源/窗口。下一有据建议由SUP决定既有unit3七键/not-found分支及输出证据保留边界的有限只读核对，不预设新样本门槛，不改类型/guard/expected凑过。PM仅结清当前正文三Issue与原W关闭资源/版本取得，完整环境产品未delivered/accept。

以下签发/入口与完整合同为已完成该窗口的记录，首结果和关闭现状以上文为准。

PM4672已完成新窗口21项许可/完整入口差量/实际caller-consumer/全部正常失败partial与新路径预算独审：新reader34921/SHA33d2c85b0094804da8e554ebcb7e2d247c2c4f986bda64eb526949a3f9ca5d97；remote62943/a54365bf、schema/directwait/expected逐字保持candidate4657，execute仅三window标签，其余reader函数AST相同。原W已实际取得676cebf完整合同，准确新根专属/新RUN及收据缺省、原控制及自然终态已核。只按原授权在resource新增stat_full_G4662记录，先false/六0回读80346/1a3b1575，再签唯一P/pm4662-stat-full-G-once-permit.json（1043bytes/SHAc1823cdefaa1f00284ba5a11ab72f14a123ca5e230a06cd812f1f496a77221ad）并开新gate，完整readback80550/SHA b654f0b297bfc1cad9d492139fa2fec96fa96e6aca13f1bf64d3b227e68c2b03；全部旧字段/计数/两恢复门/returnedfalse/owner-writer/新旧held保持。真实UTC签发2026-11-17T16:11:13Z，截止16:31:13Z，最迟入口16:26:48Z留足265秒；过期未进交回不延窗。16:12:12Z唯一执行令pm4662-stat-full-G-execute-once已投原W1e998首turn1ea47-bb75，传输accepted不冒实际进入或结果；新六计数0为签发前事实，首结果尚待PM独核关闭记账。普通SUP不二次审批，原W只按精确许可核后一次执行；不自动第二修源/现场。

当前有限安排为真实换绑SUPERVISOR actual01a1ea29-1168-7f10-84c3-2c70bf0f0ac4的sup4662-stat-full-G-once-20261117：将已独审candidate4657接入一次新的原完整G及两准确link条件窗口。原PM1e992/Astra-medium、唯一W1e998/Sol-high及assigned/PM唯一branch/W detached474ad、owner/writer不变，不重做迁移或保管。原1d622512全文/三Issue读回及W实际取得已由PM4665独核闭合；SUP已核PM4662首离线结论，本次有据续任不是旧permit延长。采用stat字段9/tail[6]/PF_KTHREAD0x00200000唯一类型来源，不预补target release/build或新自身stat/status探针；目标release/发行补丁和旧具体缺键仍unknown，第一方实现为本次选型依据，不冒目标ABI实测认证，不因理论定制版本新建证据链。

本PM首业务动作前核本任三依据：连续性是刚独审的同一候选/consumer/完整G与预算/唯一W/原resource可直接用于最小入口接线，换任会重复该必要理解；可靠性是当前Task1d622512/515行156773/c6f0e4ac、README与resource78454/9b1ee424 fresh相等，原PM/W真实配置/assigned/无pause-handoff、W自然completed/error=null且idle，无在途源写/现场，完整合同/封存/全部新旧held清楚；可观察终点是一次新完整G条件窗首份PM独立实质结果，或更早准确来源/许可/保护/控制/预算冲突。到点理由失效，安全高层交真实稳定SUP当turn落实下一有据有限安排或唯一接续；不自动第二窗口/第二修源或恢复其余对象，反复重建/控制冲突/上下文风险提前按DELIVERY交回。

原W仅在本题.local新准确目录`/work/xui/.worktrees/w13-command-templates-2251/.local/command-templates/sup4662-stat-full-G-once/`保存candidate和一次结果，唯一RUN=`result-once`，由执行owner先核准确路径不存在/专属独占，冲突保留交回不换路径盲试。复用candidate4657源码，只适配新RUN、必要路径/许可/四pins及真实reader-observer-directwait调用；remote类型/G/expected/CONTROL业务值不变。P新增唯一许可路径`pm4662-stat-full-G-once-permit.json`，实际PM/W、新RUN及准确四pins必须真实接通，不只改标签。原candidate/fresh4556-result-once/旧permit和所有失败原址保全，不reset/reuse旧once。仅既有static编译与准确路径/hash及必要接线检查，不重跑8合成、七fixture20wait/全G模拟/normal矩阵，不预运行entry、认证或测速。

PM先核唯一W控制/完整新合同实际取得，按新manifest逐项明确PM许可/private=false/bytes-SHA后审完整差量、受影响完整caller/consumer、新路径pins/一次性调用/失败出口；未变源及PM4638完整G/正常失败partial预算按准确版本复用，新路径字节计入原界，不重置时钟或少算。须变G/保护/预算/读集/类型/consumer语义/退出策略即超界交回。PM/SUP不接现场或读profile、私有raw/native；PM仅独核明确manifest授权的非私有候选/安全原件，SUP只核PM明确安全高层，不开放W源。离线接线完成不等permit成立。

独审全成后PM才在原唯一resource增加本新窗独立记录，保全部旧字段、已耗计数、owner/writer/returnedfalse与两恢复总门false；新窗entry/connection/auth/batch/mkdir/rename均0、permit先false。PM可自行签新的精确条件permit，不等普通SUP二次批准；按真实UTC定入口有效期并留足180/240/265秒全链，过期未进如实交回，不自动延窗。再经原Role向唯一W下达一次执行：最多entry1、严格SSH连接1/认证1/remote batch1、phase9至多receiver mkdir1和两link逐项rename2；无重试或第二认证。本窗重新明确仅W现有sudo窄内存消费原受限VM23 profile/准确known_hosts，限10.1.2.6及该pin入口，capi自有HOME/CODEX_HOME/socket保持，不读root Codex认证，不复制凭据到Git/GitHub/报告。

完整G、11保护/四保管五unmoved-runtime、原unit/tree/flags/enabled/MainPID0且inactive或failed/无live-residual-DBwriter、fixture/journal/32551-32550及namespace-FD全部保持。同machine be4e98330343492b8d0a653f87155e4c、boot b276a5c3-c410-43df-b721-4087e1ba20aa、VM23与原root04不变。15对象单遍173514600、全窗regular174291069/29次、R/tls.crt前向cap1151及原CA SHA、MAX_IO402653184/syscalls1048576/180-240-265秒/64KiB与全部原有限计数/partial记账保持。仅准确对象nofollow/noatime有界内存摘要，无解析/输出/复制内容或SQL；type1只处理原exe ENOENT，完整身份重复/type相等及其余采样不豁免，非kernel ENOENT和kernel成功exe原拒绝保持。

只有完整G、trust仅多准确两link、07:37 metadata/target/xattrs和receiver父同FS/非redirect/专属空缺全部成立，才逐项rename链接本体：/etc/ssl/certs/ce30036d.0 inode2289→xui-pm13-2250-w.pem inode2288→/usr/local/share/ca-certificates/xui-pm13-2250-w.crt；receiver仅R/new-objects/trust-links-return-01。两次非事务，首冲突保实际partial/位置，不重试回滚；后续trust/G复核按原源，有界view不冒全机不存在。首结果PM按许可核全部必要safe原件、实际源次序/计数/链接状态与分层退出，关闭新窗、原resource单写完整readback，未进入就如实报源/期限/控制冲突和0计数，不自动再修再run。

旧窗口连接1/auth1/batch1/mkdir0/rename0、accepted begin/end=null、remote/reader/observer exit1/wait/SSHclose均保留；旧prebegin工具0不替accepted end。新旧observer held/descendantsunproven、旧4480及local2061771/start9303339全后代孤儿/exe-only33551责任连续，新执行逐项追加actual begin/end/exit/wait/SSH/held，不从新成功销旧held，未知不填0。无四moved回位/runtime卸载/start、stop-kill-resetfailed/journalCA-update-hooks、normal/PM产品终验acceptmerge/delivered；只保原自生工具child既有有界失败退出，不扩清理历史PID。VM.5/NAS/Corebinary/SSH keys、全部原件失败/private/seals/refs/cache原址保全，31产品测试+5材料冻结、17文档PM单写、53paths/92表/完整六步业务合同保持。每git禁gc.auto/maintenance.auto、fetch no-auto-maintenance，不新树/branch/helper/能力。#1403旧Submit不重提绕过，也不挡本段。

前段离线成果仍有效：PM4660独核24项许可/完整差量及实际consumer，candidate4657 remote62943/a54365bf、manifest15134/ec930a97，read/schema/entry/expected逐字不变；八项必要合成及原首KeyError/get窄修全部保留，精确remote_end断言是消费证明，不以get检查冒接受。此结论是本次入口适配基线，不是已进入新窗或现场G已过。以下保留既有已完成区间合同/结果，当前新窗范围以上文及sup4662-stat-full-G-once-arrangement.md为准，不复用任何旧许可。

本次已完成离线独审所依据的有限安排为已真实接管SUP1e9f9的sup4652-bound-stat-type-offline-20261117：由原PM1e992管理唯一W1e998，在原W本题.local另存保全新候选，只把当前candidate4627的类型唯一来源由status Kthread改为已完整有界读取的stat字段9/tail[6]，按明确PF_KTHREAD=0x00200000提取0/1并保原kthread载体。此为明确类型来源契约替换，不冒SUP4626记账修正；不先补目标release/build或新观察者stat/status，既有官方源足以定义离线材料差量，新增样本当前没有必要。目标内核/补丁适用性与旧具体缺键仍unknown，不称修复现场根因或保证任意Linux。

原W仅修改必要类型解析：status保Uid四值/Pid单值、重复/形状/Pid对应，不再要求或采用Kthread。有效stat解析是类型前提，失败沿已有gap/unknown停止，不默认0。保PID/starttime、nofollow目录FD/dev/ino、完整重复身份/类型相等、ENOENT仅type=1且前后相等才归kernel_exe_not_exported；非kernel ENOENT仍失败、kernel成功exe仍原拒绝，其他cgroup/namespace/cwd/FD采样和完整G不豁免。只比较type位，不把其他动态flags加入相等；不按UID/名称/ENOENT猜类型，无status→flags fallback、跳PID或新版本/诊断/执行平台。不新增每进程读取或输出字段，read4572/schema-safe可复用即逐字保持；plan/pins/manifest同步，旧candidate/expected/permit/once原址保留，新pins绝不是新现场许可。

验证只用预先明确安全stat/status合成输入走真实解析、既有exe分类/consumer接缝，证明无status Kthread时两type取自stat位、非type flags变化不造成身份变化、类型/身份不满足原拒绝仍在。必要正常及有意义失败足够，不新全异常矩阵、旧七fixture20wait/八摘要或全G模拟平台；不调用entry/main/SSH、不读本机或VM proc。首失败原件保留，不改断言/旧sealed expected凑绿，所需最小离线修正可在本段完成。PM完整独核新manifest许可/hash/bytes、全部差量/相关函数与实际consumer、合成输入/断言/结果；原未变G/15读集/保护/正常失败partial预算按PM4638准确版复用，核无新增采样、漏账或退出变化。单遍173514600≠全窗regular174291069/29次，MAX_IO402653184/syscalls1048576/180-240-265秒/64KiB均不变；须改G/保护/预算/读集/consumer语义或权限即首冲突交SUP。

本PM首业务动作前自核本任：连续性是刚完整独审同一parser/consumer/源预算/首结果及官方字段来源，可直接审一处明确类型来源差量，换任将重复必要源与许可理解；可靠性是已核契约/历史unknown/关闭窗口/新旧held清楚、无在途源写或现场，旧5ea1取得已由PM4656独核闭合，不重做迁移或保管；可观察终点为离线候选及必要合成的首份PM独立实质审查结果，或更早真实来源/许可/保护/控制/预算冲突，证明或上下文承压提前按DELIVERY交回。源改动/新pins不延长本次到界依据，首结果安全高层checkpoint/decision交稳定SUP复议下一有据有限区间或唯一交接，不自动第二段。

原PM/W assigned/配置/owner/writer保持，resource78454/9b1ee424本段无修改必要；连接1/auth1/batch1/mkdir0/rename0、原once消耗关闭/permitfalse/两恢复门false/returnedfalse、新observerheld/descendantsunproven与旧4480/local2061771-start9303339全部后代孤儿exe-only33551完整保留。旧remote/reader/observer exit1与SSH关闭不替accepted begin/end=null，prebegin工具0不替accepted end门。31产品测试+5材料冻结、17文档PM原位单写，53paths92表/完整产品合同保持。无采样/现场permit/stop-kill-resetfailed/CA-update-hooks/四moved-runtime-start/normal/PM终验acceptmerge；VM.5/NAS/Corebinary/SSH keys及所有原件失败private/seals/refs/cache原址保全，每git禁auto gc/maintenance、fetch no-auto-maintenance，不新树/branch/helper/能力。完整环境和产品尚未delivered。

PM4651已结束只读调查的准确结论仍保留：原status Kthread必需存在上游v6.3/v6.4版本前提，旧安全结果不保存解析键集或flags，具体缺键和目标版本unknown；stat flags已有成熟来源但替换属于契约变更。本次SUP明确批准上述离线契约差量，未批准之前提出的新现场取证建议。官方源和HTTP429记录、旧首结论/原失败不改；本次不为补版本扩搜历史目录。原产品Reference行为没有变化，只在Task/README本题当前段及三Issue同步有限授权，实际W取得准确新全文合同/完整差量后工作。

以下SUP4626范围与首结果为已结束区间的有效记录，保留固定事实与约束；当前离线候选范围以上段为准。

稳定SUPERVISOR实际 `01a1e9f9-8a76-73d3-be2b-f246e6ae0589`（capi/Astra-high），PM实际 `01a1e992-ea87-7881-ac73-2fb38ea64c65`（capi/Astra-medium），原W唯一capi继任实际 `01a1e998-4ba0-7080-9ef8-bb26f3cd916c`（Sol-high）均已真实换绑，原assigned/PM分支/W detached474ad保持。原PM管理owner窄转后SHA83b19017；13:18:47Z唯一原resource仅writer_thread从root1e961窄转新W1e998，完整readback SHA2bbbc87d2d6ea4ec1c0c3770c00b6af889dfb3b3f21f999a9929bbfd2e3a5d28，77306bytes、其他全部字段不变。PM已核W完整理解/配置/旧自然终态空队列/实际绑定；本次W已全文核原resource与before/after，安全保管回执11598bytes/SHA c7827c17af6810989432467b1123d61e6c588679b41a1873077a9a5617ea5f78已获PM独核，全部旧责任和准确5e36ced8合同实际取得均已交清；13:25:08Z向该实际W派同候选完整计账接线修正/必要合成验证，非现场permit。原4592成果与保管/617ede回执不重做，旧PM/W准确归档独立不挡业务；候选创建不冒保管。

本任完整当前安排为SUP4626 `sup4626-accounting-next-arrangement.md`，沿SUP4619及4530/4556/4572/4608准确固定合同。PM4626首根fstat预算反证已由SUP明确接续，非新审批门：同一固定候选在原W自有.local保留旧4581/4572原件，按既有io/account机制一并修listxattr成功返回names后及时累计（后续首失败不漏、正常不双计）、首次根目录fstat接入现有io再保原meta/guard，以及完整静态审查发现的同类正常或已有失败路径真实可达漏接/漏计/双计。根fstat具体用现有io('fstat', subject('/', 'resource_directory'), os.fstat, fd)，记该次syscall、512预留和九声明stat字段JSON字节。每个同类准确调用点、来源、前后行为和必要验证记入同次差量，不逐点机械请示；不新增采样、guard、异常或类型策略、抽象层、平台及理论性全异常补强，须改变业务行为/保护语义/机制即超界。

同次仅必要适配真实PM/W身份、closed schema准确anchor_dev/anchor_ino两键及直接pins/manifest。原producer现有proc目录FD fstat整数来源、consumer通用值过滤/未知键拒绝保持，不恢复SUP4608撤销的字段专属整数前置、不删guard。固定业务expected不改，不以旧owner冒新身份，不把身份pins与业务期望混改。必要验证仅安全合成数据走原实际consumer/记账入口：根首次stat一次入账，names正常及一个有意义后续失败无漏/双计，两anchor正常/失败记录保留且未知键拒绝；允许明确缺口所需最小本地迭代并保失败。入口若须新平台或改原行为才可验证则报告准确依赖，不扩大矩阵。上述修正及合成验证阶段无现场entry/SSH/认证/原件样本；其后只按下文PM4638独立许可进入原唯一窗口，不重跑七fixture20wait或八旧摘要。

本PM已按明确manifest逐件核许可/bytes/hash并全文独读原10候选，包括实际read/remote/entry、schema、budget、plan、static、pins/acquisition及81564-byte固定expected全部301trust行（公共字段无损展开、重建相等）；原control12采用子树与嵌入CONTROL准确对应的旧版本事实复用，不重找历史来源。最终candidate4627的23项manifest许可/hash/bytes、原整源与完整实际差量、真实provider-consumer、完整G及全部正常/已有失败/partial预算已由本PM独核；必要九项原入口合成与首失败保留证据均已核。PM4638独审成立，14:00:36Z仅打开原fresh_content4556条件permit，14:01:36Z原唯一执行令已送实际W并获handled；W4642已交首结果，PM逐件核10项安全manifest许可/hash/bytes及全部原safe收据后独核：phase0类型证据键集guard未成立，完整G未启动、15项内容未采样。连接1/auth1/remote batch1、mkdir0/rename0；具体缺失键unknown，不猜Kthread、不改类型策略/guard或重跑。12+3单遍max173514600不等全窗预算，R/tls.crt的1151仍前向cap非历史size；MAX_IO402653184、syscalls1048576、全部原有限计数、remote180/SSH240/local265秒、64KiB固定。正确计账后真实推导超限即冲突，不能改预算或少算凑过。

真实控制/solewriter/精确pins一致且全审成，本PM曾自行签原同一窗口独立条件permit（原P/pm4638-fresh4556-once-permit.json，SHA c840d81c91ff8438e7d98bc89402ac541995c7f6b65cd7453b4dbd4041e8f1cc），无普通SUP二次审批；该原唯一窗口现已消耗并关闭，实际一次strict连接/认证/批次，完整G及原两准确link/receiver条件均过才逐项rename链接本体。两次非事务，首失败保实际位置，不自动第二现场/重试/回滚。unknown不填0；remote begin/end/实际exit、直接childwait、SSH排空close分层。原root共享VM profile/准确known_hosts只在该明确窗口由实际W窄内存用，不复制公开认证、不读root Codex认证。不预probe/测速。

本任SUP4626有限区间已到界：原W账号保管、同候选完整计账接线/两键/真实身份pins与独审已成，原唯一现场首结果也已由PM独核安全高层，按原链交SUP落实下一有界接续或唯一继任。终点是该首结果，或首个超出机械接线的准确来源/权限/保护/owner/固定expected/G/读集/预算冲突，或必要本地验证显示须改变原行为的实质问题。同类已授接线遗漏不再作单点审批终点；上下文不可靠/证明明显增长/已决边界混淆提前按DELIVERY交接。到界三依据：同一已审候选/精确permit/pins/唯一W执行与首次原件独核、关闭记账构成连续责任链；准确guard、真实计数和分层退出已证，具体缺键/未到G/新旧held明确未知，可靠性边界清楚；原首结果终点现已满足，执行续任依据失效，不支持第二修源/现场。PM原P的pm4642-unique-first-result-independent-review.md及resource-close-receipt为实际交回依据。下一建议由SUP明确既有类型证据合同/准确来源的有限审查，新增现场读集或类型/guard策略必须另授，不以猜测缺Kthread修补。

当前returnedfalse、恢复两总门false；旧two_links4530及已消耗fresh_content4556 permit均false。14:09:44Z PM仅在原resource该窗口记连接1/认证1/批次1/rename0、same_unexecuted_windowfalse、准确首结果及新增held；完整readback78454bytes/SHA9b1ee424e991234e3eaaaed9f5b866e67eb161b23b66f5e53905973ee3d9ffa6，其他全部resource字段完整保持。reader1181827/observer1181829真实wait与exit1、remote实际exit1及SSH双流排空close已证；outer wrapper exit0不冒成功。accepted remote begin/end均null，prebegin directtools0/allwaittrue不替accepted工具退出门，new_observer held与new_runtime_descendants_unproven继续保留。旧4480held及local2061771/start9303339全部后代孤儿/exe-only/33551责任连续，局部动作不冒fullowned/归还。无stop/kill/resetfailed、journalCA/update/hooks重放、四moved/runtime/start、产品normal、PM不同输入终验/accept/merge；VM.5/NAS/Corebinary/SSH密钥不动。31产品测试+5材料仍冻结，PM17文档原位单写push/三Issue读回和实际W取版，53paths/92表/完整业务正文保持。全部原件/成功失败/private/refs/cache原址保全，每git禁gc.auto/maintenance.auto、fetch no-auto-maintenance，不新树/branch/Role/产品任务。完整环境归还与两模板六步及产品生命周期未成，不delivered。原P的pm4620/w4623/pm4626/pm4627安全理解、唯一request/result、首反证、独审与窄转收据为本次准确入口。

4556三关系静态段已完成PM独核：八旧digest与同次前后字段逐member对应；temporary-services完整expected/十保护项及archive、五unmoved完整baseline来源缺项撤销。旧内容至动作时保护尚未证，非G不可行或用户/外部provider待办。旧4459成果/phase5未到及所有旧窗口关闭计数保留。

本段依据 `sup4556-fresh-content-complete-G-once`，明确选择动作当次内容等固定保存点：新独立条件窗口仅原W内存流式摘要固定8个originals regular（49017566bytes）、canonical-save.tar（86773760bytes）和五unmoved中的3regular（37720815bytes），合计12项173512141bytes。此差量仅替代本新窗口“不重读八内容”限制；禁止解析/提取/输出/复制内容、SQLite查询或读额外canonical测试内容，PM/SUP只审安全投影。固定expected、准确group-member、nofollow/noatime、前后identity/规定metadata/xattrs与完整成员保护不降。

4572首源读集差量已独核；本段依据 `sup4572-three-exact-content-full-G-once` 为原同一4556窗口增加三个准确对象内存摘要（本次首结果未到该采样）：R/new-objects/xui-pm13-2250-w-journal.service按原expected size157/SHA50f25d32及完整metadata/xattrs；R/new-objects/xui-pm13-2250-w.crt按原expected size1151/SHA3d7458c7及完整metadata/xattrs；R/tls.crt保留同一固定CA SHA，前向容量上限1151bytes，不冒其历史size或新增完整baseline。第三项先核实际regular/路径对应/size，未知、负值或超过1151先停；0–1151按实际size有界完整读取，不截断算hash、不要求size等1151冒旧guard。三项前后身份/规定metadata/xattrs稳定，仅安全投影，不解析/输出/复制正文，不删原sha保护。

12+3单遍内容上限173514600bytes（三项上限2459），不含保护记录/trust-before/bundle/procFD或有限重复guard，实际完整源须固定全部次数/总读量与正常失败出口；180/240/265秒、64KiB及最多一次连接/认证/批次不增。未知尚未审成不冒预算失败。原窗口计数不重置；原4581候选保留，最终candidate4627已独审；PM4638曾签原同一条件permit并派唯一执行，首结果现已PM4642独核，窗口关闭且不可重用。按SUP4626，终点为原唯一窗口首结果经PM独核交回，或首个超出既有机械计账接线的准确来源/权限/保护/owner/固定expected/G/读集/预算冲突，或必要本地验证显示须改变原行为的实质问题；同类已授漏接/漏计/双计在同次修正内处理，不逐点请示，不自动第二现场。旧1e8fc至1e961保管已成；本次capi PM/W迁移及原resource owner/writer窄转、完整回读与保管回执独核均已交清，最终修正候选及必要验证已获PM4638完整独核，不重做旧接续。

PM已独审明确manifest许可/hash、完整源/直接调用/安全输出/失败退出及实际总读量/PID/FD/成员预算，并曾签上述原同一窗口独立permit管理原W一次strict连接/认证/远端批次；首结果到界后已关闭该permit。remote工作及退出180秒、SSH收流关闭240秒、本地入口含wait265秒、安全输出64KiB不增，不连测速/预probe、不重试。共享profile及准确pin只由原W在本次窄内存消费；PM4638签发曾授权本次原唯一入口，当前首安全结果已独核且窗口消耗；实际phase0 guard失败不冒G通过、rename或完整环境归还，禁止再次执行该入口。

固定12项当次内容等值只补内容关系，不替完整G：同machine/boot/root04、真实soleW/无并发、完整保护记录/四保管/五unmoved/runtime、原unit/tree/flags/enabled/MainPID0且inactive或failed、无live/residual/DBwriter及固定fixture/journal/32551-32550/相关namespace-FD覆盖均须成立。未知/拒绝/变化/超限停。原trust-before、两trust top和唯一bundle许可沿4530；仅所有G与前trust仅多准确两member、07:37全metadata/target/xattrs及receiver原父同FS/非重定向/专属空缺成立，才逐项rename两link本体至原R/new-objects/trust-links-return-01，随后完整trust比较。两次非事务，首冲突保实际位置，不补跑/回滚。

本任按SUP4626完成同一固定候选的完整既有采样计账接线、两schema键/真实身份pins及必要最小合成验证，由PM完整独核源/G/全部正常与已有失败预算；同类已授机械接线遗漏不另作单点审批终点。结束于原唯一窗口首结果经PM独核交SUP，或首个超出机械接线的准确来源/权限/保护/owner/固定expected/G/读集/预算冲突，或必要本地验证显示须改变原行为的实质问题；不自动第二内容/现场段或四moved/runtime。旧4480held、local2061771/start9303339及完整后代孤儿/exe-only/33551责任不销；无stop/kill/resetfailed、journalCA/update/hooks重放、四moved/runtime/start/产品normal/PM终验/accept/merge。全部原件/private/失败/refs/cache保留，完整归还与产品六步未交。入口为PM原interval20的sup4572-three-exact-content-full-G-once.md、sup4556-fresh-content-complete-G-once.md、fresh4556-PM-first-source-conflict.md、current-next.json；下方历史窗口不覆盖本段。

## 当前仅安全有限区间：normal04 owner核与必要归还

> 以下为4404及更早的历史过程，旧actual/等待来源/执行窗口不再作为当前指令。

稳定SUP actual1e21f的sup4252-normal04-safe-owner-return-only（正文SHA47cbf794019a2f13f4f3995c7ad902cf4c1886322ca10b4316aec560b49655e5）仍是本段安全保全边界；sup4255权限偏移同PM交接及sup4264实际接管确认后，由唯一PM03 actual1e29f/Sol-max管理同一W1df4f/Sol-high；首必要链4271已到界，SUP实际sup4271-recorded-stop-semantic-remaining-return明确只续一次原root04剩余安全段。W源474ad完整prepare595.824888秒/exit0、六binary/完整182333649-byte Chromium ZIP及同exe141实启由明确获准公开原件支持；normal04于03:56:32至03:57:09Z仅一次36.789618秒/exit1，首Cancel的select已找到但选项缺失30秒超时，尚无完整六case。finally首Core必须inactive的guard挡住后续Agent/fixture/journal/CA/原件/runtime回置、静止比较和start；03:57即时state/PID/owner及原因仍unknown，不能由04:32观察反填。WTask0阶段报告不冒PM SQL独验，产品normal权关闭、writer_returned=false。

**原一次只读已完成并亲核：** 原PM04:26:27Z实际accepted的owner请求/turn1e29b没有重发。W在04:31:59.357至04:32:00.036Z一次有界owner/boot/savepoint批次exit0/SSHclosed/read1-write0；PM先核interval09明确allowed/denied及PM_read_allowed清单，再读获准原件独立重算：same machine/boot、本次四moved原件与完整静止保存点全字段相等、五unmoved canonical未变、21 tar成员及完整state.db集合对应。04:32实际Core failed/failed-PID0仅证明该观察时点；已证本次Agent13414/start647235/build、fixture13423/start647240/root/listener归属，CA同root证书hash留必要动作前guard。不开原SQLite、不读原配置业务内容/完整敏感argv，不扫旧根或重复第五probe。旧直接seal独验表述撤回并保interval-06/private-boundary-correction.md；源码、metadata、文件名或路径清单不产生私料读取许可，PM与W产品私料继续隔离。

**首必要归还实际结果（4268/4269）：** 原PM03安全请求04:50:51Z实际accepted同W turn1e2b1，仅一次04:57:16.702至04:57:17.338Z/0.635354秒/exit1；PM先核新明确allow/deny，14入口SHA匹配，公开原始stdout与实际安全源码对应全部fresh exact action guards passed（same boot/point/moved4-unmoved5/保护件/精确Agent-fixture-CorePID0/CA-root证书hash/runtime）。systemctl stop两标准服务及Wjournal返回后，源码仍硬要求两unit ActiveState==inactive/MainPID0/enabled，报standard service not stopped safely；实际after-stop unit字段未导出，不能确定具体unit/字段、把先前failed反填此刻或称foreignowner。DB holder复核、fixture TERM、journal/CA-trust、原件/runtime回置、静止比较、start/UDS/newstrictSSH均未由本调用执行。首次源码/失败原件保原址、不自动第二归还/独立probe，writer仍同W。SUP已在4271处理turn明确一次剩余有限接续；PM已按新明确allow/deny核准两处停止语义与完整余项，随后唯一入口cutoff未调用wrapper，当前writefalse：当前真实两标准unit保持原unit/tree/links/flags/enabled/MainPID0，状态可inactive或failed且必须同时无livePID/同unit残余执行进程/DB写者；先记实际unit/进程/FD与阶段及具体失败项再判断，统一新脚本poststop和static两处，保持完整owner/point和静止全字段比较，从已完成phase继续，不能盲重放stop/restore、削弱guard、读取原SQLite或private、回灌旧DB/手删sidecar或为active合法DB变化回滚。

**单writer与本任结束点：** 原唯一resource-writer.json已实际owner1e2e7/soleW1df4f/writer_returned=false；首必要链已失败，sup4271唯一remaining请求已实际accepted1e2d9但在本地入口cutoff，approved wrapper未调用、remaining尝试0/SSH-VM0。旧execution/write入口已关闭，产品normal授权0；本任SUP4287新窗口已由同W实际执行一次remaining并在trust成员集合冲突exit1，当前追加execution/write关闭、attempts1；未完安全仍归同W保管。旧预算不沿用，不自动重发。先完整静止回置，再原standard enabled-active/新PID/UDS/strictSSH及全部本地/远端owned和SSH终态，PM独立高层核且W真实交回才returnedtrue；此前不pause/close/release挡住现场责任，PM远端writer始终0。root04/原9组/run、33551/32551-32550/Wjournal-CA/SSH-auth-hostkeys边界不扩，Core binary只读，VM22.5/NAS不动。31产品测试+5材料冻结474ad，只同W自有.local最小安全脚本/收据；17文档及2250/2251/1076 current由PM单写，53路径/92表/完整Goal保持，所有根/失败/预封/private/refs/cache原址保全。首实际归还失败/记录缺口已触发本任高层checkpoint与到界复核，由SUP当次落实下一有据有限段或唯一同任务接续；无模板诊断修正、第二normal、PM产品独验/Waccept/merge或能力delivered权。

**本任PM04一次剩余安全段已到界（4299）：** SUP4287明确本任原root04一次remaining，entry07:15UTC/安全07:25/PM07:35、remote180s/channel240s；实际06:11:08.954Z accepted同W1e2fb，06:11:55.420389–06:11:56.488850Z已审wrapper7283/remote742一次1.068461s/exit1，入口余量充分，非预算失败。PM先核新明确manifest的16非私入口SHA/bytes及完整原stdout/stderr/阶段/源：fresh same machineboot/完整point/moved4-unmoved5/保护件/CA-runtime guards通过，entry与poststop实录Agentinactive/deadPID0、Corefailed/failedPID0、两enabled、无unit残余/DBFD，SSH341active，不回填04:57或03:57；已静止未重放标准stop。已过精确fixture owner条件及无listener阶段，W报告TERM但原stdout未导出该条件分支，PM不据条件源码冒实际kill。准确journal unit与CA已rename原ROOT/new-objects，official update-ca-certificates成功返回后报fixture and trust return / trust member set changed（组装行174）；具体top/增删成员未导出，不猜因果或放宽标准。四moved原件回位/runtime/static/daemon-reload-start/standardactive新PID/UDS/newstrictSSH/最终remote全owned0均未执行，原件仍originals/测试canonical与DB现址，测试journal/CA已保全移存；无SQLite/旧DBtar回灌或手删sidecar。wrapper1833375/parent1833374已exit1/childreaped，PM本地fresh核PID不存在/33551无listener、Wnativecompleted/errornull/fullqueue0；本次SSHfinally关闭不冒归还后newstrictSSH或remote全owned0。原resource已关闭追加execution/write、attempts1/returnedfalse，不pause/release现场责任。PM高层checkpoint4299及原件许可/局限保checkpoint4287/PM04-first-remaining-result-checkpoint.md；SUP4299一次必要trust只读已于06:41:59.785275–06:42:00.288879Z/0.503604s/exit0完成，strict认证1/channel1、remote0.020011s；14明确非私原件SHA/bytes、完整raw及已审86fc/0bfe源次序经PM核，same machineboot/root04/trust-before保护与同批metadata guard过。/etc/ssl/certs记录298→300，added ce30036d.0→xui-pm13-2250-w.pem、该pem→/usr/local/share/ca-certificates/xui-pm13-2250-w.crt两symlink，removed0；changed根mtime及ca-certificates.crt inode3414→2295/mtime，其余296声明字段相同。另一trust top /usr/local/share/ca-certificates记录1→1仅根，成员无增删、仅根mtime变，CA target非当前成员。只按路径/target图识别，不跟随目标/读取证书内容或重采sha，不能称bundle字节相同、完整trust恢复或两链接独立归属已证。三已有owned日志安全投影0added0removed/更新hookdone、两phase与原trust失败相符，数字officialexit未保存、不补造TERM分支。无VM显式写或新unitDBownerprobe；父1876923/子1876924退出/childreaped，PM06:46:23本地fresh核不存在，SSHfinallyclosed不冒原remote全owned0或归还后newstrictSSH。只读attempt1/入口关闭，恢复attempt1/writefalse/returnedfalse，已做journal-CA移存/update-ca不重放，未完原件/runtime/static/active新PID/UDS/newstrictSSH/全owned仍未做。首差项checkpoint4311与379current/三Issue/同W取得已闭环。SUP4313本地已有源/原件/权限依据已完成，PM按明确manifest核31非私入口及新增normal04完整相关上下文/既有安全投影，authSSHVM0。原474ad inventory记录8stat字段+regular sha256/symlink target/xattrs；03:56:36.352464Z是trust-before最后写文件mtime，保存点是字段/hash描述，原CANON/tar/MOVED不含两个trust top或bundle，未作独立实体备份。原bundle inode3414在06:42同path为2295，现址/副本无已存证据，不冒全局消失或原canonical损坏。原normal restore387-394与实际742142-147均只比较完整成员及mode/uid/gid/sha256/target/xattrs，不含inode/mtime；原注释明确官方重建可改目录metadata，非本次放宽。canonical742160仍整份全字段/内容及DB集合相同。两链接由本题CA复制/官方调用、前缺后增和target时间关联支持，但排他创建归属、实际VM工具源码机制与当前bundle内容未证；0added0removed日志并列保留，不猜因果或据名称处置。现依据不足发恢复写链，亦未证明整体不可恢复。4321本地高层与871current/三Issue/同W取得已闭环；完整四项依据保PM interval12/PM-trust-original-basis-checkpoint.md。SUP4321唯一bundle/tool只读已07:37:39.434283–.941966Z/0.507683s/exit0，remote0.011742s、strict认证1/channel1，19明确非私入口与raw全解析/工具全文由PM独核。原保护baseline相同；准确bundle222073bytes SHA947cc5418a9cb39b775d5ef0cf17987da8bf9f6a1b6f8e9786a382dd5efcf4fb等原，baseline/current两top唯一regular，无extra regular内容读取；证书字节未解析/输出/复制保存。旧成员mode/uid/gid/target/xattrs及唯一regular sha已等，集合仍多ce30036d.0 inode2289→本题pem、pem inode2288→准确CA两link，trust未还；bundle inode3414→2295/mtime与两top根mtime差异保留，不冒原实体归位，canonical全字段不变。工具准确/usr/sbin/update-ca-certificates非链接regular5672bytes SHA2cb06c85b5f01c4f6b72c3983d9f66d44aac0a7ac997ee55e7e429aedbc3934d，当前源码0/0跳过孤链清理/rehash，TEMPBUNDLE存在可独立mv；与固定222bytes/e781安装日志1added0removed、旧return0/0、两link和bundle同内容新inode相容，增强本题关联，不冒03:56版本同一/排他创建PID-syscall或历史fresh分支。工具及hooks未执行，配置与hooks内容未读取。父1963725/子1963761退出reaped、本次SSH关闭，PM07:43:27fresh核两PID不存在，不冒原remote全owned0/归还后newstrictSSH。新bundle-tool1入口false，旧readonly1/restore1writefalse/returnedfalse，原四moved/runtime/static/active新PID/UDS/newstrict归还SSH/fullowned未还。4330高层与581current/三Issue/同W取得已闭环，原完整结果保PM interval13/PM-bundle-tool-first-result-checkpoint.md。PM04已独核4404首root2061771/start9303339既有依据：15项明确非私manifest及06ae四Git对象一致，四节点实来源不含目标；同UID/GID/caps、PPid10与ns权限规则不证归属，PR_GET_DUMPABLE仅调用者自身。缺准确创建/代际/原host-namespace/职责退出的既有记录提供者，由稳定SUP1e46b接续裁决；不猜foreign或排他根因。完整owned/33551仍未证，原producer直接退出与条件式孤儿判据不代全覆盖。未制作执行固定观察，新观察0，四旧本地各1闭、scene0两门false/returnedfalse，同W保管root04。本段首高层已到界，仅闭合当前文档与原请求，不新probe/scan/修源实跑/SSHVM/归还窗/产品。入口PM interval20/PM-root-attribution-basis-checkpoint.md、PM-independent-root-basis-check.json及result-access-check.json；W4401/4402已返，4403原turn completed/errornull/idle为普通结束。历史本段授权：SUP4393继任actual1e46b已真实接管，明确同PM/同W仅形成root2061771/start9303339来源/权限及全部本地owned含后代孤儿exe-only/33551/代际退出依据。复用双读者完整源/现有启动句柄与平台规则，不按同UID-GID-cap或PPid10猜foreign/排他根因；已有非私材料足够直接高层。确需新信息时先PM全文审最小源/准确allowdeny/用途输出预算，最多一次固定原对象及读取者自身必要身份/namespace观察；仅已有准确创建记录支持才纳入最小直接关系，不追父链/新PID、不重复已知同条件exe EACCES。新固定批0门false，旧visibility1/complete1/localvalidation1/ancestry1均闭、scene0两门false/returnedfalse；不完整scan/修源实跑/策略变更/SSHVM/恢复或产品。首有据完整高层或不可消解来源权限owner预算冲突交稳定SUP；入口PM interval20/work-interval.json。 历史首可见性结果：SUP4381新visibility唯一12:39:07实际1/exit1，PM按20非私原件独核checkpoint4393：capi rq-2421807-1读取2061746/start9303328当前snapshot成功，request/queued/rootaccepted各1，源实收绑定成立但不倒推旧exe/归属。首r-2421807-331 root readlink /proc/2061771/exe errno13；前start9303339/PPid10/四UID-GID0/CapEff-Prm a82435fb与helper采样相同、有效ptracefalse，目标namespace/dumpable/LSM未证不排他归因。初始32仅分类10(root9/capi1)，完整owned/33551false；667原行/root331对330成功1error/caller79对全成功，六目录标签与真实open路径不符原样记录，整理首AssertionError非新验证失败，root错误路径不受影响。本次root协议+sudo/entry父reap退出，无timeout/held未知，root数值exit1仍源谓词推定。新visibility1已闭/旧三1闭/scene0两门false/returnedfalse，无SSHVM；首权限覆盖界交稳定SUP决定，不自动第二scan/修源或现场。入口PM interval19/PM-visibility-first-result-checkpoint.md。 历史本段授权：SUP4381继任actual1e432已真实接管，明确同PM/同W本地归属与可见性有限段：沿已实现完整source-bound/owned33551源、PID2061746历史errno13及平台proc访问规则，核实际读取身份与目标身份影响，自主最小适配capi/必要helper安排；单一UID或EACCES不能证明所有合规读取失败/排他根因。保持未知/exe-only/后代孤儿/代际退出及完整责任，PM全文审新源/allowdeny/调用和退出预算，有区别于4381的依据后最多一次新本地完整验证；源层不可消解冲突直接交回，不重复已知同条件必败路线。新visibility验证0门false，旧complete1/localvalidation1/ancestry1闭，scene0两门false/returnedfalse，无SSHVM/现场窗/产品；不改系统策略或读private，首实际结果或权限/owner/完整性/退出冲突交稳定SUP决定接续。入口PM interval19/work-interval.json。 历史首实际结果：SUP4374唯一完整本地验证11:33:22实际1/exit1，PM按19非私原件独核checkpoint4381：direct2313583/start10329392→root2313584/start10329393及实收reader/meta来源绑定通过，首r-2313584-314 readlink /proc/2061746/exe errno13；前PID2061746/start9303328/PPid1/四UID1002，失败后未复读，exe/owned归属/排他原因未证。初始39仅分类9，coverage/owned_observed/33551_observed false，空数组非clear。root同进程final+sudo wait/reap1、entry2313575由parent2313574 reap1；root具体exit1为固定源谓词推定非独立waitpid，外launcher0仅收据，无timeout/held未知或额外PIDprobe。新provenance1入口关闭、旧validation1/ancestry1闭、scene0两门false/returnedfalse，无SSHVM。源完整已实现，本界真实权限/覆盖缺口交稳定SUP决定；不自动第二scan/诊断/改源实跑或现场窗。入口PM interval18/PM-complete-local-first-result-checkpoint.md。 历史本段授权：SUP4374明确同PM/同W有界补齐准确spawn来源、完整reader/classifier、33551和正常/失败/超时退出的一条本地入口，修正已证明自身节点在读取exe前按当次来源/代际排除；未知、exe-only、后代/退出不可判定不冒foreign或fullowned。普通函数/接线在本段完成，PM全文核新源/allowdeny/真实capi与最小helper/预算后最多一次实际本地验证，不要求预证所有未知PID可读；首原权限内不可消解源/owner/完整性/退出预算冲突或首实际结果交稳定SUP。新验证仍0，旧validation1/ancestry1闭、现场chain0/两门false/returnedfalse，无SSHVM/恢复或产品动作，不改系统策略/私料范围。原源失败保全，31+5冻结474ad/17PM单写；入口PM interval18/work-interval.json。 历史首源结果：SUP4364来源准备首结果已PM按13非私入口独核checkpoint4374：仅直接Popen绑定reference6c7dc29d定义/compile，无完整reader/caller/entry，验证0。PM核f6行90–102先读exe再检查exclusions，单修祖先绑定仍会scan触及已知sudo exe拒绝；须有据使用来源排除且不漏未知对象。历史PID/argv/UID子集尚未覆盖exe-only/后代未知与33551，不将原全读实现当合同，也不冒全局不可行；完整责任/退出预算方案未备。新provenance0门false、无sudo-proc/SSHVM，旧validation1/ancestry1闭/场景chain0两门false/returnedfalse。首源覆盖缺项交稳定SUP决定，不运行reference或未备路线、不自动改源验证；入口PM interval17/PM-provenance-source-coverage-checkpoint.md。SUP4364继任actual1e3dc已真实接管，sup4364-takeover-provenance-full-owned-once明确同PM/同W下一有限段为最小启动来源绑定与完整本地owned33551方法准备，PM全文源/许可/覆盖与退出预算判断成立后最多一次必要本地验证。准确启动路径/直接子句柄PID代际可作为来源证据，不可读不能冒非本题或已退出，不一概跳过/部分遍历冒fullowned；必要非本题argv匹配仅内存，不读env/HOME/auth/config/DB/private。不sudo整wrapper、不改capabilities/ptrace/proc或系统策略、不制造进程；源层已知方法不可行直接交缺项不重复必败验证。首完整本地权限来源高层或首源/权限/owner/覆盖/退出预算冲突交稳定SUP，不第二验证/诊断/改源重跑或现场窗。旧validation1/ancestry1闭，新增验证0、现场chain0两门false/returnedfalse，原源失败/root04同W保管，原两比较/已决两link保全保持。SUP4355唯一祖先定位10:07:16 entry0.071162s/exit1，PM按19非私原件/85行raw独核checkpoint4363：39组配对、38成功后h-2183362-39 readlink /proc/2183361/exe errno13；此前stat/status成功、start9812768/PPid2183353/UID[1002,0,0,0]但exe身份未证。自身helper UID0/CapEff a82435fb/ptrace有效位false仅事实，不排他归因，不倒填旧4355 failed syscall。主capi保持、sudo返回1/helper原失败退出、entry父reap1/外launcher0分开；新诊断1门关闭，旧validation1/场景chain0两门false/returnedfalse，不fullowned33551/SSHVM。祖先exe用于准确sudo排除；父子代际可作关联但还缺准确spawn子进程来源绑定，当前不跳过不可读PID/实施修法。首边界交稳定SUP再定有限安排或同Role接续；入口PM interval16/PM-ancestry-first-result-checkpoint.md。SUP4355（sup4355-local-ancestry-syscall-once）据首roothelper祖先guard errno13但直接failed syscall未录，明确同PM/同W下一有限段仅原源定向核后一次祖先guard本地只读定位。主capi不变，必要hash-pinned helper只取自身UID/有效能力安全投影及准确祖先链，每调用前记PID代际/路径类别/操作ID，后记success或errno；首失败结束，不进全PID扫描/owned33551、不SSHVM/归还wrapper/产品，不改capabilities/ptrace/proc或系统策略、不输出argv/env/私料。新诊断单独计数0，旧localvalidation1已闭、恢复链0/现场门false/returnedfalse；interval15过时actual_validation_count已纠正为1并保前态。PM先核新源/许可/退出及有限预算再发同W一次定位，首直接调用/身份权限/必要性高层或更早冲突交稳定SUP，不自动第二定位/修源实跑或现场窗。SUP4342本地唯一验证09:38:29实际exit1，PM按15明确非私原件/raw独核并checkpoint4355：主capi1002未变，sudo1/helper UID0及PID2140674-start9640114真实开始结束，祖先guard首PermissionError13；last PID2140673/readstatus仅最后上下文，直接failed syscall未录，不猜status/exe或权限原因。enumerated0/coveragefalse，owned/33551均未观察，空默认数组非clear；helper原失败退出+sudo返回1，child2140665由2140664 wait/reap，外launcher exit0按W工具回执，无额外PIDprobe。local validation实记1且门关闭，现场归还chain0/两门false/returnedfalse，原源/原件保持。首真实权限冲突到界，原180/240/265设计未获完整扫描耗时证据，下一有限段交稳定SUP裁决，不自动探针/修源/第二验证或现场窗。入口PM interval15/PM-local-owned-first-result-checkpoint.md。SUP4342继任actual1e393已实际接管，sup4342-takeover-local-owned-permission-once明确下一段仅同PM/同W本地owned证据权限最小修正准备及PM先核后一次必要本地验证。不得sudo整条wrapper/迁移主capi身份，不忽略不可读PID冒完整owned；仅必要特权helper读取本题归属所需进程身份，内容匹配仅内存、不公开保存非本题argv/env/私料。覆盖原owned责任，区分竞态退出与不可判定，首权限/owner/完整性冲突交回不第二验证。原bf2ddf/8441/4dc/control及失败保全；31+5冻结474ad、17PM单写，source/allowdeny/调用链/真实用户和输出失败路径先核，再同W实际最小验证，不运行产品/fixture/SSH/VM或归还wrapper、不制造测试进程。首权限/覆盖/本地退出高层后由稳定SUP再定现场有限段；当前无新现场窗口，新归还链0/两门false/returnedfalse，同W持续保管。SUP4339原09:00决定明确not_sent，旧PM turn1e375实际quota403 failed不冒自然完成或现场失败；sup4339-unsent-control-resume-original-pm沿已active原链给唯一09:20entry/09:30安全/09:40高层，仅补最后control和最多首次执行。PM最后核原bf2ddf wrapper发现全/proc读取exe在本题root匹配之前、任何PermissionError直接终止；本地capi UID1002只读/proc/1/exe实errno13，当前源因此不能过SSH前owned检查。首源冲突已checkpoint4342，未改/调用源、未发执行令/开门、新链0/authSSHVM0/returnedfalse；本段到界交稳定SUP，不自行忽略权限错误/补源再跑/延窗。原比较/对象/单W保管不变，入口PM interval14/PM-final-control-source-conflict.md。本段首结果为进入前预算冲突（PM checkpoint4339）：同W08:19:32Z备妥21明确非私入口的新源包、08:20:27Z回执；PM已核入口SHA/bytes及完整wrapper/remote/helper/预算，08:28:58Z余62秒，最后control一致性/批准和传递入口无可靠余量，08:29:35Z交SUP。执行令未发、执行及写门始终false、新链attempt0/authSSHVM0；不冒已完成最终source approval，不自动延窗。原prepare turn completed/error=null/idle不冒现场或模型故障。两link/四原件/runtime及全部归还后证明未新增，returnedfalse和唯一W保管持续；本任到首预算冲突边界，稳定SUP处理turn决定下一有限段或同Role接续。原件入口PM interval14/PM-before-entry-budget-checkpoint.md。SUP4330（sup4330-once-links-preserve-and-remaining-return）已据原源/前缺后增/安装1-0与返回0-0/准确target及07:37bundle相同承担仅两link条件式保全判断，不冒历史PID事件；明确同PM04/同W一次新的剩余安全链。PM先明确allowdeny并全文核新最小源/调用参数/输出失败路径与180s remote/240s channel确能容纳全部剩余步骤；新08:30UTC最晚entry、08:40安全、08:50首高层，准备好立即执行，余量不足进入前交回，不延窗/重试。先保存真实same machineboot/root04/完整point/保护SHA/moved4-unmoved5/已移存journalCA/准确unit-tree-links-flags-enabled/PID进程FD/fixture-runtime写者字段再判断；MainPID0且inactive或failed必须同时无live/残余/DBwriter，已静止不stop，不reset-failed，未知owner即交回。已做journalCA移存和official更新绝不重放。仅ce30036d.0 inode2289→本题pem及pem inode2288→准确CA两symlink，逐项全metadata/target须等07:37且baseline无此二成员，固定root04/new-objects/trust-links-return-01父归属/专属空缺/同FS成立后rename对象本身，前后完整对应，不跟链/复制删除/泛扫或换接收位置。立即原trust完整成员+mode/uid/gid/sha/target/xattrs比较，仅准确bundle nofollow/noatime流式hash，其它regular/新成员冲突即停；不改bundle/根mtime或inode、不update-ca/hooks/重建。trust通过后才四moved逐项全guard、测试对象保全与原件回位、准确runtime归还；先canonical9+run及真实DB/WAL/SHM静止所有字段内容相同，再standard enabled-active/newPID/原flags/真实UDS/一次newstrictSSH关闭/全local-remoteowned与写权交回。禁止旧DBtar回灌/删sidecar/回滚active合法DB变化，间接字节不冒fresh SQL。原remaining1/readonly1/bundle-tool1入口已闭，本段实进另计，当前未执行0/returnedfalse；首真实失败保存已做与所在位置/持有者/未做、关闭新入口马上高层，不补源再跑。三续任依据是刚核完整正常保护/比较及19原件工具内容，同baseline新增处置耦合可避免重复关键判断，当前字段/实体/时点/权限可靠；只续至本链首完整高层或首身份/owner/原件/比较/权限/预算冲突，新增负担或恢复仍不可靠先交清。SUP处理turn再决定下一有限段或唯一同Role接续，不产品验收。旧05:35wrapper0/remaining0与本次实际1严格分开，所有失败/根/private/cache/refs保原址，完整Goal未交、31+5冻结474ad/17文档单写/92表53及私料隔离保持，无产品诊断修正normal/PM独验/Waccept/merge/delivered。

## 第八有限区间（已到首反证）：seed当前地址与一次完整正常结果

> 第八完整准备与首normal失败保以下历史；当前仅安全权限取上方，旧正常预算不再授新产品执行。

稳定SUP actual1e21f已独立全文处理PM checkpoint4245及五份高层源、a545完整433合同/92表53、W b078的seed完整90–208与runner消费点，并实际下发 `sup4245-seed-host-eighth-normal-interval`（正文SHA256 `acd5b6c5b08b2be16b82f221c8b37dccf075dcfd3c8f1e6eae03c3562b07202d`）。同一PM1df75/Sol-max/原assigned及唯一branch、唯一完整W1df4f/Sol-high/原assigned-detached/capi never-full保持，不新Role/helper/第二实现分支/能力。完整Goal、31产品测试+5材料W单写/17文档PM单写及精确53/92表行不变；第七433/W427及0执行/反证交清只保历史，本段依赖前W须真实Git全文取得当前完整行为合同/必要current和本次差量，PM独立核安全取得/理解，不以发链接或普通ACK冒完成。

**精确新增实施权：** 原31测试中 `internal/controller/app/command_templates_production_test.go` 仅TestCommandTemplateProductionSeed当前114行的host literal `10.1.2.23` 改为 `10.1.2.6`，就是原475字节未应用proposal；保JSON Decode/Username/Password/Port校验和后续seed所有逻辑，不删/放宽guard、不接受假旧host、不加配置/替代seed。其他30产品/测试文件本段保持原版本。原五材料只作已有当前host/actual/新root/有效budget及完整browserprepare所需的必要最小适配，采用已理解当前源码/成熟Reference自主最短方式，必要语法/原编译/真实接缝与完整正常流程验证足够，不加新测试平台、不重跑旧focused矩阵/单独现场探针。17文档仍PM单写，仅必要Task/README/STATUS本题资源current及三Issue先同步；不扩53path/go.mod/go.sum/迁移/共享SSH/原F11或未授权业务删除。

**本段一次完整结果：** 原同W在自有新local、新独立input/完整手写expected事前预封，完整browser依赖/实际同executable实启prepare完成后，fresh原机器/boot/标准身份及服务/端点/单writer门槛成立，执行仅一次新根上的下方完整六步，交actual child退出或unknown、原同DB-key新PID/browser回看不重放及所有真实限制、当次两步归还/owned与写权交清。PM只核非私料高层材料/真实入口/执行数/退出/两步恢复/单writer后checkpoint给稳定SUP，或首新重要反证/真实依赖先到界；SUP在处理turn落实下一有据有限段或原Role唯一接续。PM不同输入终验、W产品accept及merge仍下一明确段，不以prepare/首W结果冒完整能力验收，不自动第二normal/修正run或改expected凑绿。

**第八normal04历史资源与预算（已到界）：** 仅原VM23当前 `10.1.2.6/27`，新远端根精确 `/opt/xui-pm13-2250-normal/w-normal-04-juniper`，W实际进入前fresh核根不存在/端点空闲或明确归属，冲突保现状交原链；第七root03未被本段使用不等于fresh全局不存在，不覆盖旧根。原9组canonical/必要run、Controller33551/VM HTTPS32551/拒连32550、准确W journal `xui-pm13-2250-w-journal.service`、CA `/usr/local/share/ca-certificates/xui-pm13-2250-w.crt` 及官方trust工具保持，Core只读/SSH-auth-hostkeys不改，VM22.5/NAS不动。新的2026-11-16 UTC预算为prepare04:30（北京时间12:30）、最迟normal入口04:35（12:35）、停新增产品05:05（13:05）、最迟开始归还05:07（13:07）、两步归还/全部owned退出/writer目标05:30（13:30）、PM首高层checkpoint目标05:40（13:40）。依据已知184.158秒仅45MB partial且未实启，给超过一小时完整本地compile/download/实际同exe launch、30分钟产品和23分钟归还余量，预算不冒实际证明；准备成功即可提前进入，不开余量不足长步骤，首次重要反证立即交回。第七与旧午夜guard已经关闭，不沿用或盲顺延已过期/已入窗失败。

**原完整保全与私料边界：** 新窗口自己fresh当前机器/boot/标准binary-config-unit/Node身份、enabled-active/SSH，再正常停原Agent/Core且保持enabled/SSH，确认原进程及DB writer退出后完整当次一致canonical及DB/WAL/SHM实际集合/全部已记录identity/metadata/content保存点，再独立测试DB/可逆暂切/完整六步。归还先退出本题Controller/browser/fixture/匹配child及恢复fixture-CA，原服务仍停止时逐项精确比当次完整保存点，然后正常start核标准原身份/binary/config、enabled-active、新PID、UDS及新strictSSH；不开原SQLite补metadata、不手删sidecar、存在全保全、active合法变化不回滚，不拿旧21/boot/PID/DB hash作新目标，窗口boot/owner/安装身份/原保存点数据冲突保现状交原链。两v1/公开九字段C01-F58准确SSH账号、CredentialView4/NodeSummary7/Task12及2029、一次Confirm/原202/原Task/真SSH→标准CLI→UDS→同Agent/root child、pending/代际/迟到隔离、secret私有一次stdin、200/401-child0/真实拒连、held-running/queued、同库回看不重放、独立非空schema/rows/BLOB/secret无泄漏与N12独立非前置全保持。旧Cedar/Juniper或对方author/oracle/input/expected/DB-key/config/截图不读不复制，不从旧输出反造预期；PM只核安全hash/存在/预封时点和结果边界。

**当前单writer安排和复用限制：** 第七已独立source反证/0新执行/owned交清，原resource owner1df75/soleW1df4f returned=true、currentnormal0；该记录不自行授第八。PM在本段实际版本/同W绑定-终态全queue/资源权fresh核后，原位登记实际W及root04/新有限窗口再真实send，不凭候选或普通ACK/旧Role存在启动，PM不并发远端写、不先停原服务等prepare。原第五静止与标准active两事实/原start成功但adapter失败、installedfc1b源/限定journal相关性且nonfreshNodeID-config/无directwrite-rename调用级证明直接复用，不重probe/static/start；第六partial/prepare-only失败、第七source未执行反证和所有旧新root/inputs/expected/failed/private/seals/cache/refs保原址，原所有normal次数如实保留，不恢复旧partial tar或旧DB状态。

**本任续任复核：** 本PM刚独立核明确guard与真实消费次序、同W全文取版/纯3global b078与returned，直接把原53内唯一地址差异接回原完整W能保持必要源/权限与执行链，不重建第七理解或拆新任务。可靠性是a545完整433/SHA b22d2033/92表53、当前PM/W实际配置/cwd/owner/全queue与0新执行、原第五已证未证/私料界相符，无新VM链或本题产品失败循环；SUP已全文独立核并明确本次有界扩段，本人自查仍可靠。失效点仅上述首完整W正常/两步归还/单writer高层checkpoint或更早重要反证/真实依赖；owner/原53/机器身份或窗口boot/原保存点数据/保全比较冲突、证明显著增长/反复重建理解或上下文可靠性下降提前反思，无充分依据原Role唯一交接，不因目标未完无限续任或按时长/压缩机械换任。SUP真实continuation源及本任理解/当前版本和执行权在自有 `.local/command-templates/interval-06-eighth-normal4/understanding.md`、`eighth-work-interval.json`；原PM02/W03唯一request/result不重建，Git每条禁auto gc/maintenance/fetch no-auto-maintenance，无prune/clean/gc/删refs或目录。

## 第七有限区间（已到界）：首源级反证与写权交清

> 第七原事实/预算/取版和反证保留以下，当前实施权及正常窗口只取上方第八实际授权。

**首源级反证到界（W4242，2026-11-16）：** W已实际全文取得93ee1c09完整Task427/92表行/53顺序及当前README，以4241回执；仅获准三全局纯文档89f在原detached集成为 `b078555e73c6602cb9bb71fddec8b31f5fd59d19`，三blob与PM/main完全相同、产品/材料仍ad7未变。PM独立全文读acquisition/understanding及首counterproof/一行未应用proposal/clearance/反思，12份非私料manifest hash均核。31测试文件 `internal/controller/app/command_templates_production_test.go` 的TestCommandTemplateProductionSeed第114行仍强制profile.Host为10.1.2.23（Git源SHA256 `4d734d44178d0545cf8eedac08f83df1e4dd8b6f51f0c483f1f6a1013ac68840`），当前真实10.1.2.6会被拒；run.py prepare只编译该seed，normal在VM preflight/protect/install后才调用。这是未执行的源级范围反证，未发生本轮prepare/test/normal错误，不猜网络或迁移失败。此path虽在原31测试/53内，但第七只授五材料适配，不能自行修该行/伪旧host/patch build copy/删或放宽校验。

**实际执行与交清：** 同W精确第七指令已真实accepted/turn-start1e23c，随后源码反证触发段界，新增input/expected预封0、build0、prepare0、normal0/Task0、VM认证/SSH/观察/变更0。本新localnormal-03-juniper未创建，远端root03本段未访问或创建、全局不存在状态未fresh核；无本次保存点/两项归还或fresh原服务健康证明。W最新turn `01a1e23c-d00d-71c1-9ff4-ebd21eb75a98` 自然completed/error=null、完整queue0，PM按实际用途核本题product/prepare/Controller/browser/fixture/SSH owned0；native AppServer/MCP机械环境不作产品writer、归档独立。2026-11-16T03:02:48Z原resource owner1df75/soleW1df4f已登记本段 `writer_returned=true`、当前授权normal0，总原normal1保留；本轮没有新产品材料进展，原source/根/失败/seals/cache/refs完整保全。原第五两安全事实与非fresh/direct限制复用，不重复探查/静止比较/start，不冒本次归还。

**当前接续点：** 本段首源级反证已到界，以下原第七授权与预算保留来源，当前窗口已因反证关闭，无下一prepare/normal/PM独验/Waccept/merge权限。未应用最小proposal SHA256 `031352690c2d98b5f7082cc4d250360925ba02e17941d155c9300e20dc53cc53` 仅该guard字面量.23→.6并保Decode/username/password/port和生产seed逻辑；建议稳定SUP在处理本PM高层checkpoint的turn明确原53内这一测试行及原五材料必要适配的下一有限段，随后仍同完整W/新自有独立预封/完整browser实启/一次完整六步及当次两步归还，或下一首反证，当前不自动应用/返修run。本人刚亲核guard与runner消费次序和同W完整取版/写权，当前只把准确源/权限与0执行交原链，不能以目标未完扩段。独立高层入口在 `.local/command-templates/interval-05-manual-resume-seventh/seventh-seed-host-guard-checkpoint.md`、`W4241-4242-independent-review.json`、`seventh-source-counterproof-writer-return.json`；普通ACK不增审批，下一有限权限由稳定SUP明确，PM没有创建新Role/继任。

用户2026-11-16手动接续后明确持续自动推进；稳定SUP实际指令 `sup20261116-manual-resume-seventh-interval`（正文SHA256 `cd65a61a9566a3a5df57adc7cb87abb6ff64f980a213e0a8f6dba9c570082134`）授本段，`sup20261116-doc2253-current-resources`（正文SHA256 `dca35e18f7da350ef695ea76f63f1cb58d9192b5b68a268f4e2571cd7117bccb`）给必要纯文档同步。PM已在原唯一分支正常集成origin/main `6be55a8a6ce3d0656ef7c42c629d38bcef34347a` 为 `7581247f21f20ac438d7ef218220824b08205fe0`，亲读PR2253的用户新原文、archive索引新项及USER_REQUIREMENTS资源边界；纯文档head `89f07a791dacbb78f3088f76887089fcff5ef82a` 不改产品source。W获必要三全局文档的该纯文档提交集成许可，仍在原assigned/detached，不带入未验产品、不扩业务或53路径。普通取版/ACK不加审批，依赖动作前须核其真实取得/集成完整Task及三全局文档、全文理解。

**具体结果与边界：** 同一PM1df75/Sol-max管理唯一完整W1df4f/Sol-high、capi/never-full、原assigned/branch与精确31产品/测试+5材料W单写、17文档PM单写。W由PM沿当前授权解除原安全暂停，在原五材料内仅作已知prepare必要适配：采用当前源码/成熟Reference的完整浏览器依赖最短准备方式，准确新IP/actual/新根/有效guard；必要语法/编译/真实接缝足够，不重跑旧focused矩阵。完整prepare包括实际同executable browser launch，不以六binary/下载partial/exit0冒完成。随后仅一次新normal完整下方六步，交真实执行、限制、两步归还、owned退出及单writer；PM独立核非私料高层结果交稳定SUP。首重要反证/真实依赖即先checkpoint，不自动第二材料修正prepare/normal、不改sealed expected凑绿。PM不同输入独立终验、W产品accept/产品merge仍属后续明确段，当前不accept/delivered能力。

**本次资源与保存点：** 本题只用原VM23当前 `10.1.2.6/27`；原VM22为 `10.1.2.5/27`、NAS不操作。迁移非私料receipt.md/final-network-verification.json（SHA256 `7ad076b0b4cb8c4a89eca5da9789a66cec3435158083b50d3199d831d0b9539f` / `d5a8187ebec7f3ba438bdf65f89eb280365cbb6e4920dc88ad912e2d7965c7e1`）及before/after显示同机器be4e98330343492b8d0a653f87155e4c、迁移当次boot b276a5c3-c410-43df-b721-4087e1ba20aa与原服务PID前后相同；不把昨日旧boot/PID/21对象/DB hash当新目标，normal门槛仍fresh核当前boot/标准binary-config-unit/身份/服务/SSH。沿capi当前受限profile及严格known_hosts，不读复制凭据或旧私料。新远端根精确 `/opt/xui-pm13-2250-normal/w-normal-03-juniper`，W执行前核不存在及原端点空闲/明确归属，冲突保现状交原链；旧已用root01/marker/partial86773760/moved=[]/Task0和root02/partial45088768/所有旧新root原址保留。本次仍原Controller33551、VM HTTPS32551/拒连32550、W journal `xui-pm13-2250-w-journal.service`、CA `/usr/local/share/ca-certificates/xui-pm13-2250-w.crt` 及官方trust工具，原9组canonical和必要/run/xui边界不扩，Core binary只读复用、SSH/auth/hostkeys保持。

**到界前预算（当前窗口已关闭）：** 以2026-11-16 UTC准备完成截止03:45（北京时间11:45）、最迟normal入口03:50（11:50）、停止新增产品动作04:20（12:20）、最迟开始安全归还04:22（12:22）、目标两步归还/全部owned退出/writer交清04:45（12:45）、PM首高层checkpoint目标04:55（12:55）为本段守界。发布后prepare预算超过一小时，依据已知184.158秒只下载45MB未完成，留足真实构建/完整浏览器依赖与实启时间；正常六步预留30分钟，归还及进程连接退出预留23分钟，实际只是预算、不冒执行证明。准备成功可提前进入，不等时点；不能保证余量的长步骤不新开。首次实质prepare/产品/资源反证即原件交回；若确有已核必要耗时超预算，只在入窗前由PM沿本明确授权校正具体预算和余量并给精确版本，不盲顺延已过期入口、不自动再run。2026-11-15午夜guard只保历史，不适用本轮。

**私料及正常链：** 同W自有新local、新独立input与完整手写expected必须在首次运行前预封，PM只核安全收据，不读旧Cedar/Juniper或当前W author/oracle/input/expected/DB-key/config/截图，不从旧输出反造预期。完整两version1模板、公开九字段/C01-F58准确SSH账号、原CredentialView4/NodeSummary7/Task12及2029、secret一次私有stdin、一次Confirm/202/原Task/真SSH→标准CLI→UDS→同Agent/root child、exit或unknown、held-running/queued分类、同DB/key新PID/browser原Tasks回看不重放、非空schema/rows/BLOB及secret无泄漏全部保持；N12独立未交且非本题前置、其他caller业务不改。新窗口先fresh→正常停原Agent/Core、保持enabled/SSH→核原进程/DB writer退出→完整本次静止canonical及DB/WAL/SHM实际集合/所有已记录identity/metadata/content保存点→独立测试DB及可逆暂切→六步。归还先退出本题进程并恢复fixture/CA，原服务停止时逐项对完整本次保存点，随后正常start原两服务核标准身份/binary/config、enabled-active、新PID、UDS与新strictSSH。不开原SQLite补metadata、sidecar存在全保全、active合法DB变化不回滚；窗口boot/owner/保存点/数据冲突保现状交回。

**当前事实与单writer：** 原W材料ad7fd515、原第六一次prepare-only失败/new normal0/Task0/VM认证SSH变更0与writer_returned=true均已独立核；它们不冒本轮prepare、六步或新归还。本轮PM发布/取版本身不是向W实际授窗；当前权威仍本树 `.local/command-templates/interval-02-20261115/resource-writer.json`，PM单写owner_thread=本actual，fresh核同W完整控制/队列/资源后准确登记本段实际W、新根及预算，并以原同W指令实际下发；W取得/材料/prepare/normal/归还的实际状态依该原收据和非私料结果更新，PM不成为第二远端writer、不先停原服务等prepare。原第五4221静止与enabled-active两事实、installed fc1bfb2a归因/非fresh NodeID-config和无direct write/rename调用级证据限制直接复用，不重探查/比较/start，也不替新窗口保存点或产品证明。

**本任续任复核：** 连续性收益是本人刚亲核同W ad7两材料、13非私料和真实prepare预算失败/退出与原归还边界，可将准确新IP、完整浏览器prepare和新有效guard接回未执行的同六步，避免重建必要失败理解。可靠性来自完整f3c649c6 Task409/SHA96af80d7与92表行/53路径相符、PM/W实际绑定/配置/assigned、原W自然completed/error=null/全queue0和原resource返回已核，没有改业务/输入输出/矩阵或新产品失败循环；本轮只补资源/授权变化，不重载未变全部历史。失效点是首完整W一次正常/两步归还/owned0/单writer的PM高层checkpoint，或更早重要反证/真实依赖，由SUP在处理turn落实下一有限段或原Role唯一接续。owner/53path/机器身份或窗口boot/原件保存点/数据冲突、需改变保全/比较、证明显著增长、反复重建理解或上下文承压提前反思，无充分理由优先交接，不因原目标未完无限续任。理解/真实源版本及执行权证据在自有 `.local/command-templates/interval-05-manual-resume-seventh/understanding.md`；所有树/refs/cache/失败/seals保全，每条Git禁auto gc/maintenance、fetch no-auto-maintenance，无prune/clean/gc/删除。

## 第六有限区间（已结束）：prepare预算到界与安全交清

> 以下为2026-11-15本轮原失败/手动安全交清的历史事实，旧期限及“无下一prepare”只适用于该轮；当前授权取上方第七段，原件与证明限制保持。

稳定SUP真实换绑后下发 `sup4222-actual-takeover-sixth-product-interval`（正文SHA256 `ec79f65c3b7d9967de77e21b8e33c88be928c8556d4d0f2243a3f27fb8dc7afa`），明确覆盖第五段当时无下一normal的临时限制；现本次prepare预算反证已由PM checkpoint4234交回并获SUP全文处理，本轮窗口未进入且关闭。`sup4234-safe-closeout-user-manual` 只授既有PM事实/文档/三Issue及最终手动包，不授下一prepare/normal/VM探查/PM独验验收merge。原完整2250/2251目标、31产品/测试+5材料由W单写、17文档由PM单写的精确53路径及三表不变。唯一PM仍actual1df75、原assigned/branch/Sol-max；唯一完整W仍actual `01a1df4f-a0a3-7ff2-8fb1-43aab839d86e`、Sol/high/capi/never-full、原assigned/detached fa起，当前真实材料HEAD `ad7fd5150db6e0cd5fd98f38ab757b4a97e0f689`，原Role未accept/归档，不新建Role/helper/另一实现分支或第二writer。

**实际取得与材料：** PM已真实push `ce2cf475829a219717bb9e523c5ed97e41cbee18`、Task407行/92表行/完整53路径，并原位同步三Issue。原同W指令 `pm2250-w2251-sixth-normal2-and-midnight` 实际accepted/turn-start，W4227完整Git取得/理解及环境/原资源收据已由PM全文核，不是只发链接。W在原五材料内只改run.py/README，提交8a6b19ad及ad7fd515：所有保护路径存在/缺失全记录、tar只列实际存在成员、原absence临时runtime目标dev/inode与空目标归还闭环、稳定ExecStart path/argv/ignore_errors与恢复后新PID分列、本actual/root02及有界时间/owned命令退出。PM全文读真实Git差异及source hash，31产品和17文档未被W改；本地语法/四远端程序编译、真实tar/absence与固定argv差异检查有W非私料收据，旧focused矩阵重跑0。完整静止集合/已记录字段未放宽，源码/局部检查不冒真实VM归还或产品证明。

**首真实prepare结果：** 只有W自有新local `interval-06-normal2/normal-02-juniper` 的一次prepare-only，15:13:22.841048Z开始、15:16:26.999324Z退出，184.158276秒/exit1；原错误 `RuntimeError: browser download deadline reached; preserve partial archive`。PM亲核13份非私料manifest/hash、原日志/owned-exit/source.json、6个可执行binary/9份构建log及Chromium partial ZIP45088768字节/hash `766754e7f7fb197997c7296171f6e57cfa890f3cc367c8def0b93c4ec829a30a`，全部原址保留。六binary/SPA/Playwright包已build，但无build.json或Chromium launch证明，完整prepare未成，不猜网络或installer根因。W自己新input/完整手写六case expected事前预封/前后bundle SHA相同的安全收据有证，PM未读author/oracle/input/expected/seal/key/config/DB/截图内容。原命令/traceback/退出/准确root无normal marker及W4232仅此prepare-only入口互相对应，新增normal0/accepted Task0/VM认证0/SSH0/VM变更0；完整六步、本次静止保存点及本次两项归还均未发生，原normal1次数1/失败保持。

**已关闭窗口及单writer：** 本段曾准确授VM23 `10.1.2.23` 新根 `/opt/xui-pm13-2250-normal/w-normal-02-juniper`、原Controller33551/HTTPS32551/拒连32550/准确W journal及CA；本run未使用或创建该远端根，没有fresh观察其全局存在状态，未来新授权仍须核不存在/归属。23:17入窗截止过期后未顺延，PM已核真实prepare-only/退出/marker及W4232，不凭resource旧0判未发生。15:28:33Z原权威 `.local/command-templates/interval-02-20261115/resource-writer.json` 已准确登记本段 `writer_returned=true`、owner1df75/唯一W1df4f，原normal1次数1和旧窗口记录保留，新窗口0/失效。W最新closingturn1dfcb自然completed/error=null、完整queue0及PID648752/新root无owned进程有PM核验；按SUP4234在15:30:57Z原链持久暂停W防自动提醒，不重派已完成工作。原9组及必要/run/xui/Core只读/SSH-auth-hostkeys保持，VM22/NAS/PM Cedar不动，PM远端操作0；旧normal1根/marker/partial86773760/moved=[]/Task0及所有旧新root/seals原址保全。

**完整证明与归还合同保持，本轮未执行：** 同W须在自有新local事前独立新input/完整手写expected预封，不读旧Cedar/Juniper私有input/expected/oracle/DB-key/config/截图，不从旧输出反造。正常System明确两模板/当前saved Node/参数、公开九字段及C01-F58准确SSH账号、Cancel/preview零执行、一次202/原Task/真实SSH→标准CLI→UDS→同Agent/root child、200/401-child0/真实拒连、held-running和queued分类、真实child退出或unknown、原TaskLog/同DB-key新PID/browser回看不重放、独立非空schema/rows/BLOB及secret无泄漏仍为下方完整六步目标。两version1/原CredentialView4、NodeSummary7、Task12及2029、pending/代际/迟到隔离、secret私有stdin与N12独立非本题前置不变；未来新有限段才能执行，当前不重试。

新窗口自身fresh核机器/boot/原标准binary-config-unit身份/服务/SSH→正常停原Agent/Core、保持enabled/SSH→原进程与DB writer退出→完整本次静止canonical及DB/WAL/SHM实际集合/全部已记录metadata/content保存点→独立测试DB与可逆暂切→六步。归还先停本题进程/恢复fixture-CA，在原服务停止时逐项精确比本次完整保存点，随后正常启动原服务核标准身份/binary/config、enabled-active、新PID、UDS、新strict SSH。原库不开来补metadata，sidecar自然关库消失可记录、存在全保全，active原Agent合法DB变化不回滚；新owner/身份/保存点/数据冲突或窗口boot变化保现状交原链。4221原静止及active证据和installed fc1bfb2a归因/非fresh内容身份/无direct write或rename调用证据限制复用，不重探原现场，也不替新保存点或产品证明。

**本任复核及到界：** 第六已在prepare预算反证/未进入窗口/owned退出及writer交清的PM高层checkpoint4234到界，稳定SUP已全文核五个高层原件并明确只安全收尾。当前连续性收益仅为刚亲核13非私料/6binary/9log及实际源/error/退出可准确原位闭环PM文档/三Issue和手动点；可靠性仍来自完整407/92/53、精确版本/hash/实际唯一writer、原第五两事实与非fresh/direct证据限制、private排除及无新VM链，不能支持新prepare/产品判断。失效点是此必要事实闭环、最终安全包/本人owned退出至23:50，随后自然结束，由SUP核真实终态再暂停PM全链。owner/路径/资源/保全扩大、证据或理解可靠性变化先沿直属链；用户本轮手动接续优先、不自动SUP继任，不以完整目标未完无限扩段。无下一材料修正prepare/normal、VM探查、PM不同输入亲验/W验收/merge许可，完整能力未accept/delivered。

**用户本轮硬停止与手动交接：** 已全文取得 `sup4222-user-midnight-manual-handoff` 指向的 `/work/xui/.local/supervisor-independent-capability-20261106/manual-resume-20261115/sup4221-closeout/user-midnight-manual-handoff.md`（SHA256 `e03c7e57d297323b8f09fc3e32c3b70e944d51a83f50bdaa4cc06fb2b93a7bc6`）。北京时间2026-11-16 00:00（UTC11-15 16:00）前停止本题Role/全部owned活动；实际W预算已收紧为23:16:30准备截止/23:17最迟进入/23:28:30停新增/23:29:50最迟归还/23:49交清，prepare在23:16:27失败后没有normal或新现场动作，不补造两步归还。原canonical Agent/Core/SSH保持既已归还的enabled-active合同，本段未fresh观察或变更原环境。sup4234明确PM23:50前交最终发布/Task全文版本/相对ce2增量/Issue读回和手动包，核自身owned/真实队列后自然结束；SUP最后fresh核终态、更新持久入口并于23:58前停完、接近午夜供用户手动接续，不等旧SUP或PM归档、不新建继任。W已安全暂停，PM当前只完成事实闭环，不重派、不提前pause挡住退出或改expected/验收/保全赶时限。

第六段本PM理解、实际原件及最终手动入口在自有 `.local/command-templates/interval-04-product-normal2/`；checkpoint `normal2-preparation-deadline-checkpoint.md` SHA256 `4dfeb5628d74e76b8ab393970c874514a44223a8e02ce48790d63a8e86364c0e`、`normal2-writer-return-receipt.json`、完整非私料/hash核验及manual-handoff.md供原链接续。稳定SUP此前native403、W4231 ended-without-delivery/decision metadata原诊断和其真实checkpoint/自然completed-errornull分别保留，不改工具业务或冒native模型失败。PM未读取W私料，不以safe摘要/局部源或runner exit0代完整产品证明。

## 第五有限区间（已结清）：首normal1只安全归还

原第四段及SUP对应区间已因W4198/PM4200重要反证到界。稳定SUP当时实际下发 `sup4200-original-normal1-safe-return-only`（正文SHA256 `5042c7c19cfca9aa611e5b0cefbc81fb26b7b6a11bbbdad774bfd9023ce873e0`），原2250/assigned/branch及Sol/max、Sol/high/never-full保持；该授权初发时唯一W actual为 `01a1df26-e837-73a1-ba67-5bc474424873`，随后实际同W接续和本段writer交清取下方PM02结果。第五段当时只安全归还，无下一normal或PM产品独验/验收/merge；该临时产品限制已由上方第六真实授权接续，历史失败及归还证据不变。

**已发生与未证：** PM已全文核W4203安全包、completeprepare收据、原safe readback并独立复算。fa148cffa2c5e84d7a4136d3d811e0827d8fb1b9六binary/SPA及同Chromium141.0.7390.37实启、完整prepare exit0已有W安全证据；未把old installer根因改为已证。首真实normal1正常stop两原服务后/run/xui实际为null，而tar无条件包含该路径，原log为Cannot stat/exit2；moved=[]，九组原件仍canonical，partial tar86773760字节不冒完整备份，accepted0/六步产品未执行。finally已静止逐字段比较完整canonical/DB集合equal，remote stationary-return确实生成（实际DB仅state.db，sidecar自然关库后不在集合），随后原两服务正常start；失败在xray ExecStart全字符串动态start_time/pid比较，stable path/argv相等，不能沿4198初报误称静止归还失败或当前仍inactive。本地adapter active/整包返回缺失、writer未交回的原failure保留。

PM原始readback复算确认同machine/boot、原Agent38797/Core38845及SSH341 enabled-active、标准exe与原config/binary/unit/enable link content/mode/owner/link/xattrs相同，Node identity相同，实际UDS health匹配/db健康及新的strict SSH通过，无本题mount/journal/CA/fixture；W所有owned进程/SSH已退出。启动后Core config inode137739→137744/mtime及xray.service mtime真实变化，当时来源未证，不能冒active期间全部physical metadata相等或据此重复停服/回灌；后续独立判断取下方PM02结果。W4202原Role唯一handoff已沿固定successor03-request/result真实交清：同W actual01a1df4f-a0a3-7ff2-8fb1-43aab839d86e、Sol/high/capi UID1002/never-full、原assigned/detached fa。PM核完整understanding、12文档/控制及安全包hash和53路径顺序，旧latest自然completed/error=null/完整queue空/owned进程及SSH退出；新任同result真实finish，原返回旧01a1df26 archive.complete正确ID/path保留。PM fresh绑定/parent/cwd/High/handoffnull后曾准确登记该actual唯一VM23 writer，原链pm2250-w2251-successor-03-writer-safe-return真实turn/start下发第五最短必要只读归因，Task和私料/已用root保持，不重启旧任/代release或重建Role。完整归还判断/物理变化归因是当时剩余点，完整能力/产品验收未成。

**范围：** PM核原W已开始的最短只读安全事实，查准本次原error、已执行动作、moved、原件位置/完整性、静止保存点/DB实际成员与当前metadata差异和实际writer/进程。资料及现场足以证明下一动作安全且仍在4153原9组/root/必要端点归还范围内，直接向原唯一W下发一次有界的只归还接续，不再等普通SUP批准/ack。没有证明move就不从partial tar回灌/覆盖canonical；partial tar不冒一致备份，源码顺序不冒现场未动。对实际必要变更做有据最短回置；若已有当次完整静止比较或运行恢复真实完成，核原收据直接复用，不再重复停启原服务凑runner。

**归还合同：** 原服务停止时，核当次完整canonical/DB集合及身份/metadata/content，仅恢复应恢复的实际不等字段；随后核原标准binary/config/Node身份、两服务enabled-active、新PID、UDS与SSH。静止回置和运行恢复分别给证据；active后原Agent合法DB/WAL/SHM变化不回滚到旧副本。禁止新开SQLite来补物理比较、手删sidecar/清历史/改expected/放宽字段/旧21对象或boot或DB目标，不再次安装/执行产品normal/fixture业务。原全部failure/tar/log/normal-started、canonical保护对象、成功失败/旧新roots/私料/seals及refs/cache原址保全，PM不成为第二远端writer。

**本任依据及结束条件：** 连续性收益仅为当前同W刚完成本次停服/失败finally和只读交清、PM刚核绑定/写权/完整源，可按同一现场责任链形成一次准确归还；可靠性来自3733/d737完整原合同、4200真实授权与实际normal1/accepted0/通用error和未知字段分开，没有冒已归还或第二normal。本PM段止于原始error/实际已变对象/一次必要归还动作与结果、静止与enabled-active两项证据、限制/唯一writer交清的高层checkpoint，或先无法在原约束内归还的重要反证/真实依赖，由SUP在该处理turn落实下一有限段或唯一同任务接续。owner/路径/机器/身份/数据/必要保存点冲突、需放宽保全、一次归还新重要失败、证明显著增长或理解/上下文可靠性下降提前交回，无充分依据优先同Role交接。PM须向同W明确相应只安全归还的有限段并核三依据，确需交接先交清现场控制，候选创建不释放writer。

**旧PM同任务交接4210（2026-11-15T13:43:51Z，历史记录）：** 原PM多轮准备/W接续/首失败及归还材料后反复重建metadata归因、静止回置与active/adapter失败边界，后续审查可靠性已受影响；完整绑定、写权及已证/未证可交清，下一W只读结果审查没有必须由原PM维持的在途写入，缺少充分特有连续性收益。按DELIVERY沿稳定SUP登记唯一同PM接续，停止新增业务判断/验收/派遣，仅完成来源、版本和控制移交；该第五段依据不再支持旧PM扩展。真实request-handoff exit0、decision4210投递时尚无新PM thread/result，原同W1df4f已授的一次最短只读归因继续；未因候选创建释放writer。具体原件、私料禁读边界和下一接续点仍取本树 `.local/command-templates/interval-02-20261115/pm2250-same-task-handoff-after-normal1.md` 及 `pm2250-request-handoff-receipt.json`；完整能力及后续产品区间不变。

**PM02实际接续及checkpoint4221（2026-11-15）：** 稳定SUP全文核本candidate理解、15来源及811577a1完整383行Task/精确53路径后，唯一PM02 result `/work/xui/.local/supervisor-independent-capability-20261106/manual-resume-20261115/sup4190-closeout/pm2250-successor-02-result.json` 真实finish-handoff exit0，现PM actual1df75。旧PM1de66最新1df7d自然completed/error=null、完整空queue/对应turn release与执行交清均核，旧archive.complete；原assigned/唯一branch/模型/权限及31产品+5材料/17文档不变。resource owner_thread已改本actual，原同W1df4f以4218确认新PM接承原4212/4213，无重复探查或normal。

PM02独立比较已有完整静止canonical JSON/实际state.db集合相等，复用原enabled-active/标准binary与身份/UDS/strict SSH两项安全事实；W一次只读七份材料hash与实际installed `fc1bfb2a17b0d26775f9b0951de5f6639c19850a` 的11个Git源码对象均亲核。首scheduledTick恢复路径、候选config写mtime由rename保留/新inode、unit同inode重写，与限定27原entry/14白名单事件及第二次Core启停PID38845交叉支持metadata来源。没有write/rename PID、调用级事件或rename瞬时，NodeID/config内容hash只原安全证明与进程/DB-file连续性，未fresh读取；限定窗口不代表全部业务恢复。无已证必要再回置，不改原adapter失败、partial tar、accepted0和六步未进。

SSH退出/owned0、owner通知turn自然终态/完整空queue和本地本题probe无残留均核，PM正式记录原resource的 `writer_returned=true`；W4220全文取得PM checkpoint并核SHA、确认执行写权交回，新增现场/检查/normal均0。安全结果及限制取本树 `.local/command-templates/interval-03-pm-successor/fifth-safe-return-checkpoint.md`（SHA256 `cec35da7f8d03c1d38f29b260f32ec618a714a9f60500dc68382d09abb4d9774`）和同根 `writer-return-receipt.json`，所有原件/失败/refs/cache原址保留。SUP已全文处理4221并通过 `sup4221-fifth-checkpoint-and-sup-succession` 明确只结清第五安全段、完成既有PM文档/Issue闭环；完整产品未accept。第五结清当时尚无下一产品授权，现取上方真实SUP1df94的第六段；不以此前候选或普通ack冒接续。

## 首有限区间（已结束）

**范围：** 完整冻结本能力的用户行为、输入输出、直接依赖、实现/文档逐文件候选路径与最小正常证明；先实际调用最不确定的参数渲染/消费接口，核真实运行条件。首段仅做合同与接口核查，不是产品实施授权。

**结束条件：** 交回首份完整冻结与实际接口结果 checkpoint（或首个真实反证/必需依赖），说明已证、未证、剩余 owner、下一有限区间建议；SUP 在处理 turn 高层核并明确同能力下一段或唯一同任务接续。目标未完成，不 report delivered，不自动进入 Worker 实现或正常运行。

**提前反思：** 范围/权限/资源扩大、完整合同或 ownership 冲突、重要反证、证明材料明显增长、理解漂移/上下文承压。按 DELIVERY 三项依据反思；当前段无冲突的独立工作继续，不能用旧验收或父任务未完无限延长本任。

## 第二有限区间：唯一继任与4153反证（已到界）

授权来源为稳定 SUP 的 `/work/xui/.local/supervisor-independent-capability-20261106/manual-resume-20261115/sup4145-closeout/pm2250-next-interval.md`、`pm2250-succession-control.md` 和原唯一 `pm2250-successor-request.json` / `pm2250-successor-result.json`。2026-11-15 已真实 finish-handoff；原 decision4148 成立并完成同 Role 换绑，未重建能力。首冻结和 N12 已决直接复用，不重跑首接口。

**范围：** 真实接手同 PM13-2250/原2250；原位整合下列精确53路径、VM23单写者与标准CLI常量；创建管理唯一完整W，交两模板实现、三API/System/原Task/SSH/CLI/UDS/Agent全链及最小正常可运行材料。W独占31代码/测试和5材料，PM独占17文档；文件许可不要求为数量新增实现或测试。

**结束条件：** 收到首份完整W实现接线及正常可运行材料结果，PM高层核目标、真实入口、材料、实际执行/限制、剩余owner和writer交回后向稳定SUP checkpoint，或先出现重要反证/真实外部依赖。SUP在该处理turn落实有据下一有限区间或唯一同任务接续；不以局部接口、编译或派指令结束。完整产品独立终验/合并仍归PM，由后续明确区间完成，本段不报PM delivered/accept。

**提前反思：** 业务/权限/资源扩大，重要反证，验证材料显著增长，owner或单写者冲突，理解漂移与上下文承压，按 [DELIVERY](../../../core/DELIVERY.md#role-的防漂移与交接) 三依据沿直属SUP处理。连续性收益是已核完整首合同、真实标准CLI/Run(stdin)/原Task/同Agent接线和独立Cedar预封，可直接管理一个完整W；上下文可靠性来自本任区间/actual/权限/读源和旧终态完整空queue均fresh取得，已证未证和单写者明确，尚无在途产品或远端writer；失效点为上述首完整结果checkpoint或提前反证，不以完整目标未完无限扩段。上下文恢复按 [恢复自查](../../../core/DELIVERY.md#上下文恢复自查) 重新核依据。

## 第三有限区间：完整W与当前状态保管（已接续至第四）

稳定SUP于2026-11-15T09:37:22Z实际下发 `sup4153-current-vm23-and-full-w`，正文SHA256 `ebcf67331e4b06c3b506327ea484a3c1198709f368ceea76d37d46f40333b3d2`，完整取得收据在本任 `.local/command-templates/interval-02-20261115/sup4153-acquisition.json`。同PM/2250/assigned/branch/53路径保持，沿Sol/max、never/full，4153原反证和首probe原样保留。

**范围：** 将4153当前一致保全/恢复决定原位整合原Task及PM13 README/Reference并push/回执，实际分配创建唯一完整W。W在原31代码+5材料/自有local完成全部模板/API/System/原Task/SSH/标准CLI/UDS/Agent接线及正常可运行材料；先代码/材料准备，normal前由实际唯一W按下列fresh→正常停服→一致保全→可逆暂切→完整normal→恢复执行，PM不先停原服务等代码或另派准备专项。

W初始配置按DELIVERY默认 `gpt-6.1-sol/high`、never/full：完整业务/Node接口及精确边界已核清，剩余是有界实现与材料，采用默认；正式actual/assigned/detached基线/配置以PM唯一创建result及fresh native回执登记，不预填创建事实。

**唯一W实际启动：** [#2251](https://github.com/wcyws/xui/issues/2251) / `W13-command-templates-2251`，assigned `/work/xui/.worktrees/w13-command-templates-2251`，初始detached `4e82a223f9869ac5ecd52925b9c61e2cf979f979`、fresh全树clean/UID1002。唯一request/result在PM本任 `.local/command-templates/interval-02-20261115/worker-request.json` / `worker-result.json`；2026-11-15T10:05:31Z实际thread `01a1deab-4e3f-7a20-9546-168388558b4e`、首turn `01a1deab-4ea6-73f2-bd2b-8cedec8b42a5`，配置Sol/high、never/full、capi。fresh native metadata/limit1/完整queue核inProgress/error=null、assigned/配置相符、queue为空，仅启动不冒理解/执行/产品验收。PM resource-writer.json已登记该actual为唯一VM23 writer，阶段先代码/材料、normal窗口未开始；原指令 `pm2250-w2251-resource-authority` 已真实accepted/steer到此W，W显式handled回执4156说明代码/材料阶段、normal/远端mutation零并理解完整恢复边界，PM已handle；该ack不冒完整Task取得或产品交付，实际阶段另核，PM不并发远端写。首完整W结果仍待交回。

**结束条件：** W首份完整实现、真实接线、正常可运行材料及实际首结果/限制交PM；PM核完整目标、真实入口/材料/执行/恢复/单写者后向稳定SUP高层checkpoint，或先出现下一项重要反证/真实外部依赖。SUP在该处理turn落实后续有限区间或唯一同任务接续。PM产品不同输入独立终验、Worker验收/返修及产品合并仍归后续明确PM区间，当前不accept PM或用W完成冒产品验收。

**续任依据与失效点：** 本PM刚完成完整合同/源/标准CLI及Cedar预封，首VM观察已被SUP直接转为W可执行的恢复边界，可把资源判断接入一个完整W而不重建Task；原合同/路径/N12和已证未证明确，无实现/验收失败循环，探针遗漏已离线区分、未越前提执行，上下文可靠。本依据仅至上述首完整W结果或下一反证；新owner冲突、恢复方案超出原9组/fixture范围、证明明显增长或理解漂移/承压提前按DELIVERY交直属链，不等实际出错，不按时长/压缩次数自动换任。普通ack/取版不是再审批点。

### SSH账号展示反证与接续（4157）

2026-11-15T10:13:30Z唯一W向PM交decision4157，第三有限区间的“下一重要反证”已到界。PM在原assigned亲读 `credentials/view.go`、reader.go、list.go完整单元和现测试：CredentialView明确只有id/name/type/updated_at，username留在私有SSHCredential；Get/List均走MaskCredential，测试排除username字段及值。NodeSummary也只有credentialId，无法提供首合同要求的实际SSH账号；本题preview又精确8字段。不能猜root、把credentialId冒账号或把内部username藏入effect绕公开边界。

直属SUP已通过实际指令 `sup4160-account-projection-full-w` 保留实际账号要求并明确批准本题preview独立ssh_username、同库只读C01-F58来源及精确9字段，原CredentialView/CRUD保持；完整准确合同取下方正常System/API，实际有界续任取第四段。原4157反证与提案版本保留，不把字段修订冒已产品验收。

当前W仍原Role/assigned/detached，normal=0、VM mutation=0，尚无Juniper normal seal；只收齐已在途核心focused自检/commit与安全交回，受影响前端确认/normal不新增。PM已实际下发 `pm2250-w2251-account-counterproof-closeout`；完整材料、六步正常及两步恢复未交，Cedar sealed run0和全部旧新原件保持，VM23唯一writer登记仍在W且窗口未开始，PM不并发远端写。

到界三依据：刚核的公开投影与同库只读seam直接决定此W未完System确认，同一PM可将准确账号决定接入刚建立的唯一W和4153资源边界；当前仅单项新反证、零normal/远端写和无验收失败循环，53path/N12/actual/已证未证可靠，未混旧私料；本次只核事实、发布并交直属SUP处理。SUP已实际授下述第四有限段，管理到首完整实现/接线/材料与实际首结果/限制/恢复或下一反证，随后再由SUP落实接续；若新增跨owner合同/路径、证明明显增长、owner冲突或上下文可靠性失效，优先同Role交接。PM独立终验/Worker验收/返修/合并仍在后续明确区间。安全依据在本任 `account-decision-checkpoint.md` / `account-source-check.json`。

## 当前第四有限区间：准确账号与完整W接续

> 本段已因4198/4200重要反证到界；当前只安全归还的第五段见本文件前部，以下保留第四段合同及当时依据。

稳定SUP实际指令 `sup4160-account-projection-full-w` 于2026-11-15T10:22:08.276+00:00下发，正文SHA256 `7388b05ac58222420912b66d453f5ba386ce61f6d2e4abd58574f4cce1bdb207`，完整取得收据在本任 `sup4160-acquisition.json`。第三段因4157/PM decision4160已到界；当前同PM/2250/assigned/branch和唯一W2251保持，Sol/max与W Sol/high、never/full不变，没有第二能力/helper/W。

**范围：** 本PM原位整合本次9字段/准确账号同库来源、17文档内必要Task/API/current合同并commit/push/取得回执，实际下发原唯一完整W准确版本与有限续任；管理到其首完整两模板/三API/System/原Task/SSH/标准CLI/UDS/Agent实现接线、五份正常可运行材料、实际首结果/限制及4153两步恢复。W仍31代码+5材料/自有local单写，PM仍17文档单写；catalog新增C25-F10→C01-F58精确授权取下表，实际实现可证后更新，不预写完成。

**同W续任决定与依据：** W已按反证交回点提交 `011aaeadccc183c8c36476bb187081193fb4fa95` / 23允许文件，PM核clean detached、全部报告source hash、真实latest completed/error=null与完整空queue，安全focused结果只证开发接口，首失败保留。新账号字段直接接其在途command-template service/types/panel与同构造根，续同一W可保刚新增DTO/CLI/Task接线理解，避免重建这条链；W明确完整SystemPage/五材料/normal/Juniper seal/恢复未做，normal/VM mutation零、未消费VM认证、无在途服务，无产品验收失败循环或私料混入，可靠。其完整Task和Reference已读；曾截断的ARCH/C02适用正文须在续接受影响实现前定向补齐，不把局部代码commit冒全文启动取得。PM实际新指令明确覆盖W树旧4e82 Task的本次修订，取版不改其assigned/detached HEAD、不并发写W树。

**W下一有限区间：** 先完整补取该实际合同版本及缺失适用源并核原目标/权限，随后在同一assigned/detached代码完成专用SSH登录账号、SystemPage共享pending/代际/迟到/secret接线与必要focused证据、五材料；独立Juniper input/expected事前封存后，由同actual唯一VM23 writer按4153完整fresh/正常停服/一致保存/暂切/六步normal/两步归还交首完整结果或下一重要反证/真实依赖。普通取版/ack不加审批，原旧失败和局部结果不重放或冒完整交付；首sealed normal失败保全并交PM，不自动第二normal。

**本PM结束条件：** 该首完整W结果经PM高层核真实目标/入口/材料/首实际执行及限制/恢复/单writer后向直属稳定SUP checkpoint，或先出现下一重要反证/真实依赖；SUP该处理turn落实有据下一有限区间或唯一同任务接续。PM完整不同输入独立终验、W验收/返修及产品合并仍在后续明确区间，当前不accept。

**续任失效点：** 本PM刚独立核公开四字段/同库Getter并建立唯一W实际启动/资源链，可把单项已决账号载体直接接同W未完确认；当前授权/53path/N12/4153资源/Cedar run0/actual/已证未证可靠，尚无normal或验收循环。本依据只到上述首完整结果或下一反证；新owner冲突、53path外需求、验证材料明显增长、理解漂移/上下文承压提前按DELIVERY沿直属链处理。没有充分依据优先原Role唯一同任务交接，不等实际出错，不按时长或压缩次数机械换任。

**4165材料增长复核（仍在第四段）：** PM全文读W安全checkpoint及535行runner/71行browser；增长主要为原六步同库新PID、SQL/SSE/DOM、完整独立行/BLOB和原9组静止保管/两步归还，没有新业务矩阵或平台。刚形成的Task/账号投影与当前保管方式直接决定这些材料，原版本/actual/单writer、normal及VM mutation零和未验边界仍可靠；继续仅至原首完整W结果/恢复或下一反证，材料/owner/理解出现新负担即沿直属链再核，不自行扩段。源级检查指出静止期间SQLite只读连接可能影响sidecar物理metadata、journal生命周期选取、端点证据层级及部分失败build不能冒prepared；已通过原W指令在正常前纠正，不作PM提前停启演练或另增审批。PM本地独立SQLite3.45.1只观察首次新WAL/SHM和第二次SHM mtime_ns变、内容hash保持，未观察VM，不放宽任何精确比较；旧新失败/本任误放的新pycompile cache完整保留于W自有local，原缓存不动。

**4168 W首窗口前交接决定：** 唯一W在detached `6a039895481270c3e3e2bffcc2988ca09bd935e6` 形成完整源码/五材料，报告focused/SPA/六binary构建通过，Chromium普通下载在途；normal/SSH/VM mutation零，尚无恢复或完整W交付。PM全文核其pre-window-reflection：恢复关键语义已需反复重建，能交清源码/开发证据但不足支持首停服/完整DB保管/两步恢复；当前尚无在途VM链，决定原W/2251/assigned/detached唯一同任务继任。旧W仅收齐已发普通构建并安全交回，不新增VM动作；旧Juniper私料原址保全，继任独立新local/input/expected，不能读旧oracle/DB-key/config/截图。原初始request/result保全，本任唯一新request/result及交回/理解入口取 `.local/command-templates/interval-02-20261115/w2251-handoff-plan.md`。此为SUP4160第四PM区间内管理原W，53path/VM23范围/账号9字段/N12/4153不变，不扩PM验收合并段；换绑及实际单writer交清另取真实收据，准备/普通ack不冒接手。

**唯一W实际接续（4174）：** 本次唯一 `w2251-successor-request.json` / `w2251-successor-result.json` 已于11:26Z创建actual `01a1def5-2391-72c1-89cc-efc9e745d9af` / 首turn `01a1def5-23e9-7ff0-b290-c2966960c60f`，保持原W/2251/parent PM、assigned/detached6a039895、Sol/high/never-full/capi。候选全文理解取本W自有 `.local/command-templates/interval-03-successor/understanding.md`，PM已全文核当前16a9edc0/九字段/C01-F58/N12/4153、已证未证/私料边界/有限区间及真实环境。旧latest自然completed/error=null、完整queue空，安全包明确无在途构建或VM职责；沿同result真实finish-handoff完成绑定，未代旧W release、未另起旧turn。PM fresh核绑定后已将VM23同一个正式W writer准确登记新actual，并原链真实steer `pm2250-w2251-successor-writer-and-original-interval`，normal窗口未入、未accept；旧archive在11:29交接时按W报告unknown，PM11:37Z按原archive任务及原生archived列表已核complete；安全原件为本任w2251-old-archive-readback.json，不从空create-result字段推定、未重复archive/create，该机械事实不改变职责已交清后的接续。旧6a039895的33变更/36允许路径及六公开binary/loghash由PM亲核；Chromium600秒安装超时、prepare exit1/build.json缺失，准备未完成、normal/SSH/VM mutation0、无恢复事实。旧Juniper根与全部private/成功失败/cache保全，新任不读旧oracle/key/config/截图，独立新local/input/expected后接准确runner新actual及完整prepare、原首六步normal/两步恢复；SUP4170明确父第四区间不重置，首完整目标/未验边界与结束条件保持。

**C01-F29目录字段范围复核（第四段提前反思）：** PM核原C25-F10源码persist直接UpdatePayload、RecoverInterrupted直接UpdateStatus，对应既有TaskRepo C01-F29；该provider代码未改，原Task持久结果/unknown恢复行为已授。但原精确catalog字段表和next-interval:19只列C01-F07/F34等callee caller/task，未列C01-F29；不在清单外修改或漏真实边凑一致。本任 `catalog-c01f29-source-check.md` / proposal.patch准备最小C25 Calls、C01-F29 caller/task及对应edge/正文补充，catalog未写。交直属SUP在本处理turn核此精确补充及原有限接续，不造新Function/path或Task平台。W原完整实现/首normal/4153恢复授权不依赖目录发布，继续原唯一actual/区间/单writer；PM不同输入独验/验收/merge后续明确，当前不进入。

**SUP4181精确补充已取得与源级目录同步：** 指令 `sup4181-exact-c01f29-catalog-supplement`（正文SHA256 `818831aedd7c6e79404098a83c8b3676d693d4ba125481320ba142c62657650c`）解除上述字段清单缺项。C25-F10 Calls纳入实际C01-F29，C01-F29仅追加caller及原Task，正文在现有Worker task行原位追加；对应边保永久及active PM13→PM00，原provider/输入输出/owner/points均不变。三个catalog同时按W已提交源码 `6a039895481270c3e3e2bffcc2988ca09bd935e6` 同步实际C05-F04 stdin、同库C01-F58准确账号及N12已决关系，保535个原单元、所有无关行/边与既有Markdown转义；逐字段核验入口为本任 `catalog-source-integration-verified.json`，早期proposal及核验失败原件保留。源码和开发focused已有，完整正常执行/两步恢复及PM产品验收、源码合并仍未完成。

本次复用4160有限第四段及4170/4176/4181的具体续任依据：刚核清的同一repo调用直接落入准确目录，53路径、单PM/唯一W、4153保管和九字段账号合同不变，尚无normal/验收循环或新增业务/资源反证。范围和结束条件不重置，继续至唯一W首完整实现/接线/正常材料及实际首结果/限制/两步恢复的高层checkpoint，或下一重要反证/真实依赖；届时由SUP在该处理turn落实下一有限接续。owner/路径扩大、证明显著增长或理解/上下文可靠性失效提前触发交接。W无需等待目录发布，当前仍由其在原36路径/新自有local完成独立准备和已授首normal。

## 4190复核与4191实际同链接续

稳定SUP完整核4186/4188安全交回与计划，真实4190决定（SHA256 `f47507cd2d520b483987acb37659cabe694550ecbfc665b02a23d1e4db4dfca7`）明确同PM继续原第四段，范围和结束条件不重置；收益为已亲核9b/6a三材料差异、精确7c目录及旧执行权可直接交成唯一同W接续，可靠性为准备失败/原因未知/normal0/原活动DB与单writer分开，没有产品或资源扩大/验收循环。下一首完整W高层结果或重要反证/真实依赖，以及owner/53path/证明负担/理解压力使依据失效。SUP自身已唯一同任务换绑，真实4191通知（SHA256 `55ec9082bd24daff8f63ec8a35f7e59ce8d44558b51ae25444cab4ac5f46c914`）保持同一授权；不等旧SUP final/archive。

PM已修本次固定request首入口斜线并补3733当前Task/完整4190后，仅一次create原W2251第二唯一同任务继任：本任w2251-successor-02-request.json/result.json，actual `01a1df26-e837-73a1-ba67-5bc474424873` / 首turn `01a1df26-e879-7702-aaa4-0c58635fdc9d`，Sol/high、capi UID1002/自有HOME/CODEX_HOME、never/full、原assigned及detached9b保持。PM核真实首turn/持久列表/完整queue和安全完整understanding/work_interval，七文档hash逐项匹配3733 Git对象、20适用完整Function已取得。旧actual01a1def5最新自然completed/error=null/完整queue空、已交安全包且无在途构建/VM职责，候选同result真实finish-handoff；原始返回的旧archive.complete及正确旧ID/path保留，不代旧release/finish、不另起旧turn/重放archive，原第一result及全部source/失败原址保全。

PM fresh核Role现已真实绑定新actual/原parent/assigned/High、未paused，并已将本题VM23唯一正式writer登记新actual，原链 `pm2250-w2251-successor-02-writer-and-sup4191` 真实steer下发writer权限和稳定SUP新actual。当前仍无normal/认证/SSH/VM mutation、无静止保存点/两步归还或PM产品验收；原Agent自身仍可能合法写DB。新W原31代码+5材料/自有新local自主完成浏览器成熟解压/同executable实启、独立新Juniper input/手写expected/身份/DB-key/config及完整prepare后，继续原首六步normal/4153两步归还。前两prepare失败/ZIP/partial cache及所有旧W/PM私料/seals保持，不读对方oracle，不改expected凑绿，不自动第二normal；原53path/9组/端点/root/端口/journal/CA、九字段SSH账号和N12独立非前置不变。当前段仍到首完整W实现/真实接线/五正常材料及实际首结果限制/归还高层checkpoint或下一重要反证，由稳定SUP在处理turn落实有限接续；产品不同输入PM独验、W验收返修/merge后续明确。

## 第四段提前复核：4186准备缺口与唯一W安全交回

当前W actual `01a1def5-2391-72c1-89cc-efc9e745d9af` 已按4186真实request-handoff登记。PM全文核本任安全反思、9b准备收据及execution-handover.md，fresh核detached `9b4aa321a0564df5dd98497510481d2a83854351` clean，6a→9b仅原允许run.py/https-fixture.go/README三材料。W已实际取得7c657314完整Task/18适用Function单元和关键CSV/边，handled4187收据的四文档hash由PM逐项核与Git对象相符。

本任4728 Chromium600秒超时、9b下载成功但首icudtl.dat解压停留，均缺marker/实际launch/build.json；具体原因未证明。W精确停止本任owned installer，outer exit1、子进程退出据原安全收据；normal/认证/SSH/VM mutation0，未进入停服保存点或归还。两prepare失败/ZIP/partial cache/独立input-expected和全部旧新私料原址保全，不把六binary或下载100%冒prepared。W自述多轮准备/材料判断后不足可靠承担首VM复合窗口，优先唯一同任务交回，不自动第三prepare/normal。

12:10Z原生thread/read（includeTurns=false）、turns/list（limit1/notLoaded）核最新turn自然completed/error=null，完整queue分页为空，现安全职责已可交清；PM未为closeout另起旧turn或代release。当前同W仍是resource-writer登记actual，窗口未入，未提前填新writer/归还。固定下一唯一同Role计划为本任w2251-successor-02-plan.md及w2251-successor-02-request.json/result.json，候选尚未创建；原worker及第一继任request/result全部保留，不复用已完成result创建，不拆helper/第二W。

本次不是首完整W交付，W自身到界不自动完成父第四段。第二次W安全交回和真实正常浏览器材料缺口触发父本任提前复核，范围/原结束条件不自行重置；具体已证未证、连续性/可靠性/失效点及下一完整W接续方案取本任preparation-4186-and-unique-w-checkpoint.md，由直属稳定SUP在处理turn明确原区间保持或到界后的有限续任/唯一同PM接续。普通浏览器技术仍由实际唯一W沿原材料/自有新local自主择优，当前不安排新prepare/normal；PM不同输入产品独验、Worker验收返修和merge仍后续明确区间。

## VM23反证4153与已决接续（2026-11-15）

现PM于09:26:23Z完成唯一只读VM23 fresh核，使用用户当前受限资源profile和其known_hosts，SSH认证/已知host key验证成功，未复制认证。machine_id相同，但boot已变；原xnode-agent/xray两canonical unit现均enabled/active（PID332/378），对应真实标准binary及 `/run/xui/agent.sock`，与保管收据的enabled/inactive不同。当前发现的是这两个原canonical服务进程，不据此冒称另一正式Role writer。新W/PM run根、两个journal unit及CA均不存在，33551/33552和32550–32553所需端口空闲。

首preflight直接比较canonical字典时遗漏了mtime/inode/dev/bytes，原false收据完整保留；已仅在本机对已有观察按共同字段离线归因，没有第二normal或远端修正run。原21对象中20个已观察的kind/mode/uid/gid/link/content hash一致，CLI/Agent/Core/config/unit内容hash保持；真实变化集中在 `/var/lib/xui/state.db` content hash及新增state.db-wal/state.db-shm，当前9组23对象。完整物理metadata一致性尚未观察，不能把该归因冒bit-exact归还。SSH仍active/enabled，仅PID随boot变；整个资源profile摘要变更不证明认证secret变更。

这项真实反证触及第二区间提前结束条件：原21对象/旧boot/结束inactive的恢复前提与当前活动store不同。当时W尚未创建，PM/W normal均未执行，远端mutation=0、Role writer=null；不回滚当前Node DB到旧receipt、不直接停止或覆盖当前canonical。writer=null只指无本题Role执行测试变更，原Agent仍是运行DB的写进程。安全原preflight、离线归因及源在本任 `.local/command-templates/interval-02-20261115/vm23-preflight.json`、`vm23-normalized-drift.json`、`vm23-preflight.py`，原收据/失败/所有旧根保持。

直属稳定SUP已在4153处理turn独立按安全观察复算：原21共同字段20对象一致、只有DB与新WAL/SHM差异，未accepted/paused的实际产品owner仅本SUP与该PM，没有并行产品owner；两PID是原canonical运行进程，不从boot推断谁重启。已明确采用当前一致停服保存点及恢复enabled/active，旧inactive/旧boot/21数量/旧DB bytes不作恢复目标，完整边界取末段。第三区间已授同一PM继续唯一完整W，不再等待准备审批。

到界三依据：连续性收益是刚取得的真实VM差异、已核完整Task/标准CLI和已预封Cedar可直接交成一份精确资源决定；可靠性是只读当前源与旧metadata分开、探针自身字段缺口已明确、真实DB/boot/unit差异和未观察项未混淆，单PM无W/远端写；失效点是当前反证checkpoint，下一资源恢复或W创建须取得该处理turn明确区间，不把普通回执或原目标未完当自动续任。若接续材料/判断超出当前可靠边界，优先沿原Role交接。

## 本 Role 用户要求摘要与必读来源

复用是实现选择最高优先：先理解现 XUI/Reference 源码并直接调用或必要移植，只做需求要求的差异；禁止第二执行平台、空 schema/fake provider 和无需求兜底。普通技术自主择优；合同未列每行实现不构成用户审批门槛。真正改变业务、未授权业务删除或跨 owner 冲突才以具体来源/差异/影响交 SUP。保留失败，不能改变封存期望或从输出反造期望。

按 `docs/README.md` 唯一链、USER_REQUIREMENTS、DELIVERY、PM_INDEX→本 PM README 与本文件启动；消息与生命周期取 WORKFLOW 的报告、管理者、创建/交接适用章节，Git 取 GITHUB。首次状态确认原任务、实际 cwd/branch/HEAD、配置、允许路径及本任区间。

完整适用产品正文：PRODUCT 的产品定义、Controller 运行、P0、Task 列表 API ownership、Agent 配置、两层限制/清零、非目标和不可违反边界；ARCHITECTURE 总体（含完整 System 装配单元）、垂直领域/共享内核/适配注册及依赖方向。Function 正文按 catalog 导航核 `C25-F10`、`C25-F11`、`C29-F13`、`C02-F01/F53`、`C05-F04/F05`、`N02-F19/N11-F09/N12-F01` 与实际 Task/Node 注册的直接依赖；API_COMMANDS 的 command-templates 路由、system.command 和原 Task/commands 语义。只取必要完整单元，不递归全 PM 或历史。

现有 #2235 的中心状态/正常 System/直接调用章节、#2041 的完整产品输入执行结果及直接依赖按版本复用；不恢复 accepted PM/W。上级完整选题/源码读取与保全依据为 `/work/xui/.local/supervisor-independent-capability-20261106/manual-resume-20261115/sup4142-closeout/capability-decision.md`，最新有效比较的旧前提已逐项说明，无需再全局重选。

## 首合同：模板目录、参数和用户结果

本首合同采用两个固定内置模板，版本均为 `1`。目录由当前 Controller 的 C25-F10 直接提供；管理员不上传脚本、管理模板文件或把 #2235 文本记录变成模板。它们覆盖 System 的准确系统日志读取和带一次性账号参数的 HTTPS 状态读取，不新增系统修改业务。

| ID / 名称 | 必填参数，均无默认值 | 最终行为及输出 |
|---|---|---|
| `journal-unit` / 读取准确服务日志 | `unit`：一个完整、准确的 `.service` ID，复用现 `CleanupSelection.Valid` 的单 service 身份规则；不接受路径、通配或空实例。`lines`：十进制字符串 1–200，无前导零 | 在所选 Node 非交互读取最近 N 条日志；原 stdout/stderr 和真实退出分别回原 Task。无日志仍按 journalctl 的实际结果显示，不宣称服务存在或运行 |
| `https-basic-status` / 读取 HTTPS 状态 | `url`：公开的绝对 HTTPS URL，有 host、无 userinfo。`username`：公开、非空 UTF-8，无冒号及 ASCII 控制字符。`password`：secret，非空 UTF-8，无 ASCII 控制字符；引号、反斜杠、空格和非 ASCII 原值保留，不 trim | 从所选 Node 向该 URL 发一次 Basic-auth GET；核验正常 TLS 信任、不跟随重定向，连接/总时限 10/30 秒。只返回 curl 的真实 HTTP 状态码和真实进程退出；响应正文/headers 不输出。HTTP 401 与 curl 退出 0 分列，不能把进程成功说成认证成功 |

参数集合必须恰好匹配所选模板，值均为 non-null string；缺失、额外字段、重复 JSON 字段、错误类型及尾值拒绝。复用原 common 请求大小和错误信封，不新增参数平台或额外理论限制。URL 按原字符串消费和显示，解析仅核上述 HTTP 输入边界，不悄悄规范化。password 不做复杂度要求。

`journal-unit` 最终命令为 `journalctl --no-pager --output=cat --unit=<quoted unit> --lines=<canonical lines>`；准确 unit 直接复用同包 `cleanupQuote` 的 POSIX 引号函数，不调用服务清理流程。

`https-basic-status` 的完整固定 shell 为：

~~~sh
curl -q --config - --basic --request GET --proto '=https' --silent --output /dev/null --write-out '%{http_code}\n' --connect-timeout 10 --max-time 30 2>/dev/null
rc=$?
if [ "$rc" -ne 0 ]; then printf 'HTTPS request exited %s\n' "$rc" >&2; fi
exit "$rc"
~~~

stdin 是 curl 配置两行 `url = "<escaped URL>"`、`user = "<escaped username:password>"`。直接调用 Go `text/template` 的 `missingkey=error`；配置值按 curl 的双引号语法转义反斜杠和双引号。输入不进入 shell 插值，`-q` 为第一个参数，禁用额外 .curlrc。固定 stderr 只含实际退出整数；禁止 curl verbose/debug、响应正文/headers 或配置诊断进入公开结果。HTTP 状态本身是本模板选择的真实输出边界；此规则不缩减 F11 任意命令的完整双流。

公开渲染先从类型化参数排除 password 原值，以 `<secret>` 替代，再调用同一 renderer；不得对执行串或日志做原值 ReplaceAll 冒秘密保全。最终确认完整展示公开命令、公开 stdin、Node 的当前 alias/ID/host/SSH port、本次preview的ssh_username（SSH登录账号快照，与HTTPS Basic的params.username分别标识）、模板 ID/version 和下述影响。目录元数据不带用户值。

**影响确认：** journal 模板只读所选服务日志；HTTPS 模板说明请求由该 Node 发往所示公开 URL，Basic 凭据将交给该 HTTPS 目标，返回状态及进程退出，正文不显示；两者无系统安装、重启、清理、tuning 或 Core/Draft 写入。执行身份为现 SSH 账号，经现 CLI/UDS 交给 root Agent；不加 sudo 或偷偷改服务账号。缺 journalctl/curl、Node CLI/Agent 或 root 权限如实报错；没有实际子命令退出证据时为 unknown，不能自动安装或退回明文 F11。

## 正常 System 和 API

初始模板、Node 和参数均无执行选择。目录来自当前 ApiClient；用户明确选模板和当前保存 Node、填写参数后点击核对，取得公开 preview，再明确 Confirm。Cancel、参数编辑（包括改回同值）、模板/source/Node/list 换代、重新读取、其他 System 操作和 unmount 均使旧确认失效。复用 SystemPage 当前统一 pending ref 和读取 generation，所有现有确认互相失效；迟到的 preview/202 必须匹配本次 source、读取代、模板/version、Node 和参数代。只补本能力的边界测试，不复活原八操作全矩阵。

preview 不创建 Task、不启动 SSH。Cancel 零 run/Task/执行；最终按钮到实际请求 settle 期间全页共享执行锁，一次 Confirm 只 POST 一次 run。secret 仅留当前输入/确认闭包，Cancel、source/Node/template 改变、unmount 和 run settle 后清除引用与输入，不进 localStorage/sessionStorage 或错误详情。普通网页关闭不取消已接受 Task。

C02-F01 新增三条薄领域路由，沿原 common request_id/no-store/envelope：

| 路由 | 输入 | 输出与副作用 |
|---|---|---|
| GET `/api/v1/system/command-templates` | bodyless/queryless | 200 `{templates:[...]}`；每项恰 `id/version/name/parameters/effect/output_policy`，参数项恰 `name/label/type/required/secret/help`；type 为 string/integer。固定上述两项，零 Node/Task/SSH |
| POST `/api/v1/nodes/{id}/command-templates/{template}/preview` | 恰 `template_version`（字符串）及 `params`（对象），版本与当前目录准确匹配（journal 1、HTTPS 2） | Node.Get → 当前CredentialID对应同库CredentialGetter.Get/C01-F58，仅提取Username + 参数验证 + 纯renderer；200恰 `node_id/template_id/template_version/params/display_command/display_stdin/effect/output_policy/ssh_username` 九字段。params 是公开参数投影；journal 的 display_stdin 为空字符串，HTTPS 为 masked 配置。零 Task/admission/SSH |
| POST `/api/v1/nodes/{id}/command-templates/{template}/run` | 与 preview 同一精确 body，重新核版本/Node/参数 | 原 202/no-store 的 queued 九字段 Task，kind `node.command.template`，node_id 匹配。C25-F10 只接受一次本进程 admission；202 只证明接受 |

账号专用公开边界已由SUP4160明确：只在本能力preview/对应确认视图展示准确ssh_username；来源为本次Node的CredentialID→同构造根现DB的CredentialGetter/C01-F58→实体Username。repo内部会读取opaque密文，不能称没有读取密文；只提取账号，不解密secret、不调用AuthResolver/SecretCodec、SSH/CLI/Agent，不开DB/写repo/缓存，不公开或记录整个实体。缺Node/凭据、空/不可用账号或repo失败按现本能力安全错误规则处理，零Task/admission/SSH，不猜默认账号或返回可确认的伪成功。

SSH登录账号与HTTPS params.username、root Agent子进程UID分开。公开command/stdin/effect字节不加入账号；原CredentialView/Create/Get/List/PATCH仍四字段、NodeSummary仍七字段、Task payload仍12字段、202仍九字段Task。SSH账号/实体/密文/SSH密码私钥不进Task/admission/日志/错误/重开输入。run body不接收客户端ssh_username，也不用浏览器缓存名替代当前Node/认证/host trust/ConnectionManager；preview不是未来配置冻结，不加跨请求事务/CAS，现Node/source/list/参数/读代/其他操作/unmount迟到隔离及Confirm一次保持。

版本是固定目录的版本一致性检查，无 preview token、通用 CAS、持久执行许可或二次配置源。原 `RunCommandTemplate(nodeID, templateID, params)` 的参数化职责保留，preview/目录是同一完整 Function 的附属接口。REST/mock/unavailable 三套 ApiClient 同步三方法；mock/unavailable 返回真实 unavailable，不伪造目录或成功。

202 后只连接原 Task/Tasks 页面；用户看真实日志和领域结果，不能从按钮、HTTP 202 或 runner 状态推断成功。新的明确用户操作可以创建新 Task，刷新、页面恢复和未知结果均不自动重试。

## 已亲读的真实 provider–consumer 与必要 Node 接线

核查基于产品 `da4532e7` 和首授权 `60114a64`，定义、注册与调用分别取证，未把计划接口当 provider。

| 完整单元 / 源码 | 当前事实 | 最小完整接线 |
|---|---|---|
| PRODUCT 的 Task API ownership；ARCH 的 System 装配单元；C02-F01/C29-F13 | SystemPage→REST→领域服务→原 Task/Dispatcher/Feedback/Tasks 已运行；router 当前 105 条。templates 尚无生产 provider/consumer | 同原构造根装配新服务、kind、三路由和 System panel；预计 108 条须未来实测 |
| C25-F10 / API_COMMANDS command-templates 与 system.command 单元 | calls 目前写 C05-F05；API 明确“中心解析模板后复用 system.command”。源码没有 RunCommandTemplate 或 system.command 注册 | 保留 system.command 约定，不能删掉 Node 原语或冒实现已交；用现 C05-F04 的 stdin 完成传输 |
| C25-F11 `systemops/custom_command.go` / `custom_command_output.go` | 原 command 全文进入 Task payload；一次性 admission、单 Dispatcher、RunStream、原 UTF-8 双流生产者和 Feedback 已接 | 复用 admission/Task/输出生产者的现有结构和直接可调用 helper；新服务只保存公开投影，不能调用 F11 明文入口来带 secret |
| C05-F04 `sshtransport/run.go` / C05-F05 `run_stream.go` | Run 接受 stdin[]byte，诊断只记 command_name；RunStream 无 stdin | 使用同 ConnectionManager/原认证与 host trust 的 Run，不新增 SSH 签名、owner 或平台。C25-F10→C05-F04 明确替换该 planned call；F11 保持 RunStream |
| `cmd/xnode/snapshot.go` 的 forwardCommand；`internal/contracts/command/command.go`；`ipc/common/handle_command.go`/registry | command.xui/v1 + request_id、NDJSON 单一 response，成功/失败可有领域 data；没有流帧。CLI 已核 request_id 并保响应。Agent RunAgent 用同 DB identity 构造唯一 registry，尚无 system.command | 新 `xnode system command --json` 直接复用 forwardCommand，stdin→原信封→同 UDS registry→N02-F19→N11-F09；不改通用 framing/response，不新增 streaming |
| N02-F19/N11-F09 | catalog 为 command/stdin、root 非交互；两个 provider 目录尚不存在。标准 bootstrap 的 ServiceUser 是 root，其他部署不能据此假定 root | N02-F19 薄验证/注册适配，N11-F09 用现 Node ID 和实际 EUID 核 root，标准 /bin/sh -c 与 stdin，一次进程，完整分离输出/真实退出或 unknown |
| `contracts/task/log.go` / `migrations/controller/tasks/migrations.go` | ValidInput 的闭合 source 没有 node.command.template；首真实调用返回 false。SQL source 为 TEXT，无对应 SQL allowlist | 原 source 常量/ValidInput 添加一个 source；原 Feedback/库/SSE/Tasks 通用 string 直接消费，不迁移 DB |
| N11-F09→N12-F01 / N12-F01 完整单元 | catalog 声称调用 PM09 AppendEvent(type,payload)→sequence；当前 node/events 只有现 runtime/recovery 单元，没有该 provider；职责写 quota/reset/restart/cert/deploy | **SUP 已决：不作本题执行前置**，原中心 Task/TaskLog 持久闭环，N12 独立未交；真实实现后按下述来源一致同步对应字段/边，首段 catalog 仍只读 |

新的领域请求 DTO 放 `internal/contracts/systemops/command.go`，不把领域字段塞进通用 command contract：
- request 恰 `node_id/task_id/command/stdin`；node_id 是现 Meta 身份，task_id 为当前外层 Task ID，command 是固定模板最终 shell，stdin[]byte 是私有配置（journal 为空）。
- data 恰 `node_id/task_id/started/stdout/stderr/exit_code/output_complete/error_code`，stdout/stderr 为分离 bytes，exit_code 为 nullable integer，其余为安全 typed 字段。
- Node 核本机 ID 和精确 schema，Task ID 只校验非空合法 opaque 形状并原样关联，不查或新建 Node Task 授权库。CLI 用原 request_id 关联；中心只采匹配 Node/Task 的领域 data，不能把 CLI 的退出或 wire/诊断当成模板命令退出/stdout。
- 传输固定 CLI `/usr/local/bin/xnode system command --json`；整个领域 JSON 经 SSH stdin 传入。现任亲核 `cmd/xnode/core_bootstrap.go` 的实际 `installVerifiedCLI` 目标、`internal/controller/bootstrap/node_state.go` 和 `confirm_existing.go` 均为 `/usr/local/bin/xnode`，既有traffic/cert沿PATH调用xnode。此处纠正首合同字面 `/opt/xui/bin/xnode`，不造第二安装或symlink；原首冻结/失败不改写。secret 不在 shell argv、通用 error/context 或 response data。
- Node 返回完整单一结果后，中心直接复用 UTF-8 输出生产者→C06-F05。日志在 Node 完成后写入，不承诺实时逐字流；原 Tasks 仍正常 SSE/持久回看。

**直属 SUP 已决的 N12 处置（2026-11-15）：** 真实差异来源为 FUNCTION_CONTRACTS 的 N11-F09 Calls、N12-F01 Owner/Responsibility/Output，以及 active_call_edges 的 N11-F09→N12-F01：provider 不存在且跨 PM09。稳定 SUP 高层核 checkpoint4145 后批准本题采用原中心 Task/TaskLog 持久闭环，该 planned Node event edge 不作为 #2250 执行前置；两个只读模板不承诺 quota/reset/restart/cert/deploy 事件，N12-F01 保 PM09 独立未交，不增事件平台、不删业务代码。真实实现后只同步 N11-F09 Calls、N12-F01 Caller / actor 与对应 CSV edge，以及实际 C25 调用；原其他边/PM09职责/输出不动。决定完整来源 `/work/xui/.local/supervisor-independent-capability-20261106/manual-resume-20261115/sup4145-closeout/checkpoint-decision.md`，已亲读全文，SHA256 `4f7a3057ef4fc8dd90fa32ff0dc94788757386c3672350ea926117abe3518a4e`。当前仅交清决定，shared catalog/产品仍只读，下一实施区间/allowlist/资源由换绑后的稳定 SUP 明确。

## secret、Task 状态及同库重开

执行原值仅在当前 run 的请求、不可变一次性 admission、SSH stdin/CLI/UDS 和本次 Node 子进程内存使用。Task 持久 payload 恰 `node_id/template_id/template_version/params/display_command/display_stdin/effect/output_policy/outcome/exit_code/output_complete/error_code`；params 排除 password 字段，display_stdin 使用 marker，其他字段为公开投影或固定安全值。元数据、202、GET/SSE/DOM、系统日志、TaskLog、Task payload/SQLite 和 restart 输入不存原 password、私有 stdin 或可恢复凭据；不存真实 password 的 hash，不做日志搜索替换。普通公开 URL/username 按其明确的公开字段保存，不承诺清洗与本参数无关的系统日志。

状态与证据分开：
- queued：原 CreateTask 与不可变 admission 在 Dispatcher 的同一接受锁内完成，退出 null、output_complete=false。执行只受进程 ctx 控制，网页关闭不取消。
- running：TaskRunner/Feedback 记录开始，只 LoadAndDelete 一次 admission；无 admission 的旧 Task 不执行。
- completed / failed：只有匹配的实际 Node 子进程非负退出整数才填写 exit_code，0 为 completed、非0 为 failed。Node 已收齐 stdout/stderr 且中心全部日志/领域结果实际写入，才 output_complete=true；非0 也可具有真实完整输出，不能沿用 SSH CLI exit 冒子命令 exit。
- 退出缺失/信号/传输中断/领域信封不匹配为 unknown，exit_code=null，output_complete=false，保留实际已经收到并提交的命令输出；不把 wire 片段充成输出。权限/工具启动前的明确拒绝为 failed、exit null，并给固定 error_code，不能假称已执行。
- Feedback/结果写入失败保原提交前缀和实际首错误，不补写假成功、不重放来凑输出。原 runner 终态与领域执行事实各自保存；unknown 对应失败 Task，不能变成 exit 0。

新服务的 RecoverInterrupted 在同原启动序列、Dispatcher.Start 之前将本 kind 的旧 queued/running 分类为 failed/unknown，保原安全输入和已提交日志；不恢复 secret、不从 payload 重建授权或 Node 调用。原 terminal 不改。不同 PID、同 DB/key 和新 browser 从原 Task GET/SSE/SQL/DOM 回看，真实 fixture 请求次数保持；模板执行不改独立 Draft/Binding/A-B/history/credentials/host trust、Node identity 或其他 Task。

本能力没有 Node 持久 dedup/第二队列/缓存/事务重放库；既有进程 Dispatcher + 一次性 admission 就是一次接受的一次执行来源。Node 断连后可能仍完成，UI 必须保 unknown，不能自动创建第二次请求。

## 首次实际接口结果和来源

PM 的新公开 dummy 与完整手写独立 expected 于 `2026-11-15T08:02:32Z` 封存后执行；不读取旧 oracle、输出或个人私料。唯一一次 `go run -mod=readonly` 于 `08:04:22–08:04:31Z` 调用 Go1.25 text/template→/bin/sh→真实 curl8.5 stdin→loopback Basic-auth receiver。receiver 比较独立的 username/password/GET/path，并故意回应含 URL-escaped/quoted dummy 的正文。

结果：13 项断言均 true；准确消费 UTF-8/单双引号/反斜杠/literal shell substitution 文本，1 次请求，stdout `200\n`、stderr 空、exit 0；公开 config 的完整 bytes 与封存预期一致，missing key 拒绝且零追加执行。真实当前 Task 类型的公开序列化无 password 原值/字段，当前新 TaskLog source **被拒绝**。这是源码接线反证，不是已支持新 source。

原材料根 `/work/xui/.worktrees/pm13-command-templates-2250/.local/command-templates/interval-01-20261115/`：
- `preflight.json`：原请求/result、实配置/绑定/初始完整空 queue 与取得的文档版本；`git-fetch-first.txt` 保首次网络失败及唯一有界 HTTP/1.1 follow-up。
- `first-interface/input.json` SHA256 `1d1f085e8b35c16d14eb88f7f7599d31ece2bf30456f842f27c433ea85a541e8`；`expected.json` SHA256 `0954a5ddf8e904573d5e02587e9e905170962150402cb3b7e481e1a61da27fdd`，均 0444，原件不改。
- `seal.json/probe.go/first.stdout.json/first.stderr.txt/first.receipt.json` 保唯一调用、原输出、源/hash/退出及边界。seal 的 run_count=0 是执行前事实；实际 receipt 的 run_count=1。不 rerun 或修改 expected。
- `reference-current/receipt.json`：本人 11-15 fresh 上游 SHA 与四个相关 1Panel 文件；`final-file-candidates.json` 逐文件存在性/只读源 hash；安全短证据和下一接续点写 `checkpoint.md`。

**已证范围：** renderer、curl 配置 quoting、私有 stdin 的真实本地消费、公开投影，以及当前原 TaskLog 校验接口。**未证：** 产品 GET/preview/run、真实生产 Node/CLI/UDS、HTTPS/TLS、浏览器/SSH、SQLite 持久边界及同 DB/key normal。首 probe 用 HTTP loopback、较短 shell 只核消费接口，未运行本合同新增 HTTPS/固定 stderr 生产选项；不得把局部 PASS 升为完整能力。

亲读的固定/fresh 源、许可证、直接复用和排除理由见 [本题 Reference](../REFERENCE_NOTES.md#2250-参数化受控命令模板的实际来源与取舍)。

## 产品与材料逐文件实施许可

决定 5168 从 `04ee2fff` 的第 169 行独立首错接续。原唯一 W 仅在 `web/tests/SystemPage.component.test.mjs` 修订同一 source 切换用例：新 client 的 Node 列表仍 pending 时核当前 Node 选择控件及实际 apt 启动能力；保持原请求计数与旧响应，复用受理段落和准确 Task 链接的独立判定。模板目录仍依其原来源显示。PM 从正式提交独立运行完整该文件，至文件终点或下一独立首错。若完整通过，再沿原 W 定版准备源与合同，在干净公开入口核来源与可用性；若先有新首错、产品泄漏或涉及其他写集，由主管裁定。

决定 5163 从 `914ebf7d` 接续，原唯一 W 在 `web/tests/SystemPage.component.test.mjs` 最小修正迟到 apt 受理用例的判定：切离所选 Node 后，以页面实际受理提示与原返回 ID 的可导航链接分别判断，核二者的有效对照，保原请求次数、重复点击、选取和迟到时序。PM 独立运行完整该文件与命令模板定向测试，按实际首错、到达断言及进程退出交回。单独的 NodeDDPanel / #2184 原失败继续按原记录。若仅测试变更使原固定输入检查拒绝，原 W 可在既有 run.py 两项准备版本与 README 定版，PM 核干净入口的来源与可用性。新的独立首错、写集或产品冲突交稳定主管裁定。

决定 5154 从 `8dccb2c0` 的首次主动核对旧端口实证接续。原唯一 W 在 `web/src/pages/SystemPage.tsx`、按需 `web/src/features/system/CommandTemplatesPanel.tsx` 和 `web/tests/CommandTemplatesPanel.component.test.mjs` 落实：每次有效主动核对用当前 ApiClient.listNodes() 按所选 ID 取得本次保存目标，与本次九字段 preview 配对后才显示可执行确认；原选中对象、列表及读代仍隔离迟到结果。当前读取失败、缺 ID 或操作已失效时不得留下可执行确认；表单、secret、取消及既有 run 语义按原合同。修正随原分支发布后，原 W 仅在原 `run.py` 两项准备版本与同目录 README 定版。PM 从最终干净公开入口独立制包，以新库和两个正常页面验证先保存 B、同页首次主动核对的结果。仅取消，保留全部原场边界。

决定 5128 以 `243c1e25` 为基线，单次增授原唯一 `W13-command-templates-2251` 写入 `web/src/features/system/CommandPresetsPanel.tsx`（对象 `4401ac3c`）的反向通知接收、当前删除核对及已捕获确认回调的同步失效检查。父侧接入原授权 `web/src/pages/SystemPage.tsx`（对象 `ddb4c18d`）接受有效模板核对、发起 preview 的位置，定向回归使用 `web/tests/CommandTemplatesPanel.component.test.mjs`。原 W 取得此正式许可后实施，PM13-2250 集成并独验。保留当前记录选择、草稿、读代、5115 正向通知及 #2235 的准确显示、取消与按原 ID 删除后回读行为。C29-F13 永久归 PM16。

决定 5115 在基线 `758bb9c6` 一次性增授原唯一 `W13-command-templates-2251` 写入 `web/src/features/system/CommandPresetsPanel.tsx` 的“打开所选快捷命令删除核对”接点。该文件来自 #2235 的 `59cf344f`，当前本分支与 main 的文件对象同为 `2a9045d122286550afadb28b98f91cf764ca78c1`。由子面板在实际进入该核对时通知父页面，复用已授权的 SystemPage 模板失效逻辑和定向组件测试。新增许可仅限这一接点；C29-F13 永久领域仍归 PM16，由原 PM13-2250 在本题分支集成并独验。本次增授叠加于下列原分工。

以下31个产品/测试和5个材料path已由上述SUP有限区间转为实施许可，与 `successor-paths-fresh.json` 逐一相同，均由唯一W在PM指定单一detached工作树单写。产品、材料共同属于一项完整W结果，原Task及相关17文档由PM单写整合。现存/新增已用真实文件核对；无 go.mod/go.sum、DB migration 或原 F11/SSH/Task store 业务修改。

| 产品文件 | 当前 | 用途 |
|---|---|---|
| `internal/controller/systemops/command_templates.go` | 新 | 两项目录/类型化验证、私有与公开渲染、Run/HandleTask/RecoverInterrupted；复用原 Task/反馈/输出 helper |
| `internal/controller/systemops/command_templates_test.go` | 新 | 独立 expected 的 quoting/secret 投影、一次 admission、退出/unknown、反馈失败与不重放 |
| `internal/controller/httpapi/systemops/command_templates.go` | 新 | 三条薄 adapter，严格 body/公开响应/202 |
| `internal/controller/httpapi/systemops/command_templates_test.go` | 新 | preview 零执行、严格参数、secret 不入错误/202、run 一次接受 |
| `internal/contracts/systemops/command.go` | 新 | request/result 领域 DTO 与合法安全形状 |
| `internal/node/systemops/custom_command.go` | 新 | 实际 root 非交互 /bin/sh、stdin、分流、真实退出/unknown |
| `internal/node/systemops/custom_command_test.go` | 新 | 本机实际 shell/stdin/非0/信号，禁止 fake 退出 |
| `internal/node/ipc/systemops/custom_command.go` | 新 | N02-F19 薄 handler，精确解码/NodeID/TaskID/安全 data |
| `internal/node/ipc/systemops/custom_command_test.go` | 新 | 一次 dispatch、目标/信封错误、原 cause 与安全 projection |
| `internal/node/agent/run.go` | 现存 | 同 Node identity、同 registry 注册 system.command provider |
| `internal/node/agent/system_command_integration_test.go` | 新 | 真实 registry/UDS consumer 链，非额外 Agent owner |
| `cmd/xnode/version.go` | 现存 | 原 dispatch 增 system 子命令 |
| `cmd/xnode/system.go` | 新 | private stdin→现 forwardCommand→原响应，失败保 data |
| `cmd/xnode/system_test.go` | 新 | 真 UDS 请求/响应关联、child exit 与 CLI exit 分离 |
| `internal/controller/app/controller.go` | 现存 | 同 stores/ConnectionManager/TaskRunner 装配和 register kind、注入三 API |
| `internal/controller/app/start_controller.go` | 现存 | 新 kind 中断分类先于原 Dispatcher.Start |
| `internal/controller/app/command_templates_production_test.go` | 新 | normal 材料 fresh seed、真实 app/router/Task 公开持久链 |
| `internal/controller/httpapi/router.go` | 现存 | 三路由/provider/实际路由计数 |
| `internal/controller/httpapi/router_test.go` | 现存 | 原构造根注册验证 |
| `internal/contracts/task/log.go` | 现存 | 只增 node.command.template source |
| `internal/controller/tasks/feedback_test.go` | 现存 | 新合法 source 经原 Feedback/SQLite 接受，现 closed-source 拒绝边界保留 |
| `web/src/api/ApiClient.ts` | 现存 | 三个明确模板方法 |
| `web/src/api/types.ts` | 现存 | catalog/preview/参数和安全 result 类型 |
| `web/src/api/restApiClient.ts` | 现存 | 当前 REST consumer/形状检查/真实错误 |
| `web/src/api/mockApiClient.ts` | 现存 | 三方法 unavailable |
| `web/src/api/unavailableApiClient.ts` | 现存 | 三方法 unavailable |
| `web/src/pages/SystemPage.tsx` | 现存 | 原 source/Node/代/pending/互斥确认与新 panel 接线 |
| `web/src/features/system/CommandTemplatesPanel.tsx` | 新 | 明确目录/参数、password 输入、公开最终命令/影响/Cancel/Confirm/原 Task link |
| `web/tests/CommandTemplatesPanel.component.test.mjs` | 新 | 用户选择/secret 不进 DOM/编辑失效/一 Confirm |
| `web/tests/SystemPage.component.test.mjs` | 现存 | 新确认与当前共享 pending/source/Node ABA，不扩旧全部矩阵 |
| `web/tests/restApiClient.contract.test.mjs` | 现存 | 三方法/精确参数/公开 accepted/错误 |

| 完整可运行材料文件，均新增 | 用途与原材料复用 |
|---|---|
| `tools/pm13-command-templates/run.py` | 外部独立输入、fresh run/DB/key、原 normalbuild/生产 Controller、真实 Node/SSH/CLI/UDS/Agent、重开和停止收据；参考现公开 pm13-custom-command/run.py 的 build/seed/start/SQL=GET=SSE=DOM 方法，不执行旧入口或读旧 profile/oracle |
| `tools/pm13-command-templates/browser.mjs` | 正常 System 操作及 Tasks；复用现公开 browser.mjs 的真实 Playwright 操作方式，改为 schema 投影后记录 POST，不把原 raw body 捕获用于 secret |
| `tools/pm13-command-templates/https-fixture.go` | 真实 TLS/Basic-auth status/故意含 transformed dummy 正文的独立消费者；记录请求次数及 match，支持有界 hold，非模板 executor/provider |
| `tools/pm13-command-templates/example-input.json` | W 新公开 dummy 的独立完整输入/expected 示例，非认证 profile，不供 PM当自己的 oracle |
| `tools/pm13-command-templates/README.md` | 一条正常运行入口、环境/参数/预封输入、证据/首失败保全、同库 key 使用与逐项清理 |

原公开 run.py 顶层立即运行并读取固定认证 profile、旧 browser 记录 raw POST，故不直接 import/调用；只复用已理解的必要材料方法并保持来源。新入口使用本题VM23精确授权及capi当前受限认证入口，不复制旧个人例外。TLS fixture 必须真受信/验证，不用 -k/fake server response 冒生产证明；必要证书/标准AgentConfig准备仅沿末段可逆部署与恢复边界。

## 文档和 catalog 的逐项实施许可

以下17个path由本次SUP明确委托integrating PM单写本题必要单元，包括STATUS同唯一产品PR；W不得编辑。原Task/current/Reference现先整合权限和真实接续，其他current/catalog在实际实现可证后同结果更新，不能预写完成。SUP只核高层正文和独立协调材料，不并发写这些文件；永久owner不迁移，不能靠branch自动同步。

| 文档文件 | 本题精确内容 |
|---|---|
| `docs/pm/PM13/workers/command-templates.md` | 本完整合同、真实实现/接线/运行材料、W/PM独验结果和区间/下一接续点 |
| `docs/pm/PM13/README.md` | #2250 当前状态和原任务索引；#2235/#2041仍按原版本 |
| `docs/pm/PM13/REFERENCE_NOTES.md` | 本题实际采用源、pin/hash/license、最小差异和反证 |
| `docs/pm/PM00/README.md` | 实际新 Task kind/source、单构造根/三路由与实测计数，无新迁移 |
| `docs/pm/PM01/README.md` | 同 Agent registry/CLI/UDS 的 system.command 实际 provider，root/一次执行/结果边界 |
| `docs/pm/PM16/README.md` | 当前正常 System 新目录/参数/公开确认/原 Tasks consumer |
| `docs/pm/PM16/WEB.md` | System/API 三方法、当前互斥与 secret 输入/输出边界、templates 缺口改为实际交付 |
| `docs/core/PRODUCT.md` | Task ownership/System 能力单元追加本题明确模板结果，保部署/非目标 |
| `docs/core/ARCHITECTURE.md` | System 构造根、新 kind 与现 CLI/UDS/provider 的实际装配 |
| `docs/core/STATUS.md` | 仅在真实完成后改本能力gap/current owner/evidence，本次委托PM同PR单写、SUP核高层正文 |
| `docs/core/DELIVERY_STAGES.md` | 当前 System→Task→Node templates 主链交付状态，由 SUP 核 |
| `docs/core/REFERENCES.md` | 本题直接 XUI/Go/curl、1Panel/OliveTin 取舍入口 |
| `docs/catalog/reference_manifest.yaml` | 相关 Reference adopted/rejected/evidence/source version 字段，不扩新外部依赖 |
| `docs/catalog/API_COMMANDS.md` | 三路由/精确输入投影/202；system.command 原约定、stdin/领域 data/真实子进程退出 |
| `docs/catalog/active_function_ownership.csv` | 下表逐 ID 原位同步 fields；points/owner 不变 |
| `docs/catalog/FUNCTION_CONTRACTS.md` | 同一行对应 Input/Output/Responsibility/State/Caller/Calls/Paths/Result/Test/active task 正文同步 |
| `docs/catalog/active_call_edges.csv` | 对应真实调用边同步，不制造 provider 或只改一份目录 |

| Function ID | CSV 具体允许字段 / 对应正文 |
|---|---|
| C25-F10 | name 保参数化职责；input/output/responsibility/state_contract/debug_event/test/paths/active_owned_paths/active_worker_task；calls 明确 C05-F04、C01-F07/F29/F34/F58、C06-F01/F04/F05；called_by_or_actor 增 C06-F03，保 C02-F01 |
| C02-F01 | input/output/state_contract/test/paths/active_worker_task 加三路由、新 service 注入和真实计数；calls 保 C25-F10 |
| C29-F13 | input/output/responsibility/state_contract/debug_event/test/paths/active_worker_task 加本 panel、三 API、确认/secret/shared pending/Tasks。当前 CSV 比正文多 NodeDDPanel 路径是既有差异，本题不顺带修旧矩阵 |
| N02-F19 | input/output/responsibility/state_contract/debug_event/test/paths/active_owned_paths/active_worker_task 明确 command/stdin/身份/Task/原 wire；calls 保 N11-F09、caller 保 N02-F03 |
| N11-F09 | name/input/output/responsibility/state_contract/debug_event/test/paths/active_owned_paths/active_worker_task 明确 ctx/command/stdin、实际 root/分流/exit/unknown；真实实现后按 SUP 已决处置移除本题 N12-F01 planned calls |
| N02-F03 / N01-F03 | input/output/state_contract/paths/active_worker_task 对应原 dispatcher 与 RunAgent 注册；不改通用 framing、原 runtime owner/配置或其他 command 行为 |
| C05-F04 / C05-F05 | called_by_or_actor + active_worker_task：F04 加 C25-F10，F05 移除原 planned C25-F10；两现 provider 代码不改 |
| C01-F07 / C01-F34 / C06-F01/F04/F05 | called_by_or_actor/active_worker_task 增实际 C25-F10 caller；原 repo/Task/Feedback 输入输出保持 |
| C01-F58 | SUP4160精确补充：called_by_or_actor保既有caller并追加C25-F10、active_worker_task追加本题Task；对应Caller/actor正文同步。原Input/Output/责任/owner/points/provider不改，不记成C04-F08公开GetCredential |
| C01-F29 | SUP4181精确补充：called_by_or_actor及active_worker_task保原全部内容并追加C25-F10/本题Task；正文Caller / actor和现有Worker task行原位同步。其余列/输入输出/责任/State/Paths/owner/points/provider保持原值，实际直接调用为persist UpdatePayload及RecoverInterrupted UpdateStatus |
| C06-F03 | calls/active_worker_task 加真实新 kind handler C25-F10；不增加第二 Dispatcher |
| N12-F01 | 真实实现后按上述 SUP 来源仅移除 N11-F09 的 called_by_or_actor/对应 edge；保独立未交能力及 PM09职责/输出/provider/owner，其他 caller 不动 |

调用边范围与上表一致：保 C02-F01→C25-F10、N02-F03→N02-F19→N11-F09；C25-F10→C05-F05 换为 F04，追加真实 Node.Get/Task创建/反馈/旧Task查询与 C06-F03→C25-F10；SUP4160另授C25-F10→C01-F58当前凭据只读账号边，既有C01-F58 caller保留；SUP4181另授实际C25-F10→C01-F29持久结果/中断分类边，保永久及active PM13→PM00和既有caller。N11-F09→N12-F01 按上述 SUP 已决来源在真实实现后仅一致移除该 planned 关系，保 PM09 独立未交及其他边；正常证明/验收仍按未完成记录，实际不存在的候选边不为凑表添加。C02-F01 input/output 的 Markdown `\\|` 与 CSV 的 `|` 已核为转义差异，不当业务冲突。无新 Function ID、ownership points 或 owner 迁移。

## 单一 W 完整交付和 PM 不同输入亲验安排

由当前唯一PM委任 **一个完整W** 交两模板、真实全链和必要正常材料，不把renderer、Node接线、前端或normal拆成互等的研究任务。W只写上述36文件和自有本题local，通过安全交付说明与tools README回事实，17文档由PM整合。W使用自己的新公开 `Juniper-2250-W` fixture/账号/secret，PM使用独立 `Cedar-2250-PM`；完整值、URL/准确unit/lines/公开显示bytes/逐流结果/退出/次数/状态保全在各自首次运行前独立封存。PM的Cedar input/expected已于2026-11-15T09:06:09Z封存，run_count=0，具体值不交W；W的Juniper自行预封。PM不读W的author/oracle/seals/private DB-key/config/截图，W不得读PM对应私料；安全报告/代码/公开可运行入口用于判定可验，不替代PM自己的expected。

最小完整正常安排：
1. 各自新 normal build、fresh非空 DB/key、新 Controller PID/browser；真实生产 `/usr/local/bin/xnode`、`/usr/local/bin/xnode-agent` 在本题VM23与现auth/trust/标准AgentConfig正常启动。W/PM证据分根，不改旧根。提供准确journal fixture unit和真受信HTTPS Basic-auth receiver；预先独立准备输入及完整公共显示、真实输出/退出、请求次数和独立状态预期。
2. 正常嵌入 SPA 选择模板/Node/参数，核完整公开最终 shell/stdin/影响且 DOM 不含 password；preview 与 Cancel 零 run/Task/SSH/fixture 请求。参数/Node/source 换代使确认失效，Confirm 只一次202/原 Task/真实 Node消费。
3. journal 使用已知独立日志条数/内容；HTTPS 正确新参数实际200且故意含 transformed dummy正文仍不输出。错误认证实际401与 curl exit0分列；一个拒绝连接 case 真实 curl非0/000和固定安全stderr，不能用 fake退出。参数错误/missing key零执行。原 TaskLog/SQL=GET=SSE=DOM 对本题结果完整对应。
4. 一个真实在途 held HTTPS 请求做有界断连/Controller退出，保实际收到结果或 unknown；另一个同 kind queued Task 用原 Dispatcher排队并在旧进程退出后不执行。收据记录 running/queued前态、Node实际请求次数/进程退出和新Controller分类，不造unknown。关浏览器不视作后台取消，未知不重试。
5. 同 DB/key新Controller/PID与每次新browser从原Tasks回看terminal/unknown/原已提交日志，fixture次数保持。完整原非空独立 schema/rows/BLOB前后比较保护Draft/Binding/A-B/history/credentials/host trust/identity；只看本新增链必要保全，不扩旧业务操作矩阵。新Task公开投影/日志/新库实际持久结果核secret原值及其JSON/config/Base64变体不泄漏，不借扫描代替消费/输出证明。
6. 首失败、expected、input、run根、失败输出、build/环境/SQL和清理原件保留；不修改expected凑绿、不自动第二修正run。停止本runController/browser/fixture/匹配Node子进程，逐项恢复获准fixture/CA变更并交writer收据。真实provider故障以原反证交PM，由PM作有限修正/复验决定；资源/业务/owner扩大交SUP。

提供者/权限：代码/材料及首份正常生产链结果由唯一完整W，VM23 writer由PM按末段fresh核后授实际W；PM保持单writer管理和必要交回核查。独立终验由本人不同输入在后续明确区间真正执行。本段止于首完整W结果高层checkpoint，不提前PM产品验收；W完成不是PM终验，PM终验不是SUP完整能力accept。

## 首区间恢复自查与实际 checkpoint（历史保全）

以下是前任首区间当时的来源、续任依据和已决交清记录。当前唯一actual、本任区间和实施/资源权限取本文件前段及末段，不把历史首段限制或旧actual冒当前状态；原证据和失败根保持原址。

首个业务动作前已核创建者原 scope/end_condition/review_triggers，与用户本任区间一致；不重建 Role/request。原创建入口仍为上级 `sup4142-closeout/pm2250-request.json` 与 `pm2250-result.json`。本人实际 thread `01a1de27-ab6f-7321-935b-03e1d3678749`，直属实际 SUP `01a1dde8-f89b-7402-8eba-fb03b5975d61`；初始完整 inbox/outbox/instructions 为空，capi自有 UID/HOME/CODEX_HOME、assigned HEAD/branch、gpt-6.1-sol/max、approval never/full 已 fresh 核，版本收据见 preflight。

本次触发为上下文恢复及首接口返回后完成冻结。区间和owner未变，复用原授权，只续到三PM文档提交/push、#2250/#1076本题更新及直属checkpoint：
- 连续性收益：刚核的 curl私有stdin/公开投影、原明文Task与Node unary wire直接决定这份完整合同；当前完成事实/差异/候选路径一并交清可避免交接拆断首证据与接线判断。
- 上下文可靠：仍只三PM文档/自有local写入；首执行已封且仅一次；产品/Node/UI/SQLite normal未证，当时 N12跨owner待SUP明确，无Worker或远端writer；未混入旧accepted/private材料。
- 失效点：本checkpoint交回即结束此续任依据。下一段实施、W或normal必须取得直属SUP明确有限区间；新业务/权限/owner冲突、重要首失败、材料明显增长或理解漂移提前转直属链反思，不用目标未完无限延长。

checkpoint 附本 Task、精确提交/Issue和安全短证据 `checkpoint.md`；完整目标仍未完成，报告用 checkpoint，**不 report delivered**。直属SUP已高层核两个模板、完整W/PM不同输入安排及首局部接口，并作上述 N12 决定；未产品accept、未授下一实施区间。稳定SUP选择同Role唯一自动继任，换绑后的稳定parent负责明确同能力下一有限区间或原任务PM接续；不读取上级私turn、不自行联系W/accepted链。普通 receipt/handle 不作为扩段许可。

实际首结果已于 2026-11-15 发 `checkpoint 4145` 给直属稳定 SUP；完整冻结 `4381c444083012009e71ab4261a78071d21c6fb7` 和仅加回执的 `7a453c918c41e56edeae73c182659b0628db030c` 已 push，#2250/#1076 本题已更新。原通知 queued 收据在本树 `.local/command-templates/interval-01-20261115/checkpoint-report.json`，原 queue/版本在同根 `checkpoint-verification.json`。后续指令 `sup4145-n12-decision-and-same-role-succession` 明确上述高层核/N12决定/SUP唯一继任；决定取得版本见同根 `sup4145-decision-acquisition.json`，不将高层核当产品accept。

**到界自查与已执行接续：** 首合同/唯一局部接口已全封，无在途产品执行/验证、子链或远端writer要本turn延续；原续任收益止于首checkpoint。下一 Node provider、完整W实现接线/材料与正常资源区间尚未开始，不会拆断当前执行链。完整冻结和已决来源已可直接交同Role fresh PM，不能仅因目标未完或能复述事实而扩段；本PM选择唯一同任务自动接续，已向稳定parent登记 `decision 4148`。原Role `PM13-2250`、#2250/1076、assigned/branch及完整目标均保留，不重建能力或自建第二PM。登记原result为本树 `.local/command-templates/interval-01-20261115/handoff-request-result.json`；证据为同根 `decision-closeout.md`，继任 actual/result 仍由parent创建并提供，不猜或重复创建。当前只完成已决三文档/Issue/回执和交清；下一供者是换绑后的稳定SUP，恢复动作是原创建权安排唯一PM及同能力下一有限区间/精确路径/资源/单写者。接续者按本Task公开冻结和安全短证据复用首结果，不继承旧author/oracle/DB-WAL-key-config/截图例外、不重复首probe；新亲验使用自己的新公开input/独立expected。普通进展不撤销该交接登记，未换绑前无产品/W/normal/远端动作。

## 当前允许路径、单写者及资源恢复

首轮同任务接续历史对象位于 `/work/xui/.local/supervisor-independent-capability-20261106/manual-resume-20261115/sup4145-closeout/pm2250-successor-request.json` / `pm2250-successor-result.json`，初始 `sup4142-closeout/pm2250-request.json` / `pm2250-result.json` 不覆盖。旧PM `01a1de27-ab6f-7321-935b-03e1d3678749` 安全交回包为原树 `.local/command-templates/interval-01-20261115/execution-handover.md`。fresh核其原生cwd已恢复assigned、最新turn `01a1de68-ca33-7743-904a-ff7cd4eae3ba` completed/error=null、完整queue为空且无在途/远端writer后，沿同一result finish-handoff，2026-11-15T09:10:58Z真实绑定当时PM1de66、前任archive complete。候选未代前任release或修其runtime；当时第二段安全receipt在 assigned `.local/command-templates/interval-02-20261115/`。 当前唯一PM04、同W和安全权限只取上方current及原resource。

53个path以原Task上述三表和SUP `successor-paths-fresh.json` 冻结：W单一detached工作树独占31产品/测试+5材料及自有本题local；PM单写17文档和自有 `.local/command-templates`、#2250/#1076本题段，仅原一条产品集成分支。原Task/PM13 README/REFERENCE_NOTES由PM写，W只返回安全事实。共享current/catalog仅实际实现可证的本题单元，无go.mod/go.sum/迁移/共享SSH/原F11业务或未批准业务删除权；accepted YAML/#2232/#2235/#2041保持原已验边界，旧PM/W不重启。

原VM23当前 `10.1.2.6` 的资源管理owner为PM13-2250（历史地址10.1.2.23保留于旧原件）；SUP已核当前原canonical进程及无并行产品owner，PM在本题resource receipt登记实际W thread和远端窗口，才转唯一Role writer。W先代码/材料准备，normal前由其fresh核并实施下述全过程；PM不先停服占住资源，不另派准备专项，不以普通回执加审批。W/PM不并发远端写，W交付必须给两步实际恢复及writer交回，不能从delivered推断已返还。VM22/NAS/已到期服务器不动。

只用独立 `/opt/xui-pm13-2250-normal/` 下新根：本段W `/opt/xui-pm13-2250-normal/w-normal-04-juniper`，原01/02/03根及失败原址保全不重放，03未由第七访问不冒全局不存在；后续PM独验 `/opt/xui-pm13-2250-normal/pm-normal-01-cedar`，使用前核根不存在。Controller/browser在各自本机新根运行，W local Controller端口33551、VM23 HTTPS fixture端口32551/拒绝连接端口32550；PM相应33552/32552/32553。使用前fresh核端口空闲，实际冲突留证交PM，不盲覆盖或改变已有seal。

journal仅准确新fixture unit `xui-pm13-2250-w-journal.service` / `xui-pm13-2250-pm-journal.service`；CA仅 `/usr/local/share/ca-certificates/xui-pm13-2250-w.crt` / `xui-pm13-2250-pm.crt` 及官方trust工具关联更新。HTTPS用正常受信TLS，禁止-k；fixture、CA、units原有同名对象先核，存在即明确owner/差异，不能覆盖。

保管路径范围仍取 `/work/xui/.local/supervisor-independent-capability-20261106/sup4116-review/vm23-return-fresh.json` 原已授9组：标准CLI/Agent、`/etc/xui`、`/var/lib/xui`、`/opt/xui/cores/xray`、原 `xray.service`/`xnode-agent.service` 两unit及其启用链接，另有必要 `/run/xui`端点及上述新根/2journal/2CA。11月8日21对象/旧boot/旧DB hash/旧inactive只是历史收据，当前恢复目标由4153纠正。原Core binary只读复用，SSH可达/认证/host keys保持，不改用户SSH key、不重装机器；原数据仅保管/恢复，不作W/PM oracle，不公开原credentials/config内容。

当前一致保全与恢复完整结果边界：
1. 实际唯一W进入normal窗口前fresh确认同机器、当前boot、原标准binary/config/unit身份、两服务启用/活动状态、SSH、新根/端口；记录真实前态，当前两原服务为enabled/active，结束恢复原当前安装与enabled/active。PID可为恢复后新PID，不恢复旧PID/boot。出现新owner/原安装身份冲突或窗口内boot改变，保现状交PM/SUP，不盲重放。
2. 允许按标准systemd正常停止原Agent及Core，保持enabled和SSH；确认原进程与DB写入已退出，取得一致停服保存点，再完整保存当时canonical及 `/var/lib/xui` DB文件集合/成员/identity/metadata/hash后可逆暂切。用同文件系统保留/回置等现工具最短方法避免改原内容/metadata，不另造保管平台；live DB逐文件hash/copy不能叫一致备份。
3. 正常关库可能自行checkpoint或移除sidecar；停服后集合为本次原数据一致保存点，仍有DB/WAL/SHM则一起保全。不手工删除sidecar/清表/归零历史/凑21，不恢复11月8日旧DB或用旧hash覆盖当前累计状态。本题使用fresh独立Node/DB及Juniper/Cedar新根，不从原DB/config派生产品oracle。
4. 完整normal按上述六步真实链执行，所有首失败/input/expected/源码/结果保持。停止本题实际Controller/browser/fixture/Node匹配进程，fixture/CA在原范围恢复，原保护对象及本题新对象/成功失败留指定根；恢复失败保现状与原保护对象，交确切剩余owner/动作，不自动复跑。
5. 归还分两项事实：原Agent/Core仍停止时，回置本次原canonical与完整DB集合，逐项比第2步静止保存点的原identity/config/启用链接/内容及已记录metadata；通过后正常启动原两服务，核标准原binary/config/Node身份、enabled/active、新PID、Agent UDS和SSH可达。原Agent合法运行可再改DB/WAL/SHM，不要求active期间DB bytes静止，不因此回滚停服副本；收据分别证明静止数据回置与运行状态恢复，不冒本题Core业务功能验收。

认证只沿capi当前已有受限资源入口使用，不复制认证进Git/GitHub/报告，不继承旧Role私料例外。所有旧树refs/cache/成功失败/normal根/private seals原址保全，不读旧author/oracle/DB-WAL-key-config/截图、不恢复quota。每条Git关闭gc.auto/maintenance.auto；无prune/clean/gc/删ref或目录。首失败/input/expected/源码/结果/run根保留，不改变sealed expected、不自动第二修正run；普通技术按真实源/Reference自主择优，重要反证/资源业务owner扩大沿直属SUP作有限决定。
