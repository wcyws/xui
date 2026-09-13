# N08-F05 CheckBundleConfig

任务：PM08 / [Issue #1175](https://github.com/wcyws/xui/issues/1175)，[tracking #41](https://github.com/wcyws/xui/issues/41)。唯一分支 `codex/pm08-n08-f05-1175`；基线 `31b9fddafdd07cf57a70f85745a08f78addfb8e9`。

## 目标与冻结接口

```go
func CheckBundleConfig(manifest bundle.Manifest, binary, configPath string) (ConfigCheckResult, error)
var ErrBundleCoreUnsupported = errors.New("bundle core type is unsupported")
```

真实消费共享 `bundle.Manifest` 与既有 `deploy.ConfigCheckResult`。`manifest.CoreType == "xray"` 时只调用一次 `CheckCandidateConfig(manifest.RevisionID, binary, configPath)`，原样返回结果与 error，不复制 provider、包装错误或转换成功含义。配置已经由调用者物化，例如 `ExtractReport.CoreConfigPath`；binary 是显式 Xray 可执行文件路径。原样保留 RevisionID，不归一化或新增空值校验。

非 xray（包括未提供）直接返回携带原 RevisionID、零 TestResult 的 ConfigCheckResult 与上述 sentinel；不调用 Xray。该检查来自 PRODUCT 的 P0/unsupported 合同，不创建未来 Core 注册或适配框架。schema/Node 校验属于 N08-F02，本函数不重做。

只检查，不写有效配置、策略、运行状态或 counter，不启停 Core；成功只表示配置测试成功，不表示 Apply 或限制生效。直接调用边仅 N08-F05 → N07-F03，后续 N08-F06 消费本函数。

## Worker 精确许可

- 新实现：`internal/node/deploy/check_bundle_config.go`
- 新测试：`internal/node/deploy/check_bundle_config_test.go`
- 唯一可改文档：本文件 `docs/pm/PM08/workers/n08-f05-check-bundle-config-1175.md`

除此之外禁止修改；尤其不得修改 N07-F03/N04-F01、共享 Bundle、旧状态/slot.list/恢复、go.mod/go.sum、README/catalog/global current。测试可直接复用现有同包 helper，但不得修改它们。无业务代码删除，无临时变通或授权技术债。

## 最小证明

使用共享 Bundle v2 的真实 Manifest，连接本次标识和物化配置路径到真实 N07-F03/N04-F01（可执行 fixture 只替代外部 Xray 程序，不注入 fake provider）。证明成功、exit23 拒绝、缺失 binary 的标识/TestResult/stdout/stderr/错误类别与底层 cause 保留；成功及拒绝时有效配置/策略及候选文件字节不变。复用现有候选测试 helper，非 xray 证明未执行 binary。

运行 Go1.27.1 `go test ./internal/node/deploy ./internal/node/xray`，新文件 gofmt 与 `git diff --check`。不加全量测试或测试框架。交付精确 commit、路径、命令/结果及限制。测试 fixture 证明真实 provider 接线，不宣称已运行真实发行版 Xray 或完整 Apply。

## 启动与文档责任

遵循 docs/README.md 唯一启动链；Worker route/current 就是本文件。只定向展开 `docs/core/REVIEW_2026-09-13_APPLY_CONTRACT.md` 与需要的 provider 接口，不读全历史。原 N07-F03 #1173 / PR #1174 已合并，不恢复旧任务。

使用 capi 自身 HOME/CODEX_HOME/配置/认证，正式 Luna/max、完全访问/never，sudo 可用。在创建流程实际 assigned 的干净 worktree 工作；fresh 查询 Session/model/权限/Git/GitHub，仅由 PM 授权后接管上方唯一分支，禁止切换或清理共享 /work/xui 或其他 Role 工作区。PM Session `01a098aa-3324-75a3-940e-78f672e19cf0`。

维护本文件内必要接口和验证证据，清理过时任务状态；只在有相关历史迁移时提出精确索引交接，不越权写 PM/global 文档。发现合同冲突或越界需求向 PM 提交路径、原因、影响，不自行猜测。完成提交后 clean detach 交回唯一分支，保持任务可恢复，由 PM 验收、合并、归档及回收。

## 当前证据

Worker Session `01a098ab-eda4-7680-9a2e-deeb1db391a0` 已完成 assigned worktree 内实现；PM fresh 核验实际模型为 `gpt-5.6-luna / max`。当前 capi 环境为 `USER=capi`、`HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`，App 权限为 `danger-full-access`、approval `never`，`sudo -n id -u` 返回 `0`，GitHub MCP 认证账号为 `wcyws`。

Worker 接管 cwd `/home/capi/.codex/worktrees/1eca/xui`，仅在本地唯一分支 `codex/pm08-n08-f05-1175` 工作；接管前 HEAD 为 `f48a3fbea093087b2343a948e917fd352cb8f755`（产品基线 `31b9fddafdd07cf57a70f85745a08f78addfb8e9` 之上的 PM 任务冻结提交），工作树干净。实现 API 为 `CheckBundleConfig(bundle.Manifest, binary, configPath)`，调用边仍仅 `N08-F05 → CheckCandidateConfig`；改动仅为本文件及 `internal/node/deploy/check_bundle_config.go`、`internal/node/deploy/check_bundle_config_test.go`。

已用 Go 1.27.1 执行 `go test ./internal/node/deploy ./internal/node/xray`，成功；`git diff --check` 成功。测试覆盖 Xray 成功、exit 23 拒绝、缺失 binary 的 RevisionID/TestResult/输出/错误类别与底层 cause 保留，成功/拒绝时候选配置、有效配置和策略字节不变，以及空/非 Xray 不执行 binary 并返回 unsupported。未运行真实发行版 Xray 或完整 Apply；Worker 不创建 PR、不合并；PM 已验收并创建 [PR #1176](https://github.com/wcyws/xui/pull/1176)，Issue及最终分支生命周期见 tracking #41。

实现与测试已提交于 `c749123d536f0b9421a534837ea0dc4d025b588c`；任务证据提交 `090f3877f649e495a697419082a6b8deb1e1f5fd`。Worker 已 clean detach 交回唯一分支；PM 独立核对三路径 delta、真实 N07-F03 调用与原始结果/error/cause保留，并在自己的 assigned worktree 用 Go1.27.1 `go test -count=1 ./internal/node/deploy ./internal/node/xray` 通过，gofmt/diff-check通过。

Worker 正式任务已 completed/idle 后由 PM 归档；干净 detached 临时 worktree 已回收。无 Active Worker，不恢复本任务为后继 Function。
