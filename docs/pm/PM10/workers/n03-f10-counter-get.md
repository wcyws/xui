# N03-F10 — CounterRepo.Get(scope)

任务：实现 `N03-F10 CounterRepo.Get(scope)`，读取 exact Node-local traffic counter baseline。

- 目标：从 caller-owned、已迁移的 Node state DB 读取一个 exact `(scope_type, scope_id)` row，并返回既有
  `TrafficCounter` 的全部字段，包括 lifetime/cycle、last raw uplink/downlink、Xray boot ID 与 updated_at。
- 输入/输出：`counters.TrafficScope` → `counters.TrafficCounter, error`。
- 调用关系：本 Function 只调用 SQLite；未来 N05-F01 消费 persisted raw/boot baseline。本任务不接入 caller。
- 允许代码路径：`internal/node/state/counters/**`。
- 允许文档路径：本文件与 `docs/pm/PM10/README.md`；只有直接相关内容确需迁移时才处理 PM10 领域
  route/index/archive 并同步索引。
- 错误/日志：使用 catalog event `COUNTER_REPO_GET`；成功后 debug。not-found 必须使用既有
  `derrors.CodeNotFound` 并保留 `sql.ErrNoRows` cause；其他 dependency/read/return 失败保留底层 cause，
  不新增重试、多层包装或无需求校验。
- Reference：无；active catalog、现有 counter schema 与 repository/error 风格足够。
- 最小证明：SQLite 临时库测试 exact scope 与全部字段；not-found identity/cause；重开 DB 后仍可读取。
  运行 focused package/migration test、package vet、gofmt、diff/path check。
- 数据流：exact TrafficScope → parameterized SQLite SELECT → full persisted TrafficCounter → future N05-F01 baseline。
- GitHub：tracking #715；Function Issue #757；唯一 branch `pm10/n03-f10-counter-get-757`；唯一产品 PR 从该
  branch 创建。
- 临时变通/技术债：无。
- 不在本任务处理：N03-F11、N03-F12/N05-F04 raw+boot atomic writeback、N05-F01、policy reader、
  user→client/report、PM08 runtime、quota/enforcement、Agent wiring、schema/migration、Zcode。
- 文档整理：启动、关键节点与 Ready handoff 时整理本任务 current/证据；按相关性归档并同步索引，不只追加。
- 上下文规则：从系统分配 cwd 的 `docs/README.md` 严格走唯一启动链，读 Worker route、本文件、PM10 README、
  live #715/#757、DELIVERY/GITHUB、active N03-F10/N03-F12/N05-F01 catalog、真实 counter code；archive/source
  仅按需精确展开，不递归读取 docs，不读取或管理 Zcode。
- 冲突上报：current/catalog/schema/error 语义出现冲突时立即停止受影响实现，按 Worker → PM10 → Supervisor
  报告精确位置、影响与待裁决项，不自行猜测或扩张 shared contract。

状态：正式 Worker Session `01a032cf-3af3-7313-a39d-9c43700d4c92` 已完成启动验收并保持 active；baseline 为
`origin/main@57813c539946bb7922dd91a783c1e65ef4b408fe`。

- 启动核验：当前用户自己的 `HOME=/root`、`CODEX_HOME=/root/.codex`，filesystem unrestricted、approval never、root-level capability；实际 cwd/worktree 为本文件所在 `/root/.codex/worktrees/4f84/xui`，clean detached startup head 为 `14c3e5a16d9ddcbd1d25b2ec3dd084b50a4709cc`。PM branch 由另一 worktree 占用，本 Worker 未切换或修改共享 `/work/xui`、PM worktree 或 Zcode。
- 实现：`CounterRepo.Get(scope)` 已完成；使用参数化 `(scope_type, scope_id)` SELECT，返回 `TrafficCounter` 全部持久字段；nil dependency、not-found cause/identity、read/parse failure identity/context 与 success debug 已按现有 repository 风格实现。
- 提交证据：实现提交 `850f523bf471029a86802160e6d8fed4ba7d7745`；随后 current 文档校正提交 `71f89b1a1a6d83f5f6dc94d1969678a601b41302`。
- 验证：`go test -count=1 ./internal/node/state/counters ./migrations/node/traffic`、`go vet ./internal/node/state/counters ./migrations/node/traffic`、gofmt、`git diff --check` 与允许路径检查通过。
- Ready handoff：固定 head 两轴 code-review 已完成（reviewed code head `a740c185aafdb48ce0d212f9d06bb2415075eada`；Standards 0 hard / 1 judgement-call smell；Spec 0），focused verification 已通过；其后仅有 docs-only handoff commits，唯一远端 branch 已非强制 fast-forward，未创建 PR。向 PM 返回 exact commits/head、路径、测试、review、provider→consumer 数据流和遗留项，等待 PM fixed-head acceptance/PR 生命周期处理。
