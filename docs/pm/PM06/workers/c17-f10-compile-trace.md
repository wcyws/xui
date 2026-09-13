PM06 / Function C17-F10 / tracking #298.

实现 `BuildCompileTrace(node ir.NodeIR, config map[string]any) (TraceMap, error)`：只根据同次传入 IR 和最终 JSON 返回 node/inbound/outbound/client 对象到真实 RFC6901 JSON Pointer 的映射。按 tag 和协议身份匹配，不按 IR 的旧数组下标猜测；缺失或歧义报错且 nil trace，输入不变。TraceMap 使用 object kind -> stable object ID -> []path；node 根路径为空字符串。同一 client 可跨入站产生多条 path，展示 email 不作为统计/对象身份。只追踪对象位置，不发明 opaque profile/patch 字段来源或 applied identity maps。

允许代码 internal/xraymodel/compiler；Worker 仅维护 docs/pm/PM06/workers/c17-f10-compile-trace.md。PM 维护 docs/pm/PM06/README.md、C17-F10 的 FUNCTION_CONTRACTS/active_function_ownership 行及必要 C17-F01消费说明，reference_manifest 仅追加实际参考证据。

最小证明：真实 IR builder/现有 compiler fragments -> final patch -> trace；最终数组重排/额外对象后 path 仍正确，VLESS/HY2 用户路径、输入不变与缺失/歧义 nil 错误。直接 consumer 为后继 C17-F01 和 C10-F06；本任务不实现它们，不实现 C17-F09、UI、Draft、Bundle、流量、Agent，不改 go.mod/其他 Function/ownership。

参考：Xray 5ca6f4b infra/conf/{xray,vless,hysteria}.go 的 tag、用户身份和 clients/users 优先级；3x-ui 2730e4d0 internal/web/service/xray.go 模板和 DB 用户生成。采用实际身份字段/最终数组位置；不照搬面板过滤/生命周期，不增通用溯源框架。无新 workaround/债，无既有业务删除授权。

## 冻结与启动

唯一 Function #1231；分支 `codex/pm06-c17-f10-1231`；baseline `1937b7362906947190b6218bed106dcc00cf1240`。
PM `01a09a7a-8869-7e92-929a-246f947c2d3c` 使用实际 assigned `9bf2/xui`，Astra medium，capi 自身 HOME/CODEX_HOME/config/auth，danger-full-access/never/sudo；Go1.27.1 已核验。Worker 尚未创建，不能计 Active。

最小契约补充：`TraceMap map[string]map[string][]string`，固定 kind `node`、`inbound`、`outbound`、`client`；不拼接用户 ID 到 path。node ID 存在则映射根 `""`；入/出站 ID 在各自 kind 内唯一，按非空 tag 精确匹配最终对象并核对 Core protocol（hysteria2 -> hysteria）。client 使用已 resolved 的 `Clients[].ID` 与协议凭据：VLESS Identity.uuid -> final id（UUID 大小写不改变身份），HY2 Identity.hy2_auth -> final auth；只在所属已匹配入站内定位，credentials 不进入 trace 或错误。重复 final 匹配、无法定位、缺必要输入均 DomainError 含 object_type/object_id/path，返回 nil；不猜测下标。遵从 Core clients 非 null 时优先，否则 users 的实际有效列表。无独立模型身份的内部 API、raw-only 对象、opaque profiles 和字段来源不造记录。这里只提供 Debug 对象位置，不承担 C17-F01 的完整编译/applied maps或 C17-F07 的配置保护。

文档责任：唯一启动链 docs/README.md -> USER_REQUIREMENTS -> USER_DIALOGUE索引 -> archive索引 -> 本 Worker 任务文件；定向读 PM06 README、DELIVERY、GITHUB、C17-F10/C17-F01合同、CONFIG_FIELDS 与真实 compiler/IR。无须展开旧 source/旧 Role 历史。Worker 在本任务文件维护实际实现/验证/Reference和交接；PM 同步 README/tracking/catalog；需历史整理时仅迁移仍有用证据并同步当前索引，直接清理过时说明。跨路径文档问题给 PM，关键合同冲突按 Worker -> PM -> Supervisor，不自行补造业务。
