# 新模型与工作方式下的 Supervisor 接管

## 用户原文

```text
你是新的supervisor, 因为更换了模型和工作方式, 你需要重新仔细阅读文档, 搞清楚你的职责, 不要犯错.  现在开始工作
```

## 接管与阅读证据

用户随后指定本任直接整理通用启动文档：

```text
我这还有一个任务, 当前读文档所需要的上下文在100k, 非常浪费.  启动文档整理工作(就由你来完成)  怎么该文档, 有专门的说明, 我的要求依然是过时/错误等信息都删掉, 保证文档精简的同时不丢失重要信息. 你自己看着办.  本次文档整理范围, 仅限于xui项目, 但是非项目相关, 而是项目架构role, skill, memo, spec, 等等. 具体项目细节不要整理. 此举的目的在于每次启动supervisor, PM等role时, 文档所占用的上下文空间不会太大.  切忌因为过度清理导致role获取不到信息, 导致工作漂移等情况. 开始吧
```

本任据此优先整理 XUI 通用入口、架构与 Role/skill/记忆摘要的读取层级，由 Supervisor 本人完成，
不委派文档子任务、不整理业务实现和逐函数合同。已派只读 Reviewer 自然完成原判断，产品后继等
本次文档交付后再接续。整理继续沿 #1407/#1408，不另建同一任务的分支或 PR。

本任任务 `01a0d206-bf96-7853-9a6d-d8bdc3fda9da`，assigned `/work/xui`，实际 turn 为
`gpt-6-astra/high`、完全访问/never，使用 capi 自有 HOME/CODEX_HOME 和认证，sudo 能力已核。
接管文档由 [#1407](https://github.com/wcyws/xui/issues/1407)交付；产品接续保留
[#1403](https://github.com/wcyws/xui/issues/1403)。

按唯一启动链实际读取入口、当前用户要求、对话与历史索引、Supervisor 路由、提醒和状态；完整读取
DELIVERY、GITHUB、CODEX_ROLE_WORKFLOW、ZCODE_COLLABORATION、PRODUCT 与 ARCHITECTURE，
并精确核对同日模型/工作方式原文、#1403/#1405 最终回执和 #1397 最终包。Reviewer/PM 路由、catalog
导航及相关账本接口仅用于派遣前依赖定位，不据此声称全部领域文档或产品代码已经审核。

模型矩阵和操作规则分别只认 DELIVERY 与 CODEX_ROLE_WORKFLOW；旧记忆中的模型、并发、Zcode
停用及手动交接规则不得覆盖当前用户裁决。Supervisor 只管理 PM/Reviewer、高层依赖与全局文档，
Worker 管理、产品终验、返修和合并仍由 owning PM 负责。

2026-09-24 fresh 核验 `main=origin/main=63a69935f7f7bf434c97ba0344aca0d7e2b3b270`，tracked
干净；`.local/` 是已有未跟踪材料，未覆盖或清理。#1402/#1404/#1406 均已合并，#1405 CLOSED；
#1403 OPEN 的含义是账本后继尚未开始，旧桌面创建错误不再是执行阻塞。#1397 最终包和 #1400
合并记录确认仅账本 repository 读写已交付，完整资格/同步/生产消费仍缺，未重跑产品终验。

直接 App Server 的完整未归档列表没有活动 PM/Reviewer；工作方式试验协调任务已归档且 latest
completed/error=null。前任 `01a0d130-2963-7610-a746-499389b1ba29` 最新 turn
`01a0d192-60da-7861-a437-97f6fe0924eb` completed/error=null，最终包明确交还写入权、产品未启动；
本任确认无待返回下级后归档，并在 archived 列表读回同一 ID。未恢复旧创建请求或试验 Role。

共享根、c002 登记/锁、六个 `refs/pm17-preserve/`、旧 stack/bundle 与其他指定保全资源保持；
此次没有重新整理父目录、删除业务代码或清理历史工作树。原Reviewer已在 #1403 返回依赖判断并自然收口；
后续按用户新增文档范围执行，未派产品PM。精简范围、测量和保持验证见[本轮报告](2026-09-24_STARTUP_CONTEXT_REVIEW.md)。

## 自动交接与继续项目

文档专项交付后，用户新增原文：

```text
启动交接流程继续项目吧
```

按现行自动交接规则执行，不要求用户搬运提示。此次交接见
[#1409](https://github.com/wcyws/xui/issues/1409)；该 Issue 的最终回执保存实际继任 thread/turn、配置、
合并基线和启动证据。旧 Supervisor 在核启动后自然结束，继任确认旧任务最新 turn 完成、无活动工作后归档。
此前“仅文档”专项已完成，不作为继任停令；业务接续仍在 [#1403](https://github.com/wcyws/xui/issues/1403)。

交接前已核 #1408 MERGED（`34437ec661e5f835878791c3dbf2e8ad2917565a`），#1407 CLOSED，
main 与 origin/main 一致、tracked clean。Reviewer 最新 turn `01a0d20b-22d4-7c50-97b5-e820f85182f6`
completed/error=null，已归档；没有在途 PM/Worker 或待返回下级。四个 Zcode 公开队列为空；
Reserve `none(本轮仅交接，无新产品任务触发)`，不从空队列推导停止主线。共享根 `.local/`、c002/锁、
六个 `refs/pm17-preserve/`、旧 stack/bundle 和试验资源继续保留；不恢复或清理其他历史 Role。

继任从 [README](../README.md) 唯一启动链取当前规则，默认不重读全历史与业务文档。先核自身环境、
Git/GitHub/Role 和 #1403 的[固定判断](https://github.com/wcyws/xui/issues/1403#issuecomment-5808879707)，
再按实际依赖派独立 PM04 接续 C01-F19；不为重复已有判断另建 Reviewer。PM04 负责最小合同、真实 Reference、
Worker、定向验证、产品合并和领域收口。若授权 catalog，只覆盖 F19 对应条目；计划消费者不得写成已接通。
旧 #222/#223 不恢复、合并或改写；0 额度与缺 policy 的后续资格语义仍未裁决，但不阻塞只读绑定 repository。
完成该片后继续依赖选择，普通收口不是停止点；需要关键业务裁决时再沿 Role 链提交用户。
