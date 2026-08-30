# C15-F06 — GenerateRealityShortID()

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：实现 PM06-owned、无状态的 REALITY short ID 生成函数。

目标：`GenerateRealityShortID() (string, error)` 每次成功读取 8 个 `crypto/rand` 字节并返回 16 个 lowercase hex 字符；失败返回空串与 error。

包含的 Function IDs：仅 `C15-F06`。

输入/输出与调用接口：public API 无输入；输出 `string, error`。成功值非空、exact 16 chars、lowercase hex，解码后 exact 8 bytes。随机源失败返回 `""` 并保留 cause，不重试、不返回固定或部分值。

主要代码路径：`internal/xraymodel/security/**`；本 note；PM06 README。

需要保持的错误/日志行为：无日志、持久化、缓存或外部副作用；不新增 shared error code。允许一个 package-private `io.Reader` seam 仅供 deterministic format/error 单测，public API 必须继续使用 `crypto/rand.Reader` 且保持无输入。

Reference 文件：固定 Xray-core `v26.7.28` / `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_security.go`。证据：REALITY short ID 落入 8-byte field；输入为 hex，最长 16 chars，malformed hex 失败。采用 full-width 8 bytes / 16 lowercase hex 作为 canonical generator 输出；拒绝复制 REALITY config/build、side/server/client、keypair/certificate 或 renderer。

完成后如何证明行为：deterministic reader 成功测试验证 exact 16 lowercase hex 且解码为 exact 8 bytes；error reader 验证空串、non-nil error 与 cause；一个 exported-call smoke 验证 production `crypto/rand` 路径格式。只运行 `go test -count=1 ./internal/xraymodel/security`、`gofmt -l`、`git diff --check`；不做唯一性/概率循环、统计、stress、broad matrix 或 fake caller。

修改链路、调用关系与数据流闭环：`crypto/rand.Reader` → exact 8 bytes → lowercase hex encoder → returned string；随机源 error → empty string + preserved error。active call graph 无 C15-F06 function edge；“UI 可重新生成”只表示未来 caller 可再次调用，不创建 UI/API/cache。

GitHub PM issue / Worker issue：[#298](https://github.com/wcyws/xui/issues/298) / [#305](https://github.com/wcyws/xui/issues/305)。Worker 创建唯一 Draft PR，正文 `Closes #305`、`Refs #298`；PM fixed-head 验收后标 Ready，不合并。

允许的临时变通和后续技术债：无。

不在本任务处理：C15-F01..F05/F07/F08、SecurityConfig/REALITY settings、side、renderer/compiler、keypair/certificate provider、UI/API/cache、PM05/shared IR/schema、security config、概率统计、安全专项、无关测试；不得读取、修改或依赖任何 Zcode 资产。

Worker lifecycle（启动验收已通过）：Session `019ffa1a-f369-74b0-8df3-fc4275f2c086`；runtime metadata `gpt-5.6-luna/max`；root、`HOME=/root`；`danger-full-access/approval never`；独立 worktree `/root/.codex/worktrees/4faf/xui`；clean detached seed `c7caf331ca8f1a22c8d1ea21ae59f9c5aaa1e39c`；status `active`。

实现证据（2026-08-13）：branch `codex/worker-c15-f06-reality-short-id-305`，commit `c7710b81b22c3a1fbbc00b5890d568810879eab3`；`internal/xraymodel/security/reality_short_id.go` 仅实现 `GenerateRealityShortID()`；public API 直接传入 `crypto/rand.Reader`，package-private helper exact read 8 bytes 后编码为 16 个 lowercase hex 字符，reader error 原样返回并返回空串。focused 验证：`go test -count=1 ./internal/xraymodel/security` 通过；`gofmt -l` 无输出；`git diff --check` 无输出。测试仅覆盖 deterministic format/decode、一个 preserved error cause 与 production reader smoke。

Completion / PM fixed-head closeout：PM review of PR head `70ae6c830d133c90c6626bac100068145ddcdc0d` passed with Standards `0` / Spec `0`; chain/data flow closed and no extra code. Fresh PM evidence: `go test -count=1 ./internal/xraymodel/security` PASS (`0.002s`); `gofmt -l` and `git diff --check` produced no output; worktree clean. Implementation head remains `c7710b81b22c3a1fbbc00b5890d568810879eab3`；Draft PR [#306](https://github.com/wcyws/xui/pull/306) remains open and unmerged.

Handoff：public API 无输入；唯一 package-private reader seam 只服务 deterministic/error tests；无 UI/API/cache、持久化、日志、shared IR/schema 或其他 C15 Function 变更。C15-F06 已获 PM accepted；PR #306 已由 PM 标记 Ready、保持未合并并交 Supervisor。
