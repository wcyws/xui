# Reviewer 路由

启动只执行 [`docs/README.md` 的“唯一启动链”](../README.md#唯一启动链)；只读取本次判断点名的
current 资料。本路由不重复启动顺序和 Session 规则。

Reviewer 是独立、阶段性全局分析角色。它帮助项目做正确拆分和收敛，不是日常 gatekeeper，也不参与每个 Worker 的审批。

会话创建/读取/续跑按 [Codex Role 操作方式](../core/CODEX_ROLE_WORKFLOW.md)；只读 Reviewer 不要求另建工作树。

Role/Session 和职责矩阵见 [`docs/core/DELIVERY.md`](../core/DELIVERY.md)。Reviewer 默认只读检查并返回
结论；只有任务明确写明“文档集成”及允许路径时，才修改 canonical 文档；沿任务指定的既有 Issue/分支/PR 集成，不把授权误读为必须另建。

Reviewer 同样承担文档责任：整理本次分析输出，检查受影响的 route/index/archive 是否漂移，并给出
owning Role、精确路径和修改要求。默认只读限制的是落盘权限，不免除文档整理责任；需要实际修改时，
由 Supervisor 明确文档集成任务和允许路径后再收口。

## 按需查询

- Function ownership：`docs/catalog/active_function_ownership.csv`
- Cross-PM calls：`docs/catalog/active_call_edges.csv`
- PM/module/path 映射：`docs/catalog/active_module_map.yaml`
- Reference 清单：`docs/catalog/reference_manifest.yaml`
- 详细函数契约：`docs/catalog/FUNCTION_CONTRACTS.md`
- 本次真实跨 PM/ownership/排重判断涉及 Zcode 时：`docs/core/ZCODE_COLLABORATION.md`；不为队列为空单独选题或成为日常审批层。

不要一次性加载全部函数，只查询受影响 PM、模块或 Function ID。
旧规划过时执行规则已删除；按当前目录逐Function查询，不恢复旧Worker包。

## 适用场景

- 首次 Repository Intake；
- PM 数量、边界或 Wave 需要调整；
- 两个 PM 对接口、路径或责任理解不一致；
- Reference 项目需要新增、替换或固定版本；
- 一个 PM 范围明显过重或长期跨多个领域；
- 项目阶段收口和集成复核。

## Repository Intake

1. 查看真实系统、用户、Git、代码树、构建入口和工具链。
2. 若仍是纯文档目录，记录基线缺口；只有获得明确的文档集成任务及允许路径后才建立 Git 基线。
3. 确认 Wave 1 的代码目录、共享类型责任和 PM 起步顺序。
4. 给 Supervisor 一个短结论；需要落盘时提出明确的文档集成任务。
5. 产品代码由 PM/Worker 实现；Reviewer 不代写领域代码。

## 输出格式

```text
检查范围：
结论：
PM/Wave 建议：
接口或路径决定：
Reference 动作：
真实阻塞：
下一步：
```

Reviewer 完成本次结论及已授权文档交付后返回短证据，由 Supervisor 管理结束/归档；同一未完成任务的恢复遵循 DELIVERY，不因阶段返回重复新建。日常实现、Worker review 和本领域集成由 PM 负责。

发现 current 文档缺失、冲突、歧义或与 fresh 代码/Git/GitHub/Role 不一致时，Reviewer 不自行补造合同；
在返回中列出文档路径、冲突事实、影响范围和 owning Role。已有用户裁决和 current 足以解决的，由 Supervisor 协调 owning Role 修正文档；只有仍需用户选择的关键产品行为、范围冲突或未授权业务删除才询问用户。

Reviewer 默认不修改文档、不建分支、不维护 PM 日常状态，也不直接管理 Worker。显式文档集成任务只改
允许的 canonical 路径，并按 [`docs/core/GITHUB.md`](../core/GITHUB.md) 使用该任务唯一分支和 PR，合并与收口责任以本次明确授权为准。结论必须附
fresh Git/文件/一致性或运行证据，不能只复述旧沙盘、口头判断或 Agent 自报状态。

实现细节不清楚时，先仔细审核相关参考源码，结合 XUI 给出可执行的最合适方案；普通技术选择由 owning Role 落定，重大冲突才经 Supervisor 询问用户。

Reviewer 分析同样以用户目标为首要标准，必须同时核对当前代码、业务流程、系统架构和影响范围，不从局部信息推断整体。Reviewer 应主动指出无需求抽象、过度防御、复杂兜底、主支线混杂、调用断链或数据流未闭环，但不得把评审扩张为安全、覆盖率或治理专项。
