# netbird-launcher

A small Windows terminal app that shares a running CommandBox server over
the internet using NetBird's `expose` command. Pick a server from a list,
set a few options, and the tunnel opens in its own console window with a
public `https://` URL you can hand to anyone.

I wrote it because typing
`netbird expose --protocol http --with-password whatever 8842` gets old,
and because it's easy to forget an expose session is still running. The
launcher handles both: it builds the command for you and shows any leftover
sessions at startup so you can kill them.

Full notes on the underlying command are in
[docs/netbird-expose.md](docs/netbird-expose.md).

## What it does

- On startup, lists any `netbird expose` processes already running. Press
  `k` to kill one, or enter to move on.
- Reads `box server list --json` and shows the servers that are currently
  running, with engine and port.
- Prefills a form from the server you pick: local port, protocol
  (http/https/tcp/udp/tls), optional password, PIN, external port, custom
  domain, name prefix, and SSO user groups. When you turn the password on,
  it defaults to the CommandBox server name. The exact command line is
  previewed at the bottom as you type.
- Launches `netbird expose` in a new console window. The public URL prints
  there, and the tunnel keeps running after you close the launcher. Closing
  that window (or Ctrl+C inside it) ends the session.

## Requirements

- Windows with [NetBird](https://netbird.io/) installed, connected
  (`netbird up`), and the Peer Expose feature enabled for your account
  (dashboard: Settings > Clients > Peer Expose). Without that last part the
  expose window shows a permission error.
- [CommandBox](https://www.ortussolutions.com/products/commandbox) with at
  least one server running.
- Go 1.22+ if you build from source.

## Install

Grab `netbird-launcher.exe` from the releases page, or build it yourself:

```
go build -o netbird-launcher.exe .
```

## Configuration

The launcher reads `config.json` from the folder the exe lives in. On first
run it creates the file with detected defaults:

```json
{
	"netbirdPath": "C:\\Program Files\\Netbird\\netbird.exe",
	"commandboxPath": "C:\\commandbox\\box.exe"
}
```

Edit the paths if your tools are somewhere else. `config.sample.json` has
the same content for reference.

## Usage

```
netbird-launcher.exe           start the TUI
netbird-launcher.exe --check   print config, expose sessions, and running
                               servers, then exit
```

Keys: arrows move, enter selects, tab steps through the form, space toggles
the password checkbox, left/right change the protocol, `k` kills the
selected session, `r` refreshes, `q` or Ctrl+C quits.

## Tests

```
go test ./...
```

One test performs a real launch/detect/kill cycle against your NetBird
client. It's skipped unless you opt in:

```
$env:NETBIRD_LIVE = "1"; go test -run TestLiveExposeCycle -v .
```

## License

MIT. See [LICENSE](LICENSE).
