# 有效配置后的运行用户读取接续

本轮[用户原文](2026-09-28_USER_EFFECTIVE_CONFIG_TAKEOVER.md)保全；启动文档 [#1611](https://github.com/wcyws/xui/issues/1611)，前片完整事实见[Apply 输入衔接](2026-09-28_APPLY_INPUT_ALIGNMENT.md)。当前执行安排只在 [STATUS](../core/STATUS.md)。

## 实际接手

Supervisor `01a0e83d-7f5e-7ce2-89bf-f6d7f9d1fba4`，首 turn `01a0e83d-7fce-7db2-b89b-96cb86f13220`；App Server/turn_context 实核 Astra/high、danger-full-access/never、assigned `/work/xui`，capi 自有 HOME/CODEX_HOME/config/auth、sudo root。fetch 后 HEAD=origin/main `f5e5c96f84499ab68f6b65df9f4bdb12ba364931`，tracked clean。11 份必读/按动作 canonical 的实际 blob 存于 `.local/supervisor-effective-handoff-20260928/successor-ready.json`；衔接 c4898cde、STATUS 5e83e726 与最终发布一致。

前任 `01a0e81b-dff0-78b3-b98a-c9b6612a7c00` 最新 turn `01a0e81b-e059-79d2-9824-1376b7a68147` 自然 completed/error=null，最后 final 明确交还共享写入权、由本任继续主线。此后才 takeover 原 SUPERVISOR，原收件/指令/PM IDs 保持；精确归档前任，并从同一 App Server archived 列表显式 `modelProviders:[]` 读回。[接手证据](https://github.com/wcyws/xui/issues/1609#issuecomment-5871080186)已发布、#1609 CLOSED，#1403 current 已更新。

36 个直属历史 Role 均 accepted；PM08-1607 与 Reviewer-1604 最新 turn 自然 completed/error=null/最后 final 与 archived 列表已核。#1607 CLOSED/#1608 MERGED588b993d/#1610 MERGEDf5e5c96f；fixed f3022a16→finalbfbb134a 仅 README/task，final/merge treeff423121 一致。不重跑产品终验、不唤醒旧 Worker。更早额度失败会话仍非归档可见，未启动 turn；不是本任归档对象。消息箱旧 goal 是历史，不替代 current。

## 最小依赖判断

实际读 PRODUCT 的中心保存与节点应用、两层限制、Core 扩展边界，ARCHITECTURE 的总体框架/Node ownership/单配置/依赖方向。已交纯准备只构造候选；N04-F05 实际只返回 PID/RSS/StartedAt/ExitStatus，GetXrayBootID 只证明进程代。F05 使用 caller 独占应用窗口，仍只由 boot/PID 与来源配对进入全量动作；生产读取当前用户集合尚不存在，不能据进程活着认定预过滤限制已生效。

直接读取固定官方 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/proxyman/command/command.go:125-146`、`command.proto:48-55/95`、VLESS `inbound.go:250-263` 与 Hysteria `server.go:58-80`：官方 GetInboundUsers 按实际 tag 读取 UserManager 全体用户，两个协议均支持；不存在 handler 返回真实错误。XUI 现有 UserProvider 和窄 proto 只含 Alter/Remove，没有该读取。采用现有 provider 的窄只读扩展；不引入新锁、缓存、重试、全局观测服务或额外验收层。

因此选择新 [PM08 #1612](https://github.com/wcyws/xui/issues/1612)：N07-F04 Apply 所需运行用户读取必要子能力，直接后继 N06-F05。只以 caller 显式 context/endpoint/tag 读取当前原样统计身份及合法空集合，保真实错误；具体 API/最小类型由 PM 读 Reference 冻结。无需返回认证内容，不替代原始 Bundle，不写策略/状态/文件或启停 Core，不修改 N04-F05 的进程快照合同、不新造 Function ID。关联 Function 表达主线归属，不宣称完整 F04 已交。

PM 允许路径限本次 xray reader/必要测试、最小 HandlerService proto/两生成文件及 PM08 README/新任务；PM 独占 Worker 和固定产品验收/合并。最小真实证明为官方 Core 的 VLESS/Hysteria 当前身份、变更/空集合与真实错误，只读不改变业务用户。#1604 已完成的跨域判断直接沿用，不重派 Reviewer。后继 PM10 才调整预过滤启动/混合重建消费；原始认证来源、当前有效文件、同次 revision/Plan/实际 Core 绑定和独占调用窗口继续由 caller 负责。

## 资源与协作

显式移交的 node-traffic 未归档活动树已核 clean detachedf5e5c96f，无活动 Role 依赖；由本任准备唯一新产品分支，复用原目录。共享根在自身唯一文档分支工作，不为取得 main 名触碰旧归档 managed 树。共享.local/c002锁、PM17六refs/旧stack/bundle、role-probe、四zcode heads保全；#1498独立差异不阻塞。

派遣前 GitHub fresh 40 remote heads/35 open PR，四个无 PR 的 zcode 引用均明确保全。四公开标签队列为空；Reserve287/288/289/292已实读，本片无新 Reference ID/UI DTO/PM16 brief/PM15 formatter，且为 quota/Apply 主线直接依赖，Zcode none。数量是本次观察，不作为后继常量。本任继续产品，不继承前任停派。

## 产品交付与自然收口

新PM08-1612 thread `01a0e843-7dec-73f3-aa1e-b9b89755eb3f`、首turn `01a0e843-7eca-7731-a875-5d25cb3e7794`，App Server/turn_context双核Sol/max、danger-full-access/never、assigned node-traffic、显式跨provider列表可见。唯一产品分支从已合启动文档 #1613 `2e79a683` 创建。PM实取四blob（STATUS2ee44f87、索引51aae88a、原文f86ed36e、接续81cf5bd6）；未合8cae133e的ff回执291及现场HEAD/两blob一致；#1615合并099bce5c后PM集成为4058bb93，回执296与STATUSb2c73b76/接续60e51dbb现场核一致。

[#1612](https://github.com/wcyws/xui/issues/1612) CLOSED / [#1616](https://github.com/wcyws/xui/pull/1616) MERGED `b4a2a497ff66607a86f70ed4ad0f0c924b5464da`。fixed产品 `448dc28b50028105c1e1de932e0de1ffbbb62854`→集成 `4058bb9324eef5b49c4c95a7902b618358a9d807` **仅两份全局文档**，4058→final `1a4697eb5029e50bd545cb8ddc3b1e4e568c517e` **仅PM08 README/task**；final/merge整树均为 `b605c57bbc6d14381e722df4b79494e33db797a2`。不能称fixed与merge整树相同，也不能把merge commit当tree。

实际API `xray.NewUserProvider(actualAPIEndpoint).GetInboundUserEmails(ctx,actualTag) ([]string,error)`，一次官方GetInboundUsers且不设置email过滤，逐个返回当前VLESS/Hysteria原样统计身份；不排序、去重、裁剪或大小写转换，顺序无产品保证。合法空集非nil，未知tag/dial/RPC/context保真实cause；不返回认证、不改用户/配置/策略/状态，不加锁/缓存/重试，不改变N04-F05进程快照。当前只有定义、没有production caller；读取不是认证来源、不提供跨RPC原子快照、不证明revision或完整ready。

[PM固定独立验收](https://github.com/wcyws/xui/pull/1616#issuecomment-5871383901)实跑官方Xray26.7.28/5ca6f4b：VLESS热增删与Hysteria重建变化/空集合、目标与控制用户只读保持、unknown tag真实cause和context识别；4顶层PASS/0FAIL-SKIP，两个生成Go文件独立再生逐字节一致，格式/diff通过。八个允许产品/PM路径，无旧业务删除。Supervisor实读已提交生产API/窄proto、最小真实调用链及README/task/Issue/验收，未复跑终验；[delivery298高层接受](https://github.com/wcyws/xui/issues/1612#issuecomment-5871487811)。[完整PM收口](https://github.com/wcyws/xui/issues/41#issuecomment-5871458247)和[PM10接口交接](https://github.com/wcyws/xui/issues/715#issuecomment-5871450454)已发布，#1403保持OPEN。

PM最新turn自然completed/error=null、最后final明确自然结束后，Supervisor精确归档PM thread并在同一App Server archived列表读回。唯一Worker delivery293由PM独占accepted；其最后turn `01a0e84c-855f-7293-8268-fb166b52cb71` 自然completed/error=null/final后由PM精确归档读回，Worker树目录/Git登记及唯一产品local/remote分支现场核消失。PM树clean detachedb4a2a497；无在途PM/Reviewer/Worker。冻结c1ea84f2、README-only2c2dee9f及任务blob0426e553实取由PM核；最终Worker产品证据在448dc28b，后续PM验收文档在1a4697eb，不唤醒已结束Role取得最终全局版本。

## 文档同步时序偏差及纠正

Supervisor发送#1615最终文档通知时未及时排除刚自然交付的Worker，PM沿该指令对同一Worker发起了一次纯文档续跑。Worker实取4058bb93和两blob，产品/README/task保持、没有新delivery或产品返工。随后Supervisor定向纠正“已自然交付且无实际返修，不为后续协调文档唤醒”，PM回执297确认不再追加此类turn，实际最后文档turn由PM核自然结束并归档。此偏差归Supervisor同步指令时序，不伪称全程无额外turn；最终全局在下级结束后发布，只由继任和未来Role实取。既有current lifecycle已足够，不另添工具或审批机制。

## 自动接续与下一步

本任已完成fresh接手、Reference/真实依赖判断、新PM08窄读取交付和全部下级自然收口。跨轮来源/预过滤/运行观测及多版同步上下文累计，按Supervisor route停止新增派遣，通过[#1617](https://github.com/wcyws/xui/issues/1617)发布最终事实并自动创建正式继任。继任完整读本记录及本轮原文，实取最终canonical、核真实环境/Git/GitHub/Role并写真实ready；等本任自然completed/error=null/最后final明确交权且无活动工作后，才takeover原SUPERVISOR、精确归档本任并archived列表读回，补#1617接手证据关闭、更新#1403 current。继续产品，不继承本轮停派。

下一优先由新PM10 fresh核N06-F05对预过滤启动/混合重建的最小消费调整，已交PM08 PrepareEffectiveConfig和GetInboundUserEmails均不重做，旧Role不恢复。#1604跨域结论完整可直接读；它仍是技术建议，不自动扩大为新验收层。按current PRODUCT应用/两层限制、ARCHITECTURE单配置/ownership、实际F05/F08/provider/Reference冻结一个最小片；普通技术由PM自主，只有新ownership/产品冲突才再次用Reviewer。

现有F05 applyFullAllowed对拒绝VLESS总做Remove，不存在用户真实报错；现有F08仅从原始完整JSON过滤Hysteria再整份重启，会重新带入拒绝VLESS。纯VLESS A恢复的有效文件也不能仅凭同revision/路径认定仍符合当前Plan。后继须保原始完整JSON为认证来源、明确同次Plan与有效候选/实际Core/API/boot及独占窗口，正确消费真实运行身份；不能吞notfound、传预过滤JSON冒充原始认证来源，或先放行后凭PID/旧报告宣称ready。新reader只读当前email，不承担认证/revision/窗口判定。

完整N07-F04/N08-F06有效文件置入/检查/受控启停与失败恢复、F05 production caller、来源保留/实际运行记录、Agent/IPC/周期/F12仍缺。一次一个最小片，PM独占Worker与产品终验/合并，Supervisor不管理或验收Worker、不读取其未提交成果、不亲自产品实现/终验/合并。

node-traffic未归档活动树明确继续移交继任分配下一新PM；最终全局发布后在干净无活动Role依赖的前提下同步最终main，使用前fresh核。保留原目录，不因名称重建/改名；native artifact属于更早chat，如不用须支持的工作树工具，不shell强删，与#1498旧归档managed树区分。共享根detached origin/main，main名被旧归档树占用，不为取名覆盖/删除。共享.local/c002锁、PM17六refs/旧stack/bundle、role-probe、四zcode heads继续保全。最终GitHub队列/heads使用前fresh核，数量不作live常量。
