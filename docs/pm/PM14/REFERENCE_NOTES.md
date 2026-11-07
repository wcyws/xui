# PM14 Reference 采用依据

## #2239 正常 Xray 导入 Draft JSON

读取基线为 XUI `77920df46a3ae5a2730a12ed17dee6cd30d08940`，行为与证明边界取 [原任务首冻结](workers/draft-json-import.md)。本题没有打开旧 accepted 私有 input/expected/DB/key，原 #2237 文档只作为已交六字段 typed格式及限制来源。

原首冻结实际只读 shared checkout 的固定 `2730e4d071ae7d05225d44930463fccfa89b630e`，其当次fresh upstream HEAD独立实核 `e535df03745c5ad003ae48e812024eb5fdc2124d`；原 git show/raw HTTP文件、SHA和完整单位在 assigned `.local/draft-json-import/reference/`。3951继任核六个fixed/fresh单位与文件hash均未变后复用原结论，没有再次查上游HEAD或重跑provider，不将该版本称本次新实测latest。错误的旧 XrayPage lookup stderr/404保持；正确源为 `frontend/src/pages/xray/XrayPage.tsx`，共享pin和旧私料不改。

| 完整实际单元 | fixed/fresh 实核 | 直接采用及差异 |
|---|---|---|
| OutboundsTab `mutate` 195–205/197–207 与 `importOutbounds` 300–323/302–325 | 两单元相同；JSON parse/clone、识别数组或outbounds、append本地列表、关弹窗 | 采用选择内容/确认后影响当前编辑的交互分离；XUI调用原 F03完整Document替换并持久化，raw File直接发HTTP，数值不进JS Number、不移植append |
| XrayPage `onSaveAll` 194–217 | 相同；校验 JSON、clone/balancer loopback整理，再saveAll | 采用显式用户提交才保存的边界；实际沿XUI DraftEditor begin/finish/acceptView，不搬 Reference balancer healing/循环检查 |
| useXraySetting `saveMut` 248–264/253–269、`saveAll` 286–288/291–293 | 相同；捕获发出内容，backend成功才标保存/失效查询 | 直接复用现XUI发送→实际保存返回→原文本/表单失效链，保 current Node/API remount guard；不复制第二份 saved template state |
| backend `SaveXraySetting` 27–44/57–77 及现有必要调用 | fresh只多 RewriteDNSOutboundQTypeZero；原有unwrap→CheckXrayConfig→stats/DNS路由注入→saveSetting | 采用显式保存与原错误传播原则；实际调用XUI原WithTx/GetTx/F03/SaveTx，保完整typed状态，不添加wrapper修复、默认路由或Core前置校验 |

完整单位 hash/equality取 `reference/units.json` 与 `unit-*.diff`：前五相同，Save不同。文件整份不同不等于适用单元改变；原实际读取/本任版本复核与新消费核查分别记录，不把SUP旧summary冒称本任独立实测。

原源码复用顺序已落实到一次可运行provider材料：F03原schema→单次writer.Save；`templates/copy_inbound.go` 的 Save→SaveTx adapter；原F21 GetTx/F22 SaveTx/事务读回。本次唯一W首实现已沿正常Xray原source-taggedNode/递增key/四文本/active/formsEditKey、REST raw File/common error/lossless response与standard JSON/common adapter接线；PM原22产品同版完整审查已核，875bb01e材料兼容终包已首集成，PM原一次独立正常proof已passed，完整值/状态与未验取Task首结果。原provider新SQLite仅证明metadata/全typed/数值/重开，未运行产品或Core；null兼容来自现Go slice/F22 typed范围，Reference数组append不构成拒绝该范围的依据。

3950纠偏的普通技术直接采用本库既有 `ClientsPage` 的 `view?.draft.document.inbounds ?? []` 只读呈现方式，结合两Copy/Relay/Hostname完整实际选择条件与Templates已有连续可选链；新增精确路径仅RelayPanel、HostnameBindingEditor、TemplatesPage三个文件，源筛选已null安全处保持。完整消费行为/原位签名与最小证明以 [任务对应章节](workers/draft-json-import.md#nullable-直接消费与最小呈现选择) 为唯一合同，原逐单元行位/hash及冻结边界取 `.local/draft-json-import/pm3951-successor/consumer-basis.json`。3955完整修正已审，SUP3957精确权限保持，3966原段保留，SUP3980原材料/首proof段已交清，当前按SUP3986同版产品收口；唯一W首实现含五消费者最小只读适配及focused结果报告，PM首集成并用原seal亲跑一次正常独立proof已passed，不复跑旧accepted矩阵。

代码直接调用现XUI符号，必要UI小片段遵循现文件的来源标注。XUI既有recovery/DraftExport已记录3x-ui fixed SHA/单元/GNU GPL v3；复用这些既有片段时保相关标注，GPL正文仍取 `internal/contracts/trafficpolicy/LICENSE.3x-ui`。首冻结阶段没有产品代码拷贝；本次W首实现沿原provider/页面链，完整来源与最终提交随唯一W首完整包核验，产品与Worker正式验收由PM独立判断，实际结果取原#2239/#2240及终包，不将W passed自动当accepted。

原W终包145bfe9e及第一新接口正常passed已交回，PM完整新runner/README和未变版setup/provider/consumer审查复用上述来源。3979静态反证是setup额外private_key-only guard与公开合法Go CredentialKind及原封存不兼容；原记录/九件seal与proof=0保留。SUP3980已明确同PM/同W有限接续原材料兼容及纯中心无SSH准备，静态/语法/setup build验证后由PM首集成和原一次独立正常proof；不授第二W正常run。完整必要实际源码显示标准root立即启用polling，原config无停用开关，auth resolver合法支持password/private_key，password经原net.Dialer再SSH handshake；本机既有Linux独立网络namespace可用。最小材料准备优先用这个本地运行环境隔离，保持fixture/原key/正常启动与产品路径，不改变固定Reference/provider合同；原W875bb01e终包仅setup/run/README三文件完成此最小兼容，完整diff与静态/空namespace准备及原文件保全已审，PM首集成0b545a1d五材料与终包逐byte一致。PM在48bb6c4e自构建首集成与原一次正常独立proof已passed/proof=1，完整File/raw/typed、同DB-key新PID/profile、原Basic/Save/14字段Compile/null实际消费者及65 schema/29表45行BLOB保全均核；四进程退出，SUP3980首结果已以checkpoint3986交回，SUP3986授权同版唯一产品PR/最终review/正常合并及验收收口；不将本地fixture冒Node应用，原seal/固定来源及全部成功失败保全。

## #2237 已保存 Draft JSON

首冻结依据为 XUI `8b9eeb65df5a626f7d281a61e3d593fd7a84f110`，唯一任务为 [draft-json-export](workers/draft-json-export.md)。本节只记录本能力，未读取旧 accepted 验收 input/key/oracle。

固定共享 checkout `/work/xui/reference_projects/MHSanaei__3x-ui` 的实际完整 HEAD 为 `2730e4d071ae7d05225d44930463fccfa89b630e`。本任只读 `git show`，未切换或修改共享 checkout。实际 `git ls-remote https://github.com/MHSanaei/3x-ui.git HEAD` 得到 fresh `e535df03745c5ad003ae48e812024eb5fdc2124d`，exit 0，与 SUP 给定 fresh 相同。三个 SUP 副本又与该 SHA 的 upstream raw HTTP 200 原字节逐一核 SHA256，相同。

| 实际单元 | 固定与 fresh 比较 | 本题采用与必要差异 |
|---|---|---|
| `frontend/src/pages/xray/outbounds/OutboundsTab.tsx` 的 `exportOutbounds` | 单元相同，先 `JSON.stringify(outbounds,null,2)`，打开本地导出内容 | 其来源是当前未保存局部列表。本题来源是已持久完整 typed Draft，且必须保大整数，故不移植这条 stringify/local-export 业务链 |
| `frontend/src/utils/index.ts` 的 `FileManager.downloadTextFile` | ObjectURL/隐藏 anchor/click/revoke/remove 相同；固定默认 MIME 为 text/plain，fresh 改为 application/octet-stream 并说明 Android 的 .txt 行为 | 采用附件下载机制。本题已有响应 Blob，不再从 JS JSON/string 新建 Blob；HTTP 明确 application/json 与 .json 附件名，无需新 FileManager |
| `internal/web/controller/server.go` 的 `getDb` | 单元相同，设置 application/octet-stream 与 attachment 文件名后写附件字节 | 采用既有附件头模式。本题不是整个 SQLite 包，改为 JSON 字节；不移植 DB backup、重启或 import 业务 |

SUP 元信息记录上述三单元相对旧 fresh `b54325dcc9d1dd640d5d11482e0a121c698c54a3` 未变；本任独立核的是固定与当前 fresh，未把该旧比较冒充本任实测。

本题实现优先直接调用 XUI：`storedrafts.Repository.GetTx`、原 `storecore.Transactor.WithTx`、已有 `drafts.TxRunner/DraftReader`、`encoding/json`；不从 Reference 重写存储或配置生成器。前端复用 `restApiClient.backupController/backupNode` 的 fetch/error/response.blob 与 `ControllerRecoveryPanel/NodeRecoveryPanel` 的原 Blob→ObjectURL→anchor 下载片段，以及已有 `useSystemNodes` 的 source-tagged list 和页面 source/key 隔离。恢复/Task/upload/确认等无关支线不复制。

XUI 的 `httpapi/recovery/controller.go`、`node.go` 及 recovery panels 已保留 3x-ui 固定 SHA、单元和 GNU GPL v3 来源。本题实际 `httpapi/recovery/draft.go`、`web/src/features/xray/DraftExport.tsx` 已保留所复用 XUI 附件片段的固定 SHA/单元/GPL 来源，PM 已读实际源码与对应 Reference 单元；已有 GPL 文本取 `internal/contracts/trafficpolicy/LICENSE.3x-ui`。实现沿原 XUI provider/Blob 链，没有移植局部未保存列表 stringify、DB backup 或 import，也没有新增许可体系。正常关键路径证明与源码来源审查分别取本题任务及原 Issue。

全部本任原件在 assigned `.local/draft-json-export/reference/`：`metadata.json` 含各 argv/exit/固定及 fresh SHA/原文件 SHA256/HTTP 状态和 copy equality；`ls-remote.stdout.txt` 保原远端输出，`fixed-*`/`fresh-*`/`upstream-fresh-*` 保三组完整源码，`units.json` 与 `*.unit.diff` 保精确单元及实际差异。它们是本题 public 首冻结材料，不是未来 PM 独立验收私料。共享 Reference 保持原址。
