# ptree-dns

ptree-dns renders a Linux process tree from /proc. It filters branches by a case-insensitive process name and limits how far below the chosen root the walk goes.

## Quick start

```sh
git clone https://github.com/upaya-ovca/ptree-dns.git
cd ptree-dns
go build -o ptree .
sudo ./ptree --name named --depth 3
```

The `--name` filter keeps matching processes, their descendants, and the ancestors needed to show where they sit. `--depth` counts edges below the root; `0` means unlimited.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--name` | empty | Case-insensitive substring matched against process names. Empty keeps every process. |
| `--depth` | `0` | Maximum edges below the root. `0` disables the limit. |
| `--root` | `1` | PID to use as the top of the rendered tree. |
| `--listen` | empty | Serve the rendered tree at `/tree` on the given `host:port` instead of printing it. |

## Sample output

```text
systemd (1)
├─ named (842)
│  └─ named (901)
├─ coredns (1103)
└─ sshd (1200)
```

With `--name named --depth 3`, the `coredns` and `sshd` branches are dropped because neither contains a matching name within the depth limit.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Tree rendered successfully or HTTP server started. |
| `1` | `/proc` could not be read, the root PID was missing, or the server failed. |
| `2` | Invalid flag value, such as a negative depth or non-positive root PID. |

## Tests

```sh
go test ./...
```

Tests use synthetic process nodes and a temporary `status` file, so they do not depend on the host process table. The scanner only reads `/proc/<pid>/status`; it does not use cgo or external modules.

## Limits

This tool is Linux-specific. It reads the process table once at startup, so the HTTP view shows that snapshot rather than live updates. Process names are truncated by the kernel to the usual comm length in some kernels; matching uses the value reported by `status`.
