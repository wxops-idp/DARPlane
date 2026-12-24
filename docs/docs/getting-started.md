---
title: Getting started
description: "What DARPlane is, how XApp and XSandbox take an agent from an issue to a fix, and how to install it."
nav_order: 2
---

# Getting started
{: .no_toc }

DARPlane, *Do Application Running, Please*, is the bridge between an issue in a running application and the code that fixes it.
{: .fs-5 .fw-300 }

> [!NOTE]
>
> DARPlane is in design: nothing is released yet. This page describes where it is going; the details are in the
> [concept]({{ site.repo_url }}/blob/main/development-docs/concept.md) and
> [RFC-001]({{ site.repo_url }}/blob/main/development-docs/rfc/001-xapp-and-xsandbox.md).

1. TOC
{:toc}

## Why

Developers know their code, not Kubernetes. Agents with `kubectl` see pods, not why an application exists or what healthy means for it. Code,
manifests, Argo CD, docs and on-call live apart, so an incident starts from a pod name. And some bugs only show up in the cluster: a GPU, the network,
real dependencies, a memory limit.

DARPlane puts the application, its context and a safe place to work on it into Kubernetes, where any agent can read them with the tools it already has.

## How it fits together

```mermaid
flowchart TD
    dev([Developer]) <--> agent["Agent, in any workspace<br/>laptop · CI · cloud workspace · pod"]
    agent -->|"its own Kubernetes tools"| sbx
    app["<b>XApp</b><br/>the real application"]
    sbx["<b>XSandbox</b><br/>a pod beside one environment"]
    app -->|"an issue, with its context"| sbx
    sbx -->|"fix, linked to the issue"| pr["Pull request<br/>must pass the tests"]
    pr -->|merged| app
    app --> argo["Argo CD"] --> clusters[("Clusters and edges")]
```

## The kinds

| Kind | What it is | Required |
|---|---|---|
| `XApp` | The real application: where its manifests are, its environments and the clusters they run on, what it must do, who owns it, and links to its code, architecture and docs | yes |
| `XSandbox` | A pod beside one of the `XApp`'s environments, for a few hours, where an agent clones the code, edits, runs and debugs it | yes |
| `XSandboxTemplate` | What a sandbox is made of: a language runtime, devices such as a GPU, debug tools, stand-ins for dependencies | no |
| `XAppTemplate` | A starting point for a new application, used once: starter code and manifests, and preset fields | no |

**`XApp` points at your manifests and never holds them.** Your Helm chart, Kustomize or YAML stay yours. Argo CD deploys each environment, and
shipping is changing a revision in a pull request; or you apply the manifests yourself with `kubectl`, and the `XApp` reads what runs.

## How far a sandbox reaches

Each environment of an `XApp` declares it, so widening it is a reviewed pull request:

| Setting | The sandbox gets | For |
|---|---|---|
| `none` (default) | no sandbox | production, unless your team decides otherwise |
| `isolated` | stand-ins for its dependencies, no real Secrets, no route to private or cluster addresses | where real dependencies must not be touched |
| `connected` | the environment's resources, configuration, Secrets and network | development and staging |

A sandbox never receives the environment's traffic, and it expires on its own, kept as a record of what was tried.

## From an issue to the fix

1. A smoke test in staging fails: the `XApp` shows the pod was OOMKilled.
2. The agent reads the `XApp`: its purpose, contract, dependencies, docs and runbook.
3. It opens an `XSandbox` beside staging, with more memory.
4. Inside it, the agent reproduces the issue and fixes the code, or finds the memory the application needs.
5. A pull request, linked to the issue, must pass the tests. A person merges it, Argo CD ships it, and the `XApp` shows the result.

## What DARPlane is not

- **Not an agent or an MCP server.** Bring any agent and any Kubernetes tool.
- **Not CI or a GitOps engine.** CI builds, Argo CD deploys, and Git is the source of truth.
- **Not a golden path that follows you.** A template starts an application once; after that, the files are yours.
- **Not an access tool.** Agents sign in as themselves, with [PerAuth](https://wxops-idp.github.io/PerAuth/) or a ServiceAccount, and RBAC decides.

## Install

Once the first release is out, on a cluster with:

| Tool | Version |
|------|---------|
| Kubernetes | 1.34 or newer |
| Crossplane | v2.5 or newer |

### From a release

```bash
VERSION=vX.Y.Z   # from the releases
kubectl apply -f - <<EOF
apiVersion: pkg.crossplane.io/v1
kind: Configuration
metadata:
  name: darplane
spec:
  package: ghcr.io/wxops-idp/darplane:$VERSION
EOF
kubectl wait configuration/darplane --for=condition=Healthy --timeout=10m
```

### Check it

```bash
kubectl get configuration darplane   # INSTALLED True, HEALTHY True
kubectl get xrd                       # one per kind, all ESTABLISHED
```

### From source

With the `crossplane` CLI v2.5.0 and Docker: `make run` builds the project and runs it on a local kind control plane; `make stop` removes it.

## Next steps

- [Reference]({{ site.baseurl }}{% link docs/reference/index.md %}): every kind
- [Guides]({{ site.baseurl }}{% link docs/guides/index.md %}): common tasks
