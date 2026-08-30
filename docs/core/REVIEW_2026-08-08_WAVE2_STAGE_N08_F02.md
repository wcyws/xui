# Wave 2 下一切片复核：N08-F02（2026-08-08）

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## 结论

从 `main` `4f2324c` 唯一启动 PM08 `N08-F02 ValidateBundleTarget(manifest)`，2 points。只实现一个 Function，不与 N08-F01/F03/F04、N03-F03/F05 或 deployment IPC 合并。

该切片现在具备两个真实前置：PM07 已合入的 `internal/contracts/bundle.Manifest` v1 contract，以及 PM01 已通过 PR #60 合入的只读 `MetaRepository.GetMeta(key)`。它直接把新完成的 Node Meta read seam 接入 Wave 2 Bundle Apply 链，同时保持纯校验、无持久化副作用和单一 PM08 路径。

## 候选比较

| 候选 | 就绪性 | 纵向价值 | 共享/接口风险 | 结论 |
|---|---|---|---|---|
| PM08 `N08-F02` (2) | Bundle v1 + N03-F04 均已合入 | 解锁 `N02-F09` 部署校验阶段 | 仅 `internal/node/deploy/**`，通过窄 reader 消费 PM01 | **唯一选择** |
| PM01 `N03-F03` (2) | 技术上就绪 | 仅直接服务较后的 N08-F04 policy apply | 低，但不如 F02 直接形成跨 PM tracer | 暂缓 |
| PM01 `N03-F05` (2) | 技术上就绪 | 直接 caller 为 Wave 4 N09-F05 | 低，但近期纵向价值较低 | 暂缓 |
| PM00 `C00-F03` (3) | 未就绪 | Controller migration composition root | 仍无任何真实领域 migration provider；空列表属于伪完成 | 阻塞 |
| PM03 `C05-F01` (3) | AuthMaterial 已有，SSH endpoint/connection seam 未冻结 | SSH/bootstrap 杠杆高 | 可能引入 SSH 依赖与 `go.mod` 共享变更 | 暂缓 |
| PM06 `C14-F01` (3) | IR 已有且路径隔离 | 开启 compiler transport surface | 需对齐固定 Xray semantics，契约面大于本切片 | 暂缓 |

## 冻结接口与行为

- 包：`internal/node/deploy`。
- 复用 `internal/contracts/bundle.Manifest`；不得复制或修改 Bundle contract。
- 定义窄依赖 `MetaReader`，只含 `GetMeta(key string) (string, error)`；PM01 `*core.MetaRepository` 必须可直接满足。
- 推荐精确 seam：`NewBundleTargetValidator(meta MetaReader) *BundleTargetValidator` 与 `(*BundleTargetValidator).ValidateBundleTarget(manifest bundle.Manifest) error`。逻辑 public operation 保持 `ValidateBundleTarget(manifest)`，不增加 context、DB 或 Bundle payload 参数。
- 本地 Node ID metadata key 冻结为 `node.id`，常量由 `internal/node/deploy` 拥有；本切片只读，不 seed、不调用 SetMeta。后续真实 producer 必须消费同一 vocabulary，不得另造同义 key。
- 校验 `manifest.SchemaVersion == bundle.SchemaVersionV1`、`NodeID` 非空/非纯空白、`Slot` 仅 `bundle.SlotA`/`bundle.SlotB`，然后通过 `MetaReader.GetMeta("node.id")` 取得本机 Node ID，并与 manifest NodeID 做 exact match。
- unsupported schema、blank target、invalid slot、Node ID mismatch 必须是稳定、可区分的结构化 functional validation error；nil receiver/reader 安全失败。
- Meta reader 的 not-found/closed/SQL error 保留底层 cause 与 `errors.Is`/`errors.As` 语义，不伪装成 target mismatch。
- 诊断 identity 冻结为 `NODE_BUNDLE_TARGET_VALIDATE`；可包含 schema、target node、slot 与 validation phase，不得包含 Bundle component payload、TrafficPolicy 或 Xray JSON。
- 严格无副作用：不打开/迁移/关闭 DB，不读写 Bundle payload，不修改 manifest、Meta 或 Slot state。
- 不校验 Components、Digest、Xray JSON、TrafficPolicy、staging path 或 switch policy；这些属于 N08-F01/F03/F04/F05/F06。

## 路径边界

允许：

- `internal/node/deploy/**` production/tests；
- 一个 PM08 Worker handoff 文档与 `docs/pm/PM08/README.md` 状态更新。

禁止：

- `internal/contracts/bundle/**`、`internal/node/state/core/**`、`migrations/**`；
- PM01、PM07、Controller、IPC、Slot/Xray/policy 路径；
- `go.mod`/`go.sum`；
- N08-F01/F03/F04/F05/F06/F07/F08、N03-F03/F05 或任何 producer/seed。

## TDD 与验收

1. RED 表驱动测试先覆盖 v1/A 与 v1/B happy path、unsupported/blank schema、blank NodeID、invalid Slot、exact Node ID mismatch、nil receiver/reader。
2. fake `MetaReader` 证明只调用一次固定 key `node.id`；validation field 失败不得调用 reader。
3. reader not-found 与底层失败必须保持 `errors.Is`/`errors.As` cause；错误/日志不包含 Components JSON 或敏感 payload。
4. 输入 manifest 调用前后 deep-equal；无 FS/DB/process 副作用。
5. 最小调用方集成：临时 Node DB 经 `OpenStateDB -> MigrateStateDB -> SQL seed node.id -> MetaRepository -> BundleTargetValidator`，匹配通过、错节点失败、关闭 DB 保留 cause。SQL seed 仅在测试中，不新增 production producer。
6. fresh focused `-count=100`、focused race、gofmt、diff check、`go vet ./...`、`go test -count=1 ./...`、允许/禁止路径审计全过。

## 风险与技术债

- 当前生产生命周期尚未写入 `node.id`；N08-F02 会对缺失身份明确失败。这是诚实的后续 producer blocker，不得在本切片偷偷 seed。
- 源 planning catalog 的 PM/interface owner 仍保留历史 PM03/PM00 字段；active ownership 已将 N08-F02 交给 PM08。不要为本切片改写历史 source catalog。
- 当前用户的新 Sol task 额度在创建 Reviewer 时耗尽，因此本复核由 Supervisor 基于 live repo/canonical catalog 完成并持久化；实现仍必须等下一可用正式 PM08/Worker Session，不由 Supervisor 编码。

## PM kickoff 要点

正式 PM08 使用 `gpt-5.6-sol` / medium、完全访问的独立 project worktree，从不早于 `4f2324c` 的 main 启动；只创建一个 `gpt-5.6-luna` / max 正式 Worker。PM 先创建 Worker issue 并挂 tracking #41、冻结上述契约，再执行 RED/GREEN/handoff、顺序 Standards/Spec、fresh gate、Ready PR；不得 merge 或自动启动下一 Function。
