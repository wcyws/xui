# 正式接管与Role模型规则统一

## 用户完整原文

```text
你是XUI新正式Supervisor，现在接管并继续最小主线。
从实际assigned cwd/docs/README.md走唯一启动链，完整读取
docs/archive/2026-09-21\\\_USER\\\_LEDGER\\\_CONTINUATION.md，
执行其中“手动继任提示”，并fresh核对#1397最终包、Git/GitHub与Role状态。
前任任务：01a0c1d7-92f4-7252-aaf5-bc37dbb27343。
确认前任自然完成、无活动工作后才归档；共享/work/xui永不回收。
不重复已完成任务，不把上一轮手动收尾当成本轮停令。现在开始。

注意worker没有luna就用terra 一样是max

优先任务:  同步修改所有文档/规则, worker对话采用模型GPT-6-SOL-HIGN,  supervisor使用GPT-6-Astra-HIGH,  其他使用GPT-6-SOL-MAX (如果模型名字不对你矫正一下)
先把优先任务做好了再继续

```

## 生效规则与范围

2026-09-24最新明确优先项：Supervisor `gpt-6-astra` / `high`；Worker `gpt-6-sol` / `high`；Reviewer、PM及其余获准使用的Codex辅助角色 `gpt-6-sol` / `max`。`HIGN`为`high`笔误，模型名与reasoning分别传参。App当前原生创建/继续任务工具列出这两个模型及high/max支持；[官方Astra说明](https://developers.openai.com/api/docs/models/gpt-6-astra)确认Astra/high。公开API目录未列出Sol 6不能覆盖实际Codex主机的可用模型，不将其错改为Sol 5.6。

最新矩阵替代先前默认和Luna→Terra切换要求，不据旧条件扩成Sol失败自动降级。用户原文、已结束任务的实际运行模型和固定验收事实保留。只将12份Worker任务入口的旧模型指令改为引用DELIVERY，领域产品合同、代码和验证证据不变。routes、仓库skill和PR模板原已引用canonical；PM任务模板补充模型/reasoning及实际核验字段，不复制另一张矩阵。该跨领域修改仅按本次用户“所有文档/规则”的模型条款授权，不扩成领域内容维护权。

## Fresh接管证据

- 实际任务 `01a0d130-2963-7610-a746-499389b1ba29`，assigned `/work/xui`；原生App与本轮turn_context核实 `gpt-6-astra` / `high`、`danger-full-access` / `never`。当前Linux用户capi，使用自有HOME/CODEX_HOME与GitHub wcyws认证，sudo能力已核；未切用户或借认证。
- 完整读取唯一启动链、DELIVERY/GITHUB/ZCODE_COLLABORATION、[指定交接专题](2026-09-21_USER_LEDGER_CONTINUATION.md)全部内容及手动继任提示，读取[#1397最终包](https://github.com/wcyws/xui/issues/1397#issuecomment-5770412404)。本轮旧停止不继承，不重做目录整理、入账和读取子片。
- fetch后HEAD/main/origin/main同为 `0f67f4f12552b19b2509c6becdce47c82250f8a4`，工作树干净；#1397 CLOSED/#1398 MERGED，final ae2bbc81与merge全树同2d5fb19d；#1399 CLOSED/#1400 MERGED，final3afebdb3与mergefea02c25全树同17b76f69；#1394/#1396也已MERGED。产品独立验收仍归PM，Supervisor不重跑产品测试。
- 前任 `01a0c1d7-92f4-7252-aaf5-bc37dbb27343` 原生read_thread最新turn `01a0c6eb-b566-78c2-8012-a278b28f45e4` 为completed/error=null，最终包无待返回工作；本机只读状态已是archived=1，原生列表无活动前任。前任Reviewer `01a0c1db` 与PM `01a0c1e0`也已archived=1，无活动下级；没有重复归档、唤醒或恢复已完成Role。共享`/work/xui`保留。
- c002目录/锁/HEAD9dbd7b90与clean、六refs/pm17-preserve以及旧stack/bundle保留；bundle SHA256 `c278e7ac33dd89e35eee698cc56ca3438dff6cbd2994ccc71e8a50521ffa3746`。不广泛prune，不改其他项目或历史stack。

## 文档交付与后继

模型规则唯一文档链[#1401](https://github.com/wcyws/xui/issues/1401)，分支`codex/supervisor-role-models-1401`。本次仅按模型关键词全仓定位，完整核对相关规则段和引用；不是所有领域文档全文审核。无正在工作的下级分支，后继正式Role从合并后的main取得新矩阵并回执实际model/effort。

优先项交付后继续账本之后的最小依赖判断：资格计算、按Client绑定读取、节点限制及执行回报、生产Agent/SSH/polling/store/applied仍有独立缺口；不得用nil/noop、空策略或默认版本拼成已完成链。Zcode在自然调度/等待/收口fresh核公开返回，主线必需provider不投，仍不专门找活或声称后台通知。

验证：本次相关文档244个本地链接目标可达，新DELIVERY锚点存在；12份领域task各仅一个模型规则段变化，原手动交接全文字节不变，产品代码无差异，git diff --check通过。模型残留均归原始表达或已发生运行证据；未声称全局文档全文审核。

## 优先项合并与主线继续

[#1402](https://github.com/wcyws/xui/pull/1402) MERGED、#1401 CLOSED，final `16151d4a0d3a6eacb0412a266b46d3b2606e2b8c`，merge `5db166056e437a763e89e65c398b59066f103cde`；21份文档进入main，fetch后HEAD/main/origin/main一致且干净，唯一模型文档分支已回收。[最终回执](https://github.com/wcyws/xui/issues/1401#issuecomment-5806284264)留证。

按用户先完成优先项的顺序，之后建立独立产品接续协调[#1403](https://github.com/wcyws/xui/issues/1403)。原定由限定只读Reviewer判断账本读写之后的真实跨PM依赖，创建指定Sol/max；以下创建尝试均未取得实际启动证据。Reviewer无仓库写入/产品终验/Worker创建权，完整结论落#1403。后续产品及领域文档由owning PM负责。

## 后继创建失败与连接核验

原生Reviewer创建返回 `clientThreadId=client-new-thread:2f52f5ce-f1b1-42ba-a9f4-8bb34c3faa07`，host `remote-ssh-codex-managed:capi`；调用completed/success=true仅代表请求接收。fresh原生列表和本机state没有真实Reviewer task/turn，工作树无本次新增记录。[最初待核验回执](https://github.com/wcyws/xui/issues/1403#issuecomment-5806313018)与[核查更正](https://github.com/wcyws/xui/issues/1403#issuecomment-5806353142)保留调查范围；现按用户提供的明确报错认定该创建失败，不再称正常排队。

用户原文：

```text
请你检查一下对话, 工作树初始化失败?
```

随后用户提供的完整错误：

```text
[info] Starting worktree creation
[stderr] Codex app-server is not available
```

错误发生在工作树创建流程取得app-server的阶段，Reviewer模型尚未运行。当时远端codex-cli 0.156.1，既有app-server监听本用户控制套接字，既有proxy和本任务仍活动。对原Unix套接字按WebSocket协议执行只读握手（HTTP101）→initialize→thread/read，三步成功，返回当前Supervisor task及/work/xui、active/error=null；没有创建任务或启动第二server，也未重启现有进程。初次按stdio直接送JSON的proxy探测超时，Unix接口的HTTP健康探测为空响应；改用实际WebSocket协议后确认服务可响应，不能把前两次协议不匹配当作daemon故障。

定位边界：桌面工作树创建流程报告app-server不可用，但当时远端服务可响应；未取得能区分客户端连接绑定、主机选择或瞬时连接失效的桌面日志，旧故障原因未获证明。Git仓库/origin/main可读、空间充足；origin/HEAD缺失没有本次因果证据，未修改它。

本链[#1403](https://github.com/wcyws/xui/issues/1403)/[Draft #1404](https://github.com/wcyws/xui/pull/1404)的产品后继尚未启动，原失败请求没有真实task回执。模型优先项#1402保持完成；Supervisor未交接或归档自身，共享根与指定保全资源保持。

## 重启后的一次授权重试

用户原文：

```text
已经重启了再试一次
```

先fresh核原生列表与本机state，原失败请求仍未生成Reviewer。按用户本次明确授权，以同一#1403任务、同一XUI项目及Sol/max/worktree配置重试一次；新请求`client-new-thread:d2d81c4e-f804-4460-9dc5-3e7f3cd321d8`，host `remote-ssh-codex-managed:capi`。当时只得到请求接收回执；用户随后确认相同报错，第二次创建也失败，没有真实Reviewer启动证据，不再自动重试。


## CLI 0.156.1兼容性调查

用户原文：

```text
依然是那个错误, 我建议你去搜索一下这是怎么回事, 我升级了codex CLI 版本到0.156.1, 是否是方式变了
```

用户确认重启后的第二请求仍报相同错误。官方发布记录与本机只读检查：

- [0.156.1发布记录](https://github.com/openai/codex/releases/tag/rust-v0.156.1)仅列Sol/Luna模型目录和切换提示；[#47405改动](https://github.com/openai/codex/pull/47405/files)未修改app-server传输实现。
- [0.156.0发布记录](https://github.com/openai/codex/releases/tag/rust-v0.156.0)包含daemon与worktree调整；[#46498](https://github.com/openai/codex/pull/46498)允许CLI工作树会话使用既有daemon，不能据此认定桌面创建故障的根因。
- 实际`codex app-server --help`仍支持默认stdio、unix与ws监听、daemon和proxy；[官方app-server文档](https://developers.openai.com/codex/app-server)说明Unix控制套接字使用WebSocket。此前直接向proxy发送裸JSON的探测不适用于该传输，现有Desktop daemon/proxy启动形式没有被移除。
- 重启后`codex app-server daemon version`返回`status=running, cliVersion=0.156.1, appServerVersion=0.156.1`；实际进程来自当前npm二进制，不是升级后旧daemon仍驻留。`managedCodexVersion=null`只说明该字段未返回版本，不推翻running与服务版本。
- [公开报告#32524](https://github.com/openai/codex/issues/32524)在0.144.1时代已有同样报错，报告远端服务健康但Desktop错误主机路由/任务映射；是排查线索，未证明本环境同因。[#47495](https://github.com/openai/codex/issues/47495)的0.156.1未启动daemon案例不符合本机running证据，不照搬其启动操作。

调查结论：不能归因为0.156.1取消旧启动方式，也未排除特定Desktop/CLI版本组合问题；缺Desktop About版本和失败时的Desktop连接日志，未证明旧故障根因。该轮未降级、重启服务、改Git配置或再次创建任务。用户随后接受新工作方式，不再要求继续定位旧客户端故障。


## 桌面更新后的授权重试

用户原文：

```text
你再试一次, 我更新了桌面客户端到最新版
```

先核原生列表和本机state，前两请求仍无Reviewer；fresh项目仍为`4326c184-3c25-4e6b-a3d7-6d168f2d6143`、remote capi、Git仓库。按本次授权以原#1403 Reviewer范围、Sol/max、worktree重试一次。`codex_app__create_thread`立即返回：

```text
This app tool is no longer available through dynamic tools. Use the codex_app MCP server. If that server is unavailable on this host, task delegation is unavailable.
```

本次没有返回clientThreadId或taskId，没有进入工作树创建。当时会话ALL_TOOLS只有旧`codex_app__`任务接口，没有`codex_app` MCP任务创建工具；`codex mcp list --json`仅列context7、github、memory、parallel-search、sequential-thinking、serena，未列codex_app。配置列表不代表桌面动态注入的全部能力；结合当时工具注册与明确返回，只能确认该轮没有可调用的桌面MCP创建入口。再次只读查询state没有新task。

本次返回确认旧dynamic创建入口迁移，不能据此断言前两次`app-server is not available`同因。后续已取得并集成[#1406](https://github.com/wcyws/xui/pull/1406)合并版本`7bfbdd95a9d66bf2f62bd221d469fee4c6809e54`（文档final `b175268fc0fec2b36fbf62564b4bf7cf2ee252b8`），今后按[CODEX_ROLE_WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)由创建者分配工作区并直接使用当前用户现有App Server；恢复时显式传turn effort并核实际reasoning。桌面MCP注入或旧UI故障修复均不是采用新方式的前提。本轮仅同步原#1404文档，保持Draft/Open及#1403 Open，账本产品后继尚未开始；不把机制试验或文档集成当作产品完成。
