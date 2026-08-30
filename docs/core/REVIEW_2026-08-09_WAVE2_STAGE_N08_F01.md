# Wave 2 下一切片复核：N08-F01 InspectBundle（2026-08-09）

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## 结论

从精确基线 `39f9101bfcf6b87aecd48e8b92ab396261eeb2aa` 唯一启动 **PM08 `N08-F01 InspectBundle(path)`**。PM08 创建一个 Worker，只实现既有 N08-F01；不得并行启动第二个 PM/Worker，也不得顺带实现 N08-F03、N02-F09、Slot 或 Xray runtime。

这不是机械延续编号。选择理由是当前已有三段真实 provider 可直接闭合：PM07 的 `bundle.Bundle` v1 wire codec、PM08 已合入的 N08-F02 target validator，以及 PR #70 已接入真实 `xnode init --json` 生命周期的 exact `node.id` producer。N08-F01 只负责从真实本地 Bundle 文件恢复 `bundle.Manifest`，随后可由现有 N08-F02 对真实 Node identity 完成只读验证；本切片不伪装完整 Apply 已完成。

N08-F01 已包含在 541 个 Function / 1598 points 中，值为 3 points。本裁决不新增 Function、points 或调用边；计数保持 **541 / 1598 / 645**。

## 现场基线与全局审计

- 环境为 Linux `root`，工作树 `/root/.codex/worktrees/stage-review-wave2-next/xui`，Reviewer 分支 `reviewer/wave2-next-slice`；临时跨工作树读写探针无需批准即成功，符合 unrestricted / approval-never。
- Reviewer HEAD 是用户指定的 `39f9101bfcf6b87aecd48e8b92ab396261eeb2aa`。`origin/main` 仅额外包含 `2ef4800 docs: mark next stage review active`，不改变代码、catalog 或本裁决基线。
- `docs/core/STATUS.md:8-12,63-65` 与真实代码共同证明 PR #64、#70 已合入，N08-F02 存在且 production `node.id` writer blocker 已解除。
- `python3 docs/source/planning_v2.0/tools/audit_spec.py` fresh 通过 22/22；source manifest 的 23 个 hash entries 逐项 `OK`。
- active catalog fresh 统计：541 rows、541 unique Function IDs、0 duplicate、0 missing active PM、1598 points；645 rows、645 unique active edges、0 duplicate、0 missing endpoint。
- N08-F01 的 active owner/Worker/路径由 `docs/catalog/active_function_ownership.csv:383` 固定；唯一既有 caller edge 是 `N02-F09 -> N08-F01`（`docs/catalog/active_call_edges.csv:550`），均为 PM08 内部 ownership。
- 原始合同要求读取 Bundle path、返回 BundleManifest、只读且不做密码学验证（按 N08-F01 在旧 source catalog 精确查询）。current ownership 只认 active catalog，不得按历史角色信息越权。
- `bundle.Bundle` 已提供 `Manifest()` 与稳定 JSON `MarshalJSON/UnmarshalJSON`（`internal/contracts/bundle/bundle.go:143-155,225-250`）；N08-F01 不得复制 wire struct 或建立第二份 Manifest。当前 `Manifest()` 复制 descriptor slice，但其中 `json.RawMessage` backing bytes 不承诺 deep copy，N08-F01 不得把它描述成 payload immutability contract。
- N08-F02 已显式消费 `bundle.Manifest`，按 schema、Node ID、Slot 后读取一次 `node.id`（`internal/node/deploy/bundle_target.go:92-139`）。N08-F01 不得吞并或重复这段验证。

任务点名的 `docs/core/SUPERVISOR_QUICK_REFERENCE.md` 在本基线不存在。仓库实际 canonical 防漂移文件是 `docs/user/SUPERVISOR_REMINDER.md`，Reviewer 已按该文件读取；本裁决不创建第二份 Supervisor 入口。

## 候选矩阵

| 候选 | 已落地 provider | 当前缺口 | 裁决 |
|---|---|---|---|
| PM08 `N08-F01 InspectBundle(path)` | `bundle.Bundle` v1 codec；N08-F02；PR #70 production `node.id` | 只缺本地文件 inspection adapter；不依赖 Slot/compiler/IPC | **唯一选择** |
| PM03 `C05-F01 Dial(ctx, endpoint, auth)` | `CredentialRef/AuthMaterial` 类型与 SecretCodec 已有 | C04-F04 ResolveAuth、Credential Repository/Node endpoint provider 均未实现；`C05-F02` 的正式 call edge仍要求 C04-F04。单独 Dial 只能证明手工注入连接，尚不能闭合 Node/Credential 产品路径 | 暂缓，不把类型声明当 provider 闭环 |
| PM00 `C00-F03 RunControllerMigrations(db)` | DB open、Health、migration runner 已有 | 尚无任何真实 Controller 领域 migration provider；传空列表只会伪完成 | 阻塞；等待 PM02/PM04/PM17 至少一个真实 migration |
| PM00 `C00-F04 BuildController(deps)` / startup | DB seam 已有 | SSH、Compiler、TaskRunner 及真实 controller entrypoint 未齐；构造 nil/空 stub 不是 composition | 阻塞；不得建全局 registry 或 `init()` 自注册 |
| PM06 `C14-F01 CreateTransport(kind)` | PM05 最小 Neutral IR；固定 Xray-core reference | 当前 `NodeIR` 明确仍缺 transport/security，C11-F04 与 compiler consumer 未实现；孤立 default factory 会形成不可消费的第二模型 | 暂缓；先由后续阶段冻结 IR/transport seam，不在本轮跨 PM 改 PM05 |
| PM08 `N03-F06 SlotRepo.GetPair()` / N07 Slot | Node DB core 已有 | PM08-owned Slot migration/schema 与 `CoreSlot/SlotPair` 状态合同尚未落地；只读 repo 无表 provider | 阻塞；不得由 N03-F06 顺手拥有 migration |
| PM08 N04 runtime 后续 | N04-F01 real Xray config-test tracer 已有 | Active service/slot identity、RuntimeStatus 与 start/stop ownership 尚未形成生产 provider | 暂缓；不以 fake systemd 声称 runtime 闭环 |
| PM08 N08-F03..F08 | Bundle contract和 N08-F02 已有 | staging 格式、Traffic state、Slot lifecycle、IPC caller 或 deployment repository分别缺失 | 阻塞；不得与 N08-F01 打包并行 |

PM03 并非因 SSH library 尚未选择而永久阻塞；其 direct `C05-F01` 可以用显式 endpoint + 内存 `AuthMaterial` 实现。但本阶段要求优先真实产品闭环，而 `docs/pm/PM02/README.md:110-113` 明确 C04-F04 才负责 Repository load/decrypt，当前只存在类型与 codec。因此本轮不把手工构造 auth 的 transport test冒充 Node Inventory → Credential → SSH seam 已完成。

## 唯一 Function、owner 与允许路径

- Function：`N08-F01 InspectBundle(path)`，既有 3 points。
- PM/interface owner：**PM08**。
- implementation owner：**Worker**，active Worker unit `N08-F01`；历史 `WP-PM03-007` 只作溯源，不恢复旧 PM ownership。
- 允许产品路径：`internal/node/deploy/inspect_bundle.go`、`internal/node/deploy/inspect_bundle_test.go`；同包已有测试文件仅在不可避免时做最小调整。
- 允许交接路径：PM08 Worker note 与 `docs/pm/PM08/README.md`。
- 禁止：`internal/contracts/bundle`、PM01 state/install、PM03 Controller SSH/bootstrap、PM06 compiler、PM07 Controller deployment、Slot/migration、Node IPC、`go.mod/go.sum`、catalog 计数或 active call edge。

## 冻结合同

### Input

```go
func InspectBundle(path string) (bundle.Manifest, error)
```

- `path` 是 Node 本地 inbox 中一个 Bundle wire JSON 文件的精确路径；拒绝空值或全空白值，但不 trim 后改写合法路径。
- 不接收 Node ID、Slot、DB、validator、staging directory 或 cryptographic key；这些分别属于 N08-F02、N08-F03 或后续 Apply stages。
- 实现必须打开并完整解码一个 `bundle.Bundle`，复用其 public JSON unmarshal；不得只解析自建 manifest-only struct，否则会绕过共享 wire contract。

### Output

- 成功返回 `decodedBundle.Manifest()` 的 `bundle.Manifest`，包括 exact `SchemaVersion`、`NodeID`、`Slot`、`SwitchAfterApply` 与完整 component descriptors。按当前 shared API，`ComponentDescriptor.JSON` 会携带 opaque payload bytes；N08-F01 只是不解释、转换或另行暴露这些 bytes，不得声称将它们 scrub 掉。
- 不新建 `BundleManifest` duplicate type，不返回 open file handle 或整个 mutable `bundle.Bundle`。返回值沿用 shared `Manifest()` 的浅复制语义，不额外承诺 payload deep-copy/immutability。
- 当前 shared Manifest 没有 revision 字段；原始合同中的“revision”不得驱动 N08-F01 发明平行字段或修改 PM07 contract。后续 revision 需求由 PM07/PM08 单独对齐。
- schema、Node ID 与 Slot 的产品合法性不由 N08-F01 判断；它们原样交给 N08-F02。Inspect 成功不等于 target validation 或 Apply 成功。

### Errors and diagnostics

- stable event：`NODE_BUNDLE_INSPECT`；operation：`deploy.InspectBundle`。
- stable codes：
  - `node.bundle_inspect_path_invalid`：path 空或全空白，phase `path`；
  - `node.bundle_inspect_read_failed`：读取文件失败，phase `read`；
  - `node.bundle_inspect_decode_failed`：空文件、malformed/truncated JSON、wire type错误或第一个 JSON value 后仍有非空白数据，phase `decode`。
- error context 只包含 event、phase、path；不记录 component payload、credential 或整个 JSON。底层 `*os.PathError` / JSON cause 必须保持 `errors.Is/errors.As` 可见。
- unsupported schema、blank Node ID、invalid Slot 不是 inspect error；由现有 N08-F02 返回其已冻结的 target-validation code。未知 JSON fields 按共享 Bundle codec 当前兼容行为处理，不由 N08-F01擅自收紧。

### Idempotency and side effects

- 对同一未变化文件重复调用，返回等值 Manifest；不得删除、rename、chmod、truncate 或重写文件。
- 不打开/迁移/关闭 `state.db`，不读写 `node.id`，不调用 N08-F02，不创建 staging，不读取/解释 Xray 或 Traffic payload，不修改 Slot/Xray/systemd。
- 实现优先使用一次性 `os.ReadFile`，不引入 reader factory、长生命周期 handle 或额外 filesystem abstraction。
- 本 Function 不做 digest/checksum/signature 验证；v1 `Digest` 仍是 descriptive metadata。

## Acceptance

1. 用 public `bundle.NewBundle` + `AddComponent` + `json.Marshal` 生成真实 v1 wire file；N08-F01 从文件读取并逐字段返回 exact Manifest/component descriptors，包括 shared `ComponentDescriptor.JSON` 中的 opaque payload bytes；inspector 不解析、转换或单独暴露 payload。
2. blank path、missing path、directory/read failure、empty file、malformed/truncated JSON、wrong wire types、trailing second JSON value分别返回上述 stable code/phase，并保留底层 cause；失败无文件或状态变异。
3. unsupported schema、blank Node ID、invalid Slot 能成功 inspect，随后由既有 N08-F02 以其稳定错误拒绝，证明 stage ownership 未混淆。
4. production-provider integration：使用生产 `install.NewBootstrapper().InitNode`（temp Root、real executable agent source、`DryRun=true`）写入 exact `node.id`；写入一个匹配 Manifest 的 Bundle 文件；N08-F01 inspect 后，以重开的真实 state DB / `MetaRepository` 交给现有 `BundleTargetValidator`，exact match 成功，different Node ID 明确失败且 metadata/file均不变。不得用测试 SQL seed 代替 PR #70 writer。
5. 记录调用顺序为 file inspect → explicit N08-F02 validate；不得在 N08-F01 内隐藏 validator、DB 或 Apply orchestration。
6. focused tests fresh `-count=100`、focused race、`gofmt -l`、`git diff --check`、`go vet ./...`、`go test -count=1 ./...`、允许/禁止路径审计全部通过。
7. PM/PR 交接明确：只完成 N08-F01；N02-F09、N08-F03..F08、Slot、完整 deployment apply 仍未完成；Function/points/edges 不变。

## 依赖、排除与后续

- 直接复用 provider：PM07 `internal/contracts/bundle`、PM01 production Node identity/state provider、PM08 N08-F02。
- 不新增 direct call edge：catalog 仍只记录未来 `N02-F09 -> N08-F01`；acceptance 中的显式顺序是 caller-shaped integration evidence，不把 N08-F01 改成 N08-F02 orchestrator。
- N08-F03 的 staging/container语义尚未冻结，不进入本任务。Bundle v1 当前是 JSON wire container；不得借 N08-F01 发明 tar/zip layout。
- N08-F04 仍缺 PM10/N03-F03 policy-state provider；N08-F05/F06 仍缺 Slot lifecycle；N02-F09 仍需完整 Apply stages，均不得标记完成。
- 本切片不需要新增 Reference checkout。共享 bundle contract 与当前 Go JSON semantics 已足够；Xray payload仍是不透明字节，不发生 Xray 语义判断。
- PM08 完成并经 PM review/PR 合入后停止；Supervisor 再创建新的 Stage Reviewer 决定后续唯一切片，不自动延续 N08-F03。

## Stage finding

本次产品/ownership 裁决为 **0 blocker / 0 important findings**。另发现一项直接相关的文档状态漂移：PM08 README 仍写 PR #64 未合并且 `node.id` provider缺失；本 Reviewer PR 同步最小纠正，不改变产品合同、ownership、Function 或 points。
