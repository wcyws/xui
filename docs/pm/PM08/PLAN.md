# PM08 当前能力计划

目标 [#1779](https://github.com/wcyws/xui/issues/1779)：交付真实 `xnode deploy apply --json` 生产入口与成功/失败结果回传。

1. PM 已核入口缺口、同库 providers、Xray/service 来源及失败运输；冻结 [一个内聚结果](workers/node-deploy-entry-1779.md)。
2. 唯一正式 Worker 在分配的 detached 工作树实现入口、串行窗口、同次接收、真实 Core 绑定与部分结果运输，小步验证提交。
3. PM 在唯一产品分支独立审 exact head/diff/真实调用链，亲验 CLI→Agent→官方 Core 的关键成功、前置拒绝、部分失败与两请求窗口；同 PR 补齐领域/API/catalog。
4. 合并、关闭目标 Issue、更新 tracking/current、验收并归档 Worker，回收本任务干净资源，向 PM07 交接精确入口、DTO、失败与 unknown 边界。整个目标完成才向 Supervisor delivered。

不包含中心编排、compiler、Web、Bootstrap writer、日常周期/证书或通用清理；无新增未完成债。模型与生命周期只取 DELIVERY，不继承旧停令或历史测试矩阵。
