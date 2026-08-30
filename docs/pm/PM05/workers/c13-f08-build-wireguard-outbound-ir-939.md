# PM05 Worker — C13-F08 BuildWireGuardOutboundIR

任务：C13-F08 `BuildWireGuardOutboundIR(outbound)`。

目标：把 resolved WireGuard/WARP outbound 映射为 PM05-owned typed neutral `OutboundIR`。依据 pinned
Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 冻结本任务要求的 private key、addresses、
peers（endpoint/public key/pre-shared key）、reserved bytes、interface、MTU、workers；不实现 WARP 账户向导。

包含的 Function IDs：仅 C13-F08。

输入/输出与调用接口：输入为扩展现有 `ResolvedOutbound` 的 typed WireGuard arm；输出为扩展现有
`OutboundIR` 的 typed WireGuard arm。必须先真实调用 C13-F12 `ValidateOutboundCombination`；future direct
caller 是 C11-F04 `BuildNodeIR`，本轮不启动 caller。保持 neutral ID/tag/protocol/send-through/dependency
identity、确定性和输入不变。

主要代码路径：`internal/xraymodel/outbound/**`。

允许修改的代码路径：仅 `internal/xraymodel/outbound/**`。

允许修改的文档路径：仅本文件。PM README、tracking、archive/index 和 GitHub lifecycle 由 PM 完成。

错误行为：validator failure、protocol mismatch 或明确字段错误均返回 zero `OutboundIR` 与 typed no-leak
domain error；不得产生 partial output、fallback 或 retry。按现有 outbound builder 风格做证明本合同所需的
最小字段校验，不引入通用 schema 或无需求抽象。

Reference：manifest `docs/catalog/reference_manifest.yaml` 的 Xray-core 条目；精确读取 pinned checkout 的
`infra/conf/wireguard.go` 及其直接 WireGuard config 类型。记录实际 commit、查看文件、采用与拒绝内容。

最小 DoD：完整合法映射；reserved/interface；协议不匹配；validator failure；exported caller-shaped seam；
确定性与输入不变。运行 focused outbound tests、`go test ./internal/xraymodel/...`、
`go vet ./internal/xraymodel/...`、gofmt 与相对 baseline 的 allowlist/diff 检查。

修改链路、调用关系与数据流闭环：resolved WireGuard arm → C13-F12 validator → typed WireGuard arm in
`OutboundIR`；所有失败停止并返回零输出；不连接 renderer/compiler。

GitHub：PM tracking #22；Function Issue #939；唯一实现 branch
`pm05/c13-f08-build-wireguard-outbound-ir`；唯一产品 PR 由本 Worker 创建并关联 #939/#22，PM review、返修、
验收和合并。

不在本任务处理：C13-F06 relay、C13-F09/F10、C11-F04、C15-F03 allowInsecure/removed-feature、renderer、
compiler、WARP 账户生成/导入；不得删除或裁决任何 fallback、备用、降级或兼容业务逻辑。

文档整理：Ready 前把实现、commit、实际路径、Reference、验证与遗留更新到本文件；去重并修正过时 current。
若发现需修改 PM README 或 archive index，给 PM 精确位置、影响与建议，不越权修改。

上下文规则：严格从 `docs/README.md` 唯一启动链开始；读取 USER_REQUIREMENTS、USER_DIALOGUE 索引、archive
索引、Worker route（本文件）、本文件、PRODUCT/DELIVERY/GITHUB、active catalog/call edges、C13-F12/C13-F07
精确任务历史与上述 Reference；不得递归通读 docs、全部 PM、全部 catalog 或历史。Zcode 未启用，禁止读取、
列举、恢复或管理任何 Zcode 对象。

环境与冲突上报：只使用当前 Linux 用户 capi 自己的 HOME/CODEX_HOME/认证/token 和 sudo/root 级权限；只在
创建流程分配的独立 cwd/worktree 工作，不进入或清理 `/work/xui`、PM/Supervisor/Reviewer/其他 Role
worktree。启动先 fresh 核验 Session/Role、`gpt-5.6-luna`/reasoning `max`、uid/HOME/CODEX_HOME、完全访问、
cwd/worktree、GitHub token、origin/main、#22/#939、唯一 branch/PR 与 Active Role；baseline 是创建时 fresh
main/branch head。合同、文档或路径冲突立即停止并报 PM，不自行猜测。仅 token/credits/usage 不可用时保留
Session/branch/worktree，等待 PM 恢复；不记项目 blocker、不归档、不替换、不跨用户。

启动状态：等待 PM 记录 exact Worker Session、assigned cwd/worktree 和 baseline 后开始实现。
