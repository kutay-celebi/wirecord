---
title: "Discord banned in your country? How to access it"
description: "If Discord is blocked in your country, wirecord can route only Discord through Cloudflare WARP on Windows. Includes a list of countries that ban Discord."
sidebar:
  label: Discord ban
---

Some countries block Discord. If you use Windows, wirecord may still get you in. It connects only the Discord app through Cloudflare WARP, and your other programs keep using your normal connection.

## Getting into Discord

1. Download `wirecord.exe` from [the latest release](https://github.com/kutay-celebi/wirecord/releases/latest) and double-click it.
2. Answer the questions of the setup.
3. Open Discord when the icon next to the clock shows that the tunnel is connected. If you don't have Discord yet, you need to install it separately.

If you get stuck on a step, see [Setup and usage](../setup/). If Discord does not open, see [Troubleshooting](../troubleshooting/).

## Countries where Discord is banned

These are the main countries where Discord was blocked in December 2026:

| Country | Since        | Why                                                                                                                                                    |
| ------- | ------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| China   | 2018         | Blocked by the national internet filter, the Great Firewall                                                                                            |
| Russia  | October 2024 | The regulator Roskomnadzor cited [content it considers illegal](https://www.rferl.org/a/roskomnadzor-blocks-discord-tech-russia-ukraine/33152178.html) |
| Iran    | August 2024  | We found no official statement, the date comes from OONI measurements                                                                                  |
| Turkey  | October 2024 | A court cited suspected child abuse and obscenity offences                                                                                             |

## Can you get around the Discord ban on every network?

Internet providers usually apply the block. When Discord connects through the encrypted tunnel, your provider can't see where it connects, so it can't block it.

Some networks block the tunnel too. wirecord then tries settings that hide the tunnel. If those don't work either, you can't use Discord on that network. China, Russia and Iran also block many VPNs, so wirecord may not connect there.

## Compared to a VPN

Most VPNs and Cloudflare's WARP app send the whole connection of your computer through the tunnel unless you change their settings. With wirecord, your games and browser stay outside it, and websites see your own IP address. Unencrypted DNS queries do go through the tunnel for all programs.

## Browsers and phones

wirecord works with the Discord app on Windows, including the PTB and Canary versions. `discord.com` may stay blocked in your browser. Phones, Mac and Linux are not supported.
