# frpcman

`frpcman` is a Go daemon that watches Kubernetes `NodePort` services and keeps a local `frpc` configuration in sync.

## Features

- Watches `Service` and `Node` objects with Kubernetes informers.
- Selects services with `frpcman.io/expose=true` by default.
- Expands each `NodePort` service into `Node InternalIP + NodePort` TCP proxies.
- Renders a deterministic `frpc` config where `remotePort == nodePort`.
- Atomically writes the config and runs a reload command when it changes.
- Logs reachability warnings without blocking config generation.

## Run

```bash
go run ./cmd/frpcman -config ./config.example.yaml
```

## Build

```bash
make test
make build
```

Release archives for Linux `amd64` and `arm64`:

```bash
make release-artifacts VERSION=v0.1.0
```

## GitHub Release

Pushing a tag like `v0.1.0` triggers [release.yml](/root/frpcman/.github/workflows/release.yml), which:

- runs `make test`
- builds Linux `amd64` and `arm64` tarballs
- generates `dist/checksums.txt`
- publishes a GitHub Release with the built artifacts attached

## Config

Start from [`config.example.yaml`](/root/frpcman/config.example.yaml) and adapt:

- `kubeconfig`: kubeconfig path. If omitted, `~/.kube/config` is tried before in-cluster config.
- `annotationKey`: annotation checked for `"true"`.
- `frps.*`: FRP server endpoint and token auth.
- `frpc.configPath`: rendered `frpc` TOML destination.
- `frpc.reloadMode`: `command` or `signal`.
- `frpc.reloadCommand`: command executed after config updates.
