---
title: Details
description: Automatic protection, permissions, files and exit codes.
---

You don't need to read this page to use wirecord.

## Automatic protection

While the tunnel is on, DNS queries go through WARP. On a network that cannot reach WARP, no program could open websites by name. To prevent this, wirecord runs a short check when the computer starts, when it connects to a network, and every 2 minutes.

- If the internet works but WARP cannot be reached, the tunnel is paused. Other programs are back to normal within 3 minutes, but Discord may stay blocked.
- A paused tunnel is tried again when you connect to a new network and every 30 minutes. Each try can interrupt DNS for about 15 seconds.
- A tunnel that you stopped with `.\wirecord down` is not started this way.

The checks send short requests to `cloudflare.com` and `discord.com`.

## Administrator permission

`setup`, `up`, `down` and `remove` ask for administrator permission. `status` and `doctor` do not, and they never change anything.

## Files

| Folder                            | Contents                                                   |
| --------------------------------- | ---------------------------------------------------------- |
| `C:\ProgramData\wirecord`         | wirecord's saved state                                     |
| `C:\ProgramData\wirecord\private` | WARP account and tunnel settings, readable only by administrators |
| `C:\Program Files\wirecord`       | The copies that check the connection and run the protection |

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
