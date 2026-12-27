---
title: Setup and usage
description: Connect only the Discord app on Windows through Cloudflare WARP.
---

wirecord connects only the Discord app on Windows through Cloudflare WARP. Your browser, games and other programs keep using your normal connection.

:::note[No release yet]
To try it, you can [build `wirecord.exe` yourself](https://github.com/kutay-celebi/wirecord/blob/main/CONTRIBUTING.md) (instructions in Turkish).
:::

## Setup

1. Put `wirecord.exe` in a folder you will keep.
2. Right-click an empty area in that folder and choose **Open in Terminal**.
3. Type this command:

   ```powershell
   .\wirecord setup
   ```

4. Answer the questions and choose **Yes** when Windows asks for permission.

Setup is done when you see "Discord now goes through Cloudflare WARP". From then on, the tunnel starts with your computer.

If setup stops halfway, run the same command again. It continues where it left off.

## Usage

Run the commands in the folder that contains `wirecord.exe`.

| Command             | What it does                            |
| ------------------- | --------------------------------------- |
| `.\wirecord status` | Shows the state of the tunnel           |
| `.\wirecord down`   | Stops the tunnel until the next restart |
| `.\wirecord up`     | Starts the tunnel again                 |
| `.\wirecord doctor` | Finds problems and shows how to fix them |

If something does not work, see [Troubleshooting](../troubleshooting/).

## Removal

```powershell
.\wirecord remove
```

This removes what wirecord installed and deletes the WARP account from your computer. If wirecord installed WireSock, it asks whether to remove that too. Afterwards you can delete `wirecord.exe` yourself.

Cloudflare keeps its record of this device, because wirecord has no way to delete it.

## Good to know

- **DNS queries:** While the tunnel is on, the unencrypted DNS queries of all programs go through Cloudflare. These are the lookups that turn site names into addresses.
- **WireSock license:** wirecord uses [WireSock](https://wiresock.net/) for the tunnel. WireSock is free only for personal, educational and non-profit use. See the [license](https://wiresock.net/license/wiresock_eula).
- **Unofficial WARP registration:** wirecord is not a Cloudflare product. It opens the WARP account in the same unofficial way as the [wgcf](https://github.com/ViRb3/wgcf) project. If Cloudflare changes this, wirecord may stop working.
