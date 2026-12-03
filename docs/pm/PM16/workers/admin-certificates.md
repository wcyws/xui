# 按域名办理所选节点的证书并回访本次任务

直属 PM16-2342 的唯一 W16-2364，任务 [#2364](https://github.com/wcyws/xui/issues/2364)，上级 [#2342](https://github.com/wcyws/xui/issues/2342)，负责 C29-F12 原生证书工作区。基线 2f2b1ff1，PM 使用 codex/pm16-admin-workspace-2342，Worker 在 /work/xui/.worktrees/w16-admin-certificates-2364 以本合同提交的 detached HEAD 实现。PM 独验后管理唯一产品 PR。工具 /work/xui/tools/role-mailbox/role-mailbox，库 /work/xui/.local/role-mailbox/state.sqlite3。

管理员在公共证书清单辨认节点、搜索域名、选已保存的配置；对象详情持续显示所选机器、域名和配置，显式签发或强制续签。受理后保留最初返回的 Task ID，经链接打开该次任务与持久日志，重开仍是原 Task。另读同机状态，按所选 profile 对照原策略、安装、操作结果与原时间，处理读失败、无对应记录、不同配置和切换场景，避免把节点整体获取时间当作操作时间。原有保存设置、DNS 管理、TLS 绑定、读取与原兼容能力仍可办理。一次仅展开相关操作，桌面与手机共用中文任务层次。中心保存与受理、节点持钥/执行、实际结果分别依原来源。

读 docs/README.md 唯一链、12-02 原话、PRODUCT 的多节点/证书/Task 及 docs/pm/PM12/workers/node-certificate-autonomy.md 的动作、读侧和已验边界，以及原 DNS、绑定合同的直接调用处。1Panel 本地 /work/xui/reference_projects/1panel-20260912 的 e7ef3574 frontend/src/views/website/ssl/index.vue 使用 req.domain、TableSearch、Detail 和行 apply/log；移植其清单搜索与选定行操作，适配本项目原 React 和 API，保归属。原 CertificatesManager 拉节点/域名/配置，issueCertificate/renewCertificate(node, profile) 返回 TaskRecord，/tasks?task_id= 读真实详情日志；getCertificateStatus(node) 的 installations 与 autonomy.profiles 按 profile_id 对应，分别有记录时间。保留 DNSRecordsManager、HostnameBindingEditor、各既有写入前提和防迟到处理。全站运维与中心恢复另沿原入口。

允许 web/src 内证书界面及其必要直接路由/已有 API 成员/样式、受影响的直接测试、本文件及本段画面。其他领域原生接线确有缺口先举证给 PM 协调。Worker 独立新库和项目自有测试输入，正常 production SPA，两个可辨节点/域名/配置。1440、390px 从办理到原 Task/日志按首次 POST ID 及真实独立事实核对，留可复跑命令、实图、原输入与精确结果（含失败或无记录）。不读 PM 独立输入、受限原件，不使用现场或外部 DNS/ACME 写。#2127 旧成功与本次新路径分别陈述。首次真实集成向 PM 报 checkpoint。固定实现、材料和精确未验/接续交回直属 PM；其独验合并和 STATUS 还权，最终安装发行归 #2357。区间限本结果，身份/资料授权变化、现场或上下文承压沿原链报告。已核清有界 UI 工作，默认 Sol 6.2 max。无获准债。
