# Santa Walk

Santa flies his sleigh and reindeer from the left edge of screen 1 to the right edge of screen n, one monitor after another, then loops.

## Run

Needs Go 1.22+. The page in `public/` is embedded into the binary.

```sh
go run .
PORT=3000 MAX_SLOTS=24 go run .
```

On each monitor, open `http://<server-ip>:8080/` and pick its screen number.
A number already held by another device is greyed out and can't be picked.

## How it works

- The server tracks which device holds which screen number. Each page sends a heartbeat every 3s;
  a number is freed 15s after its device goes quiet, or right away via **Change screen**.
- The flight spans screens 1 to the highest claimed number.
- Every page syncs its clock to the server, so all screens agree on where Santa is.
  The reindeer gallop and the swooping flight path use the same clock, so the sleigh lines up across the seam.
- The moon shows on the last screen only, and a small town runs along the bottom of every screen.
- Move the mouse to show the controls; they hide after 4s.
