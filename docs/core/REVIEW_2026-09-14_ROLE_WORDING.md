# 2026-09-14 启动与职责措辞检查

任务[#1291](https://github.com/wcyws/xui/issues/1291)，基线 `129fa143b5b0a9c4ba473d995d1c38a183ea7bbc`。
用户要求修正容易误会的说辞、检查隐藏问题并开始工作。此前Supervisor错误要求用户切换worktree，
原因是只按交接提示“assigned隔离cwd”阻断，没有先完整核对DELIVERY已存在的共享cwd例外；这是执行误判，
不是文档确实要求所有Supervisor隔离。重复发生的来源是交接模板复制了具体轮次的目录/停止状态，
同时路由中的绝对措辞未区分产品任务、文档任务和正常生命周期。

## 发现与处理

| 问题 | 可复核来源 | 本次修订 |
|---|---|---|
| assigned被理解为必须隔离worktree | DELIVERY旧51–53行允许共享cwd，但DRAFT_READ/COMPILE_HTTP继任提示写assigned隔离cwd | 唯一入口及DELIVERY明确实际分配目录，Supervisor不以隔离为条件；两份已读交接提示同步 |
| “不合并”覆盖了自身文档交付 | SUPERVISOR职责“不直接实现、终验、返修、合并”，交接又要求唯一文档PR收口 | 限定不合并产品PR，明确自身权属文档Issue/branch/PR合并责任 |
| 上轮停止指令被当作新轮current禁令 | REQUIREMENTS“本轮执行边界”、REMINDER与STATUS仍指01a09c55停止新调度 | 替换为本任务授权与事实；旧原文留archive，稳定规则要求注明作用任务 |
| 非active一概判RED会误判正常完成 | DELIVERY lifecycle与GITHUB“Session非active”句；本次前任idle但latest turn completed/error=null | 按latest turn/最终包区分自然完成、排队、未加载与异常；单次查询失败不判故障，未返回仍占原槽 |
| 保全被扩大成禁止共享cwd下一切操作 | COMPILE_HTTP提示“不操作保全共享/work/xui”，与本任务实际目录冲突 | 禁止的是覆盖保全成果；允许fresh读取、协调及保持HEAD/index/dirty不变的文档提交 |
| 文档冲突被机械升级用户 | REVIEWER路由要求所有冲突“由Supervisor直接反馈用户” | 已有裁决能解决则交owning Role修订，仅关键业务/范围/删除选择询问用户 |
| 分支示例与职责映射易复制错 | GITHUB旧pmXX前缀及PM05/C10-F01示例、治理文本仍称Slot | 新分支沿codex默认；示例改为PM17/C02-F17；关键状态示例改Apply，不改业务代码 |
| 旧交付段落混入已失效缺口 | STATUS的F22/F06证据段仍泛称其余service/HTTP未接通 | 保留交付证明，缺口按已有F01/F02/F03/PATCH/compile事实纠正，由当前依赖段说明 |

另观察到PM17/PM00 README中的Reference提示“只有文档不足才拉源码”和PM00旧轮“不启动下一Function”
可能脱离作用域被复制；这些为领域ownership，由本次owning PM在正常任务整理，Supervisor不改领域文件。
旧PM04/PM06下游文档责任继续按前轮交接，未因本次检查另开领域任务。

## 独立复核

正式Reviewer `01a09eb6-d479-7353-8282-713492e699e9`，assigned `11cf/xui`，真实Astra medium/full-access/never及自有环境已核验。全文检查PR#1293 fixed `0564eb9309d4352426fb1ee216301f4b5131c430` 的14份修改文档，对照main `129fa143`，PM_INDEX仅定向读取；未展开其他历史/catalog/产品。自然completed/error=null后返回两项已采纳发现：

1. README可复制启动语句仍笼统禁止“合并”，同步限定产品PR并明确自身文档收口。
2. GITHUB标题/关联规则未区分产品与文档PR，同步限定普通产品PR；文档PR只关联负责Role与文档Issue，不制造Worker。

其余所查修订未发现扩大授权/丢失有效证据，链接与diff检查通过。以上两项由Supervisor在原PR修正，不另设产品审批层。Reviewer只读自然结束后归档。

用户另授权Worker的Luna max不可用时改用Terra max，无需重复询问；已同步DELIVERY、用户要求/提醒、原文及长期记忆更新。

## 实际范围与验证

- 全文读：docs/README.md、USER_REQUIREMENTS、USER_DIALOGUE与archive索引、DELIVERY、GITHUB、
  ZCODE_COLLABORATION、SUPERVISOR/REVIEWER/PM_INDEX路由、SUPERVISOR_REMINDER、STATUS、
  DRAFT_READ及COMPILE_HTTP两份交接含继任提示、PM17/PM00 README、catalog README、仓库交付skill导航。
- 按相关段落读：PRODUCT的定义/Controller交付/P0/高级配置/中心保存，ARCHITECTURE的Controller与配置生成/装配边界；
  精确C02-F17/C10-F01/C09-F08合同与直接调用边、Draft GET服务及既有HTTP/app/router消费。
- 检查目标为启动、角色、目录、提问和生命周期语义；不是全仓、全部历史、所有catalog或全产品文档全文审查。
- 用户原文无损保存在archive；只提交本次允许文档，不改业务代码。链接、diff及共享保全验证由本PR证据记录。
- 新PM17负责F17产品链；Supervisor只收短包和真实生命周期。原Worker启动故障由PM核验，不越级接管。

## 上下文故障后接续

继任 Supervisor `01a09edc-14b6-7fd0-b5b0-2650fad487c4` 沿原 #1291/#1293 继续，保全共享目录，未另建任务工作树。原14份全局修订与Reviewer结论保持；新增本次用户原文/索引与真实状态，PM17精确owner补丁由PM提供，PM00负责自身装配合同，Supervisor仅集成和同步高层架构。原“14份”仅表示前任Reviewer所读范围，不包括后增文件。

接续检查还纠正了PM17公开证据把tree误称commit、抄写commit多一个字符及把注入依赖测试称为真实F01/SQLite集成的问题；原评论已由PM原位修正并回读。PM17提供的API表中空行由owner修正，继任集成仅机械清理EOF空行与按git实际对象校准SHA。不把证据修订冒充新产品测试。
