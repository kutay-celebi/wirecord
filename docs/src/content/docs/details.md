---
title: Ayrıntılar
description: Otomatik koruma, izinler, dosyalar ve çıkış kodları.
---

wirecord'u kullanmak için bu sayfayı okuman gerekmez.

## Otomatik koruma

Tünel açıkken DNS sorguları WARP'tan geçer. WARP'a ulaşılamayan bir ağda bu yüzden hiçbir program siteleri adıyla açamaz. wirecord bunu önlemek için bilgisayar açılınca, ağa bağlanınca ve 2 dakikada bir kısa bir kontrol yapar.

- İnternet varken WARP'a ulaşılamıyorsa tünel duraklatılır. Diğer programlar en geç 3 dakika içinde normale döner, Discord ise engelli kalabilir.
- Duraklatılan tünel, yeni bir ağa bağlanınca ve 30 dakikada bir yeniden denenir. Her denemede DNS yaklaşık 15 saniye kesilebilir.
- `.\wirecord down` ile kapattığın tünel bu yolla başlatılmaz.

Kontroller `cloudflare.com` ve `discord.com` adreslerine kısa istekler gönderir.

## Yönetici izni

`setup`, `up`, `down` ve `remove` yönetici izni ister. `status` ve `doctor` istemez ve hiçbir şeyi değiştirmez.

## Dosyalar

| Klasör                            | İçerik                                             |
| --------------------------------- | -------------------------------------------------- |
| `C:\ProgramData\wirecord`         | wirecord'un durum bilgileri                        |
| `C:\ProgramData\wirecord\private` | WARP hesabı ve tünel ayarı, yalnızca yöneticiler okur |
| `C:\Program Files\wirecord`       | Bağlantıyı kontrol eden ve korumayı çalıştıran kopyalar |

:::caution
`private` klasöründeki dosyaları kimseyle paylaşma. Hesabının gizli anahtarını içerirler.
:::

## Çıkış kodları

| Kod | Anlamı               |
| --- | -------------------- |
| `0` | Başarılı             |
| `1` | İşlem başarısız      |
| `2` | Komut yanlış yazılmış |

`status` yalnızca Discord WARP üzerinden bağlanabiliyorsa `0` döndürür, `doctor` ise hiçbir sorun bulmazsa.

## Dil ve sürüm

Çıktı, Windows Türkçe ise Türkçe, değilse İngilizcedir. wirecord, WireSock 3.10.1 ile denendi.
