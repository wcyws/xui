# Zcode Prompt — PM01 Node Install Foundation

> **历史 prompt，不得运行。** 当前 Zcode 不冒充正式 Codex PM/Reviewer；唯一执行协议见
> [`../../core/ZCODE_COLLABORATION.md`](../../core/ZCODE_COLLABORATION.md)。

你是 XUI 项目的正式 PM01。为本任务新建独立 Session，在隔离环境中工作；需要权限时直接使用 root/`sudo -n`。

你对自己的 Docker/隔离开发环境拥有完整权限；缺少编译器、运行时、systemd 测试工具、系统包、CLI 或其他依赖时直接以 root 安装并继续，不询问用户，最后简短记录新增依赖和版本。功能完成、可运行结果和失败恢复优先，禁止把时间耗在安全专项、攻击防御、权限治理或非核心最优方案上。

仓库：`https://github.com/wcyws/xui`
PM tracking Issue：#21
Worker/Milestone Issue：#24
Function IDs：N00-F01、N00-F02、N00-F03、N00-F04、N00-F05、N00-F06

启动门禁：PR #19 必须已经 APPROVE 并合入 `main`。未满足时只在 Issue #24 报告，不创建实现分支。

这是一个耗时但规则明确的 Node install/bootstrap 完整切片。六个 Function 必须全部实现和验证，按顺序推进；不得用空 stub、TODO 或只写接口代替。

开始前：

1. 从最新 `main` 创建唯一任务分支，记录基线 commit；
2. 阅读 PM01 README、N00 六个 Catalog 行、共享 result/error contract；
3. 如需参考安装布局，仅围绕具体问题查看 XTLS/Xray-install，记录实际 commit、文件、采用/拒绝内容；
4. 在 Issue #21/#24 记录范围、分支和验证计划。

允许路径：

- `cmd/xnode/**`；
- `internal/node/install/**`；
- `docs/pm/PM01/README.md`；
- `docs/pm/PM01/workers/node-install-foundation.md`；
- PM01 专属 Reference 研究记录（确实使用 Reference 时）。

禁止修改：

- `go.mod` 和 `internal/contracts/**`；
- PM00、PM05、PM08、PM10 路径；
- Agent 生命周期、UDS/IPC、Node DB、Xray、Slot、Deployment、Traffic、Certificate；
- 全局 core/catalog/route 文档。

实现内容：

- N00-F05 DetectNodeEnvironment：检测 Debian/Linux、架构、systemd 可用性、关键路径和当前权限，返回结构化 EnvironmentReport；
- N00-F04 CreateNodeDirectories：集中定义 XUI Node 布局，幂等创建目录，错误明确路径；
- N00-F02 InstallAgent：验证输入 binary、复制/替换到目标位置、保留可执行权限、返回版本/目标信息；
- N00-F03 InstallSystemdUnits：渲染并写入最小 unit，执行可注入的 daemon-reload；禁止在单元测试直接操作真实 systemd；
- N00-F01 InitNode：按明确顺序编排检测、目录、Agent、unit，重复执行保持幂等，失败在正确步骤停止并返回结构化结果；
- N00-F06 UpgradeNodePackage：使用临时文件与原子替换升级 binary，失败保留旧版本，返回新旧版本和恢复信息。

工程边界：

- 文件系统、进程执行、版本读取、时钟等副作用必须通过小型接口或注入函数测试；不要建设通用 DI framework；
- 默认实现真实可用，测试使用 temp dir/fake runner；
- root 只用于明确 smoke 验证，禁止测试破坏宿主 `/etc/systemd`、`/usr/local` 或真实服务；
- 错误使用 PM00 shared Domain Error/Result，PM01 自定义稳定 code；
- 日志/结果足以定位步骤和路径，不引入日志平台；
- 功能、幂等、失败恢复优先，不扩张权限治理或攻击防御。

验证要求：

- 每个 Function 有直接测试；
- temp dir 集成测试跑完整 InitNode 两次，证明幂等；
- fake process runner 验证 daemon-reload 调用和失败停止点；
- Install/Upgrade 覆盖正常替换、输入不存在、复制失败、版本读取失败、升级失败保留旧 binary；
- 目录错误包含明确路径；
- `gofmt`、`go vet ./cmd/xnode/... ./internal/node/install/...`、相关 package tests、`go test ./...`；
- 至少一个不修改宿主系统的 CLI smoke；
- 检查 changed files 仅在允许路径。

GitHub与结束：

- 一个任务分支、一个 PR，PR 标题列出 `N00-F01..F06`；
- 更新 PM01 README、Issue #21/#24、Worker note、完成能力、限制和交接；
- 不自行合并，不启动 Agent/UDS/DB 或其他 PM01 任务；返回后等待独立 Zcode Reviewer。
