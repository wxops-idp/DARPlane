<p align="center">
  <img src="docs/assets/images/logo.png" alt="DARPlane" width="160">
</p>

<p align="center">
  <a href="https://github.com/wxops-idp/DARPlane/actions/workflows/ci.yaml"><img alt="CI" src="https://github.com/wxops-idp/DARPlane/actions/workflows/ci.yaml/badge.svg?branch=main"></a>
  <a href="https://github.com/wxops-idp/DARPlane/actions/workflows/e2e.yaml"><img alt="E2E" src="https://github.com/wxops-idp/DARPlane/actions/workflows/e2e.yaml/badge.svg?branch=main"></a>
  <a href="https://github.com/wxops-idp/DARPlane/actions/workflows/ci.yaml"><img alt="Coverage" src="https://img.shields.io/endpoint?url=https://wxops-idp.github.io/DARPlane/badges/coverage.json"></a>
  <a href="https://github.com/wxops-idp/DARPlane/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/wxops-idp/DARPlane?include_prereleases&sort=semver"></a>
  <a href="https://wxops-idp.github.io/DARPlane/"><img alt="Docs" src="https://github.com/wxops-idp/DARPlane/actions/workflows/pages.yml/badge.svg?branch=main"></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/github/license/wxops-idp/DARPlane"></a>
</p>

**Do Application Running, Please:** give your AI agent what a platform engineer knows, and a safe place to work.

DARPlane is a [Crossplane](https://www.crossplane.io/) Configuration: every resource is a kind in the `wxops.cloud` API group.

## Kinds

| Kind | What it does |
|---|---|

## Quick start

On a cluster with Crossplane v2.5 or newer:

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Configuration
metadata:
  name: darplane
spec:
  package: ghcr.io/wxops-idp/darplane:vX.Y.Z   # a version from the releases
```

From source, on a local kind control plane: `make run` (the `crossplane` CLI v2.5.0 and Docker), then `make e2e`; `make stop` removes it.

## Documentation

[wxops-idp.github.io/DARPlane](https://wxops-idp.github.io/DARPlane/) — getting started, guides and one reference page per kind.

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md); for agents, [AGENTS.md](AGENTS.md). Decisions and plans live in [`development-docs/`](development-docs/README.md).

## License

[Apache-2.0](LICENSE)
