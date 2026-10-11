# 已有配置目标的显式整份模板替换 #1997

## 结果、来源与唯一执行链

正常 `/templates` 在用户最终确认后，用完整已保存 node 模板整体替换已有配置且全部 Binding 为空的 target Draft。保留目标旧 applied 指针及不可变 revision；中心保存不改变运行。原未配置目标入口继续适用。任务 [#1997](https://github.com/wcyws/xui/issues/1997)，tracking [#1403 本周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6103675166)；唯一 integrating `PM15-1997` 直属稳定 `SUPERVISOR`，PM 独立管理 Worker、产品亲验/合并与子链收口，无辅助 agent/新 Reviewer/阶段审批。

原授权四件为 `/work/xui/.local/supervisor-template-replace-20261011/assignment.md`、`intake.json`、`path-audit.json`、`cycle-publication.md`；三行原源/MD快照只核对，不替代 current。PM assigned `/work/xui/.worktrees/pm15-node-template-replace`，唯一 branch `codex/pm15-node-template-replace`，原基线 `f635057c5477d2290314805be421714d9df34f41`。PM 自有 capi 环境/认证，实际非空 thread/turn、Sol/max、never/full 与完整持久分页已核；原件在本人 `.local/node-templates/replace-intake/`，不回显认证秘密。

PM 先提交推送本冻结及必要 current，然后仅创建正式 detached `WORKER-PM15-1997`，assigned `/work/xui/.worktrees/worker-pm15-node-template-replace-1997`，从实际冻结 commit 起步，不新建分支。选 `gpt-6.1-sol/xhigh`、never/full：同事务分支有界，但页面确认失效与完整四组/写后 SQL/原消费者证明须一起完成。唯一原 create request/result 保留在 PM 本题 local；unknown 只核原 ID，不重建。Worker 本人实读原来源、实际取版及适用 Reference/provider/consumer，不能借用 PM 或历史 accepted 回执。

## HTTP 与 service 最小合同

只扩原 `POST /api/v1/templates/{id}/instantiate` 的 node arm，新增唯一 selector `replace_document:true`：

```json
{"type":"node","target_node_id":"existing-target","api_address":"127.0.0.1:20117","replace_document":true}
```

- `type/target_node_id/api_address` 原三个 required/non-null 非空 string，不 trim、不推断地址、不加地址语法规则；actual template type 必须 node。
- selector **省略**时原三字段请求逐项保持：target 无 Inbounds/Outbounds、Core 零值、RawPatch.Present=false 且 Value 为 omitted/nil/空白/null、LastAppliedRevision 空、全部 Binding 集合空；不是 version1 判断，不限制无关 A/B/history/资源。保留原业务分支/guard，不删除兼容或 fallback。
- selector **出现**时只接受 JSON boolean `true`；false/null 为 400 INVALID_ARGUMENT，string/number/object/array 为原 400 API_BAD_JSON。node 中其他 unknown/mixed 字段仍拒绝；outbound/inbound 不接受该 selector，包括 null，原两 arm wire/错误/结果保持。Go 输入只需一个明确 bool；HTTP presence/null 检查在现 decoder，不能因 Go bool 零值放行显式 false/null。
- 新分支允许 target 任意可解码的现 Document/旧 applied，但全部 `ListBindingsByNodeTx` 返回集合必须空。任一 disabled/空 InboundIDs/悬空 Binding 亦真实 409、零写；不筛 Enabled/ID、不清除/匹配/映射成员。缺保存 target 404，不初始化；GET Draft 的原独立初始化责任不扩进命令。
- 200 common data 仍恰四字段 `{type:"node",template_id,template_version,draft}`，返回 commit 后实际保存 target/当前模板版本，无新 ID/action/身份或策略结果。失败零 result、HTTP 无 data、原 domain/SQL/writer cause 与 request_id 保留；安全 message，不回显配置秘密，不自动 retry。

F04 原一次 caller-owned WithTx：原 current template → `readNodeSnapshot` → target.GetTx → 全 Binding 只读 → 完整独立 Document，仅 Core.APIAddress 覆写 → 原 `copyDraftTx`/C10-F02 四完整非 nil 组 → 一次 SaveTx/version+1/readback → commit 后原结果。Patch 原 GetTx 可再次读取同 tx，不算新事务。模板 active 仍两 P0 inbound/六非 Relay outbound，inactive VLESS 保值；四组/全部 ID/tag/顺序/default-dependency-dialer/typed opaque 大数/presence/ProfileRefs/UI/配置秘密完整保值，不逆编译、不解释 opaque、不补 Freedom/路由/旧目标片段。

只 target Document/draft_version/updated_at 改变。target NodeID/created_at/applied/revision、Node/credential/trust、源/template、独立 A/B/账本/水位、Task/snapshot/资源全部保持。不读复制源成员/身份/A/envelope；与 #1995 新 NodeClone 复制源存在 A 是不同命令。无第二 tx/DB/schema/迁移/历史备份表/CAS/cache/补偿删除/自动 SSH-Compile-Push/新增身份或策略语义。

## 正常页面确认与失效

node 模式明确两种动作：原未配置 target 实例化；新的整份替换。新动作先展示实际模板/target、读到的 target draft_version、替换 Inbounds/Outbounds/Core/RawPatch 四组，以及全 Binding 须空/保旧 applied 与运行/后续原入口动作的说明。读到的版本用于用户确认，**不新增 CAS 请求字段**，事务保存仍读取实际 current target。只有最终确认提交新 selector；确认前 Cancel 零写。POST 后 Cancel 仅本地失效，不称服务端事务撤销。

type/source/template/target/API/动作、Reload/Cancel/编辑、ApiClient 变化或卸载沿原 request token 使旧确认/结果及迟到 response 失效。失败保输入/code/request_id；成功显示真实 template/target 保存版本与原 Xray/Clients 链接，不自动导航或覆盖其他 local，不自动 Save/关联/Compile/Push。预览继续原安全白名单，不能 dump 完整 Document/秘密或虚构 singular protocol。

## 本人实读与已交边界

从 assigned README 唯一链读 USER_REQUIREMENTS/DELIVERY/PM_INDEX/PM15 current，取 PRODUCT 定义/P0/身份/保存应用/独立 A-B/非目标硬边界；ARCHITECTURE 总体/依赖/单生成及相关模板段；实际三行八字段与完整适用 catalog/API/直接调用边。原 [#1993](node-templates.md)只取完整 node 配置/旧未配置入口/原 PM 亲验边界，原 [#1995](node-clone.md)只取已交新 NodeClone/独立 A 边界；其 accepted/DB-key/normalbinary/稳定 manifest 按未变版本复用，不重验/唤醒或重复累计。

PM 已本人读 F04/instantiateNode/readNodeSnapshot/types、HTTP decoder、TemplatesPage/REST/types、Draft Patch/copyDraftTx/GetTx/SaveTx、Binding ListByNodeTx、相同 root/router、原 Xray Save/Clients Assign/CompileFrozen/BuildNodeIR。Worker 也必须本人读上述适用完整函数，记录实际文件/commit/hash/采用原因。

固定只读 Reference：remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的 `src/modules/nodes/nodes.service.ts` 完整 `updateNode`、`repositories/nodes.repository.ts` 的 findByUUID/update、`dtos/update-node.dto.ts`。采用明确配置选择与 Node 元数据/成员分离；不采 remove/add 成员、live profile 引用、trim 元数据、自动 startNode/cache/events 或分段写入。PM 已本人实读；Worker 再本人实读并记录真实版本。不改共享 Reference。

## 唯一写入范围与文档责任

Worker 最多 15 路径，普通技术组织自主择优；未用路径无需制造变更：

```text
internal/controller/templates/types.go
internal/controller/templates/doc.go
internal/controller/templates/instantiate.go
internal/controller/templates/instantiate_node.go
internal/controller/templates/instantiate_node_test.go
internal/controller/httpapi/templates/templates.go
internal/controller/httpapi/templates/templates_test.go
internal/controller/app/node_template_replace_integration_test.go
web/src/api/types.ts
web/src/api/templates.test.ts
web/src/pages/TemplatesPage.tsx
web/src/pages/TemplatesPage.test.tsx
tools/node-templates-proof/prepare.go
tools/node-templates-proof/run.mjs
docs/pm/PM15/workers/node-template-replace.md
```

PM 单写 12 current/catalog：PM15 README/PLAN/REFERENCE_NOTES，PM17 README，PM16 README/WEB，core STATUS/ARCHITECTURE/DELIVERY_STAGES，catalog API_COMMANDS/active_function_ownership.csv/FUNCTION_CONTRACTS.md。同唯一产品 PR。Worker 仅在本任务后方交实际版本/实读/命令/材料/结果/限制，不改冻结业务或 PM 验收结论。

只有 C08-F04/C02-F62/C29-F09 三行 input/output/responsibility/state_contract/debug_event/test/paths/active_worker_task 共 24 cells 可改；对应 MD 完整同文含 Paths/Worker task。全部 534 ID/owner/points、name/calls/callers/actor/edge 和其他 cells 保持。current 原位撤换旧本任活动指令/失效全缺口，保旧有效合同及唯一证据。STATUS `## 协作与保全` 原 bytes 不改。未列路径、业务删除、关键边界按 PM→Supervisor 原链说明精确位置/原因/影响，不能越权；无日常审批。

## 最小可运行输入与独立 oracle

复用 `tools/node-templates-proof/prepare.go` 与 `run.mjs`，增加 `replace-prepare`/`replace-proof` 及本题写后故障模式（可复用 snapshot/fail-off），保原运行模式；**本题不运行旧 proof 的完整 CRUD/历史矩阵**，不另建实验室。真实正常 Controller/SQLite/embeddedSPA，原正常 build，不改生产 polling。每 Role 在自己的 assigned `.local/node-templates/replace-1997-<role>/` 用全部新 literal/fresh DB/key/空 run-dir，禁止复用旧库/key 或预置替换结果。私有材料 0600/目录 0700；保正常二进制与原 DB/key，缓存不算证据。

下面是PM预定完整本题 caller input（原字节落本人local）；Worker另给全部新 ID/tag/name/port/API/认证/stat/路径/哨兵值，随交原 input 字节。Entry 的 edited/unsaved 字段只为原 Xray 独立控件验证；六 outbound 各只 ID/tag。fixture 组织可以沿原 Input/document helper 最小适配，不能额外生成业务默认。

```json
{
  "fixture_id":"pm15-r1997-literal",
  "source_id":"pm15-r1997-source",
  "target_v1_id":"pm15-r1997-target",
  "retry_target_id":"pm15-r1997-retry",
  "binding_target_id":"pm15-r1997-binding",
  "missing_target_id":"pm15-r1997-missing",
  "client_id":"pm15-r1997-client",
  "guard_client_id":"pm15-r1997-guard",
  "template_name":"pm15-r1997-full",
  "template_name_v2":"pm15-r1997-later",
  "listen":"127.0.0.37",
  "interface":"lo-r1997-pm",
  "certificate_file":"/fixture/pm15-r1997/tls.crt",
  "key_file":"/fixture/pm15-r1997/tls.key",
  "source_api_address":"127.0.0.37:22111",
  "target_v1_api_address":"127.0.0.37:22112",
  "retry_api_address":"127.0.0.37:22113",
  "vless_uuid":"bb8dd23f-8976-4bb5-9e26-13502e2581d7",
  "guard_vless_uuid":"b59e14a6-2f90-4466-9bfd-8d43ea78d157",
  "hy2_auth":"pm15-r1997-persisted-auth",
  "stat_identity":"pm15-r1997-stat",
  "vless":{"id":"pm15-r1997-vless","tag":"pm15-r1997-vless-tag","port":46117,"edited_tag":"pm15-r1997-vless-saved","edited_port":46118,"unsaved_port":46119},
  "hysteria2":{"id":"pm15-r1997-hy2","tag":"pm15-r1997-hy2-tag","port":46217,"edited_tag":"pm15-r1997-hy2-saved","edited_port":46218,"unsaved_port":46219},
  "outbounds":{
    "freedom":{"id":"pm15-r1997-freedom","tag":"pm15-r1997-freedom-tag"},
    "blackhole":{"id":"pm15-r1997-blackhole","tag":"pm15-r1997-blackhole-tag"},
    "socks":{"id":"pm15-r1997-socks","tag":"pm15-r1997-socks-tag"},
    "http":{"id":"pm15-r1997-http","tag":"pm15-r1997-http-tag"},
    "hysteria2":{"id":"pm15-r1997-hy2-out","tag":"pm15-r1997-hy2-out-tag"},
    "wireguard":{"id":"pm15-r1997-wg","tag":"pm15-r1997-wg-tag"}
  },
  "old":{
    "fixture_id":"pm15-r1997-old",
    "listen":"127.0.0.47",
    "interface":"lo-r1997-old",
    "certificate_file":"/fixture/pm15-r1997/old.crt",
    "key_file":"/fixture/pm15-r1997/old.key",
    "source_api_address":"127.0.0.47:22211",
    "hy2_auth":"pm15-r1997-old-transport-auth",
    "raw_patch":{"present":true,"value":{"log":{"loglevel":"error","old_witness":18446744073709551614}}},
    "vless":{"id":"pm15-r1997-old-vless","tag":"pm15-r1997-old-vless-tag","port":47117},
    "hysteria2":{"id":"pm15-r1997-old-hy2","tag":"pm15-r1997-old-hy2-tag","port":47217},
    "outbounds":{
      "freedom":{"id":"pm15-r1997-old-freedom","tag":"pm15-r1997-old-freedom-tag"},
      "blackhole":{"id":"pm15-r1997-old-blackhole","tag":"pm15-r1997-old-blackhole-tag"},
      "socks":{"id":"pm15-r1997-old-socks","tag":"pm15-r1997-old-socks-tag"},
      "http":{"id":"pm15-r1997-old-http","tag":"pm15-r1997-old-http-tag"},
      "hysteria2":{"id":"pm15-r1997-old-hy2-out","tag":"pm15-r1997-old-hy2-out-tag"},
      "wireguard":{"id":"pm15-r1997-old-wg","tag":"pm15-r1997-old-wg-tag"}
    }
  },
  "preservation":{
    "source_quota_bytes":201231311,
    "target_quota_bytes":974321119,
    "client_quota_bytes":864231117,
    "uplink_total":817,
    "downlink_total":1013,
    "observed_at":"2026-10-11T00:37:11Z",
    "task_progress":89
  }
}
```

完整 source Document 的 independent oracle 从输入与下面固定 carrier 规则构造，**不从 Instantiate/Compile 输出反推**；先核它与原已保存 source 一致，再冻结 template v1，随后原 source Save/显式 template Update 至 v2只取必要代表，已保存 target仍独立，不跑全CRUD：

| 组 | 完整值与独立预期 |
|---|---|
| Document/Core/Raw | 原 `xui-draft/v1`；Core xray/26.7.28/输入 source_api_address；RawPatch present=true，value=`{"log":{"loglevel":"warning","witness":18446744073709551615}}`。替换 expected 仅 Core.APIAddress=target_v1_api_address/retry_api_address；所有其它完整组 deep-equal。old target/retry 都用 old 参数的完整两入六出/Core，且明确 old.raw_patch，故四旧组均不同并确被整体替换。 |
| 两入站 | 原 document helper 完整 typed VLESS/raw/TLS decryption=none 与 Hysteria2/hysteria v2/TLS h3；ID/tag/Port=对应 Entry，Listen/Interface/证书路径=输入，default=Freedom.ID；VLESS dialer=Freedom.Tag；UI witness=fixture_id，TCPFastOpen=false/XMUX HKeepAlivePeriod=0。HY2 transport Auth=fixture_id+`-transport-secret`，masquerade file `/fixture/`+fixture_id/rewrite_host=false/status_code=0 保 presence，用户认证仍由随后已有 GlobalClient 提供。 |
| 六出站 | 输入顺序 freedom/blackhole/socks/http/hysteria2/wireguard，ID/tag各原值；完整原 `outboundCarrier` 的全部 active/inactive arm 保留。Freedom UseIPv4；Blackhole none；SOCKS/HTTP endpoint=Listen:VLESS.Port、username=fixture_id+`-username`、password=hy2_auth，SOCKS dialer Freedom.Tag，HTTP dependency Freedom.ID；HY2 endpoint=Listen:Hysteria2.Port、transport Auth=hy2_auth/TLS SNI fixture.test；WG 原 A* base64公私 fixture、10.0.0.2/32、127.0.0.1:51820、PreShared=hy2_auth/reserved[0,2,1]。 |
| opaque/inactive | 原 ProtocolConfig `{"max":18446744073709551615,"zero":0,"null":null,"order":[2,1]}`、UI witness；inactive VLESS service_uuid=fixture_id+`-inactive`、XHTTP sc_max_buffered_posts=9223372036854775807/no_sse_header=false指针，原 helper 的剩余零值/presence均逐完整组比较，不用普通 JS JSON 截大数。 |
| 独立状态 | target/retry在替换前保存完整 old Document，经原 CompileFrozen/CreateRevision/SetAppliedRevision 建真实旧 revision及非空指针（只造历史fixture，不冒称Push运行）；二者无Binding。source有真实已有Client两P0 Binding；另target有guard disabled/[] Binding。源A与target A显式不同：source outbound_only，target sum_in_out（原provider支持值，不新增mode）；已有Client B enabled/quota及真实贡献/水位非零，target snapshot非零，Task历史progress非零，现credential/trust保持。全15表与完整sqlite_master table/index/trigger/schema入基线，不排除snapshot或空表。 |
| 后续消费者 | 原Xray两P0代表basic控件独立Submit/Save，expected只更该Entry的edited_tag/edited_port；Clients明确关联已有client_id到两P0 ID/enabled=true；重开同DB/key新Controller/browser原Compile，真实VLESS UUID/HY2Auth/stat来自已保存GlobalClient，default规则/拨号tag、六出口/Core/API/raw/opaque与独立expected相符。再做一处未Save本地unsaved_port，Compile仍读取saved。applied指针及旧Frozen不变，不称新Draft已运行。 |

Worker 随交最小完整原件：原 input/独立 expected oracle；全15表/schema每阶段 before/after；真实 HTTP method/path/body/status/envelope/request_id；原 UI/原 Compile JSON/maps/Trace；真实写后 SQL cause/rollback及 retry；命令 cwd/env路径/exit_code、正常Controller启动/两轮browser/退出PID与原polling日志；取版实读 manifest。资源清单只列必要源/hash/bytes，精确 source→stable 不含checkout/Gitadmin/cache。

## 必须本人执行的验证与停止范围

1. 新模板正常保存 source，target旧不同四组/非空applied/真实旧revision/零Binding与全部独立哨兵可见。选新动作后先 Cancel，确认前全15表/schema零写；最终确认一次新POST，完整template保值仅API覆写、一次version+1、只target三列改，原全部保全不变。
2. 原三字段node请求对配置target仍409；新请求对任一Binding409，disabled/[]为必要代表；missing target404零初始化。后续原Clients关联后再替换409零写。不穷举全部错误组合。
3. 原Xray独立编辑Save、Clients已有身份两P0关联、同DB/key新Controller/browser原Compile按上述独立oracle真实消费。必要source Save/template显式v2更新不追随旧target，local未保存不进template/Compile。
4. retry target原完整旧状态上加 **AFTER UPDATE ON node_drafts** 故障（或真实SaveTx写后后段SQL故障）；证明已进入目标写后、完整旧目标及全部15表/schema精确rollback。HTTP500/no data/request_id、安全message，Go `errors.Is/As` 原postwrite cause保持，一次WithTx/SaveTx；移除故障后用户明确retry成功，不靠预检查/自动重试。schema对比以fault-on基线，fail-off只移除该本题trigger。
5. 相关 Go 三包 `./internal/controller/templates ./internal/controller/httpapi/templates ./internal/controller/app` 完整运行；扩现REST/page与TypeScript/正常build即可。原旧测试自然回归，不运行旧proof全矩阵。不扩全仓/lint/coverage/Core运行/网络/Push专项。Profile resolver缺provider、renderer方向、HY2Auth首尾空白拒绝保持。

随交精确可运行命令（以下路径各Role换自己的本题绝对路径/新端口；功能模式在本两文件实现）：

```sh
node tools/node-templates-proof/run.mjs deps --deps "$REPLACE_HOME/deps"
/usr/local/go/bin/go test ./internal/controller/templates ./internal/controller/httpapi/templates ./internal/controller/app
node tools/node-templates-proof/run.mjs test --deps "$REPLACE_HOME/deps"
node tools/node-templates-proof/run.mjs build --deps "$REPLACE_HOME/deps"
node tools/node-templates-proof/run.mjs replace-proof --deps "$REPLACE_HOME/deps" --input "$REPLACE_HOME/input.json" --run-dir "$REPLACE_HOME/run" --db "$REPLACE_HOME/controller.db" --key "$REPLACE_HOME/secret.key" --port 24117 --binary "$PWD/web/xpanel-controller" --chrome /usr/bin/google-chrome
```

`REPLACE_HOME` 是任务专用变量，不能复用 HOME/CODEX_HOME；实际命令必须显式私有 GOTMPDIR/GOCACHE/GOMODCACHE/npm cache，不修改全局认证/依赖。现runner共享于本Role的工具缓存可移入本题子目录，旧模式保持。原生产polling仍启动，fixture无效private-key在SSH_AUTH处失败，完整snapshot保全；**该fixture失败不保证生产polling不能独立写**。文件/地址/Interface不运行Core，Compile不是部署证明。

## 当前安排与收口

冻结尚待唯一Worker启动与实现，尚无本题PASS/验收。PM在自身assigned完整读fixed diff/provider-consumer/runner输入-oracle，再用自己全部新literal/fresh DB-key亲跑同样必要关键路径；Worker PASS不能代替PM亲验。能力checkpoint后继续同PR正文/catalog/产品合并/Issue关闭/子链资源收口，不等批准。

只有完整产品亲验、全部12current/catalog与本任务同PR、唯一PR合并/Issue闭合、Worker自然final/completed/error=null/accepted/精确archive、必要source→stable bytes/hash、干净树/Git/临时资源闭合后PM才向Supervisor delivered，随后立即自然final。自己的clean assigned/唯一已合branch/原DB-key及必要证据留Supervisor，不备份checkout/Gitadmin/cache。原1995 worker94/37604613、pm124/38497879、1993原映射与DB-key/normalbinary、1990/1988final202/1986保持，不重复累计。1498/c002/PM17/old-stack/native/managed/role-probe/shared.local与十保全heads保持；两历史accepted未确认不reconcile/重发，paused不调查唤醒。

本题同事务/DTO/页面确认无划算独立Zcode旁包，不等292、不逐Function派工、不交Worker管理Zcode；PM正常规划/收口核新价值即可。有Binding覆盖/合并、完整内部VLESS/Relay/defaultFreedom与其他独立能力留下一周期。无独立工作自然结束等现事件，checkpoint不当审批。

## Worker实际交付

待唯一Worker补本人真实取版/实读、实现commit、完整新input/oracle/实际命令/结果/限制与必要原件清单。

## PM独立亲验与产品/子链收口

待本人亲验和实际完成后补结论/证据；冻结不当已验或delivered。
