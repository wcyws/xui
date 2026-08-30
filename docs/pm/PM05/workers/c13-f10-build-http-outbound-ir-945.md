# PM05 Worker — C13-F10 BuildHTTPOutboundIR

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：C13-F10 `BuildHTTPOutboundIR(outbound)`。

目标：依据 pinned Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`，把 resolved HTTP
client outbound 映射为 PM05-owned typed neutral `OutboundIR`：单一 TCP server endpoint 的 address、port、
可选成对 username/password 认证与 user level。不得扩展 headers、runtime 或 compiler。

包含的 Function IDs：仅 C13-F10。

输入/输出与调用接口：输入为扩展现有 `ResolvedOutbound` 的 typed HTTP arm；输出为扩展现有
`OutboundIR` 的 typed HTTP arm。必须先真实调用 C13-F12 `ValidateOutboundCombination`；future direct caller
是 C11-F04 `BuildNodeIR`，本轮不启动。保持 neutral ID/tag/protocol/send-through/dependency identity、确定性
与输入不变，并提供 exported caller-shaped seam。

主要代码路径与产品允许路径：仅 `internal/xraymodel/outbound/**`。

允许修改的文档路径：仅本文件。PM README、tracking #22、archive/index 与 GitHub lifecycle 由 PM 完成。

错误行为：validator failure、protocol mismatch 或明确字段错误均返回 zero `OutboundIR` 与 typed no-leak
domain error；不得产生 partial output、fallback 或 retry。只校验本合同需要的单 endpoint address、1–65535
port 与 username/password 配对；`uint32` user level 原样映射，不引入通用 schema、网络探测或额外抽象。

Reference：Xray-core pinned commit `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的
`infra/conf/http.go` 与 `proxy/http/config.proto`。记录实际 commit、查看文件、采用与拒绝内容。

最小 DoD：完整合法映射；无认证与可选 username/password + level；协议不匹配；validator failure；地址、
端口、认证配对错误；exported caller-shaped seam；确定性与输入不变。运行 focused outbound tests、
`go test ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt 与相对 baseline 的 allowlist/diff 检查。

修改链路、调用关系与数据流闭环：resolved HTTP arm → C13-F12 validator → typed single-server HTTP arm in
`OutboundIR` → future C11-F04/compiler consumer；所有失败停止并返回零输出，本轮不连接 caller/renderer/compiler。

GitHub：PM tracking #22；Function Issue #945；唯一实现 branch
`pm05/c13-f10-build-http-outbound-ir`；唯一产品 PR 由本 Worker 创建并关联 #945/#22，PM review、返修、验收、
合并与收口。

不在本任务处理：headers、runtime、renderer/compiler、C13-F06、C11-F04、后续链、relay 裁决与 C15-F03；
不得删除或裁决 fallback、备用、降级或兼容业务逻辑。

文档整理：Ready 前把实现、commit、实际路径、Reference、验证与遗留去重更新到本文件。若发现需修改 PM
README 或 archive index，给 PM 精确位置、影响与建议，不越权修改。

上下文规则：严格从 `docs/README.md` 唯一启动链开始；完整读取 USER_REQUIREMENTS、USER_DIALOGUE 索引、
archive 索引、PM_INDEX route、本 task，再按需读取 PRODUCT/DELIVERY/GITHUB、active catalog/call edges、
C13-F12、C13-F09 精确历史与上述 Reference；不得递归通读 docs、全部 PM/catalog/历史。Worker 不列举、
读取、恢复、管理或等待 Zcode，候选只报 PM。

环境与冲突上报：只使用当前 Linux 用户 capi 自己的 HOME/CODEX_HOME/认证/token 和 sudo/root 级权限；
只在创建流程分配的独立 cwd/worktree 工作，不进入、切换或清理 `/work/xui`、PM/Supervisor/Reviewer/其他
Role worktree。启动先 fresh 核验 Session/Role、`gpt-5.6-luna`/reasoning `max`、uid/HOME/CODEX_HOME、完全
访问、cwd/worktree、GitHub token、origin/main、#22/#945、唯一 branch/PR 与 Active Role；baseline 是创建时
branch head，upstream main 是 `ee1250af9e10940f6f6b5ada56c6fc1646898d71`。合同、文档或路径冲突立即停止并
报 PM，不自行猜测。仅 token/credits/usage 不可用时保留 Session/branch/worktree，等待 PM 恢复；不记项目
blocker、不归档、不替换、不跨用户。

## Worker 状态

- 正式 Worker Session `01a052af-dd9f-77b1-8e03-0ecc06653619` 已 materialize，PM 启动验收通过；固定模型
  `gpt-5.6-luna` / reasoning `max`，当前用户 `capi`（uid 1002），完全访问/root 级能力，assigned
  cwd/worktree `/home/capi/.codex/worktrees/4550/xui`。PM Session `01a052ac-ab9b-7b22-be33-4193b9b8c808`
  是唯一管理者。
- 启动产品 baseline 为 `07596b1cac930f9ca2b4497e55ea3904eae383bc`；产品修改前已在唯一 branch
  `pm05/c13-f10-build-http-outbound-ir` 执行 `git pull --ff-only`，吸收 lifecycle docs head
  `648f58d021a28f85fa3b39220b53333f58cb2046`，随后执行 `git merge --no-edit origin/main`，当前
  integrated baseline/merge head 为 `32003df084def05ba2c1a43519c9b91d650d365c`。fresh upstream
  `origin/main` 为 `ac6981e077ca19b3c3a595c7d052053e347b5431`，是任务创建时
  `ee1250af9e10940f6f6b5ada56c6fc1646898d71` 的前进值，并包含 C13-F09 merge
  `38a912cb1f69cc94f3d0ec30031c1bd15e90fb15`。后续 diff 同时区分原始启动 baseline、upstream main 与
  lifecycle docs。
- pinned Reference checkout 已在本 assigned worktree 的 ignored `reference_projects/Xray-core`，detached
  at `5ca6f4b7d4dc20a881d4330e498892697627ec0c`；本轮精确读取 `infra/conf/http.go` 与
  `proxy/http/config.proto`。

## Implementation evidence

- 已在 `internal/xraymodel/outbound/http.go` 新增 `HTTPConfig` 与 exported
  `BuildHTTPOutboundIR(outbound ResolvedOutbound) (OutboundIR, error)`，并在现有 caller-shaped
  `ResolvedOutbound`/`OutboundIR` 中加入 typed `HTTP` arm。数据流为 `ResolvedOutbound.HTTP` → 真实调用
  `ValidateOutboundCombination`（zero transport/security/final mask）→ protocol/endpoint/auth 字段校验
  → typed single-server `OutboundIR.HTTP`；future C11-F04、renderer/compiler 均未连接。
- 采用 pinned Xray-core `infra/conf/http.go` 中 `HTTPClientConfig` 的单一 `Address`/`Port`、`Level`、
  `Username`/`Password` account 映射，以及 `proxy/http/config.proto` 中 `ClientConfig.server`、
  `ServerEndpoint` 与 typed `Account` 的 neutral 对应关系。拒绝 `Servers` 多 endpoint、`Headers`、
  `Email`、server-side `HTTPServerConfig`、client-side runtime 行为、raw user/compatibility aliases；
  不生成 Xray final JSON。
- 失败路径均返回 zero `OutboundIR` 与 `xray.outbound.http_invalid` typed no-leak error；地址仅接受非空且
  无首尾空白，端口限于 1–65535，认证要求 username/password 成对，`uint32` user level 原样保留。
  focused outbound tests、`go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、
  gofmt 与 `git diff --check` 当前均通过。

## Ready handoff

- Ready 时产品实现 commit 为 `3fb0d21f8eea913242e4160e7e1484d5ca02865a`，已推送当时唯一 branch
  `pm05/c13-f10-build-http-outbound-ir`；唯一产品 PR 为
  [#946](https://github.com/wcyws/xui/pull/946)，标题含 `[PM05][C13-F10]`，关联 #945 与 #22，并以该状态交由
  PM review/返修/验收/合并/收口；最终状态见下方 Lifecycle closeout。
- 实际 Worker 修改路径仅为 `internal/xraymodel/outbound/freedom.go`、`http.go`、`http_test.go`、
  `http_external_test.go` 与本 task；产品 allowlist 仅 `internal/xraymodel/outbound/**`，未修改
  `internal/xraymodel/ir`、validator、transport/security/advanced、renderer/compiler、go.mod 或其他
  Function。启动 baseline `07596b1…` 与 upstream `origin/main=ac6981e…` 的差异仅作 integrated baseline
  记录；merge 引入的 upstream/lifecycle docs 不属于本 Worker 产品实现 diff。
- 验证证据：`go test -count=1 ./internal/xraymodel/outbound/...`、
  `go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt、
  `git diff --check` 全部通过；覆盖完整映射、无认证、认证与 level、协议/validator/字段失败、zero output、
  no-leak、导出 caller seam、确定性与输入不变。
- 遗留/阻塞：无。C13-F12 → C13-F10 → future C11-F04 的调用链已闭环到本 provider；C11-F04、C13-F06、
  headers/runtime、renderer/compiler、relay/C15-F03 仍按合同未启动，未删除或裁决 fallback/备用/降级/兼容逻辑。

## Lifecycle closeout

- PM05 accepted fixed head `5322f20753329ccc3246236d0ec4dee89f358430` without rework；PM acceptance docs head
  `95bf038c1658b478ca0b4460ac69d9682a70b7a8`。PR #946 merged as
  `811de79b049d62116bd73910f9ebad17c2109c0e`；Function Issue #945 is CLOSED。
- PM 在 fixed head 现场复跑 focused/full xraymodel tests、xraymodel vet、gofmt、diff check，并核对完整 branch
  allowlist、PR metadata、调用链和 no-leak error；全部通过。merged main 再次通过同一最小验证。
- Worker Session `01a052af-dd9f-77b1-8e03-0ecc06653619` 已归档；其 clean assigned worktree
  `/home/capi/.codex/worktrees/4550/xui` 与本地/远端唯一 task branch 已回收。
- C13-F10 完成且无 blocker/技术债。C11-F04 可消费 typed HTTP arm，但仍等待 C13-F06；caller、headers、
  runtime、renderer/compiler、relay/C15-F03 均未在本轮启动。
