# F05 有效输入消费接续

本轮[用户原文](2026-09-28_USER_F05_INPUT_TAKEOVER.md)完整保全；前片事实见[运行用户读取接续](2026-09-28_RUNTIME_USERS_CONTINUATION.md)。当前指派只在[STATUS](../core/STATUS.md)。启动文档任务[#1619](https://github.com/wcyws/xui/issues/1619)，产品任务[#1620](https://github.com/wcyws/xui/issues/1620)。

## 实际接手与异常恢复

继任 Supervisor `01a0e857-897d-7110-9742-2245657a6caf` 本次 turn `01a0e887-678f-7151-9284-4b38482a8a3d`，App Server/turn_context 双核 gpt-6-astra/high、danger-full-access/never、assigned `/work/xui`，capi 自有 HOME/CODEX_HOME/config/auth、sudo root。fetch 后 HEAD=origin/main `8ee228430e2a33bb887045a91de3527957028d93`、tracked clean，仅原有.local；11份启动/指定/按动作文件实际 blob 与读取范围见 `.local/supervisor-runtime-users-handoff-20260928/successor-ready.json`。前片记录 blob ef75bc6e、STATUS de6680ad 实际匹配最终版。

前任首 turn `01a0e83d-7fce-7db2-b89b-96cb86f13220` 实际额度不足 failed，不能按预期说自然结束；本继任首 turn 亦曾额度中断，当前均沿原会话恢复。继任先写真实 ready，明确 takeover gate 尚未满足；用户随后告知已重启前任原对话。前任恢复 turn `01a0e889-180c-7323-9f40-d5b82a05f742` 自然 completed/error=null，最后 final 明确交还共享写入权后，本任才 takeover 原 SUPERVISOR，保留收件/待办/下级原 ID。

前任 `01a0e83d-7f5e-7ce2-89bf-f6d7f9d1fba4` 已精确归档，同一 App Server archived 列表显式 modelProviders=[] 读回；[真实接手证据](https://github.com/wcyws/xui/issues/1617#issuecomment-5872716370)已发布，#1617 CLOSED。37个直属历史Role均accepted，inbox空，无在途下级；PM08-1612最新turn/最后final/精确归档再次核实。更早额度失败会话保持原样，未恢复或误归档，不记产品RED；没有改provider/daemon。

## 当前最小依赖判断

实际读取 PRODUCT 中心保存与节点应用、两层限制、Core扩展边界；ARCHITECTURE 总体框架、单配置、Node ownership及依赖方向，F05/F08/F04适用合同与已提交源码。已交 `PrepareEffectiveConfig` 位于 deploy/xrayconfig 并 import quota；已交 `GetInboundUserEmails` 位于 xray，只返回原样统计身份。两者均为当前F05消费的真实前置，不重做provider。

固定官方 Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `proxy/vless/validator.go:47-58` 对缺用户删除返回真实not found；`app/proxyman/command/command.go:125-146` 支持按tag读取全体当前用户。派遣前F05全量分支删除全部拒绝VLESS；当时F08从原始完整JSON仅过滤Hysteria，再经N04-F09替换整份文件/重启，会重新带入拒绝VLESS。纯VLESS A恢复仅按旧revision/路径RestartActive也不能证明当前Plan。采用既有预过滤/真实读取能力解决这些已观察问题，不吞错、不增加观测框架或新验收层。已完成[#1604跨域结论](https://github.com/wcyws/xui/issues/1604#issuecomment-5870597416)作为依据，不重派同一Reviewer。

本轮新PM10 #1620负责冻结一个N06-F05最小消费片，必要的F08输入调整属于同一直接调用链。保持同次原始完整JSON作为认证来源、当前有效候选与Plan/实际Core/API/boot/revision的配对及caller独占窗口；预过滤启动不重复删除/重建，混合重建先满足双协议限制再启Core并核真实用户。日常F06/F07及其真实错误保持；F16只记实际完成结果、错误保部分动作和cause，Complete不表示完整Apply/Agent ready。具体最小接口由PM实读Reference/现有分层自主选择，不机械引入quota→deploy反向导入环。

PM允许产品路径限quota的apply_enforcement_plan*.go、必要apply_hysteria_client_changes*.go和本片窄配对/调用证明，及PM10 README/新worker任务，exact allowlist由PM冻结。PM独占Worker、固定产品独立验收/返修/唯一PR合并与Worker自然收口；Supervisor仅高层核对、文档与PM生命周期。派遣时未授权旧业务删除，后续仅旧重建循环获明确单项批准，见下节。必要证明只覆盖预过滤VLESS、混合重建前后限制、A恢复前提及真实错误/部分报告，不重复旧片全矩阵。

完整N07-F04/N08-F06的有效文件置入/检查/受控启停/失败恢复、F05 production caller、来源保留/真实运行记录、Agent/IPC/周期及F12继续由原owner后继，本片不包办；普通技术自主，新ownership/产品冲突才再上报或用针对性Reviewer。启动文档#1621已合15fa29087a8c4d2df47a79eba862fa7f81f496c5（doc dea3e387），四文档原文逐字比对、226本地引用/diff通过。随后在原node-traffic树准备唯一codex/pm10-n06-f05-effective-inputs-1620分支，新PM10-1620 thread01a0e88f-f8af-7f40-96b1-42df325a9a7d、首turn01a0e88f-f97c-7c52-926c-aa8795ad8ec1实际启动；App Server/turn_context双核Sol/max、danger-full-access/never、assigned cwd/基线一致，并显式跨provider列表读回。当时PM处于fresh/冻结，之后产品和自然收口见下节；实际文档取得由PM回执并由Supervisor核blob。动态启动同步任务[#1622](https://github.com/wcyws/xui/issues/1622)。

## 资源与协作

node-traffic为用户明确继续移交的未归档工作树，fresh核clean detached8ee22843，无活动Role依赖；继续分配同目录与唯一新产品分支，不因名字重建/改名。共享根仅使用本人唯一文档分支，不为main名称碰旧归档managed树。共享.local/c002锁、PM17六refs/旧stack/bundle、role-probe、四zcode heads继续保全，#1498不阻塞主线。

本轮派遣前fresh 40remote heads/35openPR，除main外四个无PR heads均为指定保全zcode引用。四公开标签查询均空；Reserve287/288/289/292实读，无本片新Reference manifest/UI DTO/PM16 brief/PM15 formatter触发，quota/Apply主线不可投，Zcode none。数字仅为本次观察。

全局发布后只通知仍有未完成任务的相关Role，实际fetch/read/集成回执；不为最终协调文档唤醒已交付Worker。前片一次多余文档turn及纠正保持在原记录，不伪称历史无偏差。本任继续产品，不继承前任停派。

## 单项授权与合同实际取得

Supervisor实读PM冻结5f719b7f时，第8测试路径超出原quota目录范围；为避开既有quota同包测试→xrayconfig→quota导入环，明确补允唯一新 `internal/node/deploy/xrayconfig/effective_core_config_f05_integration_test.go` 真实组合证明，不改PM08已有代码或永久ownership。没有并行owner冲突，普通技术不重派Reviewer。业务删除表述已由PM在863c22c1原位收紧，task blob d5c39f68；PM回执306核Worker实际取得304，Supervisor只核已提交合同，不读Worker会话或未提交成果。

PM decision305指出旧applyFullAllowed重建后F06循环需要删除。Supervisor已核36f70d30中265–275行及固定官方Xray validator真实错误，按用户删除规则请示。用户先要求说人话并询问是否查过Reference，随后明确同意“启动前过滤、启动后检查，平时停用恢复保留”的最小方案。询问前Supervisor实际核官方Xray，PM冻结记录已实读3x-ui；用户追问后Supervisor又定向读3x-ui@2730e4d的GetXrayConfig/RestartXray，确认其先依据有效用户生成配置再启进程的流程，不采用其全局锁、商业DB状态或失败自动重启兜底。

[精确批准](https://github.com/wcyws/xui/issues/1620#issuecomment-5873167000)仅覆盖旧循环；未获批准前冲突部分等待，独立部分继续。PM通过039e971e将许可原位写入唯一任务及README、#1620/#1624，task/README blobs5c64437d/762f9a13由Supervisor核一致；回执311说明原Worker在途实取同HEAD并ack310。没有重复询问同一许可或另建替代Role。批准/取版不等于产品完成，之后PM固定验收及交付见下节。


## 最终产品与自然收口

#1620 CLOSED / [#1624](https://github.com/wcyws/xui/pull/1624) MERGED `a72e0c46a5fd2a5a59154d0a4fe752fe20b26336`。Worker产品 `efc5d866e310c4aeb1278b01a1206a04b1c9d1b5`；PM固定独立验收 `9c8c9d3eb72e44d9740e71161941d7810f56299d` → final `d70e908b257e2d7b987b556bf9dd808c0542e696` 仅PM10 README/task变化，final/merge整树均 `5e8a70b334f7a08bd49de23d256dda8b651fb29f`。九最终路径符合冻结及唯一组合测试补允；不把merge commit当tree或声称固定验收与merge整树相同。

F05新增EffectiveConfig，CompleteConfig仍为同次原始完整认证来源。原始Plan/用户匹配后核有效候选；预过滤启动读取实际有效文件字节及官方GetInboundUserEmails，boot前后配对后才写F16。必要混合重建通过F08的EffectiveConfig同时保双协议过滤，F08无此输入时保既有直接路径。纯VLESS A恢复先核当前Plan有效文件；不匹配直接真实错误、零重启。日常F06/F07、Node A F10、真实cause/部分动作报告保持；只按用户单项批准移除旧重建重复热删循环。没有新锁/cache/retry或反向import。reader现在有F05生产函数调用，PrepareEffectiveConfig及F05外层仍无production caller；不等于完整Apply/ready。

[PM固定验收](https://github.com/wcyws/xui/pull/1624#issuecomment-5873312770)：真实生产Node SQLite/策略/计数/F01→Prepare→F05及官方Xray26.7.28/5ca6f4b，2个组合+5个quota顶层PASS、0FAIL/SKIP。使用受控systemctl harness，不冒称生产systemd；Worker矩阵不混作PM独立7例。Supervisor实读三个生产文件diff/最小调用链/提交的README任务和证据，核固定→final范围及tree，未复跑终验、未接管Worker。[高层accepted314](https://github.com/wcyws/xui/issues/1620#issuecomment-5873509834)，[最终包](https://github.com/wcyws/xui/issues/715#issuecomment-5873432960)，[PM08接口交接](https://github.com/wcyws/xui/issues/41#issuecomment-5873366474)。

PM原turn01a0e88f-f97c-7c52-926c-aa8795ad8ec1自然completed/error=null，最后final实际读回；精确thread/archive后以archived/modelProviders=[]同cwd分页列表读回。证据 `.local/supervisor-f05-input-20260928/pm-final.json`、`pm-archived.json`；高层包 `pm-high-acceptance.md`。Worker delivery312由PM独占验收/自然final/归档/树回收，Supervisor未读Worker会话；本地Worker目录/登记及产品local/remote分支已核消失。38个直属历史Role均accepted，无在途下级；node-traffic保clean detached合并基线，最后同步全局后继续显式移交新PM。

派遣取版#1623 merge36f70d300e03e11c2c5b04c25663713c2a03b1f0/doc7d46dbd1由PM回执299/300实际ff；STATUS b7c9e3c4、记录34006cee现场核。#1621的四文档实取blob35f44f23/c97de3ef/28bda652/836030b0亦核。最后全局任务[#1625](https://github.com/wcyws/xui/issues/1625)在下级结束后发布，不唤醒已交付PM或Worker，继任/未来Role实际取版。catalog仅N06-F05/N06-F08/N07-F04相关语义字段及MD对应节变化；新增唯一真实F05→N07-F04边仅表示名下GetInboundUserEmails子能力，不表示调用完整Apply或Prepare；其他Function/ID/owner/kind/points/边保持，不计父Function完成。

最终fresh四Zcode公开标签空，Reserve287/288/289/292实读无新manifest/UI DTO/PM16 brief/PM15 formatter触发；quota/Apply主线不可投，none。观察40remote heads/35openPR，四无PR heads为明确保全的zcode refs；这是观察非live常量。没有虚构通知或找活。

## 下一最小片与自动接续

新PM08应fresh核N07-F04/N08-F06尚缺的有效文件置入/检查/受控启停和来源/F05接线，冻结一个最小片。本任定向核实际CheckCandidateConfig只检查、StartConfiguredCore只启动已存在有效文件并校验进程、N04-F09只服务Hysteria替换重启；不将其合称完整Apply。不重复#1608纯准备/#1616读取/#1624消费或#1604 Reviewer；完整失败恢复/真实运行记录、Agent/IPC/周期/F12不塞一片。保持PRODUCT中心应用/两层限制、ARCHITECTURE单配置/ownership、原始认证来源与当前有效候选配对，普通技术经实际Reference自主判断；新的ownership/跨PM架构冲突才再次针对性Reviewer。

本任完成fresh接手、实际依赖判断、新产品及全部下级自然收口后，因跨轮额度恢复/单项授权澄清/多版同步上下文累计，依Supervisor route自动接续[#1626](https://github.com/wcyws/xui/issues/1626)。继任先只读唯一启动链、本记录/用户原文及live #1626/#1403，实核本人配置/权限/cwd/HEAD和canonical blob后写真实ready；本任自然final交权前不得takeover、report SUPERVISOR或改共享tracked/派PM。本任自然completed/error=null且最后final明确交权后，继任takeover原SUPERVISOR、精确归档本任并从archived列表读回，再更新#1626/#1403、继续最小产品；不继承本任停止新增派遣。更早额度失败会话保持，不重启或误归档。最终文档commit/merge和继任实际启动/取得证据由#1625/#1626及#1403保存，不写自引用SHA。
