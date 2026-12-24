# DARPlane — concept

**DARPlane: Do Application Running, Please.** The bridge between an issue in a running application and the code that fixes it: an agent, with the full
context, works on the code beside the environment where the issue is, and the fix ships through GitOps.

>[!NOTE]
>Draft from design discussions between 2026-12-09 and 2026-12-24; nothing is built yet. Trade-offs are in [components.md](components.md), similar
>tools in [landscape.md](landscape.md), and what W'xOps Core already tried, including its own `XApp`, in [archived.md](archived.md).

## The gap

- **Developers know their code, not Kubernetes,** and agents with `kubectl` see pods, not why an application exists or what healthy means for it.
- **The path from an issue to the code is scattered:** code, manifests, Argo CD, docs and on-call live apart, so an incident starts from a pod name.
- **Some bugs only show up in the cluster:** a GPU, the network, real dependencies, a memory limit. A laptop cannot reproduce them.
- **Golden paths do not last:** teams change their Helm or Kustomize, and a template cannot follow them.

## The idea

```mermaid
flowchart TD
    dev([Developer]) <--> agent["Agent, in any workspace<br/>laptop · CI · cloud workspace · pod"]
    platform([Platform team]) -->|writes| apptpl & sbxtpl
    agent -->|"its own tools, signed in with PerAuth or a ServiceAccount"| sbx

    apptpl["<b>XAppTemplate</b> · optional<br/>scaffold, manifest starter, sandbox settings"]
    sbxtpl["<b>XSandboxTemplate</b> · optional<br/>runtime, devices, debug tools, stand-ins"]
    app["<b>XApp</b><br/>source, environments, contract, links, status"]
    sbx["<b>XSandbox</b> · hours<br/>beside an environment: clone, edit, debug"]

    apptpl -.->|scaffolds once, fills in| app
    sbxtpl -.->|fills in, if named| sbx
    app -->|"an issue, with its context"| sbx
    sbx -->|"fix, linked to the issue"| pr["Pull request<br/>must pass the tests"]
    pr -->|merged| app
    app --> argo["Argo CD"] --> clusters[("Clusters and edges<br/>each with its own control plane")]
    clusters -.->|hosts| sbx
```

| Kind | It is | Required |
|---|---|---|
| `XApp` | **The real application:** where its manifests are, where it runs, what it must do, and everything linked to it | yes |
| `XSandbox` | **The doppelganger:** a pod beside one of an `XApp`'s environments, where an agent clones the code, edits, debugs and runs it; a TTL of hours | yes |
| `XAppTemplate` | **The golden path, once:** scaffolds a new application and presets its `XApp` and sandbox settings | no |
| `XSandboxTemplate` | **What a sandbox is made of:** runtime image, devices, debug tools, stand-ins | no |

An agent runs in any workspace and uses the Kubernetes tools it already has. DARPlane ships no agent and no MCP server: it makes these objects worth
reading, and **skills** (files) teach an agent the workflow. Every cluster or edge runs its own control plane, with Crossplane and the `wxops.cloud`
APIs.

### XApp

```yaml
kind: XApp                      # kubectl get xapp
metadata: { name: checkout, namespace: payment }
spec:
  template: web-service         # optional XAppTemplate
  purpose: Takes card payments; must never charge twice
  source: { repo: https://github.com/acme/gitops, path: apps/checkout }   # Helm, Kustomize or YAML
  environments:
    - { name: staging, cluster: hub,     namespace: payment-staging, revision: abc123, sandboxes: connected }
    - { name: prod,    cluster: prod-eu, namespace: payment-prod,    revision: 9f8e7d, sandboxes: none }
  contract: { port: 8080, health: /healthz, needs: [postgres, redis] }
  owner: { team: acme:payment, onCall: https://…, runbook: https://… }
  links: { code: https://github.com/acme/checkout, architecture: https://…, docs: https://… }
  sandbox: { args: [serve, --reload], env: { LOG_LEVEL: debug } }   # extra settings in a sandbox only
status:                         # gathered, never typed
  environments: [{ name: prod, synced: true, healthy: false, images: [ghcr.io/acme/checkout:9f8e7d] }]
```

- **Each environment is deployed by Argo CD,** as an `Application` in the `XApp`'s namespace, **or by the team with `kubectl`,** and the `XApp`
  only reads its workloads. DARPlane points at the manifests and never holds them. With Argo CD, shipping is changing `revision` in a pull request.
- **The contract is a promise, not a manifest;** the status is where an issue starts, with the code, docs and runbook beside it.

### XSandbox

```yaml
kind: XSandbox
metadata: { name: checkout-oom, namespace: payment-staging }   # beside the environment it debugs
spec:
  app: checkout
  environment: staging          # its access is what staging declares: connected
  revision: abc123              # the code to clone
  resources: { limits: { memory: 2Gi } }   # optional: more than staging's 512Mi, to chase an OOM
  ttl: 4h
status:
  pod: sandbox-checkout-oom     # where the agent runs its commands
  meetsContract: false
  checks: [{ name: health /healthz on 8080, passed: false, reason: "OOMKilled at 512Mi" }]
```

Each environment declares how far a sandbox may reach, in the `XApp`, so widening it is a reviewed pull request:

| `sandboxes:` | The sandbox gets | For |
|---|---|---|
| `none` (default) | no sandbox | production, unless the team decides otherwise |
| `isolated` | stand-ins for its dependencies, no real Secrets, and no route to private or cluster addresses | where real dependencies must not be touched |
| `connected` | the environment's resources, configuration, Secrets and network | dev and staging: the highest risk |

- **Beside the environment, not in its traffic.** The same cluster, nodes and runtime; it copies one container's settings, and no Service selects it.
- **Crossplane owns the pod; the agent owns what happens inside it:** clone, edit, run, debug. Nothing is in Git, and nothing is synced back.
- **It checks against the contract** with a readiness probe on the health path, and expires after `ttl`, kept as a record of what was tried.

### The templates

Both are optional, cluster-scoped and written by the platform team; a field set on the `XApp` or `XSandbox` wins.

- **`XAppTemplate`** scaffolds a new application **once**, from starter code and a manifest starter (a Helm chart, Kustomize base or YAML, by version, in
  an OCI registry or Git), and presets `XApp` fields and how the application runs in a sandbox. The `new-app` skill does the scaffolding in a pull
  request; afterwards the files are the team's, and nothing follows them.
- **`XSandboxTemplate`** is what the sandbox pod is made of: a language runtime image, devices, debug tools and stand-ins. Its status
  says whether this cluster can run it. The idea is [agent-sandbox](https://github.com/kubernetes-sigs/agent-sandbox)'s `SandboxTemplate`.

### From an issue to the fix

1. A smoke test in staging fails: the `XApp`'s status shows the pod OOMKilled.
2. The agent reads the `XApp`: purpose, contract, needs, docs, runbook.
3. It opens an `XSandbox` beside staging with more memory, after a server-side dry-run.
4. Inside the pod it reproduces the issue and fixes the code, or finds the limit the application needs.
5. A pull request, linked to the issue, must pass the tests in CI; a person merges, Argo CD ships it, and the `XApp` shows the result.

Skills in v0.1: `reproduce-issue` and `test-feature`. Later: `new-app`, `ship`, `design`, `fix-cve`.

## Rules

1. **Git is the source of truth.** A change counts once its pull request passes the tests; a sandbox's checks are evidence, not the gate.
2. **CI builds, Argo CD deploys.** Nothing live changes outside Git, except inside a sandbox.
3. **Two kinds and two optional templates.** Skills and platform notes are files, not more kinds.
4. **Scaffold once, never follow.** No kind renders, rewrites or syncs back a team's manifests.
5. **Intent is declared, context is gathered.** Nobody types what the cluster or the repository already says.
6. **An agent suggests only what the platform has,** from the cluster, the platform team's notes, or the templates, and says which.

## Security

- **Agents sign in as themselves:** [PerAuth](https://wxops-idp.github.io/PerAuth/) for an agent working for a person (RBAC and `XPolicy`), or a
  ServiceAccount for CI (RBAC only: `XPolicy` skips ServiceAccounts).
- **An agent reads** the `XApp`, templates and real environments, never Secrets; it **creates** an `XSandbox` where the environment allows one, and
  execs into it.
- **Crossplane writes** with one reviewed ClusterRole and never reads Secrets: a `connected` sandbox names the workload's Secrets and the kubelet mounts
  them. An agent that execs into it can read them, which is why `connected` is for lower environments.
- **Deleting an `XApp` never deletes what runs:** its Argo CD `Application`s carry no `resources-finalizer`.
- **Logs are payloads:** they reach the agent's model.

## Building it

One kind at a time, each as [AGENTS.md](../AGENTS.md) defines one, each useful before the next. `make run` gives a local control plane with Argo CD.

| Step | Builds | Release |
|---|---|---|
| 1 | `XApp` for one environment, through Argo CD or applied with `kubectl`: status, contract, links | v0.1, [RFC-001](rfc/001-xapp-and-xsandbox.md) |
| 2 | `XSandbox`: the pod beside an environment, `isolated` and `connected`, contract checks, TTL; Crossplane's ClusterRole | v0.1, [RFC-001](rfc/001-xapp-and-xsandbox.md) |
| 3 | `XSandboxTemplate` | v0.1, [RFC-001](rfc/001-xapp-and-xsandbox.md) |
| 4 | Skills and platform notes: `reproduce-issue`, `test-feature` | v0.1, RFC-002 |
| 5 | `XAppTemplate` and `new-app`; several environments and clusters; checks of behaviour | v0.2, RFC-002 |

Later: an agent that cannot see the sandbox's environment, gVisor or Kata, suspend and resume.

## Open questions

Each has a proposed default for RFC-001 to confirm or change.

1. **Exec only into sandbox pods.** RBAC cannot tell them from real pods in the same namespace. Proposed: an `XPolicy` on `pods/exec`; unverified
   that a ValidatingAdmissionPolicy sees exec requests.
2. **Where an `XApp` lives** with a control plane per cluster. Proposed: in Git, applied to every cluster it names; each acts on its own environments.
3. **Which workload a sandbox copies.** Proposed: the environment's only Deployment or StatefulSet, or the one the `XSandbox` names.
4. **Where the push happens.** Proposed: from the agent's workspace; the sandbox holds no write access.
5. **Argo CD's setup.** Applications in any namespace, and an `AppProject` per team. Proposed: a documented prerequisite.
6. **Debuggers under Pod Security `restricted`.** Proposed: launch under the debugger instead of attaching with `ptrace`.
7. **`devcontainer.json`.** Proposed: a sandbox may take its image and tools from it, before a template.
8. **An agent that cannot see the environment** (after the POC): an image that limits commands, or a jump pod that runs them for the agent.
9. **Expired records.** Proposed: keep the last few per application.
10. **Flux.** Proposed: Argo CD only until someone asks.
11. **A `connected` sandbox acts like a replica:** it consumes the real queue, runs scheduled jobs, sends email and writes to the database. Proposed:
    the application never starts on its own; the agent starts it, and the skills say how to start it with consumers off.
12. **The workload's ServiceAccount.** Copying it gives the sandbox the workload's cloud permissions too. Proposed: no ServiceAccount in v0.1.
13. **The namespace's ResourceQuota.** A sandbox counts against it, and more memory can fail or squeeze the real pods. Proposed: report it in status.
