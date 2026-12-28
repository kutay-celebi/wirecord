---
title: "Terminal komutları ve ayrıntılar"
description: "wirecord'un terminal komutları, WARP'a ulaşılamadığında devreye giren otomatik koruma, DNS kuralı, yönetici izni, dosyalar ve çıkış kodları."
sidebar:
  label: Ayrıntılar
---

wirecord'u kullanmak için bu sayfayı okumana gerek yok.

## Terminal komutları

Her şeyi terminalden de yapabilirsin, yönetici olarak açman gerekmez. Terminali kurulumdan önce `wirecord.exe` dosyasının olduğu klasörde, kurulumdan sonra `C:\Program Files\wirecord` klasöründe aç.

| Komut                | Ne yapar?                      |
| -------------------- | ------------------------------ |
| `.\wirecord setup`   | Tüneli kurar ve başlatır       |
| `.\wirecord up`      | Tüneli başlatır                |
| `.\wirecord down`    | Tüneli durdurur                |
| `.\wirecord status`  | Tünelin durumunu gösterir      |
| `.\wirecord doctor`  | Sorunu bulur ve çözümünü yazar |
| `.\wirecord remove`  | wirecord'u kaldırır            |
| `.\wirecord version` | wirecord'un sürümünü gösterir  |

Tüneli `down` ile durdurduysan ve **Başlangıçta aç** işaretliyse bilgisayar yeniden başladığında tünel de açılır. İşaretli değilse sen açana kadar kapalı kalır.

## Otomatik koruma

Tünel açıkken DNS sorguları WARP'tan geçer. Bağlandığın ağda WARP'a ulaşılamıyorsa hiçbir program siteleri adıyla açamaz. Sen internetsiz kalma diye wirecord bilgisayar açılınca, bir ağa bağlanınca ve 2 dakikada bir kısa bir kontrol yapar. Bu işi kurulumda eklenen `wirecord` adlı Windows servisi görür.

- İnternet var ama WARP'a ulaşılamıyorsa servis tüneli duraklatır. Diğer programların en geç 3 dakika içinde düzelir, Discord ise engelli kalabilir.
- Duraklattığı tüneli yeni bir ağa bağlandığında ve 30 dakikada bir yeniden dener. Her denemede DNS yaklaşık 15 saniye kesilebilir.
- İkonun menüsünden veya `.\wirecord down` ile tüneli kendin kapattıysan ona dokunmaz.

Kontrol sırasında `cloudflare.com` ve `discord.com` adreslerine kısa istekler gider.

## Yeni sürüm kontrolü

İkon açıkken wirecord günde bir kez `github.com` adresindeki sürüm sayfasına bakar. İstekte seninle, bilgisayarınla veya kullandığın sürümle ilgili bir bilgi olmaz. Sayfaya ulaşamazsa bir şey göstermez, bir saat sonra yeniden dener. `.\wirecord doctor` da aynı sayfaya bakar ve sonucu yazar.

Bildirimi istemiyorsan Windows'un bildirim ayarlarından kapatabilirsin, yeni sürüm menüde yine görünür. Kendi derlediğin wirecord'un sürüm numarası olmadığı için bu kontrolü yapmaz.

## DNS kuralı

Tünel açıkken wirecord, Windows'a yalnızca Discord adlarını Cloudflare'a (`1.1.1.1`) sormasını söyler. Böylece bilgisayarın iki ağa birden bağlı olsa da Discord doğru adresi bulur. Tünel kapanınca bu kural silinir. Ağ bağdaştırıcılarının DNS ayarlarına dokunulmaz.

## Yönetici izni

Kurulum, güncelleme ve kaldırma yönetici izni ister. wirecord'u sen kurduysan tüneli açıp kapatırken izin sorulmaz, çünkü bunu `wirecord` servisi yapar. Aynı bilgisayardaki başka bir kullanıcı ise izin penceresi görür. `status` ve `doctor` kimseden izin istemez, hiçbir şeyi de değiştirmez.

## Dosyalar

| Klasör                            | İçerik                                             |
| --------------------------------- | -------------------------------------------------- |
| `C:\ProgramData\wirecord`         | wirecord'un durum bilgileri                        |
| `C:\ProgramData\wirecord\private` | WARP hesabı ve tünel ayarı, yalnızca yöneticiler okur |
| `C:\Program Files\wirecord`       | Tepsi uygulamasını ve servisi çalıştıran program |

İndirdiğin `wirecord.exe` dosyasını kurulumdan sonra silebilirsin.

Görev Yöneticisi'ndeki başlangıç uygulamalarında da `wirecord` adını görürsün. Orada kapatırsan oturum açtığında ikon gelmez, ama tünel yine **Başlangıçta aç** seçimine göre açılır.

:::caution
`private` klasöründeki dosyaları kimseyle paylaşma. İçlerinde hesabının gizli anahtarı var.
:::

## Çıkış kodları

| Kod | Anlamı               |
| --- | -------------------- |
| `0` | Başarılı             |
| `1` | İşlem başarısız      |
| `2` | Komut yanlış yazılmış |

`status` yalnızca Discord WARP üzerinden bağlanabiliyorsa `0` döndürür. `doctor` ise yalnızca hiç sorun bulmazsa `0` döndürür, yeni bir sürüm çıkmış olması sorun sayılmaz.

## Dil ve sürüm

Windows'un Türkçeyse wirecord da Türkçe konuşur, değilse İngilizce. WireSock 3.10.1 ile denendi.
