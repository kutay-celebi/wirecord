# Design

## Context

Gerekçe için bkz. proposal.md, "Why". Kod adları 2026-12-28'deki `2810d2d` commit'ine göredir.

Yaklaşımı belirleyen durum:

- **Yayımlama elle yapılıyor.** GoReleaser taslak açar, exe Windows'ta denendikten sonra taslak yayımlanır. Sürüm numarası `main.version` içine yazılır, yerel derlemede `dev` kalır.
- **Kurulu kopya tünelden geçer.** `setup`, `ProgramPath` yolunu WireSock listesine ekler ve tepsi bu kopyadan çalışır. Tünel açıkken GitHub isteği Cloudflare'ın ortak IP'lerinden çıkar.
- **Güncelleme akışı var.** Farklı bir exe'ye çift tıklanınca `open` sorar ve kurulumu tekrarlar.
- **`state.json` dosyasına tepsi yazamaz.** Dosyayı yalnızca yetkili süreçler değiştirir.
- **Tepsi kütüphanesi bildirim göstermiyor.** `fyne.io/systray` v1.12.2 ikonun penceresini ve kimliğini dışarı açmaz, bildirime tıklandığını bildiren mesajı da yok sayar.

## Goals / Non-Goals

**Goals:**

- Sürümü yayımlamak dışında bakım isteyen bir adım veya sunucu eklememek
- Yetkili servisi internetten gelen veriden uzak tutmak

**Non-Goals:**

- Dosya indirmek, doğrulamak veya çalıştırmak
- Sürüm notlarını uygulamada göstermek

## Genel yapı

```
 GitHub                          tepsi (izinsiz)
+-------------------+  günde 1  +------------------------------+
| releases/latest   |<----------| sürüm kontrolü               |
|  302 .../tag/v0.2.0---------->|   main.version ile karşılaştır|
+-------------------+           |        |            |        |
                                |        v            v        |
                                |  menü satırı    bildirim     |
                                |        |       (sürüm başına |
                                |        |          bir kez)   |
                                +--------+------------+--------+
                                         | tıklama
                                         v
                              tarayıcıda releases/latest
```

## Decisions

### 1. Sürüm, `releases/latest` yönlendirmesinden okunur

`https://github.com/kutay-celebi/wirecord/releases/latest` adresine istek gönderilir ve yönlendirme izlenmeden `Location` başlığı okunur. Adres taslakları ve ön sürümleri göstermez, bu yüzden taslağı yayımlamak yeterlidir. Davranış 2026-12-28'de `goreleaser/goreleaser` deposunda görüldü: yanıt 302, hedef `.../releases/tag/v2.20.7`.

Yalnızca bu deponun `releases/tag/vX.Y.Z` biçimindeki adresi kabul edilir. Başka her yanıt başarısız kontrol sayılır. Kullanıcıya gösterilen tek şey ayrıştırılmış üç sayıdır, açılan adres ise koddaki sabittir. Böylece yanıttaki metin ne ekrana ne de Windows'a ulaşır.

Adres, sürüm numarası gibi derlemede `-ldflags -X` ile değiştirilebilen bir değişkendir. Gerçek Windows denemesi böylece yayımlanmış bir sürüm olmadan yapılır. Çalışan programda adresi değiştiren bir ayar yoktur.

İstek 5 saniyede zaman aşımına uğrar ve kurulu sürümü içermeyen sabit bir `User-Agent` kullanır.

- **Alternatif, GitHub API'si:** Girişsiz sınır IP başına saatte 60 istek. Tünel açıkken kullanıcılar ortak IP'lerden çıktığı için sınır başkalarının istekleriyle dolabilir.
- **Alternatif, belge sitesinde bir sürüm dosyası:** İstek sınırı sorununu azaltır, ama yayımlamaya ikinci bir adım ekler ve asıl sürümle farklılaşabilir. Yönlendirme güvenilir çıkmazsa buna geçilir.

### 2. Kontrolü tepsi yapar

İlk kontrol tepsi açıldıktan bir dakika sonra yapılır, çünkü tünel bağlanırken DNS kısa süre kesilebilir. Başarılı kontrolden sonra 24 saat, başarısız olandan sonra bir saat beklenir. Zaman bir yere yazılmaz, tepsi her açıldığında yeniden başlar.

Kontrol ayrı bir goroutine'de çalışır ve sonucunu `trayApp.run` döngüsüne bir kanalla verir. Tepsi kapanırken sonucu beklemez. Uykuda geçen süre de sayılmalıdır, bu yüzden beş saniyelik `ticker` her seferinde duvar saatine bakar.

`version` değeri `dev` ise kontrol hiç başlamaz.

- **Alternatif, wirecord servisi:** Tepsi kapalıyken de çalışırdı, ama SYSTEM yetkisiyle internetten gelen veriyi işlerdi ve kullanıcının oturumunda bildirim gösteremezdi. Tepsi kapalıyken tünel de kapalı olduğu için kazancı azdır.

### 3. İkonu wirecord kendisi ekler

`fyne.io/systray` kaldırılır. İkon, `internal/tray` içindeki pencere altyapısıyla `Shell_NotifyIcon` üzerinden eklenir. Bu, `add-tray-app` değişikliğinin 8. kararını değiştirir. O kararda kütüphane, ikonun yaşam döngüsünü üstlenmemek için seçilmişti. İlk tasarımda bildirimin tıklaması ikonun penceresine geldiği için bu pencereye ihtiyaç vardı. Menüyü zaten wirecord çizdiğinden kütüphaneden yalnızca ikon, ipucu ve tıklama kullanılıyor.

Korunması gereken davranışlar:

- Explorer yeniden başlayınca (`TaskbarCreated`) ikonun geri gelmesi
- Sol ve sağ tıkın menüyü açması
- Uygulama biterken ikonun kaybolması
- Oturum kapanırken sürecin düzgün bitmesi

- **Alternatif, kütüphanenin penceresine dışarıdan bağlanmak:** Daha az kod değişir, ama kütüphanenin belgelenmemiş pencere sınıfına ve ikon kimliğine bağlı kalır.

Bildirim daha sonra ikondan ayrıldı (9. karar). İkonu wirecord'un eklemesi yine de kalır, çünkü pencere altyapısı zaten var ve bir bağımlılık azalır.

### 4. Menü satırı `Look` ile taşınır

`tray.Look` satırın sürüm numaralı metnini taşır, boşsa satır görünmez. Satıra tıklayınca panel kapanır, çünkü tarayıcı öne geçer ve tünelin durumu değişmez. Yeni `tray.Update` olayı `trayApp.handle` içinde sayfayı açar. Satır, bağlantı seçeneklerinin altında ve "Başlangıçta aç"ın üstündedir. `showMenu` aynı seçeneği Windows menüsüne ekler.

Panelin pencere yüksekliği bugün üç satır ve üç satırlık durum açıklamasına göre hesaplanıyor. Duraklatılmışken dört satır birlikte görüneceği için bir satır yükseklik eklenir.

`work` durumu sıfırdan kurduğu için sürüm numarası orada da korunmalıdır, yoksa satır işlem sırasında kaybolur.

Kullanılan sürüm hiç değişmediği için `Look` ile değil, `tray.Labels` ile bir kez verilir. Panelde wirecord adının yanında silik yazılır, `showMenu` onu durumun üstünde ayrı bir satırda gösterir. Seçenek satırı eklenmediği için panelin yüksekliği değişmez. Bu, kullanıcının 2026-12-28'deki denemeden sonraki isteğidir.

Yeni sürüm satırı, logodaki diski andıran kırmızı bir indirme ikonuyla başlar ve yazısı bu kadar sağa kayar. Windows menüsünde ikon yoktur, orada yazı yeterlidir.

### 5. Son bildirilen sürüm kullanıcının kayıt defterindedir

Değer `HKCU\Software\wirecord` altına, bildirim gösterildikten sonra yazılır. Bulunan sürüm bu değerle aynıysa bildirim çıkmaz. Yazılamazsa aynı süreçte yeniden bildirilmez.

`remove` değeri, yetkili kısım başarıyla bittikten sonra izinsiz süreçte siler. Yetkili süreç başka bir yöneticinin hesabıyla çalışabilir ve onun `HKCU` anahtarı farklıdır.

- **Alternatif, `state.json`:** Tepsinin yazabilmesi için servise yeni bir komut eklemek gerekir. Bir bildirim için yetkili yüzey büyütülmez.

### 6. Sürümler `golang.org/x/mod/semver` ile karşılaştırılır

Paket, ön sürümlerin sırasını da doğru verir (`0.2.0-rc.1` < `0.2.0`). `vX.Y.Z` biçimi dışındaki yayımlanmış sürümler kontrolde ayrıca reddedilir.

- **Alternatif, elle yazmak:** Üç sayı için kolaydır, ama kurulu sürüm bir ön sürüm olabildiği için sıralama kuralını da yazmak gerekir.

### 7. Güncelleme sorusu sürümü dosyadan okur

Açılan dosyanın sürümü `main.version`, kurulu kopyanınki exe'nin dosya özelliklerindeki `ProductVersion` metnidir. GoReleaser ikisine de aynı değeri yazar. Kurulu kopya çalıştırılmaz.

Biri geçerli bir sürüm değilse veya ikisi aynıysa bugünkü `UpdateQuestion` metni kalır. Daha yeni ve daha eski dosya için iki ayrı metin eklenir.

### 8. `doctor` aynı kontrolü kullanır

`doctor` sonucu en son satırda gösterir. Yeni sürüm ve başarısız kontrol `DoctorInfo`, `dev` ise `DoctorSkipped` olur. İkisi de sorun sayısını artırmaz.

### 9. Bildirim bir Windows hatırlatıcısıdır

`Shell_NotifyIcon` bildiriminin süresini Windows belirler (varsayılan 5 saniye) ve uygulama bunu değiştiremez. Kullanıcı 2026-12-28'deki denemeden sonra bildirimin kapatılana kadar kalmasını istedi. Bu yüzden bildirim WinRT ile, `scenario="reminder"` olarak ve iki düğmeyle gösterilir. Windows 11'de (26300) dokunulmadan 24 saniye ekranda kaldığı görüldü.

WinRT, bildirimi gösteren uygulamanın Başlat menüsünde kimliği olan bir kısayolunu ister. Kurulumun zaten eklediği kısayola `System.AppUserModel.ID` yazılır. Bildirimin adı ve ikonu da oradan gelir. Tıklamalar `protocol` türündedir ve sayfayı Windows açar, bu yüzden COM kaydı gerekmez ve tıklama wirecord kapalıyken de çalışır.

Ekranda kalan bildirim eskiyebileceği için yeni bildirimden önce, sayfa menüden açılınca, güncel sürüm bulununca ve kaldırırken kapatılır.

- **Alternatif, `scenario="incomingCall"`:** O da kalır, ama gelen arama gibi görünür. Kullanıcı hatırlatıcı görünümünü seçti.
- **Alternatif, wirecord'un kendi penceresi:** Rahatsız etmeyin ayarını ve bildirim ayarlarını yok sayardı.

## Risks / Trade-offs

- [Tepsi kütüphanesini kaldırmak çalışan ikonu bozabilir] → İkon değişikliği ayrı bir grupta, bildirimden önce yapılır ve listelenen davranışlar gerçek Windows'ta denenir.
- [GitHub yönlendirmeyi değiştirebilir veya ortak IP'leri sınırlayabilir] → Kontrol sessizce başarısız olur ve yeniden denenir. Kalıcı olursa belge sitesindeki dosyaya geçilir, ama eski sürümler bunu öğrenemez.
- [Deponun adı veya sahibi değişirse eski sürümler yeni sürümü bulamaz] → Yayımlandıktan sonra depo taşınmaz. Taşınacaksa önce eski adresten bir geçiş sürümü çıkarılır.
- [Kullanıcı bildirimi kaçırabilir] → Menüdeki satır güncellenene kadar kalır.
- [Kısayol yeni oluşturulduysa Windows bildirimi hata vermeden yutabilir] → İlk kontrol tepsi açıldıktan bir dakika sonradır, menüdeki satır her durumda görünür.
- [Windows'un hatırlatıcılara izin veren ayarı, bildirimi rahatsız etmeyin açıkken de gösterebilir] → Karar kullanıcının Windows ayarındadır, bildirim sürüm başına bir kez çıkar.
- [Windows, bildirim gösteren uygulamanın ayar kaydını kendi kayıt defteri bölümünde tutar] → Kayıt Windows'a aittir ve kullanıcının seçimini içerebilir, kaldırırken silinmez.
- [Hatalı bir sürüm yayımlanırsa bütün kullanıcılara duyurulur] → Taslak yayımlanmadan önce Windows'ta denenmeye devam eder. Yayından kaldırılan sürüm sonraki kontrolden sonra duyurulmaz.
- [Kaldırma başka bir hesabın yönetici terminalinden yapılırsa kayıt defterindeki değer kalır] → Değer yalnızca bir sürüm numarasıdır ve etkisi yoktur.
- [Yeni ağ isteği ve kod Defender'ın sonucunu değiştirebilir] → Gerçek Windows denemesinde Defender kayıtlarına bakılır. Uyarı çıkarsa durulur ve karar kullanıcıya getirilir.
