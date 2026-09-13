# Supervisor 交接：配置追踪交付与完整编译输入（2026-09-13）

本次交接因当前会话已发生旧Zcode入口误用、文档追加式修订等职责偏离，叠加多轮故障接管与纠偏后冻结新Function，以降低历史指令再次混入调度的风险。交接不以Function完成为触发，也不停止项目；继任Supervisor继续已确定的主线。

## 用户当前要求

按[USER_REQUIREMENTS](../user/USER_REQUIREMENTS.md)、[Supervisor路由](../routes/SUPERVISOR.md)、[DELIVERY](DELIVERY.md)执行，不另建规则：

- 认真理解相关文档及引用，维护是各Role主动职责；失效、错误、废弃与冗余内容直接删除，不能只追加或标注。用户原文与有效合同/验证证据保留，索引同步。本轮原话见[原文](../archive/2026-09-13_USER_PROGRESS_CONTINUATION.md)。
- 持续履职，普通接管、汇报、Function/PM收口不是停点。普通技术、工具与职责内调度自主处理；只有真实关键业务取舍、范围冲突和未获授权业务删除才询问。
- 已授权按需直接create_thread。创建失败且无任何回复立即停止创建，不反复新建或另建替代任务；只读查原请求结果。排队回执不能冒充实际启动。
- Zcode既有异步机制已启用：PM自然工作时判断相关Reserve并直接发布或返回具体none原因，Supervisor在自然调度/收口核验。不得专门找活或逐项要求再启用；Worker不管理/等待Zcode。准入唯一认[协议](ZCODE_COLLABORATION.md)。
- 正式Supervisor/Reviewer/PM为Astra medium，Worker为Luna max；完全访问/never，自有Linux用户环境与认证，sudo可用。正式任务必须独立可见、可恢复；默认最多5个正式Session，最多2PM且各1Worker。使用前核对current矩阵与fresh状态。

## 本轮已完成

1. 故障接管和C17-F07最终收口：#1228合并df35321e，#1227关闭；原PM与前任Supervisor已归档。接管文档#1230合并1937b736、#1229关闭。具体证据见[raw patch交接](SUPERVISOR_HANDOFF_2026-09-13_RAW_PATCH.md)，不恢复这些Role。
2. 进度量化及文档纠正：#1234合并`9e37915f8c57fcdc8da63a99779e0282bc89388b`，#1232关闭。修复#1168把既有Zcode已启用改成需再启用的入口回归；直接删除过时文档专任务限制、已完成接管指令和重复状态。协议正文未改。此前Supervisor提出的C15-F05密钥候选违反协议，已撤回。
3. C17-F10：#1233合并`b1d25251191caa461f89daa243d0414d6c3434c2`，#1231关闭。最终head3d8229d5与merge全树同`c550628f03777dad31c313e029c334e94dec55d7`，compiler subtree`39bf55fcfe7b40ef44b9b5a7f6ce7ab5d077c852`与PM独立验收一致。产品只新增compile_trace.go及其测试，接口`BuildCompileTrace(ir.NodeIR, map[string]any) (TraceMap,error)`。PM在真实compiler/patch产物上验证路径回解析、重排、VLESS/HY2/跨入站客户端、缺失/歧义nil和输入不变。证据见[#298](https://github.com/wcyws/xui/issues/298#issuecomment-5653042531)及[验收](https://github.com/wcyws/xui/pull/1233#issuecomment-5653034525)；继任不重复验收。
4. PM06 `01a09a7a-8869-7e92-929a-246f947c2d3c`已natural completed/error null，归档且列表确认；Worker由PM确认自然返回/归档。产品本地/远端分支已无。Worker目录在归档后消失，来源未核实；不声称PM主动回收。
5. 完整编译输入Review：[#1235固定结论](https://github.com/wcyws/xui/issues/1235#issuecomment-5653079646)由Reviewer `01a09a93-25c7-73e1-ac50-46c2d757be2b`（assigned9163）完成。文档#1236已合并4f38a7c806d645c1d168a222b328b5bbcf510015，#1235关闭。Reviewer13文件与接受0b562d70相同，另有Supervisor4文件；Reviewer已natural completed/error null并归档，原产品PM均已最终返回，无待返回PM/Reviewer。最终证据见[#1235](https://github.com/wcyws/xui/issues/1235#issuecomment-5653159151)。

## 量化口径

[原统计](PROGRESS_2026-09-13.md)以1937b736为基线：534个Function/1571点，181项/479点可定位主线实现。C17-F10新增4点后增量182项/483点，30.7%，对外称约30%。这是工程实现覆盖估算，不是534项逐合同终验、整产品或端到端完成率；Bundle共享合同等不独占Function的交付不能硬加分。无需每次重新扫描全仓或用PR数量计算。

## 已确定下一项

先新建正式PM05，唯一C11-F04 BuildNodeIR；同一任务先冻结并实现必要薄聚合，再PM06 C17-F01。当前Supervisor冻结后没有创建这一PM或新的Function Issue；使用前fresh排重。

- ir直接import inbound/outbound会循环；PM05拥有父包`internal/xraymodel/node.go`和相应测试，组合现有neutral和typed模型。新增精确权属以#1235文档集成为准。
- 显式完整输入：同次neutral Draft/引用、按stable ID对应的现有typed carrier。真实调用Normalize/Resolve/Validate和协议builders，同次输出Resolved ir.NodeIR、typed入站/出站与真实validation/warnings；精确签名由PM05冻结。
- 按入站协议投影同一Client的uuid/hy2_auth，不猜transport/security/profile、不用展示label造身份、不做Client×Inbound全排列。原neutral fingerprint不代表覆盖typed/API/patch的完整缓存键。
- PM04凭据/统计身份仓库和C09-F08已存在；后者不返回凭据，也不是跨Draft/Client原子快照。PM17持久Draft、同次冻结与生产adapter尚未实现。
- PM06后继消费上述聚合、同次ClientStatIdentity、显式Core/version/APIAddress、patch presence/value；缺省patch与JSON null不同。C17-F01返回最终maps与trace，PM17不重复调用F10；PM10消费同次compiled artifact，不独立重编译。
- 中心Core/API元数据provider及PM03/PM01的Agent配置传写仍缺，不能用本机配置、默认端口或测试helper冒充生产来源。完整保存→编译→Push→节点应用→中心确认和额度执行仍未闭环。

PM05允许范围和最小验证见#1235结论及current catalog；Supervisor只派遣并核对高层生命周期，由PM冻结Worker路径、独立验收与产品合并。当前没有需要用户回答的产品裁决。

Zcode本轮PM自然回执：none（#291完整编译和最终输出未验收；#287未新增Reference ID）。此为本轮事实，下一PM仍按自然节点fresh判断；BuildNodeIR单片不会自动满足#291。不要把历史漏回执解释成过去始终没有机会。

## 工作区与恢复材料

当前Supervisor `01a09a65-32e3-7830-890c-62247d25832b` assigned `/work/xui`。共享HEAD保持`06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，index SHA256 `8c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e`；有大量既有未提交文档。它不是产品基线，禁止reset/clean/checkout/merge/rebase覆盖。当前Supervisor只用独立index/commit-tree提交权属文档，不改变共享HEAD/index。

前任c002在按原路径/ref恢复并加Git worktree保全锁后再次缺失，原因未确认；不再声称目录存在或反复重建。原ref`codex/supervisor-raw-patch-handoff-1229`（9dbd7b90）仍保留；完整受Git管理文件树已归档到下方接管包的`predecessor-c002-full-tree-9dbd7b90.tar.gz`，SHA256为`bd95cc318b8519675f2750e7f2228452c16f3d42e7725396116e46128cfe2e66`。原工作树最后确认为clean，没有未提交内容依赖该目录。不得删除该保全ref、归档或历任指定资源；若需核查消失原因，单独定向检查，不阻塞产品主线。

保全与计算材料：

- `/home/capi/.codex/task-artifacts/xui-supervisor-recovery-20260913-01a09a65`：原接管备份/证据。
- `/home/capi/.codex/task-artifacts/xui-progress-20260913`：534项CSV、计算脚本/源数据、共享文档备份、#1234校验与收口。
- `/home/capi/.codex/task-artifacts/xui-compiler-input-1235`：本次Supervisor文档集成、验证、准备的PM05启动提示。提示仍需以fresh main/Role/Issue修正，不直接执行其中旧动态观察。

## 继任启动提示

你是新的正式XUI Supervisor，接替01a09a65-32e3-7830-890c-62247d25832b。从自己实际assigned工作区的docs/README.md走唯一启动链，认真理解current用户要求、角色路由和本交接，fresh核对#1235文档PR、Role最终状态、main/GitHub及相关依赖。不要恢复已完成PM06/Worker或旧Supervisor，也不要用共享/work/xui的旧HEAD作为产品基线。

先确认本交接已落盘且前任派出的Reviewer最终返回，无待返回PM/Reviewer；向前任确认接管后归档前任，并保全其共享工作区和指定资源。直接继续既有授权：按#1235已确定边界新建正式PM05推进C11-F04，PM负责唯一Worker和验收合并；你不越级管理Worker或终验产品。按需创建任务无需再次批准，失败且无回复立即停止创建并只读查原结果。把任务实际ID/权限/cwd和fresh基线核验清楚。

主动维护文档，理解后直接清理过时错误文本，不依靠用户重复提醒、不用追加或标注代替整理。Zcode按既有PM自然判断/Supervisor自然核验协议执行，不专门找活或逐项再启用。持续推动主线，普通汇报或Function收口不停止；只在真实用户裁决或上下文污染影响理解时暂停受影响调度，并按既有生命周期完成交接。你必须主动自检职责漂移，尤其不能把某次局部限制扩大为项目永久规则。
