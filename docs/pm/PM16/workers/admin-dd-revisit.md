# 已有节点从 DD 恢复记录回访并应用仅密钥登录

[原任务 #2342](https://github.com/wcyws/xui/issues/2342#issuecomment-7365852536) · [交付 #2370](https://github.com/wcyws/xui/issues/2370)。C29-F02 NodesPage、C29-F17 TasksPage。以 3d866008 的现有节点清单与密码策略为入口。用户 12-02 要求凡已接入者统一关闭密码登录；12-01 的最终整站安装/发行归 #2357。沿 docs/README.md 唯一启动链、PM16 README 当前目标、PRODUCT 产品定义/Controller 运行与交付/Node 修改、ARCHITECTURE 的 DD 与 SSH、admin-node-onboarding 的已交合同。原话与主管确认见 #2342 的 7365852536、7339287452、#2330 的 7306582146。

唯一 W16-2370 直属 PM16-2342，在 /work/xui/.worktrees/w16-dd-revisit-2370 的 detached 合同提交工作，原产品分支及 PR 归 PM。Worker 交原中心完成 DD 的真实结果经现有「已有节点」GET、明确 POST、原 Task、重开读回的接线及能从真实接口准备/验证的最小运行材料。分别展示或保留可核对的成功 DD 任务、原根及显式继续、Node、实际管理安装 Task/Plan 与远端标记。只读访问不执行，不能通过端点或猜测认领；保留旧接入、手工安装、下载继续、旧数据和首次失败。复用已有源、服务及校验，正常来源独立密钥新连接、确认恢复通道、明确应用和新连接读回已仅密钥。跨来源陈旧结果不能授权错误的安装。回执/截图去除私料。按实际调用验证最不确定关系，记录复用文件、行或符号与结果。

仅本段所需 internal/controller/bootstrap 的已有密码策略及直接 service 输入、app/controller.go 的对应装配、dd 公开结果投影、web/src/features/nodes 的已有节点管理成员、web/src/api 的对应类型与 REST 校验、直接关联测试、本文实现/验证。需其他共享成员向 PM 说明具体位置和原因；原有业务删除遵守用户规定。PM 负责亲自独验双宽正常操作、自己的中心与配对、真实来宾、远端标记与独立恢复、合并还权。Worker 只使用自己的本地资料，不访问来宾、NAS、其他中心/旧私料或 PM 验证凭据。不得编造现场 Task 来作为真实 DD 证明。当前产品来源仅认首次接入/下载继续、手工安装；参考现有 DD root 与 restore/final verification 及生产 BuildReinstallPlan，确认真正落盘标记归属。

首轮用 Astra 6.2 medium，因为需核对 DD 跨域来源和安装归属。基线为本合同冻结提交。使用 capi 自有环境，原 /work/xui 项目 role-mailbox/state.sqlite3（.local/role-mailbox），启动核实际配置/turn/列表/cwd，status 报 PM；首次真实接线证据 checkpoint，交完整 commit 与可运行材料、真实限制、归还单写后 delivered，自然结束。本任即上述产品结果，来源/远端归属变更、共享路径、上下文压力或缺现场须核区间，仅停依赖项并向 PM 报告。无获准欠债。不开辅助 Role。
