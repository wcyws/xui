# PM01 文档复查证据 — #1311

总任务 [#1303](https://github.com/wcyws/xui/issues/1303)，本领域 [#1311](https://github.com/wcyws/xui/issues/1311)，tracking [#21](https://github.com/wcyws/xui/issues/21)。本次仅文档，不新增 Function 或改变产品。阅读基线 `307a6767c3ca72f7de418ed07d88d5d94340e921`。

## 实际全文范围与处理

下表每份已读基线全文；范围不是扫描命中数。修订后的全文再次复核；既有测试结果均为文件所列固定提交的历史证据，本轮未重跑产品测试或部署 systemd/Xray。

| 文件（README的任务索引可直达） | 基线全文行数 | 处理 |
|---|---:|---|
| `README.md` | 139 | 修正PM08已消费状态与Agent/健康缺口；删除旧Role状态；补全23任务索引；保留Reference段给#1307。 |
| `workers/n00-f01-init-node-contract.md` | 11 | 明确config writer目标尚缺。 |
| `workers/n00-f03-agent-config-only-unit.md` | 34 | 删除旧派遣/允许路径指令；纠正InitNode/LoadAgentConfig签名并区分目标根链。 |
| `workers/n00-f03-xray-service-1188.md` | 35 | 修正#1190消费与旧版本断言修复状态；保留Reference与验证。 |
| `workers/n01-f01-serve-agent-ipc.md` | 60 | 保留有效接口与独有验证证据；未发现需删除的旧执行段。 |
| `workers/n01-f02-load-agent-config.md` | 11 | 保留有效接口与独有验证证据；未发现需删除的旧执行段。 |
| `workers/n01-f04-agent-health.md` | 11 | 保留已交付实现证据，明确目标unhealthy成功data尚缺。 |
| `workers/n02-f01-listen-unix-socket.md` | 13 | 明确direct bind与清理阶段现存RENAME_NOREPLACE机制的区别，保留风险裁决证据。 |
| `workers/n02-f02-register-command.md` | 9 | 保留有效接口与独有验证证据；未发现需删除的旧执行段。 |
| `workers/n02-f03-handle-command.md` | 13 | 保留有效接口与独有验证证据；未发现需删除的旧执行段。 |
| `workers/n02-f04-validate-command-version.md` | 9 | 保留有效接口与独有验证证据；未发现需删除的旧执行段。 |
| `workers/n02-f06-recover-command-panic.md` | 9 | 保留有效接口与独有验证证据；未发现需删除的旧执行段。 |
| `workers/n02-f07-handle-agent-health.md` | 11 | 明确partial+error被dispatcher丢弃，与API目标分开。 |
| `workers/n03-f01-open-state-db.md` | 9 | 保留有效接口与独有验证证据；未发现需删除的旧执行段。 |
| `workers/n03-f01-root-portable-test.md` | 9 | 保留有效接口与独有验证证据；未发现需删除的旧执行段。 |
| `workers/n03-f02-migrate-state-db.md` | 11 | 补当前v1-v6组合及单运行状态。 |
| `workers/n03-f02-slot-migration-composition.md` | 135 | 删除旧启动/等待/A-B执行合同；保留固定提交legacy升级证据。 |
| `workers/n03-f02-traffic-migration-composition.md` | 111 | 删除旧启动/等待/v4当前态；保留同库provider与升级保全证据。 |
| `workers/n03-f02-v5-consumer-assertions.md` | 93 | 删除旧派遣/v5当前态；保留固定测试修正与v6后继。 |
| `workers/n03-f03-with-state-tx.md` | 9 | 保留有效接口与独有验证证据；未发现需删除的旧执行段。 |
| `workers/n03-f04-get-meta.md` | 9 | 保留有效接口与独有验证证据；未发现需删除的旧执行段。 |
| `workers/n03-f05-set-meta.md` | 9 | 保留有效接口与独有验证证据；未发现需删除的旧执行段。 |
| `workers/node-artifact-build.md` | 166 | 删除旧环境启动/路径授权；保留双架构、manifest、negative proof与固定提交。 |
| `workers/node-install-foundation.md` | 13 | 区分当前agent binary leaf与xnode安装/重启目标。 |

## 对照范围与结论

- 启动文档全文：docs/README、USER_REQUIREMENTS、USER_DIALOGUE索引、archive/README索引、PM_INDEX、DELIVERY、GITHUB、ZCODE_COLLABORATION、STATUS、catalog/README。没有独立PM01 route，领域导航由PM_INDEX与本README承担。
- 产品局部全文：PRODUCT“中心保存与节点应用”至“Agent配置合同”（54–125）及“节点自下载与执行前校验”（190–207）。catalog定向全文：PM01全部24行、FUNCTION_CONTRACTS 6490–6795与7038–7117；API_COMMANDS Node commands至公共wire（112–165）；调用边只查询PM01相关行，不代表全仓调用图终验。
- 源码全文：install 的 bootstrap、agent_install、upgrade、layout、environment、directories、templates、units、xray_unit；cmd/xnode/bootstrap；agent 的 config/health；ipc/common 的 listener、registry、version、panic、health adapter、dispatch、serve；state/core 的 state/migrate/tx/meta；migrations/node 的 core/traffic/slots definitions；tools/release/xnode/build-artifacts.sh；xray/start_configured_core.go。另读 runtime_status.go 1–140（生产binder装配），command/command.go完整DTO；migrate_test.go仅定位读取v6/replay/回滚断言，未称全文审查测试目录。
- `NewRuntimeStatusProvider`真实装配installer，`StartConfiguredCore:26`调用绑定；[PR #1190](https://github.com/wcyws/xui/pull/1190) MERGED `399c001d1cacc83930c39baa39ba37945d7bad5f`。原“PM08尚需接入”已删除。该启动原语不等于完整Apply或业务ready。
- `MigrateStateDB`组合core v1、traffic v2/v3/v5、slots v4/v6；[PR #1184](https://github.com/wcyws/xui/pull/1184) MERGED `0b19d8bd076fc67c3b5cf45a213faa3d5ed92711`。v6保留唯一旧active来源但写unknown，无active不造行，最终移除core_slots；旧v4/v5仅保留固定SHA升级证据，不留另一套当前执行合同。
- writer、RunAgent、cmd/xnode-agent与scheduler未闭合，ServeCommands与reader只有基础能力；有效规划保留。N00-F02/F06当前只安装/替换agent binary，不能冒充xnode安装/升级与Agent重启目标。
- 健康缺口：FUNCTION_CONTRACTS:6648/6792、API_COMMANDS:118/162与对应CSV要求unhealthy成功data；health.go对probe error返回partial+error，adapter透传error，handle_command.go丢弃partial。已精确报Supervisor并获确认纳入#1304 STATUS；本轮不改目标或产品。

## 验证与未覆盖边界

仅允许 `docs/pm/PM01/**`；README的Reference通用规则段保持基线原文，仍由Reviewer [#1307](https://github.com/wcyws/xui/issues/1307)负责，不计为本领域已修。无其他PM全文审查、catalog/API修改或产品验收；未读取或改动旧stack与保全refs。

本轮纯文档diff与 `git diff --check` 通过；46个本地Markdown引用（含锚点）检查无错误，23任务索引完整，Reference段与基线逐字相同；已复查旧执行文字清理。PR review、merge和分支/工作区终态见#1311与#21的最终回执。新增本表仅记录实际范围与证据，不保存旧派遣快照。
