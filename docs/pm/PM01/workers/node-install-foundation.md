# Worker — NODE-INSTALL-FOUNDATION

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM：PM01
- 任务名：`NODE-INSTALL-FOUNDATION`
- GitHub Worker issue：#24 — `[PM01][N00-F01..F06] Node install/bootstrap foundation`
- PM tracking issue：#21
- Branch：`pm01/node-install-foundation`（从 `main` @ `c914ec8` 新建）
- 启动门禁：PR #19 已 APPROVE 并合入 `main`（merge commit `abc7047`，2026-08-07）— ✅ 满足。

## Function ID 声明

本任务实现并验证 PM01 Node Layout & Installer 的全部 6 个 Function（N00 模块）：

- `N00-F05` — `DetectNodeEnvironment()` → `EnvironmentReport`
- `N00-F04` — `CreateNodeDirectories()` → `LayoutReport`
- `N00-F02` — `InstallAgent(binary)` → `InstallResult`
- `N00-F03` — `InstallSystemdUnits(templates)` → `error`
- `N00-F01` — `InitNode(config)` → `InitResult`（编排，幂等）
- `N00-F06` — `UpgradeNodePackage(binary)` → `UpgradeResult`

不伪造任何相邻 Function ID（N01 Agent 生命周期、N02 UDS、N03 Node DB 均不在本任务）。

## 目标

交付一个最小、真实可用、可测试的 Node 安装/bootstrap 切片：检测主机环境 → 创建 XUI Node 目录布局 → 安装 xnode-agent 二进制 → 安装 systemd unit 并执行可注入的 `daemon-reload`，全部由 `InitNode` 按明确顺序幂等编排；并提供原子替换升级。所有副作用通过小型接口隔离，默认实现真实可用，测试用 temp dir + fake runner。

## 允许与修改路径

- `cmd/xnode/**`（新增 `main.go`、`bootstrap.go`、`version.go`）
- `internal/node/install/**`（环境/目录/安装/编排/升级 + 默认实现 + 测试）
- `docs/pm/PM01/README.md`（状态区）
- `docs/pm/PM01/workers/node-install-foundation.md`（本文件）

## 不在本任务处理

- `go.mod` 不改动（保留 `module github.com/wcyws/xui`、`go 1.25.0`）。
- 不修改 `internal/contracts/**`。
- 不修改 PM00、PM05、PM08、PM10 路径。
- 不启动 Agent 生命周期、UDS/IPC、Node DB、Xray、Slot、Deployment、Traffic、Certificate。
- 不修改宿主 `/etc/systemd`、`/usr/local/bin`、真实服务（root 仅用于明确 smoke 验证，且 smoke 不写宿主关键路径）。
- 不引入日志平台、权限治理框架或攻击防御专项。

## 设计（Blueprint）

### 依赖方向

```
cmd/xnode  →  internal/node/install  →  internal/contracts/result
                                   →  internal/contracts/errors
internal/contracts/{errors,result}  仅依赖标准库（不反向依赖 install）
```

单向依赖、无环。`install` 包对外暴露 Function 入口（结构体方法）与 DTO；副作用接口也在本包内定义，默认实现真实可用。

### 副作用隔离接口（小型、可注入，非通用 DI）

所有文件系统、进程执行、版本读取、时钟副作用都收敛到这几个接口；生产代码用默认实现，测试用 fake。

- `Filesystem` — 创建/存在性/复制/替换/读写/权限/删除。方法：`MkdirAll(path, perm) error`、`Exists(path) bool`、`Stat(path) (FileInfo, error)`、`Copy(src, dst string) error`、`WriteFile(path, data []byte, perm os.FileMode) error`、`ReadFile(path) ([]byte, error)`、`Chmod(path string, perm os.FileMode) error`、`Rename(old, new string) error`、`RemoveAll(path string) error`、`Remove(path string) error`。
- `CommandRunner` — 执行外部进程。`Run(name string, args ...string) error`、`Output(name string, args ...string) ([]byte, error)`。
- `VersionReader` — 读取已安装 binary 版本。`Read(binaryPath string) (string, error)`（默认实现：`binary --version` 取首个 token）。
- `Clock` — `Now() time.Time`（用于结果时间戳，测试可注入固定时间）。

注入方式：各 Function 持有上述接口字段（默认指向 `osFS{}`/`osRunner{}`/`execVersionReader{}`/`realClock{}`）。这不是通用 DI framework —— 只是构造时注入字段。

### DTO（稳定输出）

```go
// EnvironmentReport (N00-F05)
type EnvironmentReport struct {
    OS          string            // /etc/os-release ID (e.g. "debian","ubuntu"), or "unknown"
    OSVersion   string            // VERSION_ID
    OSFamily    string            // "debian" 系判定 (ID/ID_LIKE), else "linux-other"
    Kernel      string            // uname -r 等价
    Arch        string            // normalized: amd64|arm64|arm|386|unknown
    Systemd     SystemdInfo       // 可用性 + 单元目录
    Paths       map[string]string // 关键路径探测结果
    IsRoot      bool
    DetectedAt  time.Time
}
type SystemdInfo struct {
    Available bool
    Reason    string   // "/run/systemd/system exists" / "systemctl missing" / ...
    UnitDir   string   // "/etc/systemd/system"（默认写入目录）
}

// LayoutReport (N00-F04)
type LayoutReport struct {
    Root    string                 // layout 根（默认 "/"，测试可覆盖）
    Created []string               // 本次新建目录（已存在不重复计）
    Paths   map[string]string      // 名称→绝对路径（etc/var/opt/run/...）
}

// InstallResult (N00-F02)
type InstallResult struct {
    Binary     string   // 目标绝对路径
    Version    string   // 安装后读取到的版本（失败为空）
    SourceHash string   // 源文件 sha256（用于幂等/审计）
    Replaced   bool     // 是否替换了已存在 binary
    InstalledAt time.Time
}

// InitResult (N00-F01)
type InitResult struct {
    Environment EnvironmentReport
    Layout      LayoutReport
    Agent       InstallResult
    Steps       []string // 已完成的步骤名（detect→dirs→agent→units）
}

// UpgradeResult (N00-F06)
type UpgradeResult struct {
    Binary      string
    OldVersion  string
    NewVersion  string
    Replaced    bool
    UpgradedAt  time.Time
    RolledBack  bool   // 仅在显式恢复成功时为 true；原子 swap 失败保持 false
}
```

### PM01 稳定错误码（namespaced，不改动 contracts 包）

在 `internal/node/install` 内声明 `errors.Code` 常量（前缀 `node.`），用 PM00 `errors.New`/`Wrap`/`Invalid`/`NotFound` 构造：

- `node.environment_unavailable` — 环境检测失败（非 Linux / 缺关键文件）
- `node.directory_create_failed` — 目录创建失败，Context 必带 `path`
- `node.binary_missing` — 输入 binary 不存在
- `node.binary_copy_failed` — 复制/替换失败
- `node.version_unreadable` — 版本读取失败
- `node.unit_render_failed` — systemd unit 渲染失败
- `node.unit_write_failed` — unit 写入失败，Context 必带 `path`
- `node.daemon_reload_failed` — `systemctl daemon-reload` 失败（可注入）
- `node.bootstrap_failed` — InitNode 任一编排步骤失败（Op 标注失败步骤）
- `node.upgrade_failed` — 升级失败（Context 带 `old_version`/`new_version`）

### 安装布局（参考 XTLS/Xray-install FHS 约定，XUI 自有具体路径）

默认根 `/`（测试注入 temp 根）：

| 名称 | 默认路径 | 权限 | 用途 |
|---|---|---|---|
| bin | `/usr/local/bin` | 0755 | xnode / xnode-agent 二进制 |
| etc | `/etc/xui` | 0755 | 配置 |
| etc agent | `/etc/xui/agent` | 0755 | agent 配置 |
| var | `/var/lib/xui` | 0755 | 持久状态（state.db 由 N03 负责，本任务只建目录） |
| opt | `/opt/xui` | 0755 | XUI 可选/扩展安装数据 |
| run | `/run/xui` | 0755 | UDS/运行时（RuntimeDirectory 等价） |
| log | `/var/log/xui` | 0755 | 日志 |
| units | `/etc/systemd/system` | 0755 | systemd unit |

unit 模板最小集：`xnode-agent.service`（`ExecStart` 指向 agent binary + UDS socket 路径占位；本任务只渲染最小单元，不启动/enable）。

## Reference 记录（XTLS/Xray-install）

- 仓库：`XTLS/Xray-install`
- 实际 commit：`e741a4f56d368afbb9e5be3361b40c4552d3710d`（2026-01-18），查看文件：`install-release.sh`。
- **采用**：FHS 布局（`/usr/local/bin`、`/usr/local/etc`→改为 `/etc/xui`、`/var/log`）；systemd 检测（`/run/systemd/system` 存在 / `systemctl` 在 PATH）；`os-release` 探测发行版族；`uname -m` → 归一化架构；service unit 用 `User=`、`After=network.target`、`RuntimeDirectory=`、`RuntimeDirectoryMode=`、`Restart=on-failure`、`WantedBy=multi-user.target`。
- **拒绝/不照搬**：不安装 Xray 自身；不用 Xray 的 `@.service` 模板实例；不做 apt/dnf 包管理；不写 `CapabilityBoundingSet`（XUI Agent/UDS 自有设计，留给后续 PM01 Agent 任务）；不硬编码 `nobody` 用户，由配置注入（默认 `xui`，本任务仅渲染占位，不创建系统用户）。Agent/UDS 为 XUI 自有设计。

## 验证计划（Plan）

- 每个 Function 一个直接 `*_test.go`，覆盖正常 + 失败路径与错误码（`errors.CodeOf` / `errors.Is`）。
- temp dir 集成测试：`InitNode` 完整跑两次，证明幂等（第二次 `Created` 为空、`Replaced` 依语义、Steps 一致）。
- fake `CommandRunner` 验证 `daemon-reload` 被调用，并在失败时 InitNode 停在 units 步骤。
- Install/Upgrade 覆盖：正常替换、输入不存在、复制失败、版本读取失败、原子 swap 失败保留旧 binary（`RolledBack=false` 断言）。
- 目录错误断言 Context 含 `path`。
- 工具链：`gofmt -l cmd/xnode/ internal/node/install/`、`go vet ./cmd/xnode/... ./internal/node/install/...`、`go test ./...`。
- CLI smoke（不修改宿主）：`xnode version` 打印版本；`xnode bootstrap --dry-run` 用 temp 根打印检测/计划不写入宿主。changed-files 仅落在允许路径。
- 依赖新增：Go 1.25.0（官方 tarball 安装到 `/usr/local/go`，软链 `/usr/local/bin/{go,gofmt}`）。无新增 Go 第三方依赖（仅标准库 + 内部 contracts）。

## 完成证据（验证命令与真实结果）

- `gofmt -l cmd/xnode/ internal/node/install/` → 空（干净）。
- `go vet ./cmd/xnode/... ./internal/node/install/...` → 无输出（通过）。
- `go test ./...` → `ok cmd/xnode` / `ok internal/node/install` / `ok internal/contracts/{bundle,errors,result}`（全绿）。
- 新增 33 个测试，覆盖：每 Function 正常 + 失败路径与错误码（`errors.CodeOf`/`errors.Is`）；temp-dir `InitNode` 跑两次证幂等；fake runner 验证 `daemon-reload` 调用与失败停止点（`InitNode.units`/`node.daemon_reload_failed`）；目录失败停在 `InitNode.dirs`（含 `path`）；agent 缺失停在 `InitNode.agent`；Install/Upgrade 覆盖正常替换、输入不存在、复制失败、版本读取失败、升级失败保留旧 binary（swap-fail 回滚断言）；只读 `xnode detect` CLI smoke（不修改宿主）。
- changed files 仅在允许路径（`cmd/xnode`、`internal/node/install`、`docs/pm/PM01`）；未改动 `go.mod` 与 `internal/contracts/**`。

## 完成后

- PR：#31 `[PM01][N00-F01..F06] Node install/bootstrap foundation`（`pm01/node-install-foundation` → `main`）。
- 原历史外部评审等待条件已失效，不得据此恢复或暂停主线；当前由 PM 验收，Worker 不读取、管理或等待
  Zcode。

## PR31 评审修复交接（2026-08-08）

- 范围：仅处理 PR #31 的 3 个未解决评审线程，对应 N00-F06、N00-F02、N00-F04；不改变 N00-F01/F03/F05 的行为，不启动 N01/N02/N03。
- N00-F06：升级先写同目录 `xnode-agent.upgrade-new`，校验并 `chmod` 后直接一次 `Rename(staging, target)` 覆盖 live target；不再执行 `target -> backup`。因此 swap/rename 失败时旧 target 路径和内容保持不变，`RolledBack` 明确为 `false`，staging 清理错误会进入返回错误。
- N00-F02：安装先写同目录 `xnode-agent.install-new`，再 `chmod` 和原子 rename，安装完成后按原有 best-effort 语义读取版本；`src == dst` 只读取源并复制到 staging，不会截断 live target。copy/chmod/rename 失败均清理 staging，并保留旧 target。
- N00-F04：权威布局补齐 `opt -> /opt/xui`；`LayoutReport.Paths`、Create 顺序、CLI 输出顺序和测试统一；zero-value `Layout` 的报告 Root 归一为 `/`，自定义 Root 原样保留。
- 精准回归覆盖：升级 rename 失败 target 仍存在且内容不变、不会虚报 rollback；安装 src==dst；安装 staging copy/chmod/rename 失败不损坏旧 target 且清理 staging；opt 路径/CLI 输出；默认与自定义 Root。
- 真实验证结果：
  - `gofmt -l cmd/xnode/ internal/node/install/` → 空。
  - `go vet ./cmd/xnode/... ./internal/node/install/...` → 通过，无输出。
  - `go test -count=1 ./internal/node/install ./cmd/xnode` → 两个包均 `ok`。
  - `go test -count=1 ./...` → `cmd/xnode`、`internal/contracts/{bundle,errors,result}`、`internal/node/install` 均 `ok`。
  - `go run ./cmd/xnode version` → `xnode 0.0.0-dev`。
  - `go run ./cmd/xnode detect` → 只读通过；输出包含 `/opt/xui`，未运行 bootstrap/upgrade smoke。
  - `git diff --check` → 通过；改动路径仍仅为 `cmd/xnode/**`、`internal/node/install/**`、本 Worker tracking。
- GitHub 操作边界：未回复或解决 review threads，未 push，未合并；本交接只供 PM01/Supervisor 复核。
