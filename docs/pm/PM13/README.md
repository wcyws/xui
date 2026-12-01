# PM13 — System Operations

- 建议波次：Wave 4
- 范围规模：30 个 Function ID / 90 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 当前能力：参数化受控命令模板 #2250

### 当前控制与有限区间

在线 System 试用使用产品 `40311863`，制包入口为 `91c3d075`，独立六例入口为 `f31f220e`。当前分支把模板装配到主线的 Controller、路由和 System 页面；产品 `57eddd99` 在 xnode-3 经 W 与 PM 不同输入完成 System 到原 Task 的正常验证及同库重开，原服务和 SSH 已还场。原机历史保管及产品收口见[当前 #2250](https://github.com/wcyws/xui/issues/2250)。[正式行为与分场证据](workers/command-templates.md#当前产品集成与验收边界)。以下为早期现场记录。

稳定 `SUPERVISOR` 管理 `PM13-2250`。PM 负责集成、独立终验及 VM23 资源管理，直属 `W13-command-templates-2251` 持唯一写权。实际绑定查 role-mailbox，逐字段保管核回见 4968、4969。原分支已发布产品提交 `b039348c`，包含 System 的服务日志模板、HTTPS 状态模板及五项运行材料。本地 HTTPS 预览后取消，模板 run 和新增 Task 均为 0。另一次本地日志模板确认创建一条任务，SSH 连接被拒；同库同密钥重启后可从历史页找回同一失败结果和四条日志，模板未重放（回执 4983）。VM22 现场的标准 `xnode v0.1.6` 不识别模板所需的 `system` 子命令，后续维护时段在标准路径验证了产品 CLI 已支持该命令，但在役 Agent 的构建提交 `ccb31c88` 缺少对应接口。更换 Agent 会进入可能停止 Xray 并替换活动配置的启动流程，PM 在切换前停止，恢复原 CLI、核回服务并交还 VM22。该维护时段没有创建 Task。随后 PM 在 VM22 内的独立 Debian 来宾完成首次真实日志验证。一次网页确认创建一条 Task，历史页显示自建服务的两行预期输出、完整标志和远端退出码 0。脚本预期状态名与页面实际值不同，首结果已保留。来宾已关机，外层服务核回，写权已归还。部署依据见[正式 Task 当前段](workers/command-templates.md)。W 与 PM 各自的真实 Node 六步及产品终验合并仍待完成。

决定 4975 关闭本地核查段。VM23 两条 trust link 最终位置未知，恢复执行门、写门及 `writer_returned` 均为 false，两步归还仍待完成。取得独立、获准且原保护可采信的现场归属或正式维护交回证据，或用户明确变更具体恢复条件后，由原 PM 核实，交稳定 SUPERVISOR 决定后续动作。[当前产品集成与验收边界](workers/command-templates.md#当前产品集成与验收边界)

### 历次控制与核验记录

决定4729已沿原result实际换绑。直属稳定SUP actual01a1f794-a58b-70a1-a0fc-4da6a1fe6c2b，PM13-2250 actual01a1f7c8-9cbd-7aa1-966b-2580557b73e9，原assigned/branch，capi、gpt-6.2-astra/medium、never/full。前任1e992自然completed/error=null、队列空，原ID归档complete。原resource只窄转owner_thread，完整核回86273/SHA50dd1c4ed4689e5b8b9d4051c74052b453674cc381f6318706d8e0bcda214034；W1e998仍唯一writer、既有Sol/high，detached9530e3e2，产品冻结474ad2d8。接管报告4731、原W核回4732及保管事项4733已落实。#2255原两级取得已结清。前任交接包P/pm4730-PM-handoff.md与6e4340e5版本保留。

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




唯一 integrating `PM13-2250` 直属稳定 `SUPERVISOR`，继续负责正常 System 明确模板/参数/Node→公开最终命令与影响确认→单次 Task→真实 Node 输出/退出或 unknown→同 DB/key 重开不重放的完整产品能力。 [完整首合同](workers/command-templates.md) 采用 `journal-unit` 和 `https-basic-status` 两项固定模板，明确全部参数、secret仅私有stdin、三API和原Task/CLI/UDS接线；#2235/#2041按已验版本复用。

前任首接口用事前独立封存的新公开literal完成唯一一次真实 renderer→stdin→本地shell/curl消费，13检查true、一次请求、200/exit0；原TaskLog拒绝新source、system.command provider仍缺。稳定SUP已高层核checkpoint4145，并批准原中心Task/TaskLog持久闭环，N11-F09→N12-F01 planned edge不作本题前置，PM09能力保独立未交。 [实际来源/取舍](REFERENCE_NOTES.md#2250-参数化受控命令模板的实际来源与取舍) · [首证据与边界](workers/command-templates.md#首次实际接口结果和来源)。首证据和失败保原址，不重跑、不把局部PASS当delivered。

assigned `/work/xui/.worktrees/pm13-command-templates-2250`，唯一分支 `codex/pm13-command-templates-2250` 与完整2250/2251/1076保持。当时PM04 actual `01a1e2e7-2a19-7010-bdcf-f534796e2ce8`（SUP选择Astra/medium、capi/never-full），已沿checkpoint-4287唯一result实际finish-handoff；旧PM1e29f对应turn真实release后自然completed/error=null/fullqueue0，正确旧ID archive.complete独立成立。直属稳定SUP actual `01a1e21f-0b31-7d73-9833-6ded53a669bb`明确本任只管理同W一次剩余安全归还：最晚entry07:15UTC、安全07:25、PM高层07:35，remote180s/channel240s不变；该窗口已在一次实际trust冲突到界，历史预算不授第二链。已审最小owner/Task/执行ID/预算适配和原完整guard实际结果取下段；无产品诊断/修正/normal/独验acceptmerge。

历史 [仅安全有限区间](workers/command-templates.md#当前仅安全有限区间normal04-owner核与必要归还) 已到PM04首实际trust冲突：同W06:11:55–06:11:56Z一次remaining/1.068461s/exit1，16明确允许非私原件SHA/bytes及原stdout/stderr/源次序经PM核。完整point/moved4-unmoved5/保护件/CA-runtime guards过；实际Agentinactive0/Corefailed0、两enabled、无unit残余及DBFD已记录，不回填旧04:57未知。已静止未重放标准stop，fixture owner条件/无listener通过；W报告TERM、原stdout未导出该条件分支。journal unit与CA已移存ROOT/new-objects，officialtrust更新成功返回后trust member set changed，具体top/增删项未导出、不猜因果。actualmoved4回位/runtime/static/start/新PID/UDS/newstrictSSH及最终remote全owned0未执行，四原件/测试canonicalDB/失败均保留；本地父子已退出、SSHfinallyclosed和Wnativecompleted/errornull/fullqueue0不冒完整安全归还。原resource owner1e2e7/soleW1df4f/returnedfalse，attempts1、追加execution/write已关闭。SUP4299唯一trust只读06:41:59–06:42:00Z/0.503604s/exit0已由PM按14明确非私入口和完整raw核：certs298→300新增ce30036d.0→本题pem→CA两链/removed0，根mtime与bundleinode/mtime变；localCA1→1仅根mtime、CA目标非当前成员。未读证书内容或证bundle字节相同，三已有owned日志0added0removed、数字officialexit未保存；identity/root/保存点guard过。只读attempt1入口关闭/恢复attempt1writefalse/returnedfalse，父子与本次SSH关闭不冒原remoteowned全归。SUP4313本地依据已按31明确非私入口独审并checkpoint4321：原trust-before仅字段/hash，CANON/tar/MOVED不含trust/bundle独立实体；inode3414现址无据不冒全局消失。原trust comparer为成员+mode/uid/gid/sha/target/xattrs不含inode/mtime，canonical仍全字段相同。两链接仅有安装相关性，排他归属/VM工具机制/当前bundle字节未证，不足发写链亦未证整体不可归还；SUP4321一次bundle/tool只读07:37:39/0.507683s exit0已按19明确非私入口/raw与实际工具全文独核：唯一regular bundle222073bytes/SHA947cc541等原，旧成员声明字段等，完整集合仍多两link。工具2cb06c85当前源码0/0跳过孤链清理却可独立mv bundle，与install1/0和return0/0相容，不冒历史创建事件；新batch1入口关闭。PM04已独核4404首root2061771/start9303339既有依据：15项明确非私manifest及06ae四Git对象一致，四节点实来源不含目标；同UID/GID/caps、PPid10与ns权限规则不证归属，PR_GET_DUMPABLE仅调用者自身。缺准确创建/代际/原host-namespace/职责退出的既有记录提供者，由稳定SUP1e46b接续裁决；不猜foreign或排他根因。完整owned/33551仍未证，原producer直接退出与条件式孤儿判据不代全覆盖。未制作执行固定观察，新观察0，四旧本地各1闭、scene0两门false/returnedfalse，同W保管root04。本段首高层已到界，仅闭合当前文档与原请求，不新probe/scan/修源实跑/SSHVM/归还窗/产品。入口PM interval20/PM-root-attribution-basis-checkpoint.md、PM-independent-root-basis-check.json及result-access-check.json；W4401/4402已返，4403原turn completed/errornull/idle为普通结束。历史本段授权：SUP4393继任actual1e46b已真实接管，明确同PM/同W仅形成root2061771/start9303339来源/权限及全部本地owned含后代孤儿exe-only/33551/代际退出依据。复用双读者完整源/现有启动句柄与平台规则，不按同UID-GID-cap或PPid10猜foreign/排他根因；已有非私材料足够直接高层。确需新信息时先PM全文审最小源/准确allowdeny/用途输出预算，最多一次固定原对象及读取者自身必要身份/namespace观察；仅已有准确创建记录支持才纳入最小直接关系，不追父链/新PID、不重复已知同条件exe EACCES。新固定批0门false，旧visibility1/complete1/localvalidation1/ancestry1均闭、scene0两门false/returnedfalse；不完整scan/修源实跑/策略变更/SSHVM/恢复或产品。首有据完整高层或不可消解来源权限owner预算冲突交稳定SUP；入口PM interval20/work-interval.json。 历史首可见性结果：SUP4381新visibility唯一12:39:07实际1/exit1，PM按20非私原件独核checkpoint4393：capi rq-2421807-1读取2061746/start9303328当前snapshot成功，request/queued/rootaccepted各1，源实收绑定成立但不倒推旧exe/归属。首r-2421807-331 root readlink /proc/2061771/exe errno13；前start9303339/PPid10/四UID-GID0/CapEff-Prm a82435fb与helper采样相同、有效ptracefalse，目标namespace/dumpable/LSM未证不排他归因。初始32仅分类10(root9/capi1)，完整owned/33551false；667原行/root331对330成功1error/caller79对全成功，六目录标签与真实open路径不符原样记录，整理首AssertionError非新验证失败，root错误路径不受影响。本次root协议+sudo/entry父reap退出，无timeout/held未知，root数值exit1仍源谓词推定。新visibility1已闭/旧三1闭/scene0两门false/returnedfalse，无SSHVM；首权限覆盖界交稳定SUP决定，不自动第二scan/修源或现场。入口PM interval19/PM-visibility-first-result-checkpoint.md。 历史本段授权：SUP4381继任actual1e432已真实接管，明确同PM/同W本地归属与可见性有限段：沿已实现完整source-bound/owned33551源、PID2061746历史errno13及平台proc访问规则，核实际读取身份与目标身份影响，自主最小适配capi/必要helper安排；单一UID或EACCES不能证明所有合规读取失败/排他根因。保持未知/exe-only/后代孤儿/代际退出及完整责任，PM全文审新源/allowdeny/调用和退出预算，有区别于4381的依据后最多一次新本地完整验证；源层不可消解冲突直接交回，不重复已知同条件必败路线。新visibility验证0门false，旧complete1/localvalidation1/ancestry1闭，scene0两门false/returnedfalse，无SSHVM/现场窗/产品；不改系统策略或读private，首实际结果或权限/owner/完整性/退出冲突交稳定SUP决定接续。入口PM interval19/work-interval.json。 历史首实际结果：SUP4374唯一完整本地验证11:33:22实际1/exit1，PM按19非私原件独核checkpoint4381：direct2313583/start10329392→root2313584/start10329393及实收reader/meta来源绑定通过，首r-2313584-314 readlink /proc/2061746/exe errno13；前PID2061746/start9303328/PPid1/四UID1002，失败后未复读，exe/owned归属/排他原因未证。初始39仅分类9，coverage/owned_observed/33551_observed false，空数组非clear。root同进程final+sudo wait/reap1、entry2313575由parent2313574 reap1；root具体exit1为固定源谓词推定非独立waitpid，外launcher0仅收据，无timeout/held未知或额外PIDprobe。新provenance1入口关闭、旧validation1/ancestry1闭、scene0两门false/returnedfalse，无SSHVM。源完整已实现，本界真实权限/覆盖缺口交稳定SUP决定；不自动第二scan/诊断/改源实跑或现场窗。入口PM interval18/PM-complete-local-first-result-checkpoint.md。 历史本段授权：SUP4374明确同PM/同W有界补齐准确spawn来源、完整reader/classifier、33551和正常/失败/超时退出的一条本地入口，修正已证明自身节点在读取exe前按当次来源/代际排除；未知、exe-only、后代/退出不可判定不冒foreign或fullowned。普通函数/接线在本段完成，PM全文核新源/allowdeny/真实capi与最小helper/预算后最多一次实际本地验证，不要求预证所有未知PID可读；首原权限内不可消解源/owner/完整性/退出预算冲突或首实际结果交稳定SUP。新验证仍0，旧validation1/ancestry1闭、现场chain0/两门false/returnedfalse，无SSHVM/恢复或产品动作，不改系统策略/私料范围。原源失败保全，31+5冻结474ad/17PM单写；入口PM interval18/work-interval.json。 历史首源结果：SUP4364来源准备首结果已PM按13非私入口独核checkpoint4374：仅直接Popen绑定reference6c7dc29d定义/compile，无完整reader/caller/entry，验证0。PM核f6行90–102先读exe再检查exclusions，单修祖先绑定仍会scan触及已知sudo exe拒绝；须有据使用来源排除且不漏未知对象。历史PID/argv/UID子集尚未覆盖exe-only/后代未知与33551，不将原全读实现当合同，也不冒全局不可行；完整责任/退出预算方案未备。新provenance0门false、无sudo-proc/SSHVM，旧validation1/ancestry1闭/场景chain0两门false/returnedfalse。首源覆盖缺项交稳定SUP决定，不运行reference或未备路线、不自动改源验证；入口PM interval17/PM-provenance-source-coverage-checkpoint.md。SUP4364继任actual1e3dc已真实接管，sup4364-takeover-provenance-full-owned-once明确同PM/同W下一有限段为最小启动来源绑定与完整本地owned33551方法准备，PM全文源/许可/覆盖与退出预算判断成立后最多一次必要本地验证。准确启动路径/直接子句柄PID代际可作为来源证据，不可读不能冒非本题或已退出，不一概跳过/部分遍历冒fullowned；必要非本题argv匹配仅内存，不读env/HOME/auth/config/DB/private。不sudo整wrapper、不改capabilities/ptrace/proc或系统策略、不制造进程；源层已知方法不可行直接交缺项不重复必败验证。首完整本地权限来源高层或首源/权限/owner/覆盖/退出预算冲突交稳定SUP，不第二验证/诊断/改源重跑或现场窗。旧validation1/ancestry1闭，新增验证0、现场chain0两门false/returnedfalse，原源失败/root04同W保管，原两比较/已决两link保全保持。SUP4355唯一祖先定位10:07:16 entry0.071162s/exit1，PM按19非私原件/85行raw独核checkpoint4363：39组配对、38成功后h-2183362-39 readlink /proc/2183361/exe errno13；此前stat/status成功、start9812768/PPid2183353/UID[1002,0,0,0]但exe身份未证。自身helper UID0/CapEff a82435fb/ptrace有效位false仅事实，不排他归因，不倒填旧4355 failed syscall。主capi保持、sudo返回1/helper原失败退出、entry父reap1/外launcher0分开；新诊断1门关闭，旧validation1/场景chain0两门false/returnedfalse，不fullowned33551/SSHVM。祖先exe用于准确sudo排除；父子代际可作关联但还缺准确spawn子进程来源绑定，当前不跳过不可读PID/实施修法。首边界交稳定SUP再定有限安排或同Role接续；入口PM interval16/PM-ancestry-first-result-checkpoint.md。SUP4355（sup4355-local-ancestry-syscall-once）据首roothelper祖先guard errno13但直接failed syscall未录，明确同PM/同W下一有限段仅原源定向核后一次祖先guard本地只读定位。主capi不变，必要hash-pinned helper只取自身UID/有效能力安全投影及准确祖先链，每调用前记PID代际/路径类别/操作ID，后记success或errno；首失败结束，不进全PID扫描/owned33551、不SSHVM/归还wrapper/产品，不改capabilities/ptrace/proc或系统策略、不输出argv/env/私料。新诊断单独计数0，旧localvalidation1已闭、恢复链0/现场门false/returnedfalse；interval15过时actual_validation_count已纠正为1并保前态。PM先核新源/许可/退出及有限预算再发同W一次定位，首直接调用/身份权限/必要性高层或更早冲突交稳定SUP，不自动第二定位/修源实跑或现场窗。SUP4342本地唯一验证09:38:29实际exit1，PM按15明确非私原件/raw独核并checkpoint4355：主capi1002未变，sudo1/helper UID0及PID2140674-start9640114真实开始结束，祖先guard首PermissionError13；last PID2140673/readstatus仅最后上下文，直接failed syscall未录，不猜status/exe或权限原因。enumerated0/coveragefalse，owned/33551均未观察，空默认数组非clear；helper原失败退出+sudo返回1，child2140665由2140664 wait/reap，外launcher exit0按W工具回执，无额外PIDprobe。local validation实记1且门关闭，现场归还chain0/两门false/returnedfalse，原源/原件保持。首真实权限冲突到界，原180/240/265设计未获完整扫描耗时证据，下一有限段交稳定SUP裁决，不自动探针/修源/第二验证或现场窗。入口PM interval15/PM-local-owned-first-result-checkpoint.md。SUP4342继任actual1e393已实际接管，sup4342-takeover-local-owned-permission-once明确下一段仅同PM/同W本地owned证据权限最小修正准备及PM先核后一次必要本地验证。不得sudo整条wrapper/迁移主capi身份，不忽略不可读PID冒完整owned；仅必要特权helper读取本题归属所需进程身份，内容匹配仅内存、不公开保存非本题argv/env/私料。覆盖原owned责任，区分竞态退出与不可判定，首权限/owner/完整性冲突交回不第二验证。原bf2ddf/8441/4dc/control及失败保全；31+5冻结474ad、17PM单写，source/allowdeny/调用链/真实用户和输出失败路径先核，再同W实际最小验证，不运行产品/fixture/SSH/VM或归还wrapper、不制造测试进程。首权限/覆盖/本地退出高层后由稳定SUP再定现场有限段；当前无新现场窗口，新归还链0/两门false/returnedfalse，同W持续保管。SUP4339原09:00决定明确not_sent，旧PM turn1e375实际quota403 failed不冒自然完成或现场失败；sup4339-unsent-control-resume-original-pm沿已active原链给唯一09:20entry/09:30安全/09:40高层，仅补最后control和最多首次执行。PM最后核原bf2ddf wrapper发现全/proc读取exe在本题root匹配之前、任何PermissionError直接终止；本地capi UID1002只读/proc/1/exe实errno13，当前源因此不能过SSH前owned检查。首源冲突已checkpoint4342，未改/调用源、未发执行令/开门、新链0/authSSHVM0/returnedfalse；本段到界交稳定SUP，不自行忽略权限错误/补源再跑/延窗。原比较/对象/单W保管不变，入口PM interval14/PM-final-control-source-conflict.md。本段首结果为进入前预算冲突（PM checkpoint4339）：同W08:19:32Z备妥21明确非私入口的新源包、08:20:27Z回执；PM已核入口SHA/bytes及完整wrapper/remote/helper/预算，08:28:58Z余62秒，最后control一致性/批准和传递入口无可靠余量，08:29:35Z交SUP。执行令未发、执行及写门始终false、新链attempt0/authSSHVM0；不冒已完成最终source approval，不自动延窗。原prepare turn completed/error=null/idle不冒现场或模型故障。两link/四原件/runtime及全部归还后证明未新增，returnedfalse和唯一W保管持续；本任到首预算冲突边界，稳定SUP处理turn决定下一有限段或同Role接续。原件入口PM interval14/PM-before-entry-budget-checkpoint.md。SUP4330已明确一次精确两link本体保全到固定new-objects/trust-links-return-01并接原未完归还；先PM全文核新源/许可/180-240容量，再真实完整guard/两link逐项对应/原trust全比较，过后四原件-runtime静止全字段及active-newPID/UDS/newstrictSSH/fullowned。新08:30entry/08:40安全/08:50高层，未进计数0，首冲突实录关闭不再链；旧三计数不改，当前returnedfalse，不重放已做stop/journalCA/update-ca，不扩产品。原件/runtime/static/active/UDS/newstrictSSH仍未归，readonly1入口false/restore1writefalse/returnedfalse保持。原03:57即时unknown、04:32只读观察、04:57onlystop失败及05:35localcutoff remaining0各保时点，完整产品未验；31+5冻结474ad、17文档PM单写，原9组/root04/run/端点/WjournalCA与公私边界不变。

第八首normal04重要反证4252已到界：源474ad完整prepare595.824888s/六binary/完整182333649-byte Chromium ZIP及同exe141实启exit0由获准公开原件支持；normal04仅一次36.789618s/exit1，首Cancel select存在而选项超时，未到完整六case。finally首Core inactive guard挡住后续回置，03:57即时state/PID未打印；后续04:32owner只读不能回填早先失败。首必要归还在only-stop后的断言失败，remaining又在本地入口cutoff而无新增VM动作，DB holder/fixture退出及两步/远端owned0未证，WTask0报告不冒PM SQL独验。旧第五静止/active与全部失败保存点各属原根，不能替本次安全；完整2250/2251目标未验未accept，产品修正/再normal/PM独验/merge仍关闭。

历史 [第七有限区间（已到界）](workers/command-templates.md#第七有限区间已到界首源级反证与写权交清) 已在W4242首次源级反证到界：W4241全文取得93ee1c09 Task427/current/92表/53顺序，三全球纯文档89f仅3path在原detached真实集成b078555e，blob与PM/main相同、产品/材料仍ad7。PM独立核12非私料hash、完整seed单元及runner实际消费次序：31测试内TestCommandTemplateProductionSeed第114行必须host.23，当前真.6会被拒，prepare只编译、normal暂切部署后才调用；未运行该失败。一行.literal .23→.6保全部校验的proposal未应用，七段五材料许可不允许自行扩到此31测试文件。新预封/build/prepare/normal/Task/VM认证SSH观察变更均0，未创建新localrun根、无本次保存点/两项归还/fresh原健康证明。W1e23c自然completed/errornull/fullqueue0与本题owned0核后，PM03:02:48Z在原resource登记本段writer_returned=true、当前normal授权0。完整2250/2251能力未accept/delivered，无PM独验/Waccept/merge权限；首高层checkpoint由稳定SUP在处理turn落实下一有限段或原Role唯一接续。

历史 [第六有限区间（已结束）](workers/command-templates.md#第六有限区间已结束prepare预算到界与安全交清) 已在真实prepare预算反证/未入窗/安全交清checkpoint4234到界。原同W已实际accepted第六指令并以4227全文取得ce2cf475407行Task；W材料HEAD `ad7fd5150db6e0cd5fd98f38ab757b4a97e0f689` 只改run.py/README，完整存在/absence保管及稳定ExecStart/新PID/本actual-root02/时间边界，31产品不变。一次prepare23:13:22.84至23:16:27、184.158s/exit1，原error浏览器下载截止，六binary/SPA/Playwright包已build、ZIP45088768字节原址保留，但无build.json/Chromium实启；PM亲核13非私料hash/6binary/9log及原traceback/退出/实际root无marker。新normal0/Task0/VM认证-SSH-变更0，完整六步/本次保存点及两步归还未发生，23:17窗口关闭不顺延。sup4234全文核后只授原17PM事实/文档/三Issue和手动包，无下一prepare/normal/VM探查/PM亲验验收merge；完整目标/53路径及原normal1失败保持。

09:26Z只读fresh的 [4153反证与已决](workers/command-templates.md#vm23反证4153与已决接续2026-11-15) 原样保留：同VM新boot、原两服务enabled/active，DB/WAL/SHM变化，其他20对象已观察共同字段/内容hash一致，metadata遗漏及profile摘要差异不冒完整一致/secret变化。SUP独立复算后已纠正恢复前提：原21/旧boot/旧DB/旧inactive不作目标，采用W正常停服后的当前一致保存点；先静止原数据/canonical逐项回置，再恢复两原服务enabled/active、实际新PID/UDS/SSH。Role writer=null不代表原Agent DB静止。完整独验/合并仍由后续明确PM区间完成。

唯一完整 [W #2251](https://github.com/wcyws/xui/issues/2251) 原任actual `01a1df4f-a0a3-7ff2-8fb1-43aab839d86e`、Sol/high/capi/never-full、原assigned/detached；当前HEAD `474ad2d8dfc594dc25b63a45187151054a81fd80`只改seed旧host.23→.6与原材料必要适配，31+5本安全段冻结。前6a/9b/011/4e82/fa/ad7/b078、前三result和旧任自然终态/完整queue/owned-SSH/archive事实保原Task。第六23:28writerreturned及23:30安全暂停只是旧手动收尾历史，第七原授权解除暂停并取得纯三全球文档89f/main6be，第八已执行一次normal04；现W1e2b1已交首必要归还失败，仍returnedfalse、不pause/release现场责任，接SUP4271已明确的一次剩余段，先新源/PM审查，完整2251未accept/archive，不另建Role/helper/第二W。

前两prepare失败/旧私料/cache原址保留、old installer根因未证。fa148cff完整prepare/六binary/SPA与同Chromium实启有W安全收据。首normal1在stop后/run/xui缺失却被tar无条件归档而exit2，moved=[]/原canonical未暂切/accepted0；finally原静止完整集合/remote收据已通过、两服务已正常start，adapter在xray ExecStart动态字段比较失败。PM02已独立复核完整canonical JSON/实际停库state.db集合相等，以及原Agent38797/Core38845/SSH341同boot enabled-active/标准binary/身份/UDS与strict SSH安全事实；实际installed fc1bfb2a的11个源码对象、一次限定journal及物理特征交叉支持config候选替换/unit重写来源。无direct write/rename PID/调用级事件，NodeID/config hash未fresh读取的限制保留，原adapter仍失败。原唯一W1df4f无owned进程/SSH且4220确认第五段writer_returned=true，PM远端动作0；checkpoint4221已获SUP全文处理，只安全结清、非产品accept，原归还/只读探查不重做。 [完整证据与限制](workers/command-templates.md#第五有限区间已结清首normal1只安全归还) · [#2250](https://github.com/wcyws/xui/issues/2250) · [#1076](https://github.com/wcyws/xui/issues/1076)

[账号反证4157与已决](workers/command-templates.md#ssh账号展示反证与接续4157) 保留真实源：原公开CredentialView/NodeSummary没有username，与旧8字段/账号展示冲突。SUP4160明确本题专用ssh_username准确载体/只读来源并授第四段，未放宽原CredentialView/CRUD或执行账号；SSH登录名和HTTPS Basic用户名、root Agent UID分别说明，不藏effect、不猜root。旧首冻结/局部首接口及全部成功失败/seals原件保持，字段修订不冒正常运行。

SUP4181精确补充已由PM落实原Task/三个catalog并push `7c657314879f1b76bde5937d8968ea809b1fc8ba`：C25-F10真实Calls含C01-F29、C01-F58及C05-F04 stdin，原C01-F29 Worker task行追加本题，N12已决关系一致同步。535原单元/所有无关字段、caller、edge与owner/points保持；这是W源码6a039895的接线记录，完整normal/PM验收未交。已实际下发原同W取得版本，父第四区间原4160/4170/4176/4181依据及结束条件不重置。此前W材料 `9b4aa321a0564df5dd98497510481d2a83854351` 的新根prepare已失败，首dat解压停留原因未证，前4728 Chromium600秒超时/缺launch-build.json原件保留，normal/SSH/VM0；独立input/expected不改。

**历史4271接续点（已被后续实际结果与上方当前区间接替）：** SUP已在4271到界turn授同PM/Sol-max与同W/Sol-high一次原root04剩余安全归还，不新Role/树/writer。新最小.local脚本先经明确allowdeny的PM源核，统一poststop/static：准确原unit/tree/links/flags/enabled/MainPID0、实态inactive或failed，且无livePID/同unit残余执行进程/DB写者；先记实值/阶段/具体失败项再判，不reset-failed。已停不重放整条stop；同point动作guard后接fixture-CA-trust/原件-runtime/全字段静止再standardactive/newPID/UDS/newstrictSSH与ownedSSH，首结果/冲突给SUP当次接续或交清，不自动第二剩余链。两处远端停止语义/完整余项已源核；05:26:42源核完成后原05:27没有投递余量，唯一动作入口已明确更新05:35、remote180s/channel240s不变、归还05:40/PM05:50，尚无remaining执行或重试，预算不假returned或弃置现场；当前prepared-only/writefalse/returnedfalse、原失败及92表53/source474ad完整保留。三Issue/current准确反映此次有限授权；不重复255已完整取得任务或owner探针，不以普通ACK加审批，产品修正/normal/PM独验acceptmerge仍未授。 [当前完整Task](workers/command-templates.md#当前仅安全有限区间normal04-owner核与必要归还)

## System 自存快捷命令 #2235

唯一 integrating PM 为 `PM13-2235`，直属 `SUPERVISOR`。用中心持久命令库保存常用文本，重开后可明确复制到原 System 编辑框，再按原 Node、命令与影响确认执行一次。快捷库管理与载入是中心操作。C25-F10 参数化受控模板的集成与验收进度见上方 #2250。 [#2235](https://github.com/wcyws/xui/issues/2235) · [PM13 tracking #1076](https://github.com/wcyws/xui/issues/1076)

PM13-2235 已用不同于 Worker Larch 的预封 Maple、新 build/DB-key/browser 独立亲验。中心 Save/Update、重开回读、原值载入和同值使旧确认失效，编辑后仍走原 Node 确认。Cancel 零提交，Confirm 一次原202/Task/共享认证 SSH，双流和真实退出由原 Tasks 持久回看，同库重开保持一次效果。精确删除只改库行，已复制文本及 Task 保留。 [完整合同与 PM 独验](workers/command-presets.md#pm-独立亲验结果)

产品和必要 current/catalog 同唯一 #2235 PR。实际 PR/main、Worker 验收归档和 VM22 写入权交回按 [原 Issue](https://github.com/wcyws/xui/issues/2235) 与 role-mailbox 核对。固定与 fresh 1Panel 的取舍取[本题 Reference](REFERENCE_NOTES.md#2235-system-自存快捷命令)。

## 任务目标

实现 Debian apt/kernel/tuning/custom command 的 Controller/Node 垂直功能和 REST/IPC adapters。

## 边界

**负责：**
- `internal/controller/systemops`
- `internal/controller/httpapi/systemops`
- `internal/controller/store/systemops`
- `migrations/controller/systemops`
- `internal/node/systemops`
- `internal/node/ipc/systemops`

**不负责：**
- DD/重装
- 任意远程命令平台
- 企业审计系统

## 输入与交付

**主要输入：**
- PM00 task contracts
- PM01 node platform
- PM03 transport
- PM09 event contract

**主要交付：**
- 实现 Debian apt/kernel/tuning/custom command 的 Controller/Node 垂直功能和 REST/IPC adapters。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Controller 系统操作编排** — C25-F01, C25-F02, C25-F03, C25-F04, C25-F05, C25-F06, C25-F07, C25-F08, C25-F09, C25-F10, C25-F11
2. **Node 系统操作实现** — N11-F01, N11-F02, N11-F03, N11-F04, N11-F05, N11-F06, N11-F07, N11-F08, N11-F09
3. **REST/IPC adapters** — C02-F49, C02-F50, C02-F51, C02-F52, C02-F53, N02-F15, N02-F16, N02-F17, N02-F18, N02-F19

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C02 | 5 | C02-F49, C02-F50, C02-F51, C02-F52, C02-F53 |
| C25 | 11 | C25-F01, C25-F02, C25-F03, C25-F04, C25-F05, C25-F06, C25-F07, C25-F08, C25-F09, C25-F10, C25-F11 |
| N02 | 5 | N02-F15, N02-F16, N02-F17, N02-F18, N02-F19 |
| N11 | 9 | N11-F01, N11-F02, N11-F03, N11-F04, N11-F05, N11-F06, N11-F07, N11-F08, N11-F09 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 task contracts
- PM01 node platform
- PM03 transport
- PM09 event contract

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 契约和 Debian/Linux 标准行为择优；记录 commit、文件及采用/不采用原因。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同

- 内核列表 GET 通过 C25-F04/共享SSH返回 apt available，只读且不创建Task；[#2020](workers/apt-update.md)/[#2022](workers/kernel-install.md)沿原同库Task/单Dispatcher/SSH提供索引刷新与准确包安装，安装不等于运行。独立[#2024](workers/kernel-default.md)补真实installed/image/current GRUB菜单与默认状态读取、full ID/snapshot影响确认→原POST202/Task→标准fixed-ID配置生成及有效回读→原Tasks/System显式刷新/同DB-key重开；保env/其它菜单参数，下一次覆盖与持久默认分开，无重启/运行保证。显式节点重启由[#2026](workers/node-reboot.md)接通；[#2035](workers/system-upgrade.md)以当前sources/索引下明确upgrade或dist-upgrade确认→原202/同Task-单Dispatcher/共享SSH→真实exit与dpkg前后变化、具名kernel重启提示→原Tasks持久回看接通包升级。普通升级保需变化依赖包，dist-upgrade可能安装/移除依赖；不改发行版源、不自动索引刷新/重启，exit0不冒所有最新/Core ready。[#2041单次用户命令](workers/custom-command.md)经原commands/同Task/共享认证SSH一次非交互执行，原Tasks合法UTF8原文双流、真实exit或unknown/null与output_complete持久回看，同DB-key重开不重放；不套apt URI变换。[#2044有限网络调优](workers/network-tuning.md#worker交付与pm独立亲验)经明确Node/唯一bbr-fq-tfo、三个键值与权限/运行/持久影响确认→原tuning202/同Task/共享认证SSH，真实运行fq/bbr/3和自有sysctl.d字节回读才applied；持久失败partial保运行事实，不rollback/retry。BBR新连接/listener、FQ不替换现队列、TFO仍需应用支持，不保证加速或重启后/所有连接生效。[#2046明确组件清理](workers/provider-cleanup.md)只手工准确.service和package:architecture，prepare显示真实服务/包前态、传播与全部APT动作，额外目标blocked；snapshot最终确认后原remove202/同Task-单Dispatcher-共享认证SSH一次stop→after_stop→标准remove，actual V3 hook在dpkg前核批准范围。stop不禁自启、remove保conffile；原包拥有unit卸载后消失按实际归属/文件事实解释，不误报failed。真实partial/unknown/null与同DB-key持久回看保持，不自动扩大目标/重试/回滚或推Core ready。其它运维操作与独立Node IPC仍后继。
- 会影响Core运行的操作必须保留中心目标配置、节点持久账本与已知限制，恢复后按PM08/PM10确认状态，不绕过额度停用。

## 当前状态

- [#2046 明确选择的组件清理](workers/provider-cleanup.md)沿原 #1076 / [PR #2047](https://github.com/wcyws/xui/pull/2047)落实正常System准确服务stop/包remove准备与最终确认→原Task/单Dispatcher/共享认证SSH→before/after_stop/after、真实退出/partial/unknown→原Tasks/同DB-key重开不重放。本任故障接替事实与唯一用户原文取任务和[2026-10-14索引](../../archive/README.md#用户原始表达)，旧failed原件及原七操作证明按各自版本保留。Worker已交回固定实现与可运行材料并自然completed；本任PM按预先不同Cedar/Heron/Cormorant输入、新normalbinary/DB-key本人亲验真实completed、prerm100 partial和SIGKILL unknown/null，直接SQL-GET-SSE及Tasks payload/log、同库重开不重放、完整保全与资源退出通过。产品和必要current/catalog同唯一PR；[实际命令与证明边界](workers/provider-cleanup.md#worker交付与pm独立亲验)原位记录，精确merge/Issue/Worker accept-archive及Git收口只取原Issue/消息箱，不借旧checkpoint冒亲验。完整有限输入、actual V3范围hook、同组件unit/conffile事实、允许路径/资源单写/退出只取唯一合同。

- [#2044单节点网络调优](workers/network-tuning.md#worker交付与pm独立亲验)已接正常System准确Node/唯一preset三键与权限/影响确认→原C02-F01/C25-F08→同Task/单Dispatcher/共享认证SSH→原Tasks真实阶段、退出、前后sysctl观察与自有file字节持久回看。Cancel零POST，当前八操作共享pending至实际settle；source/Node含ABA/list/Refresh/preset改回/Cancel/unmount与各确认互斥隔离迟到，旧Task保原Node/kind。PM不同预先Cedar/Heron输入、新normalbinary/DB-key本人亲验applied、真实immutable写exit1 partial且运行保留、SQL-SSE-DOM/同库重开14旧Task不重放、完整17表及远端保全通过；原件/Reference与精确DTO只取唯一task。只证明本次运行值和标准持久输入，不保证加速、重启/全连接/应用或Core ready；产品/current/catalog同本题PR，永久owner及旧accepted证明保持。

- [#2041单次用户命令](workers/custom-command.md)已接正常System准确Node/完整shell命令最终确认→原C02-F53/C25-F11→同Task/单Dispatcher/共享认证SSH一次非交互执行→原Tasks真实原文本双流/exit或unknown与输出完整性持久回看，同DB-key新Controller-browser不重放。取消零POST，原六操作pending/确认隔离证明按#2041版本复用；当前八操作共享pending至实际settle，API/Node含ABA/list/Refresh/command改回/Cancel/unmount失效旧确认与迟到；原Task保原Node/kind。本片原integrating PM13-2041独立亲验证据与永久owner保持；完整合同、Reference、预先独立输入/材料、验收与Role/Git精确收口只取唯一task和原Issue，不追加优化/模板/Node IPC。

- [#2035系统包升级](workers/system-upgrade.md)保明确Node/mode和服务影响确认；取消零POST，原操作与本题command共享pending至真实settle，Node/API含ABA/list/mode/Refresh/unmount隔离迟到。原Tasks保存真实exit/null、完整dpkg包对照或未知/部分事实及有来源kernel提示；KSTA2/3才提示重启，其余全系统未知，不自动重试/重放。PM本人不同预先smartcols/header输入/新Node-DBkey正常SPA-202-认证SSH亲验两模式、真100/已改变包后100、null unknown、SQL-SSE-DOM/同key新Controller-browser及六旧Task不重放和全中心/Node保全通过；固定实现与精确产品/Role/Git/材料状态取唯一任务与原Issue。

- [#2026节点重启](workers/node-reboot.md)已接正常System明确Node/断连影响确认→一次bodyless202 Task→同库单Dispatcher/共享认证SSH标准reboot→300秒有界只读恢复。只有不同boot_id且同一新boot完整SystemInfo才rebooted/100；命令接受/断连/SSH恢复不足，unknown保原exit/null及观察且不重放，真实kernel与default/next/prev分列、不推Core业务ready。PM用户VM独立53→52、真实拒绝/延迟unknown、SQL=SSE=DOM/同key新Controller-browser及中心/节点保全见唯一task；原Debian13与失败原件保持。用户VM仍优先单写、不新增同类VM，中心本地仅测试；[#2032](../PM00/workers/controller-docker-deployment.md)已交Docker镜像与正常LAN控制链，普通-p/public客户端与生产TLS信任仍按原证明限制；取[PRODUCT](../../core/PRODUCT.md#controller-运行与交付裁决)/[STATUS](../../core/STATUS.md)。旧accepted Role/材料不重开。
- PM tracking：[#1076](https://github.com/wcyws/xui/issues/1076)。独立能力[#2024完整合同与亲验](workers/kernel-default.md#worker-交付与-pm-验收)由 integrating PM13-2024在唯一产品[PR #2025](https://github.com/wcyws/xui/pull/2025)接通真实installed/准确有效菜单与影响确认→原POST202/单Dispatcher/共享SSH→标准默认配置及有效回读→原Tasks/同DB-key新Controller-browser；PM预先独立Bookworm50→47与真实write2失败、完整保全亲验通过。唯一正式Worker已返回固定成果及可运行材料；精确自然终态/验收归档、Git资源和merge事实只取原Issue/消息箱最终包。accepted[#2022](workers/kernel-install.md)/[PR #2023](https://github.com/wcyws/xui/pull/2023)和旧[#2020](workers/apt-update.md)/[PR #2021](https://github.com/wcyws/xui/pull/2021)按原版本只读复用，不恢复旧Role/运行环境；原#2020与#2016Serena缺失分别留真。
- C25-F01 系统信息读取与 C25-F04 内核列表 provider 已交付；C02-F50 已由
  [#1093](https://github.com/wcyws/xui/pull/1093) 接入 production
  `GET /api/v1/nodes/{id}/system/kernels`，handler、router 与 `BuildController` 的真实 provider 注入均存在。
- 下游[#1095](https://github.com/wcyws/xui/pull/1095)原available列表保持；System可显式apt索引刷新、准确三字段包安装、[#2024](workers/kernel-default.md)已安装内核的准确GRUB默认选择或[#2026](workers/node-reboot.md)明确Node的一次标准重启。默认区同路径GET实际installed/menu/default，确认列来源/目标/next与prev影响及fixed取代saved来源，POST仅entry_id/snapshot，202匹配原Node/kind queued九字段Task；apt/install/default/reboot/upgrade/command/tuning/cleanup八种POST局部pending至实际settle，source/Node含ABA/list/选择换代/unmount隔离迟到结果。有限网络调优仍确认三个设置/权限及自有file影响；清理先读实际计划/服务包前态、完整选择与snapshot确认，八操作互相失效旧review/迟到结果。原Tasks分别记录运行/file或before/after_stop/after/APT动作与真实exit，持久失败或部分卸载保partial；退出0不等于有效default，旧未完授权不重放/真实事实保持。各Refresh独立只读，设置不等于运行目标内核。
- 原#2020派工前独立节点/包名/版本、新DB/key正常Controller/SPA与真实Debian/认证SSH证明：索引A变化、B保持，真0/100/断连、SQL=SSE=页面/SSH双流及17表/schema保全，原[验收](workers/apt-update.md#pm独立验收与交付)保持。#2022 PM另用预先声明的Debian12 Bookworm真实包、独立Node A/B及fresh DB/key亲跑正常System确认→原202/Task→共享SSH真apt/dpkg→原Tasks/同key新Controller-browser；准确已配置包/官方镜像hash、真实initramfs/hooks和依赖原件、B真实apt锁失败/未安装、旧queued/running不重放及17表/schema保全通过，见[独立验收](workers/kernel-install.md#pm-独立验收与收口)。独立#2024已由PM预先Bookworm50→47/新Node-DBkey正常生产亲验默认设置成功、另一节点只读write2失败/默认保持，SQL=SSE=DOM、同key新Controller-browser、旧任务不重放及17表/远端字节保全通过，见[默认设置亲验](workers/kernel-default.md#worker-交付与-pm-验收)。安装和设置均不等于运行目标，next/prev覆盖保持。[#2044](workers/network-tuning.md)有限preset运行和自有持久文件已接通；其它领域Task与独立Node IPC仍缺；旧[#1303/#1304](https://github.com/wcyws/xui/pull/1304)仅历史文档修复。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM13/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

[C25-F01 GetSystemInfo](workers/c25-f01-get-system-info.md)、[C25-F04 ListAvailableKernels](workers/C25-F04.md) 与 [C02-F50 HandleKernelList](workers/C02-F50.md) 保存各自原leaf/HTTP证据；当前apt/install/default/reboot/upgrade/单次command/有限network-tuning/明确provider-cleanup纵向链分别取上方独立能力task，不据leaf称完整System、模板或Node IPC已交。
