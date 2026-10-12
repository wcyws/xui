# PM13 — System Operations

- 建议波次：Wave 4
- 范围规模：30 个 Function ID / 90 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现 Debian apt/kernel/tuning/custom command 的 Controller/Node 垂直功能和 REST/IPC adapters。

## 边界

**负责：**
- `internal/controller/systemops`
- `internal/controller/httpapi/systemops`
- `internal/node/systemops`
- `internal/node/ipc/systemops`

**不负责：**
- DD/重装
- 任意远程命令平台
- 企业审计系统

## 输入与交付

**主要输入：**
- PM00 task contracts
- PM01 node platform
- PM03 transport
- PM09 event contract

**主要交付：**
- 实现 Debian apt/kernel/tuning/custom command 的 Controller/Node 垂直功能和 REST/IPC adapters。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Controller 系统操作编排** — C25-F01, C25-F02, C25-F03, C25-F04, C25-F05, C25-F06, C25-F07, C25-F08, C25-F09, C25-F10, C25-F11
2. **Node 系统操作实现** — N11-F01, N11-F02, N11-F03, N11-F04, N11-F05, N11-F06, N11-F07, N11-F08, N11-F09
3. **REST/IPC adapters** — C02-F49, C02-F50, C02-F51, C02-F52, C02-F53, N02-F15, N02-F16, N02-F17, N02-F18, N02-F19

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C02 | 5 | C02-F49, C02-F50, C02-F51, C02-F52, C02-F53 |
| C25 | 11 | C25-F01, C25-F02, C25-F03, C25-F04, C25-F05, C25-F06, C25-F07, C25-F08, C25-F09, C25-F10, C25-F11 |
| N02 | 5 | N02-F15, N02-F16, N02-F17, N02-F18, N02-F19 |
| N11 | 9 | N11-F01, N11-F02, N11-F03, N11-F04, N11-F05, N11-F06, N11-F07, N11-F08, N11-F09 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 task contracts
- PM01 node platform
- PM03 transport
- PM09 event contract

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 契约和 Debian/Linux 标准行为择优；记录 commit、文件及采用/不采用原因。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同

- 内核列表 GET 通过 C25-F04/共享SSH返回只读结果，不创建Task。[#2020 apt索引刷新](workers/apt-update.md)与[#2022具体内核包安装](workers/kernel-install.md)共用原同库Task/单Dispatcher/SSH：System准确三字段选择及影响确认后，原POST/202接受queued Task，真实apt/dpkg与原Tasks记录安装观察。安装不等于运行该内核；标准依赖/initramfs/hooks可能更新启动材料，未显式切换默认项/重启。断连/unknown不自动重试，默认启动项、系统升级/优化/重启、命令及独立Node IPC仍为后继。
- 会影响Core运行的操作必须保留中心目标配置、节点持久账本与已知限制，恢复后按PM08/PM10确认状态，不绕过额度停用。

## 当前状态

- PM tracking：[#1076](https://github.com/wcyws/xui/issues/1076)；当前唯一 integrating `PM13-2024` 直属稳定 `SUPERVISOR`，在唯一分支 `codex/pm13-kernel-default-2024` 以`54e5fdfd`冻结[#2024完整默认项合同](workers/kernel-default.md)，正式创建唯一 `WORKER-PM13-2024`；其实际持久thread/非空首turn/配置/cwd回执见任务与本题Issue/消息箱。目标为已安装内核/准确有效菜单与影响确认→原POST202/单Dispatcher/共享SSH→真实默认配置及回读→原Tasks/同DB-key新Controller-browser；冻结与启动不是交付，产品/材料/独立亲验/同PR文档及子链收口仍需完成。已accepted[#2022](workers/kernel-install.md)/[PR #2023](https://github.com/wcyws/xui/pull/2023)和旧[#2020](workers/apt-update.md)/[PR #2021](https://github.com/wcyws/xui/pull/2021)按原Issue/消息箱只读复用，不恢复旧Role/运行环境；#2020收尾缺失事实保持。
- C25-F01 系统信息读取与 C25-F04 内核列表 provider 已交付；C02-F50 已由
  [#1093](https://github.com/wcyws/xui/pull/1093) 接入 production
  `GET /api/v1/nodes/{id}/system/kernels`，handler、router 与 `BuildController` 的真实 provider 注入均存在。
- 下游[#1095](https://github.com/wcyws/xui/pull/1095)的只读kernel列表保持；正常System现可显式固定apt索引刷新或准确三字段内核包安装/最终确认，原POST/202返回queued九字段Task。两种POST局部互斥至真实settle；Node/API/list/选择换代隔离迟到结果，原Task保原Node。真实apt双流/结果沿原Tasks，真0后dpkg三字段installed才称安装完成；非0、未知退出/null和未确认安装保实情，同DB/key新进程回看原ID，旧未完操作不重放；kernel Refresh仍独立GET。
- 原#2020派工前独立节点/包名/版本、新DB/key正常Controller/SPA与真实Debian/认证SSH证明：索引A变化、B保持，真0/100/断连、SQL=SSE=页面/SSH双流及17表/schema保全，原[验收](workers/apt-update.md#pm独立验收与交付)保持。#2022 PM另用预先声明的Debian12 Bookworm真实包、独立Node A/B及fresh DB/key亲跑正常System确认→原202/Task→共享SSH真apt/dpkg→原Tasks/同key新Controller-browser；准确已配置包/官方镜像hash、真实initramfs/hooks和依赖原件、B真实apt锁失败/未安装、旧queued/running不重放及17表/schema保全通过，见[独立验收](workers/kernel-install.md#pm-独立验收与收口)。默认项/升级/优化/重启/命令与其它Task/Node IPC仍缺；旧[#1303/#1304](https://github.com/wcyws/xui/pull/1304)仅历史文档修复。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM13/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

[C25-F01 GetSystemInfo](workers/c25-f01-get-system-info.md)、[C25-F04 ListAvailableKernels](workers/C25-F04.md) 与 [C02-F50 HandleKernelList](workers/C02-F50.md) 保存现有 leaf/HTTP 接入证据，不表示安装、重启、Task/UI 运维整链完成。
