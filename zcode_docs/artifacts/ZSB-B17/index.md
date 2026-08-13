# ZSB-B17 — xnode static command and flag index

- **Task:** `ZSB-B17` (Issue #358)
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Package:** `cmd/xnode`

## Source files (read-only, anchored to source base)

| path | git blob sha1 | lines |
|---|---|---|
| `cmd/xnode/bootstrap.go` | `180818ca1d2b0ea0b50d0a914bb435a4e693e13e` | 151 |
| `cmd/xnode/version.go` | `6000fa7a651145993ea9c7a48f61d8ccca783831` | 84 |

## Dispatch table (`run()` switch)

Each row is one `case` clause. The first literal is the canonical command name; the rest are aliases. Handlers are parsed from the case body (return-call / expr).

| canonical | aliases | handler | kind | file:line |
|---|---|---|---|---|
| `version` | `-v`, `--version` | `fmt.Fprintln(stdout, "xnode", xnodeVersion)` | expr | `cmd/xnode/version.go:54` |
| `help` | `-h`, `--help` | `printUsage(stdout)` | expr | `cmd/xnode/version.go:57` |
| `detect` | — | `cmdDetect(args[1:])` | return-call | `cmd/xnode/version.go:60` |
| `init` | — | `cmdInit(args[1:])` | return-call | `cmd/xnode/version.go:62` |
| `bootstrap` | — | `cmdBootstrap(args[1:])` | return-call | `cmd/xnode/version.go:64` |
| `upgrade` | — | `cmdUpgrade(args[1:])` | return-call | `cmd/xnode/version.go:66` |

## Commands

### `version`

- dispatch: `cmd/xnode/version.go:54` · handler: `` · source: run() dispatch case
- aliases: `-v`, `--version`
- flagset: none (no flags registered)

### `help`

- dispatch: `cmd/xnode/version.go:57` · handler: `printUsage` · source: run() dispatch case
- aliases: `-h`, `--help`
- flagset: none (no flags registered)

### `detect`

- dispatch: `cmd/xnode/version.go:60` · handler: `cmdDetect` · source: run() dispatch case
- flagset: `detect` (literal name) at `cmd/xnode/bootstrap.go:18`

### `init`

- dispatch: `cmd/xnode/version.go:62` · handler: `cmdInit` · source: run() dispatch case
- flagset: dynamic-named (`command`) at `cmd/xnode/bootstrap.go:58`; runtime names: `bootstrap|init`

| flag | type | default | required | usage | file:line |
|---|---|---|---|---|---|
| `-agent-binary` | string | `""` |   | source xnode-agent binary to install | `cmd/xnode/bootstrap.go:60` |
| `-service-user` | string | `""` |   | systemd unit User (defaults to xui) | `cmd/xnode/bootstrap.go:61` |
| `-uds-socket` | string | `""` |   | agent UDS path (defaults to /run/xui/agent.sock) | `cmd/xnode/bootstrap.go:62` |
| `-dry-run` | bool | `false` |   | write units but skip the daemon-reload (smoke) | `cmd/xnode/bootstrap.go:63` |
| `-node-id` | string | `""` |   | authoritative exact Node ID (required) | `cmd/xnode/bootstrap.go:64` |
| `-state-db` | string | `""` |   | state database path (defaults to <var>/state.db) | `cmd/xnode/bootstrap.go:65` |
| `-root` | string | `""` |   | layout root override (defaults to /) | `cmd/xnode/bootstrap.go:66` |
| `-json` | bool | `false` |   | print only the InitResult JSON | `cmd/xnode/bootstrap.go:67` |

### `bootstrap`

- dispatch: `cmd/xnode/version.go:64` · handler: `cmdBootstrap` · source: run() dispatch case
- flagset: dynamic-named (`command`) at `cmd/xnode/bootstrap.go:58`; runtime names: `bootstrap|init`

| flag | type | default | required | usage | file:line |
|---|---|---|---|---|---|
| `-agent-binary` | string | `""` |   | source xnode-agent binary to install | `cmd/xnode/bootstrap.go:60` |
| `-service-user` | string | `""` |   | systemd unit User (defaults to xui) | `cmd/xnode/bootstrap.go:61` |
| `-uds-socket` | string | `""` |   | agent UDS path (defaults to /run/xui/agent.sock) | `cmd/xnode/bootstrap.go:62` |
| `-dry-run` | bool | `false` |   | write units but skip the daemon-reload (smoke) | `cmd/xnode/bootstrap.go:63` |
| `-node-id` | string | `""` |   | authoritative exact Node ID (required) | `cmd/xnode/bootstrap.go:64` |
| `-state-db` | string | `""` |   | state database path (defaults to <var>/state.db) | `cmd/xnode/bootstrap.go:65` |
| `-root` | string | `""` |   | layout root override (defaults to /) | `cmd/xnode/bootstrap.go:66` |
| `-json` | bool | `false` |   | print only the InitResult JSON | `cmd/xnode/bootstrap.go:67` |

### `upgrade`

- dispatch: `cmd/xnode/version.go:66` · handler: `cmdUpgrade` · source: run() dispatch case
- flagset: `upgrade` (literal name) at `cmd/xnode/bootstrap.go:84`

| flag | type | default | required | usage | file:line |
|---|---|---|---|---|---|
| `-agent-binary` | string | `""` | yes | new xnode-agent binary to upgrade to | `cmd/xnode/bootstrap.go:85` |

## All flag registrations (literal)

| flagset | flag | type | default | usage | file:line |
|---|---|---|---|---|---|
| `shared:bootstrap|init` | `-agent-binary` | string | `""` | source xnode-agent binary to install | `cmd/xnode/bootstrap.go:60` |
| `shared:bootstrap|init` | `-service-user` | string | `""` | systemd unit User (defaults to xui) | `cmd/xnode/bootstrap.go:61` |
| `shared:bootstrap|init` | `-uds-socket` | string | `""` | agent UDS path (defaults to /run/xui/agent.sock) | `cmd/xnode/bootstrap.go:62` |
| `shared:bootstrap|init` | `-dry-run` | bool | `false` | write units but skip the daemon-reload (smoke) | `cmd/xnode/bootstrap.go:63` |
| `shared:bootstrap|init` | `-node-id` | string | `""` | authoritative exact Node ID (required) | `cmd/xnode/bootstrap.go:64` |
| `shared:bootstrap|init` | `-state-db` | string | `""` | state database path (defaults to <var>/state.db) | `cmd/xnode/bootstrap.go:65` |
| `shared:bootstrap|init` | `-root` | string | `""` | layout root override (defaults to /) | `cmd/xnode/bootstrap.go:66` |
| `shared:bootstrap|init` | `-json` | bool | `false` | print only the InitResult JSON | `cmd/xnode/bootstrap.go:67` |
| `upgrade` | `-agent-binary` | string | `""` | new xnode-agent binary to upgrade to | `cmd/xnode/bootstrap.go:85` |

## Flag sets

| name | kind | file:line | runtime names |
|---|---|---|---|
| `detect` | literal | `cmd/xnode/bootstrap.go:18` | `` |
| `<command>` | dynamic | `cmd/xnode/bootstrap.go:58` | `bootstrap|init` |
| `upgrade` | literal | `cmd/xnode/bootstrap.go:84` | `` |

## Version default

- `var xnodeVersion = "0.0.0-dev"` at `cmd/xnode/version.go:30` — build-time constant overridden via -ldflags; default carries dev marker

## Help text (printUsage literal)

Raw string literal at `cmd/xnode/version.go:74`:

```
usage: xnode <command> [flags]

commands:
  version                print the xnode version
  detect                 detect and print the node environment (read-only)
  init                   initialize the node and persist its exact identity
  bootstrap              compatibility alias for init
  upgrade                atomically upgrade the installed agent binary
  help                   show this help
```

## Dynamic / non-literal values (explicit)

- `init` and `bootstrap` share one flagset whose name is the `command` parameter of `parseInitConfig`; it is **not** a string literal. Runtime values are derived from the `cmdInitNamed("init"/"bootstrap", ...)` call literals.
- `xnodeVersion` is a build-time constant overridden via `-ldflags`; the recorded default `0.0.0-dev` is the in-source default, not a public contract.
- Command output values (detected environment, generated node IDs, etc.) are dynamic and intentionally **not** indexed; this index records only static literals.
