---
title: "Terminal commands and details"
description: "Terminal commands of wirecord, the automatic protection for networks that cannot reach WARP, the DNS rule, permissions, files and exit codes."
sidebar:
  label: Details
---

You don't need to read this page to use wirecord.

## Terminal commands

You can also do everything in a terminal, and it doesn't have to run as administrator. Before setup, open it in the folder that contains `wirecord.exe`. After setup, use `C:\Program Files\wirecord`.

| Command              | What it does                             |
| -------------------- | ---------------------------------------- |
| `.\wirecord setup`   | Installs and starts the tunnel           |
| `.\wirecord up`      | Starts the tunnel                        |
| `.\wirecord down`    | Stops the tunnel                         |
| `.\wirecord status`  | Shows the state of the tunnel            |
| `.\wirecord doctor`  | Finds problems and shows how to fix them |
| `.\wirecord remove`  | Removes wirecord                         |
| `.\wirecord version` | Shows the version of wirecord            |

If you stop the tunnel with `down` and **Open at startup** is on, it starts again after a restart. Otherwise it stays off until you start it.

## Automatic protection

While the tunnel is on, DNS queries go through WARP. If your network can't reach WARP, no program can open websites by name. So that you aren't left without internet, wirecord runs a short check when the computer starts, when it connects to a network, and every 2 minutes. A Windows service named `wirecord`, added during setup, does this.

- If the internet works but WARP can't be reached, the service pauses the tunnel. Your other programs are back to normal within 3 minutes, but Discord may stay blocked.
- It tries a paused tunnel again when you connect to a new network and every 30 minutes. Each try can interrupt DNS for about 15 seconds.
- If you stopped the tunnel yourself, from the icon's menu or with `.\wirecord down`, it leaves it alone.

The checks send short requests to `cloudflare.com` and `discord.com`.

## Checking for a new version

While the icon is shown, wirecord looks at its release page on `github.com` once a day. The request says nothing about you, your computer or the version you use. If the page can't be reached, wirecord stays quiet and tries again an hour later. `.\wirecord doctor` looks at the same page and prints the result.

If you don't want the notification, turn it off in the notification settings of Windows. The menu still shows the new version. A wirecord you built yourself has no version number, so it doesn't check.

## DNS rule

While the tunnel is on, wirecord tells Windows to look up only Discord's names at Cloudflare (`1.1.1.1`). That way Discord finds the right address even when your computer is connected to two networks at once. wirecord removes the rule when the tunnel stops and never touches the DNS settings of your network adapters.

## Administrator permission

Setup, updates and removal ask for administrator permission. If you are the one who set up wirecord, you can start and stop the tunnel without being asked, because the `wirecord` service does it for you. Other users of the computer do see the permission window. `status` and `doctor` never ask and never change anything.

## Files

| Folder                            | Contents                                                   |
| --------------------------------- | ---------------------------------------------------------- |
| `C:\ProgramData\wirecord`         | wirecord's saved state                                     |
| `C:\ProgramData\wirecord\private` | WARP account and tunnel settings, readable only by administrators |
| `C:\Program Files\wirecord`       | The program that runs the tray app and the service |

You can delete the downloaded `wirecord.exe` after setup.

You will also find `wirecord` among the startup apps in Task Manager. If you turn it off there, the icon won't appear when you sign in, but the tunnel still follows the **Open at startup** setting.

:::caution
Never share the files in the `private` folder. Your account's secret key is in them.
:::

## Exit codes

| Code | Meaning             |
| ---- | ------------------- |
| `0`  | Success             |
| `1`  | The command failed  |
| `2`  | The command was mistyped |

`status` returns `0` only if Discord can connect through WARP, and `doctor` only if it finds no problems. A new version does not count as a problem.

## Language and version

wirecord speaks Turkish if your Windows is in Turkish, and English otherwise. It was tested with WireSock 3.10.1.
