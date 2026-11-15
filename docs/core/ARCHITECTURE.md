# XUI 技术框架与代码边界

> 产品行为以 [PRODUCT](PRODUCT.md) 为准：中心保存、单配置 Apply、节点额度 A 与跨节点用户额度 B；本文定义调用和状态 ownership。文档修订与验证范围见 [REVIEW_PROGRESS](REVIEW_PROGRESS.md)，不代表产品实现已经闭环。

通用启动只在涉及架构/依赖判断时读取“总体框架”和“依赖方向”；领域任务再展开相应章节。本文的实现状态须回到 STATUS/PM current 核实，不据旧接口说明派遣。

## 总体框架

XUI 采用单仓库、Go 模块化单体 Controller + React/TypeScript SPA + 自治 Node Runtime。

```text
Browser
  → Controller REST API
    → Controller domain/service/repository
      → SSH/SFTP
        → xnode CLI
          → Unix Domain Socket
            → xnode-agent
              → Xray / local SQLite / system adapters
```

- Controller：Go 模块化单体、SQLite、React + TypeScript + Vite。
- Node：`xnode-agent`、`xnode` CLI、Node SQLite、Xray 和 systemd adapters。
- 部署形态按 [PRODUCT](PRODUCT.md#controller-运行与交付裁决)：Controller 必须支持 Docker 镜像/容器启动，浏览器经内网或公网访问其 UI/API，也可直接安装在物理机或 VM；Node 通常位于外部供应商 VM。当前本地 Controller 与用户测试 VM 只是一套测试部署，不要求两端同机或同容器。
- Controller镜像沿[#2032](../pm/PM00/workers/controller-docker-deployment.md)的固定Node/Go工具链与fresh生产构建，当前#2056运行层含CA、嵌入SPA的Controller及固定官方Xray26.7.28客户端，exec ENTRYPOINT。整SQLite目录、持久key、显式TLS与容器层分离；原镜像的正常LAN/共享SSH/同DB-key替换证据仍按其固定版本保留，新逐入口检查及配套Linux发行见[PM09合同](../pm/PM09/workers/node-health-probe.md)。[使用方式](../pm/PM00/CONTROLLER_DEPLOYMENT.md)区分历史镜像与当前构建；test内独立runtime的hostnetwork不成为产品privileged/宿主socket或同机Node要求。
- Controller 主动连接 Node；Node 不主动回连，不开放公网管理 HTTP。
- Controller 离线后，Node 继续维护 Xray、当前运行配置、本地计量/节点额度、已下发用户限制、到期、证书续签和恢复；中心恢复后补账并同步跨节点用户限制，允许延迟超额。
- 不引入 Redis、消息队列、PostgreSQL、微服务或分布式一致性系统。

### Controller process 与 runtime delivery

- `cmd/xpanel-controller` 是唯一用户可运行的 Controller composition root。它必须消费 canonical config，
  打开/迁移 DB，构造既有真实 services/router，提供真实 HTTP/HTTPS listener，并按 context 完成 bounded
  shutdown；不得使用 fake/no-op provider制造启动完成。[Controller备份恢复](../pm/PM14/workers/controller-recovery.md)由此DB-owning root按代接收本次原Task后的内存请求：等待旧HTTP/SSE/Dispatcher/C22/B/proxy/SSH实际结束，保一致原副本/当前receipt，再关DB、安装、Open/Migrate/Build新代。C01-F04仅保旧main/WAL/SHM并rename，重开/构造由root分别调用；constructor不执行业务。新代整轮纯F11后周期/F12才开放正常准入，旧Task不重放；真实listener失败纠正同Task并保cause/原件，无第二队列或恢复框架。
- HTTP/HTTPS 是两个独立 transport，至少启用一个；默认 HTTP 端口 `80` 开、HTTPS 端口 `443` 关。配置字段/文件/env 合同已在 PM00 current 中冻结，消费现有 Controller config，禁止另建来源。
- [管理健康与逐入口检查](../pm/PM09/workers/node-health-probe.md)由原30秒SSH snapshot提供独立AgentHealth及源时间，可信结果写node_snapshots，未知失效旧readiness；原summary全Node/90秒/最早源时间不变。逐Node+Inbound显式现有用户选择存同库3009，app注入原applied exporter/native输入，telemetry不反向导入export；串行官方客户端经唯一loopback SOCKS访问固定HTTPS204，每连接10分钟/错开5秒、结果12分钟后stale。GET卡片/选择只读，手动node.probe复用同poller和执行器、原Task/Dispatcher，旧Task不重放；退出回收客户端后关共享资源。Linux发行入口同时提供两binary，Docker构建期固定下载并校验客户端，不运行时取latest。
- [Dashboard 每Node最近资源](../pm/PM16/workers/dashboard-node-resources.md)与[最近计量/中心A](../pm/PM16/workers/dashboard-node-traffic.md)经 C29-F01→既有 C02-F10→C03-F04→同库安全观察，复用同份system八段/Xray四段/traffic四scope；中心当前A另经C02-F01附属GET traffic-policy→C23-F01附属GetNodePolicy纯读。[#2075最近在线身份](../pm/PM09/workers/node-online-observation.md)沿同份详情GET消费独立xray_online，显示原ClientID去重列表/身份数和Node observed_at/中心received_at/read_at，可信成功空才0、缺/失败独立不可用；来源为原Agent owner配对同代/实际flag/身份后只读固定Core GetAllOnlineUsers，不由当前Binding或流量拼在线。[#2079跨Node总览](../pm/PM16/workers/dashboard-online-overview.md)仅把原NodeResources同次详情读取状态回传给C29-F01，在全部配置Node目录内按原ClientID精确取并集，逐ID保完整来源Node及source/revision/Core/version和各observed_at/received_at/同次read_at。全部当前在线观察成功才完整，全部成功空才总数0；局部只称已取得集合，缺错/加载不计零，新读或失败不复用旧成功冒当前完整。不同Node最近保存观察不要求同一瞬时、不推当前全局在线/自然人数/连接数。沿原30秒与两局部详情重读更新，API/Node含ABA/移出移入/刷新/卸载隔离迟到，无新GET/后端/采集/缓存或SSH；精确原整数/B、逐行/接收/读取时间、零/未知/独立错误保持。历史cycle不与当前quota相减为余额/百分比，不推当前ready、代理、应用或施限；Node接收历史另走[#2065](../pm/PM09/workers/node-traffic-history.md)的独立Statistics；系统/Xray范围历史由[#2067](../pm/PM09/workers/node-resource-history.md)在Statistics独立资源面板消费；三类scope范围由[#2069](../pm/PM09/workers/node-scope-history.md)复用同份raw接独立Statistics面板；中央B正入账范围由[#2071](../pm/PM10/workers/client-b-history.md)独立链承接，[#2073](../pm/PM16/workers/client-b-overview.md)在其相同已加载事件上提供全体/Client/来源Node三种精确分组；自然人数/精确连接、其它计量聚合与F07缺专属来源继续原owner；原summary/cards和#2056执行周期保持。
- polling/telemetry 是 optional capability，不是 HTTP/API/SPA startup hard dependency。缺失或失败只改变
  read-side availability，并保留真实诊断；不得阻止主 listener，也不得伪造 ready。
- `SecretCodec` key 由 startup/config 边界从持久化文件和/或环境变量取得；同一 key 必须可跨容器 rebuild
  复用，缺失/无效时 fail closed，不得换钥匙。输入名称、优先级、编码、长度与校验按 PRODUCT 的已冻结合同；codec/repository 不自行加载配置。
- production SPA build artifacts 通过 compile-time embedding 进入 Go executable；PM16 拥有 Web build，
  PM00 拥有 Controller embed/provider/composition，两者通过既有 production build/embed provider 接入。运行时不读取外置
  `web/dist`。
- HTTPS certificate/key 按 PRODUCT 已冻结的 JSON/env 显式 PEM 文件合同加载，禁止 fake/self-signed 自动兜底。PM12 的
  Node certificate autonomy 不自动成为 Controller HTTPS certificate provider。

- `/nodes`管理链复用同Controller的真实凭据/持久Node、显式fresh SSH及原精确Bootstrap与九字段Task读取。信任留在同DB原node_ssh_host_keys：2014前向迁移保旧key，legacy endpoint未知/待确认；首次无行自动记录，变化由用户确认候选后fresh观察与短事务endpoint/version CAS更新。Node地址变化同事务标pending，pool借用/发布核同源snapshot，generation阻断late dial。确认不认证或自动测试/安装；managed仅说明本次管理基础，业务配置仍需显式Push。唯一合同与PM现场验收见[PM02任务](../pm/PM02/workers/node-onboarding.md)。
- [#2001正常已有Node编辑](../pm/PM16/workers/node-edit.md#pm-独立验收与交付)已接 C29-F02→原 C02-F11→C03-F02→原 repository/pool 的附属 consumer，并通过PM独立正常嵌入SPA/freshDB-key/15表schema/同DB-key新Controller-browser控件亲验；无新后端/DB/schema。只变化 alias/host/ssh_port/已有credential_id，返回原大写完整 Node，真实列表/管理目标刷新；局部编辑与同目标管理互斥，连接字段或API换源失效旧 SSH/challenge/安装前提，旧 Task 保原关联；新API列表pending/failed不消费旧目标/凭据，同API刷新/alias-only保原管理输入。host/port只改原trust confirmed/version；credentialID-only只清pool，alias-only保持。保存不连SSH/确认/安装/Compile/Push，不改独立Draft/身份/A-B/历史或polling。
- 同ID凭据认证保存沿 [PM02 #2003唯一合同](../pm/PM02/workers/credential-invalidation.md#唯一结果与行为合同)：PM02窄同步来源在原Update提交后以原context一次NodeRepo.List做精确CredentialID映射，PM00 C00-F08绑定到原PM03 shared CloseConnection逐Node失效，后续正常consumer通过原ResolveAuth读新持久认证。来源不携秘密/完整实体；name-only和保存失败不失效，提交后list/close失败保saved view并安全诊断，trust与独立业务状态保持，无自动测试/安装/Compile/Push或通用event bus。
- [PM16 #2005](../pm/PM16/workers/credential-edit.md#pm-独立验收与交付)已接通既有凭据网页附属 consumer：C29-F02 明确选择安全四字段 target→原 C02-F74 exact-ID PATCH→同 credential/codec/SQLite→真实安全 list。name/type 只变化字段，非空新 username/secret 原 UTF-8，空替换保持，秘密不回读或持久于前端。关联管理局部互斥，成功或可能提交的未知认证 Save 清当前精确关联 Node 的旧 SSH/challenge/安装前提；name-only 与明确失败保原有效输入，旧 Task 保原 Node。target/API/Refresh/Cancel/unmount 迟到隔离，不整页 remount 清独立 A/历史；#2003 原后端失效证明复用，新 SSHTest 的主动 Close 只证新认证消费，无 Go/schema/依赖或自动测试/确认/安装/Compile/Push 变更。PM本人不同新literal/freshDB-key正常嵌入SPA/原HTTP/SQLite、真实更新失败恢复、完整15非空表/schema和同key新Controller/browser安全控件回读已通过；两种原显式新认证仅消费证明。真实Save settle前保持exactID/source局部锁，晚到结果只清当前精确关联旧前提，不恢复旧editor/写入新来源。完整断言及边界取本题合同/Issue。
- [PM16 #2007](../pm/PM16/workers/credential-delete.md#pm-独立验收与交付)已接通并独立亲验网页无引用凭据单删的附属 consumer：C29-F02 明确已读安全目标/最终确认→原 bodyless exact-ID C02-F75→C04-F03→C01-F61/同库 Tx 与 SQLite RESTRICT。原 report 恰含同 ID，成功真实 list 及本页创建/NodeEdit/Clone安全选择重读；pending/failed 不消费旧凭据，相关输入及独立 A/history保持。删除确认与同凭据编辑/相关保存局部互斥到实际settle，目标/API A→B→A/重读/Cancel/unmount 隔离迟到结果；失败保原确认，unknown 不重放。私有码 CREDENTIAL_IN_USE 原 common 实际映射HTTP500 INTERNAL_ERROR/generic message，不造409或新mapper；无Node解绑/删除/级联、新pool失效或自动远端动作。PM本人不同预先literal/freshDB-key正常embedded SPA/原HTTP/真实SQLite、Cancel/两种单删/真Node引用500/真AFTER DELETE abort零partial与原确认恢复、同key新Controller/browser三个安全控件亲验通过，25结果/16全15非空表完整schema快照仅三个exact credential行消失。八组focused/TS/normalbuild通过，幸存Clone确认/回执/error和typed信任candidate/旧endpoint-version、管理输入/Task原关联/独立A保持；原polling六诊断与独立0写分列。原 #2005/#2003 provider与证明边界保持，无Go/schema/依赖或通用dialog框架。
- #2018同caller-owned SQLite前向3008/create_task_logs保存独立有序日志；AppendLog在原短事务首句MAX+INSERT原子分配sequence，SetPhase只写phase/progress/updated_at。runner与原node.push执行点写固定安全system记录，反馈失败保cause并继续原必要Apply/Finalize/结果尝试，终态在末次日志尝试之后。events只用同TaskRepository.Get/ListLogs短查询，500ms观察、每批256/连接1024，不持事务等待、不写库或SSH；HTTP BaseContext随Controller取消，原Dispatcher/SSH/DB所有权保持。正常Tasks consumer精确ID/来源隔离、显式replay和同库重开已亲验，完整合同与证据见[PM00任务](../pm/PM00/workers/task-feedback.md#pm独立验收)。
- Push、Bootstrap、固定apt索引刷新、准确内核包安装、标准GRUB默认、明确Node重启、明确模式包升级、单次用户命令、[#2044有限网络调优](../pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验)及[#2046明确组件清理](../pm/PM13/workers/provider-cleanup.md)使用同一Task registry/runner/Dispatcher。BuildController复用原Node/Task repositories、TaskCreator和共享认证SSH Run/RunStream，构造各域service、注册node.apt.update/node.kernel.install/node.kernel.default/node.reboot/node.system.upgrade/node.custom.command/node.network.tuning/node.provider.cleanup并注入Services；构造仅注入/注册，不执行业务。StartController在一次Dispatcher.Start前分类各域旧queued/running，保已有exit/观察并且不从payload恢复admission或重建命令。退出取消排空后解除本Controller凭据失效绑定，再关原SSH，caller关DB；default polling保持，无新DB/迁移/Dispatcher/pool。
- [正常Cloudflare地址与代理 #2192](../pm/PM12/workers/cloudflare-dns-records.md)复用同Certificates.Service、GetHostname/GetProvider、SecretCodec与原Task/registry/唯一Dispatcher。三个附属HTTP只运输明确hostname/new或exact record ID及A/AAAA/IP/TTL/proxy；中心hostname保存不执行CF或镜像DNS字段。执行用官方v6.10.0的New/List/Edit/Get与Zone.Get，明确maxRetries0，SDK下一页以现WithMiddleware保caller ctx；只PATCH明确content/ttl/proxied或单项proxied，不经SSH/Node。原Task先保存检查事实，再一次写入及对同ID独立Get，requested/before/mutation/observed/read_at与失败/unknown分别成立，完整配对才领域success/100；Task持久/runner终态为success/failed，既有HTTP mapper只把success表示为succeeded，另八字段含opaque payload原样复制。私有Bearer不入Task/日志/HTTP，持久失败保最后已录阶段，不把CF变化和中心写库当原子事务。BuildController仅注册两DNS kind；Start在原Dispatcher前只分类旧queued/running为unknown/process_interrupted，保事实且不恢复admission或重放。正常Certificates确认/Cancel和原Tasks exact-ID链接消费该链，同DB/key重开沿原root；无新DB/migration/队列/后台同步或证书动作。
- 原System provider行为保持：[apt](../pm/PM13/workers/apt-update.md)固定索引刷新、[kernel-install](../pm/PM13/workers/kernel-install.md)准确三字段/执行前同KernelListReader复核；[kernel-default](../pm/PM13/workers/kernel-default.md)GET只读实际dpkg/image/current menu/config/env，无Task/生成，POST entry_id/snapshot与一次性admission经标准预览/唯一fixed-ID drop-in/update-grub及有效config-menu-env回读，保env/其它菜单参数。安装或默认设置不等于运行内核，next/prev覆盖保持。[reboot](../pm/PM13/workers/node-reboot.md)bodyless确认后一次标准RunStream、精确CloseConnection失效旧generation，再原认证/trust的boot_id与C25-F01完整SystemInfo有界只读恢复；300秒内不同boot并同boot完整info才rebooted/100，接受/断连/连通不足，不重trust/重放/Ping/NodeIPC或推Coreready。[system-upgrade](../pm/PM13/workers/system-upgrade.md)严格mode、私有一次性admission、dpkg before/一次固定apt/after及可选kernel probe，真实退出与包观察分开，不自动索引刷新/reboot；[custom-command](../pm/PM13/workers/custom-command.md)完整原shell文本、已保存账号一次非交互RunStream，独立增量UTF8 producer保合法原文/普通URI/长行/无末LF，经原Feedback/TaskLog追加；退出/null与output_complete分别真实，不套apt URI变换，完整性只按原实际流与持久结果。
- [System 自存快捷命令 #2235](../pm/PM13/workers/command-presets.md)由 C00-F03 在同一个 Controller SQLite 前向注册 3015。C00-F04 用原 DB/Transactor 构造库，C02-F01 追加四条中心 CRUD。写入复用 `ValidCustomCommand` 并在提交前读回。C29-F13 显式 Load 调原 `onCommand`，使旧确认失效。原 Confirm 经 C02-F53、C25-F11、共享 Dispatcher/SSH，原 Tasks 回看结果。库 CRUD 与载入只有中心状态读写。
- NetworkTuningService/ProviderCleanupService复用同Node/Task repositories、Creator/registry/单Dispatcher与共享认证SSH，注入Services.NetworkTuner/ProviderCleaner及原planned adapter；构造只注入/注册，Task一次性admission只在本进程。网络调优仍严格唯一三键：定向观察→一次sysctl-w→非0仍after→准确运行后marked自有file写与字节回读，真实applied/failed/partial/unknown保运行-持久分别事实，不rollback/retry；BBR新连接/FQ不tc改现队列/TFO需应用支持，持久输入不保证加速或重启后/Core ready。清理附属GET经Node.Get/原Run只读OS、准确unit/包归属/传播和完整APT simulation，ready snapshot绑定Node/选择/状态/身份版本/动作且排除采集时间；POST严格services/packages/snapshot，只创建原queued Task。Task先reprepare比snapshot并持久before，确认范围外零mutation；一次标准stop、after_stop证明inactive/MainPID0/Result success且启用保持才继续一次标准remove，临时专属DPkg Version3 hook在dpkg前核全部实际REMOVE，保原hooks/配置且不输出配置空间。after按真实provided_by/包removed/unit文件消失解释nullable或cached字段，stop与remove事实分开；非0/缺退出保partial/unknown，complete才100。真实阶段progress0/双流/末结果沿原Feedback/payload/log，末日志尝试先于runner终态；合法source node.network.tuning/node.provider.cleanup，原Task九字段/TaskLog/SSE/Tasks不变。原Start前仅分类各kind旧queued/running为failed/unknown/process_interrupted，保已有事实/log，不恢复admission或SSH重放；资源退出仍取消排空→解绑→关共享SSH→caller关DB。原[#2044证明](../pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验)按版本复用；本题输入/命令/真实亲验取[唯一清理task](../pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验)，不增加DB/迁移/队列/平台/Node IPC。
- 初始管理安装输入由Controller固定 PUBLIC wcyws/xui-releases 可信发行与空typed BuildNodeIR→CompileNode产生；Node install adapter接唯一Compiled.JSON及同源canonical Agent API，调用官方checker与StartConfiguredCore。它不写业务Draft/A/B/Bundle/revision；fresh health/snapshot的managed只属于本次Task，缺source仍unavailable。源码仓库保持PRIVATE；发行仅公开manifest元数据与六资产，公共tag绑定metadata R，manifest声明私有源码H；resolver按R核metadata与已验digest的manifest字节一致并冻结H/R，不推私有Git对象。正式发布与现场验收见[PM03唯一任务](../pm/PM03/workers/bootstrap-managed-node.md)。

- [PM02 #2009未使用Node受限删除](../pm/PM02/workers/unused-node-delete.md)当前接入正常Nodes→新bodyless exact-ID C02-F12→C03-F03→同DB C01-F09附属受限入口；一原tx核存在及Draft/Revision/Binding/trust/snapshot/A-policy/watermark/Task原八表加node_observations/node_traffic_history十来源任意行无，才只删Node并回同ID单字段report，empty/disabled/zero/历史Task也409，missing404，SQL原500/cause/request_id。原genericDelete/schema/sharedSSH/polling/Task资源不改，root只同库注入、router52→53。局部exactNode/source双向实际settle互斥、失败原confirm显式恢复/unknown不重放、真实list与提交分列、迟到隔离和幸存Clone/Task原关联/独立A-history保留；无解绑/删凭据附属行/远端卸载/新pool失效或自动SSH-Compile-Push。完整级联仍后继；PM本人独立正常SPA-HTTP-SQLite与同key新Controller-browser验收通过，40结果/19完整快照/15非空表全schema及行列BLOB仅明确Node差量，true AFTER DELETE先写后ABORT零partial/原confirm恢复已核。实际source/外部预先输入/命令与限制取本题，旧accepted矩阵按未改provider复用。

- [Client B 最近成功登记尝试 #2168](../pm/PM10/workers/client-sync-readback.md)由原公开 F12 在原预读后、网络前写同代 DB 的 2018 单行 carrier；exact Client/attempt 条件完成，旧完成不覆盖后登记未知。四个生产构造仅注入真实 recorder，不新建 DB/后台 owner；记录故障保原业务 cause 和中央提交。C23-F05 纯读当前资格/完整 Binding/最近尝试 → C02-F40 bodyless no-store GET → 正常 Clients 独立 panel。Task/exact cycle/raw 各自保留，读取不 SSH/重放，历史 same/complete 不成为当前执行真相。

### Node接收观察历史与Statistics #2065/#2067/#2069

原BuildController共用probePoller（含原production_polling fallback）在一次SSH/CLI/parser、同次received_at上，保独立health/F04-F11-F12/latest后分别尝试history。snapshots.Definitions前向3010在同callerDB新增node_traffic_history/raw与固定宽度UTC时间/稳定sample_id，不改latest为MAX(history)，各阶段错误不撤销其它成功。telemetry复用原parser与完整目标校验/安全投影，经dashboard Node范围reader与C02-F01附属history GET给正常Statistics；Node.Get→范围keyset纯读，初页sample-ID上界固定本次快照，不触发SSH/Task/写入。原DeleteUnused同tx多加history第十来源/FK RESTRICT，不级联清历史。

正常REST页面明确Node/UTC[from,to)、实际接收时间离散点及精确原整数B/row时间表、显式重读/真实续页与已加载范围；current mode另经原traffic-policy纯GET，历史当时mode未记录。累计/cycle不SUM为区间消费、不推速率/余额/ready或施限，完整原链取[Node历史合同](../pm/PM09/workers/node-traffic-history.md)。

[#2067资源范围reader](../pm/PM09/workers/node-resource-history.md)直接复用同一C01-F38完整raw页；C22-F06/F07分别经原parser/完整目标校验与system/Xray安全映射，C02-F01附属resource-history GET按明确resource纯读。cursor绑定准确resource/Node/UTC范围/初始上界/最后时间-ID，整份坏raw/目标破坏仍整体500，traffic不可消费不遮合法资源。BuildController只同库注入，不改writer/schema/采集。正常Statistics共享Node选择、独立资源范围/limit，主要指标离散点与每点可读完整详情保精确64位string、原单位/接收时间和本次read_at；独立段失败/字段unknown/真实零空分别呈现，续页失败保原点/cursor。CPU本次100ms/原load、逐网卡累计非速率、可清零自动restart和监听socket原义保持；旧近邻观察不确认现在ready/代理/应用/施限。原Node历史/mode、Dashboard/Nodes及30秒/代理10分钟/Task资源保持；中央B范围取下节独立同tx来源，Web总览只聚合其真实正新增；人数及F07缺专属连接/traffic来源部分仍由原owner后继。

[#2069三类scope历史](../pm/PM09/workers/node-scope-history.md)沿同一QueryTraffic和原parser/完整目标校验，经telemetry方向安全映射、C28-F03附属NodeScopeHistoryReader与C02-F01 scope-history GET供C29-F11独立面板消费。无新writer/schema/调度；合法三数组不受node:null影响，成功[]/scope_unavailable/null/traffic错误与source不符分开。v3 cursor绑定准确scope/Node/UTC范围/初始上界/最后位置，不与旧Node/resource互用。正常页面从实际已加载历史发现/选择原scope_id，后页新ID加入、旧身份保留，缺行不画点/不补零，不按当前Binding/Draft过滤；原三整数B、row updated_at、received_at/read_at精确保留，三组查询独立及迟到隔离。client本地cycle非中心B，inbound/outbound无新额度，不SUM/差分为区间消费/速率或当前执行事实。

[#2077每Node在线身份历史](../pm/PM09/workers/node-online-history.md)沿原C22-F07附属GetXrayOnlineHistory→同resource-history GET的xray_online分派→原Statistics资源面板，直接共用ParseNodeSnapshot/observationTargetMatches/projectObservation及C01-F38原件页。原v2 cursor已绑定准确resource，无新增endpoint/root注入/writer/schema/采集；成功段保七字段与原耗时/安全error，旧缺段section:null，坏可缺段与采集失败独立不可用，完整raw/成功目标破坏仍整页500。每点原ClientID/列表长度及observed_at/received_at/read_at按原值显示，成功空才0，离散点不连线或推连续在线/时长，续页失败保已读/cursor、同库重开保原点。GET不SSH/写/Task，不查当前Client/Binding裁剪历史；跨Node去重、自然人数及专属连接/traffic来源继续原owner。

### 中央 Client B 正入账历史 #2071

[唯一合同](../pm/PM10/workers/client-b-history.md)沿原F11正新增分支/同C01-F02事务，同时保存水位、全局B usage与稳定事件/原Node-Client-source/来源和接收时间。2017仅前向增加事件表/范围索引，最高schema identity仍3010；无当前身份FK、无raw/lifetime回填。任一后段失败全回滚/零结果/cause/无F12；成功后原distinct F12失败保已提交历史。manual/due仍只清cycle，不写不清此历史。

PM10 ContributionRepository范围provider → PM09 C28-F03 ClientTrafficHistoryReader → C02-F01附属client-history GET → 正常Statistics独立B面板。read侧不核当前Client/Node/Binding/readiness，原身份不裁剪；UTC接收范围/固定event上界/严格keyset与独立cursor、精确decimal string/BigInt、加载小计与上界耗尽合计分列。history_migration_at仅现metadata秒精度记录；source_updated_at/received_at/read_at不冒Node发生期、reset归属、当前cycle/施限。构造只同库注入，不新增调度/资源/constructor业务边；原raw观察/history和三组Node查询保持。[#2073 Web consumer](../pm/PM16/workers/client-b-overview.md)仅在同一已加载事件集合上用BigInt做全体、按原client_id、按原node_id双向精确分组，原ID字符串升序/无topN，每组求和与全体一致，保单Client原明细/历史身份/后页新组。三视图有cursor或续页失败仅已加载小计，真实耗尽才为本范围本次event上界内全部已记录中央B入账合计/分组，重读清组取新上界；来源Node贡献不是Node A/接口/服务商或Node发生期。无新增后端聚合/provider/writer/API/调用边，原#2071合同管来源证明、#2073管总览材料与独立亲验；reset轨迹/calendar/人数和当前全局执行仍归原owner后继。

## 代码组织原则

### 1. 共享内核保持很小

共享内容只包括跨领域确实共同的稳定类型：

- `result` / `errors`
- `task`
- Node `command` envelope
- deployment `bundle`
- telemetry `snapshot`

共享包不承载业务流程，不成为“万能 common”。PM00 维护 result/errors/task 等平台契约；command 归 PM01，bundle 归 PM07，其他领域共享类型按 active ownership 指定唯一落盘者。共享位置不赋予 PM00 对全部契约的修改权；领域错误、状态机和业务规则留在各自包内。

### 2. Controller 使用垂直领域包

每个领域尽量同时拥有自己的 service、repository、migration 和 HTTP adapter：

```text
internal/controller/<domain>/
internal/controller/store/<domain>/
internal/controller/httpapi/<domain>/
migrations/controller/<domain>/
```

Node/Credential、Client/Binding、Draft/Revision、Traffic、Relay、Certificate、Template 等都随业务 PM 垂直归属，避免一个跨全项目 Persistence PM 长期等待所有领域。

### 3. Node 同样按领域垂直组织

```text
internal/node/<domain>/
internal/node/state/<domain>/
internal/node/ipc/<domain>/
migrations/node/<domain>/
```

Node Platform 只维护 Agent、UDS common、DB core 和 Meta State。当前运行配置、Traffic、Certificate、Event、System 等状态归相应领域。

### 4. Xray 配置有单一生成路径

[#2243 已保存 Draft JSON/YAML](../pm/PM14/workers/draft-yaml-export.md)沿#2237同一持久typed源：正常Xray当前保存Node→原附属GET可选格式→C27-F05同DB一次WithTx/C01-F21.GetTx/encoding/json完整六字段→原JSON或标准JSONToken/UseNumber直接构建固定yaml.v3 Node→原HTTPbytes→REST原Blob→两真实按钮。YAML string/key标准JSON解码后!!str/DoubleQuotedStyle、number仅Number.String沿scalar.Value及原block/numericTag适配，保完整typed/raw/string/null/精确值与pair/list次序；同一Mapping相同解码string key按现raw any/UseNumber语义以最后完整value替换前项并保首次键位置，Sequence不去重、不做RFC7396合并，无第二配置源、投影或浮点数值往返；原repository/decoder/Save保持。原source-tagged Node list、editor key和导出pending/abort/来源代际隔离迟返，不触发父编辑状态，完整保四未保存texts和未提交Basic form。C00-F04仅装配，C02-F01复用原GET/105路由，C02-F03仅失败；下载全schema/table/row/BLOB零写。W一次public与PM派前不同输入一次正常Save/附件/保编辑/同DB-key新PID-profile重开的首结果与实际生命周期取该Task；原正常PASS仅属原输入/原产品版本；首正式字符串P1与局部Mapping P2已实际修正/独立focused，完整fixedac5d R3两轴0可操作发现；原PM结合原版本normal2及未变接线独立产品验收合格，原W验收归档与唯一PR正常合并/能力收口事实取Task及原Issue，不把旧normal2标为最终Go head新跑正常PASS。JSON导入取#2239，YAML导入/Core客户端配置不在本题。

[#2239 Draft JSON 导入](../pm/PM14/workers/draft-json-import.md)与其[#2246 显式 YAML 延伸](../pm/PM14/workers/draft-yaml-import.md)共用同一持久源：正常Xray明确已保存目标/JSON（默认）或YAML格式/原File确认→原bytes HTTP；原JSON/common.DecodeJSON保持，只有parsed application/yaml经现yaml.v3成熟Node容器/精确数值文本→encoding/json按原tags解码完整Draft，单文档EOF/同原一次1MiB输入且转换后不二次限额。原C27-F06同库一次WithTx/GetTx→目标当前Version+1/完整source.Document→原C10-F03/SaveTx替换/读回；源metadata仅解码，不恢复目标身份/时间/applied，不初始化/merge/补默认/自动Compile-Push或写独立Client/Binding/A-B/history。ApiClient旧三参加第四可选format，原REST/lossless响应/目标校验与action/acceptView更新四文本/saved/formsEditKey并保node_clients；默认JSON/Cancel零提交、格式切换仅清File-confirm、pending与Node-API-ABA/abort迟到隔离保持。两列表null持久和文本保持，五既有消费者只读空选择，不写回[]或改原PATCH/显式恢复；之后原编辑Save/CompileFrozen/BuildNodeIR/唯一Compiler仍消费同一Draft，无新Function/route/依赖或第二配置源。#2246原focused/typecheck/标准build按未变产品源复用；原W公开normal及PM派前不同封存输入的一次完整正常File/同DB-key新Controller-browser/Basic四文本-原Save/两完整14/nullable六consumer（含Clients原missing Binding）/显式restore已各有分层证据，六Document/五版本/metadata、全29表schema-columns-rows-BLOB/独立身份Binding/A-B/history/applied与零写边界均亲核。Conditional Templates原合同允许focused补required/default/__none__/切换，saved-template条件正常UI与optional Compile/DOM/SQL-WAL/真实Node-Core-Agent-SSH-Apply-traffic未另跑，A/applied仍fixture；完整证明、保全和唯一PR/生命周期事实取原Task与Issue，原#2237/#2243已验导出和#2239证明保持，不重复运行或继承旧额度。

[#2204 已有 TLS 域名/证书绑定](../pm/PM12/workers/hostname-binding.md)复用同 certificates Service 与真实 Node/hostname/Profile reader，TxRunner/GetTx 短只读已存 Draft结束后，原 CreateInbound 完整独立副本恢复目标原 Tag，原 standalone Patch提交完整 Inbounds。typed/纯值同形 `advertised_address` 保存明确公开地址，TLS.ServerName 保存客户端 SNI，选中服务端证书两路径或明确追加；不改 Listen/Node.Host/其他配置、身份 Binding/A-B或 applied。原 CompileFrozen.Draft 保完整元数据，唯一 server renderer仍只消费服务端证书而不输出入站 SNI。原 C24-F01 的明确 hostname_binding Selection 从同一次所选 saved/applied Frozen.Draft取两值，与同 Frozen.Compiled final/member共同进入原 exporter/Blob；旧 applied 不借后来 saved，原手填/显式端口及 unsupported保持。读事务与 Patch 分开，无跨调用原子性、新 resolver/库/后台跟随/自动 Push；完整正常结果和独立证据只取该 Task。

[#2201正常CF XHTTP预设](../pm/PM12/workers/cfxhttp-preset.md)在原链前组合一次真实保存的Node/hostname/明确Profile和管理员参数：原certificate Service readers→C21-F11→C12-F01完整Source/deep-copy→合法drafts typed转换；正常Xray明确Add仅追加当前完整local列表，原editGroup/formsEditKey→Save完整列表Patch→同DB-key回读/原控件→CompileFrozen/BuildNodeIR/唯一Compiler。Host与证书文件来自保存来源，Profile路径为独立配置值而非自动同步关系；没有ProfileRefs假resolver、身份副本或第二生成来源。Build不解密token/发DNS-Issue-SSH-Task-Save-Compile-Push，原Clients与显式应用独立，F10不由本题实现。正常production入口、PM不同封存输入独立关键路径、完整Compile与固定Core配置接受已通过；显式Push和CF实际连通仍各自核事实，完整材料/边界只见同一Task。

[#2147 WARP 合同](../pm/PM16/workers/warp-wizard.md)在此链前增加 PM05 C13-F13 账户参数来源：正常 Web附属 POST→PM00 common adapter/Services真实注入→controller/warp 单次注册或GET→同次账户原件和原 WireGuardConfig。provider直接调用C15-F05作编码适配，零DB/SSH/Compile/Apply；前端明确Add只append一个新local对象，继续原editGroup/formsEditKey→Save→typed Document/Frozen→BuildNodeIR/C13-F08→C17-F03→唯一完整JSON。独立no_kernel_tun/domain_strategy两scalar透传输出；账户token/id不入Draft、运行private_key保原明文typed保存合同，Interface/Workers不偷换。原入站显式outbound ID路由/网页Push-applied和真实用户WARP出口各自实证，无第二生成器、账户库或账本。

[#2143 正常单层 Relay](../pm/PM11/workers/normal-reality-relay.md)由同库原 Tx 保存 link/两端 Draft，supplied-tx reader 核 owned 对象后给 typed RelayProjection；Validate/Preview/Frozen 共用，编译器不直读 DB 或从 UI/UUID/前缀授信。服务/普通身份分离后仍沿 BuildNodeIR→原 Compiler→strict full policy/Bundle→唯一 Node owner/F05。部署在同库先冻结两端，复用原 Push/TaskRunner/单 Dispatcher/shared SSH，landing 真实 applied/result 持久成功后 source；无新配置生成器、账本或运行 owner。正常双 Node 链及 PM 本人不同输入亲验已完成，真实应用、计量、限制和新成员兼容的证明边界取该唯一任务；Git/Role 终态取原 Issue 与消息箱。

[#1965原六出站Copy](../pm/PM15/workers/cross-node-outbound-copy.md)与[#2117普通VLESS四matching完整Copy](../pm/PM15/workers/cross-node-vless-outbound-copy.md)沿同一BuildController DB/transactor/DraftRepo→原OutboundCopier/附属POST→一次GetTx source/target/保留ID-tag及三独立目标引用→C13-F01完整pure→原PatchService(copyDraftTx)仅target Outbounds末尾append→原SaveTx/readback→commit→REST/原target控件独立Save/同DB-key新PID-profile/完整Compile显式Inbound ID路由。普通service_uuid空/对象pointer存在（{}有效），id未完成presence保值，不加认证或完整Compile gate；新增id/level指针与download完整独立。dependency持久目标ID，common/一层typed download dialer各从独立目标ID取精确非空唯一tag，目标所有inactive/dangling下载tag保留；source空不造对象。原四required HTTP仅增optional下载映射，旧模板四参数pure caller未传新覆写保完整inactive下载值，#2117单出站模板six gate保历史时点，当前单出站增量取#2119；shared node/整份模板/NodeClone普通资格由[#2121](../pm/PM15/workers/vless-node-reuse.md)接续，internalRelay保持。source local/旧target顺序/其他持久组/身份Binding/非零A-B-history/Task-revision-applied-key保持。只append，不补Freedom/自动route/重排；Normalize可能改implicit default，默认Freedom集合旧意图没有当前独立consumer，现显式Freedom/入口ID映射与完整Document复用已表达当前结果。只一层typed不解释opaque或声明Core效果；common Sockopt的VLESS/HY2/Freedom#2103/三拨号#2105沿唯一生成链，Blackhole不拨号不扩。完整当前实现/独立证明状态取#2117。

[#1962 已保存两P0跨节点Copy](../pm/PM15/workers/cross-node-inbound-copy.md)沿唯一持久链：C29-F05显式源/单目标→附属POST→C08-F06一次同库WithTx读源/目标Draft和全部Binding→C12-F01纯值完整独立carrier→原C10-F02窄tx adapter/GetTx-SaveTx→C08-F08保目标关联/Enabled、新Binding明确值→原C09-F04窄tx adapter/UpsertBindingTx。commit后真实目标重读→原CompileFrozen投影同一GlobalClient/真实UUID-HY2Auth/stat与目标路由。旧standalone provider、schema/依赖方向保持；无第二配置/身份来源，无自动Save local/Push/Profile provider或Node文件部署。

```text
Draft / Client / Template / 同库可信 RelayProjection
  → 同次冻结的配置、身份与显式 Core 元数据
    → PM05 neutral 基础 + typed inbound/outbound 节点聚合
      → PM06 Compiler（含最终配置检查、identity maps 与 trace）
        → final Xray JSON
```

PM05 `BuildNodeIR` 同次生成neutral模型、typed入站/出站及稳定成员投影，PM06 `CompileNode`消费显式Core/version/API地址、身份与raw patch，输出最终JSON/maps/验证/Trace。Compiler不读DB、不连SSH、不补身份或默认端口；neutral视图不从最终JSON反建。精确接口与验证分别由[PM05](../pm/PM05/README.md)、[PM06](../pm/PM06/README.md)维护。

PM17持久Document保存typed配置、引用及显式Core元数据；PM04独立保存用户/绑定/统计身份。

[#2174 Basic VLESS Encryption](../pm/PM16/workers/vless-encryption-generation.md)复用同一C15-F05/bodyless keypair HTTP，原C29-F04给Basic传现ApiClient；一次显式生成只把private_key按官方X25519/native/600s写入decryption pending Set。原Submit→local、Save→PM17 typed Document、CompileFrozen→BuildNodeIR→原Compiler/纯C15-F08仍是唯一生成链，显式Push才应用。Clients导出继续只从最终saved/applied source经原#2171派生公开参数，不保存public twin、增加随机provider或浏览器生成最终JSON；生成失败/取消与旧REALITY两guard沿原编辑生命周期。

当前[#2119普通VLESS单出站模板](../pm/PM15/workers/vless-outbound-templates.md)沿原TemplateService/repo/router/REST/Templates：snapshotFrom/readSnapshot独立普通matching gate→原完整typed payload/current CRUD；supported(protocol)仍原六，nodeProtocols复用ordinary matching资格于整份node模板与NodeClone（[#2121](../pm/PM15/workers/vless-node-reuse.md)），原两P0inbound/内部Relay边界保持。实例化只读同Tx current template与target，三引用分别目标ID、两个dialer同Tx精确tag，一层download保留旧六inactive/dangling；C13-F01完整副本明确download覆写→原copyDraftTx/Patch append1/SaveTx/readback。outbound精确四结果template_id/template_version/outbound_id/draft、安全view三required bool、原四required+optional下载wire；source Save不追随、Update/Delete不改旧实例。只允许模板定义列或相应Draft三列+1，原控件Save/新PID-profile回读/full12/显式IDroute与全库独立状态保全是实际消费者链，本次实现和PM不同预封输入/新DB-key首次正常生产亲验已通过，30文件/source/seal未改；六实例原控件回读、10次full12及46schema/22表49行7BLOB保全闭合，精确收口取原任务/Issue，无新provider/edge/schema/生成来源/身份/自动Compile-Push。

[#2121普通VLESS整份复用](../pm/PM15/workers/vless-node-reuse.md)只把原ordinary matching资格用于nodeSnapshotFrom/readNodeSnapshot/CloneNode共用nodeProtocols，并补active ordinary VLESS的所属parent/一层download命名安全环境；不把supported(protocol)加成任意VLESS。完整保存四组与ID/tag/顺序/default-dependency-common-download内部引用原值复用，无逐出站映射/重排或第二来源。原node CRUD/current/source Save不追随与Update/Delete旧实例保全、未配置target及明确replace_document:true全Binding空分支、Clone新Node/F21空version1→caller Version2/F03/可选A均沿下方原链；只APIAddress覆写，替换保目标A，Clone只源quota/mode不带fixed/recent计划。仅将原Clone REST的node_policy三键校验对齐实际四键/reset_policy严格null，不扩共享quota校验或加旧三键兼容；原HTTP/页面、其他REST方法、root/事务/Draft/Node/A/IR/compiler/schema不改；原Xray实际控件Save、同DB-key新PID/profile完整回读/full12和GlobalClient/Binding身份投影仍同一消费链，保存/Compile不推运行/Push。

原[#1988六类outbound模板](../pm/PM15/workers/outbound-templates.md)已接保存source GetTx→独立typed当前snapshot/version→原templates payload，同tx读取当前template/target→C13-F01深副本→copyDraftTx/原Patch仅Outbounds追加→SaveTx/version+1，原独立SPA/SQLite/Save-重开Compile证明复用。[#1990两P0inbound模板](../pm/PM15/workers/inbound-templates.md)已接同一仓储/API链新增inbound schema：source.GetTx只配置、不读成员，实例同tx读current template/target与全部target Binding只读占用集合，newID避disabled/悬空，C12-F01深副本加明确dialer映射→原Patch仅完整Inbounds追加一个→SaveTx/version+1；实现与PM独立新p2正常Controller/SQLite/嵌入SPA及48阶段15表/schema、真实SQL失败亲验已通过。用户随后原Xray独立Save、原Clients关联已有GlobalClient，再原CompileFrozen投影真实UUID/HY2Auth/stat与明确路由；模板不写Binding/身份/账本。普通预览仅safe metadata/命名环境，完整秘密配置保typed快照，版本更新/删除定义不回写实例/后来关联。原五字段/3006 SQL/outbound carrier-wire保持，无第二生成来源/自动Push/路由/Freedom；原GET初始化与snapshot/local/saved/Compile/run边界继续披露。 [#1993整份node模板](../pm/PM15/workers/node-templates.md)已接第三独立payload schema/current version：source.GetTx只整个Document，实例同一既有tx读current template/已有未配置无applied且全Binding空target，解码独立Document仅明确Core APIAddress，原copyDraftTx/Patch四完整非nil组→SaveTx一次Version+1/readback。source envelope/资源/成员不复制，无新生成来源/调用边/root装配/逐值Clone/Binding writer；原两arm与standalone不变。用户原Save/Clients关联/同DB-key新Controller-browser Compile为实际消费者；PM独立全新p2已通过38阶段完整CRUD/v1-v2-v3/完整Document保值、两P0真实身份Compile、真实SQL500零data/原cause/全15表schema含非零snapshot零partial，相关Go同时证明同caller tx和一次Save/失败整体rollback。完整输入/命令/限制只取任务；零Binding已有配置显式整份替换由#1997实现并通过PM独立亲验；有Binding覆盖、合并、完整内部VLESS-Relay仍后继；有界新NodeClone取下方#1995。

[#1995新NodeClone](../pm/PM15/workers/node-clone.md)仍沿唯一保存/生成来源：C29-F02正常Nodes确认→C02-F16薄HTTP→C08-F05一次原WithTx，source Node/GetTx saved Document/可选独立A与new Node/F21 GetOrCreateTx空version1/原F03显式Version2→copyDraftTx SaveTx/readback/可选A同一caller tx。Node记录复用C03-F09→原Creator→CreateTx，四新字段明确输入；完整Document深副本只改APIAddress，源envelope/applied/成员/B/账本/信任/Task/资源不继承。A由PM10附属Tx pure-save helper精确复制quota/mode（0保原义/missing仍missing），旧SetNodePolicy独立保存后同步不改。无临时template/第二DB/迁移/生成器/自动SSH-Compile-Push；原Xray Save/Clients显式身份关联/同DB-key新Controller-browser Compile仍真实消费者，polling保持且snapshot不排除。附属Tx及该生产consumer已实现，PM独立fresh DB-key正常Nodes/原Save-Clients/新Controller-browser原Compile与写后SQL全15表/schema零partial/retry通过；九Go包完整无skip及REST-page/TS/normalbuild通过，输入/oracle/命令和原polling限制取原Issue #1995/PR #1996，不扩大为全部NodeClone能力。

Web 表单只有一条保存/生成路径：C29-F04 当前 texts → C29-F05/F06/F07 明确局部编辑 → 原 editGroup/formsEditKey → Save/PATCH typed Document → 同库 CompileFrozen → BuildNodeIR → PM06 renderer/Compiler。编辑保留未改字段、presence 和精确数值；local 文本保真、typed 保存规范化及 renderer 省略/方向过滤是三个边界。Submit 只改 local，Save 才持久，Compile 只读保存内容，应用由显式 Push 完成。Web 不自拼最终 JSON，不保存第二份身份；输入/目标/pending/API 变化沿现失效机制隔离旧结果。 原Basic显式X25519 VLESS Encryption的[#2174合同](../pm/PM16/workers/vless-encryption-generation.md)在这条链前复用原C15-F05/bodyless keypair HTTP，仅Set协议decryption待提交项；C00-F04构造只注入，随机只发生于显式请求。无新provider/生成路径或public twin，纯C15-F08及原final-source导出保持；新随机链交付取本题，不从旧REALITY或#2171证明推定。

[#2099 普通 VLESS 出站组合](../pm/PM16/workers/outbound-combination-form.md)在这条链的原 Outbound Basic 同一目标/Submit明确四 transport/三 security，并同提交tag/send_through；只有最终实际改变的组替换已知arms，未改组与unknown成员保持，现专用参数表单Kind只读并补齐新matching空arm。普通来源可含待明确恢复的缺/null/空id，非空/非string内部service_uuid或双来源不能转换；身份/内部RAW+REALITY gates不变。聚合download_settings保持在父组外，现父matching XHTTP/非stream-one限制仍由原provider真实拒绝；返回XHTTP经现下载表单明确Unset再切换是显式恢复，无自动清理/降级或第二生成来源。实际材料和独立验收取原任务。

表单、创建、同节点复制与显式本地删除的当前范围及完整任务入口见 [STATUS 编辑范围](STATUS.md#配置工作区已经接通的编辑范围)。它们复用上述链，不逐个复制验收流水。关键依赖和方向：

- [普通VLESS正常创建 #2109](../pm/PM16/workers/outbound-vless-create-form.md)已在原Add消费当前local数组，显式transport/security建唯一matching空arm并尾追加首空闲node-scoped ID；现六连接/参数控件补齐后沿同一Save/Frozen/BuildNodeIR/Compiler。普通远端id与内部service_uuid/GlobalClient分开；#2109时点创建目录与旧Copy/Delete六资格最小分离，后二者均全部VLESS排除；当前普通同节点Copy取#2111，普通同节点Delete取[#2115](../pm/PM16/workers/outbound-vless-delete-form.md)。原入站Basic明确新ID后，原最小routing才用新tag；无新Function/call edge/身份副本/生成器或自动路由。PM不同预封literal、新生产DB/key的四正常创建、原Save/新PID-browser全控件回读/完整Compile及显式路由已独立亲验；实际原件与中心持久/应用边界取任务。

- VLESS/HY2 入站身份由 PM04 Client/Binding 投影进 `settings.clients`；VLESS decryption/flow 为协议参数。入站复制只复制配置，需显式关联已有身份；跨节点 saved Copy 的 Binding 原子性按上方 PM15 合同。
- [完整 RAW #2093](../pm/PM06/workers/raw-transport-fields.md)在唯一 RawSettings 上表达 acceptProxyProtocol、header none/http 与 request/response 十叶、多值 headers；两正常 VLESS RAW 表单经同一 typed Save/Frozen/BuildNodeIR，C17-F02/F03 直接调用 C14-F04 输出原 network=tcp/streamSettings.tcpSettings，不建别名迁移或第二生成器。旧空 {}、明确 false/空值、nil 省略与 mutable 深副本保持；Header none 不清 authored request/response。HTTP 客户端 request/服务端 path 校验和 response、listener PROXY 方向不等于两侧全消费或实际网络证明。
- [独立下载 #2095](../pm/PM06/workers/xhttp-download-settings.md#实际实现材料与-pm-独立验收)已接普通 VLESSConfig 的一层 download_settings 聚合，原 typed Save/Frozen/BuildNodeIR/C13-F06 深副本 → C17-F03 唯一合成 xhttpSettings.downloadSettings。下载 endpoint/security/XHTTP27/可选 Sockopt-FinalMask-XMUX 复用原叶 renderer，不把通用 transport 反向依赖 security/advanced，不伪造第二业务 outbound 或账号。父 stream-one 禁令、独立 GET/池/父 session 复用及 penetrate 整对象覆盖按固定 Core；保存/wire 不继承或改写父子对象。正常子表单共用原editGroup/formsEditKey/两guard；PM独立全字段保存/新PID-profile控件/完整Compile和TLS下载正负控通过。共享 C16-F06 interval/ports scalar wire 已由[#2097](../pm/PM06/workers/quic-wire-compatibility.md#实际实现材料与-pm-独立验收)接通三 caller并经 PM 独立不同输入的原 Save/同库重开/完整 Compile 原 JSON→固定官方 Core 配置解析；typed持久端点/validator/默认/身份保持，旧 #2095失败原件保留，QUIC网络仍未证明；Save/Compile/真实消费/Push分列。
- XHTTP 可选字段与唯一同级 XMUX 经 C14/Compiler 输出；客户端专属字段入站仅保存/输出。WS/gRPC 经各自 renderer，非正 timeout/负 window 只在输出归零。HY2 masquerade 仅入站；共享 Auth 仅出站 transport 输出，timeout 0 输出 60。
- TLS/REALITY 经原 SideInbound/SideOutbound 过滤。入站 REALITY 前四服务端字段输出，后五仅保存；配对/ShortID 附属 POST 只返回生成值到表单，未 Save 不持久。AllowInsecure 的 pinned 版本错误取 PRODUCT；证书文件提供方不由表单代替。
- Sockopt 在 typed 配置同级，经唯一现 C16-F03 生成 streamSettings.sockopt。VLESS/HY2 保原 stream 合成；[Freedom #2103](../pm/PM06/workers/freedom-sockopt.md)由 typed/C13-F05、[#2105 三拨号出站](../pm/PM06/workers/dialing-sockopt.md)由 typed/C13-F08-F09-F10 汇入同一 C17-F03/helper，Freedom/SOCKS/HTTP/WireGuard streamSettings 仅 sockopt，全部旧保存/zero/原 helper 错误进入完整编译，HE 默认只输出。六协议同一原 selector/dialog/Submit 复用纯值 controls→editGroup/formsEditKey→原 Save/同 DB-key 新 Controller PID/browser profile 全实际控件回读/完整十二字段 Compile；入站 gate、原身份/key/两 guard保持，Blackhole不拨号无consumer，三新增协议无伪造Kind。WG Interface/Workers中性仅存与sockopt.interface分开，HTTP仍TCP，完整typed/wire不保证全部UDP/平台选项实效。无第二配置源/默认/校验器；FinalMask 经 C16-F06/F05，Mux 经 C16-F09 输出顶层，与 XMUX分开。[#2107普通VLESS FinalMask](../pm/PM16/workers/outbound-vless-upstream-finalmask-form.md)仅扩同一现有UI消费入口：普通四matching transport复用成熟来源reader→原nested vless.final_mask/Save/Frozen/C13-F06深副本→同一C17-F03/C16-F06，内部RAW+REALITY/HY2/独立download与其mask保持；Go/API/provider/调用边不改。原nil settings无omitempty，Save及renderer保own null、原控件Set读null；本UI消费已由PM用不同预封输入、新DB/key正常production全XHTTP45值和三精简transport原Save/新PID-profile回读/六次完整Compile独立亲验，TCP Unset/原congestion失败恢复与全库保全原件取任务；保存/wire不推Core/网络/Push。新三协议已由PM独立不同预封literal/正常production全控件Save与新PID-profile回读/七次完整Compile、HE Unset/原helper失败恢复和全库保全亲验，证明取 #2105，#2103及原两协议证明保持各自原任务；保存/编译不推平台网络效果。
- [普通 VLESS 六连接 #2083](../pm/PM16/workers/outbound-vless-upstream-form.md)、[WS5/gRPC8 #2085](../pm/PM16/workers/outbound-vless-ws-grpc-form.md)、[客户端 TLS13 #2087](../pm/PM16/workers/outbound-vless-tls-form.md)、[XHTTP/gRPC 客户端 REALITY5 #2089](../pm/PM16/workers/outbound-vless-reality-form.md)及[普通 XHTTP27/同级 XMUX6 #2091](../pm/PM16/workers/outbound-vless-xhttp-form.md)都是同一 texts.outbounds 的局部 consumer，复用原 editGroup/formsEditKey→typed Save/Frozen Compile→既有 SideOutbound renderer；Web 不生成最终 settings。普通 service_uuid absent/null/空沿原空来源，非空内部/双来源/非 string 不转换，id absent/null/空可在原六连接明确恢复，身份及本专用参数表单的实际 Kind 只读；普通组合只在原 Basic 的 #2099 明确切换。XHTTP27 复用原字段定义与 lossless helper，同级 XMUX6 复用 C29-F07 原控件，C29-F06→C29-F07 已由 #2091 接通，下载子表单复用该原边。XMUX absent/null 仅明确 Set 成员才建对象，不联清另一限额；请求/会话/分块/节流/连接池按客户端方向提示，NoSSEHeader/缓冲/回应时序/header 限制保持服务端语义，ScMaxEachPostBytes 两侧消费；保存/输出不推全部网络效果。TLS 与 REALITY 各保其原 string/list/bool、Keep/Set/Unset、local lossless/presence 与服务端成员存储/方向过滤；REALITY 仅五客户端 string，不加生成/配对、默认 chrome 或 SpiderX，旧 RAW 入口和内部 gate/WS+REALITY 拒绝保持。Submit 含 no-op 双向失效、两 REALITY guard 和目标/Node/API/pending/失败保 local 均沿原 key；Save 才持久、Compile 只读保存值、Push 才应用。原身份 Binding/独立 A-B 与历史保持，不增 backend/API/schema/身份或第二生成/失效来源。完整字段、可运行材料、独立亲验与 local/typedDB/renderer/网络效果边界取各原任务；DownloadSettings 本周期只取 #2095；普通组合切换取 #2099，普通同节点Copy取#2111，跨节点/内部Relay Copy留原owner，未改 #2081/Core 与 #1936 renderer 按版本复用。
- 出站 typed carriers → PM05 七协议 builder → C17-F03；[普通 VLESS 上游 #2081](../pm/PM05/workers/vless-upstream-draft.md)从同次保存 arm 的显式 id/可选 uint32 level 消费远端认证，复用原四 transport/security renderer；入口 GlobalClient 仍单独投影入站。内部 service_uuid 保 RAW+REALITY/canonical UUID gate，完整 RelayLink producer 未由本片接通，双来源/缺来源及内部 level 零产物。[#2101 Freedom final_rules](../pm/PM16/workers/outbound-freedom-final-rules-form.md)在原 Direct selector/Submit编辑所选 Freedom 的 action string、有序 network/ip、port uint32 端点列表和可选 block_delay int32 对象，经原 lossless texts/editGroup/formsEditKey→typed Save/Frozen/outbound carriers→C13-F05→本 C17-F03 renderer；原 array/port-blockDelay range 输出及 typed omitempty/端点零值沿 provider，无第二来源、通用 routing/GeoIP 或 Core 业务校验，Compile 不推 Core 接受/网络效果；该 consumer 已由 PM 以不同预封输入、新 DB/key 正常嵌入 SPA 经原 Save/新 PID-profile 全控件回读/七次完整 Compile 独立亲验，原件与准备限制取 [#2101 验收](../pm/PM16/workers/outbound-freedom-final-rules-form.md#pm-独立验收与交付)。WG Interface/Workers 仅保存。dependency 只作 graph/fingerprint；C17-F04 按明确 default_outbound_id 查真实 tag，改名/复制不自动重写路由。
- 本地创建/同节点复制只进入原 typed 文本和保存链；保源与其他对象，新的 node-scoped ID/tag 与明确引用按任务生成。[#2111普通VLESS同节点Copy](../pm/PM16/workers/outbound-vless-copy-form.md)在原Copy入口的outboundCopyFields复用readProxyOutbounds/readVLESSUpstreamObjects的四matching普通来源：空service_uuid普通，内部/双来源/非string排除，缺/null/空upstream id留原六连接显式恢复。完整lossless副本仅换外层首空闲ID/显式tag，保remote认证、download/高级对象/其他arms；源副本现表单独立编辑，经原editGroup/formsEditKey/Save/同DB-key新PID-profile实际回读/CompileFrozen-C13-F06-C17-F03，原入站明确副本ID再由C17-F04取新tag。没有新API/provider/调用边或生成失效来源；#2111时点Delete六集合/allVLESS排除，当前取[#2115](../pm/PM16/workers/outbound-vless-delete-form.md)普通四matching接续，原六与完整typed引用保护保持；PM派前不同完整literal/新生产DB-key已独立亲验四原Copy、真实新PID-profile回读、完整Compile/明确ID新tag路由及全库Save边界，原件和限制取新合同。[#2115普通VLESS显式单删](../pm/PM16/workers/outbound-vless-delete-form.md)沿原Delete/helper复用成熟readVLESSUpstreamObjects四matching普通来源，不新增provider/API/Go service；内部/双源/非string/坏matching排除，普通id缺/null/空不加Compile前置。原六与全部存活typed ID/tag含#2113一层下载dialer仍阻止并定位，用户原Basic/下载控件明确改引用后重新单独确认；原editGroup/Save/CompileFrozen/BuildNodeIR/C17-F03链保持。PM已以派前不同完整literal/新DB-key正常production独立亲验四单删、双引用阻止与原控件明确恢复、原Save/新PID-profile实际回读、完整Document/六次full12及全schema表行BLOB保全；原件和准备边界取任务。#1999原六consumer及[#2113引用保护](../pm/PM16/workers/outbound-download-delete-guard.md#pm-独立验收与产品收口)已亲验结果保原时点：明确单对象/最终确认，存活 default/dependency 精确ID与in/out同级dialer精确tag阻止并定位，只减该对象、保完整幸存配置/顺序/三文本；复用原shared key/pending/no-op/两guard，原Save才持久、未Save Compile仍旧。所选自引用随对象删除，opaque不解释；隐式default可能变化、不补Freedom或自动清引用。C13-F03未接Go service状态保持，无新调用边；完整 Template/跨节点 Copy 不由本地操作推定，跨节点事务路径只见上方两段。

[#2113 下载引用保护](../pm/PM16/workers/outbound-download-delete-guard.md)在原 Delete helper 中只补存活一层 typed `outbounds[i].vless.download_settings.sockopt.dialerProxy` 的精确 tag/完整位置及原必要对象-string guard。已 authored inactive arm/父 transport/penetrate 不改变中心引用事实；不扫描 opaque/raw 或其它层级。原下载 Sockopt 表单用户明确改保留 tag后，原 Delete 最终确认才单删，沿原 editGroup/formsEditKey/pending、REST PATCH/typed Save/CompileFrozen/outboundCarriers/BuildNodeIR/C17-F03/renderXHTTPDownload/RenderSockopt 唯一链；无新 provider/Function/call edge，C13-F03 Go service 仍未接。#2113原证明时点全部VLESS排除与原Copy保持；当前普通同节点Delete资格取#2115，原六和该完整引用链不变。固定 Core 的运行时 parent penetrate 覆盖及缺 handler 报错不构成中心 Compile/网络应用保证。PM已以派前不同完整Document/十二字段literal及新DB-key正常production独立亲验实际阻止/原下载明确恢复/单删/Save和同库两新Controller-profile控件回读，三次完整Compile及全库保全通过；完整证据与准备/应用限制取新合同。

PM04 的显式身份创建/按 ID 读取/四字段身份更新/全局删除与完整 Binding assign 已由同库 Controller 装配及 `/clients` 消费；Binding 只经自身 repository 保存节点/入站关联与明确 Enabled，不调用 Draft patch，不隐式创建 B 策略。网页重读中心状态，用户进入原 Xray 工作区显式重新编译；保存、编译和实际 Push 各自独立。

[#2218 既有 Binding 局部编辑](../pm/PM04/workers/node-client-binding-patch.md)已接通同库F05→F02/F17/F16链：一次caller WithTx，以原六字段SQL/decoder的GetBindingTx核已有exact pair，合并显式inbound_ids/enabled后调用原UpsertBindingTx真实readback，Commit成功才返回；缺行不create、遗漏保留、false/[]有效。独立GetBinding不需runner，Tx读只用caller tx。F31复用原common/presence适配，root只同库注入并注册原PATCH路径，原完整assign/解绑及唯一生成链不改。Clients两个局部Save保旧有序重复/退休引用、未提交组与独立identity/B编辑；保存不验证或写Draft、不额外F12/SSH/Compile/Push。原正常F12继续按全局B保存资格；原Node owner只在当前Bundle已有eligibility成员上覆盖已收值，缺成员不自动加入。目标Node的完整Compile/显式Push才改变新连接认证，其他Node/Core控制与原后台合法写单独按实测取证；同一Task保存PM不同输入的真实正常链、最终集成版本与后台限制；固定852e0dae/base be66e810的正式独立Review未发现阻断；精确产品合并、W验收及资源生命周期取原#2218/PR2221。

同一 transactor/clientRepository 构造 ClientUpdater 注入 Services，router 注册原子四字段 PATCH。更新与全部 Binding 范围读取共用现 WithTx/GetTx/UpdateTx/ListBindingsByClientTx；保存不改稳定 ID/stat/created_at、Binding/A/B 或 applied，不发 SSH/Push。原 Compiler 仍读取真实持久身份；精确接线与证据见 [PM04 #1833](../pm/PM04/workers/client-identity-update.md#pm独立验收与交付)。

全局删除复用同一 transactor/clientRepository 构造 ClientDeleter 注入 Services，router 注册 bodyless DELETE /api/v1/clients/{id}。一次 WithTx 内 ListBindingsByClientTx 核身份/完整disabled范围，DeleteTx 先清全部 Binding 再删身份，提交后才回真实 DeleteReport；standalone Delete 自用 WithTx，DeleteTx 不嵌套事务。Draft/applied、其他身份/Binding、A/B及全部历史不变，无自动SSH/F12/Task/Push。原Compiler重新读取后排除目标，用户经原显式Push后节点才采用新配置；正常嵌入SPA/SQLite失败回滚、同库重开及真实Core前可用后拒绝/其他身份保持的证据与system-manager隔离边界见 [PM04 #1835](../pm/PM04/workers/client-delete-workspace.md#pm独立验收与交付)。

指定Node解绑复用原同库clientRepository构造ClientUnassigner，附属bodyless DELETE /api/v1/clients/{id}/bindings/{node_id}只消费精确path。F06单次调F20参数化单条DELETE，SQLite自动提交成功才返回仅该Node的DeleteReport；缺失/失败不伪报已解除，无额外事务编排。C29-F08确认双方实际身份，失败保编辑，成功清该Binding展示并保全局身份与其他Node，重读仍沿原DraftView/List。Draft/version/applied、策略账本/历史/raw保持，无自动SSH/F12/Task/Push；原Compiler下次读排除该Node身份，用户原显式Push才移除远端认证。两真实官方Core前后新连接、全表保全和嵌入SPA重开的证据及隔离边界见 [PM04 #1852](../pm/PM04/workers/client-unassign-workspace.md#pm独立验收与交付)。

[#1997显式整份替换](../pm/PM15/workers/node-template-replace.md)已在原F04接通明确selector分支：正常Templates最终确认 `replace_document:true` 后，同一次原WithTx/current template/target.GetTx/全部Binding只读为空→完整独立Document仅APIAddress→copyDraftTx/原C10-F02四完整非nil组→一次SaveTx/version+1/readback→commit后原node结果。允许任意可解码旧Document/旧applied但原指针及immutable revision保持；只target三列变，Node/独立A-B/成员身份/账本/Task/snapshot/资源保持。省略selector仍原EmptyDocument/无applied/全Binding空guard；任一disabled/空IDs/悬空Binding拒绝，缺保存行不初始化。无第二tx/DB/provider/迁移/CAS/cache/身份策略或自动SSH-Compile-Push；与新NodeClone复制存在源A分开。本题实现与PM独立新literal/freshDB-key、替换前完整oracle的正常embeddedSPA亲验27阶段已通过；全15表完整schema/原两P0保存身份Compile/写后SQL500原cause无data零partial-retry及相关三Go/REST-page/TS/正常build exit0，精确终态取Issue1997/PR1998；旧模板/Copy/standalone及唯一生成路径保持。

初始Draft明确未配置，不生成业务默认。`CompilePreview`在一次短事务中通过自身GetTx和PM04 `GetTx/ListBindingsByNodeTx`冻结配置与身份，事务结束后按实际成员/协议投影并编译；直接DB查询不自动加入外包事务。缺真实Profile时保留resolver错误。

PM17读取服务依次调用F21 GetOrCreate和F08 ListNodeClients，返回Draft与独立NodeClients只读视图；缺行初始化version1，已有内容不变，F08失败保留已完成初始化，不承诺跨读取原子性。F03完整替换保存使用caller显式Version；F02局部保存从F21读值、替换提交组、Version加一后F22保存，两个repo调用无跨调用原子性/CAS。绑定不写回Document，保存不推进applied。

历史恢复使用同一生产路径：现 Xray 工作区显式 GET revisions，经 F23/F11/F25 纯读原历史并仅返回 revision_id/node_id/draft_version/created_at；明确选版及确认 POST draft/restore 进入 F09 附属 HTTP，service 先 F24 核目标，再把 Frozen.Draft.Document 四组交原 F02/F22 保存为当前版本加一的新 Draft。身份/凭据/Binding、策略账本、原历史及 applied 保持，恢复不编译、不创建 revision/Task、不发 SSH/Apply。后续原显式 Push 冻结恢复 Document 与当下身份/Binding，创建新的 revision；缺入站/raw 管理认证冲突/Profile 错误沿原编译失败，不自动修复。附属 HTTP 调 DecodeJSON/WriteResult，domain service 只依赖原历史读取与 PatchDraft；没有第二条生成或直接重跑旧 Frozen 路径。合同与正常 SPA/Controller/Node/Core 证明见 [PM17 恢复任务](../pm/PM17/workers/revision-restore.md#pm独立验收与交付)。

PM00使用同一已迁移DB/transactor及真实Draft/Client repositories，经Services将GET、PATCH、validate与compile接入BuildRouter。GET返回DraftView，PATCH返回真实持久Draft，compile返回完整产物/RawMessage JSON/Trace；编译成功或失败均不保存Draft。PM16的Xray工作区已消费这些接口，编辑中心typed Document的四组并显式保存、重读、校验/编译预览；保留原字段大小写、raw patch三态和数值，不在Web拼最终Xray配置。校验/预览只读后端保存内容，不保存浏览器未提交编辑，不Push或推进applied。具体合同和证据见[PM17](../pm/PM17/README.md)、[PM16](../pm/PM16/workers/draft-workspace-ui.md)、[PM00](../pm/PM00/README.md)与[API目录](../catalog/API_COMMANDS.md)。正常Push/Node Apply/整体回包确认及网页显式Push已交；丢回执有限确认见下述 #1823 链；已交配置/表单与其余 UI 缺口只在[STATUS](STATUS.md)维护。

已保存输入对中心确认应用版本的 Diff 复用正常 BuildController 的同 DB preview/repository：一次 `CompileFrozen` 得到 Draft/Bindings/完整Clients/Compiled 和该 Draft 的 LastAppliedRevision；`GetRevision` 从原不可变 NodeRevision 读历史 Frozen，绝不用当前身份重编译历史。`DiffService` 分别比较业务源投影与两份实际 Compiled.JSON，bodyless GET `/api/v1/nodes/{id}/draft/diff` 经原 Xray 工作区显式 Compare 消费；保数值文本、缺侧/null与数组顺序，来源独立显示。Diff不初始化/保存、不创建revision/Task、不推进applied或触发SSH/Push；无applied明确不可比较、历史缺失/错Node/编译失败保真实错误。中心last_applied只说明最后确认，不证明Node此刻运行。精确合同、实际调用边纠正及生产嵌入SPA验收见 [PM17 Diff](../pm/PM17/workers/draft-applied-diff.md#pm独立验收与交付)。

静态导出在同一个生成/读侧接入Clients persisted Binding IDs与显式advertised/TLS：C02-F55→C24-F09一次C24-F01准备；raw原F04，base64经F05调用F04一次包装完整UTF8/LF列表；xray_json经F06消费同次prepared及显式local_socks_port，原标准VLESS/HY2仍调用F04一次投影URI，GECKO/Sudoku从同次private PreparedEndpoint的final/member与原TLS参数直接构建单loopback SOCKS/唯一proxy完整配置，成功uri可null并保source/身份/Binding/B/A/runtime限制；raw/Base64标准URI不支持GECKO/Sudoku保持；Sudoku十字段/alias/null/uint32原值和固定Core实际校验见[#2211](../pm/PM15/workers/hy2-sudoku-native.md)。F08只投影同结果给预览/原Blob。F06不再F01/DB/SSH/Compile、不导入任意用户URI，Web不重建JSON，无第二身份来源、DNS/routing/direct/block/模板。

HY2 有序 UDP native 在同一 F06 消费原 PreparedEndpoint，复用原 TLS/h3、叶检查及 encoder。单项 mkcp-legacy 也分派到原数组 builder；新增薄 header/value 校验，DNS 资格直接适配固定 Core 的字节构造及 256-byte slice 边界。完整数组保原序、重复、presence/null 和原值，Sudoku 非末位指向实际数组项。正常 Clients 及既有探测执行器继续消费同次文件，raw/Base64、整 ZIP-null、来源和资格沿原合同；文件资格与实际运行分开取证。[有序组合 #2228](../pm/PM15/workers/hy2-udp-mask-chain-native.md) · [mkcp-legacy #2232](../pm/PM15/workers/hy2-mkcp-legacy-native.md)

HY2 单 UDP header-custom 复用同次 PreparedEndpoint 和 UDP 叶规则。client/server 单数组及七 UDPItem 字段保原值和精确 uint64，client capture 长度可供 server 匹配使用，实际选中递归 metadata 精准拒绝。[单项 #2226](../pm/PM15/workers/hy2-udp-header-custom-native.md)

VLESS 有序多 TCP 在 F06 原单项分支前识别同次 PreparedEndpoint 的候选，复用原公开 VLESS 参数、两个叶校验和 encoder。成品保 Sudoku/header-custom 原序、重复和原值，坏项定位实际下标及字段。TCP Sudoku 可在任意位置，HY2 UDP 的末位规则由其原分支判定。F08 预览和 F07 逐 Client ZIP 消费同次原文件，source、历史身份和当前资格仍由原链准备。[组合 #2230](../pm/PM15/workers/vless-tcp-mask-chain-native.md)

[#2222 VLESS单TCP header-custom](../pm/PM15/workers/vless-tcp-header-custom-native.md)亦在同一F06从PreparedEndpoint/final/member直接构建native，直接复用原VLESS公开参数private helper及encoder；不经不可表达mask的标准URI，不引新provider、Function或边。成品保三数组/八TCPItem字段/17表达及原始值，固定Core来源适配只校验类型、长度、纯uint64事实与literal测长，不计算动态bytes或解释完整Core运行。握手clients/servers递归端点metadata无法由既有来源证明对应关系，精准unsupported；errors-only合法metadata保持。原单TCP/transport-security-flow与非H3守卫、source/资格、单SOCKS/唯一proxy及F07/F08同次文件链均不改；Worker RAW/TLS与PM独立WS/TLS正常证据取Task，不增监测执行声明。

[#2214 VLESS单TCP Sudoku](../pm/PM15/workers/vless-tcp-sudoku-native.md)在F06增加同次PreparedEndpoint native表达，复用从原RenderVLESS提取且保全原守卫的private公开参数helper；内部提取不是新catalog Function，不增加F06→F02调用边，原标准分支F06→F04保留。成品保finalmask.tcp完整数组/十字段/alias/null/零值，单TCP及固定XHTTP TLS恰[h3]排除精确；URI-null/artifact、F07/F08同次ZIP与原F01身份/资格/所选Frozen端点链保持，生产Node/Agent/Compiler和telemetry方向未改。


[#2171 VLESS Encryption](../pm/PM15/workers/vless-encryption-export.md)只在原RenderVLESS消费所选PreparedEndpoint.Final.settings.decryption，按固定官方解析/标准库派生公开encryption，原F06从本次URI原值映射native，F05/F07与Web复用原字节。保模式/认证顺序、官方0rtt/default client padding；server key/seed/seconds/响应padding不进成品，坏源准确unsupported且artifact=null。没有paired store、新API/生成器/UI或新调用边；PM09原productionProbeSource自然消费同F09支持范围，选择/调度/GET及观察时间含义不变，无新增监测成功声明。

[#1986集合/ZIP](../pm/PM15/workers/all-clients-export.md)已接通同一链组合，并由PM独立新p2正常Controller/SQLite/原Push/SPA同ZIP解出原文件直接固定Xray两marker亲验：正常Clients临时原请求集合→C02-F55附属POST→C24-F07按序逐Client原F09一次。每项仍自己读原source/current事实、read_at独立，不共享source/cache/事务或原子快照；逐Client原完整结果保持，全部artifact可用才把同次原content字节写入内存标准ZIP，Close成功后发布。任一selected blocked/unsupported整包null、mandatory原cause零结果；Web仅解明确外层Base64为同次ZIP Blob，无第二POST/文件重建/持久URL。root仅同一exporter实例双注入，原source/renderer/身份/限制边不变。

applied经C10-F06 get-only薄读LastAppliedRevision/原不可变Frozen，不Compile当前Draft或换历史final认证；saved_draft一次原CompileFrozen并标未应用。当前Client/完整Binding/B/A分离读取，C22-F03薄Node/SSH adapter一次未改parser，安全关联实际revision/core/有效窗口/所选入站组及时间；unknown不造执行，任一已知限制/来源冲突/unsupported无partial。root复用同DB/repos/SSH，不初始化/保存、建revision/Task、入账、自动Push/同步或缓存；安全中心/Node策略差异仅提示待同步，各侧限制仍独立。VLESS RAW/WS/gRPC/XHTTP及HY2原F04子集保持，XHTTP effective extra替换/外层覆盖、lossless数值及gRPC本地调优按原合同；native不为Core配置接受而放宽旧URI范围。

完整共享source/身份/限制与raw原consumer/只读证明见[#1978](../pm/PM15/workers/static-links.md)；三transport同Blob固定原v2rayN完整生成/Xray marker见[#1980](../pm/PM15/workers/vless-transport-links.md)；完整Base64 Blob→原AddBatchServers→真实持久两Profile→导入VLESS原生成/Xray marker见[#1982](../pm/PM15/workers/subscription-file-import.md)。有效PM独立证明、额外私有CA/非宿主systemd的proot/service bridge隔离以及原HY2 TrimEx/清ALPN/pin转换局限按版本复用。本次[#1984](../pm/PM15/workers/xray-client-json.md)完整native文件已由PM在独立新p2通过正常Clients/原Push取得两个原Blob，直接固定Core config-test/run及各marker退出0，HTTP/export零写与原poll独立写已核；固定Xray native leaf pin命中先于CA/SNI，无pin正常CA/SNI，与旧官方HY2 URI正常CA/SNI加pin的边界分别保持。

- Web 不直接拼 Xray JSON。
- REST DTO 由后端提供方定义并给出示例；PM16 在 `web/src/api` 或对应 feature 中维护 TypeScript 类型。初期不要求引入 OpenAPI/codegen。
- Compiler 不连接 SSH。
- Traffic 不修改 Draft。
- Traffic/Quota 维护独立策略状态并生成 `TrafficPolicyDocument`；deployment bundle 可以同时携带 Core 类型、目标 Core 配置与 Traffic Policy，但 Traffic 模块不得调用 Draft patch 接口。
- Template 更新不自动覆盖已有 Node Draft。

显式A/B入口沿Nodes/Clients → 四条REST GET/PATCH → 同库身份/策略repository → 独立SSH命令 → CLI/UDS → 同一Node owner执行。中心持久readback与远端执行没有跨端事务；保存后失败保HTTP200、sync_error及各Node的真实partial/unknown，GET不触发执行。A独立metadata `traffic.node_quota`与B资格分开；raw必须先合法，安装前effective覆盖最近成功收到A/mode/B，原Bundle保留。只有未收独立key才用合法种子，内容ID不排序。mode不清历史，仅改变之后真实增量。公开InitNode仅为可证明新建状态建立准确Node零counter/空boot；已有状态不补缺行、不增读取gate。合同和证明见[唯一任务](../pm/PM10/workers/explicit-policy-entry.md)，本策略入口不自行执行 reset；Bootstrap、显式 A/B reset 和有限运行确认由各自原任务交付。

### 5. 适配器使用注册方式降低争用

- PM00 维护 Controller HTTP common、router 和注册接口；领域 PM 实现自己的 route group/handler。
- PM01 维护 Node IPC envelope、UDS common 和 handler registry；领域 PM 实现自己的 command handler。
- 领域代码通过小型注册函数接入，不把所有路由和 command 写进一个共享大文件。

这些是协作边界，不是僵硬权限系统。需要修改共享契约时，相关 PM 先写清影响，普通变更可直接协作；只有全局冲突时再让 Reviewer 判断。

PM 默认保持路径和状态隔离。确实不能完全拆开的共享 contract 允许 provider/consumer PM 直接沟通和共同评审，但必须指定一个落盘负责人；其他 PM 通过接口消费，避免多个 PM 同时修改同一共享文件。

`internal/contracts/bundle` 的唯一落盘负责人是 PM07，PM08 是评审方和消费者。共享输入包含 schema/version、目标 Node、本次配置标识、Core 类型/配置与所需独立策略；结果包含目标 Node、本次配置标识、实际运行配置标识、阶段与真实应用/恢复结果。公共边界不使用 `XrayJSON` 或目标 Slot。PM07 负责中心编排与中心已应用记录，PM08 负责节点检查、唯一运行配置应用及节点实际状态；仅节点运行与限制确认成功后中心才推进已应用状态。后续 contract 变更由 PM07 落盘，PM08 提供兼容性评审；旧 Slot 术语不改变现行单配置合同。

PM17/PM04 分别保存中心 Draft 与 Client，Push 由 PM07 固定本次内容，经 PM05/PM06 编译、PM03 传输给 PM08。配置检查前不提前提交新策略；运行失败保留真实阶段及恢复结果；回包未知时经 PM09 读取同一节点的实际配置标识核对。各入口复用同一 Apply 成功条件，不另建证书、Relay 或恢复专用的部署真相。

PM10 同时拥有节点 A 计量/执行与中心 B 账本/资格判断，PM09 负责主动拉取和快照传输/展示，不能由展示聚合器替代记账。最小数据链为 node/user 身份、累计贡献与采集信息 → 中心持久化已入账进度 → 用户资格 → 节点持久化并执行 → 每节点实际结果。PM04 提供用户身份与绑定，PM01 提供命令注册，PM08 提供 Core 执行，PM16 显示已保存、已应用及未同步状态。A/B reset 保留历史/raw baseline，B 重置后的离线迟报按中心收到时间计入新周期；不把传输重试变成重复入账。

Client B网页读链由BuildController复用同DB的ClientRepository/ContributionRepository注入ClientTrafficReader；GET clients/{id}/traffic先核真实身份，再读原单SQL账本，经common envelope给Clients独立读侧。全局cycle/history与全部节点已入账lifetime/原来源时间保持，读侧不按当前Binding裁剪或重新聚合snapshot，不触发采集/F12/Push/reset。原repository/入账链不变；账本本身无法确认节点当前同步执行；#2050 的有限自动周期结果为独立关联事实，见下段。完整合同与证据见[PM10 #1827](../pm/PM10/workers/client-traffic-read.md)。

[#2016](../pm/PM10/workers/client-observation.md)已接通独立 attached GET `/clients/{id}/observation`：同 caller DB 原 ClientNodeReader/纯 ClientEligibilityService/安全 NodeDetailReader→薄 ClientObservationReader→原 common/Clients panel。当前 Binding 决定节点集合（含disabled），Node 最近持久完整观察中可用确认的精确 `client_eligibilities` 给历史 B；center 判定/Node observed/Controller received/本次detail read 时间分列，same/different只比较历史值，缺源未知而真读取失败保原错误。traffic不导入telemetry、不复制parser；constructor只注入，原账本/SSH/default scheduler/F11-F12及资源生命周期保持，无新DB/全局读事务/当前执行保证；正常Controller/嵌入SPA、新DB-key及同key新进程-browser、真读失败恢复与16表GET零写零SSH已由PM独立亲验，原件及隔离限制取唯一任务。

显式Client B reset由同库Client/Contribution repository、TaskCreator/store/registry与唯一Dispatcher装配。bodyless POST只接受已存在Client，202返回queued安全Task；本进程一次性admission允许执行，持久payload不重建破坏性输入。事务只清cycle两列，提交后原F12读取当前B/policy/全部Binding并进入既有Node连续owner，沿当前A/最近B执行。旧queued/running只分类unknown、不重放；退出排空后再关SSH，caller关DB。Clients手动读取本次Task与显式账本刷新分开；中心提交不等于每Node执行，失败/unknown保各自事实，无持久成功cache。Node A manual由#1831、fixed由[#2048](../pm/PM10/workers/node-a-auto-cycle.md)接通；Client B fixed 由 #2050 独立中央循环接通，日历共享接点取 [#2160](../pm/PM10/workers/calendar-auto-cycle.md)，最小真实链和边界见 [PM10 #1829](../pm/PM10/workers/client-b-reset.md#pm独立验收与交付)。

[#2050](../pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口)在原 caller DB/transactor/Client GetTx/traffic repository 与同一 F12/共享 SSH 上装配 B fixed。Build 只注入，Start 持 true childCtx 一次立即异步检查及内部 1 秒串行 cadence，独立于 Node polling。F03 与 due 先取得写权，再核当前身份并重读计划/成功进度；latest 边界、cycle 两列、next/commit/usage_present 和未确认结果同短事务，网络在整轮中央事务后。收到那次 F12 后仅 exact Client/plan/boundary 条件更新有限收据；迟到结果不能覆新进度，普通 F12 不写旧周期。取消后等待真实循环及有限收尾，再解绑凭据/关 SSH，caller 最后关 DB。attached F05→F40 bodyless GET `/clients/{id}/traffic/cycle`从一个已提交只读视图返回当前/最近计划与最近成功/至多一个失败，缺用量/null/unknown 与历史关联明确，读不写、不检查 due 或 SSH；原账本/观察/manual/A/raw保持。

[#2160](../pm/PM10/workers/calendar-auto-cycle.md)只在原共享 plan carrier 的 strict codec、内容 ID、Next/LatestDue 增加 daily/weekly/monthly 的有限分支；日历仅 kind/明确首 UTC 两键，月日取原 anchor 并夹短月末后恢复，fixed 的三键/秒算法/ID 保持。A 原 scheduled owner 与 B 原中央 cadence/短事务直接消费同一 provider，current/recent 与未来新首边界仍在原合并点；不新增 ticker、writer、A+B 事务或恢复流程。B 单一只读视图用同一 LatestDue 校 next/last 关联；A 原 snapshot typed 段经安全 DTO 二次投影，fixed 保 string interval，日历不补 0。两原 GET/页面只消费历史关联事实，零 due/SSH/写入；原恢复 `traffic.%`/counters 保全和 Controller 整轮纯 F11→cycle→F12 由原 provider 保持。

Node A按需读取由同库身份/共享SSH→原snapshot/parser→成功traffic投影组成，原六字段加read_at，持久行时间不代表采集完整/新鲜。显式reset经bodyless HTTP202/本进程Task admission→同SSH/CLI/UDS→原连续owner；准确Node cycle与manual epoch在既有WithStateTx中一起提交，随后reconcile(false)按当前A/最近B/本地到期实际施限。历史/raw/其他scope/B保持，跨端失败保commit null/false/true和安全执行收据，旧Task只分类不重放。正常Nodes嵌入SPA将Task手动读取与显式用量刷新分开；无新schema、周期框架或polling，readonly Snapshot/readiness/F11保持。合同及实际Core/浏览器证明见 [PM10 #1831](../pm/PM10/workers/node-a-traffic.md#pm独立验收与交付)。

Bootstrap、普通 Push、Core 重启、证书重载和状态恢复均须重施加已知限制后才能报告业务就绪；节点离线只执行本地 A 与最近用户资格，不自行推算其他节点消费。

[#2048 fixed](../pm/PM10/workers/node-a-auto-cycle.md#pm-独立验收与产品收口)由正常UI独立A PATCH→原SSH/CLI/IPC→同库A与当前/最近进度原子关联；中心migration2015前向追加，旧2010/旧4/7 Bundle不改，严格旧A request/received仍读。RunAgent同DB装配scheduled provider，唯一owner首个及正常tick在blocked/source/collect前调用N06-F11→N03-F03短事务，仅准确Node cycle与latest逻辑边界/commit/next/pending一起写，随后owner沿原采集/F01/F05执行并保存那次结果；scheduled不调用manual N03-F14。snapshot新段经同owner串行只读入口，原default raw保存与正常GET安全投影保历史时间和目标校验，不做due或执行。Node A 不由 Controller 调度，不另建 Node writer 或计划源；不同输入的正常UI/外部VM/官方Core、真事务回滚/unavailable及同DB-key正常binary新browser已PM独立亲验。

生产Agent由RunAgent持有唯一连续运行owner，现 Apply、traffic 周期和[#2127证书候选短提交](../pm/PM12/workers/node-certificate-autonomy.md)全部串行经过该入口；同库计量→当前策略评估→真实F05。原完整immutable Bundle与Meta NodeID、当前三maps/成员、实际Core binding和canonical API严格配对，旧行/PID/文件/用户集只作一致性检查，不证明完整revision。新Agent或失效窗口只有亲历当前限制下的真实受控重建才可持有新F05收据；收据仅在连续窗口内存续，独立Apply每请求Previous=nil。partial使窗口失效，有有效输入时最多一次恢复，失败停止该未知窗口自动mutation；缺源仍可snapshot/独立Apply。退出先排空owner和handlers再关DB。Node以本地Xray adapter配对源码，不导入Controller/compiler；F12资格请求已由#1809接入同owner；显式Client B reset只在中心清周期，再经F12进入此owner；Node A reset已由#1831进入此owner；证书 DNS/CA 等待在本域作业中执行，不占此 owner；活跃固定文件在停止窗口 F05 安装/本次文件恢复与原当前限制重建，未消费首次安装与 loaded 分开。cert.Service 的策略/state/有限真实结果和每日检查由同 RunAgent 持有，退出先取消/排空作业及 owner/handlers。中心复用同 DB/codec/Task/单 Dispatcher/共享 SSH；只有 Issue/Renew 两公开动作，原 TLS Save/Compile/显式 Push 不改。该链已由 PM 独立真实 DNS-01/CA→原 TLS 显式消费→中心离线共享 renew→Agent state 重启→中心纯读回看证明；等待中 tick/expiry 和当前限制提交保持，明确 staging 与未观察生产自然 due 的边界取 #2127，其他 mutation 不据此宣称已交。详见[#1805合同与证明](../pm/PM10/workers/node-traffic-autonomy.md)。

[Node完整自治恢复 #2139](../pm/PM14/workers/node-recovery.md)复用原Task/单Dispatcher/shared SSH和同一个manual/scheduled probePoller；WithRecovery排空旧Read→F11→F12，先纯原账本补真实贡献，再为包全部成员核当前身份/Binding并取当前资格。Node先在owner外取消/排空cert作业，owner只在一致staging复制期持维护窗口；活动state.import handler仅准备交回，外层CLI在原unit之外真实stop/wait旧Agent/handlers/owner/DB后安装候选、重开全holder。当前A/周期和收到的本次B先写候选并预过滤，再由新RunAgent沿原Restore/Install/F05重建，旧内存收据不恢复。真实counter/raw不改写，显式恢复坐标随NodeDB和snapshot保全，由原F11同事务正增量入账并供较旧Controller纯补账消费；无第二账本、恢复daemon或Node→Controller依赖。正常API/CLI、原件保全和结果证明边界取唯一Node任务，unknown只读同Task/包关联，不重放导入。

[完整DD/Reinstall #2184](../pm/PM14/workers/dd-reinstall.md)由同DB、Task registry及单Dispatcher装配DD域，复用现Node/auth/trust、共享ConnectionManager、Bootstrap和同probePoller的NodeRecovery，不新建DB、pool或执行器。正常System明确准入后，DD私有计划关联原Root/Node/installation和最终完整包；早包预检后由原capture(true)/外层StopAgent/WriteRuntimePackage冻结并取回，沿固定reinstall一次prepare、同次产物保存和一次reboot，原Run/Close在有界窗口确认本次最终系统。Bootstrap/Restore执行体内联于同Task，不排子Task自等；恢复仍由原provider持WithRecovery并先施当前限制、连接原账本。

启动RecoverInterrupted只分类旧queued/running为unknown并保步骤/receipt，不从payload重建pending。新明确resume重新核latest/Root/完整Plan/包/members/trust，原已完成mutation不重放；真实startup三字段只在expected比较副本投影，其他公开/私有结果完整比较。最终verify调用telemetry.ReadNodeSnapshot纯SSH/parser而非Poll/F11/F12；receipt、原source/apply和观察分列，空sourceRevisionId与window_invalid不改成新恢复语义。unknown和旧失败不洗掉，GET/重开只读；完整行为及证明边界由唯一DD合同承载。


[#2075在线身份](../pm/PM09/workers/node-online-observation.md)由同owner额外只读队列处理：原写路径真实安装返回点仅保source/file/boot的内存代际证明，读请求前后核loaded binding/固定运行版本/有效文件/能力与同代，再按同次配对身份映射完整online keys。它不依赖RuntimeConfirmation/confirmable/配额Complete或允许结果，不读侧Collect/reconcile/Apply/Restore、不改window/blocked；不把online加入原MatchRuntimeSource旧流量gate。新编译启用后需用户显式Push，旧revision/Bundle保持；缺来源/未启用/真实失败只影响独立段。原snapshot/CLI/defaultpoll持完整raw和latest，原安全NodeGET/NodeResources消费，无新表/endpoint/调度或IP明细。

#1823 运行确认由同 owner 串行只读处理，只承认本人整体成功 Apply 的有效连续窗口；正常无错周期/A/B 可延续，重启、失效或恢复窗口不补原 Push。以当前 effective 策略、已提交准确 counter 和 now 纯 F01 比对已执行 plan，再核真实 Core/boot/文件/API/handler/用户及结束 now/boot；读取不采集、执行或安排恢复。PM09 经 snapshot 独立 typed 扩展、CLI/SSH/parser 提供安全事实，PM07 仅在本次 observeUnknown 完整匹配私有 plan 时调用原 applied writer 并返回 nil。原回包、真实失败/partial 和五段观察保持独立；无持久或跨调用成功 cache。合同与验收进度见 [唯一任务](../pm/PM09/workers/runtime-confirmation.md)。

[#2165 正常 Core 更新](../pm/PM07/workers/normal-core-update.md)保持这一个 owner。下载/可信安装在窗口外，由原 SSH→CLI→UDS→InstallCore 完成，安装不绑定/重启服务。独立 Apply 在原收到 Bundle 验证后选择两固定可信已装目标，仍使用真实 loaded config；跨 binary 先核旧 loaded pair 与完整 confirmed source/Running 配对。原 check/apply receipt 记录实际目标 version/path/hash，成功整体回包须与 Enforcement.Core、boot 和 requested revision 相符。check 成功后失败只原一次 Restore，传旧 pair/source 与恢复时当前限制/now；unknown 不补旧 ID 或覆盖旧 source。Compiler 目标映射集中于 final canonical/raw 后、maps/trace/JSON 前，原保存模型与旧目标 wire 保留；不加入下载到 Apply、第二配置库或新 mutation owner。正常生产/独立不同输入现场与必要source/receipt验证已通过，实际边界与原失败取唯一合同。

生产贡献polling在原F11事务成功后，以snapshot distinct ClientID（含duplicate/迟报）读取当前全局B和全部当前Binding候选，经共享SSH Run固定命令+JSON stdin、CLI/UDS进入同owner。资格按成功保存顺序存在同NodeDB精确metadata key，内容ID仅关联；保存和执行分开。effective reader/新Push安装前resolver覆盖已收F12，未接者才用匹配Bundle种子；raw Bundle/source保留，同次effective执行成功后才提交完整策略。逐Node保存/适用/执行或partial/error/未知回到production Store，失败不丢已入账及其他节点事实；无新账本/序号/outbox/成功cache。完整合同与证明见[#1809任务](../pm/PM10/workers/client-eligibility-sync.md)。

`go.mod` 由 PM00 维护整体一致性，但其他 Go PM 可以为本领域加入必要的直接依赖，不需要等待专门审批；避免顺手升级无关依赖即可。`web/package.json` 由 PM16 维护。

## 目标代码树

```text
xui/
├── go.mod
├── cmd/
│   ├── xpanel-controller/
│   ├── xnode-agent/
│   └── xnode/
├── internal/
│   ├── contracts/{result,errors,task,command,bundle,snapshot}/
│   ├── controller/
│   │   ├── app/
│   │   ├── store/<domain>/
│   │   ├── httpapi/{common,<domain>}/
│   │   └── <domain>/
│   ├── xraymodel/{ir,inbound,outbound,transport,security,advanced,compiler}/
│   └── node/
│       ├── agent/
│       ├── install/
│       ├── ipc/{common,<domain>}/
│       ├── state/<domain>/
│       └── <domain>/
├── migrations/{controller,node}/<domain>/
├── web/
├── testdata/
├── reference_projects/
├── tools/
└── docs/
```

## 依赖方向

```text
contracts                   → 不依赖业务包
xraymodel/compiler          → xraymodel（PM05 节点聚合）→ ir/inbound/outbound
inbound/outbound            → ir + transport/security/advanced
xraymodel 基础              → contracts
controller domain           → contracts + xraymodel types（按需）
controller deployment       → compiler + SSH transport + bundle contract
node domain                 → contracts；不依赖 controller
web                         → REST DTO；不依赖 Go 内部实现
```

依赖方向用代码 review 和清晰包边界维持，不设置额外审批脚本。

## 实现风格

实现和最小验证统一按 [用户工作原则](../user/USER_REQUIREMENTS.md#工作原则)与
[参考顺序](../user/USER_REQUIREMENTS.md#参考项目与提问顺序)；Role职责与交付见 [DELIVERY](DELIVERY.md)。
本页只定义架构和依赖，不再复制通用设计、删除确认或测试规则。
