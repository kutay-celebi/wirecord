# tray-app Specification

## Purpose

Terminal kullanmayan birinin wirecord'u kurmasını, tünelin durumunu görmesini ve tüneli sistem tepsisinden açıp kapatmasını sağlar.

## Requirements

### Requirement: Kurulumdan sonra tepside görünme
Kurulum başarıyla bittiğinde wirecord sistem tepsisinde görünmelidir (SHALL). Bu, hem pencereli kurulum hem de terminaldeki `wirecord setup` için geçerlidir.

#### Scenario: Kurulum tamamlanır
- **WHEN** kurulum tünelin bağlandığını doğrulayarak biter
- **THEN** wirecord ikonu sistem tepsisinde görünür ve tünel açıktır

#### Scenario: Kurulum başarısız olur
- **WHEN** kurulum bir adımda durur
- **THEN** ikon eklenmez

### Requirement: Çift tıklamayla açma
Wirecord kuruluyken dosyasına veya Başlat menüsü kısayoluna çift tıklanırsa ikon görünmeli ve kapalıysa tünel açılmalıdır (SHALL).

#### Scenario: Kapatılmış wirecord yeniden açılır
- **WHEN** kullanıcı "Kapat" ile kapattığı wirecord'u yeniden açar
- **THEN** ikon görünür ve tünel izin penceresi çıkmadan başlar

#### Scenario: Wirecord zaten açıktır
- **WHEN** ikon görünürken wirecord bir kez daha açılır
- **THEN** ikinci bir ikon oluşmaz
- **AND** tünel kapalıysa açılır

### Requirement: Kapatınca tünelin de durması
Menüdeki "Kapat" tüneli durdurmalı ve ardından ikonu kaldırmalıdır (SHALL). Tünel durdurulamadıysa ikonu kaldırmamalıdır (MUST NOT).

#### Scenario: Kullanıcı wirecord'u kapatır
- **WHEN** tünel açıkken kullanıcı "Kapat" seçeneğine tıklar
- **THEN** tünel izin penceresi çıkmadan durur ve ikon kaybolur

#### Scenario: Duraklatılmış tünel kapatılır
- **WHEN** tünel duraklatılmışken kullanıcı "Kapat" seçeneğine tıklar
- **THEN** ikon kaybolur ve otomatik koruma tüneli yeniden başlatmaz

#### Scenario: Tünel durdurulamaz
- **WHEN** "Kapat" seçildiğinde tünel durdurulamaz
- **THEN** ikon kalır, nedeni gösterilir ve durum gerçek hâliyle görünür

### Requirement: Tünelin ikona bağlı olmaması
İkonun "Kapat" dışında bir nedenle kaybolması tüneli durdurmamalıdır (MUST NOT).

#### Scenario: Tepsi uygulaması beklenmedik şekilde kapanır
- **WHEN** tepsi uygulamasının süreci çöker veya sonlandırılır
- **THEN** Discord tünelden bağlı kalır
- **AND** wirecord yeniden açıldığında ikon doğru durumu gösterir

### Requirement: Durumun ikonda gösterilmesi
İkon şu durumları ayırt etmelidir (SHALL): bağlı, bağlantı yok, duraklatıldı, kapalı, işlem sürüyor. Durum hem ikonun üzerine gelince hem de menüde yazıyla görünmelidir (SHALL). Yalnızca servisin çalışmasına bakarak "bağlı" dememelidir (MUST NOT).

#### Scenario: Tünel bağlıdır
- **WHEN** tünel içinden WARP bağlantısı doğrulanmıştır
- **THEN** ikon ve menü "Bağlı" gösterir

#### Scenario: Bağlantı kopar
- **WHEN** servis çalışırken WARP bağlantısı kesilir
- **THEN** ikon en geç iki dakika içinde bağlantı olmadığını gösterir

#### Scenario: Tünel duraklatılır
- **WHEN** wirecord, WARP'a ulaşılamadığı için tüneli duraklatır
- **THEN** ikon ve menü "Duraklatıldı" gösterir ve tünelin kendiliğinden yeniden deneneceğini söyler

#### Scenario: Tünel terminalden kapatılır
- **WHEN** ikon görünürken terminalde `wirecord down` çalışır
- **THEN** ikon kalır ve en geç on saniye içinde "Kapalı" gösterir

### Requirement: Tepsiden yeniden bağlanma
Tünel kapalıyken, duraklatılmışken veya bağlantı yokken menüde "Yeniden bağlan" seçeneği bulunmalıdır (SHALL).

#### Scenario: Yeniden bağlanma başarılı olur
- **WHEN** kullanıcı "Yeniden bağlan" seçeneğine tıklar ve bağlantı doğrulanır
- **THEN** ikon "Bağlı" gösterir

#### Scenario: Bağlantı kurulamaz
- **WHEN** bağlantı doğrulanamaz
- **THEN** wirecord nedeni gösterir ve terminalde `wirecord doctor` çalıştırılmasını önerir

### Requirement: Tepsiden bağlantıyı kesme
Tünel açıkken menüde "Bağlantıyı kes" seçeneği bulunmalıdır (SHALL). Bu seçenek tüneli durdurmalı, ikonu kaldırmamalıdır (MUST NOT).

#### Scenario: Bağlantı kesilir ve yeniden kurulur
- **WHEN** kullanıcı "Bağlantıyı kes" seçeneğine tıklar
- **THEN** tünel izin penceresi çıkmadan durur, ikon kalır ve "Kapalı" gösterir
- **AND** menüde "Yeniden bağlan" seçeneği görünür

#### Scenario: Bağlantı kesilemez
- **WHEN** tünel durdurulamaz
- **THEN** nedeni gösterilir ve durum gerçek hâliyle görünür

### Requirement: Menüdeki kablo
Menü, tünelin durumunu bir kablo ve fişle göstermelidir (SHALL). Kabloyla yapılan her işlem menüde yazılı bir seçenek olarak da bulunmalıdır (SHALL).

#### Scenario: Fişe veya diske tıklanır
- **WHEN** kullanıcı fişe veya diske bir kez tıklar
- **THEN** fiş takılıysa "Bağlantıyı kes", değilse "Yeniden bağlan" seçilmiş gibi davranılır

#### Scenario: Fiş çekilir
- **WHEN** tünel açıkken kullanıcı fişi çekip dışarıda bırakır
- **THEN** "Bağlantıyı kes" seçilmiş gibi tünel durur ve ikon kalır

#### Scenario: Fiş geri takılır
- **WHEN** tünel bağlıyken kullanıcı fişi çeker ve bırakmadan geri takar
- **THEN** tünel çalışmaya devam eder

#### Scenario: Boştaki fiş takılır
- **WHEN** tünel kapalı veya duraklatılmışken kullanıcı fişi takar
- **THEN** "Yeniden bağlan" seçilmiş gibi tünel başlar

#### Scenario: Ekran okuyucu kullanılır
- **WHEN** ekran okuyucu veya yüksek karşıtlık açıkken kullanıcı ikona tıklar
- **THEN** aynı seçenekler Windows'un kendi menüsünde açılır

### Requirement: Başlangıçta açma seçeneği
Menüdeki "Başlangıçta aç" seçeneği, bilgisayar açılıp kullanıcı oturum açtığında tünelin ve ikonun kendiliğinden başlayıp başlamayacağını belirlemelidir (SHALL). İlk kurulumdan sonra açık olmalıdır (SHALL).

#### Scenario: İlk kurulum
- **WHEN** wirecord ilk kez kurulur
- **THEN** "Başlangıçta aç" işaretlidir

#### Scenario: Seçenek kapatılır
- **WHEN** kullanıcı işareti kaldırır ve bilgisayarı yeniden başlatır
- **THEN** tünel de ikon da başlamaz
- **AND** işaretin kaldırılması o anda açık olan tüneli durdurmaz

#### Scenario: Seçenek açıkken wirecord kapatılır
- **WHEN** seçenek işaretliyken kullanıcı "Kapat" ile wirecord'u kapatır ve bilgisayarı yeniden başlatır
- **THEN** tünel ve ikon yeniden başlar

#### Scenario: Oturum kapatılıp açılır
- **WHEN** seçenek kapalıyken kullanıcı tünel açıkken oturumu kapatıp yeniden açar
- **THEN** ikon görünmez ve tünel durur

#### Scenario: Kurulum tekrarlanır
- **WHEN** seçenek kapalıyken `setup` yeniden çalışır
- **THEN** seçenek kapalı kalır

#### Scenario: Seçenek değiştirilemez
- **WHEN** değişiklik uygulanamaz
- **THEN** işaret eski hâlinde kalır ve nedeni gösterilir

### Requirement: Pencereli kurulum
Wirecord kurulu değilken çift tıklanırsa kurulumu başlatmalı ve tüm soruları Windows pencerelerinde sormalıdır (SHALL). Sorular ve reddedilince olanlar terminaldeki `setup` ile aynı olmalıdır (SHALL).

#### Scenario: Kullanıcı kurulumu tamamlar
- **WHEN** kullanıcı wirecord'a çift tıklar, soruları ve Windows'un izin penceresini onaylar
- **THEN** kurulum terminal gerektirmeden tamamlanır

#### Scenario: Kullanıcı bir soruyu reddeder
- **WHEN** kullanıcı lisans koşulunu veya Cloudflare şartlarını kabul etmez
- **THEN** kurulum durur ve pencere hangi adımda, neden durduğunu yazar

#### Scenario: Uzun süren adım
- **WHEN** WireSock kurulumu gibi uzun bir adım sürer
- **THEN** pencere hangi adımın yapıldığını ve işlemin sürdüğünü gösterir

### Requirement: Farklı bir wirecord dosyasının açılması
Çift tıklanan dosya kurulu wirecord'dan farklıysa wirecord, kurulu olanı değiştirmeden önce sormalıdır (SHALL). İki dosyanın sürümü biliniyor ve farklıysa soru ikisini de yazmalıdır (SHALL).

#### Scenario: Kullanıcı güncellemeyi kabul eder
- **WHEN** kullanıcı yeni indirdiği dosyaya çift tıklar ve güncellemeyi onaylar
- **THEN** kurulum bu dosyayla tekrarlanır, WARP hesabı ve "Başlangıçta aç" tercihi korunur

#### Scenario: Kullanıcı güncellemeyi istemez
- **WHEN** kullanıcı güncellemeyi reddeder
- **THEN** kurulu wirecord açılır ve hiçbir şey değişmez

#### Scenario: Açılan dosya daha yenidir
- **WHEN** 0.1.0 kuruluyken kullanıcı 0.2.0 dosyasına çift tıklar
- **THEN** soru, 0.1.0 sürümünün 0.2.0 ile güncelleneceğini yazar

#### Scenario: Açılan dosya daha eskidir
- **WHEN** 0.2.0 kuruluyken kullanıcı 0.1.0 dosyasına çift tıklar
- **THEN** soru, dosyanın daha eski olduğunu ve 0.2.0 yerine 0.1.0 kurulacağını yazar

#### Scenario: Sürümler karşılaştırılamaz
- **WHEN** dosyalardan biri yerel bir derlemedir, kurulu sürüm okunamaz veya sürümler aynıdır
- **THEN** soru yalnızca dosyanın kurulu wirecord'dan farklı olduğunu söyler

### Requirement: Tepsiden WireSock uygulamasına dokunmadan önce sorma
Tepsi tüneli başlatırken WireSock uygulaması bağlıysa ya da durumu anlaşılamıyorsa, bağlantıyı kesmeden önce bir pencerede kullanıcıya sormalıdır (SHALL).

#### Scenario: Kullanıcı kabul etmez
- **WHEN** kullanıcı WireSock uygulamasının bağlantısının kesilmesini reddeder
- **THEN** uygulama bağlı kalır, wirecord'un tüneli başlamaz ve ikon "Kapalı" gösterir

### Requirement: Tepsi ve pencerelerin dili
Menü, bildirimler ve pencereler terminaldeki komutlarla aynı dil kuralını kullanmalıdır (SHALL).

#### Scenario: Türkçe Windows
- **WHEN** Windows'un görüntüleme dili Türkçedir
- **THEN** menü, bildirimler ve kurulum pencereleri Türkçedir

### Requirement: Kullanılan sürümün menüde gösterilmesi
Menü, çalışan wirecord'un sürümünü her zaman göstermelidir (SHALL).

#### Scenario: Kullanıcı menüyü açar
- **WHEN** 0.1.0 çalışırken kullanıcı ikona tıklar
- **THEN** menüde wirecord adının yanında 0.1.0 yazar

#### Scenario: Ekran okuyucu kullanılır
- **WHEN** ekran okuyucu veya yüksek karşıtlık açıkken menü açılır
- **THEN** sürüm Windows'un kendi menüsünde de yazar

#### Scenario: Yerel derleme kullanılır
- **WHEN** çalışan wirecord sürüm numarası olmayan yerel bir derlemedir
- **THEN** menüde sürüm yerine `dev` yazar
