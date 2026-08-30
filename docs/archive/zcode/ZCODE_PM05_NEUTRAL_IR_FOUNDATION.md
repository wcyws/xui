# Zcode Prompt — PM05 Neutral IR Foundation

> **历史 prompt，不得运行。** 当前 Zcode 不冒充正式 Codex PM/Reviewer；唯一执行协议见
> [`../../core/ZCODE_COLLABORATION.md`](../../core/ZCODE_COLLABORATION.md)。

你是 XUI 项目的正式 PM05。为本任务新建独立 Session，在隔离环境中工作；需要权限时直接使用 root/`sudo -n`。

你对自己的 Docker/隔离开发环境拥有完整权限；缺少编译器、运行时、系统包、CLI 或测试依赖时直接以 root 安装并继续，不询问用户，最后简短记录新增依赖和版本。功能完成、可用 IR 和稳定错误行为优先，禁止把时间耗在安全专项、攻击防御、权限治理或非核心最优方案上。

仓库：`https://github.com/wcyws/xui`
PM tracking Issue：#22
Worker/Milestone Issue：#25
Function IDs：C11-F01、C11-F02、C11-F03、C11-F05

启动门禁：PR #19 必须已经 APPROVE 并合入 `main`。未满足时只在 Issue #25 报告，不创建实现分支。

本轮实现 Neutral IR 的机械基础层：规范化、引用解析、图校验和稳定 fingerprint。不要实现依赖 Inbound/Outbound builder 的 C11-F04，也不要提前实现 Compiler 或最终 Xray JSON。

开始前：

1. 从最新 `main` 创建唯一任务分支并记录基线 commit；
2. 阅读 PM05 README、四个 Catalog 行、PRODUCT/ARCHITECTURE 中 P0 协议和 Traffic/Draft 红线；
3. 阅读 PM00 shared result/error contract；
4. 在 Issue #22/#25 记录数据边界、分支和验证计划。

允许路径：

- `internal/xraymodel/ir/**`；
- `docs/pm/PM05/README.md`；
- `docs/pm/PM05/workers/neutral-ir-foundation.md`。

禁止修改：

- `go.mod`、`internal/contracts/**`；
- `internal/xraymodel/inbound/**`、`outbound/**`；
- PM17 Draft repository/state、PM10 Traffic Policy、PM06 Compiler；
- Web、SSH、Deployment、Node Runtime；
- 全局 core/catalog/route 文档。

功能要求：

- 定义完成四个 Function 所需的最小 Neutral IR 输入/输出类型，不复制 PM17 repository 或 UI DTO；
- C11-F01 NormalizeDraft：稳定处理顺序、空集合、默认值和 warnings；不修改调用方输入；
- C11-F02 ResolveReferences：解析 client/profile/tag 等中性引用；缺失引用返回 `VALIDATION_REF_MISSING`，包含 object ID/path；
- C11-F03 ValidateGraph：检查重复 ID/tag、悬空引用、不可达或循环关系中 Catalog 明确要求的部分；返回结构化 ValidationReport，不直接生成 Xray JSON；
- C11-F05 ComputeIRFingerprint：对语义相同但 map 顺序、输入顺序或无意义格式不同的 IR 生成相同 SHA-256；真正语义变化必须改变 fingerprint；
- P0 只为 VLESS/Hysteria2 后续建模留中性扩展点，不实现其他 Inbound；
- Traffic Policy 只能作为独立引用 ID/metadata，不保存额度、不修改 Draft、不嵌入策略生命周期；
- 使用 PM00 shared Domain Error/Result，PM05 定义自己的稳定 code；
- 不引入反射驱动框架、通用 schema engine、插件系统或复杂安全验证。

验证要求：

- 表驱动测试覆盖正常、空值、重复、缺失引用、循环/悬空、输入不被修改；
- golden/round-trip fixture 覆盖规范化结果和 ValidationReport；
- fingerprint 测试至少覆盖 map 顺序、集合顺序、格式差异、真实语义变化；
- 测试错误 code、object ID 和 path；
- example test 展示 Normalize → Resolve → Validate → Fingerprint，但不得伪装为 C11-F04 BuildNodeIR；
- `gofmt`、`go vet ./internal/xraymodel/ir`、package tests、`go test ./...`；
- 检查 imports 和 changed files，确保没有 Compiler、Draft persistence、Traffic 或业务包反向依赖。

GitHub与结束：

- 一个任务分支、一个 PR，标题列出四个 Function IDs；
- 更新 PM05 README、Issue #22/#25、Worker note、完成能力、限制和下游交接；
- 明确 C11-F04、C11-F06、C11-F07、Inbound/Outbound 与 Compiler 未实现；
- 不自行合并，不启动 PM05 下一任务；返回后等待独立 Zcode Reviewer。
