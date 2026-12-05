# XUI 产品基线

本文件是 current 规范化产品合同，所有 Role 以此判断产品行为。有效字段细节见 [CONFIG_FIELDS](CONFIG_FIELDS.md)，函数行为见 [当前合同](../catalog/FUNCTION_CONTRACTS.md)；被替代的旧规划已删除，不另存相冲突的执行说明。

## 产品定义

XUI/XPanel 是通过 SSH/SFTP 管理通常不超过 5 台 Debian 12/13 代理节点的中心管理服务。正式节点通常是外部供应商提供的虚拟机；当前用户提供的 VM 用于模拟节点环境。Xray 与 sing-box 的运行支持现状见 [Core 扩展边界](#core-扩展边界)。

中心可以独立部署。安装中心后，节点列表从管理员显式添加的节点开始。中心宿主也要承载业务时，须满足相同 Node 运行条件，并以普通节点身份接入，继续由中心经相同管理链操作。节点列表按台显示该节点累计入流量、累计出流量、本周期用量及最近观测时间；未采集、采集失败、历史记录和真实零值各按实显示。[用户原话](../archive/2026-11-21_USER_RESUME_AUTONOMY.md#11-月-24-日的远程节点管理)

中心界面使用简体中文，以 1Panel 中文多机选择与管理为[中心交互主模板](REFERENCES.md#中心节点展示与双内核配置)。从一级导航直达节点清单，按名称、地址或管理状态找到目标、比较各台用量和观测时间，再从节点名进入该节点工作区。返回列表时保留筛选；工作区和原任务结果保留所选节点身份。3x-ui 仅可用于已选节点内部设置。确需新接口时由相应领域服务提供，沿用同一节点 ID、配置、权限和任务结果。管理员从总览进入节点、用户、模板、证书与系统工具、任务或用量；客户端导出与相应用户或配置关联。从节点行进入该节点的连接、内核配置、快速部署和运行结果。页面持续标明目标，编辑器按基本设置、协议、传输、安全等实际支持项分区；高级设置、字段说明、诊断和详细日志按需打开。两种内核分别呈现适用字段和版本，已有高级能力仍能从对应任务进入。桌面和手机共用任务层次、中文术语与保存／应用反馈。[整套重做原话](../archive/2026-12-02_USER_UI_REDESIGN.md)

清单以名称或地址标识对象，行内显示当前状态和此时可办理的主操作。低频动作收入「更多」，内部 ID 放在需要排查的详情里。凭据清单显示名称和类型，按当前选择打开独立的新建、编辑或删除界面；无可选项时给出创建入口，删除受阻说明实际引用。表单直接填入可推导且可修改的值；邮箱、节点地址等须由管理员提供时，空框显示输入即消失的灰色示例。创建用户与其他实际表单遵循同一行为。[试用原话](../archive/2026-12-04_USER_ALPHA3_FEEDBACK.md)

正式交付由集成 PM 从用户能取得的同一固定 Compose 项目开始，从空目录首次建立中心，按下节走通接入、重建回访、编辑与手动工具。在中文界面继续配置、保存、显式应用到独立节点，读回实际值，再发起代理检查、核对来源修订和结果。提供用户实际操作的命令、环境、入口和实测范围。[11 月 29 日两段用户原话](../archive/2026-11-21_USER_RESUME_AUTONOMY.md#11-月-29-日上午的部署接入与持久化)

- Controller：Web UI、配置 Draft/Template、Xray Compiler、Task、SSH/SFTP、部署和状态查看。
- Node：`xray`、`xnode-agent`、`xnode` CLI、本地 SQLite、systemd/ACME/apt/DD adapters。
- Controller 主动连接 Node；Node 不主动回连，不提供公网 HTTP 管理 API。
- Controller 离线后，Node 继续运行当前配置，保留本地计数、节点限额和已下发到期规则的执行、证书续签与重启恢复能力。中心离线期间继续服务并执行节点本地限制及最近已下发的用户限制；恢复连接后补齐用量、汇总用户总额度并同步限制。用户接受统计延迟或离线期间可能超过用户总额度，不要求全局实时硬限制。

## Controller 运行与交付裁决

- 最终中心服务支持 Docker 容器部署。中心 UI 的最终运行镜像使用 Docker 官方 `alpine:latest`，发布时解析该标签并固定本次镜像摘要。交付可运行的固定包及启动方式，用户通过部署环境的内网或公网地址访问中心 UI 并控制节点。中心也可直接安装在 Linux 物理机或虚拟机上。[中心镜像的用户原话](../archive/2026-11-21_USER_RESUME_AUTONOMY.md#11-月-24-日的中心镜像与用户测试)
- 管理员从该版本的 GitHub Release 下载一份带默认值与简体中文说明的 `docker-compose.yaml`，在绿联 UGOS 的 Docker 项目中导入并启动。Docker 自动取得该版本的预编译 Linux/amd64 成品，项目、服务、容器、容器 hostname 和本机镜像名都用 `xui`。网络和时区设置集中在同一文件，沿用 macvlan 独立固定 IP。管理员在另一台 LAN 设备打开该 IP 的 HTTP 80。项目的 `./data` 绑定到 `/data`，数据库、配置、加密凭据及其配对密钥跨容器保留。重建后可直接管理同一节点。已有数据缺少原密钥时提示恢复配对文件，沿用下列 SecretCodec 合同。[安装说明](../pm/PM00/CONTROLLER_DEPLOYMENT.md#绿联-nas-单文件安装)
- 每个用户版本一条 Release。测试版使用 alpha 版本号和 GitHub 预发行，正式版标签只用版本号。源码由 GitHub 自动提供，管理员安装时只需下载一份 YAML。同版的预编译运行包可随 Release 供 Docker 自动读取。能用已构建成品验证时可另附变量置顶的标准 `install.sh`。[发行与安装原话](../archive/2026-12-01_USER_ALPHA_INSTALL.md)
- 节点列表只提供一个“接入节点”入口，可用密码或 SSH 公钥认证。公钥认证需要匹配的私钥或已保存的可用凭据。密码方式可从 IP 与密码开始，成功后持久保存管理连接；现有节点沿原身份回访和编辑。实际初始化与只登记连接资料的效果在操作处说清。所有完成接入的节点统一关闭 SSH 密码登录，仅保留公钥认证，首次及已接入的节点均适用。中心先通过独立 SSH 新连接实际验证管理密钥并确认有恢复通道，再关闭密码登录，并以新连接验证密钥仍能登录、远端已停用密码认证。界面反馈实际结果，仅登记资料的节点仍待完成接入。编辑地址、SSH 端口或凭据时重新核远端主机身份，并反馈实际验证结果；已信任主机变化走原主机身份确认流程。[接入要求](../archive/2026-12-02_USER_UI_REDESIGN.md)
- 首次 SSH 认证失败的登记从清单进入连接修正、重试或移除。实际管理操作只对已具备所需资格的节点开放；已经获准管理但暂时离线的节点保留工作区及恢复路径。移除首次失败的无业务使用登记时保全原任务记录；有真实业务引用的节点在界面说明具体原因。SSH 已验证但空机检查发现组件时，分开显示已完成和受阻的步骤、已知原因及当前可执行动作，沿原身份处理已有接入；未知归属时保全原服务及配对。需要手动选组件时说明用途、匹配依据与无可选项的下一步。[试用原话](../archive/2026-12-04_USER_ALPHA3_FEEDBACK.md)
- 中心设置的必要导出、选取文件、预检与确认恢复在 UI 中完成，配对密钥的保管和恢复要求须在正常流程可见。DD 和 TCP 优化均由管理员在 UI 另行触发。TCP 面板参考 Omnitt 的拓扑、线路和节点资源输入，先呈现推导的参数及条件，再由用户明确应用并可恢复原值。[11 月 29 日两段用户原话](../archive/2026-11-21_USER_RESUME_AUTONOMY.md#11-月-29-日上午的部署接入与持久化)
- 中心容器直接运行 Controller、API 和内嵌 SPA，通过 SSH 管理外部节点，无需容器内 systemd、特权模式或宿主管理权。XUI 的节点与整机测试环境、中心部署测试及宿主操作统一遵守[用户资源授权](../user/USER_REQUIREMENTS.md#测试资源与宿主边界)。
- “中心控制台保持本地”只描述当前开发测试安排，不限制最终部署位置或网络访问范围。中心容器承载原 Controller/API/嵌入式 SPA；节点服务仍在被管理的外部节点运行。用户[部署澄清原文](../archive/2026-10-12_USER_NODE_TEST_VM.md)是本条来源。
- [#2032实际交付](../pm/PM00/workers/controller-docker-deployment.md)提供可保存/加载/运行的 `linux/amd64` 单Controller镜像，原生产嵌入SPA/API/共享SSH消费外置整目录SQLite、原严格key与显式TLS。PM独立正常LAN UI真实控制外部Node、同DB/key替换容器回读/继续控制且旧Task不重放、失败输入/恢复原key及同binary直接Linux已亲验；[部署说明](../pm/PM00/CONTROLLER_DEPLOYMENT.md)给出准确版本和命令。LAN实测不扩为普通-p/public客户端或生产证书信任；公网依部署者真实地址/路由/端口和显式证书，测试资源的当前操作授权取[USER_REQUIREMENTS](../user/USER_REQUIREMENTS.md#测试资源与宿主边界)，不是最终部署位置限制。
- HTTP 与 HTTPS 独立启用：允许只启用一个或同时启用，但至少启用一个；默认 HTTP `80` 开、HTTPS
  `443` 关。
- Controller HTTP/API/SPA 可在 polling/telemetry 等非关键后台组件缺失、初始化失败或尚未实现时启动；
  相关状态必须真实显示 unavailable/not-ready，不得使用 mock/no-op/fake 数据冒充可用。
- `SecretCodec` 密钥必须可通过持久化文件和/或环境变量跨容器 rebuild 复用；缺失或无效必须失败，不得
  静默生成或替换。正式 P0 不得使用 `PlainCodec` 持久化 secret。环境变量
  `XUI_CONTROLLER_SECRET_KEY` 优先于 `XUI_CONTROLLER_SECRET_KEY_FILE`/JSON `secret_codec.key_file`，
  文件默认 `/run/secrets/xui-controller-secret-key`；内容使用严格 RFC 4648 padded Base64，解码后必须恰为
  32 bytes。环境值不允许空白，文件只允许一个末尾 LF 或 CRLF。
- 生产 SPA 编译时嵌入 Controller executable，运行时不依赖单独部署的 `web/dist`。
- Controller HTTPS 使用显式 PEM certificate/private-key 文件，分别由 JSON
  `https.certificate_file`/`https.private_key_file` 或环境变量
  `XUI_CONTROLLER_HTTPS_CERTIFICATE_FILE`/`XUI_CONTROLLER_HTTPS_PRIVATE_KEY_FILE` 提供；HTTPS 启用时必须
  同时存在且匹配，否则启动失败。不得生成或信任 fake certificate，也不隐式消费 Node ACME/证书自治。

## P0 功能

1. 完整 Xray Draft：Inbound、Outbound、Client、Transport、Security、Advanced Stream、Certificate；由中心保存并 Push 到节点。Traffic Policy/Binding 是独立状态，不属于 Draft。
2. Protocol / Transport / Security 分层；VLESS Encryption 属于协议配置。
3. P0 Inbound 仅包含 VLESS、Hysteria2；严格按原始 v2.0 快速上线，不在当前阶段扩张其他复杂协议。
4. Outbound：Freedom、VLESS、Hysteria2、WireGuard/WARP、SOCKS5、HTTP、Blackhole。普通 VLESS 上游的 address/port/id/encryption/flow/level 是管理员明确保存的远端连接配置，与下文内部 RelayLink 用途分开；当前原 JSON 保存/编译接续范围见 [#2081](../pm/PM05/workers/vless-upstream-draft.md)。
5. Transport：RAW、XHTTP、WebSocket、gRPC、Hysteria Transport。gRPC typed 配置覆盖 pinned Xray-core `v26.7.28@5ca6f4b7` 的 `serviceName`、`authority`、`multiMode`、`idle_timeout`、`health_check_timeout`、`permit_without_stream`、`initial_windows_size`、`user_agent`，不缩减或使用 Raw passthrough。
6. Security：None、TLS、REALITY；覆盖 Sockopt、Happy Eyeballs、FinalMask、QUIC Params、XMUX、Mux/XUDP。
7. 配置在中心持久化保存并通过 UI 管理；节点只运行中心 Push 后生效的一套配置。旧双 Slot A/B 与节点侧手动切换不再作为目标管理流程；应用允许短暂断流，具体结果按下文“中心保存与节点应用”执行。
8. 全局 Client 身份复用，用户流量额度跨节点累计；节点流量额度各自独立。旧每 Node 独立用户额度模型被本条覆盖，保存与执行责任按下文“两层流量与限制”执行。
9. 某节点自身额度耗尽时，该节点所有用户均不可使用；用户额度按跨节点总用量判断。中心离线执行遵循上述继续服务、恢复补账的裁决；入站保留配置与统计入口，不再设置第三层独立额度。HY2 用户变化仍允许受控重载 Xray。
10. 中转链必须加密；默认 VLESS + RAW + REALITY。
11. Template、Node Clone、Inbound/Outbound Copy、静态订阅/链接导出。
12. Node 本地生成业务证书私钥并完成签发与续签；Controller 配置并首次 Push 证书策略。此职责不混同 Controller HTTPS 的显式 PEM 输入。
13. Xray 更新、系统升级、Kernel、命令执行、备份、DD/Reinstall 与状态恢复。
14. UI 可查看最终 JSON、Diff、Task 阶段和日志。

## 高级配置与用户身份

高级 raw patch 用于连接、加密、路由等高级参数，不能绕过中心模型直接增删用户或更改用户认证信息、稳定统计身份及其受管理对应关系。用户和认证信息通过正常中心管理流程修改，再随配置 Push 生效；不得让中心记录的用户与节点实际认证用户脱节。编译器在 patch 后检查必需 API、统计和身份条件，冲突返回字段错误，不静默覆盖用户 patch。

普通 VLESS 上游 `id` 是该远端要求的认证配置，由管理员在正常 typed Draft 保存，不创建或复用入口 GlobalClient，
也不由内部 ServiceUUID 推算。入口用户仍只沿 Client/Binding 管理；同一 active VLESS 出站不能混用普通 id 与内部 service_uuid。

模板、生成与高级覆盖的实现选择按 [参考项目与提问顺序](../user/USER_REQUIREMENTS.md#参考项目与提问顺序)，不在产品合同另设一套提问流程。

## 中心保存与节点应用

- 中心 Draft/Client service 保存编辑结果；保存成功只表示中心持久化完成，UI 显示尚未应用。全局身份变化须标明受影响节点待 Push，不能假装已经改变节点。
- 克隆从管理员所选源节点的已保存配置开始。中心预填适用于新目标的值，仅要求补齐新机器特有的信息。管理员可在中心编辑并保存新目标配置，明确确认下发后查看该目标的实际运行结果；源节点的配置和身份保持独立。[试用原话](../archive/2026-12-04_USER_ALPHA3_FEEDBACK.md)
- 快速部署使用可编辑的默认设置，将必填的目标专属信息放在相关步骤。确认下发前展示所选节点、内核、版本和实际将进入本次部署的完整 Core JSON。预览与上传使用同一份配置内容；若影响配置的输入已变，应让管理员重新核对后确认。应用后从本次任务回读阶段、运行修订和实际结果。
- Push 固定本次保存内容及其引用身份，赋予本次配置标识，经 IR/Compiler 生成目标 Core 配置。中心上传目标节点、本次配置标识、Core 类型/配置及本次所需策略；不暴露 Slot、stage-only 或 switch_after。
- 节点先检查目标、配置与所需输入，检查通过前不替换有效配置或提前提交本次策略。随后应用唯一运行配置及匹配策略，启动/重启 Core，并确认实际运行及限制执行结果。
- 节点成功后保存并回传实际运行配置标识、Core 类型和结果；中心据此更新已应用状态。上传、命令接受、语法测试通过均不等于应用成功。
- 检查失败继续当前配置；应用失败返回真实阶段，并区分旧配置仍运行、已恢复旧配置、服务不可用。必要的临时接收文件及本次失败恢复副本不是用户可管理的第二套配置。回执丢失显示结果未知，后续读取节点实际配置标识核对，不盲目重放。
- 流量策略与用户资格独立于 Draft；配置应用、回退、证书重载及 Node 运行恢复均不清账，并重新施加当前有效限制。完整 Controller 时间点恢复的策略权威按下文已决合同执行。需要恢复历史配置时，从中心保存的相应版本重新 Push，不在节点切槽。

## 两层流量与限制

- 节点 A 由节点持久化计数并执行；用户 B 由中心保存一份跨节点额度、用量与资格。绑定只表达用户可用的节点/入站，不给每个绑定复制一份 B。
- 节点保存稳定 node/user 身份对应的累计量及采集信息；中心沿既有 SSH 拉取链持久化每节点用户贡献和已入账进度，只计新贡献。重复或较旧快照不能重复扣量或覆盖新进度；网页展示汇总不能充当唯一账本。
- 中心根据 B、启用与到期条件计算用户资格，经既有命令链下发至相关节点；节点持久化收到的限制并回传实际执行结果。UI 分别显示中心已用量、节点贡献及尚未同步状态，发送成功不能冒充节点已执行。
- A 耗尽禁用该节点全部业务用户，B 耗尽限制该用户所有相关节点；Agent/SSH 保持可管理。任何配置应用或 Core 重建均须重新施加当前限制，不能因持久化状态未变而跳过；重置也须重新判断其他有效限制，不能无条件放行。
- 中心离线时继续服务，节点执行本地 A 和最近收到的用户限制；恢复后补齐贡献、重新汇总 B、同步限制。接受统计延迟及离线可能超额，不引入预算分片，不因离线自动解禁已受限用户。
- A 与 B 的周期重置互不清零，历史累计和 raw baseline 遵循下文既有裁决。B 重置后在中心收到的离线迟报用量按收到时间计入新周期；无需保存分时记录，迟报可能占用新周期额度。
- [Node A fixed #2048](../pm/PM10/workers/node-a-auto-cycle.md)由用户在正常 Nodes 明确开启、首UTC时刻和正整数秒间隔，没有默认计划。独立A保存/同步后Node只执行已收到计划；PATCH省略保留、null关闭。中心仅保当前/最近一个计划：新增或更换需未来首边界，相同计划编辑/关闭后恢复复用原边界及进度。保存或关闭不清cycle，Clone只复制原quota/mode且不带计划；Client B fixed 取下段，日历扩展取 [#2160](../pm/PM10/workers/calendar-auto-cycle.md)。
- [Client B fixed #2050](../pm/PM10/workers/client-b-auto-cycle.md)由用户在正常 Clients 明确设置首 UTC 和正整数秒间隔，无默认计划。absent 保留、null 关闭，相同当前/最近内容恢复保成功进度，不同计划须未来首边界。正常 Controller 独立检查当前真实 Client；启用/到期、无 Binding/Usage 或 Node 离线不挡中央周期，孤立历史不执行。保存/关闭/manual 不清或移动自动进度；中央离线期间 Node 继续最近收到 B，恢复后遗漏边界仅处理最新一次，不补多份额度。
- [A/B 日历周期 #2160](../pm/PM10/workers/calendar-auto-cycle.md)在相同显式 UTC 基础上增加 daily/weekly/monthly。日历启用值精确为 kind/first_reset_at 两键；fixed 保原三键和正整数秒，无新增默认、时区、月日或星期字段。首时刻自身是首边界，daily/weekly 保首 UTC 的时分秒/纳秒和日/星期相位；monthly 以原首时刻的日夹短月末，随后恢复原日，例如 01-31→02-28/29→03-31。两侧 current/recent、presence、未来新首边界与保存不清 cycle 的规则相同，A 仍只执行已收到计划，B 仍由正常中央 cadence 执行。原 fixed wire/内容 ID 保持，旧严格 Node 拒绝新 kind 时保中心真实 Saved 与接收失败，不降级重发。新载体通过原持久/状态读链，恢复权威、计数保全及整轮纯 F11→cycle→F12 不变，不由此保证任意混版本可恢复。
- 节点沿既有明确计量模式展示口径；用户使用用户计数。网卡速率、节点代理计数与服务商账单不等同。Relay 的 managed service identity 与终端用户身份分开，终端用户 B 只在入口认证点计入，两端 A 各自计量，不重复扣同一用户 B。

## 流量计数清零语义

- XUI 已持久化的历史累计流量不得因 Xray 原始 counter 意外清零而丢失。同一 Xray boot 内发现原始读数
  `currentRaw < lastRaw` 时，按 counter 已意外重置处理：`delta=currentRaw`，把清零后已经产生的流量继续
  加到既有累计值。
- 用户主动重置流量周期是独立操作：只清 XUI 的本周期用量，不清历史累计，不要求重置 Xray 原始 counter，
  也不修改用于后续增量计算的 raw baseline。
- 已收到的Node A fixed/daily/weekly/monthly由唯一traffic owner在首个及正常tick处理：准确A cycle与最新已到期逻辑边界、实际commit/next及pending同短事务。错过多个边界只补最近一次，重复同步/tick、重启或时间回退不重清已提交边界后的新量；准确counter缺行返回原错误，不补零。只清已持久cycle，未采集raw增量沿原非reset算法记入当前周期，不承诺精确墙钟分桶。
- 自动提交与Core执行分开，随后按当前A/最近B/本地expiry实际施限，source缺失/blocked/失败保当次unavailable/partial，不因清零放行或解除blocked。普通后续成功不覆盖那次失败历史；manual保持原独立epoch、不移动自动计划。正常详情分中心保存、Node收到、提交/那次执行及观察/接收/读取时间，旧complete不确认当前在线或执行。
- Client B fixed/daily/weekly/monthly 的最新逻辑边界、实际事务记录时刻、next 与两 cycle 列在同一中央短事务提交；无 Usage 保 null，历史累计/水位/source/raw 不变。F11/manual/due 沿成功写提交顺序，due 后的新增及迟报进入当前 cycle，重复边界/重启/时钟回拨不二清。事务后原 F12 读取当前 B/ledger/Binding；中心 commit 和该次安全收据分列，disabled/expiry/B0/A 等当前限制继续有效。已提交但收据未记录只表示那次未知，普通后续同步不改旧记录或重放；正常页面仅纯读当前/最近计划与有限关联结果，不承诺当前全局执行。

## Controller 备份恢复的策略权威

管理员明确触发完整 Controller 时间点恢复时，备份中的中心身份、Binding、用户启停、额度和周期成为新的中心权威。恢复后先拉取 Node 当前累计事实补账，再按恢复的策略重新下发资格；该明确恢复授权允许新的资格决定替换 Node 后来收到的 B 限制，可能放宽或收紧。

用户接受备份之后的中心编辑和手动清零记录无法保留，不能由 Node 累计凭空重建。Node 当前运行配置、本地 A/expiry、累计 counter/source/raw 和 ACME 状态不回滚，不隐式 Push、清零或重装。正常恢复确认须明确说明时间点、中心策略/周期回退及这些影响。完整结果与证据边界见 [PM14 唯一任务](../pm/PM14/workers/controller-recovery.md)，本裁决不表示实现已交付。

## Node 完整备份恢复的状态权威

正常 System/Node 入口恢复同一逻辑 Node 的完整自治包。包包含一致本地数据库、实际引用的完整未过滤配置来源、精确运行依赖、已安装证书/私钥及 ACME 账户和域名原件；它是敏感备份，不是整机或中心密钥导出。预检只读，管理员核对目标、限制及缺失区间后明确确认；干净替代目标须已准备受支持的管理基础，且旧实例明确停用，不能同时运行同一贡献身份。

原机当前事实可读时，先保全真实累计、本地 A 规则、周期、手动清零与 fixed 进度；真灾损无法取回时，以包内这些时间点状态为恢复起点，沿已有周期执行继续。备份以后未保存的用量、规则修改和清零顺序不能重建，可能多放行或重新限制，正常确认必须披露；不猜零、不伪造历史，也不增加手工设额/清零审批。这是按已核参考流程的最小适配，不记为用户逐字选择过 A。

当前中心身份、Binding、B 策略及 usage/history/watermark/cycle 保留，恢复核对包的全部成员，不能复活已删除或已不兼容的认证。先补真实未入账贡献，再协调当前资格，所有已知有效限制在业务首次重建前施加。旧包累计低于中心水位时，用随 Node 持久保全的明确恢复关联衔接原账本，恢复后真实新增立即准确入账，重复与旧段迟到不重扣；不改写实测 counter、不清水位、不另建账本。较旧 Controller 时间点恢复仍能由原纯补账入口消费该自描述依据。

相关作业、handler、连续 owner 与旧数据库真实排空关闭后才能换入并重建；备份只在一致 staging 拷贝期占维护窗口，并披露实际计数切点。当前 Draft、revision 和 LastApplied 不被导入或隐式推进，配置变化仍走显式 Push。本题不提供无中心协调的离线灾难恢复；断连或 unknown 只读核对同一原 Task，不重放导入。完整合同与实际交付边界见 [PM14 Node 任务](../pm/PM14/workers/node-recovery.md)。Controller 时间点恢复的独立 R1-A 合同保持上节含义。

## Core 扩展边界

XUI 直接复用官方发布的 Xray/sing-box Core 二进制，只做外围管理。“Compiler”是把 XUI 的规范化模型
渲染为目标 Core 的配置文件，不是编译、fork 或修改 Core 源码。

Xray 和 sing-box 各自发布、各自升级。面向用户的新安装包匹配两者各自最新官方稳定版，并从正常部署路径验证实际节点所运行的版本。[稳定版成品要求](../archive/2026-11-21_USER_RESUME_AUTONOMY.md#11-月-28-日夜间的双稳定版成品)

中心按所选内核展示上游发行（标明预发布）、本项目已验证可安装版本，以及所选节点的已安装和实际运行版本。维护者通过同一份受支持版本清单，为每个内核、版本及架构登记官方来源和摘要；普通兼容版本的接入由这份清单驱动，特定配置的兼容差异由对应内核的版本适配处理。节点安装和中心镜像按各自用途消费确定的版本。管理员显式安装、保存和应用，节点成功回执包含实际版本与修订。升级保留既有节点及草稿的版本选择，失败时按原应用合同显示实际状态和恢复结果。[用户要求](../archive/2026-11-21_USER_RESUME_AUTONOMY.md#11-月-24-日的-xray-版本要求) · [当前实施与实测范围](https://github.com/wcyws/xui/issues/2271#issuecomment-7123579955)

管理员在现「内核配置→内核版本」显式读取所选节点及内核的现存受管文件。返回该节点本次实际 native 架构、中心读取完成 UTC、固定清单各准确版本路径；Xray 另读取固定服务已加载的明确单一程序路径（同路径不重复，仅作为文件候选，不证明当前运行/应用）。只有实际文件可读、该架构官方二进制摘要及实际 `version` 同一才为已核验；缺失仅表示实际确定文件或目标不存在，权限、摘要/版本或来源不可核实明确未确认；整次不可用不伪空结果。多个版本并存、目录预期版本和实际核验版本分别展示，旧加载路径不明不推断整机无文件，核对范围不扩大到任意目录。所选节点/内核切换和重开可独立重新读取，失败/迟回复不呈现其他选中对象或旧数据为当前；上游/支持目录、历史安装 Task、采样运行、草稿目标各自独立。读取不创建安装/命令 Task、不修改草稿/配置/服务/证书/限制或应用；已有且未变化信任上零业务写，首次 SSH 主机键记录、键/地址变化原 UI 确认继续沿原合同。[#2293](../pm/PM07/workers/sing-box-2271.md#所选节点当前受管官方-core-文件只读核验-2293) · [controller-2273-dual-core.13](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.13) · [固定包独验](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.13/installed-core-verification.json)

节点详情和内核版本面板读取同次已保存观察：sing-box 独立受管运行事实与实例流量分别取得和表达。可信独立运行在实例采集失败或缺段时仍显示采样时实际版本；节点/官方受管代际归属不可确认、运行错误或明确运行/实例代际冲突时不伪造共同版本。保原独立可信实例版本、字节与原节点采样 UTC；独立运行段没有节点采样时钟则明确未记录，不以健康时间、中心接收/读取时间、安装收据、保存目标或持久修订补造。旧缺段与历史保持，版本读回不表示当前就绪、正式应用或施限。 [#2292 独立实现和实际可取范围](../pm/PM07/workers/sing-box-2271.md#从已保存观察读取独立运行版本-2292) · [controller-2273-dual-core.12](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.12)

固定发行版 `.38` 已支持从中文中心管理 Xray 和 sing-box 的普通入站并验证实际代理。两种内核各自经过标准节点初始化、保存、下发及同修订请求，已验证版本、计量与探测结果见[双稳定版发行实测](https://github.com/wcyws/xui/issues/2271#issuecomment-7242938860)。中心按节点及所选内核提供版本管理、原生配置编辑与校验、显式应用、运行状态、日志与流量。共享 Agent 配置、健康结果、Bundle 元数据和上层编排使用通用标识，按目标版本呈现各内核实际支持的入站、出站、路由、DNS、传输与 TLS 等设置。每种内核通过自己的真实能力接入以下环节。

- 配置渲染与配置测试；
- 服务 start/stop/reload/status 与 health probe；
- 需要时再由流量统计、用户变更等专用 capability 接口扩展，因为两个 Core 的 API 语义并不相同。

按实际提供的能力使用窄适配。#2271 候选已接通新节点 sing-box 1.14.4 管理初始化；中心普通 VLESS 入站支持 RAW（TCP）、path-only WebSocket 或 gRPC 服务名，保原身份、绑定及 direct。WebSocket 仅支持以 / 开头且无需二次解释的 literal 路径；gRPC 仅支持匹配 arm 的 serviceName 字符串（空串原值保留、不生成默认名）。普通 RAW、path-only WebSocket 或 service-name-only gRPC 可明确选择 TLS 并保存一个既有目标 Node 的绝对证书/私钥路径对（usage 空或 encipherment）；VLESS 仅支持该普通形态，其他高级 transport/TLS 仍不支持；不支持的非中性字段与不匹配 arm 保值并返回明确错误。固定 .6 的普通 RAW/WS 保存、重开、编译、官方校验以及同一未应用草稿所选身份的三种客户端下载已独验；固定 .7 新增 gRPC 中文保存、同库重开及官方校验，当版三格式未接。固定 .8 已独验同一已保存草稿按所选 Binding 的普通 gRPC 三种实际下载、空服务名与同原始身份；可无损普通服务名沿现 URI→JSON，固定 Xray 前导 / 的方法语义与原 sing-box 不同、首尾空白会被固定链接消费者裁剪，三格式按实际 native service_name 明确 unsupported、无附件且保原草稿，不降 RAW。固定客户端原下载文件校验/合成回环读取不代表业务应用。固定 [.9](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.9) 独验普通 RAW TLS 正常中文保存、已有同节点证书配置绑定、同库新进程重开与 native tls.enabled/certificate_path/key_path、原身份/direct；中心不持业务私钥，固定官方 checker 构造时会读取执行端文件，该版未接独立目标侧验证 provider，因此 .9 合法 TLS 的 Validate 明确 HTTP503 UNAVAILABLE 而不调用中心同路径、不声称官方通过。无 TLS Validate 仍走原校验；非普通形态保值拒绝，TLS 现有客户端三格式保持 unsupported 无附件。实际编译字节在独立合成节点根官方 check、受信证书和正确名握手通过，错名/不信 CA 拒绝；不是正式目标校验、实际业务应用或公共信任。[#2289 合同与证明](../pm/PM07/workers/sing-box-2271.md#普通-vless-raw-tls-节点证书引用-2289)。固定 [.10](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.10) 已接普通 RAW TLS 的真实目标校验：原「校验已保存草稿」在合法同源编译后，通过所选 Node 的既有认证/信任 SSH Run，把同次冻结 native JSON 原字节交给该节点已装的、按实际架构校验官方 native 摘要及版本的 1.14.4 执行 `check -c stdin`；中心只保存路径引用，不读取/上传节点私钥，不回传节点原诊断。实际官方退出0为校验通过，退出1为配置报告/官方拒绝，未能真实执行（SSH/信任、程序不匹配或缺失等）明确503不可用，无假成功。原无TLS中心 checker、Xray 模型、HTTP DTO 保持。PM 固定包独验两个本地真实SSH目标同一479B原字节、配对/错配/未装、同库重开及正常中文结果，零业务revision/Task、Push503；不是业务运行、证书客户端信任或代理。[#2290 合同与独验证据](../pm/PM07/workers/sing-box-2271.md#普通-raw-tls-已保存草稿目标节点官方校验-2290)。 固定 [.11](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.11) 接通原普通 RAW TLS 同一 Frozen/Binding 的所选身份静态三格式：明确手填对外端点/SNI 或从同来源 hostname binding 取地址/SNI，公开端口仍明确；原 native tls 恰目标节点证书/私钥引用，不把引用当客户端信任。固定 Xray26.11.9 无显式 pin 时按默认内置 CA bundle 与服务器名验证；私有 CA/系统信任由客户端另行明确配置。原显式单叶 pin 的匹配是独立信任（不再要求 CA/名称均通过），错 pin 拒绝；不自动补 pin、useSystemCA、allowInsecure 或任何信任/证书文件，不输出服务端 证书/私钥路径。不兼容形态、原资格/无 applied 仍明确拒绝、不降无 TLS。PM 已正常中文同库重开、实际下载及真实固定客户端本地合成 TLS 独验；不是业务应用或同修订中心代理。[#2291](../pm/PM07/workers/sing-box-2271.md#普通-raw-tls-所选身份静态客户端下载-2291)。独立 .6 中心已完成 xnode-3 管理冷初始化；不变 .7 固定包已实际在独立 Docker 中心经同库/key 正常中文读取该节点 `sing-box.service` 的原生日志及 UTC，未重放初始化或创建任务。保存、校验、下载和管理日志读回都不代表应用成功。业务配置应用、节点实际修订、持久流量、限制执行和中心代理验证分别由实际 provider 接入；尚缺部分明确显示不可用。产品验收要求每种内核分别从中心浏览器生成和校验配置、应用到独立节点，并核对实际运行修订及代理请求。[当前证明和覆盖](../pm/PM07/workers/sing-box-2271.md) · [普通 WebSocket](../pm/PM07/workers/sing-box-2271.md#普通-vless-websocket-路径-2281) · [普通 gRPC](../pm/PM07/workers/sing-box-2271.md#普通-vless-grpc-服务名-2287) · [普通 gRPC 静态导出](../pm/PM07/workers/sing-box-2271.md#普通-vless-grpc-静态导出-2288) · [实际 Docker 与同节点日志](../pm/PM07/workers/sing-box-2271.md#固定-7-的实际-docker-与同节点只读日志)

固定 [controller-2273-dual-core.14](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.14) 的 [#2294](../pm/PM07/workers/sing-box-2271.md#普通-direct-域名解析地址族-2294) 在所选 sing-box 节点「内核配置→sing-box 普通 VLESS」增加直接出站的“域名解析地址族”选择。原 typed `freedom.domain_strategy` 由保存的 core 区分消费：仅 sing-box 1.14.4 接受空值（未设置）或精确 `ipv4_only`、`ipv6_only`、`prefer_ipv4`、`prefer_ipv6`，原 Xray 输入与输出保持；其他非空值保原保存并在编译/校验返回原字段错误，不映射或静默清除。显式选择仅在同次原生配置明确生成一个与原隐含默认同类型、同选项的节点 `local` DNS transport 和 direct 的 `domain_resolver` 引用/strategy；不选择公共服务、外部地址或改变节点系统解析。未设置时原 native 字节不变。仅 IPv4/IPv6 查询 A/AAAA，缺该族、查询或拨号失败不转另一族；优先两族同时查询并按所选族优先尝试，有另一可用族时可使用该族；literal IP 不经过域名解析。 更新本地、保存、重开、编译与官方校验沿原入口，保身份/绑定及其他字段；校验只证明该配置可接受，不证明该远端 DNS 可达、实际应用、流量/施限或同修订中心代理。PM 实际固定 .13 对照、同库/key 新候选中文保存及同库新进程重开、固定官方 native 对真实 HTTP 编译原 JSON 的 15 个实际普通 TCP 请求（11 成功，其余为预期失败） 独验；隔离合成 DNS/Node/连接非现场。[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.14/direct-dns-verification.json)。

固定 [controller-2273-dual-core.15](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.15) 的 [#2295](../pm/PM07/workers/sing-box-2271.md#普通-direct-显式节点源-ip-2295) 在所选普通 sing-box direct 增加“出站源 IP（本节点）”。沿既有 typed `outbounds[0].send_through`、按保存的 Core 消费：空值保原 native；一个具体、无 scope zone 的 IPv4/IPv6 字面地址仅生成同族 `inet4_bind_address` / `inet6_bind_address` 原值，另一目标族按该节点原系统选址；不生成接口、网段、两族默认、地址发现或额外回退。不可无损表示的旧非空值（含接口/网段/通配/IPv4-mapped/zone）保原保存及原字段编译/校验错误，旧 Xray 语义保持。原 .14 域名解析 only/prefer 与 literal 行为不变；普通 native 只有 route.final，无 Core 默认接口/auto-detect 设置。管理员填写实际属于该节点的 IP，配置校验通过不证明地址归属或可达；不可用源地址实际同族拨号失败，未绑族仍系统选址，prefer 可按原行为使用另一可用族。接收端可能因 NAT 看到不同地址；中心网络/采样不证明节点出站源地址。原更新本地/显式保存/选定 Node/重开与其他字段/身份绑定/目标TLS校验保持。PM 固定 .14 实际缺口、两合成 Node 独立、新固定包同库/key 中文保存重开及 13 个实际普通 TCP 请求（11 成功，2 为预期失败） 的实际官方 socket/无 NAT 接收端独立实证，非现场应用/计量/同修订中心代理。[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.15/direct-source-verification.json)。

固定 [controller-2273-dual-core.16](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.16) 的 [#2296](../pm/PM07/workers/sing-box-2271.md#普通-vless-websocket-与-tls-2296) 接通普通 path-only WS 与原 TLS 同次组合。沿原 typed path 装配及唯一 Node 证书路径/私钥引用；RAW/WS 的 None 或 TLS 可明确选择，切换 transport 不降级或补证书，当版 gRPC TLS 和片外字段仍保值拒绝。既有同 Node hostname binding 的地址/SNI 仅客户端元数据，服务端不生成 server_name 或额外 TLS 字段。原目标 checker 按已保存 TLS 使用所选 Node 固定官方 1.14.4 的同次 native 原字节；无 TLS 仍中心 checker。原同次 Frozen/selected Binding/member 的三格式消费原 transport path 与 TLS、manual 或同源 hostname_binding、显式公开 port/SNI/可选叶 pin，原资格和 no_applied_revision 保持；不会自动 pin、追加 CA、关闭验证、读取或输出服务端文件。不代表已应用。PM 固定 .15 真实正常表单反证、两独立合成 SSH 目标正常中文同库/新进程重开、官方校验与 7 个实际合成请求（3 成功，4 预期拒绝）（同次实际 HTTP 编译与下载原文件、明确客户端 CA 的补证另标），只证明固定版本的隔离真实加密访问，不宣称公共证书信任。原 .15 direct 源IP、.14 DNS、Xray/身份/Binding、正式 Push503、可恢复节点 A/稳定用户 B、实际施限、真实应用修订与同修订中心代理保持；无新 VM/NAS/现场或 Node 组件。 [独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.16/ws-tls-verification.json)。

固定 [controller-2273-dual-core.17](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.17) 的 [#2297](../pm/PM07/workers/sing-box-2271.md#普通-vless-grpc-与-tls-2297) 接通普通 service-name-only gRPC 与原 TLS 同次组合；所选普通 sing-box VLESS gRPC 服务名可与原 TLS 组合，正常中文更新本地/显式 Save/同库新进程重开原服务名及目标 Node 证书/私钥引用。原同次 Frozen/renderer 同时输出原 transport.service_name 与 TLS 引用，在所选节点官校；同次 saved 选定 Binding/成员的 raw/Base64/Xray JSON 同时保普通服务名（空仍空）、TLS、显式端点/SNI/可选叶 pin。前导 / 与首尾空白原保存规则不变，不可无损导出仍按 transport.service_name 拒绝，无附件；不降明文或隐式增加信任，私钥留节点。 官方固定 lite gRPC 自协商 h2，无新增 ALPN、authority、服务端 server_name 或信任字段。按原当前所选 TLS 目标校验与无 TLS 中心校验，下载不是应用。PM 固定 .16 真反证、两独立合成目标同库/新进程重开、官方校验与 7 个实际合成请求（3 成功，4 预期拒绝）（真实编译及下载原件，另配客户端 CA 仅补证），只证明固定版本隔离真实 TLS/h2 访问，不主张公共信任。原 .16 WS+TLS、.15 direct 源IP、.14 DNS、Xray/身份/Binding、正式 Push503、可恢复节点 A/稳定用户 B、实际施限、真实应用修订与同修订中心代理保持；无新 VM/NAS/现场或 Node 组件。 [独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.17/grpc-tls-verification.json)。

固定 [controller-2273-dual-core.18](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.18) 的 [#2298](../pm/PM07/workers/sing-box-2271.md#普通-hysteria2-与-tls-2298) 接通第二个 P0 普通入站。普通单 Hysteria2/TLS 与 direct 正常中文选择/编辑、显式 Save/同库新进程重开；同源 enabled Binding、原 HY2Auth 与稳定统计名投影 native type=hysteria2/users.name/password，保原普通默认60秒（native udp_timeout=60s）及目标 Node 一对绝对证书/私钥引用。沿原所选目标固定 1.14.4 官校，原 saved_draft 同选定成员三格式：原 raw/Base64 官方 HY2 URI insecure=0、正常 CA/SNI 与可选 leaf pin 叠加；Xray JSON 同次 auth/version2/network=hysteria、原独立叶 pin 或正常 CA/name。私有 CA 另明确配置，不自动补信任或复制私钥。 保存、校验、下载仍不表示应用，未支持的高级形态保值拒绝。PM 从固定 .17 正常表单无 HY2、literal Save/GET200 Compile400 的真实反证开始，以独立两合成认证目标、两已保存身份/三 Binding、同 DB/key 新进程重开、实际两目标官校正反、12 项下载与固定官方两客户端 9 次实际本地 UDP/QUIC 代理请求（3 成功、6 预期拒绝、失败零命中）独验。原 Xray、VLESS 三传输及原 direct、A/B/施限、正式 Push503、应用修订和同修订中心代理不变；非现场应用或公共信任。 [独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.18/hy2-verification.json)。

固定 [Node v0.1.7-pm07.8](https://github.com/wcyws/xui/releases/tag/v0.1.7-pm07.8) 的 [#2299](../pm/PM07/workers/sing-box-2271.md#普通-hysteria2-资格匹配与-node-正常候选官校-2299) 接通普通 HY2/TLS 候选：同次已保存编译/持久 revision、真实 A/B → 原 matched policy/Bundle → 既有 Node CLI/Agent 独占候选；仅明确 sing-box Core 来源保 native hysteria2，通用/Xray 原 hysteria 与严格四七九字段保持，按稳定名过滤原 password/TLS/60s。 固定 [Node v0.1.7-pm07.9](https://github.com/wcyws/xui/releases/tag/v0.1.7-pm07.9) 的 [#2300](https://github.com/wcyws/xui/issues/2300) 补同次普通 VLESS 候选中已有 RAW、literal path-only WS、service_name-only gRPC（空原值）各自与 None/TLS 的原生形态。保原 UUID、稳定名、原 path/service_name、普通 TLS 三字段的目标绝对证书/私钥引用，原严格普通/高级区分、客户端既有可无损导出/信任不变，不降明文或 RAW。复用同一已收 A/B/expiry、准确 CycleUsage 与 F01，按原计划仅保允许成员原对象，A 父拒绝移除业务入站；实际目标固定1.14.4官校，check0 仍 accounting unavailable/failed/unknown、apply skipped、无运行修订、Complete=false，目标证书文件缺失官校拒绝；原管理配置/账本/施限不变、正式 Push503。 PM 独验 .9 七形态及 A父拒绝8次check0、缺key check1；原两身份14/14固定客户端下载正对照、候选17次实际7允许10拒绝含两信任负控/父拒绝无监听。 [Node v0.1.7-pm07.10](https://github.com/wcyws/xui/releases/tag/v0.1.7-pm07.10) 的 [#2301](https://github.com/wcyws/xui/issues/2301) 接续普通 direct：只在显式 dns 时接受 .14 原唯一 local DNS server 与同一个 direct.domain_resolver 的 server=local / 四个精确策略，及 .15 原可选一个正确族具体无 zone、非 mapped/unspecified bind；保该原生值、原仅 route.final 与管理地址，片外 DNS/额外字段仍拒绝；原无 DNS /单独绑定 raw outbounds 不被收紧。 PM 派前真实 11 同次保存/持久 revision/B→matched Bundle，.9 的默认和仅 v4/v6 三次 check0/独立摘要、6 次成功1资格拒绝，四策略及四组合8次 prepare；.10 用同一独立11 Bundle及 A 父拒绝共12 check0/摘要同、旧3摘要完全同，实际同摘要18次普通 TCP 请求16成功2资格拒绝、A父拒绝无业务监听；原6表/管理代、accounting/正式Push503保持。 固定中心 .18、默认 Node .7、显式 .8/.9 及原试用保留；.10 为显式可取 Node 候选，arm64仅构建，非现场安装、公共信任、正式应用/实际施限、可恢复A/B或同修订中心代理。

不得建立一个预判所有 Core 能力的巨大接口。未接入的内核或所选能力继续明确返回 unsupported。产品验收要求每种内核分别从中心浏览器生成和校验配置、应用到独立节点，并核对实际运行修订及代理请求。未知第三种 Core
不预留字段或框架。

Bundle 的共享边界使用 Core 类型判别和通用 Core 配置组件，不以 `XrayJSON` 作为跨模块 API；现有 Xray
compiler/runtime Function 仍是 P0 adapter 的实现，不因此改名或扩大为完整多 Core 能力。

正常 Xray 版本更新已按 [#2165 唯一合同](../pm/PM07/workers/normal-core-update.md)完成正常生产与PM不同输入的独立亲验。保留固定 `26.7.28@5ca6f4b7`，限定新增 `26.9.9@52a412d9`：支持列表与本次官方发布列表分开，官方 tag 不推导兼容。已有 Node 的可信安装由本题 CLI/Agent 经节点原生架构自下载、摘要/实际版本验证与独占发布完成；安装、原局部目标 Submit/显式 Save、显式 Push 分开。Push 只选可信已装 binary，保唯一运行 cfg、完整原 source 与当前 A/最近 B/expiry；跨 binary 前核旧可信 pair/source，失败沿原一次旧 pair/current limits 恢复。没有自动升级/Save/Push、任意版本/URL/架构或第二安装/部署状态源。完整错误、兼容与证明范围取合同；现场已验Debian12/amd64，arm64正式产物已构建，Debian13/arm64现场未验证。

## Agent 配置合同

`xnode-agent` 必须从 `/etc/xui/agent/config.json` 读取配置；文件缺失、不可读或无效时启动失败，不从环境
变量、CLI 或其他文件回退。JSON 根对象和 `core` 对象均拒绝未知字段，固定 schema 为：

```json
{
  "traffic_interval": "5s",
  "state_db_path": "/var/lib/xui/state.db",
  "ipc_socket_path": "/run/xui/agent.sock",
  "core": {
    "type": "xray",
    "api_address": "127.0.0.1:10085"
  }
}
```

示例端口 `10085` 不是默认值。`core.type` 与 `core.api_address` 必填，API 地址必须是显式 loopback `host:port`。已发 P0 接受 `xray`；#2271 候选增加新节点管理初始化的 `sing-box`。`traffic_interval` 为 Go duration string，缺省 `5s`；state DB 与 IPC socket
路径缺省分别为 `/var/lib/xui/state.db` 和 `/run/xui/agent.sock`。稳定失败 code 为
`node.agent_config_load_failed`，事件为 `NODE_AGENT_CONFIG_FAILED`，成功事件为 `NODE_AGENT_CONFIG_LOADED`；
失败上下文包含 phase/path/field（适用时）并保留底层 cause，不回显配置内容。

公共 `AgentHealth` 返回 active `core_type` 与 `core_healthy`。Xray 通过 `xray.service` 与本机管理 API 观察，sing-box 管理初始化通过 `sing-box.service` 与本机 Clash API `/version` 观察，实际管理配置、二进制和进程代际另有同次收据。

## Task 列表 API ownership

- Task 历史列表通过 PM00 owning 的通用 Task-list HTTP API 对外提供，Dashboard 和后续其他页面复用该接口；
  不为 Dashboard 另建一套 recent-tasks 专用 endpoint。
- 通用 API 消费既有 C06-F09/C01-F34 列表链和 C28-F04 的最近任务截取能力；PM16 `C29-F17 TasksPage()`
  通过独立 `/tasks` 页面固定请求 `GET /api/v1/tasks?limit=20`，不把通用 Task 历史混入 Deployments。
- 桌面和手机的任务清单首屏显示中文任务类型、目标、状态和「查看详情」，并保留进度与更新时间。用任务的 `node_id` 匹配当前节点清单后显示名称和 SSH 地址。节点清单读取失败、当前无匹配节点和任务未关联节点时分别说明。按原任务 ID 打开详情，可核对节点及任务标识、阶段、时间、原始 `payload` 和持久日志，关闭后回到原任务行。[两宽实测与历史任务回访](../pm/PM16/workers/task-list-target.md#pm-独立验收与复走)
- 下发配置（`node.push`）详情另以简中显示该任务持久节点应答的来源、实际运行修订与同节点同运行修订的节点额度执行判断。各项按回执分别显示已知结果或缺证，保留失败阶段、原日志及独立的节点运行确认入口。[任务合同 #2332](../pm/PM16/workers/push-task-receipt.md)
- 不从 Task wire 合成 `target`/`global`、百分比、phases、logs 或 `canceled`。Task列表没有分页器；未来列表分页
  必须先由后端新增 `items` 加 `cursor`/`has_more` 合同，前端不得从固定 20 条结果伪造分页。
- 正常Task详情按精确ID读取当前九字段记录及独立持久TaskLog。#2018 runner/node.push安全system、#2020 node.apt.update固定索引刷新、#2022 node.kernel.install准确包安装、#2024 node.kernel.default标准GRUB默认、#2026 node.reboot一次标准OS重启、#2035 node.system.upgrade明确模式包升级、#2041 node.custom.command单次用户shell命令、#2044 node.network.tuning有限网络调优及#2046 node.provider.cleanup明确服务stop/包remove各自真实工具stdout/stderr/安全system来源明确；未接远端输出不伪造。日志按Task内sequence有序，原stream/source/message/UTC和大小限制保持，progress取真实Task原值；每批256/连接1024/原Tasks每页1024支持显式Next/Read from start/重连，不从Task快照发明logs/phases。关闭详情不取消后台，同DB/key新进程可回看，旧无日志为空、旧未完Task按原域unknown分类保已记录事实、不恢复授权或重放；读取失败与业务终态分开。
- 原System证明边界保持：安装不等于运行目标；GRUB有效回读只证持久默认，next/prev安排与运行kernel分列。显式Node/断连影响确认后的reboot只一次原认证SSH标准命令，300秒有界只读恢复；不同Linux boot_id及同一新boot完整SystemInfo才rebooted/100，接受/断连/连通不足。普通upgrade保需新增/移除依赖的包，dist-upgrade可能改变依赖，真实exit0与完整dpkg前后对照只证本次执行/包变化；needrestart.kernel KSTA2/3才提示重启，其余全系统未知，不自动索引刷新/reboot。单次custom command保合法UTF8原文本/普通URI/长行/无末LF，真实exit或unknown/null与output_complete分别持久，不套apt URI变换，不把exit0当全System/Core ready。完整原证据分别取[Task合同](../pm/PM00/workers/task-feedback.md)、[apt](../pm/PM13/workers/apt-update.md)、[kernel-install](../pm/PM13/workers/kernel-install.md)、[kernel-default](../pm/PM13/workers/kernel-default.md)、[reboot](../pm/PM13/workers/node-reboot.md)、[system-upgrade](../pm/PM13/workers/system-upgrade.md)与[custom-command](../pm/PM13/workers/custom-command.md)，中心本地只是当前测试，最终部署裁决取上方Docker合同。
- 正常System八操作 apt/install/default/reboot/upgrade/command/tuning/cleanup 共享pending到实际POST settle；准确source/Node含ABA/Node-list/Refresh、输入改后改回、重新准备、Cancel/unmount及其它选择/确认使旧plan/review与迟到读/接受失效，Cancel零POST，202只接受，原Task保Node/kind。网络调优仍只唯一bbr-fq-tfo三键及权限/运行-持久影响确认；真实五阶段、exit/null、运行前后与marked regular自有file字节沿原Task，准确运行和file回读才applied，持久失败partial保运行事实，不rollback/retry。BBR新连接/passive继承listener、FQ不tc替换现接口、TFO3需应用支持，标准持久输入不保证加速/重启后/全连接生效。组件清理只用户手工完整.service和package:architecture；[只读prepare与最终确认](../pm/PM13/workers/provider-cleanup.md)展示真实前态/服务传播及全部APT动作，额外目标blocked，不自动加入。确认后原remove202/Task一次stop→独立after_stop→标准remove；实际dpkg前Version3 hook核所有删除身份/版本/架构，拒绝新增/额外动作。stop不禁自启、remove保conffile；所选包真实拥有且已移除的unit文件在after如实保not-found/null或缓存，不能误报已确认remove作用失败。非0保partial/真实变化，缺退出/观察unknown/null；不disable/mask/purge/autoremove/reboot/自动重试或承诺永久停止、任意标准脚本无副作用。原同DB/单Dispatcher/共享认证SSH与Task/日志查询保持，保护身份配置账本限制/host trust，OS结果不推Core/config/limit ready。网络调优原亲验按[#2044](../pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验)版本复用；#2046独立输入、材料和亲验只取唯一task。
- 正常 System 自存快捷命令可在中心保存、编辑、回读和明确删除。显式载入只把已存文本复制到原编辑框，同值也使旧确认失效。当前 Node、原命令和影响由管理员重新核对，只有原 Confirm 才执行一次。已载入文本、库记录和原 Task 各自保留。C25-F10 参数化受控模板仍未交。 [#2235](../pm/PM13/workers/command-presets.md)
- C28-F01/C02-F58 继续只提供 persisted Snapshot readiness summary，不加入 Task 数据。

### Dashboard persisted Snapshot readiness

- Dashboard 为全部配置 Node 显示独立的管理健康与逐入口真实代理检查。聚合 `ready` 仅表示至少一个配置节点且全部必需 persisted Snapshot 存在、新鲜、可信并明确管理健康；不代表所有代理入口、用户或目的地址可用。管理健康来自 Node Agent 对本地 DB、canonical Core service/API 的真实只读检查，不以端口通、进程存在或 snapshot 命令成功替代代理成功。
- 全部必需节点都有 fresh Snapshot 时，任一节点明确 offline/not-ready 则 summary 返回 `not_ready`。没有配置节点、没有任何可信 Snapshot、任一必需节点缺失/过期/不完整、provider/read-model 失败或 provenance/freshness 不可信则返回 `unavailable`；未知优先于其余节点已知失败，不用空聚合或占位冒充 ready。
- 管理采集保持 30 秒，summary freshness 保持 90 秒。`source.observed_at` 使用可信聚合的最早观测时间，`generated_at` 为本次生成时间。C01-F35/F36 保存/读取原 `node_id/state/observed_at`，C28-F01/C02-F58 原 summary DTO 与独立 Task API 保持。
- 每个需要监测的入口由用户分别显式选一个现有用户连接，复用原 applied 不可变来源、Binding、身份和 A/B 限制。连接使用明确的外部 advertised endpoint，与 Node SSH 管理地址分开；Controller 通过固定官方 Core 客户端完成真实代理 HTTPS 请求并核约定响应。使用原真实身份，产生少量正常计量流量；不自动挑用户、创建探测身份或豁免额度。
- 每个连接自动检查一次后至少间隔 10 分钟，入口错开，失败不立即反复重试；允许显式手动检查。未选择、不支持或来源不可用明确未检查，限制阻断与实际请求失败分开。每条结果只代表所选入口/身份/路径在本次 Controller 观测点到固定目标的观察；失败可能来自观察网络或目标，不自动诊断配置错误，不把一个入口成功推广为全 Node 正常。
- 代理结果保存自己的观察时间、选择和来源，使用适合 10 分钟周期的独立陈旧门槛；换选择后旧结果不代表新选择。页面打开期间定期纯读刷新，GET 不发起探测；手动入口创建真实 Task，复用周期执行逻辑与持久结果，同 DB/key 重开保留原时间。执行器不可用不阻断 Controller UI/API。
- [#2056 唯一能力合同](../pm/PM09/workers/node-health-probe.md)给出超时、12 分钟陈旧门槛、HTTP/选择、固定客户端与正常 Docker/Linux 依赖及实际验证范围。C29-F01 已交 summary 子集与本能力的节点健康卡不代表完整 Dashboard 资源、流量等规划全部交付；当前实现事实取 STATUS 和唯一任务。[用户原文](../archive/2026-10-16_USER_NODE_HEALTH_PROBE.md)。

## Node 修改合同

- `C03-F02 UpdateNode(nodeID, patch)` 只修改 patch 中明确出现的 persisted Node 字段；未出现的字段保持不变。
  空 patch 不是成功 no-op，必须返回 invalid input。当前 persisted Node 字段为
  `Alias`、`Host`、`SSHPort`、`CredentialID`；`NodeUsageMode` 属于独立 `TrafficPolicy`，不得混入 Node patch。
- 只有 `Host`、`SSHPort` 或 `CredentialID` 实际变化时才清理该 Node 的旧 pooled SSH connection；仅修改
  `Alias` 不关闭 SSH。清理是为了让下一次节点操作按新的连接资料重连，不表示永久断开该 Node。
- repository 更新成功后即以持久化结果为准。随后旧连接清理失败时仍返回保存成功，不回滚、不把请求报告为
  保存失败；只记录可观测 warning。旧连接必须先从 pool 移除，不能因底层 close 失败重新进入 cache。
- `C02-F11 HandleUpdateNode(w,r)` 的 PATCH request body 固定只接受 `alias`、`host`、`ssh_port`、
  `credential_id`，不为 `name`、`address`、`server`、`port`、`server_port`、`credential` 或 `apiToken`
  增加别名。字段缺失表示不修改；明确出现的 JSON `null` 是 invalid input，不能当作字段缺失。unknown fields
  沿用 C02-F02 接受策略，unknown-only 最终为空 patch；JSON 类型错误由 decoder 拒绝；合法类型但非法值由
  完整 Node repository validation 拒绝，HTTP 层不重复校验。字段命名保持本项目 Node read wire、前端 DTO、
  持久层与 UpdateNode patch 一致；Xray/sing-box 的代理地址字段以及其他面板的 Agent/API 连接字段不是同一
  业务语义，不得套用。主源核验见 [`NODE_UPDATE_FIELD_RESEARCH.md`](NODE_UPDATE_FIELD_RESEARCH.md)。

## Node usage 计量模式

- 本节只定义流量用量统计口径，不是余额、账单、价格、套餐或支付等商业计费功能。
- 计量模式按每台 VPS/Node 独立配置，不是全局默认算法。
- 必须支持三种模式：`max_in_out` 取 `MAX(inbound, outbound)`；`sum_in_out` 取
  `SUM(inbound, outbound)`；`outbound_only` 只取 outbound。
- 中心 UI 必须显式配置该字段，初始默认 `sum_in_out`；生成并下发到节点的 `TrafficPolicy` 必须携带该值。
- 节点缺失或收到未知计量模式属于配置错误，直接报告失败；不得在 Agent runtime 增加隐式默认或 fallback。
- 三种模式只决定 node scope 的 usage 计算，不改变 client、inbound、outbound 原始 counter 的采集与持久化。

## 中转入口身份与内部凭据

- 用户只管理和使用入口，不管理内部转发账号。用户连接入口节点（例如 JP），通过不同端口或其他明确入口
  选择该节点直接出网或经指定 RelayLink（例如 JP → SG）后由落地节点出网。
- RelayLink hop 是系统内部链路。用户入口身份只负责进入入口节点；系统为每条内部链路维护协议配置和
  relay transport credential，该凭据只负责中转节点与落地节点之间的加密转发，不属于普通 global Client，
  也不得暴露为用户可选择、创建或管理的 Client。
- C13-F06 用于对应 RelayLink 构造内部 VLESS outbound 时，使用该链的系统内部 VLESS service credential/UUID；landing
  inbound 只接受该内部转发所需的 service identity，不复用普通 global Client 身份。
- 协议无关模型必须允许不同 relay 协议使用各自类型的内部凭据，例如 VLESS UUID 或 SS2022 PSK；不得把
  所有中转凭据写死为 UUID。但当前 P0 中转仍只授权 VLESS + RAW + REALITY，本轮不新增 Shadowsocks/
  SS2022 outbound、复杂路由、Balancer 或其他协议。
- Relay 计量按本文“两层流量与限制”的现行入口用户 B、两端节点 A 规则执行；共享链路复用或多跳不得自行扩张。

## 节点自下载与执行前校验

- Bootstrap 所需的 `xnode`、`xnode-agent`、Xray 等二进制由 VPS/Node 上的部署链自行下载；Controller 不为
  Bootstrap 通过 SFTP 上传这些二进制。C05-F06 仍是其他明确文件传输场景可复用的通用能力，但不是节点
  Bootstrap 二进制来源。
- 节点部署链必须先根据冻结的目标版本、架构和可信发布信息校验下载文件；文件身份、完整性或目标版本校验
  未通过时立即失败，不得安装、替换、启动或执行该文件。
- 每个下载文件只有校验通过后，才可进入对应的安装或执行阶段；不得边下载边执行，也不得把下载成功当作
  校验成功。
- P0 支持 Linux `amd64` 与 `arm64`。节点脚本必须用 `uname -m` 自动识别平台：`x86_64`/`amd64` 映射
  `amd64`，`aarch64`/`arm64` 映射 `arm64`，再自动选择该平台的精确版本 asset 与 digest；用户不手工选择
  架构。其他架构必须在下载、安装或执行前明确报不支持。
- Controller 只负责选择明确的目标版本、触发节点部署链并接收分阶段结果；下载、平台识别、asset 选择、
  校验、安装/执行的具体步骤和失败位置必须由节点侧真实报告，不得用 Controller 上传或 fake 成功替代。
- public `xnode init/bootstrap` 的 `-agent-binary` 是本地安装源参数。Controller Bootstrap 已通过节点侧脚本自动识别架构、下载固定版本资产、核验 digest，再调用安装入口；两种入口的输入边界不同。真实实现与证明范围见 [PM03 下载与管理安装合同](../pm/PM03/workers/bootstrap-managed-node.md)，不能从 public CLI 的本地参数推出整个下载链未实现，也不能据此宣称 public CLI 自行解析发行并下载。

## TLS `allowInsecure` 与 pinned Xray 映射

- 原始 v2.0 要求保留 `allowInsecure`，因此 XUI 的 TLS 保存模型必须继续承载该字段，不能删除、改名或在
  round-trip 中静默丢失。
- 原 pinned runtime 是 Xray-core `v26.7.28@5ca6f4b7`；#2165 的新增固定 `v26.9.9@52a412d9` 同样保留此保存字段。两版仍解析 `allowInsecure`，但值为
  `true` 时明确返回 removed-feature error，并要求改用显式 `pinnedPeerCertSha256` 或
  `verifyPeerCertByName`；两种替代字段不是 `allowInsecure` 的等价默认值，XUI 不得自动生成、代填或改写。
- 因此 C15-F03 对当前 pinned runtime 的映射固定为：`false` 不输出旧 wire field；`true` 返回稳定 typed
  unsupported/version-mapping error 和零输出。renderer 仍分别保留显式 pin/name、证书路径及其他已授权 TLS
  字段，不得静默忽略、伪装成功或放宽证书验证。其他 Xray target version 再由版本 capability
  映射决定其 wire 行为。

这是既有产品保存合同到 pinned runtime 的技术版本映射，不是新的用户业务选择。

## 非目标

不做支付、套餐、经销商、工单、TG 通知、企业 RBAC/审计/SIEM、复杂路由、GeoIP/GeoSite、Balancer、多 Controller、节点 Web Panel、公网订阅或节点主动回连。

项目标准要求测试保持最小、最简，并且只证明当前明确功能行为；不做与功能无关的测试、覆盖率工程或形式 Gate。安全仅保留直接影响功能正确性与推进的最低边界：凭据不泄露、错误输入不破坏核心状态、危险操作目标明确且可恢复；其余安全、攻击防御、合规和审计专项一律不做，不得延迟功能交付。

旧 source 中的大型测试清单只作为按当前功能选取案例的参考，不是固定 DoD 或全量验收矩阵。功能测试
满足当前需求即可，不为复杂性、理论风险或兜底目的扩张测试。

**产品实现选择以理解后直接复用为最高优先级**，具体顺序、上游更新核查和采用依据统一取[用户复用规则](../user/USER_REQUIREMENTS.md#参考项目与提问顺序)。满足已决产品需求的现成实现应直接调用或移植，只适配必要差异；“看过参考”不等于落实复用。

代码实现保持清晰、完整的主业务链路：主流程与支线逻辑分离，以最少且清晰的代码实现正确业务，不提前设计低概率场景。禁止无需求引入过度防御、无限重试、多层异常捕获、理论性输入校验、低概率复杂兜底、抽象层、配置项或扩展机制。最终结果必须逻辑自洽、调用正确、数据流闭环，不能只满足表面需求。

## 不可违反的产品边界

- Web 不直接拼 Xray JSON；必须经 IR/Compiler。
- Compiler 不连接 SSH。
- Node 模块不得依赖 Controller。
- Traffic 不修改 Draft。
- 流量状态不回写 Draft。节点额度与跨节点用户额度为当前明确的两层模型；Traffic Policy/Binding 的保存与执行按上述两层合同同步。
- Template 更新不自动覆盖 Node Draft。
- 中心 Push 覆盖节点手工配置，不做反向合并。
- 节点本地额度执行与证书续签不得依赖 Controller 在线；跨节点用户额度按上述中心累计、节点执行、离线继续服务合同运行。

## 2026-09-12 系统审查边界

用户最新要求覆盖旧 A/B Slot 产品流程与每节点独立用户额度。中心存储指中心服务的持久化数据，UI 用于编辑、保存与 Push；不把浏览器缓存作为唯一配置来源。active catalog/PM合同按current主链同步；错误或被替代的旧合同直接清理，退役ID仅保留替代关系，不保留旧执行指令。

## 产品裁决与边界

- 产品与函数合同审查结果见 [总报告](REVIEW_2026-09-12_OVERALL.md)，current 与各 Role 文档覆盖/修订状态见 [逐批记录](REVIEW_PROGRESS.md)；不将函数 ID 覆盖核对等同全局文档审核或运行验收。中心离线继续服务、恢复补账并同步限制已获用户确认，不再待决。
- 跨节点用户主动/周期重置时，离线节点迟报用量以中心收到时间计入新周期；迟报可能占用新周期额度。
- SSH 首次接入自动记录 host key；已记录密钥或地址变化时必须由 UI 确认后更新信任。
- 当前没有与 runnable Controller startup 相关的未决产品事项；其他领域出现会改变产品行为的选择时，
  由 owning PM 精确上报，不从旧 source 或既有代码反推新合同。
