PM06 / Function C17-F10 / tracking #298.

实现 `BuildCompileTrace(node ir.NodeIR, config map[string]any) (TraceMap, error)`：只根据同次传入 IR 和最终 JSON 返回 node/inbound/outbound/client 对象到真实 RFC6901 JSON Pointer 的映射。按 tag 和协议身份匹配，不按 IR 的旧数组下标猜测；缺失或歧义报错且 nil trace，输入不变。TraceMap 使用 object kind -> stable object ID -> []path；node 根路径为空字符串。同一 client 可跨入站产生多条 path，展示 email 不作为统计/对象身份。只追踪对象位置，不发明 opaque profile/patch 字段来源或 applied identity maps。

允许代码 internal/xraymodel/compiler；Worker 仅维护 docs/pm/PM06/workers/c17-f10-compile-trace.md。PM 维护 docs/pm/PM06/README.md、C17-F10 的 FUNCTION_CONTRACTS/active_function_ownership 行及必要 C17-F01消费说明，reference_manifest 仅追加实际参考证据。

最小证明：真实 IR builder/现有 compiler fragments -> final patch -> trace；最终数组重排/额外对象后 path 仍正确，VLESS/HY2 用户路径、输入不变与缺失/歧义 nil 错误。直接 consumer 为后继 C17-F01，C10-F06 消费其返回的 trace；本任务不实现它们，不实现 C17-F09、UI、Draft、Bundle、流量、Agent，不改 go.mod/其他 Function/ownership。

Reference 实证（只读）：`/work/xui/reference_projects/Xray-core` commit `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，读取 `infra/conf/xray.go`、`infra/conf/vless.go`、`infra/conf/hysteria.go`；采用 inbound/outbound 的实际 `tag`+Core `protocol`、VLESS 用户 `id`、HY2 用户 `auth`，以及 `clients` 非 null 优先于 `users`。`/tmp/xui-pm06-c17-f07/3x-ui` commit `2730e4d071ae7d05225d44930463fccfa89b630e`，读取 `internal/web/service/xray.go` 约 175-300 行；仅采用 DB 用户凭据进入最终协议对象的事实，拒绝面板 enable/expiry 过滤、生命周期和展示 email 作为 XUI 稳定身份。不照搬面板过滤/生命周期，不增通用溯源框架。无新 workaround/债，无既有业务删除授权。

## 交付与验收

唯一 [Function #1231](https://github.com/wcyws/xui/issues/1231) / [PR #1233](https://github.com/wcyws/xui/pull/1233) / [tracking #298](https://github.com/wcyws/xui/issues/298)。产品基线 `1937b736`，最终集成包含文档主线 `9e37915f`；未改其他Function/ownership/go.mod或既有业务代码。

PM `01a09a7a-8869-7e92-929a-246f947c2d3c` assigned `9bf2/xui`（Astra/medium）；Worker `01a09a7e-7f5f-7ba0-a125-ae30ec9bed43` assigned `2029/xui`（Luna/max）。均实证为capi自身HOME/CODEX_HOME/config/auth owner1002、danger-full-access/never、sudo可用、Go1.27.1。Worker从`0f208ff7` detached工作，最终自然返回`e1b30a44`，native completed/error null且归档列表确认。PM只在自身工作树集成并验收，接受compiler subtree `39bf55fcfe7b40ef44b9b5a7f6ce7ab5d077c852`；分支/worktree终态由tracking保存。

PM独立审阅全部7路径diff和实际provider/consumer；初审修正了同tag不同protocol歧义、client数组诊断对象、无效大小写测试与重复helper/文档。最终在自己的集成树运行 `/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/xraymodel/compiler -run '^TestBuildCompileTrace'` 全通过；输入无副作用与nil错误由代码及最小用例交叉确认。测试日志 `/tmp/xui-pm06-c17-f10/pm-acceptance.log`，持久回执见PR。真实Core服务无需为纯trace重复启动。

最小契约补充：`TraceMap map[string]map[string][]string`，固定 kind `node`、`inbound`、`outbound`、`client`；不拼接用户 ID 到 path。node ID 存在则映射根 `""`；入/出站 ID 在各自 kind 内唯一，按非空 tag 精确匹配最终对象并核对 Core protocol（hysteria2 -> hysteria）。client 使用已 resolved 的 `Clients[].ID` 与协议凭据：VLESS Identity.uuid -> final id（UUID 大小写不改变身份），HY2 Identity.hy2_auth -> final auth；只在所属已匹配入站内定位，credentials 不进入 trace 或错误。重复 final 匹配、无法定位、缺必要输入均 DomainError 含 object_type/object_id/path，返回 nil；不猜测下标。遵从 Core clients 非 null 时优先，否则 users 的实际有效列表。无独立模型身份的内部 API、raw-only 对象、opaque profiles 和字段来源不造记录。这里只提供 Debug 对象位置，不承担 C17-F01 的完整编译/applied maps或 C17-F07 的配置保护。
## 实现与数据流

- `internal/xraymodel/compiler/compile_trace.go` 暴露 `TraceMap`、`ErrBuildCompileTrace` 和 `BuildCompileTrace`。函数先读取最终 `inbounds`/`outbounds` 数组，扫描实际最终位置，以 neutral tag 与 Core protocol 定位目标；不使用 NodeIR 数组下标作为身份。
- 每个匹配 inbound 再读取 `settings.clients`；仅当其为 null/缺失时回退 `settings.users`。VLESS 读取 resolved `GlobalClient.Identity.uuid` 对比最终 `id`（case-fold）；Hysteria2 读取 `Identity.hy2_auth` 对比最终 `auth`（原值）。同一稳定 client 的多条 inbound 路径按实际最终位置聚合。
- 直接 consumer 是后继 C17-F01；C10-F06 不重调 F10；provider 是同次 `ir.NodeIR` 与同次最终 JSON（包括 `ApplyRawPatch` 返回的独立 JSON tree）。函数只读，不重新编译、不生成身份、不接触 DB/SSH、不输出凭据；出错只返回 nil trace 和包含 `object_type`、`object_id`、`path` 的 `DomainError`。

## C17-F01 输入交接

[Review #1235](https://github.com/wcyws/xui/issues/1235#issuecomment-5653079646) 已确定先 PM05 C11-F04 薄聚合，再 PM06 C17-F01。PM05 父包已通过 #1242 交付 `BuildNodeIR(NodeBuildInput) (NodeIR,error)`，完整carrier语义见 [C11-F04](../../PM05/workers/C11-F04.md)。其 `NodeIR.Resolved` 与 typed `Inbounds/Outbounds`、Warnings/Validation 来自同次构建；neutral视图供本函数读取，不从final JSON反建。PM06当前消费者接口冻结为 `CompileNode(CompileInput) (CompiledNode,error)`，见 [C17-F01](c17-f01-compile-node.md)。

PM17 caller 从同次 PM04 持久记录按实际入站协议投影凭据，另传 `ClientStatIdentity`；显式 Core/version/APIAddress 与 patch presence/value 同次冻结。C09-F08 不含凭据，Draft/typed 投影/冻结及中心 API 元数据 provider 尚未实现；PM06 不补默认值、不读 DB/SSH。C17-F01 对最终 JSON 核对完整 identity maps，调用本函数并返回 trace 给 C10-F06；PM10 消费同次 compiled artifact，不独立重编译。F10 的已交付能力与下列验收证据不变。

## Worker验证

- `/home/capi/.local/go1.27.1/bin/go version`：`go version go1.27.1 linux/amd64`。
- `/home/capi/.local/go1.27.1/bin/go test ./internal/xraymodel/compiler -run 'TestBuildCompileTrace' -count=1`：通过（最终代码中 pointer 回解析已并入重排测试）。
- `/home/capi/.local/go1.27.1/bin/go test ./internal/xraymodel/compiler -count=1`、`go vet ./internal/xraymodel/compiler`：通过。
- `/home/capi/.local/go1.27.1/bin/go test ./internal/xraymodel/ir ./internal/xraymodel/inbound ./internal/xraymodel/outbound ./internal/xraymodel/compiler -count=1`：通过。
- `TestBuildCompileTraceUsesFinalObjectPositionsAndResolvedIdentities` 证明最终入/出站重排、额外内部 API 对象、VLESS/HY2、展示 label 独立、跨入站 client 聚合、`clients` 优先，以及每条 trace pointer 回解析并核对 tag/protocol/id/auth；`TestBuildCompileTraceUsesUsersWhenClientsIsNull` 证明 users 回退；`TestBuildCompileTraceThroughCompilerAndApplyRawPatch` 走已有 builder/compiler/`ApplyRawPatch` 到最终 JSON 并回解析真实偏移；失败测试证明缺失、重复 client、重复 tag（先判 tag 再核对 protocol）返回 nil、DomainError 上下文完整且不泄露凭据；链路测试检查 node/final 输入不变。

文档责任：唯一启动链 docs/README.md -> USER_REQUIREMENTS -> USER_DIALOGUE索引 -> archive索引 -> 本 Worker 任务文件；定向读 PM06 README、DELIVERY、GITHUB、C17-F10/C17-F01合同、CONFIG_FIELDS 与真实 compiler/IR。无须展开旧 source/旧 Role 历史。Worker 在本任务文件维护实际实现/验证/Reference和交接；PM 同步 README/tracking/catalog；需历史整理时仅迁移仍有用证据并同步当前索引，直接清理过时说明。跨路径文档问题给 PM，关键合同冲突按 Worker -> PM -> Supervisor，不自行补造业务。
