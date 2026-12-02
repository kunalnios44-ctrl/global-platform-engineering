# Svarga Mesh Core

Svarga Mesh Core is a Go project implementing foundational components for a distributed control plane. The current codebase contains a local append-only WAL, consensus state and metadata primitives, an epoch guard, a deterministic state machine, a diagnostic daemon, and a small CLI.

**Status:** early implementation. This is not a complete Raft implementation or a production-ready distributed system. Peer replication, elections, quorum commit, snapshots, membership changes, and multi-node fault testing are not implemented yet.

## Repository structure

```text
cmd/
  svargad/             # HTTP health/version endpoints and process lifecycle
  svargactl/           # local CLI
internal/
  consensus/           # Raft role/term state and persistent metadata
  fencing/              # in-memory monotonic epoch guard
  statemachine/         # deterministic state transitions
  wal/                  # checksummed local append-only log
docs/
  ARCHITECTURE.md
.github/workflows/
  verify.yml
```

## Current components

| Package | Implemented responsibility |
|---|---|
| `internal/wal` | Framed records, CRC32 validation, append sync, torn-tail recovery |
| `internal/consensus` | In-memory role/term transitions and atomic metadata-file replacement |
| `internal/fencing` | In-memory monotonic epoch advancement and stale-epoch checks |
| `internal/statemachine` | Start/stop transitions and deterministic event replay |
| `cmd/svargad` | `/healthz` and `/version`; graceful process shutdown |
| `cmd/svargactl` | `version`, `status`, and `help` |

The CLI status command is local-only; it does not query a running daemon or report cluster state. The daemon's health endpoint reports process health only, not Raft quorum or application readiness.

## Requirements

- Go 1.26.4 or newer
- Android/Termux or Linux environment with Go supported for the target architecture

## Build and test

Run from the repository root:

```sh
gofmt -w $(find . -name '*.go' -type f)
go test ./...
go vet ./...
go build ./...
```

Run the CLI:

```sh
go run ./cmd/svargactl version
go run ./cmd/svargactl status
```

Run the daemon (binds to localhost by default):

```sh
go run ./cmd/svargad
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/version
```

Set `SVARGA_HTTP_ADDR` to change the listen address.

## Engineering constraints

- WAL records are length-prefixed and protected by CRC32.
- Appends call `fsync` before returning success.
- Incomplete trailing WAL records are truncated during recovery; checksum mismatches and oversized records are reported as corruption.
- The fencing guard is process-local and is not a distributed lock.
- Consensus state is a foundation only; it does not yet perform elections or log replication.
- CI runs formatting checks, `go vet`, `go test`, and `go build`.

## Next implementation steps

1. Persist term and vote changes as part of the consensus state transition path.
2. Define and test Raft RequestVote and AppendEntries message handling.
3. Add election timeouts, heartbeats, quorum tracking, and leader step-down.
4. Replicate log entries and apply only committed entries to the state machine.
5. Add snapshots, restart integration tests, and multi-node failure tests.
6. Add authenticated peer transport and operational metrics.

Do not use this project as the sole authority for critical distributed writes until the protocol, storage recovery, security, and multi-node safety properties have been implemented and tested.
