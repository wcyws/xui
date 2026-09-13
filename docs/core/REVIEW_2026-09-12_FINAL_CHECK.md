# 2026-09-12 独立最终文档复核

本次核对当前文档与Git HEAD中的原产品spec有效行为，仅修改明确授权的PM00技术说明和三份旧core技术报告，删除一份失效启动报告；没有修改产品代码或运行产品测试。并发修订中的文件以本报告描述的检查点为准，不将待裁决的用户B跨周期归属和SSH首次信任本身列为缺陷。

## 已解决

- 当前archive维护规则已改为直接删除失效/过时/错误/冗余内容；用户原文、有效接口和必要验证证据保留。与DELIVERY/README及Role职责一致，没有继续强制无损堆旧状态的冲突。
- PM00 `concrete-http-server-631.md`删除“尚无端口、config、SecretCodec来源与SPA”的旧command阻塞；`c00-f01-controller-config-644.md`删除空标题与旧OPEN/未merge状态；`c00-f05-https-coordinator-650.md`删除旧OPEN/待merge交接；`c00-f05-startup-preflight-648.md`改为现行consumer合同。保留具体API、行为及commit/PR证据，不再由它们分派旧任务。
- 删除`REVIEW_2026-08-11_C00_F04_F05_STARTUP_SEAM.md`：其“必须先有polling、polling失败阻断HTTP”已被PRODUCT与PM00 #640覆盖，独立保留会继续造成相反指令。
- `REVIEW_2026-08-11_C22_F01_DEPENDENCY_SEAMS.md`只保留provider ownership、真实快照/error/raw JSON语义，并明确polling不是listener启动前置；删旧NodeRepo首任务、C00-F05 blocker、541/647计数和阶段派发。
- `REVIEW_2026-08-13_C05_F02_POST_C01_F07.md`保留Close/cache/context及trust问题本身，删除旧固定基线、648计数、下一PM与Worker指派。
- `REVIEW_2026-08-16_N02_F01_LISTEN_UNIX_SOCKET.md`保留默认路径、lock、stale socket、Close与错误合同，删旧PM kickoff、“实现未开始”、immutable source ownership和旧计数。

## 原产品spec有效能力对照

原文来自`git show HEAD:docs/source/planning_v2.0/XPanel_PRODUCT_FUNCTIONAL_SPEC_v2.0.md`。新PRODUCT/CONFIG_FIELDS/FUNCTION_CONTRACTS已承接协议和高级字段、单入站唯一默认出口、模板深复制/全局身份引用、复制节点时清理运行状态、Relay先落地后入口、CF DNS/证书timer、静态导出、任务日志/下载、系统与恢复能力。不要求恢复双Slot、入站独立额度、每节点独立B或旧治理。

确定发现的遗漏是原C21模块“业务证书私钥在节点生成”；主任务已接收并补入PRODUCT/PM12及相关函数职责，区别于Controller HTTPS的显式PEM来源和REALITY密钥中心生成。除此以外，本次按用户流程及重点字段核对未发现另一项确定的重要产品能力遗漏；这不是对所有历史实现细节逐字无损迁移的声明。

## 当前目录需收口的确定问题

1. N06-F03的`Result / debug`仍写“独立额度”，与PRODUCT取消入站第三层独立额度冲突。修CSV对应说明并重新生成函数合同；只保留节点限制继承和入站启停语义。
2. 主任务已清理其余旧Stage报告的未来派发、候选、gates、Ready与PM kickoff，删除被新CredentialView合同覆盖的四份报告和过时Codex研究。本复核再读N02-F01与C05-F02 POST，发现批处理曾覆盖局部修改并删掉Close行为，现已恢复有效Close/cache边界并重新删除旧计数、固定基线和source维护指令；socket lock/stale/Close/error各具体子节仍完整。
3. N08-F02旧报告已用`sudo -n cat`全文读取，确认包含旧Slot A/B/schema字段、全仓高次数测试Gate、旧node.id producer与Session额度阻塞。有效MetaReader/node.id/exact match/cause说明已有PM08现行Worker文档承接，已交主任务整删旧报告并清引用；不需要改文件权限。

额外调用抽核指出N06-F01调用ApplyEnforcementPlan，而N08-F06/N09-F06又分别调用F01和F05；需由目录维护者明确评价和执行各一次的分工。N04-F04只列systemctl restart和runtime status，须与调用方重施加限制的职责吻合。两项为待核对的接口说明风险，不凭静态调用边直接认定运行时必然重复或循环。

## 验证边界

本次执行定向文本/引用/合同核对及修改文件的`git diff --check`；未fresh核验远端PR状态，保留的SHA/PR只是证据定位，不称为当前OPEN/MERGED事实。以上确定问题交由主任务同轮收口后，本报告不再用于启动历史任务。

## 主任务最终收口核对

N08-F02失效旧报告已删除；有效节点身份匹配/cause合同仍在PM08任务。证书Node本地私钥生成已补PRODUCT、PM12、CSV与完整合同。N06-F03及独立入站额度/reset四项旧目录已清理，评估/执行重复边已修。最终530函数、1562点、783边及18PM索引通过主任务独立核对。
