# C10-F02 — Structured Draft patch persistence

PM17 / [Function #1273](https://github.com/wcyws/xui/issues/1273) / [tracking #1253](https://github.com/wcyws/xui/issues/1253)。唯一分支 `codex/pm17-c10-f02-1273`，target main，baseline `20c8ef48f7266566a3b7f865bff1e6153ed193b4`。PM建立唯一PR；Worker在实际assigned树detached提交，不创建分支/PR、不push。

## Worker route/current 与边界

唯一启动链：实际assigned cwd `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` → `docs/user/USER_DIALOGUE.md`索引 → `docs/archive/README.md`索引 → 本task（Worker route/current）；再读PM17 README、完整DELIVERY/GITHUB、PRODUCT相关中心保存/身份边界、F02和F21/F22直接合同与代码。核验真实Session、Luna/max/danger-full-access/never、当前Linux用户自有HOME/CODEX_HOME/config/auth ownership、sudo、Git/GitHub身份，不输出密钥。先commentary回报启动短包，PM核验后再实施。

仅在创建流程assigned工作树操作，不手工另建、不操作共享/work/xui或其他Role树。产品只新增 `internal/controller/drafts/patch.go`、`patch_test.go`；文档只修改本task。确需store改动先交PM判断；不改types/document/replace/preview、HTTP/app/PM04/PM10/compiler/deployment/shared contracts/go.mod/migrations。不得删除业务代码/fallback。关键产品选择、路径冲突、未授权业务删除沿 Worker→PM17→Supervisor 上报，普通实现细节先实际参考源码自主择优。

阶段性直接整理本task current/实现/最小验证，保留有效合同及证据，不只堆顶部。历史/索引超权限时给PM准确位置，由PM整理README/catalog；不读全史。必要历史仅F21/F22/F03 task中的既有接口证据；#1253 comment5653647172只用于旧stack保全，不恢复旧Role。/tmp/xui-pm17-f21-preservation、refs/pm17-preserve/pr-*以及#197/#201和#209→211→213→215旧base/独有提交全部保留，不rebase/delete。Worker不读取、管理或等待Zcode。

## 冻结接口与语义

`NewPatchService(repository PatchRepository)`；最小接口复用 `DraftWriter` 并提供 `GetOrCreate(context.Context,string)(Draft,error)`。`PatchDraft(ctx context.Context,nodeID string,patch Patch)(Draft,error)`。

`Patch` 只有四个可选typed字段：`Inbounds *[]InboundConfig`、`Outbounds *[]OutboundConfig`、`Core *CoreMetadata`、`RawPatch *RawPatch`。字段nil表示未提供/保留；非nil值整体替换该字段组。列表caller形成完整目标列表，显式空列表清空；不按ID合并、不引入JSON patch引擎或泛型框架。Core是完整显式metadata，零值可保存未配置态；RawPatch外层nil保留，非nil按Present/Value原值保存（含absent/null/value及大数文本）。SchemaVersion、NodeID、Version、timestamps不属于Patch。Traffic Policy/Quota和PM04身份/绑定不属于Patch；现有typed配置引用不等于策略body。

直接链：F21 GetOrCreate读取现有行或创建明确空态version1 → 对返回Document仅替换已提供组 → Version加1 → F22 Save并返回数据库实际结果。空Patch不增加额外特殊业务规则，仍保存并加1；新行首次patch返回version2。版本分配属于F02，F03继续原样保存caller Version。两个现有repository调用各自持有事务，本片不添加跨调用原子性/CAS/并发控制或重试，不声称并发合并保证。

编码/typed结构验证复用F22，错误零Draft且保留provider code/cause，不回显document/凭据。基础ctx/依赖诊断沿replace风格保持最小；不增加理论防御/测试矩阵。编码失败不得修改已有行；缺行时F21已创建空态是既有F21语义，不声称整个F02事务回滚。保存可编译性仍由preview检查；不调用编译、SSH、Push、applied，不造Profile provider。

18条F02直接边保持：callee F21/F22；16个caller以active catalog为准，本片不实现/宣称caller接入。C10-F10后继将raw merge-patch作为Document.RawPatch值保存，不把它当本服务结构化patch。

## 实读Reference

MHSanaei/3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：
- `internal/web/service/xray_setting.go:136–223` UpdateWarpXraySetting：先读现有模板、局部赋值、再Save。采用读当前内容→仅选定字段变更→真实保存；不采用map重编码、静默no-op、Warp业务、身份兜底或healing。
- `internal/web/service/setting.go:347–390` getSetting/saveSetting/setString：采用实际持久值/错误传播，不采用default map。

PM实读缓存 `/tmp/xui-pm17-f03-evidence/reference/xray_setting.go`、`/tmp/xui-pm17-f21-preservation/reference/3x-ui/internal/web/service/setting.go`；Worker已复核相关源码。XUI持久typed Document天然定义字段组，因此用可选typed字段直接衔接，不另发明raw JSON merge。版本递增来自F02当前合同，参考不拥有XUI版本语义。沿用既有3x-ui Reference ID，无pin变更。

## 最小完成证明

真实app.OpenControllerDB/RunControllerMigrations→real storedrafts Repository→F02连续patch→close/reopen读回，证明未选typed字段保留、选中字段替换/清空、Core/RawPatch三态大数保持、版本逐次+1和数据库时间。证明实际编码失败已有行不变、provider错误零结果/cause；不重验前序F21/F22/compiler，不做全仓/安全/覆盖率矩阵。可复用replace_test已有真实DB fixture。

`/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/drafts -run '^TestPatchDraft'`，gofmt、git diff --check。Worker提交后自然返回final、实际路径、命令与限制；PM在自身assigned树独立检查fixed head并验收合并。无workaround/授权未完成债。

## 已交付实现与验证（2026-09-14）

实际 Worker session `01a09bb6-e4d6-7a33-bcf5-6b04aeb84196` 在 assigned
`/home/capi/.codex/worktrees/07ff/xui`，按 Luna/max、danger-full-access/never 从冻结提交
`ce7d10dd` detached 实施；当前用户 `capi` 的 HOME/CODEX_HOME/config/auth ownership、sudo 和 GitHub
身份 `wcyws` 已 fresh 核验。未创建工作树、分支或 PR，未 push，也未操作共享 `/work/xui`、其他 Role 树或保全资源；唯一 PR #1274 与分支仍由 PM 管理。

已实现且仅修改两个产品文件：`internal/controller/drafts/patch.go` 定义四字段 `Patch`、复用
`DraftWriter` 的 `PatchRepository` 与 `NewPatchService`；`PatchDraft` 先经 F21 `GetOrCreate`，只替换
非 nil 的 Inbounds/Outbounds/Core/RawPatch 组，递增 Version，再经 F22 `Save` 返回真实持久 Draft。
空 Patch 仍保存并递增；provider 错误直接保留 code/cause 并返回零 Draft；不调用编译、Push、applied、
身份/Binding、Traffic Policy/Quota 或 Profile provider。`patch_test.go` 覆盖真实 migration→连续局部
patch→close/reopen、未选字段保留、列表替换/清空、Core 零值、RawPatch absent/null/大数、空 Patch
递增、编码失败保行和 provider 错误。

当前 focused 验证已通过：
`/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/drafts -run '^TestPatchDraft'`。
格式化使用 `/home/capi/.local/go1.27.1/bin/gofmt`，`git diff --cached --check` 通过；Worker 已在
detached HEAD 提交且未 push，PM 在自身 assigned 树独立核验固定提交、验收、合并和生命周期收口。

## PM独立验收与生命周期

PM在assigned 5bf9/xui验收fixed head `e9d8987f1cad827208075243d23e679f2e088df5`，Worker最终 `05583a5ddd14d5737986491ed1de078c3a1b5e5e` 两个产品文件与该head完全一致。全文检查实现/调用链/数据流及最小测试；fresh focused命令4/4 PASS，gofmt/diff-check PASS；日志 `/tmp/xui-pm17-f02-evidence/pm-patch-tests.log`，[独立验收](https://github.com/wcyws/xui/pull/1274#issuecomment-5654761002)。按PM意见复用replace_test既有fixture，未改replace_test，未做业务返修/删除。

drafts产品树 `e6b71099bc899a11d84d4fb820464d992a73c979`；store/drafts树 `3ef2a243d20ab9058d70958da5b9a0a2477331bc` 与baseline不变。验收后只有文档变化；README提供真实构造与caller边界。F02及18条直接边的双方catalog已同步，existing edge拓扑无变化；本次Reference证据保留本task，不新增ID或改变pin。

Worker已自然native completed/error=null，提交时assigned07ff干净detached；PM归档并核对archived list，无Active Worker。唯一PR #1274合并、#1273关闭及本轮branch/干净临时worktree终态见[tracking #1253](https://github.com/wcyws/xui/issues/1253)，不展开下一Function。旧stack/preservation目录/refs及共享工作树全部保全。Zcode: none(F02主线必需保存provider；#287仅新Reference ID触发，本次沿用3x-ui，无新增ID)。
