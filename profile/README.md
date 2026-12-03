# GKE Labs

**GKE Labs** is an open-source GitHub organization for experimental projects,
reference implementations, controllers, AI agents, and benchmarks exploring the
future of Kubernetes and Google Kubernetes Engine (GKE).

> **Browse the full project catalog:** [gke-labs.github.io/.github](https://gke-labs.github.io/.github/) · [All repositories](https://github.com/orgs/gke-labs/repositories)

## Focus Areas & Highlights

Below is a sampling of active public projects across our core focus areas. See
the [GKE Labs catalog](https://gke-labs.github.io/.github/) for the complete,
up-to-date directory.

### AI Agents & Operations

Autonomous agents, coding workflows, and AI-assisted cluster operations for
Kubernetes and GKE.

- [`kubectl-ai`](https://github.com/gke-labs/kubectl-ai) — AI-powered Kubernetes assistant translating user intent into Kubernetes operations.
- [`kube-agents`](https://github.com/gke-labs/kube-agents) ([Docs](https://gke-labs.github.io/kube-agents/)) — Autonomous agentic harness for Kubernetes fleet audits, declarative GitOps remediation, and ChatOps.
- [`gemini-for-kubernetes-development`](https://github.com/gke-labs/gemini-for-kubernetes-development) — Coding agents for GitHub workflows running in isolated Kubernetes sandboxes.
- [`gke-agentic-migration`](https://github.com/gke-labs/gke-agentic-migration) — Spec-driven MCP framework for migrating workloads to GKE with human-in-the-loop controls.

### Scheduling, Scaling & Workloads

Controllers, operators, and simulators for batch queueing, autoscaling, live
migration, disruption policies, and accelerator fleets.

- [`kueue-addons`](https://github.com/gke-labs/kueue-addons) — Experimental controllers, dynamic quota orchestration, and scheduling extensions for Kueue.
- [`pod-migration`](https://github.com/gke-labs/pod-migration) — Live migration for running gVisor pods across nodes during drains and evictions using GKE Pod Snapshots.
- [`workload-class`](https://github.com/gke-labs/workload-class) — Policy layer for defining disruption guardrails and Spot placement policies across workloads.
- [`extensible-workload-autoscaler`](https://github.com/gke-labs/extensible-workload-autoscaler) — Prototype extensible, multi-dimensional Kubernetes Pod autoscaler (`xAS`).
- [`tpu-operator`](https://github.com/gke-labs/tpu-operator) — Kubernetes operator automating multi-host Cloud TPU slice lifecycles on GCE.

### Networking, Observability & Storage

Zero-instrumentation eBPF observability, Gateway API and DRA networking
experiments, and cloud-backed distributed storage.

- [`in-cluster-observability`](https://github.com/gke-labs/in-cluster-observability) ([Docs](https://gke-labs.github.io/in-cluster-observability/)) — Ollie: transparent eBPF L4/L7 network observability for Kubernetes with PromQL and traffic-based HPA.
- [`gateway-api-reference-implementation`](https://github.com/gke-labs/gateway-api-reference-implementation) — Minimal, pure-Go reference implementation of the Kubernetes Gateway API.
- [`in-cluster-storage`](https://github.com/gke-labs/in-cluster-storage) ([Docs](https://gke-labs.github.io/in-cluster-storage/)) — ObjectFS: container-native distributed POSIX filesystem and CSI driver backed by cloud object storage.
- [`dravip`](https://github.com/gke-labs/dravip) — Dynamic Resource Allocation (DRA) driver managing floating IPs for persistent pod network identity.

### Sandboxes & Dev Environments

Isolated execution environments, credential-safe proxies, and interactive
workspaces for AI agents, RL trainers, and engineers.

- [`workspaces`](https://github.com/gke-labs/workspaces) — Kubernetes-native interactive dev environments (JupyterLab and VS Code) scaling to GPU and TPU clusters.
- [`env-rl`](https://github.com/gke-labs/env-rl) — Stateful gVisor sandboxed execution environments with snapshots and warm fleets for RL trainers and agents.
- [`service-portals`](https://github.com/gke-labs/service-portals) — Credential-swapping L7 intercepting proxy keeping real API keys and tokens out of untrusted sandboxes.

### Benchmarks & Evaluation

Harnesses, leaderboards, and Kubernetes-native CI runners for evaluating AI
agents and cluster infrastructure.

- [`k8s-ai-bench`](https://github.com/gke-labs/k8s-ai-bench) ([Leaderboard](https://gke-labs.github.io/k8s-ai-bench/)) — Benchmark evaluating LLMs and AI agents on real-world Kubernetes operations.
- [`devops-bench`](https://github.com/gke-labs/devops-bench) ([Leaderboard](https://gke-labs.github.io/devops-bench/)) — End-to-end infrastructure and chaos-injection benchmark for AI DevOps agents.
- [`eval-runner`](https://github.com/gke-labs/eval-runner) — Kubernetes-native CI runner executing paired agent evaluations in isolated sandboxes.

### Tooling & Infrastructure

Shared build automation and developer utilities supporting the GKE Labs
ecosystem.

- [`gke-labs-infra`](https://github.com/gke-labs/gke-labs-infra) — Shared `ap` build, test, and compliance automation and CI workflows powering GKE Labs repositories.
- [`clix`](https://github.com/gke-labs/clix) — Container-based CLI distribution and selective sandboxing with explicit mount and network isolation.

## Contributing & License

Repositories in GKE Labs are licensed under the
[Apache 2.0 License](https://github.com/gke-labs/.github/blob/main/LICENSE).

We welcome contributions! Please see our
[contributing guide](https://github.com/gke-labs/.github/blob/main/docs/contributing.md)
for details on signing the Google Contributor License Agreement (CLA) and
opening pull requests.

We follow
[Google's Open Source Community Guidelines](https://opensource.google/conduct/).

## Disclaimer

Projects under GKE Labs are experimental and are **not** officially supported
Google products.

These projects are not eligible for the Google Open Source Software
Vulnerability Rewards Program.
