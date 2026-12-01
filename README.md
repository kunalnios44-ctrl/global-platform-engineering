
<!-- ========================================================= -->
<!-- ENTERPRISE PLATFORM MESH — ENGINEERING PORTFOLIO          -->
<!-- ========================================================= -->

<p align="center">
  <img
    src="https://capsule-render.vercel.app/api?type=rect&height=220&color=0:020617,45:123B65,100:06B6D4&text=ENTERPRISE%20PLATFORM%20MESH&fontSize=35&fontColor=FFFFFF&fontAlignY=42&desc=CLOUD%20PLATFORM%20ENGINEERING%20%7C%20DEVSECOPS%20%7C%20ZERO%20TRUST&descAlignY=65&descSize=13&animation=fadeIn"
    width="100%"
    alt="Enterprise Platform Mesh — Cloud Platform Engineering"
  />
</p>

<h1 align="center">Enterprise Platform Mesh</h1>

<p align="center">
  <strong>Cloud Infrastructure • Platform Engineering • DevSecOps • Cloud Security</strong>
</p>

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions">
    <img src="https://img.shields.io/github/actions/workflow/status/kunalnios44-ctrl/enterprise-platform-mesh/verify.yml?branch=main&style=for-the-badge&label=VERIFY%20CI" alt="Verify CI">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh">
    <img src="https://img.shields.io/badge/PROJECT-OPEN%20SOURCE-22C55E?style=for-the-badge" alt="Open Source">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/commits/main">
    <img src="https://img.shields.io/github/last-commit/kunalnios44-ctrl/enterprise-platform-mesh?style=for-the-badge" alt="Last commit">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh">
    <img src="https://img.shields.io/github/repo-size/kunalnios44-ctrl/enterprise-platform-mesh?style=for-the-badge" alt="Repository size">
  </a>
</p>

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions">
    <img src="https://img.shields.io/badge/LIVE-CI%2FCD%20RUNS-2563EB?style=for-the-badge&logo=githubactions&logoColor=white" alt="Live CI/CD">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/docs">
    <img src="https://img.shields.io/badge/ARCHITECTURE-19%20ADRs-8B5CF6?style=for-the-badge" alt="Architecture decisions">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/infra">
    <img src="https://img.shields.io/badge/IaC-TERRAFORM-7C3AED?style=for-the-badge&logo=terraform&logoColor=white" alt="Terraform">
  </a>
</p>

---

## 01 — Engineering Overview

Enterprise Platform Mesh is an open-source platform engineering project designed to demonstrate how infrastructure, application workloads, security controls, CI/CD, and operational resilience can work together.

The project brings together:

- Kubernetes runtime guardrails and admission controls.
- Go-based platform agent and policy components.
- Linux eBPF / Traffic Control network resilience.
- Zero Trust CI/CD and software supply-chain security.
- Terraform-based infrastructure automation.
- Container signing and GitOps-oriented delivery.
- Prometheus, Grafana and OpenTelemetry.
- Backup, disaster recovery and SLO verification.
- A security-focused FastAPI payment workload.

**Engineering objective:** Build a verifiable platform architecture where security and operational controls are part of the engineering lifecycle.

## 02 — Live Engineering Evidence

The following links take reviewers directly to the actual repository evidence.

| Evidence | Live verification |
|---|---|
| GitHub Actions | [View all workflow runs](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions) |
| Verify workflow | [Open verify.yml runs](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/verify.yml) |
| Source code | [Browse repository](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main) |
| Commit history | [Inspect commits](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/commits/main) |
| Architecture | [Explore documentation](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/docs) |
| Payment Core | [Inspect application](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/apps/payment-core) |
| Infrastructure | [Inspect Terraform](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/infra) |
| Security | [Inspect security controls](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/security) |

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions">
    <img src="https://github-readme-stats.vercel.app/api?username=kunalnios44-ctrl&show_icons=true&theme=transparent&hide_border=true" alt="GitHub engineering activity">
  </a>
</p>

## 03 — Platform Architecture

```text
                  ENGINEERING WORKFLOW
                          |
                          v
                  GitHub / Pull Request
                          |
                          v
                  GitHub Actions CI/CD
                          |
              +-----------+-----------+
              |                       |
              v                       v
        CI Validation           Security Gates
              |                       |
              +-----------+-----------+
                          |
                          v
                 PLATFORM GUARDRAILS
                   Go Policy Engine
                   OIDC / RBAC / IAM
                   Admission Controls
                          |
                          v
                  KUBERNETES PLATFORM
                          |
          +---------------+----------------+
          |               |                |
          v               v                v
       Go Agent       Payment Core     Observability
          |               |                |
          v               v                v
       Linux eBPF       FastAPI        Prometheus
       TC Network       SQLite         Grafana
          |              Tests         OpenTelemetry
          |
          v
    Network Resilience

           TERRAFORM / CLOUD INFRASTRUCTURE
                          |
                          v
                 AWS / AZURE PATTERNS
                          |
                          v
                Backup / DR / SLO
                          |
                          v
                Recovery Verification
```

## 04 — Core Engineering Domains

### A. Platform Guardrails

Location: `platform-guardrail/`

- Go policy engine.
- Workload policy validation.
- Runtime guardrails.
- Terraform verification.
- SLO evaluation.
- Configuration drift controls.
- Policy unit tests.
- Resilience verification.

### B. Kubernetes Security

Location: `deploy/`

- Kubernetes runtime policies.
- Admission webhook.
- cert-manager TLS integration.
- ServiceAccount security.
- Namespace isolation.
- OIDC and RBAC guardrails.
- Workload admission validation.

### C. Zero Trust & Supply Chain Security

Location: `security/`

- Zero Trust CI gates.
- Container signing.
- Supply-chain attestations.
- Artifact integrity.
- Dependency verification.
- Secretless authentication patterns.
- Least-privilege access.
- Admission policy enforcement.

### D. Linux eBPF Network Resilience

Location: `bpf/`

Implementation: `chaos_tc.c`

- Linux Traffic Control.
- TC egress processing.
- IPv4 and TCP inspection.
- Destination-port policy.
- Controlled packet-drop behaviour.
- TCP control-flag protection.
- Policy statistics.

The eBPF component is designed for controlled resilience and policy testing. Production effectiveness requires environment-level testing.

### E. Go Platform Agent

Location: `cmd/agent/`

- Go-based platform agent.
- Policy management.
- Resilience controls.
- Runtime integration.
- Platform verification.

### F. Cloud Infrastructure & IaC

Location: `infra/`

- Terraform / HCL.
- Infrastructure as Code.
- Multi-cloud configuration patterns.
- Plan verification.
- Configuration drift considerations.
- Infrastructure policy checks.

### G. Observability & SRE

Location: `observability/`

- Prometheus metrics.
- Grafana dashboards.
- OpenTelemetry Collector.
- Telemetry sampling guardrails.
- SLO verification.
- Operational monitoring.

### H. Backup & Disaster Recovery

Location: `dr-backup/`

- Backup verification.
- Recovery objectives.
- Disaster recovery checks.
- Operational readiness.
- Recovery validation.

### I. Payment Core Security

Location: `apps/payment-core/`

A FastAPI security-focused payment workload.

Engineering controls include:

- API-key authentication.
- EU-region allowlist.
- IBAN Mod-97 validation.
- Monetary value handling.
- SQLite idempotency.
- Concurrent request testing.
- Pytest.
- Bandit.
- pip-audit.
- Docker non-root runtime.
- Container health checks.

This is an engineering prototype, not a production financial service.

---

## 05 — CI/CD & Automated Verification

GitHub Actions is used as the automated engineering verification layer.

| Workflow | Engineering purpose |
|---|---|
| `verify.yml` | Go build, vet and race-enabled tests |
| `ci-zero-trust-gate.yml` | Zero Trust verification |
| `container-signing-gitops` | Container integrity and GitOps |
| `multi-cloud-observability` | Multi-cloud observability |
| `backup-dr-verification.yml` | Backup and recovery checks |
| `payment-core-devsecops` | Payment application security |

**Verification lifecycle**

```text
Code Change
    |
    v
Build
    |
    v
Unit Tests
    |
    v
Security Scanning
    |
    v
Policy Verification
    |
    v
Artifact Integrity
    |
    v
Deployment Controls
```

[VIEW LIVE GITHUB ACTIONS →](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions)

A green workflow badge reflects the status of its specific configured workflow. Review individual run logs for the actual verification results.

## 06 — Technology Stack

<p align="center">
  <img src="https://skillicons.dev/icons?i=python,go,c,linux,docker,kubernetes,terraform,aws,azure,githubactions,prometheus,grafana" alt="Technology stack">
</p>

| Technology | Engineering application |
|---|---|
| Python | Automation, testing and policy tools |
| Go | Platform agent and policy engine |
| C | eBPF network processing |
| Linux | Infrastructure and networking |
| Docker | Containerization |
| Kubernetes | Workload orchestration |
| Terraform | Infrastructure as Code |
| AWS | Cloud infrastructure patterns |
| Azure | Cloud infrastructure patterns |
| GitHub Actions | CI/CD |
| Prometheus | Metrics |
| Grafana | Observability |
| OpenTelemetry | Telemetry |

## 07 — Architecture Decision Records

**19 Architecture Decision Records (ADR-001 to ADR-019)**

The documentation records decisions around:

- Zero Trust supply-chain security.
- Disaster recovery and SLOs.
- CI artifact verification.
- Secretless authentication.
- Immutable artifacts.
- Canary safety.
- Least-privilege IAM and RBAC.
- Infrastructure drift.
- Dependency hygiene.
- Incident response.
- Telemetry and auditability.

[EXPLORE ARCHITECTURE DECISIONS →](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/docs)

## 08 — Repository Structure

```text
enterprise-platform-mesh/
|
|-- .github/
|   |-- workflows/
|
|-- apps/
|   |-- payment-core/
|
|-- bpf/
|   |-- chaos_tc.c
|
|-- cmd/
|   |-- agent/
|
|-- deploy/
|
|-- docs/
|   |-- ADR-001 ... ADR-019
|
|-- dr-backup/
|
|-- infra/
|
|-- internal/
|   |-- policy/
|
|-- observability/
|
|-- platform/
|
|-- platform-guardrail/
|
|-- security/
|
|-- tools/
|
|-- README.md
```

## 09 — Engineering Principles

**Security by Design**

Security verification is integrated into the development and delivery lifecycle.

**Least Privilege**

Workload identity and permissions should be limited to required access.

**Immutable Artifacts**

Build outputs should be identifiable and verifiable.

**Observable Systems**

Metrics and telemetry should support operational decisions.

**Verified Recovery**

A backup is not sufficient without recovery validation.

**Infrastructure as Code**

Infrastructure configuration should be reproducible and reviewed.

**Architecture Traceability**

Important engineering decisions should be documented alongside implementation.

## 10 — Current Development Status

Enterprise Platform Mesh is an actively developed engineering project.

The repository contains platform components, application workloads, security controls, infrastructure configuration, CI/CD workflows and architecture documentation.

For independent verification, reviewers can inspect:

- Source code and commit history.
- GitHub Actions execution logs.
- Unit and policy tests.
- Security verification workflows.
- Terraform and Kubernetes configuration.
- Architecture Decision Records.

**Scope and limitations:** Successful CI execution does not independently establish production readiness, regulatory compliance, production-scale resilience or real-world multi-region availability. These require additional deployment and independent validation.

## 11 — What This Project Demonstrates

This project brings together several areas of Cloud and Platform Engineering:

1. Linux and network-level resilience.
2. Kubernetes runtime security.
3. Go-based policy engineering.
4. Terraform infrastructure automation.
5. Zero Trust CI/CD.
6. Container signing and supply-chain security.
7. Observability and SLO verification.
8. Backup and disaster recovery.
9. Application-level DevSecOps.

The central engineering focus is the integration of infrastructure, security, delivery, runtime controls and operational verification.

---

## 12 — Project & Contact

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh">
    <img src="https://img.shields.io/badge/EXPLORE-PROJECT-2563EB?style=for-the-badge&logo=github&logoColor=white" alt="Explore project">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions">
    <img src="https://img.shields.io/badge/VIEW-LIVE%20CI%2FCD-16A34A?style=for-the-badge&logo=githubactions&logoColor=white" alt="View CI/CD">
  </a>
</p>

<p align="center">
  <strong>Kunal Kashyap</strong><br>
  Cloud Infrastructure • Platform Engineering • DevSecOps
</p>

<p align="center">
  GitHub:
  <a href="https://github.com/kunalnios44-ctrl">kunalnios44-ctrl</a>
  <br>
  Email:
  <a href="mailto:kunalnios44@gmail.com">kunalnios44@gmail.com</a>
</p>

<p align="center">
  <sub>Built through practical engineering, implementation, testing and continuous verification.</sub>
</p>
