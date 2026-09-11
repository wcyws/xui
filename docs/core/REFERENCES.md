# XUI Reference 项目使用说明

Reference 用来回答具体产品或实现问题，不是第二套需求，也不是每个 PM 的必备阅读材料。

## 入链与返回路径

Reference 的默认入链是 [`../routes/REVIEWER.md`](../routes/REVIEWER.md)；PM 先从
[`../routes/PM_INDEX.md`](../routes/PM_INDEX.md) 进入自己的工作包，再依据本文件的功能映射提出具体研究问题。
项目总入口 [`../README.md`](../README.md) 不要求默认加载 Reference。

完成定向研究后，返回 [`../catalog/reference_manifest.yaml`](../catalog/reference_manifest.yaml) 核对实际
checkout/commit，并把采用或不采用的结论落到 owning PM 文档或对应 current contract；历史 Reviewer 结论
按 [`../archive/README.md`](../archive/README.md) 精确追溯。Reference 观察不能直接覆盖用户最新裁决、
current catalog、fresh 代码或 Git/GitHub 事实。

如果问题来自原始 v2.0 函数合同或调用图，先回到
[`../source/README.md`](../source/README.md) 按 Function ID 查询原始事实，再用本文件选择外部项目；
原始规划与外部 Reference 都是证据来源，不是 current 执行状态。

## 源码位置

外部源码不提交到 XUI Git。共享 checkout 的实际路径和版本只认
[`../catalog/reference_manifest.yaml`](../catalog/reference_manifest.yaml)；`reference_projects/<owner>__<repository>/`
只是新 checkout 的默认命名，不用于推断既有目录。

## 谁负责什么

- **Supervisor**：只知道产品级参考用途，不拉源码、不研究实现。
- **Reviewer**：当多个 PM 共用一个仓库或需要全局判断时，选择仓库和 commit，维护 Manifest。
- **PM**：围绕本领域的具体问题定向阅读；必要时在本 PM 目录创建 `REFERENCE_NOTES.md`。
- **Worker**：任务确实需要时读取 PM 指定的文件，不遍历整个仓库。

这是一套协作说明，不设置 checkout 审批脚本。重点是避免版本漂移和无目的源码阅读。

## 活动最小集

| ID | 项目 | 用途 |
|---|---|---|
| xray-core | `XTLS/Xray-core` | Xray 协议、字段、默认值、配置校验、Stats/API、运行时和版本语义的权威来源 |
| 3x-ui | `MHSanaei/3x-ui` | 现代 Xray 字段覆盖、配置 round-trip、Client、流量/到期、分享链接和管理 UI |
| remnawave | `remnawave/panel` | 用户明确确认的中心化、多节点 Xray 管理架构参考：Node/Host/Client/Config、状态聚合和 Dashboard |
| xboard | `cedar2025/Xboard` | 节点最后检查时间、在线/离线判定和面板聚合 |
| 1panel | `1Panel-dev/1Panel` | 真实主机状态 API、Dashboard 刷新与数据不可用行为 |
| x-panel | `xeefei/X-Panel` | 加密中转、入口/落地联动、域名、Cloudflare 和证书产品流程 |
| xray-install | `XTLS/Xray-install` | Xray 版本、安装、升级、systemd、service user 和目录布局 |
| lego | `go-acme/lego` | ACME、DNS Provider、签发、续签、撤销和错误分类 |
| reinstall | `bin456789/reinstall` | Debian DD/重装、网络、磁盘、引导和重连恢复 |

不再为每个 PM 额外分配通用工程仓库。数据库、SSH、React 等常规实现优先依据当前代码、官方语言/库文档和 XUI 契约。

## 功能映射

| PM | 主要功能 | Reference 提示 |
|---|---|---|
| PM00 | Controller Platform/Task | Remnawave 的中心对象和任务反馈；不采用其通信拓扑 |
| PM01 | Node Platform | Xray-install 的目录、service user 和 systemd；Agent/UDS 为 XUI 自有设计 |
| PM02 | Node/Credential | Remnawave 的 Node/Host 关系；拒绝 Node 主动回连 |
| PM03 | SSH/Bootstrap | Xray-install 的安装结果和目录布局；SSH transport 自行实现 |
| PM04 | Client/Binding | Remnawave 的多节点 Client 关系；3x-ui 的 Client 字段和交互 |
| PM05 | Xray IR/Protocol | Xray-core 为权威；3x-ui 用于字段覆盖查漏 |
| PM06 | Stream/Security/Compiler | Xray-core 的最终语义；3x-ui 的现代字段呈现和 round-trip |
| PM07 | Controller Deployment | Xray-install 的版本/目录；Xray-core 的配置测试和进程参数 |
| PM08 | Node Xray/Slot | Xray-core 的进程/Stats/API；Xray-install 的 service/FHS；双 Slot 为 XUI 自有设计 |
| PM09 | Telemetry/Dashboard | Remnawave 的多节点状态聚合；3x-ui/Xboard 的节点观测与过期判定；1Panel 的真实状态刷新 |
| PM10 | Traffic/Quota | Xray-core 的 Stats；3x-ui 的流量/到期表达；Remnawave 的中心对象关系 |
| PM11 | Relay | X-Panel 的入口/落地流程；Xray-core 的协议字段 |
| PM12 | Domain/Certificate | lego 的 ACME/DNS；X-Panel 的产品流程；Node 自治不可删除 |
| PM13 | System Operations | 默认无外部项目，依据 Debian/Linux 标准行为和 XUI 契约 |
| PM14 | DD/Restore | reinstall 的 DD/网络/磁盘/引导；Xray-install 的重装后布局 |
| PM15 | Template/Export | 3x-ui 的链接/导出；Remnawave 的模板/节点/配置关系 |
| PM16 | Web UI | Remnawave 的 Dashboard；3x-ui 的 Xray/Client/Export UI；Xray-core 仅用于字段事实；X-Panel 仅用于 Relay/Certificate 页面流程 |
| PM17 | Draft/Revision | Remnawave 的 Config/Revision 关系；3x-ui 的编辑、Raw JSON 和 round-trip |

本表是 PM 到 Reference 的唯一默认映射；PM README 不重复展开。实际采用/拒绝内容只在具体任务证据中记录。

## 什么时候拉源码

产品合同存在缺口时先查本文件已登记的 Reference：有 `pinned_commit` 就使用该版本；没有时由当前研究者
fresh 选择 exact commit，并把 commit 写入任务证据后再研究。只有需要把该版本升为跨 PM 共享默认 pin
时，才交 Reviewer 更新 Manifest。样本不足时再横向抽查同类高关注项目。
先收敛可验证的实现事实，再把仍然属于产品选择的问题交给用户；调查未完成前不要把普通实现细节退回用户。

以下情况必须按上述顺序调查：

- 官方文档没有给出字段默认值或组合限制；
- 面板行为需要核对真实对象关系或页面流程；
- 安装、ACME、DD 等专项行为必须确认脚本或库的真实实现；
- 多个 PM 对同一个外部行为理解不一致。

常规实现已有清楚契约时，不拉源码。

## 建议操作

```bash
mkdir -p reference_projects

git clone --filter=blob:none --no-checkout \
  https://github.com/<owner>/<repo>.git \
  reference_projects/<owner>__<repo>

git -C reference_projects/<owner>__<repo> checkout --detach <commit-sha>
```

研究记录保持简短：

```text
Repository / commit:
研究问题和关联 Function IDs:
查看文件:
观察到的行为:
XUI 采用:
XUI 不采用:
许可证/是否复制代码:
```

`XTLS/Xray-core` 始终高于面板实现。`remnawave/panel` 的全项目中心化管理参考地位不得再次遗漏或缩窄。
