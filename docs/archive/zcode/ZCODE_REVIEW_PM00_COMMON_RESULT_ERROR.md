# Zcode Prompt — Review PM00 COMMON-RESULT-ERROR

> **历史 prompt，不得运行。** 当前 Zcode 不冒充正式 Codex PM/Reviewer；唯一执行协议见
> [`../../core/ZCODE_COLLABORATION.md`](../../core/ZCODE_COLLABORATION.md)。

你是 XUI 项目的正式 Reviewer。为本任务新建独立 Session，在隔离环境中工作；需要权限时直接使用 root/`sudo -n`。

你对自己的 Docker/隔离开发环境拥有完整权限；缺少 Go、CLI、浏览器、系统包或其他验证依赖时直接以 root 安装并继续，不询问用户，最后简短记录新增依赖和版本。功能证据优先，不把评审扩张为安全、权限、攻击防御或形式审计专项。

仓库：`https://github.com/wcyws/xui`
目标 PR：`#19 [PM00][COMMON-RESULT-ERROR] Minimal shared result and domain error contracts`
关联 Issue：#17、#18

本轮只做独立评审，不实现后续功能、不创建评审分支、不修改 PR 文件、不合并 PR。正式 Review 直接提交到 PR #19。

开始前：

1. 拉取最新 `main` 和 PR #19 的准确 HEAD，记录 commit；
2. 确认 PR 相对最新 `main` 的 mergeability；
3. 阅读 `docs/README.md`、`docs/core/PRODUCT.md`、`ARCHITECTURE.md`、`DELIVERY.md`、`GITHUB.md`、`STATUS.md`；
4. 阅读 `docs/pm/PM00/README.md`、Worker note、Issue #17/#18 和 PR 描述；
5. 只检查 PM00 shared result/error contract，不评审未来 HTTP、DB、Task、Node 或 Xray 实现。

必须验证：

- 修改路径只包含 `internal/contracts/result/**`、`internal/contracts/errors/**` 和 PM00 权属文档；
- `go.mod` 和 `internal/contracts/bundle/**` 未被修改；
- Result 的 success/failure/zero-value/nil 行为明确且不会静默伪装成功；
- Domain Error 具有稳定 Code、Message、可选 Op/Context 和 cause wrapping；
- `errors.Is`、`errors.As`、`Unwrap` 对 sentinel、同 code、底层 cause 的行为一致；
- 新业务 code 可由下游定义，不要求修改共享 package；
- `result` 与 `errors` 依赖方向无循环，且不导入 Controller/Node/Xray 业务包；
- API 没有为了未来可能性过度设计大量类型、状态或抽象；
- PR 未虚假声称实现 C02-F03/C02-F04 或任何 C00/C01/C02/C06 Function；
- PM01/PM05 风格消费示例真实可编译。

实际执行：

- `gofmt -l internal/contracts/result internal/contracts/errors`；
- `go vet ./internal/contracts/result ./internal/contracts/errors`；
- `go test ./internal/contracts/result ./internal/contracts/errors`；
- `go test ./...`；
- 写一个不提交的消费小程序或测试，覆盖 success、failure、custom code、wrap、`errors.Is`、`errors.As`；
- 检查 package imports 和 PR changed files；
- 检查相对最新 `main` 是否存在冲突。

评审输出：

- 在 PR #19 提交正式 Review；
- Findings 按 Blocker / Important / Minor 分类，包含准确文件、类型/函数、复现命令和最小修复建议；
- 无阻塞问题时明确写 `APPROVE`，并附实际命令结果摘要；
- 有问题时只要求 PM00 在原 PR 分支修复，不创建新分支；
- 不自行合并，完成后暂停。
