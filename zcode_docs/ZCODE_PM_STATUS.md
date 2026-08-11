# Zcode-PM 当前状态

- 镜像基线：`main` @ `1cc65e0`（2026-08-11）
- 更新时间：2026-08-11（PM04 + PM17 双链首切片交付后）
- 模型：GLM（Zcode 侧）；Worker 以 subagent 充当
- 当前阶段：两条并行 PM 链首切片均交付，等 Codex 审核

## 角色生命周期

- Active PM：**PM04（Clients）+ PM17（Drafts）** 双链，路径完全隔离（`clients` vs `drafts`）。
- Active Worker：无。两链首切片 worker 均已完成，产出在 PR 待 Codex 审核。

## 已交付（Zcode-PM）

| PM | Function | 内容 | 分支 | PR | issue | 验证 |
|---|---|---|---|---|---|---|
| PM04 | `C01-F11` | ClientRepo.Create + Client 实体 + global_clients(3001) | `zcode/pm04-c01-f11-…` | #195 | #194 | build/vet/test ✅ |
| PM17 | `C01-F21` | DraftRepo.GetOrCreate + Draft 实体 + node_drafts(3002) | `zcode/pm17-c01-f21-…` | #197 | #196 | build/vet/test ✅ |

基础设施：`zcode_docs/` 镜像（PR #193，含 CHARTER/STATUS/两 PM worker 任务文件）。

## 选区依据（低推理 / 纯代码 / 大工作量）

| PM | 领域 | 函数/点 | worker 现状 | Zcode 适配度 |
|---|---|---:|---:|---|
| **PM04** | Clients/Bindings/Repos | 29 / 77 | 1(Create 待合) | 首选，模板成熟 |
| **PM17** | Drafts/Revisions | 23 / 65 | 1(GetOrCreate 待合) | Wave2，门禁仅 PM00 |
| PM09 | Telemetry/Dashboard | 42 / 113 | 0 | Wave3，门禁待解 |
| PM10 | Traffic/Quota | 43 / 127 | 0 | Wave3，门禁待解 |
| PM06 | Stream/Compiler | 37 / 108 | 0 | 跳过：Xray 建模推理度高 |
| PM02 余 | Node inventory 剩余 | ~10+ | 22 | 跳过：Codex 活跃区 |

排除：PM02(Codex 活跃)、PM00/PM01/PM03/PM05/PM07/PM08/PM16(已有 worker 或 Codex 推进)、PM06(Xray 字段建模推理度高)、PM11-PM15(Wave4-5 未解禁)。

## 阻塞 / 跳过（真实依赖，非越权）

- **PM04 CRUD 链线性**：C01-F12..F15 共享 C01-F11 冻结的 `Client` 实体与 `global_clients` 表；一 Function 一 PR 惯例下需 C01-F11 合并后从更新 main 切。
- **PM17 链线性**：C01-F22(Save)..F26 共享 C01-F21 的 `Draft` 实体与 `node_drafts` 表；需 C01-F21 合并后推进。
- **PM09/PM10**：Wave 3，Node 侧 metrics/events/counters 未齐，门禁未解。
- migration version（3001/3002）与 PM00 composition 注册：待 Codex 在各 PR 确认。

## 下一步

1. 等 Codex 审 PR #193（zcode_docs）/ #195（C01-F11）/ #197（C01-F21）。
2. C01-F11 合并 → 从 main 切 `zcode/pm04-c01-f12-client-repo-get`。
3. C01-F21 合并 → 从 main 切 `zcode/pm17-c01-f22-draft-repo-save`。
4. 两链按各自合并节奏串行推进 repository 层（C01-F13/F14/F15、C01-F22..F26）。
5. repository 层完整后再评估 C09/C10 service 与 C02 REST（仍受依赖顺序约束）。
6. 若用户授权 stacked 预做，可不等合并基于首切片分支连续推进（权衡：审核改动级联 rebase）。
