# C23-F09 — 完整匹配策略与 Bundle/Node 存取消费

指派 #1494；PM10 在本任务内冻结精确签名、wire及最终文件allowlist后启动唯一Worker。尚未实现或验收。

Owner/唯一 integrating PM：PM10。Function：C23-F09 下一完整匹配策略子片；tracking #715，主线 #1403。依据已验收 Reviewer https://github.com/wcyws/xui/issues/1403#issuecomment-5854789156 。source base fd840ff4fed10c02c6192fd9d729d5ac74633378。

## 目标与输入输出

用真实 GetNodeQuota、ClientEligibilityService、caller 同次已持久 NodeRevision.Frozen.Compiled，生成严格完整策略并接入既有 PM07 Bundle 薄装配→Node codec/store，证明中心真实 A/B 信息能随同次配置到节点持久保存。PM10 冻结精确函数签名后再派唯一 Worker。

保留原 mode/三组 final maps 的顺序和值；增加原 A QuotaBytes、每个 Client 的 Eligible/Reason/可空 ExpiresAt、同次 inbound 的 InboundID/Protocol/ClientIDs。每个不同 ClientID 用同一 now 调真实资格 reader 一次，不从最新绑定/展示身份或 Core JSON 反推，不重编译。缺 A/B、reader 错误或非法映射零文档/nil Bundle并保cause；拒绝用户仍保留成员映射。A 0只透传，其执行语义归后继N06；B 0沿已有判定。无policyID、B用量副本、第二truth、额外事务/回滚或隐式默认。

现存v5四字段旧行保持采集读取；完整限制路径必须识别字段不全而失败，不能填全部允许或0额度。保留既有BuildCollectionPolicy、旧采集业务/兼容路径；如确需删除，先交作用/原因/影响，由Supervisor按用户规则处理。实现选择由PM实际Reference与现有调用者自主择优。

## 允许路径

PM10：internal/controller/traffic 本片F09实现与定向测试（已有资格服务/账本/绑定实现不改）；internal/contracts/trafficpolicy 的完整/采集类型与严格codec及定向测试；internal/node/state/trafficpolicy/repository.go及定向测试；仅确需时 internal/node/traffic/collect_once.go 的直接类型适配。

Supervisor明确授予PM10本片跨owner集成权限：internal/controller/deployment/collection_bundle.go及collection_bundle_test.go、collection_bundle_integration_test.go（PM07薄装配）；internal/node/deploy/apply_policy_test.go仅必要直接fixture/消费证明，PM08生产apply_policy.go不默认修改。永久owner不变；不新建第二PM/产品PR。精确最终文件allowlist由PM在派Worker前冻结。

领域文档：PM10 README、本片新task及原collection相关task的current接口说明；PM07 README和c19-f01-collection-bundle.md的当前接口/后继说明（保留原固定验收）；PM08 README及n08-f04-apply-policy-document.md的准确codec/storage边界。PM10负责这些精确跨owner修改并在#7/#41公开版本交接，不唤醒历史Role。

授权catalog集成：FUNCTION_CONTRACTS.md与active_function_ownership.csv中C23-F09/C23-F12/C19-F01/N03-F23/N03-F24/N08-F04的六语义字段；F09真实资格调用可把F09→C09-F08改为F09→F12，同步F09 calls、C09-F08/F12 callers与active_call_edges.csv唯一对应边。不改534 IDs/name/owner/points、其他边或API_COMMANDS。其他问题给owner，不扩大。

禁止migration/新表/Bundle schema/Agent/composition/SSH/HTTP/Core/enforcement/其他业务路径。无获准的片内未完成债。

## 最小真实证据与完成边界

真实生产迁移 Controller/Node SQLite：显式A/B policy、跨节点贡献、持久Draft/Client/Binding→一次CompileFrozen/CreateRevision→真实A/B读侧→F09→PM07 Bundle→wire/Inspect/Extract→ApplyPolicyDocument→同一Node singleton重开读取。证明双入站同Client、另有拒绝Client、原序maps/成员/协议/纳秒expiry/额度、同一revision/Core；失败零产物/保cause、Node写失败旧policy/counters不变、v5旧行仍采集但不假称完整限制。针对变更最小验证，不重跑全仓/覆盖率专项。

PM独立固定head验收、领域current/catalog/下游交接、唯一PR合并/Issue关闭、Worker自然final/accepted/归档精确回收由PM负责。Supervisor仅高层核对与PM lifecycle。仅策略持久接收，不计完整F09两点，不宣称synced/enforced/applied、完整Prepare/Push/Apply/F12/Agent周期。Zcode：主线shared contract/provider不可投，正常核相关Reserve并短回执。
