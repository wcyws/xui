# C15-F01 — CreateSecurity(kind)

任务：实现 PM06-owned typed `SecurityConfig` constructor。

- 包含的 Function ID：C15-F01。
- 输入/输出：`CreateSecurity(kind)` 接受仅 `none`、`tls`、`reality`；返回 typed `SecurityConfig`。
- 合同：none 不产生 settings；tls/reality 各自只激活对应 typed settings arm；合法输入确定性；未知 kind
  返回 zero value + error，无 fallback、默认猜测、partial output 或外部状态修改。
- 直接关系：为后续 PM05 C12-F08 caller 提供真实类型面；本任务只用 caller-shaped typed test 证明可消费，
  不修改或启动 C12-F08。
- 允许产品路径：`internal/xraymodel/security/**`。
- 允许文档路径：`docs/pm/PM06/workers/**`；本文件保存 Worker current 与证据。
- 禁止路径/范围：PM05、catalog、其他 PM current、Supervisor global current；其他 C15/C17、compiler
  orchestration、identity maps、C23-F09、N05-F01、完整 TLS/REALITY 细节、证书 UI、inbound validator、
  通用扩展框架。
- 代码风格：按现有 `internal/xraymodel/transport.CreateTransport` 收敛最小 `Kind`、typed settings/config、
  sentinel error 与 constructor，不新增无需求抽象。
- 验证：none/tls/reality 形状、unknown kind error + zero output、一个 caller-shaped typed usage、输入不变
  （如适用），以及 focused test/race/vet/build、gofmt、`git diff --check`。
- 删除边界：不得删除业务代码、fallback、兼容、备用或降级逻辑；确需删除立即停止并报 PM。
- 冲突边界：若 current/source/代码对会影响真实行为的字段或 none/tls/reality 初始语义仍有冲突或缺失，
  停止实现并向 PM 返回精确位置、影响与待裁决项，不自行发明。
- GitHub：PM tracking #298；Function Issue #857；唯一 branch `pm06/c15-f01-create-security`；唯一产品 PR
  尚未创建，完成后由同一 branch 创建并关联 #857/#298。
- baseline：`08343e0bad7c33cebb99d15f036c12611abcfb9f`。
- 文档整理：Worker 在本文件持续记录 Session、环境、branch/head、实现、验证、PR 和 Ready handoff；需要
  迁移 PM current/archive 时只给 PM 精确建议，由 PM 完成。
- 上下文：遵守 `docs/README.md` 唯一启动链，按 Worker route 只读取本任务所需对象；无需展开 Zcode 或其他
  历史对象。

## 当前状态

- 状态：待正式 Worker Session materialize 与 PM 启动验收。
- 下一步：Worker 仅做 preflight，回报 Session、模型/reasoning、uid/HOME/CODEX_HOME、权限、cwd、baseline、
  branch、token/认证可用性，并把结果写回本文件；收到 PM 明确授权后才开始实现。
