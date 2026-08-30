# C01-F06 — NodeRepo.Create

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：实现冻结的 C01-F06 `NodeRepo.Create` 最小持久化切片。

目标：在 caller-owned Controller DB 与 injected PM00 `TxRunner` 上创建最小 Node 记录，并提供 PM02 version `2002/create_nodes` migration provider。

包含的 Function IDs：C01-F06。

输入/输出与调用接口：`storenodes.NewRepository(db, tx)`；`Repository.Create(ctx, nodes.Node) (nodes.Node, error)`。Node 精确字段为 `ID/Alias/Host/SSHPort/CredentialID/CreatedAt/UpdatedAt`；repository 忽略 caller timestamps，拥有单一 UTC timestamp。冻结直接调用方仍为 future C03-F01/C03-F09，本任务不新增 call edge。

主要代码路径：

- `internal/controller/nodes/**`
- `internal/controller/store/nodes/**`
- `migrations/controller/nodes/**`
- 本文件与 `docs/pm/PM02/README.md`

需要保持的错误/日志行为：transaction 内先验证 `PRAGMA foreign_keys=1`，再 exact credential lookup，再 `INSERT ... ON CONFLICT(id) DO NOTHING`；稳定 `NODE_REPO_CREATE` / `storenodes.Repository.Create`、invalid/unavailable/not-found/conflict/`nodes.repo_create_failed` phases 与 concrete causes；所有失败返回 zero Node，diagnostics 只含 safe metadata。

Reference 文件：无；以冻结合同、真实 PM00 store core 与已合入 credential repository 风格为准。

完成后如何证明行为：在 `Repository.Create` public seam 以真实 SQLite、credentials + nodes `Definitions()`、PM00 Migrator/TxRunner 做逐片 RED → GREEN；focused test 证明成功持久化、验证/依赖、FK prerequisite、credential not-found、duplicate、rollback/commit cause 和 caller-owned lifecycle；最后执行 fresh focused test、touched Go `gofmt`、`git diff --check` 与 exact allowed-path review。

修改链路、调用关系与数据流闭环：caller Node → validate → one UTC timestamp → one `WithTx` → same-transaction FK pragma → exact credential lookup → parameterized insert → returned fresh Node；migration provider 只由 focused test 显式组合，production composition 留给 C00-F03。

GitHub PM issue / Worker issue：tracking [#38](https://github.com/wcyws/xui/issues/38)；Worker [#136](https://github.com/wcyws/xui/issues/136)；冻结 Reviewer [#128](https://github.com/wcyws/xui/issues/128)。

PM task/session/worktree/baseline：`019feea3-00e4-7771-9cc8-25fb1c395309`；`/root/.codex/worktrees/c485/xui`；branch `pm02/c01-f06-node-create`；baseline `a250e33a4aaf4721e42643b94406b2030735ab04`。

## Worker handoff

- Worker task/session：`019feea6-008a-7ff3-b6d7-c75f61342556`；model/reasoning：`gpt-5.6-luna` / `max`。
- Worker worktree：`/root/.codex/worktrees/588d/xui`；remote-root Linux、root、`HOME=/root`、`CODEX_HOME=/root/.codex`、完全访问；唯一实现分支：`pm02/c01-f06-node-create`。
- PM task/session/worktree/baseline：`019feea3-00e4-7771-9cc8-25fb1c395309`；`/root/.codex/worktrees/c485/xui`；`a250e33a4aaf4721e42643b94406b2030735ab04`。
- Product/evidence head：`92dd368`；terminal product-equivalent review head：`620722025ec77ce9ef2b13c0b5e2e76963208ac8`；final delivery head：`5f84a4c008508c24d6604e828b03d1f34e675d54`。PR [#138](https://github.com/wcyws/xui/pull/138) 已以 merge commit `85be43117c034f80844aed949eea9ad09fd40b9c` 合入 `main`，issue [#136](https://github.com/wcyws/xui/issues/136) CLOSED。

### TDD chronology

- Strict RED → GREEN vertical slices：`8906cd7` migration RED → `5f4a29b` migration GREEN；`e0c4634` Repository.Create success RED → `4028961` success GREEN；`1a4e1de` unreadable-FK RED → `f316167` unavailable classification GREEN。
- `ca4214a` 是 product GREEN 后追加的 post-GREEN characterization batch（missing credential、duplicate、begin/insert/commit rollback/cause）；不能作为严格 RED chronology 声明。
- PM correction 后继续拆分为独立 post-GREEN evidence commits：`8f4e76e` validation/dependency characterization；`92dd368` disabled-FK characterization。两者均未制造 product-code churn，不能作为严格 RED chronology 声明。

### PM first fixed-head review and remediation

- PM02 formal fixed-head review at `e3e97c9e11568be1872fdf66c0746e620035af2f`：Standards `1` actionable、Spec `0`。唯一 finding 是 migration test 中 bespoke `containsFold` → `stringFold` → `lower` helper，应遵循 sibling migration style 使用标准库 `strings.Contains`。
- Same-branch narrow remediation product/test commit：`3970e742af43bd110ef2cc7c6c2dee01bba14e78`。只修改 `migrations/controller/nodes/migrations_test.go`，删除三个 helper、加入 `strings.Contains`；未改 product code、测试案例、scope 或 migration behavior。
- `3970e74` 是既有 GREEN 后的 review remediation，不是新的 RED→GREEN slice；本轮没有新增测试案例，也没有 broad gate。PM terminal fixed-head re-review 已以 Standards `0` / Spec `0` / Fowler smells `0` 关闭。

### PM terminal acceptance

- Fixed product-equivalent head `620722025ec77ce9ef2b13c0b5e2e76963208ac8` terminal re-review：Standards `0`、Spec `0`、Fowler smells `0`；首轮 finding 已完全关闭。
- PM fresh exact-head gate：`go test ./migrations/controller/nodes ./internal/controller/store/nodes -run '^(TestDefinitionsCreateNodesMigration|TestRepositoryCreate)' -count=1` PASS；touched Go `gofmt` empty；baseline `git diff --check` PASS；exact 7-path audit PASS；local/remote head equality PASS。
- PR [#138](https://github.com/wcyws/xui/pull/138) 已由 Supervisor 独立核验并合入；Worker 已结束，无 Active Worker。PM02 不启动相邻 Function；post-merge closeout 为 docs-only，不重跑 product test。

### Fresh evidence

- `gofmt -l internal/controller/nodes/types.go internal/controller/store/nodes/repository.go internal/controller/store/nodes/repository_test.go migrations/controller/nodes/migrations.go migrations/controller/nodes/migrations_test.go`：empty。
- `git diff --check a250e33a4aaf4721e42643b94406b2030735ab04...HEAD`：PASS。
- exact allowed-path audit：PASS；仅修改本任务允许的 7 个文件路径。
- `go test ./migrations/controller/nodes ./internal/controller/store/nodes -run '^(TestDefinitionsCreateNodesMigration|TestRepositoryCreate)' -count=1`：PASS。
- 未运行 full/race/vet/security/coverage/source-catalog/unrelated broad gates。

### Ready handoff and limits

- 已交付最小 `Node` entity、`2002/create_nodes` provider、immediate `ON UPDATE/DELETE RESTRICT` credential FK/index、caller-owned DB + injected PM00 TxRunner `Repository.Create`、安全 diagnostics 和稳定 phases/causes。
- PM02 不修改 PM00 app composition；C00-F03 后续仍需显式追加 `nodes.Definitions()`，在该 composition 合入前不得声称 production Controller 会创建 nodes 表。
- 未实现 Node 其他 CRUD、C03 services、C04-F03/C01-F61 correction、HTTP/router/process、SSH、Reference 或相邻 Function；C00-F03 production migration composition 仍是后续独立任务。
- Merged delivery：PR [#138](https://github.com/wcyws/xui/pull/138)、merge `85be43117c034f80844aed949eea9ad09fd40b9c`、Worker issue [#136](https://github.com/wcyws/xui/issues/136) CLOSED；tracking [#38](https://github.com/wcyws/xui/issues/38) 保持开放。

### Post-merge closeout

- 无 Active Worker；正式 Worker session `019feea6-008a-7ff3-b6d7-c75f61342556` 已结束。远端实现分支已删除；本地实现分支仅因已结束 Worker worktree `/root/.codex/worktrees/588d/xui` 占用而待后续回收。
- Closeout PR [#139](https://github.com/wcyws/xui/pull/139) / branch `pm02/c01-f06-closeout` 基于 `origin/main@85be43117c034f80844aed949eea9ad09fd40b9c`，初始 docs head `6be3195aa47c86359a39be8d0d6d151352377260`；只更新本 Worker note 与 PM02 README。不运行产品测试、不启动相邻 Function、不合并；最终 exact head 以 live PR metadata 为准。
- C01-F06 Node entity、repository Create 与 PM02 `2002/create_nodes` provider 已进入 main；production composition 尚未进入 main，仍由后续 C00-F03 显式追加 `nodes.Definitions()`。

允许的临时变通和后续技术债：无。C00-F03 后续单独追加 nodes `Definitions()`；C01-F61 FK-restrict classification correction 在 C04-F03 前另做。

不在本任务处理：DB open/migrate/compose/close product lifecycle、PM00 app composition、C03 services、C04-F03/C01-F61 correction、HTTP/router/process、SSH、其他 Node CRUD、Reference、安全/coverage/governance/catalog或相邻 Function。
