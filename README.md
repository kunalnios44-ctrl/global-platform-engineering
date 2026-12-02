<!-- ========================================================= -->
<!-- SVARGA MESH CORE | DISTRIBUTED SYSTEMS ENGINEERING        -->
<!-- ========================================================= -->

<p align="center">
  <img
    src="https://capsule-render.vercel.app/api?type=rect&height=240&color=0:020617,35:0F172A,70:123B65,100:0E7490&text=SVARGA%20MESH%20CORE&fontSize=42&fontColor=FFFFFF&fontAlignY=40&desc=DISTRIBUTED%20SYSTEMS%20%7C%20RELIABLE%20STORAGE%20%7C%20CONSENSUS%20FOUNDATIONS&descAlignY=63&descSize=13&animation=fadeIn"
    width="100%"
    alt="Svarga Mesh Core engineering banner"
  />
</p>

<h1 align="center">Svarga Mesh Core</h1>

<p align="center">
  <strong>Go • Distributed Systems • WAL • Fencing • State Machines • Daemon • CLI • Verification</strong>
</p>

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/verify.yml">
    <img src="https://img.shields.io/github/actions/workflow/status/kunalnios44-ctrl/svarga-mesh-core/verify.yml?branch=main&style=for-the-badge&label=VERIFY%20CI" alt="Verify CI">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main">
    <img src="https://img.shields.io/github/last-commit/kunalnios44-ctrl/svarga-mesh-core?style=for-the-badge" alt="Last commit">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core">
    <img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/docs/PROOF_OF_WORK.md">
    <img src="https://img.shields.io/badge/PROOF-OF%20WORK-7C3AED?style=for-the-badge" alt="Proof of Work">
  </a>
</p>

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core">Repository</a> •
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions">Live CI</a> •
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/tree/main/docs">Architecture & ADRs</a> •
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/docs/PROOF_OF_WORK.md">Proof of Work</a>
</p>

---

## 01. What is Svarga Mesh Core?

**Svarga Mesh Core** is a Go systems-engineering project focused on the foundations required to build reliable distributed systems.

The current implementation concentrates on the pieces that can be implemented, tested, and inspected independently:

- Durable write-ahead logging (WAL)
- Monotonic fencing / epoch protection
- Consensus state foundations
- Deterministic state-machine transitions
- Local daemon and health/version endpoints
- Operator CLI
- Unit tests and race-aware verification where the platform supports it
- Automated Go formatting, vet, test, and build verification through GitHub Actions

This repository is intentionally documented around **what is implemented today**, not around features that have not been built yet.

---

## 02. Engineering Architecture

```text
                    ┌──────────────────────────┐
                    │      svargactl CLI       │
                    │ version / status / help  │
                    └────────────┬─────────────┘
                                 │
                                 ▼
                    ┌──────────────────────────┐
                    │      Svarga Daemon       │
                    │   healthz / version      │
                    └────────────┬─────────────┘
                                 │
             ┌───────────────────┼───────────────────┐
             ▼                   ▼                   ▼
      ┌─────────────┐     ┌─────────────┐     ┌──────────────┐
      │     WAL     │     │  Fencing /  │     │ State Machine│
      │ durable log │     │ epoch guard │     │ deterministic│
      └──────┬──────┘     └──────┬──────┘     └──────┬───────┘
             │                   │                   │
             └───────────────────┼───────────────────┘
                                 ▼
                    ┌──────────────────────────┐
                    │ Consensus State / Future │
                    │ distributed replication  │
                    └──────────────────────────┘
```

The design keeps the current foundations explicit so that future replication, elections, quorum handling, and multi-node behaviour can be added without pretending they already exist.

---

## 03. Core Components

| Component | Current implementation | Engineering purpose |
|---|---|---|
| **WAL** | Durable records, checksums, recovery of an incomplete tail | Protect persisted state from partial writes and corruption |
| **Fencing** | Monotonic epochs with stale-epoch rejection | Prevent older ownership/state from acting after a newer epoch |
| **Consensus foundation** | Node role/term state and controlled transitions | Establishes state-management primitives before full consensus |
| **State machine** | Deterministic transitions and replay-oriented behaviour | Keeps state changes predictable and testable |
| **Daemon** | Local `/healthz` and `/version` endpoints, graceful shutdown | Provides an operational control surface |
| **CLI** | `version`, `status`, and `help` commands | Gives an operator a simple local interface |
| **Verification** | `gofmt`, `go vet`, tests, build and GitHub Actions | Produces repeatable engineering evidence |

---

## 04. Source Map

```text
svarga-mesh-core/
├── cmd/
│   ├── svargad/              # Svarga daemon
│   └── svargactl/            # Operator CLI
├── internal/
│   ├── fencing/              # Epoch / fencing primitives
│   ├── state/                # Deterministic state-machine logic
│   └── wal/                  # Disk-backed write-ahead log
├── docs/
│   ├── ARCHITECTURE.md       # Architecture notes
│   └── PROOF_OF_WORK.md      # Verification and engineering record
├── .github/workflows/
│   └── verify.yml            # Automated Go verification
├── go.mod
└── README.md
```

The repository may grow as additional distributed-systems foundations are implemented. The README should describe the repository that actually exists on `main`.

---

## 05. WAL — Durable Storage Foundation

The WAL is the persistence foundation of the project.

Current engineering concerns include:

- Durable record writes
- Checksummed records
- Sequential log handling
- Detection and recovery of an incomplete tail
- Explicit error handling around persisted state

The important engineering property is that recovery behaviour is implemented and testable rather than being described only as an architecture concept.

**Source:**  
[internal/wal/disk_wal.go](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/internal/wal/disk_wal.go)

---

## 06. Fencing — Stale-Operation Protection

The fencing layer uses **monotonic epochs** to distinguish current ownership/state from stale operations.

The core rule is simple:

```text
newer epoch  → accepted
older epoch  → rejected
```

This is a foundational distributed-systems safety primitive because an old actor must not continue operating after a newer owner/state has taken control.

**Source:**  
[internal/fencing/epoch.go](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/internal/fencing/epoch.go)

---

## 07. Consensus Foundations

Svarga currently contains **consensus-state foundations**, not a finished Raft implementation.

The repository tracks the state needed to reason about roles and terms and provides controlled transitions that can later support a real multi-node consensus protocol.

### Explicitly not claimed yet

- ❌ Complete Raft cluster
- ❌ Leader election across multiple live nodes
- ❌ Quorum commit
- ❌ Peer replication
- ❌ Snapshot installation
- ❌ Dynamic membership changes
- ❌ Authenticated peer transport
- ❌ Production-grade multi-node fault testing

Those are future engineering stages, not current features.

---

## 08. State Machine

The state-machine layer is designed around deterministic transitions.

That gives the project a clean separation between:

```text
input/event
    ↓
deterministic transition
    ↓
new state
    ↓
replay / verification
```

Deterministic state transitions are important because distributed systems must be able to reproduce and verify state changes consistently.

---

## 09. Daemon & CLI

### Svarga Daemon

The daemon provides a small local operational surface:

- `/healthz`
- `/version`
- Graceful shutdown behaviour

**Source:**  
[cmd/svargad/main.go](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/cmd/svargad/main.go)

### Svarga CLI

The CLI provides operator-facing commands for inspecting the local implementation:

```text
svargactl version
svargactl status
svargactl help
```

**Source:**  
[cmd/svargactl/main.go](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/cmd/svargactl/main.go)

---

## 10. Verification & CI

The repository uses automated verification rather than relying only on README claims.

### Local verification

```bash
gofmt -w $(find . -name '*.go' -type f)
go test -count=1 ./...
go vet ./...
go build ./...
```

### GitHub Actions

The main verification workflow checks the Go implementation through automated formatting, static analysis, tests, and build verification.

**Live CI:**  
https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions

**Workflow:**  
https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/verify.yml

A green workflow run is evidence that the configured checks passed for that specific run. The workflow logs remain the source of truth.

---

## 11. Proof of Work

This project keeps a dedicated engineering record so the implementation can be inspected instead of relying on portfolio language.

### Evidence

- **Source code:** implementation is directly visible in the repository
- **Git history:** incremental development can be inspected through commits
- **Tests:** behaviour is exercised through Go tests
- **CI:** automated verification is visible through GitHub Actions
- **Architecture:** design decisions are documented
- **Proof of Work:** development and verification context is recorded

**Proof of Work:**  
[docs/PROOF_OF_WORK.md](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/docs/PROOF_OF_WORK.md)

**Architecture:**  
[docs/ARCHITECTURE.md](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/docs/ARCHITECTURE.md)

**Git history:**  
https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main

---

## 12. Engineering Principles

Svarga Mesh Core follows a practical systems-engineering loop:

```text
Design
  ↓
Implement
  ↓
Test
  ↓
Verify
  ↓
Inspect
  ↓
Extend
```

The project prioritizes:

- Correctness before feature count
- Explicit failure handling
- Deterministic behaviour
- Durable state
- Stale-operation protection
- Repeatable verification
- Honest scope boundaries
- Evidence that can be inspected directly in Git

---

## 13. Current Status

**Status: Active engineering / distributed-systems foundation**

The repository is being developed incrementally from local, testable primitives toward stronger distributed behaviour.

The current milestone is intentionally **below full distributed consensus**. The next major engineering stages are expected to build on the existing WAL, fencing, state, daemon, and verification foundations.

> **This README describes the current Svarga Mesh Core repository. Enterprise Platform Mesh is a separate project and is not presented as part of this repository's implementation.**

---

## 14. Related Engineering Project

For cloud/platform engineering work, see the separate repository:

**Enterprise Platform Mesh**  
Cloud Infrastructure • Platform Engineering • DevSecOps • Cloud Security

https://github.com/kunalnios44-ctrl/enterprise-platform-mesh

The two repositories are intentionally separate:

| Repository | Primary focus |
|---|---|
| **Svarga Mesh Core** | Go • Distributed Systems • Storage • Fencing • Consensus Foundations |
| **Enterprise Platform Mesh** | Cloud Infrastructure • Kubernetes • DevSecOps • Platform Security |

---

## 15. Project

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core">
    <img src="https://img.shields.io/badge/EXPLORE-REPOSITORY-2563EB?style=for-the-badge&logo=github&logoColor=white" alt="Explore repository">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions">
    <img src="https://img.shields.io/badge/VIEW-LIVE%20CI-16A34A?style=for-the-badge&logo=githubactions&logoColor=white" alt="View live CI">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/docs/PROOF_OF_WORK.md">
    <img src="https://img.shields.io/badge/READ-PROOF%20OF%20WORK-7C3AED?style=for-the-badge" alt="Read proof of work">
  </a>
</p>

<p align="center">
  <strong>Kunal Kashyap</strong>
  <br>
  Cloud Infrastructure • Platform Engineering • DevSecOps • Distributed Systems
  <br><br>
  <a href="https://github.com/kunalnios44-ctrl">GitHub Profile</a>
</p>

<p align="center">
  <sub>Built through practical implementation, testing, verification, and iterative systems engineering.</sub>
</p>
