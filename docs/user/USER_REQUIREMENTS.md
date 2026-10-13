# XUI 当前有效用户要求

本文件保存持续适用于各轮 Supervisor、Reviewer、PM 和 Worker 的硬约束，不随 Function 收口或会话交接失效。
动态全局状态只在 [STATUS](../core/STATUS.md)，产品细节只在 [PRODUCT](../core/PRODUCT.md)。
用户原文经[索引](../archive/README.md)按需追溯；旧任务、接管记录不得覆盖当前要求。

## 工作原则

- 最短路径完成明确需求，保持主流程清楚、修改最小、调用与数据流闭环；先理解代码、业务目标和影响，再用证据验证假设。
- 不扩大范围，不自行决定关键业务行为。新增逻辑、机制或测试必须对应本次明确需求、完成它所必需的直接依赖或已观察到的具体问题；仅以“可能更安全/更健壮”为由不加入。禁止无需求抽象/配置/扩展、理论性校验、无限重试、多层异常捕获及低概率复杂兜底。
- 功能交付优先，测试只证明当前明确行为。所有 Role 不得逐层追加安全、鲁棒性或错误穷举要求；不做覆盖率、全量 lint、形式 Gate、安全攻防、合规或审计专项。独立验收是独立判断最小功能证据，不默认重做下级的全部探索和测试矩阵；证据足够即收口，不继续为低概率情况补强。最低安全边界仍是凭据不泄露、错误输入不破坏核心状态、危险目标明确且可恢复。
- 不用 fake/mock/no-op provider、空 schema/policy 或文档声明冒充可运行能力。未完成债必须由用户或冻结合同明确允许，并有退出条件。
- 删除业务代码、fallback、备用或降级流程前，向用户说明作用、原因和影响并确认。历史兼容代码首次确认保留/删除策略；之后同类删除仍逐次说明内容和影响。已批准范围见下方产品裁决索引，不重复请示，也不扩大授权。
- 对用户说清实际能力、缺口和需要决定的事项；证据用链接，避免只堆 Function ID/术语。量化进度说明分母、来源与局限，不把实现覆盖当用户流程完成率。

## 文档与事实边界

- 文档是正式交付工作，必要耗时不视为浪费；功能优先不减免 [DELIVERY文档责任](../core/DELIVERY.md#文档与完成责任)。
- 当前任务或恢复都核真实 Role/Git/GitHub/代码，不重做已交付工作，不从旧停止/交接要求推导本轮停令。
- 文档禁止流水账和直接追加；[用户确认的工作方式](../archive/2026-10-09_USER_DOCUMENT_CLEANUP.md)由 [DELIVERY](../core/DELIVERY.md#文档与完成责任)统一规定修改前、修改中和收口动作，原文保全与在途同步也在该处定义。
- 通用启动文件保持精简；职责、权限、模型、并发、生命周期、删除确认、文档同步等防漂移边界不能省略。规则只保留一个来源，历史和业务细节按问题读取，不每次通读索引或重建历史。
- 阅读/审核按实际范围报告；目录扫描、ID计数、抽样不是全文审核。上下文开始影响判断时按 [Supervisor交接](../routes/SUPERVISOR.md#持续推进与交接)处理。
- 使用当前 Linux 用户自己的环境与认证；共享 main 正常同步远端，不覆盖他人未提交成果，不清理明确保全的 worktree/ref/bundle。项目资料和工具/缓存归项目目录；移动前核归属、用途、引用与运行影响，修复并验证，不触碰其他项目。
- 节点测试/真机操作优先使用[用户提供的测试虚拟机](../archive/2026-10-12_USER_NODE_TEST_VM.md)模拟外部供应商节点，避免自行搭建同类环境。该 VM 用途不限，已授权任意破坏性操作、清空或重装，无需另行确认；当前开发测试的中心控制台保持本地，最终部署按 [PRODUCT](../core/PRODUCT.md#controller-运行与交付裁决)。需要多台 VM、外部重装或无法自行完成的操作时联系用户。连接凭据从本机受限文件取得，不写入 Git/GitHub；实际环境使用前核验。
- 用户为 Controller Docker 构建提供[宿主 `10.1.2.3/wcyws`](../archive/2026-10-13_USER_CONTROLLER_DOCKER_HOST.md)，有 sudo，但仅允许修改 `/volume2/docker/test/` 内任意内容，宿主其他位置全部只读。构建、运行、缓存和临时文件均须遵守此边界；工作目录或 bind mount 位于 test 不代表 Docker daemon 的其他写入获准。此权限与 `10.1.2.22` Node 测试 VM 的任意用途授权分开，sudo 不放宽范围；密码和完整原文只存本机受限 profile，不进入 Git/GitHub 或 Docker context/image。

## Role 与委派原则

职责、模型、并发、权限、新建/恢复与生命周期唯一见 [DELIVERY](../core/DELIVERY.md)；操作见
[CODEX_ROLE_WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)。普通任务选择、执行、环境修复与收口自主完成，
不逐项请示；用户只与 Supervisor 对话，关键产品行为、范围冲突或未授权业务删除才经 Role 链请用户裁决。
Supervisor 集中判断能力目标和关键路径，PM 对可验收结果的集成负责并管理 Worker，Reviewer 按需独立判断；不得用辅助 agent 冒充正式 Role。所有 Role 在派遣、冻结、范围变化和收口时按 [DELIVERY 的决策边界](../core/DELIVERY.md#任务决策与完成边界)核对职责、框架、产品 spec 与当前任务，不能以已读、上级已冻结或历史惯例代替实际符合。
有可执行工作时自主推进；[本轮用户纠偏](../archive/2026-10-08_ROLE_CLOSEOUT_SIMPLIFICATION.md)明确省token不是禁止必要的收尾短等。消息分类、等待与接续唯一见[DELIVERY](../core/DELIVERY.md#空闲等待与唤醒)。
Role工具属于XUI附属产品，源码及运行资源归项目，不保留外部独立项目；所有Role的指令、回执、摘要、事件、暂停与交接使用统一操作入口，管理与验收责任仍由DELIVERY定义。

## 参考项目与提问顺序

1. 先实际读适用参考项目的源码、模板和调用流程。优先已登记 [Reference](../core/REFERENCES.md)，不足时定向查同类项目；本地无缓存不等于无参考，不能只读 README 或凭印象。
2. 结合 XUI 目标和已决要求自主择优；记录 commit、文件及采用/不采用原因。参考方案不同不自动成为产品冲突，不因功能更多而扩范围，不因合同未写实现细节就要求用户设计。
3. 查后仍有用户必须取舍的冲突、没有适用参考或无法决定时，带证据、具体选择与影响沿 Worker→PM→Supervisor 或 Reviewer→Supervisor 上报。不得借参考绕过业务删除确认。

## 产品与交付裁决

以下为定位入口，完整适用语义必须读 PRODUCT 对应章节，不能只据本索引开发：

- [产品范围与架构](../core/PRODUCT.md)：P0 Xray-only、Core外围管理、中心保存与单配置应用、原始业务范围和非目标。
- [高级配置与用户身份](../core/PRODUCT.md#高级配置与用户身份)：raw patch 与受管理用户身份边界。
- [中心保存与节点应用](../core/PRODUCT.md#中心保存与节点应用)：保存、Push、节点运行确认及失败恢复各自含义。
- [两层流量与限制](../core/PRODUCT.md#两层流量与限制)、[清零语义](../core/PRODUCT.md#流量计数清零语义)：节点 A/跨节点用户 B、离线继续服务/恢复补账、迟报当前周期和历史/raw保留。
- [Agent配置](../core/PRODUCT.md#agent-配置合同)、[Core扩展](../core/PRODUCT.md#core-扩展边界)：唯一配置来源与明确不支持边界。
- 已批准并交付的业务删除只覆盖 Bundle Slot字段/暂存切换、N08-F02的A/B校验与直接消费者，以及N03-F07/F08、N07-F01、N02-F10、N10-F03的旧A/B状态和slot.list兼容；不重问、不重做，范围外另确认。历史migration、其他state/计数/raw baseline、文件/二进制和失败恢复继续保留。精确证据见[运行状态迁移](../core/REVIEW_2026-09-13_RUNNING_STATE.md)及其[原文索引](../archive/README.md)。
- 本轮另经用户明确批准：N06-F05 `applyFullAllowed` 重建后重复热删拒绝 VLESS 的旧循环可改为读取真实用户集合/核 boot 后报告；日常 F06/F07、Node A F10 和真实错误/部分结果保留。仅此一项，不扩大到其他业务或备用流程；[原文与授权](../archive/2026-09-28_USER_F05_INPUT_TAKEOVER.md#删除确认时的用户表达)。
- Zcode 公开异步接口已启用；Supervisor/PM 自然履职，规则只在 [ZCODE_COLLABORATION](../core/ZCODE_COLLABORATION.md)。不能从旧记忆中的停用状态或空队列推导停止主线。

## 当前接管与文档维护

当前工作段和暂停限制只取 [STATUS](../core/STATUS.md#当前协调与工作方式)，优先于下述持续推进授权。

用户[2026-10-03 新轮授权](../archive/2026-10-03_USER_AUTOMATIC_RESUME.md)要求最大程度自动推进；普通技术先查参考项目，确实无法确定且涉及架构或必须由用户决定的业务事项才询问。Role 框架在实际工作中自评，观察记入项目 `.local/` 临时文件，不另建常驻审核层。业务删除仍遵循既有确认边界。

未另行限定时持续推进并按 Supervisor route 自动交接；用户明确手动交接时仅约束该轮，不延伸为后续停派规则。[2026-10-09 用户原文](../archive/2026-10-09_USER_AUTO_RESUME_CORRECTION.md)再次明确恢复项目自动推进与交接，#1978 的历史手动暂停不约束后续任务，不要求重复批准。用户[2026-10-07 无人值守授权](../archive/2026-10-07_USER_UNATTENDED_CONTINUATION.md)明确后续不值守，实查 Reference 仍无法自主解决且需要用户裁决的停顿点才请求用户；继任承接持续授权。自动推进原文见[本轮接管与自动推进](../archive/2026-09-27_USER_AUTOMATIC_CONTINUATION.md)，历史手动交接原文见[功能优先与职责持续生效](../archive/2026-09-27_USER_FUNCTION_FIRST.md#第八条原文)；账号切换与原对话继续按[DELIVERY](../core/DELIVERY.md#账号切换与原链恢复)区分，最新[三种情形及全链实施授权原文](../archive/2026-10-04_USER_ACCOUNT_MIGRATION.md)为来源；额度中断的历史接管原文见[额度中断接管](../archive/2026-09-28_CREDIT_LIMIT_TAKEOVER.md)；动态指派和完成边界只见STATUS。
工具开发与纳入项目的原文见[Role工具集成](../archive/2026-09-24_USER_ROLE_MAILBOX.md)。角色重组、模型范围与新turn升档见[原文](../archive/2026-10-02_USER_ROLE_FRAMEWORK.md)，执行只认DELIVERY，动态生产安排见STATUS。其他重要近期裁决：[功能优先与职责持续生效](../archive/2026-09-27_USER_FUNCTION_FIRST.md)、[模型矩阵更新原文](https://github.com/wcyws/xui/issues/1699)、
[独立会话工作方式](../archive/2026-09-24_USER_ROLE_WORKFLOW.md)。它们是来源证据，执行只读 current。

[2026-10-03 重要事件推送与静默监管](../archive/2026-10-03_USER_ROLE_EVENT_PUSH.md)已实现，并按后续用户授权完成共享入口、生产消息箱迁移和项目级检查部署。当前事件/检查点/暂停语义只认DELIVERY与操作文档；部署不自动解除生产暂停。授权原文、启用范围及首轮/整夜核查见[部署记录](../archive/2026-10-03_ROLE_EVENT_PUSH_DEPLOYMENT.md)。

## 未决事项

产品未决项只在 PRODUCT 或 owning PM 的当前任务中保存；出现会改变业务含义的选择时沿 Role 链上报，不能从旧 source 或代码反推授权。
