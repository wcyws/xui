# C01-F22 — Save typed Draft

PM17；[Function #200](https://github.com/wcyws/xui/issues/200)；[tracking #1253](https://github.com/wcyws/xui/issues/1253)。唯一实现分支 `codex/pm17-c01-f22-200`，target main，基线 `36077d58975855c1e45e939d4ac0ac725016e21b`。[唯一产品 PR #1259](https://github.com/wcyws/xui/pull/1259) 由 PM 管理；Worker detached 提交，不另建分支/PR。

## 启动与路径

唯一启动链：实际 assigned cwd 中 docs/README.md → user/USER_REQUIREMENTS.md → user/USER_DIALOGUE.md 索引 → archive/README.md 索引 → 本 Worker task（Worker route/current）；并读 PM17 README、core/DELIVERY.md、GITHUB.md、PRODUCT/ARCHITECTURE 相关完整保存合同。先核验正式 Session、Luna/max/danger-full-access/never、当前 Linux 用户自有 HOME/CODEX_HOME/config/auth ownership、sudo、assigned cwd、fresh Git/GitHub；不输出秘密。只操作实际分配树，禁止改动共享 /work/xui、其他 Role 或历任保全资源。

Worker 唯一产品允许路径：`internal/controller/store/drafts/save.go`、`save_test.go`；`repository.go` 仅确有必要复用现有内部解码/错误 helper，不能改变 F21 业务。唯一文档允许路径为本 task。types/document/schema/migration/app/router/HTTP/BuildController、PM04/05/06、go.mod/go.sum 均禁止修改。需要扩路径先沿 Worker→PM17→Supervisor 提交精确原因。删除业务仍须用户批准。Worker 不读取、管理或等待 Zcode。

阶段性直接替换本 task 过时执行/验证内容，保留有效合同、Reference 和保全证据；索引/历史迁移等超出权限的修订给 PM 精确交接。PM 自行维护 README/tracking/catalog。只展开 accepted [Review #1249](https://github.com/wcyws/xui/issues/1249#issuecomment-5653618308)、[F21 task](c01-f21-persistent-draft.md)、#200/#201 与下列 stack 证据；不通读历史，不重验 F21/F04/F01，不开启下一 Function。

## 冻结 Save 合同

`(*Repository).Save(ctx context.Context, input drafts.Draft) (drafts.Draft, error)`；复用 `NewRepository(db, tx)` 与现有 Draft/Document，无新类型/存储结构。根链：真实 app migration 2008 → F21 GetOrCreate → F22 Save → close/reopen → F21 read。

- NodeID 是原样 UPDATE key，沿用 F21 非空且无首尾空白规则；nil context/非法 NodeID 返回 `invalid`，缺少 repository/db/tx 返回 `unavailable`。不引入反射 nil 或 callback 状态矩阵。
- 序列化复用标准 encoding/json 与既有 document schema/typed decode。结构/schema/编码错误在写入前失败；不做 compiler 协议校验、默认填充、版本/地址规范化或静默修复。
- 一次真实 `WithTx`，参数化 UPDATE `draft_version, document, updated_at`；不存在返回 `not_found`，不 INSERT/upsert。不修改 `created_at`，不盲信 caller 的 CreatedAt/UpdatedAt。更新后在同一事务 SELECT 并解码实际持久行；只有 commit 成功才返回该结果。读取/时间/事务失败回滚且零 Draft。
- `Version` 按 caller 的 int64 原值保存，不递增、不建乐观锁、不校验预期版本。服务递增属于 C10-F02（catalog 已明确），本片不扩为缓存/历史快照。
- UpdatedAt 是本次保存产生的一次 UTC 时间；CreatedAt 来自数据库。返回持久 typed 值，与 reopen 的 F21 读取一致。F21 的 JSON 表达约定保持：nil RawMessage 可编码 null；允许 JSON whitespace/escape 标准编码，RawPatch absent/null/value、number 文本及 typed/Core 字段值不得改变。
- SQL、序列化/结构、时间、context/transaction 失败稳定 code `drafts.repo_save_failed`，cause 支持 errors.Is/As；事件 `DRAFT_REPO_SAVE` 仅 op/phase/node_id。错误和日志不得回显 document/凭据，注意底层编码错误可能带输入值，必要时用最小安全文字包装保留 Unwrap。
- 保存不推进 applied，不写 PM04 身份/Binding 或 PM10，不调用 compiler/SSH；后继短事务冻结、C10-F06、Push/Agent writer 留在各自 Function。

## Reference 实读与取舍

PM 实读 `/tmp/xui-pm17-f21-preservation/reference/3x-ui/internal/web/service/setting.go:347–398`（commit `2730e4d071ae7d05225d44930463fccfa89b630e`，既有证据 commit，不改 null pin）：getSetting/saveSetting 分离读取和持久写入；采用明确 key/值持久化、错误上传，拒绝其 NotFound create、默认映射及字符串规范化。本片明确是 UPDATE existing typed Draft。

F21 的 Xray/3x-ui typed 分层 evidence 定向复用，不重做 compiler 研究。旧 #201 `0c7115c0b2ce9f0dee3d14e4461324005e8df0bd:internal/controller/store/drafts/repository.go` Save 实读：采用单次显式 WithTx/参数化 UPDATE，拒绝 opaque Payload、caller CreatedAt 返回及 callback 防御矩阵。现行 C10-F02 service 递增与 F22 保存 caller 版本无冲突。

## 最小证明

在 save_test.go 使用真实 app.OpenControllerDB/RunControllerMigrations → F21 创建 → F22 保存非默认 typed inbound transport/security/advanced、typed outbound、Core 原值与 patch → 关闭重开 → F21 读回等价。复用 F21 test fixture 可以，不把 SQL seed 当 Save 证据。覆盖三种 patch 与大数文本、caller version 原值、伪造 CreatedAt/UpdatedAt 无效、UpdatedAt 在本次调用时间范围；NotFound 后 SQL 确认无行。schema/编码失败前后原行完全不变，零结果、稳定 code/cause/诊断不回显内容。只必要针对性 cases，不全协议/安全/覆盖率/故障矩阵。

工具链 `/home/capi/.local/go1.27.1/bin/go`；直接 `go test -count=1 ./internal/controller/store/drafts -run '^TestSave'`，必要直接包编译与 gofmt/diff-check。PM 自身 assigned 树独立验收固定提交；不得让 Supervisor 代做终验/合并。

## 旧 stack 保全与继承

六级 exact heads/base/unique commits 见 [F21 task](c01-f21-persistent-draft.md#旧-stack-保全) 和 [tracking 原保全](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)。本轮 fresh 六级 refs 与 GitHub heads/base 未变，`git bundle verify /tmp/xui-pm17-f21-preservation/old-stack.bundle` 通过且 complete history；bundle/patch/metadata 和 `refs/pm17-preserve/pr-*` 不清理。

本片沿用 #200，旧 #201 因 opaque 合同及下游固定 base 关系保全关闭后才创建唯一替代 PR。#197 分支与 #201 分支继续暂停保留，后者仍为 #209 base；#209→#211→#213→#215 后四级未接管、未 rebase、未验收，不删除独有提交或其 base。

## 当前执行

PM `01a09b1d-f145-74c0-9872-ea955b4d38f5` 已 materialize 本 Worker 于 assigned `/home/capi/.codex/worktrees/1e07/xui`；PM 独立核验实际 `gpt-5.6-luna/max`、`danger-full-access/never`，capi 自有 HOME/CODEX_HOME/config/auth ownership 与 sudo 已核验。Worker 从冻结提交 `003b0ca7717b7f887f1ca8cc678b0a2af75fcdad` detached 启动，未建分支/PR，未修改共享树或保全资源。

实现已完成于本片唯一允许的两个产品文件：`internal/controller/store/drafts/save.go` 新增 typed `Repository.Save`，先用标准 `encoding/json` 与现有 `decodeDocument` 做 schema/结构/编码检查，再用一次真实 `WithTx` 参数化 UPDATE `draft_version/document/updated_at`；RowsAffected 为零映射 `not_found`，不插入。更新后在同一事务 SELECT 并解码真实持久行，保留数据库 `CreatedAt`、保存 caller `Version`、生成 UTC `UpdatedAt`，序列化失败使用安全文字包装并保留 cause；不推进 applied、不触碰身份/Binding、PM10、compiler 或 SSH。`save_test.go` 覆盖真实 migration→F21 创建→Save typed 非默认配置→close/reopen→F21 读回、三态 RawPatch/大数文本、版本/时间、NotFound 无插入、结构/编码失败原行不变、错误诊断和单次事务。

验证已通过：`/home/capi/.local/go1.27.1/bin/go test -count=1 ./internal/controller/store/drafts -run '^TestSave'`；gofmt 与 `git diff --check` 通过。最终 detached 提交 exact SHA 由 Worker 回执提供；按冻结范围未重验 F21/F04/F01、未运行全仓/安全/覆盖率/无关故障矩阵，未启动下一 Function；由 PM 在自己的 assigned 树独立验收、集成并负责 PR/Issue 收口。


## PM 独立验收与收口

PM 在自身 assigned 4938/xui 验收 `7e46aa629e73fa13b779b521c8f0cb8b995fd6a3`；产品两个文件及 store/drafts tree `5f58fe7c9b7e6bc5e98fd02a70ade07103b76025` 与 Worker final 完全一致。全文检查 Save/测试/fixture/真实 WithTx 后，fresh `go test -count=1 -v ./internal/controller/store/drafts -run '^TestSave'` PASS，gofmt/diff-check PASS；真实 app migration 2008→F21创建→F22 typed/Core/patch保存→close/reopen→F21读取与最小错误行为全部有运行证据。日志 `/tmp/xui-pm17-f22-evidence/pm-save-tests.log`，[验收评论](https://github.com/wcyws/xui/pull/1259#issuecomment-5653885476)。没有修改 repository.go 或 F21产品语义，不重验编译器/全仓。

Worker `01a09b23-93c4-7e10-8a8d-d72bffc60ae1` 已 native 自然 completed/error=null，最终提交 `eadb0086b22faa37c7303b75087b543c64f1c7c4`；PM归档成功并在归档列表确认，无 Active Worker。唯一 PR 合并、#200关闭和本轮branch/干净Worker树回收终态见 [tracking #1253](https://github.com/wcyws/xui/issues/1253)。下游未交付和旧stack保全边界不变，不开始下一Function。
