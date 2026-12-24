# What W'xOps Core already built: `XApp` and Darlane

W'xOps Core (archived) had `XApp`, which composed a whole application, and the Darlane twin, a block inside it. **Neither is carried into DARPlane.**
This page keeps what they taught, so DARPlane starts from scratch without relearning it. The sources stay in Core:
[the `XApp` reference](https://github.com/wxops-idp/wxops-core/blob/main/docs/api-reference/tenant/app.md) and
[the Darlane design](https://github.com/wxops-idp/wxops-core/blob/main/development-docs/core-ideas/darlane.md).

DARPlane reuses the name `XApp` for a different, thin kind that points at a team's manifests instead of holding them; on this page, `XApp` means
W'xOps Core's.

## What they did, and what DARPlane does with it

| Core feature | What it did | In DARPlane |
|---|---|---|
| Application scaffold | Deployment, Service, Traefik IngressRoute, cert-manager Certificate, PodMonitor, PVCs, ServiceAccount from ~90 fields | **Dropped**: teams deploy with Helm, Kustomize and GitOps; DARPlane's `XApp` references the result |
| The namespace decides the owner | `wxops.cloud/owner` on the namespace; no owner meant fail closed | **Kept as a convention**: DARPlane's `XApp` reads the same label |
| Environment and production guard | `environment` label; a prod twin needed `productionOverride: true` | **Kept as an idea**: a sandbox made from production needs an explicit opt-in |
| Golden-path probes | `/healthz` and `/readyz` assumed | **Becomes context**: the health contract is recorded, not imposed |
| Twin Deployment | `<app>-darlane` beside the app, scaled to zero, same env and secrets | **Reborn as `XSandbox`**: its own namespace and its own resource |
| Twin overrides | `darlane.env`, image, command, resources | **Sandbox overrides**, from scratch |
| Code into the pod | `fileSync`, a writable volume for hot reload | **Later**, through the agent interface |
| Real traffic to the twin | weighted, sticky-cookie and header routing (TraefikService) | **Dropped**: networking, out of scope at first |
| Telemetry port | a Service for OTel or Prometheus scraping | **Later** |
| Twin lifetime | a `ttl` field, never enforced | **Enforced from day one** |
| Session safety | platform-owned tools image, audit for production sessions, payloads stay in the cluster | **Kept as principles** for the agent interface |
| Access | a ServiceAccount created, RBAC never composed | **Kept**: RBAC stays outside DARPlane |

## Lessons

- **One kind doing everything is hard to keep.** `XApp` was 1,227 lines of KCL and 11 golden test cases, and every new field touched all of them. Keep
  each DARPlane kind to one job.
- **A twin inside the app's resource can't expire.** Crossplane recreated whatever was deleted from under the XR, so the `ttl` was never enforced. A
  sandbox must be its own resource, so deleting it removes everything.
- **Composing the workload made DARPlane the deployer.** That competes with the team's own tools. Referencing their workload doesn't.
- **KCL embedded in YAML was hard to debug.** DARPlane writes its functions in Go, Python or KCL as real projects, with unit tests
  ([ADR-001](adr/001-project-shape.md)).
