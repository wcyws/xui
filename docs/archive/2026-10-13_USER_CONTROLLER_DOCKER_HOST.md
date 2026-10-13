# 2026-10-13 用户提供中心 Docker 宿主及写入边界

本页保存用户原始表达；当前资源约定见 [USER_REQUIREMENTS](../user/USER_REQUIREMENTS.md#文档与事实边界)，本题部署与运行范围见 [#2032](https://github.com/wcyws/xui/issues/2032)。

以下仅遮蔽密码，其余保持用户原文。完整原文与连接凭据只保存在本机 Git 忽略、权限 `0600` 的 `/work/xui/.local/user-resources/controller-docker-host-2032.json`，不进入 Git/GitHub、Docker context/image 或普通报告。

> 现在对你进行危险授权, 你可以登录 10.1.2.3(宿主机) 用户wcyws 密码[已遮蔽], 有sudo权限, 你可以进入/volume2/docker/test/ 进行新容器的构建. 请牢记你只能修改test目录下的任意内容, 但是严禁修改宿主机的其他地方内容, 读取可以

宿主授权仅覆盖 `/volume2/docker/test/` 内写入，其他宿主位置只读；sudo 不扩大该范围。用户另行授予 Node 测试 VM `10.1.2.22` 的任意用途及破坏性操作权限，不能套用到此宿主。原文来源与边界分别保留，见 [Node 测试 VM 原文](2026-10-12_USER_NODE_TEST_VM.md)。
