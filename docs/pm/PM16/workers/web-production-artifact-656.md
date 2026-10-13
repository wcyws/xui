# 生产Controller产物边界

从web目录运行 `./build-production.sh`：fresh npm ci/build → 清理PM00 generated staging并保留markers → 精确复制web/dist → staged index.html检查 → 构建真实cmd/xpanel-controller到ignored `web/xpanel-controller`。

成功必须留下确定路径的可执行产物；缺index必须在Go invocation前失败，并清除旧deterministic binary，避免误把旧产物当本次成功。运行时SPA已编译嵌入，不读取web/dist。

实现路径 `web/build-production.sh`与web/.gitignore；PM00拥有embed/command行为。PR #657记录stale-clean、精确asset diff、missing-index负例、保留binary及真实HTTP SPA200/API404/dashboard503/SIGTERM exit0证明通过。

生成物与node_modules均ignored，不提交Git。本说明不扩展到其他API、polling或Core实现。配置输入见 [PM00 runnable contract](../../PM00/workers/controller-runnable-config-startup-contract-640.md)。

当前Docker消费者由 integrating PM00-2032 沿原producer接入：固定Node22/Go1.25真实容器完整执行原脚本成功，CGO=0、新生成SPA后构建Controller；脚本无需修改。镜像运行与正常UI/外部Node/容器替换仍待本题独立验收，见[唯一任务](../../PM00/workers/controller-docker-deployment.md)和[部署说明](../../PM00/CONTROLLER_DEPLOYMENT.md)。原#657证明与Web producer ownership保持。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
