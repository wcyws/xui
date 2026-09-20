# C17-F09 — BuildDeploymentBundle

状态：合同已冻结，Worker 实现已完成，待 PM 独立验收。PM tracking [#298](https://github.com/wcyws/xui/issues/298)，Function [#1334](https://github.com/wcyws/xui/issues/1334)，Supervisor [#1330](https://github.com/wcyws/xui/issues/1330)。唯一分支 `codex/pm06-c17-f09-deployment-bundle`；fresh base `51f8da4eef1e2c56f0824672458dbbc2ae870bbf`。

## 输入、输出与范围

`BuildDeploymentBundle(revisionID string, compiled CompiledNode, policy json.RawMessage) (*bundle.Bundle, error)`。
PM07 从同一 `NodeRevision.RevisionID/Frozen.Compiled` 投影参数；compiler 不 import controller/drafts。schema 使用 `bundle.SchemaVersionV2`，node/Core/version 原样取 compiled.NodeID/CoreType/TargetVersion。使用 `NewBundle` 和 `AddComponent`；core-config / traffic-policy 名称及既有 Kind/MediaType。直接使用 compiled.JSON，不调用 RenderCanonicalJSON 或重新渲染 Config。nil policy 表达未提供；非 nil 传给 AddComponent，空/非法 JSON 失败。失败返回 nil Bundle，`fmt.Errorf` 的 `%w` 保留真实 provider cause；不新增错误框架或语义校验。

builder 仅组装既有 JSON 容器；`core/config.json` 和 `policy/traffic-policy.json` 是既有 ExtractBundle 物化路径，不造 tar/zip。不读 DB/SSH、不生成 ID、不保存状态，不增加配置、重试或 fallback。缺少所需策略不授权部署；collection policy 只证明 opaque 传输，不能冒称完整额度/资格/Apply。没有新增 workaround 债。

## 允许路径与职责

Worker 只改 `internal/xraymodel/compiler/deployment_bundle.go`、`deployment_bundle_test.go`、`deployment_bundle_integration_test.go` 中必要文件及本 task。外部 `compiler_test` 可只读调用真实 PM17/Node provider。禁止修改 controller、Node、shared bundle/trafficpolicy、migration 产品代码；无业务代码删除授权。PM 独占 README、catalog 和 tracking；catalog 仅本项及 F08 关联 caller 和 F09 旧序列化边，IDs/ownership 不变。

Worker 从实际 assigned cwd 的 docs/README.md 完整走唯一启动链；Worker route 即本 task，并读 DELIVERY/GITHUB、PM06 README、相关 PRODUCT/ARCHITECTURE、直接代码与下方历史。整理本 task current/接口/验证证据，不追加失效执行日志；跨 owner 文档问题精确报 PM，不改全局索引。Worker 不读取、管理或等待 Zcode。普通实现先查 Reference；真正合同冲突、错误、范围问题报 PM，不问用户、不换任务。

## 必读历史与 Reference

- [Reviewer 精确结论](https://github.com/wcyws/xui/issues/1330#issuecomment-5748645629)。
- [PM17 最终包/示例](https://github.com/wcyws/xui/issues/1253#issuecomment-5748622931)，及 PM17 README 的同一 DB/transactor/provider 示例。
- [F08 原序列化证据](c17-f08-render-canonical-json-851.md)；F09 不重复该函数终验。
- 实查本仓 `internal/contracts/bundle/bundle.go`、`internal/node/deploy/{inspect_bundle,extract_bundle}.go`、compiler CompiledNode、PM17 CompileFrozen/CreateRevision 与直接测试。
- 外部已登记 Reference `XTLS/Xray-install`，实读 commit `e741a4f56d368afbb9e5be3361b40c4552d3710d` 的 `install-release.sh:493–500,537–548`：采用最终 JSON 文件供 Core 消费的边界；不采用安装器默认空配置、安装下载/systemd动作。本仓 Bundle v2 是 wire 的直接权威，不引入额外容器。

## 最小验证与交付

真实 SQLite/生产 migrations、持久 Draft/PM04 provider → CompileFrozen → CreateRevision 返回值 → builder → JSON wire roundtrip → 既有 InspectBundle/ExtractBundle。核 ID/node/Core/version、final JSON 等价与 policy 原值；builder 前后字节保留，wire 标准 JSON 序列化允许空白变化。nil policy 与非法 core/policy JSON 零产物；cause 可追溯。不重新验证 F08 随机ID/事务/reopen矩阵。

只跑本片命名的定向 go test、gofmt、git diff --check；不全仓测试/lint、race/coverage工程。Worker 提交/push 唯一分支，回报 commit、路径、命令、局限和文档整理；不创建第二 Issue/PR，不合并。PM 自己审阅/返修、独立验收、合并和生命周期回收。

保留 c002 原目录及锁、六 refs/pm17-preserve、旧 stack/branch 和既有证据包；禁止广泛 prune 或历史 stack merge/rebase/删除。环境要求为当前用户自身 HOME/CODEX_HOME/gh、完全访问/never，Worker 默认 Luna/max；实际不可用仅由 PM 在原任务切 Terra/max。

## Worker current evidence (2026-09-20)

- 实际 assigned cwd 为 `/home/capi/.codex/worktrees/8677/xui`；启动时从 `docs/README.md` 依次读取 `USER_REQUIREMENTS`、`USER_DIALOGUE`、`archive/README`、PM Worker route (`docs/routes/PM_INDEX.md`) 与本 task，随后读取 PM06 README、`DELIVERY`、`GITHUB`、`PRODUCT`、`ARCHITECTURE`。当前用户为 `capi`，`HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`，gh 身份为 `wcyws`；worktree 使用完全访问/approval `never`，未借用其他用户环境。当前分支已从 detached main checkout 到唯一 `codex/pm06-c17-f09-deployment-bundle`，起点与 task base 均为 `51f8da4eef1e2c56f0824672458dbbc2ae870bbf`，冻结合同 commit 为 `ad443ae54d5182497770f63307d77ee98c1da14d`。
- 已展开 Reviewer [comment 5748645629](https://github.com/wcyws/xui/issues/1330#issuecomment-5748645629)、PM17 [comment 5748622931](https://github.com/wcyws/xui/issues/1253#issuecomment-5748622931)、PM06 F08 task，并实际读取 PM17 F06/F08 provider 示例、`internal/contracts/bundle/bundle.go`、Node `InspectBundle`/`ExtractBundle`、Compiler `CompiledNode` 与 PM17 `CompileFrozen`/`CreateRevision`。另实读 XTLS/Xray-install `e741a4f56d368afbb9e5be3361b40c4552d3710d` 的 `install-release.sh:493–500,537–548`；采用最终 JSON 文件作为 Core 输入边界，不采用安装器默认空配置、下载或 systemd 行为。
- 新增 `BuildDeploymentBundle` 仅创建 `bundle.SchemaVersionV2` Manifest，原样映射 revision/node/Core/version，直接以 `compiled.JSON` 添加 `core-config`，非 nil policy 直接添加 `traffic-policy`；nil policy 省略。错误返回 nil Bundle，并以 `%w` 保留 `AddComponent` cause。未引入 controller/drafts/DB/SSH/ID/RenderCanonicalJSON/策略语义或 fallback。
- 必要验证文件为 `internal/xraymodel/compiler/deployment_bundle_test.go` 与 `deployment_bundle_integration_test.go`。定向测试覆盖 metadata、payload 原字节、nil policy、非法 core/policy 的零产物和可追溯 cause；集成测试使用真实生产 migration/SQLite、Draft/PM04 provider → `CompileFrozen` → `CreateRevision` 返回值 → builder → JSON round-trip → `InspectBundle`/`ExtractBundle`，核对 manifest、final JSON 和 policy 原值。执行 `/home/capi/.local/go1.27.1/bin/go test ./internal/xraymodel/compiler -run '^TestBuildDeploymentBundle' -count=1 -v` 通过；gofmt 与 `git diff --check` 通过。未运行全仓测试/lint、覆盖率或 F08 随机ID/事务/reopen 终验。
- 本 task 未修改 PM07/PM10/Node/shared bundle/trafficpolicy/controller/migration/catalog/tracking；完整策略资格、Push/Apply 仍是既有跨 owner 后继边界，不以 collection policy 证明部署资格。保留 c002 锁、六 refs/pm17-preserve、旧 stack/branch 与 `/tmp/xui-pm17-f21-preservation`，未 prune、merge、rebase 或删除历史证据。
- PM 收紧后的测试证据：integration 明确从 revision.RevisionID 与 revision.Frozen.Compiled 核对 schema、revision/node/Core/version；builder 调用前后 compiled JSON 与自定义 opaque policy 保持字节不变，wire 后 final JSON 按 JSON 等价比较、policy 按紧凑原值比较。纯函数测试用不可编码且与 JSON 不一致的 Compiled.Config 证明不重渲染，并在同一错误表覆盖非 nil 空 policy；测试 policy 不是完整策略文档。
