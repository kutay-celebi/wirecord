# Design

## Context

Gerekçe için bkz. proposal.md, "Why". Tasarımı şunlar belirliyor:

- **`add-discord-warp-tunnel` temeldir.** Komut akışları `computer` arayüzü üzerinden çalışır. Yönetici izni gereken kısım `asAdministrator` ile ya aynı süreçte ya da `runas` ile açılan ikinci süreçte yürür. Aşağıdaki kod adları 2026-12-27'deki `012d7e8` commit'ine göredir.
- **Tüneli başlatmak yönetici izni ister.** Servisi başlatmanın yanında DNS önbelleğini temizlemek (`ipconfig /flushdns`) ve maskeleme değişirse `.conf` dosyasını yazmak da gerekir. Önbellek temizlenmezse tünel kapalıyken alınan yanlış yanıt Discord'u engelleyebilir.
- **Yetkili süreç bugün soru soruyor.** `upPrivileged` içindeki `releaseApp`, WireSock uygulaması için onay ister. `setupPrivileged` lisans ve şart onaylarını ister.
- **Kurulu kopya tünelin listesindedir.** `%ProgramFiles%\wirecord\wirecord.exe` kendi bağlantısını doğrudan kontrol edebilir. Başka yerdeki bir kopya edemez.
- **Otomatik koruma da tüneli yönetir.** `wirecord-guard` ve `wirecord-guard-network` görevleri SYSTEM olarak çalışır, tüneli duraklatır ve yeniden dener. Yalnızca `state.json` içindeki `paused_at` doluysa tüneli başlatır.
- **Yetkili işlemlerin kilidi var.** `store.Lock`, `private` klasöründeki dosyayla `setup`, `up`, `down`, `remove` ve korumayı sıraya sokar.
- **Hızlı Başlatma servisleri yeniden başlatmayabilir.** Windows bu ayar açıkken "Bilgisayarı kapat" sırasında servisleri dondurur. Geliştirme makinesinde açıktır. Bu yüzden servisin başlangıç türü, bilgisayar kapatılıp açıldığında tek başına yeterli değildir.
- **Windows çalışan bir programın dosyasını değiştirmez.** Tepsi kurulu kopyadan çalıştığı için güncelleme sırasında kapanmalıdır.

## Goals / Non-Goals

**Goals:**

- Terminal ve tepsi aynı `setup`, `up` ve `down` akışlarını kullanır. Yalnızca soru sorma ve sonuç gösterme biçimi değişir.
- Tünel, tepsi süreci olmadan da çalışır.
- Menü ve durum mantığı Linux'ta sahte uygulamalarla test edilebilir.

**Non-Goals:**

- Sürekli çalışan yetkili bir wirecord servisi yazmak
- Ayar penceresi

## Genel yapı

```
 kullanıcı oturumu (izinsiz)              SYSTEM olarak, yalnızca işlem sırasında
+--------------------------+            +-------------------------------+
| tepsi        terminal    |  görevi    | zamanlanmış görev             |
|   |             |        |  başlatır  | Program Files\wirecord.exe    |
|   +--> up/down <+--------+----------->|   up, down,                   |
|        - WireSock        |            |   autostart-on, autostart-off |
|          uygulamasını    |            +---------------+---------------+
|          sorar           |                            |
|        - sonucu okur <---+-- result-<komut>.json -----+
+--------------------------+                            v
                                          wiresock-client-service
```

## Decisions

### 1. İzni sabit komutlu zamanlanmış görevlerle bir kez almak

`setup`, SYSTEM olarak çalışan dört görev oluşturur: `wirecord-up`, `wirecord-down`, `wirecord-autostart-on` ve `wirecord-autostart-off`. Her biri Program Files'taki kopyayı tek bir sabit komutla çalıştırır. Görevin erişim kuralı hedef kullanıcıya (SID) yalnızca okuma ve başlatma hakkı verir, SYSTEM ve Administrators tam yetkilidir. Kullanıcı ne programı ne de komutu değiştirebilir.

`asAdministrator` şu sırayı izler: süreç zaten yetkiliyse doğrudan çalıştır, görev başlatılabiliyorsa onu kullan, ikisi de olmazsa bugünkü `runas` yolunu kullan. Böylece başka bir kullanıcı veya görevleri silinmiş bir kurulum izin penceresiyle çalışmaya devam eder. `setup` ve `remove` her zaman `runas` yolunu kullanır.

- **Alternatif, kullanıcıya servisi başlatma ve durdurma hakkı vermek:** Daha küçük bir yetkidir, ama DNS önbelleği temizlenemez ve maskeleme değiştirilemez.
- **Alternatif, sürekli çalışan yetkili bir servis:** Aynı işi yapar, ama kalıcı bir yetkili süreç ve kendi iletişim protokolümüz gerekir.
- **Alternatif, tek görev ve değişken komut:** Daha az görev olur, ama yetkili süreç kullanıcıdan gelen bir değeri yorumlamak zorunda kalır.

Görevler `schtasks.exe` ile XML dosyasından oluşturulur. Dosya yazıldığı sırada değiştirilemesin diye `private` klasörüne konur. Windows'un varsayılanları burada yanlıştır, bu yüzden XML şunları açıkça yazar:

- Pilde de çalışır ve pile geçince durmaz.
- Aynı görev yeniden istenirse sıraya girer.
- Yetkili görevlerin süresi en fazla beş dakikadır, çünkü `up` korumanın bitmesini 90 saniye bekleyebilir ve üç maskeleme basamağını deneyebilir. Tepsi görevinin süre sınırı yoktur, yoksa Windows onu üç gün sonra kapatır.

Aynı adlı bir görev varsa önce silinir, çünkü standart kullanıcı bu adı önceden almış olabilir. Korumanın görevlerini kuran `internal/schedule` genişletilir. Paket, `schtasks` ile XML içinden erişim kuralı vermeyi zaten yapıyor ve standart kullanıcının bu görevleri değiştiremediği denendi. Yeni olan, hedef kullanıcıya başlatma hakkı vermektir.

### 2. Görevin sonucunu bir dosyayla döndürmek

Zamanlanmış görevin çıktısı onu başlatana ulaşmaz. Yetkili süreç `%ProgramData%\wirecord` klasöründe komutuna ait dosyaya, örneğin `result-up.json` dosyasına, artan bir işlem numarası, mesajlar ve bittiyse çıkış kodu yazar. Başlatan süreç önce eski numarayı okur, görevi başlatır ve daha büyük numaralı sonucu bekler. Her komutun ayrı dosyası olduğu için aynı anda istenen iki işlem birbirinin sonucunu ezmez. Beş dakikada sonuç gelmezse hata verir.

- Dosya `state.json` ile aynı erişim kurallarını kullanır: herkes okur, yalnızca SYSTEM ve Administrators yazar. Gizli bilgi içermez.
- SYSTEM kullanıcının dilini bilmez. Bu yüzden her mesaj dosyaya iki dilde de yazılır. Okuyan süreç kendi dilindekini gösterir.
- Okuyan süreç dosyayı açık tutarken Windows değiştirmeyi reddedebilir. Yazan taraf kısa süre yeniden dener.
- Terminaldeki `down`, tepsideki `up` ve koruma iç içe geçmesin diye var olan `store.Lock` kullanılır. Kilit 90 saniyede alınamazsa bu da sonuç dosyasına hata olarak yazılır.
- **Alternatif, named pipe:** Görevin komutu sabit olduğu için kanal adı aktarılamaz. Adı sabit bir kanalda ise SYSTEM süreci kullanıcının açtığı bir kanala bağlanırdı.

### 3. WireSock uygulaması sorusunu görevden önce sormak

SYSTEM görevi kullanıcıya soru soramaz. `releaseApp` bu yüzden `upPrivileged` içinden `up` içine, yetkili kısımdan önceye taşınır. Tünel zaten bağlıysa soru sorulmaz.

Yetkili kısım uygulamanın bağlı olduğunu kesin görürse hata döndürür. Durumu anlaşılamıyorsa devam eder, çünkü kullanıcıya az önce sorulmuştur. `setup` içindeki soru yerinde kalır.

### 4. "Başlangıçta aç"

Tercih `state.json` içinde `manual_start` olarak durur. Alan yoksa veya `false` ise açılışta başlar, böylece eski kurulumlar ve ilk kurulum varsayılanı alır. `autostart-on` ve `autostart-off` bu alanı ve servisin başlangıç türünü (otomatik veya elle) birlikte değiştirir. İkinci adım başarısız olursa ilki geri alınır.

`wirecord-tray-logon` görevi hedef kullanıcı oturum açınca, onun kendi haklarıyla gizli `tray-logon` komutunu çalıştırır:

| Seçenek | Oturum açılınca |
|---|---|
| Açık | Tepsi başlar ve `up` çalıştırır |
| Kapalı | Tünel açıksa veya duraklatılmışsa `down` çalıştırır, ikon göstermeden çıkar |

Hızlı Başlatma nedeniyle iki satır da gereklidir. Kapatılmış tünelin servisi, bilgisayar kapatılıp açılınca kendiliğinden başlamayabilir. Açık kalmış tünelin servisi de çalışmaya devam edebilir. `down` duraklatmayı da sildiği için koruma, seçenek kapalıyken tüneli yeniden başlatmaz.

`InstallService` bugün servisi her zaman otomatik kuruyor. Tekrarlanan `setup` tercihi bozmasın diye başlangıç türünü `state.json` belirler.

- **Alternatif, tüneli açılışta yalnızca tepsinin başlatması:** Servis hep elle başlardı, ama Discord genellikle açılışta başladığı için tünelden önce bağlanmaya çalışırdı.
- **Alternatif, tepsi için `Run` kayıt anahtarı:** İzin başka bir yönetici hesabıyla verildiğinde yanlış kullanıcının anahtarına yazma riski var. Görev, hedef kullanıcıyı SID ile alır.

### 5. Tepsinin yaşam döngüsü

- **Açılış:** Tepsi her başladığında `up` akışını çalıştırır. Tünel zaten açıksa bu yalnızca DNS önbelleğini temizler. Böylece açılışta servisten önce önbelleğe giren yanlış yanıt da silinir.
- **Oturum açılışı:** Servis zaten çalışıyorsa `up` için WARP'ın yanıt vermesi beklenir. Hemen çalışsaydı, ağ henüz hazır değilken tünel yeniden kurulur ve boş yere duraklatılırdı. Oturum açılırken oluşan hatalar pencere açmaz, yalnızca ikonda görünür.
- **Kapat:** Önce `down` çalışır, başarılı olursa ikon kalkar. `fyne.io/systray` oturum kapanırken de çıkış işlevini çağırdığından tünel orada değil, menü olayında durdurulur.
- **Tek ikon:** Oturum başına bir mutex tutulur. İkinci süreç, çalışan tepsiye bir olayla (event) haber verip çıkar. Tepsi kapalı tüneli açar.
- **Durum:** Servis durumu 5 saniyede bir, WARP bağlantısı 60 saniyede bir ve her işlemden sonra kontrol edilir. Kontrolü `status` gibi kurulu kopyanın kısa süreli bir süreci yapar, çünkü tünelin listesinde o vardır. Tepsi kapanmadan önce süren kontrolün bitmesini bekler, yoksa `setup` çalışan kopyayı değiştiremezdi.
- **Duraklatma:** Koruma tüneli duraklattıysa ikon "Duraklatıldı" gösterir. "Yeniden bağlan" `up`, "Kapat" `down` çalıştırır, ikisi de korumayla aynı kurallara uyar.
- **Hatalar:** Kullanıcının başlattığı işlem başarısız olursa bir pencere nedeni yazar. Kendiliğinden kopan bağlantı yalnızca ikonu değiştirir.

`setup` ve `remove`, yetkili kısımdan önce tepsiye kapanma olayı gönderir ve kapanmasını bekler. Bu kapanış `down` çalıştırmaz. Tepsi başka bir Windows oturumunda açıksa `setup` onu kapatamaz ve kullanıcıya kapatmasını söyler.

`setup` bitince tepsiyi izinsiz süreç başlatır. Terminal baştan yöneticiyse tetikleyicisi olmayan `wirecord-tray` görevi başlatılır, böylece tepsi hedef kullanıcının kendi haklarıyla çalışır.

### 6. Tek dosyada terminal ve pencere

Exe konsol programı olarak kalır, çünkü terminalin komutun bitmesini beklemesi ve çıkış kodunu alması buna bağlıdır. Manifest içindeki `consoleAllocationPolicy = detached`, Windows 11 24H2 ve sonrasında çift tıklamada konsol penceresi açılmasını önler. Eski sürümlerde pencere kısa süre görünür ve wirecord onu hemen bırakır.

Komutsuz çalıştırmada karar şöyle verilir: çıktısı bir dosyaya ya da pipe'a gidiyorsa veya konsolu başka bir süreçle paylaşıyorsa yardım metni gösterilir. Konsolu yoksa çift tıklanmıştır. Konsolda yalnızca kendisi varsa sonuç Windows sürümüne bağlıdır: 24H2 öncesinde bu konsolu çift tıklama açmıştır, sonrasında ise WSL gibi bir terminal. Zamanlanmış görevler gizli `tray` ve `tray-logon` komutlarını kullanır.

Konsolsuz bir süreçten açılan her konsol programı kendi penceresini gösterebilir. Bu yüzden `ipconfig`, `schtasks`, `winget`, WireSock araçları ve kontrol kopyası gizli pencereyle başlatılır.

- **Alternatif, pencere programı (`-H windowsgui`):** Terminal komutun bitmesini beklemez, çıkış kodu ve sorular bozulur.
- **Alternatif, iki ayrı exe:** Her iki sorunu da çözer, ama indirilen tek dosya fikrini bozar.

Manifest ve ikon `go-winres` ile (`mise run resources`) bir `.syso` dosyasına derlenir ve depoya eklenir. Böylece `go build` komutu değişmez.

### 7. Pencereler

Soru sorma ve mesaj gösterme küçük bir arayüzün arkasına alınır. Terminal uygulaması bugünkü `confirm` ve `print` davranışını, pencere uygulaması Windows'un `TaskDialogIndirect` işlevini kullanır. İlerleme penceresi adım adını ve süren işlem çubuğunu gösterir. Windows, içeriksiz açılan bir pencereye sonradan içerik yazılınca süreci çökertiyor, bu yüzden ilerleme penceresi her iki metin alanıyla açılır. Lisans ve şart adresleri tıklanabilir bağlantıdır.

Pencereli kurulumda yetkili süreç kendi pencerelerini doğrudan gösterir. Seçilen biçim ona dil gibi parametreyle iletilir. Yetkili süreç gizli pencere ayarıyla başlatıldığı için penceresini açıkça görünür yapar ve öne getirir (deneme 1.3).

- **Alternatif, web tabanlı veya hazır arayüz kütüphanesi:** Birkaç soru için exe'yi büyütür ve yeni bir bağımlılık getirir.

### 8. Tepsi kütüphanesi

`fyne.io/systray` v1.12.2 kullanılır. Bu sürüm 2026-12-27'de `CGO_ENABLED=0 GOOS=windows` ile derlendi, yani Linux'tan çapraz derleme bozulmaz. Explorer yeniden başladığında ikonu geri ekler.

- **Alternatif, `Shell_NotifyIcon` çağrılarını kendimiz yazmak:** Bağımlılık eklemez, ama ikonun yaşam döngüsünü de üstlenmemiz gerekir.

Kütüphane yalnızca ikonu gösterir. Menü, kullanıcının 2026-12-27'deki isteğiyle wirecord'un kendi çizdiği bir paneldir ve web sitesindeki kablo, fiş ve diski kullanır.

- Panel ve kablo hareketi `panel.go`, `cable.go` ve `drawing.go` içindedir, Windows'a bağlı değildir ve Linux'ta test edilir. `window_windows.go` yalnızca saydam pencereyi, fareyi ve klavyeyi bağlar.
- Fişe veya diske tek tık bağlantıyı keser ya da kurar, fişi çekip takmak da aynı işi yapar. Bunun için "Bağlantıyı kes" seçeneği eklendi: tüneli `down` ile durdurur, ama "Kapat"tan farklı olarak ikonu bırakır. Yoksa kullanıcı aynı yerden yeniden bağlanamazdı.
- Fiş çekilince değil, dışarıda bırakılınca bağlantı kesilir. Geri takılırsa bir şey olmaz, bağlantı yokken geri takılırsa yeniden bağlanır.
- Ekran okuyucu veya yüksek karşıtlık açıkken panel yerine Windows'un kendi menüsü açılır. Windows'ta animasyonlar kapalıysa panel hareketsizdir.
- Yazılar için `golang.org/x/image` ve web sitesinin iki fontu (SIL OFL 1.1) eklenir. Fontlar yalnızca Latin harflerini içerir, toplam 86 KB.
- **Alternatif, WebView2:** Site koduyla aynı sahne kullanılabilirdi, ama bellek kullanımı artar ve ayrı bir çalışma ortamı gerekir.

### 9. Kısayol ve sürüm farkı

Kısayol tüm kullanıcıların Başlat menüsüne, kurulu kopyayı gösterecek şekilde eklenir. Kurulu kopya komutsuz açıldığında 6. karardaki kural geçerlidir.

Çift tıklanan dosya kurulu kopyayla bayt bayt karşılaştırılır. Farklıysa güncelleme sorulur. Dosyanın daha yeni mi eski mi olduğu söylenmez, çünkü exe'de henüz sürüm bilgisi yok.

### 10. "Yüklü uygulamalar" kaydı

`setup`, tüm bilgisayar için geçerli kaldırma kaydını (`HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\wirecord`) yazar. Kayıt; ad, ikon ve kurulu kopyayı gizli `remove-window` komutuyla çalıştıran kaldırma satırını içerir. "Değiştir" ve "Onar" seçenekleri kapatılır. Sürüm yazılmaz, çünkü exe'de henüz sürüm bilgisi yok.

`remove-window`, `remove` ile aynı akışı 7. karardaki pencerelerle çalıştırır. Ayrı bir kaldırma mantığı yoktur. Önce kaldırma sorusu, sonra izin penceresi, WireSock'u wirecord kurduysa ardından WireSock sorusu gelir.

Son üç adımın sırası dosyalar, kurulu kopyalar ve kayıttır. Böylece yarıda kalan bir kaldırma listeden yeniden denenebilir. `removePrivileged` bugün kurulu kopyayı `state.json` dosyasından önce siliyor, bu sıra değişir. `state.json` dosyasının önce gitmesi sorun olmaz, çünkü WireSock sorusu o noktada yanıtlanmış ve uygulanmıştır. Çalışan kopyayı silmek için `RemoveProgram` içindeki taşıma ve sonraki açılışta silme yöntemi kullanılır.

- **Alternatif, tepsi menüsünde "Kaldır":** Tepsi kapalıyken erişilemez ve "Kapat" ile karışabilir.
- **Alternatif, Başlat menüsünde ikinci kısayol:** Menüyü kalabalıklaştırır ve kullanıcı kaldırmayı genellikle orada aramaz.

### 11. Kod düzeni

```
cmd/wirecord/          komutlar, tepsi akışı, çalıştırma biçiminin seçilmesi
internal/schedule/     koruma görevlerine ek görevler
internal/tray/         ikon, menü, tek ikon kilidi
internal/dialog/       Windows pencereleri
internal/desktop/      çift tıklamayı ayırma, kısayol, kaldırma kaydı
internal/store/        result-<komut>.json, manual_start
internal/wiresock/     servis başlangıç türü
```

## Risks / Trade-offs

- [Kullanıcının hesabında çalışan her program tüneli açıp kapatabilir] → Yetki dört sabit komutla sınırlıdır. Kullanıcı bunu kabul etti.
- [Kurumsal ayarlar zamanlanmış görevleri engelleyebilir] → `runas` yolu yedek olarak kalır.
- [Kullanıcı indirdiği dosyayı silince wirecord'un kalktığını sanabilir] → Kurulumun son penceresi ve kullanıcı belgeleri kaldırma yolunu söyler.
- [Windows 11 24H2 öncesinde konsol penceresi kısa süre görünür] → Kabul edilir, kullanıcı belgeleri açıklar.
- [Tepsi açıkken dakikada bir küçük bir bağlantı kontrolü yapılır] → Aralık tek bir sabittir. Tepsi kapalıyken kontrol yapılmaz.
- [`add-discord-warp-tunnel` henüz tamamlanmadı] → Oradan çıkan düzeltmeler bu değişikliğin de kullandığı koda yapılır. İki değişikliğin kodu aynı anda yazılmaz.
- [Bilgisayar açılıp oturum açılana kadar, duraklatılmış tüneli koruma kısa süre başlatabilir] → Seçenek kapalıysa oturum açılınca tünel durdurulur ve duraklatma silinir.

## Migration Plan

Bu değişiklikten önce kurulmuş bir wirecord'da görevler, kısayol ve "Yüklü uygulamalar" kaydı yoktur. Tekrarlanan `setup` bunları ekler. O zamana kadar komutlar izin penceresiyle çalışır. Geri alma yolu "Yüklü uygulamalar" listesi veya `wirecord remove` komutudur.

## Deneme sonuçları

Bir sonuç yukarıdaki kararlardan birini çürütürse önce ilgili karar ve spec güncellenir, sonra koda geçilir.

Ortam (2026-12-27): Windows 10.0.26300, WireSock uygulaması `wgcf-profile` ile bağlı. Windows bu makinede yöneticilere izin penceresi göstermeden yetki veriyor (`ConsentPromptBehaviorAdmin = 0`).

### 1.1 İzinsiz görev başlatma

`schtasks` ile XML'den oluşturulan, SYSTEM olarak çalışan ve hedef kullanıcıya `GRGX` hakkı veren görevler denendi. Hedefler, yöneticiliği etkin olmayan geliştirici oturumu ve geçici bir standart hesaptı.

| İşlem | Hedef kullanıcı | Başka kullanıcı |
|---|---|---|
| Başlatma | çalıştı, görev SYSTEM olarak çalıştı | reddedildi |
| Kapatma ve silme | reddedildi | denenmedi |
| Programı değiştirme (standart hesap) | reddedildi | denenmedi |

- Standart hesabın önceden oluşturduğu aynı adlı görev silinip yeniden oluşturulunca hesap onu artık silemedi.
- Windows erişim kuralına SYSTEM için ikinci bir okuma satırı ekliyor, bu bir hak genişletmiyor.
- Makinede pil yok, bu yüzden pil ayarı denenemedi.

### 1.2 WireSock bağlantısını izinsiz kesme

- `disconnect` yönetici izni olmadan 0,6 saniyede çalıştı ve yine 2 döndürdü.
- `connect` bağlantı kurulduktan sonra kapanmıyor. wirecord bu komutu kullanmaz.

### 1.3 Açılış biçimi ve pencereler

| Açılış | `detached` ile konsoldaki süreç | Ayarsız | Çıktı türü |
|---|---|---|---|
| Çift tıklama (Explorer) | 0 | 1 | yok / konsol |
| Zamanlanmış görev | 0 | 1 | yok / konsol |
| `cmd` | 2 | 2 | konsol |
| `cmd` içinde pipe | 3 | 4 | pipe |
| WSL | 1 | ölçülmedi | pipe |

- 6. karardaki kural bu sonuçların hepsini doğru ayırıyor. Çıkış kodu `cmd`, PowerShell ve WSL'e ulaştı.
- Gizli başlatılan süreçte `TaskDialogIndirect` penceresi de gizli kaldı. Pencere oluşunca iki kez `ShowWindow` çağrılınca göründü, ilk çağrı sürecin gizli ayarına uyuyor.
- Otomatik denemede Windows pencereye klavye odağı vermedi. Pencere kısa süre "en üstte" yapılıp geri alınınca tüm normal pencerelerin üstüne çıktı. Gerçek tıklamadan sonraki odak 5.3'te kontrol edilecek.

### Gerçek kurulum

2026-12-27'de geliştirme makinesinde, `discord.com` için yanlış adres döndüren bir ağda denendi. Windows burada izin penceresi göstermeden yetki verdiği için pencerenin kaç kez çıktığı görülemedi. İzinsiz çalışma, görevlerin SYSTEM olarak çalışması ve tepsinin yetkisiz olmasıyla doğrulandı.

| Deneme | Sonuç |
|---|---|
| Çift tıklamayla kurulum | Terminal açılmadan bitti, ikon göründü, `doctor` sorun bulmadı |
| "Kapat" ve kısayoldan açma | Yaklaşık 3 ve 2 saniye. İkinci kez açınca yeni ikon oluşmadı |
| Üç kez art arda kapatıp açma | Kapalıyken yanlış DNS yanıtı geldi, her açılıştan sonra Discord'a ulaşıldı |
| Tepsi sürecini sonlandırma | Tünel çalıştı, yeniden açılan ikon "Bağlı" gösterdi |
| Oturum açılış görevi (elle başlatıldı) | Seçenek kapalıyken tünel durdu ve ikon çıkmadı, açıkken ikon ve tünel geldi |
| Güncelleme | Ret hiçbir şeyi değiştirmedi, onay hesabı ve tercihi korudu |
| Yönetici terminalinden `setup` | Tepsi kapanıp yetkisiz olarak yeniden açıldı |
| Listeden ve terminalden kaldırma | Servis, görev, dosya, kısayol, liste kaydı ve WireSock istemcisi kalmadı |

- Pencerelerde varsayılan düğme "Hayır". Esc ve Enter "hayır", sola ok ve Enter "evet" verdi. Yetkili pencereden açılan bağlantı tarayıcıyı yetkisiz açtı.
- Bir süreç odağı kendi penceresini kapatınca kaybediyordu ve sonraki penceresi odaksız açılıyordu. `AllowSetForegroundWindow` ile düzeldi.
- `systray`, etkinleştirilen gizli bir menü öğesini yeniden gösteriyor. "Yeniden bağlan" bu yüzden bağlıyken de görünüyordu, düzeltildi.
- Bilgisayar yeniden başlatılmadı ve oturum kapatılmadı.

### 6.1 Ayrı hesaplar (yarım kaldı)

Geçici standart hesap `wirecord-test`, geliştiricinin oturumunda kendi kimliğiyle çalıştırılarak denendi.

| Deneme | Sonuç |
|---|---|
| Hedef başka kullanıcıyken `status` | Çalıştı |
| Hedef başka kullanıcıyken `down` görevini başlatma | Reddedildi |
| Hedef başka kullanıcıyken `down` | İzin penceresi açıldı, onaylanmayınca tünel çalışmaya devam etti |
| Hedef bu hesapken `down` | İzin penceresi olmadan tüneli durdurdu |
| Hedef bu hesapken görevi değiştirme ve silme, WARP hesabını okuma | Reddedildi |
| Hedef bu hesapken `up`, tepsi, gerçek oturum | Denenemedi |

`up` öncesinde Windows Defender kurulumu `Behavior:Win32/Persistence.A!ml` olarak işaretleyip program kopyalarını, görevleri, kısayolu ve kaldırma kaydını sildi. Kurulumu yapan dosya, hedef hesabı elle veren geçici bir deneme derlemesiydi. Asıl derlemeyle yapılan önceki kurulumlar işaretlenmedi, ama aynı şeyi yaptıkları için onlarda da olabilir. `wirecord remove` Defender'ın yarım bıraktığı kurulumu temizledi.
