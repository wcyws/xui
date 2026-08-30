# 2026-08-13 Zcode 非阻塞 Sidecar Backlog 评审

> **历史归档，已被取代，不得执行。** 本文保留当时评审原文，不定义当前 Zcode 选题、职责或启动方式；
> current 规则只认 [`../../core/ZCODE_COLLABORATION.md`](../../core/ZCODE_COLLABORATION.md)。

## 检查范围与固定证据

- Reviewer 启动环境：`uid=0(root)`、`HOME=/root`，cwd
  `/root/.codex/worktrees/a99a/xui`；独立 worktree 可写，未读取或修改
  C05-F02 worktree `/root/.codex/worktrees/feee/xui`。
- 启动时 `HEAD=main=origin/main=c3622c3c4c25eb0ffcf9274144210f0f49786c72`；本报告专用分支为
  `codex/reviewer-zcode-sidecar-backlog`，从该 exact commit 创建。评审期间
  `origin/main` 因独立 Codex 主线前进到 `4602220ad96908faae64e70a8cb656abf21863d9`；
  本任务不读取、不等待、不 rebase 到该在途主线。
- GitHub：`gh` 认证账户 `wcyws`，token scopes 含 `repo`，对私有仓库
  `wcyws/xui` 的 `viewerPermission=ADMIN`；HTTPS fetch/push 与 API 均可达。
- 当前活动 catalog 在启动 base 上为 541 个唯一 Function ID、18 PM、1598 points、
  648 条唯一调用边，其中 277 条 active cross-PM edge；caller/callee 均无 dangling ID。
  `docs/source/planning_v2.0/` 在正确目录执行
  `sha256sum -c ../../catalog/source_planning_v2.0.sha256` 为 23/23 PASS。
- `zcode/docs-mirror=40728969c4d274e71e6dc9d476c44ee0ae5f341e` 当前复制了整套
  `docs/` 到 `zcode_docs/{core,pm,routes,source,user,catalog,...}`。这与当前协议中
  “可丢弃辅助索引、不是第二权威文档树”不一致；本报告只提出收敛结构，不修改该分支。
- 本评审只产出本文，不创建产品 Issue/PR，不实现候选，不改 `STATUS.md`、catalog、PM 文档、
  产品代码或 `zcode_docs`。
- Reviewer 返回后，Supervisor 在不改变 catalog/product paths 的 docs-only 主线进展上接收本报告；
  正式投放 Issue 的 `source_base` 必须以创建时最新 accepted `main` 重写，不机械沿用启动 base。

## 结论

可以准备一个足够长、可持续补充、且与 Codex 主线逻辑完全脱离的 Zcode 批次，但
**Batch A 只应包含 sidecar 自用的机械索引、许可证/commit 证据与可重复静态转换**。
这些任务的提交目标应为 Zcode mailbox 分支，不进入 `main`；它们即使全部永久缺失，
也不会改变任何产品编译、测试、PM 启动、consumer 解锁、Wave 或合并决定。

本轮没有发现可安全立即投放的产品 Function 实现。catalog 中看似较薄的
`C00-F07 GetBuildInfo`、`C09-F09 BuildClientTrafficResetRequest`、
`C11-F07 MergeRawPatch`、`C16-F04 NormalizeHappyEyeballs` 和
`C22-F05 ComputeConnectionState` 均处在未来产品路径或尚未冻结语义中；不能因
“pure_or_adapter”或当前缺少 active edge 就推断为 Zcode-ready。

### 所有候选共同红线

- 只读产品 source base：
  `c3622c3c4c25eb0ffcf9274144210f0f49786c72`；Batch A 的 mailbox write base：
  `40728969c4d274e71e6dc9d476c44ee0ae5f341e`。两者必须分别检出，禁止把旧
  `zcode_docs` 镜像当 source truth。
- Batch A 只允许改各项列出的 `zcode_docs/tools/<ID>/`、
  `zcode_docs/artifacts/<ID>/`、`zcode_docs/receipts/<ID>.md`；任何临时 checkout
  放在仓库外的临时目录。
- 所有项共同禁止：`docs/**`、`cmd/**`、`internal/**`、`migrations/**`、`web/**`、
  `go.mod`、`go.sum`、`.github/**`、`main`、任何 `codex/**` 分支，以及其他任务的
  `zcode_docs` 子目录。
- 输出只陈述可机器复核的事实和来源，不裁决 architecture、ownership、contract、
  schema、migration、provider/consumer readiness、产品完成度或 RED finding。
- 每项一个 Issue、一个任务分支、一个 PR；PR 目标为 mailbox 分支而非 `main`。
  任何项未开始、失败、被关闭或永不返回都不影响 Codex。

## Batch A — 可立即投放

下列 12 项均使用共同双 base；各自路径互斥，可组成一次长批次。每项可单独 claim、
单独停止，且不要求前一项完成。

### ZSB-A01 — Function inventory 静态索引

- **价值**：把 541 行 ownership catalog 机械转换为按 Function ID、PM、module、kind 可查的
  JSON/TSV 索引，避免离线执行者加载整份 CSV；不改 catalog。
- **Frozen base**：source `c3622c3…`；mailbox `4072896…`。
- **允许路径**：`zcode_docs/tools/ZSB-A01/**`、
  `zcode_docs/artifacts/ZSB-A01/**`、`zcode_docs/receipts/ZSB-A01.md`。
- **禁止路径**：共同禁止路径；额外禁止写 `zcode_docs/catalog/**`。
- **为何不 gating**：只是权威 CSV 的派生只读视图；Codex 始终直接读取 `docs/catalog`。
- **最小证据**：同一输入连续运行两次 byte-identical；541 rows/541 unique IDs、18 PM、
  1598 points；artifact 记录 source commit 和输入 SHA-256。
- **独立并行**：是；不消费其他 sidecar artifact。

### ZSB-A02 — Call-edge 双向索引

- **价值**：为 648 条 edge 生成 caller→callee、callee→caller 与 cross-PM 三个机械视图，
  降低后续离线选取冲突路径的 token 消耗。
- **Frozen base**：source `c3622c3…`；mailbox `4072896…`。
- **允许路径**：`zcode_docs/tools/ZSB-A02/**`、
  `zcode_docs/artifacts/ZSB-A02/**`、`zcode_docs/receipts/ZSB-A02.md`。
- **禁止路径**：共同禁止路径；禁止增删或“修正”任何 edge。
- **为何不 gating**：仅重排现有 edge，不成为依赖判定权威；Codex 可完全忽略。
- **最小证据**：648 unique pairs、277 active cross-PM、0 dangling caller/callee；两次输出一致。
- **独立并行**：是。

### ZSB-A03 — PM/module/owned-path 投影视图

- **价值**：从 `active_module_map.yaml` 生成 PM→module、PM→owned path、path→PM 的
  可搜索静态投影，便于快速发现候选路径交集。
- **Frozen base**：source `c3622c3…`；mailbox `4072896…`。
- **允许路径**：`zcode_docs/tools/ZSB-A03/**`、
  `zcode_docs/artifacts/ZSB-A03/**`、`zcode_docs/receipts/ZSB-A03.md`。
- **禁止路径**：共同禁止路径；禁止自动解释 overlap 为 ownership finding。
- **为何不 gating**：投影不改变 ownership，重叠只展示、不裁决。
- **最小证据**：18 PM 均出现；每个输出值可反查原 YAML；deterministic sort；重复运行一致。
- **独立并行**：是。

### ZSB-A04 — Immutable source 与 active catalog 机械 delta

- **价值**：按稳定 key 列出 source planning 与 active ownership/call edges 的新增、删除、字段差异，
  为未来 Reviewer 定向阅读提供线索而非结论。
- **Frozen base**：source `c3622c3…`；mailbox `4072896…`。
- **允许路径**：`zcode_docs/tools/ZSB-A04/**`、
  `zcode_docs/artifacts/ZSB-A04/**`、`zcode_docs/receipts/ZSB-A04.md`。
- **禁止路径**：共同禁止路径；禁止修改任一 catalog、给差异标 PASS/RED 或恢复已删除 edge。
- **为何不 gating**：报告没有决策效力；Reviewer 仍以当前 docs 与业务语义裁决。
- **最小证据**：key 规则写入 receipt；双方 row count、input hash、每类 delta count 可复算；
  同 base 输出稳定。
- **独立并行**：是。

### ZSB-A05 — Source planning checksum runner

- **价值**：提供从任意 cwd 可运行的薄 wrapper，正确定位现有 SHA-256 manifest，输出机器可读
  23-file receipt，避免误把 cwd 错误当内容漂移。
- **Frozen base**：source `c3622c3…`；mailbox `4072896…`。
- **允许路径**：`zcode_docs/tools/ZSB-A05/**`、
  `zcode_docs/artifacts/ZSB-A05/**`、`zcode_docs/receipts/ZSB-A05.md`。
- **禁止路径**：共同禁止路径；禁止重写 manifest 或 source planning 文件。
- **为何不 gating**：它只复现已有 checksum；失败只使本 sidecar receipt 无效，不阻塞产品。
- **最小证据**：repo root 与随机临时 cwd 各运行一次均 23/23 PASS；输出含 exact source base。
- **独立并行**：是。

### ZSB-A06 — Markdown relative-link inventory

- **价值**：以 Markdown-aware parser 建立 `docs/**/*.md` 相对文件/anchor 链接清单，并把
  missing/ambiguous 项只写入 sidecar artifact。预扫已证明朴素 regex 会把代码片段误判为链接，
  因而该工具必须避免这类 false positive。
- **Frozen base**：source `c3622c3…`；mailbox `4072896…`。
- **允许路径**：`zcode_docs/tools/ZSB-A06/**`、
  `zcode_docs/artifacts/ZSB-A06/**`、`zcode_docs/receipts/ZSB-A06.md`。
- **禁止路径**：共同禁止路径；禁止修文档、检查外链存活、升级为 docs gate。
- **为何不 gating**：只产生导航线索；任何 finding 由未来 Codex 自主决定是否处理。
- **最小证据**：fixtures 证明 fenced code/inline code/escaped parentheses 不计链接；每条报告含
  source file、line、raw target、resolved target；两次输出一致。
- **独立并行**：是。

### ZSB-A07 — Function ID mention reverse index

- **价值**：机械索引 Function ID 在 `docs/**/*.md` 与受 Git 跟踪源码注释中的出现位置，帮助
  Reviewer/PM 从 ID 快速定位 durable evidence。
- **Frozen base**：source `c3622c3…`；mailbox `4072896…`。
- **允许路径**：`zcode_docs/tools/ZSB-A07/**`、
  `zcode_docs/artifacts/ZSB-A07/**`、`zcode_docs/receipts/ZSB-A07.md`。
- **禁止路径**：共同禁止路径；禁止把“未出现”解释为未实现或缺测试。
- **为何不 gating**：它是全文检索缓存，不替代 Git、catalog 或 PM 状态。
- **最小证据**：仅接受 `^[A-Z][0-9]{2}-F[0-9]{2}$` catalog ID；未知形似 ID 单列；
  541 个 key 均可表示为空；稳定排序。
- **独立并行**：是。

### ZSB-A08 — Reference remote commit snapshot

- **价值**：对 manifest 中 7 个 Reference 收集 repository、default branch、resolved commit、
  commit date、source URL 与查询时间，形成可追加的 commit 索引；不更新 pinned_ref。
- **Frozen base**：source `c3622c3…`；mailbox `4072896…`；远端事实另记录查询时间。
- **允许路径**：`zcode_docs/tools/ZSB-A08/**`、
  `zcode_docs/artifacts/ZSB-A08/**`、`zcode_docs/receipts/ZSB-A08.md`；临时 clone 在仓库外。
- **禁止路径**：共同禁止路径、`reference_projects/**`；禁止改变 pin 或宣称升级建议。
- **为何不 gating**：远端快照只是研究入口；产品始终使用 Reviewer 维护的 manifest pin。
- **最小证据**：7/7 repository 逐项记录 API/`git ls-remote` 来源、resolved SHA 与时间；
  网络失败明确为 unknown，不回填猜测值。
- **独立并行**：是；与 A09 允许并行，输出路径不同。

### ZSB-A09 — Reference license evidence index

- **价值**：为 7 个 Reference 定位 LICENSE/NOTICE 文件、license 表达、evidence URL 与 exact commit，
  填补当前 manifest 的 `license: null` 研究空白，支持未来引用/复制判断。
- **Frozen base**：source `c3622c3…`；mailbox `4072896…`；每条远端证据单独固定 commit。
- **允许路径**：`zcode_docs/tools/ZSB-A09/**`、
  `zcode_docs/artifacts/ZSB-A09/**`、`zcode_docs/receipts/ZSB-A09.md`；仓库外临时 clone。
- **禁止路径**：共同禁止路径；禁止法律结论、自动改 manifest、复制完整第三方源码。
- **为何不 gating**：仅保存原始许可证事实；未完成不影响 Reference 的定向阅读或产品主线。
- **最小证据**：每仓库记录 exact commit、license file path、blob hash、SPDX 若明确存在、原始 URL；
  无明确 SPDX 时写 `unknown` 而非推断。
- **独立并行**：是。

### ZSB-A10 — 直接依赖 NOTICE 索引

- **价值**：从 `go.mod/go.sum` 与 `web/package-lock.json` 机械列出直接依赖、版本、上游地址与
  license evidence，形成发布素材清单；不做漏洞、安全或合规审计。
- **Frozen base**：source `c3622c3…`；mailbox `4072896…`。
- **允许路径**：`zcode_docs/tools/ZSB-A10/**`、
  `zcode_docs/artifacts/ZSB-A10/**`、`zcode_docs/receipts/ZSB-A10.md`；临时 module/npm cache 在仓库外。
- **禁止路径**：共同禁止路径；禁止依赖升级、`npm audit`、漏洞扫描、法律裁决或生成 production NOTICE。
- **为何不 gating**：是候选发布素材，不进入构建和发布 gate；Codex 不等待它。
- **最小证据**：只列 direct dependencies，版本与 lock files 精确一致；每项带 license file/hash/URL
  或明确 `unknown`；重复运行不改 source tree。
- **独立并行**：是。

### ZSB-A11 — Reference checkout readiness inventory

- **价值**：对 manifest 声称的 checkout 状态做只读核对，记录 absent/detached/dirty/exact HEAD，
  并生成可复制的定向 clone 命令；不拉全量 Reference 到产品 worktree。
- **Frozen base**：source `c3622c3…`；mailbox `4072896…`。
- **允许路径**：`zcode_docs/tools/ZSB-A11/**`、
  `zcode_docs/artifacts/ZSB-A11/**`、`zcode_docs/receipts/ZSB-A11.md`。
- **禁止路径**：共同禁止路径、`reference_projects/**`；禁止 checkout、clean、reset 或删除现有 Reference。
- **为何不 gating**：只是环境准备索引；任何 PM 仍按具体问题自行 checkout。
- **最小证据**：7/7 manifest row 有一条状态；现有 checkout 只执行 read-only Git 命令；不存在时
  输出 exact clone/checkout command 而不执行。
- **独立并行**：是。

### ZSB-A12 — Sidecar artifact provenance manifest

- **价值**：为 `zcode_docs/artifacts/**` 生成 path、size、SHA-256、producer ID、source base、
  generated-at 索引，使长期追加的离线成果可去重和复核。
- **Frozen base**：source `c3622c3…`；mailbox `4072896…`。
- **允许路径**：`zcode_docs/tools/ZSB-A12/**`、
  `zcode_docs/artifacts/ZSB-A12/**`、`zcode_docs/receipts/ZSB-A12.md`。
- **禁止路径**：共同禁止路径；禁止覆盖、格式化或删除其他任务 artifact。
- **为何不 gating**：manifest 可以为空或只覆盖已存在 artifact；其他任务不依赖它完成。
- **最小证据**：对当前可见 artifact 逐文件 hash；排除自身输出避免递归；同一输入集合的内容部分
  byte-identical，时间元数据单独隔离。
- **独立并行**：实现可独立并行；最终 snapshot 可在任意时点重跑，绝不作为批次完成 gate。

## Reserve — 随 Codex 进度解锁

Reserve 不是 `zcode-ready`。每项只有在列出的 unlock condition 已由未来 accepted `main`
明确满足、重新做红线检查、固定新的 source base 后，才可单独转入 Batch A。若条件永远不满足，
该项永久不做且不形成 blocker。

### ZSB-R01 — 离线 catalog 浏览页

- **价值**：把已稳定的 A01–A04 artifact 转成无服务端、无网络依赖的单页查询页。
- **Frozen base**：TBD；必须固定包含已接受 artifact schema 的 mailbox head，不能沿用猜测格式。
- **允许路径**：`zcode_docs/tools/ZSB-R01/**`、`zcode_docs/artifacts/ZSB-R01/**`、receipt。
- **禁止路径**：共同禁止路径；禁止 `web/**`、生产路由、API client 与产品 UI branding。
- **为何不 gating**：仅离线浏览既有 sidecar 数据；CLI/原 CSV 始终可用。
- **最小证据**：静态打开、无外链/构建服务、三种索引查询与 artifact hash；不要求产品测试。
- **独立并行**：解锁后是；不反向阻塞 A01–A04。
- **Unlock**：至少一种稳定、已审阅的 A01–A04 artifact schema 存在；缺少任一其他 artifact 也可运行。

### ZSB-R02 — 新增 Reference 的 commit/license 追加包

- **价值**：未来 Reviewer 正式新增 Reference 后，为新条目补 A08/A09 同形证据。
- **Frozen base**：TBD；以包含新 manifest row 的 accepted main 为 source base。
- **允许路径**：`zcode_docs/artifacts/ZSB-R02/<reference-id>/**`、对应 receipt。
- **禁止路径**：共同禁止路径；禁止自行新增 Reference、改 pin 或扩张使用范围。
- **为何不 gating**：只在 Reference 已由 Reviewer 决定后追加事实；不参与决定。
- **最小证据**：exact commit、license blob/hash/URL、query time；unknown 不猜测。
- **独立并行**：是；每个 reference-id 子目录互斥。
- **Unlock**：accepted main 的 `reference_manifest.yaml` 出现新 ID。

### ZSB-R03 — Mock-only UI 场景 corpus

- **价值**：为 Dashboard/Nodes/Task 的离线演示提供正常、degraded、offline、running、failed 的
  静态 JSON 场景，减少重复手写 demo 数据。
- **Frozen base**：TBD；必须是 PM16/对应 DTO provider 已接受且无在途 contract 修改的 main。
- **允许路径**：仅 `zcode_docs/artifacts/ZSB-R03/**`、receipt；不得直接写产品 fixtures。
- **禁止路径**：共同禁止路径，尤其 `web/**`、REST DTO、后端类型与生成 Xray JSON。
- **为何不 gating**：corpus 不被 production/test import；产品 UI 可继续使用现有 mock 或真实 API。
- **最小证据**：JSON parse、固定 schema/base、无凭据、每场景截图或静态摘要；不增加测试矩阵。
- **独立并行**：解锁后是；按场景文件并行且互不引用。
- **Unlock**：相关 DTO 在 accepted main 冻结，且 Supervisor 确认没有 consumer 等待该 corpus。

### ZSB-R04 — 非关键 UI demo assets

- **价值**：为已存在页面准备本地占位图、空状态 SVG、演示截图裁切和尺寸变体，供未来 PM16
  按需挑选，不自动进入产品。
- **Frozen base**：TBD；以已接受页面布局和 asset brief 的 main 为准。
- **允许路径**：仅 `zcode_docs/artifacts/ZSB-R04/**`、receipt。
- **禁止路径**：共同禁止路径、`web/public/**`、`web/src/**`；禁止设计系统、交互逻辑和品牌裁决。
- **为何不 gating**：未被产品引用；PM16 不选用也无影响。
- **最小证据**：asset manifest、尺寸/格式/hash、无外部字体或不明许可证素材。
- **独立并行**：是；每个 asset family 独立。
- **Unlock**：PM16 给出具体非关键 asset brief；没有 brief 就不制造装饰性 busywork。

### ZSB-R05 — CLI help/reference snapshots

- **价值**：对已合入且输出冻结的 `xnode`/未来 CLI 生成 help、示例 stdout/stderr 与 exit-code
  静态索引，支持离线查阅和后续手册编写。
- **Frozen base**：TBD；每个命令必须来自 accepted main 的 exact commit。
- **允许路径**：仅 `zcode_docs/artifacts/ZSB-R05/<command>/**`、receipt；临时 build 在仓库外。
- **禁止路径**：共同禁止路径、`cmd/**`；禁止改 flag、错误语义、系统状态或运行破坏性命令。
- **为何不 gating**：snapshot 不被 CLI build/runtime 使用；命令实现和主线不等待它。
- **最小证据**：只运行 `--help`、`--version` 或文档明确的 read-only/dry-run 路径；记录 binary hash、
  command、exit code、stdout/stderr hash。
- **独立并行**：是；每个命令独立。
- **Unlock**：对应命令已合入、输出合同冻结且可在 temp root 只读或 dry-run 执行。

### ZSB-R06 — Final Xray JSON 示例 corpus

- **价值**：在真实 compiler 已完成后，保存 P0 VLESS/Hysteria2 的代表性静态输入/最终 JSON/
  Xray config-test receipt，供 Reference 对照与演示。
- **Frozen base**：TBD；必须是 PM05/PM06 compiler provider 与输出格式都已 accepted 的 main。
- **允许路径**：仅 `zcode_docs/artifacts/ZSB-R06/**`、receipt；临时 Xray binary/cache 在仓库外。
- **禁止路径**：共同禁止路径、IR/compiler/contracts、产品 testdata；禁止新增协议、修 compiler 或成为
  consumer 验收前置。
- **为何不 gating**：是 compiler 之后的旁路示例；任何 deployment/UI/PM 不得消费它解锁。
- **最小证据**：输入/输出/base/binary commit 全固定；`xray run -test` 或当时权威 config-test 对每例
  单次 PASS；无真实凭据。
- **独立并行**：解锁后按 protocol case 独立。
- **Unlock**：真实 compiler 已被 Codex 主线接受且没有 caller 等待该 corpus。

### ZSB-R07 — 静态 export/link fixture corpus

- **价值**：在 PM15 formatter 已合入后，保存同一冻结输入对应的链接/订阅/静态导出样例，方便
  UI 与文档后续人工选用。
- **Frozen base**：TBD；必须固定 accepted formatter implementation 与格式版本。
- **允许路径**：仅 `zcode_docs/artifacts/ZSB-R07/**`、receipt。
- **禁止路径**：共同禁止路径、PM15 product code/testdata、Client/Draft contracts；禁止修 formatter。
- **为何不 gating**：产物不被 production caller、测试或下一 PM 等待；formatter 自身已先完成。
- **最小证据**：fixture 输入、命令/函数 harness commit、输出 hash、无 secret；round-trip 仅在既有 parser
  已存在时记录，不新建 parser。
- **独立并行**：是；每种已冻结 format 独立。
- **Unlock**：formatter 已 accepted、格式已冻结、无 active consumer 依赖该 fixture。

## 明确排除，不得进入 Reserve

- C05-F02、C05-F04、C00-F05、C22-F01/F02 及其 host-key trust、pool/context/lifecycle、
  polling/provider/consumer 链；它们属于当前/下一主线合同或解锁路径。
- 现有 Zcode RED stacks 的 PM04 delete/binding、PM17 Save/SetApplied、PM15 TemplateVersion、
  PM12 secret projection/event name 修复，以及 PM00 migration 3001–3010 composition；这些是已知
  产品 finding、schema/shared composition 或真实 production 断链。
- `internal/contracts/**`、migration/schema、router/process composition、production provider、
  架构/ownership 裁决、跨 PM DTO/contract、任何 mainline consumer 正在等待的 fixture/tool。
- 覆盖率、fuzz、安全扫描、依赖漏洞、合规审计、无真实 consumer 的排列测试、为凑数量生成的
  mock/asset，以及对现有 33 PR 重复做形式审计。

## 最小 `zcode_docs` 结构评审

当前整树镜像应由未来 Supervisor/Zcode mailbox 维护任务另行收敛；本 Reviewer 不实施。
建议只保留：

```text
zcode_docs/
├── README.md                 # 非权威声明、docs 入口链接、mailbox Issue、运行约定
├── tools/<ZSB-ID>/           # sidecar-only 小工具；互不 import 为默认
├── artifacts/<ZSB-ID>/<source-base>/
│   └── ...                   # 可丢弃生成物；每项自含 provenance
├── receipts/<ZSB-ID>.md      # 最小命令、结果、head、限制；GitHub 状态仍为权威
└── .gitignore                # scratch/cache/worktree 一律排除
```

不保留 `zcode_docs/{core,pm,routes,source,user,catalog,prompts,skills}` 的整树副本；不建立第二份
STATUS、PM 状态机或产品 backlog。任务正文、claim、依赖、review 与 `ZCODE_STATUS` 留在 GitHub
Issue/PR；`README.md` 只链接 `docs/README.md`、`docs/core/ZCODE_COLLABORATION.md` 和 mailbox
Issue，不复制内容。若一个 artifact 仅由命令可重建，receipt 不复制大段输出，只记录 hash 和路径。

## Runtime readiness checklist

每次离线长批启动一次完成以下检查；任一失败只阻塞对应 Zcode 批次，不得阻塞 Codex：

1. `id -u=0`、`HOME=/root`，filesystem 完全访问；`gh auth status` 成功且仓库权限可读写。
2. 两个隔离 worktree：只读 source worktree 固定 Issue 的 `source_base`；mailbox worktree固定
   `mailbox_base`/目标分支。两者 `git status --short` 初始干净，路径不得指向任何 `codex/**`
   worktree。
3. `git cat-file -e <source_base>^{commit}`、`git cat-file -e <mailbox_base>^{commit}`、
   `git ls-remote origin` 成功；Issue 中 exact base 与本地相同。main 后续前进不自动 rebase。
4. 领取前查询 open + `zcode-ready`，确认单 claim，写标准 `ZCODE_STATUS`；不得领取 Reserve、
   unlabeled、blocked 或与已 claim 路径相交的任务。
5. 基础 runtime：`git`、`gh`、`python3`、`sha256sum` 可用；YAML/Markdown parser 若需要，固定
   最小版本并安装在 sidecar 环境，不修改产品 dependency files。Go/Node/Xray 仅在对应任务明确需要时
   安装并记录版本，不为 A01–A12 做全仓 build。
6. Reference/API 任务先检查网络、GitHub rate limit 与目标 repository 可达；失败写 `unknown`，
   不用搜索结果或猜测补值。临时 clone/cache 使用仓库外 `mktemp -d`，结束后可丢弃。
7. 每个工具只读取 Git-tracked source-base 文件；输出包含 input path/hash、source base、tool head；
   locale/timezone/排序固定，连续两次运行的内容输出一致。
8. 完成前执行 path allowlist、`git diff --check`、artifact parse/hash 与任务特定最小命令；禁止
   `go test ./...`、`npm audit`、安全扫描或无关全量 gate。
9. PR target 必须是 mailbox 分支；diff 只含本 ZSB-ID 三个允许位置。禁止修改 `main`、`docs/**`、
   产品代码或其他任务 artifact。
10. 队列为空、只剩 Reserve/blocker、base/path 漂移或需要产品裁决时，更新批次总结并停止；
    不等待 Codex 在线回复，不自行扩大任务。

## Supervisor handoff

- 可把 ZSB-A01～A12 逐项转成 frozen Issues；不需要一次全部发布，也不需要 Codex 等待结果。
- 发布前先决定是否收敛 `zcode/docs-mirror`。即使暂不收敛，A01～A12 仍只写新的互斥目录，
  且必须从独立 source worktree 读取 `c3622c3…`，不能读取旧镜像事实。
- Reserve 只保存于本报告，不贴 `zcode-ready`。未来每次转正都重新固定 accepted main、检查当前
  active PM/PR、确认没有 consumer 等待，并重写该 Issue 的允许/禁止路径与最小证据。
- 本 backlog 的成功标准不是任务数量或完成率，而是每项确有可复用 artifact、无产品依赖、
  可独立丢弃。Codex 当前及下一主线始终继续推进。
- 常态目标是每次 Zcode 启动前准备约 8–15 项、足够一个长批次的 `zcode-ready` 库存；每当
  Codex 主线合入一批能力，Supervisor 重新检查 Reserve 的 unlock condition 并补充库存。若没有
  合格任务，允许低于目标，禁止为了维持数量制造 busywork。
