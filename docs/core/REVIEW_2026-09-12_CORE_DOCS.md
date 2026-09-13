# current core 文档全文复核与修订（2026-09-12）

本次是父任务的文档辅助审查，未创建正式 Role、未改业务代码、未运行产品测试、未操作 GitHub。用户后续要求直接删除无效过时内容；有效字段/职责迁入current，旧source与失效报告已删除。后续用户明确要求本轮把文档改到位，授权范围内已修 PRODUCT、ARCHITECTURE、REFERENCES、READINESS；状态、Role、PM/catalog 与索引由同轮其他范围汇总，不以本报告代替它们的检查。

## 实际阅读范围

以下“全文”指逐段阅读正文，并补读输出截断处；行数是本次读入版本，不冒称后续并发修改版本也已逐字复读。

| 文件 | 全文读入范围 | 本次写后行数 |
|---|---:|---:|
| `docs/README.md` | 1–102 | 由父任务维护 |
| `docs/user/USER_REQUIREMENTS.md` | 1–117 | 由父任务维护 |
| `docs/user/USER_DIALOGUE.md` | 1–39 | 由父任务维护 |
| `docs/archive/README.md` | 1–135 | 由父任务维护 |
| `docs/core/PRODUCT.md` | 1–132 | 153 |
| `docs/core/ARCHITECTURE.md` | 1–167 | 171 |
| `docs/core/REFERENCES.md` | 1–121 | 121 |
| `docs/core/STATUS.md` | 1–150 | 由父任务维护 |
| `docs/core/READINESS.md` | 1–418 | 418 |
| `docs/core/REVIEW_PROGRESS.md` | 1–84 | 由父任务维护 |
| `docs/core/REVIEW_2026-09-12_OVERALL.md` | 1–87 | 由父任务维护 |
| `docs/core/REVIEW_2026-09-12_PRODUCT_FLOW.md` | 1–108 | 历史阶段证据 |
| `docs/core/REVIEW_2026-09-12_SYSTEMATIC_DOCS.md` | 1–145 | 历史阶段证据 |

另读同日中心配置/全局流量原始表达与确认全文；三个函数专项只读取方法、范围和本任务相关发现，不重新读取三个逐 ID 附录或所有函数合同。对启动代码只做定向字段/调用核验：`cmd/xpanel-controller/main.go` 的 codec/TLS/SPA providers，`internal/controller/app/config.go` 的既有输入字段，`internal/controller/app/spa/handler.go:20` 的 embed。没有宣称所有实现/测试全文已读。

`DELIVERY.md`、`GITHUB.md`、Role routes 由另一辅助范围审查，本报告不冒认。`ZCODE_COLLABORATION.md` 已通过入口明确为仅启用时读取的条件协议，本轮未启用，不展开执行，也不将其列入全文覆盖。READINESS 是 archive 索引指定的历史沙盘，阅读全文用于检查其返回链；不执行其中旧流程。

## 已修问题与精确落点

| 问题（读取时位置） | 最小修订及写后位置 | 状态 |
|---|---|---|
| PRODUCT:40–42,119,122,126 只改新前提，主链仍写“待审查收敛” | PRODUCT:49–66 定义中心保存/Push、配置身份、测试/应用/真实失败结果、独立策略；PM07/PM08 的状态责任见 ARCHITECTURE:107–113 | 已修canonical，PM/catalog已同轮同步 |
| ARCHITECTURE:31–42 把已冻结启动配置、密钥、SPA、HTTPS 继续写待决 | ARCHITECTURE:31–40 引用 PRODUCT 已冻结的 config/key/PEM 与既有 embed provider；保留 Controller/Node 证书边界 | 已修，不需用户再次选择 |
| ARCHITECTURE:23,80,109,162 与 REFERENCES:67 仍规定 Slot，Bundle 还要求 Xray JSON 跨模块字段 | ARCHITECTURE:23,78,94,107,166 改当前运行配置与 Core 类型/配置；REFERENCES:67 改单配置 Apply | 已修；未删除既有代码 |
| 中心 B 与节点 A 只有方向，观察/记账/执行 owner 不清 | PRODUCT:59–66 与 ARCHITECTURE:111–113 明确 PM10 双端状态、PM09 搬运观察、PM04 身份、PM01 命令与 PM08 执行；累计贡献去重，资格回传，重启重施加 | 已修语义；未虚构 wire schema |
| PRODUCT:130 广称“系统性审查已完成”且未集中列出既有未决 | PRODUCT:149–153 区分已读产品/函数与全局文档/运行验收；明确离线方案已决，集中登记跨周期归属与 SSH 信任未决 | 已修措辞与导航 |
| READINESS:3 将另一历史报告当“当前 readiness” | 按用户最新要求删除无效旧沙盘，当前返回PRODUCT/STATUS | 已删除 |
| ARCHITECTURE 原末行直接要求“删除无意义代码”漏掉用户删除确认 | ARCHITECTURE:171 改“识别无意义代码并按用户删除确认规则处理” | 已修 |

已下发用户限制与节点 A 在离线期间继续执行，恢复补账与同步且可能超额，是已确认合同，不再当作用户待回答。未给单次 Push 增加永久第二配置、队列、全局实时硬限制或复杂重试机制。

## 移交父任务的普通修订

- STATUS 读入版本:25 虽已说明下面是历史，:27–59 仍用“当前工作锁/当前 blocker”承载 2026-08-24 的冻结和等待 PM10；与 :148–150 自身维护规则冲突。最终处理已直接删除旧锁、旧待返回和旧调度指示，current 只留本次文档工作状态，并同步 archive 唯一索引。不能据此判断 PM10 今天仍活动。
- STATUS:6–7、PRODUCT 旧:130、ARCHITECTURE 旧:3 的完成措辞需与本轮各 Role/PM/current 阅读总账一致。READINESS 不能作为“本轮已看过所有 Role”的证据。
- 本报告新增须由父任务加入 archive 的报告主题索引与 REVIEW_PROGRESS。本子任务不越权改其文件。

## 待决与普通实现细节的区别

1. B 重置时离线节点的边界前后消费归属，会改变实际可用余额。旧自治报告建议“迟报归旧周期”，但它同时承认离线节点获知新周期的时点未冻结；不能把建议升级为已经决定的算法。PRODUCT 已集中登记，PM10 应先给出最短可实现方案及影响。
2. SSH 首次显式 fingerprint 确认还是 TOFU、key/endpoint 变化后重新接受，PM02 读入版本:230–232 和 PM03 既有合同明确待用户裁决。本次只登记，不借“普通信任流程”暗中选边。
3. 各主链使用同一配置标识、成功只依据节点实际结果、累计快照不重复计费、最近限制不能因重启复活，均是实现当前明确目标所必需的普通合同，不需反复申请用户许可。具体 Go 字段或 JSON 名称本次不臆造。
4. 现有计量模式、已建立连接如何停止的 Core 能力仍按既有合同与后续真实验证处理，不承诺节点数字等于服务商账单，或 RemoveUser 能瞬间断开所有连接。

## 对此前覆盖声明的判断

产品流程报告明确列产品 spec 2128 行全文，以及 current PRODUCT/ARCHITECTURE；三个函数专项列出 174/183/184 个合同范围，足以提供逐 ID 可追溯检查的记录。本次未重新执行其全部语义审查，因此不独立担保每条阅读质量。

总报告已明确排除所有历史、所有代码/测试全读，这一限制是诚实的。问题在于“产品与函数文档审查完”被简短答复扩大成“全局审核完成”，而角色/交付/GitHub 只记“用于边界核对”，没有全 current 文件覆盖清单；且第一轮已识别的启动漂移没有修复。用户本轮纠正有依据。现在需要本轮各独立范围的全文记录和实际修改闭环，不能只再数一次 541 个 ID。

验证：四份修改文档 `git diff --check` 通过；未运行产品行为测试，不能报告产品验收通过。
