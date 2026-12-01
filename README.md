<div align="center">Enterprise Platform Mesh

Cloud Platform Engineering · DevSecOps · Kubernetes Security · Zero Trust · Resilience Engineering

""Verify" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/verify.yml/badge.svg)" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/verify.yml)
""GitHub Actions" (https://img.shields.io/badge/CI-CD-blue?logo=githubactions&logoColor=white)" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions)
""Go" (https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)" (https://go.dev/)
""Python" (https://img.shields.io/badge/Python-3.x-3776AB?logo=python&logoColor=white)" (https://www.python.org/)
""Terraform" (https://img.shields.io/badge/Terraform-IaC-844FBA?logo=terraform&logoColor=white)" (https://developer.hashicorp.com/terraform)
""AWS" (https://img.shields.io/badge/AWS-Cloud-FF9900?logo=amazonaws&logoColor=white)" (https://aws.amazon.com/)
""Azure" (https://img.shields.io/badge/Azure-Cloud-0078D4?logo=microsoftazure&logoColor=white)" (https://azure.microsoft.com/)
""Kubernetes" (https://img.shields.io/badge/Kubernetes-Platform-326CE5?logo=kubernetes&logoColor=white)" (https://kubernetes.io/)
""FastAPI" (https://img.shields.io/badge/FastAPI-API-009688?logo=fastapi&logoColor=white)" (https://fastapi.tiangolo.com/)
""Docker" (https://img.shields.io/badge/Docker-Containers-2496ED?logo=docker&logoColor=white)" (https://www.docker.com/)

A practical engineering project connecting infrastructure, security, workloads, automation and operational verification.

"Repository" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh) · "Live CI/CD Runs" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions) · "Source Code" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main) · "Issues" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/issues)

</div>---

1. Project Overview

Enterprise Platform Mesh is an open-source platform engineering project focused on building and verifying security, resilience and delivery controls around cloud-native workloads.

It brings together:

- Kubernetes runtime guardrails and admission-oriented controls
- Go-based platform agent and policy engine
- Linux eBPF / Traffic Control network resilience
- Zero-Trust CI and software supply-chain verification
- Container signing and GitOps-oriented delivery controls
- Terraform-based infrastructure configuration
- AWS and Azure multi-cloud infrastructure patterns
- Prometheus, Grafana and OpenTelemetry observability
- Backup and disaster-recovery verification
- A security-focused FastAPI payment workload
- Architecture Decision Records (ADRs)

The goal is to demonstrate how platform infrastructure, workload security, automated delivery and operational verification can work together.

2. Live Engineering Evidence

These links open the actual repository and its current GitHub state. Workflow badges update from GitHub Actions rather than manually maintained status text.

Evidence| Live link
Overall CI/CD runs| "GitHub Actions" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions)
Repository verification| "Verify workflow" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/verify.yml)
Workflow definitions| ".github/workflows" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/.github/workflows)
Platform guardrails| "platform-guardrail" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/platform-guardrail)
Payment Core| "apps/payment-core" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/apps/payment-core)
eBPF networking| "bpf" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/bpf)
Go agent| "cmd/agent" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/cmd/agent)
Infrastructure| "infra" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/infra)
Observability| "observability" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/observability)
Disaster recovery| "dr-backup" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/dr-backup)
Security controls| "security" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/security)
Architecture decisions| "docs" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/docs)

«Verification note: A green badge means the referenced workflow's latest reported run passed. It does not mean every workflow or every deployment is passing. Open the Actions page to inspect individual run logs.»

3. Platform Architecture

                 DEVELOPER CHANGE
                        |
                        v
                GitHub Repository
                        |
                        v
                 GitHub Actions
                        |
             +----------+----------+
             |                     |
             v                     v
        CI Validation         Security Gates
             |                     |
             +----------+----------+
                        |
                        v
              PLATFORM GUARDRAILS
               Go Policy Engine
               OIDC / RBAC / IAM
               Admission Controls
                        |
                        v
                Kubernetes Layer
                        |
          +-------------+-------------+
          |             |             |
          v             v             v
       Go Agent     Payment Core   Observability
          |             |             |
          v             |             v
       eBPF / TC         |         Prometheus
          |             |         Grafana
          v             |         OpenTelemetry
    Network Resilience  |
                        |
                        v
              Infrastructure Layer
                 Terraform / HCL
                  AWS / Azure
                        |
                        v
               Backup & Recovery
                  SLO Checks

4. Repository Structure

enterprise-platform-mesh/
├── .github/
│   └── workflows/
├── apps/
│   └── payment-core/
├── bpf/
│   └── chaos_tc.c
├── cmd/
│   └── agent/
├── deploy/
├── docs/
│   └── ADR-001 ... ADR-019
├── dr-backup/
├── infra/
├── internal/
├── observability/
├── platform/
├── platform-guardrail/
├── security/
├── tools/
└── README.md

Each area has a defined engineering responsibility: platform policy, application workload, infrastructure, security, networking or operations.

5. Platform Guardrails & Go Policy Engine

Code: "platform-guardrail" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/platform-guardrail) · "internal" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/internal) · "agent" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/cmd/agent)

Engineering areas:

- Go-based policy engine and tests
- Workload policy evaluation
- Kubernetes runtime guardrail configuration
- Admission webhook integration
- OIDC and RBAC guardrails
- Namespace and workload controls
- Rollout and resilience verification
- Fail-closed policy design

The policy layer is designed to evaluate workload requirements before allowing a workload to proceed through the relevant control path.

6. Kubernetes Security

Code: "deploy" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/deploy) · "platform" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/platform)

Areas covered:

- Kubernetes workload security
- Admission-oriented policy enforcement
- ServiceAccount and RBAC controls
- Namespace security boundaries
- TLS-enabled webhook configuration
- cert-manager integration
- Workload validation
- Runtime resilience controls

These configurations demonstrate security and governance patterns. Actual cluster enforcement must be verified in the target Kubernetes environment.

7. Zero Trust & Software Supply Chain

Code: "security" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/security) · "CI workflows" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/.github/workflows)

Security engineering areas:

- Zero-Trust CI gates
- Container signing
- Supply-chain attestations
- Artifact integrity verification
- Dependency security checks
- Least-privilege access
- Secretless authentication patterns
- OIDC-based workflow identity
- Admission policy controls

Source Code
    |
    v
Build
    |
    v
Automated Tests
    |
    v
Security Verification
    |
    v
Artifact Signing / Attestation
    |
    v
Policy Verification
    |
    v
Deployment Admission
    |
    v
Runtime Workload

8. Linux eBPF Network Resilience

Code: "bpf/chaos_tc.c" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/blob/main/bpf/chaos_tc.c)

The eBPF Traffic Control component explores packet-level network policy and controlled resilience testing.

Implementation areas include:

- TC egress processing
- IPv4 and TCP packet inspection
- Destination-port policy lookup
- Configurable packet-drop behaviour
- TCP control-flag protection
- Policy statistics
- Integration with platform resilience concepts

The eBPF datapath and Go policy-management components are separated to keep packet processing distinct from control-plane responsibilities.

Environment note: eBPF behaviour must be validated on a compatible Linux kernel and network environment. Source code alone is not evidence of production network effectiveness.

9. Go Platform Agent

Code: "cmd/agent" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/cmd/agent)

The Go agent and controller components support platform-side policy and resilience operations.

Engineering focus:

- Policy management
- Runtime control integration
- Workload verification
- Resilience-related operations
- Go testing and static analysis
- Separation of control-plane and datapath responsibilities

10. Infrastructure as Code — AWS & Azure

Code: "infra" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/infra)

Infrastructure engineering areas:

- Terraform and HCL
- Infrastructure configuration
- AWS infrastructure patterns
- Azure infrastructure patterns
- Multi-cloud control design
- Plan verification
- Configuration-drift considerations
- Infrastructure policy checks

The repository demonstrates infrastructure-as-code patterns and verification controls. A cloud badge or Terraform configuration does not imply that a production AWS or Azure environment is currently deployed.

11. Observability & SLO Verification

Code: "observability" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/observability)

Technology and engineering areas:

- Prometheus metrics
- Grafana dashboards
- OpenTelemetry Collector
- Telemetry configuration
- Sampling guardrails
- SLO evaluation
- Operational verification

Workloads
    |
    v
OpenTelemetry
    |
    +------> Metrics
                |
                v
            Prometheus
                |
                v
             Grafana
                |
                v
          SLO Verification

The objective is to connect workload behaviour with measurable operational signals.

12. Backup & Disaster Recovery

Code: "dr-backup" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/dr-backup)

Engineering areas:

- Backup verification
- Recovery objectives
- Disaster-recovery checks
- Operational readiness
- Recovery validation
- RPO / SLO-oriented design

A backup artifact alone does not prove recoverability. Recovery procedures need to be executed and verified in an appropriate environment.

13. FastAPI — Security-Focused Payment Core

Code: "apps/payment-core" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/apps/payment-core)

The Payment Core is an application workload used to exercise application security, testing and platform controls.

Implemented engineering areas include:

- FastAPI service structure
- API-key-based request protection
- EU-region allowlist checks
- IBAN Mod-97 validation
- SQLite-backed idempotency
- Monetary value handling
- Automated pytest coverage
- Concurrency-oriented tests
- Docker non-root runtime
- Container health check
- Dependency and static security checks

Security verification tooling includes:

- pytest
- Bandit
- pip-audit
- Docker runtime checks

This is an engineering prototype, not a production payment processor or certified financial service.

14. CI/CD & GitHub Actions

Live runs: "Open GitHub Actions" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions)

Workflow source: ".github/workflows" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/.github/workflows)

The repository contains workflow automation for areas including:

- Repository verification
- Zero-Trust CI gates
- Container signing and GitOps controls
- Multi-cloud observability
- Backup and disaster-recovery verification
- Payment Core DevSecOps checks
- Go build, vet and test validation

The verification workflow includes Go setup and automated checks such as:

go vet ./...
go test -v -race ./...
go build ./...

Workflow results are visible directly in GitHub Actions. Each run contains its own job status and logs.

15. Architecture Decision Records

Documentation: "docs" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/docs)

The repository contains ADR-001 through ADR-019.

Topics include:

- Platform guardrail architecture
- Zero-Trust supply-chain controls
- Disaster recovery and SLOs
- CI verification gates
- Multi-cloud infrastructure
- Failure isolation
- Release promotion
- Telemetry and auditability
- Secretless authentication
- Immutable artifacts
- Progressive delivery
- Capacity management
- Dependency hygiene
- Incident response
- Configuration management
- Least-privilege IAM and RBAC

ADRs keep the reasoning behind engineering decisions alongside the implementation.

16. Technology Stack

Technology| Engineering use
Linux| Operating system and networking
Go| Platform agent, policy engine and controller
C / eBPF| TC packet processing
Python| Automation, API and testing
FastAPI| Payment Core API prototype
Terraform / HCL| Infrastructure as Code
AWS| Cloud infrastructure patterns
Azure| Cloud infrastructure patterns
Docker| Container build and runtime
Kubernetes| Workload orchestration
Helm| Kubernetes packaging patterns
GitHub Actions| CI/CD and verification
Prometheus| Metrics
Grafana| Dashboards
OpenTelemetry| Telemetry collection
GitOps| Delivery and promotion controls

17. Local Validation

Run checks from the relevant project directory and with the required tools installed.

Go policy / agent checks:

go vet ./...
go test -v -race ./...
go build ./...

Payment Core checks:

cd apps/payment-core
python -m pytest -v

Repository checks:

git status
git diff --check

Terraform, Kubernetes and eBPF validation should be performed with the appropriate tooling and compatible environment for the component being changed.

18. Evidence Gallery

The following gallery is reserved for genuine screenshots captured from this repository's own runs and local component execution.

Evidence| What to capture
GitHub Actions| A real completed workflow run and its job summary
Go verification| Actual "go vet", race tests and build output
Payment Core| Actual API response and test output
Kubernetes| Actual manifest validation or cluster output
Terraform| Actual "terraform fmt" and "validate" output
Observability| A real running Prometheus/Grafana view
eBPF| Actual compatible Linux test output

Screenshots should be committed under "docs/evidence/" only after they have been captured. No simulated terminal output, fabricated dashboards or manually edited green status images are used as verification evidence.

19. Engineering Principles

Security as a delivery control
Security checks belong in development and CI/CD, not only after deployment.

Least privilege
Identity, permissions and workload access should be limited to what is required.

Artifact integrity
Build artifacts should be identifiable and verifiable before promotion.

Observable systems
Operational behaviour should be measurable through useful telemetry.

Verified recovery
Backup configuration is not enough; recovery needs testing.

Reproducible infrastructure
Infrastructure should be represented as code and validated before changes are promoted.

Traceable decisions
Important architecture decisions should have documented context and consequences.

20. Current Project Scope & Honest Status

This is an actively developed engineering and learning project.

It contains source code, infrastructure and security configuration, automated workflows, tests and architecture documentation.

A passing CI workflow proves only that the checks configured in that workflow passed for that run. It does not independently prove:

- Production readiness
- Multi-region availability
- Production-scale network resilience
- Real-world disaster-recovery performance
- Complete runtime security effectiveness
- Regulatory or financial compliance
- A currently deployed AWS or Azure production environment

Those claims require additional environment-level testing, operational evidence and independent validation.

21. What This Project Demonstrates

Practical engineering work across connected platform domains:

- Linux and eBPF network engineering
- Go platform development
- Kubernetes workload governance
- Zero-Trust and supply-chain security
- Terraform and multi-cloud infrastructure patterns
- FastAPI application security
- CI/CD automation and verification
- Observability and SLO concepts
- Backup and disaster-recovery engineering
- Architecture documentation

The central idea is to treat infrastructure, security, delivery, runtime controls and operations as connected engineering responsibilities.

---

Repository & Contact

Repository:
https://github.com/kunalnios44-ctrl/enterprise-platform-mesh

GitHub Profile:
https://github.com/kunalnios44-ctrl

Email:
kunalnios44@gmail.com

Engineering Focus:
Cloud Infrastructure · Platform Engineering · DevSecOps · Kubernetes Security · Cloud Security

Author: Kunal Kashyap

---

<div align="center">Build securely. Verify continuously. Engineer for resilience.

""View Repository" (https://img.shields.io/badge/Explore-Enterprise%20Platform%20Mesh-181717?logo=github)" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh)
""View Actions" (https://img.shields.io/badge/Inspect-Live%20CI%2FCD-2088FF?logo=githubactions&logoColor=white)" (https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions)

</div>
