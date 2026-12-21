# Architecture

Santa Walk is one Go binary that serves one HTML page. Every monitor runs the page in a browser; the server only tells each page which screen it is and what time it is. Each page draws its own share of the flight.

```
            +----------------------- server (main.go) -----------------------+
            |  slots: map[slot]{deviceId, lastSeen}     embedded public/      |
            +---------------------------------------------------------------+
               ^  claim / heartbeat / release / time            ^  GET /
               |                                                 |
   +-----------+-----------+   +-----------------------+   +-----+-----------------+
   | screen 1 (index.html) |   | screen 2              |   | screen n              |
   +-----------------------+   +-----------------------+   +-----------------------+
```

## Server

`main.go` holds all state in memory behind one mutex:

- `slots` maps a slot number to the device holding it and when it last checked in.
- A hold goes stale 15 seconds after its last heartbeat and is pruned the next time state is read.
- `total` is the highest held slot, not the number of held slots. Leaving a gap (holding 1 and 3) still makes the flight cross three screen widths; screen 2's stretch is simply flown with nobody watching.

Nothing is persisted. After a restart every page's next heartbeat finds its slot free and takes it back, so the row recovers within about 3 seconds.

See [api.md](api.md) for the endpoints.

## Page

`public/index.html` is self-contained: CSS, inline SVG for Santa and the reindeer, and one script.

### Identity

- Each page load creates a new random `deviceId`, so two tabs (or a duplicated tab) never share one.
- The chosen slot is kept in `sessionStorage` under `santa.slot`. It survives a reload of that tab but not a new tab.
- After a reload the old page's hold may still be alive. The page shows the picker but keeps retrying the remembered slot in the background for 20 seconds.

### Shared clock

All screens must agree on where Santa is, so every page works from the server's clock rather than its own:

1. Request `/api/time` 6 times.
2. Keep the sample with the shortest round trip and assume the server read its clock halfway through it: `offset = serverTime + rtt/2 - receivedAt`.
3. `now() = Date.now() + offset`. Resync every 60 seconds.

On a LAN this keeps screens within a few milliseconds of each other.

### Flight path

Positions are measured in screen widths along the row, with screen `s` covering `[s-1, s)`.

```
travel   = total + 2 * MARGIN        // MARGIN = 0.8: fly in and out off-screen
flyTime  = PASS_SECONDS * travel
cycle    = flyTime + GAP_SECONDS
phase    = now mod cycle
chainX   = -MARGIN + min(phase, flyTime) / flyTime * travel   // left edge of the rig
localX   = (chainX - (slot - 1)) * screenWidth                // pixels on this screen
```

The vertical swoop and the tilt are functions of `chainX`, not of the screen, so the curve continues across each seam. The rig is only drawn while `localX` overlaps this screen.

The reindeer gallop, Rudolph's nose, and the hat flapping are driven by the same shared time, so the half of the sleigh on one screen matches the half on the next.

This assumes every monitor in the row has the same width and is lined up at the same height. Different widths make the sleigh jump at the seam.

### Per-screen scenery

- Snow, stars and stardust are drawn on a canvas and are random per screen.
- The moon is drawn only on the last screen (`slot == total`), so the row shows one moon.
- The town is one SVG tile repeated along the bottom.
