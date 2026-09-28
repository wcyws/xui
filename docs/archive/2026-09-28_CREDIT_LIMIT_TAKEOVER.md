# 额度中断接管与节点禁用接续

本记录归 [#1586](https://github.com/wcyws/xui/issues/1586)，当前安排只见 [STATUS](../core/STATUS.md)。

## 用户原文

> 你是新的supervisor, 先读文档搞清楚职责, 当前要做什么, 然后接手上一个supervisor因为额度不足而停止的任务, 你可以未归档的对话中看到它

## 接手事实

本任 `01a0e7af-778c-7182-a94e-80402c874d09` 已按唯一入口读取 USER_REQUIREMENTS、DELIVERY、Supervisor route、提醒和指定 STATUS，以及本次通信/发布适用的 canonical。实际 assigned `/work/xui`，Astra/high、完全访问/never，当前用户自有环境；fetch 后 HEAD/origin/main 均为 `a4fa287de8733f3a7babbd37837d1429a9fcc040`，tracked clean，仅原有 `.local/`。本地 main 仍被旧归档树占用，沿干净 detached 起点创建唯一文档分支，不移动或删除该旧树。

前任 `01a0e726-b830-7b93-bae4-96473a1ce353` 最新 turn `01a0e76a-713a-77d0-9a28-80fa2d2d7aca` 为 failed/HTTP 402，错误明确可用额度不足；此前原工作 turn 同样 failed。其最后实际指令 `sup-inbound-20260928-unfreeze` 已核 PM10 取得 provider/工具/协调文档并解除冻结。没有尚待解释的产品停令。本任按用户新接手授权于 11:05 UTC takeover 原 SUPERVISOR，原 PM/消息/指令链保持；前任保留可见，不记自然完成或重新派遣前任。

桌面默认列表只显示当前 provider 的会话；同一 App Server 显式 `modelProviders: []` 后确认上述前任及原 PM10 均未归档。这是读取过滤差异，不是失联或任务不存在。没有更换 HOME、认证、配置或重启 daemon。

## F09 已交与剩余收口

[#1572](https://github.com/wcyws/xui/issues/1572) CLOSED，[#1578](https://github.com/wcyws/xui/pull/1578) MERGED `7e47ddccf83a30a18b6fb446d9c54f678aaf45d3`。固定产品 `b914380927024f9d6f6cac804598ed95fcfdc8b6` 至 final `9d2b1351a7b7a594a2b1431142ecde4c74e48854` 只有领域/catalog 文档变化，final/merge 整树均 `6c0b152f8fa78427bf95c93a0528e324d51062c3`。

真实 `quota.DisableInbound` 按同次完整 Plan/JSON 解析稳定 ID 对应的唯一业务 tag/protocol，然后消费 PM08 RemoveInbound 一次。PM 固定 head 独立 pinned Xray 证明目标禁用、control/API 保持，quota 定向验证通过；[最终包](https://github.com/wcyws/xui/issues/1572#issuecomment-5867293098)、[#715 交接](https://github.com/wcyws/xui/issues/715#issuecomment-5867312736)与[#1403 交接](https://github.com/wcyws/xui/issues/1403#issuecomment-5867313218)一致。Supervisor 只核已提交代码/合同/证据和高层生命周期，没有复跑产品终验或查看 Worker 会话。

PM10 最新 turn `01a0e729-a089-70c1-9b5e-614e4c1ed6d8` 自然 completed/error=null/final，当前 delivery265 补全 Zcode 说明并覆盖264。Worker 验收/自然归档/树回收由 PM 最终包负责。领域 README/task 的待创建、待合并、待收口旧句已由新 PM10 用纯文档 `729eae81` 原位修正，随 #1589 合并 `559c744e`；Supervisor 已实际取得。原 delivery265 已管理 accepted，原 PM 已精确归档并在 archived 列表读回，见 [管理收口](https://github.com/wcyws/xui/issues/1586#issuecomment-5868746098)。没有重开原实现或唤醒旧 Worker。

## 本轮后继交付

[PM10 N06-F10 #1587](https://github.com/wcyws/xui/issues/1587) 已通过 [#1589](https://github.com/wcyws/xui/pull/1589) 合并 `559c744e`，复用 F09/provider 完成节点额度耗尽时禁用全部业务入站；真实固定 Xray 多目标/API 与部分失败证据通过。完整固定验收、文档版本及本轮继续安排见 [交付接续记录](2026-09-28_NODE_TRAFFIC_HANDOFF.md)。F05、Core 重建后完整限制重施加、Apply/Push/Agent 和资格同步仍未完成，不把叶子能力称为端到端 ready。

## 保全与公开状态

派遣前 fresh 远端 40 heads/35 open PR；无 PR 的四条 zcode 分支均为已有保全对象，无未解释孤儿。四公开标签的 Issue/PR 均空，F09 最终包具体说明相关 Reserve 无触发；F10 属主线必需 quota 执行不可投，后续由 PM 按本片实际变化自然复核，不专门找活。

共享根、`.local/`、c002/锁、PM17 六 preservation refs/旧 stack/bundle、role-probe 与明确 zcode heads 保留。旧 managed 树归档后仍有目录/登记的差异沿 [#1498](https://github.com/wcyws/xui/issues/1498) 独立保留；本 chat `list_artifacts` 起始为空，不用路径猜跨 chat artifact，不 shell 强删或复用归档树。
