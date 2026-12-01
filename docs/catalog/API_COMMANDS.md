# 现行 HTTP / Node command 合同

本表是2026-09-12目标接口合同，不是已注册/已实现清单。现行ownership见active catalog；旧API表已由本表替代。已有Handler ID继续复用；补齐的简单adapter由既有C02-F01 router或N02-F03 registry接入领域service，不为路由数量新建Function ID。普通跨领域实现由相关PM协作，不要求逐条新增审批。

## HTTP

保存配置只写中心；Push才生效。Task返回接受状态，最终结果由GET/events读取；取消不保证撤销已执行操作，retry不自动重放unknown命令。CredentialView统一包含id/name/type/updated_at，绝不输出秘密。

[#2218 既有单节点 Binding 局部编辑](../pm/PM04/workers/node-client-binding-patch.md)已在唯一产品分支接通下表原 C02-F31 路径：`PATCH /api/v1/nodes/{node}/clients/{client}` 只接受单一 object 的可选 `inbound_ids:string[]`/`enabled:bool`，至少一项；遗漏保留，false/[]有效，null、未知、身份与全部Traffic字段拒绝，缺exact pair为404不创建。200原common envelope返回真实六字段Binding与UTC时间；400沿INVALID_ARGUMENT/API_BAD_JSON，404 NOT_FOUND，503 UNAVAILABLE，内部500 INTERNAL_ERROR且无data，原domain cause内部保留。正常Clients两局部Save各只提交一组，两个路径ID各自编码；回读沿现Draft GET，不新增GET或alias。原完整assign与精确unassign保持，Save不额外SSH/F12/Task/Compile/Push，正常后台与显式Push/节点应用分开。准确正常证明、限制和正式Review/唯一PR/PMmerge/W验收状态只取本Task。

| Method | Route | Handler/registry | Service | Owner |
|---|---|---|---|---|
| POST | `/api/v1/security/reality/short-id` | C15-F06 附属 NewRealityShortIDHandler（无新 Function ID） | GenerateRealityShortID | PM06；integrating writer only，永久PM00/PM16 owner不变 |
| POST | `/api/v1/warp/generate` | C13-F13附属WARP handler；C02-F01注册，无新ID | PrepareWARPParameters generate | PM05 provider / PM00 HTTP；integrating PM16 #2147 |
| POST | `/api/v1/warp/import` | C13-F13附属WARP handler；C02-F01注册，无新ID | PrepareWARPParameters import | PM05 provider / PM00 HTTP；integrating PM16 #2147 |
| GET | `/api/v1/nodes` | C02-F08 | C03-F05 | PM02 |
| POST | `/api/v1/nodes` | C02-F09 | C03-F01 | PM02 |
| GET | `/api/v1/nodes/{id}` | C02-F10：bodyless/no-store | C03-F04：同库Node及可空已保存完整观察，含可缺xray_online安全身份/时间段，零SSH/零写 | PM02；[#2011合同](../pm/PM09/workers/node-latest-details.md)，C29-F01 [Dashboard资源](../pm/PM16/workers/dashboard-node-resources.md)及[最近在线身份 #2075](../pm/PM09/workers/node-online-observation.md)同份GET消费 |
| GET | `/api/v1/nodes/{id}/traffic-history` | C02-F01附属PM09 handler | C28-F03 Node范围子入口→C01-F38 | PM09；[精确范围/DTO/错误顺序](#node-接收观察范围-get-2065)，正常Statistics真实续读 |
| GET | `/api/v1/nodes/{id}/resource-history` | C02-F01附属PM09 handler，bodyless/no-store | resource=system/xray/xray_online→C22-F06/F07→原C01-F38完整raw | PM09；[资源范围GET #2067/#2077](#资源与在线身份接收观察范围-get-20672077)，正常Statistics资源点图/精确详情/真续页 |
| GET | `/api/v1/nodes/{id}/scope-history` | C02-F01附属PM09 handler，bodyless/no-store | scope=client/inbound/outbound→C28-F03范围reader→原C01-F38完整raw | PM09；[三类scope范围GET #2069](#三类scope接收观察范围-get-2069)，正常Statistics历史ID发现/选择与精确行/真续页 |
| PATCH | `/api/v1/nodes/{id}` | C02-F11；C29-F02 #2001已有Node editor消费原handler | C03-F02；四字段presence、原persisted Node及pool/trust边界 | PM02；integrating PM16只接Web consumer |
| DELETE | `/api/v1/nodes/{id}` | C02-F12 | C03-F03 | PM02 |
| POST | `/api/v1/nodes/{id}/test-ssh` | C02-F13 | C03-F06 | PM02 |
| POST | `/api/v1/nodes/{id}/ssh-host-key/confirm` | PM02 NewConfirmHostKeyHandler (thin domain adapter, no new Function ID) | PM02 HostKeyConfirmer / PM03 uncached observer / PM02 same-repo CAS | PM02；integrating writer only，永久PM03 transport/PM00 composition ownership不变 |
| POST | `/api/v1/nodes/{id}/probe` | C02-F14 | C03-F07 | PM02 |
| POST | `/api/v1/nodes/{id}/bootstrap` | C02-F15 | C07-F09 | PM03 |
| POST | `/api/v1/nodes/{id}/outbounds/{outbound_id}/copy` | C08-F07 附属HTTP，无新Function ID | C08-F07；原四required string+optional download目标ID，普通四matching/原六完整typed、三引用、原同Tx Patch保存 | PM15；[完整合同](../pm/PM15/workers/cross-node-vless-outbound-copy.md) |
| POST | `/api/v1/nodes/{id}/clone` | C02-F16 | C08-F05 | PM15 |
| GET | `/api/v1/nodes/{id}/draft` | C02-F17 | C10-F01 | PM17；PM00 #1296 已接入真实 Controller/Services/BuildRouter |
| GET | `/api/v1/nodes/{id}/draft/export` | C02-F01 附属 NewDraftExportHandler；可选 format=json/yaml，成功原附件 bytes，失败 C02-F03 envelope | C27-F05：同库 WithTx→C01-F21.GetTx 完整已保存 typed Draft→原JSON或薄YAML | integrating PM14 #2243；[精确合同](../pm/PM14/workers/draft-yaml-export.md) |
| POST | `/api/v1/nodes/{id}/draft/import` | C02-F01 原 NewDraftImportHandler；exact path/no query（含ForceQuery），原File bytes/default JSON common.DecodeJSON；仅parsed application/yaml（成熟MIME参数）读单doc Node→原typed Draft，同原一次1MiB/EOF、转换后不二次限额。其它Content-Type保原JSON/API_BAD_JSON，不猜或重试格式；YAML读取拒绝安全400 INVALID_ARGUMENT/cause-before-provider | C27-F06原同库WithTx/GetTx→目标当前Version+1→C10-F03/SaveTx完整Document替换/读回；源metadata不选目标/覆盖身份或applied，missing不初始化，不merge/补默认/Compile-Push/改Binding-history；原common200完整六字段/no-store/request_id | integrating PM14 #2239/#2246；[原JSON合同](../pm/PM14/workers/draft-json-import.md)/[YAML完整合同与独立正常证明](../pm/PM14/workers/draft-yaml-import.md)，105 routes不变 |
| PATCH | `/api/v1/nodes/{id}/draft` | C02-F18 | C10-F02 | PM17 |
| POST | `/api/v1/nodes/{id}/draft/validate` | C02-F19 | C10-F05 | PM17；[#2294 普通 sing-box direct 合同](../pm/PM07/workers/sing-box-2271.md#普通-direct-域名解析地址族-2294) · [#2295 源 IP 绑定](../pm/PM07/workers/sing-box-2271.md#普通-direct-显式节点源-ip-2295) |
| POST | `/api/v1/nodes/{id}/draft/compile` | C02-F20 | C10-F06 | PM17；[#2294 普通 sing-box direct 合同](../pm/PM07/workers/sing-box-2271.md#普通-direct-域名解析地址族-2294) · [#2295 源 IP 绑定](../pm/PM07/workers/sing-box-2271.md#普通-direct-显式节点源-ip-2295) |
| GET | `/api/v1/nodes/{id}/draft/diff` | C02-F21：bodyless/common envelope | C10-F07：同次保存输入对原immutable中心applied；业务和final JSON结构化Diff | PM17；[精确合同](../pm/PM17/workers/draft-applied-diff.md) |
| POST | `/api/v1/nodes/{id}/push` | C02-F22 | C19-F04 | PM07；#1789 已接生产HTTP/Task/SSH及applied |
| GET | `/api/v1/nodes/{id}/revisions` | C02-F23：bodyless/common envelope，安全四字段 RevisionSummary[] | C10-F11：原 typed 历史纯读 | PM17；真实注册及[完整合同](../pm/PM17/workers/revision-restore.md#列表) |
| POST | `/api/v1/nodes/{id}/draft/restore` | C10-F09 附属 NewResetHandler/HandleResetDraftToRevision，无新 Function ID | C10-F09：GetRevision→四组 PatchDraft→真实新保存 Draft | PM17；[完整合同](../pm/PM17/workers/revision-restore.md#恢复) |
| POST | `/api/v1/nodes/{id}/revisions/{revision}/rollback` | C02-F24 | C19-F08 | PM07 |
| GET | `/api/v1/clients` | C02-F25 | C09-F12 | PM04 |
| POST | `/api/v1/clients` | C02-F26 | C09-F01 | PM04 |
| GET | `/api/v1/clients/{id}` | C02-F27 | C09-F11 | PM04 |
| PATCH | `/api/v1/clients/{id}` | C02-F28 | C09-F02 | PM04 |
| DELETE | `/api/v1/clients/{id}` | C02-F29：bodyless，path唯一精确目标/common envelope | C09-F03：同库原子身份及全部Binding删除；HTTP200 `{client_id,affected_node_ids}`含disabled/node_id ASC/空[]，缺失404；保Draft/A-B/历史，无自动Push/F12/Task | PM04；[精确合同](../pm/PM04/workers/client-delete-workspace.md) |
| POST | `/api/v1/clients/{id}/assign` | C02-F30 | C09-F04 | PM04 |
| DELETE | `/api/v1/clients/{id}/bindings/{node_id}` | C09-F06 附属 NewUnassignHandler/HandleUnassignClient，无新 Function ID | C09-F06→C01-F20：同库精确单行删除，HTTP200 `{client_id,affected_node_ids:[node_id]}`；保全局身份/其他Binding/全部历史，缺失404，无自动SSH/F12/Task/Push | PM04；[完整合同](../pm/PM04/workers/client-unassign-workspace.md#pm独立验收与交付) |
| PATCH | `/api/v1/nodes/{node}/clients/{client}` | C02-F31 | C09-F05 | PM04 |
| POST | `/api/v1/clients/{id}/traffic/reset` | C02-F32：bodyless，path唯一目标/common envelope | C23-F08：HTTP202真实queued九字段Task（client.traffic.reset）；提交后原F12，原Task GET手动读本次安全结果 | PM10；[完整reset/Task合同](../pm/PM10/workers/client-b-reset.md) |
| GET | `/api/v1/nodes/{id}/runtime` | C02-F33 | C18-F07 | PM07 |
| POST | `/api/v1/nodes/{id}/core/install` | C02-F34，`core=xray\|sing-box`（省略为 Xray），strict `{version}` | C18-F04，受理前fixed plan/真实Node/依赖，原202 queued Task | PM07；[#2165 正常版本合同](#正常-core-版本更新-2165)，与Save/Push分开 |
| GET | `/api/v1/nodes/{id}/traffic` | C02-F37：bodyless/path唯一目标 | C23-F04：按需SSH持久四scope与read_at；不采集/入账 | PM10；[完整合同](../pm/PM10/workers/node-a-traffic.md) |
| POST | `/api/v1/nodes/{id}/traffic/reset` | C02-F38：bodyless/path唯一目标 | C23-F06：HTTP202原queued九字段Task；手动读取本次commit与执行结果 | PM10；[完整合同](../pm/PM10/workers/node-a-traffic.md) |
| GET | `/api/v1/clients/{id}/traffic` | C02-F40：bodyless/common envelope | C23-F05：同库身份检查→原Ledger；Usage空/零与全部水位 | PM10 |
| GET | `/api/v1/relays` | C02-F41 | C20-F11 | PM11；[正常单层合同](#正常单层-vlessrawreality-relay-2143) |
| POST | `/api/v1/relays` | C02-F42 | C20-F01 | PM11；[正常单层合同](#正常单层-vlessrawreality-relay-2143) |
| PATCH | `/api/v1/relays/{id}` | C02-F43 | C20-F07 | PM11；[正常单层合同](#正常单层-vlessrawreality-relay-2143) |
| DELETE | `/api/v1/relays/{id}` | C02-F44 | C20-F08 | PM11；[正常单层合同](#正常单层-vlessrawreality-relay-2143) |
| POST | `/api/v1/relays/{id}/deploy` | C02-F45 | C20-F13 | PM11；[正常单层合同](#正常单层-vlessrawreality-relay-2143) |
| POST | `/api/v1/nodes/{id}/certificates/issue` | C02-F46 | C21-F07 | PM12；[#2127正常入口与wire](#证书正常入口与-node-自治-2127)，本分支已注册/外部整链待验 |
| POST | `/api/v1/nodes/{id}/certificates/renew` | C02-F47 | C21-F08 | PM12；[#2127正常入口与wire](#证书正常入口与-node-自治-2127)，本分支已注册/外部整链待验 |
| GET | `/api/v1/nodes/{id}/certificates` | C02-F48 | C21-F09 | PM12；[#2127正常入口与wire](#证书正常入口与-node-自治-2127)，本分支已注册/外部整链待验 |
| GET | `/api/v1/cloudflare/providers` | C02-F65 | C21-F12 | PM12；[#2127正常入口与wire](#证书正常入口与-node-自治-2127)，本分支已注册/外部整链待验 |
| POST | `/api/v1/cloudflare/providers` | C02-F66 | C21-F01 | PM12；[#2127正常入口与wire](#证书正常入口与-node-自治-2127)，本分支已注册/外部整链待验 |
| GET | `/api/v1/hostnames` | C02-F67 | C21-F13 | PM12；[#2127正常入口与wire](#证书正常入口与-node-自治-2127)，本分支已注册/外部整链待验 |
| POST | `/api/v1/hostnames` | C02-F68 | C21-F02 | PM12；[#2127正常入口与wire](#证书正常入口与-node-自治-2127)，本分支已注册/外部整链待验 |
| GET | `/api/v1/hostnames/{id}/dns-records` | C02-F01附属纯读handler | C21-F03：现provider→官方zone及exact-name列表 | PM12；[#2192正常DNS合同](#正常-cloudflare-地址记录与代理-2192)，正常实现、独立亲验与Worker/PM双真实CF窗已完成；全七字段SDK/normal GET/同key回看一致、own IDs全清，准确Task表示与生命周期取唯一任务 |
| POST | `/api/v1/hostnames/{id}/dns-records` | C02-F01附属handler，明确new/exact ID | C21-F03：A/AAAA地址、TTL与代理→原202 Task→官方写回/读回 | PM12；[#2192正常DNS合同](#正常-cloudflare-地址记录与代理-2192) |
| POST | `/api/v1/hostnames/{id}/dns-records/{record_id}/proxy` | C02-F01附属handler，required boolean | C21-F04：所选exact-ID只PATCH proxied→原202 Task | PM12；[#2192正常DNS合同](#正常-cloudflare-地址记录与代理-2192) |
| GET | `/api/v1/certificate-profiles` | C02-F69 | C21-F14 | PM12；[#2127正常入口与wire](#证书正常入口与-node-自治-2127)，本分支已注册/外部整链待验 |
| POST | `/api/v1/certificate-profiles` | C02-F70 | C21-F05 | PM12；[#2127正常入口与wire](#证书正常入口与-node-自治-2127)，本分支已注册/外部整链待验 |
| POST | `/api/v1/nodes/{id}/cfxhttp-preset` | C02-F01证书附属handler；无新Function ID | C21-F11 `Service.BuildCFXHTTPPreset`→C12-F01 | integrating PM12 #2201；[完整正常预设合同](#正常-cf-xhttp配置预设-2201)，正常production入口及PM独立关键路径/完整Compile/Core配置接受已通过 |
| POST | `/api/v1/nodes/{id}/inbounds/{inbound_id}/hostname-binding` | C02-F01证书附属handler；无新Function ID | C21-F10 `BindHostnameToInbound`→原完整列表 C10-F02/Patch | integrating PM12 #2204；[已有TLS明确绑定](#已有-tls-入站域名证书绑定-2204)，同Node saved源/明确服务端条目，保存不Push |
| POST | `/api/v1/nodes/{id}/system/upgrade` | C02-F49严格mode；C29-F13明确Node/mode/影响确认 | C25-F03原Task/单Dispatcher/认证SSH标准apt | 恰一个required非null string mode=upgrade/dist-upgrade → 原202匹配Node/kind node.system.upgrade的queued九字段Task；重复/unknown/missing/null/类型400，missing404/runtime503/create500。真实退出与dpkg before/after/changes、具名kernel重启提示分列，不改sources/自动索引刷新或重启，exit0不冒所有最新，见[#2035唯一合同](../pm/PM13/workers/system-upgrade.md) |
| GET | `/api/v1/nodes/{id}/system/kernels` | C02-F50 | C25-F04 | PM13 |
| GET | `/api/v1/nodes/{id}/system/core-logs?core=…` | C02-F01 附属只读；明确 `xray` 或 `sing-box` | `CoreServiceLogReader.ReadCoreServiceLogs` → C05-F04 共享认证 SSH | integrating PM07 #2271；固定 `xray.service`／`sing-box.service` 的最近 50 条 journal 原文、节点日志 UTC 及中心读取 UTC，返回 `node_id/core/unit/read_at/content`；不创建 Task、不改服务或运行状态。 [完整合同](../pm/PM07/workers/sing-box-2271.md#从中心读代理内核服务日志) |
| POST | `/api/v1/nodes/{id}/system/kernel/install` | C02-F51；C29-F13原列表选择/显式确认 | C25-F05 | PM13；已接准确name/version/architecture → 原202 queued node.kernel.install；真实apt/dpkg及同库Task回看见[#2022](../pm/PM13/workers/kernel-install.md) |
| POST | `/api/v1/nodes/{id}/system/reboot` | C02-F52：bodyless/queryless、精确path Node，原common/Request-ID | C25-F07：原HTTP202九字段queued Task kind=node.reboot；一次标准SSH重启，有界只读新boot/完整系统信息观察，unknown不重放 | PM13；[唯一合同与实际验收状态](../pm/PM13/workers/node-reboot.md)，不改既有default/next/prev，不新增Node IPC |
| POST | `/api/v1/nodes/{id}/commands` | C02-F53局部strict command；C29-F13准确Node/完整命令最终确认 | C25-F11原Task/单Dispatcher/共享认证RunStream | 恰一个required非null string command，拒重复/unknown/非对象，沿原单JSON/1MiB/EOF；命令原文不trim，仅空/全空白/NUL400，缺Node404/runtime503/create500。原202匹配Node/kind node.custom.command的queued九字段Task；按SSH账号shell -c单次非交互执行，原Tasks真实双流/exit或unknown/null及output_complete持久回看，同DB-key重开不重放。完整输出/权限/确认与分页边界见[#2041唯一合同](../pm/PM13/workers/custom-command.md) |
| GET | `/api/v1/system/command-presets` | C02-F01 附属 HTTP，C29-F13 正常 System | PM13 中心自存库 | 200 全部 `id/name/command/created_at/updated_at`，按 name、id 排序，空库 `[]`。零 Task/SSH。 |
| POST | `/api/v1/system/command-presets` | C02-F01 附属 HTTP，C29-F13 明确保存 | PM13 同库事务写读 | 恰 `name`、`command` 两个必填非 null 字符串，经 common 单 JSON/1 MiB/EOF 及局部严格字段检查。提交后 201 完整五字段。 |
| PUT | `/api/v1/system/command-presets/{id}` | C02-F01 附属 HTTP，C29-F13 明确更新 | PM13 同库事务写读 | 同 POST 输入，按 path ID 完整替换。提交后 200，同 id 和 created_at，返回完整记录。 |
| DELETE | `/api/v1/system/command-presets/{id}` | C02-F01 附属 HTTP，C29-F13 确认目标 | PM13 同库精确删除 | 空请求体，200 `{preset_id}`。原 common/no-store/request_id，输入 400、缺行 404、重名 409、依赖 503、SQL 500。 [完整 CRUD 与载入边界](../pm/PM13/workers/command-presets.md#中心状态与-http) |
| POST | `/api/v1/nodes/{id}/dd` | C02-F54 | C26-F01 | PM14 |
| POST | `/api/v1/subscriptions/export`；附属 `/api/v1/subscriptions/export/all-clients` | C02-F55 | C24-F09；附属 C24-F07 | PM15；raw/base64/xray_json、原source/显式endpoint；native恰一连接及显式local端口→同次rows/可空URI/diagnostics/artifact；集合/ZIP已接通并由PM独立亲验原文件消费，完整合同见下节 |
| GET | `/api/v1/tasks/{id}` | C02-F56 | C06-F10 | PM00 |
| GET | `/api/v1/tasks/{id}/events` | C02-F57 | C02-F05 | PM00 |
| GET | `/api/v1/dashboard/summary` | C02-F58 | C28-F01 | PM09 |
| GET | `/api/v1/templates` | C02-F63 | C08-F10 | PM15；[#2119普通单出站current](../pm/PM15/workers/vless-outbound-templates.md)；[原两类型完整合同](#保存配置模板原六类outbound-1988-新两p0inbound-1990)；[#1993 node合同与亲验](#整份保存-node-模板-1993) ；[#2121普通整份current](../pm/PM15/workers/vless-node-reuse.md) |
| POST | `/api/v1/templates` | C02-F59 | C08-F01 | PM15；[#2119普通单出站current](../pm/PM15/workers/vless-outbound-templates.md)；[原两类型完整合同](#保存配置模板原六类outbound-1988-新两p0inbound-1990)；[#1993 node合同与亲验](#整份保存-node-模板-1993) ；[#2121普通整份current](../pm/PM15/workers/vless-node-reuse.md) |
| GET | `/api/v1/templates/{id}` | C02-F64 | C08-F11 | PM15；[#2119普通单出站current](../pm/PM15/workers/vless-outbound-templates.md)；[原两类型完整合同](#保存配置模板原六类outbound-1988-新两p0inbound-1990)；[#1993 node合同与亲验](#整份保存-node-模板-1993) ；[#2121普通整份current](../pm/PM15/workers/vless-node-reuse.md) |
| PATCH | `/api/v1/templates/{id}` | C02-F60 | C08-F02 | PM15；[#2119普通单出站current](../pm/PM15/workers/vless-outbound-templates.md)；[原两类型完整合同](#保存配置模板原六类outbound-1988-新两p0inbound-1990)；[#1993 node合同与亲验](#整份保存-node-模板-1993) ；[#2121普通整份current](../pm/PM15/workers/vless-node-reuse.md) |
| DELETE | `/api/v1/templates/{id}` | C02-F61 | C08-F03 | PM15；[#2119普通单出站current](../pm/PM15/workers/vless-outbound-templates.md)；[原两类型完整合同](#保存配置模板原六类outbound-1988-新两p0inbound-1990)；[#1993 node合同与亲验](#整份保存-node-模板-1993) ；[#2121普通整份current](../pm/PM15/workers/vless-node-reuse.md) |
| POST | `/api/v1/templates/{id}/instantiate` | C02-F62 | C08-F04 | PM15；[#2119普通单出站current](../pm/PM15/workers/vless-outbound-templates.md)；[原两类型完整合同](#保存配置模板原六类outbound-1988-新两p0inbound-1990)；[#1993 node合同与亲验](#整份保存-node-模板-1993) ；[#1997显式整份替换](#已有配置目标显式整份node模板替换-1997) ；[#2121普通整份current](../pm/PM15/workers/vless-node-reuse.md) |
| GET | `/api/v1/credentials` | C02-F71 | C04-F09 | PM02 |
| POST | `/api/v1/credentials` | C02-F72 | C04-F01 | PM02 |
| GET | `/api/v1/credentials/{id}` | C02-F73 | C04-F08 | PM02 |
| PATCH | `/api/v1/credentials/{id}` | C02-F74；原wire保持 | C04-F02；认证成功提交后同步来源/Node精确映射→C00-F08→shared CloseConnection | PM02；[#2003完整合同](../pm/PM02/workers/credential-invalidation.md#唯一结果与行为合同) |
| DELETE | `/api/v1/credentials/{id}` | C02-F75；C29-F02 #2007 已接通原 bodyless exact-ID wire | C04-F03；原 SQLite RESTRICT 单对象删除 | PM02；[PM16 #2007 唯一合同](../pm/PM16/workers/credential-delete.md) |
| GET | `/api/v1/tasks?limit={positiveInteger}` | C02-F76 | C28-F04 | PM00；九字段Task wire；独立TasksPage由C29-F17消费 |
| POST | `/api/v1/tasks/{id}/cancel` | C02-F01领域adapter | C06-F07 | PM00；taskID → cancellation result |
| POST | `/api/v1/tasks/{id}/retry` | C02-F01领域adapter | C06-F08 | PM00；taskID → new Task; unknown先核对 |
| GET | `/api/v1/clients/{id}/traffic-policy` | C02-F01领域adapter | C23-F03 | 仅中心 B 四字段及明确 reset_policy fixed/null；缺身份/策略404，不处理 due/F12 |
| PATCH | `/api/v1/clients/{id}/traffic-policy` | C02-F01领域adapter | C23-F03 | 显式 B quota/enabled/expiry 与 reset_policy presence → saved/policy/sync/sync_error；同 caller 短事务合并当前计划/进度，保存不清 cycle；automatic fixed 由正常 root 独立处理，manual POST保持 |
| GET | `/api/v1/clients/{id}/traffic/cycle` | C02-F40附属handler | C23-F05附属reader | bodyless exact Client，同 DB 一个已提交只读视图的 nullable current/recent plan、last-next/commit、最近自动周期/有限失败与那次 safe F12/未知收据；common/no-store，不写/SSH/due |
| GET | `/api/v1/clients/{id}/traffic/sync` | C02-F40附属handler | C23-F05附属reader | bodyless exact Client；最近成功登记的普通F12尝试、当前资格/完整候选及两种比较，null/空/历史安全收据分开；common/no-store，零业务写/SSH/同步/重放 |
| GET | `/api/v1/nodes/{id}/traffic-policy` | C02-F01领域adapter | C23-F01 | 仅中心A quota/mode及当前reset_policy或null；缺身份/策略404，不下发/执行 |
| PATCH | `/api/v1/nodes/{id}/traffic-policy` | C02-F01领域adapter | C23-F01 | 显式A额度/mode与可选reset_policy：absent保留/null关闭/明确fixed → saved/policy/sync/sync_error；保存不清cycle、不保证未来执行 |
| POST | `/api/v1/nodes/{id}/system/apt-update` | C02-F01领域adapter；C29-F13显式consumer | C25-F02 | 已接bodyless/queryless固定索引刷新 → HTTP202匹配Node/kind `node.apt.update` 的queued九字段Task；真实退出/双流/unknown不重放见[#2020](../pm/PM13/workers/apt-update.md) |
| GET | `/api/v1/nodes/{id}/system/kernel/default` | C02-F01领域adapter；C29-F13明确Node读侧 | C25-F06 | 200实际installed/image/有效标准GRUB菜单、持久default/next/prev与确认snapshot，支持外明确reason/不可提交；只读无Task或配置生成，见[#2024](../pm/PM13/workers/kernel-default.md) |
| POST | `/api/v1/nodes/{id}/system/kernel/default` | C02-F01领域adapter；C29-F13准确菜单影响确认 | C25-F06 | 恰entry_id/snapshot两个required非null string → 202匹配原Node/kind node.kernel.default的queued九字段Task；标准默认写入/生成及有效回读分别存原payload，设置不等于运行，见[#2024](../pm/PM13/workers/kernel-default.md) |
| POST | `/api/v1/nodes/{id}/system/tuning` | C02-F01领域adapter；C29-F13明确Node/三设置影响确认 | C25-F08 | 恰一个required非null string `{"preset":"bbr-fq-tfo"}` → 原common202/no-store匹配Node-kind `node.network.tuning` queued九字段Task；fq/bbr/3真实运行回读及marked自有sysctl.d文件字节才applied，实际partial/unknown和旧授权不重放见[#2044](../pm/PM13/workers/network-tuning.md)；不保证加速、重启或所有连接/应用生效 |
| GET | `/api/v1/nodes/{id}/system/services/remove?service={exact}&package={name:architecture}` | C02-F01领域adapter；C29-F13明确Node读侧 | C25-F09附属prepare | bodyless重复service/package query；真实服务/包前态与完整APT动作、ready/blocked/unsupported及snapshot，不创建Task或执行授权，见[#2046](#c25-f09-明确服务停止与软件包移除-2046) |
| POST | `/api/v1/nodes/{id}/system/services/remove` | C02-F01领域adapter；C29-F13实际影响最终确认 | C25-F09 | 恰services/packages/snapshot三个required非null字段→原common202/no-store匹配Node-kind `node.provider.cleanup` queued九字段Task；stop和准确APT remove后分别保存真实观察/退出及partial/unknown，不重放；见[#2046](#c25-f09-明确服务停止与软件包移除-2046) |
| GET | `/api/v1/system/command-templates` | C02-F01 本题领域adapter | C25-F10附属目录 | body/queryless；200恰templates，目录版本为 journal-unit `1`、https-basic-status `2`，无Node/账号值，零Task/SSH。完整正常交付仍待#2250。 |
| POST | `/api/v1/nodes/{id}/command-templates/{template}/preview` | C02-F01 本题领域adapter；C29-F13明确Node/参数确认 | C25-F10→C01-F07/C01-F58 | 恰 template_version/params，版本须匹配所选模板；200恰node_id/template_id/template_version/params/display_command/display_stdin/effect/output_policy/ssh_username九字段。账号从本次Node CredentialID→同库CredentialGetter.Get→Username，只本题preview/确认公开；不解密/SSH/Task，原CredentialView四字段/Node七字段不改。旧/迟到响应不换确认，详见[#2250精确合同](../pm/PM13/workers/command-templates.md#正常-system-和-api)。 |
| POST | `/api/v1/nodes/{id}/command-templates/{template}/run` | C02-F01 本题领域adapter | C25-F10 | 同 preview 精确 body；旧 HTTPS v1 返回 400，零新增 Task；不接受 ssh_username 或 preview token；原202 queued九字段Task kind=node.command.template，原12字段public payload不加SSH账号/实体/认证秘密。通过当前Node/共享认证trust/SSH→标准CLI/UDS/root Agent一次执行，真实child exit/unknown，完整正常仍待#2250，不冒局部focused交付。 |
| POST | `/api/v1/tasks/{id}/dd/resume` | C02-F01领域adapter | C26-F09 | PM14；taskID → Task |
| POST | `/api/v1/backup/controller` | C02-F01 recovery adapter | C27-F01 | bodyless/no query → 200原tar.gz附件，完整SQLite及安全配置/manifest |
| POST | `/api/v1/restore/controller/preview` | C02-F01 recovery adapter | C27-F02附属纯预检 | multipart恰一file/no query → 200安全源/目标/兼容/key检查摘要，零Task/live写 |
| POST | `/api/v1/restore/controller` | C02-F01 recovery adapter | C27-F02 | 同一原file重新预检 → 202原queued九字段Task，node_id=null；最终结果沿原Task回读 |
| POST | `/api/v1/nodes/{id}/backup` | C02-F01 recovery adapter | C27-F03 | bodyless/no query → 原完整Node tar.gz附件，包敏感，切点/停止时间分列 |
| POST | `/api/v1/nodes/{id}/restore/preview` | C02-F01 recovery adapter | C27-F04附属预检 | multipart恰一file/no query → 只读完整包/目标/全部成员身份Binding/依赖核对与缺口说明，零Task/有效状态替换 |
| POST | `/api/v1/nodes/{id}/restore` | C02-F01 recovery adapter | C27-F04 | 同一原file及唯一文本previous_instance_stopped=true，重新预检 → 202原node.restore九字段Task、准确NodeID |
| GET | `/api/v1/nodes/{id}/restore/{taskID}/state` | C02-F01 recovery adapter | C27-F04附属原结果读取 | bodyless/no query → 按原Task/Node/包hash核对的Node安全收据；只读，不重放prepare/import，不改旧Task历史 |
| GET | `/api/v1/core/versions` | C02-F01领域adapter，bodyless | C18-F01 | PM07；按内核返回固定版本、读时和可选 Bootstrap 配对。见 [#2275](#固定内核目录与安装-2275) |
| GET | `/api/v1/core/versions/official` | C02-F01领域adapter，bodyless | C18-F02 | PM07；按内核查询官方默认一页，含预发行及本项目验证状态。见 [#2275](#固定内核目录与安装-2275) |
| POST | `/api/v1/nodes/{id}/management/update` | C02-F01 附属更新，无查询参数，严格 `{node_release}` | N00-F06 沿原 SSH、可信发布及单 Dispatcher 创建 `node.management.update` Task | [管理更新计划及回执](#已纳管节点管理组件更新) |
| GET | `/api/v1/nodes/{id}/core/installed?core=…` | C02-F01 附属只读，恰一个 `xray` 或 `sing-box` selector | `coreversions.Service.Installed` → C05-F04 现认证 SSH/固定 native catalog | PM07 #2293；no-store，所选节点实际架构、读时、受管文件、旧加载Xray路径，verified/missing/unconfirmed；不混历史Task/运行/草稿。见 [固定文件合同](../pm/PM07/workers/sing-box-2271.md#所选节点当前受管官方-core-文件只读核验-2293) |
| DELETE | `/api/v1/nodes/{id}/core/versions/{version}` | C02-F01领域adapter | C18-F08 | PM07；version → Task |

### 固定内核目录与安装 #2275

版本与官方列表的 `core=xray|sing-box` 分别读各核记录，省略时为 Xray。固定列表为 `{versions:[{version,tag,source_commit,prerelease,release_id}],read_at}`。 sing-box 的正常安装读取提供 `management_updates:[{node_release,source_node_release,core_version}]`，列出用户可明确选择的固定管理配对。旧 `management_update:{node_release,source_node_release}` 继续返回原 `.16 → .17`。使用 `bootstrap=true` 可读取所选内核每一适用目标的 `node_release` 和实际 `available`。当固定配对的可信发布无法取得或核验时，该项为 `available:false`。新建 Xray 26.11.9 固定 `v0.1.7-pm07.3`，原 .2 的明确失败重试须匹配原 Node、Task 与 Plan。新建 sing-box 管理初始化时，1.14.4 配 `v0.1.7-pm07.13`，1.14.5 配 `v0.1.7-pm07.16`。1.14.4 的历史 .1、.4、.5、.6、.7、.12 仅供各自原明确失败的同 Node、同冻结 Plan 重试。官方列表返回 `{repository,versions,read_at}`，`supported` 对照该核固定记录。业务下发状态见 [#2271](../pm/PM07/workers/sing-box-2271.md)。

原 `POST /api/v1/nodes/{id}/core/install` 仍严格使用 `{version}`。不带 selector（或显式 `?core=xray`）保原 Xray 安装；`?core=sing-box` 接受固定安装清单中的 `1.14.3`、`1.14.4`、`1.14.5`、`1.14.6` 或相应 `v` 前缀。1.14.3 与 1.14.6 可显式安装和核验文件，冷初始化可选 1.14.4 或 1.14.5，须按上段配对。所选内核与版本必须匹配；不接受任意 URL、架构、摘要或额外 body 字段。private plan 中 sing-box 显式 `core_type:"sing-box"` 及 amd64/arm64 native 官方归档；原 Xray plan 字节/ID 不变。原 Task、实际摘要/版本检查、错误与恢复继续按下节原合同。sing-box 安装只发布或复用 `/opt/xui/cores/sing-box/<version>/sing-box`，由所选节点上支持目标安装的现有 CLI/Agent 执行，不切换运行或升级节点组件。在 [#2271 显式安装](../pm/PM07/workers/sing-box-2271.md#从中心显式安装官方内核版本) 读取同一原 Task 和实际观察。从受管节点升级 Xray 及从空节点初始化的历史证据取 [#2275](../pm/PM07/workers/xray-26-11-9.md#固定包与独立验收)。

### 已纳管节点管理组件更新

`POST /api/v1/nodes/{id}/management/update` 只接受 `{node_release}`。固定候选 `.17` 匹配 `v0.1.7-pm07.16` 与官件 1.14.5，固定候选 `.18` 匹配 `v0.1.7-pm07.7` 与官件 1.14.4。`.19` 从 `management-v0.1.7-pm07.18` 与实际运行的 1.14.4 更新，通过管理发行解析核源 `.18` 的固定发行 ID、源码、tag metadata 与资产。`.21` 从已管 `bootstrap-v0.1.7-pm07.20` 及在役官方 1.14.6 更新，复用引导发行的精确可信来源及管理更新验证。.22 从实际运行官方 1.14.6 的管理 .21 更新，核对 .21 的固定发行 ID、源码、tag metadata 与两组件摘要。 .23 从管理 .18、实际运行官方 1.14.4 直接更新，复用 .18 固定发行 ID、源码、tag metadata 与两组件校验。相同 .18/1.14.4 前态可按用途任选 .19 或 .23；取得节点额度 A 与已绑定客户端资格接收选 .23。受理前验证已有 Node、已确认的 SSH 配对和源/目标可信发布，HTTP 202 返回 `node.management.update`。任务只向原受理时的配对发命令。节点按架构下载并逐件校验，在实际源程序、同身份及正在运行的官方 Core 通过核验后更新 CLI 和实际加载的 Agent，回读健康与同一 Core 代际。Task 保留冻结来源、阶段、实际结果及安全回执，结果未知沿原 ID 读回并核现场。管理专用标签独立于普通 Bootstrap/DD。 [原 .16 配对](../pm/PM07/workers/sing-box-managed-install-5734.md) · [现有 .7 配对](../pm/PM07/workers/sing-box-existing-node-5752.md) · [接续 .18 的管理观察](../pm/PM07/workers/sing-box-2271.md#同节点的-sing-box-1146-管理观察与组件更新) · [节点额度 A](../pm/PM07/workers/sing-box-2271.md#已管-1146-节点的线上额度接收) · [已绑定客户端额度 B](../pm/PM07/workers/sing-box-2271.md#已绑定客户端的全局额度-b)

### 正常 Core 版本更新 #2165

唯一完整行为/错误/材料与PM独立亲验取 [normal-core-update](../pm/PM07/workers/normal-core-update.md)，正常生产与PM不同冻结输入完整现场已通过。支持GET返回 `{versions:[{version,tag,source_commit,prerelease,release_id}],read_at}`，只固定26.7.28@5ca6f4b7与26.9.9@52a412d9；官方GET为本次GitHub默认一页 `{repository:"XTLS/Xray-core",versions:[{tag,prerelease,published_at,supported}],read_at}`，supported仅固定集合相交，无cache/fallback/分页/任意URL。官方标签不是运行支持证据。

安装POST严格单对象 `{version:"26.9.9"}` 或同两fixed bare/v-tag；非法shape/null/unknown/目标沿原400，缺真实Node404/依赖503，在受理前零Task/SSH。正常同DB/Task/Dispatcher/shared authenticated-trust SSH冻结private plan给 `xnode core install --json` stdin；Node原生root/Debian12或13/amd64或arm64自下载fixed archive，先digest后候选exec/实际version、原InstallCore独占发布。安装不Stop/Bind/Save/Apply或推进applied，旧不同文件不覆盖；正常Node须已有本题原release脚本构建的CLI/Agent，旧端不支持真实失败。

原九字段Task kind/log source为 `node.core.install`；payload仅 `node_id/core_type/version/release_id/source_commit/plan_id/phase/outcome/architecture/archive_sha256/binary_path/binary_sha256/actual_version/installed/ssh_exit_code/error_code`。未观察字段null，phase `probe/download/verify_archive/install/complete`、outcome `queued/installed/reused/failed/partial/unknown`；完整成功installed=true新发布/false可信复用，缺/错receipt不成功，已知安装后反馈或持久失败保事实与cause。原存储success仍由HTTP GET投影succeeded，unknown不重放。安全stage/error映射与Feedback原stream/sequence取完整合同，不记录private stdin/auth/config。

正常面板局部Submit只 `core.target_version`，保core.type/APIAddress及其它字段；原显式Save保存，原显式Push编译并在同一owner选择可信已装目标与真实loaded唯一cfg。check/apply真实version/path/hash配本次Enforcement/boot/revision，跨binary先核旧trusted pair/full confirmed source；失败仅原一次旧pair/恢复时当前limits/now Restore，unknown不覆原source。Cancel确认前零POST，Node/API/selection/ABA/unmount隔离迟到，pending至POST实际settle；接受后关闭只UI失效。原Task/Node detail/GET Draft按各自来源回看，runtime.status/删除版本等planned条目不由本题宣称已交。

### 正常单层 VLESS+RAW+REALITY Relay #2143

正常 Xray 页 `Encrypted Relay` 选择当前已保存源入站、不同现存 landing Node 和明确代理连接；不读取未 Save 的本地编辑。Create 的对象平铺为 `source_node_id/landing_node_id/source_inbound_ids/mode/landing_address/landing_listen/landing_port/reality_target/server_name/fingerprint/flow`，mode 仅 `vless_raw_reality`，flow 为空或 `xtls-rprx-vision`。地址/端口/REALITY 六项明确提供，flow 可省略为空；代理地址独立于 SSH 管理地址。PATCH 仅上述 Connection 七字段的可选 patch，Node 对/模式/选中入口固定；POST deploy 的 body 为 `{}`。create/update/deploy 拒绝非对象、null 与 unknown 字段，无输入 aliases；错误类型/非法值沿原 common/domain 映射。GET 无 filter override，DELETE 仅 path ID，不解释 body。

五接口成功均为 200 common envelope。GET data 为安全 View 数组：`id/source_node_id/landing_node_id/mode/version/source_inbound_ids/source_outbound_id/landing_inbound_id/landing_outbound_id/connection/created_at/updated_at`。connection 含上述七连接字段；不含私有 service UUID、stat key、REALITY private key。Create/Update/Delete data 为 `{link,saved}`，saved 按 landing/source 给 `node_id/draft_version/last_applied_revision/requires_push`；Delete 的 link 是已删定义摘要。两端保存与 link 在同一原事务提交，失败零 partial，Save 不 Push。Update 保稳定身份；Delete 需用户先在原 Xray 控件明确解除活引用并 Save，引用/Binding blocker 返回真实 path，不自动直连、级联普通用户或清账。

deploy data 是原九字段 TaskResponse 数组 `[landing,source]`：landing kind=`relay.deploy`，source kind=`node.push`。原 Task payload 的可缺 `relay` 为 `{link_id,version,role,source_task_id?}`，其它 PushResult 保持；status 的 domain `success` 仍仅投影为 `succeeded`。同库先冻结 link/两端，再原 immutable revision/full policy/Bundle；原唯一 Dispatcher/Runner 先落地实际 Apply/Finalize/result 持久 applied，才同步执行准备好的 source。落地失败 source 为 `failed` 且 `outcome=not_executed/error_code=relay.landing_not_applied`；source 失败保落地已 applied 事实。接受不表示成功，unknown 不自动重放；网页只显示原 phase/progress/payload，不造百分比或阶段。

可信 service reader 从同 DB supplied Tx 核 link/两端 owned 对象及当前保存选中路由，注入 Validate/Compile/Frozen；不由 UI `service_uuid`、UUID 格式或前缀授信。普通 GlobalClient/Binding/B 只在入口，服务仅继承 Node/入站 A；真实两端、online、包兼容和 PM 不同输入验收状态只取 [唯一任务](../pm/PM11/workers/normal-reality-relay.md)，本接口同步不表示运行已验收。

### 完整 DD/Reinstall #2184

`POST /api/v1/nodes/{id}/dd`仅接受以下四键；path id是唯一已保存Node，不接受query、retry_of、任意URL/脚本/架构/凭据secret：

```json
{"os_version":"12","target_disk":"/dev/vda","bootstrap":{"node_release":"v0.1.6","core":{"type":"xray","version":"26.7.28","api_address":"127.0.0.1:10085"}},"confirm":true}
```

os_version只12/13，core.type只xray且version只26.7.28/26.9.9，API须显式loopback；发行必须解析到真实精确资产并与完整包/管理计划相配。整盘/root/systemd/native架构及当前endpoint/credential/trust由执行准入实际核对。missing/null/unknown/重复键/类型错/尾JSON均拒绝；不会按示例转换原包。普通Bootstrap仍保持自己的原输入合同。

`POST /api/v1/tasks/{id}/dd/resume`精确body为`{"confirm":true}`；只有已确认capture失败且无破坏步骤时可加`"continue_without_backup":true`，并接受无完整恢复的partial结果。两路均返回HTTP202 common/no-store envelope中的原九字段queued `node.dd` Task。新resume关联原root/previous且只接受当前latest与fresh完整准入；GET/startup/payload不授执行许可，不自动重试。

capture→prepare→reboot→wait-system→bootstrap→restore→verify→complete表达实际发生顺序。安全payload分列目标、包/来源摘要、步骤attempt、OS/boot/installation、Bootstrap与Restore关联receipt、Verification、缺失区间和continuation；不返回私有路径、完整配置/包、认证/key/ACME或安装raw。原TaskLog/分页保持。完整恢复才complete/100；未知、超时或信任等待沿原failed Task及领域outcome呈现，旧失败保留。已完成mutation不重放，已执行unknown只读原关联或已授精确继续。原最终verify不写账本；恢复结果、普通Apply window_invalid和空sourceRevisionId分别按原语义消费。详细[唯一合同](../pm/PM14/workers/dd-reinstall.md#唯一公开请求与-task-结果)与现有[Node恢复](#node-完整自治包与恢复-2139)保持同源。

### Node 完整自治包与恢复 #2139

`xui-node-v1` 包含一致Node DB、实际引用的完整未过滤Bundle、准确Agent/CLI/Core/配置/service/assets、已安装PEM/key及ACME profile/account/domain/client私有原件；manifest仅安全清单、摘要、版本/架构和真实cut_at/core_stopped_at。当前可读四scope/A/周期/manual/fixed事实先保全，灾损取包点并披露未保存用量/编辑/清零缺口；当前中心身份/Binding/B/账本保留，全部包成员当前限制先写候选再首次受限启动。原件保全、DB安装、坐标和真实运行/F05各自取证，不导入Draft/LastApplied或隐式Push。产品权威和最小材料取[PM14唯一Node任务](../pm/PM14/workers/node-recovery.md)。

正常CLI固定`xnode state <动作> --json`且只读canonical AgentConfig：`export`走原UDS；`preview --file /absolute/package`纯校验；`prepare --id <原TaskID> --file /absolute/package`在活动Agent准备交回后，于该unit外真实stop/wait并保全；`import`从stdin严格读取本次StateImportPlan，旧进程退出后才安装/启动新RunAgent；`status --id <原TaskID>`只读原安全收据。`inbox`只创建本次私有上传staging，不启动业务。`cleanup --file <本次精确路径>`仅释放StateDB父目录下规范的`.node-capture-*/node-state.tar.gz`或`.node-upload-*/selected.tar.gz`请求产物；不扫描、不清已接受Task/candidate/original/recovery或旧备份。CLI import不同于Agent IPC的state.import：后者仅准备交回，不换库或等待自己停止；干净目标无需已有业务Agent，也不能绕过中心协调。接口失败保原有效data和安全error/非零退出，不公开私密原文。

StateImportPlan绑定restore_id/node_id/package_sha256，basis含`kind=explicit_node_restore`、同Node/ID/包、established_at、每历史client的真实start_uplink/start_downlink与中央booked_uplink/booked_downlink、可缺previous依据，另含全部包成员本次当前eligibilities。Node原累计不变，后续traffic可缺recovery字段随NodeDB保存；原纯F11对方向使用E=S+(H−S0)，原usage/watermark/正新增history同事务，重复/迟到不重扣，也供较旧Controller视图消费。unknown沿同Task和此原ID只读核对，持久payload不重建破坏性授权。

#2143 新包的可缺 `manifest.services` 独立于普通 `members`，每项为 `link_id/service_id/version/role/authentication_sha256` 及对应 `inbound_id/stat_identity`（landing）或 `outbound_id`（source）。Node 从完整 policy/raw config 重新派生并核一致，Controller 在 preview 与执行前核当前保存 link/version/owned 关联和认证摘要；删除或不兼容即拒绝，无新 request 字段，不补造 link/Client/Binding。无 Relay 的旧包缺此字段保持原兼容；`MembersVerified` 仍只数普通 members。

### Controller 状态包与恢复 #2133

System经同一REST边界下载`xui-controller-v1`原tar.gz，恰含`controller.db/config.json/manifest.json`。完整库含SSH/CF密文，整包敏感；安全effective配置/构建版本与外部依赖仅来源说明，原SecretCodec key/目标listen-path/TLS PEM独立提供。preview和import各自实际integrity/当前schema-migration identities/全部密文解密预检，非法包或错key拒绝而不损live库；只收唯一multipart `file`，无alias/持久token。

import的202仅接受；同ID/created_at Task经root排空/换库/重开/全依赖重建、全部Node纯贡献→原周期/F12之后回读complete/partial/unknown，domain success沿原HTTP映射succeeded。C27-F02 admission只直接CreateTask；真正直接C01-F04的caller是C00-F06所述`cmd/xpanel-controller.runController`，provider不调用Build/Start。旧Task不重放；安装/重开/新listener失败保原副本与cause，不能以202或已安装DB冒全部可用。R1-A中心时间点恢复、Node保全及完整字段/失败行为取[唯一合同](../pm/PM14/workers/controller-recovery.md)。

### C02-F55 静态文件、native JSON与多Client ZIP（#1978/#1982/#1984/#1986/#2171/#2208/#2211/#2214/#2222/#2226/#2228/#2230）

原 `xray_json` 单项与 `all-clients` 集合可携带 VLESS Sudoku/header-custom 有序 TCP 组合。原序、重复及原值随同次 artifact，URI 可为 null。坏项走原 HTTP 200 行诊断，指向实际 `compiled.inbounds[i].streamSettings.finalmask.tcp[j]` 或子字段，类型失败指 `.type`。原请求、source、历史认证、显式端点及当前资格沿原字段。raw/Base64 仍为 unsupported/空 artifact，混合请求任一缺文件时整 ZIP 为空，逐项结果保留。[组合合同与正常原文件消费 #2230](../pm/PM15/workers/vless-tcp-mask-chain-native.md)

原 `xray_json` 响应支持 HY2 有序 UDP mask 和单项 mkcp-legacy 的完整 artifact/URI-null；沿原两 export route/DTO，无新增请求字段。mkcp header/value 的 original/AES128GCM/六 header、presence/null/UTF8 原值及 DNS 字节构造边界取固定 Core。精确失败走原 200 行诊断，坏 header/value 指实际 `udp[j].settings.header/value`，Sudoku 非末位指 `.type`；known blocked 保原状态。raw/Base64 仍 unsupported/artifact=null，all-clients 保逐项结果且任一缺项整 ZIP=null；成功条目各用本次原 content，mandatory 原 cause/零整体结果，来源、历史认证、显式端点和当前限制沿原字段。#2232 已验证生产公有入口与独立 r3 两完整 Compile、原 Blob/ZIP Core 双向、单负控恢复/Y；r2 原超时及测试目标规则原因保留，PM本次从 `94c4d687` 自构建，在VM23正常SSH/CLI bootstrap/Agent/systemd后显式一次Push，六阶段succeeded/applied及Node/Agent/Core同revision亲核；原applied Blob/同次ZIP第二原文件由固定Core完整双向消费，AES唯一错值失败/原Blob恢复、Save-only Y/历史applied X/当前资格均经事前v5完整独立预期核对。原九组21对象、SSH/auth及两unit逐项归回，本场八远端/三Controller进程退出、端口释放；VM23已由SUP实际亲核接回，writer=null、稳定SUP保管。完整normal独审及PM最终产品审查已合格；PM负责原PR正常合并与唯一W验收，SUP核PM完整交付并接受PM，实际PR/Role收口状态取原Issue和消息箱。[原组合证据](../pm/PM15/workers/hy2-udp-mask-chain-native.md) · [mkcp 合同与实际剩余](../pm/PM15/workers/hy2-mkcp-legacy-native.md)

[#2226](../pm/PM15/workers/hy2-udp-header-custom-native.md)在同一xray_json/all-clients wire消费HY2单UDP header-custom完整native，无新route/DTO/字段。mode空/prefix/standalone、client/server单数组/七字段/17表达、null/presence/精确uint64原值保留；实际选中递归metadata精准unsupported，null/空未选metadata不误拒。原HY2两version/TLS/h3/source/历史auth/当前Binding/B/A/runtime守卫保持；native可URI-null+standard_uri_unavailable，raw/Base64 unsupported/artifact-null、mixed整ZIP-null，mandatory原cause/零partial。W Alder及PM不同Rowan完整正常产品/原文件双向与有限负控恢复已分别核实，standalone不冒强制认证；错误语义及读取前校验不变。

[#2222](../pm/PM15/workers/vless-tcp-header-custom-native.md)沿原xray_json及all-clients请求输出单TCP header-custom完整native，无新route/DTO/字段/编码。保原mask三数组/八TCPItem字段/17表达的原值，类型/长度与纯uint64事实仅作固定来源校验；clients/servers递归端点metadata精准unsupported，errors-only合法metadata保持。单TCP、既有transport/security/flow与非H3守卫、source/final历史认证/同Frozen端点及当前Binding/B/A/runtime不变，成功URI=null+standard_uri_unavailable；raw/Base64 unsupported/artifact-null、mixed整ZIP-null保持。Worker RAW/TLS和PM独立Ilex WS/TLS正常原Blob/双向/两负控恢复/source/ZIP证据取Task，不宣称全transport或新增监测执行。

[#2214](../pm/PM15/workers/vless-tcp-sudoku-native.md)使同一xray_json POST及all-clients原ZIP消费VLESS单TCP Sudoku完整native，无新route/DTO/字段/编码。保原十字段/alias/null/uint32 authored值、final/member与同Frozen端点、当前身份/Binding/B/A/runtime，成功URI=null+standard_uri_unavailable；raw/Base64 unsupported/artifact-null、mixed整ZIP-null保持。固定XHTTP TLS恰[h3]走UDP不消费TCP mask，精准unsupported；不扩其他mask/UDP/QUIC。正常Blob/Core双向、wrong-only恢复、Save-onlyY后X及两Client原ZIP精确证明和未测范围取Task；实际Review/merge及验收终态取原Issue/消息箱。

[#2211](../pm/PM15/workers/hy2-sudoku-native.md)新增同级单 UDP Sudoku 的完整 native 表达：十字段、alias、缺省/null、有效 ASCII/custom pattern 和 uint32 padding 原值保留，原 `settings.version/address/port` 与 `hysteriaSettings.version/auth` 层次不变。仅 `xray_json` 可用，成功 URI=null 并说明 `standard_uri_unavailable`；raw/Base64仍 `unsupported_parameter`/artifact=null。原 source/final 历史 member、同 Frozen.Draft 端点及当前 Binding/B/A/runtime 仍分层，manual/hostname 的公开 port 和 local SOCKS port 都明确。原同次 preview/Blob/ZIP 不重建；混合 unsupported 全 ZIP=null。正常 FinalMask Save→同 DB/key 重开 Compile→显式 Push applied→原 Blob→固定 Core 双向/错 PSK/恢复的 Acer 与 PM 不同 Willow 证明分别取证，旧证明不冒新增能力；没有新 route/wire/生成器。

[#2208](../pm/PM15/workers/hy2-gecko-native.md)冻结单UDP Salamander有效正packetSize GECKO的完整native表达，保原数字/范围字符串和完整UTF8 password；raw/base64标准URI仍unsupported/null。URI可空不阻止同次native artifact或ZIP，F07不重建内层文件。原source/final历史认证、同Frozen.Draft端点、Binding/B/A/runtime与旧native结果保持；新正常Save/重开/Push/Clients/Core及PM独立验收状态只取本题，不冒旧#1984/#1986证明。

[#2204](../pm/PM12/workers/hostname-binding.md)附属 Selection `endpoint_source` 明确绑定消费：省略/`manual`原手填规则保持，`hostname_binding`从同次所选 Frozen.Draft取公开地址/SNI，请求手填 host/server_name 为空/省略、公开 port仍明确。旧 applied缺绑定不借后来 saved/UI/hostname/Profile；缺绑定/非TLS blocked/null artifact，原最终认证/current Binding/A-B/runtime及高级unsupported保持。一次原准备和原 raw/Base64/native/ZIP/Blob字节不变，无新生成器。

[#2171](../pm/PM15/workers/vless-encryption-export.md)扩展原F04的有效VLESS Encryption来源：从所选final服务端decryption派生公开client encryption，原raw/Base64/native/ZIP及Clients同次Blob消费；无wire/router/API变更。none及既有transport/TLS/flow范围、applied Frozen/saved_draft未应用和当前身份/Binding/A-B/unknown保持。无效或不可表示源仍200精确compiled.inbounds[i].settings.decryption的unsupported_parameter/无artifact，不返回server key/seed或原decryption。两固定官方Core消费与新材料只取本题合同，旧证明保持原版本。

[#2271](../pm/PM07/workers/sing-box-2271.md#普通-sing-box-客户端导出) 支持普通 sing-box 1.14.4 VLESS RAW，[#2281](../pm/PM07/workers/sing-box-2271.md#普通-vless-websocket-路径-2281) 增加 path-only WebSocket。同一 `raw`、`base64` 和 `xray_json` 投影从所选 Frozen 的入站与用户映射读取 native `listen_port`、`users[].name/uuid` 和 transport。没有 native transport 对应原 `type=tcp`；普通 `type=ws` 和 literal path 生成同值 URI 参数，原 Xray 客户端 JSON 继承同一所选 UUID、`network=ws` 和 `wsSettings.path`。[#2288](../pm/PM07/workers/sing-box-2271.md#普通-vless-grpc-静态导出-2288) 接同次普通 `type=grpc` 与字符串 `service_name`，复用标准 URI `type=grpc&mode=gun` 与原 Xray JSON 投影（network=grpc、multiMode=false、非空同值 serviceName；空串原语义省略并保持空）。前导 / 在固定 Xray 自定义方法语义不同、首尾空白被既有链接消费者 TrimEx 改值，按原标准 URI→JSON 对三格式精确 `compiled.inbounds[0].transport.service_name` unsupported、无附件/URI；其他不支持的 native transport 仍为原字段诊断，不降 RAW。公开地址、端口、当地 SOCKS 端口和当前资格仍由原请求与 Provider 确定。未应用草稿的结果显示“尚未应用”。没有真实已应用修订时，applied 行与原中心代理检查均返回 `no_applied_revision`。 [#2291](../pm/PM07/workers/sing-box-2271.md#普通-raw-tls-所选身份静态客户端下载-2291) 接通普通 RAW native TLS（恰 enabled=true、既有绝对 certificate_path/key_path、无 transport），原同次 Frozen 的选定 member 与 manual/hostname_binding、显式公开 port、SNI/pin 输入保持。URI 原 security=tls/type=tcp/encryption=none、原 sni/fp/显式可选 pcs；Xray JSON 原 URI→同次参数和唯一 proxy，未增加请求/DTO/路由。缺 SNI 和首尾空白的 SNI 按原相应诊断/明确不支持，无 URI/附件；其他 native TLS/transport不降级。固定 Xray26.11.9 无显式 pin 时按默认内置 CA bundle 与服务器名验证；私有 CA/系统信任由客户端另行明确配置。原显式单叶 pin 的匹配是独立信任（不再要求 CA/名称均通过），错 pin 拒绝；不自动补 pin、useSystemCA、allowInsecure 或任何信任/证书文件，不输出服务端 证书/私钥路径。 [#2296](../pm/PM07/workers/sing-box-2271.md#普通-vless-websocket-与-tls-2296) 支持同条件的普通 path-only WS+TLS，原 type=ws/path 与同次 security=tls/SNI/可选 pcs 同时表达，JSON 保 network=ws/wsSettings.path 与原 tlsSettings；同成员、原资格和信任语义/拒绝及原 DTO/Blob 保持。 [#2297](../pm/PM07/workers/sing-box-2271.md#普通-vless-grpc-与-tls-2297) 接同条件的 service-name-only gRPC+TLS，沿原 type=grpc/mode=gun/serviceName（空省略）、security=tls/SNI/可选 pcs，同时保 JSON network=grpc、multiMode=false、原 serviceName 与 tlsSettings；前导 / 或首尾空白仍精确 service_name 不支持并无附件，不降明文或增加信任。 [#2298](../pm/PM07/workers/sing-box-2271.md#普通-hysteria2-与-tls-2298) 复用同一 source/成员/资格，普通 native hysteria2 必需 TLS、udp_timeout="60s"、users.name/password 为同次稳定名/HY2Auth，实际 binding/row protocol=hysteria2；原 hysteria2 URI h3/insecure=0/SNI/可选 pinSHA256、Base64 同 raw 字节、Xray JSON 原 protocol=hysteria/version2/auth/tlsSettings。原 Xray 协议和信任语义、不适用与 no_applied_revision 无附件不变；官方 URI CA/SNI+可选 pin，Xray pin 独立，私有 CA 仅客户端明确另配。

[#1986唯一集合/ZIP合同](../pm/PM15/workers/all-clients-export.md)已实现并由PM独立新p2亲验通过，完整产品和Role终态取#1986。附属 POST `/api/v1/subscriptions/export/all-clients` 接受 `{clients: ExportRequest[]}`：非空、精确ClientID唯一，每项原source/格式/同Node selection/native单选与显式端口保持。C02-F55薄适配F07，按序每项原F09一次，不直接F01/共享source。data为 `{clients:[{client_id,entry_name,result:原完整ExportResult}],artifact:ZIP|null}`；自己的artifact=null则entry_name=null，其他原结果保持。全部原artifact可用才有 `xui-all-clients.zip/application/zip/encoding=base64`，内存标准ZIP成功Close再发布，编号目录加原固定filename，每entry字节等于同次原content。任一selected blocked/unsupported仍读全部Client但整包null，mandatory保cause/零整体结果；无跳过/partial。正常Clients临时集合、完整逐Client预览及同次ZIP Blob，Web只解外层Base64一次不另POST或重建内层文件。完整字段/文件名/失效/最小材料及独立新输入只在新任务；下列原单项/source/身份/限制/消费者信任合同不变。

请求 `ExportRequest` 包含精确 `client_id`、`source`（省略为 `applied`，另一个值为 `saved_draft`）、显式 `format=raw/base64/xray_json`、同一个 Node 的非空不同入站 `selection`；每项显式给 `node_id/inbound_id` 与 `advertised.port`，manual模式另给 `advertised.host` 与适用的 `tls.server_name/pin_sha256/reality_short_id`，hostname_binding模式按上方明确来源规则。IDs 不规范化，源/最终 compiled 端口与用户给出的连接入口分开；完整字段、null/省略、支持子集和安全投影取 [共享合同](../pm/PM15/workers/static-links.md)，完整Base64/批量导入合同取 [#1982唯一任务](../pm/PM15/workers/subscription-file-import.md)。单连接native完整例子与pin边界取 [#1984唯一任务](../pm/PM15/workers/xray-client-json.md)，实现与PM独立正常Clients原Blob直接固定Core两marker已通过，精确证据取该任务。仅xray_json要求恰一selection及显式local_socks_port整数1..65535；省略/null/无效端口或零/多选择在provider读取前INVALID_ARGUMENT400，typed非整数/字符串沿API_BAD_JSON400。raw/base64原多选择与source行为保持，不使用额外可解码本地端口。

HTTP200 common envelope 的 `data` 为 `ExportResult{rows,artifact}`。每行安全显示 source/原记录与读取时间、最终 listen 与 advertised、身份变化/current Binding/中心 B-A/独立 runtime、`status/reasons/uri`；`ok=true` 仅表示评估完成。一次 F01/source 准备，raw 原 F04，base64经F05调F04一次只包完整列表；xray_json经F06表达同次PreparedEndpoint，原标准VLESS/HY2仍F04一次，GECKO/Sudoku/header-custom仅从其final/member及原TLS参数直接构建native，再F08同结果。全部所选 exportable 才有 artifact：raw `xui-links.txt` 为原 UTF8 URI 顺序/LF/末 LF，base64 `xui-subscription-base64.txt` 为该完整字节的 RFC4648 padded Base64、无外层 BOM/折行/末 LF；媒体类型均 `text/plain; charset=utf-8`。native为xui-xray-client.json/application/json、UTF8完整单loopback SOCKS/唯一proxy对象、两空格缩进和末LF；完整content预览及原Blob。所有格式保同source/身份/资格诊断；原标准URI保值，GECKO/Sudoku/header-custom native成功uri可null并明确standard_uri_unavailable，不能清业务blocked或格式unsupported放行；任一所请求格式blocked/unsupported均artifact=null。页面 Blob 使用此同次 content，不另 POST/前端编码；format及本地端口变化也沿原token 隔离迟到旧结果。exportable 可伴 runtime unknown，不代表 Node 已应用/执行。

invalid shape/source/format/ID/endpoint 为 INVALID_ARGUMENT400，malformed JSON 沿 DecodeJSON 为 API_BAD_JSON400，当前 Client/Node 真缺404。无 applied 指针、缺/错 Node 修订、源无成员、unsupported 或已知限制为200行诊断；mandatory SQL/provider 操作失败保原 cause503/500且无 partial，optional observation 仅 safe unknown。applied get-only 不依赖 current Compile，saved_draft 一次原 CompileFrozen 标未应用；无初始化、身份/Binding/策略/账本/snapshot/revision/Task 写或自动 Push/同步。正常route/root/同库原Push/页面及同Blob下载行的v2rayN7.25.4真实Config/ContextBuilder→Xray26.7.28和官方Hysteria app/v2.13.0 Config/client marker已由PM独立亲验；导出只读trace及额外私有CA信任、system-manager隔离限制由唯一任务记录。

#1982 以完整原 Blob 文本直接进入固定原 `AddBatchServers(config,text,"",false)`，导入进程自然退出后的真实SQLite多Profile readback及其中持久导入VLESS原生成/Xray marker已由PM独立新fixture亲验，真实runner退出0。原 consumer 的 HY2 TrimEx/清 ALPN/pin→AllowInsecure 局限、私有 CA 额外信任与 proot/service bridge 范围按唯一任务披露；Base64 只封装，不改原 auth/URI/来源/限制，不启动公开订阅服务或远端刷新。

### C15-F06 附属 REALITY ShortID 生成 HTTP（#1896）

**bodyless POST `/api/v1/security/reality/short-id`** 无Node/target/seed/选项输入，不消费body/query。成功200 common envelope的data为 `{short_id:string}`，真实provider产生8字节随机数的16字符lowercase hex，`Cache-Control: no-store`。缺generator503 UNAVAILABLE；生成失败500 INTERNAL_ERROR且无data、不公开原cause，直接handler方法保provider及writer error，request_id沿原链。C00-F04只绑定函数，C02-F01注册附属handler，route_count40→41；无新Function ID/DB/SSH/保存或应用。

C29-F05经 `ApiClient.generateRealityShortID(signal?)` 只在当前有效VLESS/REALITY表单显式追加一项到ShortIDs编辑。Keep用原列表、Set用当前行、Unset用空列表；原非null非法列表先要求用户明确Set/Unset。保原字符串、空项、重复、顺序及客户端ShortID/其他编辑；现guard保失败、取消和迟到响应隔离。原Submit/local、Save、同库Compile和显式Push各自独立。完整合同、PM独立正常生产SPA/SQLite保存重开/Compile证明及限制取 [唯一任务](../pm/PM06/workers/reality-shortid-form.md#pm-独立验收与交付)；未变provider/renderer/Push只复用#1889应用证明。

### C15-F05 附属 REALITY 配对生成 HTTP（#1892）

新授权 **bodyless POST `/api/v1/security/reality/keypair`**，无Node/target/seed/选项输入；HTTP200 common envelope的data精确`private_key/public_key`两字符串、32字节Raw URL Base64/43字符无填充，`Cache-Control: no-store`。缺generator503 UNAVAILABLE、生成失败500 INTERNAL_ERROR且无配对数据，沿原request_id与cause。C00-F04仅绑定真实security.GenerateRealityKeyPair函数，C02-F01注册附属handler，route count39→40；无新Function ID/DB/SSH/保存或应用。

现C29-F05的REALITY表单经ApiClient.generateRealityKeyPair(signal?)显式消费，将当前有效表单PrivateKey/PublicKey编辑置Set；取消/手改/目标/text/pending/Node/API失效与迟到响应保输入。原Submit/local、Save、同库Compile和显式Push独立；无ShortID/扫描/自动SavePush。真实生成/production DI/REST/异步隔离及PM独立正常embedded SPA/SQLite生成、原Save/同DB重开/Compile/原网页显式Push/官方Core新配对正负控已通过，完整新增合同和限制在 [PM06唯一task](../pm/PM06/workers/reality-keypair-form.md#pm-独立验收与交付)；旧#1889零HTTP说明及已验矩阵仅按历史范围复用。

[#2174 Basic VLESS Encryption](../pm/PM16/workers/vless-encryption-generation.md)复用此原路由及Result，无新增body/query/seed/options或route：成功仅把private_key按固定X25519/native/600s写入当前decryption pending Set，public_key不存Draft或paired store。原Submit/Save/Compile/显式Push保持分离；新生成消费的亲验/交付只取该任务，原provider验收不扩大。

### Client/Binding网页消费与C02-F30冻结（#1801）

C29-F08 `/clients`本次子集消费既有C02-F26 POST与C02-F27按ID GET；Create body的六字段`id/name/email/vless_uuid/hy2_auth/xray_user_stat_identity`均由用户明确填写、原字符串保持，成功200返回六字段及`created_at/updated_at`，重复ID/统计身份真实409。GET无body，缺Client404；已有Create未知字段/decoder接受规则保持。Node list C02-F08只读七字段供Node选择；Draft GET C02-F17提供已保存入站和该Client的独立Binding视图，后者不含凭据且非编译快照。

`POST /api/v1/clients/{id}/assign`的path唯一决定ClientID；body必须是对象，精确三个必填字段`node_id:string`、`inbound_ids:string[]`、`enabled:boolean`。`false`与`[]`有效；三字段缺失/null拒绝，其他字段一律拒绝（含Traffic字段/null、client_id、timestamps或credential），不trim/补Enabled默认。strict只用于新F30。格式/类型API_BAD_JSON400，完整性/额外字段INVALID_ARGUMENT400；provider缺Node/Client404、unavailable503、其他持久失败500，保cause/request_id/common writer error。

成功200的data精确六个snake_case字段`node_id/client_id/inbound_ids/enabled/created_at/updated_at`，来自F04→F16真实事务readback。F16完整替换一Node关联和Enabled、保CreatedAt、更新provider time.Now写入并读回的UpdatedAt；不称SQL时钟、不返回输入冒充持久对象。F04只消费F16，Binding独立于Draft/Traffic；不验证Draft入站/改Document/生成B policy/Push。UI正常选择真实已保存入站；enabled未知引用由已有compile保留真实preview_invalid。

保存只表示中心持久化；本次保存未Push，重开时运行应用未核对，不持久pending或据旧applied推断。C29-F08通过导航进入既有C29-F04重新compile，不新增direct compile/Push调用边。本段 #1801 仅证明创建/完整关联；全局列表/身份 Update 与 B 入口/账本/reset 分别见下列 #1825/#1833/#1811/#1827/#1829 合同；独立Binding删除由#1852接通，partial仍未交。完整路径、合同与生产证明见[PM04任务](../pm/PM04/workers/client-binding-workspace.md)。

### C09-F06 附属 HTTP：只解除指定 Node 的 Client Binding（#1852）

`DELETE /api/v1/clients/{id}/bindings/{node_id}` bodyless，原两个 path 值唯一决定精确目标，query/body 不解析。F06 仅调用原同库 F20 参数化单条 DELETE，不使用 WithTx 编排；成功提交后 HTTP200 common data 精确 `{client_id,affected_node_ids:[node_id]}`，零行404、空输入400、依赖503、SQL/结果失败500，原 cause/request_id/writer error 保留。C02-F03 调用边仅属于附属 HTTP，domain 不依赖 common；无 DecodeJSON 边。

C29-F08 `unassignClient(clientId,nodeId)` 分别 encodeURIComponent 两原 ID，确认显示实际 Client ID/name/email 与 Node ID/alias/host、仅此 Binding。取消不请求；失败/失回包保身份/Binding/B编辑，不自动重试。成功清该 Binding 持久展示，保全局身份选择、其他 Node 及原 assign，显示中心已解除、本次未 Push。显式 Reload/进程页面重开经原 DraftView/List 链读取持久结果，未实现独立 GetBinding；原 Xray/Deployments 导航保持。

disabled/空入站 Binding 同样可删。全局身份八字段/凭据/stat、其他关联、Draft/version/applied、A/B/资格及所有历史/周期/水位/raw/不可变 revision 保持，解绑无 SSH/F12/Task/Apply/Push。原 Compiler 再读当前 Binding 后仅该 Node 排除身份；原显式 Push 后远端才移除，另一 Node 同一身份仍可用。正常嵌入 SPA/SQLite/双官方 Core、失败/重开和真实前后新连接证据及服务管理隔离范围见 [唯一任务](../pm/PM04/workers/client-unassign-workspace.md#pm独立验收与交付)。Binding partial 接口仍未交。

### C02-F28 Client 四字段身份编辑（#1833）

`PATCH /api/v1/clients/{id}` 是新发布入口：path 为唯一 ClientID，非空对象只认精确 `name/email/vless_uuid/hy2_auth`。遗漏保持，显式 null/空字符串/首尾空白/未知字段拒绝；重复同名 key 取最后值，最后 null 无效。不解析/生成/trim 凭据，不接受 ID/stat/timestamps。格式/类型/非对象/trailing 沿 common API_BAD_JSON400，null/{}及语义 INVALID_ARGUMENT400；缺目标404、真实协议 UNIQUE409、unavailable503、其他 SQL/read/commit500，保 cause/request_id/writer error。

成功200 common data=`{client:原八字段Client,affected_node_ids:[node_id ASC]}`；全部实际 Binding 含 disabled，真实无绑定 `[]`。C09-F02 使用同一 C01-F02 WithTx 内 GetTx→merge→UpdateTx→ListBindingsByClientTx，commit 后返回；关联读取失败也回滚，不把未知当空或已提交伪报未保存。稳定 ID/stat/created_at、Binding/A/B/账本/历史/raw 不写。原 Create/Get/List/assign wire 保持。

BuildController 复用同一 transactor/clientRepository 构造 ClientUpdater，BuildRouter 注入 NewUpdateHandler，route count33→34。C29-F08 的独立编辑器单次保存、成功列表刷新与真实回包更新原目标，不清 Node/Binding/B 未提交输入；失败保草稿/code/request_id，失回包保存结果未核对，迟到目标/API/卸载隔离。显示本次实际全部关联节点、本入口未 Push 此保存及后续运行未核对；原 Compile/Deployments 导航供用户显式操作，旧 applied 不证明新身份已采用。原 Compiler 短事务读取持久新身份且统计映射保持；实际 Node 配置只随原显式 Push 变化。精确合同、固定官方 Reference 与生产证明见 [唯一任务](../pm/PM04/workers/client-identity-update.md#pm独立验收与交付)。

### C02-F25 全局 Client 列表与网页选择（#1825）

`GET /api/v1/clients` 是 bodyless 纯读，无业务 query/filter/search/pagination；不 DecodeJSON。C02-F25→C09-F12→C01-F15 经正常 BuildController 的同库 clientRepository 返回全部 GlobalClient，按 ID 升序；HTTP200 common `ok/request_id/data` 的 data 为完整八字段数组，空库 `[]`。每项保持原 Get 的 `id/name/email/vless_uuid/hy2_auth/xray_user_stat_identity/created_at/updated_at`，不造新别名或分页 DTO。provider/writer 错误保原 cause、common code/request_id（unavailable503，其他持久失败500），不返回 partial。

C29-F08 `/clients` 首次、显式刷新及创建成功重读列表；识别行仅显示 ID/name/email，用户明确选择实际 ID 后沿原 getClient 进入身份/Binding/B 工作区。原创建/按 ID/assign/策略入口保持，列表刷新或失败不换目标或丢编辑；迟到列表与目标回包隔离。列表不创建默认身份/Binding/B，不写 Draft、下发限制或 Push，不轮询/自动重试。完整行为、逐文件授权、旧207承接和最小 production 证明见[PM04任务](../pm/PM04/workers/client-list-workspace.md)。

### 网页 Node 添加与 SSH 信任确认

Credential GET/POST/PATCH 的统一安全data恰为id/name/type/updated_at；POST输入仍为name/type/username/secret（secret为原UTF-8字符串，type=password或private_key），成功200。Credential PATCH仍原exact path与可选name/type/username/secret，null/absent/未知字段和原common code/request_id不改；按 [#2003唯一合同](../pm/PM02/workers/credential-invalidation.md#唯一结果与行为合同)，实际type/username变化或显式secret成功提交后，以原context一次NodeRepo.List精确关联并同步逐Node Close，后续正常consumer使用新持久认证。name-only/相同type和username/保存失败不失效；已提交list/close失败保HTTP saved成功并安全warning，不回滚或重试，host trust/独立状态保持，无保存自动SSH test/安装/Compile/Push。Node POST仍精确alias/host/port/credential，成功200的原Go Node字段ID/Alias/Host/SSHPort/CredentialID/CreatedAt/UpdatedAt保持；list仍七字段snake_case。Node PATCH的alias/host/ssh_port/credential_id、缺失/null/未知字段行为不变，不为UI加输入别名。

[#2005 网页凭据 editor 完整合同与独立验收](../pm/PM16/workers/credential-edit.md#pm-独立验收与交付)已接通 C29-F02→原 C02-F74，只以已读安全凭据 exact ID 为目标，name/type 只发变化字段，非空新 username/secret 按原 UTF-8，空替换省略；不 Trim/Base64/defaultroot 或回读 username/secret。无变化/保存前取消零 PATCH，单次 Save 不自动重试。成功消费同 ID 原四字段并真实 list 重读，明确失败保输入和分开的 code/request_id；网络/非法回包 unknown 可能已提交，保输入且不重放，列表重读失败与已保存分列。target/API/显式凭据 Refresh/Cancel/unmount 隔离迟到结果，相关管理在途与 editor 局部互斥；成功/可能提交 unknown 的认证编辑使当前 exact credential 关联 Node 旧 test/challenge/安装前提失效，name-only/明确失败保原有效输入，原 Task 保原 Node 关联。保存不自动 SSH/confirm/bootstrap/Compile/Push；后端 #2003 证明不变，本题PM不同新literal/freshDB-key正常embedded SPA/HTTP/SQLite、真保存失败恢复、全15非空表/schema及同key新Controller/browser实际安全控件已核；新 fresh SSHTest 主动 Close 仅证新持久认证消费。真实PATCH settle前的exactID/source管理锁与迟到success/unknown失效已由实际组件断言覆盖。

[#2007 网页单凭据删除合同与独立验收](../pm/PM16/workers/credential-delete.md#pm-独立验收与交付)已接通 C29-F02→原 C02-F75→C04-F03→C01-F61，原 C02-F71 list 重读保持。用户明确已读安全 ID/name/type 并最终确认，单次 bodyless `DELETE /api/v1/credentials/{encodeURIComponent(exactID)}` 无 query，path 唯一目标；取消零请求。原成功 HTTP200 common data 恰为 `{id: exactID}`，只有真实无 Node 引用才删除该行；真实 FK 引用的私有码 `CREDENTIAL_IN_USE` 经原 common 实际返回 HTTP500 `INTERNAL_ERROR`/generic `internal error`/request_id/无 data，其他真实 SQL 失败同原映射，不能伪称409、回显私有码或追加 common 映射。明确失败保原确认，unknown 可能已提交不重放；成功报告与真实 list/本页创建-NodeEdit-Clone安全 selector 重读失败分列，pending/failed 不消费旧凭据。局部删除/同凭据编辑及相关保存互斥保持到实际 settle，Cancel/目标/重读/API A→B→A/unmount 隔离迟到结果；原管理输入/Task-Node关联/独立 A/history保持。无自动解绑/删Node/级联/新pool失效/SSH/Compile/Push。正常embedded SPA/原HTTP/真实SQLite随交完整，PM本人不同预先literal/freshDB-key亲验25结果/16完整快照/15非空基线表通过：Cancel零写、两种单删、真Node引用原500、真AFTER DELETE abort零partial/原确认显式恢复、同key新Controller-browser两幸存ID/三个实际safe控件与空替换秘密。全schema逐项只允许指定trigger临时增减，50→47行只少三个exact credential行。八组focused/TS/normalbuild通过，typed信任candidate/旧endpoint-version、原Task-Node/独立A及幸存Clone确认/回执/error保持，已删选择才失效。polling六真实诊断与独立0写分列，组件fixture只证交互，原2005/2003证明各自保持。

POST /api/v1/nodes/{id}/test-ssh无body，成功六字段不变；每次显式fresh握手。已记录key/地址变化或legacy endpoint未知时HTTP409：ok=false，request_id，error.code=CONFLICT，error.details={type:"ssh_trust_confirmation_required",node_id,trusted:{endpoint:string|null,algorithm,fingerprint,version:string,confirmed:boolean},observed:{endpoint,algorithm,fingerprint}}。只由Node域adapter安全投影，不改common通用mapper或输出原key bytes/cause/凭据。

新POST /api/v1/nodes/{id}/ssh-host-key/confirm的path为唯一NodeID；body精确四个必填非null字符串expected_version/endpoint/algorithm/fingerprint，由本次challenge回传，version为opaque正十进制字符串。输入缺失/null/类型错/未知字段/尾值400；Node缺失404，依赖/DB错误沿common失败。重新用同源Dialer观察实际current endpoint/key，观察不认证、不运行命令、不写trust；候选必须与用户所见一致。短事务原子校验当前Node host/port和旧trust_version再更新原key/endpoint/confirmed并递增version，保first_seen_at；候选过期或CAS失配409零写入，普通DB失败不接受、不自动重试。成功200 common data={node_id,trusted:{endpoint,algorithm,fingerprint,version,confirmed:true}}，提交后旧pool/in-flight失效；用户仍需显式再次SSH测试，确认不启动Bootstrap。

前向2014迁移保留旧key，endpoint=NULL/confirmed=false/trust_version=1；绝不用nodes当前地址回填为确认或删旧行冒first-seen。现表无trust行才自动记录首次key/current endpoint。已有Node实际endpoint变化与待确认标记在同一Update事务；变回旧地址仍待确认。pool借用/发布校验同DB当前trust，invalidate generation拦截late dial；变更前已借出的命令可能失败/unknown，不撤销或自动重放。

网页新增链仍复用C02-F15精确node_release/core和原九字段getTaskRecord；首版可明确选择已固定v0.1.3/xray/26.7.28，api_address必须用户填写。手动只读本次接受的exact Task ID；关联Bootstrap succeeded/completed才称管理完成，failed与phase=unknown原样显示，kind/payload不解释为新协议。完整目标与最小生产证明见唯一PM02任务；原1813/1815安装、发行和retry_of合同保持。


### 已有 Node 元数据 PATCH #2001

现 C02-F11 已注册于正常 Controller，path 为 exact persisted NodeID；body 的四个可选字段为 alias/host/ssh_port/credential_id，缺失保原值、显式 null 拒绝，不使用 Create 的 port/credential 别名。HTTP200 返回原大写完整 persisted Node `ID/Alias/Host/SSHPort/CredentialID/CreatedAt/UpdatedAt`，common envelope/code/request_id保持；provider做原 Get→presence merge→Update→实际连接变化后 CloseConnection，close失败不撤销持久成功。host/port变更仅原事务改既有trust confirmed=false/version+1；credentialID-only只清pool不改host trust，alias-only保持。

C29-F02 [#2001合同与独立验收](../pm/PM16/workers/node-edit.md#pm-独立验收与交付)已接正常已有Node明确选择/四字段编辑/显式Save；PM本人不同literal/freshDB-key正常SPA三Save/15表schema/同DB-key新Controller-browser控件亲验通过，受影响公共组件/REST/Clone/A/traffic/reset与TS/normalbuild通过。只变化字段，无变化零PATCH；encodeURIComponent原ID，安全既有CredentialView；成功真实列表/管理目标与同DB-key新Controller/browser回读，失败保input/code/request_id且unknown不自动重发。Cancel/目标/重读/API/unmount使迟到Save/凭据响应失效，不称撤销服务器写入。编辑与同目标管理在途互斥，连接或API换源清旧SSH/challenge/安装前提，旧Task原关联保持；新API pending/failed不消费旧目标/凭据，迟到旧列表不恢复，同API刷新/alias-only保持管理输入。只目标变化字段/time及trust两列，15表/schema与Draft/version/applied/身份/Binding/独立A-B/账本/Task/snapshot/templates/credentials/其他Node保持；保存不自动SSH/confirm/bootstrap/Compile/Push，polling原样。唯一新直接边C29-F02→C02-F11，无新API/provider/机制。

### 未使用 Node 受限 DELETE #2009

[PM02完整任务](../pm/PM02/workers/unused-node-delete.md#pm-独立验收与收口) 已接通 `DELETE /api/v1/nodes/{id}`：path为已有exact NodeID，bodyless/noquery，无options/cascade，Web一次encodeURIComponent，Go只native PathValue，不调用C02-F02。C02-F12→C03-F03→C01-F09附属受限DeleteUnused在同DB原tx确认存在、检查原八表加node_observations/node_traffic_history共十来源任意该node_id关联行均无，才唯一Node DELETE并确定commit。原八表为node_drafts/node_revisions/node_client_bindings/node_ssh_host_keys/node_snapshots/node_quota_policies/client_contribution_watermarks/tasks；empty Draft、disabled/empty Binding、unconfirmed trust、offline snapshot、zero A/watermark、历史终态Task都409 CodeConflict。缺失404，依赖503，SQL/tx保原500 INTERNAL_ERROR/generic internal error/cause/request_id及writer error。

成功200原common data恰 `{id: exactID}` 单字段，无deleted/cascade布尔；原general NodeRepo.Delete/schema/common/polling/SSH pool保持。C00-F04同原NodeRepo注入NodeDeleter，C02-F01真实注册该route后52→53，无新Function。正常Nodes明确核ID/alias/host/port最终confirm，一次一次请求、Cancel零DELETE；提交报告与真实list错误分列、当前源pending/failed不能消费旧候选、只删目标相关局部状态失效。sameNode/source与edit-management-Clone源-A-traffic/reset双向互斥到真实settle，取消/刷新/隐藏重开/target/API A→B→A/unmount迟到隔离；失败保原confirm显式恢复，unknown可能提交不自动重放。幸存输入/Clone确认回执/原Task-Node/独立历史保持，无自动解绑/删credential或附属行/远端卸载/新pool失效/SSH-Bootstrap-Compile-Push。完整已使用Node级联仍后继；PM本人不同派工前literal/freshDB-key正常SPA/HTTP/SQLite与同key新Controller-browser独立亲验40结果/19完整快照/15非空表全行列BLOB/schema通过，真实误建/Cancel/单删/emptyDraft-zeroA409/AFTER DELETE先写后ABORT零partial原确认恢复已核。12正常命令exit0，原五Go/七Web按未变代码复用；11条polling诊断与独立其它表0写分列，typedtrust/Task/history不新证SSH/Core/cache。实际input/oracle/source/命令及限制只取本任务。

### C02-F15 管理 Bootstrap（#1813）

`POST /api/v1/nodes/{id}/bootstrap` 只接受 `{ "node_release":"vX.Y.Z", "core":{"type":"xray","version":"26.7.28","api_address":"127.0.0.1:19813"}, "retry_of":"可选旧Task ID" }`。内核和组件有效配对见[固定版本目录](#固定内核目录与安装-2275)。省略 retry_of 表示首次请求。所有提供字段非 null、字符串非空，拒重复/未知/尾随 JSON。API 必须显式 loopback；没有公开 URL/checksum/arch/Agent-path/config 覆盖。Node 及加密 SSH 凭据由原中心存储解析。

固定 PUBLIC `wcyws/xui-releases` 精确tag解析公共metadata commit R，按R读取 `releases/<tag>.json`，与已核GitHub asset size/digest的manifest原字节一致。manifest的合法40位source_commit只声明私有源码H，Plan/Task同时保H与R，不要求相等、不请求私有源码或token；源码仓库继续PRIVATE。不使用latest或target_commitish。Xray 经空 typed Compiler 生成管理配置。sing-box 使用原生无入站管理配置和 loopback Clash API。两者均不写用户、A/B、Draft 或 revision。202 common data为完整queued九字段Task，kind=node.bootstrap；GET原success→succeeded投影保持。浏览器结束不取消执行。payload只保安全资产身份、实际阶段/动作和fresh回执；不含完整配置、SSH凭据或任意stdout。明确失败保真实phase；启动后失联/截断/错配为failed、phase/outcome=unknown，不自动重放。

显式retry_of必须引用同Node、failed、同冻结plan、非unknown Task；retry_root关联原安装marker。只续可证明停止且归属/字节未变的步骤，不归零已有counter。普通重复POST仍拒既有安装，不凭marker成功；共享Dispatcher由Controller在两领域恢复分类后一次启动。完整合同与正式发行/真systemd验收边界见[唯一任务](../pm/PM03/workers/bootstrap-managed-node.md)。

### C08-F06 附属跨节点入站 Copy HTTP（#1962）

`POST /api/v1/nodes/{id}/inbounds/{inbound_id}/copy` 的path为已保存源，body精确必填非null五字段 `target_node_id:string`、`tag:string`、`port:integer(1..65535)`、`default_outbound_id:string`、`binding_defaults:object<clientID,boolean>`。目标须不同；tag非空，目标tag/非零port冲突409。出站明确目标保存ID或空字符串“不建立该映射”，不代表直连。defaults精确涵盖源派生成员中缺目标Binding者，可显式{}；拒绝null bool/缺项/已有或非派生成员覆盖。新增strict仅本入口，原HTTP不改；不是C02-F16 NodeClone。

成功200 common data `{draft,inbound_id,bindings}`，目标Draft与六字段 `node_id/client_id/inbound_ids/enabled/created_at/updated_at` Binding来自同tx真实readback，空成员[]；无GlobalClient凭据/B载体。格式/类型错API_BAD_JSON400，完整性/范围/extra/defaults错INVALID_ARGUMENT400，源/目标保存行或入站缺失404，unavailable503，其余provider code/cause及request_id沿common，外层事务错templates.copy_inbound_failed；失败不假200。

C08-F06同库一次WithTx：纯GetTx/全部ListBindingsByNodeTx→避Document和所有Binding引用分配ID→纯C12-F01→原C10-F02窄tx adapter→C08-F08合并→原C09-F04窄tx adapter→commit。SaveTx/UpsertBindingTx新增显式`*sql.Tx`入口，保原编码/存在检查/时间/readback/error，不拥有事务生命周期；原standalone接口和事务责任保持。新入站与全部Binding任何后段失败均回滚，源disabled也复制引用，目标已有Enabled/关联/CreatedAt保持，新Binding显式bool。

Web `copyInbound`由CrossNodeInboundCopyEditor实际消费，保源local未保存文本、失败参数及秘密隐藏；目标明确重读/编辑/Compile链接走原页面。Profile引用保持但无真实provider仍Compile失败；环境路径复制不部署文件，Copy不Compile/Push/写身份/账本/Task/revision/applied。完整[合同和PM生产验收](../pm/PM15/workers/cross-node-inbound-copy.md)。

### C08-F07 附属跨节点出站 Copy HTTP（#1965 / #2117）

`POST /api/v1/nodes/{id}/outbounds/{outbound_id}/copy` path 为最新保存 source Node/outbound。原 `target_node_id`、`tag`、`dependency_outbound_id`、`dialer_proxy_outbound_id` 四 required nonnull string 保持；仅新增 optional string `download_dialer_proxy_outbound_id`，省略仅等价空下载映射，显式 null 是 INVALID_ARGUMENT，非 string 沿 API_BAD_JSON。无 unknown/aliases/trim。source/target 不同、tag 非空；原六加普通 VLESS service_uuid typed空、RAW/XHTTP/WS/gRPC 对应对象存在（{}有效）、security none 或 TLS/Reality matching 对象。普通 id 缺/null/空等保原 typed presence，不新增完整认证/Compile gate。

source dependency/common dialer/一层 typed `vless.download_settings.sockopt.dialerProxy` 各非空则独立明确目标唯一现存 ID，dependency写ID，两个dialer各从ID取非空唯一精确tag；source空请求空并保原presence，下载非空而新字段省略/空失败。包括原六 inactive VLESS下载arm，不按父transport/penetrate豁免，不创建下载/Sockopt、不递归解释opaque。新ID避全部target ID/default/dependency dangling；新tag避全部target tags、in/out common dialer与所有outbound一层typed download dialer（含inactive/dangling），不改旧值。

200 common data `{draft,outbound_id}`为真实目标readback。JSON语法/类型/非对象/尾随API_BAD_JSON400；原required/null/unknown、optional显式null、同Node/空tag/不支持或坏matching、三引用presence/ID-tag歧义INVALID_ARGUMENT400；缺保存Draft/源对象/映射NOT_FOUND404；保留新tag冲突CONFLICT409；unavailable503。provider code/cause/request_id保持，未知事务失败 `templates.copy_outbound_failed`→INTERNAL_ERROR500；全部失败零结果、零Copy提交，无retry/fake200。

原同库一次WithTx/GetTx→C13-F01完整deep carrier（含id/level/七arms/advanced/download/opaque）→原PatchService(copyDraftTx)仅目标Outbounds末尾append→原SaveTx/readback→commit。只target document/draft_version/updated_at且版本+1，不初始化缺Draft、不写身份/Binding/A-B/Task/revision/applied/key；原GET初始化准备另列。Web取view.draft saved source、保source local/失败三参数，原目标六字段独立Save、同DB-key新PID-profile实际控件/full12 Compile及Inbound Basic显式副本ID路由。旧模板四参数pure caller未传下载覆写保原值，template独立six gate不扩。仅append、不补Freedom/自动route；canonical排序可能改变implicit default，原提示保持。完整合同、证明/生命周期与defaultFreedom集合缺口取[唯一本题](../pm/PM15/workers/cross-node-vless-outbound-copy.md)，[#1965](../pm/PM15/workers/cross-node-outbound-copy.md)仅原六历史证明；无新Core/网络/Push/applied结果。

### C27-F05 已保存 Draft JSON/YAML 附属 GET（#2243，保原#2237）

`GET /api/v1/nodes/{id}/draft/export` 仅精确保存 Node path ID、空body；可选唯一 `format=json` 或 `format=yaml`，无query保原JSON。未知参数/重复format/空值/坏编码/裸问号或非法path/body在provider前400；未装配503。原same-DB一次WithTx→GetTx→encoding/json完整六字段；YAML直接复用该JSON以固定yaml.v3 v3.0.1 Node转换，不先转float。完整 `node_id/draft_version/document/created_at/updated_at/last_applied_revision`、全部typed/default/inactive/nested arms、精确整数/长小数/指数、raw_patch presence/null和列表次序以原保存typed语义为准；不初始化、身份投影或Compiler。缺行404、坏存储/事务/JSON或YAML编码500，保原cause和common安全code/message/request_id，失败零附件，无空成功。

200直接返回原格式bytes，无成功envelope；JSON `Content-Type: application/json; charset=utf-8` / `attachment; filename=xui-node-draft.json`，YAML `Content-Type: application/yaml` / `attachment; filename=xui-node-draft.yaml`，两者均no-store、正确Content-Length、非空X-Request-Id。C02-F03仅错误，C02-F54仍DD；原GET/105 route registry不新增。C29-F04 `exportNodeDraft(nodeId,signal?,format?)` 成功只取原response.blob；两按钮共用原pending/abort/来源代际，四未保存texts及未提交Basic form完整保持。一次真实Save→两附件HTTPbytes=file→各窗口全schema/table/row/BLOB零写→同DB-key新ControllerPID/Chromeprofile无另Save再下载的W/PM不同输入首结果及限制见 [唯一任务](../pm/PM14/workers/draft-yaml-export.md)。JSON导入已由#2239独立accepted，原POST保持；本题不包含YAML导入/Core客户端配置或整项备份恢复，首次PM正常PASS不代表正式审查/PR/merge/完整acceptance。

### C27-F06 Draft JSON 附属 POST（#2239）

`POST /api/v1/nodes/{id}/draft/import` 以精确 path 指定既有目标，不接 query；body 是所选 File 的原 JSON bytes，`Content-Type: application/json`，没有 multipart 或 payload envelope。原 common.DecodeJSON 保持单值、typed decoder 和 1 MiB 边界。六字段载体中仅 Document 为替换内容，源 NodeID/Version/时间/applied 不作目标写入依据；两 typed 列表 null 合法，未知非 typed 字段和既有 any/float64 限制不扩。

原一次 WithTx/GetTx 读取目标当前值，将其 Version+1 和完整 source.Document 交原 C10-F03，经 importDraftTx.Save→原 SaveTx 一次 UPDATE/readback 后 commit。缺目标不初始化；保目标 NodeID/CreatedAt/LastAppliedRevision，本次 UpdatedAt 由原数据库 writer 生成。失败外层零 Draft/原 code/cause，无部分成功、重试、Compile、Push 或身份/Binding/A-B/history 写入。

成功 HTTP200/no-store，原 common `{ok:true,request_id,data}` 的 data 为完整实际保存六字段 Draft。path/query 或基础 schema 非法为 INVALID_ARGUMENT400，JSON 语法/类型/空 body/超限/尾随为 API_BAD_JSON400；缺 Draft404、unavailable503，未知存储/事务错误沿原500。解码失败不调用 provider；writer error 保原 join/cause，日志不记录 File/Document/secret。

正常 Xray 的 `importNodeDraft(nodeId,File,signal)` 沿 lossless Draft 解码并核目标 ID。明确 Cancel 零 POST/零 DB/local 保持；成功沿原 action/acceptView/四文本和表单代际接实际保存值。网络结果未知不自动重发，管理员原回读核实际版本。完整 typed/null、正常编辑 Save/14字段 Compile、全独立状态证明及准确未验边界取[唯一任务](../pm/PM14/workers/draft-json-import.md)，JSON 导入不宣称整项备份恢复完成。

### C02-F17 Draft GET HTTP冻结

`GET /api/v1/nodes/{id}/draft` 无 request body，返回真实 `DraftView`（`draft`、`node_clients`）common envelope；单次调用 C10-F01。缺行初始化及 F08 失败保留初始化由 F01 负责，PM00 #1296 已接通真实 router/app，merge `cf1a399b`。

PM16 C29-F08也用该GET读取所选Node已保存入站及完整Binding，GET非原子/初始化边界不变。PM16 C29-F04在现有Xray工作区通过真实持久Node选择消费完整DraftView；node_clients仅只读展示，未配置空态不补Core/API/Profile默认。

嵌套 `document.outbounds[].vless` 的普通上游 `id`/可选 uint32 `level` 与原内部 `service_uuid` 同取既有 typed VLESSConfig，语义见 [#2081 合同](../pm/PM05/workers/vless-upstream-draft.md#冻结输入输出与错误)；入口身份仍来自独立 GlobalClient/Binding，GET 不补认证或应用状态。

### C02-F18 Draft PATCH HTTP冻结

`PATCH /api/v1/nodes/{id}/draft` 的body是对象，可选 `inbounds`、`outbounds`、`core`、`raw_patch`，复用typed Document字段结构；未提供保留，列表完整替换/`[]`清空，Core `{}`保存未配置态，四组显式null拒绝。`raw_patch`为`{"present":true,"value":null}`等carrier，内部absent/null/value与大数文本保持。未知字段沿现有adapter忽略，不映射Version/schema/Traffic Policy/Quota/身份修改。

嵌套普通 VLESS `id` 原字符串与 `level` uint32 沿同一 typed carrier 保存；id/level absent/null 为 nil，显式 level 0 保留，负值/越界/非整数沿原 decoder 坏输入分类。active 普通/内部来源互斥及内部 level 的编译限制取 [#2081](../pm/PM05/workers/vless-upstream-draft.md)，不新增 PATCH 参数、身份层或保存时应用。

`{}`仍由F02保存并递增；新行首次patch为2。成功common envelope的data为实际Draft（`node_id/draft_version/document/created_at/updated_at`，#1789新增持久读取 `last_applied_revision`），错误复用API_BAD_JSON/domain映射及request_id。`NewPatchHandler(DraftPatcher)`消费真实F02；PM00 [#1280](https://github.com/wcyws/xui/pull/1280)已将该PATCH接入真实BuildController/BuildRouter，使用同一已迁移DB/transactor构造repository/service；保存仍不表示Push或节点Apply。精确接口/最小验证见[PM17 F18 task](../pm/PM17/workers/c02-f18-patch-draft-http.md)。

PM16 C29-F04网页仅显式保存改变的四组typed值并重读持久结果；保未提交组、RawPatch presence/null/value和大数number文本，保存不Push、不声称已应用。[#1999当前同Node普通出站删除](../pm/PM16/workers/outbound-delete-form.md#pm-独立验收与交付)已接local consumer并由PM独立正常Save/重开/完整Compile亲验：六候选/单对象最终确认/存活typed ID-tag引用阻止，删除本身零HTTP，原Save才将完整剩余Outbounds交本PATCH。若用户原Basic/Sockopt明确改了引用，Inbounds也按原差异保存；每Save原Version+1，失败保local/code/request_id。无DELETE outbound API、C13-F03新Go service或自动改引用/Save/Compile/Push；local词法保真与原typed持久规范化分开，未Save Validate/Compile仍读旧保存值。

### C02-F19 Draft validate HTTP冻结

`POST /api/v1/nodes/{id}/draft/validate` 使用原 request context/path id，单次调用 `DraftValidator.ValidateDraft`（C10-F05）。body `{}` 用 common.DecodeJSON 空 struct；null/unknown 字段按既有 decoder 接受且无 override 含义，空 body/错误类型/尾随值返回 400 API_BAD_JSON，不调用服务。

成功以及配置失败得到的报告均为 200 common envelope，data 原样 `ir.ValidationReport`：`valid` 与 `findings`，finding 保留 `severity/code/message/object_id/object_type/path`（可选字段按 provider tag 省略）。例如配置失败为 `{"ok":true,"request_id":"...","data":{"valid":false,"findings":[...]}}`；`ok` 表示取得报告，配置是否通过必须看 `data.valid`。成功 warning 原样返回；配置失败仅首个真实 finding，不承诺全错误聚合。

F05 返回 error 且 findings 非空时，handler 运输该配置报告，直接 `HandleValidateDraft` 方法仍返回原 provider error/cause；writer 失败与其 join。error 且无 finding 的读取/事务/服务运行失败走 common error envelope，绝不伪装为成功报告。缺 Draft 404 且不创建；其他沿 common 映射，私有码/未知 500。公共 Result/envelope 不改，不新增 API_DRAFT_VALIDATE 错误码；该标识仅事件名。

`BuildController` 复用同一 caller-owned DB/transactor 与 Draft/Client repositories 构造真实 ValidationService，另将与 Preview/Frozen 相同的 typed supplied-tx RelayReader 注入共用 readPreviewSnapshot→buildInput→BuildNodeIR；reader 只读当前保存 link/两端 owned 对象，不用默认伪来源。旧三参 caller 保持，HTTP request/response 不变。注入 `Services.DraftValidator`；`BuildRouter` 已将 `NewValidateHandler(DraftValidator)` 注册到本 POST，生产接线见 [PM00 task](../pm/PM00/workers/draft-validate-composition.md)。Xray 沿原 IR 校验。sing-box 以同次冻结的 Draft 和 Binding 渲染；无 TLS 调用中心固定 `/usr/local/lib/xui/sing-box` 的 `version` 和 `check --disable-color -c stdin`，真实配置拒绝按原 finding 返回，校验器不可用返回 503。普通 VLESS（RAW、path-only WebSocket 或 service-name-only gRPC）使用 TLS 以及普通 Hysteria2/TLS 的固定节点路径引用同源合法编译后，`BuildController` 用 `ConfigureSingBoxNodeCheck(connectionManager)` 注入既有 C05-F04 Run；按同次 nodeID 经保存的 Node/credential/trust，在所选节点核已装固定 1.14.4 的实际 native 架构摘要和版本、`check --disable-color -c stdin` 接原 `compiled.JSON`，不读回节点文件或用中心同路径。实际 official exit0→200 valid=true，exit1→200 valid=false/`singbox.config_rejected`/path=config，未能执行/未配置 runner、SSH/trust/版本或摘要不符、非预期回包等→HTTP503 UNAVAILABLE/零 report/中文未执行目标检查。目标 stdout/stderr 原诊断不回传，保安全 cause。片外不支持字段仍先返回原 finding。两条路径都不保存、初始化、推进 applied 或 Push。[PM17 F19 原合同](../pm/PM17/workers/c02-f19-validate-draft-http.md) · [#2271 证据](../pm/PM07/workers/sing-box-2271.md#中文中心与冷节点验证)

PM16 C29-F04网页显式POST{}校验中心已保存配置；ok:true且valid:false仍显示配置失败及真实finding（`singbox.config_rejected` 显示官方校验拒绝），不可用清旧通过；普通 RAW、path-only WebSocket 或 service-name-only gRPC TLS 在所选节点、无TLS中心，说明保存后显式校验且仅针对该次后端保存态，不暗中保存浏览器文本、不表示应用。

### C02-F20 Draft compile HTTP冻结

`POST /api/v1/nodes/{id}/draft/compile` 使用path id与request context，一次调用 `DraftCompiler.CompilePreview`。body `{}` 经common.DecodeJSON空struct；null及unknown字段按原生decoder接受但无override含义，空body/错误类型/尾随值为API_BAD_JSON。target/Core/API/raw patch仅来自F06同次保存Document。

`core_type=sing-box` 的普通输入限固定 1.14.4、一个普通入站（原无 flow/encryption 的 VLESS RAW、WebSocket path-only 或 gRPC service-name-only，均可选择 None/TLS；或普通 Hysteria2 version2/Hysteria v2，必需 TLS、原默认 UDP 60s、原 HY2Auth）、一个 typed Freedom 映射至 native direct、显式 loopback 管理地址和现有 enabled Binding。WebSocket 仅支持 matching `transport.Kind=ws` 与 `WS.Path`：显式以 / 开头、URL.Path 和 RequestURI 均保持原值，无 query、fragment、需二次解释的编码或 Host/Headers/PROXY/heartbeat 等高级参数。gRPC 仅支持 matching `transport.Kind=grpc / GRPC.ServiceName` 原字符串（包括空串，其他七字段须中性，非中性或错 arm 返回原字段错误，保原高级草稿）。RAW 的 native 入站无 transport，WS 仅增加 `transport:{"type":"ws","path":...}`，gRPC 仅增加 `transport:{"type":"grpc","service_name":...}`；普通 RAW、path-only WS 或 service-name-only gRPC TLS matching arm 仅一对目标 Node 的绝对 certificateFile/keyFile、空或 encipherment usage，其余高级中性、ServerName 原客户端元数据保留，native 仅增 `tls:{"enabled":true,"certificate_path":...,"key_path":...}`；不读取证书/私钥。片外字段明确拒绝。`data.json` 是同次 native JSON，`core_type` 和 `target_version` 如实返回。字段不支持时返回原 domain error，经 HTTP 映射为 400。无 TLS 官方执行校验由独立 Validate 在中心完成；合法 VLESS RAW、WS 或 gRPC TLS 及普通 Hysteria2/TLS 复用上述所选 Node 的目标侧官校，不能执行时返回 503，不以编译或独立合成测试冒真实目标通过。[#2289](../pm/PM07/workers/sing-box-2271.md#普通-vless-raw-tls-节点证书引用-2289) · [#2271 普通输入](../pm/PM07/workers/sing-box-2271.md#冻结的普通配置) · [#2281 WebSocket 路径](../pm/PM07/workers/sing-box-2271.md#普通-vless-websocket-路径-2281)

普通 VLESS 上游认证仅来自同次保存 `outbounds[].vless.id`/可选 `level`，由原 F06→BuildNodeIR→C17-F03 输出完整 flat settings；普通内部来源保持原 gate，缺/双来源或内部 level 为原 typed 构建/编译失败且无完整产物；#2143 仅同库可信 RelayReader 的准确 owned 对象走专属投影，不放开普通 Copy/Create 的内部来源门禁。完整行为和官方 Core 消费证明取 [#2081](../pm/PM05/workers/vless-upstream-draft.md)，HTTP 不改写最终 JSON，不生成或借用入口认证。

成功200 common envelope，data为CompileDraftResponse，顶层 `node_id/core_type/target_version/api_address/config/json/client_identities/inbound_bindings/outbound_identities/service_identities/relay_outbounds/warnings/validation/trace`；`json`以RawMessage返回最终JSON对象，其余provider值与嵌套类型不重塑，不base64、不重编译。缺Draft404且不建行；其他错误沿common映射，私有码/未知错误500，直接方法保留provider/writer cause。API_DRAFT_COMPILE是事件标识而非新错误码。无保存/version/applied/Push。PM00 [#1286](https://github.com/wcyws/xui/pull/1286)已实施并通过独立验收：同一DB/transactor与真实Draft/Client repositories构造PreviewService，经Services注入`NewCompileHandler(DraftCompiler)`并由BuildRouter注册本POST；[tracking #17](https://github.com/wcyws/xui/issues/17)记录合并及生命周期终态。精确合同与验证见[PM17 F20 task](../pm/PM17/workers/c02-f20-compile-draft-http.md)。

#2143 `service_identities` 的嵌套字段原样为 `ServiceID/LinkID/Version/CoreEmail`，`relay_outbounds` 为 `ServiceID/LinkID/Version/OutboundID`；`inbound_bindings` 增加 `ServiceIDs`，`trace` 增加 `service`。Go provider 的 nil/空数组及字段大小写原样运输，不将 service 填入普通 client_identities，不重塑为新的 DTO。

PM16 C29-F04网页显式POST{}预览中心已保存配置的完整后端产物；json由Compiler提供，缺Profile等真实错误保持失败。编辑/保存使旧预览失效，不捏造跨请求源Draft版本绑定，不Push。

### C02-F22 中心 Push 生产入口（#1789）

`POST /api/v1/nodes/{id}/push` 的body必须是空对象 `{}`，null、额外字段或错误类型拒绝；不接受配置正文、Core覆盖或Slot选项。只消费该Node中心已保存的Draft/身份，一次冻结/编译并保存revision、生成匹配七字段策略后才接受Task。缺配置/Profile/A/B等保持provider真实错误，不生成默认输入。

sing-box 编译通过后，中心在创建 revision、读取 Node A/B 或接受 Task 前返回 503 `UNAVAILABLE`。这一拒绝携带 `error.details.reason="sing_box_push_prerequisites"`。部署页用该原因说明本次未创建下发任务，保留原请求 ID，并链接到该节点的已保存草稿供再次校验。其他错误沿原映射。[#2271 实际入口](../pm/PM07/workers/sing-box-2271.md#同一已存绑定的下发结果)

成功接受返回 **202** common envelope，`data`为已持久的queued Task，`data.id`定位任务、`kind="node.push"`。公共Task九字段仍为 `id/kind/node_id/payload/status/phase/progress/created_at/updated_at`；既有 `GET /api/v1/tasks/{id}` 和必填正整数limit的Task列表读取真实结果，存储success只在HTTP投影为succeeded。浏览器请求结束不取消已接受任务；生产退出收完任务后再关SSH/DB，进程遗留任务标记unknown且不重放。

Push的opaque `payload`保存安全领域结果：`revision_id/outcome/phase/transferred_bytes`，有事实时附 `ssh_exit_code/receipt/observation/error_code`。接受时outcome为queued；只有本次node/revision/running/Core和完整限制/成功阶段配对才得到applied并更新中心标识。真实Node失败保原安全 `apply/enforcement/recovery?/failure_phase` 及候选partial，不被恢复结果覆盖；Task为failed，失败不清用量/修改Draft。

回执丢失、截断或错配时执行原有一次真实 snapshot，并保存本次待核 revision 与观察/错误。若同次 SSH/CLI 关联的完整 `runtime_confirmation` 匹配私有 plan 的 Node/revision/Core 类型与版本，具有可信 boot/时间/当前 limits 且 section 无错误，调用原 applied writer，保存结果后返回 nil，使 Task 为 succeeded/applied；缺证仍为 failed/unknown。真实失败/partial 不进入确认覆盖，DB/payload 失败保真实 cause。`observation`含读取时间/request_id、requested/running标识、Core/state/status、section_available/section_errors或安全error_code。旧confirmed行或匹配持久标识仍不足确认，不自动重放，也不把opaque payload解释成通用logs/events。正常 ApplyReceipt 与现场确认分开保存，不伪造 receipt/stages。当前合同、生产证据和 system-manager 隔离边界见 [#1823 task](../pm/PM09/workers/runtime-confirmation.md)，原回包证据仍见 [#1789 task](../pm/PM07/workers/center-push-1789.md)。

### 中心已应用读取（#1789）

既有 `GET /api/v1/nodes/{id}/draft` 的 common data中 `draft.last_applied_revision` 返回中心持久确认的revision标识，初始空字符串。它与当前 `draft_version/document` 分开；之后的中心保存只更新编辑内容，保持旧applied，成功finalize只更新标识且不覆盖新编辑/时间。PATCH返回同一持久字段，caller不能用保存输入推进它。前向2013 migration保留既有身份，不从旧记录初始化假成功。

本次 Push 的真实整体成功回包，或丢回执后原一次 snapshot 中符合 #1823 完整门槛的当前运行确认，才能调用原 writer 写该标识。上传、exit0、单阶段、恢复、旧 confirmed 行及原五段观察均不充分。不扫描历史 unknown、不自动重放。完整门槛与证据见 [当前 task](../pm/PM09/workers/runtime-confirmation.md)。

### C25-F06 附属默认内核 GET/POST（#2024）

正常 System 从明确持久 Node 读取实际已安装具体 image 包、当前已生成标准 GRUB 菜单及有效默认关系，准确选择 normal full ID 后确认；原 available 列表、包安装及默认设置是不同事实。bodyless/queryless GET 同路径200 common envelope的data为 `KernelDefaultState`：node_id/status/reason?/snapshot、installed、entries、default/next_entry/prev_saved_entry/save_default/observed_at，完整字段只取[唯一合同](../pm/PM13/workers/kernel-default.md)。ready的snapshot来自该次实际输入字节指纹；GET无配置生成/修改、Task、安装或成功缓存。未配GRUB/已知支持外返回200 unsupported和明确reason；缺Node404，依赖503，真实读取失败保原cause/request_id。

POST仅 `{"entry_id":"GET实际full ID","snapshot":"该次确认SHA256"}`，两required非null string；未知/重复/缺项/null/类型/尾随JSON沿原DecodeJSON拒绝，领域不接受命令/路径/自由脚本。原202只表示接受匹配Node/kind的queued九字段Task `node.kernel.default`。同Task/registry/单Dispatcher与共享认证SSH：一次性私有admission→执行前完整候选/输入复核→标准无-o预览→唯一fixed-ID产品drop-in→一次update-grub→实际config/menu/env/image有效回读。real preview/write/generate exits分别保存；set/progress100仅在有效持久默认确认后成立，非0/unknown/partial/回读失败与反馈持久失败保真实事实，最后payload/日志尝试后原runner写终态。

完整grubenv/next/prev/saved和其它菜单/启动参数保持；next_entry仍优先一次，fixed默认取代saved记忆来源，不表示重启、当前运行或固件一定采用。标准旧标题兼容重写行随full ID消失的准确例外只取唯一合同；自定义动态/条件布局不能猜成功。旧queued/running在Dispatcher Start前分类保原selection/已录退出与观察、不重建授权或重放。原Task GET/events/Tasks消费本操作真实标准GRUB双流与安全system来源；System显式刷新真实GET、取消零POST、apt/install/default局部pending至actualsettle，来源/Node含ABA/候选/选择/unmount隔离迟到结果，无自动retry/新日志平台。产品和PM独立亲验/资源终态见唯一任务与[#2024](https://github.com/wcyws/xui/issues/2024)。

### C02-F51 准确内核包安装 #2022

正常System只选当前持久Node/原kernel列表的准确name/version/architecture，列所需依赖/initramfs/标准hooks可能更新启动菜单并最终确认，取消零POST。原POST body恰三个必填非null string，无命令/URL/额外选项；沿common错误与原202 queued九字段Task，kind=node.kernel.install，payload保node_id/package/outcome/实际exit_code或null/真实installed观察/error_code。202只表示接受，浏览器关页不取消，unknown不自动重试。

C25-F05在原TaskCreator/单Dispatcher内接受不可变一次性内存授权，执行前原C25-F04复核Debian12/13完整三字段、固定dpkg native架构。一次共享SSH RunStream固定apt-get -q=1 -y --no-remove --no-install-recommends，Pattern-Only=true及force/downgrade/held选项明确false，仅单参数name:arch=version；允许正常必要依赖/hooks。真apt0后固定dpkg-query完全匹配三字段installed才报告包安装；非0failed保实码，无退出unknown/null，未确认保已知0与观察；部分变化不回滚或重试。沿原SQL/SSE/Tasks source=node.kernel.install；旧queued/running未知分类保已记录事实且不恢复授权。未显式切换默认项/重启，安装不表示运行该内核。完整冻结、官方版本与PM独立生产证明见[唯一任务](../pm/PM13/workers/kernel-install.md#pm-独立验收与收口)。

### C25-F09 明确服务停止与软件包移除 #2046

正常System手工输入准确`.service`及`package:architecture`，明确一个持久Node后准备实际影响，再最终确认。附属GET同services/remove路径仅接受重复`service`/`package` query、无body；每类最多16个不重复目标、合计非空。200 common data为`CleanupPlan{node_id,selection,status,reasons,before,apt_actions,snapshot}`；selection含services和{name,architecture}包列表。before保真实来源/UTC、完整性及服务状态、unit文件存在/实际所选包归属、包身份/版本/状态；apt_actions保全部求解动作。准确支持/管理边界及DTO取[唯一合同](../pm/PM13/workers/provider-cleanup.md)，未支持环境如实unsupported；额外删除或install/configure、已知越界服务影响均blocked且snapshot=null，不自动补目标。GET不创建Task或执行授权。

POST无query，body恰`{services:string[],packages:{name:string,architecture:string}[],snapshot:string}`三个required非null字段，拒绝重复key/目标、未知字段和表达式输入；invalid400、实际缺Node404、unavailable503及其它原common错误保留。成功原no-store/envelope202只接受匹配精确Node/kind `node.provider.cleanup` 的queued九字段Task。snapshot绑定当时Node/目标/实际前态和方案，Task先只读复核并比较；漂移拒绝且零mutation，内存admission只消费一次。

实际前态先持久，再一次标准`systemctl --no-ask-password --job-mode=fail stop`；独立after_stop保存真实inactive/MainPID0/Result success和停止时启用状态保持。stop未确认不卸包。一次固定apt remove在dpkg前用官方V3临时hook校验实际全部动作恰为确认的包身份/版本、只有REMOVE，保原hooks而不输出配置空间；不附带disable/mask/purge/autoremove/upgrade/reboot/强制绕essential-held。包提供unit被移除的after事实与after_stop分列，卸载后的not-found或缺字段按实际包/文件归属解释，不要求保卸载前结构；after.provided_by保原已核包归属快照，当前包状态取after.packages，不把归属快照的旧installed当当前状态。完整执行退出0、stop确认及包/文件完整观察才completed/100；真实非0保变化为failed/partial，缺退出/观察或进程中断保持unknown/null及已取得事实，不自动回滚/重试。

原opaque payload保node_id/selection/snapshot/outcome/exit_code/before/after_stop/after/apt_actions/stages/error_code，沿同DB Task/单Dispatcher/认证SSH及原Feedback/source `node.provider.cleanup`、GET/events/Tasks保存。新进程只将本kind旧queued/running分类unknown，保已有字段/日志，不从payload恢复授权或SSH重放。实现、最小真实材料及必要current/catalog同[PR #2047](https://github.com/wcyws/xui/pull/2047)集成；Worker固定版本材料与PM本人不同预先输入正常生产亲验通过，准确命令、completed/partial100/unknown-null、同DB-key回看不重放及保全/退出见[唯一任务](../pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验)。旧Task/API/资源证明按原版本复用。

### C02-F57 Task 真实事件与持久日志 #2018

正常 Controller 已接 bodyless `GET /api/v1/tasks/{id}/events`，同 TaskRepository 读取九字段当前 Task 和独立日志。`after`可省略为0；提供时为唯一非空十进制非负int64，`Last-Event-ID`提供时优先且同样校验，非法query不因header存在被忽略。初次Task/日志读取成功才打开 `200 text/event-stream`、`Cache-Control: no-store`；bad cursor400、missing404、依赖503、真实查询500沿common envelope及request_id，失败无data。

| event | data / id | 含义 |
|---|---|---|
| `task` | 原九字段DTO，无id | 初次及当前字段变化；success只映射succeeded，不推进日志cursor |
| `log` | 六字段 `task_id,sequence,stream,source,message,created_at`，id为sequence十进制 | Task内有序且严格大于after；sequence为JSON int64，Web保精确十进制string |
| `page` | `{after,more:true}`，无id | 本连接已送1024条日志并关闭，可显式按after接下一页 |
| `end` | `{after}`，无id | 当前Task终态且已读日志排空，订阅结束 |
| `error` | `{code:"TASK_EVENTS_READ_FAILED",message:安全固定文案}`，无id | 开流后真实查询失败，保最后已知业务状态、关闭并由用户显式重连 |

每次最多256条、500ms短查询，不持事务等待；满批先继续排空，连接1024上限可在刚好终页时先回page，下一页读取后end。HTTP/浏览器断开只取消读侧，进程退出取消SSE后沿原Dispatcher/SSH/DB顺序收完。GET不写Task/日志、不SSH/Apply或重放副作用。

TaskLog经前向3008独立持久化，不改旧Task九字段/迁移身份，不补造历史；单条message≤4096 UTF-8 bytes，Feedback输入≤65536并分块，source为task.runner/node.push/node.apt.update/node.kernel.install。#2018真实runner/Push安全system证明保持；#2020/#2022两个明确apt操作分别提供真实stdout/stderr及安全system，复用原逐流UTF-8/URI处理；不开放其他远端source或完整配置/凭据/任意错误。正常 `/tasks` 保最近20列表，精确URL `?task_id=...`详情初读后订阅；显式Reconnect保cursor/记录、Next释放旧页、Read from start归零，同DB/key新Controller/browser保原记录。旧rich listTasks/getTask/watchTask仍unavailable。完整合同、生产材料与PM独立验收见[唯一任务](../pm/PM00/workers/task-feedback.md#pm独立验收)。

### Node 最近完整观察 GET 与生产采集 #2011

`GET /api/v1/nodes/{id}` 的native PathValue是唯一目标，无body/query解码；返回common envelope，data为 `{node, observation, read_at}`。Node七字段snake_case；未采集observation=null，Node缺失404，依赖503，真实存储/解析错误500且保安全request_id/cause，不以空成功掩盖失败。observation含node_id/received_at/schema_version/request_id、五段value/duration_ns/error及可空runtime_confirmation、node_a_cycle；所有64位整数为十进制string，原逐行时间不改。安全字段完整清单取[唯一合同](../pm/PM09/workers/node-latest-details.md)，无原stdout/error文本、配置/证书路径、私钥或boot ID。

原30秒polling复用共享SSH/CLI/Agent/parser，把实际目标完整五段与可空确认的原stdout和中心received_at保存同库node_observations（3007）。先完成原F11及提交后F12，再独立保存；任一阶段失败保各自cause和已提交事实，traffic错误不抹掉其他成功段。正常Nodes明确选择/重读经bodyless GET只读Node与已存观察，精确64位十进制字符串、逐行旧时间、段error/unavailable与历史确认分开呈现；不SSH、不写、不据ok推ready或据旧runtime推当前执行。node_observations与#2065新增node_traffic_history任意行均阻止原受限删除，409不删除附属行。[#2061 Dashboard资源](../pm/PM16/workers/dashboard-node-resources.md)与[#2063计量](../pm/PM16/workers/dashboard-node-traffic.md)按当前卡片逐Node复用同一GET的system/Xray及traffic四scope，原精确整数/单位、逐行updated_at、原received_at及本次read_at分列，沿同一30秒纯读；缺观察/段失败/字段unavailable/读错误分开，不遮中心A、健康/代理或其它Node。没有新接口、SSH、Task或保存，离线旧观察不证明当前ready或执行。

#2048 的 `node_a_cycle` 是独立可缺段，同 `value/duration_ns/error` 形态。value精确九字段 `node_id/reset_policy/plan_id/next_reset_at/last_reset_at/last_committed_at/execution/failure_phase/observed_at`；reset_policy是明确fixed或null，fixed含首UTC时刻及精确十进制string间隔。plan_id是当前/最近关联ID；关闭时当前plan/next为null，保留last/commit/那次execution明确为历史。execution为null/pending/complete/partial/unavailable，failure_phase安全有限值，未发生时间null，不泄路径/SQL/凭据或完整cause。旧缺段未知，畸形仅该段不可消费，成功NodeID在直接read及default raw保存两入口核真实目标；五段/确认及原F11→提交后F12→独立raw保持。历史complete不确认现在在线、同步、施限或可信窗口，GET纯读同库。具体有限规则及独立正常生产证明见 [Node A fixed任务](../pm/PM10/workers/node-a-auto-cycle.md#pm-独立验收与产品收口)。

#2279 的 `sing_box_instance_traffic` 沿同一 `value/duration_ns/error` 形态。成功 value 含 `node_id/source/core_version/observed_at/upload_bytes/download_bytes`，source 固定为 `sing-box.clash.connections`，字节及耗时为精确非负 64 位十进制字符串。保存和读取均校验成功段的 NodeID。节点采样时间与中心 `received_at` 分列。旧 sing-box 观察为 null，其它 Core 缺段，失败或畸形为 `value:null,error:"section_failed"`。列表和详情只读已保存的实例绝对值，中心接收超过 90 秒提示历史。 [实例流量](../pm/PM07/workers/sing-box-2271.md#实例上传下载-2279)

#2292 同份已保存原 `sing_box` 段新增可缺安全 `sing_box_runtime`（无原段省略）：沿 value/duration_ns/error，成功 value 精确 node_id/source:"sing_box"/core_version；duration 为原非负 int64 十进制 string。原受管 native 官方摘要、PID/boot/config/回环地址在内部核，不外泄；同份已解析 management_health bound NodeID/配置 sing-box 匹配真实保存目标（包括原明确 probe_unavailable partial 身份），不借其健康/时间。原失败/畸形为 section_failed、身份未知为 identity_unavailable、明确同份可信运行与成功实例版本/boot不一致为 generation_mismatch，value:null；实例值、原 UTC、错误和原 target guard 独立保持。运行段没有节点 observed_at，不新增或借其它时钟。正常详情/版本面板只读同份 GET，明确来源、时刻未知与原90秒历史，不据安装/保存/旧修订确认当前运行或应用。 [#2292](../pm/PM07/workers/sing-box-2271.md#从已保存观察读取独立运行版本-2292)

### Node 接收观察范围 GET #2065

冻结 v1.1，[唯一合同](../pm/PM09/workers/node-traffic-history.md#范围读dto与错误)。`GET /api/v1/nodes/{id}/traffic-history` 无body，必需RFC3339 from/to、UTC `[from,to)`，limit省略200/显式1..500、可选非空cursor。先验证参数及真实Node，再纯读同库历史；received_at/sample_id升序，以初页最大sample_id固定本次快照和真实keyset续读，next_cursor非空才有后页。空范围200/items=[]；非法范围/游标400、Node缺失404、缺依赖503、真实读取或持久完整内容错误500，common安全error/request_id与no-store保持。结果为node_id/from/to/read_at/items/next_cursor，样本为sample_id/received_at/source/state/node，精确整数与原row updated_at取唯一合同；无raw/内部任意错误。

每份存量raw先原ParseNodeSnapshot，再原observationTargetMatches完整关联校验，最后才投影traffic。解析或完整关联破坏为整体500；成功traffic非空NodeID错目标、原成功confirmation/cycle错目标不能降成正常单行。完整校验通过后：traffic.error非null→traffic_error；否则空traffic.NodeID（原完整校验允许）或非persisted_node_counters来源→source_mismatch/node:null；否则缺node行→node_missing；其它available保三原整数/真实0及row时间。只有合法匹配来源输出source，其余null。接收/行/读取时间分列，当前mode另走原纯GET traffic-policy，历史当时mode未记录；累计/cycle不是区间消费，不回算、不推当前ready/执行。

正常Statistics读取本入口并真实续页，原共用polling独立追加是唯一生产writer；GET不SSH/采集/Task/F11/F12/reset/写入。原生产polling→同库追加→正常Statistics及PM预先不同输入/新DB-key的本人亲验、同库新Controller-browser回读与纯读证据见[本题验收](../pm/PM09/workers/node-traffic-history.md#实际接口材料与-pm-独立验收)。

### 资源与在线身份接收观察范围 GET #2067/#2077

`GET /api/v1/nodes/{id}/resource-history` 无body、成功/失败no-store，resource必需且只system、xray或xray_online；from/to/limit/cursor沿原Node历史的带时区RFC3339/Nano、正规化UTC严格 `[from,to)`、缺省200/显式1..500和真实固定上界keyset规则。原v2 cursor绑定准确resource/Node/正规化范围/初始sample_id上界/最后时间-ID，第三resource不能借用system/xray/traffic/scope/B游标。重复/空/畸形参数或cursor非法400 INVALID_ARGUMENT、Node缺失404 NOT_FOUND、依赖缺失503 UNAVAILABLE、真实SQL/存储时间/完整raw解析或成功关联段目标破坏500 INTERNAL_ERROR/generic无data，内部cause/common request_id保持；不跳坏点或部分成功冒空。

C22-F06/F07先Node.Get，再同库QueryTraffic完整原件→原ParseNodeSnapshot→原observationTargetMatches→既有projectObservation安全映射。system/Xray原nullable字段、单位和精确64位string、section_failed及字段unknown/真实零空保持，traffic独立失败/缺node不遮合法资源。data为 `{node_id,resource,from,to,read_at,items,next_cursor}`，每点 `{sample_id,received_at,section}`；sample_id精确decimal string。system/Xray的section仍 `{value,duration_ns,error}`，原完整合同与证明取[#2067](../pm/PM09/workers/node-resource-history.md#范围-get-与安全数据合同)。

新增xray_online归C22-F07附属GetXrayOnlineHistory，共用同reader/route/root注入；section为 **null**（旧缺段）或 `{value,duration_ns,error}`。成功value恰原安全 `node_id/source/revision_id/core_type/core_version/observed_at/client_ids`，source=xray.stats.GetAllOnlineUsers、Core=xray/26.7.28、原排序去重非nil ClientID数组；不查当前Client/Binding或公开IP/RPC key/boot/路径/认证。duration_ns沿现安全投影精确有符号decimal string、非时钟；error沿原有限 `xray_online.{source_unavailable,not_enabled,unsupported,generation_changed,read_failed,identity_unknown,invalid}`，失败value:null。缺段不造duration，坏可缺段沿原parser invalid形态隔离、其0耗时不冒原成功采样；完整raw/成功目标错误仍整页500。成功client_ids=[]才可信0，null/错误不可用；items:[]仅无接收记录/未采集。原Node observed_at、中心received_at和本页read_at分列，完整wire/材料/PM独立亲验只在[#2077唯一合同](../pm/PM09/workers/node-online-history.md)。

正常Statistics原资源面板共享Node、独立resource/UTC范围/limit显式查询，system/Xray指标及新增“在线 Client 身份”按真实received_at画离散点，完整可读原值/全部ID/来源/三时间和原sample保持。原v2固定上界真续页、失败保已读/cursor/未读完、显式重读新上界与同DB-key新Controller/browser保持；source含ABA/Node/resource/范围/limit/重读/续页/unmount隔离迟到。在线缺错不画0，不连线/平均/去重丢样本、不推持续在线/时长或现在在线。GET不SSH/采集/Task/F11/F12/reset/写入；原writer/schema/调度、Node/scope/B/mode保持。中央B范围及原事件总览见各原合同；跨Node在线去重、自然人数/精确连接及F07缺专属连接/traffic来源部分仍后继。

### 三类scope接收观察范围 GET #2069

`GET /api/v1/nodes/{id}/scope-history` 无body、成功/错误均no-store，native PathValue为唯一Node；scope必需且仅client/inbound/outbound，无别名。from/to必需带时区RFC3339/Nano，正规化UTC且from<to，严格[from,to)；limit省略200、显式数字整数1..500；cursor省略新快照、显式非空opaque续读。重复/空/畸形/错误scope或游标400 INVALID_ARGUMENT；参数/cursor合法后核真实Node.Get，missing404 NOT_FOUND、依赖缺失503 UNAVAILABLE、真实SQL/存储时间/完整parser/目标关联破坏500 INTERNAL_ERROR/generic，无部分成功冒空。原common安全error/request_id及内部cause保持。

同库QueryTraffic按received_at/sample_id升序，初页最大sample_id固定上界，严格最后时间-ID keyset与limit+1判真实下一页。v3 cursor绑定准确scope/Node/正规化from/to/初始上界/最后时间-ID；不与旧Node v1/resource v2/其它scope互用。显式重读新开快照纳入新接收，正常空范围/未采集Node返回items:[]。

data为`{node_id,scope,from,to,read_at,items,next_cursor}`；每点`{sample_id,received_at,source,state,rows}`，sample_id与三原int64均精确十进制string；rows为null或原序数组`[{scope_id,uplink_total,downlink_total,cycle_usage,updated_at}]`。原ParseNodeSnapshot和observationTargetMatches完整校验先行，坏raw/成功关联段错目标仍整页500。通过后traffic.error非null→traffic_error/source:null/rows:null；否则空traffic.NodeID或非persisted_node_counters→source_mismatch/null/null；否则所选原数组nil/null/缺字段→scope_unavailable/source:persisted_node_counters/rows:null；否则available/同source/安全数组（成功空为[]）。node:null不遮合法三数组；不输出raw、任意错误段默认值或内部路径，row/received/read三时间独立。

正常Statistics共享Node、独立scope/UTC范围/limit/显式查询/重读/真续页；从实际已加载available行发现和选择原scope_id，后页新ID加入、旧解绑身份保留，不查当前Binding/Draft过滤历史。选中ID在某available接收点缺行明确缺失/不画点，不补零；成功[]、不可用null、traffic/source错误和HTTP/SQL失败分开。离散点按实际received_at定位，精确表/tooltip保原string/B/row时间；续页失败保原点/原cursor并明确未读完，Node/source含ABA/scope/范围/limit/重读/续页/卸载迟到隔离。client本地cycle非中心B，入出站无新额度，不SUM/差分为区间消费/速率或当前ready/应用/施限。原Node/resource/mode、writer/schema/polling/F11-F12保持。完整材料、固定Reference与PM预先不同输入/新DB-key本人生产亲验只取[唯一scope合同](../pm/PM09/workers/node-scope-history.md)。

### 中央 Client B 正入账范围 GET #2071

`GET /api/v1/traffic/client-history` 为独立 bodyless/no-store 附属入口，完整合同只取[中央B历史](../pm/PM10/workers/client-b-history.md#provider范围读模型和-http)。from/to必需带时区RFC3339/Nano，正规化UTC `[from,to)`；limit缺省200/显式1..500，可选非空独立kind/version cursor绑定范围、初始event上界和最后接收时间-ID。读PM10原F11同tx正新增事件，不读当前Client/Node/Binding/readiness；旧 `/clients/{id}/traffic` 缺当前身份404保持。

安全data为 `{from,to,history_migration_at,read_at,items,next_cursor}`，items仅 `{event_id,client_id,node_id,uplink_delta,downlink_delta,source,source_updated_at,received_at}`；event_id/delta精确decimal string。成功空[]、invalid400、provider缺失503、真实SQL/parse500/generic无partial分别保真，内部cause/common request_id保持。history_migration_at仅本库2017 metadata applied_at的UTC秒精度记录；启用前不回填，接收范围不冒Node发生期/当前cycle或执行。正常Statistics独立历史ID发现/单Client跨Node、已加载小计与本次上界读完合计/显式续页重读，实际材料与亲验只在唯一合同，不在本导航重复冻结。

### Client 最近成功登记 B 同步尝试 GET #2168

bodyless `GET /api/v1/clients/{id}/traffic/sync` 属 C02-F40→C23-F05，只取 native PathValue id/request context；无新别名、业务 query/body 或 DecodeJSON。common envelope/request_id/no-store；空目标400、真实身份缺404、缺依赖503、实际 SQL/解码/关联错500无data并保cause，无记录200且last_attempt=null。

固定 data 为 client_id/center_b/current_target_node_ids/last_attempt/eligibility_comparison/targets_comparison/read_at；last_attempt严格attempt_id/attempted_at/eligibility/target_node_ids/sync/sync_recorded_at/sync_error七键。未知null与真实空[]、原UTC纳秒时刻、原safe资格/逐Node结果保持。两种比较仅指资格内容/候选集合，非全局原子快照、配置版本或当前执行；GET零业务写/SSH/F11/F12/周期/Task/Push/reset，不重放未知。完整DTO、记录次序/错误分工及正常Clients消费者只取[唯一合同](../pm/PM10/workers/client-sync-readback.md#纯-get-与完整-wire)；原traffic/observation/cycle接口保持。

### Client 中心当前 B 与最近持久观察 GET #2016

附属 C23-F05 `NewClientObservationReader(...).GetClientObservation(ctx,clientID)` 与 C02-F40 `HandleGetClientObservation` 已接通 bodyless `GET /api/v1/clients/{id}/observation`，PathValue 为唯一目标，无 query/body 解码，响应及 REST fetch `no-store`。common 200 data 为 `{client_id,center_b:{value,unknown_reason,read_at},nodes:[{node_id,node_alias,binding_enabled,value,unknown_reason,observed_at,received_at,read_at,comparison}]}`，全部字段必含，nodes 保原当前 Binding NodeID 顺序/disabled/真实 []。

`value` 是 `{eligible:boolean,reason:""|"disabled"|"expired"|"quota_exhausted",expires_at:UTC RFC3339Nano|null}|null`；已知 true 对应空 reason，false 保原拒绝 reason。center 未知仅 `client_policy_missing`，不创建策略；Node 缺观察/确认/可用确认/精确Client分别安全原因 `observation_missing/confirmation_missing/confirmation_unavailable/client_missing`，有效 false 确认保 `no_live_window/window_invalid/limits_unconfirmed`。已知 value 的 unknown_reason=null，unknown value=null；已知 null expiry 为无到期。center read_at 是原 getter 判定 now；Node observed_at/received_at 保原时间（缺源 null），read_at 为本次原安全详情读完成，UTC纳秒字符串不经浏览器 Date 重造。

链路为 C09-F07 身份/全部当前 Binding→C23-F12 纯 getter→每 Node C03-F04 原安全持久详情。仅无错误且 confirmed=true 的精确 Node/Client `limits.client_eligibilities` 取三字段，不从 decisions、traffic、running 行、Binding.Enabled 或旧 setter 回执推 B。双方 known 三字段/可空 expiry 的精确 instant 全同才 `same`，任一不同 `different`，任一未知 `unknown`；历史比较不证明现在在线/同步/enforced/applied。缺 Client404、空目标400、缺依赖503、真实DB/完整解析/目标错配原common500，failure无data且保cause/request_id，不把失败变空成功。

正常 Clients 独立 panel 初次/显式 Refresh 一次 GET，loading/empty/known/unknown/error分开，Client/API ABA/卸载迟到隔离，保原其它输入。原 `/traffic` 全历史解绑账本、lossless整数/时间保持；新列表仅当前 Binding。无GET SSH/写/sync/poll/第二库/全局原子读事务；原 parser/poller/F11-F12/Node/执行不改。完整字段、独立输入-oracle、可运行正常Controller/嵌入SPA/同key新进程-browser/完整16表零写零SSH与原poll独立分类以及PM亲验只取[唯一任务](../pm/PM10/workers/client-observation.md)，PM本人独立新literal/DB-key的正常生产、同key新进程-browser、真读失败恢复及完整16表GET零写零SSH亲验已通过。

## 保存配置模板原六类outbound #1988 新两P0inbound #1990

当前普通 VLESS 单出站增量由 [#2119完整合同](../pm/PM15/workers/vless-outbound-templates.md)接续，实现和PM不同预封输入/新DB-key首次独立正常生产亲验已通过；完整实际输入/材料、原Save/新PID-profile控件/full12/全库保全及精确生命周期取该任务/Issue。outbound原六加typed service_uuid为空、RAW/XHTTP/WS/gRPC matching对象（{}有效）、none或TLS/Reality matching对象；id missing/null/empty、level nil/0保原typed presence，不作为Compile认证gate。Create/readSnapshot采用同一单outbound shape；shared supported/nodeProtocols、整份node模板和NodeClone仍原两inbound/六outbound。

outbound安全view仍原十一top/四source字段，只在references增加required boolean download_dialer_proxy_required，false必输出，与dependency_required/dialer_proxy_required精确三bool；protocol增ordinary vless。parent/download环境只命名address/port/interface、TLS/Reality serverName、TLS cert/key file提示，沿原credential URL隐藏，不回显id/auth/privateKey/headers/opaque/payload。inbound仅原dialer bool，node十字段无protocol/references；REST精确validator不放宽。

outbound instantiate保原四required/non-null strings，仅增optional string download_dialer_proxy_outbound_id：省略仅该key视为空；显式null400 INVALID_ARGUMENT、非string400 API_BAD_JSON。三source非空引用分别明确target ID，dependency写ID、common/download在同Tx由各自唯一ID取唯一非空tag；source空对应输入空，不创建download/sockopt。一层下载包括原六inactive VLESS arm；新tag保留全部outbound一层download非空tag含dangling，不修旧值或扫opaque。inbound/node禁止新key含null，type=outbound alias/unknown原拒绝；先keygate再typed。原一次WithTx/current template/target.GetTx/完整pure/原Patch append1/SaveTx/readback/commit，200 data仍精确{template_id,template_version,outbound_id,draft}。source==target可用，不重读source；源Save不追随snapshot，显式Update current再实例化得新值，旧实例和Delete后实例完整保持。只相应Draft三列+1/定义CRUD允许列，其余完整状态保全。

原outbound完整合同见[唯一任务](../pm/PM15/workers/outbound-templates.md)，产品及PM独立新p2正常Controller/SQLite/embedded SPA亲验已通过，精确方法与可运行材料、原记录/15表比较见唯一任务，合并/Role/资源终态取#1988。六API使用正常Controller同DB/TemplateService；#1988时点outbound protocol仅 freedom/blackhole/socks/http/hysteria2/wireguard，当前增加ordinary VLESS及三引用按本节#2119合同。新[#1990两P0inbound](../pm/PM15/workers/inbound-templates.md)实现及PM独立新p2正常Controller/SQLite/嵌入SPA、原Save/Clients、新进程-browser Compile与真实SQL失败已通过（48阶段完整15表/schema，精确结果取新任务），复用原五字段payload/六route/51计数，不新增迁移/版本表/第二真相。普通GET/List/Create/Update data为安全TemplateView：id/name/type/schema_version/version/protocol/source(node_id,outbound_id,draft_version,saved_at)/created_at/updated_at、原两引用required bool和命名环境（当前#2119 outbound恰三required bool）；无payload/完整outbound/用户名密码Auth/secretKey/PSK/pin/opaque dump。普通非敏感环境实际值保留，沿原Copy规则隐藏可能带认证的 `://` 或 `@?#` 字符串，原payload值不改变；路径/地址须由用户确认适用于目标，不探测/部署。原3006/create_templates SQL字节不变，schema_version=`xui-outbound-template/v1`/当前version/source version-time/完整typed配置放原payload，首版1，更新加1，无历史浏览/恢复/同步。

POST `/api/v1/templates` 和 PATCH `/api/v1/templates/{id}` 原outbound完整四字段保持：

```json
{"type":"outbound","name":"HTTP snapshot","source_node_id":"saved-source","source_outbound_id":"http-1"}
```

四字段均required/non-null string，name/source IDs非空，无trim/ID normalize，type只接受outbound。source明确保存值GetTx，缺行不初始化；Create新template ID/version1，Update在同tx读原当前version、重取明确保存source、形成version+1，保ID/created_at。成功HTTP200 common data=实际TemplateView，坏快照/unsupported不fake成功；不接local/payload/finalJSON或手写auth。

新inbound POST/PATCH恰四required/non-null string：

```json
{"type":"inbound","name":"VLESS saved snapshot","source_node_id":"literal-source","source_inbound_id":"literal-vless"}
```

name/source IDs非空无trim，source GetTx恰一个保存入站、仅vless/hysteria2，不读源Binding/GlobalClient。inbound/outbound必须用各自source arm，另一arm即使null/空也mixed拒绝；Update须actual type相同，可显式另选该type内保存源/协议，当前version+1保ID/created_at，不追随源后来变化。新schema=`xui-inbound-template/v1`、首版1、source(node_id,inbound_id,draft_version,saved_at)、完整typed InboundConfig在原payload；safe TemplateView共有字段与outbound相同，但source恰inbound分支、references恰`{dialer_proxy_required:bool}`，无outbound_id/dependency_required。environment只原非空Listen/Sockopt interface/Masquerade type/file directory/普通REALITY target/有序Certificate N certificateFile-keyFile，沿原credential URL隐藏规则，不dump私钥/auth/ECH/headers/content/opaque；原payload完整秘密不改。

GET `/api/v1/templates` bodyless、无filter/query，200 data为实际ID升序混合类型TemplateView[]，空[]；GET `/api/v1/templates/{id}` bodyless，200当前safe view、缺行404。DELETE同路径bodyless，200 data=`{"template_id":"actual-id"}`，缺行404；显式删除仅一模板定义，不回写/删除任何既有实例或关联身份。版本更新和删除后旧实例独立。

POST `/api/v1/templates/{id}/instantiate`：

```json
{"target_node_id":"saved-target","tag":"new-http","dependency_outbound_id":"","dialer_proxy_outbound_id":""}
```

四字段均required/non-null string，target/tag非空；当前仅增optional下载ID。三引用源为空则对应输入必须空，非空各自明确target唯一outbound ID，两个dialer同Tx各取唯一非空tag，不猜字符串同对象。一次原caller-owned WithTx读取事务中实际当前template version和已保存target，首空闲outbound-N避开target IDs/typed default/dependency悬空ID，新tag避开现tag及typed in/out DialerProxy和所有outbound一层download非空tag含inactive/dangling，C13-F01明确原四值及仅存在的download新覆写后原copyDraftTx/Patch仅Outbounds追加一个、Version+1/SaveTx/readback。200 data=`{template_id,template_version,outbound_id,draft}`，Draft为实际保存完整原typed值，网页仅成功摘要/原目标链接而不dump秘密。target可为原source节点，实例化不读source。无第二tx/cache/CAS/retry，失败零result/rollback保cause，无partial。

新inbound instantiate恰六required/non-null字段：五string加JSON integer port1..65535，旧outbound请求不加type，`type:"outbound"`仍属unknown拒绝。

```json
{"type":"inbound","target_node_id":"literal-target","tag":"new-vless","port":24443,"default_outbound_id":"target-route-id","dialer_proxy_outbound_id":"target-dialer-id"}
```

无默认映射须明确`default_outbound_id:""`；源dialer为空则请求空，非空则独立选target唯一outbound ID取唯一非空tag，default是ID/dialer是tag，不猜同字符串或克隆依赖。入站arm不能带dependency，旧arm不能带port/default/type，缺type不猜新arm。一次原WithTx读current template/type/version、target已有Draft和全target Binding只读集合含disabled/悬空，occupied避所有入站ID与全部Binding InboundIDs，首空闲inbound-N；newtag/非零port沿#1962冲突规则。C12-F01完整深副本只给新ID/tag/port/default，必要dialer仅覆写返回独立副本，原copyDraftTx/Patch只传完整Inbounds追加一个、原SaveTx/Version+1/readback一次。无source/member/身份读写、Binding writer或第二tx；200 data恰`{template_id,template_version,inbound_id,draft}`，不含outbound_id/type，版本来自事务实际template。缺保存行真实失败不初始化，失败零result/cause/rollback，旧所有配置/Binding Enabled/成员/非零A-B/history/applied/Task/snapshots保持。

新arm required/null/unknown/mixed/type不符/空值/port范围错400 INVALID_ARGUMENT；port string/小数/超Go int或原JSON结构错400 API_BAD_JSON；缺template/source/target/源inbound/dialer target404 NOT_FOUND。明确default ID只沿#1962目标存在性规则，缺目标为400 INVALID_ARGUMENT，不额外校验歧义/修复其他坏配置；仅dialer所选ID歧义、tag空/重复/引用条件错同400。目标inbound新tag或非零port冲突409 CONFLICT；seam缺503 UNAVAILABLE、SQL/坏snapshot/internal500 INTERNAL_ERROR安全message，原cause/request_id保留无data。

按选中arm先核key集合再解其typed值；旧outbound valid JSON的unknown key无论值类型均保持INVALID_ARGUMENT，不因新增共享DTO预解码改变旧错误边界。

common envelope为200 `{ok:true,request_id,data}` 或失败 `{ok:false,request_id,error:{code,message,...}}`。缺字段/null/unknown或type值不符400 INVALID_ARGUMENT，顶层null按missing，非对象/字段JSON类型/坏JSON400 API_BAD_JSON；缺template/source/target/reference404 NOT_FOUND，歧义/引用条件/协议400 INVALID_ARGUMENT，新tag保留冲突409 CONFLICT，不可用503 UNAVAILABLE，SQL/internal500 INTERNAL_ERROR安全message、原cause与writer error保留但不回显配置。bodyless三个API不调DecodeJSON，bodyful三个沿原single object/1MiB。

正常Templates真实Node/Draft选择与Create/Update/Delete确认/Instantiate按钮，切换source/target/template/API/Reload/Cancel/编辑使旧选择/结果及迟到response按token失效，失败保输入/code/request_id。成功保存实例后给原Xray目标链接，独立原控件local编辑/Save/同库重开Compile，版本更新/删除不改旧实例。GET Draft自身可先F21初始化空version1后F08失败，初始化不rollback；模板命令仅GetTx缺保存行失败，该读行为独立披露，不称template事务副作用。snapshot/local/保存/Compile/运行分开，无自动Push、identity/Binding/账本/applied/Task写、默认Freedom/自动route；Normalize排序可能改变隐式默认出口，用户沿原inbound明确路由。新增inbound成功只摘要新ID/版本与原Xray/Clients链接，不自动导航或覆盖原local；用户原实际控件独立Save、原Clients显式关联已有GlobalClient后，新Controller/新browser同DB-key重开原Compile消费真实UUID/HY2Auth/stat与明确路由。类型变化亦沿原token使旧选择/迟到结果失效；版本更新/删定义不改实例/后来Binding。完整typed/opaque/最大数/presence保全基于实际source.GetTx，不恢复保存前词法，Profile缺provider仍真实失败。原#1990不覆盖整份node；其#1993整份node合同与已通过的PM亲验见下，零Binding已有配置替换由#1997实现并通过PM独立亲验；有Binding覆盖、合并、完整内部VLESS/Relay仍后继；新NodeClone子集取下方#1995，原outbound证明与wire按未变版本复用。

### 整份保存 node 模板 #1993

第三互斥 arm 的完整合同与可运行 caller input/oracle 在[node-templates](../pm/PM15/workers/node-templates.md)。POST/PATCH精确三required/non-null string：`{"type":"node","name":"saved-node","source_node_id":"source"}`；source只原GetTx读取整份xui-draft/v1 Document，不读成员/身份/local。新payload `xui-node-template/v1` 恰schema_version/type/version/source/document，source恰node_id/draft_version/saved_at；独立version1、显式同type Update重读保存source/version+1，Get/List混合三类，Delete只定义，更新/删除不回写实例或后来关联。原两arm/五字段实体/3006 SQL/51路由计数不变。

node安全view恰10个top key：id/name/type/schema_version/version/source/created_at/updated_at/counts/environment；source恰node_id/draft_version/saved_at，counts恰inbounds/outbounds实际长度，environment非nil命名白名单（Core type/version/APIAddress及所属入出站适用环境），原认证URL隐藏规则；无protocol/references/单值ID/document/payload/raw patch/秘密。payload保完整typed/opaque/大数/presence/未选arm/ID/tag/顺序/default/dependency/dialer/ProfileRefs/UI及四组；active源为两P0inbound、原六加[#2121普通VLESS四matching](../pm/PM15/workers/vless-node-reuse.md)；typed service_uuid空、RAW/XHTTP/WS/gRPC matching非nil对象（{}有效）、none或matching TLS/Reality，id missing/null/empty和level nil/0按typed保值，不加Compile认证gate。internal/dual/非string service_uuid/坏matching拒绝，inactive VLESS保值；#1993原六出站亲验仍属原时点。 当前 active ordinary VLESS 的命名安全提示只扩所属 `Outbound N` parent Upstream address/port、present TLS/Reality serverName/Certificate N file，及一层 Download address/port/Sockopt interface/TLS-Reality serverName/Certificate N file；原send_through/common interface只一次，原六inactive VLESS不新增提示。present未选security arm也仅原白名单，认证URL隐藏；无id/service_uuid/password/privateKey/headers/opaque/payload、网络/文件探测，完整秘密仍在typed快照与目标原编辑器。

instantiate精确三required/non-null string：`{"type":"node","target_node_id":"target","api_address":"127.0.0.1:16102"}`；name/source/target/APIAddress原非空不trim，不添地址语法校验，unknown/mixed即使null拒绝。原caller-owned WithTx读current template/已有target GetTx与全部Binding；target仅无入出站/Core全空/RawPatch.Present=false且Value omitted/nil/空白/null、LastAppliedRevision空、所有Binding集合空才允许，disabled/空IDs/悬空记录不能忽略。version不是空态依据；无关Node/A-B/history/Task/snapshot不加条件；missing target404不初始化，已有配置/applied/Binding409零写，不清除/合并。

完整独立Document仅覆写明确target Core APIAddress，其余Core/四组/所有内部引用保值；copyDraftTx+原Patch四完整非nil组→一次SaveTx/Version+1/readback，保target NodeID/CreatedAt/applied，commit后200 common data恰`{type:"node",template_id,template_version,draft}`，无inbound_id/outbound_id。无source读取/Binding writer/第二tx/DB/自动Compile-Push-SSH-Task。输入/类型/未授权protocol400，缺失404，target状态409，坏snapshot沿原500，真实SQL/tx失败500且无partial data/原cause/request_id保持，不回显内部故障或重试。

页面第三类型只Saved Node/source version/target/明确APIAddress、实际counts与命名环境、真实保存摘要/原Xray-Clients链接，原token使type/source/target/template/API/Reload/Cancel/编辑的旧选择及迟到结果失效。用户原控件独立Save、原Clients关联已有GlobalClient后，同DB-key新Controller/browser原Compile实际消费两P0 UUID/HY2Auth/stat与default/dialer；原GET独立初始化、文件/地址/Profile适用性与保存/Compile/运行分开。产品与PM独立51字段全新p2/fresh DB-key的38阶段正常SQLite/Controller/embeddedSPA亲验已通过：CRUD/v1-v2-v3、原Save/Clients关联、新进程/browser实际两P0身份Compile、真实SQL500/no data/request_id/原cause及全15表/schema含非零snapshot零partial/显式retry，相关三Go/REST-page/TS/正常build均exit0；完整输入/oracle/命令与renderer/provider/文件地址适用性只取任务。零Binding已有配置替换由下方#1997实现并通过PM独立亲验；有Binding覆盖、合并、完整内部VLESS-Relay仍后继；新NodeClone子集取下方#1995，原已accepted网络矩阵不重跑。

### 已有配置目标显式整份node模板替换 #1997

只扩原C02-F62→C08-F04 node arm：`{"type":"node","target_node_id":"target","api_address":"127.0.0.1:20117","replace_document":true}`。唯一新selector只接受出现时boolean true；false/null为400 INVALID_ARGUMENT，错误JSON类型为400 API_BAD_JSON。省略仍原#1993三个required/non-null非空string及EmptyDocument/无applied/全Binding空guard，不trim/推断地址；inbound/outbound禁止该selector含null，unknown/mixed原拒绝。200仍恰`{type:"node",template_id,template_version,draft}`，原当前模板与commit后实际保存target，无新身份/策略/action/ID字段。

显式替换允许已有可解码Document/旧applied，但全部ListBindingsByNodeTx集合仍空，disabled/空InboundIDs/悬空行计存在；任一409零写，不清除/匹配/迁移成员，缺saved target404不初始化。F04一次原caller WithTx/current template/readNodeSnapshot/target.GetTx/全Binding只读→完整独立四组仅Core.APIAddress→copyDraftTx/原Patch四非nil组→一次SaveTx/version+1/readback→commit。只target Document/version/UpdatedAt变，原NodeID/CreatedAt/applied/immutable revision及Node/credential/trust、源/template、A-B/身份/账本水位/Task/snapshot/资源保持；无第二tx/DB/provider/迁移/CAS/cache/备份表/自动SSH-Compile-Push。

正常Templates明确新整份替换动作，最终确认展示实际template/target/读到的版本和四组替换/全Binding空/保旧运行；该版本只确认展示，不新增CAS字段。确认前Cancel零写；POST后只本地失效不称事务取消。动作/type/source/template/target/API/Reload/Cancel/编辑/ApiClient或卸载沿原token拒旧确认/结果/迟到response，失败保输入/code/request_id，成功只原真实版本与Xray/Clients链接。用户随后原Xray独立Save/Clients已有GlobalClient关联/同DB-key新Controller-browser原Compile。原cause/500无data/request_id/安全message保持，无自动retry。

完整输入/独立oracle/15 Worker/12 PM路径与现两proof文件新模式只在[node-template-replace](../pm/PM15/workers/node-template-replace.md)。实现与PM本人独立新literal/freshDB-key、替换前完整oracle的正常embeddedSPA必要关键链27阶段已通过：target UPDATE后真实SQL500/原cause/无data/request_id全15表完整schema零partial/显式retry，相关三Go包完整/REST-page/TS/normalbuild exit0。精确产品/Role/Git资源终态取Issue1997/PR1998；不重跑旧accepted CRUD矩阵或新Core/Push专项。原polling含snapshot/Profile/renderer/HY2Auth限制保持。有Binding覆盖/合并、完整内部VLESS/Relay/defaultFreedom仍后继，#1995源A克隆与本题保目标A不同命令。

### 新Node与完整保存Document克隆 #1995

原planned `POST /api/v1/nodes/{id}/clone` 在[#1995唯一合同](../pm/PM15/workers/node-clone.md)已落生产并通过PM独立freshDB-key的26阶段正常Nodes/原Save-Clients/新Controller-browser身份Compile、写后真实SQL500全15表/schema零partial与显式retry；九Go包无skip、REST-page/TS/normalbuild通过，完整输入/oracle/命令与收口取原Issue #1995/PR #1996。path id为同库已有且有保存Draft的source；body精确五required/non-null字段：`{"alias":"new node","host":"127.0.0.62","port":23062,"credential":"existing-id","api_address":"127.0.0.1:17102"}`。前四沿原Node Create wire/validation，原值不trim；APIAddress显式非空，不默认host/port或改旧入口。不收已有target/final Document/source local/identity/secret/reset/deploy选项；unknown/null/missing拒绝，原common一JSON/1MiB保持。

C02-F16只decode→一次C08-F05→common Result。F05一次原WithTx读source Node/saved Draft/可选A，C03-F09在同caller tx核source并原NodeCreator+CreateTx生成新ID/时间，F21 GetOrCreateTx初始化本新target EmptyDocument/version1，caller明确Version2交原F03/ReplaceService+copyDraftTx→SaveTx/readback。F03不建行/增版；F05不C10-F01或身份初始化。完整source typed Document仅覆写明确Core.APIAddress，active两P0inbound、原六加[#2121ordinary VLESS matching](../pm/PM15/workers/vless-node-reuse.md)，inactiveVLESS及四组/ID/tag/顺序/default-dependency-common-download dialer/typed opaque大数/presence/ProfileRefs/UI/配置秘密保值；无临时template或Compile逆建。

source独立A存在复制精确quota_bytes/node_usage_mode，0仍耗尽/missing仍missing；fixed/recent计划/历史不复制，模板替换保目标A与本命令不同；pure Tx helper只中心保存，原显式SetNodePolicy仍保存后同步，同值PATCH亦同步。新Node元数据和Draft envelope全新/applied空；不复制source SSH secret/trust/资源/Client/Binding/B/账本/计数/revision/Task/snapshot，不自动SSH/Bootstrap/关联/Compile/Push。source后续Save/A变动不追随。

commit后HTTP200 common data精确四字段：`node`为原Go-cased `{ID,Alias,Host,SSHPort,CredentialID,CreatedAt,UpdatedAt}`；`draft`为原snake_case完整Draft（newNodeID/version2/document/新数据库时间/last_applied_revision空）；`source:{node_id,draft_version,saved_at}`来自本tx实际保存源；`node_policy:null`或实际新NodeID的精确`{node_id,quota_bytes,node_usage_mode,reset_policy:null}`四键。#2121 Clone REST只接受此四键/null，保原quota/mode/newID校验，缺字段/非null计划/未知字段拒绝，不兼容旧三键；原provider明确清fixed/recent计划且不改共享quota校验。原A GET可读回，quota用lossless DraftNumber，不把中心值当执行结果。失败zero result/HTTP无data/原cause/request_id，SQL后段写/commit失败整体rollback，不自动retry。

缺字段/null/unknown/非法值或未授权active protocol400 INVALID_ARGUMENT，JSON结构/错误类型/尾值400 API_BAD_JSON；source Node/saved row/credential缺404 NOT_FOUND，原ID冲突409 CONFLICT，seam缺503 UNAVAILABLE，SQL/编码/tx500 INTERNAL_ERROR安全message且不回显配置/cause；domain cause与writer错误保留。正常Nodes确认显示source、新五字段与源A实际值/缺失，取消零写，结果摘要与原Xray/Clients链接/列表刷新，失败保input/code/request_id，source/input/ApiClient/cancel/unmount沿原token拒迟到。用户独立原Xray Save/Clients显式已有GlobalClient/同DB-key新Controller-browser Compile；原polling及全15表/schema含snapshot保持披露。零Binding已有配置替换由#1997实现并通过PM独立亲验；有Binding覆盖、合并、完整内部VLESS/Relay/defaultFreedom仍后继，不称全NodeClone已交。

### 正常 Cloudflare 地址记录与代理 #2192

完整字段、Task阶段及最小证明见[#2192唯一合同](../pm/PM12/workers/cloudflare-dns-records.md)。本题沿现hostnames/provider/SecretCodec与唯一Task/Dispatcher，三条新route属于C02-F01附属接线，无新Function/DB字段或迁移。正常Certificates页读取当前记录，明确新建或选exact ID并确认；Save hostname仍只中心，不发CF、不镜像记录。

| 入口 | 输入与真实结果 |
|---|---|
| DNS records GET | path为已有hostname ID；官方zone与saved fqdn关系明确，返回`node_id,provider_id,hostname_id,fqdn,zone_id,zone_name,records,read_at`。records安全投影`id,name,type,content,ttl,proxied,proxiable`；同名非A/AAAA只读。成功空为[]，读取错误不冒空，无Task/写入。 |
| DNS records POST | required `type:A/AAAA,content:对应IP,ttl:整数秒,proxied:显式boolean`；可省`record_id`表示明确新建，给ID则只更新该同fqdn/同type记录的content/ttl/proxied，不变name/type或其它字段。TTL1为Automatic，CF代理规范化的实际TTL与请求分列。 |
| proxy POST | path exact hostname/record ID，required显式`proxied`；执行前官方Get核同ID/name/A或AAAA，唯一sparse PATCH只有proxied，不取第一条记录。 |
| 原Task | POST HTTP202为原queued九字段Task，kind=`cloudflare.dns.upsert`或`cloudflare.dns.proxy`。存储/runner终态为success/failed，现HTTP mapper仅将success表示为succeeded、其它status原样返回，九字段DTO的其它八值（含opaque payload）保持。安全payload分别保requested、before、mutation、observed、read_at、outcome/phase和有限错误/实际CF数值code及HTTP状态，缺事实为null；token不持久到Task/日志或返回。 |

写入与对同ID的独立官方Get完整配对才领域success；明确CF拒绝failed，网络/408/5xx/有效回包缺失或写后读回不完整unknown，保已确认mutation。原通用Task终态不增unknown值，领域未知由payload/phase表示。SDK读写均显式maxRetries0；旧queued/running在原Dispatcher启动前仅分类process_interrupted/unknown，不重新admit/重放。原`/tasks?task_id=...`和同DB/key重开消费持久历史，GET当前记录不以历史成功推现在。

确认显示当前Node/provider/zone/fqdn、new/exact-ID、前态和拟改值，Cancel零POST；目标/API/输入变化及卸载使旧确认/迟到结果失效，pending至POST实际settle禁止重复。原Worker/PM使用不同封存input、新DB-key及本人binary/browser完成正常页双真实CF窗，各8 Task、7完整成功和1真实HTTP400/CF81058拒绝；SDK/normal GET/同key新Controller-browser七字段一致，Cancel/reopen0POST。六个confirmed新IDs全清、两固定名空、原frt/其它旧记录保持、四Controller退出。继任独立核原success→succeeded来源与其余八JSON字段；原SQL直接等式失败保留。本地协议peer故障证据不冒真云，API结果不证明传播/Xray连通，产品/Worker验收与merge取唯一任务/Issue及消息箱。

### 已有 TLS 入站域名/证书绑定 #2204

完整合同、正常界面与最低材料见 [唯一 Task](../pm/PM12/workers/hostname-binding.md)。POST path Node/inbound 是已有目标，body 精确明确选择 `{ "hostname_id": "...", "profile_id": "...", "certificate_index": 0 }`；Index required、非null整数，源必须同 Node且 Profile.HostnameID 匹配，不默认第一 Profile。合法 P0 VLESS RAW/XHTTP/WS/gRPC TLS、HY2 Hysteria2 TLS沿原 validators，None/REALITY/内部Relay不转换。

index<len仅可选Usage空/encipherment的服务端条目，两路径替换保其flags和无关证书；index=len明确追加encipherment条目。F10保存 `advertised_address=FQDN`、`TLS.ServerName=FQDN` 与该明确 Profile的certificate/key文件路径，其他完整配置/空Tag/身份Binding/A-B保持；公开地址不改Listen/Node.Host，入站renderer不输出客户端SNI。现caller-owned TxRunner/GetTx短只读已有Draft结束后，原CreateInbound独立副本恢复原Tag，再原standalone Patch完整Inbounds保存；无跨调用原子性/CAS。

200 common/no-store data 是实际保存后的完整 Draft；input/关联/index错误400 INVALID_ARGUMENT，原JSON错误API_BAD_JSON，真实缺源404、缺装配503、原保存失败code/cause沿common mapper，无伪成功/Task/签发/Push。正常 UI预览/Cancel零POST/确认保存，原同DB-key重开与Compile消费服务端证书；客户端在原export Selection明确 `endpoint_source=hostname_binding` 从同一次所选source取地址/SNI、端口仍本次明确，见上方导出合同。

### 正常 CF XHTTP配置预设 #2201

完整输入输出、精确路径与最小材料只见[#2201唯一Task](../pm/PM12/workers/cfxhttp-preset.md)。本API组合真实保存来源并返回独立typed值，正常Xray明确Add、原Save与Compile为后续独立动作；正常production入口、Worker/PM不同封存输入独立关键路径、完整Compile和固定Core配置接受已通过，准确产品/Role收口取原Task/tracking。

- path Node为明确已保存目标；body的非空 `hostname_id,profile_id` 必须同时属于该Node且Profile关联该hostname，不挑第一Profile。现NodeReader/GetHostname/GetProfile直接读取，不调用Issue/Renew的freeze或解密token。
- body配置值为 `inbound_id,tag,listen,port,default_outbound_id,decryption,flow,path,mode,alpn,min_version,max_version`。ID/tag必填、port整数1..65535、decryption启用且非none、Path非空、Mode明确auto/packet-up/stream-up/stream-one；listen/default/flow可空沿原语义，ALPN有序及TLS版本原值，不隐式补默认。原显式keypair可将X25519/native/600s private profile放临时输入，未Save不持久。
- 200原common/no-store/request_id，data精确 `{node_id,hostname_id,profile_id,fqdn,inbound}`。inbound为完整 `drafts.InboundConfig`：VLESS协议参数、XHTTP Host为保存fqdn、Path/Mode、TLS ALPN/min/max及所选Profile certificate/key文件路径与encipherment用法。直接调用F01/typed转换，不返回单元素Patch或最终Xray JSON；Profile路径为本次配置值，不自动跟随同步或伪造ProfileRefs。
- 明确Add只向当前完整local inbounds尾追加该值，保旧对象及其它三组；原Save按changed groups提交，有inbounds差量时提交完整列表Patch，原no-op Save发送`{}`仍Version+1。身份及Binding由原Clients明确保存，原Basic/XHTTP/TLS继续编辑；同DB-key新Controller/browser和原完整Compile消费保存值。

必要输入/关联错误沿CodeInvalid→400 INVALID_ARGUMENT，JSON类型/格式保API_BAD_JSON，缺保存源404 NOT_FOUND、未装配服务503 UNAVAILABLE，真实reader/keypair错误保原code/request_id。Build不写Draft/身份/Binding/Task、不发DNS/Issue/Renew/SSH/Save/Compile/Push；Cancel/来源切换保原local并使旧结果失效。用户仍须在原Certificates明确DNS/proxy与证书签发安装、Clients关联身份、Save/Compile、部署页显式Push及独立检查CF实际连通；配置接受不确认上述运行事实。F10 已有 TLS 明确绑定由 #2204 独立承接。

### 证书正常入口与 Node 自治 #2127

本分支的生产链由同 DB/SecretCodec/原 Task/单 Dispatcher/共享认证 SSH 装配；完整行为、来源与尚未完成的外部证明取 [唯一产品合同](../pm/PM12/workers/node-certificate-autonomy.md)。正常 `/certificates` 只增加上表九条 REST，策略接收仅是 Issue 内部步骤。原 TLS 控件仍须明确 Save→Compile→Push 消费固定文件，Save/收到/install/当次loaded各自成立。

| 输入 | 当前 wire / 安全输出 |
|---|---|
| provider POST | required 非空 string `name,zone_id,token`；id由本域生成。原codec加密后持久；返回 `id,name,zone_id,has_token,created_at,updated_at`，没有token/密文。GET非nil有序列表，不执行CF。 |
| hostname POST / GET | required `node_id,provider_id,fqdn`，精确核已有Node/provider；保存实体 `id,node_id,provider_id,fqdn,created_at,updated_at`。GET可按真实 `node_id,provider_id` 过滤，无address/proxied/A/AAAA操作。 |
| profile POST / GET | required `name,hostname_id,ca_directory,certificate_path,private_key_path`，optional `account_email` absent/null表示未指定。返回 `id,name,hostname_id,node_id,ca_directory,account_email,certificate_path,private_key_path,created_at,updated_at`；Node来自真实hostname关系，CA明确HTTPS directory、双路径绝对且互异。GET可按真实 `node_id` 过滤。 |
| Issue / Renew POST | required `profile_id`与精确path Node；原common DecodeJSON的unknown策略保持，不加alias。HTTP202返回原queued九字段Task；kind仅 `certificate.issue` / `certificate.renew`。持久payload是本域 `node_id,profile_id,outcome,phase,error_code?,policy,operation`，token仅本进程admission和SSH stdin。 |
| Node certificate GET | `node_id,saved_profiles,installations,installation_error,autonomy,autonomy_error,received_at,read_at,error_code`。经原ReadNodeObservation/snapshot/parser纯读；installations保原F07，autonomy独立，缺源/null/错误分开，不触发签发/补策略或恢复。 |

正常CLI是 `xnode cert policy apply --json` / `xnode cert issue --json` / `xnode cert renew --json`，JSON stdin经canonical AgentConfig的socket和原NDJSON envelope。Policy字段为 `profile_id,node_id,hostname,provider_id,zone_id,token,ca_directory,account_email?,certificate_path,private_key_path`；Receipt恰 `profile_id,node_id,received_at,received`。issue只接 `profile_id`，renew必须明确 `profile_id,force:true`，Node领域strict拒未知/无效required输入，沿原有效失败data/安全error与非零CLI退出语义。

可缺 snapshot `certificate_autonomy` 采用原 `value/duration_ns/error`。value含 `node_id,observed_at,profiles`；每profile含安全 `profile_id,node_id,hostname,provider_id,ca_directory,certificate_path,private_key_path,received_at,last_operation,current_operation,last_check`。OperationResult字段为 `profile_id,node_id,policy_received_at,operation,trigger,started_at,ended_at,outcome,failure_phase?,failure_code?,acme_exit_code,skip_reason?,commit`；commit保本次真实安装/备份路径、是否请求加载、source/revision/boot、施限与恢复，不含key/token/ACME raw。Node error固定 `certificate_autonomy.read_failed`；parser畸形仅该段invalid，安全持久详情错Node时该段null/error。原F07 install LastResult及五段不变，旧操作/PEM/时间不确认当前运行。

旧进程证书queued/running仅记failed/unknown与process_interrupted，不恢复私有admission或重放；丢回包仍unknown，显式纯读核事实。HTTP Task成功拼写继续 `succeeded`，与Node OperationResult的 `success`、内部Task存储 `success`各属原合同，不增别名。

## Node commands

统一走SSH → xnode → `/run/xui/agent.sock` → 注册handler。PM01拥有公共registry，领域PM拥有参数与副作用；不增加Node HTTP。下面列目标消费函数，具体Go方法签名由领域实施保持同等语义。

| Command | Handler/registry | Target | 输入/结果 |
|---|---|---|---|
| `agent.health` | N02-F07 | N01-F04 | 已知健康字段及组件unhealthy可一起成功返回 |
| `snapshot` | N02-F08 | N10-F07 | 原五段及可缺独立扩展（含runtime_confirmation/node_a_cycle/xray_online）→ data.schema_version=snapshot.xui/v1 → 原 CommandResponse NDJSON；保累计贡献、实际配置、字段可用性，ok不代表ready |
| `deploy.apply` | N02-F09 | N01-F03连续owner→N08-F06 | `payload:{"bundle_path":"/absolute/path/bundle.json"}` → 安全 apply/enforcement/recovery?/failure_phase；RunAgent 真实注册，CLI 原 NDJSON/整体失败非零 |
| `runtime.status` | N02-F10 | N07-F01 | 单例 RunningConfigState 或 null；区分未核实 source 与 confirmed running，读取错误按公共 IPC 映射 |
| `traffic.reset` | N02-F12：`xnode traffic reset --json`，stdin精确node_id | N01-F03同owner→N05-F08 | 准确Node A cycle/epoch同事务；当前限制重施加；原失败data保留，[八字段收据](../pm/PM10/workers/node-a-traffic.md) |
| `cert.issue` | N02-F13 | N09-F03 | `{profile_id}` → 安全OperationResult；Node本地产key/DNS-01候选，同owner提交 |
| `cert.renew` | N02-F14 | N09-F04 | `{profile_id,force:true}` → OperationResult；每日检查由RunAgent内部调用同Service的due路径 |
| `system.kernel-list` | N02-F15 | N11-F03 | Kernel list |
| `system.kernel-install` | N02-F16 | N11-F04 | Kernel install |
| `system.upgrade` | N02-F17 | N11-F02 | System upgrade |
| `system.reboot` | N02-F18 | N11-F08 | Reboot |
| `system.command` | N02-F19 | N11-F09 | Custom command |
| `state.export` | N02-F20 | N12-F04 | 空payload → 同owner一致捕获后释放窗口，返回私有包路径与真实切点；压缩在owner外 |
| `state.import` | N02-F21 | N12-F04准备交回 | restore_id/package_path → 当前一致staging并冻结；handler不停止/等待自己的Agent，最终N12-F05离线安装由外层CLI执行 |
| `events.list` | N02-F22 | N12-F02 | Read events |
| `events.ack` | N02-F23 | N12-F03 | Ack events |
| `core.install` | N02-F03薄领域adapter | N07-F02 | CLI 从原 private frozen stdin 准备所选内核的两架构固定 native archive/摘要；Agent 核同 Node/内核/计划/原生架构，原信封返回可信version/path/hash及installed，失败原cause/data保留；下载在连续owner外，零Apply/Stop |
| `core.version-delete` | N02-F03领域adapter | N07-F07 | version → result |
| `traffic.policy.apply` | N02-F03领域adapter | N08-F04 | 独立A额度/mode及明确reset_policy五字段请求（严格旧四字段仍读且保计划）→ 原八字段安全保存/适用/执行结果；B沿独立eligibility命令 |
| `traffic.eligibility.apply` | N02-F03领域adapter | N01-F03连续owner→N08-F04/F01/F05 | 精确六字段 → 独立资格保存/当前source适用性/本次执行事实，详见下方#1809合同 |
| `cert.policy.apply` | N02-F03领域adapter | N09-F02 | 明确Policy → PolicyReceipt；root-only持久收到，RunAgent持立即/24h检查，无timer输入 |
| `system.apt-update` | N02-F03领域adapter | N11-F01 | 无 → exit/stdout/stderr |
| `system.kernel-default` | N02-F03领域adapter | N11-F05 | kernel → result |
| `system.tuning` | N02-F03领域adapter | N11-F06 | preset → result |
| `system.services-remove` | N02-F03领域adapter | N11-F07 | selections → result |

#2063 Dashboard 通过原 bodyless GET `/api/v1/nodes/{id}/traffic-policy` 读取中心当前 A quota/mode/reset_policy；C02-F01附属handler→C23-F01附属GetNodePolicy只读同库Node/A行，缺策略404不创建默认，真实SQL/读取错沿原安全error/request_id。与同份详情的历史cycle分列，0非无限，不计算余额/百分比/当前允许或Node执行；不调用会SSH的 `/traffic`，沿原30秒GET且独立错误可恢复。完整consumer合同见[本题](../pm/PM16/workers/dashboard-node-traffic.md)。

#1811策略GET只读中心，PATCH只认path目标：A `{quota_bytes?,node_usage_mode?,reset_policy?}`；B `{quota_bytes?,enabled?,expires_at?,reset_policy?}`。初建A必须额度/mode、B必须额度/enabled；编辑absent保留；expires_at:null清空到期，#2048/#2050 reset_policy:null明确关闭，quota/mode/enabled的null、unknown或空patch拒绝。quota为非负int64，expires_at保RFC3339Nano并规范UTC。B 在原 caller WithTx 取得写权后消费 GetTx 核当前身份并合并当时 policy/计划/进度，中心保存后 HTTP200/ok=true仅表示保存，sync_error/每Node received与运输错误保留；无Binding不冒执行。完整JSON及错误/三态见[唯一合同](../pm/PM10/workers/explicit-policy-entry.md#5-最小-http三态与网页合同)。

#2048/#2160 `reset_policy` 启用值为 strict union：fixed 精确 `{kind:"fixed",first_reset_at:明确UTC RFC3339Nano时刻,interval_seconds:正整数秒}` 三键；daily/weekly/monthly 精确 `{kind:所选日历类型,first_reset_at:明确UTC RFC3339Nano时刻}` 两键。拒绝缺/null子字段、重复/未知字段、其它kind、非UTC、日历interval（包括0）及fixed非整数。没有默认首时刻/日/星期/间隔，也不从expiry派生。首UTC本身为首界；daily保完整UTC时刻，weekly保首星期/时刻，monthly保原首日/时刻、短月夹末后恢复原日。新增或不同计划首边界须未来；同当前/最近内容可在anchor过去后重复保存或关闭后恢复，不重新起算。原fixed wire/内容ID保持，中心A行前向2015仅当前/最近一个计划；Clone只原quota/mode，清两项plan，设置/关闭不清cycle。完整合同见[#2160](../pm/PM10/workers/calendar-auto-cycle.md#完整行为合同)。

#2050/#2160 B reset_policy 使用同一 strict fixed/daily/weekly/monthly union、UTC纳秒和canonical plan内容ID；仅fixed含正int64秒。只保当前/最近可复用计划，absent/null/current-recent 恢复语义同上；初建 B 仍要求显式 quota/enabled，plan-only 不造默认 B。保存/关闭/不同计划均不清 cycle；manual 保原 Task/admission、不移动自动进度。中央候选只为当前真实 Client，保留 orphan policy/history 不执行；无 Usage 保 null，而 active plan 到期仍提交 progress。Node/Binding/启用/到期/SSH 不过滤中央 cycle；F11/manual/due 沿原成功写提交顺序，多遗漏只取shared LatestDue的一次最新界，迟报新量入当前 cycle，history/lifetime/watermarks/source/raw/A 保持。原正常Start一秒cadence与A离线owner分别持有，不新增scheduler或A+B事务。

`GET /api/v1/clients/{id}/traffic/cycle` 为原 native PathValue 精确 ID 的纯读附属 F40→F05；data 精确十字段 `client_id/reset_policy/plan_id/recent_plan_id/next_reset_at/last_reset_at/last_committed_at/last_cycle/last_failure/read_at`。reset_policy支持上述四kind，日历仅两键；缺 policy/plan 为 null，关闭 active plan/next 为 null而保最近可复用事实；新不同计划未处理的 last 时间 null，最近旧结果仍按原 plan_id 明示历史。last_cycle 为 null或八字段 `client_id/plan_id/reset_at/committed_at/usage_present/sync/sync_recorded_at/sync_error`，sync 原 ClientEligibilitySyncResult safe typed 形状，空 nodes 保空；未真实记录的 sync 和 recorded_at 为 null，仅那次未知，不重清/重放。last_failure 为 null或七字段 `client_id/plan_id/reset_at/attempted_at/reset_committed/phase/code`，commit 三态，phase仅reset/sync/receipt，code对应固定traffic.client_cycle_reset_failed/traffic.client_cycle_sync_failed/traffic.client_cycle_receipt_failed；无原 cause/SQL/stdout-stderr/config/凭据。全部时间 UTC RFC3339Nano，仅fixed interval保lossless int64，未发生时间为 null。

该 GET 核当前身份且 plan/progress/result 来自同一个已提交只读视图；缺身份404、依赖503、真实SQL/parse500，common request_id/no-store/writer与保cause保持。读不调用mutation WithTx/due/F12/SSH/Task/reset；Refresh不写或同步，后台固定检查/default polling独立分类。cycle commit、那次F12和当前执行分开；普通F11/setter/manual F12不改旧周期收据，旧完成不得盖新 plan/boundary。同DB/key新normalController/browser、真实读失败和零写零SSH亲验及完整合同见 [#2050](../pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口)。

`xnode traffic policy apply --json` stdin为精确 `node_id/policy_id/node_quota_bytes/node_usage_mode/reset_policy` 五字段，reset_policy可null，其余必含非null；拒绝重复/未知/尾值。严格旧四字段request和旧三字段received仍读：旧request只更新quota/mode、保已收plan。旧ID是紧凑JSON `[quota,mode]` SHA256；新ID覆盖 `[quota,mode,canonical reset_policy]`，plan ID只关联plan内容而独立于quota/mode。legacy receipt ID与合并已有plan后的持久canonical A ID按实际内容分列，只关联不排序。center sender总明确第五字段；旧Node拒绝时保中心Saved和真实sync失败，不改发旧格式冒已收到计划。

safe data仍精确 `node_id/policy_id/saved/applicability/execution/enforcement/recovery/failure_phase` 八字段，准确匹配本次目标/request ID；Node保存不表示未来到期或Core执行。独立A及唯一当前/最近进度在同库 `traffic.node_quota`/`traffic.node_a_cycle` 原WithStateTx原子关联，无source仍可保存；原Bundle4/7不扩、原Push启动/窗口可信规则保持。公开InitNode只初始化可证明新库的准确Node零counter/空boot，已有库缺行保错误，不改变旧初始化成功语义。

#2160原snapshot的可缺 `node_a_cycle` 九字段不变，reset_policy按同一四kind解码；Controller详情二次安全投影fixed interval为精确十进制string，日历仅kind/first_reset_at两键，绝不输出interval_seconds:0。缺/null/畸形独立段沿原安全unknown/error，不从中心plan补历史或以complete确认当前执行；外层snapshot/traffic.policy.apply route、command、legacy request/received与原其他段保持。

Xray 的 `traffic.policy.apply` 与 `traffic.eligibility.apply` 经 N08-F04 持久化最新策略，再由 N06-F01 评估和 N06-F05 实际执行。已管 sing-box 的管理 .21 接通相同 `traffic.policy.apply`、目标校验和 N08-F04 保存，与部署候选共用现有独占锁。已收 A 回执为 `saved:true/applicability:unknown/execution:unavailable/failure_phase:accounting`，enforcement 与 recovery 为 null，原 CLI 非零并保留与该内容 ID 匹配的失败 data。管理 .22 也接通同一 `traffic.eligibility.apply`，与 A 和部署候选经同一锁及存储核源。A 的计划与周期关联依现入口，B 仅保存同一稳定身份的资格。当前官件缺可恢复计量，执行报告 `accounting/unavailable`。普通配置 Apply 在检查成功后才提交本次匹配策略。 [sing-box 接收、实际限制与版本](../pm/PM07/workers/sing-box-2271.md#已管-1146-节点的线上额度接收)

中心C23-F12 → C05-F04 Run（固定命令与JSON stdin）→ traffic.eligibility.apply；证书 Issue 的原Task handler内策略分支C21-F06 → C05-F04 Run → cert.policy.apply，收到后同handler再执行cert.issue；Renew仅携profile_id/force:true执行cert.renew。没有证书SFTP上传或独立policy REST/Task。系统模板C25-F10在中心解析已选模板后复用system.command，不增加通用执行框架。

### deploy.apply 生产入口（#1779）

CLI 为 `xnode deploy apply --json --bundle /absolute/path/bundle.json`，不带 Core/API/阶段选项。LoadAgentConfig 只从 canonical 文件取 socket；UDS 请求例：

```json
{"schema_version":"command.xui/v1","request_id":"apply-1","command":"deploy.apply","payload":{"bundle_path":"/absolute/path/bundle.json"}}
```

`RunAgent`在同一已迁移Node DB上构造一个连续运行owner，串行承载原Apply service与traffic周期。原service持有本次接收、实际loaded-service binding、应用/必要恢复、来源/记录和Go结果形成窗口；原上传复制为私有不可变 received，所有消费者用同次字节，结束只清自己的临时文件。binary/唯一 config 来自已加载 `xray.service` typed ExecStart 及必要 `/proc` 事实；canonical config/identity/state、明确 service binding、systemctl/busctl 和显式 API 由外部预备，未知/歧义来源拒绝。生产单配置 checker 与固定 service 排除两种 confdir 环境，其他环境/args/公开结果保持。

final response 的 `data` 为：`apply`（原 bundle.ApplyResult 的 nodeId/revisionId/runningRevisionId/core_type/runtimeState/status/stages），`enforcement`（完整候选 quota.ApplyReport），可省略 `recovery`（RevisionID/CoreType/CoreVersion/Core/Enforcement/FailurePhase/Restored），`failure_phase`（真实 RunningRecord 失败阶段，接收/绑定为 read/binding）。报告沿既有 Go exported-field JSON，保 NodeID/RevisionID/Core/APIAddress/CoreBootID/CoreRebuilt/ConfigReplaced/Actions/Recorded/Complete；Core 为 Binary/ConfigPath。候选与恢复报告分开，保真实部分动作和记录；不编码 Plan、原 Bundle、完整配置、认证或策略。

只有实际配置应用、限制、策略/来源与运行记录均确认才整体 ok=true；失败 data 可与 `error:{"code":"node.deploy_apply_failed","message":"Bundle apply failed","context":[{"key":"event","value":"CMD_DEPLOY_APPLY"}]}` 同时存在，ok=false。CLI stdout 原样输出完整单帧 NDJSON，失败随后非零并写安全诊断 stderr；只解析公共 envelope，不重编码 data。真实恢复/record/单阶段成功不能改成整体成功。

sing-box 1.14.4 候选由同一 CLI、Agent 及 ApplyService 独占段核目标；原 VLESS 明文候选保持。[Node v0.1.7-pm07.8](https://github.com/wcyws/xui-releases/releases/tag/v0.1.7-pm07.8) 的 [#2299](../pm/PM07/workers/sing-box-2271.md#普通-hysteria2-资格匹配与-node-正常候选官校-2299) 为同次普通 HY2/TLS 原 native hysteria2，以已核 sing-box manifest 限定严格七字段 policy 解码语境（通用/Xray旧值域和4/7/9 wire不变），使用同库已收 A/mode/B、准确 CycleUsage 与原 F01，按稳定 name 保允许原 password/TLS/60s，A 父拒绝移除业务 inbound，不改上传。check-config 给 revision、正式 version/binary SHA、候选 SHA 和实际 checker exit；check0 仍因计量不可用 apply-config skipped、前后相同 Core boot/config SHA。整体 ok=false、failure_phase=accounting、runningRevisionId 空、Complete=false，无替换/策略/计数/施限/运行记录。缺目标文件官方拒绝保 check 阶段；错 target 在 target 拒绝。[Node v0.1.7-pm07.9](https://github.com/wcyws/xui-releases/releases/tag/v0.1.7-pm07.9) [#2300](https://github.com/wcyws/xui/issues/2300) 接已有普通 VLESS RAW/WS literal path/gRPC service_name（空保留）各 None/TLS，原 transport 两键及 TLS enabled=true/节点绝对证书与 key 三键、原 member name/UUID 保留，只过滤原允许 user，A父拒绝删除原业务 inbound；原高级/片外仍拒绝，目标缺文件实际 check1。[Node v0.1.7-pm07.10](https://github.com/wcyws/xui-releases/releases/tag/v0.1.7-pm07.10) [#2301](https://github.com/wcyws/xui/issues/2301) 同次普通 direct 出站消费：只在显式 dns 时接受 .14 原唯一 local DNS server 与同一个 direct.domain_resolver 的 server=local / 四个精确策略，及 .15 原可选一个正确族具体无 zone、非 mapped/unspecified bind；保该原生值、原仅 route.final 与管理地址，片外 DNS/额外字段仍拒绝；原无 DNS /单独绑定 raw outbounds 不被收紧。 原独占候选/成员、官校阶段/安全返回字段及 accounting 停止不变。中心 Push503、Node .7 默认与 .18 管理包、.8/.9 既验证明保持。[原 Node VLESS 实测](../pm/PM07/workers/sing-box-2271.md#node-正常入口的有效配置检查)

每独立请求Previous=nil，并先终止旧日常窗口；不跨独立调用缓存或制造成功身份。owner只在本人亲历成功Apply/F05或严格原source/当前限制实际受控重建后建立日常窗口，窗口内原样续用F05 Complete。traffic interval只取canonical配置，周期真实Stats/同库counter→当前A/最近B/本地expiry→实际F05；source/API/maps/boot等失配或partial先使收据失效，有效输入最多一次恢复，失败停止未知窗口自动mutation。日常unavailable保持snapshot/独立Apply；退出排空owner/handlers再关DB。该历史片只交traffic子链；#1813另注册health，cert/cleanup/reset不因此交付。前置拒绝保旧文件/策略/计数时，缺证仍可能 unknown/空 running ID，接收/绑定拒绝不造 manifest 或 stages。断连/运输/协议失败及 unknown 不证明完成，也不证明未执行；正常整体回包的中心确认已由PM07 #1789消费，丢回执只在原一次 snapshot 的独立确认满足 [#1823 合同](../pm/PM09/workers/runtime-confirmation.md) 时由 PM07 消费推进 applied，否则 unknown 且不重放；重启/恢复或失效窗口不补原 Push。中心Prepare/Push/Finalize见上述#1789入口；compiler和Bootstrap writer不在Node入口交付。实际核心证据与受控 system-manager 边界见 [#1779 任务](../pm/PM08/workers/node-deploy-entry-1779.md#交付证据)。

### traffic.eligibility.apply 合同（#1809）

Xray 的实现与验收见 [#1809](../pm/PM10/workers/client-eligibility-sync.md#执行与交付证据)，已管 sing-box 的独立资格持久实证见 [#2271](../pm/PM07/workers/sing-box-2271.md#已绑定客户端的全局额度-b)。C23-F12通过现C05-F04 `Run(ctx,nodeID,"xnode traffic eligibility apply --json",stdin)` 发送单个JSON对象；CLI只从canonical Agent config取socket，沿既有forwardCommand核command.xui/v1、request_id和完整NDJSON。命令无动态参数拼接，不使用无stdin的RunStream。

```json
{"node_id":"node-1","client_id":"client-1","policy_id":"<sha256>","eligible":false,"reason":"quota_exhausted","expires_at":null}
```

payload精确六字段全部必填，无别名、未知字段或尾随JSON。expires_at显式null或UTC RFC3339Nano；eligible=true时reason为空，false仅disabled/expired/quota_exhausted。policy_id是Go encoding/json.Marshal默认转义紧凑编码 `[client_id,eligible,reason,expires_at]` 的UTF-8 SHA256小写64hex；时间统一UTC RFC3339Nano，null不变。ID只关联内容，不排序或代表版本。Node核内容ID与同库权威node.id后才保存；相同内容仍重协调，不能凭ID缓存成功。

response data精确为 `node_id/client_id/policy_id/saved/applicability/execution/enforcement/recovery/failure_phase`。applicability为applicable/not_applicable/unknown，execution为complete/not_applicable/unavailable/partial/error；enforcement/recovery显式null或本次实际安全报告。enforcement只含 `node_id/revision_id/core_type/core_boot_id/complete/core_rebuilt/config_replaced/actions/recorded`；actions只含kind/inbound_id/client_id，recorded只含scope(type/id)/allowed/reason。CoreType来自同源实际结果。recovery仅restored、同结构安全enforcement、failure_phase；不带旧收据冒充本次执行。

| 结果 | 含义 |
|---|---|
| saved=true，not_applicable/not_applicable，enforcement=null，ok=true | 同源真实当前成员无该Client；只保存供后续配置使用，不声称限制完成 |
| saved=false，execution=error，failure_phase=save | 保存失败，原资格保持，无F05 |
| saved=true，unknown/unavailable，ok=false | 缺完整 source、策略、binding、API、有效窗口或 owner 已 blocked；已管 sing-box 缺可恢复计量时失败阶段为 accounting。 |
| saved=true，applicable/complete，ok=true | 同源F05本次无错且Complete；实际revision/Core/boot关联，B允许仍受当前A与到期约束 |
| saved=true，applicable/partial或error，ok=false | 保本次已发生动作及安全error；实际恢复才附recovery，恢复成功不升级原失败 |
| 运输/协议/关联失败 | 中心saved未知，received data可空，不推断节点未保存 |

有效失败data与安全error一起保留，CLI原样stdout后非零退出。中心先解有效失败stdout，再校完整envelope与node/client/policy关联，分别保每target事实和安全transport error；某Node失败继续其他候选。不打印原stdin/stdout、认证、完整配置、Plan、原策略、路径或原始stderr/cause。Node内部Go结果保真实F05/recovery/cause。

独立资格保存在同NodeDB精确metadata key，按owner成功保存顺序取最近。周期/Apply/资格请求共用唯一owner；新Push运行替换前用已收资格覆盖对应B种子，仅从未收到独立资格的成员使用匹配Bundle种子，raw wire不变，同effective执行成功后保存。partial沿原至多一次恢复，失败blocked；duplicate可保存却不能解锁或再触发恢复。完整carrier、来源配对、取消与退出合同只在[任务第4–5节](../pm/PM10/workers/client-eligibility-sync.md#4-精确-wire安全返回和最小-carrier)。

## 节点卡与逐入口检查 #2056

| Method | Path | 当前入口与语义 |
|---|---|---|
| GET | `/api/v1/dashboard/nodes` | C28-F02附属HTTP，全部配置Node卡，纯读同库 |
| GET | `/api/v1/nodes/{id}/probe-selections` | 只读本Node持久选择/结果；缺Node404 |
| PUT | `/api/v1/nodes/{id}/probe-selections` | `{selections:[...]}` 显式完整替换；`[]`关闭、null/缺失拒绝，重复入口/错Node/非现有绑定用户400 |
| POST | `/api/v1/nodes/{id}/probe` | bodyless，C02-F14→C03-F07/C22-F08同一真实node.probe Task，202只接受 |

全部沿原common envelope。NodeCard为 `{node_id,alias,management:{state,observed_at},candidates:[{inbound_id,label,client_ids}],selections:[ProbeRecord]}`；管理未可信/超90秒为unavailable，summary原DTO/unknown优先/最早源时间不变，卡片不依赖summary成功。

ProbeSelection为 `{node_id,inbound_id,client_id,advertised:{host,port},tls:{server_name,reality_short_id?,pin_sha256?}}`；REALITY short ID保显式空与未提供区别，不存认证。ProbeRecord为 `{selection,version,next_due,attempt_at,result}`，后两者可null；ProbeResult为 `{selection_version,node_id,inbound_id,client_id,advertised,revision_id,vantage,attempt_at,observed_at,state,reason}`。vantage固定controller；success/failed表示实际HTTPS结果，unavailable/blocked/unsupported表示未能执行/来源限制，读时超12分钟为stale。原安全source reason不回显原config、URI或Core日志。

GET不初始化Draft、不调用SSH/exporter、不新建Task或安排采样。PUT只保存选择，后台首次错开采样；每连接最近attempt后10分钟、至少间隔5秒，失败不立即重试，手动可立即执行并更新下次自动时间。Task原九字段，payload仅本次`node_id/outcome`安全结果，启动分类旧未完为failed/process_interrupted，不重放。失败/未知不伪success；无选择不代表全部入口可用。完整行为、固定客户端/HTTPS目标与正常发行入口见[唯一合同](../pm/PM09/workers/node-health-probe.md)。

## 数据与状态责任

- Snapshot：PM09定义node身份、采集时间、字段可用性、实际配置标识与系统历史样本；PM10贡献包含稳定node/user、来源、累计及已入账进度。B 重置后的离线迟报按中心收到时间计入新周期，可能占用新周期额度。
- PM09轮询保存事件后ACK；历史样本供图表，B只由PM10账本入账。部分字段unavailable、节点offline和整个provider缺失分开显示。
- 编辑器用模型helper构造配置值，经Draft PATCH/Replace保存；绑定由PM04处理，全局身份保存给出本次真实关联范围与本入口未Push事实；原Compile读取持久新身份，旧applied不证明新身份运行。
- 重启/恢复后按当前限制生成有效用户或强制重协调；节点A耗尽限制全部业务用户，管理链继续可用。
- DD启动由C26-F01拥有完整Task编排；持久阶段只证明已发生事实，显式resume重新核目标、信任、包与当前资格，只接确未执行且本次获准的后续，不从payload重建执行许可或重放已完成动作。安装环境SSH不等于目标系统完成。
- 共享Bundle包含schema、node、本次配置标识、Core类型/配置与匹配策略；结果含实际配置标识、阶段和真实应用/恢复状态。中心只在真实applied后推进状态。
- Dashboard `/summary` 当前readiness子集与最终聚合能力分开报告；本目标表不声称任务列表、额度、部署等端到端已实现。

## C02-F21 Draft Diff HTTP 冻结

bodyless GET 的 path 是唯一 Node 目标，无 Document/identity/Core override、不调 DecodeJSON。正常 Controller 同库复用 PreviewService/repository，经 Services.DraftDiffer 注入注册；现 Xray 工作区 `diffDraft(nodeId)` 只发一次显式读取，保本地未保存文本，不自动保存/Push。

200 data 为 `DraftDiff{node_id,status,current,applied,changed,business_changes,json_changes}`。`compared` 有双方 Node/version/历史 revision ID/时间与布尔 changed；`no_applied_revision` 明确 applied/changed null，空数组不代表无差异。变化方向历史→当前，结构化 operation/path/before/after 保 missing/null、大数文本和数组顺序，业务另含 section/object_id。完整字段/比较语义只在 [PM17 task](../pm/PM17/workers/draft-applied-diff.md#diffservice-与两层差异)。

缺 Draft/revision404 NOT_FOUND、错 Node历史409 CONFLICT；generic invalid400/unavailable503、真实编译/私有码沿现common通常500 INTERNAL_ERROR，保request_id/safe details/cause。历史读取不重编译或补全；Diff不初始化/保存、改身份/策略/applied、生成revision/Task或SSH/Push。中心last_applied只证明最后确认，不证明Node此刻运行，当前侧是后端已保存内容而非浏览器未保存文本。

## 公共 wire 字段

HTTP 沿已有 common response：`ok`、`request_id`、成功 `data` 或失败 `error {code,message,details?}`。领域DTO由提供方定义，HTTP handler不泄露内部cause。Task至少可按返回的 `task_id` 定位；GET返回持久化状态，payload保持领域原值，Task存储旧 `success` 只在对外状态投影为 `succeeded`。

Node request 为NDJSON：`schema_version:"command.xui/v1"`、`request_id`、`command`、`payload`；final response 为 `type:"response"`、`request_id`、`ok`、成功 `data` 或失败 `error {code,message,context}`。失败 handler 同时返回有效 JSON 时保原 `data`，因此 data/error 可并存且 ok=false；nil response 失败不造 data，有效 JSON null 也保留。成功/version/registry/panic/安全错误映射沿原行为，CLI 按 ok/error 判断整体结果。共享 `internal/contracts/command` wire 不增字段或第二协议，领域payload仍由各命令负责。生产agent.health完成明确inactive检查时成功data保core_healthy=false；取消、无法执行probe、Stats超时/协议错误保partial+cause且ok=false；当前unary实现不等于长任务流式日志已实现。

`snapshot` 的实际返回 `data.schema_version="snapshot.xui/v1"` 版本化整个五段观察；它与请求的 `command.xui/v1` 独立。C22-F03 只接受实际返回的已支持版本，缺/未知版本报错，不以请求版本补齐。五段 `value/duration_ns/error` 保留来源类型、int64 纳秒、null或原错误文本；NodeObservation 与三字段 readiness 分离，解析成功不代表 ready/applied。公共 CommandResponse 信封不变。

[#2075](../pm/PM09/workers/node-online-observation.md)的可缺 `xray_online` 沿同一 `value/duration_ns/error`：成功value含 `node_id/source/revision_id/core_type/core_version/observed_at/client_ids`，source固定 `xray.stats.GetAllOnlineUsers`；#2165限定增加xray/26.9.9@52a412d9，旧26.7.28@5ca6f4b7保持，实际新目标与受限new Agent独立现场已通过，边界取唯一合同。ClientID原值排序去重且成功空为[]。只在原owner亲历安装来源、实际有效flag与同代已核且RPC成功时可消费；旧缺段/未启用/来源缺证/跨代/未知key/RPC失败独立不可用，畸形只隔离本段。安全原因限 `source_unavailable/not_enabled/unsupported/generation_changed/read_failed/identity_unknown/invalid` 的xray_online前缀，内部cause保留，不公开IP/boot/file/API/credential。原polling/同库raw/latest及历史raw自然保段，成功NodeID按完整保存/安全详情共用guard核实际目标；HTTP安全value失败为null、duration_ns为精确十进制string，CLI仍原int64。Dashboard原同份Node detail GET显示列表长度为身份数及原observed_at/received_at/read_at，不跨Node求和冒人数，该#2075来源片不新增endpoint/调度/表；当前每Node在线身份历史由[#2077](../pm/PM09/workers/node-online-history.md)沿原resource-history/Statistics资源面板消费；读取不采集/恢复/改window或blocked，不以RuntimeConfirmation/配额成功作在线定义，新flag不加入原流量/Apply gate。

sing-box .5 的可缺 `sing_box_instance_traffic` 读取已配置 Clash 回环 `/connections` 的 `uploadTotal/downloadTotal`。成功段含 NodeID、固定来源、Core 版本、进程 boot ID、节点 UTC 及两项 int64 字节，失败给 `sing_box_instance_traffic.read_failed` 和 null value。连接明细留在节点，进程 boot ID 留在内部快照。原持久计量仍取 `traffic`，实例绝对值随 Box 重建重新起算，同 PID 也适用。 [实际快照到页面](../pm/PM07/workers/sing-box-2271.md#实例上传下载-2279)

#2143 online 只排除同代可信 service map 精确命中的官方 Core stat key；其它未知 key 仍为 identity_unknown/unavailable，不能按前缀或 UUID 泛化跳过。普通 client_ids 的安全 wire 与原历史观察语义不变。

可缺扩展 `runtime_confirmation` 独立使用 `value/duration_ns/error`；旧缺段 unavailable，扩展畸形或 provider 错误只使确认不可消费，不污染原五段。value 安全字段为 `node_id/revision_id/core_type/core_version/core_boot_id/observed_at/confirmed/reason/limits`，时间 UTC RFC3339Nano。limits 仅含 mode/quota/cycle、ClientID 资格/原因/到期及 scope(type/id)/allowed/reason 决定；#2143 的内部服务决定 scope.type=service，与普通 client 分开，仅继承 Node/入站 A；不含内部 Plan、maps、tag/email、API、配置、二进制路径或认证。缺证使用 no_live_window/window_invalid/limits_unconfirmed，未证明 revision/Core/boot 留空且 limits=null；provider 错误以固定 runtime_confirmation 阶段码导出，内部 cause 保留。完整必填/空值和可消费规则见 [#1823 合同](../pm/PM09/workers/runtime-confirmation.md)。

用户资格payload与返回严格取下方 #1809 六字段命令合同。贡献输入表达稳定node/user、累计来源、累计值及采集信息；精确编码由PM10和PM09统一，不能将未冻结的重置周期行为隐藏为字段默认值。

### Bootstrap CLI 与四资产发行

`xnode agent health --json` 沿 canonical `/etc/xui/agent/config.json` 与 UDS，不接受 Core/API 覆盖。Xray 探针核固定 service active 及同源 API 非 reset Stats。sing-box 管理探针调用显式 loopback Clash `/version`。Agent `--version` 在读取配置前即时退出。

公开 `xnode init --json --node-id ... --agent-binary ... --core-type xray --api-address ...` 写同源 canonical 配置，候选也识别 `--core-type sing-box`。缺 Core/API 时沿旧 init 行为。内部 `xnode bootstrap-managed --json` 仅消费 Controller 冻结 stdin，负责核资产、归属、状态初始化、官方 config check、实际启动和 fresh health/snapshot。`snapshot.xui/v1` 可带独立 `sing_box` 管理观察，含版本、PID、boot ID 和运行 binary/配置 SHA256。该管理入口的业务 revision 为空，traffic unavailable。[#2271 冷节点实测](../pm/PM07/workers/sing-box-2271.md#中文中心与冷节点验证)

`tools/release/xnode/build-artifacts.sh <version> <outDir>` 同head构建linux amd64/arm64的xnode和xnode-agent四资产，以及含source_commit的manifest.json与SHA256SUMS。PM在clean精确实现H运行 `tools/release/xnode/publish.sh <new-vTag> <H>`：仅Contents API新增公共 `wcyws/xui-releases/releases/<tag>.json` 为manifest原字节，取得metadata R→新tag指向R→draft附六资产/API digest核验→公开显式prerelease；不push私有Git对象/源码/历史；真实HTTP→节点自下载验收后PM用 `gh release edit <tag> --repo wcyws/xui-releases --prerelease=false --latest=false` 原资产转正式。禁止替换同tag资产；失败候选保留诊断，新修复用新tag。Worker只代码/构建，不执行发布。

## 正常 WARP 账户参数 #2147

完整 [唯一合同](../pm/PM16/workers/warp-wizard.md#冻结-http-与账户输入输出)冻结两附属入口；接口表不代表生产已经亲验。原 common Result、request_id、Cache-Control:no-store，成功HTTP200 `{account,wireguard}`。account原件为device_id/access_token/private_key/license_key/client_id；wireguard直接复用typed WireGuardConfig，不能把账户token/id放进Document或raw patch。

| 路由 | 唯一业务输入 | 实际动作与错误 |
|---|---|---|
| POST `/api/v1/warp/generate` | 正常JSON `{}`，无业务字段/别名；unknown object字段沿原decoder忽略 | 原C15-F05生成配对/Std Base64后一次固定3x-ui注册POST，返回同次原件/config映射；不再GET另一份配置 |
| POST `/api/v1/warp/import` | 精确三非空白string：`device_id/access_token/private_key`；原值不trim/改编码，无输入别名，unknown object字段沿原decoder忽略 | 一次path-escaped device ID的Bearer GET，无注册/换key/旧账户管理 |

顶层null均400 INVALID_ARGUMENT；import三项missing/null/空白400 INVALID_ARGUMENT；空body/错误JSON/非对象/错误成员类型/尾随400 API_BAD_JSON。服务缺失或上游transport/非2xx/无效或不完整同次配置503 UNAVAILABLE，安全operation/category/status不回显raw body/token/key/device URL；普通内部失败沿原500 INTERNAL_ERROR，无假参数或partial成功。

生成需同次id/token/account license string，配置需至少一实际地址、第一peer真实key/endpoint.host、client_id正好三解码字节；返回v4/32-v6/128、原private key、Base64 reserved、MTU1420、no_kernel_tun=true/domain_strategy=ForceIPv4v6。零DB/SSH/Task/Save/Compile/Apply，ctx只取消本地等待，不承诺远端未注册，不自动重试/轮换/注销。正常向导先Prepare，明确Add才新local，原Save才中心持久；显式账户本地下载、原控件重开/完整Compile、入口IDroute/网页Push-applied/真实WARP分别实证，旧private_key明文typed存储合同不改。
