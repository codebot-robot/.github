/*
 * Copyright 2026 Google LLC
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

export interface Project {
  /** Repository name under github.com/gke-labs/. */
  repo: string;
  /** Human-readable display title (defaults to repo name when omitted). */
  title?: string;
  /** Short 1-2 sentence summary shown on the project card. */
  description: string;
  /** Optional live documentation or leaderboard URL. */
  docsUrl?: string;
  /** Optional label for the docsUrl link (defaults to "Docs"). */
  docsLabel?: string;
}

export interface ProjectCategory {
  /** Anchor id used in sidebar links and section headings. */
  id: string;
  /** Display name of the category. */
  title: string;
  /** One-line description of what belongs in this category. */
  summary: string;
  projects: Project[];
}

export const PROJECT_CATEGORIES: ProjectCategory[] = [
  {
    id: 'ai-agents-and-operations',
    title: 'AI Agents & Operations',
    summary:
      'Autonomous agents, coding workflows, and AI/ML serving patterns built on Kubernetes and GKE.',
    projects: [
      {
        repo: 'kube-agents',
        description:
          'Autonomous agentic harness for Kubernetes — proactive fleet audits, declarative GitOps remediation, and ChatOps in one place.',
        docsUrl: 'https://gke-labs.github.io/kube-agents/',
      },
      {
        repo: 'gemini-for-kubernetes-development',
        title: 'Gemini for Kubernetes Development',
        description:
          'Coding agents for real GitHub work run in isolated Kubernetes sandboxes, spanning the factory CLI, unattended Overseer controller, and human-in-the-loop repo-agent UI.',
      },
      {
        repo: 'gke-agentic-migration',
        title: 'GKE Agentic Migration',
        description:
          'Client-side, spec-driven MCP migration framework that translates Amazon EKS estates into hardened GKE landing zones and workloads with human-in-the-loop controls.',
      },
      {
        repo: 'auto-optimizer',
        description:
          'Autonomous agentic loops that hill-climb on sandboxed .goals/ scenarios in Kubernetes and open pull requests making measurable progress.',
      },
      {
        repo: 'generation-ai',
        description:
          'End-to-end solutions applying AI to real-world tasks, including ongoing fine-tuning, reinforcement learning, model serving, and evaluation.',
      },
      {
        repo: 'accelerated-ai',
        description:
          'Production-grade recipes for serving AI/ML workloads on GKE GPUs and Cloud TPUs, including vLLM, JetStream, LoRA multi-model serving, and blue-green rollouts.',
      },
    ],
  },
  {
    id: 'scheduling-scaling-and-workloads',
    title: 'Scheduling, Scaling & Workloads',
    summary:
      'Controllers, operators, and simulators for batch queueing, disruption policies, autoscaling, live migration, and accelerator fleets.',
    projects: [
      {
        repo: 'kueue-addons',
        description:
          'Experimental controllers, ecosystem integrations, and scheduling tooling for Kueue, including dynamic quota orchestration, maintenance integrations, and accelerator slices.',
      },
      {
        repo: 'kueue-optimizer',
        description:
          'Agentic evolutionary optimization and deterministic KWOK replay evaluation chambers for Kueue, JobSet, and Workload-Aware Scheduling.',
      },
      {
        repo: 'workload-class',
        title: 'WorkloadClass',
        description:
          'High-level control layer letting platform engineers define disruption guardrails and Spot placement policies while workload owners declare desired outcomes.',
      },
      {
        repo: 'pod-migration',
        title: 'Pod Migration Controller',
        description:
          'Live-migrates running gVisor pods across nodes during drains and VPA evictions using GKE Pod Snapshots while preserving runtime state.',
      },
      {
        repo: 'extensible-workload-autoscaler',
        title: 'Extensible Workload Autoscaler (xAS)',
        description:
          'Prototype extensible, multi-dimensional Kubernetes Pod autoscaler exploring pluggable metric providers and combined horizontal and vertical scaling.',
      },
      {
        repo: 'tpu-operator',
        description:
          'Kubernetes operator (TPUNodeGroup) automating the lifecycle of multi-host Cloud TPU slices in self-managed clusters on Google Compute Engine.',
      },
      {
        repo: 'buffers-simulator',
        title: 'GKE Capacity Buffers Simulator',
        description:
          'Interactive simulator and optimizer for tiered active and standby capacity buffers, balancing pod startup latency targets against infrastructure cost.',
      },
      {
        repo: 'multicluster-leader-election',
        title: 'Multi-Cluster Leader Election',
        description:
          'Decentralized, Kubernetes-native leader election across multiple clusters via MultiClusterLease CRDs and a client-go resourcelock library.',
      },
    ],
  },
  {
    id: 'networking-observability-and-storage',
    title: 'Networking, Observability & Storage',
    summary:
      'Zero-instrumentation eBPF observability, Gateway API and DRA networking experiments, distributed storage, and Kubernetes ETL.',
    projects: [
      {
        repo: 'in-cluster-observability',
        title: 'Ollie (In-Cluster Observability)',
        description:
          'Transparent eBPF-based L4/L7 network observability for Kubernetes with K8s identity attached, in-cluster PromQL, and HPA autoscaling on captured traffic.',
        docsUrl: 'https://gke-labs.github.io/in-cluster-observability/',
      },
      {
        repo: 'gateway-api-reference-implementation',
        title: 'Gateway API Reference Implementation (GARI)',
        description:
          'Minimal, pure-Go reference implementation of the Kubernetes Gateway API prioritizing clarity, full feature coverage, and opt-in HTTP/3 (QUIC) support.',
      },
      {
        repo: 'dravip',
        title: 'DRA VIP',
        description:
          'Dynamic Resource Allocation (DRA) driver managing Floating IPs (VIPs) for persistent pod network identity across zero-downtime live migrations.',
      },
      {
        repo: 'dra-drivers',
        description:
          'Exploring the expansion of Kubernetes Dynamic Resource Allocation (DRA) to additional and non-traditional resource types.',
      },
      {
        repo: 'in-cluster-storage',
        title: 'ObjectFS (In-Cluster Storage)',
        description:
          'Container-native distributed POSIX filesystem and CSI driver for Kubernetes bridging cloud object storage (GCS, S3) with low-latency local mounts.',
      },
      {
        repo: 'kube-etl',
        description:
          'ETL toolkit for Kubernetes objects (including KRMSyncer) to extract via watch, polling, or audit logs, redact sensitive data, and load to storage or other clusters.',
      },
    ],
  },
  {
    id: 'sandboxes-and-dev-environments',
    title: 'Sandboxes & Dev Environments',
    summary:
      'Isolated execution environments, credential-safe proxies, and browser-based workspaces for AI agents, RL trainers, and engineers.',
    projects: [
      {
        repo: 'workspaces',
        description:
          'Kubernetes-native interactive dev environments (JupyterLab and VS Code) with IAP/RBAC isolation and seamless scaling to distributed GPU and TPU clusters.',
      },
      {
        repo: 'service-portals',
        title: 'Service Portals',
        description:
          'Credential-swapping, layer-7 intercepting proxy for sandboxes that keeps real API keys and tokens out of untrusted workloads.',
      },
      {
        repo: 'env-rl',
        title: 'sandboxenv-rl',
        description:
          'Remote, stateful gVisor sandboxed execution environments with checkpoint/restore snapshots and warm fleets for RL trainers, eval harnesses, and agents.',
      },
      {
        repo: 'rl-for-k8s',
        description:
          'Exploring reinforcement learning solutions and execution workflows on Kubernetes.',
      },
    ],
  },
  {
    id: 'benchmarks-and-evaluation',
    title: 'Benchmarks & Evaluation',
    summary:
      'Harnesses, statistical CI runners, and synthetic workloads for measuring AI agents and Kubernetes infrastructure.',
    projects: [
      {
        repo: 'k8s-ai-bench',
        description:
          'Benchmark evaluating LLMs and AI agents on real-world Kubernetes operations — deployments, debugging, and scaling — with Pass@k reliability metrics.',
        docsUrl: 'https://gke-labs.github.io/k8s-ai-bench/',
        docsLabel: 'Leaderboard',
      },
      {
        repo: 'devops-bench',
        description:
          'End-to-end benchmark testing AI agents against live GKE and kind infrastructure provisioned via OpenTofu, with chaos injection and LLM-as-judge scoring.',
      },
      {
        repo: 'eval-runner',
        description:
          'Kubernetes-native CI for agent evals: discovers .evals/list, executes paired samples in isolated sandboxes, and computes statistical improvement or regression verdicts.',
      },
      {
        repo: 'sweperf',
        title: 'SWE-perf',
        description:
          'Standalone Docker container suite emulating autonomous coding agents via log-normal trajectory replay to benchmark infrastructure without an LLM in the loop.',
      },
    ],
  },
  {
    id: 'tooling-and-infrastructure',
    title: 'Tooling & Infrastructure',
    summary:
      'Shared build automation, container-sandboxed CLI distribution, and cluster discovery utilities supporting the GKE Labs ecosystem.',
    projects: [
      {
        repo: 'gke-labs-infra',
        description:
          'Supporting infrastructure for GKE Labs, including ap (autoproject) build/test/deploy automation, shared CI workflows, and compliance enforcement.',
      },
      {
        repo: 'clix',
        description:
          'Container-based CLI distribution and selective sandboxing across docker, apple-container, chroot, and proot with explicit mount, env, and network isolation.',
      },
      {
        repo: 'app-discovery',
        description:
          'Experimental tools for discovering, inventorying, and validating applications and AI/ML workload readiness on GKE clusters.',
      },
    ],
  },
];
