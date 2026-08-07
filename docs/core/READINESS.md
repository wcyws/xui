# 最终 Reviewer 全面沙盘结论

> 历史说明：本文件记录 2026-08-06 文档沙盘。2026-08-07 的真实 Repository Intake 曾发现三个 P0 架构冲突，现已按用户裁决落地；当前 readiness 以 `docs/core/REVIEW_2026-08-07.md` 和 `docs/core/STATUS.md` 为准。

- 评审日期：2026-08-06
- 评审角色：阶段性 Reviewer
- 评审对象：最终文档、角色路由、18 个 PM、541 个 Function ID、641 条调用边、Wave、端到端产品链、7 个 Reference 和原始 v2.0 事实库
- 结论：**文档和开发任务划分可以进入真实 Repository Intake；产品实现尚未开始。**

本结论是 Reviewer 的结构与行为推演，不是脚本式启动 gate，也不表示真实多 Agent、编译、SSH、Xray 或浏览器行为已经完成。

---

## Reviewer 使用的判断顺序

1. 从 `docs/README.md` 作为全新 Agent 进入；
2. 分别模拟 Supervisor、Reviewer、PM 和 Worker 的最小阅读路径；
3. 检查用户要求是否完整保存且 Supervisor 摘要未替代原文；
4. 检查根目录、唯一入口、活动文档和原始事实库；
5. 将 18 个 PM README 与机器 ownership 逐一交叉；
6. 检查 Wave 的可独立起步部分、同 Wave 协作和后续接入；
7. 推演七条端到端产品链；
8. 检查 Reference 数量、使用者、功能问题、源码位置和排除范围；
9. 将 `docs/source/planning_v2.0/` 与用户最初上传的 v2.0 ZIP 逐文件比较；
10. 检查活动方案是否重新引入硬 gate、第二入口或旧角色模型。

---

## 用户要求保全

### 结果

- 唯一有效文件：`docs/user/USER_DIALOGUE.md`；
- 采用单文件、无轮次编号、按主题汇总；
- 保留用户关键原话、纠正原因、产品细节、角色边界、Reference 方式和最终 Reviewer 要求；
- Supervisor 使用 `SUPERVISOR_REMINDER.md`，但发生歧义时必须回到完整文件；
- 完整文件不能再为了缩短 Supervisor 上下文而删除内容。

### 已覆盖的高风险纠正

- Supervisor 不能过重；
- 所有文档必须进入 `docs/`；
- 原始详细切片不能被 PM 摘要替代；
- Remnawave 是全项目中心化、多节点 Xray 管理参考；
- Reviewer 是独立、阶段性角色，不是每个 PM 内部再配一个 Reviewer；
- PM 路由最多三级；
- Reference 源码放根目录 `reference_projects/`；
- 必须说明谁参考、参考什么、是否拉源码和如何记录结论；
- Reference 不能机械做到一 PM 一个仓库；
- 不设置 Worker、Reference 或启动脚本式硬 gate；
- 最终文档必须能让 Codex 直接进入 Repository Intake。

### Reviewer 判断

**通过。** 完整要求与日常摘要的职责已经分离，Supervisor 不需要承载全部细节，同时项目不会再通过删减完整要求来保护上下文。

---

## 文档路由沙盘

### Supervisor

```text
docs/README.md
  → docs/routes/SUPERVISOR.md
    → docs/user/SUPERVISOR_REMINDER.md
      → docs/core/STATUS.md
```

Supervisor 可以在最小阅读集内知道：产品是什么、当前阶段、下一步、何时调用 Reviewer、哪些事情不应自己承担。

### Reviewer

```text
docs/README.md
  → docs/routes/REVIEWER.md
    → 完整用户要求
    → PRODUCT / ARCHITECTURE / DELIVERY / REFERENCES / STATUS
    → PM_INDEX
    → catalog/source 按受影响范围查询
```

Reviewer 不需要一次性加载 541 个函数全文。

### PM

```text
docs/README.md
  → docs/routes/PM_INDEX.md
    → docs/pm/PMxx/README.md
```

每个 PM README 已包含目标、负责/不负责、输入、交付、开发分段、Function 索引、协作、Reference、起步和完成定义。

### Worker

Worker 只需要 PM 提供的一个函数或最小内聚任务说明、相关代码和明确列出的 Reference 文件。

### Reviewer 判断

**通过。** 新 Agent 可以快速定位任务；PM 路由不超过三级；原始事实库和归档不进入默认上下文。

---

## 根目录与活动文档

最终根目录：

```text
xui/
├── .gitignore
├── docs/
├── reference_projects/
└── tools/
```

- 根目录没有第二套 Markdown/CSV 规划；
- `docs/README.md` 是唯一活动入口；
- `docs/source/planning_v2.0/` 是原始事实库；
- `docs/archive/` 只保留非活动说明；
- `reference_projects/` 只用于外部源码；
- `tools/` 仅保留 Skill 安装辅助，不承担项目启动 gate。

### Reviewer 判断

**通过。** 不再存在根级旧 README、旧三角色入口、重复用户目录或多套活动 PM 工作区。

---

## 四角色行为

### Supervisor

长期、轻量、面向用户。维护完整要求和高层状态，按需调用 Reviewer，按能力协调 PM，不管理逐函数工作。

### Reviewer

阶段性全局角色。检查拆分、Wave、跨域边界和 Reference，给出结论后退出；不代写产品代码，也不逐函数审批。

### PM

负责一个领域状态生命周期，自己拆任务、review Worker、完成集成和交接。PM 工作区持久，Agent 会话可重建。

### Worker

默认一个 Function ID；不可分割时处理一个最小内聚任务。Worker 不重划全局 ownership。

### Reviewer 判断

**通过。** Reviewer 没有变成永久管理层；PM 没有被拆成 PM+Reviewer 两个角色；文档边界不是僵硬 ACL。

---

## PM 划分复核

### 总体结果

- PM：18 个，编号 PM00–PM17 连续；
- Function ID：541 个，唯一归属；
- 调用边：641 条，其中跨 PM 边用于识别协作关系；
- 最小 PM：16 个函数；
- 最大 PM：43 个函数 / 127 Points；
- 全部 PM README 与机器 ownership 一致。

### 关键边界

- PM00/PM01：Controller 与 Node 平台基础分开；
- PM02/PM03：Node/Credential 与 SSH/Bootstrap 分开；
- PM04/PM17：Client/Binding 与 Draft/Revision 分开；
- PM05/PM06：Xray 模型语义与 Compiler 分开；
- PM07/PM08：Controller 部署编排与 Node Apply 分开；
- PM09/PM10：观察状态与本地 enforcement 分开；
- PM11–PM15：Relay、Certificate、System、Recovery、Template/Export 为独立完整领域；
- PM16：统一 Web UI，按里程碑恢复 Agent 会话，避免四个微型 UI PM。

### 对较大 PM 的判断

- PM09 的 42 个函数围绕 Event、Metrics、Snapshot 和 Dashboard Read Model，属于同一观察状态链；
- PM10 的 43 个函数围绕 Counter、Delta、Quota、Expiry 和本地 Enforcement，属于同一改变状态链；
- PM12 的 39 个函数围绕 Domain、Cloudflare、ACME 和 Node Certificate Autonomy，交付物和状态生命周期一致。

继续拆分会增加跨 PM 接口和会话恢复成本，当前不建议再拆。

### Reviewer 判断

**通过。** 当前没有横跨全项目所有 Repository 的长期 PM，也没有只有几个薄页面的微型 PM。

---

## Wave 推演

### Repository Intake

Reviewer 检查真实环境、Git、工具链和已有代码，建立文档/工具基线，更新状态后退出。产品代码由 PM/Worker 实现。

### Wave 1

- PM00 Controller Platform；
- PM01 Node Platform；
- PM05 Xray IR/Protocol；
- PM16 仅建立前端壳和 mock API 边界。

PM00 先明确 Go module 和最小 result/error/task 契约，PM01、PM05 可并行；PM16 不等待后端。

### Wave 2

- PM02 Node/Credential；
- PM03 SSH/Bootstrap；
- PM04 Client/Binding；
- PM17 Draft/Revision；
- PM06 Compiler；
- PM08 Node Xray/Slot/Apply。

同 Wave 协作已拆开：

- PM02 先做 Credential 数据和安全引用，PM03 先做 Transport；连接测试后接；
- PM17 先做 Draft/Revision Repository，Validation/Preview 后接 PM05/PM06；
- PM08 先做 Slot Repository 和 Xray Process；Bundle Apply 后接 Compiler 产物，并必须等待 PM07 提前落盘的最小 Bundle contract。

### Wave 3

- PM07 Controller Deployment；
- PM09 Telemetry/Dashboard；
- PM10 Traffic/Quota/Autonomy；
- PM16 核心 UI。

PM10 先做 Counter/Delta，Enforcement 后接 PM08，中心展示后接 PM09；不会因同 Wave DTO 尚未完成而整体阻塞。

### Wave 4

- PM11 Relay；
- PM12 Domain/Certificate；
- PM13 System Operations；
- PM15 Template/Export；
- PM16 对应页面。

### Wave 5

- PM14 DD/Reinstall/Restore；
- PM16 Operations UI。

### Reviewer 判断

**通过。** Wave 顺序先打通 Node 接入和 Xray 部署主链，再实现自治、扩展和恢复；同 Wave 依赖有可独立起步部分。

---

## 端到端产品链推演

### Node 接入

```text
PM16 → PM02 → PM03 → PM01 → PM09
```

Node 不主动回连；Bootstrap 后通过 SSH/IPC 获取状态。

### Xray 编辑和部署

```text
PM16 → PM17 → PM05 → PM06 → PM07 → PM03 → PM08
```

Web 不拼 JSON；Compiler 不连接 SSH；Controller 规划部署；Node 执行 A/B Slot 原子应用。

### 流量、配额和到期自治

```text
PM10 → PM08 → PM09 → PM16
```

Enforcement 在 Node 本地，Controller 只配置和展示。

### Domain 和 Certificate

```text
PM16 → PM12 → PM03 → PM12 Node ACME → PM08 reload → PM09
```

首次策略由中心下发，续签由 Node 自治。

### Relay

```text
PM16 → PM11 → PM05/PM06 → PM07/PM08 → PM09
```

### Template、Copy 和 Export

```text
PM16 → PM15 → PM04 → PM17 → PM05/PM06
```

静态/LAN 导出，不扩张为公网订阅商业系统。

### DD 和恢复

```text
PM16 → PM14 → PM03 → PM01 → PM08/PM12/PM10
```

### Reviewer 判断

**通过。** 主要用户能力都能追踪到明确 PM，Controller/Node/Compiler/UI 边界没有被混在同一角色。

---

## Reference 落实复核

### 活动最小集

1. `XTLS/Xray-core`；
2. `MHSanaei/3x-ui`；
3. `remnawave/panel`；
4. `xeefei/X-Panel`；
5. `XTLS/Xray-install`；
6. `go-acme/lego`；
7. `bin456789/reinstall`。

### 落实方式

- 源码位置：`reference_projects/<owner>__<repository>/`；
- 不一次性拉取全部仓库；
- PM README 已直接写明功能问题、项目和参考内容；
- Manifest 写明使用者、范围、排除范围、何时 clone、候选 commit 和 checkout 状态；
- 实际研究记录 commit、Function IDs、文件、观察、采用/拒绝内容和许可证影响；
- 不设置 checkout 审批脚本。

### 权威关系

- Xray-core 高于面板实现；
- 3x-ui 用于现代字段、round-trip、Client 和 UI 查漏；
- Remnawave 是用户确认的全项目中心化、多节点管理参考，不能缩窄为流量局部；
- X-Panel、Xray-install、lego、reinstall 只用于对应专项问题。

### 当前状态

Reference 尚未实际 clone，Manifest 中 `pinned_commit` 为空、`checkout_status` 为 `not_cloned`。这符合“具体问题进入实现时再拉”的要求，不是遗漏。

### Reviewer 判断

**通过。** 7 个项目数量合理，功能映射已落实到 PM，不存在为了每个 PM 强行分配一个无关仓库的问题。

---

## 原始 v2.0 保全

将 `docs/source/planning_v2.0/` 与用户最初上传的 `xui-doc-v2.0.zip` 解压内容逐文件计算 SHA-256：

- 文件数：23 / 23；
- 缺失：0；
- 多余：0；
- 内容差异：0。

原始 43 模块、541 函数、55 Worker Package、调用图和原始 Wave 均被保留。当前 18 PM 只是活动 ownership 视图。

### Reviewer 判断

**通过。** 当前文档没有用 PM 摘要替换原始事实库。

---

## 硬 Gate 复核

活动入口、角色路由、核心文档、PM README 和 Skill 中：

- 不依赖校验、Worker 创建或 Reference checkout 脚本；
- 不使用 PASS/FAIL 作为项目启动门；
- Reviewer 不审批每个函数；
- Worker 和 Reference 依靠清晰文档与模型判断。

Reviewer 为本次沙盘使用的临时一致性检查不进入项目运行流程。

### Reviewer 判断

**通过。** 文档没有重新引入用户已否定的脚本式硬 gate。

---

## 仍需真实实施验证的风险

以下内容只有产品代码开始后才能验证：

- Go module、SQLite driver 和 migration 实现；
- React/Vite 真实代码结构；
- PM00 共享契约是否保持最小；
- PM07/PM08 Deployment Bundle 是否稳定；
- PM09 Snapshot 与 PM10 Traffic DTO 是否出现重复；
- SSH/SFTP、UDS、systemd 和 Debian 行为；
- Xray 目标版本字段、配置测试、Stats/API 和 reload；
- A/B Slot 失败恢复；
- Controller 离线期间的流量/配额/证书自治；
- ACME、Cloudflare 和 DD/Reinstall 的真实系统行为；
- Reference 实际 checkout、许可证和研究结论；
- 浏览器端关键产品流程。

这些风险不是当前文档启动 gate。相关 PM 在真实实现中记录，出现全局 ownership 或架构冲突时再调用 Reviewer。

---

## 最终结论

当前文档已经满足：

- 唯一入口和最小角色路由；
- 完整用户要求与 Supervisor 摘要分离；
- 四角色职责明确；
- 18 个 PM 的边界和开发分段可执行；
- 541 个函数唯一归属；
- 641 条调用边保留；
- Wave 和七条产品链闭合；
- 7 个 Reference 有明确使用方式；
- Remnawave 全局参考地位明确；
- 原始 v2.0 完整保全；
- 没有活动硬 gate；
- 当前状态诚实标明产品代码尚未开始。

**建议下一步：将本包放入 Codex，从 `docs/README.md` 进入，Supervisor 调用阶段性 Reviewer完成真实 Repository Intake，然后启动 Wave 1。**
