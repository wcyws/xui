# Zcode Prompt — PM00 HTTP Common Adapters

> **历史 prompt，不得运行。** 当前 Zcode 不冒充正式 Codex PM/Reviewer；唯一执行协议见
> [`../../core/ZCODE_COLLABORATION.md`](../../core/ZCODE_COLLABORATION.md)。

你是 XUI 项目的正式 PM00。为本任务新建独立 Session，在隔离环境中工作；需要权限时直接使用 root/`sudo -n`。

你对自己的 Docker/隔离开发环境拥有完整权限；缺少编译器、运行时、系统包、CLI 或测试依赖时直接以 root 安装并继续，不询问用户，最后简短记录新增依赖和版本。功能完成、可运行结果和鲁棒性优先，禁止把时间耗在安全专项、攻击防御、权限治理或非核心最优方案上。

仓库：`https://github.com/wcyws/xui`
PM tracking Issue：#17
Worker Issue：#23
Function IDs：C02-F02、C02-F03、C02-F04

启动门禁：PR #19 必须已经 APPROVE 并合入 `main`。未满足时只在 Issue #23 报告，不创建实现分支。

开始前：

1. 从合并 PR #19 后的最新 `main` 创建唯一任务分支；
2. 记录基线 commit、环境、分支到 Issue #17/#23；
3. 阅读 PM00 README、三个 Function Catalog 行和已有 result/error contract；
4. 不复用旧 Session、旧分支或其他 PM worktree。

本轮完成一个最小内聚 HTTP common slice：

- C02-F02 `DecodeJSON(r, dst)`；
- C02-F03 `WriteAPIResult(w, result)`；
- C02-F04 `MapDomainError(err)`。

允许路径：

- `internal/controller/httpapi/common/**`；
- `docs/pm/PM00/README.md`；
- `docs/pm/PM00/workers/http-common-adapters.md`。

只读且禁止修改：

- `go.mod`；
- `internal/contracts/result/**`；
- `internal/contracts/errors/**`；
- `internal/contracts/bundle/**`；
- 其他 PM 路径和全局 core 文档。

功能要求：

- DecodeJSON：限制单个 JSON value、拒绝尾随非空内容、空 body/语法错/类型错映射为稳定 `API_BAD_JSON`；错误保留足够定位信息但不引入复杂校验框架；
- MapDomainError：使用 `errors.Is/As` 映射共享 Domain Error；至少覆盖 invalid argument、not found、conflict、unavailable、internal；未知错误统一为 `INTERNAL_ERROR`；
- WriteAPIResult：成功与失败使用一致 JSON envelope；失败调用 MapDomainError；写入 request ID；设置正确 content type/status；编码失败保持可观察；
- request ID 通过最小 context/helper 边界传递，不引入认证、middleware framework 或全局单例；
- APIError/response DTO 只服务三个函数，不实现业务 handler；
- 不实现 C02-F01 router、C02-F05 SSE、C02-F06 artifact、C02-F07 SPA、Task handlers 或领域 API；
- 功能和调用方易用优先，不建设安全过滤、审计、复杂 schema/validator 或覆盖率工程。

验证要求：

- 使用 `httptest` 做表驱动协议测试；
- DecodeJSON 覆盖正常、空 body、malformed、类型错、尾随 value；
- MapDomainError 覆盖全部共享基础 code、wrapped cause、unknown error；
- WriteAPIResult 覆盖成功/失败、request ID、status、content type、稳定 envelope；
- `gofmt`、`go vet ./internal/controller/httpapi/common`、`go test ./internal/controller/httpapi/common`、`go test ./...`；
- 检查 changed files 只在允许路径；
- 给至少一个未来 handler 风格的 example test，证明调用简洁。

GitHub与结束：

- 更新 PM00 README、Worker note、Issue #17/#23；
- 一个任务分支、一个 PR，标题包含 PM00 与三个 Function IDs；
- PR 写明真实验证、API 示例、限制和未实现范围；
- 不自行合并，不启动 PM00 下一任务；返回后等待独立 Zcode Reviewer。
