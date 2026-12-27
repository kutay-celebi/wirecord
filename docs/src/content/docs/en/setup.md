---
title: Setup and usage
description: Connect only the Discord app on Windows through Cloudflare WARP.
---

wirecord connects only the Discord app on Windows through Cloudflare WARP. Your browser, games and other programs keep using your normal connection.

:::note[No release yet]
To try it, you can [build `wirecord.exe` yourself](https://github.com/kutay-celebi/wirecord/blob/main/CONTRIBUTING.md) (instructions in Turkish).
:::

## Setup

1. Double-click `wirecord.exe` and confirm the setup.
2. Choose **Yes** when Windows asks for permission. It asks only during setup, updates and removal.
3. Answer the questions. WireSock's license and Cloudflare's terms need your approval.

The setup window shows the steps from start to finish: which one is running, what is being downloaded and what was installed. With a screen reader or high contrast, the windows of Windows itself are used instead.

Setup is done when the window says "wirecord is ready". The icon appears next to the clock. If you don't see it, click the **^** arrow there.

If setup stops halfway, open wirecord again. It continues where it left off. Before Windows 11 24H2, a black window may appear briefly when wirecord opens. This is normal.

## Usage

The icon next to the clock shows the state of the tunnel: connected, no connection, paused, off or busy. Point at the icon to read the state. Click it to open a menu with these options:

| Option              | What it does                                                         |
| ------------------- | -------------------------------------------------------------------- |
| **Reconnect**       | Starts the tunnel again. Shown only while the tunnel is not working  |
| **Disconnect**      | Stops the tunnel, the icon stays. Shown only while the tunnel is on  |
| **Open at startup** | Sets whether wirecord opens with the computer. It is on at first     |
| **Close**           | Stops the tunnel and removes the icon                                |

The cable in the menu also turns the connection off and on. Click the plug or the disk, or pull the plug out and put it back.

You can open wirecord again from the Start menu, and the tunnel starts with it. If **Open at startup** is on, wirecord also opens by itself after a restart.

If something does not work, see [Troubleshooting](../troubleshooting/). If you prefer the terminal, the commands are on the [Details](../details/#terminal-commands) page.

## Updating

Double-click the new `wirecord.exe` and confirm the replacement. Your WARP account and settings are kept.

## Removal

Open the list of installed apps in the Windows settings, find **wirecord** and uninstall it. Deleting the downloaded file does not remove wirecord.

This removes what wirecord installed and deletes the WARP account from your computer. If wirecord installed WireSock, it asks whether to remove that too. Cloudflare keeps its record of this device, because wirecord has no way to delete it.

## Good to know

- **DNS queries:** While the tunnel is on, the unencrypted DNS queries of all programs go through Cloudflare. These are the lookups that turn site names into addresses.
- **WireSock license:** wirecord uses [WireSock](https://wiresock.net/) for the tunnel. WireSock is free only for personal, educational and non-profit use. See the [license](https://wiresock.net/license/wiresock_eula).
- **Unofficial WARP registration:** wirecord is not a Cloudflare product. It opens the WARP account in the same unofficial way as the [wgcf](https://github.com/ViRb3/wgcf) project. If Cloudflare changes this, wirecord may stop working.
