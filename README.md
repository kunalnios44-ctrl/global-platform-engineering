<div align="center">

<img src="assets/svarga-mesh-banner.svg" alt="Svarga Mesh Core — distributed systems foundations in Go" width="100%" />

<br/>

[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Platform](https://img.shields.io/badge/Platform-Termux%20%7C%20Linux-1f6feb?style=for-the-badge&logo=linux&logoColor=white)](https://github.com/kunalnios44-ctrl/svarga-mesh-core)
[![CI](https://img.shields.io/github/actions/workflow/status/kunalnios44-ctrl/svarga-mesh-core/verify.yml?branch=main&style=for-the-badge&label=verification)](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/verify.yml)
[![Language](https://img.shields.io/badge/Primary%20language-Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)

**A Go-based engineering project exploring the storage, consensus, and control-plane building blocks behind distributed systems.**

[Architecture](docs/ARCHITECTURE.md) · [Live Proof of Work](docs/PROOF_OF_WORK.md) · [Source](https://github.com/kunalnios44-ctrl/svarga-mesh-core) · [Actions](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions)

</div>

---

## Project status

> **Early implementation — not production-ready.** This repository contains foundational components, not a complete Raft cluster. Peer replication, leader elections, quorum commit, snapshots, membership changes, and multi-node fault testing are not implemented yet.

Svarga Mesh Core is being developed incrementally with an emphasis on explicit safety boundaries, testable components, and honest implementation status.

## What is implemented

| Component | Current responsibility |
|---|---|
| `internal/wal` | Length-framed append-only records, CRC32 validation, synchronous append, and torn-tail recovery |
| `internal/consensus` | In-memory role/term transitions and atomic metadata-file replacement |
| `internal/fencing` | Process-local monotonic epoch advancement and stale-epoch checks |
| `internal/statemachine` | Deterministic start/stop transitions and event replay |
| `cmd/svargad` | HTTP `/healthz` and `/version` endpoints with graceful shutdown |
| `cmd/svargactl` | Local `version`, `status`, and `help` commands |

### Design focus

- **Durable log foundation:** checksummed records and recovery handling for incomplete trailing writes.
- **Consensus foundations:** explicit term and role state, without claiming a completed Raft protocol.
- **Fencing:** monotonic epochs to reject stale operations within the current process.
- **Deterministic transitions:** predictable state-machine behavior and replay.
- **Operational basics:** a small daemon, health/version endpoints, and a local command-line interface.

## Repository layout

```text
.
├── .github/
│   └── workflows/
│       └── verify.yml
├── assets/
│   └── svarga-mesh-banner.svg
├── cmd/
│   ├── svargactl/
│   └── svargad/
├── docs/
│   └── ARCHITECTURE.md
└── internal/
    ├── consensus/
    ├── fencing/
    ├── statemachine/
    └── wal/
```

## Quick start

**Requirements:** Go 1.26.4 or newer.

Clone and enter the repository:

```bash
git clone https://github.com/kunalnios44-ctrl/svarga-mesh-core.git
cd svarga-mesh-core
```

Format, test, vet, and build:

```bash
gofmt -w $(find . -name '*.go' -type f)
go test ./...
go vet ./...
go build ./...
```

Run the CLI:

```bash
go run ./cmd/svargactl version
go run ./cmd/svargactl status
go run ./cmd/svargactl help
```

Run the daemon and check its local endpoints:

```bash
go run ./cmd/svargad
```

In another terminal:

```bash
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/version
```

Set `SVARGA_HTTP_ADDR` to change the daemon listen address.

## Safety boundaries

- WAL append success is returned only after the append is synchronised.
- Incomplete trailing WAL records are truncated during recovery.
- Checksum mismatches and oversized records are treated as corruption.
- The fencing guard is process-local; it is **not** a distributed lock.
- The CLI status command is local-only and does not inspect a live cluster.
- The daemon health endpoint reports process health, not Raft quorum or application readiness.

## Development environment and contribution transparency\n\nDevelopment has been carried out on an Android device using Termux and Go. AI assistance was used for parts of planning, debugging, code review, and documentation; the actual source, Git history, tests, and CI runs are linked as inspectable evidence. AI assistance is disclosed and is not presented as a substitute for implementation or verification.\n\nSee the detailed [Live Proof of Work](docs/PROOF_OF_WORK.md) for source links, selected commits, verification commands, environment notes, and current limitations.\n\n**Contact:** [kunalnios44@gmail.com](mailto:kunalnios44@gmail.com)\n\n## Roadmap

1. Persist term and vote updates through the consensus transition path.
2. Define and test Raft `RequestVote` and `AppendEntries` handling.
3. Implement election timeouts, heartbeats, quorum tracking, and leader step-down.
4. Replicate log entries and apply only committed entries to the state machine.
5. Add snapshots, restart integration tests, and multi-node failure testing.
6. Add authenticated peer transport and operational metrics.

## Verification

The repository's GitHub Actions workflow is defined in [`.github/workflows/verify.yml`](.github/workflows/verify.yml). It checks formatting, runs `go vet`, executes tests, and builds the Go packages.

[![View workflow runs](https://img.shields.io/badge/GitHub_Actions-View_workflow_runs-2088FF?style=for-the-badge&logo=githubactions&logoColor=white)](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions)

---

<div align="center">

**Svarga Mesh Core**  
*Building distributed-systems foundations one verified component at a time.*

<sub>Implementation status is documented as it exists today; roadmap items are not presented as completed features.</sub>

</div>
