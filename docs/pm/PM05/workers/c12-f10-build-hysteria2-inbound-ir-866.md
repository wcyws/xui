# C12-F10 — BuildHysteria2InboundIR

任务：实现单 Function `C12-F10 BuildHysteria2InboundIR(inbound, clients)`。

目标：接收 PM05 resolved Hysteria2 inbound 与 clients，先调用 C12-F08 `ValidateInboundCombination`，仅接受
Hysteria2，并复用 C12-F09 已建立的 PM05-owned typed `InboundIR` seam。输出保留稳定 inbound
ID/tag/listen/port/default outbound/resolved outbound/traffic policy reference 与 typed transport/security；按传入
顺序确定性映射 stable client ID 与合法 Hysteria2 auth identity。不生成、替换或猜测 credential，不写最终
Xray JSON alias，不修改输入。

输入/输出与接口：复用 `inbound.ResolvedInbound`、`inbound.InboundIR`、`inbound.ClientIR` 与
`ir.GlobalClient`。Hysteria2 protocol payload 仅接受当前 resolved shape 所需的 version=2 语义；auth identity
字段须从现有代码/fixture 精确确认，不得自行发明第二套 alias。合法组合只接受 Hysteria transport + TLS security。

失败语义：组合错误、非 HY2、malformed payload、缺失/非法 auth identity 返回 zero `InboundIR` + typed
PM05 error。context 只含稳定 `inbound_id`、对应 `client_id`、精确 field path/code，不得泄漏 credential 或 raw
payload。无 partial、fallback、retry 或 corrected input。

调用关系：`BuildHysteria2InboundIR` → C12-F08 `ValidateInboundCombination`；未来 caller 是 C11-F04，但本任务
只用 external-package caller-shaped test 证明无 import cycle，不实现或伪装 C11-F04。

允许产品路径：`internal/xraymodel/inbound/**`。只有确需共享 caller/output 且证明无 import cycle 时才可最小修改
`internal/xraymodel/ir/types.go` 及直接测试；优先复用 F09 seam。允许 Worker 文档路径仅
`docs/pm/PM05/workers/**`。不得修改 PM README、archive/index、catalog、其他 PM current、Supervisor current、
`go.mod`、C11-F04、C17-F02、C13、compiler、最终 JSON alias、identity maps、C23-F09、N05-F01 或其他 Function。

最小验证：合法多 client HY2；validator failure；合法组合后的 non-HY2 stop；malformed protocol payload；
missing/invalid auth identity；deterministic；input unchanged；zero output + typed no-leak error；caller-shaped external
use/no import cycle。按需运行 focused test、race、vet、build、gofmt 与 diff/path check。

边界：不新增 registry、通用 schema、credential generator、fallback/retry、无需求防御或共享 error kernel 变更。
不得删除业务代码、fallback、兼容、备用或降级逻辑；如发现必须删除或合同冲突，停止并向 PM 报告精确路径、
影响和选项，不自行决定。

GitHub：PM tracking #22；唯一 Function Issue #866；唯一 branch
`pm05/c12-f10-build-hysteria2-inbound-ir`；唯一产品 PR 待创建。

文档整理：本文件保存 Worker current、preflight、实现、验证与 Ready 证据；Worker 在 Ready handoff 前更新。
PM 负责 PM05 README、#22、archive/index、PR 合并与 lifecycle 收口。

上下文：严格从 `docs/README.md` 唯一启动链进入 Worker route，只展开本文件、C12-F08/F09/F10 精确合同、
直接相关现有代码/测试；历史只按索引精确读取。使用创建流程分配的独立 cwd/worktree、当前 `capi` 用户自己的
HOME/CODEX_HOME/认证/token 与完全访问；不得进入共享或其他 Role worktree。禁止列举、读取、恢复或管理
Zcode 对象。

## Worker preflight / handoff

- 待 PM 在正式 Worker materialize 后记录 Session、模型/reasoning、用户/环境、权限、cwd/worktree、baseline、
  branch、token/auth 与 GitHub 状态；完成 preflight 并由 PM 明确授权前不得实现。

