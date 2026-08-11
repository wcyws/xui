# Zcode-PM 当前状态

- 镜像基线：`main` @ `1cc65e0`（2026-08-11）
- 更新时间：2026-08-11（C01-F11 交付后）
- 模型：GLM（Zcode 侧）；Worker 以 subagent 充当
- 当前阶段：PM04 首切片 C01-F11 交付完成，待 Codex 审核

## 角色生命周期

- Active PM：**PM04（Clients, Node Bindings & Repositories）**。
- Active Worker：无。C01-F11 worker 已完成，产出在 PR #195 待 Codex 审核合并。

## 已交付（Zcode-PM）

| Function | 内容 | 分支 | PR | issue | 验证 |
|---|---|---|---|---|---|
| `C01-F11` | ClientRepo.Create + Client 实体 + global_clients migration(3001) | `zcode/pm04-c01-f11-client-repo-create` | #195 | #194 | build/vet/test ✅（PM 独立复跑） |

基础设施：`zcode_docs/` 镜像已建（PR #193，含 CHARTER/STATUS/PM04 worker 任务文件）。

## 选区依据（低推理 / 纯代码 / 大工作量）

| PM | 领域 | 函数/点 | worker 现状 | Zcode 适配度 |
|---|---|---:|---:|---|
| **PM04** | Clients/Bindings/Repos | 29 / 77 | 1(Create 待合) | 首选，模板成熟 |
| PM09 | Telemetry/Dashboard | 42 / 113 | 0 | Wave3，门禁待解（Node SSH/Slot） |
| PM10 | Traffic/Quota | 43 / 127 | 0 | Wave3，门禁待解 |
| PM02 余 | Node inventory 剩余 CRUD | ~10+ | 22 | 跳过：Codex 活跃区 |

排除：PM02(Codex 活跃)、PM00/PM01/PM03/PM05/PM07/PM08/PM16/PM17(已有 worker 或 Codex 推进)、PM06/PM11-PM15(高推理或 Wave4-5 未解禁)。

## 阻塞 / 跳过（真实依赖，非越权）

- **PM04 CRUD 链线性依赖**：C01-F12(Get)/F13(Update)/F14(Delete)/F15(List) 共享 C01-F11 冻结的 `Client` 实体与 `global_clients` 表；项目惯例为一 Function 一 PR（对齐 credentials C01-F57..F61 节奏）。故 C01-F12+ 需 C01-F11 合并进 main 后从更新 main 切出，避免 stacked 返工。
- **PM09/PM10**：Wave 3，依赖 Node 侧 SSH(PM03)/Slot(PM08) 未齐，门禁未解，跳过。
- migration version `3001` 与 PM00 composition 注册：待 Codex 在 PR #195 确认。

## 下一步

1. 等 Codex 审核 PR #193（zcode_docs）与 PR #195（C01-F11）。
2. C01-F11 合并后：从更新 main 切 `zcode/pm04-c01-f12-client-repo-get`，同模式推进 C01-F12。
3. 其余 PM04 切片（C01-F13/F14/F15）按合并节奏串行推进；C09 service / C02 REST 待 repository 层完整后再评估。
4. 若用户授权 stacked 预做 C01-F12+，可基于 C01-F11 分支连续推进（权衡：C01-F11 审核改动会级联 rebase）。
