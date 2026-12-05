# 证书配置、自存命令及用户 B 表单

[#2387](https://github.com/wcyws/xui/issues/2387) 由 W15-2387 实现，PM15-2375 负责产品集成。对应 #2375 → #2373 的其余表单。C29-F02 与现行证书配置接口、C29-F13 命令库、Client B 策略读写。先按 docs/README.md 走 Worker 启动链，并完整核本合同及 Issue。直接合同取 PRODUCT 中心保存与节点应用、两层流量、ARCHITECTURE 的 System 自存快捷命令及相关 provider，docs/pm/PM13/workers/command-presets.md、PM10 的显式 A/B 入口、PM12 证书及 Cloudflare 安全视图。参考实际本地 1Panel e7ef3574 frontend/src/views/{terminal/command/operate,website/ssl/create}/index.vue 的 acceptParams、独立编辑表单、取消和显式提交。只复用适用交互。公用控件版本和签名见 #2375 评论 7428502375，当前基线 72ac9c40 已含，可读 PM16 caller。

直属 PM15-2375，原 #2375/#2373 的 C29-F02 表单与证书、系统自存命令、中心用户 B 的既有接口。目标是让管理员从已选来源开始，看到可编辑实际值或灰例，手改保存，刷新后识别原对象。桌面 1440 和手机 390 均在自造库的生产嵌入中心验证。

唯一产品写入范围为 web/src/features/certificates/CertificatesManager.tsx、web/src/features/system/CommandPresetsPanel.tsx、web/src/features/traffic/ClientPolicyEditor.tsx 及本结果专用测试、PM15 本次合同的实证段。系统宿主页/对应测试、SSH 凭据、共享样式归 PM16。沿原中心 CRUD 和安全视图；保留未选节点时自存命令路径，消费 746b1011 的公用表单，记录签名、版本及使用位置。证书带入已选节点和有唯一依据的已存主机名，名称随来源且可改，切换尊重手改，服务商/路径/CA/邮箱与命令等人工字段给合适灰例。B 数值取已有策略，无依据给灰例，尊重启用与周期选择、精确数值。必要样例或唯一建议不得替管理员选择凭据、信任、策略或执行。保存后核同一持久对象、其他对象保全、无执行/签发；自造无绑定身份，零远端同步。对照真实参考源码及当前合同。禁现场及原资源。交付可复跑双宽输入、截图和持久读回入口及一次 detached 提交给 PM，PM 独验后原分支一条 PR 合入。无获准债。

创建、选择/切换源、手改或清空、取消、保存与重新打开分别核真实值。证书选择多域名不能猜，读回来源 ID、节点、服务商安全视图及真实配置细节；给未选节点的系统库做创建/再编辑/更新并读回，加载沿原宿主资格；B 明确手选关闭后保存通往原身份，无绑定目标。普通 UI 的帮助不阻碍保存。原 Task、原对象和资格均按实测。保留后端已有错误、不更改密钥/信任/运行/执行接口。PM 以另一套自造数据和嵌入产品独验。Worker 可在自身 .local 准备专用双宽脚本，交付路径及调用。assigned /work/xui/.worktrees/w15-ordinary-forms-2387 detached 于本合同，不写 PM 树。浏览器/Controller 只在自有环境和临时自造库使用，无原字段私料。范围到上述产品行为和验证，出现需跨共享文件、真实执行/凭据、产品反证或上下文承压时沿 PM→Supervisor 复议。交付后自然结束。本轮沿用跨三域普通表单的 gpt-6.2-astra medium，never/全访问。
