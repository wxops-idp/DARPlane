# RFC-001: XApp, XSandbox and XSandboxTemplate

## Status

Draft — 2026-12-24 · no issue yet

## Summary

The first three kinds of the [concept](../concept.md): `XApp` deploys one application's environments through Argo CD, or reads the workloads a team
applies with `kubectl`, and gathers their status;
`XSandbox` runs a pod beside one environment where an agent works on the code; `XSandboxTemplate` says what that pod is made of. `XAppTemplate`,
skills and checks of behaviour are RFC-002.

## Design

All three are in API group `wxops.cloud`, version `v1alpha1`, each with a Go function that sets readiness itself. Every array has `maxItems` and every
string a `maxLength`, as [CONTRIBUTING.md](../../CONTRIBUTING.md) requires.

### Which cluster am I

Each cluster or edge runs its own control plane. It learns its name from one `EnvironmentConfig`, `darplane`, created at install:
`data: { cluster: hub }`. The functions read it as a required resource. **A control plane acts only on the environments whose `cluster` is its own**;
the same `XApp`, applied from Git to every cluster it names, does the right thing on each.

### XApp (namespaced)

| Field | Type | Notes |
|---|---|---|
| `purpose` | string | why the application exists, in a sentence |
| `source.repo`, `source.path` | string | where the manifests are: Helm, Kustomize or YAML, detected by Argo CD; required for `argocd` only |
| `environments[]` | max 10 | `name`, `cluster`, `namespace`, `revision`, optional `path`, `deployedBy`: `argocd` (default) or `kubectl`, `sandboxes`: `none` (default), `isolated` or `connected` |
| `contract` | object | `port`, `health` (an HTTP path), `needs[]` (dependency types, such as `postgres`) |
| `owner` | object | `team`, `onCall`, `runbook` |
| `links` | object | `code`, `architecture`, `docs` |
| `sandbox` | object | `args[]`, `env{}`: applied in a sandbox only |

An environment is deployed one of two ways, and both are tested.

**`deployedBy: argocd`.** For each such environment on this cluster, the function composes one Argo CD `Application` in the `XApp`'s namespace,
named `<xapp>-<environment>`:

- `spec.project` is the `XApp`'s namespace: an `AppProject` per team namespace is a documented prerequisite, as are
  [applications in any namespace](https://argo-cd.readthedocs.io/en/stable/operator-manual/app-any-namespace/).
- `destination` is this cluster (`https://kubernetes.default.svc`) and the environment's namespace; `source` is `repo`, `revision` and
  `path` (the environment's, or `source.path`).
- `syncPolicy.automated` with `selfHeal: true` and `prune: true`; **no `resources-finalizer`**, so deleting the `XApp` leaves the workloads running.

**`deployedBy: kubectl`.** The team applies its manifests itself, with `kubectl apply` or any tool, and the function composes nothing. It reads the
Deployments and StatefulSets in the environment's namespace labelled `wxops.cloud/app: <xapp>`. `revision` is optional: the commit the code is at, the
default a sandbox clones. Nothing is deleted with the `XApp`, because nothing was created by it.

Status: `environments[]` with `name`, `deployedBy`, `healthy`, `images[]` and `message`, and `synced` for `argocd`. For `argocd` it is read from the
`Application`; for `kubectl`, from the workloads: healthy when every replica is ready. The `XApp` is ready when every environment on this cluster is
healthy, and synced where Argo CD deploys it.

An `XSandbox` works the same for both: it reads the environment's workload, whoever applied it.

### Examples

`XApp` has two examples, one per way of deploying, which share one raw manifest:

| File | Holds |
|---|---|
| `examples/manifests/checkout.yaml` | a Deployment and a Service labelled `wxops.cloud/app: checkout`: agnhost's `netexec`, which answers `/healthz` on 8080 |
| `examples/xapp.yaml` | `checkout` with `deployedBy: argocd`, syncing `examples/manifests/` from this repository; the reference page's example |
| `examples/xapp-kubectl.yaml` | `checkout` with `deployedBy: kubectl`, after `kubectl apply -f examples/manifests/checkout.yaml` |
| `examples/xsandboxtemplate.yaml`, `examples/xsandbox.yaml` | a template, and a sandbox beside the `kubectl` example's environment |

### XSandboxTemplate (cluster-scoped)

| Field | Type | Notes |
|---|---|---|
| `image` | string | the language runtime and build tools; the agent's commands run here |
| `runtimeClassName` | string | empty is the default runtime, runc |
| `devices` | map | extended resources, such as `nvidia.com/gpu: 1` |
| `standIns` | map, max 10 | per dependency type: `image`, `port`, `env{}`; used by `isolated` sandboxes |

It composes nothing. Its function sets `status.ready` and `status.reasons`: the runtime class exists, and some node offers each device.

### XSandbox (namespaced)

| Field | Type | Notes |
|---|---|---|
| `app.name`, `app.namespace` | string | the `XApp` |
| `environment` | string | one of its environments on this cluster; the `XSandbox` must be in that environment's namespace |
| `revision` | string | the commit or branch to clone |
| `template` | string | an `XSandboxTemplate`; required in v0.1 |
| `workload` | string | `deployment/<name>` or `statefulset/<name>`; optional when the namespace has only one |
| `resources` | object | wins over the workload's |
| `args[]`, `env{}` | | win over the `XApp`'s `sandbox` settings |
| `debug.port` | integer | a port a debugger listens on, for port-forwarding |
| `ttl` | duration | default `4h`, at most `24h` |

The function reads the `XApp`, the template, the environment's workload and the `darplane` `EnvironmentConfig`, then:

1. **Refuses** with a `Synced=False` reason when the environment is not on this cluster, is `sandboxes: none`, or is not this namespace.
2. **Composes a Pod `sandbox-<name>`:** an init container clones `revision` into an `emptyDir` with a read-only token the platform team provides (a
   Secret named in the `EnvironmentConfig`); the main container runs the template's `image` with `sleep infinity`, so the agent decides every command.
   Labels are `wxops.cloud/sandbox: <name>` only, so no Service selects it. The readiness probe is `contract.health` on `contract.port`. Security context
   meets Pod Security `restricted`; no ServiceAccount token is mounted.
3. **`connected`:** copies the workload's first container's `resources`, `env` and `envFrom`, and the Secret and ConfigMap volumes it mounts, by name.
   Then the `XApp`'s `sandbox` settings and the `XSandbox`'s own fields override them. A NetworkPolicy gives the pod the egress of the policies
   that select the workload's pods.
4. **`isolated`:** one Pod and Service per entry of `contract.needs`, from the template's `standIns`, named `<name>-<need>`, and no copied Secrets.
   A NetworkPolicy allows egress to DNS, the stand-ins, and public addresses only: private and cluster ranges are denied, so the real database cannot be
   reached. Plain NetworkPolicy cannot match host names; an allowlist of hosts needs Cilium or Calico, later.
5. **Expires:** once `creationTimestamp + ttl` has passed, it composes nothing, and Crossplane deletes the pod and stand-ins. The `XSandbox` stays,
   `Expired`.

Status: `pod`, `access`, `copiedFrom`, `standIns` (their addresses, for the agent to wire), `expiresAt`, `meetsContract` (the pod's readiness), and
`checks[]`: one for the contract, one per need (`stand-in`, `connected`, or `missing`).

### RBAC

One ClusterRole in `deploy/`, aggregated to Crossplane: read Deployments, StatefulSets, NetworkPolicies, RuntimeClasses and Nodes; write Argo CD
`Application`s, Pods, Services and NetworkPolicies. **No verb on Secrets:** a sandbox names them, the kubelet mounts them.

### Out of scope

`XAppTemplate` and scaffolding, skills, checks of behaviour, Argo Rollouts status, several services in one sandbox, host allowlists, hiding the
environment from the agent, Flux.

## Rollout

Each kind is one pull request, as [AGENTS.md](../../AGENTS.md) defines: `definition.yaml`, composition, Go function, one example, one e2e test, one
doc page. `XApp` is the exception: two examples and two e2e tests, one per way of deploying; the `kubectl` one comes first, as it
needs no Argo CD.

- [ ] **Exec into sandbox pods only:** check whether a ValidatingAdmissionPolicy sees `pods/exec` requests and their pod name. The answer goes into
  open question 1 before the `XSandbox` pull request.
- [ ] **`XApp` with `kubectl`** — the e2e test applies `examples/manifests/checkout.yaml` with `kubectl`, then `examples/xapp-kubectl.yaml`: no
  `Application` is created, the status shows the workload healthy with its image, and changing its image to one that cannot be pulled turns it unhealthy.
- [ ] **Argo CD in `make run`,** with applications in any namespace switched on — an `Application` in a team namespace syncs.
- [ ] **`XApp` with Argo CD** — the e2e test creates `examples/xapp.yaml` with an environment on this cluster and one elsewhere: one `Application`
  exists, the status shows it synced and healthy, and deleting the `XApp` leaves the workload running.
- [ ] **`XSandboxTemplate`** — the e2e test sees `ready: false` with a reason for a missing runtime class, and `ready: true` without one.
- [ ] **`XSandbox`, `isolated`** — the e2e test sees the pod ready once a server listens on the contract, its stand-ins reachable, a pod in another
  namespace unreachable, and everything but the `XSandbox` gone after a short `ttl`.
- [ ] **`XSandbox`, `connected`** — beside the `kubectl` example, the e2e test sees the workload's environment variables and Secret names in the
  pod, the larger memory limit, and no Service endpoint for it.
- [ ] **The ClusterRole,** reviewed: no verb on Secrets.

## Open questions

1. **Exec only into sandbox pods.** Proposed: an `XPolicy` on `pods/exec` for the agent group, allowing only pods named `sandbox-…`. Decided by the
   first rollout step.
2. **A Pod, or a StatefulSet of one.** A bare Pod is not recreated after a node drain, and the clone is lost. Proposed: a Pod; the agent's work lives
   in its workspace and Git, and a lost sandbox is opened again.
3. **The application starts only when the agent starts it** (concept question 11). Proposed: yes, `sleep infinity`, so a `connected` sandbox consumes
   nothing until asked.
4. **No ServiceAccount** in `connected` (concept question 12). Proposed: yes for v0.1; borrowing the workload's is a later, per-environment option.
5. **ResourceQuota** (concept question 13). Proposed: report the namespace's remaining quota in status when the pod cannot be created.
6. **The name `kubectl`.** It means any tool but Argo CD: `kubectl`, the Helm CLI, a CI job. Proposed: keep `kubectl`, the common case, and say so
   in the field's description.
7. **The Argo CD e2e test needs this repository on GitHub.** Argo CD syncs `examples/manifests/` at the commit under test. Proposed: accept it in CI;
   an in-cluster Git server only if it proves flaky.
