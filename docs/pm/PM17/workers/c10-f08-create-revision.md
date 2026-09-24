# C10-F08 — 保存同次编译整体为不可变版本

PM17；[Function #1332](https://github.com/wcyws/xui/issues/1332)；[tracking #1253](https://github.com/wcyws/xui/issues/1253)；协调 [#1330](https://github.com/wcyws/xui/issues/1330)。[领域入口](../README.md)。唯一分支 `codex/pm17-c10-f08-create-revision` → main；基线 `ee08b0f3b6c9a2a16cd3f5f57fc708de4367a7cf`。

## 启动与职责

从实际 assigned cwd 的 docs/README.md 唯一链开始：USER_REQUIREMENTS → USER_DIALOGUE索引 → archive索引 → 本Worker task；再读 DELIVERY/GITHUB 和相关实际代码。仅按需展开 [F06](c10-f06-frozen-compilation.md)、[F23](c01-f23-create-revision.md) 与 [Reviewer精确结论](https://github.com/wcyws/xui/issues/1325#issuecomment-5740303066)。不恢复已结束F06/F23，不通读历史。

正式 Worker 模型与reasoning按[DELIVERY当前矩阵](../../../core/DELIVERY.md#role-模型与-session-生命周期)、完全访问/never，核实当前Linux用户自己的HOME/CODEX_HOME/认证与sudo能力；继续原任务时由PM核当前配置。使用实际分配目录，不自行另建/替换工作树。Worker维护本task current/接口/Reference/证据，阶段性清理过时状态，保留有效证据与链接；不管理README/catalog/tracking或Zcode。普通选择先读Reference并自主择优；真实合同/ownership冲突沿 Worker→PM→Supervisor，不擅自扩界。

## 冻结最小合同

`NewRevisionService(writer RevisionWriter) *RevisionService`；`(*RevisionService).CreateRevision(ctx context.Context, frozen FrozenCompilation) (NodeRevision,error)`。`RevisionWriter` 仅 `CreateRevision(context.Context,NodeRevision)(NodeRevision,error)`。

直接接收一次真实CompileFrozen返回的整个值，不再调用F05/F06，不读取Draft/Client、不补全/重编译。一次crypto/rand生成16字节并hex为opaque revision ID，调用一次writer，精确传ctx和 `NodeRevision{RevisionID:id,Frozen:frozen}`，CreatedAt由repository生成，返回完整provider结果。可用私有generator seam证明生成失败；不增加公共ID配置/框架。生成错误零值且保留cause、不调用writer；provider错误原样保留且零值；nil依赖按现有service的简洁Unavailable风格，不引入reflect或重复frozen/schema/compiler验证。无重试、fallback、缓存或额外事务。

直接依赖F23已经实现真实SQLite append-only INSERT，migration2009已动态组合，重复ID Conflict/不覆盖。源码位于 `internal/controller/store/drafts/revision.go`、领域类型 `internal/controller/drafts/revision.go`。服务不拥有CreatedAt、事务和序列化；完整源Draft/Document/version/时间、Bindings/Clients与Compiled(Config/JSON/maps/Warnings/Validation/Trace)全部交付provider。

## 允许路径与边界

Worker产品仅 `internal/controller/drafts/` 本service和必要定向测试（优先新 create_revision.go / create_revision_test.go，集成测试可独立文件）；不改已有业务行为。Worker文档仅本文件。PM唯一集成README、F06/F23 task精确下游状态及 FUNCTION_CONTRACTS.md / active_function_ownership.csv 的C10-F08和F06/F23相关句；现有调用边F08→F23不变。

不修改store/migration/app/HTTP/compiler/PM04，不实现GetRevision、Push/Bundle/节点Apply、策略/usage，不保存Draft或推进applied，不新增假applied表作证明。不删已有业务/fallback。无workaround/本项未完成债。

严格保留 `/home/capi/.codex/worktrees/c002/xui` 及锁（前轮曾缺失后已恢复，不称始终存在）、`refs/pm17-preserve/pr-{197,201,209,211,213,215}`、旧分支与 `/tmp/xui-pm17-f21-preservation/`。旧#209 CLOSED未合并，旧链不是待办；禁止广泛prune或旧stack merge/rebase/删除。

## Reference 与方案依据

PM实读 remnawave/backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的 `src/modules/config-profiles/entities/config-profile.entity.ts:1–17` 与 `repositories/config-profile.repository.ts:35–85,152–195`，本机证据 `/tmp/pm17-f23-evidence/reference/`。采用显式配置实体/ID/时间和repository返回值边界，不采用mutable update、关联重读或Nest/Prisma框架。此源码不是immutable revision实现。

XUI基线 `internal/controller/nodes/create.go:29–47,65–82,121–128` 已采用私有ID生成seam、16字节crypto/rand+hex、一次持久化与原cause；采用该最小ID方式，不复制reflect/额外输入校验。`drafts/replace.go` 的单provider服务与错误零值为组织参考。Worker须实际读上述源码并记录采用/拒绝，无需新增Reference ID。

## 最小验证与交付

真实生产migrations及SQLite→Draft/PM04 repositories→CompileFrozen→服务→F23→SQL读回/reopen；先在冻结后改变源Draft/Client，再保存并证明原完整源/身份/产物保持。同一frozen两次调用生成不同ID且可追加。定向stub只用于ctx/整体/次数/provider返回值和生成失败/provider失败cause，不把stub当真实集成。失败无partial、不改已有持久状态；applied只声明无调用，不造状态。

建议 `go test ./internal/controller/drafts -run '^Test(CreateRevision|RevisionService)' -count=1 -v`，按实际命名确定；必要时F06定向回归。gofmt与git diff --check。禁止go test ./...、全量lint、覆盖率工程/无关矩阵。

提交推送唯一分支，创建唯一PR关联Closes #1332与tracking #1253；给exact head、路径、命令/结果、限制与下游示例，更新本task后自然结束。PM独立验收、合并、归档及清理，不自派新Function。

## 当前状态

PM `01a0bdd6-e400-72c1-952c-4e5ebf410f2b`，assigned3627；Worker实际 assigned cwd 为
`/home/capi/.codex/worktrees/39c7/xui`，唯一分支为本文件指定的
`codex/pm17-c10-f08-create-revision`，基线与当前任务冻结提交已 fresh 核对。当前 Linux 用户为
`capi`，`HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`，gh 身份为 `wcyws`；本会话工具环境为
完全访问、approval `never`。当前环境通过 `/home/capi/.local/go1.27.1/bin/go` 提供 Go 工具链。旧
c002/锁、六个 `refs/pm17-preserve`、旧分支与 `/tmp/xui-pm17-f21-preservation/` 均已核对保留，未
prune、checkout、rebase、merge 或删除旧 stack。

## Worker current evidence (2026-09-20)

- 产品固定验收 HEAD 为
  `39b1d0cfaff3c9657e186bd7c70548ce0e18f54a`，产品 `internal/controller/drafts` tree 为
  `7e9135620b8d82968fa2d993a95f6e0e3e8a5cd7`；该 head 新增 `RevisionWriter`、
  `NewRevisionService(writer)` 和 `CreateRevision(ctx, frozen)`。服务一次生成 16 字节
  `crypto/rand` opaque hex ID，一次把完整 `FrozenCompilation` 传给 F23 writer；输入 `CreatedAt`
  保持零值，由 repository 生成；生成失败不调用 writer，provider 错误返回零值并保留原 cause，成功
  原样返回 provider 持久结果。没有重读 Draft/Client、重编译、重试、缓存或额外事务。
- `internal/controller/drafts/create_revision_test.go` 覆盖一次调用、直接传递原 context、完整冻结值、生成失败、
  provider 返回非零 partial 时仍返回零值、原 cause 和 unavailable 依赖；生成失败由注入私有 generator
  stub 证明不调用 writer。
  `create_revision_integration_test.go` 使用真实 app migrations、Draft/PM04 repositories、
  `CompileFrozen`、F23 SQLite repository，冻结后修改源 Draft/Client，同一 Frozen 两次追加不同 ID，
  关闭并 reopen 后直接 SQL 读回两行完整 Frozen 及变更后的源表；成功保存后另以副本
  `Compiled.Config` 含 `func` 触发真实 F23 JSON 编码错误，验证 service 零值、`errors.As` 保留
  `json.UnsupportedTypeError`、revision 行和既有 Draft/Client 源值不变。该失败仅验证编码边界，未扩展事务矩阵。
- 补强后定向验证通过：
  `/home/capi/.local/go1.27.1/bin/go test ./internal/controller/drafts -run '^(TestRevisionService|TestCompileFrozen)' -count=1 -v`；
  gofmt 与 `git diff --check` 通过。未重复全包测试，未运行全仓测试、全量 lint 或覆盖率工程。
- Reference 实读并采用 `/tmp/pm17-f23-evidence/reference/config-profile.entity.ts` 与
  `config-profile.repository.ts` 的显式实体/ID/时间与 repository 返回边界；拒绝 mutable update、
  关联重读及 Nest/Prisma 框架。并实读 `internal/controller/nodes/create.go`，采用其私有生成器、
  16-byte `crypto/rand` + hex、一次持久化的最小形状。
- 允许路径仅本 service、定向测试和本 task；store/migration/app/HTTP/compiler、旧 F23、旧 stack、
  PM README/catalog/tracking 均未修改。唯一产品 [PR #1333](https://github.com/wcyws/xui/pull/1333)
  已关联 `Closes #1332` 与 tracking `#1253`；PM 独立验收见
  [comment 5748600198](https://github.com/wcyws/xui/pull/1333#issuecomment-5748600198)。无本项未完成债。

## PM独立验收与生命周期

PM `01a0bdd6-e400-72c1-952c-4e5ebf410f2b` / assigned3627 已核 Astra/medium/full/never；Worker `01a0bdd9-d994-78b0-95c7-afc459efadb7` / assigned39c7，PM读取实际rollout核实 **gpt-5.6-luna/max/danger-full-access/never**，自有capi HOME/CODEX_HOME与gh wcyws。Worker最终自述未暴露细分模型不替代这份实际元数据；无模型切换。Worker最新turn自然completed/error=null，final `ac1e82cd0646aba2a3d2831481d8699be0f82a7f`，已由PM归档，无Active Worker。PM接管原分支，未创建其他Worker/分支/PR。

[独立验收](https://github.com/wcyws/xui/pull/1333#issuecomment-5748600198) fixed `39b1d0cfaff3c9657e186bd7c70548ce0e18f54a`；Worker final仅task变化，drafts产品树均 `7e9135620b8d82968fa2d993a95f6e0e3e8a5cd7`。PM在自己的assigned cwd以Go1.25.0执行：

```sh
/usr/local/go/bin/go test ./internal/controller/drafts -run '^(TestRevisionService|TestCompileFrozen)' -count=1 -v
/usr/local/go/bin/gofmt -l internal/controller/drafts/create_revision*.go
git diff --check
```

8项顶层测试PASS，格式/diff-check通过，日志 `/tmp/pm17-f08-evidence/pm-tests.log`。独立读三个产品/测试新文件与直接F06/F23 provider，主链一次ID/一次writer，完整数据闭合。测试具体边界见上节；真实错误检查比较已有revision行、源Document和Client UUID，不冒称比较全库或不存在的applied字段。无全仓测试/全量lint/覆盖率；Worker初次额外跑过同一drafts全包，PM未重复，补强后只跑定向集。

本次PM只集成README、本task、F06/F23精确下游状态与两catalog的C10-F08及F06/F23相关句；534 IDs/points/ownership/calls不变，原F08→F23调用边无需改动。相对链接和diff-check已核，无新增跨owner缺口/未完成债。PR初次描述shell引用误执行定向测试并产生两个空文件，Worker已清理并以JSON body-file修复原PR，产品树不变；无第二PR。

PR #1333合并前核对final与验收产品树一致；merge SHA、分支及干净Worker目录回收终态由 [tracking #1253](https://github.com/wcyws/xui/issues/1253) 最终回执记录。PM目录/任务生命周期由Supervisor收口。保留旧stack/c002恢复后目录与锁、六refs和原证据包，不广泛prune。

下游按README示例先处理CompileFrozen错误，再 `drafts.NewRevisionService(repository).CreateRevision(ctx,frozen)`，返回的`revision.RevisionID/Frozen/CreatedAt`可供后继选择。GetRevision/HTTP/Push/Bundle/策略/Apply仍独立后继，本PM不接新Function。

Zcode: none（F08为当前Codex必需provider且同路径任务；#287无新增Reference ID，#288/#289/#292 UI/export Reserve未因本项触发）。
