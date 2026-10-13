# 生产Controller产物边界

从web目录运行 `./build-production.sh`：fresh npm ci/build → 清理PM00 generated staging并保留markers → 精确复制web/dist → staged index.html检查 → 构建真实cmd/xpanel-controller到ignored `web/xpanel-controller`。

成功必须留下确定路径的可执行产物；缺index必须在Go invocation前失败，并清除旧deterministic binary，避免误把旧产物当本次成功。运行时SPA已编译嵌入，不读取web/dist。

实现路径 `web/build-production.sh`与web/.gitignore；PM00拥有embed/command行为。PR #657记录stale-clean、精确asset diff、missing-index负例、保留binary及真实HTTP SPA200/API404/dashboard503/SIGTERM exit0证明通过。

生成物与node_modules均ignored，不提交Git。本说明不扩展到其他API、polling或Core实现。配置输入见 [PM00 runnable contract](../../PM00/workers/controller-runnable-config-startup-contract-640.md)。

当前Docker消费者由 integrating PM00-2032 沿原producer交付：固定Node22.23.3/npm10.9.9/Go1.25.14真实容器两次完整执行原脚本，CGO=0、fresh SPA后构建Controller，最终镜像 `xui-controller:2033-b43c6f15` 新增层只有CA与新binary；脚本无需修改。PM独立实际save/load/run、正常LAN UI/API与原SSH外部Node、同DB-key新容器回读/继续控制和原Task不重放、key/TLS失败/恢复及同binary直接Linux/SIGTERM通过。见[唯一任务](../../PM00/workers/controller-docker-deployment.md)和[部署说明](../../PM00/CONTROLLER_DEPLOYMENT.md)的精确身份/原件/网络限制。原#657证明与Web producer ownership保持。

旧#657验证只对应其原交付版本；上述#2032为新的Docker实际消费及PM独立亲验，未重跑旧accepted矩阵。当前分工和产品语义见 [PM README](../README.md)。
