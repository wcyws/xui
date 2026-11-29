# #2305 · 已保存目标的 sing-box Node 部署候选

原 [#2305](https://github.com/wcyws/xui/issues/2305) · [#2271](https://github.com/wcyws/xui/issues/2271) · [唯一 draft #2273](https://github.com/wcyws/xui/pull/2273)。Worker W07-singbox-candidate-2305，直属 PM07-sing-box-2271。assigned /work/xui/.worktrees/w07-singbox-candidate-2305，detached 本合同唯一冻结合并前提交，产品代码基线 424d02c9。使用 capi 自有服务，Sol 6.2/max 用于已找准的窄 Node 执行段，never/full。

按 docs/README.md 唯一启动，必取当前 USER_REQUIREMENTS、Role DELIVERY、PM07 任务上下文、PRODUCT 的保存/应用、两层流量、Core 边界与 Agent 合同，ARCHITECTURE 连续 owner，FUNCTION_CONTRACTS N02-F09、N08-F05/F06、C19-F01 及现 Reference/调用。消息箱取 /work/xui/tools/role-mailbox/role-mailbox 与 CODEX_ROLE_WORKFLOW 的回执和汇报。适用用户要求是理解后复用、最小实现与真实业务入口，不替换原版本来源/资格、计量及失败语义。

## 目标与所有权

N08-F06 · 原任务 #2271，唯一 draft #2273。直属 PM07-sing-box-2271 是集成、独立产品验收、发行和现场单写负责人；PM08 保持 Node 独占 Apply 与运行恢复的永久 ownership。决定 5710 在本产品任务一次性授权该 Node 检查步骤。用户最终从同一简中中心明确 Save、显式 Push、读回实际运行版本和同次修订，再执行中心同修订代理。本片接通其中的真实 Node 部署候选校验。固定中心 .24 已亲验保存、重开、编译和所选版草稿官校。

## 冻结行为

在真实受管的官方 sing-box 1.14.4 Node 上，原生产 xnode deploy apply → UDS → RunAgent 独占 Apply 接收实际同节点从明确保存的草稿，经 CompileFrozen、同次持久 Revision、BuildMatchedPolicyBundle 生成的 1.14.5 原部署包。保原 receive、目标/Revision、严格 matched policy、当前 A 与最近收到 B、本机当前到期评估和 stable user 过滤。由本机现有可信官方安装目录/架构及唯一版本清单定向取得目标的官方 Linux native 文件，先核摘要再执行现有实际 version 校验，随后现有官件 check 只吃上述实际 effective bytes。看清 1.14.4 对照、1.14.5 目标与当前 1.14.4 loaded 实例的独立身份。已存/打包的 .4/.5 是本片合格目标；只用于安装和文件读取的 .3 不取得候选资格。复用现有 catalog 的该目标集合，manifest 按生产 canonical 版本，不从任意标签、路径或下载建立第二个来源。

同一安全回执给相同 Node/Revision 及真实目标版本、文件路径和官方实际摘要、候选字节摘要、check started 与实际 exit。缺/错官件在实际失败处给准确阶段，不能执行不可信文件；官件失败保原 check 阶段与退出实绩。校验成功后独立 Observe 保持实际旧代既有约束，回执保当前代/有效配置，计量缺失则在原 accounting unavailable、apply skipped、整体失败/unknown、无 running revision/Complete 处如实结束。计量 provider、当前运行版本资格、正式 Push/503、Bundle/策略 wire、持久表、用户施限、发布默认、UI 和 1.14.3 安装各按原合同。Node 使用绝对路径和本机 TLS 文件依赖，原件及认证不得进入公开证据。

## 最小证明与允许文件

从固定 424d02c9 判断当前版本首差；用同源真实生产 Revision→matched Bundle→CLI→UDS→RunAgent 在授权独立隔离环境取得 .4 对照、正常 .5 目标与缺或错目标的明确失败。已有实际旧 A/最近 B/到期评估应在有效候选成员上可辨别。用不同合法目标输入并独立核预期成员/原生配置 SHA，给两官件各自真实版本和 digest、原 CLI exit/完整安全结果、前后观察/账本/修订读回。自带可运行的最小材料，覆盖受管 .4 上的 .5 位置选择和拒绝路径。可复用现持久 producer 和原公开工具，若使用 chroot 保持实际 Core/Agent 及安全隔离，准确说明其中的 systemd 观察方式。PM 独立留 xnode-3 真 systemd 证据。Worker 只持其 assigned 树及本地独立材料。

生产允许 internal/node/deploy/singbox_candidate.go 与必要的直接调用 internal/node/deploy/apply_service.go、internal/node/singbox/assets.go 和 runtime.go 用于安装路径和官方已装目标核验。定向证明可改 internal/node/deploy/singbox_candidate_test.go、internal/node/singbox/assets_test.go 或 runtime_test.go，以及真实生产 producer 的 internal/controller/deployment/singbox_vless_candidate_integration_test.go。现有 internal/contracts/coreversions/catalog.go 仅在原读侧须最小适配时使用；versions.json 当前已含两个资格与各 native 摘要。任务文档与本树 .local/ 内可运行证明可写。地址、文件等保持本地测试输入。其他确有必要的直接消费者、共享接口、Node 运行业务或计量语义遇到反证，先给所属 PM 调用与影响。

实际复用源为基线 XUI 的 internal/node/xray/installed_core.go、internal/node/singbox/{assets,runtime}.go、internal/node/slots/core_install_singbox.go、现有生产候选与 producer；上游官方 v1.14.4 c005f35300ce76427dc285481ec5695f5b179cd2、v1.14.5 a6844a780ba173e189a018d0ac62df67cd50b8e9 的 cmd/sing-box/cmd_check.go 和 cmd_version.go 已官方 HTTPS 逐请求 TLS=0 读取，两个文件跨版本逐字相同。check 从参数读取实际配置、初始化实例查有效性后关闭，不启动运行服务或产生持续计量；version 第一行报告官方版本，复用现 wrapper。已知真可恢复入/出 A、稳定 B 与正式 Run/Apply/施限仍是独立依赖，由 PM08/PM10/PM09 沿原主管接续。

## 生命周期与证据

一个 Worker 以 exact detached 提交回给 PM，附 scope/基线、实际命令和窄证据；首次真实 CLI/Agent 集成或更早阻断报原 PM。Worker 不持发布、共同产品分支或现场写入权。实际可用新 Node 版本和是否需要发非 latest v0.1.7-pm07.14 由 PM 亲验后按 5710 决定。真实运行或测试来源/资格发生变化、共享契约、资料权限、差异明显增长或上下文承压即复核本任区间。

## 独立实机与固定发行

[#2305 实机亲验](https://github.com/wcyws/xui/issues/2271#issuecomment-7222771350) 已用真实 xnode-3 Debian 12 amd64/systemd 与 PM 预封独立 Hellebore 验证。原 Node .13 对已装的可信 1.14.5 返回 input／无 stages；产品 `3cfb1899617000b5f74396935add5a9816e0bc44` 的两版各调用对应官件，check0。生产持久 Revision/Matched Bundle 的三个原成员按最新 Node A/B、到期筛选，只留一个，真正候选摘要匹配。1.14.5 文件缺失停 core，无 check 退出码；目标文件错误导致原官件 check1。原 1.14.4 代际、有效配置、原生运行修订空值和 SQLite 六表同值。候选通过后真实阶段 accounting、apply skipped。现场恢复原 Agent/文件/库/试用及严格 SSH，同一代 Core 未重启。固定 .24 浏览器证据独立沿前段。

固定 [Node v0.1.7-pm07.14](https://github.com/wcyws/xui-releases/releases/tag/v0.1.7-pm07.14) 为非 latest 候选，发行 460808092、公开 tag/metadata `74d33358291d7f86672e7ebfcc0c17f3be2d4400`。六件官方 HTTPS 字节与本次构建一致。amd64 真实系统验收，arm64 构建和资产核验。唯一 Worker 已 accepted、自然 completed、原队列读空、归档完成。原唯一 [draft #2273](https://github.com/wcyws/xui/pull/2273) 接原提交。正式 Push 503、实际运行与恢复、可恢复 A/B 和施限、同修订观察/代理由原 #2271 后继。
