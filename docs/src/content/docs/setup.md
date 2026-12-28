---
title: "Windows'ta Discord için WARP kurulumu"
description: "wirecord'u indirip kur ve Windows'ta yalnızca Discord'u Cloudflare WARP üzerinden bağla. Kullanım, güncelleme ve kaldırma adımları da burada."
sidebar:
  label: Kurulum ve kullanım
---

wirecord, Windows'ta yalnızca Discord uygulamasını Cloudflare WARP üzerinden bağlar. Tarayıcın, oyunların ve diğer programların normal bağlantını kullanmaya devam eder.

## Kurulum

1. [Son sürümün sayfasından](https://github.com/kutay-celebi/wirecord/releases/latest) `wirecord.exe` dosyasını indir.
2. Dosyaya çift tıkla ve kurulumu onayla. "Windows kişisel bilgisayarınızı korudu" uyarısı çıkarsa [aşağıdaki nota](#windows-uyarı-gösterirse) bak.
3. Windows izin istediğinde **Evet**'i seç. Bu izni yalnızca kurarken, güncellerken ve kaldırırken görürsün.
4. Soruları yanıtla. Devam etmek için WireSock'un lisansını ve Cloudflare'ın şartlarını kabul etmen gerekiyor.

Hangi adımda olduğunu, neyin indirilip kurulduğunu kurulum penceresinden izleyebilirsin. Ekran okuyucu veya yüksek karşıtlık kullanıyorsan bunun yerine Windows'un kendi pencereleri açılır.

Pencerede "wirecord hazır" yazınca kurulum bitti demektir. İkon saatin yanına gelir, göremezsen oradaki **^** okuna tıkla.

Kurulum yarıda kalırsa wirecord'u tekrar aç, kaldığı yerden devam eder. Windows 11 24H2'den eski sürümlerde wirecord açılırken kısa bir an siyah bir pencere görebilirsin, bu normal.

### Windows uyarı gösterirse

`wirecord.exe` dijital olarak imzalı değil. Bu yüzden SmartScreen, dosyayı ilk açtığında "Windows kişisel bilgisayarınızı korudu" diyebilir. Dosyayı wirecord'un [GitHub sayfasından](https://github.com/kutay-celebi/wirecord/releases/latest) indirdiysen **Ek bilgi**'ye, sonra **Yine de çalıştır**'a tıkla. Başka bir yerden geldiyse açma, GitHub'dan yeniden indir.

### İndirdiğin dosyayı doğrulama

Dosyanın yayımlananla aynı olduğundan emin olmak istersen aynı sayfadan `checksums.txt` dosyasını da indir. İkisinin olduğu klasörde PowerShell aç ve şunu çalıştır:

```powershell
(Get-FileHash .\wirecord.exe).Hash -eq (-split (Get-Content .\checksums.txt))[0]
```

`True` yazarsa dosya aynı. `False` yazarsa dosyayı açma, yeniden indir.

## Kullanım

Saatin yanındaki ikon tünelin bağlı, bağlantısız, duraklatılmış veya kapalı olduğunu ya da bir işlemin sürdüğünü gösterir. Üzerine gelince durum yazıyla da çıkar. Tıklarsan bir menü açılır. Kullandığın sürüm menünün üstünde, wirecord adının yanında yazar:

| Seçenek            | Ne yapar?                                                                       |
| ------------------ | ------------------------------------------------------------------------------- |
| **Yeniden bağlan** | Tüneli yeniden başlatır. Yalnızca tünel çalışmıyorken görünür                   |
| **Bağlantıyı kes** | Tüneli durdurur, ikon kalır. Yalnızca tünel açıkken görünür                        |
| **0.2.0 sürümünü indir** | İndirme sayfasını açar. Yalnızca yeni bir sürüm çıktığında, o sürümün numarasıyla görünür |
| **Başlangıçta aç** | wirecord'un bilgisayarla birlikte açılıp açılmayacağını belirler. Açık gelir    |
| **Kapat**          | Tüneli durdurur ve ikonu kaldırır                                               |

Menüdeki kablo da çalışır. Fişe veya diske tıklayınca ya da fişi tutup çekince bağlantı kesilir, aynı şekilde geri takabilirsin.

wirecord'u kapattıysan Başlat menüsünden yeniden aç, tünel de onunla başlar. **Başlangıçta aç** işaretliyse bilgisayarı yeniden başlattığında kendiliğinden açılır.

Bir şey çalışmıyorsa [Sorun giderme](../troubleshooting/) sayfasına bak. Terminali tercih ediyorsan komutlar [Ayrıntılar](../details/#terminal-komutları) sayfasında.

## Güncelleme

wirecord yeni bir sürüm çıkıp çıkmadığına günde bir kez bakar. Çıktıysa bir kez bildirim gösterir, menüye de indirme seçeneği ekler. Bildirim sen kapatana kadar ekranda kalır. Yeni sürümü kendisi indirip kurmaz, ne zaman güncelleyeceğine sen karar verirsin.

[Yeni sürümü](https://github.com/kutay-celebi/wirecord/releases/latest) indir, `wirecord.exe` dosyasına çift tıkla ve eskisinin yerine geçmesini onayla. WARP hesabın ve ayarların olduğu gibi kalır.

wirecord onaydan önce iki sürümü de yazar. Yanlışlıkla eski bir dosyayı açtıysan bunu orada görürsün.

## Kaldırma

Windows ayarlarındaki yüklü uygulamalar listesinden **wirecord**'u bul ve kaldır. İndirdiğin dosyayı silmen yetmez.

Bu işlem wirecord'un kurduklarını ve bilgisayarındaki WARP hesabını siler. WireSock'u da wirecord kurduysa onu kaldırmak isteyip istemediğin sorulur. Cihazının Cloudflare'daki kaydı ise durur, wirecord onu silemiyor.

## Bilmen gerekenler

- Tünel açıkken bütün programların şifrelenmemiş DNS sorguları Cloudflare'dan geçer. Bilgisayarın, site adlarının adresini bu sorgularla bulur.
- Tünel [WireSock](https://wiresock.net/) ile çalışır. WireSock yalnızca kişisel, eğitim ve kâr amacı gütmeyen kullanım için ücretsiz, koşulları [lisans sayfasında](https://wiresock.net/license/wiresock_eula) yazıyor.
- wirecord, Cloudflare'ın ürünü değil. WARP hesabını [wgcf](https://github.com/ViRb3/wgcf) projesiyle aynı şekilde, resmi olmayan bir yoldan açar. Cloudflare bunu değiştirirse wirecord çalışmayabilir.
