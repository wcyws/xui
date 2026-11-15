# 正常 System 参数化受控命令模板 — #2250

## 完整能力目标与 owner

管理员在正常 System 选择明确模板及当前 Node、填写参数，核对最终命令（secret 除外）和实际影响，显式确认后单次执行；原 Tasks 显示真实输出、退出或 unknown，同 DB/key 重开可以回看但不重放。实现、接线、必要可运行材料、PM 独立亲验及文档共同构成完整结果，不以 renderer/helper 或自存文本库代替能力。

唯一 integrating PM 为 `PM13-2250`，直属稳定 `SUPERVISOR`；首授权 SUP actual 为 `01a1dde8-f89b-7402-8eba-fb03b5975d61`，当前稳定 parent 已换绑为 `01a1de5c-1d43-7912-9497-4121fc7d3985`（原指令 `sup4148-pm2250-same-task-succession`）。PM 对完整产品实现委任、终验、合并和唯一 Worker 管理负责，职责不转给 SUP。全局优先级与跨 owner 范围归 SUP。 [任务 #2250](https://github.com/wcyws/xui/issues/2250) · [领域 #1076](https://github.com/wcyws/xui/issues/1076) · [SUP #1403](https://github.com/wcyws/xui/issues/1403)

assigned `/work/xui/.worktrees/pm13-command-templates-2250`，唯一分支 `codex/pm13-command-templates-2250`，产品基线 `da4532e722b2c494681972da6e52f35eed3fd9e4`。本文件及 README 的派前提交是启动冻结版本，实际 SHA、请求/result、首 turn 与配置在 #2250 和 SUP 原材料登记，不从文件内预填创建事实。新 PM 配置 `gpt-6.1-sol/max`、never/full，使用 capi 自有 HOME/CODEX_HOME；既有主链明确，首段为领域合同/接口核查，采用默认配置。无 helper/Reviewer。

## 本任首有限区间

**范围：** 完整冻结本能力的用户行为、输入输出、直接依赖、实现/文档逐文件候选路径与最小正常证明；先实际调用最不确定的参数渲染/消费接口，核真实运行条件。首段仅做合同与接口核查，不是产品实施授权。

**结束条件：** 交回首份完整冻结与实际接口结果 checkpoint（或首个真实反证/必需依赖），说明已证、未证、剩余 owner、下一有限区间建议；SUP 在处理 turn 高层核并明确同能力下一段或唯一同任务接续。目标未完成，不 report delivered，不自动进入 Worker 实现或正常运行。

**提前反思：** 范围/权限/资源扩大、完整合同或 ownership 冲突、重要反证、证明材料明显增长、理解漂移/上下文承压。按 DELIVERY 三项依据反思；当前段无冲突的独立工作继续，不能用旧验收或父任务未完无限延长本任。

## 本 Role 用户要求摘要与必读来源

复用是实现选择最高优先：先理解现 XUI/Reference 源码并直接调用或必要移植，只做需求要求的差异；禁止第二执行平台、空 schema/fake provider 和无需求兜底。普通技术自主择优；合同未列每行实现不构成用户审批门槛。真正改变业务、未授权业务删除或跨 owner 冲突才以具体来源/差异/影响交 SUP。保留失败，不能改变封存期望或从输出反造期望。

按 `docs/README.md` 唯一链、USER_REQUIREMENTS、DELIVERY、PM_INDEX→本 PM README 与本文件启动；消息与生命周期取 WORKFLOW 的报告、管理者、创建/交接适用章节，Git 取 GITHUB。首次状态确认原任务、实际 cwd/branch/HEAD、配置、允许路径及本任区间。

完整适用产品正文：PRODUCT 的产品定义、Controller 运行、P0、Task 列表 API ownership、Agent 配置、两层限制/清零、非目标和不可违反边界；ARCHITECTURE 总体（含完整 System 装配单元）、垂直领域/共享内核/适配注册及依赖方向。Function 正文按 catalog 导航核 `C25-F10`、`C25-F11`、`C29-F13`、`C02-F01/F53`、`C05-F04/F05`、`N02-F19/N11-F09/N12-F01` 与实际 Task/Node 注册的直接依赖；API_COMMANDS 的 command-templates 路由、system.command 和原 Task/commands 语义。只取必要完整单元，不递归全 PM 或历史。

现有 #2235 的中心状态/正常 System/直接调用章节、#2041 的完整产品输入执行结果及直接依赖按版本复用；不恢复 accepted PM/W。上级完整选题/源码读取与保全依据为 `/work/xui/.local/supervisor-independent-capability-20261106/manual-resume-20261115/sup4142-closeout/capability-decision.md`，最新有效比较的旧前提已逐项说明，无需再全局重选。

## 首合同：模板目录、参数和用户结果

本首合同采用两个固定内置模板，版本均为 `1`。目录由当前 Controller 的 C25-F10 直接提供；管理员不上传脚本、管理模板文件或把 #2235 文本记录变成模板。它们覆盖 System 的准确系统日志读取和带一次性账号参数的 HTTPS 状态读取，不新增系统修改业务。

| ID / 名称 | 必填参数，均无默认值 | 最终行为及输出 |
|---|---|---|
| `journal-unit` / 读取准确服务日志 | `unit`：一个完整、准确的 `.service` ID，复用现 `CleanupSelection.Valid` 的单 service 身份规则；不接受路径、通配或空实例。`lines`：十进制字符串 1–200，无前导零 | 在所选 Node 非交互读取最近 N 条日志；原 stdout/stderr 和真实退出分别回原 Task。无日志仍按 journalctl 的实际结果显示，不宣称服务存在或运行 |
| `https-basic-status` / 读取 HTTPS 状态 | `url`：公开的绝对 HTTPS URL，有 host、无 userinfo。`username`：公开、非空 UTF-8，无冒号及 ASCII 控制字符。`password`：secret，非空 UTF-8，无 ASCII 控制字符；引号、反斜杠、空格和非 ASCII 原值保留，不 trim | 从所选 Node 向该 URL 发一次 Basic-auth GET；核验正常 TLS 信任、不跟随重定向，连接/总时限 10/30 秒。只返回 curl 的真实 HTTP 状态码和真实进程退出；响应正文/headers 不输出。HTTP 401 与 curl 退出 0 分列，不能把进程成功说成认证成功 |

参数集合必须恰好匹配所选模板，值均为 non-null string；缺失、额外字段、重复 JSON 字段、错误类型及尾值拒绝。复用原 common 请求大小和错误信封，不新增参数平台或额外理论限制。URL 按原字符串消费和显示，解析仅核上述 HTTP 输入边界，不悄悄规范化。password 不做复杂度要求。

`journal-unit` 最终命令为 `journalctl --no-pager --output=cat --unit=<quoted unit> --lines=<canonical lines>`；准确 unit 直接复用同包 `cleanupQuote` 的 POSIX 引号函数，不调用服务清理流程。

`https-basic-status` 的完整固定 shell 为：

~~~sh
curl -q --config - --basic --request GET --proto '=https' --silent --output /dev/null --write-out '%{http_code}\n' --connect-timeout 10 --max-time 30 2>/dev/null
rc=$?
if [ "$rc" -ne 0 ]; then printf 'HTTPS request exited %s\n' "$rc" >&2; fi
exit "$rc"
~~~

stdin 是 curl 配置两行 `url = "<escaped URL>"`、`user = "<escaped username:password>"`。直接调用 Go `text/template` 的 `missingkey=error`；配置值按 curl 的双引号语法转义反斜杠和双引号。输入不进入 shell 插值，`-q` 为第一个参数，禁用额外 .curlrc。固定 stderr 只含实际退出整数；禁止 curl verbose/debug、响应正文/headers 或配置诊断进入公开结果。HTTP 状态本身是本模板选择的真实输出边界；此规则不缩减 F11 任意命令的完整双流。

公开渲染先从类型化参数排除 password 原值，以 `<secret>` 替代，再调用同一 renderer；不得对执行串或日志做原值 ReplaceAll 冒秘密保全。最终确认完整展示公开命令、公开 stdin、Node 的当前 alias/ID/host/SSH port/账号、模板 ID/version 和下述影响。目录元数据不带用户值。

**影响确认：** journal 模板只读所选服务日志；HTTPS 模板说明请求由该 Node 发往所示公开 URL，Basic 凭据将交给该 HTTPS 目标，返回状态及进程退出，正文不显示；两者无系统安装、重启、清理、tuning 或 Core/Draft 写入。执行身份为现 SSH 账号，经现 CLI/UDS 交给 root Agent；不加 sudo 或偷偷改服务账号。缺 journalctl/curl、Node CLI/Agent 或 root 权限如实报错；没有实际子命令退出证据时为 unknown，不能自动安装或退回明文 F11。

## 正常 System 和 API

初始模板、Node 和参数均无执行选择。目录来自当前 ApiClient；用户明确选模板和当前保存 Node、填写参数后点击核对，取得公开 preview，再明确 Confirm。Cancel、参数编辑（包括改回同值）、模板/source/Node/list 换代、重新读取、其他 System 操作和 unmount 均使旧确认失效。复用 SystemPage 当前统一 pending ref 和读取 generation，所有现有确认互相失效；迟到的 preview/202 必须匹配本次 source、读取代、模板/version、Node 和参数代。只补本能力的边界测试，不复活原八操作全矩阵。

preview 不创建 Task、不启动 SSH。Cancel 零 run/Task/执行；最终按钮到实际请求 settle 期间全页共享执行锁，一次 Confirm 只 POST 一次 run。secret 仅留当前输入/确认闭包，Cancel、source/Node/template 改变、unmount 和 run settle 后清除引用与输入，不进 localStorage/sessionStorage 或错误详情。普通网页关闭不取消已接受 Task。

C02-F01 新增三条薄领域路由，沿原 common request_id/no-store/envelope：

| 路由 | 输入 | 输出与副作用 |
|---|---|---|
| GET `/api/v1/system/command-templates` | bodyless/queryless | 200 `{templates:[...]}`；每项恰 `id/version/name/parameters/effect/output_policy`，参数项恰 `name/label/type/required/secret/help`；type 为 string/integer。固定上述两项，零 Node/Task/SSH |
| POST `/api/v1/nodes/{id}/command-templates/{template}/preview` | 恰 `{template_version:"1",params:{...}}`，版本与当前目录准确匹配 | Node.Get + 参数验证 + 纯 renderer；200 恰 `node_id/template_id/template_version/params/display_command/display_stdin/effect/output_policy`。params 是公开参数投影；journal 的 display_stdin 为空字符串，HTTPS 为 masked 配置。零 Task/admission/SSH |
| POST `/api/v1/nodes/{id}/command-templates/{template}/run` | 与 preview 同一精确 body，重新核版本/Node/参数 | 原 202/no-store 的 queued 九字段 Task，kind `node.command.template`，node_id 匹配。C25-F10 只接受一次本进程 admission；202 只证明接受 |

版本是固定目录的版本一致性检查，无 preview token、通用 CAS、持久执行许可或二次配置源。原 `RunCommandTemplate(nodeID, templateID, params)` 的参数化职责保留，preview/目录是同一完整 Function 的附属接口。REST/mock/unavailable 三套 ApiClient 同步三方法；mock/unavailable 返回真实 unavailable，不伪造目录或成功。

202 后只连接原 Task/Tasks 页面；用户看真实日志和领域结果，不能从按钮、HTTP 202 或 runner 状态推断成功。新的明确用户操作可以创建新 Task，刷新、页面恢复和未知结果均不自动重试。

## 已亲读的真实 provider–consumer 与必要 Node 接线

核查基于产品 `da4532e7` 和首授权 `60114a64`，定义、注册与调用分别取证，未把计划接口当 provider。

| 完整单元 / 源码 | 当前事实 | 最小完整接线 |
|---|---|---|
| PRODUCT 的 Task API ownership；ARCH 的 System 装配单元；C02-F01/C29-F13 | SystemPage→REST→领域服务→原 Task/Dispatcher/Feedback/Tasks 已运行；router 当前 105 条。templates 尚无生产 provider/consumer | 同原构造根装配新服务、kind、三路由和 System panel；预计 108 条须未来实测 |
| C25-F10 / API_COMMANDS command-templates 与 system.command 单元 | calls 目前写 C05-F05；API 明确“中心解析模板后复用 system.command”。源码没有 RunCommandTemplate 或 system.command 注册 | 保留 system.command 约定，不能删掉 Node 原语或冒实现已交；用现 C05-F04 的 stdin 完成传输 |
| C25-F11 `systemops/custom_command.go` / `custom_command_output.go` | 原 command 全文进入 Task payload；一次性 admission、单 Dispatcher、RunStream、原 UTF-8 双流生产者和 Feedback 已接 | 复用 admission/Task/输出生产者的现有结构和直接可调用 helper；新服务只保存公开投影，不能调用 F11 明文入口来带 secret |
| C05-F04 `sshtransport/run.go` / C05-F05 `run_stream.go` | Run 接受 stdin[]byte，诊断只记 command_name；RunStream 无 stdin | 使用同 ConnectionManager/原认证与 host trust 的 Run，不新增 SSH 签名、owner 或平台。C25-F10→C05-F04 明确替换该 planned call；F11 保持 RunStream |
| `cmd/xnode/snapshot.go` 的 forwardCommand；`internal/contracts/command/command.go`；`ipc/common/handle_command.go`/registry | command.xui/v1 + request_id、NDJSON 单一 response，成功/失败可有领域 data；没有流帧。CLI 已核 request_id 并保响应。Agent RunAgent 用同 DB identity 构造唯一 registry，尚无 system.command | 新 `xnode system command --json` 直接复用 forwardCommand，stdin→原信封→同 UDS registry→N02-F19→N11-F09；不改通用 framing/response，不新增 streaming |
| N02-F19/N11-F09 | catalog 为 command/stdin、root 非交互；两个 provider 目录尚不存在。标准 bootstrap 的 ServiceUser 是 root，其他部署不能据此假定 root | N02-F19 薄验证/注册适配，N11-F09 用现 Node ID 和实际 EUID 核 root，标准 /bin/sh -c 与 stdin，一次进程，完整分离输出/真实退出或 unknown |
| `contracts/task/log.go` / `migrations/controller/tasks/migrations.go` | ValidInput 的闭合 source 没有 node.command.template；首真实调用返回 false。SQL source 为 TEXT，无对应 SQL allowlist | 原 source 常量/ValidInput 添加一个 source；原 Feedback/库/SSE/Tasks 通用 string 直接消费，不迁移 DB |
| N11-F09→N12-F01 / N12-F01 完整单元 | catalog 声称调用 PM09 AppendEvent(type,payload)→sequence；当前 node/events 只有现 runtime/recovery 单元，没有该 provider；职责写 quota/reset/restart/cert/deploy | **SUP 已决：不作本题执行前置**，原中心 Task/TaskLog 持久闭环，N12 独立未交；真实实现后按下述来源一致同步对应字段/边，首段 catalog 仍只读 |

新的领域请求 DTO 放 `internal/contracts/systemops/command.go`，不把领域字段塞进通用 command contract：
- request 恰 `node_id/task_id/command/stdin`；node_id 是现 Meta 身份，task_id 为当前外层 Task ID，command 是固定模板最终 shell，stdin[]byte 是私有配置（journal 为空）。
- data 恰 `node_id/task_id/started/stdout/stderr/exit_code/output_complete/error_code`，stdout/stderr 为分离 bytes，exit_code 为 nullable integer，其余为安全 typed 字段。
- Node 核本机 ID 和精确 schema，Task ID 只校验非空合法 opaque 形状并原样关联，不查或新建 Node Task 授权库。CLI 用原 request_id 关联；中心只采匹配 Node/Task 的领域 data，不能把 CLI 的退出或 wire/诊断当成模板命令退出/stdout。
- 传输固定 CLI `/opt/xui/bin/xnode system command --json`；整个领域 JSON 经 SSH stdin 传入。secret 不在 shell argv、通用 error/context 或 response data。
- Node 返回完整单一结果后，中心直接复用 UTF-8 输出生产者→C06-F05。日志在 Node 完成后写入，不承诺实时逐字流；原 Tasks 仍正常 SSE/持久回看。

**直属 SUP 已决的 N12 处置（2026-11-15）：** 真实差异来源为 FUNCTION_CONTRACTS 的 N11-F09 Calls、N12-F01 Owner/Responsibility/Output，以及 active_call_edges 的 N11-F09→N12-F01：provider 不存在且跨 PM09。稳定 SUP 高层核 checkpoint4145 后批准本题采用原中心 Task/TaskLog 持久闭环，该 planned Node event edge 不作为 #2250 执行前置；两个只读模板不承诺 quota/reset/restart/cert/deploy 事件，N12-F01 保 PM09 独立未交，不增事件平台、不删业务代码。真实实现后只同步 N11-F09 Calls、N12-F01 Caller / actor 与对应 CSV edge，以及实际 C25 调用；原其他边/PM09职责/输出不动。决定完整来源 `/work/xui/.local/supervisor-independent-capability-20261106/manual-resume-20261115/sup4145-closeout/checkpoint-decision.md`，已亲读全文，SHA256 `4f7a3057ef4fc8dd90fa32ff0dc94788757386c3672350ea926117abe3518a4e`。当前仅交清决定，shared catalog/产品仍只读，下一实施区间/allowlist/资源由换绑后的稳定 SUP 明确。

## secret、Task 状态及同库重开

执行原值仅在当前 run 的请求、不可变一次性 admission、SSH stdin/CLI/UDS 和本次 Node 子进程内存使用。Task 持久 payload 恰 `node_id/template_id/template_version/params/display_command/display_stdin/effect/output_policy/outcome/exit_code/output_complete/error_code`；params 排除 password 字段，display_stdin 使用 marker，其他字段为公开投影或固定安全值。元数据、202、GET/SSE/DOM、系统日志、TaskLog、Task payload/SQLite 和 restart 输入不存原 password、私有 stdin 或可恢复凭据；不存真实 password 的 hash，不做日志搜索替换。普通公开 URL/username 按其明确的公开字段保存，不承诺清洗与本参数无关的系统日志。

状态与证据分开：
- queued：原 CreateTask 与不可变 admission 在 Dispatcher 的同一接受锁内完成，退出 null、output_complete=false。执行只受进程 ctx 控制，网页关闭不取消。
- running：TaskRunner/Feedback 记录开始，只 LoadAndDelete 一次 admission；无 admission 的旧 Task 不执行。
- completed / failed：只有匹配的实际 Node 子进程非负退出整数才填写 exit_code，0 为 completed、非0 为 failed。Node 已收齐 stdout/stderr 且中心全部日志/领域结果实际写入，才 output_complete=true；非0 也可具有真实完整输出，不能沿用 SSH CLI exit 冒子命令 exit。
- 退出缺失/信号/传输中断/领域信封不匹配为 unknown，exit_code=null，output_complete=false，保留实际已经收到并提交的命令输出；不把 wire 片段充成输出。权限/工具启动前的明确拒绝为 failed、exit null，并给固定 error_code，不能假称已执行。
- Feedback/结果写入失败保原提交前缀和实际首错误，不补写假成功、不重放来凑输出。原 runner 终态与领域执行事实各自保存；unknown 对应失败 Task，不能变成 exit 0。

新服务的 RecoverInterrupted 在同原启动序列、Dispatcher.Start 之前将本 kind 的旧 queued/running 分类为 failed/unknown，保原安全输入和已提交日志；不恢复 secret、不从 payload 重建授权或 Node 调用。原 terminal 不改。不同 PID、同 DB/key 和新 browser 从原 Task GET/SSE/SQL/DOM 回看，真实 fixture 请求次数保持；模板执行不改独立 Draft/Binding/A-B/history/credentials/host trust、Node identity 或其他 Task。

本能力没有 Node 持久 dedup/第二队列/缓存/事务重放库；既有进程 Dispatcher + 一次性 admission 就是一次接受的一次执行来源。Node 断连后可能仍完成，UI 必须保 unknown，不能自动创建第二次请求。

## 首次实际接口结果和来源

PM 的新公开 dummy 与完整手写独立 expected 于 `2026-11-15T08:02:32Z` 封存后执行；不读取旧 oracle、输出或个人私料。唯一一次 `go run -mod=readonly` 于 `08:04:22–08:04:31Z` 调用 Go1.25 text/template→/bin/sh→真实 curl8.5 stdin→loopback Basic-auth receiver。receiver 比较独立的 username/password/GET/path，并故意回应含 URL-escaped/quoted dummy 的正文。

结果：13 项断言均 true；准确消费 UTF-8/单双引号/反斜杠/literal shell substitution 文本，1 次请求，stdout `200\n`、stderr 空、exit 0；公开 config 的完整 bytes 与封存预期一致，missing key 拒绝且零追加执行。真实当前 Task 类型的公开序列化无 password 原值/字段，当前新 TaskLog source **被拒绝**。这是源码接线反证，不是已支持新 source。

原材料根 `/work/xui/.worktrees/pm13-command-templates-2250/.local/command-templates/interval-01-20261115/`：
- `preflight.json`：原请求/result、实配置/绑定/初始完整空 queue 与取得的文档版本；`git-fetch-first.txt` 保首次网络失败及唯一有界 HTTP/1.1 follow-up。
- `first-interface/input.json` SHA256 `1d1f085e8b35c16d14eb88f7f7599d31ece2bf30456f842f27c433ea85a541e8`；`expected.json` SHA256 `0954a5ddf8e904573d5e02587e9e905170962150402cb3b7e481e1a61da27fdd`，均 0444，原件不改。
- `seal.json/probe.go/first.stdout.json/first.stderr.txt/first.receipt.json` 保唯一调用、原输出、源/hash/退出及边界。seal 的 run_count=0 是执行前事实；实际 receipt 的 run_count=1。不 rerun 或修改 expected。
- `reference-current/receipt.json`：本人 11-15 fresh 上游 SHA 与四个相关 1Panel 文件；`final-file-candidates.json` 逐文件存在性/只读源 hash；安全短证据和下一接续点写 `checkpoint.md`。

**已证范围：** renderer、curl 配置 quoting、私有 stdin 的真实本地消费、公开投影，以及当前原 TaskLog 校验接口。**未证：** 产品 GET/preview/run、真实生产 Node/CLI/UDS、HTTPS/TLS、浏览器/SSH、SQLite 持久边界及同 DB/key normal。首 probe 用 HTTP loopback、较短 shell 只核消费接口，未运行本合同新增 HTTPS/固定 stderr 生产选项；不得把局部 PASS 升为完整能力。

亲读的固定/fresh 源、许可证、直接复用和排除理由见 [本题 Reference](../REFERENCE_NOTES.md#2250-参数化受控命令模板的实际来源与取舍)。

## 后续产品与材料逐文件候选

以下是 **下一段候选，不是本首段写入许可**。产品、材料、文档共同属于一项完整 W 结果。现存/新增已用真实文件核对；无 go.mod/go.sum、DB migration 或原 F11/SSH/Task store 业务修改。

| 产品文件 | 当前 | 用途 |
|---|---|---|
| `internal/controller/systemops/command_templates.go` | 新 | 两项目录/类型化验证、私有与公开渲染、Run/HandleTask/RecoverInterrupted；复用原 Task/反馈/输出 helper |
| `internal/controller/systemops/command_templates_test.go` | 新 | 独立 expected 的 quoting/secret 投影、一次 admission、退出/unknown、反馈失败与不重放 |
| `internal/controller/httpapi/systemops/command_templates.go` | 新 | 三条薄 adapter，严格 body/公开响应/202 |
| `internal/controller/httpapi/systemops/command_templates_test.go` | 新 | preview 零执行、严格参数、secret 不入错误/202、run 一次接受 |
| `internal/contracts/systemops/command.go` | 新 | request/result 领域 DTO 与合法安全形状 |
| `internal/node/systemops/custom_command.go` | 新 | 实际 root 非交互 /bin/sh、stdin、分流、真实退出/unknown |
| `internal/node/systemops/custom_command_test.go` | 新 | 本机实际 shell/stdin/非0/信号，禁止 fake 退出 |
| `internal/node/ipc/systemops/custom_command.go` | 新 | N02-F19 薄 handler，精确解码/NodeID/TaskID/安全 data |
| `internal/node/ipc/systemops/custom_command_test.go` | 新 | 一次 dispatch、目标/信封错误、原 cause 与安全 projection |
| `internal/node/agent/run.go` | 现存 | 同 Node identity、同 registry 注册 system.command provider |
| `internal/node/agent/system_command_integration_test.go` | 新 | 真实 registry/UDS consumer 链，非额外 Agent owner |
| `cmd/xnode/version.go` | 现存 | 原 dispatch 增 system 子命令 |
| `cmd/xnode/system.go` | 新 | private stdin→现 forwardCommand→原响应，失败保 data |
| `cmd/xnode/system_test.go` | 新 | 真 UDS 请求/响应关联、child exit 与 CLI exit 分离 |
| `internal/controller/app/controller.go` | 现存 | 同 stores/ConnectionManager/TaskRunner 装配和 register kind、注入三 API |
| `internal/controller/app/start_controller.go` | 现存 | 新 kind 中断分类先于原 Dispatcher.Start |
| `internal/controller/app/command_templates_production_test.go` | 新 | normal 材料 fresh seed、真实 app/router/Task 公开持久链 |
| `internal/controller/httpapi/router.go` | 现存 | 三路由/provider/实际路由计数 |
| `internal/controller/httpapi/router_test.go` | 现存 | 原构造根注册验证 |
| `internal/contracts/task/log.go` | 现存 | 只增 node.command.template source |
| `internal/controller/tasks/feedback_test.go` | 现存 | 新合法 source 经原 Feedback/SQLite 接受，现 closed-source 拒绝边界保留 |
| `web/src/api/ApiClient.ts` | 现存 | 三个明确模板方法 |
| `web/src/api/types.ts` | 现存 | catalog/preview/参数和安全 result 类型 |
| `web/src/api/restApiClient.ts` | 现存 | 当前 REST consumer/形状检查/真实错误 |
| `web/src/api/mockApiClient.ts` | 现存 | 三方法 unavailable |
| `web/src/api/unavailableApiClient.ts` | 现存 | 三方法 unavailable |
| `web/src/pages/SystemPage.tsx` | 现存 | 原 source/Node/代/pending/互斥确认与新 panel 接线 |
| `web/src/features/system/CommandTemplatesPanel.tsx` | 新 | 明确目录/参数、password 输入、公开最终命令/影响/Cancel/Confirm/原 Task link |
| `web/tests/CommandTemplatesPanel.component.test.mjs` | 新 | 用户选择/secret 不进 DOM/编辑失效/一 Confirm |
| `web/tests/SystemPage.component.test.mjs` | 现存 | 新确认与当前共享 pending/source/Node ABA，不扩旧全部矩阵 |
| `web/tests/restApiClient.contract.test.mjs` | 现存 | 三方法/精确参数/公开 accepted/错误 |

| 完整可运行材料文件，均新增 | 用途与原材料复用 |
|---|---|
| `tools/pm13-command-templates/run.py` | 外部独立输入、fresh run/DB/key、原 normalbuild/生产 Controller、真实 Node/SSH/CLI/UDS/Agent、重开和停止收据；参考现公开 pm13-custom-command/run.py 的 build/seed/start/SQL=GET=SSE=DOM 方法，不执行旧入口或读旧 profile/oracle |
| `tools/pm13-command-templates/browser.mjs` | 正常 System 操作及 Tasks；复用现公开 browser.mjs 的真实 Playwright 操作方式，改为 schema 投影后记录 POST，不把原 raw body 捕获用于 secret |
| `tools/pm13-command-templates/https-fixture.go` | 真实 TLS/Basic-auth status/故意含 transformed dummy 正文的独立消费者；记录请求次数及 match，支持有界 hold，非模板 executor/provider |
| `tools/pm13-command-templates/example-input.json` | W 新公开 dummy 的独立完整输入/expected 示例，非认证 profile，不供 PM当自己的 oracle |
| `tools/pm13-command-templates/README.md` | 一条正常运行入口、环境/参数/预封输入、证据/首失败保全、同库 key 使用与逐项清理 |

原公开 run.py 顶层立即运行并读取固定认证 profile、旧 browser 记录 raw POST，故不直接 import/调用；只复用已理解的必要材料方法并保持来源。新入口使用下一段获准的资源和当前本人认证入口，不复制旧个人例外。TLS fixture 必须真受信/验证，不用 -k/fake server response 冒生产证明；证书/授权配置准备只在获准 normal 区间，首段不动 Node。

## 后续文档和 catalog 字段候选

均为下一段由 SUP 划 allowlist 的候选。PM13 原 task/current/Reference 同结果维护；其他 owner 文档由 integrating PM 明确交清，shared current/catalog 仍由 SUP 控制，不能靠 branch 自动同步。

| 文档文件 | 本题精确内容 |
|---|---|
| `docs/pm/PM13/workers/command-templates.md` | 本完整合同、真实实现/接线/运行材料、W/PM独验结果和区间/下一接续点 |
| `docs/pm/PM13/README.md` | #2250 当前状态和原任务索引；#2235/#2041仍按原版本 |
| `docs/pm/PM13/REFERENCE_NOTES.md` | 本题实际采用源、pin/hash/license、最小差异和反证 |
| `docs/pm/PM00/README.md` | 实际新 Task kind/source、单构造根/三路由与实测计数，无新迁移 |
| `docs/pm/PM01/README.md` | 同 Agent registry/CLI/UDS 的 system.command 实际 provider，root/一次执行/结果边界 |
| `docs/pm/PM16/README.md` | 当前正常 System 新目录/参数/公开确认/原 Tasks consumer |
| `docs/pm/PM16/WEB.md` | System/API 三方法、当前互斥与 secret 输入/输出边界、templates 缺口改为实际交付 |
| `docs/core/PRODUCT.md` | Task ownership/System 能力单元追加本题明确模板结果，保部署/非目标 |
| `docs/core/ARCHITECTURE.md` | System 构造根、新 kind 与现 CLI/UDS/provider 的实际装配 |
| `docs/core/STATUS.md` | 仅在真实完成后改本能力 gap/current owner/evidence，由 SUP 写 |
| `docs/core/DELIVERY_STAGES.md` | 当前 System→Task→Node templates 主链交付状态，由 SUP 核 |
| `docs/core/REFERENCES.md` | 本题直接 XUI/Go/curl、1Panel/OliveTin 取舍入口 |
| `docs/catalog/reference_manifest.yaml` | 相关 Reference adopted/rejected/evidence/source version 字段，不扩新外部依赖 |
| `docs/catalog/API_COMMANDS.md` | 三路由/精确输入投影/202；system.command 原约定、stdin/领域 data/真实子进程退出 |
| `docs/catalog/active_function_ownership.csv` | 下表逐 ID 原位同步 fields；points/owner 不变 |
| `docs/catalog/FUNCTION_CONTRACTS.md` | 同一行对应 Input/Output/Responsibility/State/Caller/Calls/Paths/Result/Test/active task 正文同步 |
| `docs/catalog/active_call_edges.csv` | 对应真实调用边同步，不制造 provider 或只改一份目录 |

| Function ID | CSV 具体字段候选 / 对应正文 |
|---|---|
| C25-F10 | name 保参数化职责；input/output/responsibility/state_contract/debug_event/test/paths/active_owned_paths/active_worker_task；calls 明确 C05-F04、C01-F07/F34、C06-F01/F04/F05；called_by_or_actor 增 C06-F03，保 C02-F01 |
| C02-F01 | input/output/state_contract/test/paths/active_worker_task 加三路由、新 service 注入和真实计数；calls 保 C25-F10 |
| C29-F13 | input/output/responsibility/state_contract/debug_event/test/paths/active_worker_task 加本 panel、三 API、确认/secret/shared pending/Tasks。当前 CSV 比正文多 NodeDDPanel 路径是既有差异，本题不顺带修旧矩阵 |
| N02-F19 | input/output/responsibility/state_contract/debug_event/test/paths/active_owned_paths/active_worker_task 明确 command/stdin/身份/Task/原 wire；calls 保 N11-F09、caller 保 N02-F03 |
| N11-F09 | name/input/output/responsibility/state_contract/debug_event/test/paths/active_owned_paths/active_worker_task 明确 ctx/command/stdin、实际 root/分流/exit/unknown；真实实现后按 SUP 已决处置移除本题 N12-F01 planned calls |
| N02-F03 / N01-F03 | input/output/state_contract/paths/active_worker_task 对应原 dispatcher 与 RunAgent 注册；不改通用 framing、原 runtime owner/配置或其他 command 行为 |
| C05-F04 / C05-F05 | called_by_or_actor + active_worker_task：F04 加 C25-F10，F05 移除原 planned C25-F10；两现 provider 代码不改 |
| C01-F07 / C01-F34 / C06-F01/F04/F05 | called_by_or_actor/active_worker_task 增实际 C25-F10 caller；原 repo/Task/Feedback 输入输出保持 |
| C06-F03 | calls/active_worker_task 加真实新 kind handler C25-F10；不增加第二 Dispatcher |
| N12-F01 | 真实实现后按上述 SUP 来源仅移除 N11-F09 的 called_by_or_actor/对应 edge；保独立未交能力及 PM09职责/输出/provider/owner，其他 caller 不动 |

调用边候选与上表一致：保 C02-F01→C25-F10、N02-F03→N02-F19→N11-F09；C25-F10→C05-F05 换为 F04，追加真实 Node.Get/Task创建/反馈/旧Task查询与 C06-F03→C25-F10。N11-F09→N12-F01 按上述 SUP 已决来源在真实实现后仅一致移除该 planned 关系，保 PM09 独立未交及其他边；当前不改 catalog。C02-F01 input/output 的 Markdown `\\|` 与 CSV 的 `|` 已核为转义差异，不当业务冲突。无新 Function ID、ownership points 或 owner 迁移。

## 单一 W 完整交付和 PM 不同输入亲验安排

下一段经 SUP 明确权限/依赖后，由本人 PM 委任 **一个完整 W** 交两模板、真实全链、必要材料和相关文档，不把 renderer、Node 接线、前端或 normal 拆成互等的研究任务。W 使用自己的新公开 `Juniper-2250-W` fixture/账号/secret，PM 使用独立 `Cedar-2250-PM`；完整值、URL/准确 unit/lines/公开显示 bytes/逐流结果/退出/次数/状态保全在各自首次运行前独立封存。PM 不读 W 的 author/oracle/seals/private DB-key/config/截图，W报告和代码/公开可运行入口用于判定可验，不替代 PM自己的 expected。

最小完整正常安排：
1. 各自新 normal build、fresh非空 DB/key、新 Controller PID/browser；真实生产 xnode/xnode-agent 在 SUP 指定 Node 与现 auth/trust/AgentConfig 正常启动。W/PM证据分根，不改旧根。提供准确 journal fixture unit 和真受信 HTTPS Basic-auth receiver；预先独立准备输入及完整公共显示、真实输出/退出、请求次数和独立状态预期。
2. 正常嵌入 SPA 选择模板/Node/参数，核完整公开最终 shell/stdin/影响且 DOM 不含 password；preview 与 Cancel 零 run/Task/SSH/fixture 请求。参数/Node/source 换代使确认失效，Confirm 只一次202/原 Task/真实 Node消费。
3. journal 使用已知独立日志条数/内容；HTTPS 正确新参数实际200且故意含 transformed dummy正文仍不输出。错误认证实际401与 curl exit0分列；一个拒绝连接 case 真实 curl非0/000和固定安全stderr，不能用 fake退出。参数错误/missing key零执行。原 TaskLog/SQL=GET=SSE=DOM 对本题结果完整对应。
4. 一个真实在途 held HTTPS 请求做有界断连/Controller退出，保实际收到结果或 unknown；另一个同 kind queued Task 用原 Dispatcher排队并在旧进程退出后不执行。收据记录 running/queued前态、Node实际请求次数/进程退出和新Controller分类，不造unknown。关浏览器不视作后台取消，未知不重试。
5. 同 DB/key新Controller/PID与每次新browser从原Tasks回看terminal/unknown/原已提交日志，fixture次数保持。完整原非空独立 schema/rows/BLOB前后比较保护Draft/Binding/A-B/history/credentials/host trust/identity；只看本新增链必要保全，不扩旧业务操作矩阵。新Task公开投影/日志/新库实际持久结果核secret原值及其JSON/config/Base64变体不泄漏，不借扫描代替消费/输出证明。
6. 首失败、expected、input、run根、失败输出、build/环境/SQL和清理原件保留；不修改expected凑绿、不自动第二修正run。停止本runController/browser/fixture/匹配Node子进程，逐项恢复获准fixture/CA变更并交writer收据。真实provider故障以原反证交PM，由PM作有限修正/复验决定；资源/业务/owner扩大交SUP。

提供者/权限：代码/材料由下一完整W，终验由本人不同输入；normal Node writer 和资源范围由 SUP 下一有限区间另明确。本首段 VM23 custody仍 SUP、writer=null，VM22/NAS不动，没有正常运行或远端授权。材料能运行/exit0不是产品验收，W完成不是PM终验，PM终验不是SUP完整能力accept。

## 本任恢复自查、checkpoint 和下一接续点

首个业务动作前已核创建者原 scope/end_condition/review_triggers，与用户本任区间一致；不重建 Role/request。原创建入口仍为上级 `sup4142-closeout/pm2250-request.json` 与 `pm2250-result.json`。本人实际 thread `01a1de27-ab6f-7321-935b-03e1d3678749`，直属实际 SUP `01a1dde8-f89b-7402-8eba-fb03b5975d61`；初始完整 inbox/outbox/instructions 为空，capi自有 UID/HOME/CODEX_HOME、assigned HEAD/branch、gpt-6.1-sol/max、approval never/full 已 fresh 核，版本收据见 preflight。

本次触发为上下文恢复及首接口返回后完成冻结。区间和owner未变，复用原授权，只续到三PM文档提交/push、#2250/#1076本题更新及直属checkpoint：
- 连续性收益：刚核的 curl私有stdin/公开投影、原明文Task与Node unary wire直接决定这份完整合同；当前完成事实/差异/候选路径一并交清可避免交接拆断首证据与接线判断。
- 上下文可靠：仍只三PM文档/自有local写入；首执行已封且仅一次；产品/Node/UI/SQLite normal未证，当时 N12跨owner待SUP明确，无Worker或远端writer；未混入旧accepted/private材料。
- 失效点：本checkpoint交回即结束此续任依据。下一段实施、W或normal必须取得直属SUP明确有限区间；新业务/权限/owner冲突、重要首失败、材料明显增长或理解漂移提前转直属链反思，不用目标未完无限延长。

checkpoint 附本 Task、精确提交/Issue和安全短证据 `checkpoint.md`；完整目标仍未完成，报告用 checkpoint，**不 report delivered**。直属SUP已高层核两个模板、完整W/PM不同输入安排及首局部接口，并作上述 N12 决定；未产品accept、未授下一实施区间。稳定SUP选择同Role唯一自动继任，换绑后的稳定parent负责明确同能力下一有限区间或原任务PM接续；不读取上级私turn、不自行联系W/accepted链。普通 receipt/handle 不作为扩段许可。

实际首结果已于 2026-11-15 发 `checkpoint 4145` 给直属稳定 SUP；完整冻结 `4381c444083012009e71ab4261a78071d21c6fb7` 和仅加回执的 `7a453c918c41e56edeae73c182659b0628db030c` 已 push，#2250/#1076 本题已更新。原通知 queued 收据在本树 `.local/command-templates/interval-01-20261115/checkpoint-report.json`，原 queue/版本在同根 `checkpoint-verification.json`。后续指令 `sup4145-n12-decision-and-same-role-succession` 明确上述高层核/N12决定/SUP唯一继任；决定取得版本见同根 `sup4145-decision-acquisition.json`，不将高层核当产品accept。

**到界自查与已执行接续：** 首合同/唯一局部接口已全封，无在途产品执行/验证、子链或远端writer要本turn延续；原续任收益止于首checkpoint。下一 Node provider、完整W实现接线/材料与正常资源区间尚未开始，不会拆断当前执行链。完整冻结和已决来源已可直接交同Role fresh PM，不能仅因目标未完或能复述事实而扩段；本PM选择唯一同任务自动接续，已向稳定parent登记 `decision 4148`。原Role `PM13-2250`、#2250/1076、assigned/branch及完整目标均保留，不重建能力或自建第二PM。登记原result为本树 `.local/command-templates/interval-01-20261115/handoff-request-result.json`；证据为同根 `decision-closeout.md`，继任 actual/result 仍由parent创建并提供，不猜或重复创建。当前只完成已决三文档/Issue/回执和交清；下一供者是换绑后的稳定SUP，恢复动作是原创建权安排唯一PM及同能力下一有限区间/精确路径/资源/单写者。接续者按本Task公开冻结和安全短证据复用首结果，不继承旧author/oracle/DB-WAL-key-config/截图例外、不重复首probe；新亲验使用自己的新公开input/独立expected。普通进展不撤销该交接登记，未换绑前无产品/W/normal/远端动作。

## 首段允许路径、单写者与保全

新稳定 SUP 已确认本PM的 decision4148 同任务交接成立，将沿原Role创建唯一PM，沿最近实际 Sol/max、never/full、原assigned/branch/Issue/contract；不是第二能力或重派首冻结。唯一新对象名为 parent 指定目录中的 `pm2250-successor-request.json` / `pm2250-successor-result.json`，原 sup4142-closeout 初始创建文件不覆盖；确切创建结果/继任actual由parent提供，当前不猜或自建。旧PM只交清已在途N12收据/准确版本、完整queue与未交职责，安全包为本树 `.local/command-templates/interval-01-20261115/execution-handover.md`。新PM启动并理解后由有权者在唯一result记真实交回；旧PM自然completed且无在途/queue时无需额外release turn。下一有限区间/精确allowlist/资源writer由当前稳定SUP授唯一PM，首W完整实现接线与正常材料共同交回，最终独验/合并仍归PM。

本首段仅本 Task、PM13 README本题 current/索引、REFERENCE_NOTES本题和 assigned `.local/command-templates/` 可写；仅本分支文档提交/push及#2250/#1076本题段可写。上述全部未来候选、shared current/catalog、产品/go.mod/go.sum仍只读；原accepted任务不改。不存在未授权业务删除。

不创建W/Reviewer/helper，不产品PR/merge，不Controller/browser/normal/SSH/VM/NAS，不建替代工作区。所有旧树refs/cache/失败/normal根/private seals原址保全；不读旧PM/W author/oracle/DB-WAL-key-config/截图、不继承个人例外、不恢复quota。每条Git关闭gc.auto/maintenance.auto；无prune/clean/gc/删ref或目录。本题无远端writer转移；VM23 SUP custody、writer=null，VM22/NAS不动。
