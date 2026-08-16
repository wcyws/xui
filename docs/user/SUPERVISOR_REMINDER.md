# Supervisor 防漂移摘要

本文件供 Supervisor 日常读取。完整要求在 `USER_DIALOGUE.md`，不得为了缩短 Supervisor 上下文而删短完整文件。

**当前职责分线（2026-08-16）**：Codex 产品主线与 Zcode 线由两位独立正式 Supervisor 分别负责，
互不干扰、互不 gating。当前产品 Supervisor Session 为
`01a0090d-a73a-71e0-9ac8-db428e351c65`，只管理 Codex Reviewer/PM 链；Worker 只能由所属 PM 管理。
产品线仍不得读取或管理 live Zcode task/Session/branch/worktree/队列/Reserve，不得审核、等待、修改、
合并、关闭或回收 Zcode 工作，也不得因 Zcode 状态暂停。用户已于 2026-08-16 授权唯一例外：产品
Supervisor/Reviewer/PM 可按需只读消费已由 Zcode Supervisor 验收并合入 accepted mailbox 的成果、
receipt 和对应 closed Issue/merged PR；读取前核对 frozen source/base 与当前代码漂移。Zcode
Supervisor 继续独占 mailbox 写入和生命周期，不介入产品 Role 链。

**当前产品链（2026-08-16）**：fresh/live gate GREEN；`gpt-5.6-sol / medium`、当前用户 `capi` 自有
HOME/CODEX_HOME/GitHub、danger-full-access、approval never、cwd `/work/xui` 均已核验。N03-F03
`WithStateTx(db, fn)` 产品 PR #596 已以 merge commit
`84b9e6f013fbbca5b371f21272b3258927c725da` 合入，Issue #595 CLOSED；Supervisor terminal
Standards/Spec `0/0`，merged-main focused tests fresh PASS 6/6，rollback-failure 与 panic rollback/re-panic
各自 ×20 PASS。PM01 docs-only closeout PR #597 已以 merge commit
`0d988e615528ef0d170a1899b7f8571f967a1a3e` 合入。PM01 Session
`01a00913-3594-73e3-9061-4c46cff2608d` 与 Worker
`01a00915-6820-75e1-aadb-5dbcd852a42d` 均已归档，worktrees 与产品/closeout branches 已安全回收。
当前正式产品链只有 Supervisor `01a0090d-a73a-71e0-9ac8-db428e351c65` active，无 Active Reviewer、PM
或 Worker。下一步重新做有界 live dependency review；N03-F03 只提供 caller-owned Node state DB 短事务
seam，禁止扩张或声称 N08-F04 policy/schema、Node apply 或用户可达能力完成。

**当前 Zcode 快照（2026-08-16）**：Batch K #577 的 #578–#584 已由 Supervisor 对 fixed heads
独立重跑 allowlist、pins、source checks、negative gates、independent verification 和双重 deterministic
rebuild，七项 Standards/Spec 均为 0/0；PR #592/#588/#589/#587/#590/#591/#593 已顺序合入，accepted
mailbox 为 `d017ba389e77afcd034d092b87fac38c628c80c5`，任务与批次 Issue 已关闭，branches 已回收。
live 队列 `claimed/review/ready/codex-review=0/0/0/0`。最新 main 只新增产品 Function N03-F03，不解锁
Reserve，也不值得制造立即过期的 lineage/browser refresh；因此当前 Zcode 可执行剩余任务为 0，另有
5 个未解锁 Reserve #287/#288/#289/#291/#292。库存没有数量上限，但没有合格任务时允许为空，禁止
busywork。进度必须三项并列：产品 Function 45/541 = 8.32%（117/1598 points = 7.32%），Zcode 已
准入唯一 Task 125/125 = 100%；临时等权综合为 170/666 = 25.53%。Zcode 不替代 production Function。

**Zcode 消费方式**：一次性长期只读桥接已经授权，用户无需以后逐 Task 提醒。产品 Codex 在具体问题
相关时可主动读取 accepted mailbox 中已验收成果，用于导航、provenance、复算和减少重复调查；它们
不会自动进入 build/runtime。产品角色必须核对 frozen source/base 与当前代码漂移，不能读取或管理
live 队列、Reserve、Session/worktree、未验收 branch/head，不能写 mailbox、替 Zcode review/merge、
等待 Zcode 或把 sidecar 设为 gate。真正迁入 `main` 仍需正式 PM/Function 任务重新验收。

**Zcode 高并发最终模型（2026-08-16）**：用户明确 Zcode 用量接近无限、并发高，但容易语义漂移、
只修表面、返工和修复不完整。额度不换自治权，换任务隔离、双 Checker、negative control 和可丢弃
候选包。允许 M mechanical sidecar、E evidence/reproduction、C mailbox-only candidate implementation；
C、返修、Bug reproduction 和重要 E 使用互不读取结论的 fresh Spec Checker + Evidence Checker，必须
证明父 head 失败、子 head 通过、root chain 闭环且无硬编码/吞错/放宽断言。默认最多两轮 repair，
重复 root finding 或预算耗尽即单项熔断。库存和并发不设人为数字上限，但路径/合同/conflict keys 必须
互斥，claim/status 串行且单一 Controller 必须可靠维护 ledger。Zcode 不直接写 `main`；产品 PM 只对
accepted candidate 做一次零等待查找与重新验收，未命中或漂移立即继续自己的实现。当前该方案尚未
自动产生 ready task，队列仍为 0，5 个 Reserve 仍未解锁。

**协议激活状态**：canonical 方案已由 PR #602 合入
`main=5b06579e14040b29895dd052831e7807033184ab`；mailbox 执行手册已由 PR #603 同步，当前 accepted
mailbox 为 `ac04170c308377dd9aa4d2938c8e6d54fb9c639b`。此前 `d017ba3...` 仍是 Batch K 完成时的历史
accepted head，不再是当前 mailbox head。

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

## 历史状态记录（非当前调度指令）

当前事实只认本文件顶部“当前职责分线/当前产品链/Zcode 消费方式”与
[`../core/STATUS.md`](../core/STATUS.md) 顶部、`## 下一步`。以下内容仅保留历史审计，不得作为当前
Role、队列、handoff freeze、候选或“忽略 Zcode”指令。Repository Intake、Wave 1 首批基础能力和若干
Wave 2 最小切片已有真实 Go/React 代码、GitHub PR 与 fresh 验证，但完整产品主链仍远未闭合。

**2026-08-13 NEW SUPERVISOR LIVE GATE**：当前正式 Supervisor Session
`019ffbbf-c8a2-7330-b17b-f1ff0ec51fa5` 已完成 fresh/live gate并判定 GREEN；当前用户、HOME、
CODEX_HOME、GitHub auth、full access 与主 worktree均符合要求，fresh fetch 后
`HEAD == main == origin/main == 7c05d38bc69fc5c30bdf2370bc59b2f4db46b04e` 且 clean。PR
#328/#334/#338/#378/#379 均 merged，Issue #320/#337 closed；PM00、PM06 与对应 Workers 均
`notLoaded`，已知 worktrees/branches 已回收。Node composition 与 transport focused tests fresh PASS。
有界依赖复核未发现跨 PM ownership 冲突，因此不创建 Reviewer；唯一候选为 PM06 `C14-F05`
preflight，只允许消费当前 typed XHTTP surface 与 C14-F03。若 side/signature 或当前字段不足，PM 不得
创建 Worker或伪造 renderer。当前仍完全不读取、枚举、审核、等待、修改、归因或回收 Zcode。

`C14-F05` 正式 PM06 preflight 已返回 blocker：现有 XHTTP typed surface 与 exact Xray 无 side 差异，
且 JSON return/failure type与空 mode canonical wire均未冻结；PM未创建Worker/Issue/branch/PR，Session与
worktree已归档回收。下一唯一候选改为 PM02 `C01-F09 NodeRepo.Delete(ctx,nodeID)` repository leaf：
依赖均已存在，无跨 PM/shared contract或产品裁决缺口，并直接解除 C03-F03 的 repository前置。

**2026-08-14 C01-F09 COMPLETE**：产品 PR #413 accepted head `1dd96c647577eb6e228d83bdc50b7f282fc3afd5`
已以 merge commit `b57c1b21c8af5377bf033f58552f66a8dbbee90d` 合入，Issue #407 closed；Supervisor
terminal Standards/Spec `0/0`，merged-main focused Delete test fresh PASS。PM02 closeout PR #421已以
merge commit `995208b6cd9a94cb90fa1fbfdc3591441f3d753b` 合入。PM02/Worker Sessions、worktrees与
产品/closeout branches均已归档或回收，当前仅Supervisor active。该能力只完成repository leaf；
C03-F03产品删除语义与HTTP/router/process仍未完成。

**2026-08-13 ACTIVE DELIVERY（Node create composition 与 transport validation 已完成）**：当前正式 Supervisor
Session `019ffb4d-7c41-7043-9da9-704dac482b89` 已从 handoff freeze 完成 live gate，并交付
PM00 `C02-F01 + C00-F04` 有界 correction。产品 PR #328 accepted head
`80037b60605a1e99e3b39fb4225ba1b90afa0348` 已以 merge commit
`5f24fc2cec4c09cb6507ebf47ffe017f06c5a439` 合入；Issue #320 closed；PM00 docs-only closeout
PR #334 已以 merge commit `1365cf828f4233fddcfac5cb11b4ad36b4c46724` 合入，tracking #17
保持 open。真实链现为 `BuildController -> real Node repository/NodeCreator -> Services ->
BuildRouter -> C02-F09`，exact `POST /api/v1/nodes` 已注册且 construction `route_count=7`；
Supervisor exact-head 与 merged-main router/app/Node focused tests fresh PASS，Standards 0 / Spec 0。
PM00/Worker Sessions 均已归档，所属 worktrees 与本地/远端产品/closeout branches 已安全回收。
随后 PM06 `C14-F03 ValidateTransport(kind, config)` 产品 PR #338 accepted head
`3282bb765bee82a15713bfdee73cafa72257271c` 已以 merge commit
`f9a5faadc7c6e7af7a82b81236831d7405444a7c` 合入，Issue #337 closed；docs-only closeout PR #378
已以 merge commit `c3b64c131016033eb8239ce69698cdf32cfc066a` 合入。该纯内存 provider 只验证 C14-F01
现有五种 typed transport arms，冻结 XHTTP/Hysteria 边界与 deterministic findings，不扩 XMUX/types，
不渲染 Xray JSON。Supervisor Standards 0 / Spec 0，merged-main focused transport test fresh PASS；
PM06/Worker Sessions 均已归档，worktrees 与 branches 已安全回收。当前
`main == origin/main == c3b64c131016033eb8239ce69698cdf32cfc066a`，本 Codex 正式链只有 Supervisor
active，无 Active Reviewer、PM 或 Worker。`C00-F05`、cmd/process、HTTP server、polling 与
C14-F04..F08 renderer 仍未完成，不能声称用户可达 REST 或最终 Xray JSON；下一步先有界复核当前
依赖图，选择一条不依赖现有产品裁决缺口的最小主线。该段是 2026-08-13 历史快照，当时产品线继续
完全不管 Zcode；现行 accepted-mailbox 窄只读例外以本文件顶部“Zcode 消费方式”为准，live Zcode
仍不得触碰或成为 gate。

截至 2026-08-13，Codex 的 C05-F03 产品 PR #294 与 PM03 closeout PR #295 已合入
`main`（最新 closeout merge `bd63492bff9fed88463a941d4a8b941822988318`），merged-main
focused `go test -count=1 ./internal/controller/sshtransport` PASS。Zcode 已提交 PR #193 与五条 repository stacked chains
（PM04、PM17、PM15、PM11、PM12，共 33 个 Function PR），全部仍待 Codex 审核，不算已完成
能力。PR #193 复制整套 `docs/` 会形成第二入口，禁止直接合并；`zcode_docs` 只留在 mailbox
分支，自动交互按 `core/ZCODE_COLLABORATION.md` 执行。正式 Supervisor Session
`019ffa4b-247c-7c53-9cfd-88c6769ca745` 已完成 live 移交验收并判定 GREEN；PM06 C14-F01 产品
PR #300/#301 与 C15-F06 产品/closeout PR #306/#307 已合入，对应 merged-main focused
transport/security tests fresh PASS；全部 PM06/Worker Session 已归档回收，当前只有 Supervisor
Active，无 Active Reviewer/PM/Worker。前任 Supervisor 已停止调度且 live 状态为 `notLoaded`，
当前已恢复 Active Delivery，下一步先做一次有界的阶段性全局依赖复核。C05-F02 仍受 concrete
host-key trust 与 pool/context/lifecycle 合同阻塞，C22-F02/F01、NodeSnapshot DAG、C00-F05
与用户可访问 REST/process 仍未闭环。

Zcode 五链 intake 已完成正式 Reviewer 审核：PM11 repository slice PASS；PM04 因 Client
受控删除/Binding inbound 关联、PM17 因 Save 返回态与 revision 归属、PM15 因缺
TemplateVersion append、PM12 因 Cloudflare token 明文存取/list projection 与 event contract
不符而 RED。五链合成编译/测试/vet 通过，但 3001–3010 未接入 production migration
composition。Codex 不等待这些返修；详见 `core/REVIEW_2026-08-13_ZCODE_STACKS.md`。

## 新增执行红线

- 用户的重要新增和纠正必须由 Supervisor 在同一轮同步到完整对话、本摘要和真实状态，严禁依赖短期会话记忆。
- 任务默认精确到 Function ID；PM README 必须详实记录边界、接口、路径、Reference、完成证据、状态和交接，以便会话重建而不漂移。Supervisor 更不得下沉逐函数细节。
- 功能完整、鲁棒和快速上线绝对优先；任何钻牛角尖、非核心最优化或延迟功能推进的行为都不允许。测试采用证明当前明确功能的最小、最简集合，不做与功能无关的测试或覆盖率工程。安全只保留凭据不泄露、危险操作目标明确且可恢复、核心状态不被错误输入破坏等最低功能边界，其余安全、攻击防御、权限治理、合规和审计专项一律不做。
- 代码红线：主流程与支线分离，以最少且清晰的代码实现正确业务；优先当前明确需求和最小修改，保持现有架构与风格。禁止无需求抽象/配置/扩展机制、过度防御、无限重试、多层异常捕获、理论性输入校验和低概率复杂兜底。
- 分析红线：开发、调试、逆向前同时核对代码实现、业务流程、系统架构、影响范围和用户目标，并以用户目标为首要标准；信息不足时建立最小业务假设，用代码、工具或上下文验证后调整，确有产品方向或授权缺口才沿 Role 链询问用户。
- 完成红线：修改链路完整、调用关系正确、数据流闭环、无无意义代码、主业务流程未被破坏；终极标准是逻辑自洽、链路闭环、避免冗余兜底和过度设计。
- 所有 Role 在各自 Linux 开发容器内以 root 最高权限工作，同时保留各自 Codex HOME、配置、认证和 token；可为功能自行安装/删除包、调整系统设置和修复环境，无需用户批准，普通权限或开发环境问题不得阻塞进度。
- 非 Zcode 场景下活动正式 Session 总数最多 5 个：`1 Supervisor + 最多 2 PM + 每个 PM 最多 1 Worker`。两条完整 PM/Worker 链仅在路径、契约、依赖和 Git 生命周期无冲突时并行；Reviewer 也计入总数。
- 在总并发额度内，无共享文件、强依赖或未定契约的 PM 才可并发；有交集时先明确 provider/consumer 契约。
- GitHub `xui` 作为正式协作和审计平台；Issue 对应功能和 Function IDs，PR 关联 Issue、验证证据、未完成项与技术债，但不形成硬 Gate。
- XUI 固定模型：Supervisor/Reviewer/PM 使用 `gpt-5.6-sol` + `medium`；Worker 使用 `gpt-5.6-luna` + `max`。只有用户可通知升级。
- 正式 Role 的每个新任务必须通过 Codex 新建任务/Session 流程创建独立可见、可恢复的 Session：Supervisor Session 由用户创建；Supervisor 创建 Reviewer/PM；PM 创建 Worker。Subagent 不是 Role，不能冒充正式 Session、绕过模型/并发/ownership 或替代持久交接。
- P0 严格按原始 v2.0，仅实现 VLESS、Hysteria2 两种 Inbound，不扩张复杂协议。
- Traffic/Quota 使用独立策略状态，不修改 Draft；部署时与 Xray 配置共同下发。
- PM 默认隔离；切不开的共享 contract 允许相关 PM 沟通和共同评审，但必须指定一个落盘负责人。
- 角色按权属更新持久文档和 GitHub 状态：Reviewer 只改本次全局判断影响的 core/catalog/route/PM 边界，PM 维护自己的 README/Worker tracking，Worker 维护任务实现与交接；Supervisor 用 commit/PR、实际路径、Function IDs 和验证输出核验进度，不接受无证据的口头完成。
- Zcode 分流已于 2026-08-13 由用户重新启用；优先投放低推理、纯代码、繁重但有效且不与
  Codex 在途工作互相 gating 的任务。Codex 与 Zcode 不同时运行：Codex 先准备 frozen GitHub
  批次，用户每次只用一条固定启动语句让 Zcode 连续清空队列并停止，之后 Codex 从 PR/Issue
  审核；不要求 Zcode 常驻轮询或逐任务转贴 prompt。详见
  [`../core/ZCODE_COLLABORATION.md`](../core/ZCODE_COLLABORATION.md)。
- Zcode 只能做不在 critical path 的 sidecar 杂活；不分配 schema/migration/composition、共享
  contract、production provider、架构裁决、主链前置或任何会解锁 Codex 下一步的任务。即使
  Zcode 永不返回，Codex 也必须能继续推进、测试和合并自己的主线；否则该候选任务必须留在
  Codex 正式 Role 链。
- Zcode 保留独立 `zcode/docs-mirror` mailbox 分支，但 `zcode_docs` 只允许最小章程/readiness/
  batch/receipt 空间，不复制 `docs`。Zcode 当前离线只能判 GitHub 交接面 ready，不能判 runtime
  ready；每批启动必须重新验模型、root/HOME、独立 worktree、baseline、GitHub auth、runtime
  与红线。Supervisor 应准备足量非关键 sidecar backlog，并随主线推进补充 reserve，但不能为
  凑数量制造无价值任务或把任何前置交给 Zcode。
- Zcode sidecar 采用“大批次 + Reserve”，但库存没有固定数量目标或上限；8–15 只是已被用户纠正的
  历史建议。每轮只发布全部真实、有复用价值且路径/合同/依赖互斥的 ready 工作；没有合格任务时
  允许为空，禁止制造 busywork。历史候选和 Reserve 只按 live label/Issue 判断当前状态。
- 当前会话是独立的 Zcode-only Supervisor；历史“先不管 Zcode”只约束另一条 Codex 产品主线，不能
  用来冻结本线。用户于 2026-08-14 再次要求：Zcode 返回后先真实验收，再把全部合格任务给满，任务
  数量不设上限，但上述 sidecar 红线一项也不能放宽。
- 最新 live handoff 以 Batch #565 为准：Zcode 返回 Batch I #552–#557 后，Supervisor 对
  PR #559–#564 的 exact heads 执行 frozen hash/base、allowlist、`git diff --check`、negative gate、
  source-check、fresh regeneration 与 committed artifact equality；I06 额外以真实 Chromium
  `file://` 通过 41/41 检查。6 项全部接受，mailbox 已前进到
  `f1bb635d31e3da06173821511014686e59c4bbea`，Issue 与 Batch I #551 已关闭，远端任务 branch 和
  clean 验收 worktree 已回收。Batch J #565 的 5 项均已返回；Supervisor 对每个 fixed head 独立执行
  exact parent/base、allowlist、`git diff --check`、输入 pins、source/scope checks、negative gates、fresh
  双重重算与 committed artifact equality。PR #573/#574/#575（#569 J05、#566 J01、#568 J03）
  Standards 0 / Spec 0，已顺序合入 mailbox；当前
  `zcode/docs-mirror=a8efbae0e092d3ca5bd9ba161b3a54b56ca2c109`，Issue 已关闭，远端 task branch 已回收。
  PR #571 / #567 J02 的 negative-gate harness 在 clone/setup 失败时可误接受无关 `GATE FAIL`；
  PR #572 / #570 J04 将 6 条 unmatched usage site 作为完整记录重复输出却声称 exactly-once。两项均保留
  原 branch/PR，转 draft + `zcode-review`，必须由 fresh repair Worker 修复并由不同 fresh Checker
  验收新 exact head。Batch #565 保持 open；当前 source base 为
  `64499dfa7abd49c73d9ecd6303c161071d4614cb`；live 队列为
  `zcode-claimed=0`、`zcode-review=2`、`zcode-ready=0`、`codex-review=0`。库存没有数值上限，但重复
  browser/refresh、busywork 和所有禁区不会为了数量放宽。#287/#288/#289/#291/#292 仍是未解锁
  Reserve。以后必须重新执行 live 查询，不把本快照当常量。
- 历史 Batch #272 曾发布 #273–#285 共13项和 Reserve #286–#292共7项；这些数量不得当作当前
  队列。2026-08-14 live快照为0个`zcode-ready`、#285一个`zcode-review`外部集成blocker，其余交付
  多数在`codex-review`等待Codex；以后每次都以两条live查询为准。Zcode离线时runtime unverified。
- Codex 侧仍使用正式 Role 链：Supervisor 新建 Reviewer/PM Session，PM 新建 Worker Session；
  Reviewer 只评审，PM/Worker 负责实现和修复，Supervisor 负责证据核验、合并与全局调度。
- Supervisor 负责分支生命周期而不是逐行代码工作：一任务一分支一 PR，纯评审直接写目标 PR；每批并发任务前后检查孤儿分支，PR 合并/关闭后同轮回收远端 head、干净 worktree 和本地分支。脏 worktree 禁止强删，记录负责人和处理条件。
- 历史 Zcode 批次仍保留审计证据，但不再构成当前调度方式。正式 Codex 任务同样禁止增加无用测试、安全工程、空抽象或越过依赖门禁。
- 所有 Role 对自己的 Docker/隔离开发环境拥有完整权限；缺少依赖、系统包、运行时、CLI 或普通权限时直接 root/`sudo -n` 修复并继续，不询问用户。Supervisor 每轮调度和验收都要回看“功能开发优先、快速上线、禁止钻安全牛角尖”红线，同时只做全局统管，不下沉代替 PM/Reviewer。
- 用户只负责与 Supervisor 对话。严禁 Reviewer、PM、Worker 直接要求用户批准任务、工具、权限或实现方案；触发普通 approval 的路径应自行换用现有权限下的替代方式。只有产品方向或授权范围确需变化时，下级先报告 Supervisor，由 Supervisor 决定是否向用户提问。
- 当前开发容器权限很高：能由 Supervisor 根据规则、代码、测试或 Reference 决定的事项直接批准，不把决定转交用户。仅当 Supervisor 也拿不准、现有 Reference/文档没有依据，并且确实需要产品方向或授权范围裁决时才询问用户。
- Supervisor/PM 创建新的正式 Codex 对话时，必须在创建界面将权限选项全部勾选为“完全访问”，并在启动后核验真实权限；prompt 中写“已授权”不能替代实际权限档位。无法确认完全访问就不启动，下级遇到 approval UI 只能改用替代路径或向 Supervisor 报告 blocker，严禁直接请求用户批准。
- 当前机器由多个 Linux 用户共同参与 XUI；所有用户均以 root 权限执行项目工作，但必须保留各自独立的 HOME、Codex 配置、认证凭据和 token 额度。当前用户额度耗尽时不改配置、不借用他人 token、不向用户请求 approval；用户会从另一用户环境创建新 Supervisor，新 Supervisor 直接按文档、Git/PR 和任务交接续接。
- 用户于 2026-08-08 临时允许 Supervisor 接手两个卡在批准界面的 Reviewer 工作；仅用于解除本次阻塞。后续继续严守 Supervisor 本职，不把临时接管扩张为常态 Reviewer/PM 实现工作。
- 当前 Supervisor 在本用户 token 额度允许期间持续推荐最高价值的下一项目并监控活动链；只在关键状态、风险、阻塞和验收节点汇报，不用无变化轮询刷屏。额度耗尽前必须留下真实 Git/GitHub、Role、验证、阻塞和下一推荐交接。
- 本 Supervisor 已实际遇到本用户 usage limit；因此当前条目进入 HANDOFF FREEZE，不得创建新 Role。
  多用户仍各自使用独立 HOME/Codex 配置/凭据/token；新 Supervisor 只能由用户在另一个可用环境
  创建，不能借用 token 或由 Subagent/旧 Supervisor 代替。
- 用户已明确要求当前先不管 Zcode：不得启动、审核、等待、补充 Reserve 或以任何方式让 Zcode
  进入当前执行链；现有 Batch/Issues/PR 只保留冻结事实。Supervisor 继续推进并监控 Codex 正式
  PM/Worker 主线，直到其基于上下文质量、token 额度、Role 生命周期和可恢复交接条件决定移交。
- Supervisor 负责 PM Session 的创建、保留、结束和重建；PM 继续负责自己唯一 Active Worker 的生命周期。Supervisor/PM 分别监督下一级防漂移，不越级接管日常实现。
- Role Active 的唯一依据是正式 Session 独立可见、可恢复且状态为 `active`；worktree、dirty diff、进程、branch 或 Issue/PR 文本都不能替代。Supervisor 对 Worker 只做轻量、间接监控，只收所属 PM 的短证据包并管理 PM 生命周期，不查看 Worker 未提交 diff/测试进程，不联系、重启、替换或验收 Worker。PM 必须验收 Worker 启动、记录 exact Session/环境/baseline、bounded wait 并在 conflict/stopped/systemError 时保全 worktree、停止新 Worker、更新 tracking 后上报 blocker；若 PM 也停止汇报且正式 Session 停止或不可见，Supervisor 只能判 PM 链失联并恢复/替换 PM Session，不得下沉管理 Worker。
- Supervisor 必须主动监控自身防漂移：历史内容明显过多并影响当前需求理解时，立即停止新调度，写全持久交接并主动结束当前 Session，请用户创建新 Supervisor；不得在受污染上下文中继续推进。
- 上一 Supervisor 的“一轮后移交”要求已完成；当前用户已授权新 Supervisor 持续推进。未来移交前
  仍须 fixed-head 验收并合入或留下可复现 blocker、完成 PM/Worker 生命周期回收、保持
  main/GitHub/状态文档一致并确认没有悬空 Active Role；新 Supervisor 仍只能由用户创建。
- Supervisor 决定移交后，必须在最终回复向用户提供可直接复制的完整新 Supervisor 启动提示词；
  提示词必须覆盖固定模型/正式 Session、必读入口、live gate、防漂移、本职边界、当前状态与阻塞、
  下一主线选择原则和再次移交条件。只写仓库状态或临时 handoff 文件而未把提示词交给用户，不算
  完成移交。
- 所有 Role 必须严格沿唯一入口和角色路由执行，并阶段性整理自己的权属文档；可以分层、去重和压缩，但不得丢失用户要求、事实、裁决、边界、Function/接口、证据、状态、阻塞、技术债或交接。Supervisor 对全局入口、路由、摘要、状态与真实 Git/GitHub 一致性负首要责任，确保新 AI 可快速恢复且不漂移。
- Supervisor 日常可以只读本摘要，但任何用户新增、纠正或否定都必须同轮归纳进完整 `USER_DIALOGUE.md`；摘要不得替代、删减或覆盖原始信息。
