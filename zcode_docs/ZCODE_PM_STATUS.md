# Zcode-PM 当前状态

- 镜像基线：`main` @ `1cc65e0`（2026-08-11）
- 更新时间：2026-08-12（22 片 repository 交付：PM04/PM17/PM15 完整 + PM11 起步）
- 模型：GLM（Zcode 侧）；Worker 以 subagent 充当
- 当前阶段：**4 个 PM 的 repository 层交付**（PM04/PM17/PM15 完整 + PM11 起步），23 个 PR 全 OPEN 等 Codex

## 已交付（Zcode-PM，22 切片 + 基础设施，23 PR 全 OPEN）

### 基础设施
| PR | 内容 |
|---|---|
| #193 | `zcode_docs/` 镜像（裁 supervisor/reviewer + CHARTER/STATUS + 各 PM worker 任务文件） |

### PM04 repository（完整，client + binding，stacked chain #195→#225）
C01-F11 Create / F12 Get / F13 Update / F14 Delete / F15 List（client，global_clients 3001）/ F16 UpsertBinding / F17 GetBinding / F18 ListBindingsByNode / F19 ListBindingsByClient / F20 DeleteBinding（binding，node_client_bindings 3005）。issue #194/#198/#202/#204/#206/#216/#218/#220/#222/#224。

### PM17 repository（完整，draft + revision，stacked chain #197→#215）
C01-F21 GetOrCreate / F22 Save（draft，node_drafts 3002）/ F23 CreateRevision / F24 GetRevision / F25 ListRevisions / F26 SetAppliedRevision（revision，node_revisions 3003 + last_applied 3004）。issue #196/#200/#208/#210/#212/#214。

### PM15 repository（完整，template，stacked chain #227→#235）
C01-F40 Create / F41 Get / F42 Update / F43 List / F44 Delete（template，templates 3006，opaque payload）。issue #226/#228/#230/#232/#234。

### PM11 repository（起步，relay，#237）
C01-F45 RelayRepo.Create（relay_links 3007，opaque payload）。issue #236。

**全部切片**：Zcode-PM 独立 review，`go build/vet/test` 真实 SQLite 临时库全绿，纯追加/新建 PM owned paths，未碰 main/docs/codex 分支，未合并。

## 剩余同模式可继续（Worker 低推理纯代码 repository，未开垦）

| PM | Function | 现状 |
|---|---|---|
| PM11 | C01-F46 Get / F47 Update / F48 List / F49 Delete（RelayRepo，stacked on #237） | 同模式，可继续 |
| PM12 | C01-F50..F56（CloudflareRepo/CertificateRepo，dns_providers/hostnames/certificate_profiles，opaque payload） | 同模式，0 worker，可起步 |

## 阻塞 / 跳过（真实依赖）

- **service 层（PM04 C09 / PM17 C10 / PM15 / PM11）**：`Implementation owner: PM`（非 Worker），含业务逻辑（VLESS UUID/HY2 auth/默认 Draft/relay 配置），依赖 repository 合并。非低推理纯代码 Worker 切片。
- **PM09 Snapshot Repository（C01-F35..F39）**：NodeSnapshot schema 显式未冻结（STATUS line 119 裁决禁止 schema invention）。
- **PM10（Traffic/Quota）**：Wave 3，counter schema 同类未冻结门禁。
- **PM06（Stream/Compiler）**：Xray 字段建模，推理度高。
- **PM02 余 / PM00 Task**：Codex 活跃区。
- **C02 REST adapter**：依赖 service 层。
- **migration version（3001/3002/3003/3004/3005/3006/3007）与 PM00 composition 注册**：待 Codex 确认。

## 选区结论

repository 层（`Implementation owner: Worker`、callee none、低推理纯模式复制、opaque payload、不依赖合并、不跨界、不涉未冻结 schema）是目标的「能做的」核心。PM04/PM17/PM15 完整 + PM11 起步 = 22 片。剩余 PM11 F46-F49 + PM12 F50-F56 是同模式可继续项（下一轮或本会话续推）。

## 下一步

1. 等 Codex 审 23 个 PR（#193 + 22 切片），按 stacked chain 顺序合并。
2. 续推 PM11 F46-F49（stacked on #237）+ PM12 F50-F56（同模式 repository）。
3. service 层待 repository 合并 + PM-owned 业务推理。
4. PM09 待 NodeSnapshot schema 冻结。
