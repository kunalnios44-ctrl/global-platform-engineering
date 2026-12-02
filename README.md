# Svarga Mesh Core

Svarga Mesh Core is an evolving Go implementation of a small, auditable distributed-systems control plane. The project focuses on the foundations required by a reliable cluster: durable logs, persistent consensus metadata, term and vote state, fencing epochs, deterministic state transitions, and an operational daemon/CLI boundary.

> **Project status:** foundational implementation / active engineering. This repository is not yet a production-ready consensus system. Network replication, leader election timers, quorum commit, snapshots, membership changes, and end-to-end multi-node fault testing remain planned work.

## Architecture

```text
                  Operators / Automation
                           |
                      svargactl
                           |
                    HTTP management API
                           |
                       svargad
                           |
             +-------------+-------------+
             |             |             |
         Consensus      State         Fencing
        (Raft core)    Machine        Epoch guard
             |             |             |
        Metadata       Deterministic   Stale-writer
          Store          replay          rejection
             |
       Durable WAL
    (framed + CRC32 + fsync)
             |
        Local storage
```

### Current components

| Component | Responsibility | Current evidence |
|---|---|---|
| `internal/wal` | Append-only framed records, CRC32 validation, fsync, torn-tail recovery | Unit tests for reopen, recovery, concurrent append |
| `internal/consensus` | Raft role/term transitions and persistent term/vote metadata | Unit tests for role transitions and metadata persistence |
| `internal/fencing` | Monotonic epoch advancement and stale-epoch rejection | Unit tests including concurrent advancement |
| `internal/statemachine` | Explicit state transitions and deterministic event replay | Transition and replay tests |
| `cmd/svargad` | HTTP health/readiness/version endpoints and graceful shutdown | HTTP handler tests |
| `cmd/svargactl` | Operator-facing version and local status commands | CLI package tests |
| `.github/workflows/verify.yml` | Formatting, vet, tests, and build verification | GitHub Actions |

## Repository layout

```text
cmd/
  svargad/             # daemon entry point and health endpoints
  svargactl/           # operator CLI
internal/
  consensus/           # Raft state and durable metadata
  fencing/              # epoch-based stale-writer guard
  statemachine/         # deterministic state machine
  wal/                  # checksummed append-only log
docs/
  ARCHITECTURE.md       # architecture boundaries and roadmap
.github/workflows/
  verify.yml            # CI verification
```

## Quick start

Requires Go 1.26 or newer.

```bash
go test ./...
go vet ./...
go build ./...
go run ./cmd/svargactl version
go run ./cmd/svargactl status
SVARGA_HTTP_ADDR=127.0.0.1:8080 go run ./cmd/svargad
```

In another terminal:

```bash
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/readyz
curl -fsS http://127.0.0.1:8080/version
```

## Engineering principles

- **Fail closed:** malformed or stale state must not be silently accepted.
- **Durability before acknowledgement:** WAL append is synced before success is returned.
- **Deterministic replay:** the same initial state and event sequence produce the same result.
- **Concurrency safety:** shared mutable state is guarded and tested.
- **Small interfaces:** keep storage, consensus, state-machine, and transport concerns separate.
- **Evidence over claims:** CI and tests define what is verified; planned capabilities are labelled as planned.

## Verification

The CI workflow runs `gofmt` validation, `go vet ./...`, `go test ./...`, and `go build ./...` on pushes and pull requests to `main`.

## Roadmap

1. Define transport interfaces and versioned request/response types.
2. Implement RequestVote and AppendEntries validation and handlers.
3. Add election deadlines, heartbeats, quorum tracking, and leader step-down.
4. Connect committed log entries to deterministic state-machine application.
5. Add snapshotting, log compaction, and crash-recovery integration tests.
6. Add authenticated peer transport, membership changes, and chaos/fault tests.
7. Publish operational configuration, metrics, tracing, and deployment manifests.

## License

No license has been declared yet. Until a license is added, all rights are reserved by the copyright holder.
