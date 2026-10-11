# 网页 Node 添加、SSH 信任确认与管理 Bootstrap（#1817）

当前转接：本文件保留 #1817 完整合同与原安装/信任证明；[#2001 Node 元数据 editor](../../PM16/workers/node-edit.md#pm-独立验收与交付)和 [#2003 同 ID 认证失效](credential-invalidation.md#pm-独立验收与交付)已经独立交付。现 [PM16 #2005 完整合同与独立验收](../../PM16/workers/credential-edit.md#pm-独立验收与交付)已接通已有安全凭据 name/type 与可选 username/secret 原 PATCH、真实安全列表/新 Controller-browser 控件回读及关联管理前提；PM不同新literal/freshDB-key正常生产链、真保存失败恢复、全15非空表/schema及两种原显式新认证消费已亲验通过。原创建/显式 SSH/确认/Bootstrap/Task 入口保持。#2005 新显式 SSHTest 主动 Close 仅证明持久新认证消费，不重跑或替代 #2003 缓存/late-generation 证明；本文件以下旧作用域和证据不扩大为新亲验。

## 冻结及执行关系

冻结 v1，2026-10-03；基线 `e9ca20103e674147741fa311792ea1e2f02e1679`，本轮 fetch 后 origin/main 同值。唯一任务 [#1817](https://github.com/wcyws/xui/issues/1817)，tracking [#38](https://github.com/wcyws/xui/issues/38)，相关 #269/#5；唯一实现分支 `codex/pm02-node-onboarding`，一个产品 PR。

Integrating PM `PM02-1817`，thread `01a10164-a96d-7722-b6c5-fcec733a51a5`，上级 `SUPERVISOR` / `01a10120-265e-7e12-bd66-58c397dc38af`；assigned `/work/xui/.worktrees/pm02-node-onboarding-1817`。
唯一 Worker `WORKER-PM02-1817`，直属 PM02-1817；assigned `/work/xui/.worktrees/worker-pm02-node-onboarding-1817`，detached 于本合同提交。初始 Astra/medium、never/full：同库信任迁移/CAS、pool并发及Web真实链需要跨域判断；普通方法自主，小步验证提交。正式启动的 thread/turn/materialization 在 Issue 和原消息箱记录，不预写已启动。

从 [docs/README](../../../README.md) 唯一链完整读 USER_REQUIREMENTS/DELIVERY，以本文件为 Worker route；动作按 GITHUB/CODEX_ROLE_WORKFLOW。通信仅 `/work/xui/tools/role-mailbox/role-mailbox`，唯一箱 `/work/xui/.local/role-mailbox/state.sqlite3`。Worker 首次核实际环境/权限/cwd/HEAD 后 status；反证/出路径先沿 Worker→PM→Supervisor给具体路径、原因、影响，不自行扩范围或删除业务。角色框架只引用 [DELIVERY](../../../core/DELIVERY.md)。Worker不管理Zcode。

本题已获用户及Supervisor正式冻结；Reviewer JSON里的proposal_only是当时角色身份，不是未授权。2026-10-03短暂停派已由 `sup1817-resume-minimal-manual-02`解除，仅恢复此一个能力；本轮手动交接，不自动继任、不改mailbox。

实现前完整读取本合同及源码直接链、PRODUCT的Node修改/SSH信任/Controller/Task/Core/Agent/Bootstrap边界、ARCHITECTURE总体框架/依赖方向及同库组合。适用current：PM02 README、PM03 README/pool/Close、PM16 README/WEB/Nodes、PM00 README同库装配。原 [#1813完整任务](../../PM03/workers/bootstrap-managed-node.md)和 [#1815纠偏](../../PM03/workers/bootstrap-cli-mode.md)只复用公开输入/安装归属/终态/权限/发行和未改证据，不重做旧矩阵。

Worker负责以下代码/测试和受影响技术合同、catalog、PM00/03/16 current及ARCHITECTURE；PM独占本任务正文、PM02 README、STATUS与tracking/PR。Worker证据交自己的.local及消息箱，由PM整合，避免同文件并写。唯一正式Worker返回固定提交后，PM独立读diff与生产链，亲验正常嵌入SPA→同库→真实SSH/systemd→exact Task，然后合并并完成Worker生命周期。准备/Ready/merge均不等于整个能力delivered。无获准产品债。

本轮安装目标由PM在自身assigned树 `.local/pm02-1817/`新建隔离Debian12/13 amd64实例；Worker只做本地隔离SSH/SQLite、构建与必要组件验证，不操作宿主/用户Node、公共发行或旧保全实例。旧镜像只读复制成新inode可用；所有新资源由PM收尾，local证据保留待Supervisor移动。密钥、凭据、fixture/DB不输出。

## 2. 唯一结果与结束边界

在已有 `/nodes` 页加入一个简单管理区域：

`创建/选择可识别凭据 → 持久创建 Node/选择已有 Node → 用户显式 fresh SSH test → 首次自动记录，或展示旧/新信任并显式确认 → 再次显式 SSH test → 用户明确 node_release/Core type/version/API → Bootstrap POST → 手动 GET 本次接受的 exact Task ID`

原 #1817 的成功结束是**本次 Node 管理基础安装完成**；不是业务配置、业务 revision、流量策略执行或所有节点 ready。已有 Node 表及独立 A 编辑入口保留，该原证明只含凭据选择/创建和 Node 添加/管理。当前已有 Node 编辑由 [#2001](../../PM16/workers/node-edit.md#pm-独立验收与交付)、新 Node 克隆由 [#1995](../../PM15/workers/node-clone.md)、凭据编辑由 [#2005](../../PM16/workers/credential-edit.md#pm-独立验收与交付)、同 ID 认证失效由 [#2003](credential-invalidation.md#pm-独立验收与交付)分别交付；无引用凭据单删已按 [#2007 合同与独立验收](../../PM16/workers/credential-delete.md#pm-独立验收与交付)接通原删除 provider，PM16本人正常SPA/SQLite/真引用与SQL失败恢复及同key新Controller/browser亲验通过。完整 Node detail/删除与凭据完整 CRUD 不从 #1817 的安装证明推定。

凭据/Node先真实持久创建；后续SSH或安装失败保留已创建记录。管理动作只使用实际保存Node的metadata，创建表单的新输入不能冒充该Node已保存的地址，也不隐式PATCH；失败保输入与真实错误，修正/后续动作仍须明确触发。

“接管”沿1813已有安装归属规则：未知既有安装/业务配置继续拒覆盖，不能以新入口授权替换远端业务。Bootstrap 的原 root 身份要求、节点自下载、官方 Core、同源 Agent 配置、冲突和 unknown 条件保持；不新增 sudo/全环境检测。

## 3. 已有生产链与最小 HTTP 冻结

现 [NodesPage](../../../../web/src/pages/NodesPage.tsx) 已消费真实 list、独立 A、凭据创建/选择/编辑/无引用单删、Node 创建/编辑/克隆、显式 SSH/确认/Bootstrap 与手动 exact Task。[BuildController](../../../../internal/controller/app/controller.go) 以同一 DB/transactor/Node repo/Auth/HostKeyProvider/SSH manager 装配原管理链及凭据 CRUD，原安全 CredentialView 已包含 id，首次记录与变化确认已按下方合同分开。本节保存 #1817 的精确 wire 和已交信任机制，不沿用当时的缺口或路由数量作当前前提，也不重新实现 Bootstrap。#2007 仅接 C29-F02→原 C02-F75→C04-F03→真实 SQLite RESTRICT：bodyless exact-ID 单删/同 ID 报告，引用私有码经原 common 实际为 HTTP500 INTERNAL_ERROR/generic message；不改 Go/common、自动解绑/删 Node/级联或新增 pool 失效。

| 动作 | 精确输入 | 输出/必要变更 |
|---|---|---|
| 凭据选择 | `GET /api/v1/credentials`，无 body | 现 [CredentialView](../../../../internal/controller/credentials/view.go) 恰为安全 `id/name/type/updated_at`，列表按 name/type/id 可识别；#1817 已补齐 id，秘密不回读 |
| 凭据创建 | `POST /api/v1/credentials`，原 `name/type/username/secret`；type为password或private_key，**secret为原UTF-8字符串，不是base64** | 原200 common data四字段；服务真实加密落同DB。不回传 username/secret/ciphertext/created_at；输入只在表单/显式请求内存，不入Task/storage/log |
| Node创建 | `POST /api/v1/nodes`，**原 `alias/host/port/credential`** | 原200 data仍是 `ID/Alias/Host/SSHPort/CredentialID/CreatedAt/UpdatedAt`；前端按该原wire消费再重读七字段snake_case列表，不造新别名 |
| 已有PATCH | 原 `alias/host/ssh_port/credential_id` | 原缺失/null/未知字段规则和成功DTO保持；host/port在repo同事务改既有信任待确认标记。#2001 已接四字段 editor，原 #1817 不据此扩称全 Node CRUD |
| 显式SSH测试 | `POST /api/v1/nodes/{id}/test-ssh`，无body | 成功六字段 `dns/connect/auth/command/uname/os_release`不改；每次fresh握手，原true/uname/os-release保留；信任变化新增安全409，其余四阶段503/error保持 |
| 明确信任 | **新增** `POST /api/v1/nodes/{id}/ssh-host-key/confirm` | 下述四字段输入、鲜活观察与原子确认；只保存信任，绝不自动执行SSH test/Bootstrap |
| Bootstrap | 原 `POST /api/v1/nodes/{id}/bootstrap`，`node_release`与 `core:{type,version,api_address}`；既有retry_of合同保留 | 原202 queued九字段Task。首版可明确选择固定v0.1.3/xray/26.7.28；API必须用户显式填写，不给默认API/latest/URL/checksum/arch。首版不必加入retry UI |
| 读Task | 原 `GET /api/v1/tasks/{id}` | 原九字段 `id/kind/node_id/payload/status/phase/progress/created_at/updated_at`；只手动getTaskRecord，不引入rich Task/logs/phases/polling |

Node Create 与 PATCH 字段不同、Create/凭据成功为200，均由本轮实际 handler 确认；不得为表单便利改现DTO/decoder。

记录 key/endpoint 改变，或旧行 endpoint 未知/待确认时，test-ssh在认证/命令前拒绝，返回原common形状的409：

```text
ok=false, request_id,
error={code:"CONFLICT", message:安全短文,
 details:{type:"ssh_trust_confirmation_required",node_id,
  trusted:{endpoint:string|null,algorithm,fingerprint,version:string,confirmed:boolean},
  observed:{endpoint,algorithm,fingerprint}}}
```

新confirm body精确四个必填、非null字符串：`expected_version/endpoint/algorithm/fingerprint`，回传用户刚看到的challenge。version是opaque正十进制字符串，不用JS Number转换；path是唯一NodeID。无force/accept_all、原key bytes、任意地址覆盖或secret。缺失/null/类型错/未知字段/尾值400，缺Node404，失配/CAS过期409零写入，依赖/DB失败沿common失败，无重试。

成功200 common data为 `{node_id,trusted:{endpoint,algorithm,fingerprint,version,confirmed:true}}`。确认框必须显示旧地址（legacy明确“旧地址未记录”）、旧/新指纹、实际新地址及算法；取消不改信任，确认成功只显示“信任已保存，请再次测试 SSH”。`confirmed`只是key信任，不表示auth、安装或业务成功。

现 [common mapper/writer](../../../../internal/controller/httpapi/common/response.go) 不会把DomainError.Context自动变成details。用Node域adapter识别typed trust error并安全序列化这一409，复用common request_id/header/code形状；不扩通用mapper/Task协议，不泄露原wrapped cause。现Dialer和tester cause可unwrap，足以复用，无须重写Dialer。

## 4. 同源信任、旧数据、并发与旧连接

唯一信任仍为同DB `node_ssh_host_keys`，PM02 provider/repo拥有。[provider](../../../../internal/controller/nodes/host_key_provider.go)与 [SaveHostKey](../../../../internal/controller/store/nodes/host_key.go)已按#1817实现下述同源endpoint/key确认；#2003复用这份trust，不因认证材料变化更新信任或另建来源。

最小技术冻结：

1. **前向迁移**：当前最大2013，本目标候选2014/add_node_ssh_trust_endpoint，PM已于2026-10-03 fetch核最大2013，使用2014。追加 `endpoint nullable`、`confirmed`、`trust_version`三项即可。旧2005身份/SQL保持，旧行保全部key/fingerprint/first_seen_at，初值NULL/false/1；不删旧行，不从nodes当前地址或旧验收日志回填已确认。真正无trust行才可首次自动记录当前逻辑endpoint/key。
2. **普通Verify**：endpoint是持久Node `Host/SSHPort` 的net.JoinHostPort，与Dialer所用一致；不建DNS/IP第二信任源。repo在一次短事务核当前Node/endpoint，再首次插入或同key/同endpoint/confirmed只读成功；已有行变化/legacy待确认返回typed challenge，不把它当first-seen，不自动更新key。并发首次插入也必须重新比较同源行，第二个不同key不能覆盖第一个。
3. **Node地址变更**：[Repository.Update](../../../../internal/controller/store/nodes/update.go)在其现事务读取真实旧host/port；实际变更与已有trust的confirmed=false/version递增一起提交，保旧key/endpoint。地址改走再改回仍需确认；alias或仅credential_id变化不改变key信任。原NodeUpdater的保存后CloseConnection及close失败warning不回滚保持。
4. **显式确认**：PM02 service只注入PM03窄观察/closer接口，避免PM02反向import PM03循环。PM03观察复用现Dialer/解析/Node/Auth源，fresh连接在实际key callback取得候选后停止，不认证/不执行命令/不写信任，不建token/pending缓存或第二pool。先比对用户所见候选；网络在事务外，随后同repo短事务核当前Node endpoint和expected trust_version，CAS写入候选key/endpoint/confirmed=true/version+1，保first_seen_at。confirm只更新已有trust行，无行不能由confirm造首次信任。其他确认、Node更新或本次观察已不同导致不接受；用户再显式test取得新challenge，普通数据库失败也不接受、不自动重试。
5. **pool借用/发布**：#1817已在原 [GetConnection](../../../../internal/controller/sshtransport/manager.go)实现cache项关联实际endpoint/credential_id/trust_version及握手key；借用/发布核同repo的Node+trust snapshot，pending/变化不能取旧连接。invalidate即使无cache也递增逐Node内存generation；先evict再close，late dial/loser关掉，关闭后不publish，connect_count仍仅计新纳入pool的authenticated connection。#2003仅以来源/接线调用这份Close/generation，不修改manager；保留原NodeRepo.Get/ResolveAuth/Dial，不加keepalive/singleflight/健康平台。
6. **显式测试与确认失效**：test先invalidate一次再原Run链fresh握手；确认提交后共用CloseConnection阻断旧连接/late dial。close失败不回池，不回滚已经保存的信任。正常其他Run继续复用经当前状态授权的连接；缓存不承担持续探测远端换key，显式test负责当前握手。变更前已借出的远端命令可能失败/unknown，不能撤销已发生动作或自动重放。

关键影响：所有既有trust行都缺endpoint，升级后这批Node需要一次UI确认，不能静默恢复为首次信任。共享SSH消费者（Bootstrap/Push/polling/A-B同步）同样遵守该gate，不能为了旧操作继续而开旁路；其领域错误/partial/unknown保持原合同，不把新Node409硬塞进Task协议。同ID认证保存后的来源/NodeRepo.List精确映射/C00-F08绑定与进程解除由独立 [#2003任务](credential-invalidation.md#唯一结果与行为合同)负责；复用本段原generation/Close与trust边界，1817显式test/旧矩阵不证明该缓存失效链。

## 5. Reference：真实源码与采用边界

| 固定来源 | 现场源码事实 | 本目标采用/排除 |
|---|---|---|
| [1Panel host form](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/views/terminal/host/operate/index.vue)、[API](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/api/modules/terminal.ts)，实际checkout HEAD e7ef357… | 地址/端口/用户/密码或key表单、显式test，输入改变清旧测试；保存/测试API分开 | 采用明确输入/测试动作和旧结果清除。XUI现test需持久Node，故先持久创建再test；不照搬全主机CRUD/passphrase/sudo |
| 同commit [1Panel SSH](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/core/utils/ssh/ssh.go) | HostKeyCallback使用InsecureIgnoreHostKey | **排除信任绕过**；不能把其SSH实现当XUI确认方案 |
| OpenSSH V_9_9_P2，commit d76b267…，[sshconnect.c](https://github.com/openssh/openssh-portable/blob/d76b2675116617394cd355a3437b4963a562b64d/sshconnect.c#L1126) | 区分HOST_NEW/HOST_CHANGED；新记录和变更信任是不同处理，strict模式下变化拒绝，需要修正已知信任 | 采用“当前地址+key，与已记录信任比较”的机制。XUI首信任自动记录/变化UI确认由已决PRODUCT决定，不照搬命令行手工known_hosts、unsafe off或DNS/IP扩展 |
| 实际x/crypto v0.54.0，commit cdce021…，[knownhosts](https://github.com/golang/crypto/blob/cdce021fa6c7d9c7eb2743bfbe551f0a98fd5d62/ssh/knownhosts/knownhosts.go#L303) | 区分未知与不匹配key，按配置hostname/port查信任；安装module字节与固定官方源码相同 | 采用未知/不匹配区分及逻辑endpoint；继续Node repo同一来源，不加另一份known_hosts注册表 |

这解决普通技术接缝，不产生新的产品待裁决。固定commit/文件hash/有限源码摘录在本目录 [reference](/work/xui/.local/supervisor-node-onboarding-20261003/reference)；没有只凭README或搜索摘要下结论。

## 6. 跨域授权、catalog 与改变/删除边界

本题已授权一个PM02 single writer，在同一目标/PR内修改 [reviewer-scope.json](/work/xui/.local/supervisor-node-onboarding-20261003/reviewer-scope.json) 的逐文件existing/new/永久owner/用途。PM02负责凭据/Node/trust/repo/迁移/Node adapter；PM03只补原pool失效与同源fresh观察；PM16只补现SPA/ApiClient/必要交互验证；PM00只补同DB装配/confirm注册/迁移期望。条件路径只可调整被接口/projection影响的既有测试或必要样式，不借此实现历史未决业务。

共享catalog/STATUS/ARCHITECTURE必须由**同一integrating PM**在产品PR内获精确临时写权；不转移永久owner，不另设全局文档PR/审批层。STATUS只改能力/余项事实，ARCHITECTURE只改同源信任/借用事实；协调与保全段不动，PRODUCT/规则当前裁决不复制、不改。

[catalog-delta.json](/work/xui/.local/supervisor-node-onboarding-20261003/catalog-delta.json) 已给17行48个精确before/after字段、FUNCTION_CONTRACTS对应镜像、7条新增边及双方：C29-F02→C02-F71/F72/F09/F13/F15/F56，C03-F06→C05-F03。已有C29-F02→C02-F01/F08、C03-F06→C05-F04保留；确认薄adapter/uncached观察用具名actor和API_COMMANDS精确入口导航，不伪造GetConnection边/新Function ID。无ID数量/ownership/module map变化。

| 既有路径 | 本次改变、作用及影响 | 删除权限 |
|---|---|---|
| CredentialView三字段投影 | 补既定安全id，使创建/选择能引用真实凭据；旧三字段保持，所有Mask消费者同投影 | 不删凭据/codec/CRUD流程 |
| 普通host-key自动替换 | 改为变化拒绝；**替换能力保留，迁至用户候选绑定的显式确认**，防止未确认改变被接受 | 已决产品授权确认语义；本包不要求删除替换能力/旧信任数据 |
| Node Update/旧trust数据 | 地址变化原子待确认；旧行一次UI确认后才恢复SSH，可能使共享操作暂时失败/partial | 不删旧row/key或历史迁移，不把清表当修复 |
| cache直接命中/late publish | 增当前同源状态核验和generation失效；仍复用合格连接、保close失败和loser/shutdown | 不删除pool/Run流程，不重写运输体系 |
| 已有Node表/A入口与rich/mock/unavailable | 新管理区域接真实REST；既有A保留，新方法honest unavailable；rich Task旧类型不用于新链 | 不删旧mock/rich/fallback，也不借此补全它们 |
| Bootstrap/CLI/版本/已有安装兼容 | 原1813/1815合同完整复用；未改部分沿前序证据；管理完成不授权覆盖业务 | 不删best-effort版本/旧init/alias等fallback；任何另提业务/fallback删除须列作用、原因、影响，经Supervisor取得用户授权后才能做 |

本推荐无删除前提，无待用户重裁的信任语义。若实施选择超出上表的删除方案，该动作尚未获授权；不是本次可以默认执行的事项。

## 7. 最小生产证明与交付责任

在同一目标中先证最不确定的public接缝，再闭合网页，不先独立交实验/前提PR：

1. 公共HTTP→真实迁移SQLite/加密凭据→真实SSH：首次自动记录；旧2005 key迁移保留且endpoint未知必须确认；实际key/地址变化和过期确认不自动覆盖。至少一个实际Node变更/并发确认交错证明CAS零误写，一个late-dial/旧cache行为证明原manager失效；不镜像私有helper/调用次数，不做全矩阵。
2. 用既有 `web/build-production.sh` 构建正常Controller**嵌入SPA**，本轮浏览器显式创建凭据与Node（不能预埋这些输入代替网页创建），同一DB关闭重开可读。浏览器实际test、变化/legacy确认与再次test，明确填写版本/API，实际Bootstrap，再手动GET这次接受的Task，显示managed/failed/unknown边界。准备项仅Controller必要密钥、真实SSH访问及获授权的干净隔离目标；密钥/fixture/DB不输出。
3. 新链必须有本轮真实正常入口动作与同DB/SSH证据，component HTTP fixture不是生产证明。保输入/code/request_id及unknown显示仅做必要交互验证；原unknown分类未改可复用1813证据，不为展示未知而再故意中断安装/制造DB假记录。真实安全失败可用既有安装拒覆盖等已支持路径，不引入环境检测平台。
4. 复用1813真实Debian12 amd64/systemd及1815新CLI0755、三二进制0755/两配置0600/managed与原Push证明的**未改部分**。v0.1.3源码H=`618a49fb915d917a04466f7c380045154acd5490`，公共metadata R=`6cddcf42c74fa64a3ae4d9ce4bc6100a621cbeb3`各自固定；[发行元数据](/work/xui/.local/supervisor-node-onboarding-20261003/release-reuse-metadata.json)本轮已查。源PRIVATE/发行PUBLIC，不重发release、不改旧资产，不再搭双架构实验；新浏览器链的真实安装目标由PM/上级明确分配，Reviewer未操作既有保全资源。
5. 新PM按DELIVERY完成固定head独立验收、同产品PR文档/catalog闭环、合并及Issue/Worker/branch/worktree生命周期收口；本Role只交判断。共享root永不回收，STATUS指定资源继续保全。

Zcode：provided fresh公开队列空；本链凭据/信任/安装入口是主线依赖且有状态风险，无适合独立拆出的sidecar，不填队列、不等待Zcode。


## 8. 逐文件允许范围与分工（70）

清单是上限；条件路径仅实际接口/投影/样式需要时修改。永久owner不变。

| 路径 | 状态 | 永久owner | 用途/条件 |
|---|---|---|---|
| `internal/controller/credentials/view.go` | existing | PM02 | CredentialView增加既定安全id；不修改凭据存储/codec或CRUD语义；required |
| `internal/controller/credentials/view_test.go` | existing | PM02 | CredentialView增加既定安全id；不修改凭据存储/codec或CRUD语义；required |
| `internal/controller/credentials/create_test.go` | existing | PM02 | 仅补四字段projection断言或构造；不扩CRUD覆盖；only if existing projection expectations require it |
| `internal/controller/credentials/list_test.go` | existing | PM02 | 仅补四字段projection断言或构造；不扩CRUD覆盖；only if existing projection expectations require it |
| `internal/controller/credentials/get_test.go` | existing | PM02 | 仅补四字段projection断言或构造；不扩CRUD覆盖；only if existing projection expectations require it |
| `internal/controller/credentials/update_test.go` | existing | PM02 | 仅补四字段projection断言或构造；不扩CRUD覆盖；only if existing projection expectations require it |
| `internal/controller/httpapi/credentials/handler_test.go` | existing | PM02 | 仅补四字段projection断言或构造；不扩CRUD覆盖；only if existing projection expectations require it |
| `internal/controller/nodes/host_key_provider.go` | existing | PM02 | 同源首次信任/变化拒绝/安全challenge和trust snapshot；变更写入仅显式确认；required |
| `internal/controller/nodes/host_key_provider_test.go` | existing | PM02 | 同源首次信任/变化拒绝/安全challenge和trust snapshot；变更写入仅显式确认；required |
| `internal/controller/store/nodes/host_key.go` | existing | PM02 | 同源首次信任/变化拒绝/安全challenge和trust snapshot；变更写入仅显式确认；required |
| `internal/controller/store/nodes/host_key_test.go` | existing | PM02 | 同源首次信任/变化拒绝/安全challenge和trust snapshot；变更写入仅显式确认；required |
| `internal/controller/store/nodes/update.go` | existing | PM02 | 同一Node Update事务比较实际host/port并标记既有trust待确认，保留旧key与endpoint；required |
| `internal/controller/store/nodes/update_test.go` | existing | PM02 | 同一Node Update事务比较实际host/port并标记既有trust待确认，保留旧key与endpoint；required |
| `migrations/controller/nodes/migrations.go` | existing | PM02 | 前向追加2014候选迁移；旧2005不改，旧key保留且endpoint未知/未确认；required |
| `migrations/controller/nodes/migrations_test.go` | existing | PM02 | 前向追加2014候选迁移；旧2005不改，旧key保留且endpoint未知/未确认；required |
| `internal/controller/nodes/test_ssh.go` | existing | PM02 | 显式SSH测试先使旧pool/in-flight失效，保留true/uname/os-release及安全cause；不做环境全检测；required |
| `internal/controller/nodes/test_ssh_test.go` | existing | PM02 | 显式SSH测试先使旧pool/in-flight失效，保留true/uname/os-release及安全cause；不做环境全检测；required |
| `internal/controller/nodes/test_ssh_integration_test.go` | existing | PM02 | 显式SSH测试先使旧pool/in-flight失效，保留true/uname/os-release及安全cause；不做环境全检测；required |
| `internal/controller/nodes/host_key_confirmation.go` | new | PM02 | 一次鲜活同源key观察、用户候选比对、短事务CAS确认、提交后pool失效；仅注入PM03窄接口，无循环import；required |
| `internal/controller/httpapi/nodes/handler.go` | existing | PM02 | test-ssh识别typed trust error并返回安全409；既有Create/PATCH decode与success DTO不改；required |
| `internal/controller/httpapi/nodes/handler_test.go` | existing | PM02 | test-ssh识别typed trust error并返回安全409；既有Create/PATCH decode与success DTO不改；required |
| `internal/controller/httpapi/nodes/handler_integration_test.go` | existing | PM02 | test-ssh识别typed trust error并返回安全409；既有Create/PATCH decode与success DTO不改；required |
| `internal/controller/httpapi/nodes/host_key.go` | new | PM02 | 新confirm四字段输入与safe DTO/409 envelope；复用common request_id，不改通用mapper；required |
| `internal/controller/httpapi/nodes/host_key_integration_test.go` | new | PM02 | public HTTP→同SQLite/真实SSH的first/legacy/变化/过期确认链最小行为证明；required |
| `internal/controller/sshtransport/manager.go` | existing | PM03 | 同源snapshot约束cache借用与发布，逐Node generation阻断late dial，保留loser/shutdown/close失败语义；required |
| `internal/controller/sshtransport/manager_test.go` | existing | PM03 | 同源snapshot约束cache借用与发布，逐Node generation阻断late dial，保留loser/shutdown/close失败语义；required |
| `internal/controller/sshtransport/host_key.go` | new | PM03 | ConnectionManager的uncached host-key observation，复用现Dialer并在key callback捕获后停止，不认证/不执行命令/不写信任；required |
| `internal/controller/sshtransport/run_test.go` | existing | PM03 | 只调整共享host-key测试fixture接口/当前trust契约；不改Run/Upload/Download业务，不重造历史矩阵；only if shared fixture changes require compilation or contract adjustment |
| `internal/controller/sshtransport/run_stream_test.go` | existing | PM03 | 只调整共享host-key测试fixture接口/当前trust契约；不改Run/Upload/Download业务，不重造历史矩阵；only if shared fixture changes require compilation or contract adjustment |
| `internal/controller/sshtransport/upload_test.go` | existing | PM03 | 只调整共享host-key测试fixture接口/当前trust契约；不改Run/Upload/Download业务，不重造历史矩阵；only if shared fixture changes require compilation or contract adjustment |
| `internal/controller/sshtransport/download_test.go` | existing | PM03 | 只调整共享host-key测试fixture接口/当前trust契约；不改Run/Upload/Download业务，不重造历史矩阵；only if shared fixture changes require compilation or contract adjustment |
| `internal/controller/app/controller.go` | existing | PM00 | 同DB/Node repo/HostKeyProvider/唯一SSH manager注入confirm observer/closer；SSH tester fresh准备装配；required |
| `internal/controller/app/controller_test.go` | existing | PM00 | 同DB/Node repo/HostKeyProvider/唯一SSH manager注入confirm observer/closer；SSH tester fresh准备装配；required |
| `internal/controller/app/migrations_test.go` | existing | PM00 | 只更新前向2014迁移组合的实际期望；composition本身已调用Nodes Definitions；required |
| `internal/controller/httpapi/router.go` | existing | PM00 | 新增唯一confirm注册及服务注入，27→28 routes；API/SPA和原Task/Dispatcher边界不改；required |
| `internal/controller/httpapi/router_test.go` | existing | PM00 | 新增唯一confirm注册及服务注入，27→28 routes；API/SPA和原Task/Dispatcher边界不改；required |
| `web/src/pages/NodesPage.tsx` | existing | PM16 | 已有NodesPage保留list/A入口；新增创建与选定Node管理入口，真实列表手动刷新；required |
| `web/src/hooks/useApiData.ts` | existing | PM16 | 已有NodesPage保留list/A入口；新增创建与选定Node管理入口，真实列表手动刷新；required |
| `web/src/features/nodes/NodeOnboarding.tsx` | new | PM16 | 最短凭据选择/创建、Node持久创建、显式SSH、精确Bootstrap和accepted Task手动读取；保留目标关联与迟到响应边界；required |
| `web/src/features/nodes/SSHTrustConfirmation.tsx` | new | PM16 | 真实typed409的旧/新endpoint、algorithm、fingerprint及显式确认；确认后仍需用户再次测试；required |
| `web/src/api/ApiClient.ts` | existing | PM16 | 精确已有HTTP wire及新confirm DTO/typed错误；TaskRecord九字段保持，生产same-origin REST；required |
| `web/src/api/types.ts` | existing | PM16 | 精确已有HTTP wire及新confirm DTO/typed错误；TaskRecord九字段保持，生产same-origin REST；required |
| `web/src/api/index.ts` | existing | PM16 | 精确已有HTTP wire及新confirm DTO/typed错误；TaskRecord九字段保持，生产same-origin REST；required |
| `web/src/api/restApiClient.ts` | existing | PM16 | 精确已有HTTP wire及新confirm DTO/typed错误；TaskRecord九字段保持，生产same-origin REST；required |
| `web/src/api/unavailableApiClient.ts` | existing | PM16 | ApiClient新增方法编译闭合；非生产provider返回honest unavailable，不增mock onboarding/自动Task；required |
| `web/src/api/mockApiClient.ts` | existing | PM16 | ApiClient新增方法编译闭合；非生产provider返回honest unavailable，不增mock onboarding/自动Task；required |
| `web/src/styles.css` | existing | PM16 | 只补现样式下新增表单/确认区，保持UI简单；only if existing classes cannot render the added controls adequately |
| `web/tests/restApiClient.contract.test.mjs` | existing | PM16 | wire/confirm/manual exact Task动作与目标切换的必要行为验证，不镜像helper；required |
| `web/tests/NodesPage.component.test.mjs` | new | PM16 | 组件公共交互：真实ApiClient输入/结果、确认不自动后续、手动Task读取和旧结果清除；required |
| `docs/pm/PM02/README.md` | existing | PM02 | 唯一integrating目标current入口/既有contract影响原位同步；不追加多套权威；required |
| `docs/pm/PM02/workers/c05-f02-host-key-provider.md` | existing | PM02 | 唯一integrating目标current入口/既有contract影响原位同步；不追加多套权威；required |
| `docs/pm/PM02/workers/c04-f05-mask-credential-87.md` | existing | PM02 | 唯一integrating目标current入口/既有contract影响原位同步；不追加多套权威；required |
| `docs/pm/PM02/workers/c02-f13-handle-test-node-ssh.md` | existing | PM02 | 唯一integrating目标current入口/既有contract影响原位同步；不追加多套权威；required |
| `docs/pm/PM02/workers/c03-f06-test-node-ssh.md` | existing | PM02 | 唯一integrating目标current入口/既有contract影响原位同步；不追加多套权威；required |
| `docs/pm/PM02/workers/C03-F02.md` | existing | PM02 | 唯一integrating目标current入口/既有contract影响原位同步；不追加多套权威；required |
| `docs/pm/PM02/workers/c01-f08-node-repo-update-617.md` | existing | PM02 | 唯一integrating目标current入口/既有contract影响原位同步；不追加多套权威；required |
| `docs/pm/PM02/workers/node-onboarding.md` | new | PM02 | 唯一新目标冻结合同/最小证据/生命周期终包；引用1813/1815而不复制旧验收；required |
| `docs/pm/PM03/README.md` | existing | PM03 | 只更新trust/pool同源与确认/失效接缝；原Bootstrap、CLI、发行和永久owner不变；required |
| `docs/pm/PM03/workers/C05-F02-CONNECTION-POOL.md` | existing | PM03 | 只更新trust/pool同源与确认/失效接缝；原Bootstrap、CLI、发行和永久owner不变；required |
| `docs/pm/PM03/workers/C05-F03-CLOSE-CONNECTION-270.md` | existing | PM03 | 只更新trust/pool同源与确认/失效接缝；原Bootstrap、CLI、发行和永久owner不变；required |
| `docs/pm/PM16/README.md` | existing | PM16 | current网页Node管理入口及剩余范围；保留独立A/Draft/Push和诚实Task边界；required |
| `docs/pm/PM16/WEB.md` | existing | PM16 | current网页Node管理入口及剩余范围；保留独立A/Draft/Push和诚实Task边界；required |
| `docs/pm/PM16/workers/c29-f02-nodes-page.md` | existing | PM16 | current网页Node管理入口及剩余范围；保留独立A/Draft/Push和诚实Task边界；required |
| `docs/pm/PM00/README.md` | existing | PM00 | 仅同DB/confirm装配和2014前向迁移事实，引用唯一新任务；required |
| `docs/catalog/active_function_ownership.csv` | existing | catalog shared; Supervisor-authorized single integrating writer | 逐行合同、双端caller/callee、七条新增edges及HTTP入口同文同步；不转移ownership/增假ID；required |
| `docs/catalog/FUNCTION_CONTRACTS.md` | existing | catalog shared; Supervisor-authorized single integrating writer | 逐行合同、双端caller/callee、七条新增edges及HTTP入口同文同步；不转移ownership/增假ID；required |
| `docs/catalog/active_call_edges.csv` | existing | catalog shared; Supervisor-authorized single integrating writer | 逐行合同、双端caller/callee、七条新增edges及HTTP入口同文同步；不转移ownership/增假ID；required |
| `docs/catalog/API_COMMANDS.md` | existing | catalog shared; Supervisor-authorized single integrating writer | 逐行合同、双端caller/callee、七条新增edges及HTTP入口同文同步；不转移ownership/增假ID；required |
| `docs/core/STATUS.md` | existing | Supervisor facts; Supervisor-authorized single integrating writer | 只同步新网页链/信任来源的实际能力与剩余事实；不改规则/裁决/协调与保全；required |
| `docs/core/ARCHITECTURE.md` | existing | Supervisor facts; Supervisor-authorized single integrating writer | 只同步新网页链/信任来源的实际能力与剩余事实；不改规则/裁决/协调与保全；required |

## 9. Catalog精确字段与闭合

以冻结 [catalog-delta.json](/work/xui/.local/supervisor-node-onboarding-20261003/catalog-delta.json)的before/after及镜像为准；17行48字段内可按实际实现收敛措辞，不改产品语义、owner、ID/name/points、module map或未授权字段。

| Function | 允许字段 |
|---|---|
| C00-F03 | state_contract, active_worker_task |
| C00-F04 | input, output, state_contract, active_worker_task |
| C02-F01 | input, state_contract, active_worker_task |
| C01-F08 | state_contract, active_worker_task |
| C03-F02 | state_contract, active_worker_task |
| C03-F06 | responsibility, state_contract, calls, active_worker_task |
| C02-F13 | input, output, state_contract, active_worker_task, called_by_or_actor |
| C04-F05 | output, state_contract, debug_event, active_worker_task |
| C05-F01 | state_contract, called_by_or_actor, active_worker_task |
| C05-F02 | state_contract, active_worker_task |
| C05-F03 | state_contract, debug_event, called_by_or_actor, active_worker_task |
| C29-F02 | input, output, responsibility, state_contract, debug_event, paths, calls, active_worker_task |
| C02-F71 | called_by_or_actor |
| C02-F72 | called_by_or_actor |
| C02-F09 | called_by_or_actor |
| C02-F15 | called_by_or_actor |
| C02-F56 | called_by_or_actor |

新增七条edge，CSV原11字段、双方calls/called_by_or_actor及FUNCTION_CONTRACTS同ID镜像同文：

- C29-F02 → C02-F71
- C29-F02 → C02-F72
- C29-F02 → C02-F09
- C29-F02 → C02-F13
- C29-F02 → C02-F15
- C29-F02 → C02-F56
- C03-F06 → C05-F03

确认adapter/uncached观察仅用具名actor和API导航，不捏造Function或GetConnection边。旧edge保留。API_COMMANDS按delta的confirm路由和完整wire章节同步；历史route阶段计数按当前事实收敛。

冲突键：credentials:public-view, nodes:ssh-trust-row-and-migration, nodes:endpoint-update, ssh:pool-generation-and-borrow, http:nodes-confirm-route, web:NodesPage-and-ApiClient, app:same-db-ssh-composition, catalog:node-onboarding-closure。

## 10. 当前进展与证据入口

原 #1817 下述正常嵌入 SPA/真实 SSH/隔离 VM 安装及信任证明仍按原版本复用。后续 #2001/#1995/#2003/#2005 的保存、认证失效和安全控件证明各取自己的任务；[#2007](../../PM16/workers/credential-delete.md)负责无引用凭据单删、真实引用/SQL失败恢复及三个安全 selector 刷新，保管理 test/challenge/安装输入、原 Task/Node 关联和独立 A/history。其正常 SPA/HTTP/SQLite 与同 DB-key 新 Controller/browser 证明已由 Worker 完整随交并通过 PM16 不同新输入亲验：25结果/16完整快照/15非空表schema，真实引用500/AFTER DELETE abort零partial及原确认恢复、两个幸存ID/三个safe控件和八组focused/TS/normalbuild通过。typed信任candidate/旧endpoint-version及独立状态由真实组件断言保全，只证交互；不补新 SSH/Core 或重跑本节旧安装矩阵，完整结果取 [PM16](../../PM16/README.md)。

实现固定头 `6acd07b49f9d8d620f1963599d68fa8a1f22d21b` 已由PM独立读实际diff/生产调用链并验收。Worker四个连续提交、62个实现/技术文档路径；加PM合同/current/STATUS后65/70路径。17行48字段、7条新边及双方/Markdown镜像精确审计通过，未扩路径。

PM独立 `go test -count=1 ./internal/controller/httpapi/nodes ./internal/controller/sshtransport ./migrations/controller/nodes`、NodesPage公共交互测试与正常 `web/build-production.sh` 通过；Worker相关包/race、REST contract、保留A组件和go build证据同包保留。真实公共HTTP/SQLite/SSH覆盖first/legacy/key/endpoint/过期确认、实际CAS交错及late-dial/旧cache；未知终态展示由组件证明，未改unknown执行语义复用1813/1815。

PM新建自有Debian12 amd64/systemd隔离VM，正常嵌入SPA浏览器从空库创建凭据与Node，经首次SSH、同库关闭重开、实际换key后409/取消/确认/再测、显式v0.1.3/xray26.7.28/API Bootstrap，手动读取本次Task `b28e1b07b4887f92c788c6f033137465` 得到 `succeeded/completed`。实际H/R与冻结值一致；随后独立接受的重复安装Task真实安全失败在网页显示。未预埋Node/凭据，未创建业务Draft/A/B或Push，未改旧发行/保全实例。

PM证据根 `.local/pm02-1817/`：`browser/proof.json`、`browser/terminal.json`、`browser/proof.log`及截图，`fixed-tests.log`、`web-component.log`、`production-build.log`、`scope-audit.json`、启动规则blob `{startup,runtime}.json`。私有fixture/DB/key不输出。最终合并、Worker验收/自然归档及自有资源停止回执只追加原Issue终包；PM证据/assigned树待Supervisor移动回收，不另开文档PR。
