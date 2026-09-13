# Raw patch 交付与故障后 Supervisor 接管

2026-09-13。本记录补齐前任未完成的文档任务 [#1229](https://github.com/wcyws/xui/issues/1229) / [#1230](https://github.com/wcyws/xui/pull/1230)，是本次接管证据，不是新的启动链或新一轮 Supervisor 交接请求。

## 接管结论

用户已创建并指定 Supervisor `01a09a65-32e3-7830-890c-62247d25832b` 接替 `01a099dd-2ed9-7d70-96f2-fb0df46a1730`。当前 assigned `/work/xui`；实际 rollout Astra medium、danger-full-access/never，capi 自身 HOME/CODEX_HOME/config/auth ownership、sudo 与 GitHub wcyws 已核验。前任任务已通过正式工具归档，c002 工作区保留。

共享工作区保留旧 main `06ccb0e3`，其文档停在早期 #1176，不能直接恢复为当前任务。fresh origin/main 为 `df35321ea8366d3cfadb8d3fbf9f9d140e552087`。远端 STATUS 也滞后：#1224 已 MERGED、#1223 CLOSED；C17-F07 #1228 已 MERGED、#1227 CLOSED。原 #1230 仅有两份冻结摘要，标题承诺的本文件尚不存在。本次继续同一文档 PR，补齐恢复结果和用户原文。

## 实际阅读与核对范围

全文读取现行 README、USER_REQUIREMENTS、USER_DIALOGUE、archive 索引、Supervisor 路由、DELIVERY、GITHUB、PRODUCT、ARCHITECTURE、STATUS、SUPERVISOR_REMINDER、catalog 导航、REFERENCES、近期编译交接、文档审查进度/总报告与 raw patch 用户批准原文。读取 PM06 README 和 PM07/PM08/PM10 当前能力/合同段；按 C17-F01/F07、C23-F09、N06-F01/F05、N07-F04/F08、N08-F06 精确核对 active catalog、生产入口和调用依赖。已读前任最后阶段记录和 PM 最终恢复证据。

这是 Supervisor 接管范围，不声称重读全部历史、所有 PM/Function 或重做产品终验。原文档全面审查的实际覆盖仍见 REVIEW_PROGRESS。

## 最近交付与故障断点

- C11-F07 helper：#1226 MERGED，#1225 CLOSED，提供 RFC7396 合并和独立 JSON 值树。
- C17-F07：#1228 MERGED，merge `df35321ea8366d3cfadb8d3fbf9f9d140e552087`，#1227 CLOSED。输入 RawPatchConfig 的同次 JSON/APIAddress/Inbounds，消费唯一 helper，保护管理 API、统计及受管身份；冲突字段错误/nil，合法高级字段保留。
- PM 原独立验收：Go1.27.1 定向 TestApplyRawPatch，官方 Xray26.7.28 配置加载及实际 StatsService/HandlerService；compiler tree `926e337bd79695c494c34d79d06b70f626e21bc3`。本次 PM 恢复核对已确认 merge 与验收产品树一致，不重复产品验收。
- 前任在等待 PM 合并收口时中断。PM `01a09a0a-0245-70c1-b317-604bc26ee636` 已归档但最后 turn interrupted、缺最终回报；本次仅恢复同一任务完成收口。Worker 生命周期始终由该 PM 核对，Supervisor 未联系或管理 Worker。

## PM 恢复终态

PM 已向本 Supervisor 返回最终短证据，native wait 确认本次恢复 turn completed、error null；随后归档成功且归档列表确认。无待返回 PM/Worker、无收口 blocker。

- [tracking 最终记录](https://github.com/wcyws/xui/issues/298#issuecomment-5652852426)已 fresh 回读。C17-F07 原进展写在 #298 正文，因此只查 comments 会遗漏；PM 已同步正文和最终评论，合并 README/task/catalog 指向该终态。
- final `470888f2` 和 merge 全树同为 `6c08162327ee5abd81b02ccbe711a85c989ea7d1`；compiler subtree 与独立验收一致，本 Supervisor 已用 Git 对象核对。
- [原独立验收](https://github.com/wcyws/xui/pull/1228#issuecomment-5652674504)证明本片测试/官方 Core 范围；恢复未重跑测试或改产品。产品只有 apply_raw_patch.go、apply_raw_patch_test.go、apply_raw_patch_integration_test.go。
- Worker 自然 final/completed 且仍归档，由 PM 核对；本地产品分支在无占用/全树一致/已合并检查后由 PM 定点删除，远端分支已消失。缺失的 0bd4/e0fe 不声称已确认主动回收。
- PM 恢复使用既有 Git 对象与 GitHub 管理，没有重建或切换产品工作区，也未动共享 index/其他历史资源。

## 后继能力与用户裁决

完整编译 C17-F01/final maps 未交付；PM10 C23-F09 必须消费同次最终产物及冻结身份/资格。Node counter/collection-policy、真实 VLESS 移除和 Bundle/检查/单运行状态/启动原语已经存在，不能再按旧缺口重复派遣。

PM10 评估/执行、中心用户贡献入账/资格同步、Agent composition、revision/Bundle/完整 Apply 与运行确认仍未闭合。后继从完整编译的真实依赖核对开始，由 owning PM 处理最小任务；只读交接不是实现授权模板，不以旧候选队列代替 fresh 选择。临时 Core 验证不代表完整配额、HY2 enforcement、systemd 节点部署或存量连接全断。

用户已批准高级 patch 不直接改变受管用户与认证/稳定身份，参考源码优先、普通技术选择自主处理。旧 Bundle/A-B 状态迁移已获批准并交付；整个数据库、物理文件和失败恢复删除未授权。中心单配置 Push、两层额度和离线补账规则继续以 PRODUCT 为准。当前没有新增产品选择待用户回答，Zcode 未启用。

## 工作区与证据保全

本任务未 reset/clean/checkout/merge/rebase 共享工作区，未切换共享 main，也未覆盖原 Git index。仅同步本 Supervisor 七份权属文档，用独立 index 构造同一 PR 的文档集成提交。

本次 `/home/capi/.codex/task-artifacts/xui-supervisor-recovery-20260913-01a09a65` 保存 baseline.json、共享权属原文档压缩包、前任已提交文档压缩包及待提交/验证材料。前任 c002 原分支/HEAD 和工作区原样保留；只更新远端原 PR 分支，故 c002 的旧本地分支位置不能当远端最新。

PM 0bd4 与 Worker e0fe 在 intake 已无目录/注册，来源未核实；不声称本任务回收。其他历史 worktree 和既有备份不清理。任务界面的 read/wait 在恢复期间出现旧摘要，实际 PM rollout 已执行；以明确最终回报、GitHub 持久证据和实际文件核对补足，不伪造 Active/完成。
