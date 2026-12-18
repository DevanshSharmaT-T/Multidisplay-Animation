# Santa Walk

Santa flies his sleigh and reindeer from the left edge of screen 1 to the right edge of screen n, one monitor after another, then loops.

## Build

Needs Go 1.22+. The page in `public/` is embedded, so each binary is self-contained.

```sh
./build.sh           # -> dist/santa-walk-{linux,windows,darwin}-{amd64,arm64}
go run .             # or run straight from source
```

## Run

Copy the binary for the server machine's platform and run it. Nothing else needs installing.

```sh
./santa-walk-linux-amd64
PORT=3000 MAX_SLOTS=24 ./santa-walk-linux-amd64
```

On each monitor, open `http://<server-ip>:8080/` and pick its screen number.
A number already held by another device is greyed out and can't be picked.
The chosen number is remembered, so reloading the page reclaims it.
Each browser tab or window counts as its own device, so one PC can drive several monitors.

## Options (URL params)

| Param  | Default | Meaning                                             |
|--------|---------|-----------------------------------------------------|
| `slot` | –       | Claim this screen number straight away (kiosk mode) |
| `pass` | `9`     | Seconds for the sleigh to cross one screen               |
| `gap`  | `2`     | Seconds of pause after the last screen              |

Example: `http://192.168.1.20:8080/?slot=3&pass=7`

## How it works

- The server tracks which device holds which screen number. Each page sends a heartbeat every 3s;
  a number is freed 15s after its device goes quiet, or right away via **Change screen**.
- The flight spans screens 1 to the highest claimed number.
- Every page syncs its clock to the server, so all screens agree on where Santa is.
  The reindeer gallop and the swooping flight path use the same clock, so the sleigh lines up across the seam.
- Move the mouse to show the controls; they hide after 4s.

## Docs

- [Configuration](docs/configuration.md): environment variables and URL parameters
- [Deployment](docs/deployment.md): firewall, kiosk setup, running as a service
- [Troubleshooting](docs/troubleshooting.md)
- [Architecture](docs/architecture.md): slot tracking, clock sync, flight path math
- [HTTP API](docs/api.md)
- [Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md)
