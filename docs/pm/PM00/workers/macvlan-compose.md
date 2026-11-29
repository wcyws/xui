# 从源码构建独立 LAN 中心并重建配对数据

[Worker #2320](https://github.com/wcyws/xui/issues/2320) 直属 [PM00-2318](https://github.com/wcyws/xui/issues/2318)。W00-2320 单写本结果。当前默认 Sol 6.2/max 适合已查明的部署适配，PM Astra/high 负责两源合成与现场。先从本树 docs/README.md 沿 Worker 路由；产品依据为 PRODUCT 的产品定义、Controller 运行、Controller 备份恢复与 Core 扩展，C00-F01～F06 的现运行约束见 [配置与启动](controller-runnable-config-startup-contract-640.md)。完整用户链及剩余 owner 见 [PM 入口](../README.md#当前任务--固定-compose-中文中心-2318)。

## 实现与交付

从本树根目录 docker compose build，再 up，配置父接口、子网、网关、确定可用的静态 IPv4、TZ，浏览器直接打开容器 IP:80 的生产中文 SPA。固定 linux/amd64 构建与官方 alpine:latest 的发行摘要，保留 .38 固定的 Xray 和各 sing-box 运行工具、清单和许可证。项目 ./data 绑定 /data，首次空目录准备一把持久原钥。已有数据缺钥提示恢复，保住原库；重建沿用相同配置/DB/key，原 codec 严格校验，原始密钥不展示、不进镜像。普通旧启动方式继续工作。现有 Dockerfile → web/build-production.sh、tools/release/controller/build-artifacts.sh → cmd/xpanel-controller → app.LoadControllerConfig、Open/Migrate/Build/Start、credentials codec 是真实链路。复用原 install.sh 空目录初始化/key 保护和 3x-ui 的 build/持久 bind，具体适配按源码决定。固定的 3x-ui 2730e4d 位于公共 reference_projects/MHSanaei__3x-ui。

允许修改根 compose.yaml、根 .env.example（确需时）、Dockerfile、.dockerignore、tools/release/controller/ 下本结果需要的 Compose 初装脚本，以及本任务文件的 Worker 交付章节。其他路径若实测为直接依赖，先说明具体 caller/cause 给 PM 调整。没有批准的业务删除或未完成债。只在分配的 detached 树和自建开发容器/隔离工作目录实施，不能使用 NAS、两台来宾或其他角色材料。给 PM 实际源码 SHA、部署前提、确切命令、观察值及证据边界；使用环境的构建或网络实差说明原命令和错误，有能继续的直接工作即继续。仅返回 detached commit，不建分支/PR。

本任到可交清的首段实现、开发端可行的构建与跨容器数据观察，或出现需直属 PM 处理的具体依赖为止；首项真实集成证据发送 checkpoint；交付或范围扩张时先报 PM，按原链处理续任/交回。提前反思信号为运行构建资产变化、需改中心持久配置权威或 NAS/共享现场权限。本任务不委派助手。

## PM 的独立验收

由 PM 指定实际项目目录及无冲突的地址，亲自从固定源码构建，在独立 LAN 浏览器记录中文页面、实际访问地址和容器身份；用隔离的真实页面输入保存原配置、Node 与可解密的凭据，用新容器和全新浏览器回读并发起真实只读节点操作。记录项目绑定、容器更替、原身份与操作结果，凭据和恢复材料留受限处。首次证据即发 checkpoint。首次自动接入和认证收紧、编辑、正常备份恢复、手动高级工具、双核真实配置/代理及最终发行继续归 PM00-2318。
