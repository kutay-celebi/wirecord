---
title: Troubleshooting
description: What to do when Discord does not open or the internet stops working.
---

Run this first:

```powershell
.\wirecord doctor
```

A line marked `PROBLEM` also tells you what to do. `SKIPPED` means that the check cannot be done right now.

## Discord does not open

Run `.\wirecord up`. It connects again and clears old DNS records. If your network blocks the connection, it also tries settings that hide the tunnel.

## No website opens

Your network may not be able to reach Cloudflare WARP. Wait up to 3 minutes: wirecord pauses the tunnel and the internet comes back for your other programs. If you don't want to wait, run `.\wirecord down`.

## A printer, modem or NAS cannot be found by name

Names of local devices may not work while the tunnel is on. Use the device's IP address, or turn the tunnel off for a while with `.\wirecord down`.

## The WireSock app keeps the tunnel from starting

Only one tunnel can work at a time. Disconnect the WireSock app, turn off automatic connection in its settings, then run `.\wirecord up`.

## It still does not work

Run `.\wirecord setup` again. It repairs missing parts and keeps your WARP account.
