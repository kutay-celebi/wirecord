# Design

## Context

Gerekçe için bkz. proposal.md, "Why". Tasarımı şunlar belirliyor:

- **`add-discord-warp-tunnel` temeldir.** Komut akışları `computer` arayüzü üzerinden çalışır. Yönetici izni gereken kısım `asAdministrator` ile ya aynı süreçte ya da `runas` ile açılan ikinci süreçte yürür. Aşağıdaki kod adları 2026-12-27'deki çalışma kopyasına göredir ve o değişiklik henüz bitmemiştir.
- **Tüneli başlatmak yönetici izni ister.** Servisi başlatmanın yanında DNS önbelleğini temizlemek (`ipconfig /flushdns`) ve maskeleme değişirse `.conf` dosyasını yazmak da gerekir. Önbellek temizlenmezse tünel kapalıyken alınan yanlış yanıt Discord'u engelleyebilir.
- **Yetkili süreç bugün soru soruyor.** `upPrivileged` içindeki `releaseApp`, WireSock uygulaması için onay ister. `setupPrivileged` lisans ve şart onaylarını ister.
- **Kurulu kopya tünelin listesindedir.** `%ProgramFiles%\wirecord\wirecord.exe` kendi bağlantısını doğrudan kontrol edebilir. Başka yerdeki bir kopya edemez.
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
|        - sonucu okur <---+---- result.json -----------+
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
- Yetkili görevlerin süresi en fazla üç dakikadır. Tepsi görevinin süre sınırı yoktur, yoksa Windows onu üç gün sonra kapatır.

Aynı adlı bir görev varsa önce silinir, çünkü standart kullanıcı bu adı önceden almış olabilir.

### 2. Görevin sonucunu bir dosyayla döndürmek

Zamanlanmış görevin çıktısı onu başlatana ulaşmaz. Yetkili süreç `%ProgramData%\wirecord\result.json` dosyasına artan bir işlem numarası, komut, mesajlar ve bittiyse çıkış kodu yazar. Başlatan süreç önce eski numarayı okur, görevi başlatır ve aynı komutun daha büyük numaralı sonucunu bekler. Üç dakikada sonuç gelmezse hata verir.

- Dosya `state.json` ile aynı erişim kurallarını kullanır: herkes okur, yalnızca SYSTEM ve Administrators yazar. Gizli bilgi içermez.
- SYSTEM kullanıcının dilini bilmez. Bu yüzden dosyaya hazır metin değil, `internal/i18n` anahtarı ve değerleri yazılır. Metni okuyan süreç kendi dilinde kurar.
- Okuyan süreç dosyayı açık tutarken Windows değiştirmeyi reddedebilir. Yazan taraf kısa süre yeniden dener.
- Yetkili işlemler bilgisayar genelinde tek bir kilit (mutex) alır. Böylece terminaldeki `down` ile tepsideki `up` iç içe geçmez.
- **Alternatif, named pipe:** Görevin komutu sabit olduğu için kanal adı aktarılamaz. Adı sabit bir kanalda ise SYSTEM süreci kullanıcının açtığı bir kanala bağlanırdı.

### 3. WireSock uygulaması sorusunu görevden önce sormak

SYSTEM görevi kullanıcıya soru soramaz. `releaseApp` bu yüzden `upPrivileged` içinden `up` içine, yetkili kısımdan önceye taşınır. Tünel zaten bağlıysa soru sorulmaz.

Yetkili kısım uygulamanın bağlı olduğunu kesin görürse hata döndürür. Durumu anlaşılamıyorsa devam eder, çünkü kullanıcıya az önce sorulmuştur. `setup` içindeki soru yerinde kalır.

### 4. "Başlangıçta aç"

Tercih `state.json` içinde `manual_start` olarak durur. Alan yoksa veya `false` ise açılışta başlar, böylece eski kurulumlar ve ilk kurulum varsayılanı alır. Görev iki yeri birlikte değiştirir:

| Seçenek | WireSock servisi | `wirecord-tray` görevi |
|---|---|---|
| Açık | otomatik | oturum açılınca başlar |
| Kapalı | elle | tetikleyicisi kapalı, görev durur |

`wirecord-tray` hedef kullanıcının kendi haklarıyla ve oturumunda çalışır. Yalnızca tetikleyicisi kapatılır, çünkü Windows kapalı bir görevi elle de başlatmaz.

`InstallService` bugün servisi her zaman otomatik kuruyor. Tekrarlanan `setup` tercihi bozmasın diye başlangıç türünü `state.json` belirler. Bir adım başarısız olursa önceki değerler geri yazılır.

- **Alternatif, tüneli açılışta tepsinin başlatması:** Tek bir ayar yeterdi, ama Discord genellikle açılışta başladığı için tünelden önce bağlanmaya çalışırdı.
- **Alternatif, tepsi için `Run` kayıt anahtarı:** İzin başka bir yönetici hesabıyla verildiğinde yanlış kullanıcının anahtarına yazma riski var. Görev, hedef kullanıcıyı SID ile alır.

### 5. Tepsinin yaşam döngüsü

- **Açılış:** Tepsi her başladığında `up` akışını çalıştırır. Tünel zaten açıksa bu yalnızca DNS önbelleğini temizler. Böylece açılışta servisten önce önbelleğe giren yanlış yanıt da silinir.
- **Kapat:** Önce `down` çalışır, başarılı olursa ikon kalkar. `fyne.io/systray` oturum kapanırken de çıkış işlevini çağırdığından tünel orada değil, menü olayında durdurulur.
- **Tek ikon:** Oturum başına bir mutex tutulur. İkinci süreç, çalışan tepsiye bir olayla (event) haber verip çıkar. Tepsi kapalı tüneli açar.
- **Durum:** Servis durumu 5 saniyede bir, WARP bağlantısı 60 saniyede bir ve her işlemden sonra kontrol edilir. Kontrol tepsinin içinde yapılır, çünkü tepsi tünelin listesindeki kopyadır.
- **Hatalar:** Kullanıcının başlattığı işlem başarısız olursa bir pencere nedeni yazar. Kendiliğinden kopan bağlantı yalnızca ikonu değiştirir.

`setup` ve `remove`, yetkili kısımdan önce tepsiye kapanma olayı gönderir ve kapanmasını bekler. Bu kapanış `down` çalıştırmaz. Tepsi başka bir Windows oturumunda açıksa `setup` onu kapatamaz ve kullanıcıya kapatmasını söyler.

`setup` bitince tepsiyi izinsiz süreç başlatır. Terminal baştan yöneticiyse `wirecord-tray` görevi elle başlatılır, böylece tepsi yönetici haklarıyla çalışmaz.

### 6. Tek dosyada terminal ve pencere

Exe konsol programı olarak kalır, çünkü terminalin komutun bitmesini beklemesi ve çıkış kodunu alması buna bağlıdır. Manifest içindeki `consoleAllocationPolicy = detached`, Windows 11 24H2 ve sonrasında çift tıklamada konsol penceresi açılmasını önler. Eski sürümlerde pencere kısa süre görünür ve wirecord onu hemen bırakır.

Komutsuz çalıştırmada karar şöyle verilir: konsolu başka bir süreçle paylaşıyorsa veya çıktısı bir dosyaya ya da pipe'a gidiyorsa yardım metni gösterilir. Aksi hâlde tepsi açılır. Zamanlanmış görev gizli `tray` komutunu kullanır.

Konsolsuz bir süreçten açılan her konsol programı kendi penceresini gösterebilir. Bu yüzden `ipconfig`, `schtasks`, `winget`, WireSock araçları ve kontrol kopyası gizli pencereyle başlatılır.

- **Alternatif, pencere programı (`-H windowsgui`):** Terminal komutun bitmesini beklemez, çıkış kodu ve sorular bozulur.
- **Alternatif, iki ayrı exe:** Her iki sorunu da çözer, ama indirilen tek dosya fikrini bozar.

Manifest ve ikon `go-winres` ile bir `.syso` dosyasına derlenir ve depoya eklenir. Böylece `go build` komutu değişmez.

### 7. Pencereler

Soru sorma ve mesaj gösterme küçük bir arayüzün arkasına alınır. Terminal uygulaması bugünkü `confirm` ve `print` davranışını, pencere uygulaması Windows'un `TaskDialogIndirect` işlevini kullanır. İlerleme penceresi adım adını ve süren işlem çubuğunu gösterir. Lisans ve şart adresleri tıklanabilir bağlantıdır.

Pencereli kurulumda yetkili süreç kendi pencerelerini doğrudan gösterir. Seçilen biçim ona dil gibi parametreyle iletilir. Yetkili süreç gizli pencere ayarıyla başlatıldığı için ilk penceresini açıkça görünür yapmalıdır.

- **Alternatif, web tabanlı veya hazır arayüz kütüphanesi:** Birkaç soru için exe'yi büyütür ve yeni bir bağımlılık getirir.

### 8. Tepsi kütüphanesi

`fyne.io/systray` v1.12.2 kullanılır. Bu sürüm 2026-12-27'de `CGO_ENABLED=0 GOOS=windows` ile derlendi, yani Linux'tan çapraz derleme bozulmaz. Explorer yeniden başladığında ikonu geri ekler.

- **Alternatif, `Shell_NotifyIcon` çağrılarını kendimiz yazmak:** Bağımlılık eklemez, ama menü ve pencere döngüsünü de üstlenmemiz gerekir.

### 9. Kısayol ve sürüm farkı

Kısayol tüm kullanıcıların Başlat menüsüne, kurulu kopyayı gösterecek şekilde eklenir. Kurulu kopya komutsuz açıldığında 6. karardaki kural geçerlidir.

Çift tıklanan dosya kurulu kopyayla bayt bayt karşılaştırılır. Farklıysa güncelleme sorulur. Dosyanın daha yeni mi eski mi olduğu söylenmez, çünkü exe'de henüz sürüm bilgisi yok.

### 10. "Yüklü uygulamalar" kaydı

`setup`, tüm bilgisayar için geçerli kaldırma kaydını (`HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\wirecord`) yazar. Kayıt; ad, ikon ve kurulu kopyayı gizli `remove-window` komutuyla çalıştıran kaldırma satırını içerir. "Değiştir" ve "Onar" seçenekleri kapatılır. Sürüm yazılmaz, çünkü exe'de henüz sürüm bilgisi yok.

`remove-window`, `remove` ile aynı akışı 7. karardaki pencerelerle çalıştırır. Ayrı bir kaldırma mantığı yoktur. Önce kaldırma sorusu, sonra izin penceresi, WireSock'u wirecord kurduysa ardından WireSock sorusu gelir.

Son üç adımın sırası dosyalar, kurulu kopya ve kayıttır. Böylece yarıda kalan bir kaldırma listeden yeniden denenebilir. `removePrivileged` bugün kurulu kopyayı `state.json` dosyasından önce siliyor, bu sıra değişir. `state.json` dosyasının önce gitmesi sorun olmaz, çünkü WireSock sorusu o noktada yanıtlanmış ve uygulanmıştır. Çalışan kopyayı silmek için `RemoveProgram` içindeki taşıma ve sonraki açılışta silme yöntemi kullanılır.

- **Alternatif, tepsi menüsünde "Kaldır":** Tepsi kapalıyken erişilemez ve "Kapat" ile karışabilir.
- **Alternatif, Başlat menüsünde ikinci kısayol:** Menüyü kalabalıklaştırır ve kullanıcı kaldırmayı genellikle orada aramaz.

### 11. Kod düzeni

```
cmd/wirecord/          komutlar, tepsi akışı, çalıştırma biçiminin seçilmesi
internal/schedule/     zamanlanmış görevler
internal/tray/         ikon, menü, tek ikon kilidi
internal/dialog/       Windows pencereleri
internal/store/        result.json, manual_start, kısayol, kaldırma kaydı
internal/wiresock/     servis başlangıç türü
```

## Risks / Trade-offs

- [Kullanıcının hesabında çalışan her program tüneli açıp kapatabilir] → Yetki dört sabit komutla sınırlıdır. Kullanıcı bunu kabul etti.
- [Standart kullanıcının SYSTEM görevini başlatabildiği henüz denenmedi] → 1.1 denemesi bunu kod yazılmadan gösterir. `schtasks` erişim kuralını uygulamazsa aynı görev Task Scheduler'ın COM arayüzüyle oluşturulur.
- [Kurumsal ayarlar zamanlanmış görevleri engelleyebilir] → `runas` yolu yedek olarak kalır.
- [Kullanıcı indirdiği dosyayı silince wirecord'un kalktığını sanabilir] → Kurulumun son penceresi ve README kaldırma yolunu söyler.
- [Windows 11 24H2 öncesinde konsol penceresi kısa süre görünür] → Kabul edilir, README açıklar.
- [Tepsi açıkken dakikada bir küçük bir bağlantı kontrolü yapılır] → Aralık tek bir sabittir. Tepsi kapalıyken kontrol yapılmaz.
- [İki değişiklik aynı dosyaları düzenler] → Uygulama, `add-discord-warp-tunnel` 7. grubu bitince başlar.

## Migration Plan

Bu değişiklikten önce kurulmuş bir wirecord'da görevler, kısayol ve "Yüklü uygulamalar" kaydı yoktur. Tekrarlanan `setup` bunları ekler. O zamana kadar komutlar izin penceresiyle çalışır. Geri alma yolu "Yüklü uygulamalar" listesi veya `wirecord remove` komutudur.

## Deneme sonuçları

Bir sonuç yukarıdaki kararlardan birini çürütürse önce ilgili karar ve spec güncellenir, sonra koda geçilir.

Henüz deneme yapılmadı.
