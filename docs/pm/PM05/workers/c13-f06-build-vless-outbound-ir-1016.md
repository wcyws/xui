# C13-F06 Worker — BuildVLESSOutboundIR

## 任务与边界

- 唯一 Function：C13-F06 `BuildVLESSOutboundIR(outbound)`；PM05 tracking #22；Function Issue #1016；唯一 branch `pm05/c13-f06-build-vless-outbound-ir`；PR target `main`。
- baseline：`d3529e1cd84b2372c155e1313b25ae80e1959546`，包含 PR #1015 冻结的 [`PRODUCT.md`](../../../core/PRODUCT.md#中转入口身份与内部凭据) 合同。
- 用户/内部能力：提供 future C11-F04 缺少的 typed neutral VLESS relay outbound seam；用户入口 identity 与内部 RelayLink transport credential 分离。

## 唯一启动链与 fresh preflight

从 `docs/README.md` 开始，完整读取 `USER_REQUIREMENTS.md`、`DELIVERY.md`、`GITHUB.md`，再读取本 task；普通 Worker 不读取或管理 Zcode。随后只按需读取 C13-F06/C13-F12/C11-F04 catalog/call edges、PRODUCT 对应合同、目标代码和 pinned Reference。

实现前向唯一 PM 返回并等待验收：正式 task/session ID 与 Role、`gpt-5.6-luna` / reasoning `max`、Linux `root`/uid 0、`HOME=/root`、`CODEX_HOME=/root/.codex`、filesystem unrestricted/approval disabled、创建流程分配的 cwd/独立 worktree、branch/HEAD/baseline/origin-main、GitHub auth、#22/#1016/PR 与重复项。只在自己的 assigned worktree；禁止进入、切换、读取、修改或清理 `/work/xui`、Supervisor、PM、Reviewer、旧 Worker 或其他 Role worktree。未通过 PM 启动验收不得实现。

## 冻结合同与数据流

- 输入沿用 PM05 `ResolvedOutbound` 的 neutral `ID`、`Tag`、`Protocol`、`SendThrough`、`DependencyOutboundID`，增加最小 typed `VLESSConfig` arm：单一 landing `Address`/`Port`、单一系统内部 RelayLink VLESS `ServiceUUID`、现有 typed `transport.Config`、`security.SecurityConfig`、`advanced.FinalMaskConfig`。
- 禁止输入或输出 `ir.GlobalClient`、`ir.ClientRef`、email、用户 client ID/name 或普通用户 identity；`ServiceUUID` 只能来自对应 RelayLink 的内部 service credential。不得生成、替换或猜测 UUID。
- 输出为 PM05-owned `OutboundIR`，保留全部 neutral 字段和 typed VLESS arm，不写最终 Xray JSON alias。
- direct provider：C13-F12 `ValidateOutboundCombination`。必须第一步真实传入 input protocol/transport/security/final-mask；失败立即停止。不得复制或改动 matrix。
- future consumer：C11-F04，仅提供 public caller-shaped seam，不实现、不启动。
- 数据流：future RelayLink resolution/C11-F04 → `ResolvedOutbound.VLESS` → `BuildVLESSOutboundIR` → C13-F12 → typed `OutboundIR.VLESS` → future compiler。

## 行为、错误与最小证明

- P0 仅接受 `VLESS + RAW + REALITY`。RAW/REALITY 为输入中的现有 typed seams；现有 C13-F12 更宽 combination matrix 保持不变。
- endpoint 最小边界：address 非空且无首尾空白；port 为 `1..65535`；ServiceUUID 是标准 canonical UUID 文本。不得增加 DNS/IP 解析、探测、通用 endpoint/schema 或 flow/encryption/email/user-level 字段。
- validator failure、protocol mismatch、非 RAW/REALITY、endpoint/UUID 失败均返回 zero `OutboundIR` 与稳定 PM05 typed no-leak error/context；context 只保留 outbound ID、path、stable validation code，不包含 address、UUID、REALITY key 或其他 credential。无 partial output、fallback、retry、隐式修正。
- 重复调用确定；不得修改或 alias 输入及其 nested transport/security/final-mask slices/pointers。必要时做最小深拷贝，禁止通用 clone 抽象。
- public seam 最小测试证明：真实 validator-first stop；内部 identity 与 GlobalClient/ClientRef/email 分离；RAW+REALITY 主映射；protocol/combination/endpoint/UUID 失败的 typed error/zero output/no leak；determinism/no mutation/no alias。不得做覆盖率、安全审计或无关矩阵。

## 允许路径、Reference 与验证

- 产品仅允许 `internal/xraymodel/outbound/**`；文档仅允许本文件。PM README/#22 lifecycle 由 PM 管理。
- 禁止修改 `internal/xraymodel/ir/**`、`inbound/**`、`transport/**`、`security/**`、`advanced/**`、compiler、catalog、PRODUCT/STATUS、PM README、其他 Worker 文件、`go.mod` 或 Relay repository/schema。
- pinned Reference：Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`。只核对 `infra/conf/vless.go`、`proxy/vless/outbound/config.proto`、`proxy/vless/account.proto`，记录采用的 one endpoint/one user/UUID 事实与拒绝的 renderer/schema/extra account fields。
- fresh 验证：`go test -count=1 ./internal/xraymodel/outbound/...`、`go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、`test -z "$(gofmt -l internal/xraymodel/outbound)"`、`git diff --check` 与 baseline allowlist。

## 2026-08-31 Worker preflight evidence

- Formal Session/Role: session/thread `01a05583-24f7-7651-b666-f7281e5166a2`, unique PM05 Worker, created with `gpt-5.6-luna` and reasoning `max`; fresh task status `active`.
- Environment: Linux `root`, uid 0; `HOME=/root`; `CODEX_HOME=/root/.codex`; filesystem unrestricted and approval disabled; assigned cwd/worktree `/root/.codex/worktrees/911f/xui`.
- Git: branch `pm05/c13-f06-build-vless-outbound-ir`; HEAD `9beee1e502e3c3fb12128f6eda7d9f07d14c8e16`; upstream `origin/pm05/c13-f06-build-vless-outbound-ir` at the same commit; `origin/main`/baseline `d3529e1cd84b2372c155e1313b25ae80e1959546`; ahead/behind `0/0`; worktree clean; remote branch resolves to the same HEAD.
- GitHub: root-owned auth `wcyws`; #22 OPEN records Active C13-F06; #1016 OPEN records the frozen contract, branch, baseline and `Refs #22`; no open or historical PR for the exact task branch, and no duplicate C13-F06 Worker Issue/PR/branch.
- No product implementation or product-path change has been made; this preflight is the only task-file update in this commit.

## Implementation and Reference evidence

- RED→GREEN: the initial public-seam test compile failed because `BuildVLESSOutboundIR`, `VLESSConfig`, and the VLESS arms did not exist; the focused outbound suite then passed after the minimum implementation was added.
- Implementation: `VLESSConfig` contains one landing `Address`/`Port`, one internal `ServiceUUID`, and the existing typed transport/security/final-mask seams. `BuildVLESSOutboundIR` calls C13-F12 first with the actual four typed inputs, narrows P0 to VLESS+RAW+REALITY, preserves neutral identity fields, returns zero output with `xray.outbound.vless_invalid` typed context on failure, and deep-copies the VLESS typed seams on success.
- Pinned Reference checked at Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`: `infra/conf/vless.go` builds a single `vnext` endpoint and enforces one `vnext`/one `users` member; `proxy/vless/outbound/config.proto` carries one `ServerEndpoint vnext`; `proxy/vless/account.proto` carries the UUID `id` on one VLESS account. Adopted only the one-endpoint/one-user/UUID shape; rejected Xray renderer/schema details and extra account fields (`email`, `flow`, `encryption`, reverse/test fields) from this neutral builder.
- Verification: `go test -count=1 ./internal/xraymodel/outbound/...`, `go test -count=1 ./internal/xraymodel/...`, `go vet ./internal/xraymodel/...`, `test -z "$(gofmt -l internal/xraymodel/outbound)"`, and `git diff --check` all pass. Tests cover public caller shape, validator-first stop, P0 restriction, protocol/endpoint/UUID failures with zero output and no secret leakage, neutral identity mapping, determinism, no input mutation, and no nested seam aliasing.

## 禁止范围与交接

不实现 SS2022/Shadowsocks、复杂路由、Balancer、流量/配额、共享复用、多跳、C15-F03、landing inbound、C11-F04、compiler/renderer、Relay repository/schema；不删除任何业务 fallback、备用/降级或历史兼容代码。发现 shared contract、越界修改、产品歧义或 current 冲突时立即按 Worker → PM → Supervisor 上报，不自行裁决。

## Ready handoff

- Exact branch/head: `pm05/c13-f06-build-vless-outbound-ir` at `ab85cc1666996e77f69e4e2a73c64f0b86c46497`, pushed and synchronized with `origin/pm05/c13-f06-build-vless-outbound-ir`; preflight commit `3769a15ce7c69a8da536bf61fc10377a393f5767`, implementation commit `ab85cc1666996e77f69e4e2a73c64f0b86c46497`.
- Unique PR: [#1017](https://github.com/wcyws/xui/pull/1017), target `main`, `Closes #1016`, `Refs #22`; Worker created and maintains it, and has not merged the PR or closed either Issue.
- Changed paths: `internal/xraymodel/outbound/freedom.go`, `internal/xraymodel/outbound/vless.go`, `internal/xraymodel/outbound/vless_external_test.go`, `internal/xraymodel/outbound/vless_test.go`, and this task file only. The pre-existing branch setup commit retains the PM README/task creation diff; Worker did not edit PM README lifecycle content.
- Call/data flow: future RelayLink resolution/C11-F04 supplies `ResolvedOutbound.VLESS`; `BuildVLESSOutboundIR` passes the actual four typed seams to C13-F12 first, applies the frozen P0 check, then returns neutral identity plus copied typed `OutboundIR.VLESS` for the future compiler. C11-F04, compiler, landing inbound, Relay repository/schema and matrix remain untouched.
- Fresh tests: `go test -count=1 ./internal/xraymodel/outbound/...`; `go test -count=1 ./internal/xraymodel/...`; `go vet ./internal/xraymodel/...`; `test -z "$(gofmt -l internal/xraymodel/outbound)"`; `git diff --check` — all PASS before PR creation. RED compile evidence and the implementation/Reference notes are recorded above.
- Reference: Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`, limited to the three pinned VLESS files; one endpoint/one user/UUID was adopted, renderer/schema and extra account fields were rejected.
- Blocker/debt: none; no authorized unfinished debt. Task document 已整理并记录 preflight、implementation、Reference、verification 与本 handoff；PM05 README/#22 lifecycle remains PM-owned。

Worker 不合并 PR、不关闭 Issue、不归档自己、不启动下一 Function。

## PM fixed-head acceptance

- PM 在 exact Worker Ready head `644babc4b009e59b5a46e8efeedbe3f049d40989` 独立核对完整 diff 与 baseline allowlist：产品仅修改 `internal/xraymodel/outbound/**`，Worker 证据仅本文件；PM README 是 branch setup 中的 PM-owned lifecycle 修改。未触碰 catalog、compiler、Relay repository/schema 或其他 ownership。
- public seam 与实现直接证明 `BuildVLESSOutboundIR` 第一阶段把 actual protocol/transport/security/final-mask 传给 C13-F12；随后只接受 VLESS+RAW+REALITY，并映射单一 endpoint、内部 service UUID 和 neutral identity。错误均为 zero `OutboundIR`、稳定 typed no-leak context；成功结果确定、不修改或 alias nested typed seams。
- PM fresh 通过 `go test -count=1 ./internal/xraymodel/outbound/...`、`go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt 与 `git diff --check`。Reference 记录与 pinned source 一致；无 fallback、兼容、matrix 或越界扩张。允许合并原 PR #1017。
