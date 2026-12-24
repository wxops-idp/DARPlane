# Close to DARPlane

Tools and products near DARPlane, and how it differs. Checked in December 2026; the idea itself is in [concept.md](concept.md).

## Open source

| Tool | What it does | DARPlane |
|---|---|---|
| [Coder](https://coder.com) (AGPL) | self-hosted workspaces from Terraform templates; its own agents and third-party agents work inside them | **the closest to `XSandbox` and its templates.** DARPlane's are Kubernetes kinds beside an `XApp`'s environment, with the access it declares, tied to how the application ships |
| [DevPod](https://github.com/loft-sh/devpod) | development environments from a `devcontainer.json`, on Kubernetes and elsewhere | the same idea of a workspace; DARPlane adds the application around it |
| [mirrord](https://metalbear.com/mirrord/) | runs local or agent code as if it were inside a pod, with no build | an option when the code stays in the developer's workspace |
| [kubernetes-mcp-server](https://github.com/containers/kubernetes-mcp-server), [kagent](https://github.com/kagent-dev/kagent) | give agents Kubernetes tools, or run agents | how agents reach DARPlane: its kinds are what they read and write |
| [HolmesGPT](https://github.com/HolmesGPT/holmesgpt), [k8sgpt](https://github.com/k8sgpt-ai/k8sgpt) | find why something broke in a real environment | DARPlane reproduces it in a sandbox and fixes the code; the `XApp` gives them context |
| [Kargo](https://kargo.io) | promotes versions through stages, with verification | a revision per environment in the `XApp`; if promotion needs more, Kargo |
| [KubeVela](https://kubevela.io), [Radius](https://radapp.io), [Score](https://score.dev) | describe an application and deliver it | `XApp` points at the team's manifests and never replaces them |
| [agent-sandbox](https://github.com/kubernetes-sigs/agent-sandbox) (SIG Apps) | an isolated pod where an agent runs code | isolates the application's code the agent works on, not the agent; its template idea is borrowed |
| [Backstage](https://backstage.io) | a catalog for people | the links live on the application in the cluster, next to its status |

## Commercial

| Product | What it does | DARPlane |
|---|---|---|
| [Okteto](https://www.okteto.com) | development environments in your cluster, with coding agents (AI in beta) | runs no agent; shaped by an `XApp`, open source |
| [Signadot](https://www.signadot.com) | forks the changed Deployments with a new image and routes test requests to them; skills, MCP and plans for agents | forks nothing into the request path; its plans are the model for checks of behaviour |
| [Release](https://release.com), [Bunnyshell](https://www.bunnyshell.com), [Qovery](https://www.qovery.com) | a full preview environment per pull request | one application's code, not a whole stack |
| [Akuity](https://akuity.io) | Argo CD and Kargo with AI agents for deployments, on-call and promotion risk | the same context, open source, on the application itself |
| [Upbound](https://docs.upbound.io/guides/intelligent-control-planes/) | an index of control planes for agents; models inside Crossplane functions | about one application and the work on it; no model in a function |
| Google [App Hub and Gemini Cloud Assist](https://cloud.google.com/blog/products/application-development/an-application-centric-ai-powered-cloud) | design, deploy and troubleshoot an application with AI | the closest idea; that one is closed and for Google Cloud |
| [Port](https://www.port.io), Cortex, OpsLevel | catalogs with AI agents | plain Kubernetes resources, with nothing hosted |

## What this means for DARPlane

**Where it can lose.** `XSandbox` alone competes with Coder and Okteto, which are mature and built for agents. `XApp` alone competes with KubeVela,
Radius and Score. DARPlane's case is the two together, open source and self-hosted: the issue in the running application, and a sandbox beside it to
fix the code. Every RFC should strengthen that link, not one kind on its own.

**One word, two meanings.** "Sandbox" also means a place that isolates the agent, such as SIG Apps' `Sandbox`, E2B or Daytona. `XSandbox` isolates the
application's code the agent works on; the docs say so wherever the word first appears.
