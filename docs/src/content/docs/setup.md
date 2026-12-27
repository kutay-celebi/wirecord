---
title: Kurulum ve kullanım
description: Windows'ta yalnızca Discord uygulamasını Cloudflare WARP üzerinden bağla.
---

wirecord, Windows'ta yalnızca Discord uygulamasını Cloudflare WARP üzerinden bağlar. Tarayıcın, oyunların ve diğer programların normal bağlantını kullanmaya devam eder.

:::note[Henüz yayımlanmış bir sürüm yok]
Denemek için `wirecord.exe` dosyasını [kendin derleyebilirsin](https://github.com/kutay-celebi/wirecord/blob/main/CONTRIBUTING.md).
:::

## Kurulum

1. `wirecord.exe` dosyasına çift tıkla ve kurulumu onayla.
2. Windows izin istediğinde **Evet**'i seç. Bu izin yalnızca kurulum, güncelleme ve kaldırma sırasında istenir.
3. Soruları yanıtla. WireSock'un lisansı ve Cloudflare'ın şartları için onayın gerekir.

Kurulum penceresi adımları baştan sona gösterir: hangi adımın sürdüğünü, ne indirildiğini ve ne kurulduğunu oradan izleyebilirsin. Ekran okuyucu veya yüksek karşıtlık açıkken bunun yerine Windows'un kendi pencereleri kullanılır.

Pencerede "wirecord hazır" yazdığında kurulum bitmiştir. İkon saatin yanında belirir. Görmüyorsan oradaki **^** okuna tıkla.

Kurulum yarıda kalırsa wirecord'u tekrar aç, kaldığı yerden devam eder. Windows 11 24H2 öncesinde açılışta kısa süre siyah bir pencere görünebilir, bu normaldir.

## Kullanım

Saatin yanındaki ikon tünelin durumunu gösterir: bağlı, bağlantı yok, duraklatıldı, kapalı veya işlem sürüyor. Durumu yazıyla görmek için ikonun üzerine gel. İkona tıklayınca açılan menüde şunlar var:

| Seçenek            | Ne yapar?                                                                       |
| ------------------ | ------------------------------------------------------------------------------- |
| **Yeniden bağlan** | Tüneli yeniden başlatır. Yalnızca tünel çalışmıyorken görünür                   |
| **Bağlantıyı kes** | Tüneli durdurur, ikon kalır. Yalnızca tünel açıkken görünür                        |
| **Başlangıçta aç** | wirecord'un bilgisayarla birlikte açılıp açılmayacağını belirler. Açık gelir    |
| **Kapat**          | Tüneli durdurur ve ikonu kaldırır                                               |

Bağlantıyı menüdeki kabloyla da açıp kapatabilirsin. Fişe veya diske tıkla ya da fişi tutup çek, sonra geri tak.

Kapattığın wirecord'u Başlat menüsünden yeniden açabilirsin, tünel de onunla başlar. **Başlangıçta aç** işaretliyse bilgisayar yeniden başladığında kendiliğinden de açılır.

Bir şey çalışmıyorsa [Sorun giderme](../troubleshooting/) sayfasına bak. Terminal kullanmak istersen komutlar [Ayrıntılar](../details/#terminal-komutları) sayfasında.

## Güncelleme

Yeni `wirecord.exe` dosyasına çift tıkla ve değiştirmeyi onayla. WARP hesabın ve ayarların korunur.

## Kaldırma

Windows ayarlarında yüklü uygulamalar listesini aç, **wirecord**'u bul ve kaldır. İndirdiğin dosyayı silmek wirecord'u kaldırmaz.

wirecord'un kurdukları ve bilgisayarındaki WARP hesabı silinir. WireSock'u wirecord kurduysa onu da kaldırmak isteyip istemediğini sorar. Cloudflare'daki cihaz kaydı silinmez, çünkü wirecord'un bunun için bir yolu yok.

## Bilmen gerekenler

- **DNS sorguları:** Tünel açıkken tüm programların şifrelenmemiş DNS sorguları, yani site adlarının adrese çevrilmesi, Cloudflare'dan geçer.
- **WireSock lisansı:** wirecord, tünel için [WireSock](https://wiresock.net/) kullanır. WireSock yalnızca kişisel, eğitim ve kâr amacı gütmeyen kullanım için ücretsizdir. Koşullar [lisans sayfasındadır](https://wiresock.net/license/wiresock_eula).
- **Resmi olmayan WARP kaydı:** wirecord Cloudflare'ın ürünü değildir. WARP hesabını [wgcf](https://github.com/ViRb3/wgcf) projesinin kullandığı resmi olmayan yolla açar. Cloudflare bunu değiştirirse wirecord çalışmayabilir.
