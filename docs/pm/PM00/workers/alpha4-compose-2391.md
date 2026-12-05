# Alpha.4 单文件安装输入

[Worker #2391](https://github.com/wcyws/xui/issues/2391) 由 [PM00 #2389](https://github.com/wcyws/xui/issues/2389) 管理，合入 [同一 PR #2390](https://github.com/wcyws/xui/pull/2390)。实现仅两处：根 Dockerfile 的官方 Alpine 发行时固定来源，以及 docker-compose.yaml 的 alpha.4 镜像标签、预编译包 URL。真实消费者是绿联官方 Docker 与独立 Docker 环境。原默认值、中文说明、macvlan、完整 data 挂载和启动入口按 [PRODUCT](../../../core/PRODUCT.md#controller-运行与交付裁决)。采用上一版的 Compose 和 Dockerfile；核 Docker Hub 官方 index 与 linux/amd64 manifest、层摘要及 rootfs 版本，再给出本次实际来源版本。旧包内核心工具仅在来源字节和安装合同仍相符时复用。

W00-2391 在 assigned detached 树工作（工具临时材料限本树 .local），不访问用户现场或 PM 私有材料。核正常用户默认解析、空目录安装前提、URL/标签一致与 Alpine 来源，提供可复用的真实层和装配命令。PM 取得含 #2374/#2375 的固定产品源码后独立编译、核标签与实际字节、实装和发布。最终发行输入须和固定产品一并验证。PM 负责唯一发行与现场，Worker 不发版。初始默认 gpt-6.2-sol/max，可验收结果和允许路径已确定。
