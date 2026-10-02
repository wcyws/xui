# PM08 当前能力计划

目标 [#1779](https://github.com/wcyws/xui/issues/1779)：交付真实 `xnode deploy apply --json` 生产入口与成功/失败结果回传。

已冻结并实现 [一个内聚结果](workers/node-deploy-entry-1779.md)：真实 CLI→Agent→同库/官方 Core Apply、同次私有接收、共享串行窗口、候选/恢复部分报告与整体失败运输。唯一 Worker 沿原 detached 树交付；checker 的 confdir 反证由 PM 原位修正为冻结 v2。

PM 独立审实际调用与允许路径，并在集成树亲验成功、checker 拒绝保持旧状态、真实部分失败/恢复、两个真实请求的窗口和接收原字节，聚焦既有行为通过。代码、领域/API/catalog 与直接调用边由同一 [PR #1782](https://github.com/wcyws/xui/pull/1782) 交付；[领域 current](README.md#生产入口与-pm07-消费) 给 PM07 精确入口、DTO、失败和 unknown 边界。

产品合并、目标关闭、Worker 独立验收/自然终态/归档及本任务资源回收的精确回执归 [#1779](https://github.com/wcyws/xui/issues/1779) / [tracking #41](https://github.com/wcyws/xui/issues/41)，不在本计划复制逐轮元数据。整个能力目标与收口完成后向 Supervisor delivered，本轮随后由用户手动交接，不自动派中心 Push 或继任目标。

不包含中心编排、compiler、Web、Bootstrap writer、日常周期/证书或通用清理；无新增未完成债。模型与生命周期只取 DELIVERY，不继承旧停令或历史测试矩阵。
