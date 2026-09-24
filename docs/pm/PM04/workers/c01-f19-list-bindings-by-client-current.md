# C01-F19 当前主线按 Client 读取绑定

- Owner：PM04；任务 [#1411](https://github.com/wcyws/xui/issues/1411)，tracking [#830](https://github.com/wcyws/xui/issues/830)，Supervisor 主线 [#1403](https://github.com/wcyws/xui/issues/1403)。
- 创建者分配基线：`2b08d816bcaca90ba1caa2e50f3836863f007b27`；唯一实现分支 `codex/pm04-c01-f19-list-bindings-1411`。
- 本文件是 PM 的冻结入口；PM 先按 README 唯一启动链和 Issue 读取完整适用合同、真实 provider/Reference，补齐 Worker 输入后再创建 Worker。

## 交付范围

完整 repository Function `ListBindingsByClient(ctx, clientID) ([]NodeClientBinding, error)`：返回该 Client 完整绑定，含 disabled，按 node_id 排序；存在 Client 无绑定给非 nil 空集，缺 Client 给 NotFound。只读，复用当前类型/decoder与同类错误日志约定，保留 cause，不做额度/资格过滤。
生产 provider 为 2003/2004 的 clients/node_client_bindings。C09-F03/C09-F07 是计划调用方；本片不计完整 C09-F07 或 C23-F12 消费完成。

产品允许路径：`internal/controller/store/clients/list.go`、`internal/controller/store/clients/list_test.go`。
PM 文档允许本文件和 `docs/pm/PM04/README.md`；catalog 仅 `FUNCTION_CONTRACTS.md` 的 C01-F19 章节及 `active_function_ownership.csv` 的 function_id=C01-F19 行。Worker 文档只限本文件；其余路径只读。
不加迁移、事务变体、policy/额度/Draft行为或未授权业务删除。最小真实 SQLite/Controller migrations 验证覆盖完整字段、disabled、排序、隔离、空/缺失、重开和只读；PM 验收 exact head并完成唯一产品 PR/Issue/Worker生命周期。

## 继承与保全

[固定 Reviewer 结论](https://github.com/wcyws/xui/issues/1403#issuecomment-5808879707) 已指向本片，无需重做判断。
旧 [#222](https://github.com/wcyws/xui/issues/222)/[#223](https://github.com/wcyws/xui/pull/223) 只保全：head `3ecbebe4981c7ca5d815536d05439fc7daedb6b4`，base `2d1a0007d5f33b7cb77ad48bec9be20aeae5ee5a`（旧 F18 分支）。创建本新片前已保存原 metadata/完整 patch，patch SHA256 `ac665e0cd95116d7991e4edd7efadd05c69061358bd145ebbf12c5eca9010ac7`；原 refs/PR不改写、不恢复、不合并、不rebase或关闭。
继承按 Client 枚举绑定的意图；实现以当前类型/schema为准，不移植旧 opaque repository。0额度及缺policy资格语义仍留未来裁决，不阻塞本片。

## PM 待补证据

实际 Reference commit/源码/采用与拒绝理由、Worker冻结合同及启动回执、最小验证、产品exact head/PR、领域收口和Zcode Reserve判断由PM在本任务中补齐；不把此准备文档写成已交付。
