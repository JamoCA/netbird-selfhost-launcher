# NetBird CLI: the `expose` command

`netbird expose` publishes a local port to the public internet through
NetBird's built-in reverse proxy. It behaves like ngrok or `cloudflared
tunnel`: run one command, get a public URL, and the tunnel stays up until you
stop the command. No dashboard clicks, no firewall changes, no port
forwarding on your router.

Written against NetBird client v0.74.7 (the version installed on this
machine) and the official NetBird documentation.

## What it does

When you run `netbird expose`, the CLI asks the local NetBird daemon to
register an ephemeral service with the management server. NetBird's proxy
cluster then terminates public traffic and relays it over your existing
WireGuard connection to the local port you named. The service exists only
while the command is running; stop it and the public endpoint disappears.

Typical uses: showing a local dev site to a client, receiving webhooks on a
laptop, temporary database tunnels, or sharing a CommandBox server without
deploying it anywhere.

## Prerequisites

1. The NetBird client is installed and connected. Check with
   `netbird status`; connect with `netbird up`.
2. An administrator has enabled the **Peer Expose** feature for the account:
   in the dashboard under **Settings > Clients**, toggle on Peer Expose and
   (optionally) pick which peer groups may use it. Via the API, set
   `peer_expose_enabled` to `true` and optionally list `peer_expose_groups`.
3. If peer group restrictions are set, the exposing peer must belong to one
   of the allowed groups.
4. Self-hosted NetBird needs the reverse proxy feature configured on the
   server side (see the NetBird self-hosted docs, "Enable Reverse Proxy
   Feature"). The public hostname of exposed services comes from that proxy
   configuration.

## Basic usage

```
netbird expose <port> [flags]
```

Expose a local HTTP server on port 8080:

```
netbird expose 8080
```

The command prints the public URL and then blocks. Leave it running; the
tunnel lives exactly as long as the process does. Press Ctrl+C to stop and
immediately remove the public endpoint.

## Flags

| Flag | Applies to | Description |
|------|-----------|-------------|
| `--protocol <p>` | all | `http` (default), `https`, `tcp`, `udp`, or `tls` |
| `--with-password <pw>` | http/https | Require a password to reach the service |
| `--with-pin <pin>` | http/https | Require a 6 digit numeric PIN |
| `--with-user-groups <g1,g2>` | http/https | Restrict access to SSO user groups |
| `--with-custom-domain <host>` | all | Serve on a custom domain already configured for the account |
| `--with-external-port <n>` | tcp/udp/tls | Public-facing port on the proxy (defaults to the target port) |
| `--with-name-prefix <prefix>` | all | Prefix for the generated service name; lowercase letters, digits, hyphens, 1-32 chars |

Notes:

- The authentication flags (`--with-password`, `--with-pin`,
  `--with-user-groups`) only work with HTTP and HTTPS. They can be combined;
  for example a service can accept either a password or an SSO login.
- Services with no auth flag are public to anyone with the URL.
- For layer 4 protocols (tcp/udp/tls) there is no HTTP auth layer; treat the
  exposed port as internet-facing and secure the service itself.

## Examples

```
# Dev site with password protection
netbird expose --with-password safe-pass 8080

# Postgres over TCP
netbird expose --protocol tcp 5432

# TCP with a different public port
netbird expose --protocol tcp --with-external-port 15432 5432

# TLS passthrough on a custom domain
netbird expose --protocol tls --with-custom-domain tls.example.com 4443

# Recognizable URL and SSO group restriction
netbird expose --with-name-prefix demo --with-user-groups devops,Backend 8080

# PIN-protected webhook receiver
netbird expose --with-pin 123456 3000
```

## Public URL format

- HTTP/HTTPS: `https://<prefix>-<random>.<proxy-domain>` where
  `<proxy-domain>` is NetBird's proxy domain (or your own on self-hosted
  installs). Without `--with-name-prefix` the whole name is random.
- L4 (tcp/udp/tls): `<name>.<proxy-domain>:<port>` where the port is the
  external port (the target port unless `--with-external-port` is given).

The exact URL is printed when the command starts, so the reliable way to get
it is to read the command output.

## Session lifecycle

- The client renews the session every 30 seconds; the server gives each
  session a 90 second TTL that resets on renewal.
- Ctrl+C (or normal process exit) removes the service immediately.
- If the process is killed or loses its network, the service lingers until
  the 90 second TTL expires, then is removed.
- A management server restart removes ephemeral services immediately.
- Limit: 10 simultaneous expose sessions per peer. Exceeding it returns an
  error; stop an existing session first.

There is no `netbird expose list` or `netbird expose stop`. To see what you
have exposed from a machine, look for running `netbird expose` processes; to
stop one, end that process (Ctrl+C in its window, or kill the PID).

## Differences from dashboard-created proxy services

Services created in the NetBird dashboard are permanent: no TTL, support for
path-based routing and header auth, and they survive reboots. CLI-exposed
services are ephemeral, single-target, capped at 10 per peer, and vanish
when the command stops. Use the CLI for temporary sharing, the dashboard for
anything that should stay up.

## Troubleshooting

| Symptom | Fix |
|---------|-----|
| `client is not running` | Run `netbird up` first |
| Permission denied | Have an admin enable Peer Expose; check your peer's group membership |
| Maximum sessions reached | You already have 10 sessions; stop one |
| Invalid name prefix | Lowercase letters, digits, hyphens only; 1-32 characters |
| URL loads but the app does not | Confirm the local service listens on the port you exposed, and on an interface reachable from localhost |

## Sources

- `netbird expose --help` (client v0.74.7)
- https://docs.netbird.io/manage/reverse-proxy/expose-from-cli
- https://docs.netbird.io/manage/reverse-proxy
- https://netbird.io/knowledge-hub/expose-command
