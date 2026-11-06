# VLESS ordered TCP mask proof

Run from the assigned worktree under the current #2230 VM23 single-writer grant. Use a new local root and the remote root from that grant. The runner reuses the tracked `vless-tcp-header-custom-proof` typed seed, production Controller with embedded SPA, SSH trust, CLI bootstrap, explicit Push and Blob/ZIP flow.

- INPUT uses `xui-vless-tcp-mask-chain-proof/v1` with the prior input fields and `wrong_order_swap`, two zero-based indices of different TCP members in X. Author both complete sources and the two Client identities before the run.
- EXPECTED uses `xui-vless-tcp-mask-chain-oracle/v1`. Supply the three complete native literals `applied_x`, `zip_x`, `saved_y`, the two fourteen-field `compile.x/y` literals and the byte counts and SHA256 of `upload.bin` and `expected-download.bin` beside INPUT. The runner substitutes only declared certificate, key and leaf pin tokens and compares numbers losslessly.
- RESOURCE uses `xui-vless-tcp-mask-chain-resource/v1`. Use the current restricted resource from the task owner. It supplies the writer, remote root, ports, machine and boot IDs, custody manifest hash and dedicated SSH key and host pin references with hashes. A run requires the PM-prepared absent canonical state and free ports. The prior custody and SSH state stay in place.

Prepare this worktree's private `.local/vless-tcp-mask-chain/deps/` with the tracked `web` tree and its locked `npm ci`, `playwright@1.64.0` installed under `deps/browser`, and `/usr/bin/google-chrome`. Put the official Xray `26.7.28/5ca6f4b` executable at `deps/xray` with SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`. Commit the sources before building so they enter the source seal.

```sh
node tools/vless-tcp-mask-chain-proof/run.mjs build INPUT EXPECTED NEW_ROOT RESOURCE
node tools/vless-tcp-mask-chain-proof/run.mjs run INPUT EXPECTED NEW_ROOT RESOURCE
```

Build creates NEW_ROOT below `.local/vless-tcp-mask-chain/`, seals the exact source, binary, input and oracle, and performs no VM writes. Run uses that same sealed root once. It runs normal Save X through the ordered FinalMask controls, reopens the same DB/key in a fresh Controller and browser profile, checks the full Compile and explicit Push Task/Node readback, and consumes the original Clients Blob and second original ZIP file with the fixed Core. Both ZIP entries are checked against the same response and their pre-authored literals.

The X/Y fixture uses a typed Freedom `final_rules` allow for the exact marker TCP destination `127.0.0.1/32` and supplied marker port. Include this exact `finalRules` entry in the Compile literals. The fixed Core otherwise blocks the private marker destination under its default rule.

The finite wrong-order control swaps only the two declared members in a copy, then restores from the unchanged Blob. Save-only Y checks the saved source and historical applied X, and consumes the historical applied X file again, followed by Binding, raw/Base64 and mixed ZIP diagnostics. The evidence records process exits, exact payload bytes and the request window. Results apply to the supplied input and fixed Core, including the tested loopback path and explicit leaf pin.

Cleanup stops the owned Controller, browser, consumers, marker and canonical Agent/Core, retains all original evidence and verifies released ports and the custody manifest. The PM owns disposition of the stopped canonical installation and restoration of the prior canonical state. For unknown SSH or Push outcomes, inspect the original receipt, process and revision before taking another action.

The runner writes `integration-checkpoint.json` when the first original Blob has transferred both payloads. The first-match receipt, later ZIP/negative/restore results, and final control receipts remain individually readable. The operator reports checkpoints and returns the grant through the Role mailbox.
