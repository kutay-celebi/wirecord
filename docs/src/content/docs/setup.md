---
title: Kurulum ve kullanım
description: Windows'ta yalnızca Discord uygulamasını Cloudflare WARP üzerinden bağla.
---

wirecord, Windows'ta yalnızca Discord uygulamasını Cloudflare WARP üzerinden bağlar. Tarayıcın, oyunların ve diğer programların normal bağlantını kullanmaya devam eder.

:::note[Henüz yayımlanmış bir sürüm yok]
Denemek için `wirecord.exe` dosyasını [kendin derleyebilirsin](https://github.com/kutay-celebi/wirecord/blob/main/CONTRIBUTING.md).
:::

## Kurulum

1. `wirecord.exe` dosyasını silmeyeceğin bir klasöre koy.
2. O klasörde boş bir yere sağ tıkla ve **Terminalde aç**'ı seç.
3. Şu komutu yaz:

   ```powershell
   .\wirecord setup
   ```

4. Soruları yanıtla ve Windows izin istediğinde **Evet**'i seç.

"Discord artık Cloudflare WARP üzerinden bağlanıyor" yazısını gördüğünde kurulum bitmiştir. Tünel bundan sonra bilgisayarla birlikte kendiliğinden başlar.

Kurulum yarıda kalırsa aynı komutu tekrar çalıştır, kaldığı yerden devam eder.

## Kullanım

Komutları `wirecord.exe` dosyasının bulunduğu klasörde çalıştır.

| Komut               | Ne yapar?                               |
| ------------------- | --------------------------------------- |
| `.\wirecord status` | Tünelin durumunu gösterir               |
| `.\wirecord down`   | Tüneli bir sonraki açılışa kadar kapatır |
| `.\wirecord up`     | Tüneli yeniden açar                     |
| `.\wirecord doctor` | Sorunu bulur ve çözümünü yazar          |

Bir şey çalışmıyorsa [Sorun giderme](../troubleshooting/) sayfasına bak.

## Kaldırma

```powershell
.\wirecord remove
```

Bu komut wirecord'un kurduklarını ve bilgisayarındaki WARP hesabını siler. WireSock'u wirecord kurduysa onu da kaldırmak isteyip istemediğini sorar. İşlem bitince `wirecord.exe` dosyasını kendin silebilirsin.

Cloudflare'daki cihaz kaydı silinmez, çünkü wirecord'un bunun için bir yolu yok.

## Bilmen gerekenler

- **DNS sorguları:** Tünel açıkken tüm programların şifrelenmemiş DNS sorguları, yani site adlarının adrese çevrilmesi, Cloudflare'dan geçer.
- **WireSock lisansı:** wirecord, tünel için [WireSock](https://wiresock.net/) kullanır. WireSock yalnızca kişisel, eğitim ve kâr amacı gütmeyen kullanım için ücretsizdir. Koşullar [lisans sayfasındadır](https://wiresock.net/license/wiresock_eula).
- **Resmi olmayan WARP kaydı:** wirecord Cloudflare'ın ürünü değildir. WARP hesabını [wgcf](https://github.com/ViRb3/wgcf) projesinin kullandığı resmi olmayan yolla açar. Cloudflare bunu değiştirirse wirecord çalışmayabilir.
