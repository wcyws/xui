# Zcode-PM 当前状态

- 镜像基线：`main` @ `1cc65e0`（2026-08-11）
- 更新时间：2026-08-11（Zcode 启动）
- 模型：GLM（Zcode 侧）；Worker 以 subagent 充当
- 当前阶段：建立 `zcode_docs/` 基础设施（PR#1），随后进入 PM04 未开垦区

## 角色生命周期

- Active PM：**PM04（Clients, Node Bindings & Repositories）** —— 未启动，0 worker，纯未开垦。
- Active Worker：无（PR#1 基础设施先行）。

## 选区依据（低推理 / 纯代码 / 大工作量）

| PM | 领域 | 函数/点 | worker 现状 | 模式 | Zcode 适配度 |
|---|---|---:|---:|---|---|
| **PM04** | Clients/Bindings/Repos | 29 / 77 | 0 | credentials 的翻版(repo+service+httpapi+migrations) | 首选 |
| PM09 | Telemetry/Dashboard | 42 / 113 | 0 | read model + snapshot | 待门禁核对 |
| PM10 | Traffic/Quota | 43 / 127 | 0 | store + counters | Wave3，门禁待解 |
| PM02 余 | Node inventory 剩余 CRUD | ~10+ | 22 | 已有模板 | **跳过**：Codex 活跃区 |

被排除：PM02（Codex 活跃）、PM00/PM01/PM03/PM05/PM07/PM08/PM16/PM17（已有 worker 或属 Codex 推进）、PM06/PM11-PM15（高推理或 Wave 4-5 未解禁）。

## PM04 起步计划

- 门禁核对：PM00 store core（已就绪：transaction runner/migrations/store）、PM05 client identity（C11-F05 已合入 PR#30）。**门禁判定：已解。**
- 第一切片：`C01-F11 ClientRepo.Create(ctx, client)`
  - 模块 C01 / repository / 2 点；错误码 `CLIENT_REPO_CREATE`；SQLite 临时库测试（事务/唯一约束/not-found/重开持久化）。
  - 路径：`internal/controller/store/clients`（新建）+ `migrations/controller/clients`（新建）。
  - 模板：`internal/controller/store/credentials`（C01-F57 CredentialRepo.Create 已合入）。
  - 调用方：`C09-F01 CreateClient`（后续切片）。
- 分段顺序（PM04 README 建议）：C01 repository(10) → C09 service(12) → C02 REST(7)。

## 已完成

- （暂无）

## 阻塞 / 跳过

- （暂无）

## 下一步

1. PR#1：`zcode/docs-mirror` 建立本目录（本文件所在 PR）。
2. 核对 C01-F11 真实代码基线（`internal/controller/store/credentials` 模板、GlobalClient 字段契约）。
3. 切 `zcode/pm04-c01-f11-client-repo-create`，写 worker 任务文件，派 subagent 实现。
