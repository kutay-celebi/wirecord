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

- Kurulumdan sonra wirecord'a ait hiçbir sürecin sürekli çalışmaması. Otomatik koruma yalnızca kısa süreli kontroller çalıştırır (karar 13).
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

winget `PATH` üzerinden değil, Windows'un paket kaydından bulunur. `PATH` içindeki `winget.exe` standart kullanıcının değiştirebildiği bir klasördedir ve wirecord winget'i yönetici izniyle çalıştırır. `wiresock-client.exe` de aynı nedenle yalnızca Program Files altında aranır.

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

`setup`, wirecord'un bir kopyasını `%ProgramFiles%\wirecord\wirecord.exe` olarak yerleştirir ve bu tam yolu `AllowedApps` listesine ekler. `setup`, `up`, `status` ve `doctor`, bu kopyayı gizli `probe-tunnel` komutuyla çalıştırır ve sonucu JSON olarak okur. Kopya tünelin içinden şunlara bakar:

1. `https://www.cloudflare.com/cdn-cgi/trace` yanıtında `warp=on` veya `warp=plus` var mı?
2. `discord.com` sistem çözümleyicisiyle çözülüp geçerli sertifikayla bağlanılabiliyor mu?

İkinci kontrol başarısız olursa aynı bağlantı, Cloudflare'ın HTTPS üzerinden verdiği adresle denenir. O çalışırsa neden DNS'tir.

Sonuç dilden bağımsızdır ve ikinci kontrol Discord'un karşılaşacağı DNS yolunu dener. DNS engeli tünel kapalıyken aranır: `discord.com` ağın DNS'i ile çözülür ve sonuç Cloudflare'ın HTTPS üzerinden DNS yanıtıyla karşılaştırılır. Sorgu Windows'un önbelleğini atlar, çünkü orada tünel açıkken alınmış doğru bir yanıt kalmış olabilir. Adresler hiç uyuşmuyorsa ve gelen adres Discord'un sertifikasını gösteremiyorsa yanıt yanlış sayılır. Yalnızca sertifikaya bakmak yetmez, çünkü ağ doğru adrese yapılan bağlantıyı da kesebiliyor. Sabit bir engel adresi listesi tutulmaz.

- **Alternatif, servis günlüğünü okumak:** Biçimi belgelenmemiş ve her başlangıçta üzerine yazılıyor.
- **Alternatif, yalnızca servis durumuna bakmak:** Tünelin kurulduğunu göstermez.

Kopya Program Files altında olduğundan standart kullanıcı onu değiştirip kendi programını tünele sokamaz. `PATH` değiştirilmez.

### 6. Maskeleme basamakları

`setup` ve `up` sırayla dener ve ilk doğrulanan basamağı saklar:

1. Sade WireGuard
2. Gereksiz paketler: `Jc = 4`, `Jmin = 8`, `Jmax = 80`
3. Protokol maskeleme: `Id = www.cloudflare.com`, `Ip = QUIC`, `Ib = Chrome`, 2. basamakla birlikte

`S1`-`S4` ve `H1`-`H4` kullanılmaz: sunucu tarafında da aynı ayarı gerektirirler ve WARP bunu desteklemez. Açılışta saklanan basamak doğrudan kullanılır.

Her basamağa bağlanması için 15 saniye verilir. Hiçbiri çalışmazsa servis durdurulur ve son çalışan ayar dosyaya geri yazılır. Böylece geçici bir internet kesintisi çalışan ayarı bozmaz ve bağlantısız bir tünel bilgisayarın DNS sorgularını tutmaz.

- **Alternatif, `-fallback-config`:** Yeniden denemeyi servise bırakırdı, ama aracın yardım metnine göre geçiş yaklaşık 200 saniye sürebilir.

### 7. Yönetici izni ve hedef kullanıcı

Hedef kullanıcı izinsiz süreçte belirlenir ve gerekirse orada onaylanır. Ardından wirecord kendini `runas` ile yeniden başlatır ve kullanıcı kimliğini (SID) ve dili aktarır. İzinli sürecin çıktısı, hataları ve soruları named pipe'lar üzerinden ilk terminale bağlanır.

Diğer sorular izinli süreçte sorulur. Hesap dosyasını yalnızca o okuyabildiği için Cloudflare şartlarının yeniden sorulması gerekip gerekmediğini de yalnızca o bilir.

Pipe'lara yalnızca kullanıcının kendisi, yöneticiler ve SYSTEM bağlanabilir. İlk süreç bağlananın kendi başlattığı süreç olduğunu kontrol eder. İzinli süreç bağlanırken kimliğinin kullanılmasına izin vermez.

İzinli süreç gelen değere güvenmez: profil klasörünü SID üzerinden kendisi çözer. Terminal baştan yönetici olarak açılmışsa hedef, oturumu açık kullanıcıdır. İkisi farklıysa onay istenir.

### 8. Dosyalar

| Konum | İçerik | Erişim |
|---|---|---|
| `%ProgramData%\wirecord\private\wirecord.conf` | WireGuard ayarı ve private key | SYSTEM, Administrators |
| `%ProgramData%\wirecord\private\account.json` | WARP hesap bilgileri | SYSTEM, Administrators |
| `%ProgramData%\wirecord\state.json` | Gizli olmayan durum: hedef kullanıcı, maskeleme basamağı, WireSock'u kimin kurduğu, korumanın tüneli ne zaman duraklattığı | Herkes okur, yalnızca SYSTEM ve Administrators yazar |
| `%ProgramFiles%\wirecord\wirecord.exe` | Kontrol kopyası | Program Files varsayılanı |
| `%ProgramFiles%\wirecord\wirecord-guard.exe` | Koruma kopyası, tünelin dışında | Program Files varsayılanı |

Tamamlanan kurulum adımları ayrıca yazılmaz. Her adım işinin yapılıp yapılmadığını kendisi anlar, bu yüzden `setup` güvenle tekrarlanır.

`up` ayar dosyasındaki yalnızca maskeleme satırlarını değiştirir ve Cloudflare'ın hesap sunucusuna bağlanmaz.

Çalışan bir program Windows'ta silinemez. `remove` kurulu kopyadan çalıştırılırsa kopya Windows'un geçici klasörüne taşınır ve sonraki açılışta silinir.

Gizli bilgi içermeyen `state.json` ayrı tutulur, çünkü `status` ve `doctor` yönetici izni olmadan çalışmalıdır.

`ProgramData` altında standart kullanıcılar klasör açabilir. Bu yüzden klasörler devralma kapalı ve açık izinlerle oluşturulur. Klasör zaten varsa sahibi ve izinleri doğrulanmadan içine yazılmaz. Bu önemlidir: `.conf` dosyası betik çalıştırabilir ve servis LocalSystem olarak çalışır.

- **Alternatif, `wiresock-client import` ile DPAPI şifrelemesi:** Hesap dosyasını yine ayrıca korumak gerekir ve dosya WireSock'un klasörüne taşınır.

### 9. Servisin sahibini anlamak

`wiresock-client-service` adı sabittir ve başka araçlar da aynı servisi kurmuş olabilir. Servisin komut satırındaki `-config` değeri wirecord'un `.conf` yoluysa servis wirecord'undur. Aksi hâlde `setup` onay ister, `remove` dokunmaz.

### 10. WireSock uygulamasıyla çakışma

Uygulamanın servisleri bağlantı yokken de çalıştığı için servis durumu yeterli değildir. Uygulama kuruluysa ve bağlı olmadığı kesin anlaşılamıyorsa kullanıcıya sorulur. `status` metni Windows diline göre ayrıştırılmaz. Bunun yerine `list` çıktısındaki profil adlarından biri `status` çıktısında geçiyor mu diye bakılır: uygulama bağlıyken veya bağlanırken profilin adını yazar, bağlı değilken yazmaz. Profil listesi okunamıyorsa durum bilinmiyor sayılır ve kullanıcıya sorulur. Onay gelirse `wiresock-connect-cli disconnect` çalıştırılır ve sonuç çıkış koduna değil, kendi servisimizin bağlanabilmesine göre değerlendirilir.

Deneme 1.6'ya göre uygulama bağlıyken servis başlamaz ve sonradan kendiliğinden denemez. Bu yüzden `up` ve `setup` servisi başlatmadan önce çakışmayı kontrol eder, `doctor` da başlamamış servis ile kurulu uygulamayı birlikte görürse bu nedeni önerir. Kontrol programının yolu uygulamanın listesinde olmadığından, uygulama Discord'u taşırken `status` yanlışlıkla "bağlı" demez.

### 11. DNS sorgularını tünele almak

`.conf` dosyasına `DNS = 1.1.1.1, 1.0.0.1, 2606:4700:4700::1111, 2606:4700:4700::1001` yazılır. WireSock bu satır varken bilgisayardaki tüm düz DNS sorgularını tünele alır, satır yokken Discord engelli yanıtı alıp bağlanamaz (deneme 1.2). Kullanıcı bu etkiyi 2026-12-27'de kabul etti.

- **Alternatif, yalnızca Discord adları için Windows DNS kuralı:** Diğer sorguları korurdu, ama Windows'un DNS ayarlarını değiştirir ve DNS'i yolda değiştiren ağlarda çalışmayabilir.

`setup` ve `up`, servis başladıktan sonra ve bağlantı kontrolünden önce Windows'un DNS önbelleğini temizler. Yoksa tünelden önce alınan yanlış yanıt süresi dolana kadar Discord'u engeller. Çalışan bir program tünel DNS'i devralmadan hemen önce yanlış yanıtı yeniden önbelleğe sokabilir. Bu yüzden WARP bağlıyken Discord hâlâ DNS nedeniyle açılmıyorsa önbellek bir kez daha temizlenir.

### 12. Kod düzeni

```
cmd/wirecord/          giriş noktası ve komutlar
internal/warp/         hesap ve cihaz bilgisi (wgcf sarmalayıcısı)
internal/profile/      .conf üretimi, maskeleme basamakları
internal/discord/      hedef kullanıcı ve klasörler
internal/wiresock/     bulma, winget, servis, uygulama çakışması
internal/probe/        tünel içi ve dışı kontroller
internal/elevate/      yönetici izni ve named pipe
internal/store/        dosyalar, izinler, kilit, state.json
internal/schedule/     zamanlanmış görevler
internal/i18n/         Türkçe ve İngilizce metinler
```

Windows çağrıları `_windows.go` dosyalarında kalır. Komut akışları arayüzler üzerinden sahte uygulamalarla test edilir.

### 13. WARP'a ulaşılamadığında otomatik koruma

Tüm DNS sorguları tünelden geçtiği için, servis çalışırken WARP'a ulaşılamazsa hiçbir program ad çözemez (deneme 7). Kullanıcı bu soruna karşı otomatik korumayı 2026-12-27'de seçti.

`setup`, SYSTEM olarak çalışan iki zamanlanmış görev kurar. Görevler işlerini bitirince kapanan gizli komutları çalıştırır:

- `wirecord-guard`: bilgisayar açıldığında ve 2 dakikada bir, `guard` komutu
- `wirecord-guard-network`: ağ bağlantısı kurulduğunda, `guard-network` komutu

İki ayrı görev gerekir, çünkü bir görev kendisini neyin başlattığını programa söyleyemez ve ağ değişikliğinde 30 dakikalık bekleme atlanır.

Görevler `%ProgramFiles%\wirecord\wirecord-guard.exe` kopyasını çalıştırır. Bu kopya `AllowedApps` listesinde değildir. Listedeki kopya kullanılsaydı korumanın kendi internet kontrolü de WARP'a ulaşamayan tünele girer ve hep "internet yok" derdi. WARP kontrolünü yine listedeki kopya yapar.

`guard` her çalıştığında duruma göre davranır:

| Durum | Davranış |
|---|---|
| Servis çalışıyor, WARP bağlı | Hiçbir şey yapmaz |
| Servis çalışıyor, WARP 15 saniye boyunca yanıt vermiyor, internet de yok | Hiçbir şey yapmaz. İnternet gelince tünel kendiliğinden bağlanır |
| Servis çalışıyor, WARP 15 saniye boyunca yanıt vermiyor, internet var | Servisi durdurur ve duraklatma zamanını `state.json` dosyasına yazar |
| Tünel duraklatılmış, ağ yeni bağlandı veya son denemeden 30 dakika geçti | Servisi başlatır, 15 saniyede bağlanmazsa yeniden durdurur |
| Tünel duraklatılmamış, servis kapalı | Hiçbir şey yapmaz. Kullanıcı `down` çalıştırmıştır |

İnternetin olup olmadığına `1.1.1.1` adresine HTTPS ile bağlanarak bakılır, çünkü bu DNS gerektirmez.

`guard` yalnızca saklanan maskeleme basamağını dener. Diğer basamakları denemek DNS'i 45 saniyeye kadar kesebilir, bunu kullanıcının başlattığı `up` yapar. `down` duraklatmayı kaldırır. `up` ve `setup` bağlanırsa duraklatmayı kaldırır, hiçbir basamak bağlanamazsa tüneli duraklatır. Böylece ağ değişince tünel yeniden denenir. `status` ve `doctor` tünelin neden duraklatıldığını ve ne zaman yeniden deneneceğini gösterir.

Yönetici izinli komutlar ve `guard`, `private` klasöründeki bir kilit dosyasını kullanır. Kilit doluysa `guard` hemen çıkar. Görev, `state.json` ve kopya yalnızca yöneticiler tarafından değiştirilebilir, çünkü `guard` SYSTEM olarak çalışır.

DNS, WARP koptuktan sonra en fazla yaklaşık 2,5 dakika, her yeniden denemede de 15 saniye kesik kalabilir. Bu, sorunu tamamen önlemez ama kullanıcı bir şey yapmadan düzeltir.

- **Alternatif, sürekli çalışan kendi servisimiz:** Kopmayı daha hızlı fark ederdi, ama sürekli çalışan süreç olmaması hedefini bozar.
- **Alternatif, `-fallback-config` ile `DNS` satırı olmayan ikinci bir ayar:** Yardım metnine göre geçiş yaklaşık 200 saniye sürebilir ve asıl ayara nasıl dönüldüğü belgelenmemiş.
- **Alternatif, yalnızca belgelemek:** Tünel her açılışta yeniden başladığı için sorun, WARP'ı engelleyen ağlarda sürekli tekrarlanır.

## Risks / Trade-offs

- [Koruma, WARP geçici olarak yanıt vermediğinde tüneli gereksiz yere durdurabilir] → 15 saniyelik bekleme ve internet kontrolü bunu azaltır, tünel ağ değişince veya en geç 30 dakikada yeniden denenir.
- [Duraklatılmış tünelde Discord engelli kalır] → `status` ve `doctor` nedeni gösterir ve maskelemeyi de deneyen `wirecord up` komutunu önerir.
- [Tüm DNS sorguları tünele girdiği için yerel cihaz adları çözülemeyebilir] → `setup` ve kullanıcı belgeleri bunu söyler, belgeler IP adresini önerir.
- [Açılışta bir program servisten önce `discord.com` adını sorarsa yanlış yanıt önbellekte kalabilir] → 9.1 yeniden başlatma denemesinde kontrol edilir. Kullanıcı `wirecord up` ile önbelleği temizleyebilir, bu yüzden `up` tünel açıkken de önbelleği temizler.
- [Cloudflare kayıt API'si değişebilir veya kaydı reddedebilir] → `wgcf` sürümü sabitlenir ve sarmalanır, hesap bir kez açılıp saklanır, açık hata mesajı verilir.
- [Cloudflare resmi olmayan istemcileri engelleyebilir] → Kullanıcı belgeleri bunu açıkça yazar. Teknik bir garanti verilmez.
- [WireSock güncellemesi davranışı değiştirebilir] → `doctor` WireSock sürümünü gösterir, kullanıcı belgeleri denenmiş sürümü yazar.
- [Uygulama açılışta otomatik bağlanırsa servis başlamaz] → `setup` ayarı kapatmayı söyler, `doctor` çakışmayı bildirir.
- [İmzasız exe SmartScreen uyarısı verebilir] → Kullanıcı belgeleri açıklar ve yayınla birlikte SHA-256 özeti verilir.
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

### 5.1, 5.2 ve 5.4 Gerçek servis

`internal/wiresock` geliştirme makinesinde yönetici izniyle denendi. Servis rastgele anahtarlarla çalıştı, bu yüzden deneme yalnızca servis davranışını gösterir, tünel bağlantısını göstermez.

- CLI paketi winget'in paket klasöründeki kopyasıyla kuruldu, ikinci çağrı yeniden sormadı ve kurmadı. Temiz sanal makinedeki kurulum 9. bölümde.
- Uygulama bağlıyken ret verilince bağlı kaldı, onay verilince bağlantısı kesildi.
- Zorla kapatılan servis 5,0 saniye sonra kendiliğinden geri geldi. Normal durdurmadan sonra geri gelmedi.
- Durdurup hemen başlatma iki denemede de hatasız çalıştı (2,2 ve 2,7 saniye).
- Çalışan servisin üzerine tekrarlanan kurulum tek servis bıraktı.

### 6.1 ve 6.2 Bağlantı ve DNS kontrolü

Deneme, WireSock uygulaması ve kullanıcının kendi profiliyle yapıldı. Profil `Discord.exe` adını tünellediği için wirecord'un bu adla çalışan kopyası tünelin içindeydi.

- Tünel içi kontrol listedeki kopyada `warp=on` ve Discord erişimi, başka adlı kopyada `warp=off` gösterdi. Uygulama kapalıyken listedeki kopya da `warp=off` gösterdi.
- Tünel kapalıyken ağın `discord.com` yanıtı "yanlış" olarak bulundu, tünel açıkken "doğru" görüldü.
- Tünel kapalıyken önbelleğe ağın verdiği `2a01:358:4014:a00::3` adresi girdi ve tünel yeniden açıldıktan sonra da kaldı. Cloudflare'a göre `discord.com` adının IPv6 adresi yok. Önbellek temizlenince adres silindi.
- Bu denemede önbellekte doğru IPv4 adresleri de vardı, bu yüzden Discord yanlış adrese rağmen açıldı. Yalnızca yanlış adres varken Discord'un engellendiği 1.2'de görülmüştü.
- `ipconfig /flushdns` bu Windows sürümünde yönetici izni istiyor. Önbelleği yalnızca `setup` ve `up` temizlediği için bu yeterli.

### 7. Komutların tamamı

Geliştirme makinesinde gerçek `setup`, `status`, `doctor`, `down`, `up` ve `remove` çalıştırıldı.

- Lisans reddedilince `setup` WireSock'u kurmadan durdu. İkinci çalıştırma kaldığı yerden devam etti, WireSock kurulumu ve WARP kaydı dahil 16 saniyede bağlandı.
- İzinli sürecin ilerlemesi, soruları ve çıkış kodu ilk terminalde göründü.
- `doctor` tünel kapalıyken ağın DNS engelini buldu.
- `remove` kurulu kopyadan çalıştırıldı. Servis, iki klasör ve WireSock istemcisi silindi, WireSock uygulaması ve `wgcf-profile` kaldı. Taşınan kopya sonraki açılışta silinmek üzere kaydedildi, silindiği henüz görülmedi.
- İzin penceresinin reddedilmesi denenemedi: bu makinede UAC yöneticilere sormadan izin veriyor (`ConsentPromptBehaviorAdmin = 0`). Sanal makinede denendi, sonucu 9. bölümde.
- **WARP'a ulaşılamadığında bilgisayardaki tüm programların DNS'i kesiliyor.** WARP adresleri güvenlik duvarıyla engellenip servis yeniden başlatıldı. Dış programların DNS sorguları 5. ve 30. saniyede zaman aşımına uğradı, IP adresiyle bağlantıları çalıştı. Engel kalkınca 8 saniye içinde düzeldi. Bu, "İnternet erişiminin tünele bağlanmaması" gereksinimini bozuyordu. Karar 13 bunun için eklendi, gereksinim de 3 dakikalık sınırla yeniden yazıldı.
- Kural, çalışan tünelin açık bağlantısını kesmedi. Bu yüzden bağlantı kurulduktan sonraki kopma ayrıca ölçülemedi.

### 8. Otomatik koruma

Geliştirme makinesinde gerçek kurulumla denendi. WARP adresleri güvenlik duvarı kuralı ve geçici ağ yollarıyla engellendi.

**Varsayımlar (8.1)**

- SYSTEM olarak çalışan kontrol kopyası tünelin içinde (`warp=on`), `wirecord-guard.exe` dışında (`warp=off`) göründü.
- Wi-Fi yeniden bağlanınca Windows 10000 numaralı olayı yazdı ve koruma servisi bir saniye sonra başlattı.
- Kurulu bağlantı engellendiğinde tünel hemen kopmadı. DNS'in kesildiği, engelden 167 saniye sonra görüldü.

**Görevler (8.3)**

- Tekrarlanan `setup` ikinci görev oluşturmadı. `schtasks`, iki tetikleyicisi olan `wirecord-guard` görevini iki satırda listeler.
- Yönetici izni olmadan görevi kapatmak, silmek ve koruma kopyasını değiştirmek reddedildi. `remove` sonrası görev kalmadı.

**WARP engelliyken (8.5)**

| Durum | Servisin durdurulması | Sonrası |
|---|---|---|
| Bağlantı kuruluyken engellendi | Engelden 180 saniye, DNS kesintisinin görülmesinden 13 saniye sonra | Engel kalkıp Wi-Fi yeniden bağlanınca tünel kendiliğinden başladı |
| Servis engelliyken başladı | Başladıktan 22 saniye sonra | `status` ve `doctor` duraklatmayı gösterdi, engel kalkınca `up` bağlandı |

- Her iki durumda da DNS, kullanıcı bir şey yapmadan düzeldi. Tek bir DNS sorgusu 10 saniyeden uzun beklediği için kesintinin süresi tam ölçülemedi.
- İki denemede de koruma kontrolü, DNS kesildikten kısa süre sonraya denk geldi. En kötü durum olan yaklaşık 2,5 dakika hesaplandı, ölçülmedi.
- İlk denemede servis, duraklatma `state.json` dosyasına yazılmadan durduruldu ve `status` kısa süre "kapalı" dedi. Sıra değiştirildi: önce durum yazılır, sonra servis durdurulur. İkinci deneme düzeltilmiş kodla yapıldı.

### 9. Temiz Windows sanal makinesi

`main` dalındaki `e457c5b` sürümü, Hyper-V'de temiz bir Windows 11 Enterprise 25H2 (26200, İngilizce, UAC varsayılan ayarda) üzerinde denendi. Komutlar kullanıcının normal terminaline yazıldı.

Yönetici hesabıyla (5.1, 7.1, 7.2 ve 9.1):

- İzin penceresinde "Hayır" seçilince `setup` 1 koduyla bitti. Servis, görev, dosya veya WireSock kalmadı.
- WireSock, Windows ile gelen eski winget sürümüyle (1.21) kuruldu. Cloudflare şartları reddedilip `setup` tekrarlanınca WireSock yeniden sorulmadı ve kurulum tamamlandı.
- Yeniden başlatmadan sonra tünel kendiliğinden bağlandı. `down` ile kapatılan tünel de sonraki açılışta başladı.
- `status` ve `doctor` açık ve kapalı tünelde beklenen sonucu ve çıkış kodunu verdi. `setup`, `up` ve `down` DNS ayarını değiştirmedi, dış program `warp=off` gördü.
- Discord `setup` sonrasında kuruldu ve yeniden kurulum gerekmeden giriş ekranına ulaştı. Aynı anda dış bir programın (`curl`) `discord.com` bağlantısı ağ tarafından kesiliyordu.
- `remove` her şeyi ve WireSock'u kaldırdı, Discord kaldı.

Standart kullanıcı ve ayrı yönetici hesabıyla (9.2):

- **WireSock kurulamıyor.** Yönetici hesabının açık oturumu yoksa Windows, winget'in paket listesini o hesaba kaydetmeyi reddediyor (`0x80073D19`) ve winget `0x8A15000F` ile bitiyor. Hesap hiç oturum açmadıysa winget ona kayıtlı da değil ve wirecord yanlış olarak "winget yok" diyor.
- winget'i standart kullanıcı çalıştırınca kurulum tamamlandı. İzni bu kez winget'in açtığı WireSock kurulum paketi istedi.
- WireSock böyle kurulduktan sonra `setup` tamamlandı. Tünel yalnızca standart kullanıcının Discord klasörlerini kapsadı ve onun Discord'u giriş ekranına ulaştı. `remove` önceden kurulu WireSock'a dokunmadı.
- Aynı hesapla WireSock'un kaldırılması denenmedi. `remove` da winget'i yönetici olarak çalıştırdığı için aynı sorun beklenir.

Discord hesabına giriş yapılmadı, bu yüzden mesajlaşma, ses ve güncelleme denenmedi.

### 1.8 Kararlara etkisi ve temizlik

- Değişen kararlar: 5 (DNS engelini bulma yöntemi), 6 (maskeleme değerleri), 10 (uygulama çakışması). Yeni karar: 11 (tüm DNS sorgularının tünele alınması ve önbelleğin temizlenmesi). 4 numaralı kararın yedek planına gerek kalmadı.
- CLI paketi kaldırıldığında uygulama ve ağ sürücüsü çalışmaya devam etti. `remove` bu yüzden uygulama kuruluyken CLI paketini kaldırabilir.
- Deneme servisi, dosyaları ve CLI paketi kaldırıldı. `wgcf-profile` yeniden bağlandı, Discord erişilebilir ve DNS ayarları başlangıçtakiyle aynı.
- Deneme WARP hesabının Cloudflare'daki cihaz kaydı duruyor. Yerel anahtarları silindi.

## Open Questions

- Exe imzalanacak mı ve hangi kanaldan yayımlanacak (GitHub Releases, winget)? İlk sürümün davranışını etkilemez.
- ARM64 desteği ne zaman eklenecek? WireSock ARM64 sürümü sunuyor.
