---
title: Details
description: Terminal commands, automatic protection, permissions and files.
---

You don't need to read this page to use wirecord.

## Terminal commands

You can also do everything in a terminal. Open a normal terminal in the folder that contains `wirecord.exe` before setup, and in `C:\Program Files\wirecord` after it.

| Command              | What it does                             |
| -------------------- | ---------------------------------------- |
| `.\wirecord setup`   | Installs and starts the tunnel           |
| `.\wirecord up`      | Starts the tunnel                        |
| `.\wirecord down`    | Stops the tunnel                         |
| `.\wirecord status`  | Shows the state of the tunnel            |
| `.\wirecord doctor`  | Finds problems and shows how to fix them |
| `.\wirecord remove`  | Removes wirecord                         |
| `.\wirecord version` | Shows the version of wirecord            |

If **Open at startup** is on, a tunnel stopped with `down` starts again after a restart. Otherwise it stays off until you start it.

## Automatic protection

While the tunnel is on, DNS queries go through WARP. On a network that cannot reach WARP, no program could open websites by name. To prevent this, wirecord runs a short check when the computer starts, when it connects to a network, and every 2 minutes. The check is done by a Windows service named `wirecord`, which setup adds.

- If the internet works but WARP cannot be reached, the tunnel is paused. Other programs are back to normal within 3 minutes, but Discord may stay blocked.
- A paused tunnel is tried again when you connect to a new network and every 30 minutes. Each try can interrupt DNS for about 15 seconds.
- A tunnel that you stopped from the icon's menu or with `.\wirecord down` is not started this way.

The checks send short requests to `cloudflare.com` and `discord.com`.

## DNS rule

While the tunnel is on, wirecord tells Windows to look up only Discord's names at Cloudflare (`1.1.1.1`). Discord then finds the right address even when the computer is connected to two networks at once. The rule is removed when the tunnel stops. The DNS settings of your network adapters do not change.

## Administrator permission

Setup, updates and removal ask for administrator permission. Starting and stopping the tunnel does not, for the user who set up wirecord, because the `wirecord` service does it. Other users of the computer see the permission window for these actions. `status` and `doctor` never ask and never change anything.

## Files

| Folder                            | Contents                                                   |
| --------------------------------- | ---------------------------------------------------------- |
| `C:\ProgramData\wirecord`         | wirecord's saved state                                     |
| `C:\ProgramData\wirecord\private` | WARP account and tunnel settings, readable only by administrators |
| `C:\Program Files\wirecord`       | The program that runs the tray app and the service |

You can delete the downloaded `wirecord.exe` after setup.

`wirecord` is also listed in the startup apps in Task Manager. If you turn it off there, the icon does not appear when you sign in, but the tunnel still starts according to **Open at startup**.

:::caution
Never share the files in the `private` folder. They contain your account's secret key.
:::

## Exit codes

| Code | Meaning             |
| ---- | ------------------- |
| `0`  | Success             |
| `1`  | The command failed  |
| `2`  | The command was mistyped |

`status` returns `0` only if Discord can connect through WARP, and `doctor` only if it finds no problems.

## Language and version

The output is in Turkish if Windows is in Turkish, otherwise in English. wirecord was tested with WireSock 3.10.1.
