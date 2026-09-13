# C17-F01 CompileNode

PM06 / [Function #1245](https://github.com/wcyws/xui/issues/1245) / [tracking #298](https://github.com/wcyws/xui/issues/298)。唯一产品分支 `codex/pm06-c17-f01-1245`，target main；冻结产品基线 `02f884522ed367ac334d580fec19a5c75c60f5e0`。

## 启动与权属

唯一启动链：assigned cwd 的 docs/README.md → USER_REQUIREMENTS → USER_DIALOGUE 索引 → archive 索引 → 本 Worker task；读 DELIVERY/GITHUB、PM06 README、PRODUCT/ARCHITECTURE 的完整相关编译合同。核验正式 Session、真实 Luna/max/full-access/never、当前 Linux 用户自己的 HOME/CODEX_HOME/config/auth ownership、sudo、cwd 与 fresh Git/GitHub；不输出秘密。只操作自己 assigned 工作树，不修改共享 /work/xui、其他 Role 或历任保全资源。

Worker 只允许新增 `internal/xraymodel/compiler/compile_node.go`、`compile_node_test.go`、`compile_node_integration_test.go`，并维护本文件。确需其他已有文件联动先报 PM 冻结精确路径；不删除既有业务。PM 自己维护 README、F10 的直接输入状态、授权 C17-F01 catalog 行与既有 Reference 证据。Worker 阶段性整理本任务合同/证据，直接删除失效重复说明；保留有效合同与验证，需迁移或索引变更报告 PM。冲突链 Worker→PM06→Supervisor，不补造业务。历史只展开 #1235 已接受结论，以及 PM05 C11-F04、PM06 F02/F06/F07/F10 当前技术证据，不重扫全部历史。Worker 不读取、管理或等待 Zcode。

## 冻结接口

类型全部留在 compiler 包，复用 PM05 `xraymodel.NodeIR`，不另建共享抽象：

```go
type CompileInput struct {
    Node xraymodel.NodeIR
    ClientStatIdentities []ClientStatIdentity
    CoreType string
    TargetVersion string
    APIAddress string
    RawPatchPresent bool
    RawPatch any
}
type OutboundIdentity struct {
    OutboundID string
    Tag string
    Protocol string
}
type CompiledNode struct {
    NodeID string
    CoreType string
    TargetVersion string
    APIAddress string
    Config map[string]any
    JSON []byte
    ClientIdentities []ClientIdentity
    InboundBindings []InboundBinding
    OutboundIdentities []OutboundIdentity
    Warnings []ir.Warning
    Validation ir.ValidationReport
    Trace TraceMap
}
func CompileNode(input CompileInput) (CompiledNode, error)
```

- `Node` 必须为同次真实 `BuildNodeIR(NodeBuildInput)` 产物；其 Draft/carrier 唯一来源规则见 [PM05 合同](../../PM05/workers/C11-F04.md)。不重做 aggregation、不从 opaque profile 猜 typed 输入，不使用 NeutralFingerprint 作完整配置缓存键。
- P0 仅 `CoreType="xray"`；当前实现支持并验证 target `26.7.28`（接受官方 tag 写法 `v26.7.28` 并规范输出 `26.7.28`）。缺失或当前未实现的其他 Core/version 显式错误零产物，不默用最新、不创建 capability registry。现有 TLS/transport/协议 renderer 的版本映射和错误原样保留。
- 按真实 C17-F02/F03 渲染 typed 列表；C17-F04/F05 用同次 Resolved，C17-F06 用显式 APIAddress。组装 API/inbounds/outbounds/routing/policy/stats；管理 API rule 必须第一条，保留用户业务映射，内部 xui-api 不进入业务身份表。
- RawPatchPresent=false 跳过 F07，值不消费；true 将同次组装 JSON/APIAddress/CompiledInbounds 交 F07，nil 为 JSON null，按原错误失败。不得以空对象 patch 冒充缺省，也不静默修复冲突。
- 缺省分支仍核对既有 API/统计/managed 身份不变量，可直接复用包内 `validateRawPatchFinal`（需要标准 JSON tree 时用已有 canonical renderer/UseNumber 解码，不另写合并器）。patch 分支复用 F07 已有核对，不复制检查矩阵。
- 最终 maps 是经 final JSON 验证的实际 client/email、inbound/tag/protocol/成员及 outbound ID/tag/protocol。客户端与入站复用 F02 数据但必须在最终配置确认一致；每个模型 outbound 必须唯一定位到 final tag/protocol，不用旧下标，缺失/歧义错误。raw-only outbound 无模型稳定ID则不造映射；高级 patch 不得让模型身份表变成旧快照。
- 对同次 Node.Resolved 与最终 Config 调 F10，传播其错误，再用 F08 输出同一最终 JSON。Trace 只说明真实对象路径，不是 applied maps或字段来源框架；不伪造 opaque profile、patch 字段 provenance 或运行成功。Warnings/Validation 保留真实聚合信息；不将配置验证报告称为官方 Core 或节点 Apply 回执。
- 全部失败返回 `CompiledNode{}`，保留已有 DomainError code/cause/context；本函数输入/目标/映射错误使用领域错误与精确 path/object_id，不回显凭据。无日志、DB、SSH、运行状态、身份生成、默认端口或副作用；输入不变。只处理真实 BuildNodeIR 输出的约定，不给人工篡改 aggregate 增加无需求全图校验框架。

## Reference 与选择

已接受 [Review #1235](https://github.com/wcyws/xui/issues/1235#issuecomment-5653079646)。PM 实读 pinned Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 infra/conf/{xray,api,policy}.go（既有只读证据副本 /tmp/xui-pm06-c17-f07/reference），采用配置片段组合、API services、真实 level/system stats。采用现有 F07/F10 对 tag/protocol/credential 的 pinned 语义，不把 Core Override 当 RFC7396。

PM 实读 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 internal/web/service/{xray.go,config.json}，采用中心身份与模板片段分离后装配；拒绝固定 62789/11111 端口、额外服务、静默 ensure/healing、配额过滤与版本桥接。该 commit 是既有证据，不改变 manifest null pin。Worker 实现前实际查看相同源码及直接 XUI providers；只读使用已有证据或下载至自身 ignored reference_projects。

## 最小验证

1. 真实 BuildNodeIR→CompileNode→final JSON；VLESS/HY2 同一 ClientID 的协议凭据投影、明确成员、非默认 typed 字段、routing、final maps 与 trace 路径回解析；成功和数组重排用例逐一回解析每个 inbound/client/outbound pointer，warnings/validation保留。
2. 合法高级 patch及数组重排保留最终映射；API 冲突、身份冲突、模型 outbound 被 patch 删除、缺省/null、显式Core/version错误、真实 renderer 拒绝及同次 F10 错误均零产物，并核对领域 code/cause/context；输入不变。挑最小高价值用例，不复制 F10/F07 矩阵。
3. 用官方 pinned Core 对真实完整生成配置 `xray run -test -c <file>`；至少覆盖含 VLESS/HY2 的有效总配置及合法 patch。证书和监听地址只为测试显式输入，不是生产 provider。现有 binary `/tmp/xui-pm06-c17-f02/core/xray` 使用前核对版本 `26.7.28/5ca6f4b` 和 SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。
4. Go 路径使用前核验：`/home/capi/.local/go1.27.1/bin/go`；本函数定向测试、父包/编译器编译、gofmt/diff-check。无需重复全仓、F10矩阵或安全专项。PM在自身集成树独立验收。

## Provider/consumer 与边界

PM05 #1242 已合并实际 `BuildNodeIR(NodeBuildInput) (NodeIR,error)`。caller 另传同次持久统计身份、显式 Core/version/APIAddress、raw patch presence/value。PM04仓库和C09-F08已存在，但view不含凭据、不保证跨Draft/Client原子冻结。PM17持久 typed adapter、同次冻结、中心元数据 provider、C10-F06，以及 PM03→PM01同源Agent配置写入仍未闭合；本片不吸收这些工作，不把测试 helper/默认值当生产 provider。

C10-F06 直接消费本函数返回 Trace、不重调 F10；PM10 C23-F09 消费同次 compiled artifact、不独立重编译。完整Core检查不等于保存→Push→节点Apply→中心确认。无新增 workaround/债；只交付本Function，不派下一项。

## 当前实现与 Worker 证据（2026-09-13）

Worker 唯一正式 Session 为 `01a09ad1-5f63-7ba2-953c-bc3676f82bcf`，assigned cwd 为 `/home/capi/.codex/worktrees/3165/xui`，从冻结 task commit `f5f077565718c1c08f8fbabbdcfbf0b3a908279e` fresh fetch 后 detached 启动；不创建分支、PR 或 push。运行时核验为 provider `xingyun`、`gpt-5.6-luna`、effort `max`、danger-full-access、approval `never`。当前 Linux 用户为 `capi` uid `1002`（groups 含 `root`、`sudo`），HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`；config/auth owner 为 `capi:root`、mode `600`，`sudo -n` 核验通过；未记录或输出 secret。

实现已限于本 task 允许的四个文件。`CompileNode` 由一次真实 `BuildNodeIR` 结果和同次统计身份、Core/version/API/raw-patch 显式字段组装 F02/F03/F04/F05/F06/F07/F08/F10；API rule 置首，缺省 patch 不消费其值，显式 null 进入 F07 并失败，缺省分支复用既有 final invariant；patch 或缺省验证后的 final JSON 重新定位 maps，正常成功路径的 F10 使用同次 `Node.Resolved`，最终仅返回同一 final artifact。最终 inbound 的 F02 identity/binding 直接复用已由 F07 或缺省 invariant 核验的数据，outbound 仅按唯一 final tag/protocol 定位，未复制 credential 校验或 final 数组。

实现前实际复核并采用的只读 Reference：官方 Xray source commit `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/{xray,api,policy}.go`（`/tmp/xui-pm06-c17-f07/reference`），以及 3x-ui commit `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/{xray.go,config.json}`（`/tmp/xui-pm06-c17-f07/3x-ui`）。采用片段组合、API services、policy/stats 与现有 renderer 合同；拒绝 Reference 中的默认端口、额外服务、ensure/healing、配额过滤、版本桥接及生产 provider 替代。pinned binary `/tmp/xui-pm06-c17-f02/core/xray` 已核验为 `26.7.28` / `5ca6f4b`，SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`；Go `/home/capi/.local/go1.27.1/bin/go` 为 `go1.27.1 linux/amd64`。

已执行证据：

- `/home/capi/.local/go1.27.1/bin/gofmt` 通过三个 `.go` 交付文件。
- `/home/capi/.local/go1.27.1/bin/go test ./internal/xraymodel/compiler -run 'TestCompileNode' -count=1` 通过。
- `XRAY_BINARY=/tmp/xui-pm06-c17-f02/core/xray /home/capi/.local/go1.27.1/bin/go test ./internal/xraymodel/compiler -run '^TestCompileNodeThroughPinnedXray$' -count=1` 通过；覆盖真实 BuildNodeIR→CompileNode→final JSON 及合法 patch 的 `xray run -test -c`。
- 成功/合法重排测试已对每个 final trace pointer 回解析实际 tag、protocol、port、client credential/email 及 VLESS/Hysteria/Freedom 的 typed 字段；错误测试已证明 API 冲突、模型 outbound 删除、人工不一致 neutral 输入触发的 F10 错误传播，以及 BuildNodeIR 合法但 TLS `allowInsecure` renderer 拒绝均返回零 `CompiledNode`，并保留对应 code/cause/context。

PM 代码级审阅意见已落实：移除重复 final node/inbound expectation/credential rebuild/clone，直接复用已核验 F02 mappings 与现有 trace object array；canonical JSON 直接 decode 为 `map[string]any`。PM已同步README/F10的实际交付输入与consumer状态，catalog只修改C17-F01行，既有八条调用边无变化。


## PM独立验收与交接

PM `01a09acd-39e0-75b2-b248-e2a7f94abd31`，assigned `/home/capi/.codex/worktrees/b9d5/xui`，真实Astra/medium/xingyun/full-access/never，自身capi环境与sudo已核验。[独立验收](https://github.com/wcyws/xui/pull/1246#issuecomment-5653496362)接受Worker final `a47a81065609fef779e4f7e227835cc1571b2049`，集成产品head `55581b3f1e935d72c0efdb0305f056d7be1caf15`；两者compiler subtree一致为 `522424634439410d8a1053e2254cf22e3e678388`。只新增三个Go文件，不修改或删除既有业务，PR总计九条允许路径。

PM在自身树全文核对新实现/测试和最终diff，fresh执行 `XRAY_BINARY=/tmp/xui-pm06-c17-f02/core/xray /home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/xraymodel/compiler -run '^TestCompileNode'`、`go test -run '^$' ./internal/xraymodel ./internal/xraymodel/compiler`，均PASS；gofmt/diff-check通过。官方Core测试实际执行，未跳过；包含真实VLESS/HY2聚合到未patch及合法patch/reorder完整JSON的run-test。日志 `/tmp/pm06-1245-acceptance.log`，官方版本/hash同上。代码与定向断言共同证明API/统计、受管成员/身份、非默认typed字段、final trace路径、错误code/cause与零产物；人工不一致neutral用例仅证明F10错误传播，不称生产输入。

Worker已自然最终返回，native completed/error=null，PM已归档。唯一产品PR #1246 / Function #1245；合并与清理终态见tracking #298。PM06 README/F10/catalog/Reference已在原PR收口；PM17 README的输入/交付/当前状态与C10-F06消费说明已精确交Supervisor，不越权修改。后续只集成文档，接受产品树保持不变。
