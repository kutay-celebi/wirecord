<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.svg">
    <img src="assets/logo.svg" alt="wirecord logosu" width="200">
  </picture>
</p>

# wirecord

Windows'ta yalnızca Discord masaüstü uygulamasını Cloudflare WARP üzerinden bağlayan bir komut satırı aracı. Tarayıcı, oyun ve diğer programlar normal internet bağlantısını kullanmaya devam eder, yalnızca DNS sorguları tünelden geçer.

> [!IMPORTANT]
> wirecord geliştirme aşamasında ve henüz yayımlanmış bir sürümü yok. Denemek için [Derleme](#derleme) bölümündeki adımlarla kendin derleyebilirsin.

## Kullanmadan önce

- **WireSock lisansı:** wirecord, tünel için [WireSock Secure Connect](https://wiresock.net/) kullanır. WireSock'un ücretsiz sürümü yalnızca kişisel, eğitim ve kâr amacı gütmeyen kullanım içindir. Ticari kullanım için WireSock'tan ayrı bir lisans gerekir. Koşullar [WireSock EULA](https://wiresock.net/license/wiresock_eula) sayfasındadır.
- **Resmi olmayan WARP kaydı:** wirecord Cloudflare'a ait değildir ve Cloudflare tarafından desteklenmez. WARP hesabı, [wgcf](https://github.com/ViRb3/wgcf) projesinin kullandığı resmi olmayan yolla açılır. Cloudflare bunu değiştirirse wirecord çalışmayabilir.
- **DNS sorguları:** Tünel açıkken bilgisayardaki tüm programların şifrelenmemiş DNS sorguları Cloudflare WARP üzerinden çözülür. Bu yüzden modem, yazıcı veya NAS gibi yerel cihazların adları çalışmayabilir. Bu cihazlara IP adresiyle ulaşabilirsin.
- **Kendi hesabın:** Her kurulum kendi WARP hesabını açar. Hesap açılmadan önce Cloudflare'ın şartlarını kabul etmen istenir.

## Kurulum

1. `wirecord.exe` dosyasını bir klasöre koy ve o klasörde normal bir terminal aç. Yönetici terminali gerekmez.
2. `.\wirecord setup` komutunu çalıştır ve Windows yönetici izni istediğinde **Evet**'i seç.
3. Sorulan onayları ver. WireSock kurulu değilse lisansı, ilk kurulumda da Cloudflare'ın şartları sorulur. WireSock uygulaması bağlıysa bağlantısının kesilmesi için ayrıca izin istenir.
4. "Discord artık Cloudflare WARP üzerinden bağlanıyor" yazısını gördüğünde kurulum bitmiştir. Tünel bundan sonra bilgisayarla birlikte kendiliğinden başlar.

Kurulum yarıda kalırsa hangi adımda durduğunu yazar. Aynı komutu tekrar çalıştırdığında tamamlanan adımlar yeniden sorulmaz.

WireSock 3.10.1 ile denendi.

## Otomatik koruma

Tünel açıkken DNS sorguları WARP'tan geçtiği için, WARP'a ulaşılamayan bir ağda hiçbir program siteleri adıyla açamaz. wirecord bunu iki zamanlanmış görevle düzeltir. Görevler bilgisayar açılınca, ağa bağlanınca ve 2 dakikada bir kısa bir kontrol yapıp kapanır.

- İnternet varken WARP'a ulaşılamıyorsa tünel duraklatılır ve diğer programlar en geç 3 dakika içinde normale döner. Bu sırada Discord engelli kalabilir.
- Tünel, yeni bir ağa bağlandığında ve 30 dakikada bir kendiliğinden yeniden denenir. Her denemede DNS yaklaşık 15 saniye kesilebilir.
- `wirecord down` ile kapattığın tünel bu yolla başlatılmaz.

Kontroller `cloudflare.com` ve `discord.com` adreslerine kısa istekler gönderir.

## Dosyalar

wirecord dosyalarını `C:\ProgramData\wirecord` klasöründe tutar. WARP hesabı ve tünel ayarı `private` alt klasöründedir ve yalnızca yöneticiler okuyabilir. Bağlantıyı kontrol eden ve korumayı çalıştıran iki kopyası da `C:\Program Files\wirecord` klasöründedir. Bu dosyaları kimseyle paylaşma, çünkü hesabının gizli anahtarını içerirler.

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

`setup`, `up`, `down` ve `remove` yönetici izni ister. `status` ve `doctor` istemez ve hiçbir şeyi değiştirmez.

Çıkış kodları: `0` başarılı, `1` işlem başarısız, `2` komut yanlış yazılmış. `status` yalnızca Discord WARP üzerinden bağlanabiliyorsa `0` döndürür, `doctor` ise hiçbir sorun bulmazsa.

## Sorun giderme

Önce `wirecord doctor` çalıştır. Her satır bir kontroldür: `SORUN` yazan satırda ne yapman gerektiği de yazar, `ATLANDI` ise o kontrolün şu an yapılamadığını gösterir.

| Sorun | Çözüm |
| --- | --- |
| Tünel servisi çalışmıyor | `wirecord up` çalıştır |
| Servis, WireSock uygulaması yüzünden başlamıyor | Uygulamanın bağlantısını kes, ayarlarından otomatik bağlanmayı kapat, sonra `wirecord up` çalıştır |
| WARP yanıt vermiyor | İnternet bağlantını kontrol et, sonra `wirecord up` çalıştır. Ağın WireGuard'ı engelliyorsa tüneli gizleyen ayarlar da denenir |
| Tünel bağlı ama Discord açılmıyor | `wirecord up` çalıştır, DNS önbelleğini de temizler |
| Tünel duraklatıldı | Bu ağda WARP'a ulaşılamıyor. Tüneli gizleyen ayarları da denemek için `wirecord up` çalıştır |
| Hiçbir site açılmıyor | WARP'a ulaşılamıyor olabilir. Otomatik koruma bunu 3 dakika içinde düzeltir. Beklemek istemezsen `wirecord down` çalıştır |
| Modem, yazıcı veya NAS adıyla açılmıyor | Cihaza IP adresiyle bağlan ya da `wirecord down` ile tüneli geçici olarak kapat |
| Ayar dosyası veya servis eksik | `wirecord setup` komutunu tekrar çalıştır |

## Kaldırma

`wirecord remove` tüneli durdurur ve wirecord'un servisini, zamanlanmış görevlerini, dosyalarını ve bu bilgisayardaki WARP hesabını siler. WireSock istemcisini wirecord kurduysa onu da kaldırmak isteyip istemediğini sorar. Discord ve WireSock uygulamasının profilleri değişmez.

Cloudflare'daki cihaz kaydı silinmez, çünkü wirecord'un bunun için bir yolu yok.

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

Kod kontrolü ve formatlama:

```sh
mise run lint
mise run fmt
```

`mise run lint` hem Linux hem Windows kodunu kontrol eder.
