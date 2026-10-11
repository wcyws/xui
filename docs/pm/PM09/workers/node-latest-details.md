# Node 最近完整观察与正常详情 — #2011

## 唯一结果与责任

Integrating PM09-2011，直属 SUPERVISOR；唯一 [Issue #2011](https://github.com/wcyws/xui/issues/2011)，领域 [#805](https://github.com/wcyws/xui/issues/805)，Supervisor [#1403](https://github.com/wcyws/xui/issues/1403#issuecomment-6108718592)。原指派 `/work/xui/.local/supervisor-node-latest-details-20261011/assignment.md` 与 Issue/Git 为授权来源。本合同 v1 冻结于基线 `1ee225b41e50a41315ed980e507136b5ff9ebd7a`。

正常 Nodes 从真实持久列表明确选择一个 Node，读取中心七字段和最近保存的完整五段观察/可空独立确认；原生产 30 秒 polling / shared SSH / CLI / Agent / parser 将观察落同一 Controller DB，正常 embedded SPA 经只读 GET 消费，关闭重开同 DB/key 与 browser 后仍可读。一个内聚 Worker 完成实现、接线与可运行材料；PM 独立判断/亲验/返修/合并及同 PR 文档收口。没有产品审批 Gate、获准未完成债或辅助 agent。

PM assigned `/work/xui/.worktrees/pm09-node-latest-details-2011`，唯一分支 `codex/pm09-node-latest-details`。Worker assigned `/work/xui/.worktrees/worker-pm09-node-latest-details-2011`，detached 从本合同提交启动，返回提交供 PM cherry-pick；不另建分支/Issue/PR。消息箱本人 `WORKER-PM09-2011`、上级 `PM09-2011`，共享 `/work/xui/.local/role-mailbox/state.sqlite3`，统一通信 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。首次核验后 status，首次真实集成证据 checkpoint，完整交付后 delivered 并自然 final。

PM 初始及当前 `gpt-6-astra/medium`、never/full，自有 capi 环境；本人 native / rollout 非空 turn / 全分页列表证据 `/work/xui/.local/pm09-node-latest-details-2011/startup.json`。Worker 初始 `gpt-6.1-sol/xhigh`、never/full：合同已界定，但新观察保存、原入账阶段与 Go/Web 安全投影及真实运行材料需共同实现，选择默认以上一档；不用 Astra high。真实 thread/turn/配置与回执在原 Issue/消息箱和本题 `.local` 记录，不预写成功。

## 启动、适用合同与 Reference

按 docs/README 唯一链 → USER_REQUIREMENTS → 完整 DELIVERY → 本任务；不展开旧 accepted Role/历史流水。PRODUCT 读产品定义、Controller 运行、中心保存与节点应用、两层流量/清零、Dashboard readiness；ARCHITECTURE 读总体框架、Controller runtime、垂直领域包及依赖方向。按 catalog 导航读完整适用行及 MD：C00-F04、C02-F01/F10/F12、C03-F03/F04、C22-F02/F04、C01-F09/F35/F36、C29-F02；直接依赖 F03 parser/F11 coordinator 与现 GET/list/common 要实读代码。Function 是索引，不拆派工。GITHUB 与 WORKFLOW 取当前动作章节；Worker 不读/管理 Zcode。

原静态比较 `/work/xui/.local/supervisor-static-links-20261009/review/report.md` §§1–3 仅复用来源/读取时间/readiness/运行确认边界；其历史“reader 缺失”已由 #1978 修复，不恢复该待办。fresh 实际 `ReadNodeObservation` 已有，正式 polling 仍只 traffic 入账。旧确认与当前执行不同，未改上游不重跑已 accepted Apply/网络或 #2009 八表/ABORT 矩阵。

PM 已实读 clean Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada`：`src/modules/nodes/nodes.service.ts#getOneNode`、完整 `models/node.response.model.ts`、`nodes-system-cache.service.ts`。采用中心对象加已取得状态的只读聚合；拒绝 Redis/回连、缺失转零和 cache 作为 online。Worker 按 REFERENCES 实读此起点及需要的实际源码，记录采用/拒绝理由；不把 PM 阅读当自己实读，不复制其商业字段。

## 持久化与生产阶段合同

1. 原 scheduler 默认 30 秒、shared SSH Run 的固定 `xnode snapshot --json`/nil stdin、CLI request 校验、原 parser 保持。transport/非零 exit/整体 parser 失败不产生新完整记录，保旧值和原 cause；不从失败 stdout 造成功。
2. 最小新增表 `node_observations`：同 DB 每个 Node 一行，`node_id` 主键/真实 nodes FK RESTRICT、`received_at` Controller 完成接收/解析的 UTC RFC3339Nano、`raw` 完整命令响应字节 BLOB。不另存反序列化副本/新账本/历史图表。新增 migration **3007** `create_node_observations`，现已核 2001–2014/3006 注册不冲突；复用 snapshots.Definitions 与原 runner，同库升级保原所有 schema/数据，只增新表及 migration 元数据。readiness 原 2007/node_snapshots、三字段 API、90 秒语义原样。
3. 新保存使用 caller-owned transactor，原子替换一行；失败保旧 raw/time，原 SQL/tx cause 可 errors.Is/As 追溯。最近按 Controller received_at，不以 Node 旧行时间排序；迟到较旧 received_at 不覆盖更新观察。GET 不自修复坏记录。
4. 完整记录关联以本次实际 SSH 目标为主；无错 traffic 与有效无错 runtime_confirmation 若有 NodeID，须等于目标才能保存整份。段错误/合法缺确认仍保完整 raw；失败段里的默认/零 ID 不用于否定真实传输目标。不可用确认仍不可消费。Node 删除的 race 由同 DB FK/tx 保真实失败，不建新的锁框架。
5. **先沿原成功 traffic 规则执行原 F11/coordinator（含提交后 F12），再独立尝试完整观察保存**，received_at 在前面实际收包时固定。traffic.Error 或其目标错误不调用 F11，但若整份的可用身份关联成立，其他成功段仍保存。F11 失败或 F12 失败不阻止保存完整观察。完整保存失败不撤销/重放 F11、不跳过其 F12、不改变 B/水位语义。有效 traffic 不能因新 runtime 身份检查失败而丢弃原入账；此时整份拒存，原 traffic 独立完成并报告两者阶段。
6. 保原 `GlobalUsageUpdate.Ingested/Contribution/ClientResults` 诊断与同步阶段 cause。新增完整保存错误明确其阶段，多个错误同时保留（可用 errors.Join），不能只报最后一个；PollNode 既有 error 返回零 observation 合同保持，已保存/已入账事实由阶段诊断与实际 repository 读回证明。不加重试/补偿/缓存或改 coordinator。
7. 新表真实 Node 引用加入原 DeleteUnused **同一 tx** 存在/占用检查；任意观察行都占用409，不改 generic Delete/其他八表逻辑、不做级联/卸载。仅新增来源的409和未占用可删证明；原 #2009 已接受证据不重做。

## 详情 API 与安全投影

`GET /api/v1/nodes/{id}` bodyless，原 native PathValue / context / common envelope；同库 Node.Get + 最近观察读 + 安全投影。Node 不存在404；存在但未采集 HTTP200 `observation:null`；真实读取/持久内容解析失败返回原安全错误码/request_id，不伪成未采集/空成功。缺依赖503。HTTP 响应 no-store。不触发 SSH/F11/F12、Draft 初始化、Task、保存或其他动作。

响应 `data={node,observation,read_at}`：`node` 使用与 list 相同 snake_case 七字段 `id/alias/host/ssh_port/credential_id/created_at/updated_at`；`read_at` 是本次中心读取完成时间。`observation` 非空时含 `node_id/received_at/schema_version/request_id` 与 `system/xray/running_config/traffic/certificates/runtime_confirmation`。原 RequestID 仅材料标识，不说它是 Controller 生成请求。每段保 `value/duration_ns/error`；缺确认 null。安全 error 表示段失败、Unavailable 保键及不可用含义；原错误文本只存 raw/内部，不把任意 stderr/路径/配置内容原样公开。

安全字段边界：
- system 全部已定义 cpu/load/memory/swap/disk/network/uptime/kernel 值与 unavailable 键；缺值保持 null/缺失，合法空集合保持。
- xray 已定义 runtime（PID/RSS/StartedAt/ExitStatus）、version/restart count/listeners 与 unavailable 键，明确这些是当次采集值。
- running_config 返回源/请求/运行 revision、core type/version、runtimeState/status；不出 BinaryPath/ConfigPath，不展示完整配置。持久运行行没有采样时钟，不补 received_at 为 Node 时间。
- traffic 保原 node_id/source、node nullable、clients/inbounds/outbounds 全部原有行、ScopeID、方向 lifetime/cycle、各自 UpdatedAt；不按现 Binding 过滤、不当中心 B 或实时网卡速率。
- certificates 保 profile_id/dns_names/not_after/完整 last_result（stage/outcome/time/failure_step），不出 certificate_path/PEM/私钥。
- runtime_confirmation 保安全原 Node/revision/core/version/observed_at/confirmed/reason/limits（完整 A 与 client eligibility、按原序 decisions），省 core_boot_id；明确“采集当时确认”，不由持久 true 声称现在 online/ready/applied/enforced。
- 所有 int64/uint64（含 duration、字节/用量/uptime/restart）转精确十进制字符串；原 float 指标仍 number，端口/PID等有界整数可 number。禁止通过 JS Number 中转、未知填零、反射任意原材料字段公开。

Go 公共 DTO 可放获准 nodes/get.go，新解析投影放 telemetry 新文件并在 app 显式注入；注意现 telemetry→nodes 依赖，避免 nodes→telemetry 环。可复用当前 NodeTrafficReader 的函数注入方式，不新增通用层。具体薄接口/布局由 Worker 自主选择，须保持上述数据含义。

## 正常 Nodes consumer

原表增加明确“详情”入口，独立详情面板/关闭/“重读已保存观察”。中心记录、中心最近收到时间、本次读取时间、每段值/单位/行时间/耗时/失败分别可读；用字段和表格，不以原始 JSON 作为唯一界面。未采集如实提示；所有历史观察始终注明非当前在线/执行保证，离线后最后观察仍可显示，不另造90秒 ready 状态或自动 SSH。

详情选择/API source（含 A→B→A）/显式重读/关闭/卸载拒绝迟到响应。成功列表才可选择当前 Node，已删目标失效；读错误保明确失败并可手动重读恢复。不整页 remount，原管理输入、A/traffic/Clone、原 Task-Node 关联保持。不得自动打开详情而增加页面加载 SSH，新增 mock/unavailable 方法诚实不可用。

## 允许路径与单写者

Worker 产品：`internal/controller/telemetry/` 仅新 DTO/投影/保存/poll 及对应测试，原 parser/read-only export reader语义不改；`internal/controller/store/snapshots/`；`migrations/controller/snapshots/`；新 `internal/controller/nodes/get.go,get_test.go` 与 `internal/controller/httpapi/nodes/get.go,get_test.go`；`internal/controller/app/controller.go,production_polling.go,migrations.go` 及受影响现测试/新 `node_detail_integration_test.go`；`internal/controller/httpapi/router.go,router_test.go`；`internal/controller/store/nodes/delete_unused.go,delete_unused_test.go` 仅新增引用；`cmd/xpanel-controller/production_polling_integration_test.go`。

Worker Web：`web/src/pages/NodesPage.tsx`；新 `web/src/features/nodes/NodeDetails.tsx`；`web/src/api/ApiClient.ts,types.ts,restApiClient.ts,unavailableApiClient.ts,mockApiClient.ts,index.ts` 仅本能力；新 `web/src/api/node-detail.test.ts`；`web/tests/NodesPage.component.test.mjs`、新 `web/tests/NodeDetails.component.test.mjs`。不得扩大到其他表单/hooks/package依赖。

Worker 只更新本任务的实现/材料/结果小节，冻结正文修改先给 PM 反证。普通可运行临时材料与新鲜结果允许在 `/work/xui/.local/worker-pm09-node-latest-details-2011/`，不提交 build/binary/DB/key。PM 独占 `/work/xui/.local/pm09-node-latest-details-2011/` 与其他本题获准 canonical 文档。若原证明入口必须改一个未列文件，先精确报告路径/原因，不暗增。

PM 文档唯一落点：本任务完整合同，PM09 README 替换失效的完整观察缺口和旧当前任务；PM00/PM02/PM10 README、PM16 README/WEB/PLAN 原位同步接口/来源，STATUS/DELIVERY_STAGES 同步能力/缺口并原样保留保全段，API_COMMANDS更新对应GET/polling/新增占用。catalog 仅原指派12行限定字段/完整MD同文及真实直接边；永久owner/points等保持，不把注入写业务边。现 C22-F02 CSV/MD 有文字和排版差异，PM 在本次同步为同一现行合同。Worker不写这些 canonical。现公开Zcode四队列均空；本题schema/polling/阶段/新provider共同验证，不可独立外派，无队列填充。

## 最小充分证明与 PM 独立输入

Worker 必须随结果交可重跑入口，支持 PM 的外部 input JSON / 独立 literals / 新 DB-key，不让 PM 再开发一套验收工程。复用真实已有 Agent/CLI 隔离入口和正常 Controller build/browser 启动模式；不得直接 seed node_observations 或用 HTTP/采集 mock 冒真实落库。可预置**Node 端**真实状态/CounterRepo和测试凭据；明确隔离 service-manager/Core 边界，无需新网络/Apply矩阵。

PM 在派工前确定以下 oracle：主目标 `pm09-observed-2011`，未采集目标 `pm09-uncollected-2011`，客户端 `pm09-client-2011`；主 Node 上行 lifetime `9007199254741217`、下行 `117`，local cycle `29`，旧逐行时间 `2021-04-05T06:07:08Z`；running revision `pm09-old-revision-2011`。另一个 counter scope 用不同时间/整数，防止统一时间或聚合替代。独立已存 readiness=`offline` 且旧时间；非零 Draft/version/applied、Client/Binding、A/B/水位、Task、credential 与其他 Node 作为最小保全状态，必须记录实际合法 fixture，不能伪称执行证明。PM可在亲跑前更换固定 literals，不能按输出反填期望。

必要结果：
1. 正常 embedded SPA / real HTTP / SQLite / 原 shared SSH→真实CLI→Agent→parser→polling，主Node五段完整值/大整数/分段时间及确认缺失或 false，readiness不变；未采集Node为null。实际默认30秒下一轮原F11不重计，最近收到刷新而旧行时间保持。
2. 实际源失败至少覆盖 traffic 错但其他段保存、其他段错但有效traffic入账；原 raw byte/time 读回/原 parser 完整相等、合法空与Unavailable/段error和nullable确认精确保留。目标不符拒存原整份；有效traffic/确认错目标的独立入账边界做必要定向证明。
3. 新表真实 SQL 写失败（已有旧值上以 trigger ABORT）保旧 raw/time，原有效traffic本轮仍准确入账/F12事实不被回滚或重放；原F11实际SQL失败仍可保存完整观察；F12错误保Ingested/Contribution及原cause。不需重跑F12全网络矩阵，复用已交真实coordinator并给最小阶段证据。
4. 关闭采集目标后，新Controller同DB/key和新browser仍经正常GET/控件读旧完整观察，GET/刷新零SSH/零写/零Draft初始化/零Task；用独立SQL全行列/schema对比，把原后台polling允许差量与GET分开。HTTP读取真实失败/移除故障后手动恢复，不用mock证明此链。
5. 原DeleteUnused新来源单独引用返回409、未引用可删；其他旧八表/ABORT矩阵按未改provider复用。迁移前原schema/data、升级后只增附属表/metadata；同DB-key重开幂等。
6. 必要 Go 定向/包检查、REST精度、NodeDetails/受影响Nodes交互、TypeScript与normal embedded build；包含target/source/重读/关闭迟到隔离及原独立输入/Task关联保全。完整审查真实diff/provider-consumer；产品证据充分即收口，不追覆盖率或复制旧数量目标。

PM 必须本人检查输入/断言/实际输出并亲跑上述关键入口，不能接受 Worker PASS 文本。若必要材料缺少，由原未accepted Worker修复；PM仅修自己一次性探针错误。所有失败原日志保持，成功证据不替换失败历史。

## 实现、证据与剩余项

Worker WORKER-PM09-2011 已完成同一生产链：migration3007/snapshots 同库完整 raw+Controller received_at 保存，原 F11/coordinator/F12 先执行后独立保存；迟到旧收到时间不覆盖新值，SQL cause 和并发阶段错误保持，runtime 目标错拒存整份而有效 traffic 仍入账。新增 GetNodeDetail 函数投影注入、bodyless GET/no-store 与正常 Nodes 明确详情/关闭/重读；精确十进制64位字段、nullable值/段失败/Unavailable/原 scope 行时间与完整确认 limits 按安全边界投影。DeleteUnused 原同 tx 新增第九来源和真实 RESTRICT FK。原 parser/shared SSH/default30s/F11/F12/readiness provider、旧 rich ApiClient.getNode/NodeDetail/mock/Xray/useApiData 均保留；旧 rich 接口仍不可用于正常真实详情，新 consumer 使用独立 getNodeDetail。

可重跑材料说明与实际边界：[Worker README](/work/xui/.local/worker-pm09-node-latest-details-2011/README.md)，入口 `/work/xui/.local/worker-pm09-node-latest-details-2011/source/run.py`，提交内入口 `cmd/xpanel-controller/production_polling_integration_test.go#TestNodeLatestDetailsExternalInputMaterial`。接受外部 input JSON、独立 literals、全新 DB/key/run-root；client_* 值映射 client 方向行，secondary_* 映射 inbound 行，不混为 node 汇总。材料采用真实 Controller/embeddedSPA/HTTP/SQLite/sharedSSH→CLI→Agent→原parser，不 seed 新表、不 mock 采集；Node 端原 Repo/CounterRepo/证书/保全状态为 fixture，proc/sys/dev 读受控宿主，systemctl 只隔离读取属性。实际 pinned Xray 空 listener，PRoot `/proc/PID/exe` 限制如实形成 version Unavailable；确认为 false/no_live_window，F12 真正 Agent 收到并保存 eligibility，但无已应用 bundle/source，execution unavailable/source failure。不是当前 online/ready/Apply/网络执行证明。

实际证据：
- [run-06](/work/xui/.local/worker-pm09-node-latest-details-2011/run-06/result.json) 用 PM oracle；[run-07](/work/xui/.local/worker-pm09-node-latest-details-2011/run-07/result.json) 用 [独立替换输入](/work/xui/.local/worker-pm09-node-latest-details-2011/alternate-input.json) 和新DB/key；[run-08](/work/xui/.local/worker-pm09-node-latest-details-2011/run-08/result.json) 经提交内入口亲跑。各目录保原stdout、parsed/typed DeepEqual、DB BLOB byte equality、正常browser txt/png/HTTP responses、阶段原日志。PM 亲验发现旧材料 dump(name) 被循环表名覆盖，polling/reopen/读故障的内存schema/全行比较通过，但各阶段磁盘快照覆盖到 templates.json；旧run不能作为独立多时点完整快照证据。首轮/30秒repeat/traffic真实源错/certificate真实源错/新保存ABORT/原F11 SQL失败/停采集后同DB-key新Controller与browser零SSH零写/真实HTTP500与手动恢复均通过。run-08 再核正常409与无引用删除；新增来源单独占用和FK由定向SQLite测试证明，未重跑旧八表/ABORT accepted矩阵。
- [targeted-delivery.log](/work/xui/.local/worker-pm09-node-latest-details-2011/targeted-delivery.log)：原poll定向、完整保存阶段与多cause、完整安全投影、同库GET/真实读取失败、迁移/幂等/旧数据、新DeleteUnused来源通过。[material-entry.log](/work/xui/.local/worker-pm09-node-latest-details-2011/material-entry.log) 外部输入真实入口46秒通过；[production-command-v2.log](/work/xui/.local/worker-pm09-node-latest-details-2011/production-command-v2.log) 原命令真实Agent/CLI/默认repeat/GET接线64秒通过。原fixture缺eligibility policy 的F12失败改为如实阶段断言，不改provider。
- [nodes-page.log](/work/xui/.local/worker-pm09-node-latest-details-2011/nodes-page.log)、[node-details-delivery.log](/work/xui/.local/worker-pm09-node-latest-details-2011/node-details-delivery.log)、[typecheck-delivery.log](/work/xui/.local/worker-pm09-node-latest-details-2011/typecheck-delivery.log)：原管理/Task关联与输入、新详情target/source ABA/重读/关闭/卸载迟到隔离、REST大整数精度、TypeScript通过；每run正常web build与embedded运行通过。

整包检查 [go-packages.log](/work/xui/.local/worker-pm09-node-latest-details-2011/go-packages.log) 发现未改 scheduler startup 测试异步日志串入下一测试的旧竞态；同测试 [scheduler-isolated.log](/work/xui/.local/worker-pm09-node-latest-details-2011/scheduler-isolated.log) 隔离通过，不扩改原调度行为。run-01..05/旧测试失败日志保留，不替换为成功。[startup.json](/work/xui/.local/worker-pm09-node-latest-details-2011/startup.json) 本人真实 thread/turn、Sol/xhigh、never/full、自有环境和clean detached；[reference.md](/work/xui/.local/worker-pm09-node-latest-details-2011/reference.md) 本人实读实际Reference与采用/拒绝理由。

定向材料返修 `pm09-2011-repair-material-snapshot-names`：仅分开 `source/run.py` 的 `snapshot_name/table_name`，不改 SQL/断言或固定产品 `f42e271f`。旧入口/README/delivery与336个旧run文件哈希保存在 [repair-snapshot-names-before](/work/xui/.local/worker-pm09-node-latest-details-2011/repair-snapshot-names-before/old-run-sha256.json)，全部未变，不重写旧run。用独立替换输入、全新DB/key/root经提交内入口 [run-09-snapshot-names](/work/xui/.local/worker-pm09-node-latest-details-2011/run-09-snapshot-names/result.json) 复跑12项通过（[45.32秒日志](/work/xui/.local/worker-pm09-node-latest-details-2011/repair-snapshot-names-run.log)）。七份各阶段命名snapshot均可读、每份完整16表/列/行/BLOB，无 templates.json；[磁盘独立读取核查](/work/xui/.local/worker-pm09-node-latest-details-2011/snapshot-names-verification.json) 核时间顺序、polling仅四表差量、reopen与read-failure前后全schema/行列相等、after-all-get行列相等、原CLI/raw一致。人工读故障恢复的schema表名双引号差异单列。修正版入口差异与新delivery见 [repair-snapshot-names.diff](/work/xui/.local/worker-pm09-node-latest-details-2011/repair-snapshot-names.diff) 和 [delivery-snapshot-names.json](/work/xui/.local/worker-pm09-node-latest-details-2011/delivery-snapshot-names.json)；返修交回时PM尚未accept，后续亲验见下节。

Worker实现/必要材料已交回，canonical/catalog/current由 PM 单写。具体commit与delivered回执见原消息箱；PM独立终验见下节，合并/归档终态取原Issue。

## PM 独立验收与收口

PM09-2011 已独立审 Worker fixed `f42e271f` 的完整 diff、原 provider/实际 caller 与安全 consumer，集成为 `954080ce`；返修 `a10f6cc6` 仅改本任务证据说明，材料入口只修命名变量，产品没有变化。当前完整能力通过 PM 产品验收；唯一 [PR #2014](https://github.com/wcyws/xui/pull/2014) 同交实现、本任务及13份授权current/catalog，精确merge/Issue/Worker accepted-archive与Git回收终态取 #2011/原消息箱，不预写未来终态。

派工前 PM [独立输入与预期](/work/xui/.local/pm09-node-latest-details-2011/pm-oracle-v1.json)：Node `pm09-observed-2011`、未采集Node `pm09-uncollected-2011`、Client `pm09-client-2011`；client上/下行 `9007199254741217/117`、本地cycle `29`、时间 `2021-04-05T06:07:08Z`，另inbound `503/809/37` 与 `2022-08-09T10:11:12Z`；旧running revision `pm09-old-revision-2011`、旧readiness offline/`2020-01-02T03:04:05Z`。PM用同一冻结预期、全新DB及自动生成新32-byte key亲跑原生产链；Node端Repo/CounterRepo/PEM是采集输入，不直接seed新表，旧readiness/Draft/version/applied/revision/Task/Binding/A/B为明确保全fixture，不冒充本次Apply。

亲跑命令：

```sh
python3 /work/xui/.local/worker-pm09-node-latest-details-2011/source/run.py \
  --repo /work/xui/.worktrees/pm09-node-latest-details-2011 \
  --input /work/xui/.local/pm09-node-latest-details-2011/pm-oracle-v1.json \
  --run-root /work/xui/.local/pm09-node-latest-details-2011/pm-independent-run-v2
python3 /work/xui/.local/pm09-node-latest-details-2011/verify-independent.py
```

[修后正常运行12项结果](/work/xui/.local/pm09-node-latest-details-2011/pm-independent-run-v2/result.json)、[原日志](/work/xui/.local/pm09-node-latest-details-2011/pm-independent-run-v2.log)和 [PM独立磁盘读取核查](/work/xui/.local/pm09-node-latest-details-2011/pm-independent-verification.json)均通过。入口SHA256为`2b80765865fdf0dc6b27a1e8556559f28d5eaf7573074aefef14a26d726769ff`。七份独立命名快照每份完整16表/列/行/BLOB，polling前31行、后33行，仅原B账本/水位/hostkey和新观察四表变化；readiness和其他12表原值保持。新表前向迁移只增一表和一metadata记录，原15表业务值不变。原SSH stdout `raw-007.json`与保存BLOB字节相同，原parser typed DeepEqual通过；大整数保持string及原值，收到时间不替换各行旧时间，正常页面显示全部五段与未确认runtime。

PM亲跑并读取原阶段日志：实际traffic源错仍存其他成功段；缺真实PEM时traffic有效入账；新保存ABORT保原raw/time而F11提交及F12结果保留；原F11 SQL失败仍保存完整观察且原cause可见。实际F12经原CLI/Agent保存资格，但fixture没有applied bundle/source，`saved=true/execution=unavailable/failure_phase=source`，不伪称执行。实际Xray进程/RSS与空listeners被采集；PRoot版本读取限制如实为Unavailable，service-manager只隔离只读属性。runtime为false/no_live_window，旧running行不成为当前执行证明。

停SSH/Agent/Core后用同DB-key新Controller和新浏览器打开/关闭/重读：七份磁盘材料中before/after-reopen及read-failure-before/after分别完整schema/行相等，SSH命令日志无新增；最终GET前后所有行相等。人工ALTER TABLE读故障/恢复只留下sqlite_master表名引号差异，独立列出，不冒充GET写入。真实HTTP500保safe code/request_id，手动重读恢复；未采集null与失败区分、管理输入保持。正常409/无引用删除通过；新表单独引用/FK保护由定向SQLite检查，不重跑#2009旧八来源/ABORT矩阵。

PM还亲跑新完整保存阶段/安全投影/同库HTTP/3007迁移/新DeleteUnused来源定向Go检查与router检查（[定向日志](/work/xui/.local/pm09-node-latest-details-2011/pm-targeted-tests.log)、[router日志](/work/xui/.local/pm09-node-latest-details-2011/pm-router-tests.log)），原命令真实Agent/默认30秒测试64.524秒通过（[原命令日志](/work/xui/.local/pm09-node-latest-details-2011/pm-production-command.log)）。原NodesPage与新NodeDetails组件/REST精度/target-source ABA/重读/关闭/卸载检查通过，正常web build及embedded浏览器通过。原整包scheduler日志串扰失败仍按Worker原记录保留，不把未改上游全部重验设为Gate。

PM首次run的内存断言通过但快照文件覆盖，已作为明确材料缺陷返修；旧run及原失败证据保留，不能用首次run冒称完整多时点落盘证明。修后上述新run重新亲验和逐文件比较补齐了该缺项。获准12个catalog行只改67个允许字段、96个MD镜像字段与两条实际边；非白名单raw行/MD块、永久owner/points与STATUS保全段均未动，[文档核查](/work/xui/.local/pm09-node-latest-details-2011/documentation-check.json)。history/applied/可信readiness、当前网络执行与完整Node CRUD仍独立；没有新增产品审批项。

### #2011 当前文档补正（原 delivery 1183 退回）

Supervisor在产品PR2014合并后核对发现当前文档尚有缺项：WEB的deleteNode表格及当前删除说明未完整列入第九来源；四个catalog字段仍同时保留当前“八表”和后附“九来源”，Node详情说明又误挂在ShortID章节。产品证明、材料返修和Worker原生命周期已核通过，但PM delivery1183因此退回，不能把原终包视为本目标最终完成。

按同一#2011授权，以原assigned的`codex/pm09-node-latest-details-doc-fix`仅作必要文档修正：WEB当前入口及说明统一九来源，Node详情移到API boundary下并从API表链接其唯一正文；C01-F09/C03-F03/C02-F12/C29-F02原位整理当前九来源条件，CSV与四个完整MD块的对应字段一致。#2009旧八来源/15表/ABORT证明、其余raw行/MD块、调用边、owner/ID及产品字节保持。原final-package/closeout/delivery1183原件保存在`/work/xui/.local/pm09-node-latest-details-2011/before-doc-fix-1183/`，不覆盖旧终态记录。

本次仅核文档全文、内部链接、允许字段差量及未变产品bytes，复用上述PM产品亲验与Worker accepted/archive，不重跑产品或唤醒Worker。唯一必要doc-only修正PR及其合并、Issue和分支回收、新delivered终态取原#2011和消息箱；它不属于新产品能力周期。

定向文档核查已通过（`/work/xui/.local/pm09-node-latest-details-2011/doc-fix-verification.json`）：仅上述四个文档路径，CSV四行七个responsibility/state_contract字段变化，四个MD完整块的40个对应字段与CSV一致（含补齐原Paths/Worker task镜像）；其他raw行/MD块、edges、STATUS与全部产品文件保持。WEB的#2009历史验收段逐字不变，Node详情正文逐字不变且仅一份、正确隶属API boundary，新增锚点链接可定位。原DeleteUnused源码只读核得九来源；无产品重测或新Worker动作。
