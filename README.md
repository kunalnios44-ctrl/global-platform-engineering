# Svarga Mesh Core

<p align="center">
  <img src="./assets/svarga-mesh-banner.svg" width="100%" alt="Svarga Mesh Core engineering banner">
</p>

<p align="center">
  <strong>Go · Distributed Systems Foundations · Durable Storage · Control-Plane Primitives</strong>
</p>

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/verify.yml">
    <img src="https://img.shields.io/github/actions/workflow/status/kunalnios44-ctrl/svarga-mesh-core/verify.yml?branch=main&style=for-the-badge&label=CI%20VERIFY" alt="GitHub Actions verification status">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main">
    <img src="https://img.shields.io/github/last-commit/kunalnios44-ctrl/svarga-mesh-core?style=for-the-badge&label=LAST%20COMMIT" alt="Latest commit">
  </a>
  <img src="https://img.shields.io/badge/Go-1.26.4-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.26.4">
</p>

<p align="center">
  <a href="docs/ARCHITECTURE.md">Architecture</a> ·
  <a href="docs/PROOF_OF_WORK.md">Proof of Work</a> ·
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions">CI Runs</a> ·
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main">Commit History</a>
</p>

---

## Project overview

Svarga Mesh Core is a Go engineering project for implementing and testing lower-level components that a distributed control plane may need. The repository currently contains local storage, state and safety primitives, a small local daemon, a local CLI, and an in-process control-plane workflow.

The implementation is incremental. A package being present does not mean that a complete distributed protocol or production service exists.

## Architecture

<p align="center">
  <img src="./assets/svarga-mesh-architecture.svg" width="100%" alt="Current Svarga Mesh Core component architecture">
</p>

The diagram represents current source packages. The CLI is not connected to the daemon through a management API. There is no peer replication or multi-node control plane in this revision.

## Implemented components

| Component | Current responsibility | Source |
|---|---|---|
| Disk WAL | Length-prefixed records, CRC32 integrity, append sync and incomplete-tail recovery | [internal/wal](internal/wal/) |
| Consensus state | In-memory Raft role, term and vote state; metadata stored separately | [internal/consensus](internal/consensus/) |
| Fencing | Mutex-protected monotonic epoch guard and stale-epoch rejection | [internal/fencing](internal/fencing/) |
| State machine | Explicit deterministic state transitions and event replay | [internal/statemachine](internal/statemachine/) |
| Lease lifecycle | Admission, activation, expiry, revocation and failure transitions | [internal/lease](internal/lease/) |
| Policy engine | Workload allowlist, SHA-256 digest validation, TTL bounds and egress allowlist | [internal/policy](internal/policy/) |
| Audit log | In-memory SHA-256-linked records with integrity verification and synchronized access | [internal/audit](internal/audit/) |
| Local coordinator | In-process policy, lease and audit workflow | [internal/controlplane](internal/controlplane/) |
| Daemon | Local HTTP health/version endpoints and signal-aware shutdown | [cmd/svargad](cmd/svargad/) |
| CLI | Local version/help and explicitly disconnected status commands | [cmd/svargactl](cmd/svargactl/) |

## Repository layout

```text
svarga-mesh-core/
├── .github/workflows/verify.yml
├── assets/
│   ├── svarga-mesh-banner.svg
│   └── svarga-mesh-architecture.svg
├── cmd/
│   ├── svargactl/
│   └── svargad/
├── docs/
│   ├── ARCHITECTURE.md
│   └── PROOF_OF_WORK.md
├── internal/
│   ├── audit/
│   ├── consensus/
│   ├── controlplane/
│   ├── fencing/
│   ├── lease/
│   ├── policy/
│   ├── statemachine/
│   └── wal/
└── go.mod
```

## Verification

Run from the repository root with Go 1.26.4:

```sh
gofmt -w $(find . -name '*.go' -type f)
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
go build ./...
```

GitHub Actions runs the formatting check, vet, standard tests, race-enabled tests and build on pushes and pull requests targeting `main`.

- [Verification workflow](.github/workflows/verify.yml)
- [All workflow runs](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions)

A passing workflow proves only that the configured checks passed for that revision. It is not a production-readiness or distributed-consensus certification.

## Current engineering boundaries

The following capabilities are not implemented as a complete distributed system:

- peer-to-peer RPC and authenticated peer identity
- RequestVote / AppendEntries protocol handling
- election timers, heartbeats and quorum accounting
- replicated log and quorum commit
- snapshot creation, restore and log compaction
- cluster membership changes
- consensus-backed persistent term/vote integration
- multi-node partition, crash and recovery testing
- resource-side distributed fencing

The audit chain is in-memory, not persistent external audit storage. The coordinator is a local workflow, not a networked control plane. The daemon health endpoint reports process health only; it does not report cluster health. The CLI status command does not query a running daemon.

Do not use this repository as a production consensus database or as the sole authority for critical writes.

## Documentation and evidence

- [Architecture notes](docs/ARCHITECTURE.md)
- [Proof of Work and verification evidence](docs/PROOF_OF_WORK.md)
- [Commit history](https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main)

Source code, tests, Git history and CI runs are the evidence for this project. Descriptions and diagrams explain those artifacts; they do not replace them.

## Development disclosure

AI assistance has been used during parts of planning, review, debugging and documentation. This is disclosed transparently. Implementation and verification claims remain inspectable through source files, tests, commit history and workflow runs.

---

<p align="center">
  <strong>Kunal Kashyap</strong><br>
  Go · Distributed Systems · Cloud Infrastructure · DevSecOps
</p>
