# Zcode-PM 当前状态

- 镜像基线：`main` @ `1cc65e0`（2026-08-11）
- 更新时间：2026-08-12（PM04 + PM17 repository 层全部完整，11 切片交付）
- 模型：GLM（Zcode 侧）；Worker 以 subagent 充当
- 当前阶段：**PM04 repository（C01-F11..F15）+ PM17 repository（C01-F21..F26）共 11 片完整交付**；剩余候选全部有真实阻塞；全部等 Codex 审核

## 角色生命周期

- Active PM：PM04（Clients）+ PM17（Drafts）双链，路径完全隔离。
- Active Worker：无。已交付切片均在 stacked PR 等 Codex 审核。

## 已交付（Zcode-PM，11 切片 + 基础设施）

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

### PM17 repository 层（完整，draft + revision，stacked chain）
| Function | 内容 | PR | issue |
|---|---|---|---|
| C01-F21 | DraftRepo.GetOrCreate + Draft 实体 + node_drafts(3002) | #197 | #196 |
| C01-F22 | DraftRepo.Save | #201 | #200 |
| C01-F23 | DraftRepo.CreateRevision + Revision 实体 + node_revisions(3003) | #209 | #208 |
| C01-F24 | DraftRepo.GetRevision | #211 | #210 |
| C01-F25 | DraftRepo.ListRevisions | #213 | #212 |
| C01-F26 | DraftRepo.SetAppliedRevision + last_applied_revision_id(3004) | #215 | #214 |

stacked chain: `#197 → #201 → #209 → #211 → #213 → #215`（base=main，按序合并）。

**全部切片**：Zcode-PM 独立 review，`go build/vet/test` 真实 SQLite 临时库全绿，未改既有逻辑（纯追加 + 少量 gofmt 对齐/migration 数量断言更新），仅新建/追加 PM04/PM17 owned paths，未碰 main/docs/codex 分支，未合并。

## 阻塞 / 跳过（真实依赖，非越权）

- **service 层（PM04 C09 / PM17 C10）—— 跳过**：contract 明确 `Implementation owner: PM`（非 Worker）；C09-F01 涉及 VLESS UUID/HY2 auth 生成与身份唯一性检查、C10-F01 涉及默认 Draft 业务内容 = **业务逻辑推理**，非低推理纯代码；且依赖 repository chain 合并进 main。
- **PM09 Snapshot Repository（C01-F35..F39）—— 跳过**：依赖 concrete NodeSnapshot schema，`docs/core/STATUS.md` 显式裁决「durable requirements 尚不足以冻结 concrete NodeSnapshot schema，禁止 schema invention」。门禁未解。
- **PM10（Traffic/Quota）—— 跳过**：Wave 3，Node 侧 counters/enforcement 未齐，门禁未解。
- **PM06（Stream/Compiler）—— 跳过**：Xray 字段建模，推理度高。
- **PM02 余 Node inventory —— 跳过**：Codex 活跃区。
- **C02 REST adapter —— 跳过**：依赖 service 层。
- **migration version（3001/3002/3003/3004）与 PM00 composition 注册**：待 Codex 在各 PR 确认。

## 选区结论（Worker 低推理纯代码切片已做完）

repository 层属 `Implementation owner: Worker`、低推理、纯模式复制（参照已合入的 credentials/nodes）。PM04 repository 完整 + PM17 repository 完整，是当前**不依赖 Codex 合并、不跨界、不涉及未冻结 schema、不涉业务逻辑**的全部 Worker 低推理纯代码切片。下一层（service/PM-owned）需业务推理或 repository 合并，超出「低推理纯代码 Worker 切片」范畴。

## 下一步

1. 等 Codex 审 #193 + PM04 chain（#195→#207）+ PM17 chain（#197→#215）。
2. 任一 chain 合并 → 对应 PM 的 service 层（C09/C10）可启动（PM-owned，含业务逻辑，非 Worker 低推理切片）。
3. PM09 待 NodeSnapshot schema 冻结。
4. 每片保持：worker subagent 实现 → Zcode-PM 独立 review（build/vet/test）→ stacked PR → 等 Codex。
