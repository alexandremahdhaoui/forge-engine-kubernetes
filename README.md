# forge-engine-kubernetes

forge-engine-kubernetes holds the engines that create a test environment with Kubernetes on this machine. An engine is a program that forge starts. A test environment is everything that a test needs around it, for example a Kubernetes cluster.

| Engine | What it creates | Needs |
|---|---|---|
| [testenv-kind](cmd/testenv-kind/docs/usage.md) | one Kubernetes cluster for each test environment | `kind`, `docker` or `podman` |
| [testenv-lcr](cmd/testenv-lcr/docs/usage.md) | an image registry with TLS in the cluster | a cluster, `docker` or `podman`, `helm`, `kubectl` |
| [testenv-helm-install](cmd/testenv-helm-install/docs/usage.md) | installed charts, the packages of Kubernetes | a cluster, `helm`, `kubectl`, `git` |

## How to use an engine

Write the complete address of the engine into an alias of `forge.yaml`:

```yaml
engines:
  - alias: setup-cluster
    type: testenv
    testenv:
      - engine: forge://github.com/alexandremahdhaoui/forge-engine-kubernetes/cmd/testenv-kind

test:
  - name: integration
    runner: forge://go-test
    testenv: alias://setup-cluster
```

The engines run in the order of the list. Each engine receives the results of the engines before it. forge deletes the environment in the reverse order after the test.

## How to test this repository

```bash
forge build
forge test-all
```

The stage `cluster` creates a real cluster, so it needs all programs of the table. Every other stage needs only Go and git.

The engines came from the repository [forge](https://github.com/alexandremahdhaoui/forge). The commits before the move are part of this history. The engine [testenv-stack](https://github.com/alexandremahdhaoui/forge/blob/main/cmd/testenv-stack/docs/usage.md) starts plain programs without Kubernetes and belongs to forge.
