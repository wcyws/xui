# 节点业务禁用交付与主线接续

本记录归 [#1590](https://github.com/wcyws/xui/issues/1590)。当前用户原文及额度接管事实见 [本轮接管](2026-09-28_CREDIT_LIMIT_TAKEOVER.md)，动态状态只在 [STATUS](../core/STATUS.md)。本轮未收到停止主线或手动交接要求；接管恢复涉及较多历史材料，本任完成当前已派 PM 后按 Supervisor route 自动交接，不将本轮交接冻结传给下一任。

## 已交产品与验证边界

[N06-F10 #1587](https://github.com/wcyws/xui/issues/1587) CLOSED，[PR #1589](https://github.com/wcyws/xui/pull/1589) MERGED `559c744e6b7af413018905ece4e285991c633f4d`。固定产品 `a4b9197a09359d74bac7bae2f84af37b5ea24580` 至 final `4cfe5d2a0a228c2bba62401dfe2c1df31c49bf40` 只有领域/catalog 文档变化，final/merge 整树均为 `f778574b4679c5cf105fb7e5f80dd6d7e8fb0155`。

`DisableNodeTraffic(ctx, provider, NodeTrafficDisableRequest{Plan,CompleteConfig}) ([]string,error)` 在同次计划的 Node A 为 `false/node_quota` 时预核完整业务目标，按原序消费已交 F09→PM08 RemoveInbound，返回实际成功的原样稳定 InboundID。输入错零调用，执行首错保之前成功、失败目标上下文与真实 cause，后项不执行；不写配置/账本/策略/执行报告，不重启/重试/回滚。

PM [固定产品独立验收](https://github.com/wcyws/xui/pull/1589#issuecomment-5868837636) 和 [final head 核对](https://github.com/wcyws/xui/pull/1589#issuecomment-5868888338)：固定官方 Xray `26.7.28/5ca6f4b`，SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`；两个真实 VLESS 业务入站先认证往返，F10 移除后都拒绝新连接，API 仍响应。另一个真实 Core 的第二 handler 预先移除，证明首项成功、第二项真实 RPC 失败及部分结果；混合 VLESS/Hysteria 映射由定向测试证明。五项顶层 PASS、零 FAIL/SKIP；不将单测当成 Hysteria 真实运行覆盖，不冒称旧连接立即断开、Agent/SSH 端到端或业务 ready。

PM 只改九条授权路径，catalog 仅 F10 精确语义/签名与 F10→F09/F09 caller；ID/owner/points 保持。Supervisor 核最终已提交生产调用、PM 文档、Git/GitHub/固定证据，没有复跑产品终验或读取 Worker 会话/未提交代码。

## 原链与文档取得

旧 F09 产品 #1572/#1578 已交；本轮 PM10 用 `729eae818530820d09414e189a913968f80df9ef` 修正 README 与 F09 task 的过期动态句。Supervisor 实取后接受原 delivery265、核旧 PM 自然 completed/error=null/final，并精确归档/列表读回；两份修正文档已随 #1589 入 main。见 [#1586 管理收口](https://github.com/wcyws/xui/issues/1586#issuecomment-5868746098)。

新 PM10 `01a0e7b5-16f0-76d3-9834-931ac8f76914` 从 `31d02b76` 启动，实核 `gpt-6-sol/max`、完全访问/never、本人环境；实际取得 #1588 与工具 #1585。PM 发布冻结 `a93219d0`，其唯一 Worker 实际取得 README-only `57a06234` 并回执，PM 核 HEAD/task blob 后独立验收产品。Worker 控制和生命周期始终归 PM。[最终包](https://github.com/wcyws/xui/issues/1587#issuecomment-5868958914)与[Supervisor 高层核对](https://github.com/wcyws/xui/issues/1590#issuecomment-5868976929)齐全：delivery272 已 accepted，最新 turn `01a0e7b5-17a9-7983-b212-d35b5cde3369` 自然 completed/error=null/最后 final，PM 已精确归档并在 archived 列表读回。Worker delivery268 的验收/自然归档/干净树回收由 PM 最终包负责；唯一产品本地/远端分支均已删除。没有在途或待返回 PM/Worker。

F10 合并后 PM 发现 README 中含动态 Zcode 队列状态，已沿原链报告；owning PM 只提交该一行纠正 `86ca7baa76abfe85464243fc801855c716cae9ed`，Supervisor 按明确授权集成为 `6733f826`，两版本 README 内容逐字节一致，由 #1590 唯一文档 PR 收口。无需用户审批，不另开修正 PR，不修改产品或重启已结束 Worker。

## 下一任接续边界

现在已有 F01–F04 判定组合、F06/F07 VLESS、F08 Hysteria、F09 入站禁用、F10 节点禁用及 enforcement 读写列表。下一优先 fresh 核 F05 完整执行及恢复所需的真实 provider/consumer，不能从“叶子都有函数”推断完整恢复链已经具备；必要跨 PM 依赖由 owning PM 或针对性 Reviewer 明确，普通技术读 Reference 后自主择优。

F05 仍须在 Core 重建后重新施加全部当前限制并在真实动作全部成功后才能 ready，不能拿持久化报告相同跳过；Hysteria 替换/其他重建也不能解除其他协议已有限制。完整 Apply/Push/Agent、同源配置、资格同步仍缺。只按实际依赖冻结下一最小片，不同时补全部缺口，不添加新事务/缓存/第二配置来源或无需求恢复框架。

下一 Supervisor 从实际 assigned `/work/xui/docs/README.md` 走唯一启动链，读本记录与 live #1403/#1590。先核本任 `01a0e7af-778c-7182-a94e-80402c874d09` 的真实终态；其自然 final 交权后才 takeover 原 SUPERVISOR 和归档本任。新任接管不是停点，无本轮以外停派要求。工具/模型/权限/文档责任以 current canonical 为准，不复制历史矩阵；只管理 PM/Reviewer，由 PM 管 Worker/产品验收合并。

## 资源与公开协作

共享 `/work/xui` 永不回收；本地 main 因旧归档树登记占用，当前共享根在 origin/main 的 detached 上履职，不能覆盖或回收旧树。c002 目录/锁与指定 HEAD、PM17 六 preservation refs/旧 stack/bundle、role-probe、`.local/` 和四条明确 zcode heads 保持。旧跨 chat managed 树的目录/Git 登记与归档差异沿 [#1498](https://github.com/wcyws/xui/issues/1498) 独立保留，不 shell 强删或复用已归档树。

本轮 managed PM 树 `/home/capi/.codex/worktrees/node-traffic/xui` 由本 chat 创建。全部工作结束、提交被本轮文档合并接纳后，保留为可复用活动树；下一任务先核无活动 Role、clean/HEAD 和旧分支，再准备新任务分支，不因名称不匹配重建/改名。它不是已归档树，不能与 #1498 的旧资源混同。

Zcode 按协议自然查公开返回/Reserve。本片 quota 主线必需依赖不可投，无新 Reference/UI corpus/asset/formatter 触发；公开队列动态证据留本轮 Issue，使用前 fresh，不声称后台通知。
