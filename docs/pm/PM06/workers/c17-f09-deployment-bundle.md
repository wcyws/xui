# C17-F09 — BuildDeploymentBundle

状态：合同已冻结，Worker 实现已完成，待 PM 独立验收。PM tracking [#298](https://github.com/wcyws/xui/issues/298)，Function [#1334](https://github.com/wcyws/xui/issues/1334)，产品 [PR #1335](https://github.com/wcyws/xui/pull/1335)，Supervisor [#1330](https://github.com/wcyws/xui/issues/1330)。唯一分支 `codex/pm06-c17-f09-deployment-bundle`；fresh base `51f8da4eef1e2c56f0824672458dbbc2ae870bbf`。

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

保留 c002 原目录及锁、六 refs/pm17-preserve、旧 stack/branch 和既有证据包；禁止广泛 prune 或历史 stack merge/rebase/删除。环境要求为当前用户自身 HOME/CODEX_HOME/gh、完全访问/never，Worker模型与reasoning按[DELIVERY当前矩阵](../../../core/DELIVERY.md#role-模型与-session-生命周期)，由PM核实际配置。

## 实现与独立验收证据

- Worker `01a0bdeb-f5a2-7031-b4a7-733f044f885f`：assigned `8677/xui`，Luna/max、danger-full-access/never；当前用户自身 HOME/CODEX_HOME/gh 已核验。唯一分支起点 `51f8da4e`，冻结合同 `ad443ae54d5182497770f63307d77ee98c1da14d`，产品 final `92a185a69a942b7437a9076e795e3d3650015408`。自然 completed/error=null 并返回证据，已由 PM 归档；精确路径、merge 和回收终态见 tracking #298。
- 完整读取唯一启动链及 task、PM06 README、DELIVERY/GITHUB、相关 PRODUCT/ARCHITECTURE，展开上述 Reviewer/PM17/F08 历史和 Reference。Worker route 为本 task；不新增 route 或跨 owner 索引。仅新增42行 builder、105行 unit 和256行真实链测试。
- [PM独立验收](https://github.com/wcyws/xui/pull/1335#issuecomment-5748700110)在自身 assigned `2515/xui` fresh 运行 Go1.27.1：`go test ./internal/xraymodel/compiler -run '^TestBuildDeploymentBundle' -count=1 -v`，四个顶层测试及错误表三子例 PASS，gofmt/diff-check PASS。固定验收 head 同产品 final，compiler tree `b6cc4b6352fd7288c8ea72be8015799ecd629396`；日志位置见验收评论。验收后仅 PM 权属文档变更，不重复产品测试。
- 真实生产 migration2009/SQLite、Draft/PM04→CompileFrozen→CreateRevision返回值→builder→wire→InspectBundle/ExtractBundle。metadata明确对照revision/compiled；输入字节不变，wire final JSON按UseNumber等价、policy按紧凑原值比较。不可编码且与JSON不一致的Config证明未重渲染；非法core/policy及非nil空policy均nil产物、wrapped cause。PM最小收紧均由同一Worker完成。
- 测试policy为自定义opaque值，不冒称完整collection/额度/资格策略；未测试Apply/Push、全仓/lint、coverage或重复F08终验。无新增workaround或本片未完成债。
- PM同步README、F08精确caller交接与授权catalog，只去除不存在的F09→F08计划边；IDs/ownership/points不变。PM07/PM10/全局文档归原owner，缺口已交Supervisor；c002锁、六refs和旧stack证据保持。下游调用示例见[README](../README.md#下游交接)。
