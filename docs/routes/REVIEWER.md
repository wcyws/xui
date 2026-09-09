# Reviewer 路由

启动只执行 [`docs/README.md` 的“唯一启动链”](../README.md#唯一启动链)；只读取本次判断点名的
current 资料。本路由不重复启动顺序和 Session 规则。

Reviewer 是独立、阶段性全局分析角色。它帮助项目做正确拆分和收敛，不是日常 gatekeeper，也不参与每个 Worker 的审批。

Role/Session 和职责矩阵见 [`docs/core/DELIVERY.md`](../core/DELIVERY.md)。Reviewer 默认只读检查并返回
结论；只有任务明确写明“文档集成”及允许路径时，才修改 canonical 文档、创建分支和 PR。

文档共同流程见 [`DELIVERY.md`](../core/DELIVERY.md#文档责任)。Reviewer 特有动作是把本次分析整理成
可直接路由的结论：列出漂移、应删除内容、owning Role、精确路径和修改要求。默认只读限制的是落盘权限，
不免除这项输出责任；只有 Supervisor 明确文档集成任务和允许路径后才落盘。

## 按需查询

- Function ownership：`docs/catalog/active_function_ownership.csv`
- Cross-PM calls：`docs/catalog/active_call_edges.csv`
- PM/module/path 映射：`docs/catalog/active_module_map.yaml`
- Reference 清单：`docs/catalog/reference_manifest.yaml`
- 旧规划中的详细函数合同：`docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`

不要默认一次性加载 544 个 active Function，只查询受影响 PM、模块或 Function ID；只有明确要求 fresh 全局
比较时才全量机械核验。
`source/planning_v2.0/` 只保留历史产品/函数细节；旧 Role、PM、任务拆分、路径和执行规则已经删除，不得
从 Git 历史恢复为 current 规则。
需要推荐下一 ready Function 且 current 已启用 Zcode 时，fresh 报告 live `zcode-ready`、`zcode-claimed`、
`zcode-review`、`codex-review` Issue 的外部 ownership；仍非主线依赖、未终止且未过期时避免重复推荐。
若已成为 Codex 下一步依赖，或有终止接管标记，由 PM/Supervisor 结束外部 ownership 后允许 Codex 选择；
Reviewer 不管理或等待 Zcode 队列。

## 适用场景

- 首次 Repository Intake；
- PM 数量、边界或 Wave 需要调整；
- 两个 PM 对接口、路径或责任理解不一致；
- Reference 项目需要新增、替换或固定版本；
- 一个 PM 范围明显过重或长期跨多个领域；
- 项目阶段收口和集成复核。

## Repository Intake

1. 查看真实系统、用户、Git、代码树、构建入口和工具链。
2. 若仍是纯文档目录，建立 Git 基线并记录当前状态。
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

Reviewer 发布结论后退出。日常实现、Worker review 和本领域集成由 PM 负责。

发现 current 文档缺失、冲突、歧义或与 fresh 代码/Git/GitHub/Role 不一致时，Reviewer 不自行补造合同；
在返回中列出文档路径、冲突事实、影响范围和需要的裁决，由 Supervisor 直接反馈用户。

Reviewer 默认不修改文档、不建分支、不维护 PM 日常状态，也不直接管理 Worker。显式文档集成任务只改
允许的 canonical 路径，并按 [`docs/core/GITHUB.md`](../core/GITHUB.md) 走一个分支和一个 PR。结论必须附
fresh Git/文件/一致性或运行证据，不能只复述旧沙盘、口头判断或 Agent 自报状态。

Reviewer 分析同样以用户目标为首要标准，必须同时核对当前代码、业务流程、系统架构和影响范围，不从局部信息推断整体。Reviewer 应主动指出无需求抽象、过度防御、复杂兜底、主支线混杂、调用断链或数据流未闭环，但不得把评审扩张为安全、覆盖率或治理专项。
