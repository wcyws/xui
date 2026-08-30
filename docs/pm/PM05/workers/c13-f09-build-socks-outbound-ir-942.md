# PM05 Worker — C13-F09 BuildSocksOutboundIR

任务：C13-F09 `BuildSocksOutboundIR(outbound)`。

目标：依据 pinned Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`，把 resolved SOCKS
client outbound 映射为 PM05-owned typed neutral `OutboundIR`：单一 server endpoint 的 address、port、可选
username/password 认证与 user level。不得扩展 client-side UDP/runtime 行为。

包含的 Function IDs：仅 C13-F09。

输入/输出与调用接口：输入为扩展现有 `ResolvedOutbound` 的 typed SOCKS arm；输出为扩展现有
`OutboundIR` 的 typed SOCKS arm。必须先真实调用 C13-F12 `ValidateOutboundCombination`；future direct caller
是 C11-F04 `BuildNodeIR`，本轮不启动。保持 neutral ID/tag/protocol/send-through/dependency identity、确定性
与输入不变，并提供 exported caller-shaped seam。

主要代码路径与产品允许路径：仅 `internal/xraymodel/outbound/**`。

允许修改的文档路径：仅本文件。PM README、tracking #22、archive/index 与 GitHub lifecycle 由 PM 完成。

错误行为：validator failure、protocol mismatch 或明确字段错误均返回 zero `OutboundIR` 与 typed no-leak
domain error；不得产生 partial output、fallback 或 retry。只校验本合同需要的单 endpoint address、1–65535
port、认证配对与 user level 边界，不引入通用 schema、网络探测或无需求抽象。

Reference：`docs/catalog/reference_manifest.yaml` 的 Xray-core 条目；精确读取本 assigned worktree 内 pinned
checkout 的 `infra/conf/socks.go` 与 `proxy/socks/config.proto`。记录实际 commit、查看文件、采用与拒绝内容。

最小 DoD：完整合法映射；无认证与可选 username/password + level；协议不匹配；validator failure；必要字段
错误；exported caller-shaped seam；确定性与输入不变。运行 focused outbound tests、
`go test ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt 与相对 baseline 的 allowlist/diff 检查。

修改链路、调用关系与数据流闭环：resolved SOCKS arm → C13-F12 validator → typed single-server SOCKS arm in
`OutboundIR` → future C11-F04/compiler consumer；所有失败停止并返回零输出，本轮不连接 caller/renderer/compiler。

GitHub：PM tracking #22；Function Issue #942；唯一实现 branch
`pm05/c13-f09-build-socks-outbound-ir`；唯一产品 PR 由本 Worker 创建并关联 #942/#22，PM review、返修、验收、
合并与收口。

不在本任务处理：client-side UDP/runtime 行为、C13-F10、C13-F06、C11-F04、renderer/compiler、relay 裁决、
C13-F08 neutral Interface/Workers 返工；不得删除或裁决 fallback、备用、降级或兼容业务逻辑。

文档整理：Ready 前把实现、commit、实际路径、Reference、验证与遗留去重更新到本文件。若发现需修改 PM
README 或 archive index，给 PM 精确位置、影响与建议，不越权修改。

上下文规则：严格从 `docs/README.md` 唯一启动链开始；读取 USER_REQUIREMENTS、USER_DIALOGUE 索引、archive
索引、Worker route（本文件）、本文件、PRODUCT/DELIVERY/GITHUB、active catalog/call edges、C13-F12 与
C13-F08 精确历史及上述 Reference；不得递归通读 docs、全部 PM、全部 catalog 或历史。Zcode 未启用，禁止
读取、列举、恢复或管理任何 Zcode 对象。

环境与冲突上报：只使用当前 Linux 用户 capi 自己的 HOME/CODEX_HOME/认证/token 和 sudo/root 级权限；只在
创建流程分配的独立 cwd/worktree 工作，不进入、切换或清理 `/work/xui`、PM/Supervisor/Reviewer/其他 Role
worktree。启动先 fresh 核验 Session/Role、`gpt-5.6-luna`/reasoning `max`、uid/HOME/CODEX_HOME、完全访问、
cwd/worktree、GitHub token、origin/main、#22/#942、唯一 branch/PR 与 Active Role；baseline 是创建时 fresh
branch head，upstream main 是 `0bae4d06d393271f1f6cead3600eb7b97b79a2e0`。合同、文档或路径冲突立即停止并报
PM，不自行猜测。仅 token/credits/usage 不可用时保留 Session/branch/worktree，等待 PM 恢复；不记项目
blocker、不归档、不替换、不跨用户。

## Worker 状态

- 尚未创建；由 PM 在正式 Session materialize 后记录 exact Session/model/reasoning/cwd/worktree/baseline。
