# 单节点网络调优 — #2044

## 结果、责任与版本

冻结 v1，2026-10-13。正常 System 明确选择持久 Node 和一个有限 preset，完整核对三个键值、账号权限、运行及持久影响，Confirm 后沿原 planned tuning POST、同库 Task/唯一 Dispatcher/共享认证 SSH 设置；原 Tasks 持久展示真实阶段、退出及前后观察。同 DB-key 新 Controller/browser 只回看，不恢复旧执行授权。

Integrating `PM13-2044` 直属 `SUPERVISOR`，任务 [#2044](https://github.com/wcyws/xui/issues/2044)，tracking [#1076](https://github.com/wcyws/xui/issues/1076)。完整授权原件 `/work/xui/.local/supervisor-network-tuning-20261013/assignment.md` 当前 v1.1（SHA256 `1ad213a6c00f53c6ab05a47d7e2e5ca648e02c493f62068f32133c7ef90967d7`，PM取得后核与 live Issue 正文相同）。v1.1只补 catalog `C06-F03.calls`/MD Calls追加`C25-F08`及一条`C06-F03→C25-F08`直接边，依据原RunTask注册handler实际调用；不准runner源码、owner/points或F03其它字段。初始冻结79bacbcd引用的v1 hash保留在原startup证据，Worker代码/材料范围不变。唯一产品分支 `codex/pm13-network-tuning-2044`，PM assigned `/work/xui/.worktrees/pm13-network-tuning-2044`，原基线 `55d82f42371e57f44d8fa1d6b6a7b800bc30e7ed`。

唯一正式 Worker `WORKER-PM13-2044`，直属本 PM；PM 先提交本冻结，再分配 `/work/xui/.worktrees/worker-pm13-network-tuning-2044` detached 于该提交。初始及最近配置 `gpt-6.1-sol/max`、never/full：本结果需共同判断 sysctl 非原子写入、持久文件证据、原生产一次性授权及七操作确认隔离，采用获准 max 档。真实创建/首 turn/列表配置回执保存在共享材料 `worker-request.json`、`worker-result.json`、`worker-startup.json`，实际启动后由 PM 写原 Issue/tracking；创建结果不明只查原请求。没有辅助会话授权，不创建辅助 agent，不重启旧 accepted Role。

共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，统一入口 `/work/xui/tools/role-mailbox/role-mailbox`。启动从 assigned [docs/README](../../../README.md) 唯一链，完整本文件是 Worker route；职责/模型/周期取 [DELIVERY](../../../core/DELIVERY.md)，日常通信取 [WORKFLOW 通信等待与续跑](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。首次核实际身份/环境/Git/Issue/Role/config 后 status；首次真实集成 checkpoint 给 PM，完成交付后 delivered 并立即自然 final。产品验收/合并/Worker 收口由 PM 负责，Supervisor 不代终验。

## 产品合同与直接依赖

核心 `C25-F08 ApplyNetworkTuning(nodeID,preset)`，附属原 `C02-F01` tuning adapter、`C29-F13`。完整适用产品取 [PRODUCT](../../../core/PRODUCT.md) 产品定义、Controller 运行/P0、中心保存与节点应用、两层流量/清零、Task 列表；框架取 [ARCHITECTURE](../../../core/ARCHITECTURE.md) 总体/Controller process、共享内核、垂直领域及依赖方向。Task wire/日志/读取完整合同取 [PM00 Task反馈](../../PM00/workers/task-feedback.md#持久日志与生产写入合同) 及其 SSE/页面章节；该文件旧 Session/手动交接只属原 #2018，不套用本题。

PM 已读 actual `custom_command.go`、`custom_command_output.go`、`apt_update.go`、原 HTTP adapter、BuildController/StartController/router、SystemPage 及原生产材料。生产已有同 Node/Task SQLite repositories、TaskCreator/registry/唯一 Dispatcher、SSH manager；构造只注入/注册，Start 先分类旧任务再启动一次 Dispatcher，退出先取消排空、解绑、关 SSH，caller 关 DB。不得另建 dispatcher/storage/migration/config truth，亦不改旧 six System operations 或原 Tasks consumer。

真实链：`SystemPage → ApiClient.applyNetworkTuning → POST /api/v1/nodes/{id}/system/tuning → C25-F08 → 原 NodeRepo.Get / TaskCreator.CreateTask → 原 Enqueue / registry / RunTask → 私有本进程不可变 admission → 共享 SSH Run/RunStream → 原 Feedback/TaskRepo payload/log → 原 GET/events/Tasks`。TaskRepo.List 的同 kind旧 queued/running在 Start 前分类，不从历史 payload重建授权。普通 GET/Tasks回看不连 SSH、不执行设置。

## 唯一 preset、请求与影响

只提供 `preset="bbr-fq-tfo"`，初始未选择。不提供任意键值/模板/附加参数：

| key | value | 实际设置边界 |
|---|---|---|
| `net.core.default_qdisc` | `fq` | 设置后续默认 qdisc；不执行 tc replace，不重写现有接口队列。virtual/noqueue及 multiqueue依内核实际行为。 |
| `net.ipv4.tcp_congestion_control` | `bbr` | 改新连接默认；passive连接继承 listener选择，应用可显式选择，不保证现有连接切换。 |
| `net.ipv4.tcp_fastopen` | `3` | 位图 0x1 client + 0x2 server；应用仍需相应 socket调用，不开启0x400/无cookie等附加行为。 |

HTTP 只接受恰一个 required 非 null 字符串 `{"preset":"bbr-fq-tfo"}`；多字段、重复、缺/错类型或非枚举为原 invalid400，坏 JSON沿原 DecodeJSON。Node精确原 path ID，缺Node404；缺provider503。成功仍原 common envelope HTTP202、no-store、原 queued 九字段 Task，`kind="node.network.tuning"`、原 `node_id`；202只表示接受。API/Node/选择或请求错误不得写无效 Task。没有新增 GET preset配置来源。

最终确认完整列 Node alias/id/host:port、三个键值、以已保存 SSH账号实际权限执行、本次自有持久文件及可能部分/断连未知。Cancel零POST；Confirm只一次。七操作共享原 pending 到真实 settle；Node/API含ABA、Node-list版本、Refresh、preset改后改回、Cancel/unmount失效旧review和迟到接受；其它操作确认也失效本题review。旧Task链接保原Node/kind，关页不取消后台、无自动重发。

## 执行与持久证据

唯一持久文件 `/etc/sysctl.d/99-xui-network-tuning.conf`，固定首行 `# XUI network tuning (managed)`，随后只上表三行 `key = value` 与末 LF。本次仅新建此文件或替换有此首行的自有 regular文件；遇 symlink/非regular/无此标识的既有文件明确失败，保其内容和其他配置，不覆盖他人文件。没有 modules-load、udev、systemd unit或模块安装；Linux默认算法/qdisc setter具备按需模块加载，缺支持按真实失败处理。

最短主流程：只读核三个键/运行kernel及自有文件前态 → 一次明确 `sysctl -w` 只写上表三个值 → 无论真实非0仍尝试定向 after读取 → 只有真实sysctl exit0且全部 after准确匹配才写自有文件 → 字节回读该文件。实现可用现 Run/RunStream 分开阶段，普通技术由 Worker择优；真实阶段与每次工具退出可辨识，不依赖命令整体exit0猜全部成功。不得执行 `sysctl --system`、加载其他配置、tc设置、apt安装、网络/Core/Node重启、自动回滚/重试或换preset。

原 opaque payload冻结为下列DTO，key只取上表三项；`observed_at`为Controller实际取得该观察后的UTC时间。缺退出/值/文件内容保null，不用空串伪造；未执行阶段不加入stages：

```ts
type TuningValues = Record<'net.core.default_qdisc' | 'net.ipv4.tcp_congestion_control' | 'net.ipv4.tcp_fastopen', string | null>;
type TuningObservation = { observed_at: string; source: 'sysctl'; kernel_release: string | null; values: TuningValues; complete: boolean };
type TuningPayload = {
  node_id: string; preset: 'bbr-fq-tfo'; settings: TuningValues;
  outcome: 'queued' | 'applied' | 'failed' | 'partial' | 'unknown';
  exit_code: number | null; // only the actual sysctl setting command
  before: TuningObservation | null; after: TuningObservation | null;
  persistence: { path: '/etc/sysctl.d/99-xui-network-tuning.conf'; status: 'not_attempted' | 'verified' | 'failed' | 'unknown'; before_content: string | null; after_content: string | null };
  stages: Array<{ name: 'observe_before' | 'apply_runtime' | 'observe_after' | 'write_persistence' | 'read_persistence'; exit_code: number | null }>;
  error_code?: string;
};
```

文件原本absent的事实由observe_before真实日志保存，before_content=null；内容/存在性不可读同样null并有真实阶段退出/安全error code，不能宣称原本absent。fixed settings三项非null且与preset精确同文，queued已冻结；later before/after/persistence只实际取得后填。无新公共Task字段或日志wire。

只有真实设置exit0、三项准确运行回读及自有文件写入/完整字节回读才 `applied`；这仅证明本次运行设置和已写持久输入。真实设置非0、支持/权限/自有文件失败保原退出与已观察效果：执行前失败为failed；部分运行改变或运行已匹配但持久写失败为partial；缺exit/观察或断连为unknown，退出值保null/已知原值。非原子写入不宣称事务或回滚。日志source唯一新增 `node.network.tuning`，原sequence/stream/UTC/大小限制不改；可复用已验UTF8 producer，输出与阶段来自真实执行，不用fake marker替代provider。反馈失败保cause及已观察事实、最后日志尝试后才Task终态。

持久文件仅是标准 sysctl.d启动加载输入；systemd按文件字典序/目录优先级解析，后序文件、内核/模块/权限变化可能覆盖或阻止设置。本题不重启验证，不宣称 reboot后保证、全连接/全应用生效、加速或Core/config/limit ready。UI与Task清楚表达此证明边界。

## Reference 实查与采用

原Linux6.1资料为 commit `830b3c68c1fb1e9176028d02ef86f3cf76aa2476`；PM另读Linux6.12 `adc218676eef25575469234709c2d87185ca223a` 的 ip-sysctl/net文档与 tcp_cong.c/sch_api.c。新连接/listener、TFO位图、virtual/multiqueue行为相同；default setter按需request_module后查真实算法，不自行添加持久modules-load。

procps v4.0.2 `135069f2b2d007353a549d7589a97aeec55ab3ed`、v4.0.4 `4ddcef2fd843170c8e2d59a83042978f41037a2b`实际 src/sysctl.c WriteSetting/write_setting_list及sysctl(8)；多键写入可部分发生，某些不可写键仅警告/exit0，所以准确after必需。采用三明确 `-w`、定向读取；拒绝 `--system`、`-e`/忽略错误、自动回滚或exit0冒实际全生效。

systemd v252 `e8dc52766e1fdb4f8c09c3ab654d1270e1090c8d`、v257 `70bae7648f2c18010187c9cf20093155eaa26029` 实际 src/sysctl/sysctl.c、man/sysctl.d.xml及standard-conf；读取所有文件的boot加载与本次仅一个自有文件写入分开，权限/缺键可能不使service失败。PM实际 VM只读核Debian12、6.1.0-52-amd64、procps4.0.2、systemd252.39；已有用户三个同值和99-x-ui-rust.conf保持，本题自有path原本absent。Debian13本轮只核源码对应Linux6.12/procps4.0.4/systemd257，不冒现场运行验收。

原件、URL/SHA256、fixed refs及VM只读观察在 `/work/xui/.local/pm13-network-tuning-2044/reference/`，首次429原记录保留；必要源码由Worker直接按具体段落读取。原共享SSH/UTF8/React cleanup按现代码与#2041固定Reference版本复用，不复制其完整旧矩阵。

## Worker 精确允许文件

未改文件无需强改；目录同名不扩权限。只新增本题代码及必要适配：

- `internal/controller/systemops/network_tuning.go`、`network_tuning_test.go`；必要新增 `network_tuning_state.go`、`network_tuning_state_test.go`，其它systemops源码只读复用。
- `internal/controller/httpapi/systemops/network_tuning.go`、`network_tuning_test.go`。
- `internal/controller/app/controller.go`、`http_server.go`、`start_controller.go`、`controller_test.go`、新增 `network_tuning_production_test.go`；仅本服务注入/注册/恢复及定向断言/production seed。
- `internal/controller/httpapi/router.go`、`router_test.go`；只 planned tuning route、服务注入/计数/定向断言。
- `internal/contracts/task/log.go`；只本题source常量及ValidInput枚举成员。
- `web/src/pages/SystemPage.tsx`、新增 `web/src/features/system/NetworkTuningPanel.tsx`、`web/src/hooks/useApiData.ts`；`web/src/api/ApiClient.ts`、`restApiClient.ts`、`types.ts`、`unavailableApiClient.ts`、`mockApiClient.ts`（后二者仅原接口同步）；`web/tests/SystemPage.component.test.mjs`、`restApiClient.contract.test.mjs`。
- 新增 `tools/pm13-network-tuning/run.py`、`browser.mjs`、`example-input.json`、`README.md`。原tools/pm13-custom-command仅只读复用思路，不改旧入口/产物。

全部领域/current/catalog及本文件由 PM单写，Worker在共享`.local`写交付DTO/文件/命令/证据/限制并report，不改任何docs。共享 VM Worker为唯一写者；PM冻结前只读，亲验在Worker返回/停止写入后。VM profile只本机受限读取，不展示secret或拷入代码/Git/报告。10.1.2.3不使用；共享根/.local/c002/PM17 refs-bundle/1498保全，不碰旧DB/binary/失件原件。

## 随交材料与 PM 独立亲验

Worker随结果提供上述可运行tools，接受外部input、新run目录及指定normalbinary，内部创建独立fresh DB/随机持久key；绝不复用旧binary/DB-key/结果。production seed在允许的app新增测试文件，使用真实既有repositories/services及加密credential，只seed本题Node和非空独立Draft/Client/Binding/A-B/贡献/历史revision保全状态；fixture不是生产provider。正常构建 `PATH=/usr/local/go/bin:$PATH web/build-production.sh` 后用原cmd/executable与嵌入SPA，default polling保持，浏览器使用真实REST和共享认证SSH。

最小证明：

1. 外部input指定Node/身份literal及三个非目标baseline；VM先保存本题路径原态和三个原值，隔离本题效果。browser完整review/Cancel零POST，再Confirm一次202，原Task实际SSH写三个目标值/自有文件；SQL/GET/events/原Tasks DOM准确同Task/阶段/前后值/文件内容一致。qdisc现接口仅只读观察，无tc写入。
2. 一条真实失败或partial：本题自有文件暂设Linux immutable（或实际只读mount）使真实持久写失败，运行前值与目标不同；原生产pipeline应保运行已匹配、真实非0持久退出/partial、不报applied、不回滚/重试。测试结束恢复本题属性/挂载与原文件状态，原失败产物不覆盖。若实际FS不支持此注入，先给PM事实和最短真实替代，不能以mock充当。
3. 同DB/key新Controller和新browser回看原ID/日志字节；seed本kind旧queued/running（及原six旧kind必要恢复前提）由原Start分类保真实原事实，不执行设置/命令。回看窗口远端三个值/文件保持，无新Task授权或执行日志。
4. 前后完整SQLite schema/行/列/BLOB对照，独立Draft/Client/Binding/A-B/贡献/历史revision-applied/凭据trust保持；默认polling观察按实际来源分列。VM其他sysctl文件、/etc/xui、/var/lib/xui与Core配置/Node账本字节保持，本题仅三个运行值、自有文件和明确fixture变化。正常退出所有本题Controller/browser及测试属性/挂载，保存原件与SHA清单。

材料报告实际前提、SSH账号权限、OS/kernel、binary来源/sha、POST202、真实退出/观察/失败注入、SQL-SSE-DOM、重开与停止事实，不只PASS。新目录一题一轮，Worker用共享根`worker/`，PM本人用`pm-run-*`；每run独占创建，保失败原件、binary和DB-key。PM预先独立输入保存在共享`pm-input.json`，由PM自主不同Node/身份/基线，不用Workerexpected代判断。

PM独立读固定diff、真实providers/consumers与入口输入/断言，再亲跑成功、实际持久失败partial和同库重开/保全关键链；可以使用随交入口，不重写同实验室、不复制旧全矩阵。相关systemops/HTTP/router/app Go、原System/REST组件/TS、正常productionbuild满足即可。验收材料缺项原位交原Worker返修；普通技术不等Supervisor逐项批准。

## Worker交付与PM独立亲验

唯一Worker固定实现 `ec18905d01c4150ad6dfe0539c24d5df25938010`，材料SQLite读取关闭修正 `c56e08216eb87883884629eeee0278cd0c1d168b`；26个变更文件均在冻结allowlist，未改docs或另起分支/PR。PM按顺序集成到本题分支，亲验产品head `1fbbd31f135843d869d5cc7e09f173847cec20f8`。Worker原turn已自然completed/error=null；实现/材料返回不代表产品合并或Role验收，精确生命周期只在原Issue/消息箱收口。

PM先独立读固定diff、实际Node/Task repositories、唯一registry/runner/Dispatcher、认证SSH RunStream及原Tasks consumer，核严格请求、一次admission、五阶段真实退出与after、marked regular文件、反馈失败保事实、七操作pending及来源/确认失效。实际C25-F08只调用C05-F05、C01-F07/F34、C06-F01/F04/F05、C01-F29；caller为C02-F01、C06-F03与C00-F05恢复。构造仅注入/注册，原planned tuning route落真实注册，route_count62→63；没有新Task wire/schema/资源或改Tasks消费。

本人使用派工前 `pm-input.json` 的 Cedar Node/Heron Client，success baseline fq_codel/reno/1、failure baseline fq_codel/cubic/0；未替换成Worker输入或expected。PM assigned实际执行原 `web/build-production.sh`，保存新normalbinary（SHA256 `661954755c6c8d21ac1e24841025f876e4e22db697fd438fd67941895b0caf93`）后，以随交 `tools/pm13-network-tuning/run.py` 在新独占 `pm-run-20261013T120733Z` 创建fresh DB/随机持久key，经正常嵌入SPA/原REST/唯一Dispatcher/共享认证SSH亲跑。VM现场为Debian12、Linux6.1.0-52-amd64、procps4.0.2、systemd252.39，账号root/bash；测试seed用原加密credential和Go ObserveHostKey真实协商的信任，未放宽provider，profile秘密只本机使用。

- 完整review核准确Node/host:port、三个键值、权限和运行/持久影响；Cancel零POST，完整schema/列/行/BLOB与远端观察保持。Confirm一次真实202/no-store/九字段queued Task。
- Task `832c48640b7d25ac4615df6e10c29111`：实际before fq_codel/reno/1、after fq/bbr/3，设置exit0、五阶段exit0，自有文件准确字节回读；原Task succeeded/applied/100，21条持久日志。
- Task `2bb182158eb883edddc34dab0e5e7283`：仅本题marked文件暂设immutable，实际before fq_codel/cubic/0、runtime exit0/after fq/bbr/3，write_persistence exit1，readexit0且文件字节未变；原Task failed/partial/0、persistence failed，23条日志。运行效果保持，无自动回滚/重试。
- 本人逐项核真实SQL Task及日志与GET、SSE、原Tasks DOM同文，序号/stream/source/message一致，SQL-SSE的UTC created_at原值一致。原Task opaque payload保真实before/after、退出及文件字节，不据202、exit0或进度冒整体ready。
- 同DB/key第三个正常Controller、新browser回看原成功/partial ID和日志不变。七kind各queued/running共14条旧Task只分类unknown；本kind旧running以本run真实partial为历史输入，已记录观察、exit、file及原历史日志完整保持，远端三值/file不变、无执行日志。旧apt恢复按其原无退出前提用null，不声称保人工退出fixture；其它六provider证明按原版本复用。
- 17表完整schema/列/行/BLOB核对，独立非空Draft、Client、Binding、A-B策略/贡献水位与累计、历史revision-applied、加密凭据与host trust保持，原terminal Task/log字节保持。默认polling继续实际运行，三个进程均真实xnode不可用exit127，单列原diagnostics；不伪造Snapshot或宣称本VM Node账本可用。VM其它sysctl文件、现接口qdisc、boot_id、/etc/xui、/var/lib/xui及当前Core配置字节/hash保持。
- 三个Controller均SIGTERM/exit0，browser finally关闭、SSH关闭，PID已不存在；没有测试mount，immutable已清，本题文件恢复原absent、运行值恢复原fq/bbr/3，原态与最终读回完全相同，cleanup_errors为空。全部读取关闭后本人核149个产物hash一致，binary/DB-key、真实失败和原件保留。

原件与可复跑入口：共享材料根下 `pm-fixed-diff-review.json`、`pm-physical-verification.json`、`pm-build-20261013T120641Z/`、`pm-run-20261013T120733Z/`；Worker完整包 `worker/delivery.md/json`、最终 `worker/run-05/` 与固定build/checks。Worker初始host-key fixture失败run-01、旧apt fixture前提失败run-02及SQLite哈希关闭修正前run-04原件保留，不覆盖或改称成功。PM受影响四Go包、TypeScript、System component、REST contract及normalbuild全exit0；之后只改docs/catalog不重复未变产品矩阵。

上述只证明本次三个运行值与标准sysctl.d持久输入、真实partial及原Tasks回看/不重放；Debian13只有固定源码定向比较，没有现场运行验收。后序配置/模块/权限仍可能改变启动结果，不保证重启后、现有连接全部切换、全应用TFO、加速或Core/config/limit ready。产品current/catalog由PM在本题同一PR集成，merge、Worker accept/archive、Git资源及PM结束事实只取原Issue终包，不预写未来状态。

## 文档、检查点与结束条件

本文件是完整行为合同；PM13 README/REFERENCE_NOTES为能力入口/Reference，原Task/SSH/UI owning README及PM16本System合同只定向整理新增语义。PM按assignment精确权限在同一产品PR同步STATUS的System已交/缺口、ARCHITECTURE本服务装配、DELIVERY_STAGES此纵向链、PRODUCT真实Task日志来源。catalog只实际变化的获准ID/字段及真实direct边，两端一致，Paths/Worker task现有镜像也全字段核同文；不改永久owner/points/owned paths，不为未用ID强改。

冻结及PM能力集成checkpoint沿原链报告，原范围继续；关键业务冲突或未经授权业务删除才decision。当前无获准未完成债。Worker完整实现/材料自然返回后，PM完成独立亲验、返修、同PR产品/current/catalog合并、原Issue/tracking与Worker生命周期/本题干净树和已合分支收口；整个能力完成才PM delivered并立即自然final。PM本树及Role由Supervisor最后精确收口，不能回收正在执行assigned cwd。精确merge/accept/archive不预写未来事实，最终入口留原Issue与消息箱。
