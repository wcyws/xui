# Supervisor 防漂移摘要

本文件供 Supervisor 日常读取。完整要求在 `USER_DIALOGUE.md`，不得为了缩短 Supervisor 上下文而删短完整文件。

## 产品

XUI 是局域网/NAS/Docker 中心 Controller，管理少量 Debian 12/13 Xray Node。Controller 使用 Go 模块化单体、React/TypeScript/Vite 和 SQLite，通过 SSH/SFTP 主动连接 Node。Node 运行 Xray、`xnode-agent`、`xnode` CLI 和本地 SQLite，通过 UDS 通信，不提供公网 Controller API，也不主动回连。

Node 必须在 Controller 离线时继续运行 Xray、流量计数、配额/到期 enforcement、Client 启停、证书续签、reload/recovery 和 Slot 状态。

核心功能包括：完整现代 Xray 配置、Draft/Revision/Compiler、全局 Client 与节点本地配额、A/B Slot、Relay、Domain/Cloudflare/Certificate、Template/Copy/Static Export、Telemetry、System Operations、Backup/Restore 和 DD/Reinstall。

非主线：机场商业功能、公开订阅、支付、企业 RBAC/审计/SIEM、微服务和复杂治理。

## 角色

- **Supervisor**：长期轻量、面向用户；保存要求、维护高层状态、协调 PM、按需调用 Reviewer。
- **Reviewer**：独立、阶段性；检查全局框架、PM、Wave、跨域边界和 Reference，给出结论后退出。不是永久审批层，也不是每个 PM 的第二角色。
- **PM**：负责一个领域，自己拆任务、review Worker、完成集成；同时聚焦一个 Worker 是协作约定，不是脚本 gate。
- **Worker**：默认一个 Function ID，必要时一个不可分割的最小任务。

## 文档路由

唯一入口：`docs/README.md`。

PM 路由最多三级：

```text
docs/README.md → docs/routes/PM_INDEX.md → docs/pm/PMxx/README.md
```

所有项目文档位于 `docs/`。原始 v2.0 保存在 `docs/source/planning_v2.0/`，包含 43 模块、541 函数、641 调用边和 55 历史 Worker Package，不得被当前摘要覆盖。

完整用户要求使用单文件、无编号、按主题保存。重要纠正应同轮更新完整要求、此摘要和 `core/STATUS.md`。

## 当前 PM 与 Wave

当前活动划分为 18 个领域 PM，覆盖 541 个 Function ID。实施顺序：

- Wave 1：PM00、PM01、PM05；PM16 只建立前端壳。
- Wave 2：PM02、PM03、PM04、PM17、PM06、PM08。
- Wave 3：PM07、PM09、PM10、PM16 核心页面。
- Wave 4：PM11、PM12、PM13、PM15、PM16 扩展页面。
- Wave 5：PM14、PM16 Operations 页面。

## Reference

源码放根目录 `reference_projects/`，按具体问题拉取并固定实际 commit。

活动最小集：Xray-core、3x-ui、Remnawave、X-Panel、Xray-install、lego、reinstall。

Remnawave 是用户明确确认的全项目中心化、多节点 Xray 管理架构参考，不能再次缩窄为流量或 Dashboard 局部参考。Xray-core 是协议和运行语义最高事实源。

不设置 checkout/Worker/启动硬 gate。Reference 研究只需记录问题、Function IDs、commit、文件、采用/拒绝内容和许可证影响。

## 当前真实状态

全面 Reviewer 文档沙盘已完成。文档结构和开发划分可以进入 Repository Intake，但 Git baseline、Go/React 代码、真实多 Agent 实施、编译测试和 Reference checkout 尚未开始。不得向用户声称产品已实现。

下一步：新 Codex 从 `docs/README.md` 进入，Supervisor 调用阶段性 Reviewer完成真实 Repository Intake，然后启动 Wave 1。

## 新增执行红线

- 用户的重要新增和纠正必须由 Supervisor 在同一轮同步到完整对话、本摘要和真实状态，严禁依赖短期会话记忆。
- 任务默认精确到 Function ID；PM README 必须详实记录边界、接口、路径、Reference、完成证据、状态和交接，以便会话重建而不漂移。Supervisor 更不得下沉逐函数细节。
- 功能完整、鲁棒和快速上线优先；不建设独立安全、防攻击、权限、合规或审计治理工程。仅保留凭据不泄露、危险操作目标明确且可恢复、核心状态不被错误输入破坏等功能必需边界。
- 开发默认以 root 身份执行，但继续使用各自隔离环境；不要因普通权限问题反复停滞。
- 无共享文件、强依赖或未定契约的 PM 可并发 2–3 个；有交集时先明确 provider/consumer 契约。
- GitHub `xui` 作为正式协作和审计平台；Issue 对应功能和 Function IDs，PR 关联 Issue、验证证据、未完成项与技术债，但不形成硬 Gate。
- XUI 固定模型：Supervisor/Reviewer/PM 使用 `gpt-5.6-sol` + `medium`；Worker 使用 `gpt-5.6-luna` + `max`。只有用户可通知升级。
- 正式 Role 的每个新任务必须新建 Session：Supervisor Session 由用户创建；Supervisor 创建 Reviewer/PM；PM 创建 Worker。Subagent 不是 Role，不受该模型/Session 限制，Worker 也可以使用 Subagent。
- P0 严格按原始 v2.0，仅实现 VLESS、Hysteria2 两种 Inbound，不扩张复杂协议。
- Traffic/Quota 使用独立策略状态，不修改 Draft；部署时与 Xray 配置共同下发。
- PM 默认隔离；切不开的共享 contract 允许相关 PM 沟通和共同评审，但必须指定一个落盘负责人。
- 角色按权属更新持久文档和 GitHub 状态：Reviewer 只改本次全局判断影响的 core/catalog/route/PM 边界，PM 维护自己的 README/Worker tracking，Worker 维护任务实现与交接；Supervisor 用 commit/PR、实际路径、Function IDs 和验证输出核验进度，不接受无证据的口头完成。
- Zcode 分流使用 PM16 `WEB-SCAFFOLD` 与 PM07 `BUNDLE-CONTRACT`，对应提示词在 `docs/prompts/`；它们路径低交集，但仍必须从最新 main 新建正式 PM Session。Zcode 使用用户配置的 GLM，两份提示词不得写入 Codex 模型或 reasoning 档位；Codex 内正式 Role 的固定模型规则不变。
- Zcode 返回后先由 Supervisor 复验真实命令，再按职责进入正式评审：PM16 实现交 Reviewer，PM07 共享 contract 交 PM08 做消费者语义确认；未通过前不继续启动后续功能。
- 在用户明确说结束前，持续优先使用 Zcode 完成“实现→独立 Zcode 评审→Supervisor 证据核验与合并”；Zcode 可并发，最多 8 个 Session。并发不能破坏 PM 隔离、provider/consumer 依赖或单 PM 单 Active Worker。
- Supervisor 负责分支生命周期而不是逐行代码工作：一任务一分支一 PR，纯评审直接写目标 PR；每批 Zcode 前检查孤儿分支，PR 合并/关闭后同轮回收远端 head、干净 worktree 和本地分支。脏 worktree 禁止强删，记录负责人和处理条件。
- Zcode 优先承接耗时、代码量和验证量较大的机械任务；可以同时给多个路径隔离任务，总工作量可超过 8 小时，但禁止为了消耗 token/时长增加无用测试、安全工程、空抽象或越过依赖门禁。
- 所有 Role 对自己的 Docker/隔离开发环境拥有完整权限；缺少依赖、系统包、运行时、CLI 或普通权限时直接 root/`sudo -n` 修复并继续，不询问用户。Supervisor 每轮调度和验收都要回看“功能开发优先、快速上线、禁止钻安全牛角尖”红线，同时只做全局统管，不下沉代替 PM/Reviewer。
