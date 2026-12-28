---
title: "Set up WARP for Discord on Windows"
description: "Download and install wirecord to route only Discord through Cloudflare WARP on Windows. Also covers everyday use, updating and removal."
sidebar:
  label: Setup and usage
---

wirecord connects only the Discord app on Windows through Cloudflare WARP. Your browser, games and other programs keep using your normal connection.

## Setup

1. Download `wirecord.exe` from the [latest release](https://github.com/kutay-celebi/wirecord/releases/latest).
2. Double-click the file and confirm the setup. If you see "Windows protected your PC", read [the note below](#if-windows-shows-a-warning).
3. Choose **Yes** when Windows asks for permission. You only see this when you install, update or remove wirecord.
4. Answer the questions. To continue, you have to accept WireSock's license and Cloudflare's terms.

The setup window shows which step you are on and what is being downloaded or installed. If you use a screen reader or high contrast, you get standard Windows dialogs instead.

When the window says "wirecord is ready", you're done. The icon appears next to the clock. If you can't see it, click the **^** arrow there.

If setup stops halfway, open wirecord again and it picks up where it left off. On versions older than Windows 11 24H2, you may see a black window for a moment when wirecord opens. That's normal.

### If Windows shows a warning

`wirecord.exe` is not digitally signed, so SmartScreen may say "Windows protected your PC" when you first open it. If you downloaded the file from wirecord's [GitHub page](https://github.com/kutay-celebi/wirecord/releases/latest), click **More info**, then **Run anyway**. If it came from somewhere else, don't open it, and get it from GitHub instead.

### Checking the file you downloaded

To make sure your file is the same as the published one, download `checksums.txt` from the same page too. Open PowerShell in the folder that has both files and run this:

```powershell
(Get-FileHash .\wirecord.exe).Hash -eq (-split (Get-Content .\checksums.txt))[0]
```

If it prints `True`, the files match. If it prints `False`, don't open the file. Download it again.

## Usage

The icon next to the clock shows whether the tunnel is connected, has no connection, is paused, off or busy. Point at it to read the state in words. Click it to open the menu. Your version is at the top, next to the name wirecord:

| Option              | What it does                                                         |
| ------------------- | -------------------------------------------------------------------- |
| **Reconnect**       | Starts the tunnel again. Shown only while the tunnel is not working  |
| **Disconnect**      | Stops the tunnel but keeps the icon. Shown only while the tunnel is on  |
| **Get version 0.2.0** | Opens the download page. Shown only when there is a new version, with its number |
| **Open at startup** | Sets whether wirecord opens with the computer. It is on at first     |
| **Close**           | Stops the tunnel and removes the icon                                |

The cable in the menu works too. Click the plug or the disk, or drag the plug out, to disconnect. Connect it again the same way.

If you closed wirecord, open it again from the Start menu and the tunnel starts with it. With **Open at startup** on, it also opens by itself after a restart.

If something doesn't work, see [Troubleshooting](../troubleshooting/). If you prefer the terminal, the commands are on the [Details](../details/#terminal-commands) page.

## Updating

Once a day, wirecord checks whether a new version is out. If there is one, you get a single notification and a download option in the menu. The notification stays on the screen until you close it. wirecord never downloads or installs it by itself, so you decide when to update.

Download the [new version](https://github.com/kutay-celebi/wirecord/releases/latest), double-click `wirecord.exe` and confirm that it should replace the old one. You keep your WARP account and settings.

Before you confirm, wirecord shows both versions, so you notice if you opened an older file by mistake.

## Removal

Find **wirecord** in the list of installed apps in the Windows settings and uninstall it. Deleting the file you downloaded is not enough.

This removes what wirecord installed and deletes the WARP account from your computer. If wirecord also installed WireSock, it asks whether you want to remove that too. Cloudflare still has a record of your device, which wirecord can't delete.

## Good to know

- While the tunnel is on, unencrypted DNS queries from all your programs go through Cloudflare. Your computer uses these to find the address behind a site name.
- The tunnel runs on [WireSock](https://wiresock.net/), which is free only for personal, educational and non-profit use. The terms are in its [license](https://wiresock.net/license/wiresock_eula).
- wirecord is not a Cloudflare product. It opens the WARP account the same unofficial way the [wgcf](https://github.com/ViRb3/wgcf) project does, so it may stop working if Cloudflare changes something there.
