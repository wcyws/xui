# PM12 — Domain, Cloudflare & Certificate Autonomy

- 建议波次：Wave 4
- 范围规模：39 个 Function ID / 109 Function Points
- Role 与同任务恢复沿 [DELIVERY](../../core/DELIVERY.md)，领域合同保存在本页及唯一能力任务，不按 Function 重建会话。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现域名、Cloudflare、证书 Profile/Repository、Node ACME 自治和 REST/IPC adapters。

## 边界

**负责：**
- `internal/controller/certificates`
- `internal/controller/httpapi/certificates`
- `internal/controller/store/cloudflare`
- `internal/controller/store/certificates`
- `migrations/controller/certificates`
- `internal/node/cert`
- `internal/node/ipc/certificates`

**不负责：**
- 中心代替 Node 自治续签
- 通用 DNS 托管平台
- 中转编排

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM01 node platform
- PM02 node inventory
- PM03 transport
- PM17 draft binding
- PM05/PM06 Xray contracts
- PM08 Xray reload

**主要交付：**
- 实现域名、Cloudflare、证书 Profile/Repository、Node ACME 自治和 REST/IPC adapters。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Domain/Certificate Repository** — C01-F50, C01-F51, C01-F52, C01-F53, C01-F54, C01-F55, C01-F56
2. **Controller Domain/Cloudflare/Certificate** — C21-F01, C21-F02, C21-F03, C21-F04, C21-F05, C21-F06, C21-F07, C21-F08, C21-F09, C21-F10, C21-F11, C21-F12, C21-F13, C21-F14
3. **Node ACME 自治** — N09-F01, N09-F02, N09-F03, N09-F04, N09-F05, N09-F06, N09-F07
4. **REST/IPC adapters** — C02-F46, C02-F47, C02-F48, C02-F65, C02-F66, C02-F67, C02-F68, C02-F69, C02-F70, N02-F13, N02-F14

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 7 | C01-F50, C01-F51, C01-F52, C01-F53, C01-F54, C01-F55, C01-F56 |
| C02 | 9 | C02-F46, C02-F47, C02-F48, C02-F65, C02-F66, C02-F67, C02-F68, C02-F69, C02-F70 |
| C21 | 14 | C21-F01, C21-F02, C21-F03, C21-F04, C21-F05, C21-F06, C21-F07, C21-F08, C21-F09, C21-F10, C21-F11, C21-F12, C21-F13, C21-F14 |
| N02 | 2 | N02-F13, N02-F14 |
| N09 | 7 | N09-F01, N09-F02, N09-F03, N09-F04, N09-F05, N09-F06, N09-F07 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM01 node platform
- PM02 node inventory
- PM03 transport
- PM17 draft binding
- PM05/PM06 Xray contracts
- PM08 Xray reload

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Node ACME适配 | `acmesh-official/acme.sh` | 已选 acme.sh 合同与安装/恢复源码；已交付真实 F05 安装 producer 与 restart leaf；完整 ACME 尚缺，固定 commit 见 Reference Manifest |
| ACME/DNS接口对照 | `go-acme/lego` | 证书文件/资源写入和真实 PEM 读取对照；不据参考更换已选 ACME 框架 |
| 域名/证书产品流程 | `xeefei/X-Panel` | 交互步骤；保留 Node 自治 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## 建议起步

1. `C01-F50` — `CloudflareRepo.CreateProvider(ctx, provider)`
2. `N09-F01` — `InstallACMEClient()`
3. `N09-F02` — `ApplyCertificatePolicy(policy)`

建议起步仅为原始依赖顺序；恢复前先核对真实代码和已有接口，不重复派遣已完成能力。新Worker任务在 `workers/` 下按PM路由模板落盘，完成后同步本文件与任务证据。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同

- 已有合法 P0 TLS 入站的明确域名/证书绑定与同源客户端消费由 [#2204 完整合同](workers/hostname-binding.md)承接：同 Node 已保存 hostname/明确匹配 Profile，经原完整列表 Patch 设置独立公开地址、客户端 SNI 与明确服务端证书条目；同库回读/Compile 和 Clients 明确 selected source 消费组成同一能力。原手填、显式端口、不可变 applied、身份 Binding/A-B、其他配置保持，保存与 Push 分开。
- 正常 CF XHTTP配置预设由[#2201唯一完整合同](workers/cfxhttp-preset.md)承接：明确已保存同Node hostname/Profile，生成完整 typed VLESS Encryption+XHTTP+TLS 入站；正常Xray明确Add追加到完整local列表，再由原Save/同DB-key回读/原控件/Compiler消费。Build无DNS/Issue/Save/Push；Profile路径是一次读取的配置值，不自动绑定已有入站或跟随同步。完整参数、路径与独立验收均取同一Task。
- 正常 Cloudflare A/AAAA地址记录与代理开关由[#2192唯一完整合同](workers/cloudflare-dns-records.md)承接：已保存Node/provider/hostname、明确new/exact record ID与地址/TTL/proxy，Controller直接官方SDK→原Task→官方读回，同DB/key重开。hostname保存仍仅中心，DNS当前真相不镜像入库；绑定/预设及证书操作独立。
- 中心显式保存 Node/DNS-01 证书策略，由明确 Issue 首次下发，Node 本地生成业务私钥、签发和安装；原 TLS 控件 Save/Compile/显式 Push 消费固定文件。保存、收到、安装和运行加载分别成立。
- Node 持久策略与 ACME state 支持中心离线续签及 Agent 重启恢复。DNS 等待在连续 owner 的短提交之外，文件安装/重建与原 Apply/流量执行共用同一 owner；提交与失败恢复使用当前 A/最近 B/expiry，保准确计数/raw/source与既有 blocked 边界。
- F05/F07 继续只拥有真实安装材料/最近持久 install 与 PEM 读侧；续签/加载结果从独立真实来源安全投影，不以文件、PID 或旧 success 推 ready。完整本轮行为、输入输出、权限和最小证据见 [#2127 唯一产品合同](workers/node-certificate-autonomy.md)。
- Controller HTTPS证书来源为显式PEM certificate/private-key文件，由PM00启动配置拥有；Node ACME不是其隐式provider。
- [Node完整自治包 #2139](../PM14/workers/node-recovery.md)通过原cert.Service先关闭准入、取消/排空实际作业及结果写入，owner仍可接最后提交，之后才同owner一致复制。已安装PEM/key、完整profile/account/domain私有原件与固定client随包，恢复不重新Issue/Renew或生成替代账户；压缩/下载在维护窗口外。原#2127 DNS/CA与公信/自然due证明边界保持，不由文件回放推CA成功。

## 当前状态

[#2204](https://github.com/wcyws/xui/issues/2204)已接通正常Certificates明确绑定与Clients同source原文件消费，唯一 integrating `PM12-2204` 在原分支以不同派前WS+HY2正常/独立emptyTag输入、新DB-key与新Controller/browser完整亲验通过：原保存/回读编辑Compile、完整配置和身份Binding/A-B/history保值、同Frozen两来源原raw/base64/native/二Client ZIP/Blob闭合，空Tag保存保持与原Compile拒绝零产物分别成立。HY2独立协议对象、原手填/显式port/最终认证和unsupported保持，applied仍明确不可变导出fixture，不证明Push/Node运行。最终产品/current/catalog与定向Go/组件/网页/Controller构建已核；首冻结、原反证/旧失败、唯一Worker材料及独立证明见[同一Task](workers/hostname-binding.md)，实际唯一PR2206 merge、Worker接受/归档与资源custody取原Issue/消息箱。两树和全部受限原件继续保全，完成原SUP3095收口区间后不接第二能力。

正式 integrating `PM12-2201` 在 `codex/pm12-cfxhttp-preset-2201` 承接[#2201](https://github.com/wcyws/xui/issues/2201)，完整合同、唯一Worker和精确产品/运行/收口证据取[同一Task](workers/cfxhttp-preset.md)及原tracking/消息箱。正常Xray已接通真实保存Node/hostname/明确Profile→C12-F01独立typed预设→明确Add保完整旧列表→原Save/同DB-key新进程-browser/原控件继续编辑→完整Compile。Worker与PM不同封存输入各亲跑通过，固定官方Core配置接受通过；配置输出、显式Push和CF实际连通分别成立，F10 已有入站明确绑定由 #2204 独立承接。

[#2192](https://github.com/wcyws/xui/issues/2192)已接通正常Certificates页、官方v6.10.0与原Task的A/AAAA地址记录、exact-ID更新及独立代理开关，完整合同和最小材料见[唯一任务](workers/cloudflare-dns-records.md)。原Worker与PM各用不同封存input、新DB/key和正常嵌入SPA完成真实Cloudflare窗口：每窗8个Task中7次完整写回/独立观测成功，1次真实duplicate HTTP400/CF81058拒绝；Cancel零POST，SDK/normalGET/同key新进程与浏览器七字段一致，旧Task回看零重放。六个confirmed新ID已逐项Get/Delete清理、两固定名空，原`frt.cc.cd`及其它旧记录保持，四个Controller均TERM/wait退出。继任已独立核现有Task表示：存储/runner为`success`，HTTP mapper只转为`succeeded`，其它八字段不变；原SQL原值直接等式仍未通过，不能以该失败冒云端失败或改代码凑等式。唯一integrating `PM12-2192`负责产品终验/合并及唯一`W12-2194`收口，精确验收、Role/Git状态取原[#2194](https://github.com/wcyws/xui/issues/2194)、[#2192](https://github.com/wcyws/xui/issues/2192)和消息箱。双方封存输入、DB/key、运行原件和指定保全资源原址保留，不为换任重跑云段；API结果不证明DNS传播或Xray连通。

[#2127](https://github.com/wcyws/xui/issues/2127) 的正常证书自治已交付并接受，原[完整合同及独立亲验](workers/node-certificate-autonomy.md#pm-独立亲验与剩余边界)保留中心Save/同key重开、真实DNS-01/明确staging CA、原TLS显式Push、新叶正负连接、中心离线共享renew、Agent私有state重启和中心纯读回看的证据；等待中tick/expiry、当前限制及准确计数/source保全，失败恢复与HTTP九字段原Task边界保持。不冒生产公信或观察数周自然due；本题不重开其Role/任务或重验。精确PR/验收/Role/Git/资源终态取原#2127，[#1030](https://github.com/wcyws/xui/issues/1030)仅历史导航。

N09-F05 [#1369/#1370](workers/N09-F05.md) 安装材料与N09-F07 [#1373/#1374](workers/N09-F07.md) 的真实PEM/最近install读侧已交，RunAgent→snapshot/parser→Node详情已实际接F07；F06 [restart leaf](workers/N09-F06.md) 单独仍只证明其适配叶。旧仓储独有成果保全，不整栈合入或关闭未承接的#253 UpdateHostname。正常A/AAAA/proxy由#2192接续，F11正常预设由#2201本Task承接，F10 已有入站明确绑定由 #2204 承接；服务器与DNS授权各取当前用户要求及本题合同，不从旧任务恢复失效限制。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM12/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

[N09-F06 ReloadXrayAfterRenew](workers/N09-F06.md) 提供已交付的 restart 适配 leaf，不表示签发、续签与限制重施加整链完成。

## 证书私钥边界

业务证书私钥由Node本地生成；Controller保存并下发证书策略，由Node签发、安装和续签。Controller HTTPS仍消费显式PEM文件，REALITY密钥中心生成属于另一配置功能，不能混同。
