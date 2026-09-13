# C10-F01 — GetOrCreateDraft

[Function #1289](https://github.com/wcyws/xui/issues/1289) / [tracking #1253](https://github.com/wcyws/xui/issues/1253)；唯一分支 `codex/pm17-c10-f01-1289`，PR target main。

## 启动、权属与文档责任

Worker从实际assigned cwd严格走 docs/README.md → USER_REQUIREMENTS → USER_DIALOGUE索引 → archive索引 → 本Worker route/task → PM17 README/current → fresh Session/Git/GitHub/code。读DELIVERY/GITHUB及PRODUCT/ARCHITECTURE相关合同。先核验自己Luna/max/danger-full-access/never、当前Linux用户自有HOME/CODEX_HOME/config/auth ownership、sudo uid0与GH身份，不输出秘密；只在实际assigned工作树工作。PM拥有唯一分支；Worker在assigned干净detached上checkout PM提供的冻结commit，提交后报exact head，由PM快进唯一分支及创建PR；Worker不建分支、不push、不创建PR、不操作共享/work/xui或其他工作树。

唯一允许代码为 internal/controller/drafts/get.go、get_test.go；唯一允许文档为本task。任何其他精确文件需求先报PM→Supervisor；不改既有types/document/store/migration/compiler/clients/httpapi/router/app/go.mod。阶段性整理本task实现、调用关系、测试和证据，直接替换失效状态；仍有效接口/技术证据保留。需要跨权属索引/历史修改时给PM精确建议，不越权改README/catalog。Worker不读取、管理或等待Zcode。

需展开历史仅：SUPERVISOR_HANDOFF_2026-09-14_COMPILE_HTTP.md后继/保全段、c01-f21-persistent-draft.md未配置typed空态与Reference段、下述实际Reference源码。禁止默认通读历史或重验已完成F21/F22/F06/F03/F02/F18/F20及其装配。冲突沿Worker→PM17→Supervisor，普通技术先实际Reference再自主择优，不因旧合同未写细节就问用户；关键产品/ownership/业务删除须上报。

## 冻结合同

PM17 / C10-F01 GetOrCreateDraft。Tracking #1253。

为后继 C02-F17 提供可编辑的中心持久 Draft 读取/初始化与独立只读绑定身份视图。基线 e8fd55a93c347eea84eb4121c9e047e937a2e1fc；PM 01a09c5e-dcf0-7400-8879-167602a594d2，assigned 052e。

冻结：NewGetService(DraftGetter, NodeClientLister)；GetOrCreateDraft(context.Context,string)(DraftView,error)。DraftView{Draft Draft, NodeClients []clients.NodeClientView}，JSON字段 draft/node_clients。先一次 C01-F21 GetOrCreate，再一次 C09-F08 ListNodeClients，原 nodeID/context 原样传入，返回原 provider 值。F21缺行创建version1的明确未配置空态；命中不改document/version/时间。NodeClients仅本次读取视图，不写Draft/Document或第二份身份真相，不含凭据，不用作编译/Push快照。无跨调用原子性：F08失败返回零view及原错误，已提交初始化不回滚；F21失败不调用F08。无默认Core/target/API/监听/用户、无Save/编译/Push/策略/资格副作用。错误保留cause，不回显配置或凭据。

唯一产品路径 internal/controller/drafts/get.go、get_test.go；Worker文档仅 docs/pm/PM17/workers/c10-f01-get-or-create-draft.md。PM维护README及catalog仅F01精确行；不修改F08语义、types/document/store/migration/compiler/clients/httpapi/router/app/go.mod。

最小证据：真实production migration/SQLite + F21 + F08及其真实client repository，创建/重复读取/保存后reopen保持原Draft，绑定身份变更后重新读取有新view但Draft持久内容/version/时间不变；错误零view与调用顺序。实际独立验收fixed head、允许路径、产品树、gofmt/diff-check。只最小针对性测试，不重验其他Function。

Reference：3x-ui 2730e4d071ae7d05225d44930463fccfa89b630e internal/web/service/xray.go:145-239，internal/database/model/model.go:48-74,343-391。采用持久配置与中心用户分别读取；拒绝默认API/监听、资格副作用/healing。无需新Reference ID。

不包含HTTP/装配/UI/Push，后继C02-F17消费本接口。无workaround或授权未完成债。旧stack与共享/work/xui全部保全。


Supervisor已明确确认上述最小视图和非原子边界；F08读取失败不回滚已完成的F21初始化，不增加事务/重试/兜底。

消费者拥有数据库与依赖：`drafts.NewGetService(storedrafts.NewRepository(db,tx), clients.NewNodeClientListReader(storeclients.NewRepository(db,tx)))`。局部接口定义在get.go：DraftGetter.GetOrCreate(context.Context,string)(Draft,error)，NodeClientLister.ListNodeClients(context.Context,string)([]clients.NodeClientView,error)。实际constructor和method名固定如上。身份视图保持provider顺序及enabled/inboundIDs/统计身份原值，不过滤、重算或推导用户字段。

## 执行与证据

冻结后由唯一正式Worker实现，PM在自身assigned工作树独立验收。任务结束回报commit、产品路径、最小验证、Reference实际阅读、调用与数据流闭环；不自行启动另一Function。
