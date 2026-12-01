# 2026-12-01 用户关于 alpha 发行与一键安装的原话

原话见 [#2337](https://github.com/wcyws/xui/issues/2337)，主管入口为 [#1403](https://github.com/wcyws/xui/issues/1403)。

> release不要给一堆乱七八糟的, 一个版本就是一个release, 这是测试版本就是alpha, 正式版本直接版本号, 另外release里面的东西应该较为简单, 除了源码, 目前我们应该是一键安装. 有两种方法, 我主要使用compose, 所以我下载docker-compose.yaml(绿联NAS的标准形式, 你可以看看其他容器), 在NAS里面一键启动就行, 至于怎么配置, 直接放compose就行了, 默认给一份配置, 给说明.  另一种安装就是标准的install脚本, 可以在已经build好, 或者物理机/虚拟机运行, install脚本的前面写好配置变量, 用户直接改了就能安装(默认给一套, 给说明, 和compose一样). 如果install脚本你要花大力气, 增加很多工作量, 就可以先放弃.  另外容器, hostname, 等等, 都叫xui, 不要其他名字
