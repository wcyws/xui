# 第一次输入 IP 和密码后以同一节点回访

[#2322](https://github.com/wcyws/xui/issues/2322) 是 [#2318](https://github.com/wcyws/xui/issues/2318) 的第二个独立结果。PM00-2318 正式集成，W00-2322 直属该 PM，延续已合 main `85f8061c` 的 Compose、main 探针界面和 .38 双核。Worker 使用 Astra/high，原因是已知主机信任、首次密钥存续与远端 sshd 有同一项真实恢复约束。PM 独占 NAS 与获授来宾；Worker 只在自己的 detached 工作树和隔离开发环境执行。原 #2320 已关闭。

## 一次接入与已存密钥

正常节点页面提供首接入口。用户只填受支持的 Debian 节点 IP 和具有安装权限的登录密码，使用现有管理约定的 root 与标准端口 22，清楚显示目标和影响；按钮一次发起。保留既有分步/管理入口，回访用同一 Node。已有 Node/主机信任变更必须停止在原 trust/CAS 确认边界；不得把一次新记录当可信旁路或把密码交给不同主机。部分成功如实保留同一 Node/Task、标明实际阶段，不能盲重放远端变更。首次并发/重复点击不得为同一目标另造管理身份。不要公开原口令、生成私钥、加密 secret 或认证请求日志。

复用 NodeOnboarding/已适配 3x-ui 的 NodeFormModal、真实同库 Node/Credential 与 SecretCodec、SSHTransport 对端信任和关闭连接、BootstrapService 的标准远端环境准备和必要的旧状态保护。按现有初接产品合同核新空节点默认管理环境；已有受管核心与环境保全，不默认下发业务配置。中心生成并持久保存本次 Node 的 SSH 密钥，使用原认证准备正常远端，打开新的实际 SSH 连接验证已存密钥并核管理恢复路径；确认 sshd 配置有效，方可收紧密码，并从另一个独立会话观察真正生效。失败分清密钥可用、禁用密码生效、管理环境实际状态，避免锁死。不得依赖管理员另建 Credential、手动测试 SSH 或点初始化；手动 DD/TCP 不运行。新浏览器/同 data 中心重开仍按同一 Node、原密钥连接，编辑身份等下段仍归 PM。

技术选择依当前 [产品合同](../../../core/PRODUCT.md#controller-运行与交付裁决) 与 [PM 原位研究](../README.md#管理员流程的现有实现与接线点)。1Panel `e7ef3574` 的主机编辑/SSH 配置与上游 `f179365b` 的 agent/utils/ssh/passwordless.go 已有“试现有钥→安装公钥→重新建连”的实际顺序。复用适用单元和出处，XUI 的 per-Node codec/主机信任与原身份是权威。缺少底层能力时据已证实际依赖补齐，遇影响业务选择且参考与原约束不能解决时沿原 PM 上报，不照搬 1Panel 全局 HOME 密钥、共享 known_hosts 或 sshd 重启行为。不能将旧 .7、.5 身份或管理员基础凭据送入 UI。

## 单写与验收

允许根在 internal/controller/{app,httpapi,nodes,credentials,sshtransport,bootstrap,store/nodes,store/credentials} 内本结果直接 caller/provider；web/src/features/nodes、web/src/pages/NodesPage.tsx、web/src/api 内直接 DTO/调用，必要的同页面 CSS、对应最小正常入口验证与本任务文件。若确认需新增直接存储迁移、其他产品接口或变更合同，列准确路径/用途给 PM 原位调整。不得扩到其它无关 UI 或工具。任务入口记录真正采用的源码、最小命令及结果。PM 使用独立输入、新测试管理身份、隔离正常 Debian 管理环境、可实际使用的另一路恢复以及已验 Compose，从正常页面首次接入与新浏览器回访，核同 Node、标准环境、新钥真实两次会话及口令登录结果。保留旧环境、带版本/身份的错误、真实字段和还场。无批准的未完成实现债。

本任 Worker 限到该接入闭环的实现及可复验材料，或发现真实首接/信任/环境恢复冲突时反馈 PM。首个真实接入即 checkpoint，部署/认证区间扩张前反思，先不涉接点后的编辑、备份或 DD/TCP。PM 的本任按主管 5970 至首次可交清的真实两次登录且口令关闭、或较早的恢复/权限/身份冲突，届时沿直属链报续任依据并落实接续。
