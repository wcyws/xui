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
- Controller 主动连接 Node；Node 不主动回连，不开放公网管理 HTTP。
- Controller 离线后，Node 继续维护 Xray、当前运行配置、本地计量/节点额度、已下发用户限制、到期、证书续签和恢复；中心恢复后补账并同步跨节点用户限制，允许延迟超额。
- 不引入 Redis、消息队列、PostgreSQL、微服务或分布式一致性系统。

### Controller process 与 runtime delivery

- `cmd/xpanel-controller` 是唯一用户可运行的 Controller composition root。它必须消费 canonical config，
  打开/迁移 DB，构造既有真实 services/router，提供真实 HTTP/HTTPS listener，并按 context 完成 bounded
  shutdown；不得使用 fake/no-op provider制造启动完成。
- HTTP/HTTPS 是两个独立 transport，至少启用一个；默认 HTTP 端口 `80` 开、HTTPS 端口 `443` 关。配置字段/文件/env 合同已在 PM00 current 中冻结，消费现有 Controller config，禁止另建来源。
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
- Push与Bootstrap使用同一Task registry/runner/Dispatcher。StartController先完成各自旧queued/running的unknown分类，再一次Start；退出先取消排空任务，再关SSH/DB。Bootstrap private plan不从持久payload重建或自动重派。
- 初始管理安装输入由Controller固定 PUBLIC wcyws/xui-releases 可信发行与空typed BuildNodeIR→CompileNode产生；Node install adapter接唯一Compiled.JSON及同源canonical Agent API，调用官方checker与StartConfiguredCore。它不写业务Draft/A/B/Bundle/revision；fresh health/snapshot的managed只属于本次Task，缺source仍unavailable。源码仓库保持PRIVATE；发行仅公开manifest元数据与六资产，公共tag绑定metadata R，manifest声明私有源码H；resolver按R核metadata与已验digest的manifest字节一致并冻结H/R，不推私有Git对象。正式发布与现场验收见[PM03唯一任务](../pm/PM03/workers/bootstrap-managed-node.md)。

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

[#1965保存出站Copy](../pm/PM15/workers/cross-node-outbound-copy.md)沿原BuildController同DB/transactor/DraftRepo→OutboundCopier→附属POST→一次GetTx源目标/保留ID-tag与显式目标引用→C13-F01完整纯值→原PatchService(copyDraftTx)只给完整目标Outbounds→原GetTx/SaveTx→commit→REST/原目标表单独立Save/同DB-key重开/原Compile显式入站路由。源与旧目标配置、身份Binding/账本和其他持久组保持；dependency只供graph，dialer取明确选中目标ID的tag。Copy只追加一个副本，不补默认Freedom/自动路由；canonical排序可能改变隐式默认出口，历史默认Freedom集合意图尚缺（PM05及相应集合caller），六类pure子集不取消规划。typed保全不扩大为opaque引用安全/其他五类Sockopt renderer或Core网络效果，完整合同/证明取任务。

[#1962 已保存两P0跨节点Copy](../pm/PM15/workers/cross-node-inbound-copy.md)沿唯一持久链：C29-F05显式源/单目标→附属POST→C08-F06一次同库WithTx读源/目标Draft和全部Binding→C12-F01纯值完整独立carrier→原C10-F02窄tx adapter/GetTx-SaveTx→C08-F08保目标关联/Enabled、新Binding明确值→原C09-F04窄tx adapter/UpsertBindingTx。commit后真实目标重读→原CompileFrozen投影同一GlobalClient/真实UUID-HY2Auth/stat与目标路由。旧standalone provider、schema/依赖方向保持；无第二配置/身份来源，无自动Save local/Push/Profile provider或Node文件部署。

[#1959 当前节点两种 P0 入站配置复制](../pm/PM16/workers/inbound-copy-form.md)沿同源链：C29-F04 texts.inbounds→C29-F05显式源/新tag-port/首空闲inbound-n完整lossless副本→现表单独立编辑→原editGroup/formsEditKey→原Save/PATCH typed Document.Inbounds→同库GET。Document没有ClientRefs；现C29-F08显式保存已有GlobalClient的独立Binding、保源IDs后，CompileFrozen/preview.projectInbound按Enabled/InboundIDs投影真实UUID/HY2Auth/stat→BuildNodeIR/两P0 builder→C17-F02完整配置/maps/trace。C17-F04沿保留的default_outbound_id取真实outbound tag，Copy不重写引用/自动改路由或继承身份。原provider/Go直接边/API/schema/依赖/renderer/永久owner保持，Submit只local/Save才持久/Compile只读保存；PM独立审完整diff/source并本人normalproduction两副本、七组实际控件回读、显式已有Binding保源加新、完整Compile及duplicate纠正/全表分列边界亲验通过；完整合同/材料/准备限制见任务，不引入第二身份或最终JSON来源，不扩C08-F06/C12-F01/跨节点/Relay/网络Push。

[#1957 当前节点六类非 Relay 出站复制](../pm/PM16/workers/outbound-copy-form.md)复用同源 consumer：C29-F04 texts.outbounds→C29-F06 显式六源/原新tag/首空闲node-scoped ID的完整lossless副本→现表单独立编辑→原editGroup/formsEditKey→原Save/PATCH typed Document.Outbounds→preview.neutral/outboundCarriers→BuildNodeIR/六原builder→C17-F03。原入站明确default_outbound_id才由C17-F04按稳定ID取副本tag，复制不自动改路由；dependency仅graph并保原ID，不自动复制对象/重写opaque tag。源/其他组/中心身份Binding/VLESS内部service/独立A-B历史保持，Submit仅local/Save才持久/Compile只读保存。PM已独立审完整链并亲跑最小normalproduction、同DB-key新Controller/browser六代表控件回读/完整Compile及显式路由通过；全表边界与材料见任务；provider/Go直接边/API/schema/依赖/永久owner保持，没有新最终JSON来源、C08-F07/C13-F01/跨节点Copy或网络Push声明。

[#1955 原 Basic 的已有 VLESS 组合切换](../pm/PM16/workers/inbound-combination-form.md)沿同一生成链：当前 texts.inbounds/outbounds→原 Basic transport/security 与原基础/协议同 Submit→现 matching 表单补齐→原 editGroup/formsEditKey/Save typed Document→同库 GET/preview.projectInbound 的原 Enabled Binding/GlobalClient→BuildNodeIR/C12-F08/F09→C17-F02 原 transport/security renderers→最终配置/maps/trace。只替换最终实际改变类别的已知 typed arms，未改侧/协议/高级值及中心身份保持；原单 arm 矩阵与 WS+REALITY 错误保持，不降级另一侧或 seed 默认。Web 不生成最终 wire/第二身份来源，provider/Go 直接边/API/schema/依赖/永久 owner 不变；最小 normalproduction/实际控件回读及全表边界要求见任务，不扩 Core 网络/Push/C12-F01。

[#1953 原 Basic 的已有 VLESS 协议参数](../pm/PM16/workers/inbound-vless-protocol-form.md#pm-独立验收与交付)在原 C29-F05 Basic 内复用目标/Submit 与两 string Keep/Set/Unset：当前 texts.inbounds/outbounds→原 Basic 四字段+protocol_config.decryption/flow→原 editGroup/formsEditKey→原 Save/PATCH typed ProtocolConfig(json.RawMessage)→同库 GET/preview.projectInbound→原 Enabled Binding/GlobalClient 身份投影→BuildNodeIR/C12-F09→C17-F02 settings.decryption 与每个实际 client.flow。Web 只写目标明确 lossless 差异，不造最终 JSON 或另一身份源；非对象协议保原 JSON/原基础可用，敏感输入隐藏。UUID/CoreEmail/stat/maps/Bindings 与原 transport/security/内部出站 service_uuid 不变，原 renderer 空 string 省略/Compile 不校验全部 Core 取值，PM normalproduction 同 DB-key 新 Controller/browser 六实际控件回读、真实身份 Compile/flow 省略/null 失败同表单恢复及全表边界亲验通过，source/准备限制取本题独立验收。仅补原入口 Web consumer，无 Go/API/schema/依赖/直接边或永久 owner 变化，不扩 C12-F01/网络/Push。

[#1951 两种 P0 入站本地创建](../pm/PM16/workers/inbound-create-form.md#pm-独立验收与交付)复用同源链：C29-F04 texts.inbounds→C29-F05 新入口显式选择/首空闲 inbound-n/最小 matching arms→原基础及对应表单→editGroup/formsEditKey→原 Save/PATCH typed Document.Inbounds。Document 没有 ClientRefs；用户保存后在现 C29-F08 ClientsPage 显式保存 PM04 Binding，preview 同次读取按 Enabled/InboundIDs 投影 GlobalClient 的真实 UUID/HY2Auth/统计身份→BuildNodeIR/两 P0 builder→C17-F02。原基础表单明确 default_outbound_id 才由 C17-F04 查真实 tag，新增不自动改路由。VLESS decryption/flow 为协议字段，与中心身份和出站 service_uuid 分离。PM 独立 normalproduction/14 migrations/新 SQLite 亲验五 UI 目标/十二实际控件回读/两个 Binding/原身份 maps-trace-routing 及 duplicate 纠正、全表边界通过；source/准备和 local-typed-renderer 限制取任务。仅新增 Web 本地 consumer，provider/Go 直接边/API/schema/永久 owner 不变，不造第二身份或最终 JSON 来源，不扩 C12-F01/Relay/Core 网络/Push。

[#1946 六非 Relay 出站本地创建](../pm/PM16/workers/outbound-create-form.md#pm-独立验收与交付)已接同源consumer：当前texts.outbounds→明确六协议/tag、首个未占用node-scoped outbound-n ID与唯一最小arm→现协议/TLS表单补齐→原editGroup/formsEditKey→原Save/PATCH typed Document.Outbounds→preview.neutral/outboundCarriers→BuildNodeIR/原六builder→C17-F03。原入站基础表单显式default_outbound_id才由C17-F04取新tag，新增本身不改引用。PM独立normalproduction/14migrations/新SQLite亲验六UI新增/原表单Save、同DB-key新Controller/newbrowser六目标16实际控件回读/完整Compile一致、显式新ID路由和duplicate原失败纠正；38browser pure+2shutdown全schema14表零写、5Save仅目标三列/version各+1。原VLESS全arms/internalservice/ClientBinding/独立非零A-B历史/applied及其他完整产物/maps/trace保持；完整source/输入断言/准备和local-typed-renderer边界取任务。只新增Web本地consumer，无新Go直接边/API/最终JSON来源或C13-F01声明，不扩Core网络/Push/Relay。

[#1942 七 P0 出站共同基础表单](../pm/PM16/workers/outbound-basic-form.md#pm-独立验收与交付)已接同源consumer：C29-F04当前texts.outbounds→C29-F06共同tag/send_through编辑器→原editGroup/PATCH→typed Draft嵌入ir.OutboundConfig→preview.neutral/outboundCarriers→BuildNodeIR/原七typed builder→C17-F03共同tag/sendThrough。原C17-F04按inbound.default_outbound_id/ResolvedOutboundID查新tag，引用ID不改；dependency_outbound_id仅graph校验/fingerprint，不生成转发或Relay行为。Web只写目标两字段明确lossless差异，不造最终JSON/第二源/新API/Go直接边；内部service身份/协议arms及永久owner保持。原normalize排序/fingerprint/maps/trace可随tag派生变化，按稳定ID关联结果，不依赖原数组位置。PM独立normalproduction/14migrations/新SQLite亲验七目标原Save、同DB-key新Controller新browser十四实际控件回读/Compile与稳定ID默认路由新tag、原duplicate失败显式纠正和全表边界通过；完整输入/其他产物maps-trace保持断言与准备限制取本题。只UI/持久/原编译，无Core网络或Push声明。

[#1940 VLESS 出站 FinalMask](../pm/PM16/workers/outbound-vless-finalmask-form.md#pm-独立验收与交付)已接 C29-F04 texts.outbounds→C29-F06 原 HY2 FinalMask 入口→原 editGroup/PATCH→typed VLESS.FinalMask→preview.outboundCarriers/BuildNodeIR/C13-F06→C17-F03→C16-F06/C16-F05→streamSettings.finalmask。只补现入口 VLESS RAW+REALITY matching 目标/nested 写回；原 HY2/shared lossless/formsEditKey/内部 service_uuid 与原限制保持，无新 Go 边/最终 JSON 来源。PM 独立 normal production 完整TCP4/UDP8/QUIC14/typed Hop共45实际值控件Save、同DB/key新Controller新browser逐项inputValue回读/原Compile、原congestion失败显式纠正及全表边界通过；完整字段、source/实际输入结果/准备和限制取任务，不扩 Core 网络/Push/Relay 生命周期或永久 ownership。

[#1936 已有 VLESS RAW+REALITY 九连接参数](../pm/PM16/workers/outbound-vless-connection-form.md)已接同源 Web consumer：C29-F04 当前 texts.outbounds→C29-F06 九字段表单→原 editGroup/PATCH→typed OutboundConfig.VLESS→preview.outboundCarriers/BuildNodeIR/C13-F06→C17-F03→C15-F08 协议 settings 的 endpoint/encryption/flow 与 C15-F04(SideOutbound) 五客户端 realitySettings。现 typed provider 复用；内部 service_uuid/RAW+REALITY 限制、server-only side-filter 和原控件失效链保持，无新增 Go 直接边/第二最终 JSON 来源。PM 已独立 normal production 亲验原 Save、同 DB/key 新进程新浏览器九实际控件回读/Compile、原空 encryption 错误显式纠正及全表边界通过，最小 source/输入/限制见任务；本周期只证明 UI/持久/原编译消费，不扩完整 Relay/凭据创建生命周期/Core 网络/Push 或永久 owner。

[#1930 七 P0 出站 Mux 四字段](../pm/PM16/workers/outbound-mux-form.md#pm-独立验收与交付)已接同源UI consumer：C29-F04当前texts.outbounds→C29-F06新表单→原editGroup/PATCH→typed OutboundConfig.Mux→preview.outboundCarriers/BuildNodeIR/原七协议builder→C17-F03在协议分支后统一C16-F09→顶层mux。现provider闭合，不新增Go直接边/最终JSON来源；Mux与XMUX分开，不放streamSettings/协议arm。PM独立完整diff/source审查及一次normalproduction七目标共同Save/同DB-key新Controller新profile全部28实际值和35动作控件回读/原Compile通过；非法policy原失败同表单纠正恢复，36pure+2shutdown全表零写、3Save仅目标Draft/version/time每次+1。完整字段/原失效机制、其他产物maps-trace/协议arm/顺序/内部身份与非零账本保持及typed-local-renderer限制取本题任务；只证明UI/持久/原编译消费，不将typed四字段输出称所有协议或flow运行兼容/复用网络效果。原RAW+REALITY/internal service_uuid、全部其他协议字段及永久owner保持。

[#1926 VLESS/Hysteria2 出站 Sockopt / Happy Eyeballs](../pm/PM16/workers/outbound-sockopt-form.md#pm-独立验收与交付)已接同一生成路径的表单consumer：C29-F04当前texts.outbounds→C29-F06新表单→原editGroup/PATCH→同级typed OutboundConfig.Sockopt→preview.outboundCarriers/BuildNodeIR/C13-F06/F07→C17-F03→原C16-F03(F01/F02、F01内F04)→streamSettings.sockopt。现provider已闭合，仅两协议生成streamSettings，不改Go直接边或Web生成最终JSON。完整20/HE4/custom6、TFO原类型和lossless/presence/十五表单失效取任务；原RAW+REALITY/internal service身份与协议arm保持。PM独立完整diff/材料审查与normalproduction两目标原Save/同DB-key新Controller新profile全172实际控件回读/精准Compile通过，最大uint64、HE0仅输出1/4及原enum失败显式纠正通过；16浏览器pure+2shutdown全表零写、3Save仅目标Draft/version/time每次+1，其他compiled/maps/trace/身份及非零账本历史保持。只证明UI/持久/原编译消费，不扩其他协议、平台/网络效果或永久owner。

[#1924 Hysteria2 出站 FinalMask / QUIC](../pm/PM16/workers/outbound-hysteria-finalmask-form.md) 已接同一生成路径的新入口：C29-F04 当前 texts.outbounds→C29-F06 已有 Hysteria2 nested mask 表单→原 editGroup/PATCH typed Save→outbounds[].hysteria2.final_mask→preview.outboundCarriers/BuildNodeIR/C13-F07→C17-F03→C16-F06（先 C16-F05）→streamSettings.finalmask。原 provider/Go 调用边已闭合，Web 不生成最终 JSON；复用 TCP/UDP 有序 opaque settings、QUIC14/typed UDP Hop 的原 lossless/presence 控件和 formsEditKey。原 Save/新进程新浏览器全部实际控件回读/Compile 由 PM 独立正常 production 亲验，已独立亲跑全41实际输入原 Save/同 DB-key 新进程新 profile回读/Compile和非法congestion同表单纠正恢复通过；14次全表pure零写、3 Save仅目标Draft且version每次+1；local 词法保真、typed DB 规范化与 renderer 空值省略按原合同区分。旧 Auth/TLS 证明复用，不扩 backend/Core/Push/网络效果或永久 owner。

```text
Draft / Client / Template
  → 同次冻结的配置、身份与显式 Core 元数据
    → PM05 neutral 基础 + typed inbound/outbound 节点聚合
      → PM06 Compiler（含最终配置检查、identity maps 与 trace）
        → final Xray JSON
```

PM05 `BuildNodeIR` 同次生成neutral模型、typed入站/出站及稳定成员投影，PM06 `CompileNode`消费显式Core/version/API地址、身份与raw patch，输出最终JSON/maps/验证/Trace。Compiler不读DB、不连SSH、不补身份或默认端口；neutral视图不从最终JSON反建。精确接口与验证分别由[PM05](../pm/PM05/README.md)、[PM06](../pm/PM06/README.md)维护。

PM17持久Document保存typed配置、引用及显式Core元数据；PM04独立保存用户/绑定/统计身份。

[#1922 Hysteria2 出站客户端 TLS](../pm/PM16/workers/outbound-hysteria-tls-form.md#pm-独立验收与交付) 已接原生成路径的十三字段 consumer：C29-F04 texts.outbounds→C29-F06 已有目标/TLS 控件→原 editGroup/PATCH typed Save→outbounds[].hysteria2.security.TLS→preview.outboundCarriers/BuildNodeIR/C13-F07→C17-F03/C15-F03(SideOutbound)→tlsSettings。provider/Go 调用边不变，Web 不生成最终 JSON；共同六键与客户端六键按原 omitempty，AllowInsecure=true 仍 typed 错误/零产物，server-only 三成员保值不编辑不输出。原 formsEditKey 承载十三原新表单含 no-op 的相互失效。PM16 已独立审完整 diff/真实链/材料并亲验正常 embedded SPA/14 migrations/新 SQLite 十三实际控件 Save/同 DB-key 新进程新浏览器回读/Compile 与 AllowInsecure 原失败显式 false 恢复，以及完整未改写产物官方 Core 正确叶 pin marker/仅表单错 pin 新 Core/新连接证书拒绝；16 次全表纯操作零写、5 次 Save 仅目标 Draft，原身份/Binding/非零账本历史保持。准备与证明限制取本题，不扩 backend/其他 advanced/Profile/Push/Node 部署或永久 owner。

[#1920 Hysteria2 出站上游认证](../pm/PM06/workers/outbound-hysteria-auth.md) 已在同一生成路径接入：C29-F04 当前 texts.outbounds→C29-F06 四字段表单→原 editGroup/PATCH typed Save→OutboundConfig.Hysteria2.Transport.Hysteria→原 preview.outboundCarriers/BuildNodeIR/C13-F07→C17-F03/C14-F08(SideOutbound)→streamSettings.hysteriaSettings.auth。address/port 仍原 settings 输出，Auth 非空原值仅出站输出，入站原 Client/Binding→settings.clients/validator 唯一身份不改；timeout0 保存0/输出60、出站非nil Masquerade拒绝保持。Web 不拼最终 JSON，Submit/local 与 Save/Compile/显式 Push 各自分工；最小新增证据是正常生产四控件保存/同库新进程新浏览器回读/Compile及完整未改写产物在官方 Core 认证上游 marker/错 Auth 负控，PM06 独立完整 diff/材料/真实链审查及正常 production embedded SPA/14 migrations/SQLite 四控件保存重开/Compile、原 timeout1 失败纠正、官方 Core marker/错 Auth 新连接证明已通过；全 schema/14 表纯读与四次仅目标 Draft Save 保身份/账本历史，十二表单失效为公共组件证明。实际前提与本地 compiled Core 消费边界取任务独立验收，精确 PR/Role/资源终态只取 #1920。完整 TLS/advanced/Relay/Profile及部署效果不扩，永久 owner 与 direct edges 保持。

[#1911 WireGuard表单](../pm/PM16/workers/outbound-wireguard-form.md#pm-独立验收与交付)已接同源consumer：C29-F04当前texts.outbounds→C29-F06已有WireGuard五组控件→原editGroup/typed Save→同DB/key新Controller/浏览器实际控件回读→原CompileFrozen/outboundCarriers/BuildNodeIR/C13-F08→C17-F03原WireGuard renderer。private/PSK隐藏、地址/peer稳定列表、reserved原Base64与精确int32、所有原新表单含no-op失效均沿现机制；Web不拼最终JSON。Interface/Workers保中性原值不编辑不输出，无新API/backend/renderer/应用路径；PM已独立正常production亲验五组全值Save、同DB/key新Controller新浏览器十一实际控件回读/Compile及原失败纠正；全表只读/仅Draft保存边界保持。完整WARP/其他字段/网络效果仍后继。

[#1905 已有Freedom/Blackhole表单](../pm/PM16/workers/outbound-direct-form.md#pm-独立验收与交付)已接同源consumer：C29-F04当前texts.outbounds → C29-F06明确已有目标、Freedom四scalar/fragment/noises typed成员及Blackhole显式response.type → 原editGroup/typed Save → 同库GET/CompileFrozen → 原outboundCarriers/BuildNodeIR/C13-F05/F11 → C17-F03原Freedom/Blackhole renderer。对象列表presence、精确数值、稳定行及原全表单失效复用现机制；final_rules继续原JSON来源，Web不拼最终配置、持久或自动应用。PM独立正常embedded SPA/生产SQLite全字段Save、同DB/key新Controller新浏览器22实际控件回读/Compile及原Blackhole失败纠正通过。原Blackhole显式none/http错误边界保持，Freedom原builder无完整Core业务校验；本能力只证明表单/持久/原编译消费，其他协议/stream/Profile/创建删除复制/网络效果仍后继，永久owner不变。

[#1896 中心服务端ShortID追加](../pm/PM06/workers/reality-shortid-form.md#pm-独立验收与交付)沿同一配置路径：BuildController注入既有无输入GenerateRealityShortID，router附属bodyless POST/no-store Result→ApiClient→当前REALITY表单的ShortIDs编辑→原Submit/local→Save→同库CompileFrozen/IR/renderer。只显式追加一个服务端值，保有效原列表、客户端ShortID与其他编辑；现共享guard隔离失败/取消/迟到结果。PM独立正常嵌入SPA/新SQLite生成、原Save、同DB新进程新页面重开/Compile通过，生成/取消/Submit零写、Save仅Draft、Compile纯读；没有隐式应用。provider/renderer/Push未改，应用证明复用#1889，永久ownership不变。

[#1892 中心REALITY配对生成](../pm/PM06/workers/reality-keypair-form.md#pm-独立验收与交付)已接新附属bodyless POST：BuildController仅注入无输入的真实security X25519函数，BuildRouter注册HTTP/no-store Result；既有ApiClient→当前REALITY表单只更新PrivateKey/PublicKey编辑。原Submit/local→Save→同库CompileFrozen/IR/renderer→原显式Push仍唯一配置路径，生成不保存或应用，PublicKey只存储而不输出为服务端wire。PM独立正常embedded SPA/SQLite真实生成、原Save/同库新进程新页面重开/Compile及原网页一条显式Push/官方Core对应公钥新连接和不匹配公钥拒绝通过，生成/local/Save/Compile零隐式应用；新增失败取消与迟到隔离已定向验证，旧#1889零HTTP仅为历史边界，永久ownership不变。

[#1865 Hysteria2 入站 masquerade](../pm/PM06/workers/hysteria-inbound-masquerade.md#pm-独立验收与交付)沿同一生成路径：原 `InboundConfig.Transport.Hysteria.Masquerade` 保存八字段 typed pointer/presence → 同库 GET/CompileFrozen → BuildNodeIR/C12-F10 深拷贝 → 完整 C14-F08/C17-F02 → 原显式 Push 的同次 Frozen/revision/Bundle → 官方 Core。未配置保持原两字段与404，timeout0只在输出变60；非nil出站masquerade明确错误。入站认证独立沿原 PM04 GlobalClient/Binding→settings.clients/validator，入站 renderer 不输出 transport auth。共享 typed Auth 的出站 consumer 取本题 #1920，不改变原 #1865 身份与历史证明。PM独立正常嵌入SPA/SQLite证明原JSON Save/失败保输入/同库新页面重开/Compile零隐式SSH与HTTP3 string/file/proxy/default的实际Push变化，合法身份隧道保持、错误身份拒绝。file目标目录、proxy实际上游、TLS及本地探针精确Freedom规则为披露的预备输入；system-manager只隔离宿主命令；本provider不含表单，后继1867消费见下文，完整出站、TLS/Profile或文件分发仍后继。

完整 XHTTP 入站字段在 [#1859](../pm/PM06/workers/xhttp-inbound-fields.md)沿同一条路径接入：原 `InboundConfig.Transport.XHTTP` 保存 typed 可选字段及 integer/range scalar，同级 `XMUX` 保持唯一来源；Save/GET/CompileFrozen→BuildNodeIR→VLESS typed carrier→完整 RenderXHTTPSettings→CompileInbounds 合成原 XMUX，不再只重组 mode。入站和共享 renderer 保 authored 字段，官方客户端专用值仅声明存储/输出边界，不在入站伪称服务器消费；不按 side/mode 静默删值或回写 Core 默认。原显式 Push 冻结同次产物并创建新 revision，保存/编译仍与应用分开。PM 已独立验证正常嵌入 SPA/同库重开/原 Push 与官方 Core 实际连接、现代 placement/padding 的正负控；保存零隐式 SSH，整体成功才推进 applied。精确证明及 system-manager 隔离前提取任务，不扩完整出站 XHTTP/Relay、DownloadSettings 或新 Web 表单。

PM04 的显式身份创建/按 ID 读取/四字段身份更新/全局删除与完整 Binding assign 已由同库 Controller 装配及 `/clients` 消费；Binding 只经自身 repository 保存节点/入站关联与明确 Enabled，不调用 Draft patch，不隐式创建 B 策略。网页重读中心状态，用户进入原 Xray 工作区显式重新编译；保存、编译和实际 Push 各自独立。

本题同一 transactor/clientRepository 构造 ClientUpdater 注入 Services，router 注册原子四字段 PATCH。更新与全部 Binding 范围读取共用现 WithTx/GetTx/UpdateTx/ListBindingsByClientTx；保存不改稳定 ID/stat/created_at、Binding/A/B 或 applied，不发 SSH/Push。原 Compiler 仍读取真实持久身份；精确接线与证据见 [PM04 #1833](../pm/PM04/workers/client-identity-update.md#pm独立验收与交付)。

全局删除复用同一 transactor/clientRepository 构造 ClientDeleter 注入 Services，router 注册 bodyless DELETE /api/v1/clients/{id}。一次 WithTx 内 ListBindingsByClientTx 核身份/完整disabled范围，DeleteTx 先清全部 Binding 再删身份，提交后才回真实 DeleteReport；standalone Delete 自用 WithTx，DeleteTx 不嵌套事务。Draft/applied、其他身份/Binding、A/B及全部历史不变，无自动SSH/F12/Task/Push。原Compiler重新读取后排除目标，用户经原显式Push后节点才采用新配置；正常嵌入SPA/SQLite失败回滚、同库重开及真实Core前可用后拒绝/其他身份保持的证据与system-manager隔离边界见 [PM04 #1835](../pm/PM04/workers/client-delete-workspace.md#pm独立验收与交付)。

指定Node解绑复用原同库clientRepository构造ClientUnassigner，附属bodyless DELETE /api/v1/clients/{id}/bindings/{node_id}只消费精确path。F06单次调F20参数化单条DELETE，SQLite自动提交成功才返回仅该Node的DeleteReport；缺失/失败不伪报已解除，无额外事务编排。C29-F08确认双方实际身份，失败保编辑，成功清该Binding展示并保全局身份与其他Node，重读仍沿原DraftView/List。Draft/version/applied、策略账本/历史/raw保持，无自动SSH/F12/Task/Push；原Compiler下次读排除该Node身份，用户原显式Push才移除远端认证。两真实官方Core前后新连接、全表保全和嵌入SPA重开的证据及隔离边界见 [PM04 #1852](../pm/PM04/workers/client-unassign-workspace.md#pm独立验收与交付)。

初始Draft明确未配置，不生成业务默认。`CompilePreview`在一次短事务中通过自身GetTx和PM04 `GetTx/ListBindingsByNodeTx`冻结配置与身份，事务结束后按实际成员/协议投影并编译；直接DB查询不自动加入外包事务。缺真实Profile时保留resolver错误。

PM17读取服务依次调用F21 GetOrCreate和F08 ListNodeClients，返回Draft与独立NodeClients只读视图；缺行初始化version1，已有内容不变，F08失败保留已完成初始化，不承诺跨读取原子性。F03完整替换保存使用caller显式Version；F02局部保存从F21读值、替换提交组、Version加一后F22保存，两个repo调用无跨调用原子性/CAS。绑定不写回Document，保存不推进applied。

历史恢复使用同一生产路径：现 Xray 工作区显式 GET revisions，经 F23/F11/F25 纯读原历史并仅返回 revision_id/node_id/draft_version/created_at；明确选版及确认 POST draft/restore 进入 F09 附属 HTTP，service 先 F24 核目标，再把 Frozen.Draft.Document 四组交原 F02/F22 保存为当前版本加一的新 Draft。身份/凭据/Binding、策略账本、原历史及 applied 保持，恢复不编译、不创建 revision/Task、不发 SSH/Apply。后续原显式 Push 冻结恢复 Document 与当下身份/Binding，创建新的 revision；缺入站/raw 管理认证冲突/Profile 错误沿原编译失败，不自动修复。附属 HTTP 调 DecodeJSON/WriteResult，domain service 只依赖原历史读取与 PatchDraft；没有第二条生成或直接重跑旧 Frozen 路径。合同与正常 SPA/Controller/Node/Core 证明见 [PM17 恢复任务](../pm/PM17/workers/revision-restore.md#pm独立验收与交付)。

PM00使用同一已迁移DB/transactor及真实Draft/Client repositories，经Services将GET、PATCH、validate与compile接入BuildRouter。GET返回DraftView，PATCH返回真实持久Draft，compile返回完整产物/RawMessage JSON/Trace；编译成功或失败均不保存Draft。PM16的Xray工作区已消费这些接口，编辑中心typed Document的四组并显式保存、重读、校验/编译预览；保留原字段大小写、raw patch三态和数值，不在Web拼最终Xray配置。校验/预览只读后端保存内容，不保存浏览器未提交编辑，不Push或推进applied。具体合同和证据见[PM17](../pm/PM17/README.md)、[PM16](../pm/PM16/workers/draft-workspace-ui.md)、[PM00](../pm/PM00/README.md)与[API目录](../catalog/API_COMMANDS.md)。正常Push/Node Apply/整体回包确认及网页显式Push已交；丢回执有限确认见下述 #1823 链；同源Agent配置传写、完整表单及其他UI缺口只在[STATUS](STATUS.md)维护。

[#1903 SOCKS5/HTTP五字段表单](../pm/PM16/workers/outbound-proxy-form.md#pm-独立验收与交付)沿唯一保存生成路径：C29-F04 当前 texts.outbounds → C29-F06 OutboundProxyEditor → 原 editGroup → 原 Save/typed OutboundConfig.Socks或HTTP → 同库 GET/CompileFrozen → outboundCarriers/BuildNodeIR → C13-F09/F10 → C17-F03 原 renderer → backend final JSON。Web 只把所选臂五字段的 lossless 明确差异回同一 local，不调用 Go builder/renderer或拼最终 JSON；原新全部表单含 no-op 共用失效。PM 独立正常 embedded SPA/14 migrations/新 SQLite 两协议五控件 Save、同 DB/key 新 Controller/浏览器页面十实际输入回读/Compile及认证失败修正通过，全表纯读/Save 仅 Draft 保持。local token/presence 与原 typed 保存零值/unknown剔除/空认证省略分开；预备输入和 normal polling/key/sentinel 环境限制取任务。没有第二来源、新 API/backend/schema 或隐式 Push，不计实际上游认证转发；完整其他出站/Profile仍后继。

[#1900 FinalMask/QUIC表单](../pm/PM16/workers/inbound-finalmask-form.md#pm-独立验收与交付)消费同源路径：C29-F04 当前 texts.inbounds → C29-F07 InboundFinalMaskEditor → 原 editGroup → Save/typed InboundConfig.FinalMask → CompileFrozen/BuildNodeIR → 两 P0 carrier → C17-F02/原 C16-F06 → backend final JSON。TCP/UDP type+opaque JSON 有序列表、QUIC14 与 typed ports.range/interval 保原字段/presence/精确整数，Web 不调用 renderer 或自拼 wire。正常 embedded SPA/14 migrations/新 SQLite 两 P0 全控件 Save、同 DB 同 key 新进程新页面实际控件回读/Compile及原 validator 失败修正恢复由 PM16 独立亲验；全表零写/Save 仅 Draft、原字段身份 BindingA-B/历史保持，预备输入和 normal polling/key/sentinel 限制见任务。provider/validator/API/DB/Core/Push 与永久 owner 不变，只证明 UI/持久/原编译消费，不计 mask/QUIC/UDP Hop 网络效果或旧矩阵。

[#1898 Sockopt表单](../pm/PM16/workers/inbound-sockopt-form.md)已接同源直接consumer：C29-F04当前texts.inbounds→C29-F07 InboundSockoptEditor→原editGroup→Save/typed InboundConfig.Sockopt→CompileFrozen/BuildNodeIR→两P0 carrier→CompileInbounds/原RenderSockopt→backend final JSON。完整20/HE4/custom6、bool-number/精确uint64、对象列表成员presence保真取任务；Web不调用renderer或拼最终JSON，Sockopt不进入transport子副本。原provider/API/DB/renderer/Push不改，只有原显式Push应用；PM独立正常embedded SPA/14migrations/新SQLite两P0全字段Save、同DB新进程新页面实际控件回读与Compile已通过，Save仅Draft/Compile纯读、原字段身份BindingA-B/历史保持；预备输入与normal polling/不可用key/sentinel限定零连接取任务，不复制旧平台/TLS/SSH/VM矩阵或改永久owner。

已有两P0基础表单是上述原路径的本地consumer：C29-F04将当前 `texts.inbounds/outbounds` 交C29-F05，明确选已有VLESS/Hysteria2后只写回目标tag/listen/port/default_outbound_id的明确差异到同一份texts。id/protocol和非编辑高级子树/其他入站/其他组/数值及absent/null保持；原JSON、历史/Diff保留。相关文本/pending/目标/API改变失效旧编辑，取消不写入；原Save才持久，Validate/Compile只读保存值，原显式Push新冻结并应用，不增API/第二业务源或Web最终JSON生成器。正常SPA/SQLite保存重开、实际SQL500保全和原Push真实VLESS监听/默认routeA→B见 [PM16 #1855](../pm/PM16/workers/inbound-basic-form.md#实现与独立验收证据)，完整协议转换仍后继；已有 VLESS 协议参数/组合消费者分别见 #1953/#1955 本任务链。

已有VLESS/XHTTP完整表单 [PM16 #1861](../pm/PM16/workers/xhttp-inbound-form.md#pm-独立验收与交付)也消费当前 `texts.inbounds`：C29-F05的InboundXHTTPEditor组织27字段并调用C29-F07本XMUX子集InboundXMUXFields，原唯一同级六字段明确Keep/Set/Unset，无二次来源。只写目标显式差异，保未编辑presence/数值token/范围string、其他入站和其他三组；基础、JSON、历史/恢复/Diff保持。表单没有HTTP或最终配置生成；原Save/SQLite/同库重开/Compile与网页显式Push不改。PM独立新生产验证真实SQL500保local、保存零隐式SSH/Apply/原身份策略历史applied保持，Push整体成功后新官方Core连接可用、旧参数/错session拒绝，padding/NoSSE实际生效。预备身份/Binding/A-B与隔离system-manager命令明示；客户端专属字段及XMUX在入站只保存/输出，其他完整protocol/transport/security、出站XHTTP/Relay/downloadSettings/Profile仍缺。

[PM16 #1863](../pm/PM16/workers/ws-grpc-inbound-form.md#pm-独立验收与交付)的InboundTransportEditor是C29-F05同源consumer：C29-F04当前 `texts.inbounds` → 明确已有VLESS/WS或gRPC → 原字段控件/uint32或signed int32输入 → lossless仅目标明确WS5/GRPC8差异 → 原editGroup。原Save/SQLite/CompileFrozen/BuildNodeIR/RenderWebSocketSettings或RenderGRPCSettings/Compiler/网页显式Push仍为唯一保存与应用链，无新HTTP或最终JSON生成器。原renderer仅在输出归零非正gRPC timeout/负window，Draft保存原值；其他字段/presence/数字token/组与原基础/XHTTP/XMUX/history/restore/Diff保持。PM独立新生产SPA/SQLite实际SQL500保local、同库重开/Compile及原Push→两transport官方Core新旧连接通过，保存/编译零隐式SSH/Apply。客户端专属字段入站仅存储/输出；其他协议、传输、安全、出站/Profile仍后继。预备身份/Binding/A-B与隔离system-manager边界见任务。

[PM16 #1889](../pm/PM16/workers/inbound-reality-form.md#pm-独立验收与交付)已接同一生成路径的已有VLESS/REALITY九字段表单。C29-F04当前texts.inbounds → C29-F05明确目标/Keep-Set-Unset/逐行string[]/隐藏私钥 → 原editGroup/Save/typed Draft → CompileFrozen/BuildNodeIR/VLESS/CompileInbounds → 原RenderRealitySettings(inbound) → 原显式Push同次Frozen/revision/Bundle。前四服务端成员由原renderer使用，后五仅存储；不扩后端/side-filter、不建第二配置源或Web最终JSON生成器。PM独立正常SPA/SQLite全九值保存、实际WAL500保输入恢复、同库重开Compile及一条真实原网页Push/官方Core新ShortID与原身份可用、旧ShortID/错UUID拒绝；保存编译零隐式SSH/Apply，原local/pending失效、全部现表单与PM04身份/Binding/A-B保持。中心配对与单项ShortID生成分别由#1892/#1896接入；扩字段/出站/Profile仍后继，原#1889 prepared目标/密钥/身份与system-manager隔离取原任务。

[PM16 #1880](../pm/PM16/workers/inbound-tls-form.md)的TLS表单也是同源consumer：C29-F04当前 `texts.inbounds` → C29-F05已有VLESS/Hysteria2 TLS16/证书6 → 原editGroup局部差异 → Save/同SQLite重开 → CompileFrozen/BuildNodeIR/ValidateSecurity/RenderTLSSettings → 原显式Push同次Frozen/revision/Bundle。Web不拼最终JSON、不持有第二配置源或调新API；身份及Kind只读，逐行字符串/uint64/证书条目保未编辑presence/token。原入站side-filter保留六出站专属字段的存储边界，AllowInsecure=true仍原typed编译失败，false不输出旧wire。只有显式Push才改变运行TLS，目标已有证书路径不由表单签发/分发；原全部表单/JSON/history/restore/Diff与PM04身份/策略保持。PM独立正常嵌入SPA/SQLite由两P0新表单保存/实际文件锁500保全/解除锁恢复/同库重开Compile及AllowInsecure真失败修正通过，原网页Push后官方Core证书A-B/TLS1.2-1.3与身份/版本正负控通过，保存编译零隐式SSH/Apply。预备Node/CA/身份与宿主管理命令隔离取任务，不扩REALITY/出站/Profile/ACME。

[PM16 #1867](../pm/PM16/workers/hysteria-inbound-form.md#pm-独立验收与交付)的InboundHysteriaEditor同属C29-F05：C29-F04当前 `texts.inbounds` → 明确已有Hysteria2/Hysteria → 原XHTTPField控件组织timeout/masquerade八字段（仅Content增加多行）→ lossless明确局部差异 → 原editGroup。对象Keep/Use/Unset与成员Keep/Set/Unset保absent/null/{}、其他字段/数字token/组，实际Version只读；Type与折叠不清值/seed，普通输入只检表示，原provider负责业务。原Save/SQLite/CompileFrozen/BuildNodeIR/C12-F10/C14-F08/C17-F02/Compiler/显式网页Push为唯一生成与应用链，认证独立沿原PM04/Binding→settings.clients/validator，无新API/backend/第二配置源。PM独立新生产SPA/SQLite新表单全字段、真实SQL500保local、同库重开/Compile与一条原Push→HTTP3新status/header/body及原合法/错误身份新连接通过，保存零隐式SSH/Apply。原基础/XHTTP/XMUX/WS/gRPC/JSON/history/restore/Diff保持；预备Node/TLS/身份/精确探针规则与宿主管理命令隔离见任务，file/proxy非激活字段只存储输出，不重跑旧mode矩阵。其他协议/安全/出站/Profile/文件分发仍后继。

已保存输入对中心确认应用版本的 Diff 复用正常 BuildController 的同 DB preview/repository：一次 `CompileFrozen` 得到 Draft/Bindings/完整Clients/Compiled 和该 Draft 的 LastAppliedRevision；`GetRevision` 从原不可变 NodeRevision 读历史 Frozen，绝不用当前身份重编译历史。`DiffService` 分别比较业务源投影与两份实际 Compiled.JSON，bodyless GET `/api/v1/nodes/{id}/draft/diff` 经原 Xray 工作区显式 Compare 消费；保数值文本、缺侧/null与数组顺序，来源独立显示。Diff不初始化/保存、不创建revision/Task、不推进applied或触发SSH/Push；无applied明确不可比较、历史缺失/错Node/编译失败保真实错误。中心last_applied只说明最后确认，不证明Node此刻运行。精确合同、实际调用边纠正及生产嵌入SPA验收见 [PM17 Diff](../pm/PM17/workers/draft-applied-diff.md#pm独立验收与交付)。

- Web 不直接拼 Xray JSON。
- REST DTO 由后端提供方定义并给出示例；PM16 在 `web/src/api` 或对应 feature 中维护 TypeScript 类型。初期不要求引入 OpenAPI/codegen。
- Compiler 不连接 SSH。
- Traffic 不修改 Draft。
- Traffic/Quota 维护独立策略状态并生成 `TrafficPolicyDocument`；deployment bundle 可以同时携带 Core 类型、目标 Core 配置与 Traffic Policy，但 Traffic 模块不得调用 Draft patch 接口。
- Template 更新不自动覆盖已有 Node Draft。

显式A/B入口沿Nodes/Clients → 四条REST GET/PATCH → 同库身份/策略repository → 独立SSH命令 → CLI/UDS → 同一Node owner执行。中心持久readback与远端执行没有跨端事务；保存后失败保HTTP200、sync_error及各Node的真实partial/unknown，GET不触发执行。A独立metadata `traffic.node_quota`与B资格分开；raw必须先合法，安装前effective覆盖最近成功收到A/mode/B，原Bundle保留。只有未收独立key才用合法种子，内容ID不排序。mode不清历史，仅改变之后真实增量。公开InitNode仅为可证明新建状态建立准确Node零counter/空boot；已有状态不补缺行、不增读取gate。合同和证明见[唯一任务](../pm/PM10/workers/explicit-policy-entry.md)，完整Bootstrap/reset/unknown现场确认未扩。

### 5. 适配器使用注册方式降低争用

- PM00 维护 Controller HTTP common、router 和注册接口；领域 PM 实现自己的 route group/handler。
- PM01 维护 Node IPC envelope、UDS common 和 handler registry；领域 PM 实现自己的 command handler。
- 领域代码通过小型注册函数接入，不把所有路由和 command 写进一个共享大文件。

这些是协作边界，不是僵硬权限系统。需要修改共享契约时，相关 PM 先写清影响，普通变更可直接协作；只有全局冲突时再让 Reviewer 判断。

PM 默认保持路径和状态隔离。确实不能完全拆开的共享 contract 允许 provider/consumer PM 直接沟通和共同评审，但必须指定一个落盘负责人；其他 PM 通过接口消费，避免多个 PM 同时修改同一共享文件。

`internal/contracts/bundle` 的唯一落盘负责人是 PM07，PM08 是评审方和消费者。共享输入包含 schema/version、目标 Node、本次配置标识、Core 类型/配置与所需独立策略；结果包含目标 Node、本次配置标识、实际运行配置标识、阶段与真实应用/恢复结果。公共边界不使用 `XrayJSON` 或目标 Slot。PM07 负责中心编排与中心已应用记录，PM08 负责节点检查、唯一运行配置应用及节点实际状态；仅节点运行与限制确认成功后中心才推进已应用状态。后续 contract 变更由 PM07 落盘，PM08 提供兼容性评审；已有实现需按此修订，不能因当前代码仍含 Slot 就反推产品要求。

PM17/PM04 分别保存中心 Draft 与 Client，Push 由 PM07 固定本次内容，经 PM05/PM06 编译、PM03 传输给 PM08。配置检查前不提前提交新策略；运行失败保留真实阶段及恢复结果；回包未知时经 PM09 读取同一节点的实际配置标识核对。各入口复用同一 Apply 成功条件，不另建证书、Relay 或恢复专用的部署真相。

PM10 同时拥有节点 A 计量/执行与中心 B 账本/资格判断，PM09 负责主动拉取和快照传输/展示，不能由展示聚合器替代记账。最小数据链为 node/user 身份、累计贡献与采集信息 → 中心持久化已入账进度 → 用户资格 → 节点持久化并执行 → 每节点实际结果。PM04 提供用户身份与绑定，PM01 提供命令注册，PM08 提供 Core 执行，PM16 显示已保存、已应用及未同步状态。A/B reset 保留历史/raw baseline，B 重置后的离线迟报按中心收到时间计入新周期；不把传输重试变成重复入账。

Client B网页读链由BuildController复用同DB的ClientRepository/ContributionRepository注入ClientTrafficReader；GET clients/{id}/traffic先核真实身份，再读原单SQL账本，经common envelope给Clients独立读侧。全局cycle/history与全部节点已入账lifetime/原来源时间保持，读侧不按当前Binding裁剪或重新聚合snapshot，不触发采集/F12/Push/reset。原repository/入账链不变；持久同步执行provider仍缺，页面明确无法由账本读取确认。完整合同与证据见[PM10 #1827](../pm/PM10/workers/client-traffic-read.md)。

显式Client B reset由同库Client/Contribution repository、TaskCreator/store/registry与唯一Dispatcher装配。bodyless POST只接受已存在Client，202返回queued安全Task；本进程一次性admission允许执行，持久payload不重建破坏性输入。事务只清cycle两列，提交后原F12读取当前B/policy/全部Binding并进入既有Node连续owner，沿当前A/最近B执行。旧queued/running只分类unknown、不重放；退出排空后再关SSH，caller关DB。Clients手动读取本次Task与显式账本刷新分开；中心提交不等于每Node执行，失败/unknown保各自事实，无持久成功cache。Node A reset由#1831接通，自动周期仍缺，最小真实链和边界见 [PM10 #1829](../pm/PM10/workers/client-b-reset.md#pm独立验收与交付)。

Node A按需读取由同库身份/共享SSH→原snapshot/parser→成功traffic投影组成，原六字段加read_at，持久行时间不代表采集完整/新鲜。显式reset经bodyless HTTP202/本进程Task admission→同SSH/CLI/UDS→原连续owner；准确Node cycle与manual epoch在既有WithStateTx中一起提交，随后reconcile(false)按当前A/最近B/本地到期实际施限。历史/raw/其他scope/B保持，跨端失败保commit null/false/true和安全执行收据，旧Task只分类不重放。正常Nodes嵌入SPA将Task手动读取与显式用量刷新分开；无新schema、周期框架或polling，readonly Snapshot/readiness/F11保持。合同及实际Core/浏览器证明见 [PM10 #1831](../pm/PM10/workers/node-a-traffic.md#pm独立验收与交付)。

Bootstrap、普通 Push、Core 重启、证书重载和状态恢复均须重施加已知限制后才能报告业务就绪；节点离线只执行本地 A 与最近用户资格，不自行推算其他节点消费。

生产Agent由RunAgent持有唯一连续运行owner，现Apply与traffic周期全部串行经过该入口；同库计量→当前策略评估→真实F05。原完整immutable Bundle与Meta NodeID、当前三maps/成员、实际Core binding和canonical API严格配对，旧行/PID/文件/用户集只作一致性检查，不证明完整revision。新Agent或失效窗口只有亲历当前限制下的真实受控重建才可持有新F05收据；收据仅在连续窗口内存续，独立Apply每请求Previous=nil。partial使窗口失效，有有效输入时最多一次恢复，失败停止该未知窗口自动mutation；缺源仍可snapshot/独立Apply。退出先排空owner和handlers再关DB。Node以本地Xray adapter配对源码，不导入Controller/compiler；F12资格请求已由#1809接入同owner；显式Client B reset只在中心清周期，再经F12进入此owner；Node A reset已由#1831进入此owner；未来cert等mutation同样须经过此owner，当前不虚报它们已交。详见[#1805合同与证明](../pm/PM10/workers/node-traffic-autonomy.md)。

#1823 运行确认由同 owner 串行只读处理，只承认本人整体成功 Apply 的有效连续窗口；正常无错周期/A/B 可延续，重启、失效或恢复窗口不补原 Push。以当前 effective 策略、已提交准确 counter 和 now 纯 F01 比对已执行 plan，再核真实 Core/boot/文件/API/handler/用户及结束 now/boot；读取不采集、执行或安排恢复。PM09 经 snapshot 独立 typed 扩展、CLI/SSH/parser 提供安全事实，PM07 仅在本次 observeUnknown 完整匹配私有 plan 时调用原 applied writer 并返回 nil。原回包、真实失败/partial 和五段观察保持独立；无持久或跨调用成功 cache。合同与验收进度见 [唯一任务](../pm/PM09/workers/runtime-confirmation.md)。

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
