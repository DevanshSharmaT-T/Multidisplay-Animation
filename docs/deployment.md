# Deployment

## Pick a server

Any machine on the same network as the screens can run the server, including one of the PCs driving the monitors. It needs no install: copy the binary for its platform from `dist/` (see the README to build) and run it.

On start it prints the URLs other devices can use:

```
Santa Walk listening on all interfaces, port 8080. Open one of these on each monitor:
  http://localhost:8080/
  http://192.168.1.20:8080/
```

On macOS or Linux, mark the binary executable first: `chmod +x santa-walk-*`. macOS may also block an unsigned download; allow it under System Settings → Privacy & Security.

## Open the port

The screens must reach the server's port (8080 by default).

- **Windows:** allow the binary when the firewall prompt appears on first run.
- **Linux (ufw):** `sudo ufw allow 8080/tcp`
- **macOS:** allow incoming connections when prompted.

Check from another device: `curl http://<server-ip>:8080/api/time`.

## Set up the screens

Lay the monitors out left to right in one row, all the same width, and number them 1..n from the left.

### One device per monitor

Open `http://<server-ip>:8080/` in a full-screen browser and pick the screen number. Smart TVs, Raspberry Pis and spare laptops all work.

### One PC, several monitors

Each browser window counts as its own device. Open one window per monitor, move it onto that monitor, and pick the number (or use `?slot=`). Picking a number puts that window into fullscreen.

### Unattended kiosk

Use `?slot=` so nothing needs clicking, and start the browser in kiosk mode. With Chromium, each window needs its own profile directory to stay a separate window:

```sh
chromium --kiosk --user-data-dir=/tmp/santa1 --window-position=0,0    "http://192.168.1.20:8080/?slot=1" &
chromium --kiosk --user-data-dir=/tmp/santa2 --window-position=1920,0 "http://192.168.1.20:8080/?slot=2" &
```

Adjust `--window-position` to each monitor's offset in the desktop layout.

## Run as a service (Linux)

```ini
# /etc/systemd/system/santa-walk.service
[Unit]
Description=Santa Walk
After=network-online.target

[Service]
ExecStart=/opt/santa-walk/santa-walk-linux-amd64
Environment=PORT=8080
Restart=always
DynamicUser=yes

[Install]
WantedBy=multi-user.target
```

```sh
sudo systemctl enable --now santa-walk
```

The server keeps no state on disk, so restarting it is safe: screens take their slots back within a few seconds.

## Security

The server has no authentication. Anyone who can reach the port can see the slots and take or release screens. Run it only on a trusted network and do not expose it to the internet.
