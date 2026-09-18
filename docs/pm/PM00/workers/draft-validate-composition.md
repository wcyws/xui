PM00，tracking #17，Supervisor coordination #1317 / authorization #1318。

增强 C00-F04 BuildController / C02-F01 BuildRouter，不增加 Function 计数。消费已合并 C10-F05 #1320、C02-F19 #1322，基线 554d7702e6a4c482d9aff5cf7cb7932dc7c3b4f1。

复用同一 caller-owned 已迁移 DB/transactor、Draft/Client repositories 构造 NewValidationService，注入 Services.DraftValidator，注册既有 NewValidateHandler 到 POST /api/v1/nodes/{id}/draft/validate。body {}；200 data.valid/findings；配置失败报告保持字段，零report运行失败沿 common。只读、不初始化/保存/applied/编译/Push。保留 GET/PATCH/compile、API/SPA、optional 与资源生命周期。

Worker 产品允许：internal/controller/app/controller.go、同目录 draft_validate_test.go 及必要既有测试；internal/controller/httpapi/router.go、router_test.go。Worker 文档只允许 docs/pm/PM00/workers/draft-validate-composition.md。PM 维护 PM00 README，以及获授权 catalog FUNCTION_CONTRACTS/active_function_ownership 的 C00-F04/C02-F01/C10-F05/C02-F19 装配状态、API_COMMANDS 本 endpoint；PM17 README 与 F19 task 仅消费状态/示例同步。

真实 BuildController→BuildRouter→HTTP F19→F05→迁移SQLite/PM04/BuildNodeIR，证明有效/invalid 报告、Draft及身份不变、缺Draft不插入；复用现有 PATCH/compile fixture。保留路由/context、API/SPA 定向测试。不复制 provider 矩阵，不改 provider/common/DTO/default/Profile/config source，不删除业务流程。无 workaround 或允许未完成债。

PM session 01a0b54a-841c-7d72-92cb-097a10d4e026；唯一 Worker 待创建核验，Luna/max、完全访问/never，失败只核验原请求不重复创建。一个任务、一个分支、一个产品PR。实际环境路径在 tracking 中留证，repo 文档使用账号中性描述。

Reference：实读 3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e 的 internal/web/controller/xray_setting.go:initRouter/getXraySetting/geodataValidate、service/setting.go:GetXrayConfigTemplate；采用薄路由/service/持久读取，拒绝 healing/default/保存重启副作用。

Zcode: none（composition 不可投递；#287 无新增 Reference ID；#288/#289/#292 UI/export Reserve 与本轮无关）。
