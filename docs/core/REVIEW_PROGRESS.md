# 全面文档处理进度

更新时间：2026-09-12。本任务只处理文档；不启动产品开发，不删除业务代码。

## 授权与当前结果

用户要求审查产品、函数与整个框架，随后明确覆盖Supervisor/Reviewer/PM/Worker职责，使用agent避免上下文过长，并要求本任务专门把文档改到位。最新清理规则是直接删除无效/过时/错误内容，不仅标记保留；用户原始表达与仍有效的技术证据保留。

上一轮产品spec与541个原函数合同的阅读不能被扩大成全部文档全文审核。本轮采用独立批次补读和交叉复核，实际范围如下。

## 实际覆盖

| 范围 | 实际阅读与处理 | 证据 |
|---|---|---|
| 入口、用户要求、Role路由、DELIVERY/GITHUB及技能 | 11份治理文件全文；修改职责/交接/文档责任与单一入口 | [Role报告](REVIEW_2026-09-12_ROLE_GOVERNANCE.md) |
| 产品、架构、Reference、状态、旧READINESS | current正文及旧沙盘全文；修正合同、删除旧状态/无效沙盘 | [core报告](REVIEW_2026-09-12_CORE_DOCS.md) |
| 18PM README | 全文2806行，更新各Role文档义务和领域调用/产品合同 | [PM报告](REVIEW_2026-09-12_PM_WORKER_DOCS.md) |
| 全部88份原任务文档 | PM00 21份1731行；PM01/02 42份3969行；其余25份2108行，均全文分批读取；删除或精简过时内容 | Role、[PM01/02](REVIEW_2026-09-12_HISTORICAL_WORKERS.md)、PM报告 |
| 函数与调用/API目录 | 前轮541原函数全文证据承接；本轮逐项迁移有效职责并修订新目标图、删除旧目录 | [目录报告](REVIEW_2026-09-12_CATALOG_REVISION.md)、[完整合同](../catalog/FUNCTION_CONTRACTS.md) |
| 产品字段迁移与独立复核 | 保留Xray字段/Relay预设/计量口径；对照原spec补回节点生成证书私钥，检查Role与旧任务残留 | [CONFIG_FIELDS](CONFIG_FIELDS.md)、[最终复核](REVIEW_2026-09-12_FINAL_CHECK.md) |
| 外部参考 | 已有固定Xboard/1Panel/Xray/ACME/reinstall源码研究；本轮补查Xboard重置与1Panel SSH | [Xboard](REFERENCE_2026-09-12_XBOARD.md)、[1Panel](REFERENCE_2026-09-12_1PANEL.md) |

逐文件范围见[覆盖表](REVIEW_2026-09-12_DOCUMENT_COVERAGE.csv)。行数是阅读时版本，不代表最终文件长度；被删除文件仍可在覆盖表记录其阅读与处理结果，不保存旧执行内容。

## 清理与保留

- 已删除旧规划Role/启动/Worker包/状态模板/固定测试Gate、重复函数/调用/API表、失效状态快照和旧双槽阶段报告；有效字段与函数细节进入current。
- 既有任务只保留当前仍需消费的接口、错误/数据流和必要验证来源；旧账号、模型、审批/合并职责、等待/blocked等执行指令直接删除。
- 原始用户对话保留用于核对裁决；未将全部历史对话、所有源码与测试全文重读。Zcode未启用，不执行其协议；失效旧派遣提示已删除。
- 文档内容修订、函数ID集合一致或链接通过，不等于产品实现正确、所有Function已实现或运行验收通过。

## 已完成用户裁决

1. B 重置后迟报用量按中心收到时间入新周期，接受迟报占用新额度。
2. SSH 首次接入自动记录 host key，已记录密钥或地址变化后由 UI 确认。

两项已结合 Reference 并按用户确认同步 PRODUCT、ARCHITECTURE、PM02/03/10 与相关目录/API。中心离线继续服务、恢复补账及可能超额也已明确接受，不再询问。最终变更与验证见[总报告](REVIEW_2026-09-12_OVERALL.md)。

## 收尾交接

用户要求尽快收尾、不中断已派任务；所有agent已完成。上轮在旧基线核对530函数/1562点/783边与455处链接；本次远端集成后的结果以下段为准。继任 Supervisor 已核对并收敛已决事项残留；后续按[交接记录](DOCUMENT_HANDOFF.md)完成文档 Git 生命周期，当前进度见[STATUS](STATUS.md)。

## 正式接管与远端文档集成

2026-09-12，Supervisor `01a09617-d2f8-7d01-ad41-2b302b12d828` 在 assigned `/work/xui` fresh 接管。两个辅助 agent 只做本轮文档集成，没有创建正式 PM/Worker。

- 保全原始 212 项工作区状态、tracked patch、文件与 SHA-256 清单；本地 main/worktree 保持不被覆盖。
- 对比 fresh `origin/main` 的 `9d1e38cf58e9fd40337b530a104032c1f7230cef`，保留新增 C02-F76/C29-F17/N03-F23/N03-F24。当前 **534 Functions / 1571 points / 788 唯一调用边 / 18 PM**；13 个退役 ID 不恢复。
- 修正旧基线对 Task、Snapshot、PATCH、持久 counter 与 Web 页面的遗漏；PM README 通过固定 SHA 路由保留 109 份远端新增任务记录。原文与有效技术证据继续保留，旧 Slot 实现不作为产品目标或任务授权。
- 保留原文已明确的三种节点计量模式、节点自行下载与校验，以及 Task wire、Node PATCH、pinned TLS、Relay service identity 合同；本轮单配置、全局用户额度、迟报与 SSH 确认裁决优先。
- 核对唯一 ID、退役隔离、calls/edges/反向 caller、PM 数量与点数、完整合同覆盖、集成树相对远端只有文档变化及 Markdown 引用。此为文档与持久证据集成，不是产品终验或对远端全部新增任务再做全文审查。

唯一 Git 生命周期记录见 [Issue #1167](https://github.com/wcyws/xui/issues/1167)，commit/PR/merge 与保留工作区条件以其 live 证据为准。

## capi 接替与收口核对（2026-09-13）

用户指定当前 capi Supervisor 接替中断的 root Supervisor，继续 Issue #1167。当前任务实际模型为 gpt-6-astra / medium，使用自身认证；root 原任务与 shared worktree 保留。

本轮复核 534 个唯一 Function、1571 points、788 条唯一调用边及反向 caller、18 PM 的 ID/数量/点数、13 个退役 ID 隔离、完整合同覆盖；全部通过。集成保留远端新增 138 份文档，只排除已退役的重复旧规划 trace matrix。正文 Markdown 链接/锚点检查通过；已排除代码块中的 Go 泛型，前任记录中的 `(err)` 不是真实链接问题。相对远端只有文档差异，`git diff --check` 通过，共享 index 与 main 未改变。

验证脚本与接管快照位于 `/home/capi/.codex/task-artifacts/xui-docs-1167-20260913`；辅助脚本使用该目录内 PyYAML，不改项目依赖。本轮为既有文档集成结果的恢复核对，不声称再次全文审查所有文档，也未运行产品端到端验收。唯一文档分支 `codex/docs-1167-canonical-integration` 已提交 [PR #1168](https://github.com/wcyws/xui/pull/1168)；GitHub 最终状态以该 PR 与 Issue #1167 为准。
