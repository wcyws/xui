# 六非Relay已保存出站跨节点完整复制 — #1965

[PM15 current](../README.md) · [产品 Issue #1965](https://github.com/wcyws/xui/issues/1965)

本文为 #1965 六类历史冻结与原验收；其环境、停令、旧模型及写路径不继承。当前普通 VLESS 四 matching 与三独立引用扩展只见 [#2117 完整合同](cross-node-vless-outbound-copy.md)。未变保存/carrier/页面行为复用，本文六类排除语句均属原历史范围。

## 冻结合同 v1（2026-10-09）

唯一 integrating `PM15-1965`，直属 `SUPERVISOR`。实际实施授权为只读 `/work/xui/.local/supervisor-cross-node-outbound-copy-20261009/pm-assignment.md`，同包原 `review/report.md` 第3–7节及 `facts.json` 是完整判断/路径/最小证明来源，`reviewer-acceptance.md` 是接受判断。PM本人完整读这五项及 pm-gate-comparison.json/pm-path-audit.json，不冒用Reviewer阅读回执；本合同冻结普通接口/错误/UI细节。原Reviewer1964已accepted归档，不恢复。

可验收结果：Freedom、Blackhole、SOCKS5（wire `socks`）、HTTP、Hysteria2、WireGuard六类后端已保存出站，用户明确另一Node、新tag、源非空dependency/dialer各自的目标ID，完整typed深副本一次同库中心保存。目标原控件重读、独立编辑Save、同DB-key新Controller/browser重开、原Compile完整JSON/maps及显式目标入站路由消费闭合；源持久值和browser未保存local保持。无获准未完成债。VLESS实际源及Relay复制不在本题。

PM assigned `/work/xui/.worktrees/pm15-cross-node-outbound-copy-1965`，唯一实现branch `codex/pm15-cross-node-outbound-copy-1965`，产品基线 `d17f94d466eb5fdd10cc3b14f72380ca56f50e48`。本人真实thread `01a11dce-7b02-7550-a849-5cb9a7d54295` / 首非空turn `01a11dce-7bd3-79f1-928b-966d85655c13`，live gpt-6.1-sol/max、root HOME=/root/CODEX_HOME=/root/.codex、never/full、持久非ephemeral。首核证据 `.local/cross-node-outbound-copy/startup.json`；cwd默认config与实际turn override分列，模型以live值为准。

唯一正式 `WORKER-PM15-1965`，直属 `PM15-1965`，分配 `/work/xui/.worktrees/worker-pm15-cross-node-outbound-copy-1965`，detached于含本合同的冻结提交，连续小步提交交PM集成；不另建Issue/branch/PR。初始 gpt-6.1-sol/high、never/full：已有同库保存seam、typed模型和目标映射合同明确，默认档完成有界跨域集成。真实冻结提交、thread/turn/config/持久列表取PM材料中的 worker-create-request.json/worker-create-result.json/worker-visible.json 与Issue启动回执；冻结时尚未创建。无辅助agent。

启动沿 [docs/README](../../../README.md)→USER_REQUIREMENTS/DELIVERY→本完整任务。PRODUCT取产品定义/Controller运行/P0/高级配置身份/中心保存应用/两层A-B/内部Relay/非目标与不可违反边界；ARCHITECTURE取总体/单一生成链/依赖方向。PM15 README/PLAN/REFERENCE_NOTES；PM05出站当前合同，PM17 README及F21持久/SaveTx/F02/F06完整适用合同；PM16 README、WEB Typed Draft workspace/Production executable及[原完整消费合同](../../PM16/workers/draft-workspace-ui.md#完整消费行为)。Catalog本链C08-F07/C13-F01/C01-F02/F21/F22/C10-F02/C00-F04/C02-F01/C29-F04/F06完整适用字段，CSV/MD同文后读一次。已读未变复用，旧验收仅稳定入口，不重建旧矩阵。Worker不读/管理/等待Zcode。

## Wire与Go入口

```text
POST /api/v1/nodes/{id}/outbounds/{outbound_id}/copy
{target_node_id:string,tag:string,dependency_outbound_id:string,dialer_proxy_outbound_id:string}
200 common data: {draft: NodeDraft,outbound_id:string}
```

四字段精确required、非null string，JSON对象无aliases或unknown字段。Path是保存源Node/outbound ID，body是单目标；节点/源ID/目标ID/tag非空、源目标不同。引用空string只用于源该引用原本为空。全部原string保留，不trim、猜tag、自动后缀或省略沿用；strict只作用本新入口，原decoder/其他API不改。成功draft为真实目标持久readback，outbound_id为新稳定ID，不另返回身份/凭据载体。

```go
// PM05 outbound：完整纯值，字段/JSON tags与drafts.OutboundConfig逐项相同。
type OutboundConfig struct { /* embedded ir.OutboundConfig + Sockopt/XMUX/Mux + seven typed arms */ }
type CreateInput struct {
    Source OutboundConfig
    ID, Tag, DependencyOutboundID, DialerProxy string
}
func CreateOutbound(nodeID string, input CreateInput) (OutboundConfig, error)

// PM15 templates：复用copy_inbound.go中的TxRunner、DraftRepository、copyDraftTx。
type OutboundCopyInput struct { Tag, DependencyOutboundID, DialerProxyOutboundID string }
type OutboundCopyResult struct { Draft drafts.Draft; OutboundID string }
func NewOutboundCopier(tx TxRunner, drafts DraftRepository) *OutboundCopier
func (s *OutboundCopier) CopyOutbound(ctx context.Context, sourceNodeID, outboundID, targetNodeID string, input OutboundCopyInput) (OutboundCopyResult, error)
```

pure要求明确非空nodeID/ID/Tag和实际源六协议；不生成tag/认证或默认配置，不import controller、DB/SSH。协议builder输出Config/OutboundIR不是完整复制carrier。PM15用Go结构一致转换或等效完整字段转换，不能协议投影丢未激活arms；无新Draft schema或第二配置源。

HTTP定义单独 `OutboundCopier` interface、`OutboundCopyRequest/Response` 和 `NewOutboundCopyHandler`；不改旧入站Copy名字/签名。REST `ApiClient.copyOutbound(sourceNodeID,outboundID,input): Promise<Result<CopyOutboundResult>>`，精确 `CopyOutboundInput` 四wire字段、`CopyOutboundResult{draft,outbound_id}`，保持现lossless请求/响应解析。unavailable/mock新增方法沿现structured unavailable，不制造成功持久化fallback。

错误冻结：JSON语法/类型/尾随值沿common `API_BAD_JSON`400；required/null/unknown字段、同Node/空tag、源协议不支持、源空却给引用或源非空却留空、选中ID不唯一、dialer选中对象无tag或tag不唯一为 `CodeInvalid`→`INVALID_ARGUMENT`400；缺保存源/目标Draft、源outbound或选中映射对象为 `CodeNotFound`→`NOT_FOUND`404；新tag与保留集合冲突为 `CodeConflict`→`CONFLICT`409。依赖缺失沿unavailable503；实际provider错误保code/cause并按common映射，未知外层事务失败为 `templates.copy_outbound_failed`（HTTP500 INTERNAL_ERROR）。所有失败零结果，无Copy提交、假200/retry；日志只含opaque IDs/阶段，不回显配置/秘密。request_id沿原common。

## 完整值、目标引用与保留集合

Copy的source和target均在本次一次WithTx内GetTx读最新保存Draft；缺行不初始化。源Node+outbound ID必须唯一命中。页面之前GET初始化缺Draft是原独立提交，准备/读取与Copy保存/回滚分列，不声称Copy回滚此前GET。

1. 只覆写新ID、明确新tag、明确目标dependency和dialer；完整保留neutral、ProtocolConfig/RawMessage、UIOnlyFields、Sockopt/XMUX/Mux及Freedom/VLESS/HY2/WG/Socks/HTTP/Blackhole全部arms，包括未激活字段、指针、数组顺序、大整数和上游既有认证。输出与源所有可变typed值独立，不能普通JS JSON clone或空schema重建。实际source.protocol为VLESS时拒绝；未激活VLESS carrier只保值，不造UUID或Relay身份。
2. 源 `dependency_outbound_id` 非空，用户必须显式选目标唯一现存ID并持久该ID；源空则请求必须空、结果保持空。两Node字符串相同不证明同对象，UI不能据此预选。dependency只供graph校验/fingerprint，不表示转发或Relay，不复制依赖对象。
3. 源 `sockopt.dialerProxy` 非空，用户必须另行显式选目标唯一现存ID；事务内从该对象取非空唯一tag持久到副本。源空则请求/结果空。与dependency可选不同对象；不按猜测tag接受请求，不指向本次新对象，不借Copy新增或断开引用。现Compile不全面查dialer tag，不能用Compile成功冒称Core转发已验证。
4. 新ID沿首空闲 `outbound-N`（N从1），占用集合为目标全部outbound IDs、全部inbound.default_outbound_id、全部outbound.dependency_outbound_id的非空值，含旧dangling与所有协议。目标原对象、顺序和旧引用保持，不清理修复，不激活旧dangling ID。
5. 新tag精确大小写匹配目标全部outbound tags与所有typed inbound/outbound Sockopt.DialerProxy非空值，包括未激活/旧dangling引用；冲突409且零写。opaque ProtocolConfig/UI metadata、target raw_patch不解释或扫描重写，不将known typed保全扩大为opaque安全保证。
6. 既有target duplicate/graph cycle/其他missing/Profile/raw/Core错误不全面修理或预验证，仍由原Validate/Compile真实返回。本题只要求被选ID/tag唯一解析和上述保留集合。保存成功与编译/运行可用分开。

单事务链：正常BuildController同DB/transactor/DraftRepo→Services.OutboundCopier→router附属POST→GetTx源目标→检查/分配/映射→C13-F01→保目标旧列表并末尾追加一个值→原PatchService(copyDraftTx).PatchDraft只给完整Outbounds组→原GetTx/SaveTx→commit→common Result→REST→CrossNodeOutboundCopyEditor→原目标控件/Save/reopen/Compile。

F02负责Version+1，原SaveTx只写目标Document/version/UpdatedAt一次；目标Inbounds/Core/RawPatch/CreatedAt/applied、源保存值、其他Node/身份Binding/A-B/Task/revision保持。原standalone Patch/Save/旧入站Copy、TxRunner/copyDraftTx不修改，不Begin第二事务、不调用GetOrCreate初始化、Client/Binding writer或Compile/SSH；无schema/CAS/锁/retry/补偿。

## Freedom缺口及运行含义

只追加用户请求的一个副本，已有Freedom和所有原出站原值/Document顺序保持；目标缺Freedom也不补、不阻塞，不自动改任何入站路由。现Normalize按tag/ID排序，因此追加不会保证未显式路由时的隐式默认出口不变；界面准确说明，验收使用用户显式目标入站路由。

C13-F01本次只完成六类完整单值纯构造，集合重复tag/引用检查属于C08-F07 caller。历史“节点默认Freedom存在”集合意图尚未实现且不在本次交付，领域owner PM05（节点集合消费由相应caller owner接续）；本次不取消该意图、不假称C13/Template/Relay全量完成。VLESS/Relay planned caller仍未接。其他五类common Sockopt保存不代表新增renderer行为；仅HY2走现outbound streamSettings/Sockopt。WG Interface/Workers保留hint，不冒称pinned renderer运行配置。

## Web操作与提示

从 `view.draft` 保存源六类选择，不取browser local。按钮“Copy saved outbound to another node”；提交“Copy and save outbound to target”。标签 `Saved outbound copy source`、`Cross-node outbound copy target`、`Cross-node outbound copied tag`、`Target dependency outbound`、`Target dialer proxy outbound`。目标用真实Node列表排除源、原getDraft读保存候选；显示ID/tag/protocol，不显示秘密。两非空引用各自起始未选，source/target改变清相应选择，源为空只显示“Source has no reference; kept empty”。tag起始空，用户明确输入。

说明“Only saved source values participate. Unsaved local edits are kept. This command saves the target centrally; it does not Push.” 成功显示真实新ID、保存事实及原目标页面链接供用户显式重读/编辑/Compile；不自动导航、不调用acceptView覆盖source local、不自动Save/Compile/Push。失败保target/tag/两引用选择及原code/request_id。沿原client/view/Node/pending/取消隔离迟到响应，不引入状态框架。

确认明确复用源上游认证，秘密默认隐藏；白名单展示非敏感send_through、Sockopt.Interface、普通地址/端口、TLS serverName与certificateFile/keyFile、WG地址/endpoint/interface等实际保存环境值。带凭据URL/认证/key/headers与其他秘密不dump，只说明已配置/在原编辑器查看。准确提示源IP/接口/上游/文件必须适用于目标，文件/网络未探测或部署。并显示“Copy adds an outbound. Existing explicit routes are kept. Canonical sorting may change the implicit default outbound; choose a target inbound route explicitly.” 不承诺所有Core取值合法或网络效果。

## 精确路径和单写者

Worker产品/测试只下列21路径：

- `internal/controller/templates/copy_outbound.go`
- `internal/controller/httpapi/templates/copy_outbound.go`
- `internal/controller/httpapi/templates/copy_outbound_test.go`
- `internal/xraymodel/outbound/create.go`
- `internal/xraymodel/outbound/create_test.go`
- `internal/controller/app/controller.go`
- `internal/controller/app/controller_test.go`
- `internal/controller/app/outbound_copy_integration_test.go`
- `internal/controller/httpapi/router.go`
- `internal/controller/httpapi/router_test.go`
- `web/src/features/xray/CrossNodeOutboundCopyEditor.tsx`
- `web/src/pages/XrayPage.tsx`
- `web/src/api/ApiClient.ts`
- `web/src/api/types.ts`
- `web/src/api/restApiClient.ts`
- `web/src/api/unavailableApiClient.ts`
- `web/src/api/mockApiClient.ts`
- `web/src/api/index.ts`
- `web/tests/restApiClient.contract.test.mjs`
- `web/tests/XrayPage.component.test.mjs`
- `web/tests/CrossNodeOutboundCopyEditor.component.test.mjs`

Worker只在本文末“Worker实施证据”追加实际实现/Reference/commit/材料与限制，不改PM正文/current/catalog，不管理PR/tracking。本人assigned内 `.local/cross-node-outbound-copy/` 获准必要source/runner/输入/literal expected/实际输出及正常production隔离资源；正常ignored build/cache允许。shared本包及旧稳定资源/Reference只读。PM单写本合同正文和指派19条current/catalog，随唯一产品PR；精确名单取原授权/facts，不开放目录。永久owner/points/Function IDs/module map不改。

只读复用copy_inbound/copy_clients、draft DTO/Patch/preview/GetTx/SaveTx、已有Tx/provider、所有builder/IR/compiler/renderer和原typed表单helpers。无schema/migration/dependency/style/锁文件/业务/fallback删除权限；必要额外最小路径或授权冲突带真实反证给PM，PM沿Supervisor原位授权后再写。

## Worker材料与PM独立亲验

一个短可复跑包 `.local/cross-node-outbound-copy/source/README.md`：实际run.py/browser.mjs、公开fixture输入、独立literal expected、必要seed/snapshot薄adapter、脱敏before/after及真实HTTP/控件/Compile结果，固定product head、source hashes、正常build与SQLite/key重开命令。不得依赖旧进程/旧DB/秘密/PASS摘要；旧#1962材料仅稳定入口只读引用，不复制解包重打旧包或全树ignored/Gitadmin/历史。browser依赖用现可复用入口，确需本题独立小依赖仅ignored材料，不改产品package/lock。

```sh
/work/xui/.local/role-mailbox/venv/bin/python .local/cross-node-outbound-copy/source/run.py --repo "$PWD" --run-root "$PWD/.local/cross-node-outbound-copy/run/pm-01"
```

run-root新建，默认原web/build-production.sh正常嵌入SPA、原BuildController/现migrations、新SQLite及同持久SecretCodec key，两次正常新Controller/两新browser。公开prepared Node/Core/API/六合法source与原target/现存入站/原身份Binding/A-B保留值、polling隔离和文件路径前提；准备GET初始化与Copy写边界分列。必要实际输入在首次GREEN前确定，expected来自手写literal/spec，不调用新copy helper或事后由结果反算。

预先约定一source/一target六复制，至少HY2 source非空dependency/dialer，目标分别选不同ID/tag；代表上游认证、TLS有序列表/证书path、Sockopt/HE uint64最大值 `18446744073709551615`、WG peers顺序及敏感参数、neutral opaque/metadata和未激活typed arm保值。fixture自己选择合法原provider输入，无网络/Core运行。pure只证明代表nested可变值独立与四明确覆写，未激活carrier可保持原值，不重跑旧builder/原表单完整矩阵。

最小RED→GREEN从新公共Copy HTTP/真实BuildController seam留一条缺入口→保存可GET的行为，按[tdd skill](/etc/conf/codex/skills/tdd/SKILL.md)一次一个vertical slice；seam已由本指派明确授权，不再请求确认。测试不测private helper/call-count，HTTP组件模拟与正常production分列。保存失败用真实SQLite SaveTx写失败或最小仓库边界故障，公开service/HTTP证明零Copy提交及cause，不重演旧入站Binding失败。

PM独立先审完整fixed-head产品diff、root/provider/consumer、全部实际runner输入和literal断言，再本人亲跑：

1. 实际SPA从保存source六类各复制到target，源留未保存marker且全过程保持；目标GET六新ID/tag/完整typed值除四明确参数外吻合独立expected。六每次version+1，source/target旧对象及其他组/CreatedAt/applied/身份Binding/A-B/Task/revision保持。读每类代表原控件；原表单改一个副本再Save，source不变。敏感值不在确认摘要/公开日志暴露。
2. 关闭Controller/browser，以同SQLite/key正常新Controller/新browser回读六目标及代表实际inputValue，原Compile核完整literal JSON/maps及HY2的目标dialer tag。用户在原入站控件显式选副本ID再Save/Compile，业务routing outboundTag命中副本，其他路由不因Copy改变；不扩SSH/Push/Core/流量。
3. 小target变体含typed inbound.default_outbound_id/outbound.dependency_outbound_id悬空outbound-N：分配跳过、旧值保持，原Compile仍真实missing graph/ref失败，此变体不作成功Compile样本。旧inbound或outbound dialer dangling tag冲突409/页面保输入/零Copy写；选中映射缺失404同样无写和保参，无全坏输入/graph循环/网络矩阵。
4. 既有Freedom原值/顺序保持；无Freedom target复制一个非Freedom不补Freedom/重排/自动路由。pure独立与最小新SaveTx失败无提交成立。before/after只观察本次写边界，不重验账本/身份生成。

Focused Go `-run`仅新Copy/pure及受影响root/router、REST contract/新component/Page、typecheck和一次正常production build；充分即收口，代码未变仅补文档不重复产品验证。actual local词法/typed保存规范化/renderer省略与排序/运行含义分列，known typed与opaque保证分列。source/inputs/expected/results必要文件保一次稳定引用。

## 交付与通信

统一 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`，Python `/work/xui/.local/role-mailbox/venv/bin/python`；Worker本人/parent如上。首次核本人非空thread/turn/config/root/assigned detached-HEAD/allowlist/持久列表，以report status说明来源理解、已交边界和下一动作。通信按[WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)，首次真实集成checkpoint非审批，无阻塞继续。

Worker完整实现/可运行材料后delivered并立即自然final，不等accept、不自归档。PM独立验收/必要返修、19条current/9catalog行与仅三新edge及同文镜像、唯一产品PR合并、原Issue/必要tracking、唯一Worker自然final→close/fresh精确archive读回、正常Git/必要资源收口。全部PM-owned尾项完成才delivered并立即自然final；PM原干净树/branch留Supervisor。生命周期精确尾项落Issue/消息箱，不预写未来merge/archive、不只停PR Ready。

Zcode无独立机械冻结的真实结果：pure/ref映射/事务/root/Web共同闭合，不拆provider队列/fixture旁包、不等外部。原已交入站Copy/六协议/旧表单/accepted只读复用，不重验唤醒；1937/1943/1947–1950独立owner和指定保全保持，无工具migration/install/cron或独立治理职责。普通技术自主，真实产品/授权冲突沿Worker→PM→Supervisor。

Reference本人实读commit/文件/采用拒绝见[PM Reference](../REFERENCE_NOTES.md#六非relay跨节点出站复制-1965)及本树`.local/cross-node-outbound-copy/reference-read.json`；Worker须自行实读并记录，不能冒用上级已读。

## Worker实施证据

冻结时尚未创建；唯一正式Worker仅在此节末追加实际交付证据。

### WORKER-PM15-1965 实施交付（2026-10-09）

本人真实thread `01a11dd5-8fd9-73c2-a632-9b52ad704fa7` / 首非空turn `01a11dd5-90b2-7243-a3b2-10496c2b5a54`；从授权detached `cdbceef29b94d66c3be0d7a26ba4bb07719c4bf4`连续提交，无辅助agent/第二branch/Issue/PR。首次环境、持久列表、root与冻结理解取assigned `.local/cross-node-outbound-copy/startup.json`；首次实际公共集成checkpoint已通过原mailbox报告PM（message940），未当审批等待。

实施提交：`ff8a2a3fa0b0554e5c6d1658e79a0efa83a642bf`（pure完整typed深复制、同库单Tx/原Patch adapter/HTTP/root/router）；`73b600e2afff8812e86ed06adb61ed24fdc3aeaa`（REST及真实Web保存源consumer、严格wire/引用/SaveTx回滚/pure/UI定向测试）。完整产品测试head为后者。只新增/修改冻结允许的20个产品路径；本节为任务末追加，未修改PM正文、19current/catalog、永久owner、原provider/renderer/表单/已交业务。路径和source hash检查取本人 `.local/cross-node-outbound-copy/source/path-audit.json`；`git diff --check`通过。

公共normal BuildController/Copy HTTP最小RED404→GREEN200后可GET，pure完整七arm及可变树独立、actual VLESS拒绝、四required非null string/未知字段/语法类型尾随及cause/request_id、目标引用/known dangling与最小新SaveTx失败均通过；REST/newcomponent/Page和typecheck通过。旧六协议/原控件只作为稳定provider/consumer消费，没有重验旧全包、身份/账本或网络/Core矩阵。定向命令、实际日志、全部已提交test source入口取本人必要材料README。

唯一随交source入口：assigned `.local/cross-node-outbound-copy/source/README.md`，包含本人 `run.py`、`browser.mjs`、`snapshot.py`、固定公开input、首次GREEN前独立literal预期生成源及完整expected-copies/compiled；不是PASS摘要。PM可直接跨assigned读source，以`--repo "$PWD"`与新的`--run-root`亲跑；默认调用PM树原production build。Worker正常 `web/build-production.sh`嵌入SPA及正式binary在完整产品head成功；源码未变，final使用此binary。真实最终输出只在本人source下 `production-final/`；完整source/inputs/expected/driver SHA256和binary hash在该运行目录。未复用旧DB/进程/秘密或复制旧1962包；独立小Playwright驱动只在本ignored source，不改产品dependency/锁文件。

真实SPA从保存source依次复制Freedom/Blackhole/SOCKS5/HTTP/HY2/WG，源local未保存marker全过程保持；每副本完整typed对应独立expected，新ID `outbound-1..6`。HY2 dependency选`target-dep`而dialer另选`target-dial`，副本保存前者ID及后者`existing-dialer` tag，未激活VLESS carrier不激活/造身份。六次逐边界全schema/十四表快照只目标Document/version/UpdatedAt各+1；目标旧出站/顺序/Inbounds/Core/RawPatch/CreatedAt/applied、源/其他Node、原身份/重复Binding、非零A/B策略/历史/watermark、空Task/revision保持。随后通过原目标六控件代表inputValue读取，原HTTP副本address独立编辑Save一次，再原入站明确选择副本`outbound-5`另Save一次；source持久值完全不变。

同SQLite/key关闭后正常新Controller和新browser重开，六原控件、HY2 TLS ALPN顺序/重复、目标dialer与HE `18446744073709551615`真实inputValue保持。两次原Compile完整literal JSON/config、三maps/trace一致，显式入站routing消费`copy-hysteria2`，HY2输出目标dialer tag；重开/Compile全表零写。原renderer的canonical排序、TLS server-only证书省略、其他五类sockopt未输出、WG interface/workers保存hint均未扩展，不将保存/Compile称网络/Core运行有效。

小target变体保留旧default `outbound-1`/dependency `outbound-2` dangling，新ID跳到`outbound-3`，原Compile仍真实missing错误；typed dangling dialer tag409与chooser后目标映射缺失404，实际页面保输入/两选择/code/request_id且Copy边界全表零写。缺Freedom目标仅SOCKS+所求HTTP副本，不补Freedom/重排/自动路由。真实SQLite `node_drafts` SaveTx trigger500零结果/零提交，公开Go原cause `outbound_copy_save_failure`保持；只新保存边界，不重演旧Binding失败。fixture公开原Patch删除/恢复目标映射的两次独立准备写与Copy零写明确分列，未删产品业务。确认摘要隐藏既有auth/key并展示白名单环境值/默认出口提醒。

Reference本人实读并记录：3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` OutboundsTab/helpers/inbound-clone；Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` infra/conf/xray、transport/internet/dialer、proxyman/outbound、dispatcher。采用明确候选/追加/编辑/Save、tag lookup及隐式默认语义；拒绝JS clone、身份重置/默认值/自动重排路由/Push或探测，没有抄Reference实现。原commit/文件hash/采用拒绝取本人 `.local/cross-node-outbound-copy/reference-read.json`。

运行限制：所有auth/key是公开测试哨兵；正常polling以不可解析SSH key在网络前失败，第二启动实际日志`ssh: no key found`，无Node连接、Push/SSH执行/文件部署或Core网络验证。known typed保全不解释opaque，现集合默认Freedom意图/Relay/VLESS后继owner及原1937/1943/1947–1950/指定保全保持。Worker实施与可复跑材料完整交付，无本题未完成实现债；PM仍须独立fixed-head全diff/source/literal审查并本人亲跑，再完成唯一PR/合并/current/Issue/Worker自然close-fresh归档/Git资源收口。

## PM 独立验收与交付

本人完整审固定Worker final `b3a8cbeb95dce92fcd8661008e557da7896b32e3` 相对冻结 `cdbceef29b94d66c3be0d7a26ba4bb07719c4bf4` 的全部20产品路径及仅末追加任务证据，原TxRunner/GetTx/PatchService/copyDraftTx/SaveTx、pure嵌套cloner、REST lossless和保存view consumer均实读。无业务删除、额外路径/依赖/schema、第二最终JSON来源或强制修复旧配置。唯一Worker真实thread `01a11dd5-8fd9-73c2-a632-9b52ad704fa7`、首turn `01a11dd5-90b2-7243-a3b2-10496c2b5a54`，实际gpt-6.1-sol/high；delivered message941后自然completed/error=null、idle。固定产品已集成同一PM branch，不以Worker PASS替代本人验收。

本人逐项读取全部run/browser/snapshot/fixture作者source、六实际输入及完整typed与Compile config/json/三maps/trace literal；expected只用首次GREEN前的常量/spec，不用新helper/actual反算。PM assigned在上述相同head亲跑默认原 `web/build-production.sh` 正常嵌入SPA/Go binary、新SQLite/14 migrations，逐六真实网页Copy保source local marker，目标原六控件与HTTP副本独立Save，原入站明确选HY2副本另Save；关闭Controller/browser后用同DB/key两新实例回读控件并原Compile。完整typed/有序TLS和WG/opaque最大整数/未激活carrier、目标dialer tag及HE `18446744073709551615` inputValue成立；完整literal最终JSON/maps/trace一致，显式目标路由命中copy-hysteria2。六Copy逐次只目标Document/version/UpdatedAt+1，后两Save分列；源/目标旧对象及其他组/applied/身份重复Binding/非零A-B/Task/revision保持，重开/Compile全表零写。

本人亲验typed悬空default/dependency ID分配避让且旧Compile继续真实missing失败；typed悬空dialer tag409、选中映射后缺失404页面保参数及两选择、Copy全表零写；真实SQLite SaveTx trigger500零提交，公开service定向测试零结果/原cause保持。无Freedom目标仅追加请求HTTP、不补/重排/自动路由。公开Node/Core/API/auth/key/证书path准备与polling非法key前置失败明确，不扩大为Core/网络/文件部署/Push或旧表单完整矩阵；known typed/opaque、typed保存/renderer省略排序与运行含义分列，原五类Sockopt/WG hints和历史默认Freedom集合缺口保持。

本人 `go test -count=1 -v` 只新Copy/pure及受影响BuildController/BuildRouter，REST contract、新component、XrayPage公共component、typecheck与正常production build通过，`git diff --check`通过。无强制产品返修或本题实现债，随后只补获准current/catalog，不重复未变产品验证。19精确current路径、9行catalog同文镜像/适用path与task、仅3新edge及互相calls/caller已独立审计；永久owner/points/module map/其他行保持。当前能力六类单值子集与未实现的历史默认Freedom集合意图分别说明，不把VLESS/Relay/Template全量计为完成。

必要材料只保一个入口：[PM source/inputs/literal与实际结果说明](/work/xui/.worktrees/pm15-cross-node-outbound-copy-1965/.local/cross-node-outbound-copy/source/README.md)，实际结果为同父 `run/pm-01/`，source完整hash manifest、binary/head、真实HTTP/控件/Compile/全表快照均在该入口定位。只逐文件保留本题必要source/输入/expected/driver锁与首次RED；Worker旧运行DB/binary/ignored整树未复制，旧1962/稳定包仍原位只读。PM独立验收索引 `pm-acceptance.json` 与固定diff `pm-fixed-head-review.json`、current审计 `current-audit.json`同父。唯一产品PR、合并/原Issue/Worker close-fresh精确归档/Git及必要资源终态只在[#1965](https://github.com/wcyws/xui/issues/1965)和原消息箱记录；产品亲验不代替生命周期，PM全部尾项完成才delivered，原干净树branch留Supervisor。
