# Configuration

## Server (environment variables)

| Variable    | Default | Meaning                                         |
|-------------|---------|-------------------------------------------------|
| `PORT`      | `8080`  | TCP port, bound on all interfaces (`0.0.0.0`)   |
| `MAX_SLOTS` | `16`    | Highest screen number a device can pick         |

Values must be positive integers. Anything else (empty, `0`, `abc`) falls back to the default.

```sh
PORT=3000 MAX_SLOTS=24 ./santa-walk-linux-amd64
```

```powershell
$env:PORT = "3000"; .\santa-walk-windows-amd64.exe
```

## Page (URL parameters)

Set per monitor, on the URL that monitor opens.

| Param  | Default | Meaning                                                 |
|--------|---------|---------------------------------------------------------|
| `slot` | –       | Claim this screen number on load, skipping the picker   |
| `pass` | `9`     | Seconds for the sleigh to cross one screen              |
| `gap`  | `2`     | Seconds of pause after the last screen before looping   |

`pass` and `gap` must be the same on every screen; otherwise each screen computes a different cycle and the sleigh will not line up.

```
http://192.168.1.20:8080/?slot=3&pass=7&gap=1
```

## Fixed values

These are constants in the source. Change them in `main.go` or `public/index.html` and rebuild.

| Value                    | Where        | Value  |
|--------------------------|--------------|--------|
| Stale hold timeout       | `main.go`    | 15 s   |
| Heartbeat interval       | `index.html` | 3 s    |
| Clock resync interval    | `index.html` | 60 s   |
| Controls hide after      | `index.html` | 4 s    |
| Slot reclaim after reload| `index.html` | 20 s   |
| Sleigh height            | `index.html` | 30vh   |
| Off-screen margin        | `index.html` | 0.8 screen widths |
