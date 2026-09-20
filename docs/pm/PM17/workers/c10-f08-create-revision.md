# C10-F08 — 保存同次编译整体为不可变版本

PM17；[Function #1332](https://github.com/wcyws/xui/issues/1332)；[tracking #1253](https://github.com/wcyws/xui/issues/1253)；协调 [#1330](https://github.com/wcyws/xui/issues/1330)。[领域入口](../README.md)。唯一分支 `codex/pm17-c10-f08-create-revision` → main；基线 `ee08b0f3b6c9a2a16cd3f5f57fc708de4367a7cf`。

## 启动与职责

从实际 assigned cwd 的 docs/README.md 唯一链开始：USER_REQUIREMENTS → USER_DIALOGUE索引 → archive索引 → 本Worker task；再读 DELIVERY/GITHUB 和相关实际代码。仅按需展开 [F06](c10-f06-frozen-compilation.md)、[F23](c01-f23-create-revision.md) 与 [Reviewer精确结论](https://github.com/wcyws/xui/issues/1325#issuecomment-5740303066)。不恢复已结束F06/F23，不通读历史。

正式 Worker 使用 Luna/max、完全访问/never，核实当前Linux用户自己的HOME/CODEX_HOME/认证与sudo能力；不可用时由PM确认并在同一任务切Terra/max。使用实际分配目录，不自行另建/替换工作树。Worker维护本task current/接口/Reference/证据，阶段性清理过时状态，保留有效证据与链接；不管理README/catalog/tracking或Zcode。普通选择先读Reference并自主择优；真实合同/ownership冲突沿 Worker→PM→Supervisor，不擅自扩界。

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

PM `01a0bdd6-e400-72c1-952c-4e5ebf410f2b`，assigned3627；实际Astra/medium/danger-full-access/never，capi HOME=/home/capi、CODEX_HOME=/home/capi/.codex、gh wcyws、sudo -n true已核；fresh fetch无prune，main/origin/main/HEAD均为上述基线。Worker待创建。
