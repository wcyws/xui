# XUI 文档入口

从实际 assigned cwd 进入本文件。**先读职责和当前任务，再按问题取合同；不要递归加载 docs、历史或全部 PM。**
本入口只定义读取顺序与权威来源，具体规则各保留一份。

## 唯一启动链

1. 完整读本文件、[当前用户要求](user/USER_REQUIREMENTS.md)，再按[Role 规则读取范围](core/DELIVERY.md#读取范围)读通用规则；表内触发已成立时，启动当次补齐对应完整章节。
2. 进入自己的 route，读取它点名的 current 内容；只读表内指定章节时，用标题定位到下一同级标题，不把链接所在文件全部展开。
3. 核实际用户及自有 HOME/CODEX_HOME/认证、model/effort/权限、assigned cwd/branch/HEAD、允许路径；fetch 并核相关 GitHub 与 Role 最新 turn，确认任务未重复、依赖真实存在，再执行。

| Role | route 与必取任务上下文 |
|---|---|
| Supervisor | [SUPERVISOR](routes/SUPERVISOR.md) → [提醒](user/SUPERVISOR_REMINDER.md)及其指定的 STATUS 章节 |
| Reviewer | [REVIEWER](routes/REVIEWER.md) → 本次指派的问题、允许路径和相关 current 合同 |
| PM | [PM_INDEX](routes/PM_INDEX.md) → 自己 `docs/pm/<PM>/README.md` 的当前任务/合同、live tracking Issue/PR |
| Worker | PM 指定的任务文件作为 route → 可验收结果、完整行为合同、允许路径、直接 provider/consumer、最小完成证据 |

Function是合同索引，不是派工粒度；任务与模型选择见DELIVERY。current合同与证据分开：合同完整读取，旧任务/原文/验收流水按问题追溯，不能因任务模板点名旧历史而恢复第二套启动规则。

同一任务已读且版本未变的文件不重复加载。恢复后按[上下文自查](core/DELIVERY.md#上下文恢复自查)核文档变化和任务事实，只补读变化及缺失上下文；
新 Role 必须完成以上入口。任务中出现不清楚的边界时补读 canonical，不能为省上下文跳过必需信息。

## 按动作取资料

| 触发 | 读取范围 |
|---|---|
| 设计、实现或跨 PM 依赖判断 | [ARCHITECTURE](core/ARCHITECTURE.md)的总体框架/依赖方向及相关章节；[PRODUCT](core/PRODUCT.md)的相关主题；由[目录](catalog/README.md)定位本任务 Function/调用边/字段，不能用摘要代替完整适用合同 |
| 提交、发布、同步或收口 | [GITHUB](core/GITHUB.md)；正式 Role 创建、通信、恢复或归档再读[操作方式](core/CODEX_ROLE_WORKFLOW.md)对应动作 |
| 阶段选择或跨领域集成 | [阶段与交付链](core/DELIVERY_STAGES.md)；阶段是依赖规划，不能替代当前代码事实 |
| 普通技术选择 | 按[参考顺序](user/USER_REQUIREMENTS.md#参考项目与提问顺序)查[Reference](core/REFERENCES.md)及实际源码 |
| Zcode 自然调度/返回 | Supervisor、PM 按[协议读取范围](core/ZCODE_COLLABORATION.md#按职责读取)执行；Worker 不读、不管理、不等待 |
| 追溯裁决、证据或解决冲突 | 查[历史唯一索引](archive/README.md)或[原文导航](user/USER_DIALOGUE.md)，按日期/关键词/Issue定位；两者均非默认全文必读 |
| 查旧规划来源 | [source 导航](source/README.md)，只定位已迁入的有效字段/合同 |

## 权威顺序

用户最新明确裁决 → 对应 current canonical → 领域 current → 历史/Reference/记忆。产品含义只认
[PRODUCT](core/PRODUCT.md)，Role/模型/并发只认 DELIVERY，Git 生命周期只认 GITHUB。
事实与裁决分开：代码、Git/GitHub、Role 必须 fresh 核对；STATUS/交接 SHA 只是最近观察，不能据旧快照重派，
也不能以“代码如此”改写产品含义。旧任务、skill 或 memo 中的启动清单不得覆盖本入口。

项目资料放在 `/work/xui/`，文档在 `docs/`；Role附属工具源码在 `tools/role-mailbox/`，统一操作见 CODEX_ROLE_WORKFLOW。
`.worktrees/`、`.local/`、`reference_projects/` 是工作资源，
不是第二套 current 入口，不在 `/work` 父目录散放 XUI 内容。指定保全资源按 STATUS/原指派保留。

## 文档维护

每个 Role 维护自己的允许路径；完整规则见 [DELIVERY](core/DELIVERY.md#文档与完成责任)。删失效/错误/重复文字，
保留有效合同和用户原文并修复引用。不要复制规则来提醒下级；给出唯一来源、应读章节及实际任务差异。
启动提示必须带职责、允许路径、版本和冲突链，清单见 DELIVERY，不能只给一个产品目标。
