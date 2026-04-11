# frpcman

`frpcman` is a Go daemon that watches Kubernetes `NodePort` services and keeps a local `frpc` configuration in sync.

## Features

- Watches `Service` and `Node` objects with Kubernetes informers.
- Selects services with `frpcman.io/expose=true` by default.
- Expands each `NodePort` service into `Node InternalIP + NodePort` TCP proxies.
- Renders a deterministic `frpc` config where `remotePort == nodePort`.
- Atomically writes the config and runs a reload command when it changes.
- Logs reachability warnings without blocking config generation.

## How It Works

- `frpcman` watches all Kubernetes `Service` and `Node` objects.
- When a `Service` is `type: NodePort` and has `frpcman.io/expose=true`, `frpcman` treats it as a publishable service.
- For every matching `NodePort` and every Kubernetes node `InternalIP`, it creates one FRP TCP proxy:
  - `localIP = Node InternalIP`
  - `localPort = NodePort`
  - `remotePort = NodePort`
- It writes the full `frpc` config to the path you configure, then runs the reload command you provide.

## Requirements

- A reachable Kubernetes cluster.
- A machine running this daemon that can access each node's `InternalIP:NodePort`.
- `frpc` already installed on that machine.
- An `frps` server address, port, and token.
- A kubeconfig file on the host, or an in-cluster environment if you run it inside Kubernetes.

## Quick Start

1. Build or download the binary.
2. Prepare `frpcman` config.
3. Make sure `frpc` can be reloaded by command or signal.
4. Mark target `NodePort` services with the expose annotation.
5. Start `frpcman`.

## Build From Source

```bash
make test
make build
```

Local binary output:

```bash
./dist/frpcman -version
```

Build release archives for Linux `amd64` and `arm64`:

```bash
make release-artifacts VERSION=v0.1.0
```

Artifacts are generated in `./dist/`.

## Install From Release Package

Example deployment on a Linux host:

```bash
tar -xzf frpcman-v0.1.0-linux-amd64.tar.gz
sudo install -m 0755 frpcman-v0.1.0-linux-amd64/frpcman /usr/local/bin/frpcman
sudo mkdir -p /etc/frpcman
sudo cp frpcman-v0.1.0-linux-amd64/config.example.yaml /etc/frpcman/config.yaml
sudo cp frpcman-v0.1.0-linux-amd64/frpcman.service /etc/systemd/system/frpcman.service
```

## GitHub Release

Pushing a tag like `v0.1.0` triggers [release.yml](/root/frpcman/.github/workflows/release.yml), which:

- runs `make test`
- builds Linux `amd64` and `arm64` tarballs
- generates `dist/checksums.txt`
- publishes a GitHub Release with the built artifacts attached

## Config

Start from [`config.example.yaml`](/root/frpcman/config.example.yaml):

```yaml
kubeconfig: /root/.kube/config
annotationFilterEnabled: true
annotationKey: frpcman.io/expose
healthCheck:
  timeoutSeconds: 2
frps:
  serverAddr: 127.0.0.1
  serverPort: 7000
  auth:
    token: your-frp-token
  transport:
    tls:
      # enable: true
      # serverName: frps.example.com
      # trustedCaFile: /etc/frpcman/ca.crt
      # certFile: /etc/frpcman/client.crt
      # keyFile: /etc/frpcman/client.key
frpc:
  configPath: /etc/frpcman/frpc.toml
  reloadMode: command
  reloadCommand: systemctl reload frpc
```

Fields:

- `kubeconfig`: kubeconfig path. If omitted, `~/.kube/config` is tried before in-cluster config.
- `annotationFilterEnabled`: when `true`, only `NodePort` services with `annotationKey: "true"` are published; when `false`, all `NodePort` services are published. Default is `true`.
- `annotationKey`: annotation key checked for `"true"`. Default is `frpcman.io/expose`.
- `healthCheck.timeoutSeconds`: timeout for warning-only TCP reachability checks.
- `frps.*`: FRP server endpoint and token auth.
- `frps.transport.tls.*`: optional client transport hardening rendered into `frpc` config.
  You can enable TLS explicitly, pin the expected server name, trust a custom CA, or provide client cert and key for mutual TLS.
- `frpc.configPath`: rendered `frpc` TOML destination.
- `frpc.reloadMode`: `command` or `signal`.
- `frpc.reloadCommand`: command executed after config updates.
  - It only runs when the rendered config content actually changes.
  - When `reloadMode: command`, example: `systemctl reload frpc`
  - When `reloadMode: signal`, format must be `<signal> <pid>`, for example: `HUP 1234`

## frpc Integration

`frpcman` does not start `frpc` for you. It only maintains the generated config and triggers reload.

Typical model:

1. Install and configure `frpc` as a long-running service.
2. Point `frpcman` to a generated config path such as `/etc/frpcman/frpc.toml`.
3. Set `frpc.reloadCommand` so `frpcman` can tell `frpc` to reload after config changes.

Example `frpc` systemd workflow:

- `frpc` service reads `/etc/frpcman/frpc.toml`
- `frpcman` updates `/etc/frpcman/frpc.toml`
- `frpcman` runs `systemctl reload frpc`

## Optional Client Security

If you want stronger client-to-`frps` transport security, `frpcman` can optionally render TLS-related client settings into the generated `frpc.toml`.

Example:

```yaml
frps:
  serverAddr: frps.example.com
  serverPort: 7000
  auth:
    token: your-frp-token
  transport:
    tls:
      enable: true
      serverName: frps.example.com
      trustedCaFile: /etc/frpcman/ca.crt
      certFile: /etc/frpcman/client.crt
      keyFile: /etc/frpcman/client.key
```

This is fully optional. If you leave it unset, `frpcman` will not render any extra TLS fields and `frpc` keeps its own defaults.

## Mark A Service For Exposure

When `annotationFilterEnabled: true`, only `NodePort` services with the annotation value `"true"` are published.
When `annotationFilterEnabled: false`, all `NodePort` services are published and `annotationKey` is ignored.

Example:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: demo
  namespace: default
  annotations:
    frpcman.io/expose: "true"
spec:
  type: NodePort
  selector:
    app: demo
  ports:
    - name: http
      port: 80
      targetPort: 8080
      nodePort: 30080
```

With the example above, `frpcman` will generate one FRP proxy per node, all using `remotePort = 30080`.

## Run

Run directly:

```bash
./dist/frpcman -config /etc/frpcman/config.yaml
```

Or from source:

```bash
go run ./cmd/frpcman -config ./config.example.yaml
```

## Run As systemd

The provided unit file is [`frpcman.service`](/root/frpcman/frpcman.service).

Example:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now frpcman
sudo systemctl status frpcman
```

Default command in the unit:

```bash
/usr/local/bin/frpcman -config /etc/frpcman/config.yaml
```

## What To Expect

- When a matching `NodePort` service is created, `frpcman` rewrites the target `frpc` config.
- When a service port changes or a service is deleted, the generated `frpc` config is reconciled.
- When a new Kubernetes node appears, additional proxies are added for that node's `InternalIP`.
- If `InternalIP:NodePort` is temporarily unreachable, `frpcman` logs a warning but still keeps the proxy in config.

## Verify

Useful checks after startup:

```bash
systemctl status frpcman
journalctl -u frpcman -f
cat /etc/frpcman/frpc.toml
```

You can also inspect version metadata:

```bash
frpcman -version
```
