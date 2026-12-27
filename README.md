<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.svg">
    <img src="assets/logo.svg" alt="wirecord logosu" width="200">
  </picture>
</p>

# wirecord

Windows'ta yalnızca Discord masaüstü uygulamasını Cloudflare WARP üzerinden bağlayan bir komut satırı aracı. Tarayıcı, oyun ve diğer programlar normal internet bağlantısını kullanmaya devam eder, yalnızca DNS sorguları tünelden geçer.

> [!IMPORTANT]
> wirecord geliştirme aşamasında. Şu an yalnızca yardım metni çalışıyor, tünel komutları henüz kullanılamıyor.

## Kullanmadan önce

- **WireSock lisansı:** wirecord, tünel için [WireSock Secure Connect](https://wiresock.net/) kullanır. WireSock'un ücretsiz sürümü yalnızca kişisel, eğitim ve kâr amacı gütmeyen kullanım içindir. Ticari kullanım için WireSock'tan ayrı bir lisans gerekir. Koşullar [WireSock EULA](https://wiresock.net/license/wiresock_eula) sayfasındadır.
- **Resmi olmayan WARP kaydı:** wirecord Cloudflare'a ait değildir ve Cloudflare tarafından desteklenmez. WARP hesabı, [wgcf](https://github.com/ViRb3/wgcf) projesinin kullandığı resmi olmayan yolla açılır. Cloudflare bunu değiştirirse wirecord çalışmayabilir.
- **DNS sorguları:** Tünel açıkken bilgisayardaki tüm programların şifrelenmemiş DNS sorguları Cloudflare WARP üzerinden çözülür. Bu yüzden modem, yazıcı veya NAS gibi yerel cihazların adları çalışmayabilir. Bu cihazlara IP adresiyle ulaşabilirsin.
- **Kendi hesabın:** Her kurulum kendi WARP hesabını açar. Hesap açılmadan önce Cloudflare'ın şartlarını kabul etmen istenir.

## Dosyalar

wirecord dosyalarını `C:\ProgramData\wirecord` klasöründe tutar. WARP hesabı ve tünel ayarı `private` alt klasöründedir ve yalnızca yöneticiler okuyabilir. Bu dosyaları kimseyle paylaşma, çünkü hesabının gizli anahtarını içerirler.

## Komutlar

| Komut             | Ne yapar?                                 |
| ----------------- | ----------------------------------------- |
| `wirecord setup`  | Tüneli kurar ve başlatır                  |
| `wirecord up`     | Tüneli başlatır                           |
| `wirecord down`   | Tüneli bir sonraki açılışa kadar durdurur |
| `wirecord status` | Tünelin çalışıp çalışmadığını gösterir    |
| `wirecord doctor` | Sorunları bulur ve çözümünü gösterir      |
| `wirecord remove` | wirecord'un kurduklarını geri alır        |

Çıktı, Windows Türkçe ise Türkçe, değilse İngilizcedir.

Çıkış kodları: `0` başarılı, `1` işlem başarısız, `2` komut yanlış yazılmış.

## Derleme

Linux veya WSL üzerinde [mise](https://mise.jdx.dev/) gerekir. Doğru Go sürümünü mise kurar.

```sh
mise install
GOOS=windows GOARCH=amd64 mise exec -- go build ./cmd/wirecord
```

Sonuç, proje klasöründeki `wirecord.exe` dosyasıdır. Testler:

```sh
mise exec -- go test ./...
```
