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

## Ready evidence

- 实现提交：`8b827f661ef9e5eb658e828578ab6d6761ee26cb`；Worker baseline：`c173c813370ce4c10933d3008790fadb9a5ec9ab`。
- 修正提交：`c9c23024419adf96ac2a9e63a16a0a0b1ad748d0`；修复 non-nil `*json.RawMessage` 底层 slice 的 nil-vs-empty 保真。
- PR：[#1072](https://github.com/wcyws/xui/pull/1072)，target `main`；修正后 code head：`c9c23024419adf96ac2a9e63a16a0a0b1ad748d0`。本文件本次为 task evidence-only 更新。
- Worker delta 路径：`internal/xraymodel/inbound/vless.go`、`internal/xraymodel/inbound/hysteria2.go`、`internal/xraymodel/inbound/advanced_clone.go`、`internal/xraymodel/inbound/advanced_carrier_test.go` 与本文件；未新增 Issue，未新增重复 PR。
- 合同核对：`ResolvedInbound`/`InboundIR` 携带三个 exact typed carrier；VLESS/HY2 原样携带并深拷贝 mutable slices/pointers；不解析 source、不查存储、不设默认、不推导、不改变既有 validation/error/zero-output。
- 验证：`go test -count=1 ./internal/xraymodel/inbound/...` 与 `go test -count=1 ./internal/xraymodel/...` 通过；public VLESS/HY2 seam 覆盖 nil-vs-empty；gofmt、`git diff --check` 通过；Standards 无 findings，PM Spec review 已修正。
- 遗留：无；PM 负责 PR fixed-head 验收、合并、Issue/README 收口与 Worker lifecycle 回收。

## Active Worker

- Session：`01a0755d-241f-7172-8f3d-329bba203686`（App 分配，active）；source PM Session：`01a0755b-1e65-7703-bed7-ac469341e3d6`。
- 模型：`gpt-5.6-luna` / reasoning `max`。
- 用户环境：当前 Linux 用户自己的 HOME、CODEX_HOME、认证与 token；用户名不写入项目文档。
- 权限：当前用户具备 root 级权限（root group/sudo 能力）；不切换用户，不使用其他用户环境。
- cwd/worktree：App 分配的独立 Worker worktree；仅使用本 worktree，未进入或修改 `/root/.codex/**`、`/work/xui` 或其他 Role worktree。
- Git fresh 核验：启动时 clean；branch `pm05/inbound-advanced-stream-carrier` 已附着；baseline `c173c813370ce4c10933d3008790fadb9a5ec9ab`；实现与验证提交见 Ready evidence。
- GitHub fresh 核验：#1071、PM tracking #22 均 open；唯一 branch 为 `pm05/inbound-advanced-stream-carrier`；PR #1072 open、target `main`、code head `c9c23024419adf96ac2a9e63a16a0a0b1ad748d0`；未创建 Issue，未创建重复 PR。
