# Svarga Mesh Core

<p align="center">
  <img src="./assets/svarga-mesh-banner.svg" width="100%" alt="Svarga Mesh Core premium banner">
</p>

<p align="center">
  <strong>Go • Distributed Systems • Reliable Storage • Consensus Foundations</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.26+">
  <img src="https://img.shields.io/badge/WAL-Durable%20Storage-06B6D4?style=for-the-badge" alt="WAL">
  <img src="https://img.shields.io/badge/Fencing-Epoch%20Safety-8B5CF6?style=for-the-badge" alt="Fencing">
  <img src="https://img.shields.io/badge/State%20Machine-Deterministic-10B981?style=for-the-badge" alt="State Machine">
  <img src="https://img.shields.io/badge/Consensus-Foundations-3B82F6?style=for-the-badge" alt="Consensus foundations">
</p>

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/verify.yml">
    <img src="https://img.shields.io/github/actions/workflow/status/kunalnios44-ctrl/svarga-mesh-core/verify.yml?branch=main&style=for-the-badge&label=VERIFY" alt="Verify">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main">
    <img src="https://img.shields.io/github/last-commit/kunalnios44-ctrl/svarga-mesh-core?style=for-the-badge" alt="Last commit">
  </a>
</p>

## Architecture

<p align="center">
  <img src="./assets/svarga-mesh-architecture.svg" width="100%" alt="Svarga Mesh Core architecture diagram">
</p>

> **Diagram scope:** this is a repository-grounded architecture view. It shows the components that currently exist in the codebase; it does not imply a completed Raft cluster, peer replication layer, quorum commit, or production-ready distributed database.

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/verify.yml">
    <img src="https://img.shields.io/github/actions/workflow/status/kunalnios44-ctrl/svarga-mesh-core/verify.yml?branch=main&style=for-the-badge&label=VERIFY" alt="Verify">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main">
    <img src="https://img.shields.io/github/last-commit/kunalnios44-ctrl/svarga-mesh-core?style=for-the-badge" alt="Last commit">
  </a>
  <img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.26+">
</p>

---

## What this repository is

Svarga Mesh Core is a Go project for working through the lower-level pieces of a distributed system.

The code is being built from small components first:

- disk-backed WAL
- fencing with monotonic epochs
- consensus state
- deterministic state-machine transitions
- a small daemon
- a local CLI
- tests and GitHub Actions verification

The repository is **not** presented as a finished distributed database or a finished Raft implementation.

## Current repository layout

```text
svarga-mesh-core/
├── .github/
│   └── workflows/
├── assets/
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
├── go.mod
└── README.md
```

## WAL

The WAL is the storage layer.

Current work covers durable records, checksums and recovery handling for an incomplete tail. The implementation lives under:

`internal/wal/`

Source:

- [disk_wal.go](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/internal/wal/disk_wal.go)

## Fencing

Fencing uses monotonic epochs.

The basic rule is:

```text
newer epoch  -> accepted
older epoch  -> rejected
```

This gives the system a way to reject work associated with an older state/owner.

Source:

- [epoch.go](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/internal/fencing/epoch.go)

## Consensus state

The repository has a consensus package for the state and transitions needed as a base for distributed consensus.

This is **not** a claim that the repository currently has a complete Raft cluster.

Not implemented as a completed system:

- peer replication
- multi-node leader election
- quorum commit
- snapshots
- membership changes
- authenticated peer transport
- production-scale fault testing

Those are separate pieces that still need to be built and verified.

Source:

- [internal/consensus](https://github.com/kunalnios44-ctrl/svarga-mesh-core/tree/main/internal/consensus)

## Lease lifecycle

The lease package models workload lease states, expiry checks, and guarded state transitions. Terminal states cannot be reactivated, and expired leases reject activation.

Source: [internal/lease](https://github.com/kunalnios44-ctrl/svarga-mesh-core/tree/main/internal/lease)

## Policy engine

The policy engine evaluates workload allowlists, SHA-256 artifact digests, TTL bounds, and permitted egress targets. Successful evaluation issues a short-lived capability token and produces an admitted lease.

Source: [internal/policy](https://github.com/kunalnios44-ctrl/svarga-mesh-core/tree/main/internal/policy)

## Audit log

The audit package records lease actions in an in-memory, SHA-256-linked hash chain and verifies record order, previous hashes, and entry integrity. This is an integrity primitive, not persistent or tamper-proof external audit storage.

Source: [internal/audit](https://github.com/kunalnios44-ctrl/svarga-mesh-core/tree/main/internal/audit)

## Control-plane coordinator

The coordinator connects policy evaluation, lease admission/activation/revocation, and audit recording. It provides an explicit local control-plane workflow; it is not a multi-node control plane.

Source: [internal/controlplane](https://github.com/kunalnios44-ctrl/svarga-mesh-core/tree/main/internal/controlplane)

## State machine

The state-machine package keeps state transitions explicit and deterministic.

Source:

- [internal/statemachine](https://github.com/kunalnios44-ctrl/svarga-mesh-core/tree/main/internal/statemachine)

## Daemon

The repository contains `svargad`, a small local daemon with health/version endpoints and graceful shutdown handling.

Source:

- [cmd/svargad](https://github.com/kunalnios44-ctrl/svarga-mesh-core/tree/main/cmd/svargad)

## CLI

`svargactl` is the local command-line interface for the project.

Current commands include:

```text
svargactl version
svargactl status
svargactl help
```

Source:

- [cmd/svargactl](https://github.com/kunalnios44-ctrl/svarga-mesh-core/tree/main/cmd/svargactl)

## Verification

The main workflow is:

```text
gofmt
  ↓
go vet
  ↓
go test
  ↓
go build
```

Run the checks locally with:

```bash
gofmt -w $(find . -name '*.go' -type f)
go test -count=1 ./...
go vet ./...
go build ./...
```

GitHub Actions:

- [Verify workflow](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/verify.yml)
- [All workflow runs](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions)

A green run only means the checks configured in that workflow passed for that commit/run.

## Documentation

- [Architecture](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/docs/ARCHITECTURE.md)
- [Proof of Work](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/docs/PROOF_OF_WORK.md)
- [Commit history](https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main)

The Proof of Work document records the development and verification evidence. Source code, tests, Git history and CI runs are the actual evidence for this repository.

## Current status

**Active development — distributed-systems foundations.**

The current focus is to make each layer correct and testable before adding the next distributed-systems feature.

No production-readiness claim is made here. No complete Raft/consensus-cluster claim is made here.

## Related project

**Enterprise Platform Mesh** is a separate repository focused on cloud/platform engineering, Kubernetes, DevSecOps and cloud security.

https://github.com/kunalnios44-ctrl/enterprise-platform-mesh

It is linked here only as a related project. Its implementation is not part of Svarga Mesh Core.

---

<p align="center">
  <strong>Kunal Kashyap</strong><br>
  Go • Distributed Systems • Cloud Infrastructure • DevSecOps
</p>
