# 技术合同：N08-F01 InspectBundle（2026-08-09）

## 冻结合同

### Input

```go
func InspectBundle(path string) (bundle.Manifest, error)
```

- `path` 是 Node 本地 inbox 中一个 Bundle wire JSON 文件的精确路径；拒绝空值或全空白值，但不 trim 后改写合法路径。
- 不接收 Node ID、DB、validator、staging directory 或 cryptographic key；这些分别属于 N08-F02、N08-F03 或后续 Apply stages。
- 实现必须打开并完整解码一个 `bundle.Bundle`，复用其 public JSON unmarshal；不得只解析自建 manifest-only struct，否则会绕过共享 wire contract。

### Output

- 成功返回 `decodedBundle.Manifest()` 的 `bundle.Manifest`，包括 exact `SchemaVersion`、`NodeID`、`RevisionID`、`CoreType`、`CoreVersion` 与完整 component descriptors。按当前 shared API，`ComponentDescriptor.JSON` 会携带 opaque payload bytes；N08-F01 只是不解释、转换或另行暴露这些 bytes，不得声称将它们 scrub 掉。
- 不新建 `BundleManifest` duplicate type，不返回 open file handle 或整个 mutable `bundle.Bundle`。返回值沿用 shared `Manifest()` 的浅复制语义，不额外承诺 payload deep-copy/immutability。
- Manifest 使用现行 `bundle.xui/v2` 的 `revisionId` 与 Core 元数据；字段来源见 [PM07 #1171 共享合同](../pm/PM07/workers/bundle-single-config-1171.md)。Inspect 不另建平行字段。
- schema、Node ID 的产品合法性不由 N08-F01 判断；它们原样交给 N08-F02。Inspect 成功不等于 target validation 或 Apply 成功。

### Errors and diagnostics

- stable event：`NODE_BUNDLE_INSPECT`；operation：`deploy.InspectBundle`。
- stable codes：
  - `node.bundle_inspect_path_invalid`：path 空或全空白，phase `path`；
  - `node.bundle_inspect_read_failed`：读取文件失败，phase `read`；
  - `node.bundle_inspect_decode_failed`：空文件、malformed/truncated JSON、wire type错误或第一个 JSON value 后仍有非空白数据，phase `decode`。
- error context 只包含 event、phase、path；不记录 component payload、credential 或整个 JSON。底层 `*os.PathError` / JSON cause 必须保持 `errors.Is/errors.As` 可见。
- unsupported schema、blank Node ID 不是 inspect error；由现有 N08-F02 返回其已冻结的 target-validation code。未知 JSON fields 按共享 Bundle codec 当前兼容行为处理，不由 N08-F01擅自收紧。

### Idempotency and side effects

- 对同一未变化文件重复调用，返回等值 Manifest；不得删除、rename、chmod、truncate 或重写文件。
- 不打开/迁移/关闭 `state.db`，不读写 `node.id`，不调用 N08-F02，不创建 staging，不读取/解释 Xray 或 Traffic payload，不修改 Xray/systemd。
- 实现优先使用一次性 `os.ReadFile`，不引入 reader factory、长生命周期 handle 或额外 filesystem abstraction。
- 本 Function 不做 digest/checksum/signature 验证；`Digest` 仍是 descriptive metadata。

## Acceptance

1. 用 public `bundle.NewBundle` + `AddComponent` + `json.Marshal` 生成真实 v2 wire file；N08-F01 从文件读取并逐字段返回 exact Manifest/component descriptors，包括 shared `ComponentDescriptor.JSON` 中的 opaque payload bytes；inspector 不解析、转换或单独暴露 payload。
2. blank path、missing path、directory/read failure、empty file、malformed/truncated JSON、wrong wire types、trailing second JSON value分别返回上述 stable code/phase，并保留底层 cause；失败无文件或状态变异。
3. unsupported schema、blank Node ID 能成功 inspect，随后由既有 N08-F02 以其稳定错误拒绝，证明 stage ownership 未混淆。
4. production-provider integration：使用生产 `install.NewBootstrapper().InitNode`（temp Root、real executable agent source、`DryRun=true`）写入 exact `node.id`；写入一个匹配 Manifest 的 Bundle 文件；N08-F01 inspect 后，以重开的真实 state DB / `MetaRepository` 交给现有 `BundleTargetValidator`，exact match 成功，different Node ID 明确失败且 metadata/file均不变。不得用测试 SQL seed 代替 PR #70 writer。
5. 记录调用顺序为 file inspect → explicit N08-F02 validate；不得在 N08-F01 内隐藏 validator、DB 或 Apply orchestration。
