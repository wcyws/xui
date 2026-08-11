# Zcode-PM 当前状态

- 镜像基线：`main` @ `1cc65e0`（2026-08-11）
- 更新时间：2026-08-11（PM04 repository 层完整 + PM17 draft 起步）
- 模型：GLM（Zcode 侧）；Worker 以 subagent 充当
- 当前阶段：**PM04 repository 层（C01-F11..F15）完整交付**；PM17 draft（C01-F21/F22）交付；全部等 Codex 审核

## 角色生命周期

- Active PM：**PM04（Clients）+ PM17（Drafts）** 双链，路径完全隔离。
- Active Worker：无。已交付切片均在 stacked PR 等 Codex 审核。

## 已交付（Zcode-PM）

### 基础设施
| PR | 内容 |
|---|---|
| #193 | `zcode_docs/` 镜像（裁 supervisor/reviewer + CHARTER/STATUS + 各 PM worker 任务文件） |

### PM04 repository 层（完整，stacked chain）
| Function | 内容 | PR | issue |
|---|---|---|---|
| C01-F11 | ClientRepo.Create + Client 实体 + global_clients(3001) | #195 | #194 |
| C01-F12 | ClientRepo.Get | #199 | #198 |
| C01-F13 | ClientRepo.Update | #203 | #202 |
| C01-F14 | ClientRepo.Delete（binding 级联技术债） | #205 | #204 |
| C01-F15 | ClientRepo.List + ClientFilter seam | #207 | #206 |

stacked chain: `#195 → #199 → #203 → #205 → #207`（base=main，按序合并）。

### PM17 draft 链（起步，stacked chain）
| Function | 内容 | PR | issue |
|---|---|---|---|
| C01-F21 | DraftRepo.GetOrCreate + Draft 实体 + node_drafts(3002) | #197 | #196 |
| C01-F22 | DraftRepo.Save | #201 | #200 |
| C01-F23 | DraftRepo.CreateRevision + Revision 实体 + node_revisions(3003) | #209 | #208 |

stacked chain: `#197 → #201 → #209`（base=main）。

**全部切片**：Zcode-PM 独立 review，`go build/vet/test` 真实 SQLite 临时库全绿，纯追加不改既有代码，仅新建/追加 PM04/PM17 owned paths。

## 选区依据（低推理 / 纯代码 / 大工作量）

| PM | 领域 | 函数/点 | 现状 | 适配度 |
|---|---|---:|---:|---|
| PM04 | Clients/Bindings/Repos | 29/77 | repository 层 5/5 完整 | repository 完整 |
| PM17 | Drafts/Revisions | 23/65 | draft 2/6，revision 0/4 | revision 可继续 |
| PM09 | Telemetry | 42/113 | 0 | Wave3 门禁未解 |
| PM10 | Traffic/Quota | 43/127 | 0 | Wave3 门禁未解 |
| PM06 | Stream/Compiler | 37/108 | 0 | 推理度高，跳过 |
| PM02 余 | Node inventory | ~10+ | 22 | Codex 活跃区，跳过 |

## 阻塞 / 跳过（真实依赖）

- **PM04 service 层（C09-F01..F12）**：依赖 repository 层（C01-F11..F15）合并进 main；本批 stacked chain 合并前不启动。
- **PM17 revision 层（C01-F23..F26）**：可继续 stacked on #201（同 store/drafts 包，新 node_revisions 表 + NodeRevision 实体），低推理 Create/Get/List 模式。
- **PM17 service 层（C10）**：依赖 draft/revision repository 合并。
- **PM09/PM10**：Wave 3，Node 侧未齐，门禁未解。
- **migration version（3001/3002/…）与 PM00 composition 注册**：待 Codex 在各 PR 确认。

## 下一步（明确可继续项）

1. 等 Codex 审 #193 / PM04 chain(#195→#207) / PM17 chain(#197→#201)。
2. **PM17 revision 链**（可立即继续，不依赖 Codex 合并）：
   - C01-F23 DraftRepo.CreateRevision（NodeRevision 实体 + node_revisions 表，UNIQUE(node_id, revision_number)）
   - C01-F24 GetRevision / C01-F25 ListRevisions / C01-F26 SetAppliedRevision
3. PM04/PM17 repository 合并后 → service 层（C09/C10），仍受依赖顺序与路径隔离约束。
4. 每片保持：worker subagent 实现 → Zcode-PM 独立 review（build/vet/test）→ stacked PR → 等 Codex。
