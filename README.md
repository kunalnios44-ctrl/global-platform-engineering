
<!-- ===================================================== -->
<!-- ENTERPRISE PLATFORM MESH | ENGINEERING PORTFOLIO       -->
<!-- ===================================================== -->

<p align="center">
  <img
    src="https://capsule-render.vercel.app/api?type=rect&height=230&color=0:020617,35:123B65,70:075985,100:0891B2&text=ENTERPRISE%20PLATFORM%20MESH&fontSize=36&fontColor=FFFFFF&fontAlignY=40&desc=CLOUD%20PLATFORM%20ENGINEERING%20%7C%20DEVSECOPS%20%7C%20ZERO%20TRUST&descAlignY=63&descSize=13&animation=fadeIn"
    width="100%"
    alt="Enterprise Platform Mesh engineering banner"
  />
</p>

<h1 align="center">Enterprise Platform Mesh</h1>

<p align="center">
  <strong>Cloud Infrastructure • Platform Engineering • DevSecOps • Cloud Security</strong>
</p>

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/verify.yml">
    <img src="https://img.shields.io/github/actions/workflow/status/kunalnios44-ctrl/enterprise-platform-mesh/verify.yml?branch=main&style=for-the-badge&label=VERIFY%20CI" alt="Verify CI status">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/commits/main">
    <img src="https://img.shields.io/github/last-commit/kunalnios44-ctrl/enterprise-platform-mesh?style=for-the-badge" alt="Last commit">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh">
    <img src="https://img.shields.io/github/repo-size/kunalnios44-ctrl/enterprise-platform-mesh?style=for-the-badge" alt="Repository size">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh">
    <img src="https://img.shields.io/badge/PROJECT-OPEN%20SOURCE-16A34A?style=for-the-badge" alt="Open source">
  </a>
</p>

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions">
    <img src="https://img.shields.io/badge/LIVE-CI%2FCD%20EVIDENCE-2563EB?style=for-the-badge&logo=githubactions&logoColor=white" alt="CI CD evidence">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/docs">
    <img src="https://img.shields.io/badge/ARCHITECTURE-19%20ADRs-7C3AED?style=for-the-badge" alt="Architecture decisions">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/infra">
    <img src="https://img.shields.io/badge/IaC-TERRAFORM-7C3AED?style=for-the-badge&logo=terraform&logoColor=white" alt="Terraform">
  </a>
</p>

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh">Repository</a> •
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions">Live CI/CD</a> •
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/docs">Architecture</a> •
  <a href="https://github.com/kunalnios44-ctrl">GitHub Profile</a>
</p>

<div align="center">

### TWO-REPOSITORY ENGINEERING PORTFOLIO

| Repository | Focus |
|---|---|
| **Enterprise Platform Mesh** | Cloud Infrastructure • Platform Engineering • DevSecOps |
| **Svarga Mesh Core** | Go • Distributed Systems • WAL • Consensus Foundations |

[Enterprise Platform Mesh](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh) &nbsp;•&nbsp; [Svarga Mesh Core](https://github.com/kunalnios44-ctrl/svarga-mesh-core)

</div>

---


## 01. Svarga Mesh Core — Verified Proof of Work

[![Svarga Mesh Core](https://img.shields.io/badge/Svarga%20Mesh%20Core-Go%201.26%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://github.com/kunalnios44-ctrl/svarga-mesh-core)
[![Verification](https://img.shields.io/github/actions/workflow/status/kunalnios44-ctrl/svarga-mesh-core/verify.yml?branch=main&style=for-the-badge&label=verification)](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/verify.yml)
[![Proof of Work](https://img.shields.io/badge/Proof%20of%20Work-Inspect-6f42c1?style=for-the-badge)](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/docs/PROOF_OF_WORK.md)

**What it is:** a Go systems-engineering project for building reliable distributed-system foundations.

**What it demonstrates:** durable storage, consensus state, fencing, deterministic state transitions, a local daemon, a CLI, automated tests, and GitHub Actions verification.

### What each part actually does

| Component | What it does | Why it matters |
|---|---|---|
| **WAL** | Writes durable, checksummed records and recovers an incomplete tail after interruption | Protects persisted state from silent corruption and partial writes |
| **Consensus foundation** | Tracks node role/term state and controlled transitions | Provides the state-management foundation needed before distributed consensus can be built |
| **Fencing** | Uses monotonic epochs and rejects stale epochs | Helps prevent an older operation from acting after a newer owner/state has taken over |
| **State machine** | Applies deterministic transitions and supports event replay | Makes state changes predictable and testable |
| **Daemon** | Exposes local /healthz and /version endpoints and shuts down gracefully | Gives the system a small operational control surface |
| **CLI** | Provides version, status, and help commands | Gives an operator a simple local way to inspect the project |
| **CI verification** | Runs formatting, vet, tests, and build checks | Turns the implementation into inspectable, repeatable evidence |

### Proof you can inspect

**Source:** [WAL](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/internal/wal/disk_wal.go) · [Fencing](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/internal/fencing/epoch.go) · [Daemon](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/cmd/svargad/main.go) · [CLI](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/cmd/svargactl/main.go)

**Engineering record:** [Architecture](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/docs/ARCHITECTURE.md) · [Live Proof of Work](https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/docs/PROOF_OF_WORK.md) · [Git history](https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main) · [Live Actions](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions)

### Verification

~~~bash
gofmt -w $(find . -name '*.go' -type f)
go test -count=1 ./...
go vet ./...
go build ./...
~~~

These checks are also defined in the repository's GitHub Actions workflow.

### Honest scope

This is **early distributed-systems infrastructure work, not a completed Raft cluster and not production-ready**. Peer replication, leader elections, quorum commit, snapshots, membership changes, authenticated peer transport, and multi-node fault testing remain future work.

Development was carried out through the Android/Termux workflow documented in the Svarga repository. AI assistance is disclosed in the project's Proof of Work document; the source, Git history, tests, and CI runs are the inspectable evidence.

**Repository:** https://github.com/kunalnios44-ctrl/svarga-mesh-core · **Proof:** https://github.com/kunalnios44-ctrl/svarga-mesh-core/blob/main/docs/PROOF_OF_WORK.md

---

Enterprise Platform Mesh is the **main cloud/platform engineering project**. It connects infrastructure, Kubernetes, security controls, CI/CD, observability, resilience, and an application workload into one repository so the engineering work can be inspected from source code through automated verification.

### What this project actually does

| Area | What happens | Why it matters |
|---|---|---|
| **Platform Guardrails** | Go policy logic checks platform rules and Kubernetes-related controls | Stops unsafe or non-compliant changes before they become runtime problems |
| **Kubernetes Security** | Admission controls, TLS, ServiceAccount, namespace, OIDC and RBAC guardrails validate workloads and access | Adds security checks at the cluster/control-plane boundary |
| **Zero Trust CI/CD** | CI gates verify security conditions, dependencies and artifacts before delivery | Makes security part of the delivery path instead of a manual afterthought |
| **Container Signing & Supply Chain** | Builds can be checked for artifact integrity and attestations | Helps establish that the artifact being delivered is the artifact that was verified |
| **eBPF / Traffic Control** | Linux TC code inspects controlled traffic conditions and applies defined resilience rules | Provides low-level network-resilience testing evidence |
| **Go Platform Agent** | Connects platform policy/control logic with runtime operations | Provides a small control-plane component for platform enforcement |
| **Terraform / IaC** | Infrastructure is represented as code and validated through the repository workflow | Makes infrastructure reviewable, repeatable and testable |
| **Observability** | OpenTelemetry feeds telemetry toward Prometheus/Grafana | Makes system behaviour visible for operations and SRE checks |
| **SLO / Recovery** | SLO checks, backup verification and DR validation test operational expectations | Shows that reliability includes recovery, not only deployment |
| **Payment Core** | FastAPI workload uses API-key auth, EU-region restrictions, IBAN validation, idempotency and security tests | Demonstrates how platform/security controls protect a realistic application workload |

### How the pieces work together

~~~text
Developer change
      ↓
GitHub Actions
      ↓
Build + Tests + Security Checks
      ↓
Policy / Zero-Trust Gates
      ↓
Artifact Integrity / Signing
      ↓
Kubernetes + Platform Controls
      ↓
Application Workload
      ↓
OpenTelemetry → Prometheus → Grafana
      ↓
SLO / Backup / DR Verification
~~~

The important part is the **working chain**: code is changed → checks run → security/policy controls verify it → the workload is controlled → telemetry is produced → reliability and recovery are checked.

## 02. Live Engineering Evidence

The repository contains direct inspection points rather than only architecture descriptions.

| Evidence | Open it to see |
|---|---|
| [Source repository](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh) | The actual implementation |
| [GitHub Actions](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions) | Workflow runs and their logs |
| [verify.yml](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/verify.yml) | Main Go verification workflow |
| [Commit history](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/commits/main) | Incremental engineering history |
| [Platform Guardrails](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/platform-guardrail) | Policy engine and guardrail implementation |
| [Payment Core](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/apps/payment-core) | FastAPI security-focused workload |
| [Terraform / IaC](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/infra) | Infrastructure configuration |
| [Security](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/security) | Zero Trust and supply-chain controls |
| [eBPF](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/bpf) | Linux network-resilience implementation |
| [Observability](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/observability) | Metrics and telemetry configuration |
| [DR / Backup](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/dr-backup) | Recovery verification |
| [19 ADRs](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/docs) | Engineering decisions tied to the implementation |

## 03. Platform Architecture

The repository separates four practical concerns:

- **Control:** policy engine, platform agent and Kubernetes controls.
- **Security:** Zero Trust gates, identity/access rules and supply-chain checks.
- **Workloads:** application and platform components running under those controls.
- **Operations:** telemetry, SLO checks, backup and recovery verification.

## 04. Core Engineering Components

### 4.1 Platform Guardrails — platform-guardrail/

**What it does:** evaluates platform rules and provides enforcement/verification logic.

**Why it matters:** a platform should reject unsafe configurations instead of discovering the problem after deployment.

Evidence includes the Go policy engine, policy tests, Terraform verification, SLO evaluation, drift controls and resilience verification.

### 4.2 Kubernetes Security — deploy/

**What it does:** defines admission and workload-level controls, including cert-manager TLS, ServiceAccount controls, namespace boundaries, OIDC/RBAC guardrails and validation.

**Why it matters:** security controls are placed where Kubernetes workloads and access are actually admitted and managed.

### 4.3 Zero Trust & Supply Chain — security/

**What it does:** verifies security conditions in CI, checks dependencies, protects secrets/access patterns, and records artifact integrity/attestation controls.

**Why it matters:** a secure application is not enough if the build and delivery path can introduce an unverified artifact.

### 4.4 Linux eBPF Network Resilience — bpf/chaos_tc.c

**What it does:** uses Linux Traffic Control/eBPF logic for controlled packet and TCP-policy testing.

**Why it matters:** it provides low-level evidence that network behaviour can be tested and controlled instead of treating the network as an invisible dependency.

### 4.5 Go Platform Agent — cmd/agent/

**What it does:** provides a Go-based runtime/control component for platform policy and resilience operations.

**Why it matters:** it connects platform policy decisions with an executable control-plane component.

### 4.6 Infrastructure as Code — infra/

**What it does:** stores Terraform/HCL infrastructure configuration and related validation.

**Why it matters:** infrastructure becomes reviewable in Git, repeatable, and subject to the same verification process as application code.

### 4.7 Observability & SRE — observability/

**What it does:** collects and exposes telemetry using OpenTelemetry, Prometheus and Grafana, with SLO-related verification.

**Why it matters:** engineers can see system behaviour and verify whether reliability objectives are being met.

### 4.8 Backup & Disaster Recovery — dr-backup/

**What it does:** verifies backup and recovery behaviour and checks recovery objectives.

**Why it matters:** a backup is only useful if recovery can actually be verified.

### 4.9 Payment Core Security — apps/payment-core/

**What it does:** runs a FastAPI payment workload with API-key authentication, EU-region restrictions, IBAN Mod-97 validation, idempotency, concurrency tests, Bandit, pip-audit and a non-root Docker runtime with health checks.

**Why it matters:** this gives the platform a concrete workload to protect and test rather than keeping the security controls purely theoretical.

**Boundary:** this is an engineering prototype, not a production financial service.

## 05. CI/CD & Automated Verification

The workflows are the executable verification layer.

| Workflow | What it checks |
|---|---|
| verify.yml | Go formatting, vet, tests and build |
| ci-zero-trust-gate.yml | Zero Trust verification |
| backup-dr-verification.yml | Backup/recovery checks |
| Payment Core DevSecOps | Application security testing |
| Container Signing / GitOps | Artifact integrity and delivery controls |
| Multi-Cloud Observability | Observability verification |

[**OPEN LIVE WORKFLOW RUNS →**](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions)

A green workflow run is evidence that the configured checks completed successfully for that run. The individual logs remain the source of truth.

## 06. Technology Stack

<p align="center">
  <img src="https://skillicons.dev/icons?i=python,go,c,linux,docker,kubernetes,terraform,aws,azure,githubactions,prometheus,grafana" alt="Technology stack icons">
</p>

| Technology | Used for |
|---|---|
| Python | FastAPI workload and automation/testing |
| Go | Platform agent and policy engine |
| C | eBPF network processing |
| Linux | Runtime and networking |
| Docker | Container packaging and runtime checks |
| Kubernetes | Workload and platform controls |
| Terraform | Infrastructure as Code |
| AWS / Azure | Cloud infrastructure patterns |
| GitHub Actions | Automated CI/CD verification |
| Prometheus / Grafana | Metrics and operational visibility |
| OpenTelemetry | Telemetry collection |

## 07. Architecture Decision Records

**ADR-001 through ADR-019**

The ADRs record why important implementation decisions were made, including Zero Trust supply-chain security, DR/SLOs, artifact gates, secretless authentication, immutable artifacts, canary safety, least-privilege IAM/RBAC, drift handling, dependency hygiene, failure isolation, incident response and telemetry/auditability.

[**EXPLORE ARCHITECTURE DECISIONS →**](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/docs)

## 08. Repository Structure

~~~text
enterprise-platform-mesh/
├── .github/workflows/      # Automated verification and delivery checks
├── apps/payment-core/      # Security-focused application workload
├── bpf/                    # Linux eBPF / TC resilience code
├── cmd/agent/              # Go platform agent
├── deploy/                 # Kubernetes security/runtime controls
├── docs/                   # Architecture decisions
├── dr-backup/              # Backup and recovery verification
├── infra/                  # Terraform / infrastructure code
├── internal/policy/        # Internal policy logic
├── observability/          # Telemetry and monitoring
├── platform-guardrail/     # Platform policy/guardrail system
├── security/               # Zero Trust / supply-chain controls
└── tools/                  # Engineering utilities
~~~

## 09. Engineering Principles

This repository follows a simple practical loop:

**Build → Test → Verify → Observe → Recover**

The point is not to list technologies. The point is to show what each component does, how it is checked, and where the evidence lives.

## 10. Current Development Status

Enterprise Platform Mesh is an actively developed engineering project. Its implementation, tests, CI workflows, infrastructure configuration, security controls, observability setup and architecture records can be inspected directly in GitHub.

**Scope:** repository evidence demonstrates implementation and automated verification. It does not by itself prove production readiness, regulatory compliance, production-scale resilience or real multi-region availability.

## 11. Engineering Areas Demonstrated

| Domain | Practical evidence |
|---|---|
| Platform Engineering | Go policy engine, agent and Kubernetes guardrails |
| Kubernetes | Admission/runtime/access controls |
| DevSecOps | Automated security and delivery verification |
| Cloud Infrastructure | Terraform/HCL and cloud patterns |
| Linux Engineering | eBPF / Traffic Control |
| Supply Chain Security | Signing and attestations |
| SRE | Telemetry, metrics and SLO verification |
| Resilience | Backup and recovery verification |
| Application Security | FastAPI Payment Core |

## 12. Project & Contact

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh">
    <img src="https://img.shields.io/badge/EXPLORE-PROJECT-2563EB?style=for-the-badge&logo=github&logoColor=white" alt="Explore project">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions">
    <img src="https://img.shields.io/badge/VIEW-LIVE%20CI%2FCD-16A34A?style=for-the-badge&logo=githubactions&logoColor=white" alt="View CI CD">
  </a>
</p>

<p align="center">
  <strong>Kunal Kashyap</strong>
  <br>
  Cloud Infrastructure • Platform Engineering • DevSecOps
  <br><br>
  <a href="https://github.com/kunalnios44-ctrl">GitHub Profile</a>
  <br>
  <a href="mailto:kunalnios44@gmail.com">kunalnios44@gmail.com</a>
</p>

<p align="center">
  <sub>Built through practical engineering, implementation, testing and continuous verification.</sub>
</p>
