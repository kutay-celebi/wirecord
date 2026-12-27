---
title: Ayrıntılar
description: Terminal komutları, otomatik koruma, izinler ve dosyalar.
---

wirecord'u kullanmak için bu sayfayı okuman gerekmez.

## Terminal komutları

Her şeyi terminalden de yapabilirsin. Kurulumdan önce `wirecord.exe` dosyasının olduğu klasörde, sonra `C:\Program Files\wirecord` klasöründe normal bir terminal aç.

| Komut                | Ne yapar?                      |
| -------------------- | ------------------------------ |
| `.\wirecord setup`   | Tüneli kurar ve başlatır       |
| `.\wirecord up`      | Tüneli başlatır                |
| `.\wirecord down`    | Tüneli durdurur                |
| `.\wirecord status`  | Tünelin durumunu gösterir      |
| `.\wirecord doctor`  | Sorunu bulur ve çözümünü yazar |
| `.\wirecord remove`  | wirecord'u kaldırır            |
| `.\wirecord version` | wirecord'un sürümünü gösterir  |

`down` ile durdurulan tünel, **Başlangıçta aç** işaretliyse bilgisayar yeniden başladığında açılır. İşaretli değilse sen açana kadar kapalı kalır.

## Otomatik koruma

Tünel açıkken DNS sorguları WARP'tan geçer. WARP'a ulaşılamayan bir ağda bu yüzden hiçbir program siteleri adıyla açamaz. wirecord bunu önlemek için bilgisayar açılınca, ağa bağlanınca ve 2 dakikada bir kısa bir kontrol yapar. Kontrolü, kurulumun eklediği `wirecord` adlı Windows servisi yürütür.

- İnternet varken WARP'a ulaşılamıyorsa tünel duraklatılır. Diğer programlar en geç 3 dakika içinde normale döner, Discord ise engelli kalabilir.
- Duraklatılan tünel, yeni bir ağa bağlanınca ve 30 dakikada bir yeniden denenir. Her denemede DNS yaklaşık 15 saniye kesilebilir.
- İkonun menüsünden veya `.\wirecord down` ile kapattığın tünel bu yolla başlatılmaz.

Kontroller `cloudflare.com` ve `discord.com` adreslerine kısa istekler gönderir.

## DNS kuralı

Tünel açıkken wirecord, Windows'a yalnızca Discord adlarını Cloudflare'a (`1.1.1.1`) sormasını söyler. Böylece Discord, bilgisayar iki ağa birden bağlıyken de doğru adresi bulur. Tünel kapanınca kural silinir. Ağ bağdaştırıcılarının DNS ayarları değişmez.

## Yönetici izni

Kurulum, güncelleme ve kaldırma yönetici izni ister. Tüneli açıp kapatmak, kurulumu yapan kullanıcı için izin istemez, çünkü bu işlemleri `wirecord` servisi yapar. Bilgisayardaki başka bir kullanıcı bu işlemlerde izin penceresi görür. `status` ve `doctor` izin istemez ve hiçbir şeyi değiştirmez.

## Dosyalar

| Klasör                            | İçerik                                             |
| --------------------------------- | -------------------------------------------------- |
| `C:\ProgramData\wirecord`         | wirecord'un durum bilgileri                        |
| `C:\ProgramData\wirecord\private` | WARP hesabı ve tünel ayarı, yalnızca yöneticiler okur |
| `C:\Program Files\wirecord`       | Tepsi uygulamasını ve servisi çalıştıran program |

İndirdiğin `wirecord.exe` dosyasını kurulumdan sonra silebilirsin.

`wirecord` Görev Yöneticisi'ndeki başlangıç uygulamalarında da görünür. Onu orada kapatırsan ikon oturum açılınca gelmez, ama tünel **Başlangıçta aç** seçimine göre açılmaya devam eder.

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
