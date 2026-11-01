# VLESS TCP Sudoku normal proof

Run from the assigned worktree. The input, complete literal expected configurations, two Client identities, DB key, binary upload and expected download must be sealed independently before `build`. Resolve only certificate paths, fresh leaf pin and existing typed Document wire before any UI Save. Keep secrets and all receipts under `.local/vless-tcp-sudoku-native/`.

Install the unchanged `web/package-lock.json` dependencies in a private copy of `web/` at `.local/vless-tcp-sudoku-native/deps/web`; install `playwright@1.64.0` at `deps/browser`. Supply the official Xray 26.7.28 binary at `deps/xray` with SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`. No shared Reference change or production dependency is needed.

```sh
node tools/vless-tcp-sudoku-proof/run.mjs build INPUT EXPECTED NEW_PRIVATE_ROOT PROVIDER
node tools/vless-tcp-sudoku-proof/run.mjs run INPUT EXPECTED SAME_PRIVATE_ROOT PROVIDER
```

`build` builds fresh prepare, Node CLI, Agent and Controller from the current source and embeds the unchanged SPA through a private Go asset overlay. It seals source, binaries, resolved Document and complete expected configurations. `run` verifies that same build, then fresh-checks/reserves `/opt/w15-2215-maple-normal-r3` on the supplied host, using the new local root `.local/vless-tcp-sudoku-native/normal-next-r3`. It uses strict original SSH key/known-hosts/ECDSA settings, separately exercises normal product trust, and preserves original target files, keys and actual listener owner PIDs. The new Agent uses the canonical socket and ordinary system manager.

The normal SPA edits TCP mask settings from `{}`, Submit/Save, stops/reopens the same Controller DB/key in a new process and browser, rereads the complete document/form and compiles, explicitly Pushes and verifies the actual Task/revision/six-stage receipt. Clients preview and download consume the same single response; official Core consumes original Blob/ZIP entry bytes. Marker input and reply use independent sealed binary files. A control changes only the mask password; restoration consumes the unchanged original Blob. Source Y is saved without Push, followed by another restart/reread/compile and history/current export checks. Raw/Base64 stay unavailable, current disabled Binding stays blocked, manual port/SNI is explicit, and mixed native/raw ZIP is null.

Original failures, command statuses/signals, HTTP envelopes, PID/boot observations, payloads and before/control/restore receipts stay in the private root. Important Agent errors or unknown remote control stop dependencies. Cleanup restores original target bytes/metadata and leaves the evidence root intact. A config test or runner exit alone is insufficient; inspect the original Task, HTTP, Blob, exact bidirectional files and restoration receipts. Worker proof does not replace PM acceptance, independent WS proof, or final Docker/LAN/public deployment responsibility.

Source reuse: existing XUI public VLESS projection and same-package Sudoku validator; fixed Core `5ca6f4b7` Sudoku declaration/Build and TCP classic/packed directions; current `0afec660` comparison does not upgrade Core. Existing HY2/static proof sources supply only normal browser, process, provision and restoration control semantics; their runners/builds/fixtures/receipts are not imported. The predeclared source Freedom rule allows only the chosen loopback TCP marker.

# 有界 SSH 前置诊断

`ssh-diagnose.mjs` 复用本题 Controller/原 SPA 和真实同DB SSH provider，仅运行显式 SSH 前置循环；不调用 normal-native setup。输入为 Controller binary、原 fixture 目录、全新私有 root、既有 sup3348 provider 文件。原 fixture 的 DB/key 精确复制后使用正常凭据 PATCH，保默认 polling；不输出私钥或凭据请求。Browser deps 从原 fixture 同级 `deps/browser` 读取，调用 CWD 只决定原 root guard。

```sh
node tools/vless-tcp-sudoku-proof/ssh-diagnose.mjs "$SSH_CONTROLLER" "$SSH_FIXTURE" "$SSH_NEW_ROOT" "$SSH_PROVIDER"
```

全新 root 必须位于本任 `.local/vless-tcp-sudoku-native/ssh-diagnosis-successor/` 下。最多三次显式请求：至多一次正常 UI 信任确认，之后必须独立 fresh；只有两次实际 HTTP200/auth+command=true 才判 HTTP 循环 green。HTTP/请求ID、正常错误、前后必要现场 metadata 与本地控制分别保存，green 不表示完整产品完成或现场未观测状态不变。

本任诊断插入只存在新私料 `source-r2/overlay.json` 的 Node Close/Run 返回观察与 handler 请求ID关联；插入点/diff/hash/build seal 同址保存。它直接调用现生产 provider，记录安全 type/code/op/phase 与 `errors.Is` 已确认 sentinel，不格式化错误文本。该诊断构建不能代替无插入的正常 Controller/原 UI 恢复证明。

本任 `diagnostic-r3` 两次真实请求均200且各自精确关联 Close/三个固定命令成功，旧 a8d533 HTTP500 未复现、typed cause 仍未知。`diagnostic-r1` 本地 resource 字段断言失败发生在任何远端/DB复制/HTTP前；`diagnostic-r2` 的空内部请求ID与缺 after 限制原样保留。结论、原件和所测保全范围取新私料 `diagnosis-checkpoint.json`，不能从新成功补写旧失败原因或声称已恢复。

按 PM `pm2214-ssh-normal-checkpoint-owner`，本任只交最小材料；PM 为唯一下一现场 writer，用原无诊断插入 Controller 亲取当前正常 SSH 前置 checkpoint。原 500 未覆盖的最终 Handle/ctx/writer 分支仍未排除，当前正常成功本身不能证明旧原因或失败条件已解除。
