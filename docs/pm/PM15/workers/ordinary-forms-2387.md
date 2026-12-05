# 证书配置、自存命令及用户 B 表单

[#2387](https://github.com/wcyws/xui/issues/2387) 由 W15-2387 实现，PM15-2375 负责产品集成。对应 #2375 → #2373 的其余表单。C29-F02 与现行证书配置接口、C29-F13 命令库、Client B 策略读写。先按 docs/README.md 走 Worker 启动链，并完整核本合同及 Issue。直接合同取 PRODUCT 中心保存与节点应用、两层流量、ARCHITECTURE 的 System 自存快捷命令及相关 provider，docs/pm/PM13/workers/command-presets.md、PM10 的显式 A/B 入口、PM12 证书及 Cloudflare 安全视图。参考实际本地 1Panel e7ef3574 frontend/src/views/{terminal/command/operate,website/ssl/create}/index.vue 的 acceptParams、独立编辑表单、取消和显式提交。只复用适用交互。公用控件版本和签名见 #2375 评论 7428502375，当前基线 72ac9c40 已含，可读 PM16 caller。

直属 PM15-2375，原 #2375/#2373 的 C29-F08 用户 B、C29-F12 证书、C29-F13 系统自存命令表单与既有接口。目标是让管理员从已选来源开始，看到可编辑实际值或灰例，手改保存，刷新后识别原对象。桌面 1440 和手机 390 均在自造库的生产嵌入中心验证。

唯一产品写入范围为 web/src/features/certificates/CertificatesManager.tsx、web/src/features/system/CommandPresetsPanel.tsx、web/src/features/traffic/ClientPolicyEditor.tsx 及本结果专用测试、PM15 本次合同的实证段。系统宿主页/对应测试、SSH 凭据、共享样式归 PM16。沿原中心 CRUD 和安全视图；保留未选节点时自存命令路径，消费 746b1011 的公用表单，记录签名、版本及使用位置。证书带入已选节点和有唯一依据的已存主机名，名称随来源且可改，切换尊重手改，服务商/路径/CA/邮箱与命令等人工字段给合适灰例。B 数值取已有策略，无依据给灰例，尊重启用与周期选择、精确数值。必要样例或唯一建议不得替管理员选择凭据、信任、策略或执行。保存后核同一持久对象、其他对象保全、无执行/签发；自造无绑定身份，零远端同步。对照真实参考源码及当前合同。禁现场及原资源。交付可复跑双宽输入、截图和持久读回入口及一次 detached 提交给 PM，PM 独验后原分支一条 PR 合入。无获准债。

创建、选择/切换源、手改或清空、取消、保存与重新打开分别核真实值。证书选择多域名不能猜，读回来源 ID、节点、服务商安全视图及真实配置细节；给未选节点的系统库做创建/再编辑/更新并读回，加载沿原宿主资格；B 明确手选关闭后保存通往原身份，无绑定目标。普通 UI 的帮助不阻碍保存。原 Task、原对象和资格均按实测。保留后端已有错误、不更改密钥/信任/运行/执行接口。PM 以另一套自造数据和嵌入产品独验。Worker 可在自身 .local 准备专用双宽脚本，交付路径及调用。assigned /work/xui/.worktrees/w15-ordinary-forms-2387 detached 于本合同，不写 PM 树。浏览器/Controller 只在自有环境和临时自造库使用，无原字段私料。范围到上述产品行为和验证，出现需跨共享文件、真实执行/凭据、产品反证或上下文承压时沿 PM→Supervisor 复议。交付后自然结束。本轮沿用跨三域普通表单的 gpt-6.2-astra medium，never/全访问。

## Worker 实证与直属接续

1Panel 固定版 e7ef3574 的 terminal/command/operate 和 website/ssl/create 在 acceptParams 装入本次编辑对象，取消关闭编辑，确认才提交。另核上游 283ce138 两处仍保留这些入口。证书与命令直接调用 #2375 回执所列 746b1011 版本的 NodeFormModal（open、title、headingId、submitting、onCancel、save）与 .button-primary，共用页脚和移动端布局。来源和回包使用 XUI 的 hostname/node、命令原 ID 和 center CRUD。B 直接复用 ClientPolicyEditor 的按身份读取、lossless 数值和显式 PATCH，以及 .client-fields 的双宽布局。没有引入 1Panel 的批量执行或证书签发行为。[公共签名回执](https://github.com/wcyws/xui/issues/2375#issuecomment-7428502375)

从 assigned 根运行，Node 22.13+、Go 1.25 及 Chromium。端口取空闲回环端口；每次运行会打印新的私有证据目录，两个宽度各启动一个生产嵌入中心、独立 SQLite 和随机 key。当前环境的复跑命令如下。

```bash
export PATH="/home/capi/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.0.linux-amd64/bin:$PATH"
bash web/build-production.sh
npm install --prefix .local/browser --no-package-lock playwright-core@1.65.2
PLAYWRIGHT_MODULE="$PWD/.local/browser/node_modules/playwright-core/index.mjs" \
CHROME="$HOME/.cache/ms-playwright/chromium-1243/chrome-linux64/chrome" \
node web/tests/ordinary-forms.production.mjs 42388
```

Worker 原件在 assigned 下的 `.local/ordinary-forms-Tzqnve/{1440,390}/`。各含编辑和重开截图、区域 ID 灰例截图、五个原 HTTP 回包、浏览器写请求清单、只读 SQL 核对摘要 readback.json 和原 center.db。按同目录 1-receipt.json 的 id 在 certificate_profiles 查原配置，2-receipt.json 的 id 在 system_command_presets 查更新后的原命令，在 client_quota_policies 按 juniper 查 B；精确额度可用 CAST(quota_bytes AS TEXT) 读取。

- 两宽均从唯一主机名和多域名中的显式选择开始。来源未确定时留空；手改及手动清空名称后切换仍保留，取消后重新打开恢复来源名。显式保存后刷新回看同一配置的节点、主机名和服务商 ID、CA、邮箱及两条路径。Cloudflare 只读视图保有 has_token，令牌框为空并遮蔽输入，区域 ID 的 32 位灰例仅为 placeholder。
- System 未选节点时建命令、从原记录编辑多行文本、刷新再打开逐字读回。无节点时载入不可用。B 从空策略开始，取消后额度仍空；保存后重开得到 9223372036854775793 字节及 weekly 首时刻 2091-03-07T10:11:12.123456789Z。随后手选停用、关闭自动周期，原身份再开仍为该额度、停用、周期关闭，两个保存回包的 sync.nodes 均为空。
- 各宽浏览器五次写入依次为创建证书配置、创建和更新同一快捷命令、两次显式保存 B。对照项和源对象逐行保全，每库 tasks、task_logs、node_client_bindings 均为零。CommandPresetsPanel.component.test.mjs 通过。另跑旧 PolicyEntryPage.component.test.mjs 在第 113 行节点 A 的“设置节点额度 · one”入口处失败，当前 NodeList 使用“设置节点额度”；该测试未进入 B 环节。B 的结果以上述生产读回为据。
- 本任到界依据为三处管理员流程、两宽独立自造库、原对象与零附带动作实证和唯一 detached 提交。Worker 交清写入，下一接续点是 PM15-2375 取提交、自造另一套数据独验；本次 Worker 不扩段。

## PM 独立验收与共用模板回执

产品提交 `1605024a` 在 `72ac9c40` 基线上集成。来自 `746b1011` 的公共代码已实际取得，两版间这三个源文件相同。[PM16 签名回执](https://github.com/wcyws/xui/issues/2375#issuecomment-7428502375)

- `web/src/features/nodes/NodeFormModal.tsx` 的 open、title、独立 headingId、submitting、onCancel、save 供 CertificatesManager 新建证书和 CommandPresetsPanel 新建/编辑使用。共用 .node-form-modal__actions 页脚与 .button-primary。B 表单沿用 .client-fields 和主按钮，原 GET/PATCH 处理保存与同步。
- `web/src/components/TableOperationActions.tsx` 在 NodeList 接收已绑定当前节点的 actions，inline 默认 1，其余行操作进“更多操作”；.table-operations 在原共享样式内。快捷命令按原 radio 选择记录，证书清单每行一个办理入口。共享组件、SystemPage 及 SSH 凭据由 PM16 单写。
- 1440×900 和 390×900 的独立嵌入中心，按筛选节点取唯一域名，多域名需选；用户手动清空名称再换域名仍为空。保存、刷新及展开已存设置，按原 ID 对照节点、主机名、CA、邮箱及文件路径。两宽从 UI 实际新建服务商和主机名，服务商重开仅有安全视图，令牌输入框提交后清空。
- 两宽均不选节点，新建、取消、重新新建并选择同一命令 ID 更新，重开逐字保留两行文本及尾部换行。未绑定的两个用户分别手选停用 B，额度 9007199254742433 / 9007199254741383、固定间隔 101440 / 100390 秒和 UTC 时刻保存后，UI 和 SQLite 读回一致。原节点、身份、服务商、主机名、对照配置及命令逐行保全；零绑定、零 Task。
- PM 原件在 assigned 树 `.local/pm2375/forms/`，before.json、candidate-{1440,390}.json、candidate-store.json、同宽截图及 provider 回执可复核。基线在两宽均未按选中域名填名称，无节点命令及 B 数值无灰例；现有 CommandPresetsPanel 组件回归通过。旧 PolicyEntryPage 测试在基线已使用旧节点 A 入口名称，未进入 B，已交对应宿主页 owner。同一固定成品的受管节点深链、运行修订、实机及发行归 [#2373](https://github.com/wcyws/xui/issues/2373)。
