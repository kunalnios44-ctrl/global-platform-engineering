# Svarga Mesh Core — Live Proof of Work

This document records what can be inspected in the repository at the current revision. It is an evidence index, not a claim that the project is complete or production-ready.

## Development environment

- Development was carried out on an Android device using Termux.
- Go toolchain used during this work: Go 1.26.4.
- Repository module: `github.com/kunalnios44-ctrl/svarga-mesh-core`.
- The working tree and Git history are the source of truth for implementation. This document does not claim that every command was executed on every supported operating system.

## Source-level evidence

| Area | Evidence | What can be inspected |
|---|---|---|
| Local write-ahead log | [`internal/wal/disk_wal.go`](../internal/wal/disk_wal.go) | Length-prefixed records, CRC32 checks, bounded record size, append sync, recovery of incomplete trailing records |
| Fencing primitive | [`internal/fencing/epoch.go`](../internal/fencing/epoch.go) | Mutex-protected monotonic epoch, stale-epoch rejection |
| Lease lifecycle | [`internal/lease/lease.go`](../internal/lease/lease.go) and tests | Lease states, expiry handling, guarded transitions, terminal-state behavior |
| Policy engine | [`internal/policy/engine.go`](../internal/policy/engine.go) and tests | Workload allowlist, SHA-256 digest validation, TTL bounds, egress allowlist, ephemeral capability token |
| Audit chain | [`internal/audit/log.go`](../internal/audit/log.go) and tests | In-memory SHA-256-linked records and tamper/integrity verification |
| Control-plane coordinator | [`internal/controlplane/coordinator.go`](../internal/controlplane/coordinator.go) and tests | Local lease admission, activation, revocation, and audit integration |
| Daemon | [`cmd/svargad/main.go`](../cmd/svargad/main.go) | Local HTTP health/version handlers, configurable bind address, signal-aware graceful shutdown |
| CLI | [`cmd/svargactl/main.go`](../cmd/svargactl/main.go) | Version/help/status commands and explicit “not connected” status |
| Architecture | [`docs/ARCHITECTURE.md`](ARCHITECTURE.md) | Package boundaries, safety invariants, delivery stages and production-readiness limits |
| CI definition | [`.github/workflows/verify.yml`](../.github/workflows/verify.yml) | gofmt check, vet, tests and build on GitHub-hosted Ubuntu runner |

## Git history evidence

The repository history includes focused implementation and correction commits, including:

- [WAL record-size and checksum validation](https://github.com/kunalnios44-ctrl/svarga-mesh-core/commit/1abf4e0b1b4a030185a02823f57458b03cb0f8f1)
- [WAL corruption and size-limit tests](https://github.com/kunalnios44-ctrl/svarga-mesh-core/commit/067e23e05aa31e892e73376e8f40406abf3d3704)
- [WAL error-matching correction](https://github.com/kunalnios44-ctrl/svarga-mesh-core/commit/dd68f83be6b6d25a19e178edc95e6acb284fba2e)
- [CLI output made testable](https://github.com/kunalnios44-ctrl/svarga-mesh-core/commit/a4e4cd0b1b4a030185a02823f57458b03cb0f8f1)
- [CLI output and exit-code tests](https://github.com/kunalnios44-ctrl/svarga-mesh-core/commit/2b5a892c6925bc1da0af5886f76ff3697074f143)
- [Daemon endpoint tests](https://github.com/kunalnios44-ctrl/svarga-mesh-core/commit/7c4614c53b83012dc3c9080d6cfa87996f6dba84)
- [Go formatting correction for CI](https://github.com/kunalnios44-ctrl/svarga-mesh-core/commit/353728592f32a1402c2adb638760fa701dd4390a)

These links establish that the changes were committed; a commit title alone is not proof that a test currently passes. Current CI results must be checked in [GitHub Actions](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions).

## Verification procedure

Run from the repository root in Termux or Linux with the required Go toolchain:

```sh
gofmt -w $(find . -name '*.go' -type f)
go test -count=1 ./...
go vet ./...
go build ./...
```

The CI workflow runs the formatting check, `go vet ./...`, `go test -count=1 ./...`, and `go build ./...` on GitHub Actions. See the live run history rather than assuming a green result from the presence of a workflow file.

## AI assistance disclosure

AI assistance was used during parts of planning, code review, debugging, and documentation. AI assistance is disclosed rather than hidden. The repository's source files, Git commits, tests, and CI runs are the inspectable evidence; generated descriptions or AI statements are not substitutes for that evidence.

The project is maintained and iterated through the Android/Termux workflow described above. This disclosure does not imply that AI independently executed commands on the device or verified results that are not visible in the repository.

## Current limitations

This repository is an early implementation of distributed-systems foundations. It is **not** a completed Raft implementation and is **not production-ready**. Peer replication, elections, quorum commit, snapshots, membership changes, authenticated peer transport, and multi-node fault testing remain future work. The local fencing guard is not a distributed lock; daemon health is not cluster health; CLI status does not query a live daemon.

## Contact

Project contact: [kunalnios44@gmail.com](mailto:kunalnios44@gmail.com)

Repository: https://github.com/kunalnios44-ctrl/svarga-mesh-core
