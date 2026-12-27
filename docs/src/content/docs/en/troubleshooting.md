---
title: Troubleshooting
description: What to do when Discord does not open or the internet stops working.
---

## Discord does not open

Right-click the icon next to the clock.

- If you see **Reconnect**, choose it. If your network blocks the connection, wirecord also tries settings that hide the tunnel.
- If you don't, choose **Close** and open wirecord again from the Start menu. This also clears old DNS records.

## No website opens

Your network may not be able to reach Cloudflare WARP. Wait up to 3 minutes: wirecord pauses the tunnel and the internet comes back for your other programs. If you don't want to wait, choose **Close** in the icon's menu.

## A printer, modem or NAS cannot be found by name

Names of local devices may not work while the tunnel is on. Use the device's IP address, or close wirecord for a while.

## The WireSock app keeps the tunnel from starting

Only one tunnel can work at a time. Disconnect the WireSock app, turn off automatic connection in its settings, then choose **Reconnect** in the icon's menu.

## It still does not work

Open a terminal in the `C:\Program Files\wirecord` folder and let wirecord find the problem:

```powershell
.\wirecord doctor
```

A line marked `PROBLEM` also tells you what to do. `SKIPPED` means that the check cannot be done right now.
