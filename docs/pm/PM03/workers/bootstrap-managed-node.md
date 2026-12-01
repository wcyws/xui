# Bootstrap 可信固定发行与真实节点管理闭环（#1813）

## 冻结版本与正式执行关系

当前版本 v2（发行来源裁决见下），初始v1冻结于2026-10-03，代码基线 `3dfabd257559fc5de79a5612b84345bf4213a262`。
唯一任务 [#1813](https://github.com/wcyws/xui/issues/1813)，[tracking #269](https://github.com/wcyws/xui/issues/269)，唯一产品分支 `codex/pm03-bootstrap-managed-1813`；不另开产品或文档 PR。
Integrating PM `PM03-1813`，thread `01a100ae-4e18-70e3-9403-830eecf1a3d9`，直接上级 `SUPERVISOR` / thread `01a1002e-a60e-7982-acbf-20be740cdef8`。
PM assigned `/work/xui/.worktrees/pm03-bootstrap-managed-1813`，初始及当前 `gpt-6-astra/medium`、never/full。
唯一 Worker 标识 `WORKER-PM03-1813`，直接上级 PM03-1813；assigned `/work/xui/.worktrees/worker-pm03-bootstrap-managed-1813`，detached于本冻结合同提交。
Worker 初始 `gpt-6-astra/medium`、never/full：发行信任、安装归属/部分状态、Core/Agent及共享Task生命周期需要跨域实现判断。实际 thread/turn 与启动回执在任务 Issue/tracking及消息箱保存，不预写已经启动。

通信只用 `/work/xui/tools/role-mailbox/role-mailbox` 与共享 `/work/xui/.local/role-mailbox/state.sqlite3`，按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。启动先从 [docs/README](../../../README.md)唯一链完整读取 USER_REQUIREMENTS/DELIVERY，再以本文件作为 Worker route。职责、模型及生命周期只引 [DELIVERY](../../../core/DELIVERY.md)。

本文件冻结可验收行为及允许范围，普通实现方法由 Worker 按当前源码选最短路径。下文来源报告中的“建议”不要求按其函数拆分或增加框架；公开输入、可信来源、真实成功、原兼容、重试和未知边界是必须满足的合同。无获准产品债；不能实现或有关键业务/架构反证时经 Worker→PM→Supervisor处理，不以计划代替实现。

### v2 发行来源裁决（sup1813-public-artifacts-01）

2026-10-03 用户经原Supervisor明确授权：源码仓库`wcyws/xui`继续PRIVATE；由原PM创建并使用专用PUBLIC `wcyws/xui-releases`，只公开最小发行说明、必要发行元数据及四二进制/manifest.json/SHA256SUMS。不得推送私有源码树/Git历史、fixture、凭据或内部验收材料。本节替代下文v1关于固定产品仓库和tag必须指向源码H的假设；其他公开请求、安装、counter、重试、Task/systemd/Push合同不变。唯一产品仍PR1814，唯一原Worker未accepted同Session返修；有效既有systemd证据无需重跑全矩阵。

精确最小关联冻结如下：

- builder在私有clean实现commit **H**构建四资产，manifest继续含version/source_commit=H/四资产名和SHA256。
- PM-only publish脚本仅向公共`xui-releases`通过Contents API新增`releases/<tag>.json`，内容为该manifest原字节；返回的公共metadata commit为 **R**。不传私有Git对象/树，不做源码mirror。
- 公共精确tag指向R，Release六资产仍先draft、核API size/digest后才公开显式prerelease。R和H是不同身份，不声称匿名可读私有H。不覆写metadata文件、tag或asset；失败中间状态保留，新修复使用新版本。
- Controller固定信任根改为`wcyws/xui-releases`维护者发行权限与HTTPS API：解析精确公开release/tag→R，按R读取`releases/<tag>.json`，与已核API digest/size的manifest字节完全匹配；source_commit必须是合法40位H并作为声明来源冻结，四资产名/version/digest仍逐项配对。Plan同时保源码H、metadata R及release/tag/asset IDs/URLs/digests，不误把R当H；私有Task payload可记录R，不改公共Task九字段。
- 不新增签名平台、通用配置/下载服务、token或公开URL/checksum/arch输入；用户仍只传精确node_release和原Core/API。官方Xray来源保持。
- PM初始化公共仓库仅最小README；脚本创建本版本metadata R、tag、Release。原私有v0.1.0 draft及v0.1.1 prerelease与tags/assets不改，不能计公开证明。公共首个候选使用新版本，建议v0.1.2；固定H完整构建后匿名API+真实Node下载/HTTP Task终态及后续显式Push，通过后同资产转正式并合并原PR。

本次修正限原68路径内resolver/publish及必要测试/任务/API/ARCHITECTURE/current事实；公共仓库另仅上述授权文件与资产。PM负责执行公共仓库初始化/正式发布，Worker只实现/构建。该裁决已消除PRIVATE来源选择阻塞，仍不等于能力交付。

### 适用 canonical 与直接依赖

完整适用 [PRODUCT](../../../core/PRODUCT.md)的产品定义、Controller运行、P0、中心保存/节点应用、两层流量/清零、Core扩展、Agent配置、Task、节点自下载与不可违反边界；[ARCHITECTURE](../../../core/ARCHITECTURE.md)总体框架、共享内核、唯一Compiler路径、适配器、连续owner与依赖方向。
PM03 README当前合同；PM00 README当前领域合同/Task；PM01 README当前领域合同、Init/Agent；PM08 README当前领域合同的Core provider/生产入口/同次Bundle/失败与结果；PM07 README当前领域合同/Push入口。PM05 [BuildNodeIR](../../PM05/workers/C11-F04.md#冻结接口)、PM06 [CompileNode](../../PM06/workers/c17-f01-compile-node.md#冻结接口)只读复用。
[API_COMMANDS](../../../catalog/API_COMMANDS.md)的Task/Push、Node commands及公共wire；[catalog导航](../../../catalog/README.md)定位本文件末尾36行和直接调用边完整合同。CSV/MD存在措辞差异时保留两者有效含义，不凭名称推导已实现。
#1811只读 [独立策略合同](../../PM10/workers/explicit-policy-entry.md)第2–4节，特别是raw/effective、同owner和新counter。既有1805/1809/1811及Push/Draft/Binding不重做、不恢复accepted Role；历史证据只按具体问题追溯。

### 执行顺序和环境分工

先实现/验证真实空业务typed编译→官方Core管理API→同源Agent health/snapshot，以及Agent `--version`立即退出；该闭合片成立后再接发行/HTTP完整编排。PM独立准备一个隔离Debian真实systemd实例并亲验最终入口，Worker只代码/构建，不执行正式tag/Release发布。PM负责最终固定H、发布、匿名下载实验、产品merge/Issue/Worker验收和精确资源收口。
宿主PID1=supervisord；PM首次namespace探测被拒，当前尚无真实systemd运行证据。允许必要普通工具和单个隔离Debian实例；不操作宿主业务服务，不建双架构VM平台。两架构编译/选asset与单架构真实运行分开报告。所有fixture key/DB仅本地。

## 2. 初始输入与唯一来源：采用现 Compiler 的空业务 typed 输入

建议新 REST 请求（`node_release` 的值示意，只有确已正式发布的精确 tag 才可成功）：

```json
{
  "node_release": "v0.1.0",
  "core": {"type":"xray", "version":"26.7.28", "api_address":"127.0.0.1:10085"}
}
```

三个 Core 字段与 node_release 全部必需且非 null；拒 unknown/重复/尾值/类型错；path id 是唯一目标。API 必须显式 loopback host:port，10085只是例子。客户端不传架构、下载 URL、checksum、JSON、Agent路径、业务 revision、A/B、Draft 或身份对象。不从 runtime、持久旧行、环境变量、latest 或端口探测猜输入。P0只支持xray和当前Compiler支持的26.7.28，其他版本或Core明确unsupported。Node必须已存在；SSH凭据和host-key沿现PM02/PM03链取得，凭据不入Task payload。

C07-F01的私有冻结 plan：NodeID；精确Node release tag/解析commit/release ID及两架构xnode/Agent asset ID、URL、SHA256；Core type/version、两架构官方asset/digest；显式API；同次Compiled.JSON及其SHA256；由同次Core/API生成的canonical Agent JSON；生产固定路径。冻结后本Task不重选版本/重编译，也不在执行中重新读取可变release元数据改变目标。

[#2184 DD私有消费](../../PM14/workers/dd-reinstall.md)使用 `BuildReinstallPlan` 接受现已支持的26.7.28/26.9.9及精确公开Node发行，不接受public `retry_of`。该版公共 `BuildBootstrapPlan` 的 Xray 输入限 26.7.28；当前资格见固定版本目录。DD先用完整原包核CLI/Agent/Core、canonical AgentConfig及固定依赖，纯 `install.RenderXrayUnit` 复用原模板/转义/绝对路径校验比较unit，预检不调用Bind写盘或systemd。`ExecutePlan` 在caller新鲜准入后内联执行同一下载/安装/验证体，由原DD Task保存事实，不创建等待单Dispatcher的子Task；持久payload不构成执行许可。本次 `bootstrap-managed` 仅对已拥有且实际生成的Agent/Xray两unit保证原0644合同；不改共享installer/global umask、旧init/fallback、已有安装或恢复 `ValidateTarget`。

最短生成链由PM03持有caller，PM05/06现provider不改算法：

```text
path NodeID + 显式 Core/version/API
 → BuildNodeIR(NodeBuildInput{Draft: ir.NodeDraft{NodeID: id},
                            Profiles:nil, Inbounds:nil, Outbounds:nil})
 → CompileNode({Node: 上步真实结果, CoreType:"xray", TargetVersion:"26.7.28",
                APIAddress: 本次显式地址, ClientStatIdentities:nil,
                RawPatchPresent:false})
 → 唯一管理JSON；与同一plan的canonical Agent core.type/api_address配对
```

这是Bootstrap私有空业务模型，不是创建或保存一个用户Draft。现 `node.go` 明确支持无inbound的ResolveReferences路径；normalizer空集合不造业务；`CompileNode`无业务时仍装配`CompileLocalAPI`、API首条routing和`CompilePolicyStats`。`outbounds:[]`、只有`xui-api` loopback管理inbound、StatsService/HandlerService，没有VLESS/HY2用户、业务监听端口、默认出口或A/B。无需另写一个Node JSON compiler，也不用把Node导入Controller。**这是一项源码支持的可行方案，尚未由Reviewer执行官方Core运行证明。** PM先做第8节的最小公共接缝证明，不先堆整条实现。

原 `CompileLocalAPI`/Compiler是Xray语义唯一provider，PM03只构造typed输入和传递产物。PM01拥有canonical writer，PM08拥有配置检查/安装/服务启动。Node接收Core-neutral的type/version/config bytes及显式API；只有Xray adapter解释其语义。Agent writer仅写原五字段schema，traffic_interval=现reader的5s、DB/socket=现canonical路径；不新加reader来源/端口默认。writer不要让install导入整个agent包：当前agent→xray→install会成环；用小型typed序列化和必需字段验证，并以原reader互操作测试验证schema，不复制一个runtime。

首次只建立管理基础，不调用deploy.apply/F01/F05，不保存TrafficPolicy/RunningConfig/confirmed Bundle，不写中心applied。不造空策略以开启自治；缺完整source时1805 owner继续unavailable，snapshot/健康/独立策略保存及后续显式Push可用。后续业务仍用现网页Draft/Client/Binding/A/B和显式Push；用户Draft已有另一API时由显式配置纠正，不自动覆盖任一方，不把Bootstrap请求变成Draft修改入口。

### sing-box 普通初始化配对

原节点页列出 1.14.4／Node v0.1.7-pm07.13、1.14.5／Node v0.1.7-pm07.16、1.14.6／Node bootstrap-v0.1.7-pm07.20 及各自可信发行可用性。1.14.6 公开组件只供显式匹配的冷初始化，旧中心 Xray/DD 的原发行语法拒绝该 tag。管理员显式选择配对和回环 API 后提交原初始化 Task。计划采用共享版本目录的本机架构官方归档，xnode 核精确发布、资产摘要与所选版本实际安装路径。安装归属核 .4、.5、.6 的既有安装路径；完成状态需同一受管进程、配置、fresh health/snapshot 和目标 Node 的回执。旧 .4 仅从原 Task 的明确失败、原组件、冻结 Plan ID 和相同归属进入重试。1.14.3 继续用于显式安装及文件核验。 [#2307](../../PM07/workers/sing-box-cold-bootstrap-2307.md) · [1.14.6 固定包实测](../../PM07/workers/sing-box-2271.md#固定-31-的-sing-box-1146-冷初始化)

## 3. 可信资产与正式发行次序

事实：`tools/release/xnode/build-artifacts.sh`目前仅构建CLI两架构并写SHA256SUMS；无Agent资产、Agent版本分支、Release发布脚本或仓库workflow。`AgentInstaller.Install`以`--version`执行Agent而`cmd/xnode-agent/main.go`目前直接启动服务，这是本目标必须修的真实接缝。保留leaf best-effort version兼容；Bootstrap另行要求自己验证的发布产物确切version，不能删除旧fallback。

选择：扩现build脚本，同一version/固定source commit构建四个CGO_ENABLED=0的linux资产：`xnode-<tag>-linux-amd64/arm64`、`xnode-agent-<tag>-linux-amd64/arm64`，SHA256SUMS覆盖四者；生成只含version/source commit/各asset名称与sha256的发行manifest。Agent新增无配置依赖且立即退出的version分支，与CLI一样ldflags注入。二者版本检查只能发生在digest通过后。

增加一个小型 `tools/release/xnode/publish.sh`，在exact clean source commit上调用现build，再以GitHub CLI发布完整资产/manifest/SHA256SUMS；版本tag精确指向该commit，不自动latest、不覆写既有tag或资产。不是用户手工逐个上传、另建发行平台或自动更新服务。发行权限是项目repo Contents write及tag/release发布权，**由Supervisor在本目标授权给integrating PM03**；Worker只交脚本/产物/验证，PM独立确认exact commit后执行一次。Reviewer当前没有执行发行授权也不会发布。本次只读核得现有GitHub身份对仓库push/admin=true，且allow_merge_commit=true；这是当前可用机制，不代替Supervisor给新PM的任务授权。

为避免“必须先发行才能终验、必须先终验才能合并”的循环，固定顺序为：

1. 同一产品PR先完成代码/必要文档及公共接缝、编译和隔离安装证据，PM独立固定候选commit H。
2. PM使用该PR的publish脚本，把tag固定到H，自动上传全部四资产和manifest，先创建draft检查完整性，再公开为明确预发行。它必须是真实可匿名下载的项目Release；draft URL或本地目录不计。
3. PM用显式该tag进行真实HTTP Task→Node下载/校验/安装/健康验收。显式tag允许预发行，但不接受draft；Task绝不自动挑预发行/latest。修代码则用新的版本和commit重新发行，不能改旧tag/替换旧资产假装同一证明。
4. 验收通过后将同一tag/同一资产的release正式发布状态确认（如移除prerelease标志），同PR补证据并合并；H必须为合并可追溯的源码提交，若最后仅文档变化说明产品树相同。最终PR采用保留H可追溯性的合并方式，不把tag悄悄移动到merge SHA。能力交付包含公开最终发行、真实下载证明、PR/Issue及Role/资源收口；PR Ready或仅build都不算完成。

可信选择不接受任意URL+旁边checksum。PM03 resolver只接受固定产品仓库`wcyws/xui`的精确Release tag，经HTTPS GitHub API解析tag到commit（不拿可写`target_commitish:"main"`当commit）、核官方发行manifest的source commit/精确资产名称/size和API `digest`一致后冻结。信任根是指定项目仓库维护者的发行权限和HTTPS API，不是文件自称可信；这不是防仓库维护者被攻陷的签名平台。不能降级为缺digest照常执行。GitHub API真实提供asset ID/digest/download URL，见[官方asset API](https://docs.github.com/en/rest/releases/assets?apiVersion=2022-11-28)；固定tag发布方式见[官方gh release create](https://cli.github.com/manual/gh_release_create)。

Xray不自己编译；采用官方 `XTLS/Xray-core v26.7.28`，本次fresh API取得：

| Node arch | 官方asset | SHA256 |
|---|---|---|
| amd64 | Xray-linux-64.zip | 8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40 |
| arm64 | Xray-linux-arm64-v8a.zip | f5698bb218ada3b4022db26fafc39601c5f53b46b19eb76c9616325985807501 |

这些是归档zip digest，不是源码commit或解压后xray digest。固定URL均为 `https://github.com/XTLS/Xray-core/releases/download/v26.7.28/<asset>`；保存在本题版本表/plan，节点先验zip才解压，然后核binary版本；不凭同目录下载的dgst文件自建信任。官方[发布](https://github.com/XTLS/Xray-core/releases/tag/v26.7.28)与本地`reviewer/xray-release.json`是来源。

远端下载步骤由C07-F03通过原SSH Run下发固定脚本和冻结manifest；脚本`uname -m`自行映射x86_64/amd64、aarch64/arm64，其他架构下载前拒绝。只在本次私有staging下载，完整文件sha256匹配后才chmod/执行/安装；不curl|sh，不让Controller SFTP上传二进制。下载/架构/asset/digest/安装失败各返回安全阶段事实；C07-F07的配置JSON经C05-F04 Run的stdin传（补该双端edge）；C07-F06显式Core/API flags仍可沿原RunStream。原通用SFTP保留但不是此二进制链。

[#2184 当前最小下载前提](../../PM14/workers/dd-reinstall.md#原正常下载前提与已核一轮结果)由integrating PM14沿唯一PR2186维护，永久Bootstrap owner PM03保持。正常downloadScript在原root/Debian12|13/native arch/systemd/安装冲突和私有staging检查后、第一固定资产下载前检查curl与默认 `/etc/ssl/certs/ca-certificates.crt` 非空；两者齐备零APT，任一缺失只一次 `apt-get update` 与 `DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends curl ca-certificates`。包管理器输出去stderr，已知准备失败在原download阶段返回单个安全 `download_dependency_failed` 回执并停止，零资产下载/安装；未知SSH/坏receipt仍unknown，不自动重试。原2740段已按[#2184冻结](../../PM14/workers/dd-reinstall.md#当前2740-http11与最新可信失败接续)在现curl生成点固定 `--http1.1`，三个精确资产与普通Bootstrap同样使用HTTP/1.1；固定HTTPS/redirect/defaultCA、原URL和asset/digest逐件执行前校验、公开输入/版本/owner/retry/安全结果及安装/健康/不重放保持。无内部retry/fallback/新配置；实现与关键证明/现场状态只取该DD current，不把本条当新现场grant。PM2622 fresh同最终系统实见两者均缺、APT禁推荐只装curl不补CA库；此CA包是同固定HTTPS的真实下载前提，只消费curl/默认CA库，不增加unzip/rdisc6、公共输入、平台或共享执行语义；本地正常链证明、现场实际准备/来源和完整DD结果分别记，不能以手工预装后的成功冒产品链已补齐。


## 4. 安装、权限、启动、健康与已有节点

生产路径采用现布局：`/usr/local/bin/xnode`、`/usr/local/bin/xnode-agent`、`/etc/xui/agent/config.json`、`/var/lib/xui/state.db`、`/run/xui/agent.sock`；新Core版本目录`/opt/xui/cores/xray/<version>/xray`，唯一配置`/etc/xui/core/config.json`。路径是安装细节不是用户可切换slot；后续Push从实际loaded binding取路径。新建配置0600、二进制0755、unit0644，持久/运行目录按现layout；不递归chown已有业务目录。

权限选择最短真实可运行方式：Bootstrap要求当前SSH执行身份root；不添加sudo/polkit管理框架。Bootstrap调用现`ServiceUser`显式`root`，Xray现unit也为root。这解决Agent写DB/配置、systemctl/Core/proc访问权限，不以创建xui用户却无授权冒已安装。保留现default xui/custom-user旧CLI能力；不修改其历史语义。本目标不实现非root安装。

成功主序：先远端读-only冲突检查 → 私有下载并全验证 → 安装校验过的CLI/Agent/Core → `xnode init`传入同源显式Core/API，复用原Meta/migration/new-counter，写canonical配置、Agent unit → PM08官方TestConfig通过后发布唯一管理配置 → 固定Xray binding（无drop-in、单config，清confdir环境）→ `StartConfiguredCore`现场确认本次启动 → enable对应服务 → 启动Agent → 本次fresh agent.health与snapshot → 验证整合回执。C07-F05的Agent unit工作复用InitNode/N00-F03，Core unit工作复用N04-F02→N00-F03；不为目录ID另造第二次覆盖/重启。Agent unit设置对xray.service的After/Wants以维持开机次序，不用Requires/PartOf使Core失败连带停Agent；不增加自动重启编排。cert timer是C07-F05有效剩余目标，本次不做。

canonical writer必须在Agent首次启动前完成；Core健康必须在本次Core配置检查/绑定/启动成功之后成立。当前InitNode遇错误返回Result.Err会丢其out，新的Bootstrap组合必须显式保存已完成动作和failure_phase，不能因CLI非零只留笼统exit。已有InitNode compatibility bootstrap alias、agent install/version fallback、counter、旧业务全部保留。CLI增Core/API输入作为安装输入，不给运行Agent增加CLI/env配置回退；旧本地init缺这些新增输入时保其旧state/install行为并明确未完成canonical配置，不能冒完整Bootstrap成功。

**已有Node与重试的最小边界：**

- 中心Node存在不等于远端空白。首次bootstrap在任何覆盖前检查目标config/DB及sidecar、二进制、unit和drop-in/活动服务。发现非本次可证明拥有的现有安装或业务配置，返回`existing_installation_conflict`及安全路径，不改文件/DB/计数、不stop/restart、不删drop-in、不以“接管”隐含授权覆盖业务。已有不完整DB不能当新库，未知有效配置不能被管理JSON替换。
- 为用户明确重试保留**一个本次安装输入/归属记录**，而非成功缓存：在开始写目标前独占创建`/var/lib/xui/bootstrap-input.json`，记录原Task关联、NodeID、精确versions/digests、配置hash、这次获准创建的路径。它不含secret、不存revision/healthy/managed。持有一次安装进程锁；只锁bootstrap自身，不成为跨领域新调度器。已有Agent/Core活动时不进行安装mutation。
- 重复普通POST只创建新Task并重新检查，不能因旧Task成功/marker相同直接成功。显式重试可加可选`retry_of`（非null非空Task ID），原Task必须同Node、failed且安全plan匹配；新的Task保留原Task，重新冻结/核精确旧发行和输入。只继续**可证由该次安装创建、内容仍匹配、服务未开始运行**的未完成步骤；已存在相同配置不重写，DB直接复用原InitNode已有库合同，不补counter、不归零。marker/文件冲突、业务已Push、未知历史状态即停止。记录只授权归属，不能证明操作完成或节点健康。
- 中断发生在启动/可能运行之后或回执丢失，原Task标unknown/failed。新查询只返回现场事实，不能从文件/PID/旧marker升格成功，也不能为了重建证明自动restart。该危险状态不自动重放；显式重新发同请求也先拒绝mutation并说明未知位置。安全重试目标覆盖下载、校验及已证明停止状态下的安装续作，**不承诺任意中断均可自动恢复**。需要替换未知业务安装的请求才是后继具体接管裁决，本任务不预授权。
- 首次公开InitNode的可证明新建counter原样复用；`initial_counter.go`默认只读依赖。上述Bootstrap前置冲突门槛不改变旧公开InitNode既有库成功合同，不新增已有counter gate。A/Bmetadata/raw-effective优先、内容ID不排序、同owner、账本和已知限制均不变。

[#2184原DD明确继续](../../PM14/workers/dd-reinstall.md#原安装core确认与未执行管理尾段合同)另有同原owner的既有Core新鲜确认与未执行尾段组合；不调用本节首装/retry体、不清Started、不重启Core，普通Bootstrap unknown拒重放保持。精确范围与caller由PM14同PR集成，永久PM03不变。

已纳管 sing-box 可用与实际前态匹配的固定管理配对，显式更新同 Node 的 CLI 和 Agent。官版 1.14.5 和 `.16` 使用管理专用 `.17`，官版 1.14.4 和 `.7` 使用管理专用 `.18`。两者复用公仓固定 tag、metadata commit、manifest、两架构资产和原已确认 SSH 信任。固定旧 .26 与新中心的普通 Bootstrap/DD 均拒绝专用标签。已有 .4/.13、.5/.16 冷安装、明确失败重试和原归属继续沿本节。 [#2308](../../PM07/workers/sing-box-managed-install-5734.md) · [#2309](../../PM07/workers/sing-box-existing-node-5752.md)

## 5. 管理成功的证据与健康公共合同

N01-F04/N02-F07当前provider在DB/core probe error时partial+error；RunAgent未注册health，CLI无health。目标是**查询完成可返回unhealthy，不能把unhealthy变成Bootstrap成功**。

- 新`xnode agent health --json`沿原canonical reader/UDS/envelope，无Core/API覆盖flags；RunAgent用同DB、startedAt和cfg.Core组装真实HealthService并注册`agent.health`。
- 健康五字段保持`uptime_seconds/goroutine_count/db_healthy/core_type/core_healthy`。成功完成查询但DB/Core不健康可ok=true，false字段保留；取消、无法执行probe/协议错误仍ok=false保安全data/cause。不能笼统把所有provider error吞成成功。Core探针至少真实固定service active及本次显式API的非reset Stats RPC；只是systemctl exit0不足以确认管理面可用。不把该探针扩为业务revision确认。
- 本次成功的正面证据是：验证下载身份；从通过TestConfig的唯一同源管理JSON到本次现场Core StartConfiguredCore收据；通过同源canonical配置启动的本次Agent真实服务进程/installed executable；随后带新request_id的真实health与snapshot。check文件/loaded unit/binary/config/API/PID/boot一致性用于排除变化，不能单独替代本次启动链。安装执行窗口内禁止新业务mutation；fresh发现配置/boot变化使本次结果unknown/failed，不借旧证明成功。
- snapshot复用现五段，不更改schema。traffic段由同库Meta NodeID装配，核其NodeID与请求一致、准确Node counter初值可读；Xray段核本次版本/运行/管理listener和明确Unavailable；health DB/core均true。running_config无业务revision、certificate缺PEM允许原真实unavailable，不伪填空ready，不强求无关五段全绿。
- 初始Core/API启动与健康是“管理接管完成”，不代表已Push或业务限制Complete。结果中不写fake running/applied revision，不给PM09 Dashboard UpsertLatest造online/ready。无source自治依然unavailable；health也不返回日常计量ready的假字段。
- 在回执完整且全部本次事实配对时，C07-F08才让Task outcome=`managed`；管理成功仅本次Task result，不向无managed字段的Node表新增便利布尔值。SSH中断/截断/错NodeID/health false/执行部分结果都不成功。丢回执可额外一次真实只读health/snapshot作观察，但仍unknown，不扩大PM09全业务revision收敛。

DD上述确认模式以本次真实进程/安装归属确认和随后实际Agent/health/snapshot为新的管理结果，区分本次确认与首次core-started，原unknown不改成功；共同身份/配置/健康/快照及窗口校验保持。不能只豁免一个action或复用旧成功字段，完整成功条件只取[DD owning合同](../../PM14/workers/dd-reinstall.md#原安装core确认与未执行管理尾段合同)。

## 6. HTTP、Task注册与终态

`POST /api/v1/nodes/{id}/bootstrap`按第2节（另可选retry_of）接受输入；400非法输入、404无Node/原Task、409显式冲突、依赖不可用沿common错误。输入及可信版本解析可在创建前失败；远端事实发生在Task中。成功接受返回202 common envelope+完整queued九字段Task：`id,kind,node_id,payload,status,phase,progress,created_at,updated_at`。kind固定`node.bootstrap`；GET列表/详情现有success→succeeded映射保持，不改Task domain/schema。

PM03 Bootstrap service冻结private plan，用现Dispatcher.Enqueue创建并挂接，再注册exact kind handler。执行使用进程ctx，浏览器结束不取消；沿现TaskRunner re-read phase/progress与UpdatePayload/UpdateStatus收尾。只用现单个phase/raw progress，建议阶段为queued/probe/download/verify-assets/init/core/start/health/completed/unknown；progress按已完成离散步骤递增，不当作通用百分比。payload是本kind的安全结果，建议包含NodeID、精确版本/实际arch/asset与digest、当前outcome、failure_phase、已发生动作、fresh回执关联/观察时间和安全error code；不含SSH凭据、配置原文、任意stdout/stderr/认证。上层把payload当opaque JSON，不新建logs/phases/events wire或Task UI。

当前Dispatcher的Start/Shutdown封装在deployment.Service，不能Bootstrap另起Dispatcher或二次Start同一实例。**PM00最小装配调整**：把共享Dispatcher启动/排空留给Controller进程composition；Push保其原interrupted分类职责，Bootstrap增加只针对node.bootstrap旧queued/running的unknown分类；两者恢复分类成功后一次Start，shutdown先取消并排空这一个Dispatcher再关SSH/DB。因此allowlist必须包括`deployment/push.go`的生命周期封装接缝；不修改Push业务/Bundle/成功语义。既有RetryTask保留，未注册Retry HTTP，不把它当Bootstrap自动重试；新POST retry_of由Bootstrap自身冻结规则控制。

成功必须真实managed回执及安全payload持久成功，handler才nil，由TaskRunner写success。明确失败保failed和真实阶段；结果未知用failed/phase=unknown/payload.outcome=unknown，不增Task枚举。Controller进程退出/重开旧任务只分类，不重派远端。Task写入失败保原cause，不能靠HTTP202、远端exit0或dry-run报完成。


内部远端安装输入仍必须完整传递：`{node_id, node_release, core:{type,version,api_address}, agent_binary, core_archive, core_archive_sha256, core_config}`，其中路径只指节点本次已校验staging，core_config只取同次Compiled.JSON；CLI侧不接受任意runtime推导。组合回执最少`{node_id, arch, node_release, core_type, core_version, phase, outcome, completed_actions, agent_config_sha256, core_config_sha256, core_boot_id, health, health_request_id, snapshot_request_id, observed_at, error_code}`。只有实际发生者填值；未开始的boot/健康不造值。初始Core启动receipt与最终health/snapshot在同Task执行窗口关联，Controller按这些实际事实判定，不能只看`outcome`字符串。此为Bootstrap域安全结果，**不新增公共Task字段或改五段snapshot/五字段AgentHealth**；完整Core JSON/SSH凭据不进入回执。

主要分工：PM03 Controller计划/官方release resolver/SSH自下载/Task编排/HTTP；PM01 CLI/版本/Agent配置writer/安装unit/真实health；PM08 Core安装与最初管理配置检查启动；PM00 Controller共享Task生命周期/装配；PM07仅让出Dispatcher启动/排空封装，不改Push业务。PM05/06只读Compiler，catalog补consumer；PM10计数/策略与PM09快照直接复用，不实现新业务。不重分永久owner。

catalog源为`docs/catalog/active_function_ownership.csv`，镜像为`docs/catalog/FUNCTION_CONTRACTS.md`**各同ID小节**，调用源`docs/catalog/active_call_edges.csv`。`reviewer/catalog-delta.json`逐行列允许字段、拟增边完整11字段、caller/callee两端增量；现有边保留，不把规划边当真实完成。没有需要删除业务边或永久owner字段。

- 主行C02-F15、C07-F01…F09：精确input/output/responsibility/state_contract/debug_event/test/paths/active_worker_task；calls/callers仅本清单双端关系。F02磁盘/内存/端口全面检测和F05 cert timer留有效未交，不为本次删目标。
- N00-F01：增加同源writer/组合部分结果，保新建counter与旧init语义；N00-F02/03：真实四资产安装/明确服务权限及caller，保旧leaf/fallback；N01-F01/04、N02-F07：生产health注册、已知unhealthy成功查询/运行失败区分。N01-F02只补health CLI caller，不改canonical schema。N07-F02/Core安装新provider input带可信校验元数据；N04-F01/02只补真实caller与验证，不改业务Apply。
- C00-F04/05、C02-F01、C06-F01/02/03：Bootstrap装配/共享Dispatcher生命周期；C01-F28/29/34补Bootstrap实际consumer，Task wire不变。C11-F04/C17-F01只补C07-F01 caller，无算法修改。N00-F04/F05、N02-F08等只补必要双端caller。
- 源字段镜像为input→Input、output→Output、responsibility→Responsibility、state_contract→State / side effect、debug_event→Result / debug、test→Minimal verification、calls→Calls、called_by_or_actor→Caller / actor；paths/active_worker_task只在对应同节Paths/Worker task或现有任务链接，不凭猜测新镜像文件。

API_COMMANDS只新增本POST的精确DTO/Task语义、health CLI/初始安装说明，修当前Agent命令状态；ARCHITECTURE只更新Bootstrap管理输入来源、Controller→compiler与Node adapter方向、首次management不等于revision、共享Dispatcher；STATUS只更新Bootstrap能力/发行/验收边界和剩余项，**协作与保全段不动**。PM03/01/08/00 current以及PM03唯一任务文件同产品PR同步；不新增全局文档PR，不改PRODUCT/DELIVERY/USER_REQUIREMENTS/routes。

禁止实现路径：Web/Node CRUD/PM17持久Draft、PM10policy/counter/enforcement、PM09snapshot schema/readiness、共享Bundle/Task/command schema、migrations、go.mod/go.sum、证书timer/cleanup/升级/自动更新框架、其他PM或保全树、Reference共享checkout。`initial_counter.go`只读。没有业务/fallback删除授权；既有compatibility保留。

Conflict keys：`controller:task-dispatcher-lifecycle`、`bootstrap:release-trust-and-plan`、`node:canonical-agent-config`、`node:install-ownership`、`node:agent-registry-and-startup`、`xray.service:binary/config/API`、`node:continuous-owner`、`catalog:bootstrap-edges`。不并行派另一Bootstrap/config/Agent/Core binding/Task生命周期任务；不绕过现owner执行运行中的业务mutation。

## 8. 最小先验证明与完成责任

Reviewer没有编译、运行产品测试、安装、启停服务或进行产品终验。以下由PM03/Worker完成，PM独立判断真实证据，不能只看PASS文本。

**最不确定接缝先证一个闭合片：**真实空业务BuildNodeIR→CompileNode产物 + 同源Agent config → 官方26.7.28 config test → 固定单配置Core真实启动 + 显式API Stats RPC → 真实RunAgent/health CLI/snapshot。证明只有loopback管理listener，无用户/A/B/source/revision；新counter沿InitNode建立、自治unavailable且健康可查询。先同时证Agent `--version`立即退出和root unit实际权限，不先堆HTTP/release包装。这些证明与最终产品相同，不另外交实验PR或私有helper镜像测试。

完整交付最低证据：

1. 四个正式可下载资产；两架构Go交叉构建、ELF机器类型、manifest/digest、uname映射选asset与unsupported下载前拒绝。把arm64选包/编译明确标成静态/协议证明；没arm64机器就不宣称arm64真实启动，更不为本题建双架构虚机平台。
2. 至少一个实际架构的隔离Debian12/13、真实systemd实例与SSH。真实Controller同库Node/加密凭据→HTTP202→进程Task→Node直接下载已发布URL、校验、init、unit/Core/Agent启动→health/snapshot→GET Task succeeded。现场记录OS/arch、release/commit/digests和服务执行边界。可以容器或现有节点，但systemctl/busctl若仍是shim，仅能算隔离部分证据，不能据此前1805/1811已接受边界冒称本次新unit/enable/权限/启动完整通过；需要真正systemd证明这次新增行为，否则PM保明确环境缺口，目标不报完成。
3. 一项真实digest错导致未执行该文件；一项已有业务配置/DB/counter/unknown unit拒覆盖；一次安全阶段显式retry保持已建身份/计数；一次启动后回执丢失保持unknown无自动重放。只围绕本需求，不建环境全矩阵或泛化重试框架。
4. 初始管理成功后沿现用户流程显式保存业务配置与A/B、原Push可以接续（复用已有生产路径），证明同源API、首次counter和新安装权限足以支持真实Apply；不重跑历史F05矩阵，不允许Bootstrap预埋A/B。独立metadata/effective优先及原source/revision语义不变。
5. PM固定实现head独立审查以上关键证据，同PR文档/catalog双端一致，正式发行与最终下载可读，再合并/Issue/Worker/branch/worktree收口。Bootstrap完整结果尚未实际交付时不以PR Ready或脚本通过向Supervisor delivered。

## Reference采用依据

复用固定Xray-install `e741a4f56d368afbb9e5be3361b40c4552d3710d`的实际`install-release.sh`（本轮读430–625行：下载/dgst验证、解压、文件安装、unit/启动）；采用固定版本/架构、下载后校验、FHS和显式unit。拒绝其任意latest、空`{}`算ready、多confdir、删除旧drop-in以及服务启动即XUI业务成功。原文[源码](https://github.com/XTLS/Xray-install/blob/e741a4f56d368afbb9e5be3361b40c4552d3710d/install-release.sh#L430)，原固定hash在前序reviewer/reference/sources.json。

补读官方Xray固定`5ca6f4b7d4dc20a881d4330e498892697627ec0c`的[infra/conf/xray.go](https://github.com/XTLS/Xray-core/blob/5ca6f4b7d4dc20a881d4330e498892697627ec0c/infra/conf/xray.go)与[app/commander/commander.go](https://github.com/XTLS/Xray-core/blob/5ca6f4b7d4dc20a881d4330e498892697627ec0c/app/commander/commander.go)：配置Build只遍历显式outbounds，Commander创建内部API handler。结合本仓Compiler空typed输入，支持仅管理配置方案；并非引用README推断官方运行已验。未复制外部实现进产品。


## 逐文件允许范围（67）

清单是可触及上限，不要求全改。Worker负责代码、实际受影响合同及catalog；PM负责PM03 README、STATUS最终能力事实和验收证据，避免同文件并写。永久owner不变。范围外先报告具体依赖及影响。

| 路径 | 状态 | 永久owner |
|---|---|---|
| `internal/controller/bootstrap/node_state.go` | existing | PM03 |
| `internal/controller/bootstrap/node_state_test.go` | existing | PM03 |
| `internal/controller/bootstrap/environment.go` | existing | PM03 |
| `internal/controller/bootstrap/environment_test.go` | existing | PM03 |
| `internal/controller/bootstrap/plan.go` | new | PM03 |
| `internal/controller/bootstrap/releases.go` | new | PM03 |
| `internal/controller/bootstrap/download.go` | new | PM03 |
| `internal/controller/bootstrap/service.go` | new | PM03 |
| `internal/controller/bootstrap/verify.go` | new | PM03 |
| `internal/controller/bootstrap/systemd.go` | new | PM03 |
| `internal/controller/bootstrap/initial_core.go` | new | PM03 |
| `internal/controller/bootstrap/bootstrap_integration_test.go` | new | PM03 |
| `internal/controller/bootstrap/plan_test.go` | new | PM03 |
| `internal/controller/bootstrap/download_test.go` | new | PM03 |
| `internal/controller/httpapi/bootstrap/handler.go` | new | PM03 |
| `internal/controller/httpapi/bootstrap/handler_test.go` | new | PM03 |
| `cmd/xnode/bootstrap.go` | existing | PM01 |
| `cmd/xnode/version.go` | existing | PM01 |
| `cmd/xnode/cli_test.go` | existing | PM01 |
| `cmd/xnode/health.go` | new | PM01 |
| `cmd/xnode/health_test.go` | new | PM01 |
| `cmd/xnode/core_bootstrap.go` | new | PM01 |
| `cmd/xnode/core_bootstrap_test.go` | new | PM01 |
| `cmd/xnode-agent/main.go` | existing | PM01 |
| `cmd/xnode-agent/main_test.go` | existing | PM01 |
| `internal/node/install/bootstrap.go` | existing | PM01 |
| `internal/node/install/types.go` | existing | PM01 |
| `internal/node/install/templates.go` | existing | PM01 |
| `internal/node/install/units_test.go` | existing | PM01 |
| `internal/node/install/bootstrap_test.go` | existing | PM01 |
| `internal/node/install/bootstrap_contract_test.go` | existing | PM01 |
| `internal/node/install/agent_config.go` | new | PM01 |
| `internal/node/install/agent_config_test.go` | new | PM01 |
| `internal/node/install/bootstrap_ownership.go` | new | PM01 |
| `internal/node/install/bootstrap_ownership_test.go` | new | PM01 |
| `internal/node/agent/run.go` | existing | PM01 |
| `internal/node/agent/run_test.go` | existing | PM01 |
| `internal/node/agent/health.go` | existing | PM01 |
| `internal/node/agent/health_test.go` | existing | PM01 |
| `internal/node/agent/health_boundary_test.go` | existing | PM01 |
| `internal/node/agent/bootstrap_health_integration_test.go` | new | PM01 |
| `tools/release/xnode/build-artifacts.sh` | existing | PM01 |
| `tools/release/xnode/build-artifacts_test.sh` | existing | PM01 |
| `tools/release/xnode/publish.sh` | new | PM01 |
| `internal/node/slots/core_install.go` | new | PM08 |
| `internal/node/slots/core_install_test.go` | new | PM08 |
| `internal/node/slots/initial_core.go` | new | PM08 |
| `internal/node/slots/initial_core_integration_test.go` | new | PM08 |
| `internal/controller/app/controller.go` | existing | PM00 |
| `internal/controller/app/start_controller.go` | existing | PM00 |
| `internal/controller/app/controller_test.go` | existing | PM00 |
| `internal/controller/app/start_controller_test.go` | existing | PM00 |
| `internal/controller/app/bootstrap_integration_test.go` | new | PM00 |
| `internal/controller/httpapi/router.go` | existing | PM00 |
| `internal/controller/httpapi/router_test.go` | existing | PM00 |
| `internal/controller/deployment/push.go` | existing | PM07 |
| `docs/pm/PM03/README.md` | existing | PM03 |
| `docs/pm/PM03/workers/bootstrap-managed-node.md` | new | PM03 |
| `docs/pm/PM01/README.md` | existing | PM01 |
| `docs/pm/PM08/README.md` | existing | PM08 |
| `docs/pm/PM00/README.md` | existing | PM00 |
| `docs/catalog/active_function_ownership.csv` | existing | permanent Function owners |
| `docs/catalog/active_call_edges.csv` | existing | permanent Function owners |
| `docs/catalog/FUNCTION_CONTRACTS.md` | existing | permanent Function owners |
| `docs/catalog/API_COMMANDS.md` | existing | PM00/PM01/domain API owners |
| `docs/core/ARCHITECTURE.md` | existing | SUPERVISOR |
| `docs/core/STATUS.md` | existing | SUPERVISOR |

## Catalog精确允许字段（36行及同ID镜像）

只修改实际实现字段；不改owner/name/points，保留未交规划。字段映射见前述catalog说明。

| ID | 可修改字段 | calls增量 | called_by_or_actor增量 |
|---|---|---|---|
| C02-F15 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task | — | — |
| C07-F01 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task, calls | C11-F04, C17-F01 | — |
| C07-F02 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task | — | — |
| C07-F03 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task | — | — |
| C07-F04 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task | — | — |
| C07-F05 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task | — | — |
| C07-F06 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task, calls | N00-F01 | — |
| C07-F07 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task, calls | C05-F04, N07-F02, N04-F01, N04-F02 | — |
| C07-F08 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task, calls | N02-F07, N02-F08 | — |
| C07-F09 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task, calls, called_by_or_actor | C01-F28, C01-F29, C01-F34 | C06-F03 |
| N00-F01 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task, called_by_or_actor, calls | N00-F02, N00-F03, N00-F04, N00-F05 | C07-F06 |
| N00-F02 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task, called_by_or_actor | — | N00-F01 |
| N00-F03 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task, called_by_or_actor | — | N00-F01 |
| N01-F01 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task, calls | N02-F07, N01-F04 | — |
| N01-F04 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task, called_by_or_actor, calls | N04-F06 | N01-F01 |
| N02-F07 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task, called_by_or_actor | — | C07-F08, N01-F01 |
| N07-F02 | input, output, responsibility, state_contract, debug_event, test, paths, active_worker_task, called_by_or_actor | — | C07-F07 |
| C00-F04 | responsibility, state_contract, test, active_worker_task | — | — |
| C00-F05 | responsibility, state_contract, test, active_worker_task | — | — |
| C02-F01 | responsibility, state_contract, test, active_worker_task | — | — |
| C06-F01 | responsibility, state_contract, test, active_worker_task | — | — |
| C06-F02 | responsibility, state_contract, test, active_worker_task | — | — |
| C06-F03 | responsibility, state_contract, test, active_worker_task, calls | C07-F09 | — |
| N01-F02 | called_by_or_actor | — | xnode agent health CLI |
| C05-F04 | called_by_or_actor | — | C07-F07 |
| C11-F04 | called_by_or_actor | — | C07-F01 |
| C17-F01 | called_by_or_actor | — | C07-F01 |
| N04-F01 | called_by_or_actor | — | C07-F07 |
| N04-F02 | called_by_or_actor | — | C07-F07 |
| N02-F08 | called_by_or_actor | — | C07-F08 |
| C01-F28 | called_by_or_actor | — | C07-F09 |
| C01-F29 | called_by_or_actor | — | C07-F09 |
| C01-F34 | called_by_or_actor | — | C07-F09 |
| N00-F04 | called_by_or_actor | — | N00-F01 |
| N00-F05 | called_by_or_actor | — | N00-F01 |
| N04-F06 | called_by_or_actor | — | N01-F04 |

### 调用边精确字段（20）

实际已有边保持、不重复；按真实调用写双方字段。CSV完整11字段如下：

```csv
caller_function,caller_module,caller_pm,callee_function,callee_module,callee_pm,cross_module,cross_pm,active_caller_pm,active_callee_pm,active_cross_pm
C07-F07,C07,PM03,C05-F04,C05,PM03,True,false,PM03,PM03,false
C07-F01,C07,PM03,C11-F04,C11,PM05,True,true,PM03,PM05,true
C07-F01,C07,PM03,C17-F01,C17,PM06,True,true,PM03,PM06,true
C07-F06,C07,PM03,N00-F01,N00,PM01,True,true,PM03,PM01,true
C07-F07,C07,PM03,N07-F02,N07,PM08,True,true,PM03,PM08,true
C07-F07,C07,PM03,N04-F01,N04,PM08,True,true,PM03,PM08,true
C07-F07,C07,PM03,N04-F02,N04,PM08,True,true,PM03,PM08,true
C07-F08,C07,PM03,N02-F07,N02,PM01,True,true,PM03,PM01,true
C07-F08,C07,PM03,N02-F08,N02,PM09,True,true,PM03,PM09,true
C07-F09,C07,PM03,C01-F28,C01,PM00,True,true,PM03,PM00,true
C07-F09,C07,PM03,C01-F29,C01,PM00,True,true,PM03,PM00,true
C07-F09,C07,PM03,C01-F34,C01,PM00,True,true,PM03,PM00,true
C06-F03,C06,PM00,C07-F09,C07,PM03,True,true,PM00,PM03,true
N00-F01,N00,PM01,N00-F02,N00,PM01,False,false,PM01,PM01,false
N00-F01,N00,PM01,N00-F03,N00,PM01,False,false,PM01,PM01,false
N00-F01,N00,PM01,N00-F04,N00,PM01,False,false,PM01,PM01,false
N00-F01,N00,PM01,N00-F05,N00,PM01,False,false,PM01,PM01,false
N01-F01,N01,PM01,N02-F07,N02,PM01,True,false,PM01,PM01,false
N01-F01,N01,PM01,N01-F04,N01,PM01,False,false,PM01,PM01,false
N01-F04,N01,PM01,N04-F06,N04,PM08,True,true,PM01,PM08,true
```

保留链：C02-F01 -> C02-F15 -> C07-F09；C00-F04 -> C06-F02；C07-F09 -> C07-F01..F08,C06-F01；C07-F02/F03/F08 -> C05-F04；C07-F04/F05/F06/F07 -> C05-F05；N02-F07 -> N01-F04；N02-F08 -> N10-F07；N04-F02 -> N00-F03/N04-F05；N00-F01 -> N03-F01/F02/F04/F05/F12。

## 文档、验证和交付责任

每个已验证闭合片小步提交；一个产品PR及时更新受影响合同，记录实际验证命令、结果、未验边界。Worker交付代码/构建和关键链证据后自然final，PM独立固定head验收及发布；自然final不等accepted。PM核完整能力后才向父delivered。证据不足沿原Worker返修，不重建角色。
STATUS只修改Bootstrap/Dispatcher能力事实，保全/协作段、c002 refs/bundle、PM17、role-probe/#1498/历史native/shared.local保持。共享根永不回收。不改全局用户/Role规则、不新增Task字段、不删除业务/fallback/兼容，不修改initial_counter.go。

本轮Zcode由PM复用父级八公开队列空；发行/权限/安装/生命周期不合低风险准入，不派辅助任务、不等待。

## 执行证据

冻结时尚无产品运行完成声明；环境、先验公共接缝、固定head和最终发行/验收证据在此按实际结果补充。精确角色和GitHub收口回执留任务Issue/消息箱，避免current伪写未来状态。

### Worker 首个公共接缝证据

空业务 typed `BuildNodeIR → CompileNode` 已实际生成仅 loopback `xui-api`、`outbounds:[]` 的管理配置。Worker 独立下载官方 amd64 zip，核本合同 SHA256 后运行 `xray run -test` 成功；PM 独立 Stats RPC 证据按消息 `pm03-1813-core-proof-001` 复用。

`TestBootstrapManagementHealth` 真实调用 Compiler、官方 26.7.28 checker/process/Stats RPC、公开 InitNodeDetailed 原新 counter、canonical writer/reader、RunAgent/UDS health/snapshot。正面健康 DB/Core 均 true，snapshot 仅一个 loopback Core listener、准确 Node 零 counter、running_config=null；策略表为空。Core inactive 时查询成功但 core_healthy=false。这里只替代 systemctl 读侧以隔离宿主，不证明真实 unit 启动或正式安装成功。

命令：`XRAY_BINARY="$PWD/.local/bootstrap-proof/xray" go test -mod=readonly -count=1 ./internal/node/agent -run '^(TestBootstrapManagementHealth|TestRunAgent|TestHealthService|TestAgentHealthBoundary|TestSystemdXrayProbe|TestLoadAgentConfig)' -v`；通过。`go test -mod=readonly -count=1 ./internal/node/install ./cmd/xnode ./cmd/xnode-agent` 通过，包含无配置 chroot 内 Agent `--version` 两秒内退出。原 init 缺新增 Core/API 时保旧行为和失败 stdout，counter/fallback未改。初始全 agent 测试命中既有需专用双节点/Controller fixture 的测试，未将缺 fixture 当产品失败；本片采用上述实际受影响定向验证。日志在 Worker `.local/bootstrap-proof/`。

下一片仍需安装归属/可信资产/Core生产启动组合及 HTTP/Task/发行脚本；PM 的真实 Debian systemd VM 专属操作权保持，首片不宣称完整 Bootstrap 交付。

### Worker Node 安装组合

内部固定命令 `xnode bootstrap-managed --json` 消费同次完整 JSON stdin，增加 `task_id/retry_of?/plan_id/cli_sha256/agent_sha256` 作为私有可信计划关联。它在版本执行前核三资产 digest，独占 Bootstrap 锁/输入归属，拒绝已有文件和未知/活动服务；官方 archive 仅提取已校验包内的 xray，校版本后不覆盖发布。公开 InitNodeDetailed 后调用原 TestConfig、StartConfiguredCore、enable/Agent start、fresh UDS health/snapshot，保实际阶段/动作与未知边界。Core 版本目录使用 Go archive/zip，不要求节点预装 unzip。

本地 `go test -mod=readonly -count=1 ./internal/node/install ./cmd/xnode` 通过；`XRAY_ARCHIVE="$PWD/.local/bootstrap-proof/Xray-linux-64.zip" go test -mod=readonly -count=1 ./internal/node/slots -run '^TestInstall(Core|OfficialCore)' -v` 证明错 digest 不进入安装、官方 archive→版本执行→独占发布、相同已验证文件复用及拒替换变化文件。首次业务冲突/显式停止态归属重试/已尝试启动后拒重放已定向验证。组合真实 systemd 仍交 PM 固定提交实跑，不以本地隔离结果代替。

PM 真 systemd 的固定 351d34dc 组合验证发现初始临时配置缺 `.json` 后缀，官方 checker 退出23；这是文件格式选择错误，未启动服务，保真实 core-check/actions。已改为 `.initial-core-*.json`，新增 `TestInitialCoreOfficialConfigCheck` 用真实空 typed Compiler→新 provider→官方 checker，成功发布同字节配置后在测试的服务启动边界明确返回哨兵；不冒真实服务启动。另保留未完成 Stats RPC 的 DeadlineExceeded/cause/ok=false；只有实际 inactive 可成功查询 unhealthy。`TestManagementHealthPreservesIncompleteStatsProbe` 用真实不可完成 gRPC 的 TCP listener 验证该区别，已通过。

### Worker Controller/HTTP 组合与最小 scope 例外

PM 消息 `pm03-1813-test-scope-006` 授权、`pm03-1813-test-scope-confirmed-008` 转达父链 `sup1813-layout-scope-01` 明确补授及 `sup1813-layout-name-01` 精确限定 **67 基础 + 1 测试路径**：`internal/controller/bootstrap/layout_test.go`。app 生产接入 bootstrap 后，该同包测试反向导入 app 形成 import cycle；只将其自行建表前的 `app.OpenControllerDB` fixture 改为同 SQLite driver 直接 Open，保 foreign_keys/busy_timeout，业务断言未删。原清单已含的 environment/node_state fixture 同样解除反向依赖。

Controller 新公共 POST 已接同库 Node/credential/hostkey/SSH、固定官方发行 resolver、空 typed Compiler、private plan 和现单 Dispatcher。恢复先分别分类 Push 与 Bootstrap，再一次 Start；旧 Bootstrap queued/running 只标 unknown，不重建输入/重派。`retry_of` 验前 Task 同 Node/failed/同 plan/非 unknown；payload 的 `retry_root` 保最初 marker 关联，因此第二次安全失败后可引用第二 Task 继续，下载前失败尚无 marker 时也保该关联。

`go test ./internal/controller/bootstrap ./internal/controller/httpapi/... ./internal/controller/app ./internal/controller/deployment` 通过。新增可信 tag→commit/API digest/manifest 反证、exact JSON、真实 shell uname 两架构选择/unsupported 下载前拒绝/真实 sha256sum 错字节不执行，以及真实 SQLite + HTTP202 + Dispatcher + 截断传输回执→failed/unknown + 新进程只分类不重放/409拒 retry。隔离 resolver/transport fixture 仅证明协议与持久边界，不替代公开资产自下载或真 systemd。

PM 消息 `pm03-1813-managed-proof-005` 确认修复后的本地资产组合在 Debian12/systemd completed/managed，`pm03-1813-retry-proof-007` 确认真实 EROFS 启动前失败→显式重试完成、原 NodeID/完整 counter 行不变。正式发行/SSH自下载/业务 Push 接续仍由 PM 在固定实现 head 独立验收，不在此提前声明。

### Worker 发行构建与合同收尾

四资产builder扩展保持原输出目录/旧CLI行为；两架构CLI和Agent同源编译，manifest绑定source_commit。`bash tools/release/xnode/build-artifacts_test.sh` 通过：四SHA256、两种ELF machine、原生两binary版本即时退出与manifest配对。arm64只静态/协议证明，没有声称真机启动。PM-only publish脚本要求clean exact H及全新tag，先draft上传并核GitHub API digests，再公开显式prerelease供最终自下载；验后同资产转正式，不覆盖资产或默认latest。Worker未执行发布。

catalog只更新冻结36行授权字段和对应镜像、追加20条实际consumer边；owner/name/points及旧有效边未改。路径审计在67+明确补授1范围，initial_counter.go无diff；PM03 README/STATUS留PM独立维护。Node/Controller关键验证日志位于Worker `.local/bootstrap-proof/`，最终正式资产/HTTP→SSH自下载/systemd/Push接续验收由PM记实。

最终回执自查补正：持有owner后，只要start_attempted已落盘，后续任意失败（包括记录配置hash失败）统一保unknown；已完成的checker、Core start、enable、health/snapshot在各自成功点立即追加动作，不因后续失败丢失实际步骤。`go test ./cmd/xnode ./internal/controller/bootstrap` 定向通过。

### 正式发行 draft 查询返修（pm03-1813-publish-fix-009）

PM 在固定集成 H `b737c019` 执行 `publish.sh v0.1.0 H` 后，精确tag、draft和六资产已创建，但 `GET /releases/tags/v0.1.0` 对未公开draft返回404，脚本在公开前停止。该候选未安装到Node；v0.1.0及资产原样保留诊断，不重跑或替换。此为实际平台边界，不能算正式发行成功。

按[GitHub Releases API](https://docs.github.com/en/rest/releases/releases)与本机 `gh api --help`，脚本最小改为认证 `GET releases?per_page=100 --paginate` 精确tag匹配唯一数字ID，再 `GET releases/{id}`，随后仍核draft/tag和六资产本地size/SHA256，最后才公开。clean H、新tag及不覆盖门槛未变。

Worker只执行从修后脚本抽取的两个GET片段，真实读取v0.1.0得到ID `402412660`、draft=true及预期六资产/API SHA256；语法与diff检查通过，未执行任何发布/编辑。只读证据在 `.local/bootstrap-proof/draft-read-proof.log`。PM集成新H后用全新v0.1.1发行，旧候选不变。


### PM 固定 head 验收与v1发行阻塞证据

PM独立固定H `b737c01976415b8ba2bb2c8ec01b4ceec7ca93e4`完成Bootstrap/HTTP/app/Push兼容/安装/CLI定向测试及四资产测试；51实际改动路径全在67+父链补授1范围，36 CSV行/MD节仅授权字段变化，20完整调用边精确追加、旧边不删，initial_counter.go无diff。发布脚本返修后H为 `23ce39dbe3263d586932dbcb9000b01a0a91d860`，产品Go代码相同；PM重建该H Controller。

同PR脚本已在新H创建v0.1.1（release ID402414278）并核六资产后由draft转prerelease；**这不构成公共可下载证明**。2026-10-03 08:38 UTC fresh查询发现`wcyws/xui`为PRIVATE，匿名release API及manifest下载均404；实际HTTP Bootstrap返回503 UNAVAILABLE、未创建Task或在Node执行安装。v0.1.0失败draft及v0.1.1原tag/assets保持，未覆写、未将repo公开、未用token下载绕过冻结合同。

PM已按原父链报`release-visibility`待裁决：现仓库公开涉及源码/历史披露，改公共artifact仓库则改变固定信任根，均须明确授权。公共发行/真实HTTP终态及随后显式Push最终验收尚未完成；产品PR1814保持草稿，不promote正式、不merge、不accept Worker或声称delivered。原唯一Worker自然final但未accepted，可在具体授权后原Session返修。安装真实systemd、安全停止态重试、原身份/counter保留及unknown拒重放证据保持有效；两架构只有构建/选asset，实跑仅amd64。


### v2公共来源实现与PM独立核验

原Worker `2d097904` 已集成为 `65504769`：固定公共resolver按R读取Contents元数据并核manifest原字节，H/R分别进入Plan和安全Task payload；发布脚本只新增manifest元数据，不传私有Git对象。11个变更路径均在原68范围；PM独立运行bootstrap/app/httpapi定向测试及发布脚本语法/diff检查通过。H!=R正常配对、非法H、缺metadata、字节变化、私有asset URL拒绝的回归通过；Node安装代码未改。

PM已创建PUBLIC `wcyws/xui-releases`，初始metadata仓库commit `c73416cd7b81fc629d43aafc60e1bfb1565c3a50`只有最小README；匿名tree核对无源码/历史/fixture。下一步由PM固定新H发布全新公共v0.1.2，实际HTTP/Node下载及Task终态仍待实跑。


### PM 最终公共发行与真实入口验收

固定私有源码H `56037c41aeb52253353a901ec966794b3297dedd`，公共metadata R `3f5724f827416456f0317b0fd47fd0c0df9ff553`，[v0.1.2](https://github.com/wcyws/xui-releases/releases/tag/v0.1.2)，release ID402421179。同PR脚本从clean H构建四资产，metadata仅manifest原字节；匿名API/manifest/按R读取字节及六资产API size/SHA256均已独立核对。真实验收后同一release移除prerelease，release ID和六asset ID/size/digest逐项未变；未公开私有源码。旧私有v0.1.0 draft/v0.1.1 prerelease不改。

唯一Debian12.15 amd64/systemd252实例在下载前确认无XUI marker/bin/unit，以真实持久Node/加密SSH credential及生产Controller HTTP发起，仅指定node_release/core/API。Task `2c7aa3863ffaba5ab2431ad6aaeafba3`从202 queued→succeeded/completed，实际Node下载校验/Init/官方checker/Core启动/双服务enable/Agent启动/fresh health/snapshot共15动作。DB/Core均healthy，Node身份正确、原新counter零值可读、唯一管理listener、running_config=null；未创建中心Draft/revision/A/B。匿名不是PM认证下载，安装资产未通过SFTP预置。安装权限/失败停止态重试/counter整行保留/启动后unknown拒重放沿前述真实证据。

随后通过原HTTP显式创建Client、保存Draft、Binding及A/B，再显式Push；Task `5659312535c352080e714ce0ee67500e`终态succeeded/applied，revision `4effb77794a49f1765bf17d406003741`经真实SSH/CLI/UDS/Agent/官方Core完成Apply/限制/策略/记录。Bootstrap并未替用户生成或Push业务；原raw/effective/metadata同owner/counter代码未变。四资产均编译/架构/版本/digest验证，arm64仅构建和选择协议证明，不声称arm64实跑。

PM本地证据在assigned `.local/pm03-1813/`的`public-v0.1.2-proof.json`、`public-v0.1.2-final.json`、`controller/bootstrap-{accepted,terminal}.json`、`controller/push-terminal.json`、`vm/public-postpush-proof.log`；fixture key/DB仅本地。固定代码与实际范围已核，无获准产品债。文档后续提交只同步事实，不改变H的产品树；产品merge、Worker自然final/accept/archive及精确资源终态在Issue终包追加，不预写尚未发生的动作。


### 最终权限读回纠偏 #1815

PM在merge/旧Workeraccept后核最终权限日志，发现公开路径umask077使新CLI实际0700，未满足本task0755；原管理/Push执行事实保留，权限验收遗漏不掩盖。#1813已重新打开。按Supervisor明确授权，原PM负责[唯一最小纠偏task](bootstrap-cli-mode.md)/#1815的新PR和新Worker，旧accepted角色不恢复，旧v0.1.2/assets不变。只修新建CLI显式mode及077回归；新固定H/公共版本在merge/accept前真实HTTP同次断言CLI/Agent/Core0755及config0600，随后整个能力一并收口。


纠偏验收：PR1816固定源码H `618a49fb915d917a04466f7c380045154acd5490`，公共metadata R `6cddcf42c74fa64a3ae4d9ce4bc6100a621cbeb3`，新[v0.1.3正式发行](https://github.com/wcyws/xui-releases/releases/tag/v0.1.3) release402432315。匿名API/manifest/metadata关联验证后，原单一干净Debian实例真实HTTP Task `5d61e4d1f116d11828c5b322b8309f9e` succeeded/completed/managed，同次脚本逐项断言CLI/Agent/Core0755和配置0600、root归属、真实systemd enabled/active及两个--version即时退出。PM在merge/accept前已读取每项输出，fresh健康/管理listener/无业务revision仍成立。相同六资产ID/URL/size/digest转正式保持不变；原Push接续证明复用。本地证据 `.local/pm03-1813/correction1815/`，生命周期终包见Issue1815/1813；两架构构建与单架构实跑边界不变。
