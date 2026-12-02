<div align="center">

<img src="assets/svarga-mesh-banner.svg" alt="Svarga Mesh Core — distributed systems foundations in Go" width="100%" />

<br/>

[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Platform](https://img.shields.io/badge/Platform-Termux%20%7C%20Linux-1f6feb?style=for-the-badge&logo=linux&logoColor=white)](https://github.com/kunalnios44-ctrl/svarga-mesh-core)
[![CI](https://img.shields.io/github/actions/workflow/status/kunalnios44-ctrl/svarga-mesh-core/verify.yml?branch=main&style=for-the-badge&label=verification)](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/verify.yml)
[![Language](https://img.shields.io/badge/Primary%20language-Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/License-Engineering%20Project-6f42c1?style=for-the-badge)](https://github.com/kunalnios44-ctrl/svarga-mesh-core)

### Go • Storage • Consensus • Control Plane

**A focused engineering project exploring the building blocks behind reliable distributed systems.**

[Architecture](docs/ARCHITECTURE.md) · [Proof of Work](docs/PROOF_OF_WORK.md) · [Source](https://github.com/kunalnios44-ctrl/svarga-mesh-core) · [Actions](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions)

</div>

---

## 🧭 Project Status

> **Early implementation — not production-ready.**

Svarga Mesh Core is an incremental Go systems-engineering project focused on durable storage, consensus primitives, fencing, deterministic state transitions, and a small control-plane surface.

This is **not a complete Raft cluster**. Peer replication, leader elections, quorum commit, snapshots, membership changes, authenticated peer transport, and multi-node fault testing remain future work.

---

## ⚙️ What Exists Today

| Area | Implemented capability |
|---|---|
| 💾 **WAL** | Length-framed append-only records, CRC32 validation, synchronous append, and torn-tail recovery |
| 🧠 **Consensus** | In-memory role/term transitions and atomic metadata-file replacement |
| 🔒 **Fencing** | Process-local monotonic epochs and stale-epoch checks |
| 🔁 **State Machine** | Deterministic start/stop transitions and event replay |
| 🌐 **Daemon** | HTTP `/healthz` and `/version` endpoints with graceful shutdown |
| 🖥️ **CLI** | Local `version`, `status`, and `help` commands |
| 🧪 **Verification** | Formatting, `go vet`, tests, and build through GitHub Actions |

---

## 🔬 Engineering Focus

### 💾 Durable Log Foundation
- Checksummed WAL records
- Synchronous append semantics
- Recovery from incomplete trailing writes
- Corruption checks for invalid records

### 🧠 Consensus Foundations
- Explicit role and term state
- Clear separation between implemented primitives and future Raft protocol work
- No claim of completed leader election or quorum consensus

### 🔒 Fencing & Safety
- Monotonic process-local epochs
- Stale-operation rejection
- Explicit boundary: fencing is **not** a distributed lock

### 🔁 Deterministic State
- Predictable transitions
- Event replay
- Small, testable internal components

### 🌐 Control Plane Basics
- Lightweight Go daemon
- Local health/version endpoints
- Local CLI for basic inspection

---

## 🏗️ Architecture

```text
                    ┌─────────────────────────┐
                    │       svargactl         │
                    │     Local CLI Surface   │
                    └────────────┬────────────┘
                                 │
                                 ▼
                    ┌─────────────────────────┐
                    │        svargad           │
                    │     HTTP Control Plane   │
                    └────────────┬────────────┘
                                 │
             ┌───────────────────┼───────────────────┐
             ▼                   ▼                   ▼
       ┌───────────┐       ┌────────────┐      ┌──────────────┐
       │    WAL    │       │ Consensus  │      │ State Machine│
       │ durability│       │ primitives │      │ deterministic│
       └───────────┘       └────────────┘      └──────────────┘
                                 │
                                 ▼
                          ┌────────────┐
                          │  Fencing   │
                          │   epochs   │
                          └────────────┘
```

See the detailed [architecture document](docs/ARCHITECTURE.md).

---

## 📁 Repository Layout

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
│   ├── ARCHITECTURE.md
│   └── PROOF_OF_WORK.md
└── internal/
    ├── consensus/
    ├── fencing/
    ├── statemachine/
    └── wal/
```

---

## 🚀 Quick Start

**Requirement:** Go 1.26.4 or newer.

### 1. Clone

```bash
git clone https://github.com/kunalnios44-ctrl/svarga-mesh-core.git
cd svarga-mesh-core
```

### 2. Format, test, vet & build

```bash
gofmt -w $(find . -name '*.go' -type f)
go test ./...
go vet ./...
go build ./...
```

### 3. Inspect the CLI

```bash
go run ./cmd/svargactl version
go run ./cmd/svargactl status
go run ./cmd/svargactl help
```

### 4. Run the daemon

```bash
go run ./cmd/svargad
```

Then, from another terminal:

```bash
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/version
```

Set `SVARGA_HTTP_ADDR` to change the daemon listen address.

---

## 🛡️ Safety Boundaries

| Boundary | Meaning |
|---|---|
| 💾 WAL sync | Append success is returned only after the append is synchronised |
| 🧹 Tail recovery | Incomplete trailing WAL records are truncated during recovery |
| 🚨 Corruption | Checksum mismatches and oversized records are rejected |
| 🔒 Fencing | Process-local only; **not** a distributed lock |
| 🖥️ CLI status | Local-only; it does not inspect a live cluster |
| ❤️ Health endpoint | Process health only; it does not report Raft quorum or application readiness |

These boundaries are intentionally documented so the repository does not overstate what has been built.

---

## 🧪 Verification

The GitHub Actions workflow is defined in `.github/workflows/verify.yml`.

It currently checks:

- ✅ Go formatting
- ✅ `go vet ./...`
- ✅ `go test -count=1 ./...`
- ✅ `go build ./...`

[![View GitHub Actions](https://img.shields.io/badge/GitHub_Actions-View%20Runs-2088FF?style=for-the-badge&logo=githubactions&logoColor=white)](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions)

> The workflow definition is shown above; actual run status should always be verified from GitHub Actions rather than assumed from the README.

---

## 🗺️ Roadmap

- [ ] Persist term and vote updates through the consensus transition path
- [ ] Define and test Raft `RequestVote` and `AppendEntries`
- [ ] Implement election timeouts and heartbeats
- [ ] Add quorum tracking and leader step-down
- [ ] Replicate log entries and apply only committed entries
- [ ] Add snapshots and restart integration tests
- [ ] Add multi-node failure testing
- [ ] Add authenticated peer transport
- [ ] Add operational metrics

---

## 🔍 Proof of Work

Development has been carried out on an **Android device using Termux and Go**.

AI assistance was used for parts of planning, debugging, code review, and documentation. The repository's source code, Git history, tests, and CI configuration remain inspectable evidence. AI assistance is disclosed and is not presented as a substitute for implementation or verification.

👉 **[Read the Proof of Work](docs/PROOF_OF_WORK.md)**

---

## 📌 Project Principles

<div align="center">

**Build → Test → Verify → Document → Improve**

No completed feature is presented as a roadmap item.  
No production claim is made where the implementation does not support it.

</div>

---

<div align="center">

### 🌌 Svarga Mesh Core

**Distributed-systems foundations, built one verified component at a time.**

<sub>Go • WAL • Consensus Foundations • Fencing • State Machine • Control Plane</sub>

<br/><br/>

[![GitHub](https://img.shields.io/badge/GitHub-Repository-181717?style=for-the-badge&logo=github)](https://github.com/kunalnios44-ctrl/svarga-mesh-core)
[![Proof](https://img.shields.io/badge/Proof_of_Work-Inspect-6f42c1?style=for-the-badge)](docs/PROOF_OF_WORK.md)

<br/>

**Contact:** kunalnios44@gmail.com

</div>
