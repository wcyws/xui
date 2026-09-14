# 1Panel 配置应用与多节点参考核查（2026-09-12）

## 结论

1Panel 可参考的是统一 UI 选择节点、节点 Agent 操作真实配置文件、配置检查后 reload、失败尝试恢复旧文件的短链路。**本次核查的公开源码不能作为代理用户跨节点流量额度实现参考**：网络监控按系统网卡采样；多节点管理属 Pro，公开社区实现只有接口和本机转发，不能据此臆测商业实现。

用户最新目标是：中心保存配置，节点仅保留一套正在运行的配置；节点额度 A 耗尽禁用该节点全部用户；用户额度 B 跨节点累计。以下建议服务于该目标，不将旧文档的双 Slot、每节点独立用户额度继续当成最新裁决。本报告不修改产品合同或业务实现。

## 固定来源与方法

- 官方仓库：[1Panel-dev/1Panel](https://github.com/1Panel-dev/1Panel)。查询官方 latest release 得到 [v2.2.5](https://github.com/1Panel-dev/1Panel/releases/tag/v2.2.5)，发布时间 `2026-08-07T07:26:49Z`。
- 固定 commit：`e7ef35740ccd5ea026e091ee15168a2ba35ab923`；对新 clone 执行 `git fetch --depth 1 origin tag v2.2.5`、`git checkout --detach v2.2.5`、`git rev-parse HEAD` 确认。
- 独立源码：`reference_projects/1panel-20260912/`，不更改其他参考 checkout，不提交外部源码。
- 方法：沿前端配置编辑、API、Core 转发、Agent 路由、文件操作、进程检查逐层静态追踪；核查监控模型与采样函数。没有部署 1Panel、购买 Pro、执行容器 reload 或运行端到端实验，所述失败行为是源码行为，不是实测成功保证。
- 已读 XUI `docs/README.md`、`docs/user/USER_REQUIREMENTS.md` 相关段落、`docs/core/PRODUCT.md`、`docs/core/REFERENCES.md`。现行 [PRODUCT](PRODUCT.md#中心保存与节点应用) 已明确中心持久配置、节点单运行配置及 [跨节点用户额度与离线语义](PRODUCT.md#两层流量与限制)；本报告引用该裁决，不以外部项目行为替代产品合同。

## 1. 中心 UI、Core 与 Agent 的实际边界

| 已核实行为 | 固定源码证据 |
|---|---|
| 前端请求默认带当前选中节点 `CurrentNode`；这是请求目标选择。 | [frontend/src/api/index.ts:35–46](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/api/index.ts#L35-L46) |
| Core 先识别应转发到 Agent 的路径，再从 `operateNode` 或 `CurrentNode` 取得目标；本机直接转发，否则交给 `MultiNodeProvider.Proxy`。 | [core/init/router/proxy.go:21–65](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/core/init/router/proxy.go#L21-L65) |
| 本机 Core→Agent 是 HTTP reverse proxy 经 Unix socket `/etc/1panel/agent.sock`，代理连接错误返回 502。 | [core/init/proxy/proxy.go:11–50](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/core/init/proxy/proxy.go#L11-L50) |
| 非 xpack/enterprise 构建使用社区 helper；其远程 `Proxy` 只 `c.Next()`，`Sync` 等是空实现；完整远程下发协议不可由这里验证。 | [core/utils/xpack/community.go:1–9](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/core/utils/xpack/community.go#L1-L9)、[helper:21–60](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/core/utils/xpack/helper/multi_node_helper.go#L21-L60) |
| 官方版本表明确多节点管理 OSS 不含、Pro 提供；接口声明不等于公开实现。 | [README.md:84–97](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/README.md#L84-L97)、[provider:10–20](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/core/utils/xpack/providers/multi_node.go#L10-L20) |

适用性：XUI 可借鉴“先明确操作节点，再显示该节点配置和操作结果”的管理体验。不能据此声称 1Panel 使用与 XUI 相同的 SSH/SFTP 架构，或已证明中心维护所有节点的配置真源。

## 2. 配置保存与应用：以 OpenResty/Nginx 完整配置为例

源码里的这条路径是**直接编辑并应用节点文件**，没有中心持久化 Draft 的环节，不能将其描述为用户期望的“仅保存在中心，稍后应用”。

1. 编辑器 `content` 是 Vue `ref`；点击“保存”调用 `updateNginxConfigFile`，成功后显示成功消息并重新读取配置。[编辑器:33–56](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/views/website/website/nginx/source/index.vue#L33-L56)
2. 前端 POST `/openresty/file`；Agent 路由进入 `UpdateNginxFile`；handler 调用 service，失败返回错误，service 成功才回复成功。[前端 API:21–23](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/api/modules/nginx.ts#L21-L23)、[路由:16–20](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/agent/router/ro_nginx.go#L16-L20)、[handler:91–102](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/agent/app/api/v2/nginx.go#L91-L102)
3. Agent 从 OpenResty 安装目录读取 `nginx.conf`；查询配置也是从这个文件读取，不是读取中心保存的独立副本。[GetNginxConfig:52–62](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/agent/app/service/nginx.go#L52-L62)
4. 更新时可按 `req.Backup` 将旧文件复制至 `bak/nginx.bak-时间戳`，随后读旧内容入内存、直接写新内容至同一 `nginx.conf`。[UpdateConfigFile:132–160](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/agent/app/service/nginx.go#L132-L160)
5. 正常运行路径执行 `docker exec ... nginx -t`，成功后 `nginx -s reload`。检查或 reload 失败都尝试写回旧文件，然后返回原错误。[nginx_utils.go:241–258](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/agent/app/service/nginx_utils.go#L241-L258)
6. 若检测到容器没有运行，则先执行 Compose DownAndUp，失败尝试保存旧文件，成功再进入上述检查/reload。[nginx.go:161–169](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/agent/app/service/nginx.go#L161-L169)

不能遗漏的限制：

- 它先覆盖实际配置文件，再调用语法检查；不是“临时文件预检完成才替换”。
- 恢复旧文件的错误被忽略；reload 失败后的恢复只写文件，并未再 reload 旧配置或证明旧进程状态。因而不能称其“事务应用”或“保证自动恢复”。
- 备份不是每次保存默认执行：编辑器 `backup: useOld.value`，普通读配置后为 false，点击加载默认配置才设为 true。[编辑器:37–65](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/views/website/website/nginx/source/index.vue#L37-L65)
- 这里证明一个有效文件和可选备份，不证明整个 1Panel 产品只保留一套配置，也不要求 XUI 引入永久节点备份或 A/B Slot。

## 3. 流量：系统网络监控不等于用户额度

`loadNetIO` 调用 `net.IOCounters(true)` 获取各接口，再调用 `net.IOCounters(false)` 获取合计。[monitor.go:359–365](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/agent/app/service/monitor.go#L359-L365)

保存时按接口 `Name` 配对两个采样点，计算 `BytesSent/BytesRecv` 差值，再除以 `1024 / interval` 得到速率，存为 `MonitorNetwork{Name, Up, Down}`。这不是持久化代理用户的周期累计账本，也没有代理用户身份键。[monitor.go:425–456](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/agent/app/service/monitor.go#L425-L456)、[model/monitor.go:28–33](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/agent/app/model/monitor.go#L28-L33)

本次在公开 `core/app`、`agent/app` 中检索 `Xray|xray|v2ray|traffic_limit|transfer_enable` 未发现匹配，结合已追踪监控链，**没有找到节点额度 A 耗尽停用全部代理用户、或用户额度 B 跨节点累计并停用的实现**。此结论限定于固定版本公开源码，不能外推为所有商业组件或外部应用都不存在相关能力。1Panel 的网站反向代理和主机监控也不能替代 Xray 用户计量、策略执行或跨节点账务证据。

因此：1Panel 对 A/B 额度不提供本次需求可复用的已验证源码合同；这部分应参考 Xboard 的实际用户/节点统计链，单独处理跨节点状态传播的限制。

## 4. 对 XUI 现行目标的适用边界

- 中心 UI 将“保存配置”和“应用到节点”分开：保存写中心持久化存储；应用才下发该节点一套完整配置。配置存储应归中心服务，而不只是浏览器组件内存。
- 节点管理只展示一套当前运行配置；中心显示“已保存、未应用 / 已应用 / 应用失败”，失败保留中心已保存内容及最后确认的节点应用结果。无需从 1Panel 引入双 Slot、永久节点配置库或配置自动同步系统。
- 采用明确的“检查→应用→返回结果”链路；如何替换文件及应用失败时保持原运行配置，须按 Xray/现有部署原语判断。1Panel 的旧文件恢复逻辑只能作局部参考，不能直接宣称已满足运行状态恢复。
- 节点页管理 A，用户页管理跨节点累计的 B；不要把系统网卡速率展示当作代理额度用量。A 到限只影响该节点所有用户；B 到限应影响该用户的所有相关节点。禁止通过 UI 多个副本让用户逐节点手工维护同一个 B。

离线边界已按 [PRODUCT“两层流量与限制”](PRODUCT.md#两层流量与限制)裁决：中心离线时继续服务，节点执行本地 A 和最近收到的用户限制；恢复后补齐贡献、汇总 B 并同步限制，接受统计延迟及离线可能超额，不引入预算分片。1Panel 固定公开源码仍没有提供跨节点总额度实时精确封禁的证据；该研究限制不构成 XUI 待确认问题，也不表示 XUI 相关链路已实现。
