# Zcode-PM 当前状态

- 镜像基线：`main` @ `1cc65e0`（2026-08-11）
- 更新时间：2026-08-12（**所有未开垦 Worker repository 完整：5 PM / 33 片**）
- 模型：GLM（Zcode 侧）；Worker 以 subagent 充当
- 当前阶段：**所有「未开垦 + Worker-owned + 低推理 + schema 已冻结 + 不依赖合并」的 C01 repository 切片全部交付**；34 PR 全 OPEN 等 Codex

## 已交付（Zcode-PM，33 切片 + 基础设施，34 PR 全 OPEN）

### 基础设施
| PR | 内容 |
|---|---|
| #193 | `zcode_docs/` 镜像（裁 supervisor/reviewer + CHARTER/STATUS + 各 PM worker 任务文件） |

### 5 个 PM 的 repository 层（全完整，stacked chains）

| PM | repository 层 | 片数 | chain | 表/migration |
|---|---|---:|---|---|
| PM04 | client(Create/Get/Update/Delete/List)+ binding(Upsert/Get/ListByNode/ListByClient/Delete) | 10 | #195→#225 | global_clients(3001)/node_client_bindings(3005) |
| PM17 | draft(GetOrCreate/Save)+ revision(Create/Get/List/SetApplied) | 6 | #197→#215 | node_drafts(3002)/node_revisions(3003)/last_applied(3004) |
| PM15 | template(Create/Get/Update/List/Delete) | 5 | #227→#235 | templates(3006) |
| PM11 | relay(Create/Get/Update/List/Delete) | 5 | #237→#245 | relay_links(3007) |
| PM12 | cloudflare(CreateProvider/ListProviders/CreateHostname/UpdateHostname/ListHostnames)+ cert(CreateProfile/ListProfiles) | 7 | #247→#259 | dns_providers(3008)/hostnames(3009)/certificate_profiles(3010) |

**全部切片**：Zcode-PM 独立 review，`go build/vet/test` 真实 SQLite 临时库全绿，纯追加/新建 owned paths，opaque payload（token/配置不泄漏），未碰 main/docs/codex 分支，未合并。

## Completion audit：所有未开垦 Worker repository 已做完

C01 repository Function 全集（catalog 权威）与状态：
- **PM04 C01-F11..F20**（client+binding）：✅ Zcode done
- **PM17 C01-F21..F26**（draft+revision）：✅ Zcode done
- **PM15 C01-F40..F44**（template）：✅ Zcode done
- **PM11 C01-F45..F49**（relay）：✅ Zcode done
- **PM12 C01-F50..F56**（cloudflare+cert）：✅ Zcode done
- PM02 C01-F06..F10/F57..F61（node+credential）：Codex 已合入 main（非未开垦）
- **PM00 C01-F27/F28/F30/F32/F33/F34**（TaskRepo）：**Codex 活跃区**（PM00 有 10 worker 文件，controller platform 进行中）→ 跳过
- **PM09 C01-F35..F39**（Snapshot）：**NodeSnapshot schema 显式未冻结**（STATUS line 119 裁决禁止 schema invention）→ 跳过

结论：**所有「0 worker 未开垦 + Worker-owned + callee none + 低推理纯模式复制 + opaque payload + schema 已冻结 + 不依赖 Codex 合并 + 不跨界」的 C01 repository 切片 = 33 片，全部交付。**

## 阻塞 / 跳过（真实依赖）

- **PM00 TaskRepo（C01-F27+）**：PM00 Codex 活跃区，非未开垦。
- **PM09 Snapshot Repository**：NodeSnapshot schema 未冻结。
- **service 层（C09/C10/C21 等）**：`Implementation owner: PM`（非 Worker）+ 业务逻辑（VLESS UUID/HY2/默认 Draft/relay 配置/CF API 调用），依赖 repository 合并。
- **PM10/PM06/PM13/PM14**：无 C01 repository（非 store 持久化层）或 Wave 门禁/推理度。
- **C02 REST adapter**：依赖 service。
- **migration version（3001-3010）与 PM00 composition 注册**：待 Codex 确认。

## 下一步

1. 等 Codex 审 34 PR（#193 + 33 切片），按 stacked chain 顺序合并。
2. repository chain 合并后 → service 层（PM-owned，业务推理）可启动。
3. PM09 待 NodeSnapshot schema 冻结。
4. 每片保持：worker subagent 实现 → Zcode-PM 独立 review（build/vet/test）→ stacked PR → 等 Codex。
