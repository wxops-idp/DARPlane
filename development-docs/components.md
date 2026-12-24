# Components and trade-offs

What DARPlane builds on, what it leaves alone, and when that changes. A draft for the first ADRs: nothing here is decided except Crossplane
([ADR-001](adr/001-project-shape.md)). The idea itself is in [concept.md](concept.md).

**The rule:** a component earns its place by removing code DARPlane would otherwise write. Each one is also something every user must install.

## v0.1

| Component | What it gives us | What it costs | Not when |
|---|---|---|---|
| [Crossplane](https://www.crossplane.io) | the kinds, their lifecycle and packaging | heavy for a single user; a namespaced kind writes only in its own namespace | a team without a cluster to run it on |
| [Argo CD](https://argo-cd.readthedocs.io) | renders Helm, Kustomize or YAML, syncs it, reports health and the objects it made | applications in any namespace switched on by an administrator | the team uses Flux: a second composition, later |
| Kubernetes RBAC and Pod Security | the real limit on what an agent can do | a ClusterRole for Crossplane to review | never optional |
| Server-side dry-run | schema, RBAC and admission answer before anything runs | nothing: it is built into Kubernetes | never: it is free |

**Left alone:** CI, scanners, Prometheus, and the agent's own tools. DARPlane reads what they report and needs none of them to start.

## Choices between two good options

| Choice | Take the first when | Take the second when | Proposed |
|---|---|---|---|
| **Agents use their own Kubernetes tools** or **DARPlane ships an MCP server** | the kinds say enough, and audit must name the person | agents have no Kubernetes tool at all | their own tools; skills teach the workflow |
| **`XApp` composes Argo CD `Application`s** or **only reads the workloads** | one object declares where and which version runs | the team applies its manifests itself, with `kubectl` or CI | both, per environment: `deployedBy: argocd` or `kubectl` |
| **Point at the manifests** or **hold their values** | every team, whatever renders its manifests | never: that is W'xOps Core's `XApp`, with about 90 fields | point |
| **Copy one container's settings** or **copy the running objects** | the agent works on code; nothing such as an `ExternalSecret` or an operator's resource is pulled in by mistake | the question is how the deployed objects behave | one container: resources, environment variables, Secret names |
| **Expire in the function** or **with [Kyverno](https://kyverno.io) or a CronJob** | the pod must go and the record stay; nothing more to install | the `XSandbox` object itself must be deleted | the function; old records pruned later |
| **Work inside the sandbox's pod** or **keep the code in the workspace, with [mirrord](https://metalbear.com/mirrord/)** | the issue needs the cluster's runtime, a GPU or the network | the developer's workspace is enough, with cluster traffic | inside the pod; mirrord documented as the alternative |
| **The agent edits files and runs processes** or **edits Kubernetes objects** | Crossplane must not undo the work on its next reconcile | never in a sandbox | files and processes |
| **A pod beside the environment** or **fork into the request path, as [Signadot](https://www.signadot.com) does** | no sidecar, mesh or header passing; it gets no real traffic | test requests must reach the fork through the real services | beside it |
| **`isolated`** or **`connected`**, per environment | real dependencies must not be touched: production | the bug needs the real database or a third party: dev and staging | `none` by default; each environment declares it in the `XApp` |
| **A control plane per cluster** or **one hub with a provider** | sandboxes must run where the bug is, and edges work on their own | one cluster | per cluster: no provider, as decided |
| **Contract checks** or **executable checks of behaviour** | the question is whether it starts and answers | the question is whether a feature works: a request or a browser flow with a pass or a fail, as Signadot's plans | contract in v0.1, behaviour in v0.2 |
| **PerAuth** or **a ServiceAccount** for an agent | `XPolicy` must apply, and audit names the agent | CI runs in the cluster and nothing else is set up | PerAuth recommended; ServiceAccounts with Pod Security |
| **Namespaced kinds** or **cluster-wide** | teams are separated by namespace, and PerAuth's roles apply | the platform team offers something to every team | namespaced; the two templates cluster-wide |
| **Templates as a kind** or **as files or ConfigMaps** | the platform team must own them, with a schema and a status that says whether the cluster can run them | one person, one cluster | kinds, `XAppTemplate` and `XSandboxTemplate`, both optional: an `XApp` or `XSandbox` can set everything itself |
| **Scaffold once** or **keep the template in sync with every application** | teams change their Helm, Kustomize or YAML after day one | never: that is the golden path that failed | scaffold once, by the `new-app` skill; nothing synced back |
| **The sandbox's checks are the gate** or **the pull request's tests are** | never: a sandbox is not reviewed or repeatable | always: Git is the source of truth | the tests; the sandbox's checks are evidence |
| **A revision per environment** or **[Kargo](https://kargo.io)** | promotion is a reviewed field | promotion needs automatic verification between stages | the field; Kargo if it grows |

## Agent tools and runtimes: use, don't build

DARPlane ships no MCP server and runs no agent: it gives the context, the agent's tools give the hands, and its login sets the limits. Whatever tool the
agent uses, Kubernetes checks the same RBAC, and `XPolicy` for a PerAuth login, so the safety does not depend on the tool. Agents bring their own:

| Tool | Role | Note |
|---|---|---|
| `kubectl`, [kubernetes-mcp-server](https://github.com/containers/kubernetes-mcp-server) | Kubernetes tools for an agent in any workspace: a laptop, CI or a cloud workspace | DARPlane ships a recommended kubernetes-mcp-server config file, not a service: Secrets denied, only the toolsets the skills use, the skills as MCP prompts |
| [kagent](https://github.com/kagent-dev/kagent) and [kagent-tools](https://github.com/kagent-dev/tools) | runs agents in the cluster, with its own tools | a client of the kinds; kagent-tools can patch, delete and run a shell unless `--read-only` |
| [HolmesGPT](https://github.com/HolmesGPT/holmesgpt), [k8sgpt](https://github.com/k8sgpt-ai/k8sgpt) | find why something broke | read `XApp` for context during an incident |

## Later, and what would trigger it

| Component | Bring it in when |
|---|---|
| [Argo Rollouts](https://argoproj.github.io/rollouts/) | a team's manifests use it: `XApp` reads its phase, never defines the strategy |
| [gVisor](https://gvisor.dev) or [Kata Containers](https://katacontainers.io), through a `RuntimeClass` | code in a sandbox cannot be trusted, such as code an agent wrote and runs: `XSandbox` sets the class on its pods |
| [agent-sandbox](https://github.com/kubernetes-sigs/agent-sandbox) (SIG Apps) | the agent itself runs in the cluster. Its ideas are already borrowed: templates the platform owns, isolation left to `RuntimeClass`, warm pools and suspend later |
| [vCluster](https://www.vcluster.com) | a sandbox must try CRDs, operators or cluster roles |
| [OpenFeature](https://openfeature.dev) | a sandbox must run with different flag values |
| [prom-label-proxy](https://github.com/prometheus-community/prom-label-proxy) | an agent needs metrics, scoped to one namespace |

## What stays ours

1. `XApp`: where an application's manifests are, where and which version runs, what it must do, and what is linked to it.
2. `XSandbox`: an isolated pod beside one of an `XApp`'s environments, where an agent clones, edits and debugs the code, with the access that
   environment declares.
3. `XAppTemplate` and `XSandboxTemplate`, optional: a scaffold, a manifest starter and sandbox presets, so nobody needs to know Kubernetes to begin.
4. The skills and the platform's description: the workflow, and what exists here.

If one of the components above starts doing one of these, use it instead.
