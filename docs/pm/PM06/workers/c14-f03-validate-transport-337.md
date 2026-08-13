# C14-F03 — ValidateTransport(kind, config)

任务：为 PM06-owned 的 C14-F01 transport `Kind` / `Config` surface 建立第一个真实的 pre-render validity boundary。

包含的 Function ID：仅 `C14-F03`。

## 冻结合同

`ValidateTransport(kind, config)` 只校验当前已经合入的 C14-F01 types 能表达的字段，不渲染 Xray JSON，也不声称 final/full transport compatibility。

- Providers：package-owned `Kind`、`Config`，以及 `Raw` / `XHTTP` / `WS` / `GRPC` / `Hysteria` arms/defaults。
- Direct callers：严格为 C14-F04、C14-F05、C14-F06、C14-F07、C14-F08 → C14-F03。
- Direct callees：none。
- 输入 kind 必须是 `raw`、`xhttp`、`ws`、`grpc`、`hysteria` 之一，并且必须与 `config.Kind` 相同。
- 必须恰好有一个 matching settings arm 非 nil；matching arm 为 nil、存在多个 active arms 或 active arm 错误，必须产生 deterministic package-local findings。
- XHTTP mode 只接受空值、`auto`、`packet-up`、`stream-up`、`stream-one`。
- Hysteria 只接受 version `2`；UDP idle timeout 只接受 `0` 或 `2..600`。
- Findings 必须暴露稳定的 code/path 顺序，供后续 renderer 使用。

XMUX 无法由当前 C14-F01 `Config` 表达，归 C16 advanced-stream ownership；不得新增 XMUX field、扩展 C14-F01 types，或把本 Function 描述为完整兼容性校验。

Issue：[#337](https://github.com/wcyws/xui/issues/337)；PM tracking：[#298](https://github.com/wcyws/xui/issues/298)。

## 允许路径

- Product/tests：`internal/xraymodel/transport/**`。
- PM docs：`docs/pm/PM06/README.md` 与本 Worker note。
- GitHub：本 issue 与一个 implementation PR。

任何 PM05/其他 PM 路径、catalog/core/global docs 或跨 PM contract 变更都是 ownership blocker，必须停止实现并向 PM 报告。

## 必须证明

仅运行：

```text
go test -count=1 ./internal/xraymodel/transport
```

Focused tests 必须证明：

1. 每个 C14-F01 `CreateTransport` result 都能 clean validate。
2. unsupported/mismatched kind、nil matching arm、multiple active arms、wrong active arms 返回 deterministic package-local findings。
3. XHTTP 只接受冻结的五种 mode。
4. Hysteria 只接受 version 2 与 timeout 0 或 2..600。
5. finding code/path 有适合后续 renderer 的稳定顺序。

另对 touched Go files 运行 `gofmt -l`，并运行 `git diff --check`。不运行 full suite、coverage、broad lint 或 exact-Xray config tests。

## 明确排除

C14-F02 patch/set/clear/kind-switch；C14-F04..F09；C15/C16/C17；PM05 IR；security side/TLS/REALITY；keypair/cert；process/HTTP lifecycle；SSH/deploy/probe/snapshot/telemetry；schema/migration/router/UI；shared validation abstraction；aliases/case normalization；当前 C14-F01 types 之外的字段；Zcode assets。

## Worker lifecycle

- Worker Session：`019ffb7e-8ebc-7b43-9147-f08f952d32ee`
- PM Session：`019ffb7b-b057-7e43-bd17-9e9e55610e5b`
- Model/reasoning：`gpt-5.6-luna` / `max`
- Worktree：`/home/wcyws/.codex/worktrees/ca0f/xui`
- Branch：`codex/worker-c14-f03-validate-transport-337`
- Baseline：`origin/main@f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Startup：fresh fetch 后 `HEAD`、`main`、`origin/main` 均为上述 baseline；GitHub account `wcyws` active，HTTPS，repo scope；worktree clean 后开始本任务。
- Recovery：PM correction 已授权本 Worker 在唯一 allowed path 创建此 note；不创建 replacement session/branch。

## 完成时交接

完成时更新本节与 PM06 README，记录 final head、changed paths、focused tests、gofmt/diff evidence、Standards/Spec 自审、provider/caller/lifecycle 结论、known limits、blocker/debt，以及唯一 Ready（非 draft）且 unmerged PR。PR 标题为 `[PM06][C14-F03] Implement ValidateTransport(kind, config)`，正文包含 `Closes #337` 与 `Refs #298`。
