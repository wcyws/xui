# Function、PM 与调用导航

本目录是当前函数/ownership导航，产品语义仍服从 [PRODUCT](../core/PRODUCT.md)，Role职责与模型只认
[DELIVERY](../core/DELIVERY.md)。先从[文档入口](../README.md)进入自己的Role路由，再按Function ID或PM查询，
不默认通读全部函数或旧source。

| 文件 | 用途 | 维护责任 |
|---|---|---|
| `active_function_ownership.csv` | 每个Function的ID、签名、输入/输出、调用、错误/日志、最小证明与owned paths | 获明确允许路径的integrating PM或文档集成者；跨域共享文件保持单写者 |
| `active_call_edges.csv` | Function到Function的直接调用边及双方active PM | 与函数行的calls/callers同轮核对，不能只改一侧 |
| `active_module_map.yaml` | 18PM范围、Function分组、owned paths、阶段依赖 | 与PM README及PM路由同步，不表示活动Session |
| `reference_manifest.yaml` | Reference实际仓库、用途、排除项、checkout/commit观察 | owning Reviewer/获授权文档集成者；PM提交实际源码阅读证据 |

## 从PM找到函数合同

1. 在自己的 `docs/pm/PMxx/README.md` Function索引取ID，用该ID定位CSV行。CSV可能含BOM、引号与逗号，
   读取字段时使用正常CSV解析，不按逗号手拆。
2. 先看 `active_pm`、`active_owned_paths`、`input`、`output`、`calls`、`called_by_or_actor`，再看
   `debug_event`、`test` 和 `implementation_rule`。错误语义可能写在输入/输出或对应任务合同中，不能只看名称。
3. 由本PM README的任务索引定位既有具体签名/冻结合同；无任务时，在派Worker前按PM路由模板落盘本次
   确定输入输出、provider/consumer、允许路径、错误/日志和最小证明。不得让Worker用旧source补造业务选择。
4. 用call edges核对直接caller/callee及跨PM交接；按Function ID取得[当前完整合同](FUNCTION_CONTRACTS.md)与[API/命令](API_COMMANDS.md)，CSV与MD的相同合同正文核同文后读一次；发现差异交文档owner原位修正，不猜选一份。

## 字段的权威与事实边界

- `active_pm`、`active_pm_title`、`active_owned_paths`表达当前分工；CSV已移除旧legacy ownership列，不能从旧副本恢复过时分工。
- `active_worker_task`、`worker_unit`、`worker_package`是任务映射/粒度说明，不是live Session或授权；
  实际任务Issue、唯一PR、分支、worktree和Worker状态必须fresh查询。旧粒度字段不能覆盖DELIVERY按可验收结果派工的规则。
- `paths`或旧名称保留现存实现定位时，不表示旧业务仍有效。特别是 `Slot`、A/B和每节点独立Client额度的
  旧实现/历史字段，只能依PRODUCT当前单配置、Node A与全局Client B合同迁移，不能据名称恢复旧设计。
- `calls`/edges记录函数关系，不证明真实production caller已接入。声明完成仍须PM现场核对调用链、数据流
  与最小行为证据；结构ID全覆盖不能代替语义审查或运行验收。
- `test`是当前函数的候选/最小证明线索，旧source的大型矩阵不是固定DoD或额外审批gate。
- Reference的commit/checkout状态是带日期观察，使用前核对实际文件；不把参考项目商业业务、通信拓扑或
  默认单节点额度强加给XUI。Node中心离线继续服务、恢复补账并同步限制已获用户确认。

## 变更闭环

接口或产品裁决变更时，拥有该文档路径的集成者同步函数输入/输出、caller/callee双方与edge、PM分组/路径、
对应PM README、相关API/IPC合同和Reference依据；current字段保存当前语义，完成SHA/测试日志等历史证据只留精确入口，不逐轮追加；调用边调整不自动改变Function数量或ownership。

普通PM/Worker无catalog修改权时，给owning Role列出精确Function/字段/边和影响，在自己的current记录交接状态；
不得静默保留冲突，也不得借文档责任扩大权限。过时任务指令、错误合同和无独有价值的重复记录直接删除；
仍有效技术接口和必要证明由各PM README直达，原始用户表达按[对话索引](../user/USER_DIALOGUE.md)保全。
