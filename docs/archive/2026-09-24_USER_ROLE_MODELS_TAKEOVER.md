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

按用户先完成优先项的顺序，之后建立独立产品接续协调[#1403](https://github.com/wcyws/xui/issues/1403)。安排限定只读Reviewer判断账本读写之后的真实跨PM依赖，创建指定Sol/max；以实际任务启动回执核model/effort，不把排队当作已运行。Reviewer无仓库写入/产品终验/Worker创建权，完整结论落#1403。后续产品及领域文档由owning PM负责。

## 后继创建待核验

原生Reviewer创建返回 `clientThreadId=client-new-thread:2f52f5ce-f1b1-42ba-a9f4-8bb34c3faa07`，host `remote-ssh-codex-managed:capi`。多次有界等待后，原生list_threads和本机只读state均未取得真实threadId/启动turn；没有失败原因，不能判定模型/额度问题，也不能将请求记为已运行或已完成。无替代Role、重复创建或产品派遣。

[公开待核验回执](https://github.com/wcyws/xui/issues/1403#issuecomment-5806313018)记录原请求；本链[#1403](https://github.com/wcyws/xui/issues/1403)/[Draft #1404](https://github.com/wcyws/xui/pull/1404)仍未完成。后续先只读查询原请求是否已materialize，取得真实task后核最新turn、Sol/max和完全访问，通知其取得本链最新current，再接收原Review结论；禁止因暂无回复新建第二任务。该等待不是上一轮手动停令，也不是产品合同blocker；本任未交接、未归档自身，共享根保留。

## 用户追问工作树初始化

用户原文：

```text
请你检查一下对话, 工作树初始化失败?
```

回读原创建调用为completed/success=true，但只包含clientThreadId，不能证明工作树或正式任务创建成功。随后fresh原生任务列表及本机state仍无该Reviewer；工作树目录也没有本次新增记录。应按“创建未成功、初始化结果待核实”处理，不继续将其称为已确认的正常排队。远端Git可访问、origin/main存在、磁盘空间充足；origin/HEAD引用缺失，但没有原始初始化日志证明其为本次原因，不作推测性修复。App任务卡片的完整错误尚待取得；原请求保留，不创建第二Role。
