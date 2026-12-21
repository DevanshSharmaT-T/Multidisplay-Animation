# Troubleshooting

### The page does not load on another device

- Use the server's LAN address printed at startup, not `localhost`.
- Make sure the port is allowed through the server's firewall ([deployment.md](deployment.md#open-the-port)).
- Check that both devices are on the same network; guest Wi-Fi often blocks device-to-device traffic.

### "Screen N is already in use by another device"

Another tab or device holds that number. Either pick a free one, press **Change screen** on the device holding it, or close that tab. A closed or crashed device frees its number within 15 seconds.

### After a reload the picker shows up again

The old tab's hold may still be alive for a moment. The page retries the remembered number for 20 seconds; if another device took it meanwhile, pick again.

### Santa never shows up

- The flight always starts at screen 1 and ends at the highest claimed number. If you claimed only screen 3, Santa spends two thirds of each lap over unclaimed screens 1 and 2. Number the screens from 1 without gaps.
- One lap takes `pass × (screens + 1.6) + gap` seconds; with 4 screens and the defaults that is about 52 seconds. Santa may just be on another screen.

### The sleigh jumps or doubles at a seam

- All monitors must be the same width and lined up in order 1..n from the left.
- All screens must use the same `pass` and `gap` URL parameters.
- Clock sync needs the server reachable; a screen that cannot reach `/api/time` falls back to its own clock and drifts.
- Browser zoom changes the page's width. Reset zoom to 100% on every screen.

### "Screen N was taken by another device. Pick again."

The heartbeat failed long enough for the hold to go stale and another device claimed that number. Usually caused by a sleeping laptop or a dropped network. Pick the number again once the other device releases it.

### The animation stutters or stops when the window is hidden

Browsers pause animation in background tabs and on locked screens. Keep the page visible and turn off screen sleep on the monitor's device.

### Fullscreen does not start

Browsers only allow fullscreen after a click. With `?slot=` there is no click, so use the **Fullscreen** button (move the mouse to show it) or start the browser in kiosk mode.
