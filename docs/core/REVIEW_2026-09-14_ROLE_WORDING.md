# 2026-09-14 职责措辞修订证据

已交付[PR #1293](https://github.com/wcyws/xui/pull/1293)，修订根因是交接模板复制具体目录/停止状态，以及绝对措辞混淆不同Role任务。曾经的执行误判不能归因于所有文档都没有规则。

## 已完成修订

- 明确实际assigned cwd不等于必须隔离worktree，Supervisor按实际目录履职。
- 区分Supervisor自身文档PR与PM产品PR的合并责任。
- 停止要求注明适用任务，后续用户新授权不继承已结束轮次的禁令。
- 按最新turn与最终证据区分自然完成、排队、未加载和异常；idle/timeout不单独证明故障。
- 普通文档冲突按已有裁决由owner解决，仅关键业务/范围/未授权业务删除询问用户。
- 修正分支/角色示例及已交付能力仍写待接入的内容。
- 将用户授权的Luna不可用时Terra max写入唯一模型矩阵。
- PM17原位纠正tree误称commit、SHA抄写和测试范围误述；[公开补证](https://github.com/wcyws/xui/issues/1253#issuecomment-5660603270)区分三项注入依赖测试与PM00真实SQLite集成。

## 验证范围

原Reviewer全文检查fixed `0564eb9309d4352426fb1ee216301f4b5131c430`的14份全局修改文档，发现的入口合并措辞和文档PR关联问题均在原PR修正。最终共23份文档；后来增加的owner补丁、最新状态和用户原文由对应PM及继任Supervisor检查，不扩大原Reviewer范围。文件链接、diff及产品树不变检查通过，未做全仓产品审查。

当前读取、目录同步、Role和文档责任只认[入口](../README.md)、[DELIVERY](DELIVERY.md)和[GITHUB](GITHUB.md)。本报告只保存实际发现与验证范围，已结束的任务指令/工作树冻结和交接模板不在此保留。
