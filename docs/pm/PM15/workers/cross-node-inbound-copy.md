# 已保存两P0入站跨节点 Copy — #1962

[PM15 current](../README.md) · [产品 Issue #1962](https://github.com/wcyws/xui/issues/1962)

## 冻结合同 v1（2026-10-09）

唯一 integrating PM15-1962，直属 SUPERVISOR。实施授权为 `/work/xui/.local/supervisor-cross-node-copy-20261009/pm-assignment.md`；同目录 `review/report.md` 全文是判断来源，`reviewer-acceptance.md` 是接受判断，二者不能代替实施授权。Reviewer1961已accepted/归档，不恢复。PM与Worker均完整读原指派/报告/验收及pm-path-audit.json，当前本合同冻结普通wire/技术细节。

一个已保存 VLESS/Hysteria2 入站，复制完整typed配置及源全部成员引用到单一另Node，同一中心事务保存新Draft及独立Binding；正常嵌入SPA重读、同DB/key新Controller/browser重开、原Compile消费真实身份和明确目标路由。无自动Save local/Push、文件部署、身份/凭据/账本克隆或Profile假provider。旧同节点local Copy保持。没有获准未完成债。

PM cwd `/work/xui/.worktrees/pm15-cross-node-inbound-copy-1962`，唯一branch `codex/pm15-cross-node-inbound-copy-1962`，原基线 `e19aad08cec9bb60f9cd93c27487e052a3eee131`。唯一Worker `WORKER-PM15-1962` 直属 `PM15-1962`，分配 `/work/xui/.worktrees/worker-pm15-cross-node-inbound-copy-1962`，detached于本合同冻结提交；连续小步提交交PM集成，不建第二分支/Issue/PR。初始及最近配置选 `gpt-6-astra/medium`、never/full：跨六领域同库事务、身份确认与生产Web消费是本结果的共同难点。无辅助agent。真实thread/turn/HEAD/配置由创建回执记录。

启动沿 docs/README→USER_REQUIREMENTS/DELIVERY→本文件。PRODUCT完整适用章节：产品定义/Controller运行/P0/高级配置与身份/中心保存应用/两层流量及清零/Core扩展/内部Relay/非目标/不可违反边界。ARCHITECTURE总体/单一生成链/依赖方向；相关catalog完整合同与API，原provider必须读取：PM04 `client-binding-workspace.md`冻结合同、`c01-f16-client-binding-upsert.md`、`c01-f18-list-bindings-by-node.md`、`c01-f12-f18-tx-read.md`；PM17 `c01-f21-persistent-draft.md`持久/序列化合同、`c01-f22-save-draft.md`、`c10-f02-patch-draft.md`、`c10-f06-frozen-compilation.md`冻结合同及current Profile缺项。历史流水不重验。Reference本人实读范围见下方链接，Worker须自行实读并记录。

## Wire与Go入口

`POST /api/v1/nodes/{id}/inbounds/{inbound_id}/copy`，path只决定已保存源Node/Inbound；新附属HTTP不是C02-F16 NodeClone。JSON对象精确五个必填非null字段：

```json
{"target_node_id":"target","tag":"copied-vless","port":15443,"default_outbound_id":"target-out","binding_defaults":{"client-new":false}}
```

`binding_defaults`为clientID→boolean对象（可显式{}），只包含源派生成员中目标尚无Binding的每个Client，不能漏项、给已有Binding传值或传任意其他Client；false是真实选择，值null拒绝。其余字段类型string/string/integer/string。源/目标非空且不同，tag非空，port 1..65535；default_outbound_id允许显式空字符串表示“不建立该映射”，非空必须是目标已保存Outbound ID。不得trim/随机补值/字段别名。unknown字段（含null）、缺失/null、非法目标/值拒绝；strict仅限本新入口，原decoder/接口保持。

200 common envelope的data精确 `{draft: drafts.Draft, inbound_id: string, bindings: BindingDTO[]}`；draft为目标实际持久readback，bindings为本次写入的派生成员真实readback，六字段 `node_id/client_id/inbound_ids/enabled/created_at/updated_at`。无GlobalClient凭据或B载体；空成员返回[]。JSON/type错沿API_BAD_JSON400，完整性/范围/多余defaults用CodeInvalid→INVALID_ARGUMENT400；tag或非零port目标冲突CodeConflict→CONFLICT409；缺源/目标已保存Draft/源入站为not_found404；不支持源协议为invalid400；依赖unavailable503；真实provider错误保留code/cause并沿common分类，外层事务失败用 `templates.copy_inbound_failed`，错误零结果/无假200。诊断只含opaque IDs/阶段，不带配置或秘密。HTTP request_id由common原链提供。

```go
// PM15 templates
func NewInboundCopier(tx TxRunner, drafts DraftRepository, clients ClientRepository) *InboundCopier
func (s *InboundCopier) CopyInbound(ctx context.Context, sourceNodeID, inboundID, targetNodeID string, input CopyInput) (CopyResult, error)
// CopyInput: Tag string, Port int, DefaultOutboundID string, BindingDefaults map[string]bool
// CopyResult: Draft drafts.Draft, InboundID string, Bindings []clients.NodeClientBinding
func CopyClientSet(ctx context.Context, assigner ClientAssigner, clientIDs []string, targetNodeID, inboundID string, existing []clients.NodeClientBinding, bindingDefaults map[string]bool) ([]clients.NodeClientBinding, error)
// ClientAssigner只含现AssignClientToNode；传入同tx绑定的原service。
// PM05 inbound，纯值，无controller import
func CreateInbound(nodeID string, input CreateInput) (InboundConfig, error)
// CreateInput: Source InboundConfig, ID string, Tag string, Port int, DefaultOutboundID string
// InboundConfig逐字段覆盖当前drafts.InboundConfig，复用ir/transport/security/advanced。
// PM17/PM04最小新增writer
func (r *Repository) SaveTx(ctx context.Context, tx *sql.Tx, input drafts.Draft) (drafts.Draft, error)
func (r *Repository) UpsertBindingTx(ctx context.Context, tx *sql.Tx, input clients.NodeClientBinding) (clients.NodeClientBinding, error)
```

Go seam的接口放26路径内；TxRunner用现WithTx签名，DraftRepository只需GetTx/SaveTx，ClientRepository只需ListBindingsByNodeTx/UpsertBindingTx。PM15适配pure carrier到唯一持久Draft类型，不移动原schema、不建第二配置真相。F01纯值深复制所有可变typed值，只覆写ID/tag/port/default outbound；仅F01允许空Tag时从明确ID生成稳定tag，HTTP不接受空Tag。PM15两向适配完整覆盖字段，保持ProtocolConfig/RawMessage数字文本、ProfileRefs、TrafficPolicyRef、UI metadata、Listen及所有transport/security/advanced值。

## 同事务与身份边界

一次现WithTx：源和目标GetTx纯读已保存行→两Node ListBindingsByNodeTx全部成员→检查/分配→F01独立配置→F02 PatchDraft完整Inbounds列表→F08 CopyClientSet→原F04→UpsertBindingTx→commit成功才返回。F02的窄adapter GetOrCreate实际委派GetTx（缺行不创建），Save委派SaveTx；F04 adapter只委派UpsertBindingTx。adapter无SQL/第二事务/失败fallback。F02/F04原签名、完整替换责任不改。

源成员取InboundIDs包含源ID的全部Binding，含disabled，不从compiled有效用户推导。目标已有Binding保原InboundIDs顺序/重复/旧引用及Enabled/CreatedAt，只追加新ID一次；新Binding仅新ID，Enabled取显式default。相同GlobalClient/UUID/HY2Auth/stat/B复用，源Binding不写。目标新ID沿首空闲`inbound-N`，占用集合为目标Document全部ID与目标全部Binding引用，不能激活dangling。目标既有入站tag或非零port冲突整次零写；目标outbound不按源同名猜等价。

SaveTx/UpsertBindingTx消费传入tx，不Begin/Commit/Rollback或访问独立db；原编码、存在检查、时间/readback/error保持。原standalone Save/Upsert的输入校验顺序、依赖/事务/错误及callback检查全部保持；允许提取共用写体，不授权删业务、兼容或fallback。新Copy任何后段Binding失败，已写Draft和先写Binding全部回滚。

只追加目标Inbounds，F02使Version+1，F22只写Document/version/updated_at；原CreatedAt/LastAppliedRevision/Core/API/Outbounds/RawPatch三态数字文本、各Node/身份/A-B历史/Task/revision不变。原GET可能初始化未配置空态，准备与Copy证明分列。Copy不初始化源/目标，不补Core/API，不调用Compile或Push。

ProfileRefs保原，不清空展开或复制Profile；原Compile缺provider真实失败。listen、证书path、interface、masquerade、REALITY target等只是目标环境待确认配置；不自动搬文件/生成key/SSH检查。提示不显示私钥/凭据，不能因完整配置复制而泄漏秘密。完整typed复制不等于DB字节或全部Core网络合法。

## Web操作

新C29-F05子组件 `CrossNodeInboundCopyEditor` 从真实源已保存Draft/成员视图选择两P0，目标用真实Node列表排除源，目标候选出站和已有Binding用原getDraft。按钮“Copy saved inbound to another node”，提交“Copy and save to target”。页面说明未保存local不参与，不自动Save或丢弃当前编辑；新命令不调用原acceptView重写源texts，也不自动导航离开。成功显示目标中心Draft/Binding已保存且本操作未Push，并提供目标页面链接供明确重读/编辑/Compile；新目标页面取得真实值，不展示源旧Compile缓存。

确认列出全部派生成员ID、源Enabled、目标已有Enabled或新Binding显式Enabled/Disabled选择，解释目标node级Enabled决定投影。新选择起始未选；existing状态只读，不能用defaults覆盖。出站选择起始未选，用户明确选真实ID或“No explicit mapping”。tag/port显式可改；局部环境配置需确认且敏感内容隐藏，不使用完整JSON/对象dump作为确认摘要。

失败保目标/参数/新Binding选择，显示原code/request_id；不自动重试/Push。源Node/API/保存视图或目标改变、取消、pending及迟到回包按原页面机制隔离，成功不谎称节点已应用。REST方法 `copyInbound(sourceNodeID,inboundID,input)` 输入包含wire五字段；unavailable/mock诚实适配不假持久成功，沿lossless JSON现请求/响应解析避免typed大数损失。

## 精确路径

Worker仅以下26产品/测试路径：
- `internal/controller/templates/copy_inbound.go`
- `internal/controller/templates/copy_clients.go`
- `internal/controller/httpapi/templates/copy_inbound.go`
- `internal/controller/httpapi/templates/copy_inbound_test.go`
- `internal/xraymodel/inbound/create.go`
- `internal/xraymodel/inbound/create_test.go`
- `internal/controller/store/drafts/save.go`
- `internal/controller/store/drafts/save_test.go`
- `internal/controller/store/clients/binding.go`
- `internal/controller/store/clients/binding_test.go`
- `internal/controller/app/controller.go`
- `internal/controller/app/controller_test.go`
- `internal/controller/httpapi/router.go`
- `internal/controller/httpapi/router_test.go`
- `internal/controller/app/inbound_copy_integration_test.go`
- `web/src/features/xray/CrossNodeInboundCopyEditor.tsx`
- `web/src/pages/XrayPage.tsx`
- `web/src/api/ApiClient.ts`
- `web/src/api/types.ts`
- `web/src/api/restApiClient.ts`
- `web/src/api/unavailableApiClient.ts`
- `web/src/api/mockApiClient.ts`
- `web/src/api/index.ts`
- `web/tests/restApiClient.contract.test.mjs`
- `web/tests/XrayPage.component.test.mjs`
- `web/tests/CrossNodeInboundCopyEditor.component.test.mjs`

Worker另可在本文件末“Worker实施证据”追加实际Reference/实现/验证材料入口，不改冻结正文。PM单写README/PLAN/REFERENCE_NOTES及原指派20文档（含STATUS）和14catalog行/五业务边。`.local/cross-node-inbound-copy/`仅本人树必要runner/source/输入/expected/assertions/实际输出；不提交生成产物。其余路径只读，尤其patch.go/assign_client.go/types.go/ClientsPage/同节点helpers/compiler/migrations/dependencies/styles。确需额外路径先给精确反证，经PM→Supervisor原位授权。

## Worker可运行材料与PM亲验

Worker交一个可重复运行的最小入口及明确前提：正常`web/build-production.sh`嵌入SPA/标准Controller配置与持久SecretCodec key/生产migration新SQLite；公开API准备已保存源/目标与真实Client/Binding，准备阶段必要Node/A-B历史SQL仅明示fixture，不冒产品入口。runner参数支持PM本树新run-root、端口和当前binary，不依赖Worker旧结果或旧包。所有executed source、实际输入、独立literal expected/assertions和输出都列路径，不能只交PASS文本或测试名。独立expected不能从被测结果反推。

首RED为production BuildController/Router缺本Copy入口；GREEN为公开Copy持久结果。最小代表成员同时含源disabled、目标existing enabled/disabled、new true/false，existing数组重复/旧引用保持、新ID避dangling。两P0代表typed非默认/最大数字/有序配置，明确目标outbound，源完整独立。仅测本次deep copy与集成，不重跑旧完整字段/协议/Core矩阵。

PM独立读完整diff及provider/consumer、脚本source/输入/expected，亲跑必要Go（store drafts/clients、templates HTTP、app/router受影响及公开集成）、REST/本题组件与XrayPage受影响测试、typecheck及production build。PM本人正常production浏览器实际完成VLESS/HY2两个Copy目标→目标重读→关闭Controller/browser后同DB-key新进程/newbrowser实际代表控件与Binding回读→原Compile完整JSON、UUID/HY2Auth/CoreEmail-stat maps/trace及目标路由断言；disabled不投影。不用HTTP模拟替代生产链。

一次目标tag/port冲突零Copy写且页面保输入；一次真实SQLite触发器/约束令Draft已写后后段Binding写失败，证明全事务回滚（含此前Binding），页面真实common失败保输入。全schema/表前后值比较，只允许本次目标Draft三列/version+1及本次Binding变动；源/Client/其他Node/A-B非零历史/Task/revision/applied保持。GET初始化、fixture、HTTP模拟、pure/保存、typed规范化/renderer限制分列。

验证充分即PM更新必要current/catalog同唯一PR，合并/关闭Issue与必要tracking，Worker自然final后close/fresh精确archive-readback，正常Git/必要资源收口；必要材料一次稳定引用，不复制旧包/全树/Gitadmin历史。全部PM-owned尾项完成才向Supervisor delivered并立即自然final，PM原干净树/branch留Supervisor。普通status静默，scope-frozen与真实集成checkpoint不是审批。

Reference：[PM实读与取舍](../REFERENCE_NOTES.md)。Worker按其中相同固定适用文件自己实读，实际commit/文件/采用拒绝写在本节末；shared只读，不复制旧证据冒本人实读。通信唯一 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`，Python `/work/xui/.local/role-mailbox/venv/bin/python`；按WORKFLOW动作章节，无直读DB/治理重演。普通技术自主，关键业务/未授权删除/范围冲突沿Worker→PM→Supervisor。

## Worker实施证据

尚未创建；冻结提交后由PM创建唯一正式Worker，启动回执与实际结果在此追加。
