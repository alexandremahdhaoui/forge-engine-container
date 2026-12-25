# forge-engine-container

forge-engine-container holds the engines that build a container image. An engine is a program that forge starts.

| Engine | What it does | Needs |
|---|---|---|
| [container-build](cmd/container-build/docs/usage.md) | builds an image from a Containerfile | `docker` or `podman` |
| [container-build-simple](cmd/container-build-simple/docs/usage.md) | packs finished programs into an image without a Containerfile | nothing |

## How to use an engine

Write the complete address of the engine into `forge.yaml`:

```yaml
build:
  - name: my-app
    src: ./Containerfile
    engine: forge://github.com/alexandremahdhaoui/forge-engine-container/cmd/container-build
```

Set the variable `CONTAINER_BUILD_ENGINE` to `docker`, `podman` or `kaniko` for container-build.

## How to test this repository

```bash
forge build
forge test-all
```

The stage `integration` builds real images with `docker`, `podman` and `kaniko`. A test skips itself when its program is missing. Every other stage needs only Go and git.

The engines came from the repository [forge](https://github.com/alexandremahdhaoui/forge). The commits before the move are part of this history.
