# PM05 inbound advanced-stream carrier correction

任务：为已交付 C12-F09 `BuildVLESSInboundIR` 与 C12-F10 `BuildHysteria2InboundIR` 的共享 typed inbound carrier 补齐 Advanced Stream 数据。

目标：未来 C11-F04 caller 可把 exact typed advanced config 交给两个 builder，输出供 PM06/C17-F02 真实消费 C16-F03 `RenderSockopt`、C16-F06 `RenderFinalMask`、C16-F08 `RenderXMUX`。

包含的 Function IDs：C12-F09、C12-F10 provider correction；不是重新实现或重开旧 Function。

输入/输出与调用接口：
- `inbound.ResolvedInbound` 增加 `advanced.SockoptConfig`、`advanced.FinalMaskConfig`、`advanced.XMUXConfig`，值由未来 C11-F04 caller 供应。
- `inbound.InboundIR` 携带同样三个 exact typed 值。
- `BuildVLESSInboundIR` 与 `BuildHysteria2InboundIR` 原样深拷贝；mutable slices/pointers 不 alias。
- 本任务不解析 source、不查存储、不设默认、不推导值。

主要代码路径：`internal/xraymodel/inbound/vless.go`、`internal/xraymodel/inbound/hysteria2.go` 与 focused tests。

允许修改的代码路径：上述两个实现文件、对应 focused tests；确有需要时可在 `internal/xraymodel/inbound/**` 增加一个最小 clone helper。

允许修改的文档路径：仅本文件。PM 负责 PM05 README 与 tracking #22。

需要保持的错误/日志行为：现有 protocol/transport/security/client validation、错误、zero-output 语义全部不变；不新增日志、fallback、retry 或 defensive layer。

Reference 文件：无；exact typed carrier 由现有 `internal/xraymodel/advanced/**` 类型与 renderer 代码事实冻结。

完成后如何证明行为：VLESS/HY2 各自保持 non-zero Sockopt/FinalMask/XMUX；zero 保持 zero；nested mutable 字段不 alias；确定性与输入不变；现有 invalid-input zero-output/error 不回归；运行 `go test -count=1 ./internal/xraymodel/inbound/...` 与 `go test -count=1 ./internal/xraymodel/...`。

修改链路、调用关系与数据流闭环：future C11-F04 supplied typed config → `ResolvedInbound` → protocol builder deep copy → `InboundIR` → future C17-F02/PM06 renderer consumption。

GitHub PM issue / Worker issue：tracking #22 / task #1071。唯一 branch `pm05/inbound-advanced-stream-carrier`；PR target `main`。

明确允许但尚未完成的技术债及退出条件：无。

不在本任务处理：`internal/xraymodel/ir/**`、`advanced/**`、`transport/**`、`security/**`、`compiler/**`、controller Draft/API、`docs/core/**`、`docs/catalog/**`、其他 PM 文档；C11-F01、C11-F04、C17-F02；默认、parser、wrapper、抽象或 renderer/direct-edge 语义变更。

文档整理：Ready 前本文件记录最终合同、实现/验证、Issue/PR/head 与遗留；PM 收口时删除启动/Role/Session/Zcode/branch/待 merge 文本，只保留 closed evidence。普通 lifecycle 不进 archive，导航不变不改 index/route。

上下文规则：严格从 `docs/README.md` 唯一启动链进入 Worker route，只读取本任务及直接代码；历史无需读取。使用 App 分配的独立 worktree、当前 Linux 用户自己的 HOME/CODEX_HOME/认证/token 和 root 级权限；不得进入或修改 `/root/.codex/**`、`/work/xui` 或其他 Role worktree，不把具体账号名写入项目文档。

文档冲突：无；如真实代码证明字段来源/ownership 仍不明确，停止并向 PM 返回精确路径与影响，不猜。

Zcode：Worker 不读取、管理或等待；发现候选只向 PM 返回短标记。本修正是 C17-F02 主线 blocker，不投递 Zcode。

## Active Worker

- Session：等待 PM 通过 App 创建并核验。
- 模型：`gpt-5.6-luna` / reasoning `max`。
- branch/baseline：`pm05/inbound-advanced-stream-carrier` / 启动提交待写入。
