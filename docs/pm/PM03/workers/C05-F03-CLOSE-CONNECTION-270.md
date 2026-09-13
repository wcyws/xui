# C05-F03 CloseConnection

输入：exact non-empty/untrimmed Node ID；输出error。ConnectionManager在并发保护内摘除对应cached `*SSHConnection`，释放保护后调用幂等Close。

missing/repeated/concurrent Close成功；同一连接最多一次底层Close，相邻Node不受影响。Close失败保留cause，连接仍保持evicted，不回池。

实现路径：`internal/controller/sshtransport/manager.go`。不包含pool publish、Dial、trust、keepalive、credential事件映射或whole-pool shutdown；不能据本接口声明连接失效全链完成。

必要证明：focused tests证明exact target、邻节点隔离、重复/并发、cause与permanent eviction。交付PR #294，merge `8979f8e0952d31efb235650496152ed2114d66f2`记录 `go test -count=1 ./internal/controller/sshtransport`通过。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
