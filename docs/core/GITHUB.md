# XUI GitHub 协作与收口

仓库 `wcyws/xui` 保存任务、讨论、差异和验证证据。Role权限按 [DELIVERY](DELIVERY.md)，
Session操作按 [CODEX_ROLE_WORKFLOW](CODEX_ROLE_WORKFLOW.md)；GitHub状态不能证明Role实际运行。
执行提交、发布、同步或收口前读本文件，普通只读intake无需先加载全部Git流程。

## 层级映射与 Issue

Wave→Milestone，PM能力目标→持久tracking，Worker可验收结果→任务Issue，代码或文档任务→唯一PR。
一个结果可涉及多个Function，task/Issue/PR列相同的适用ID；PM README与tracking互链。创建前排重，不按函数数另建任务。
Issue至少写owner/Function（纯文档不虚构Function）、目标、输入输出/直接依赖/允许路径、完成证据、不做什么、
明确获准的未完成债及退出条件（无则无）。

## 分支与 PR

- 新任务默认 `codex/pmXX-<result-slug>` 或文档slug；已有/用户指定分支沿原名。一个正式任务只有一个实现分支和PR，返修继续原PR；同一PM目标可含多个独立任务，不建立无限扩张的PR或未验证合同上的依赖stack。替换先关闭旧PR并记录成果继承。
- 产品标题列PM/Function，关联Worker Issue和PM tracking；Supervisor/Reviewer文档PR关联自身文档Issue。描述实际问题、最终行为、最小验证和已知边界，不写会话流水。
- integrating PM负责产品review、返修、合并和同轮收口。Reviewer只在确需跨域判断时参与；默认在目标Issue/PR评论，不另建评审记录分支。
- 文档由指定集成者收口：Supervisor可合并自身全局文档，PM合并领域文档，Reviewer须有明确文档集成授权；参与总PR只获提交权限时不得自行合并或另建PR。

同一结果的代码、领域合同和已授权catalog字段在同一产品PR交付；Supervisor在任务中一次明确integrating PM及必要路径，包括该能力触及的STATUS/ARCHITECTURE事实，永久ownership不变。只有独立的全局产品裁决/通用框架变更才另开全局文档任务，不为每个产品PR配套文档PR或制造先后合并依赖。
产品PR按已核事实更新已交能力和剩余边界，不预写未来merge/accept/archive；精确会话、验收归档和交接尾项落原任务Issue/消息箱。current使用能力目标/负责领域及原任务入口，不复制易过期的阶段流水。若current已有失效的能力/授权/停派内容仍须及时修正；仅为补一个最终SHA、归档回执或换任记录不另开PR。

### Supervisor 自身文档交付

使用实际assigned工作区的唯一文档分支；共享main干净时无需临时index。确有他人未交付成果时才采用保全/集成措施，
不覆盖文件或index。收口后fetch并同步到已核最新origin/main；本地main可用时快进，main被保全树占用时允许assigned共享根clean detached到该提交，不改保全树/ref。本地独有提交/修改先核归属，禁止盲reset/clean。
用户明确批准的旧文档覆盖可执行，但不延伸为业务成果或保全资源删除权。

## 相关文档的及时同步

1. 修改行为、权限或接口且影响在途依赖时，发布者提交推送后立即给受影响Role提供路径、commit/PR、变化和允许操作。普通验收日志、历史证据和无依赖的状态追加随交付发布，不要求无关分支carry或唤醒已结束Role。未合并版本明确标注；Supervisor联系PM/Reviewer，PM传给Worker。
2. 接收者在继续依赖工作前fetch并读指定版本；已合并内容正常集成origin/main，未合并必需文档由owner给精确文档提交或允许路径内同步，不能顺带合入未验收产品。
3. 每个受影响在途分支回执“所读版本+实际集成commit”，或精确冲突/处理owner；创建者用Git批量核版本/必要路径差异，不逐文件抄三套blob。仅通知或只读而依赖分支仍过时不算完成。只读Reviewer的assigned工作树需要更新时由创建者处理，不借同步扩大写权限。
4. 有未提交成果或路径/合同冲突先保全，暂停依赖冲突内容并交owner解决。已结束且无在途工作的历史分支不批量唤醒；将来恢复时取新规则。

文档通知通过[原会话通信](CODEX_ROLE_WORKFLOW.md#通信等待与续跑)的send/ack关联指令与精确版本回执；普通处理回执不能代替本节要求的实际取得/集成证据。回传与必要唤醒按[DELIVERY事件边界](DELIVERY.md#状态汇报与高层核对)，不把普通取版回执另设为审批。
使用Git与Role通信即可，不建共享可写文档副本、后台覆盖或同步服务，不声称独立分支自动实时更新。

## 分支生命周期与回收

- 创建前有Issue及owner/基线/允许路径；活动任务的README/tracking、真实Session、branch/PR一致。未返回或异常待处理任务继续占槽，状态判断按DELIVERY，不能以idle或排队ID当结束/成功。
- 验收以PR exact head及其合同为准；main旧副本不是重派依据。产品合并后PM同步Issue/领域current、核Worker自然终态后归档，确认远端head删除并回收该任务干净工作树/已合并本地分支。PM仍承担同一能力目标时保留会话和明确assigned工作区；目标完成后的PM归档由Supervisor负责。
- 文档任务沿同一唯一性和证据规则，归指定集成者，不虚构Worker。Supervisor收口后同步共享main。
- 远端允许main、Open PR分支、tracking记录具体blocker的暂停分支，以及用户明确保全引用。无PR/无负责人/无阻塞的未合分支是孤儿，Supervisor新批次前及收口后核对；自动依赖分支只在PR Open时保留。
- 仓库启用合并后删除head，但仍核实际结果。关闭未合PR前确认唯一成果已有新PR/补丁/Issue承接，再删分支。脏worktree登记owner、文件和处理条件，禁止强删或回收共享根/指定保全资源。
- 若fresh错误为当前用户token/credits/usage limit，不记项目RED。用户未要求换账号时保留原Session、Issue、分支、PR及成果，等待额度恢复；原对话“继续”即恢复原链，不再询问或额外探测额度。用户主动换账号时按[DELIVERY账号情形](DELIVERY.md#账号切换与原链恢复)转交整条活动链，保留同一Git任务和已验成果，由各继任核原任务/Git/允许路径后只做剩余项；旧会话按实际终态收口，不能把额度失败写成自然completed。模型沿用与明确收尾例外只取DELIVERY；换账号不创建第二个Issue/实现分支/PR。

## 资源保全与引用

新收口资源完整保全一次，放共享`.local/role-resources/<threadId>/`等稳定目录；不要放进上级临时工作树再逐层打包。终包记录原树/HEAD、保全回执路径及SHA256，上级引用子包并核hash，不复制一份新清单或原始包。资源保全不因子任务accepted而自动完成。

保全范围覆盖完整项目树（含ignored）、该linked worktree管理目录及HEAD祖先历史；管理者仍核原任务要求的外部资源/native会话等保全入口。确认完整范围、校验通过且原树无在途写入后，才分别核干净树/已合分支并正常回收。失败保留原树，不以partial包作完成证据。指定保留的树/ref及历史包不迁移、不删除，旧包继续沿原入口读取。

[`preserve`/`verify-preservation`](CODEX_ROLE_WORKFLOW.md#完整资源保全)工具保留但暂不推广；上述合同不依赖选用它，不要求在途Role更换保全方式或重打已有完整包。

## 完成核对

PM核实际diff、调用与数据流、最小验证和未完成边界，按[用户工作原则](../user/USER_REQUIREMENTS.md#工作原则)执行，
不以mock、空provider或测试数量冒充功能。Supervisor核PM短包、文档、GitHub、Function、实际消费和生命周期；
PR已合并但生产caller尚未接入时，只记录已交付边界，不报整条产品链完成。

收口时，integrating PM更新领域current；全局状态owner以最终事实替换STATUS失效内容。精确元数据在任务终包引用，不为把merge SHA写入自身commit无限追加PR；若先合文档留下已失效“待完成”正文，owner须完成对应修正，不能长期只靠评论解释。
