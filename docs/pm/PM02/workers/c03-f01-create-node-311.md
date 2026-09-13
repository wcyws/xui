# C03-F01 CreateNode

CreateNodeInput{Alias,Host,Port,Credential} 校验后生成一次本地 opaque Node ID，映射为 Node{Alias,Host,SSHPort,CredentialID}，对 NodeCreatorRepository.Create(ctx,Node) 调用一次，原样返回 repository Node。timestamp/FK/persistence 由 C01-F06 负责。

空/首尾空白 alias/host/credential、port不在1..65535、nil context 在 ID/repository 前停止。Issue 要求的 nil/typed-nil repository 和 missing ID generator controlled stop 被最终修正保留；不增加 nil receiver、generated-ID content fallback、error-string scanning 或 shared ID abstraction。ID/repository ordinary error 保持 exact identity，失败 zero Node；NODE_CREATED 只含 opaque identity metadata。

验证来源：最终修正 `84d3655542256008ea3486a67d07425d2c91657d` 恢复被前轮误删的 dependency stop。fake repository 证明 stop/call order/count；真实 OpenControllerDB→migrations→credential Create→C03-F01→C01-F06→close/reopen→C01-F07 通过，focused nodes/store/app tests 通过。

交付来源：[PR #312](https://github.com/wcyws/xui/pull/312)。
