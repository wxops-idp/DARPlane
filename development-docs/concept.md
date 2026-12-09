# DARPlane — concept

Notes from a design discussion on 2026-12-09. Nothing here is built or decided: the next step is to answer the open questions below, then write
RFC-001 for the first slice. What W'xOps Core already tried is in [archived.md](archived.md).

## The gap

- **Agents and dev tools see pods, not applications.** They read logs, events and manifests, but not why the application exists, what code made the
  running image, what it depends on, or what healthy means for it. Without that context, a debugging agent guesses.
- **Reproducing a problem needs an environment nobody has time to build.** A copy of the application with its configuration and dependencies, isolated
  from production, made in minutes and gone when done.
- **GitOps declares the application, but testing and debugging happen outside it.** Ad-hoc `kubectl` sessions, forgotten namespaces and shared staging
  clusters.

## The idea

DARPlane is the **application plane**. It does not deploy applications, since Helm, Kustomize and your GitOps tool already do. Instead it **knows** them,
and gives agents and developers a safe place to **exercise** them.

```
  Git (code, manifests) ──► your GitOps tool ──► the running workload
                                                        │ referenced, never replaced
                                              ┌─────────▼─────────┐
                                              │   XApplication    │  context: image and commit, config, dependencies,
                                              │                   │  environment, health contract, owner
                                              └───┬───────────┬───┘
                               copied into        │           │ read by
                                         ┌────────▼───┐   ┌───▼────────────────┐
                                         │  XSandbox  │◄──┤ agent interface    │  Claude Code, a dev tool, CI
                                         │  ttl: 2h   │   │ (MCP)              │  read context, open and close sandboxes
                                         └────────────┘   └────────────────────┘
```

**The context is the product, and sandboxes are actions on it.** That is the "architecture mesh": DARPlane doesn't manage the network. It maps how an
application is shipped, from code to deployment, so an agent working on it has the whole picture.

## A first slice

| Piece | What it does |
|---|---|
| `XApplication` | Points at a workload the team already deploys and its repository. Read-only: it fills its status with what it finds |
| `XSandbox` | A copy of an `XApplication` in a throwaway namespace, with overrides (image, env, injected resources) and a **mandatory `ttl`**. Deleting it removes everything |
| Agent interface | An MCP server: read an `XApplication`'s context; open, inspect and close a sandbox. Nothing else at first |

## Two rules that keep it from reinventing

1. **Context is gathered, never typed.** `XApplication` reads what already exists:
   - the image's OCI annotations (`org.opencontainers.image.source`, `.revision`) and its build provenance;
   - the GitOps tool's status (the deployed commit);
   - the namespace's owner;
   - the Service and probes.

   A context schema that people fill in by hand is one more catalog, and it drifts.
2. **A sandbox is made by the team's own GitOps tool, not copied by DARPlane.** `XSandbox` creates a second Argo CD Application or Flux Kustomization
   from the same source, pointed at a throwaway namespace (or a vCluster), with overrides. Deleting the `XSandbox` deletes that object, and the GitOps
   tool removes the rest. Copying live objects would mean re-implementing Helm and Kustomize, which is where `XApp` grew heavy.

**Expected shape:** one MCP server, which is what users feel, plus two small kinds. Release order:
1. `XApplication` and a read-only MCP server: useful on its own, with no safety risk.
2. `XSandbox`.

## What it is not

- **Not a deployer.** It never renders a Deployment for the application.
- **Not a network mesh.** No traffic splitting at first: a sandbox gets its own copies and its own hostname.
- **Not an access tool.** Who may open a sandbox is plain Kubernetes RBAC. DARPlane has no dependency on PerAuth, and only shares two conventions with
  it: the `wxops.cloud` group and the `wxops.cloud/owner` namespace label.

## Close to it, and how DARPlane differs

| Tool | What it does | DARPlane |
|---|---|---|
| [Backstage](https://backstage.io) catalog | a catalog of services from `catalog-info.yaml`, for people in a portal | context taken from the cluster and Git, kept live, for agents |
| [Radius](https://radapp.io) | an application graph, for apps defined and deployed through Radius | references what your GitOps tool already deploys; replaces nothing |
| [Score](https://score.dev) | one workload spec, rendered to Helm or Compose | renders no deployment |
| [Signadot](https://www.signadot.com) | sandboxes inside a shared cluster through request routing | whole copies in a throwaway namespace, no routing at first; open source, declared in Git |
| [vCluster](https://www.vcluster.com) | virtual clusters for isolation | doesn't know the application; could serve as a sandbox backend later |
| [mirrord](https://mirrord.dev), [Telepresence](https://telepresence.io), [Okteto](https://www.okteto.com) | connect a local process or a dev pod to the cluster | complementary: the sandbox is a safe target for them, with context |
| Argo CD ApplicationSet PR generator | a preview environment per pull request | adds a ttl, context and agent access; works with any GitOps tool |
| [kagent](https://kagent.dev), k8sgpt, Kubernetes MCP servers | agents that read and act on cluster state | gives them the application's context, and a sandbox instead of production |

Each of these tools covers one part. DARPlane's own part is the join between them: the application's GitOps declaration, a sandbox lifecycle built from
it, and the context an agent reads.

## Open questions

The answers feed the first ADRs and RFC-001. [ADR-001](adr/001-project-shape.md) is taken by the project's shape.

### The product

1. **The first agent:** Claude Code over MCP, CI, or a portal?
2. **The context source:** read Git, which needs repository access, or only what's in the cluster (labels, annotations, the GitOps tool's records)?
3. **Runtime:** Crossplane suits `XSandbox`'s lifecycle and `XApplication`'s status, but the MCP server is a running service outside it. That needs an
   ADR before RFC-001.
4. **Data in a sandbox:** the same Secrets, copies of them, or stand-ins? This is the safety question.
5. **Enforcing the ttl:** what deletes an expired `XSandbox` on time? Crossplane doesn't expire anything by itself.
6. **Which GitOps tools to support first** for sandboxes: Argo CD, Flux, or both.

### Many clusters

W'xOps Core's
[multi-cluster direction](https://github.com/wxops-idp/wxops-core/blob/main/development-docs/core-ideas/multi-cluster.md) is the starting default.
It was never built. Its principles:

- **Manage clusters, never provision them.** Kubernetes only.
- **The spoke dials out:** the hub holds no spoke credential.
- **The hub is never on the runtime path.**
- **Crossplane runs on each cluster.**

The questions for DARPlane:

7. **Where DARPlane runs:** on every cluster with its own Crossplane (Core's recommendation, no hub-to-spoke credential), or one hub. One per cluster
   is simpler and safer, but then the MCP server must find applications across clusters.
8. **One application on many clusters:** one `XApplication` per cluster, or one logical application with an instance per cluster? This needs a
   per-cluster identity (environment, name, role). Core left that open, between a ConfigMap and a Crossplane `EnvironmentConfig`.
9. **The agent's view of a fleet:** one MCP server per cluster that the agent picks, or one fleet view built from what the spokes **push**? Pulling
   from the hub would put spoke credentials back on the hub.
10. **Where a sandbox lands:** in the source application's cluster, or on a dedicated sandbox cluster? A sandbox elsewhere needs the application's
    secrets and dependencies reachable across clusters. That's naming and connectivity, so MilkyDNS's ground, not DARPlane's.
