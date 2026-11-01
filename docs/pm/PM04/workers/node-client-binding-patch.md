# 单节点既有 Client Binding 独立局部编辑 #2218

## 本任与职责

唯一 integrating PM04-2218，直属稳定 SUPERVISOR；原授权 [#1403](https://github.com/wcyws/xui/issues/1403)，本能力 [#2218](https://github.com/wcyws/xui/issues/2218)。本文件为唯一任务入口，目前处于本人启动实读与合同冻结准备阶段，尚未派 Worker，也未声称产品通过。

PM thread `01a19612-bd2b-7ce2-b120-c77ae98e1dfe`，capi 自有环境，实际 `gpt-6.1-sol/max`、never/full，独立持久非 fork、非空首 turn 和未归档 cwd 列表已核。assigned `/work/xui/.worktrees/pm04-binding-patch-2218`，唯一 branch `codex/pm04-binding-patch-2218`，原 base `ded05b8bd31de0202ea711bd26f6b36bcef10ac8`。上级 supplied thread `01a19608-212d-71d0-9f48-cf2621818095`；消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`。Worker 只由本 PM 创建和管理，目前未创建。原创建与身份核验入口为本树 `.local/binding-patch/startup.json`，上级原指派为 `/work/xui/.local/supervisor-binding-partial-20261101/pm-assignment.md`。

### PM 本任工作区间

```json
{
  "scope": "作为唯一 integrating PM04 交付单节点既有 Client Binding 的独立局部编辑完整能力：本人完成唯一startup、全部适用spec/provider/current/Reference与派前独立输入判断，冻结C01-F17/C09-F05/C02-F31及正常Clients消费的完整输入输出/精确路径/最小正常证明，创建并只管理唯一正式Worker，集成实现与可运行材料，亲自验证正常页面保存、同DB-key新Controller/browser回读、原完整Compile和显式Push真实Core消费，完成必要文档、唯一产品PR、SUP安排的独立Review后有据修正/合并及Worker与资源收口。最高优先级理解后直接复用；不是helper，不用临时子agent。",
  "end_condition": "本唯一能力已形成完整交付：实现接线与正常用户链经本人独立输入亲验、必要spec/current/catalog/API/Reference同产品PR、正式独立审查问题已处理、PM正常合并同步并完成Worker验收和资源交清，再delivered给SUP；或首次真正重要依赖/上下文不可靠需按DELIVERY有据交回。冻结与首集成、PR-ready是原目标checkpoint，不自动停工/拆任；不选择第二能力，未完成目标不提前accepted。",
  "review_triggers": "完整spec/provider/Reference反证，Binding与全局B/身份/Draft或真实运行含义冲突，需业务删除、跨owner未交清资源或本范围外产品变化；验证入口/材料或返修明显增长、上下文不可靠、实际配置/cwd/单写者异常按DELIVERY三依据及时反思。用户授权的普通测试准备由owner自主，不因未列举、旧次数或checkpoint回执制造审批；原全部保全/历史暂停/已accepted角色不动，Git写禁维护/fetch禁prune。"
}
```

本人确认三字段与原完整能力匹配；首冻结、首完整集成、PR-ready 是检查点，继续本区间。到界、扩段、材料明显增长或上下文承压时，按 [DELIVERY](../../../core/DELIVERY.md#role-的防漂移与交接) 三依据复议；不是无限续任。

本次恢复自查：原区间、唯一目标和权限未变，续到首冻结与唯一 Worker 正式派遣，再在该接续点复议。连续性收益是把刚实读的同库 Get/Upsert/decoder、presence HTTP 与现页面旧引用阻断合成同一个完整合同，并由本人派前独立输入约束正常证明；现在交接会拆断这次读写原子性与 UI 提交边界判断。可靠依据是实际本人/cwd/config、原任务和完整六字段 provider 已核，未混用旧五字段/全局认证，尚无实现、Worker 或产品通过，现场 owner 与真实证明入口仍明确未核。若固定/fresh Reference 反证、现场 owner 冲突、证明材料超出三个授权文件或出现上下文不可靠，立即停止受影响动作沿原链交回；本理由不授权下一能力或无限续任。

## 当前已读与缺项

四份原指派材料、assigned docs/README → 完整 USER_REQUIREMENTS → 完整 DELIVERY → PM_INDEX → PM04 README 已本人实读。WORKFLOW 对应连接、分配/创建、通信/回执/事项处理、收口及 GITHUB 已读；本页落盘后本人完整回读。PRODUCT/ARCH 适用正文、Function CSV/MD/API、实际 provider/direct consumer、固定/fresh Reference 正在补齐，完整覆盖和版本以 `.local/binding-patch/startup.json` 更新为准，不以 SUP 收据替代。

尚未冻结普通 DTO/UI/errors、最小正常材料和派前独立输入；现场 current owner 待核。所有产品、真实正常链与 Worker 状态均未验证。

## 已确定的能力边界

只对已有 `(node_id,client_id)` 的 `inbound_ids/enabled` 作 presence PATCH，至少一项、遗漏保留、false/[]有效、null及身份/traffic字段拒绝、缺行不创建。旧数组原值/顺序/重复及 CreatedAt 保持；同一 caller 短事务读当前行、合并显式字段，再调用原 UpsertBindingTx。完整 assign/指定 Node 解绑保留。保存不触发额外 SSH/F12/Task/Compile/Push，原正常后台资格同步与保存分列，独立身份/B/A/Draft/version/applied/history保留。

最终结果必须包括正常嵌入 SPA 局部 Save → 同 DB/key 新 Controller/browser 完整回读 → 原完整 Compile → 显式 Push 的真实 Task/applied/固定官方 Core 新连接资格与另一身份/Node 保持。本人派前不同输入并亲审亲跑，Worker 同一个结果交最小实现、接线及可运行材料，不使用 helper/临时子agent或旧私料。不复制旧 VLESS/HY2/FinalMask/全历史矩阵。

## 权限与保全

精确 40 文件候选范围只取原 pm-assignment；冻结时本页点名 Worker 子集。PM 单写领域/current/catalog，产品同一 PR；无新依赖/schema/生产 Node/Compiler/traffic写权。#2217 拥有 DELIVERY/WORKFLOW/USER_REQUIREMENTS 等框架文档；通知新版本后实际取得/读/集成再依赖。业务删除须沿上级确认。

全部旧新树/ref/bundle/DB-key/input-expected/seal/setup/oracle/SSHkeys/成功失败根原址原 owner 保留；不借旧私有输入/key，不唤醒 accepted Role。新输入/key/root 由 PM 与 Worker 各自明确准备。已供两 VM 必要测试按当前用户授权自主，先核现场单写者；临时 source `154.36.144.141` 截止 `2026-11-01T16:00:00Z`，到点不新 source/run，不延长、无 timer 或到期删除。原迁移 7/13 测试债留原 owner。

所有 Git 写命令带 `git -c gc.auto=0 -c maintenance.auto=false`；fetch 再带 `-c fetch.prune=false -c remote.origin.prune=false fetch --no-prune`，不改 shared config/gc.log/Reference checkout。
