---
title: "Discord does not open: troubleshooting"
description: "What to do when Discord does not open while you use wirecord, when no website loads, or when the WireSock app keeps the tunnel from starting."
sidebar:
  label: Troubleshooting
---

## Discord does not open

Right-click the icon next to the clock.

- If there is a **Reconnect** option, choose it. If your network blocks the connection, wirecord also tries settings that hide the tunnel.
- If there isn't, choose **Close** and open wirecord again from the Start menu. This also clears old DNS records.

## No website opens

Your network may not be able to reach Cloudflare WARP. If so, wirecord pauses the tunnel within 3 minutes and your other programs get their internet back. If you don't want to wait, choose **Close** in the icon's menu.

## A printer, modem or NAS cannot be found by name

While the tunnel is on, devices at home or at work may not be found by name. Use the device's IP address, or close wirecord until you're finished.

## The WireSock app keeps the tunnel from starting

Only one tunnel can run at a time. Disconnect in the WireSock app and turn off automatic connection in its settings. Then choose **Reconnect** in the menu of the wirecord icon.

## It still does not work

Open a terminal in the `C:\Program Files\wirecord` folder and run this command to let wirecord look for the problem:

```powershell
.\wirecord doctor
```

Lines marked `PROBLEM` also tell you what to do. `SKIPPED` means that check can't be done right now.
