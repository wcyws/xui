# 从用户清单创建并重新办理一个中心用户

直属 PM15-2375，归 #2375/#2373。C29-F08 → C02-F26/F27/F28 → C09-F01/F02 与原 SQLite repository。用户在清单直接打开“创建用户”，填自己的显示邮箱，能从邮箱推导名称且可手动覆盖；本次新身份的 ID、VLESS UUID、HY2 认证和独立稳定统计键给出适用且可编辑的值。邮箱给灰色例，不伪造联系地址。默认值在编辑过程中稳定，取消或成功后新建另起一份。把非必办的技术选项收起但可编辑。仅在明确提交时写中心，重开可确认所选用户、实际保存值、主操作与影响。沿原编辑/读取/绑定等行为，编辑保留 ID/统计键，只有名称/邮箱/两项协议认证可改；默认隐藏认证，不在清单、结果或证据明文回显。错误/草稿遵循已有语义。保持原后端合同，不创第二身份来源。原有业务流程保留。

参考 1Panel 283ce138 的中文资源列表、drawer-pro、SSH certification/operate 的资源标题和底部办理，3x-ui ClientFormModal 创建时生成独立 UUID/auth（显示邮箱语义不同），核正式源码与许可，复用 XUI 已有 dialog 和客户端 API。适配普通内网 HTTP，不依赖受安全上下文限制的 API。只用自造数据。不得读取受限图、凭据、原中心私钥，不使用实机或新 VM。

单写允许 web/src/pages/ClientsPage.tsx、web/src/features/clients/ClientIdentityEditor.tsx 和本创建表单专用组件/局部样式及直接相关测试，必要本题源码许可。沿现有 API，公共 CSS、NodesPage 和 PM16 凭据接入归原 owner。文档可在本合同末补实际源码、差异、证据。PM 管理 README、Issue、PR、其余表单盘点、独验合入。跨界交直属 PM。无授权遗留债。

Worker 返回 detached commit 与可复跑材料。普通 LAN HTTP 生产嵌入页面自造对象，两宽 1440/390 打开、编辑、提交、刷新重读、重新创建，并从实际保存值核显示身份、认证及稳定统计键，保护数据。覆盖编辑已存对象后未改字段、原键保留以及创建结果与节点下发的区别。PM 另建独立中心/库与输入，由正常 UI 和独立持久读回验收。区间止于该结果实际交付或精确反证并交直属 PM。身份冲突、跨 owner、需业务删除或证明超出原界时复议。创建配置 Astra 6.2 medium，身份/认证与存储跨层需要判断。

## 管理员入口与源码采用

在「用户」清单点「创建用户」，填写显示邮箱。名称随邮箱的 @ 前部分更新，手动填写名称后以手填为准。「身份与协议设置」内可修改本次生成的 ID、VLESS UUID、HY2 认证与统计键。确认创建后可从清单选择该用户，进入「编辑用户身份」核对显示信息及遮盖的认证。保存身份会列出受影响的绑定节点，实际应用仍需单独下发。

1Panel 官方 `283ce138` 的 `frontend/src/views/host/ssh/ssh/certification/{index.vue,operate/index.vue}` 与 `frontend/src/components/drawer-pro/index.vue` 将清单入口、对象标题、正文、取消及提交分开。此处直接调用 XUI 的 NodeFormModal 与现有底栏、主按钮样式。3x-ui 固定 `2730e4d0` 的 `frontend/src/pages/clients/ClientFormModal.tsx` 在新建时分别生成 UUID 和 auth，现行 `01afd5ec` 仍分别生成。适配其 `frontend/src/utils/index.ts` 中 RandomUtil 的 HTTP UUIDv4 和小写字母数字随机序列，仅在打开新表单时产生初值。XUI 的显示邮箱由管理员填写，统计键单独生成。两项目的 GPLv3 全文沿用 web/src/LICENSE.1panel、web/src/LICENSE.3x-ui。

## Worker 实证与复跑

使用 Node 22.13 以上、项目 Go 工具链、Chromium 和 playwright-core。在工作树根执行，PLAYWRIGHT_MODULE 指定已安装包的 index.mjs 绝对路径，CHROME 指定对应 Chromium 可执行文件，LAN_IP 取本机普通内网地址，PORT 取空闲端口。

```sh
bash web/build-production.sh
node web/tests/ClientsPage.component.test.mjs
node web/tests/ClientIdentityEditor.component.test.mjs
node web/tests/client-form.production.mjs "$LAN_IP" "$PORT" 1440 390
```

脚本每次在本树 .local 下建立独立目录、配对密钥和 SQLite，启动本次构建的嵌入式 Controller，结束时关闭浏览器及进程。1440 和 390 各取消一次、创建两人：一人使用生成值，一人手填四项技术值；两人均刷新选回、只改名、保存后再刷新。用只读 SQL 将六字段与提交前浏览器中的预期逐项比较，并核编辑保留创建时间、遮盖的认证和原统计键。输出仅含宽度、计数、比对范围和本机目录。

最终同一构建在普通 HTTP 的 10.1.2.4:32381 完成双宽流程，浏览器 isSecureContext 均为 false。四个自造用户全部经上述六字段比对，两个取消均零写。两项组件回归均通过。最终自造库在本树 `.local/client-form-WOzlAF/controller.db`，本任止于交付单一提交，下一接续点为 PM15-2375 用独立中心、库及输入亲验。
