# #1805 已 Push 节点持续计量与本地限制执行

## 目标、职责与版本

合同 v1，2026-10-03；[任务 #1805](https://github.com/wcyws/xui/issues/1805)、[tracking #715](https://github.com/wcyws/xui/issues/715)、[主线 #1403](https://github.com/wcyws/xui/issues/1403)。Supervisor授权为准；[Reviewer判断](https://github.com/wcyws/xui/issues/1403#issuecomment-5963922647)仅为证据，其虚机/旧网页矩阵建议已由授权修正。

Integrating PM `PM10-1805`，父 `SUPERVISOR`；唯一正式 Worker `WORKER-PM10-1805` 由 PM 创建并独占管理。唯一产品分支 `codex/pm10-node-traffic-autonomy-1805`、唯一产品 PR；基线 `fa5a57da4d9ed16d47ea5d92ddfd70eabbf0a98c`。PM assigned `/work/xui/.worktrees/pm10-node-traffic-autonomy-1805`；Worker assigned `/work/xui/.worktrees/worker-pm10-node-traffic-autonomy-1805`，detached 自本合同提交启动，提交返回PM集成，不建第二实现分支/PR。

PM初始/当前 `gpt-6-astra/medium`：跨域连续独占生命周期、source/Core/API/maps与partial恢复判断复杂。Worker初始 `gpt-6.1-sol/xhigh`：同一结果涉及owner生命周期、配对与真实Core验证，需较深入实现判断；不增加需求/测试范围，不自动降档或为换档重建。真实 thread/turn、启动回执及固定验收记录在本任务证据和tracking，不把创建请求视为Active。

通信只经 `/work/xui/tools/role-mailbox/role-mailbox`，共享箱 `/work/xui/.local/role-mailbox/state.sqlite3`；Worker直接上级 `PM10-1805`，按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)首次核验后 report status。Worker不联系Supervisor或用户，授权/业务冲突报PM；PM向Supervisor解决。正式角色/模型/完成责任只见DELIVERY。

结果是生产 Agent 连续采集、评估并执行已有 A/最近 B/本地到期限制；新 Push 与周期共用唯一 owner，Controller离线继续。不是单独ticker/provider；N01-F03只交traffic子链。#1790/#1794/#1798/#1802不重做。Bootstrap、writer、health/cert/cleanup/reset、完整F12、A/B UI与所有unknown收敛不在本目标；本目标无获准未完成债。

## 唯一读取链与直接依赖

从 `docs/README.md` → 完整USER_REQUIREMENTS/DELIVERY → 本任务；Worker按任务route，不递归旧历史。
PRODUCT完整读“高级配置与用户身份、中心保存与节点应用、两层流量与限制、流量计数清零语义、Core扩展边界、Agent配置合同、Node usage计量模式”；ARCHITECTURE读总体框架、Node组织、单一生成路径、adapter注册与运行限制链、依赖方向。PM01 current、PM08当前领域合同/生产入口/失败恢复、PM10当前领域合同和真实能力/剩余边界为直接合同；历史版本不覆盖本任务。

完整读catalog对应 N01-F01/F03、N02-F09、N03-F24、N04-F05/F10、N05-F01、N06-F01/F05、N07-F04、N08-F06 的CSV/MD与实际调用边，以及API deploy.apply节。现有source/Install/Restore、F01/F05、collector、policy/counter/enforcement/Running repos、GetLoadedCore/boot/Stats及ServeCommands是只读直接provider。代码事实以本树为准；Node production不依赖Controller/compiler。测试可使用既有真实Controller/Compiler生产链。

接线：已交中心HTTP Push→原Compiler/Bundle→SSH/CLI/UDS→现deployment.ApplyProvider注入的唯一owner→原ApplyService；同owner→同源读取/配对→采集→当前评估→Prepare→F05，必要一次真实Restore→Install→F05；snapshot仍读同库。

## 完整输入、输出与连续生命周期


1. **输入必须同源。** 同一已迁移 Node DB 的 Meta `node.id`、RunningRepo、CounterRepo/CounterService、完整 policy reader/store、EnforcementRepo；唯一 canonical AgentConfig 的 Core=`xray`、显式 loopback API 和 traffic interval（现默认 5s，沿现 reader，不加别名/热重载）；真实 `GetLoadedCore` 的 binary/唯一 config/service；来自该节点 immutable received Bundle 的 NodeID/revision/CoreType/CoreVersion/完整认证 JSON/原三 maps 与成员。完整 policy 为普通严格七字段或带可信 Relay 来源的严格九字段（增加成对 service_identities/relay_outbounds 和合法 service_ids）；保严格 null/unknown/duplicate 规则及旧四字段 collection 兼容，不补资格或 quota。
2. **Source 配对是进入窗口的前提。** 原 manifest NodeID 必须等于 Meta；原 Core/type/revision 必须匹配所选来源及实际 binding；当前策略的普通 Client/inbound/outbound 三 maps、协议/成员及独立 service/outbound 关联必须匹配该完整来源。服务只继承 Node/入站 A，不生成普通 Client enforcement/B 贡献；原真实两端 tags 分别计 A，source 普通累计沿原 F11 去重入 B。该直接兼容的实现/验收状态取 [唯一 Relay 任务](../../PM11/workers/normal-reality-relay.md)。当前 `node_usage_mode/node_quota_bytes/client_eligibilities` 的决定与到期沿当前持久策略读取，不能取旧 Bundle 的旧额度/资格作恢复权威。显式 API 还要与该完整 JSON 中已编译的 reserved `xui-api` loopback inbound、Stats/Handler services 和管理路由配对；采用现 `internal/xraymodel/compiler/local_api.go` / `apply_raw_patch.go` 已保护的语义，不让 Node 导入 Controller/compiler，不猜默认端口。运行 generation 的正面证据来自实际安装/完整 F05 或受控重建，PID/argv/boot/文件/用户集只用于检查一致性、发现失效。
3. **一位连续 caller。** `RunAgent` 创建且整个 Agent 生存期拥有唯一运行执行 owner；handler 注入的 ApplyProvider 将请求交给该 owner，周期也在其中执行。owner 在一次仍有效的连续运行窗口内拥有配置/策略/Core/API/限制来源，局部变量保留本窗口原样成功 F05 收据。窗口内下一轮可消费该原样 Complete；这不是释放锁后由任意 caller 查询的 cache。原 per-request mutex 可保留，不能被当作这个生命周期的替代品。
4. **独立 Apply 不继承 Previous。** 新请求先结束旧日常窗口，再调用既有 ApplyService，每请求 `Previous=nil`；前置拒绝仍沿既有 unknown/空运行 ID，不从旧 row/旧成功补 unchanged。只有当前 owner 亲历的本次完整成功结果及其原始 F05 收据才能开启新的连续日常窗口。成功的原 wire/完整 JSON不能由过滤配置反建；IPC 仍只编码原安全 apply/enforcement/recovery?/failure_phase，不输出认证/内部 Plan/原策略。
5. **新 Agent/窗口失效不继承历史成功。** 不持久化收据，不构造跨独立请求成功表或任意 setter。Agent 重启或 boot/binding/API/source/maps 失配使当前 receipt 失效。只有原 confirmed 原始源、当前完整限制和实际 binding 仍可严格配对时，owner 才消费现 `RestoreConfirmedConfig`→真实 Install→F05 的受控重建来建立新的窗口；旧 row 在这里是选恢复输入，不是宣告“原 Core 已经在跑”。缺来源、legacy SourceRevisionID、缺完整策略或无法配对时日常能力 unavailable，保留 snapshot/独立 Apply，等待有效新 Push；不硬收敛所有 unknown。
6. **周期及 partial。** 一个周期在同一窗口内取真实 Stats、写已提交 counters、以当前策略及 now 评估、准备过滤候选、实际 F05。采集 report、F05 report 和原 cause 分别保留；采集失败不造 0、不回滚已提交行、不宣布整轮成功。失去运行配对证据则不能继续 F05；仍有有效窗口时，对既有已提交 counter/当前时间的评估只能沿原只读语义，不冒充本次计量完整。F05 error/partial 一律失效，不可把旧 Complete 当下一轮准入；仍满足严格恢复输入时最多走现受控重建一次，失败保两因并停止该未知运行窗口的自动 mutation，不能每 tick 无限重启/重试。
7. **受控重建和恢复不放宽限制。** HY2 变化沿现过滤双协议候选重建；VLESS 热变更沿现 F06/F07；有业务入站时 Node A 移除全部业务 handler，管理 API/SSH仍保留。显式删除最后业务后，只有完整来源与候选整份JSON语义相等且只含同一保留 xui-api 管理入站的空 Plan 才沿原运行代/收据及实际有效文件核验，只写当前 Node 决定，不虚构 handler/Client/B 动作或额外重建；空配置、漏业务及错配仍拒绝。A 恢复所需当前有效文件必须由原完整 source 和当前 Plan 准备，不能以含已禁用户的旧 active file 重启。若 F05 要求文件配对或 boot 更新而当前日常窗口不能满足，改走现受控 Install/Restore 再 F05。不清 lifetime/cycle/raw baseline、B 账本、Draft/applied 标识；热移除不承诺存量连接立即终止。
8. **所有当前生产 mutation 用这一入口。** 现 Apply 和新增周期必须共用 owner，包括 Apply 内策略保存/来源/运行记录/F05、日常热变更和重建。cert reload/reset/独立 policy/eligibility 等当前未注册、无 production caller 的流程不为此假交付；以后接入前必须入同一 owner。外部管理员/systemd 自发更换进程或文件不受 XUI 锁保护，能观察到的变更使窗口失效，不加泛化文件监听/兜底身份推断。
9. **退出和错误边界。** context 取消后停止新周期/请求，等待 owner 与在途 handler 排空，最后关同库 DB。日常缺来源或一次领域失败不能伪 ready，也不应破坏已交 snapshot/独立 Apply 入口。既有 Apply 三态/失败 phase/public error 合同保留；无需新增 Task logs/phases、Node HTTP、独立 DB、共享 schema 或跨 scope 事务。

已决业务不用再问用户：A 与 B 分立、Node A 先约束全部业务、B 是中心全局 cycle 而非节点水位、expiry `now >= expires_at`、中心离线用最近收到资格、接受延迟超额、重建继续当前限制、显式 Push、旧四字段兼容。真正需 Supervisor 冻结的是上面连续 caller/失效范围和跨 PM 写权限；普通工程实现和官方 Core API用法由 integrating PM 解决。


内部结构/局部接口交Worker判断，不按Function拆任务。结果保实际采集report、F05 report、恢复report和原cause；公开Apply wire不变，不输出认证/完整配置。日志/证据应区分周期unavailable、真实partial与恢复结果，不引入新对外命令或Task语义。

## 精确写范围与单写者

Supervisor共授权以下20路径。**Worker只写前9个产品/测试路径以及本任务文件中的实现/证据段；PM单写其余领域/shared文档及本任务合同段。** 任务文件共享改动由PM明确提交同步；Worker不并发改合同。其他traffic/quota/state/xray/Install/Restore原语只读复用。

- `internal/node/agent/run.go`
- `internal/node/agent/run_test.go`
- `internal/node/agent/traffic_runtime.go`
- `internal/node/agent/traffic_runtime_integration_test.go`
- `internal/node/deploy/apply_service.go`
- `internal/node/deploy/current_bundle_source.go`
- `internal/node/deploy/current_bundle_source_test.go`
- `internal/node/deploy/current_bundle_source_integration_test.go`
- `internal/node/deploy/xrayconfig/runtime_source.go`
- `docs/pm/PM01/README.md`
- `docs/pm/PM08/README.md`
- `docs/pm/PM10/README.md`
- `docs/pm/PM10/workers/node-traffic-autonomy.md`
- `docs/pm/PM10/workers/n06-f05-effective-inputs.md`
- `docs/catalog/active_function_ownership.csv`
- `docs/catalog/active_call_edges.csv`
- `docs/catalog/FUNCTION_CONTRACTS.md`
- `docs/catalog/API_COMMANDS.md`
- `docs/core/ARCHITECTURE.md`
- `docs/core/STATUS.md`

其中新文件为 agent/traffic_runtime.go、agent/traffic_runtime_integration_test.go、deploy/xrayconfig/runtime_source.go；其余产品路径已存在。永久owner不变，PM是跨域共享单写者。确有反证需扩大必要路径：Worker先报具体文件、现作用、观察与合同变化，由PM向Supervisor取得授权后原位更新；不能先改。无业务/兼容/fallback删除授权，既有Apply/错误/恢复/Previous=nil/旧四字段保留；删除业务先给作用、原因、影响，经原链裁决。

禁止写Controller/Web、Bootstrap/release/install/cert/reset/F12、shared contracts/schema/migrations/go.mod、其他catalog行、USER_REQUIREMENTS/PRODUCT/DELIVERY/routes、Reference共享checkout、旧stack/worktrees/ref/bundle/shared.local。临时工具/fixture/缓存放本人的assigned `.local`，证据保留供Supervisor保全，共享根永不回收。

Conflict keys：agent:composition/registry/shutdown；node:continuous-runtime-owner；xray.service:binary/config/API/boot；node:immutable-bundle-source；node:current-traffic-policy；node:counters-and-enforcement；catalog:runtime-call-edges；api:deploy.apply。

## Catalog及必要文档冻结（PM单写）

以下机器列表是本任务精确字段授权；六个新增edge包括替换N02-F09→N08-F06为→N01-F03，caller/callee CSV、MD、edge同轮闭合。其余不扩，owner/points/module不变；N01-F03未交health/cert/cleanup规划calls保留。N07-F04 responsibility额外授权已包含。

```json
{
  "status": "Supervisor authorized for this product task; permanent ownership unchanged",
  "integrating_pm": "PM10",
  "edge_source": "docs/catalog/active_call_edges.csv",
  "edge_mirror": "docs/catalog/FUNCTION_CONTRACTS.md Calls / Called by or actor for both endpoints",
  "remove_edges": [
    {
      "caller_function": "N02-F09",
      "callee_function": "N08-F06"
    }
  ],
  "add_edges": [
    {
      "caller_function": "N02-F09",
      "caller_module": "N02",
      "caller_pm": "PM08",
      "callee_function": "N01-F03",
      "callee_module": "N01",
      "callee_pm": "PM01",
      "cross_module": "True",
      "cross_pm": "true",
      "active_caller_pm": "PM08",
      "active_callee_pm": "PM01",
      "active_cross_pm": "true"
    },
    {
      "caller_function": "N01-F03",
      "caller_module": "N01",
      "caller_pm": "PM01",
      "callee_function": "N03-F24",
      "callee_module": "N03",
      "callee_pm": "PM10",
      "cross_module": "True",
      "cross_pm": "true",
      "active_caller_pm": "PM01",
      "active_callee_pm": "PM10",
      "active_cross_pm": "true"
    },
    {
      "caller_function": "N01-F03",
      "caller_module": "N01",
      "caller_pm": "PM01",
      "callee_function": "N04-F05",
      "callee_module": "N04",
      "callee_pm": "PM08",
      "cross_module": "True",
      "cross_pm": "true",
      "active_caller_pm": "PM01",
      "active_callee_pm": "PM08",
      "active_cross_pm": "true"
    },
    {
      "caller_function": "N01-F03",
      "caller_module": "N01",
      "caller_pm": "PM01",
      "callee_function": "N04-F10",
      "callee_module": "N04",
      "callee_pm": "PM08",
      "cross_module": "True",
      "cross_pm": "true",
      "active_caller_pm": "PM01",
      "active_callee_pm": "PM08",
      "active_cross_pm": "true"
    },
    {
      "caller_function": "N01-F03",
      "caller_module": "N01",
      "caller_pm": "PM01",
      "callee_function": "N07-F04",
      "callee_module": "N07",
      "callee_pm": "PM08",
      "cross_module": "True",
      "cross_pm": "true",
      "active_caller_pm": "PM01",
      "active_callee_pm": "PM08",
      "active_cross_pm": "true"
    },
    {
      "caller_function": "N01-F03",
      "caller_module": "N01",
      "caller_pm": "PM01",
      "callee_function": "N08-F06",
      "callee_module": "N08",
      "callee_pm": "PM08",
      "cross_module": "True",
      "cross_pm": "true",
      "active_caller_pm": "PM01",
      "active_callee_pm": "PM08",
      "active_cross_pm": "true"
    }
  ],
  "keep_existing_actual_edges": [
    [
      "N01-F01",
      "N01-F03"
    ],
    [
      "N01-F03",
      "N05-F01"
    ],
    [
      "N01-F03",
      "N06-F01"
    ],
    [
      "N01-F03",
      "N06-F05"
    ]
  ],
  "rows": [
    {
      "function_id": "N01-F01",
      "permanent_owner": "PM01",
      "source": "docs/catalog/active_function_ownership.csv",
      "mirror": "docs/catalog/FUNCTION_CONTRACTS.md",
      "mirror_heading_line": 6591,
      "allowed_fields": [
        "active_worker_task",
        "responsibility",
        "state_contract",
        "test"
      ],
      "exact_edge_fields": {},
      "preserve": [
        "function_id",
        "module",
        "pm",
        "active_pm",
        "active_owned_paths",
        "points",
        "kind",
        "implementation_rule",
        "input aliases and existing independent Apply Previous=nil"
      ],
      "mirror_field_mapping": {
        "responsibility": "Responsibility",
        "state_contract": "State / side effect",
        "test": "Minimal verification",
        "active_worker_task": "task/evidence link in this Function section"
      }
    },
    {
      "function_id": "N01-F03",
      "permanent_owner": "PM01",
      "source": "docs/catalog/active_function_ownership.csv",
      "mirror": "docs/catalog/FUNCTION_CONTRACTS.md",
      "mirror_heading_line": 6623,
      "allowed_fields": [
        "input",
        "output",
        "calls",
        "called_by_or_actor",
        "active_worker_task",
        "responsibility",
        "state_contract",
        "test"
      ],
      "exact_edge_fields": {
        "calls": "N05-F01;N06-F01;N09-F04;N12-F06;N06-F11;N06-F05;N03-F24;N04-F05;N04-F10;N07-F04;N08-F06",
        "called_by_or_actor": "N01-F01;N02-F09"
      },
      "preserve": [
        "function_id",
        "module",
        "pm",
        "active_pm",
        "active_owned_paths",
        "points",
        "kind",
        "implementation_rule",
        "input aliases and existing independent Apply Previous=nil"
      ],
      "mirror_field_mapping": {
        "input": "Input",
        "output": "Output",
        "responsibility": "Responsibility",
        "state_contract": "State / side effect",
        "test": "Minimal verification",
        "calls": "Calls",
        "called_by_or_actor": "Caller / actor",
        "active_worker_task": "task/evidence link in this Function section"
      }
    },
    {
      "function_id": "N02-F09",
      "permanent_owner": "PM08",
      "source": "docs/catalog/active_function_ownership.csv",
      "mirror": "docs/catalog/FUNCTION_CONTRACTS.md",
      "mirror_heading_line": 6815,
      "allowed_fields": [
        "calls",
        "state_contract"
      ],
      "exact_edge_fields": {
        "calls": "N01-F03"
      },
      "preserve": [
        "function_id",
        "module",
        "pm",
        "active_pm",
        "active_owned_paths",
        "points",
        "kind",
        "implementation_rule",
        "input aliases and existing independent Apply Previous=nil"
      ],
      "mirror_field_mapping": {
        "state_contract": "State / side effect",
        "calls": "Calls"
      }
    },
    {
      "function_id": "N03-F24",
      "permanent_owner": "PM10",
      "source": "docs/catalog/active_function_ownership.csv",
      "mirror": "docs/catalog/FUNCTION_CONTRACTS.md",
      "mirror_heading_line": 7383,
      "allowed_fields": [
        "called_by_or_actor"
      ],
      "exact_edge_fields": {
        "called_by_or_actor": "N05-F01;N01-F03"
      },
      "preserve": [
        "function_id",
        "module",
        "pm",
        "active_pm",
        "active_owned_paths",
        "points",
        "kind",
        "implementation_rule",
        "input aliases and existing independent Apply Previous=nil"
      ],
      "mirror_field_mapping": {
        "called_by_or_actor": "Caller / actor"
      }
    },
    {
      "function_id": "N04-F05",
      "permanent_owner": "PM08",
      "source": "docs/catalog/active_function_ownership.csv",
      "mirror": "docs/catalog/FUNCTION_CONTRACTS.md",
      "mirror_heading_line": 7465,
      "allowed_fields": [
        "called_by_or_actor"
      ],
      "exact_edge_fields": {
        "called_by_or_actor": "N04-F02;N04-F04;N07-F04;N07-F08;N10-F02;N08-F06;N01-F03"
      },
      "preserve": [
        "function_id",
        "module",
        "pm",
        "active_pm",
        "active_owned_paths",
        "points",
        "kind",
        "implementation_rule",
        "input aliases and existing independent Apply Previous=nil"
      ],
      "mirror_field_mapping": {
        "called_by_or_actor": "Caller / actor"
      }
    },
    {
      "function_id": "N04-F10",
      "permanent_owner": "PM08",
      "source": "docs/catalog/active_function_ownership.csv",
      "mirror": "docs/catalog/FUNCTION_CONTRACTS.md",
      "mirror_heading_line": 7545,
      "allowed_fields": [
        "called_by_or_actor"
      ],
      "exact_edge_fields": {
        "called_by_or_actor": "N05-F01;N06-F05;N08-F06;N01-F03"
      },
      "preserve": [
        "function_id",
        "module",
        "pm",
        "active_pm",
        "active_owned_paths",
        "points",
        "kind",
        "implementation_rule",
        "input aliases and existing independent Apply Previous=nil"
      ],
      "mirror_field_mapping": {
        "called_by_or_actor": "Caller / actor"
      }
    },
    {
      "function_id": "N05-F01",
      "permanent_owner": "PM10",
      "source": "docs/catalog/active_function_ownership.csv",
      "mirror": "docs/catalog/FUNCTION_CONTRACTS.md",
      "mirror_heading_line": 7577,
      "allowed_fields": [
        "active_worker_task",
        "responsibility",
        "state_contract",
        "test"
      ],
      "exact_edge_fields": {},
      "preserve": [
        "function_id",
        "module",
        "pm",
        "active_pm",
        "active_owned_paths",
        "points",
        "kind",
        "implementation_rule",
        "input aliases and existing independent Apply Previous=nil"
      ],
      "mirror_field_mapping": {
        "responsibility": "Responsibility",
        "state_contract": "State / side effect",
        "test": "Minimal verification",
        "active_worker_task": "task/evidence link in this Function section"
      }
    },
    {
      "function_id": "N06-F01",
      "permanent_owner": "PM10",
      "source": "docs/catalog/active_function_ownership.csv",
      "mirror": "docs/catalog/FUNCTION_CONTRACTS.md",
      "mirror_heading_line": 7705,
      "allowed_fields": [
        "active_worker_task",
        "responsibility",
        "state_contract",
        "test"
      ],
      "exact_edge_fields": {},
      "preserve": [
        "function_id",
        "module",
        "pm",
        "active_pm",
        "active_owned_paths",
        "points",
        "kind",
        "implementation_rule",
        "input aliases and existing independent Apply Previous=nil"
      ],
      "mirror_field_mapping": {
        "responsibility": "Responsibility",
        "state_contract": "State / side effect",
        "test": "Minimal verification",
        "active_worker_task": "task/evidence link in this Function section"
      }
    },
    {
      "function_id": "N06-F05",
      "permanent_owner": "PM10",
      "source": "docs/catalog/active_function_ownership.csv",
      "mirror": "docs/catalog/FUNCTION_CONTRACTS.md",
      "mirror_heading_line": 7769,
      "allowed_fields": [
        "active_worker_task",
        "responsibility",
        "state_contract",
        "test"
      ],
      "exact_edge_fields": {},
      "preserve": [
        "function_id",
        "module",
        "pm",
        "active_pm",
        "active_owned_paths",
        "points",
        "kind",
        "implementation_rule",
        "input aliases and existing independent Apply Previous=nil"
      ],
      "mirror_field_mapping": {
        "responsibility": "Responsibility",
        "state_contract": "State / side effect",
        "test": "Minimal verification",
        "active_worker_task": "task/evidence link in this Function section"
      }
    },
    {
      "function_id": "N07-F04",
      "permanent_owner": "PM08",
      "source": "docs/catalog/active_function_ownership.csv",
      "mirror": "docs/catalog/FUNCTION_CONTRACTS.md",
      "mirror_heading_line": 7932,
      "allowed_fields": [
        "called_by_or_actor",
        "input",
        "output",
        "state_contract",
        "paths",
        "test",
        "responsibility"
      ],
      "exact_edge_fields": {
        "called_by_or_actor": "N08-F06;N06-F05;N01-F03",
        "paths": "internal/node/slots; internal/node/deploy/xrayconfig/effective_core_config.go; internal/node/xray/get_inbound_user_emails.go; internal/node/deploy/install_effective_config.go; internal/node/deploy/xrayconfig/runtime_source.go"
      },
      "preserve": [
        "function_id",
        "module",
        "pm",
        "active_pm",
        "active_owned_paths",
        "points",
        "kind",
        "implementation_rule",
        "input aliases and existing independent Apply Previous=nil"
      ],
      "mirror_field_mapping": {
        "input": "Input",
        "output": "Output",
        "state_contract": "State / side effect",
        "test": "Minimal verification",
        "called_by_or_actor": "Caller / actor",
        "paths": "technical-interface paragraph in this Function section",
        "responsibility": "Responsibility"
      }
    },
    {
      "function_id": "N08-F06",
      "permanent_owner": "PM08",
      "source": "docs/catalog/active_function_ownership.csv",
      "mirror": "docs/catalog/FUNCTION_CONTRACTS.md",
      "mirror_heading_line": 8065,
      "allowed_fields": [
        "called_by_or_actor",
        "input",
        "output",
        "responsibility",
        "state_contract",
        "test"
      ],
      "exact_edge_fields": {
        "called_by_or_actor": "N01-F03;N07-F04"
      },
      "preserve": [
        "function_id",
        "module",
        "pm",
        "active_pm",
        "active_owned_paths",
        "points",
        "kind",
        "implementation_rule",
        "input aliases and existing independent Apply Previous=nil"
      ],
      "mirror_field_mapping": {
        "input": "Input",
        "output": "Output",
        "responsibility": "Responsibility",
        "state_contract": "State / side effect",
        "test": "Minimal verification",
        "called_by_or_actor": "Caller / actor"
      }
    }
  ]
}
```

API仅现Agent/deploy.apply接线说明，不改wire或新命令。ARCHITECTURE仅Node owner/来源/限制链及依赖方向；STATUS仅本能力事实、当前指派与主链缺口，保Bootstrap/F12/unknown债与全部保全资源，不预写accept/archive；Supervisor记录PM lifecycle。领域current原位替换“F05/Apply未交”等失效事实，保有效历史证据。所有必要文档随唯一产品PR，不另开伴随治理PR。

未授权文档债保留精确owner交接：N03-F23/F24非caller字段镜像为PM10后续相关产品任务；N08-F04/N07-F01/N10-F03/N04-F05非caller旧语义为PM08/PM09；C23-F11/C22-F04 polling旧状态为PM10/PM09后继F12；PM03 README旧#1303与bootstrap注释由PM03；Reference manifest由Supervisor或获授权Reviewer。本次不扩字段。

## 最小生产证明与顺序

先证明两处不确定接缝：同源合法输入→实际受控重建→首次周期；实际Apply与周期共用owner。之后在同一任务补齐完整能力，不另派provider任务。

- 正常production Agent与官方固定Xray二进制/真实Stats/同库policy-counter；经过既有生产Push建立来源，多轮真实VLESS与HY2业务流量进入持久累计。
- Controller离线继续计量；Node A达额禁全部业务新连接，最近B拒绝和本地expiry按既有语义执行，管理API/SSH保留。用实际Core动作/report/DB证明，不以ticker/call-count/mock PASS替代。
- 并发Push/周期串行，revision/maps/receipt不串用；独立拒绝仍unknown/空ID；新Push施加当前限制。
- Agent退出/重启无继承receipt，按当前限制与原完整源真实重建；过滤后认证仍来自完整源，累计/raw不清。无源/旧四字段使日常unavailable，但snapshot/独立Apply保持。
- 一个真实Core/DB partial保已发生动作/原cause；一次有有效输入恢复，失败停止该未知窗口自动mutation，无每tick无限重建。正常退出排空后关闭DB。

允许准备已交Node/Client/Binding/Draft及显式A/B，逐项披露，不证明这些入口本次新交。宿主PID1=supervisord/systemctl offline；已有隔离真实systemd可用则用，否则沿已接受服务管理命令隔离真实操控官方Core/PID/文件，公开边界，不伪造runtime/Stats/policy，不称宿主systemd/Bootstrap完成，不新建虚机平台。无需重跑已交网页矩阵、全量lint/覆盖率或旧错误穷举。官方Core测试不全SKIP冒PASS。PM独立审fixed head、最小diff、调用数据闭环，并亲验关键生产结果。

## Reference实读与采用

PM已实际读 `/work/xui/reference_projects/Xray-core` HEAD `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 app/stats/command/command.go QueryStats与app/proxyman/command/command.go用户增删/handler读取。采用reset=false真实累计读取、真实UserManager；API不提供XUI revision/来源证明。3x-ui官方固定 `2730e4d071ae7d05225d44930463fccfa89b630e` internal/web/service/xray.go RestartXray/tryHotApply为起点：采用规范来源及单writer方向，不照搬每请求lock、热变更fallback或清StatsLastValues替代XUI连续窗口/账本。Worker实际读所用固定源码，再记录必要新增依据，不复制外部代码。XUI compiler/local_api.go与apply_raw_patch.go为受保护xui-api语义直接参考，不使Node导入compiler。

## 实际文档版本与同步

冻结基线 `fa5a57da4d9ed16d47ea5d92ddfd70eabbf0a98c` 中实际Git blob如下；本任务以其提交SHA发给Worker，之后影响行为/权限/接口的改动按GITHUB提交发布、精确同步并取得read/集成commit回执；普通证据追加随最终交付。

| 文档 | Git blob |
|---|---|
| `docs/README.md` | `bbcc173633f6bb6a3521306791b7fd600699c549` |
| `docs/user/USER_REQUIREMENTS.md` | `feba0ccf2b9cbce556cbd1d61f1ed215b97ab067` |
| `docs/core/DELIVERY.md` | `334462ed78c0d7904f9003b7d17de07b2e33f644` |
| `docs/core/PRODUCT.md` | `9c9551c6cee1754b157e4376824c0639f3105adf` |
| `docs/core/ARCHITECTURE.md` | `96e1c7b5b2fd40cc9681477e3e6bdde589899faa` |
| `docs/core/GITHUB.md` | `a12625ab8cacf4d4320512f48ba843301973a5be` |
| `docs/core/CODEX_ROLE_WORKFLOW.md` | `4ad73c79f61ff9d3a6a97b66e95fd586dc73a6d7` |
| `docs/pm/PM01/README.md` | `372e176c49c8206a7dffdc81e999c6e74e35ef95` |
| `docs/pm/PM08/README.md` | `5433302fe0a991526bc7851006a00ad0907a1aa3` |
| `docs/pm/PM10/README.md` | `8091b99b41a9151b22789766f31f5254321ca2ec` |
| `docs/catalog/active_function_ownership.csv` | `b37aa2ac7672327b3dc81d52d911f2c83b9e78cc` |
| `docs/catalog/active_call_edges.csv` | `49f0ca8ee60c851e8ca54dd86325291bab59628c` |
| `docs/catalog/FUNCTION_CONTRACTS.md` | `913204f743d10768b5b47bcd17b545b33cd2f870` |
| `docs/catalog/API_COMMANDS.md` | `1d4a51805a827cb171b0beb44c5c8478a36f5b1f` |

框架同步 #1807/#1808：实际读取已合并 `9665da4a99c4f92438e0a52192c4603633aba0f7` 的 DELIVERY、CODEX_ROLE_WORKFLOW、GITHUB、SUPERVISOR/REVIEWER route 全文；PM 正常 merge 为 `34b948ec966839d79d538829b4992ef5cdad716a`。指令 `pm1805-framework1807-01` 已由唯一 Worker 原 thread 读取并实际 merge 为 `d1548591f35b422fd4b5d06ae20f15e59c0d4f5c`，处理回执 #578；五份规则与该 main 版本逐项一致。范围、合同 v1、模型及独立验收门槛不变。旧比较复用后核变化，不为普通进度重复读取/验收；Worker 结束后的无依赖证据追加不唤醒角色。

## 执行与交付证据

Worker实际启动root、自有HOME=/root/CODEX_HOME=/root/.codex，config/auth root 0600；CLI/AppServer 0.160.0，原thread `01a0ff57-06da-76b3-bad8-4c16b539bc22`，首turn `01a0ff57-07d0-7462-aad4-6213af182799`实际Sol/xhigh、never/full。assigned detached冻结 `2a0b48b0`；PM启动事实文档 `eab7dbef`实际集成 `be4379bb`，框架main `9665da4a`实际正常merge为 `d1548591`，五份指令点名规则完整读取并回执。合同v1不变。

两个初始接缝首提交 `a4ba17a7` 已证明，日志 `.local/1805/seams.log`、完整资源 `.local/r-3365114153/`。随后按PM精确入口要求，在同一场景改为实际构建 `cmd/xnode-agent` 可执行文件，读取 `/etc/xui/agent/config.json` canonical配置，真实SIGTERM/重启；不再由测试手造AgentConfig装配生产结果。合同v1不变。

完整实际进程场景 `TestTrafficRuntimeProduction` 于本detached树通过，30.75s、0 Skip；日志 `.local/1805/full-process2.log`，全资源 `.local/r-3039950947/`：

- 正常Controller HTTP Push/真实Task/SSH/SFTP/CLI/UDS→真实Agent进程→官方Core建立原始Bundle来源；两个VLESS/HY2实际payload轮次进入同库counter。Agent重启PID/boot实际变化、按原完整源及当前七字段限制受控Install/F05后首次周期真实计量。
- 两个实际并发Push在安装Stop期间持有同一owner，650ms间counter不变；不同revision最后一次RunningRepo精确匹配，安装完成后周期恢复实际计量。
- 实际HY2用户替换/重启后，由显式测试SQLite trigger使F05写keep限制失败；原动作、drop/expires已写入行与原cause保留，唯一真实Restore/Install/F05也写同一DB失败，两因同时保留。移除故障并发送独立前置拒绝后，后续三个tick的boot/counter不变，不能解锁失败窗口。新的正常Push成功才开启新窗口。
- 成功窗口后的独立缺文件Apply仍failed/unknown/空running ID、原安全wire，未借旧成功。最近B拒绝drop、future expiry的expires经正常Push下发；Controller进程停止后，keep真实计量、expired/drop双协议实际拒绝。真实业务流量达到A，cycle=70409、quota=68465，全部业务handler移除，管理API及SSH snapshot仍可用，独立新Apply仍执行当前A。
- 缺原始来源和旧四字段分别在真实Agent重新启动后保持unavailable，无boot/counter伪更新；snapshot及独立完整Apply保留。最后安装进行中SIGTERM，实际Agent排空handler/owner并正常退出，PID/IPC socket消失，同一DB可重开读累计。

实现：Agent整个生存期的单一goroutine消费Apply与周期；成功F05收据只在该caller局部连续窗口，无setter/cache/持久化。独立Apply仍原service每请求Previous=nil；读取原manifest NodeID、原完整JSON/七字段maps，配对同库当前七字段限制及显式受保护API/Stats。没有业务删除；旧四字段collection reader、旧直接Go caller interval=0的snapshot/Apply、原错误/恢复分支均保留。最终定向兼容检查5项全部PASS（Agent snapshot/退出及身份/占用socket；原source retain/read/reject；同源current限制/API/maps/旧四字段配对），日志 `.local/1805/final-focused.log`；实际runtime/限制证明用上述真实进程场景，未以兼容单测替代。

Reference实际读取Xray固定 `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/stats/command/command.go` QueryStats与 `app/proxyman/command/command.go` 用户/handlerAPI；3x-ui固定 `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/xray.go` RestartXray/tryHotApply。采用非reset真实累计、真实用户读取和单writer；不清raw账本或照搬fallback。按XUI `compiler/local_api.go` 与 `apply_raw_patch.go` 保护语义配对来源，Node不导入compiler。实际loopback业务fixture需显式Freedom `finalRules allow 127.0.0.0/8 tcp`，由正常typed Draft→Compiler→Push准备，未改生产Core或伪造Stats。

真实复现入口（assigned cwd）：

```bash
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray \
XUI_EVIDENCE_ROOT="$PWD/.local" GOCACHE="$PWD/.local/go-build" \
GOFLAGS=-mod=readonly go test ./internal/node/agent \
  -run '^TestTrafficRuntimeProduction$' -count=1 -v
```

官方Core26.7.28/5ca6f4b，PM鲜核sha256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。宿主非systemd且unshare mount不可用；仅本assigned.local服务脚本隔离busctl/systemctl，真实执行官方Core的启动/停止/重启并读取proc/文件/API。生产unit writer使用原已存在上游smoke锁；初始不存在的宿主xray.service及canonical Agent路径只临时绑定本人fixture并清理，已有宿主Agent配置/服务拒绝覆盖；配置bytes与工具/fixture/cache全部保留assigned.local，不称宿主systemd/Bootstrap完成。Node/Client/Binding/Draft/显式A/B、canonical CLI/Agent配置与服务绑定均为准备的已交前提；不计本次新交入口，不重跑旧网页矩阵，不构建VM平台。失败探索资源也完整保留，包含 `.local/r-2890755821/`（服务fixture尚不支持restart）、`.local/r-3276462778/`（默认进程日志格式匹配修正前）；不将失败运行算PASS。

最终执行收口：产品提交 `a4ba17a7`、`5dd21f90`，只写授权前9产品/测试路径的6个实际必要路径及本任务执行段；合同段与冻结 `2a0b48b0`逐字相同，其他原语业务只读，文档额外差异仅来自已授权PM文档cherry-pick/框架main正常merge。`git diff --check`通过；无额外分支/PR、业务删除或新caller能力宣告。测试临时目录需要短路径时用本人 `/tmp/pm1805-t` symlink指向assigned `.local/tmp`，测试后删除alias；工具/fixture/cache实际bytes仍在assigned.local。生产场景保留资源与日志完整，宿主本人临时unit/canonical配置绑定/alias均清理；定向兼容检查没有重跑旧网页/全量lint/覆盖率/旧错误矩阵。


### PM 独立验收

Worker 产品 `a4ba17a7` / `5dd21f90` 及证据 `7bbba4d2` 集成为 PM 固定 head `d774c1af`；产品目录与 Worker 提交逐字一致。PM 初验 `99248d3a` 已证明两个不确定接缝（35.66s PASS），随后要求同一场景改用实际 canonical `cmd/xnode-agent` 进程，Worker 回执 #579 并完成；没有扩路径或重跑网页矩阵。

PM 在 `d774c1af` 独立运行上列真实场景，27.83s PASS、0 Skip，日志 `.local/pm10-1805/pm-final-production.log`，完整 fixture/DB/真实 Core 与 Agent 日志保留 `.local/r-4140095427/`。正常 Controller HTTP→Task→SSH/SFTP→CLI/UDS→Agent→官方 Xray 建立来源 revision `c9a36c0a4f90151d0f39b46970656425`。真实双协议多轮流量、Controller 停止后的最近 B 和本地 expiry、并发两次 Push 与周期共用 owner、独立缺文件请求 failed/unknown/空运行 ID、Agent 重启实际更换 Core boot、缺源/旧四字段 unavailable 但 snapshot/完整 Apply 可用全部通过。

离线 A 由真实业务累积到 `70828`（quota `69076`）；同库 Node lifetime 两通道 `34988/35840`、cycle `70828`，两个业务 handler 被移除，管理 API/SSH snapshot 保留，新 Apply 重施加 A。真实 HY2 替换/重启后 DB trigger 制造一处限制记录失败：原报告保 `replace_hysteria_users/restart_active`、已提交 drop/expires 行与原 cause；唯一恢复实际新 PID 后同因失败，`Complete=false`。日志只有一条该 partial 周期事件，撤 trigger 与独立前置拒绝后，后续 ticks 的 boot/counter 不变；成功新 Push 才恢复自动运行。最后安装中 SIGTERM 正常排空 owner/handlers，进程/socket 消失，DB 可重开。服务管理隔离与已准备输入边界同上。

来源配对定向测试 `TestReadTrafficRuntimeBundlePairsSourceAndCurrentRestrictions` 在同一 head PASS（0.033s）；同库当前 quota/B 与旧 Bundle 不同仍合法，身份/API/maps 错配拒绝，旧四字段读取业务保留。Worker 的 5 项既有入口/来源兼容检查已核日志，不重复全旧矩阵。PM 审查最小 diff、依赖方向和数据闭环：Node 不导入 Controller/compiler；原 ApplyService/Previous=nil、错误恢复及旧 collection 原语保持，收据仅连续 caller 局部存续，退出 DB defer 在 owner/handlers 排空之后。

领域/ARCHITECTURE/STATUS 与 catalog 必要事实随本产品 PR 原位更新。机械核准精确 20 路径允许集内实际 17 路径、11 catalog 行的授权字段及镜像、六新边/一替换，其他行/边/永久 owner 不变；`git diff --check`通过。未授权的非 caller 镜像及 Bootstrap/F12/unknown 债仍按上文 owner 交接。Zcode 自然收口时八个公开 Issue/PR 队列仍为空；本包 composition/生命周期/enforcement 不适合外派，没有拆无独立价值的小包。角色 accept/archive、产品 merge 和资源终态在原 Issue/tracking 终包中按实际完成记录，不预写于此。
