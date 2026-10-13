# C29-F13 — SystemPage(nodeID)

- PM：PM16；tracking [#5](https://github.com/wcyws/xui/issues/5)；Worker Issue [#1094](https://github.com/wcyws/xui/issues/1094)
- 原交付 branch：`pm16/C29-F13-system-page`；source base：`09059a7476a74d70a049ba96361c72664398b184`；PR target：`main`

## 目标与合同

把 production `/system` 占位页替换为可用内核只读展示。页面先通过既有 `listNodes()` 获取持久 Node 列表并要求用户明确选择 Node；未选择时不请求内核。每次选择变化或手动 Refresh，恰好一次 bodyless/queryless `GET /api/v1/nodes/{encodeURIComponent(nodeID)}/system/kernels`。

成功响应按 backend 顺序显示且仅显示 `name`、`version`、`architecture`；合法空数组显示明确空状态。loading、backend error、network failure、非法 JSON/envelope/row 都必须可见；合法 backend error 的 `code`、`message`、`request_id`、可选 `details` 沿既有 structured error boundary 保留。production 默认仍为同源 REST；mock 仅允许显式 dev/test/demo 注入，无 fallback。

调用与数据链：`SystemPage → useNodes/restApiClient.listNodes → GET /api/v1/nodes`；选择或刷新后 `SystemPage → useAvailableKernels/restApiClient.listAvailableKernels → GET /api/v1/nodes/{encoded-id}/system/kernels → C02-F50 → C25-F04 → C05-F04`。

## 原交付实现路径

下列为原交付路径；其中 `web/README.md` 已迁为 [WEB](../WEB.md)。

- `web/src/api/types.ts`
- `web/src/api/ApiClient.ts`
- `web/src/api/restApiClient.ts`
- `web/src/api/unavailableApiClient.ts`
- `web/src/api/mockApiClient.ts`
- `web/src/hooks/useApiData.ts`
- `web/src/pages/SystemPage.tsx`
- `web/src/pages/index.ts`
- `web/src/App.tsx`
- `web/src/styles.css`
- `web/tests/restApiClient.contract.test.mjs`
- `web/tests/SystemPage.component.test.mjs`
- `web/README.md`
- `docs/pm/PM16/README.md`
- `docs/pm/PM16/workers/c29-f13-system-page.md`

## 范围与剩余目标

原#1095交付只包含可用内核只读展示，原合同与下方验证历史保持。当前 [PM13 #2020](../../PM13/workers/apt-update.md#pm独立验收与交付) 已在正常System增加明确持久Node的显式固定apt索引刷新、202queued九字段Task及原Tasks链接；pending防重复、Node/API迟到隔离与unknown不重试，真实双流/结果及同库重开由原Tasks消费。原kernel选择/Refresh仍独立GET。后续[#2022](../../PM13/workers/kernel-install.md#pm-独立验收与收口)已接当前source/Node/list准确三字段选择与影响最终确认→原POST/202 node.kernel.install→共享SSH真apt/dpkg→原Tasks/同库回看；取消零POST、两种POST局部pending到真实settle与Node/API/list/选择/unmount迟到隔离。真apt0且精确dpkg installed只证明包安装，必要依赖/initramfs/hooks可能更新启动材料，未显式换默认或重启。独立[#2024](../../PM13/workers/kernel-default.md#worker-交付与-pm-验收)补正常System实际installed/image/有效GRUB菜单与默认来源读取，准确full ID/snapshot选择/当前default与next/prev/saved影响确认→原202Task/共享SSH标准配置生成及有效回读→原Tasks、显式真实GET与同DB-key重开；apt/install/default/reboot/upgrade五种POST局部pending到真实settle、来源/Node含ABA/列表选择/unmount迟到隔离和取消零POST。env/其它菜单参数保持，next_entry仍优先一次；设置只证持久默认，不等于重启或运行目标。PM独立Bookworm50→47/新Node-DBkey亲验成功、另一节点write2失败/默认保持、SQL-SSE-DOM/17表及远端字节保全已核，原#1095/#2020/#2022证明不扩写。独立[#2026](../../PM13/workers/node-reboot.md)已闭合明确Node/影响确认→一次bodyless202/标准SSH reboot→300秒有界只读恢复→不同boot_id及同boot完整SystemInfo/原Tasks，同DB-key新Controller-browser和PM用户VM53→52、真实拒绝/延迟unknown及全中心/节点保全见唯一task，原#1095历史不扩写。接受/断连/SSH恢复不足，新kernel与default-next-prev分列，不推Coreready。优化、任意命令及独立Node IPC仍后继；无应用retry/cache或production mock fallback，索引刷新不代表完整System完成。 [#2035](../../PM13/workers/system-upgrade.md)明确Node与初始空的upgrade/dist-upgrade选择/最终影响确认→原202/Task/共享SSH标准apt→真实dpkg前后变化与有来源kernel提示；取消零POST、mode/Refresh/来源换代隔离，不自动索引刷新/重启或重放。新生产证明取该任务，不扩原#1095历史。

## 原 Worker 证据（2026-09-06）

以下构建、contract/component 结果仅对应原交付版本，本轮没有运行产品测试或浏览器。

- Fresh frozen task head：`515981e2e54665a5b70d291aeee7050d8f474f2d`；task source base：`09059a7476a74d70a049ba96361c72664398b184`（`origin/main`）。两者分别表示冻结任务起点与源基线，不是同一 commit。
- 原 handoff head：`6edaf639631624d523f6c989372942fed46ddc01`；不是当前分支或合并 head。
- 实现链：`SystemPage → useNodes → ApiClient.listNodes → restApiClient.listNodes → GET /api/v1/nodes`；明确选择或 Refresh 后 `SystemPage → useAvailableKernels → ApiClient.listAvailableKernels → restApiClient.listAvailableKernels → GET /api/v1/nodes/{encodeURIComponent(nodeID)}/system/kernels`。生产 `ApiProvider` 仍默认 REST，无 mock fallback；页面仅有只读 Refresh，无安装、升级、重启或命令按钮。
- Exact implementation commit：`af4a0b1cfda5ef89dffcd4c10feb9bf43c46a9d9`；唯一 PR：[#1095](https://github.com/wcyws/xui/pull/1095)，目标 `main`，已关联 Worker Issue #1094 与 PM tracking #5；现已合并，merge SHA `a96f911e4d42df0331f0e1a5d91b3b5c6d228037`（本轮 fresh GitHub 核验为 MERGED）。
- 验证：`npm ci`、`npm run typecheck`、`npm run build`、`node tests/restApiClient.contract.test.mjs`、`node tests/SystemPage.component.test.mjs`、`git diff --check` 与 changed-path allowlist audit 均通过。component test 覆盖 SSR loading/empty/error/success 视图，并记录 SSR 未选择时零 kernel 请求。SSR 不执行 useEffect，不能替代浏览器选择/Refresh 请求次数验证；未选择短路另有源码 guard，单次 encoded GET 有 REST contract 证据。原交付未做真实浏览器事件 smoke，未引入 browser test dependency。本子集遗留项：无。

当前REST、固定apt Task与旧rich Task边界见 [WEB](../WEB.md#api-boundary)，领域目标见 [PM16 README](../README.md)；#2020和[#2022内核包安装](../../PM13/workers/kernel-install.md#pm-独立验收与收口)的真实运行/独立验收不借用上方原#1095的SSR证明。
