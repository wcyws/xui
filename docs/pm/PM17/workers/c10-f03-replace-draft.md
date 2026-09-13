# C10-F03 — Replace typed Draft configuration

PM17 / [Function #1269](https://github.com/wcyws/xui/issues/1269) / [tracking #1253](https://github.com/wcyws/xui/issues/1253)。唯一分支 `codex/pm17-c10-f03-1269`，target main，intake `75fdb62437d1ac90d2a045eb64bd2d0c704b0c7a`。PM 管理唯一 [PR #1270](https://github.com/wcyws/xui/pull/1270)；Worker 在实际 assigned 树 detached 提交，不建分支/PR、不 push。

## Worker route 与权属

唯一启动链：实际 assigned cwd 的 `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` → `docs/user/USER_DIALOGUE.md` 导航 → `docs/archive/README.md` 索引 → 本 task（Worker route/current）；再读 PM17 README、DELIVERY/GITHUB、PRODUCT/ARCHITECTURE 相关保存边界和精确 F03/F22 catalog。核验实际 Session、Luna/max/danger-full-access/never、当前 Linux 用户自有 HOME/CODEX_HOME/config/auth ownership、sudo、fresh Git/GitHub，不输出秘密。Worker 先通过 commentary 返回启动短包；PM 已完成 materialize、权限与合同核验后授权实现。

只在创建流程实际 assigned worktree 操作，不手工建树、不切共享 /work/xui。Worker 只新增 `internal/controller/drafts/replace.go`、`replace_test.go`，文档仅本 task。现有 store 接口足够，不改 store、types/document/preview、migrations、app/router、PM04/compiler/shared contract、go.mod/sum。路径扩展、关键业务冲突或业务删除沿 Worker→PM17→Supervisor 上报；不得擅删业务/fallback。阶段性整理本 task 的实现/验证/Reference 与交接，直接替换失效内容，保留有效合同和证据；历史迁移或索引超权时给 PM 精确位置，由 PM 按 archive 规则处理。PM 自己维护 README/catalog/tracking。Worker 不读取、管理或等待 Zcode。

历史仅展开 F21 task 的类型/序列化合同、F22 task 的 Save 合同、F06 task 的既有接口；必要时 #1249 accepted comment5653618308。前序已交付不重验，不展开旧 stack；/tmp/xui-pm17-f21-preservation 与 refs/pm17-preserve/pr-*、历任资源和共享树全保留。

## 冻结合同

Supervisor 本轮接受：完整 Draft input + F22 direct edge 可精确化为 `(*ReplaceService).ReplaceDraft(ctx context.Context, input Draft) (Draft,error)`；构造 `NewReplaceService(writer DraftWriter)`，最小 `DraftWriter.Save(context.Context,Draft)(Draft,error)` 直接由真实 storedrafts.Repository 满足。

- caller 负责目标 NodeID、显式 Version 和完整 typed Document；不把导入源 NodeID/版本默认转成目标或替 caller 分配版本。F03 保存 caller Version，不递增；F02 的递增合同独立。
- 先基础 schema 检查，最小复用当前 `DocumentSchemaVersion` 和标准 encoding/json；保持 F21/F22 的 typed 序列化范围，不另建 validator/规则系统，不复制 store SQL/decoder。schema 不匹配在调用 Save 前返回 invalid；JSON 编码/结构失败在持久写入前失败（复用 F22 已有检查即可），错误不回显配置且 cause 保留。不要重复实现存储层已有规则。
- 通过上述检查后，直接一次调用真实 Save；全部 Document 替换，不能 merge 或补默认。返回真实持久值，包括 caller Version、数据库 CreatedAt 和本次 UpdatedAt。NotFound 不插入；F21 初始化属于 caller 的显式动作，F03 不读、不调用 GetOrCreate/GetTx、不隐式建行。
- 失败返回零 Draft；依赖错误保留 code/cause，采用已有领域错误风格。只保留必要 ctx/依赖/schema 诊断，不加反射 nil、重试或理论防御矩阵，不输出 document/凭据。
- Typed/Core/RawPatch 三态与大数文本按 F22 原约定保存；schema 基础验证不等于 compiler 协议/引用/Core 可运行验证，允许保存未配置状态与暂未可编译的编辑。
- 不复制 PM04 用户/绑定，不推进 applied，不调用编译器/SSH/Push，不添加 Profile provider。

直接调用 C01-F22；C08-F05/C10-F04/C27-F06 后继 caller 负责构造目标完整 Draft 并消费本服务，本片不声称其已接入。无 workaround/额外技术债。

## Reference 实读

PM 实际读取 MHSanaei/3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`（证据 commit，manifest pin 不变）：
- `internal/web/service/xray_setting.go:27–90` 的 SaveXraySetting→CheckXrayConfig→saveSetting：采用先基础结构验证、后整份保存的 service 链；拒绝 Unwrap/healing、Stats/DNS routing 注入、Core 校验和运行相关策略。
- `internal/web/service/setting.go:347–390` 的 getSetting/saveSetting/setString：采用明确 key/值持久写入和错误传播；拒绝 NotFound create/default map。参考没有 draft_version，版本语义以本项目 F03完整 input/F22 为准，不发明递增。

实读材料 `/tmp/xui-pm17-f03-evidence/reference/xray_setting.go`（按 exact commit 下载）和 `/tmp/xui-pm17-f21-preservation/reference/3x-ui/internal/web/service/setting.go`。Worker 已按 exact commit 复核上述实际源码；实现保留先 schema 边界检查、后单次 Save 和错误传播，拒绝 wrapper healing、路由注入、Core 运行校验、默认值和缺行创建。

## 最小验收

真实 `app.OpenControllerDB/RunControllerMigrations` → F21 GetOrCreate → `NewReplaceService(realRepository).ReplaceDraft` → F21 读回/close-reopen。连续两份不同的完整 Document，证明旧 inbound/outbound/Core/patch 不被 merge；保留 typed 值、显式 caller Version、数据库 CreatedAt/UpdatedAt。覆盖 schema 无效在 Save 前失败（仅此需要最小计数 stub）、实际编码失败原行不变、缺行 NotFound 不插入；最小必要输入/依赖错误即可，不扩测试矩阵。不做全仓、compiler、F21/F22 重验或安全/覆盖率工程。

Go `/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/drafts -run '^TestReplaceDraft'`，gofmt 与 git diff --check。PM 在自身 assigned 树独立验固定提交，再处理 README/catalog、PR merge 和 Worker 生命周期。Worker 完成后提交产品和 task，返回 exact commit、变更路径、最小验证与限制，自然结束；不自行派下一 Function。

## 当前执行

PM `01a09b93-1beb-7433-8217-0f8e9e06798a`，assigned `/home/capi/.codex/worktrees/9d0a/xui`；本 Worker Session `01a09b98-2e61-75c1-b121-29de6297cf06` 实际 assigned `/home/capi/.codex/worktrees/887b/xui`，已自然完成并归档，真实 `gpt-5.6-luna/max`、`danger-full-access/never`。当前 Linux 用户为 `capi`，自有 HOME/CODEX_HOME；config/auth 由 `capi` 持有，sudo 非交互可用，GitHub 当前账号为 `wcyws`，`origin/main` 读取正常；不记录凭据内容。Worker 从 clean detached `2aa4dea45fe4365b3bc54d7512ea627b1791dfaa` 实施，未建分支/PR、未 push、未切共享 `/work/xui`。

已实现仅限 `internal/controller/drafts/replace.go` 与 `internal/controller/drafts/replace_test.go`：`NewReplaceService(writer DraftWriter).ReplaceDraft` 检查 context、依赖和 `DocumentSchemaVersion`，通过后一次调用 F22 `Save`；provider 错误原样保留，失败返回零 Draft；不复制编码/typed decoder，不递增版本、不隐式建行、不 merge/default、不推进 applied、不调用 compiler/SSH/Push。测试覆盖真实 migration→F21 创建→两份不同完整 Document 替换→F21 close/reopen 读回，及 schema-before-Save、编码失败保原行、缺行 NotFound 不插入、依赖 cause/零结果。当前 focused 验证已通过：`/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/drafts -run '^TestReplaceDraft'`、gofmt、`git diff --check`；未运行全仓、前序 F21/F22/compiler 重验或无关安全/覆盖率矩阵。

产品和 task 文件已在本 assigned detached 树形成提交；Worker final 与 PM 独立验收固定 SHA、唯一 PR 及生命周期证据见下节；README/catalog/tracking 由 PM 同步。当前无产品冲突、路径扩大或业务删除 blocker；后继 caller 接入仍未声称完成。


## PM 固定验收与生命周期

PM 在自身 assigned 9d0a/xui 集成/验收 `907261e5d9f2f0c7fab98ca95e105538f655fa7c`；Worker final `9481996c2286612520df92317854d0aeac3d3f20` 的两个产品文件逐项相同。全文检查调用/数据流与最小测试，独立 fresh `go test -count=1 -v ./internal/controller/drafts -run '^TestReplaceDraft'` 5/5 PASS、gofmt/diff-check PASS；日志 `/tmp/xui-pm17-f03-evidence/pm-replace-tests.log`，[PR验收](https://github.com/wcyws/xui/pull/1270#issuecomment-5654590518)。无返修。

固定 drafts tree `170e41a5ed030e40b4f747a1926a2977f48bb1e7`；store/drafts tree `3ef2a243d20ab9058d70958da5b9a0a2477331bc` 与基线一致。验收后只更新文档，final/merge同树及branch/worktree收口证据留 tracking #1253。README 与 F03及四个直接邻居的catalog已同步；四条已有edge核对相符，无拓扑变化。三个后继caller/HTTP/app未接入，接口不暗示其完成。

唯一 Worker 已 native completed/error=null 后归档，archived list 确认；无 Active Worker，不派下一Function。PM 负责本 PR merge 和生命周期，旧stack与历任保全资源不动。Zcode: none(主线必需保存provider；#287无新Reference ID不触发)。
