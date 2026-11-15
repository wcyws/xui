# Draft YAML import：公开正常材料（W14-2247）

这八个文件供独立调用者沿正常embedded Controller/Chrome/File链验证完整Draft YAML导入。原JSON默认/显式YAML、C27-F06/F03/SaveTx及同库回读保持；首接线focused/typecheck/标准build与原W一次公开normal各按原版本保全，W额度仍1/1。SUP4123两材料修订已交4132并由PM整合，最终runner bfbbfa4a；本PMinterval11以独立五封存输入实际完整normal并逐链独核通过，本次仅同步README的结果说明。

## 来源与必要适配

读取依据为冻结 Task `draft-yaml-import.md`（版本 `d6093060a2ce8be673e0565cae5c6d2c0cbf854d`）、原 JSON import Task/公开 README/setup/run、F03 合同、PRODUCT/ARCH/Catalog/API 的完整适用单位。产品基线为 `26f1aa8b0eb8ad399a123936170bd86a2310c1ad`。没有读 PM 的私有 fixture/oracle、旧 accepted 私料或 PM local reader 候选。

SUP4123两材料修订依据为原PM指令 `pm2246-w2247-material-revision-sup4123-01` 和公开合同commit81d32d538355f59b19ef247490db35f786efa9ae；run的完整长短Compile键、保全子清单/全库关系及Clients只读观察已闭合。产品、setup和五个公开输入/期望文件保持原样；固定材料5eb0de0f与PM正常运行源4b8a4a26分列。

| 当前源码/公开材料 | 实际复用或适配 |
| --- | --- |
| `backup/draft_import.go`、`drafts/replace.go`、`store/drafts/{get,save}.go`、`store/core/transactor.go` | 原一次 WithTx/GetTx，目标当前 Version+1，F03→同一 SaveTx→真实读回。仅 source.Document 替换；目标 CreatedAt/applied 保持，UpdatedAt 由 writer 产生。未改这些生产文件。 |
| `backup/draft_export_yaml.go`、现 `gopkg.in/yaml.v3 v3.0.1` 的 yaml/decode/resolve 源及 LICENSE | 读取成熟 Node；Mapping/Sequence/duplicate/merge 用 Node.Decode。有限 alias 还原；循环不能表示 JSON。数字用 Node.Value/json.Number，native base 整数用 stdlib big.Int，decimal 只整理文字，最后一次标准 json.Unmarshal→原 typed Draft。 |
| `httpapi/recovery/draft_import.go`、`common/decode.go`、原 app/router 装配 | 只有成功解析的 application/yaml 走 YAML 支线；原 body 一次 1MiB、单 doc EOF、invalid/cause-before-provider。JSON 与其余 Content-Type 继续原 DecodeJSON/API_BAD_JSON，path/no-query 与 105 routes 不变。转换后的 JSON 不另限 1MiB。 |
| `api/{types,index,ApiClient,restApiClient,unavailableApiClient,mockApiClient}` | 原前三参数后加可选 format；原 File/node/signal 直传，YAML 仅改此请求 header。原 lossless 六字段校验及目标校验保持，其它请求仍 JSON。 |
| `DraftImport.tsx`、`XrayPage.tsx` | 明确格式选择，默认 JSON；切格式只清 File/confirmation。继续原 begin/finish/active/Abort、单调 Node/API remount key、acceptView/四文本/saved/formsEditKey；保 node_clients、失败 local 和迟到/ABA/忙锁。 |
| 两 Copy、RelayPanel、HostnameBindingEditor、TemplatesWorkspace 及 Clients BindingEditor 的完整适用源码 | 五 nullable 消费者已支持空选择，全部只读复用。无 null→[] 赋回、自动 PATCH、Copy/关联/部署。 |
| `draft-json-import-materials/setup.go` | 原真实 OpenDB/migrations/SecretCodec/repos、固定 fixture metadata、全 schema/columns/rows/BLOB snapshot；仅注释标明本题。首接线与SUP4123修订当时未执行；PM interval11只在新的隔离正常根调用原既有setup。 |
| `draft-json-import-materials/run.mjs` | 复用正常 embedded SPA/Chrome、原网络隔离、原 File/native-fetch 观察、重开/Basic/Save/Compile/消费者。必要适配为 YAML 选择/文件名、数字适用判断不用 JSON parse YAML、完整预写 14 字段比较和全六字段/零写核对。 |

指定 Reference 仅为 `/work/xui/.local/supervisor-independent-capability-20261106/sup4060-successor-native/reference/` 的 comparison、fresh loader、ghodss YAML 及两个 source metadata。Xray `1c8bf4067b881e5f21442882013d0617e4d5dc6d` 的 loader SHA256 为 `a7fb75832f37012a73b5d32107a6794eec99ac5c4be1a50be11ba3871e1bc394`；comparison 证明固定版的 DecodeYAMLConfig/LoadYAMLConfig 单元未变。ghodss `d8423dcdf3440d0a5baffc6f90a11e4128545620` 的 yaml.go SHA256 为 `cbb466a0ddb307f4baa34ca4d9d880a623d8104fe23cb23984f3b7d591c716c9`。复用其 YAML→JSON→原 typed 标签/方法的桥接原则，不复用泛型 YAML float 中转。yaml.v3 为现有依赖，Apache-2.0/MIT libyaml 许可；没有新增依赖、tags、router、module 或 manifest。

## 本人事前 literal 与外部八参数

`input.json` 采用现 Go-cased Node/Client/Binding 与完整六字段 Draft：target、other、credential、initial_target、initial_other、primary、nullable、clients、bindings、a_marker、b_marker、revision_id、edit_tag。目标/两个源/other 的 ID、版本、时间/applied、Client/Binding、A/B/history 标记独立且非零；目标起始 Version 超过 JS safe integer。样本是本人普通字面量，两个 VLESS/RAW/none 入站与两个 Freedom 出口，显式 Core/API、decryption/flow 和 enabled Binding。完整 typed 声明、CompileFrozen→BuildNodeIR→CompileNode、RAW/Freedom→RenderSockopt/HappyEyeballs、原十四字段 handler/trace 已在写定前读过。

`primary.yaml` 是独立完整源 Draft，`nullable.yaml` 是另一源 Draft（两个列表 null、RawPatch true/null）。原 metadata 被解码但只 Document 参与目标替换。`edits.json` 提供四个非法 local 文本、指定现有 inbound/tag 和四份完整 restored texts；Basic Submit 必须先产生完整 edited 四组，再原 Save，不能用文本覆盖掩盖丢字段。

`expected.json` 保持原完整形状：documents 的六 stage、versions 的五个明确 int64、完整 metadata/UpdatedAt 规则、cancel 三零、完整 preserve 描述与本 W 样例的 29 表名、numeric_tokens 字符串数组。调用者的 `preserve.tables` 是 string[] 保全清单，每项必须实际存在；清单可为全库表名的子集。实际表数仍固定核为 29，全部实际表的 schema/columns/rows/BLOB、other 完整六字段及全部独立状态仍保全，不按清单缩小比较范围。

`compile.full_responses` 两阶段可用 `edited/restored`，也可用外部完整键 `after_explicit_edit_save/after_restore_save`；短键优先，两读取处共用直接引用原完整对象的映射视图。每阶段仍有完整十四字段和值，含完整 config 与 json、全部身份/Binding/outbound/warnings/validation/trace。两个 Freedom 各完整 20 个 Sockopt 成员；已存在 HappyEyeballs 的 interleave/maxConcurrentTry 在 Compile 投影中明确为原默认 1/4，持久源仍为原零值。无成员 service/relay 的原约束数组仍保留，完整响应期望按现源明确 null，不把它们改成数组。可选 nullable-before-restore 错误码保留并报告未执行，runner 不新增该 Compile。

JSON 对象按完整 key/value 无序比较；数组顺序和数字词元精确比较。yaml.v3 成熟 mapping 经 json.Marshal 可以重排 RawMessage 对象成员，不能因此用 JS Number、丢字段或修改期望。source metadata 数字不要求出现在目标 metadata；数字适用判断来自原 input/typed expected，YAML 原文件只按 bytes/hash 验证。

五文件于 `2026-11-08T03:30:58.245466+00:00`、任何候选读取器/F05/Compiler/provider 输出前，在 W 自有 `.local/draft-yaml-import/literal-seal/` 封存为 capi/0400；作者源 hash、mtime、时间和事前不存在的未来 root 取同目录 manifest。公开五文件逐字等于该封存，未解封或修期望到绿。

| 文件 | SHA256 |
| --- | --- |
| input.json | ab8e04475fdc6d3c291461be37b8ba6cc7eb9fc0660e8366b006bf8818d72222 |
| expected.json | 9772084d309c1207e3cf37b91b577381406dac150b65092e9fa94fa43aab8fea |
| primary.yaml | 4735ffbb0fe04ee2c268fbc43d708db87a6be73ad440754e8fee169defb3583a |
| nullable.yaml | 843e739813c053829b5b324681986ec0965530ebf994d0424285a47f4d1c0913 |
| edits.json | 6493dde911feb2e5f89c8885d26a5784f671fba82c62c0a271d3c3db10cf3163 |

fixture credential 接受原 password/private_key，使用原 codec，不限制为无效 key。公开密码仅为普通本地 fixture；namespace 无 SSH listener。Node/Client/Binding writer 时间取原 provider 实际值再完整保全，未用猜测值代替。A 是同测试 DB 内原 traffic_counters 的 node/client 两个非零 fixture；B usage/watermark/immutable history 与 revision/applied 也是显式 fixture。b_marker.version 原样保留但现表没有该列，setup 明确报告 unconsumed；不造传播规则、真 Node 流量或真实 applied。

## 原首接线段构建和 focused 检查

从 assigned 根运行，capi 的 HOME/CODEX_HOME 不改。使用现 Go1.27.1、Node、原 package-lock 和标准构建。W 实际调用的 argv、source HEAD/逐文件 hash、所需 env、exit、原 stdout/stderr 在 `.local/draft-yaml-import/checks/<name>/{command.json,result.json,stdout.txt,stderr.txt}`。这些是开发证据，不是正常用户证明。

```sh
task_cache="$PWD/.local/draft-yaml-import/cache"
mkdir -p "$task_cache/go-build" "$task_cache/go-mod" "$task_cache/go-tmp" "$task_cache/gopath" "$task_cache/npm"
export PATH=/home/capi/.local/go1.27.1/bin:$PATH
export GOCACHE="$task_cache/go-build" GOMODCACHE="$task_cache/go-mod" GOTMPDIR="$task_cache/go-tmp" GOPATH="$task_cache/gopath"
export GOPROXY=file:///home/capi/go/pkg/mod/cache/download GOSUMDB=off GOTOOLCHAIN=local GOFLAGS=-mod=readonly
export npm_config_cache="$task_cache/npm" npm_config_audit=false npm_config_fund=false
npm --prefix web ci
go test ./internal/controller/backup ./internal/controller/httpapi/recovery ./internal/controller/app ./internal/controller/httpapi -run '^(TestReadDraftYAML.*|TestDraftImport.*|TestBuildControllerDraft(YAML)?ImportUsesSameDatabase|TestBuildRouter)$' -count=1
node web/tests/DraftImport.rest.test.mjs
node web/tests/DraftImport.component.test.mjs
npm --prefix web run typecheck
web/build-production.sh
go build -o .local/draft-yaml-import/draft-yaml-import-setup ./docs/pm/PM14/workers/draft-yaml-import-materials/setup.go
node --check docs/pm/PM14/workers/draft-yaml-import-materials/run.mjs
```

Go 本地 file proxy 的 downloading 日志仅取现公开缓存。标准 build 自带 npm ci、tsc/vite、SPA staging 和 controller binary 构建；生成的 ignored artifacts 是本 assigned 的 node_modules/web dist/SPA dist/web controller binary 与 W 自有 cache/setup binary，原件保持。

原首接线段必要检查全部 exit0：

| 检查原件目录 | 实际结果 |
| --- | --- |
| go-focused-r2 | 四个限定 package 的新 reader/F05 typed/raw/native/null/错误、原 Import、JSON/YAML handler、真实同 DB 装配与原 TestBuildRouter 全通过。 |
| rest-focused-r1 | 原 REST 的 JSON 默认/显式 YAML header、File/node/signal、lossless 六字段/null/错误与目标校验通过。 |
| component-focused-r2 | 实际页面/组件的格式失效、两格式 Cancel/pending、Node/API 双向迟到 ABA、表单失效、五 nullable 消费者与显式/required 选择通过。 |
| typecheck-r1 | 原 strict TypeScript typecheck 通过。 |
| production-build | 原标准脚本的 npm ci、tsc/vite、SPA staging 和完整 controller binary 构建通过。 |
| setup-build | 新 setup 仅 Go build 通过，未运行任何 mode。 |
| runner-syntax-r2 | 最终 runner 仅 node --check 通过，未执行 top-level normal。 |

Go 首 focused r1 的新增同库测试在原 DraftView 第二身份读失败：该测试只建 Draft 行，漏了身份 provider 要求的已保存 Node。按现 GetService/ListBindingsByNode 和原 JSON 测试的真实 repo fixture 补 credential/Node，保首失败输出，r2 通过；未改 production provider 或本人 normal seal。并行 Vite focused 的首次 component 运行记录了共用 websocket port 提示，单独 component-r2 通过；原 React Router future-flag 提示保在 stderr，不以其代替正常证明。

SUP4123两材料段仅从原 assigned detached `5f3dfb02094f2fda7117f8770a57cdd2925e2943` 执行以下静态检查，capi/HOME/CODEX_HOME 沿原环境；argv/exit/stdout/stderr 和 diff 保在本人 `.local/draft-yaml-import/material-revision-sup4123-01/`。原 focused/typecheck/build 不重复。

```sh
node --check docs/pm/PM14/workers/draft-yaml-import-materials/run.mjs
git -c gc.auto=0 -c maintenance.auto=false diff --check
```

## 正常命令、顺序与实际结果

调用者先独立写定不同 input/expected/YAML/edits，完整源据审其 typed/Compile 投影，再在所选 **root 事前不存在** 时封存五文件/hash/mode/作者时间。以下八参数全为绝对路径，runner 不写输入或期望、不生成它们，也不复用旧 run root。PM 取自己的原 seal，W 示例不作为 PM oracle。

```sh
task_uid=$(id -u)
task_gid=$(id -g)
task_node=$(command -v node)
task_parent_netns=$(readlink /proc/self/ns/net)
sudo -n --preserve-env=HOME,CODEX_HOME unshare --net -- \
  sh -eu -c '
    task_parent_netns=$1; task_uid=$2; task_gid=$3; task_node=$4; shift 4
    ip link set dev lo up
    export XUI_DRAFT_IMPORT_PARENT_NETNS="$task_parent_netns"
    exec setpriv --reuid="$task_uid" --regid="$task_gid" --init-groups "$task_node" "$@"
  ' sh "$task_parent_netns" "$task_uid" "$task_gid" "$task_node" \
  "$PWD/docs/pm/PM14/workers/draft-yaml-import-materials/run.mjs" \
  --input /absolute/new-seal/input.json \
  --expected /absolute/new-seal/expected.json \
  --primary /absolute/new-seal/primary.yaml \
  --nullable /absolute/new-seal/nullable.yaml \
  --edits /absolute/new-seal/edits.json \
  --root /absolute/path/previously-nonexistent-root \
  --setup "$PWD/.local/draft-yaml-import/draft-yaml-import-setup" \
  --binary "$PWD/web/xpanel-controller"
```

任何 setup mode 前核新的 network namespace、capi/HOME、仅 up lo/loopback 地址、无外向 route/gateway/TCP listener。HTTP/CDP 默认从 18080–18084 选不同端口且避开两个 fixture SSHPort；可选 `--port` 仍受原条件约束。每个 Controller/Chrome PID 核同 namespace/capi UID；DB 与随机持久 key 只在新 root，重开使用同 DB/key 和新 PID/profile。正常 resolver/codec/polling 不改，不加停用开关、替身、seam、SSH 服务或假响应。

正常固定顺序为：已保存 Node/四非法 local→明确 YAML File/Cancel 三零与全 DB-local→确认完整六字段返回/四文本→同 DB/key 新 PID/profile 回读→原 Basic Submit 四完整 local/原 Save→完整十四字段 Compile→nullable YAML Save/GET/null 文本及五消费者和 Clients saved Binding 只读→原文本显式恢复数组/Save/第二次完整十四字段 Compile。五次 Version 为 initial、primary+1、edit+2、nullable+3、restore+4。每阶段保六字段、metadata、other/身份/Binding/A/B/history/applied，以及全 schema/29 表所有 columns/rows/BLOB；Compile 和 nullable 消费者（含 Clients 访问）另核全库零写。

Clients 访问放在 Certificates 读取后、原 Templates 导航前：`/clients`→`Exact Client ID`（`expected.compile.selected_client_id`）→`Read identity`→`Saved Node`（`input.target.ID`）。原 Binding 从 `input.bindings` 的同 NodeID/ClientID 选择。等待 BindingEditor 挂载的自动 DraftView GET 完成，核完整 nullable Draft/inbounds=null、原 Binding.InboundIDs、每个 Unavailable checkbox 仍 checked、missing 说明和 disabled Save Binding；不额外 Reload 或移除/Save/PATCH/Unassign 引用。原 nullableSaved→nullable 全库零写和非 GET guard 覆盖此访问，Templates 截图及五消费者保持。

本次PM正常调用直接复用原W既有 `/work/xui/.worktrees/w14-draft-yaml-import-2247/.local/draft-yaml-import/draft-yaml-import-setup`（SHA256 a293c6113c23ef7c91bb190a9903b05b253a75c0c5db69da5a3dd0c33251b594）和 `/work/xui/.worktrees/w14-draft-yaml-import-2247/web/xpanel-controller`（SHA256 072caf1a2e55d0ab0db04fea2de7fee054a0d1581b494d8c1b22c22ae57af6af），来源与15产品blob已核；没有新build/copy。原五seal和八绝对参数只由原PM使用，入口/原件索引在Task，不公开业务值。

root 保原五文件 bytes（YAML 使用正确文件名）、来源/binary/setup hash、argv/env、network/PID/exit、实际 HTTP/两完整 Compile body、全 DB snapshots、四文本核对、cancel/numeric/未消费字段和 Controller/Chrome 日志。被动 native-fetch 观察沿原代码调用同一 fetch/原 args/原 Promise，仅读 File 和实际 response.clone 记录原 bytes/header；Inspector 缓存读取失败另记，不能制造成功。首失败保 root、输入/期望、实际 body/错误/snapshot/截图及退出清理记录；不解封换输入、修 expected 或重复跑绿。

PM interval11于2026-11-15T04:23:54.209946Z—04:24:08.649657Z以原五不同输入实际执行一次完整normal，passed/complete且原始六Document/五Version/metadata、两完整14响应/Config=json/全部状态和数组数字、File/Cancel/重开/Basic/六nullable consumer含Clients/restore与13全库快照逐链独核相符。运行时README SHA61425eaa与runner SHA bfbbfa4ad9616c3922815b4e43f051d7721897eae6a9d388431078a994325807固定；此后仅README结果说明变化，未重跑normal或产品检查。原W首公开normal及全部失败、interval10首依赖exit1、CDP两File request2/response2缓存缺项、只读Client traffic-policy GET404、npm阻止esbuild postinstall warning均保原。四主进程正常退出/六记录PID不存在及原封不变有据；新正常根和全部原件保留，不能重用。完整源码/输入来源及安全证据见Task interval11/12和原Issue2246/2247，五PM原值不供W/SUP。Conditional Templates required/default/__none__/切换按原JSON合同与component focused足够，saved-template条件正常UI未另观察；optional nullable Compile/逐阶段DOM/物理SQL-WAL/真实Node-Core-Agent-SSH-Apply-traffic不新增矩阵，A/applied仍fixture。完整产品PR和W生命周期由integrating PM负责，PM自身接受归档由SUP。
