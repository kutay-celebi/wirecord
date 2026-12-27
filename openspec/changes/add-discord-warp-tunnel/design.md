# Design

## Context

Gerekçe için bkz. proposal.md, "Why". Tasarımı şu bulgular belirliyor (WireSock 3.10.1, 2026-12-27):

- **İki WireSock istemcisi var.** Uygulamanın `wiresock-connect-cli` aracı profil adıyla çalışır, `status` çıktısı Windows diline göre değişir ve dokümana göre `disconnect` başarılı olsa bile 2 döndürür. `wiresock-client.exe` ise bir `.conf` dosyasıyla `wiresock-client-service` adlı servisi çalıştırır. Aynı anda yalnızca biri bağlanabilir.
- **Kapsam çalıştırma biçimine bağlı.** Dokümana göre `run` yalnızca onu başlatan kullanıcının, servis ise bilgisayardaki tüm süreçlerin trafiğini kapsar.
- **`AllowedApps` süreç adı veya yol kabul eder.** Doküman, klasör yolunun içindeki tüm programları kapsadığını söylüyor. Alt klasörler ve ad eşleştirme kuralı yazmıyor.
- **DNS engeli gerçek.** Geliştirme makinesinde tünel dışından `discord.com` sorgusu `195.175.254.2` döndürüyor ve yanıtta `ess.rpz` kaydı var. Yanıt modemin DNS'inden geliyor (`fe80::1` ve `192.168.1.1`). Wi-Fi'da IPv4 için `1.1.1.1` ayarlı olsa da Windows modemin IPv6 DNS'ini kullanıyor.
- **WARP kayıt sunucusu erişilebilir.** `api.cloudflareclient.com` aynı ağdan yanıt veriyor.
- **`wgcf` kütüphane olarak kullanılabilir.** `cloudflare` ve `wireguard` paketleri dışarıdan import edilebilir ve ayarı parametre olarak alır. Viper'a yalnızca komut katmanı bağlı. Modül Go 1.26 istiyor.

## Goals / Non-Goals

**Goals:**

- Kurulumdan sonra wirecord'a ait hiçbir sürecin sürekli çalışmaması
- Windows'a özgü kodun dar arayüzlerin arkasında kalması, böylece kalan mantığın Linux'ta test edilebilmesi
- Her `setup` adımının tekrar çalıştırılabilir olması

**Non-Goals:**

- Kendi ağ sürücümüzü veya WireGuard uygulamamızı yazmak
- WireSock uygulamasının profillerini yönetmek
- İlk sürümde ARM64 ve 32 bit Windows

## Genel yapı

```
 kullanıcı terminali                     yönetici izinli süreç
+---------------------+   izin ister    +---------------------------+
| wirecord setup      |---------------->| wirecord (iç komut)       |
| - soruları sorar    |                 | - WireSock kurulumu       |
| - Discord yolunu    |<--- sonuç ------| - WARP kaydı, .conf       |
|   belirler          |  (named pipe)   | - servis kur/başlat       |
+---------------------+                 +-------------+-------------+
                                                      |
                                                      v
                                        +---------------------------+
                                        | wiresock-client-service   |
                                        | (LocalSystem, otomatik)   |
                                        +-------------+-------------+
                                                      |
                              AllowedApps: Discord klasörleri + kontrol kopyası
                                                      |
                                                      v
                                               Cloudflare WARP
```

## Decisions

### 1. Servis olarak `wiresock-client.exe`

Servis kullanıcı oturumundan bağımsız başlar, durumu Windows servis API'sinden okunur ve ayar dosyası tamamen wirecord'a aittir.

- **Alternatif, `wiresock-connect-cli`:** Günlük kullanımda yönetici izni istemeyebilir, ama durumu dile bağlı metinden okumak ve uygulamanın profil deposunu paylaşmak gerekir.
- **Bedeli:** `up` ve `down` yönetici izni ister. Tünel hep açık olduğu için bu nadiren gerekir.

Servis `-start-type 2` ve açıkça `-network-lock disabled` ile kurulur. Böylece tünel koptuğunda diğer internet trafiği engellenmez. Hata sonrası yeniden başlatma, Windows'un servis kurtarma ayarlarıyla yapılır.

Servis durduktan sonra `wiresock-client.exe` süreci yaklaşık 2,2 saniye daha açık kalır ve bağlantıyı tutar. Bu sırada başlatılan servis hata verir (deneme 4.2). Bu yüzden wirecord servisi yeniden başlatmadan önce eski sürecin kapanmasını bekler. Maskeleme basamakları arasında geçerken de aynı kural geçerlidir.

### 2. WireSock'u winget ile kurmak

`winget install --id NTKERNEL.WireSockVPNClientCLI --exact --source winget` kullanılır. winget indirilen dosyanın özetini doğrular, wirecord da WireSock dosyası dağıtmamış olur.

- **Alternatif, kurulum dosyasını exe'ye gömmek:** EULA ücretsiz paketlere izin veriyor gibi görünüyor, ama her WireSock güncellemesinde yeni wirecord sürümü gerekir.

winget'in lisans onay parametreleri yalnızca kullanıcı wirecord'un sorusunu onayladıktan sonra verilir. WireSock'u kimin kurduğu durum dosyasına yazılır, `remove` buna bakar.

### 3. `wgcf` paketlerini derlemeye dahil etmek

`github.com/ViRb3/wgcf/v2` v2.3.1'e sabitlenir. Yalnızca `cloudflare`, `config` ve `wireguard` paketleri, `internal/warp` içindeki küçük bir arayüzün arkasından kullanılır.

- **Alternatif, `wgcf.exe` indirmek:** İkinci bir çalıştırılabilir dosya ve metin ayrıştırma getirir.
- **Alternatif, API istemcisini kendimiz yazmak:** Cloudflare değişikliklerini kendimiz izlememiz gerekir.

`.conf` dosyasını wirecord kendisi yazar, çünkü `wgcf` şablonunda `AllowedApps` ve maskeleme alanları yok.

### 4. Discord'u klasör yoluyla seçmek

`AllowedApps` içine hedef kullanıcının şu klasörleri, var olup olmadıklarına bakılmadan yazılır:

- `%LOCALAPPDATA%\Discord`
- `%LOCALAPPDATA%\DiscordPTB`
- `%LOCALAPPDATA%\DiscordCanary`

Yol, sürüm klasörlerinden (`app-1.0.x`) bağımsızdır. `Update.exe` adı başka programlarda da kullanıldığından yalnızca ada göre eşleştirme fazla geniş kalır.

- Deneme 1.3 klasör yolunun alt klasörleri ve güncelleyicileri kapsadığını gösterdi. Ayar `#@ws:` ön ekiyle yazılır, çünkü WireSock dokümanı bu biçimi öneriyor.
- `AllowedApps` virgülle ayrıldığı için yolunda virgül olan kullanıcı klasörlerinde kurulum açık bir hatayla durur.

### 5. Bağlantıyı tünelin içinden doğrulamak

`setup`, wirecord'un bir kopyasını `%ProgramFiles%\wirecord\wirecord.exe` olarak yerleştirir ve bu tam yolu `AllowedApps` listesine ekler. `setup`, `up`, `status` ve `doctor`, bu kopyayı gizli bir kontrol komutuyla çalıştırır. Kopya tünelin içinden şunlara bakar:

1. `https://www.cloudflare.com/cdn-cgi/trace` yanıtında `warp=on` veya `warp=plus` var mı?
2. `discord.com` sistem çözümleyicisiyle çözülüp geçerli sertifikayla bağlanılabiliyor mu?

Sonuç dilden bağımsızdır ve ikinci kontrol Discord'un karşılaşacağı DNS yolunu dener. DNS engeli tünel kapalıyken aranır: `discord.com` ağın DNS'i ile çözülür ve sonuç Cloudflare'ın HTTPS üzerinden DNS yanıtıyla karşılaştırılır. Yalnızca sertifikaya bakmak yetmez, çünkü ağ doğru adrese yapılan bağlantıyı da kesebiliyor. Sabit bir engel adresi listesi tutulmaz.

- **Alternatif, servis günlüğünü okumak:** Biçimi belgelenmemiş ve her başlangıçta üzerine yazılıyor.
- **Alternatif, yalnızca servis durumuna bakmak:** Tünelin kurulduğunu göstermez.

Kopya Program Files altında olduğundan standart kullanıcı onu değiştirip kendi programını tünele sokamaz. `PATH` değiştirilmez.

### 6. Maskeleme basamakları

`setup` ve `up` sırayla dener ve ilk doğrulanan basamağı saklar:

1. Sade WireGuard
2. Gereksiz paketler: `Jc = 4`, `Jmin = 8`, `Jmax = 80`
3. Protokol maskeleme: `Id = www.cloudflare.com`, `Ip = QUIC`, `Ib = Chrome`, 2. basamakla birlikte

`S1`-`S4` ve `H1`-`H4` kullanılmaz: sunucu tarafında da aynı ayarı gerektirirler ve WARP bunu desteklemez. Açılışta saklanan basamak doğrudan kullanılır.

- **Alternatif, `-fallback-config`:** Yeniden denemeyi servise bırakırdı, ama aracın yardım metnine göre geçiş yaklaşık 200 saniye sürebilir.

### 7. Yönetici izni ve hedef kullanıcı

Sorular ve Discord yolunun belirlenmesi izinsiz süreçte yapılır. Ardından wirecord kendini `runas` ile yeniden başlatır ve kullanıcı kimliğini (SID) aktarır. İlerleme ve sonuç bir named pipe üzerinden ilk terminale döner.

İzinli süreç gelen değere güvenmez: profil klasörünü SID üzerinden kendisi çözer. Terminal baştan yönetici olarak açılmışsa hedef, oturumu açık kullanıcıdır. İkisi farklıysa onay istenir.

### 8. Dosyalar

| Konum | İçerik | Erişim |
|---|---|---|
| `%ProgramData%\wirecord\private\wirecord.conf` | WireGuard ayarı ve private key | SYSTEM, Administrators |
| `%ProgramData%\wirecord\private\account.json` | WARP hesap bilgileri | SYSTEM, Administrators |
| `%ProgramData%\wirecord\state.json` | Gizli olmayan durum: hedef kullanıcı, maskeleme basamağı, WireSock'u kimin kurduğu, tamamlanan adımlar | Herkes okur, yalnızca SYSTEM ve Administrators yazar |
| `%ProgramFiles%\wirecord\wirecord.exe` | Kontrol kopyası | Program Files varsayılanı |

Gizli bilgi içermeyen `state.json` ayrı tutulur, çünkü `status` ve `doctor` yönetici izni olmadan çalışmalıdır.

`ProgramData` altında standart kullanıcılar klasör açabilir. Bu yüzden klasörler devralma kapalı ve açık izinlerle oluşturulur. Klasör zaten varsa sahibi ve izinleri doğrulanmadan içine yazılmaz. Bu önemlidir: `.conf` dosyası betik çalıştırabilir ve servis LocalSystem olarak çalışır.

- **Alternatif, `wiresock-client import` ile DPAPI şifrelemesi:** Hesap dosyasını yine ayrıca korumak gerekir ve dosya WireSock'un klasörüne taşınır.

### 9. Servisin sahibini anlamak

`wiresock-client-service` adı sabittir ve başka araçlar da aynı servisi kurmuş olabilir. Servisin komut satırı wirecord'un `.conf` yolunu içeriyorsa servis wirecord'undur. Aksi hâlde `setup` onay ister, `remove` dokunmaz.

### 10. WireSock uygulamasıyla çakışma

Uygulamanın servisleri bağlantı yokken de çalıştığı için servis durumu yeterli değildir. Uygulama kuruluysa ve bağlı olmadığı kesin anlaşılamıyorsa kullanıcıya sorulur. `status` metni Windows diline göre ayrıştırılmaz. Onay gelirse `wiresock-connect-cli disconnect` çalıştırılır ve sonuç çıkış koduna değil, kendi servisimizin bağlanabilmesine göre değerlendirilir.

Deneme 1.6'ya göre uygulama bağlıyken servis başlamaz ve sonradan kendiliğinden denemez. Bu yüzden `up` ve `setup` servisi başlatmadan önce çakışmayı kontrol eder, `doctor` da başlamamış servis ile kurulu uygulamayı birlikte görürse bu nedeni önerir. Kontrol programının yolu uygulamanın listesinde olmadığından, uygulama Discord'u taşırken `status` yanlışlıkla "bağlı" demez.

### 11. DNS sorgularını tünele almak

`.conf` dosyasına `DNS = 1.1.1.1, 1.0.0.1, 2606:4700:4700::1111, 2606:4700:4700::1001` yazılır. WireSock bu satır varken bilgisayardaki tüm düz DNS sorgularını tünele alır, satır yokken Discord engelli yanıtı alıp bağlanamaz (deneme 1.2). Kullanıcı bu etkiyi 2026-12-27'de kabul etti.

- **Alternatif, yalnızca Discord adları için Windows DNS kuralı:** Diğer sorguları korurdu, ama Windows'un DNS ayarlarını değiştirir ve DNS'i yolda değiştiren ağlarda çalışmayabilir.

`setup` ve `up`, servis başladıktan sonra ve bağlantı kontrolünden önce Windows'un DNS önbelleğini temizler. Yoksa tünelden önce alınan yanlış yanıt süresi dolana kadar Discord'u engeller.

### 12. Kod düzeni

```
cmd/wirecord/          giriş noktası ve komutlar
internal/warp/         hesap ve cihaz bilgisi (wgcf sarmalayıcısı)
internal/profile/      .conf üretimi, maskeleme basamakları
internal/discord/      hedef kullanıcı ve klasörler
internal/wiresock/     bulma, winget, servis, uygulama çakışması
internal/probe/        tünel içi ve dışı kontroller
internal/elevate/      yönetici izni ve named pipe
internal/store/        dosyalar, izinler, state.json
internal/i18n/         Türkçe ve İngilizce metinler
```

Windows çağrıları `_windows.go` dosyalarında kalır. Komut akışları arayüzler üzerinden sahte uygulamalarla test edilir.

## Risks / Trade-offs

- [Tüm DNS sorguları tünele girdiği için yerel cihaz adları çözülemeyebilir] → `setup` ve README bunu söyler ve IP adresini önerir.
- [Açılışta bir program servisten önce `discord.com` adını sorarsa yanlış yanıt önbellekte kalabilir] → 8.1 yeniden başlatma denemesinde kontrol edilir. Kullanıcı `wirecord up` ile önbelleği temizleyebilir, bu yüzden `up` tünel açıkken de önbelleği temizler.
- [Cloudflare kayıt API'si değişebilir veya kaydı reddedebilir] → `wgcf` sürümü sabitlenir ve sarmalanır, hesap bir kez açılıp saklanır, açık hata mesajı verilir.
- [Cloudflare resmi olmayan istemcileri engelleyebilir] → README bunu açıkça yazar. Teknik bir garanti verilmez.
- [WireSock güncellemesi davranışı değiştirebilir] → `doctor` WireSock sürümünü gösterir, README denenmiş sürümü yazar.
- [Uygulama açılışta otomatik bağlanırsa servis başlamaz] → `setup` ayarı kapatmayı söyler, `doctor` çakışmayı bildirir.
- [İmzasız exe SmartScreen uyarısı verebilir] → README açıklar ve yayınla birlikte SHA-256 özeti verilir.
- [Maskeleme bazı ağlarda yetmeyebilir] → `up` ve `setup` hangi basamakların denendiğini gösterir.

## Migration Plan

Yeni bir araç olduğu için geçiş gerekmez. Geri alma yolu `wirecord remove` komutudur.

## Deneme sonuçları

Bir sonuç yukarıdaki kararlardan birini çürütürse önce ilgili karar ve spec güncellenir, sonra koda geçilir.

Ortam (2026-12-27): Windows 10.0.26300, WireSock CLI ve uygulama 3.10.1.0, ayrı bir ücretsiz WARP deneme hesabı. Denemelerde `curl.exe` kopyaları Discord'un klasör düzeniyle (`Discord\Update.exe`, `Discord\app-1.0.0\Discord.exe`, `Discord\app-1.0.0\updater_bootstrap.exe`) ayrı bir klasöre kondu. "Dış program" listede olmayan bir kopyadır. Ağ, tünel dışında iki engel uyguluyor: modemin DNS'i `discord.com` için yanlış adres veriyor, doğru adrese yapılan bağlantı da kesiliyor.

### 1.1 İki WireSock paketinin yan yana kurulması

- `wiresock-client.exe` 3.10.1.0, `C:\Program Files\WireSock Secure Connect\sdk\` klasörüne kuruluyor. Uygulama aynı ana klasörü kullanıyor ve iki paket birbirini bozmuyor.
- Deneme sırası önce CLI, sonra uygulamaydı, çünkü uygulama başlangıçta kurulu değildi. Uygulama açılıyor ve eski profil bağlanıyor.
- Servisimiz çalışırken uygulamanın `status` komutu "Bağlı değil, Ağ kilitlendi (Kill Switch)" gösterdi. Kill Switch kapalıydı ve dış programın interneti kesilmedi.

### 1.2 DNS

- Tünel açıkken gerçek Discord, yeniden başlatılmadan bağlandı.
- **`DNS =` satırı varken bilgisayardaki tüm düz DNS sorguları tünele giriyor.** Buna dış programların sorguları ve başka bir sunucuya açıkça gönderilen sorgular da dahil. Ağ kartında yalnızca WARP sunucusunun adını çözen sorgu görüldü. WireSock dokümanı da bunu doğruluyor ve yerel cihaz adlarının çözülemeyebileceğini söylüyor.
- **`DNS =` satırı yokken Discord bağlanamıyor.** Sorgular modeme gidiyor ve yanlış adres dönüyor.
- **Tünelden önce önbelleğe giren yanlış yanıt Discord'u engellemeye devam ediyor.** Yanıtın ömrü ölçümde 866 saniyeye kadar çıktı. Önbellek temizlenince bağlantı hemen kuruldu.
- Windows'un DNS ayarları tünel açıkken değişmedi.

### 1.3 `AllowedApps`

| Biçim | `Update.exe` | `Discord.exe` | `updater_bootstrap.exe` | Dış program |
|---|---|---|---|---|
| Klasör, `#@ws:` ön ekli | tünelde | tünelde | tünelde | dışarıda |
| Klasör, ön eksiz | tünelde | tünelde | tünelde | dışarıda |
| Yalnızca `Discord` adı | dışarıda | tünelde | dışarıda | dışarıda |

Klasör yolu alt klasörleri kapsıyor. Ad eşleştirmesi yalnızca aynı adlı programı kapsıyor. `DiscordSystemHelper.exe` çalışmıyordu ve Discord onsuz bağlandı, bu yüzden listeye eklenmiyor.

### 1.4 Ses

İki kişilik görüşmede ses iki yönde de geldi. Görüşme sırasında 12 saniyelik ölçümde ağ kartında internete giden ve gelen UDP trafiğinin tamamı WARP sunucusuyla (`162.159.192.1:2408`) konuşuyordu. Discord'un kendi UDP portları ağ kartında hiç görülmedi.

### 1.5 Tünel içi kontrol

Listedeki program `warp=on`, dış program aynı anda `warp=off` gösterdi. Servis başladıktan sonra ilk kontrol 3-4 saniye içinde başarılıydı.

### 1.6 Uygulamayla çakışma

- **Uygulama bağlıyken servis başlamıyor.** Windows olay günlüğünde 7009 ve 7000 kayıtları oluşuyor. Uygulama bağlantıyı kestikten sonra servis kendiliğinden başlamıyor.
- **Servis çalışırken uygulama da "Bağlantı kuruldu" diyor** ve 0 döndürüyor, servis de çalışmaya devam ediyor. Trafiği hangisinin taşıdığı ayrılamadı, çünkü uygulamanın profili de `Discord.exe` adını kapsıyor.
- `disconnect` başarılı olduğunda da 2 döndürüyor.

### 1.7 Maskeleme

Üç basamağın hepsinde `warp=on` görüldü ve `discord.com` 200 döndürdü. Paket kaydında 2. basamakta el sıkışmadan önce 4 küçük paket, 3. basamakta ayrıca yaklaşık 1250 baytlık paketler var. Seçilen değerler:

- 2. basamak: `Jc = 4`, `Jmin = 8`, `Jmax = 80`
- 3. basamak: 2. basamak ile `Id = www.cloudflare.com`, `Ip = QUIC`, `Ib = Chrome`

Bu ağ sade WireGuard'ı engellemediği için maskelemenin gerçek bir engeli aştığı kanıtlanmadı.

### 4.2 Üretilen ayar dosyaları

- `internal/warp` gerçek Cloudflare ile bir hesap açtı, ikinci çağrıda yeniden sormadan aynı hesabı kullandı.
- `internal/profile` çıktısı üç maskeleme basamağında da `wiresock-client` servisiyle çalıştı: listedeki programlar `warp=on`, dış program `warp=off`.
- `Çağrı Işık` adlı bir kullanıcı klasörü UTF-8 ayar dosyasıyla eşleşti, Windows-1254 ile eşleşmedi. Dosya bu yüzden UTF-8 yazılır.
- Bozuk anahtar `wiresock-client` tarafından reddedildi, ama `Jmin = 5000` gibi geçersiz bir değer sessizce kabul edildi. Maskeleme değerleri bu yüzden kodda sabittir ve testle korunur.
- Servis durduktan hemen sonra yeniden başlatılırsa hata veriyor. Eski sürecin kapanması dört ölçümde 2,2 saniye sürdü; beklenince dört başlatmanın dördü de ilk denemede çalıştı.

### 1.8 Kararlara etkisi ve temizlik

- Değişen kararlar: 5 (DNS engelini bulma yöntemi), 6 (maskeleme değerleri), 10 (uygulama çakışması). Yeni karar: 11 (tüm DNS sorgularının tünele alınması ve önbelleğin temizlenmesi). 4 numaralı kararın yedek planına gerek kalmadı.
- CLI paketi kaldırıldığında uygulama ve ağ sürücüsü çalışmaya devam etti. `remove` bu yüzden uygulama kuruluyken CLI paketini kaldırabilir.
- Deneme servisi, dosyaları ve CLI paketi kaldırıldı. `wgcf-profile` yeniden bağlandı, Discord erişilebilir ve DNS ayarları başlangıçtakiyle aynı.
- Deneme WARP hesabının Cloudflare'daki cihaz kaydı duruyor. Yerel anahtarları silindi.

## Open Questions

- Exe imzalanacak mı ve hangi kanaldan yayımlanacak (GitHub Releases, winget)? İlk sürümün davranışını etkilemez.
- ARM64 desteği ne zaman eklenecek? WireSock ARM64 sürümü sunuyor.
