# update-notice Specification

## Purpose

Kullanıcının yeni bir wirecord sürümü yayımlandığını kendisi aramadan öğrenmesini ve indirme sayfasına kolayca ulaşmasını sağlar.

## Requirements

### Requirement: Yeni sürümün aranması
İkon görünürken wirecord, yayımlanmış en son kararlı sürümü günde en az bir kez öğrenmeye çalışmalıdır (SHALL). Yalnızca kurulu olandan daha yeni bir sürümü haber vermelidir (SHALL).

#### Scenario: Yeni sürüm yayımlanır
- **WHEN** 0.1.0 kuruluyken 0.2.0 yayımlanır ve ikon görünür durumdadır
- **THEN** wirecord internet varken en geç 24 saat içinde 0.2.0 sürümünü haber verir

#### Scenario: Kurulu sürüm günceldir
- **WHEN** en son yayımlanan sürüm kurulu sürümle aynı veya ondan eskidir
- **THEN** kullanıcı yeni sürümle ilgili hiçbir şey görmez

#### Scenario: Taslak veya ön sürüm vardır
- **WHEN** kurulu sürümden yeni olan yalnızca bir taslak veya `0.2.0-rc.1` gibi bir ön sürümdür
- **THEN** kullanıcı yeni sürümle ilgili hiçbir şey görmez

#### Scenario: Ön sürüm kuruludur
- **WHEN** 0.2.0-rc.1 kuruluyken 0.2.0 yayımlanır
- **THEN** wirecord 0.2.0 sürümünü haber verir

#### Scenario: Yerel derleme kullanılır
- **WHEN** çalışan wirecord sürüm numarası olmayan yerel bir derlemedir
- **THEN** wirecord yeni sürüm aramaz

### Requirement: Kontrolün rahatsız etmemesi
Yeni sürüm öğrenilemezse wirecord kullanıcıya hata göstermemeli (MUST NOT) ve daha sonra yeniden denemelidir (SHALL). Kontrol, tüneli ve menünün kullanımını etkilememelidir (MUST NOT).

#### Scenario: Sürüm sayfasına ulaşılamaz
- **WHEN** internet yoktur veya GitHub yanıt vermez
- **THEN** hiçbir pencere veya bildirim çıkmaz ve ikon tünelin durumunu göstermeye devam eder
- **AND** wirecord sonraki denemede başarılı olursa yeni sürümü haber verir

#### Scenario: Beklenmeyen bir yanıt gelir
- **WHEN** yanıt geçerli bir wirecord sürümü göstermez
- **THEN** wirecord bunu yeni sürüm saymaz ve yanıttaki metni kullanıcıya göstermez

#### Scenario: Kontrol uzun sürer
- **WHEN** yanıt beklenirken kullanıcı menüyü açar veya wirecord'u kapatır
- **THEN** menü ve kapatma beklemeden çalışır

### Requirement: Yeni sürümün menüde gösterilmesi
Yeni sürüm bulunduğunda menüde sürüm numarasını yazan bir seçenek görünmelidir (SHALL). Bu seçenek, wirecord güncellenene kadar kalmalıdır (SHALL). Seçenek, başındaki ikonla diğerlerinden ayrılmalıdır (SHALL).

#### Scenario: Kullanıcı seçeneğe tıklar
- **WHEN** 0.2.0 haber verilmişken kullanıcı menüdeki yeni sürüm seçeneğine tıklar
- **THEN** varsayılan tarayıcıda wirecord'un indirme sayfası açılır
- **AND** tünelin durumu değişmez

#### Scenario: Kullanıcı menüye bakar
- **WHEN** yeni sürüm varken kullanıcı menüyü açar
- **THEN** yalnızca yeni sürüm seçeneğinin başında bir indirme ikonu görünür

#### Scenario: Tünel herhangi bir durumdadır
- **WHEN** yeni sürüm varken tünel bağlı, kapalı, duraklatılmış veya bağlantısızdır
- **THEN** yeni sürüm seçeneği diğer seçenekler ve durum yazısıyla birlikte tam olarak görünür

#### Scenario: Ekran okuyucu kullanılır
- **WHEN** ekran okuyucu veya yüksek karşıtlık açıkken menü açılır
- **THEN** yeni sürüm seçeneği Windows'un kendi menüsünde de bulunur

#### Scenario: Kullanıcı günceller
- **WHEN** kullanıcı yeni sürümü kurar
- **THEN** seçenek menüde görünmez

### Requirement: Sürüm başına bir bildirim
Wirecord, bulduğu her yeni sürüm için kullanıcıya bir kez Windows bildirimi göstermelidir (SHALL). Aynı sürüm için bildirimi tekrarlamamalıdır (MUST NOT). Bildirim, kullanıcı ona tepki verene kadar kendiliğinden kapanmamalıdır (MUST NOT).

#### Scenario: Yeni sürüm ilk kez bulunur
- **WHEN** 0.2.0 ilk kez bulunur
- **THEN** sürüm numarasını yazan bir Windows bildirimi çıkar

#### Scenario: Kullanıcı bildirime tepki vermez
- **WHEN** bildirim ekrandadır ve kullanıcı ona dokunmaz
- **THEN** bildirim ekranda kalır

#### Scenario: Kullanıcı bildirimi kapatır
- **WHEN** kullanıcı bildirimdeki "Kapat" düğmesine basar
- **THEN** bildirim kapanır, menüdeki seçenek kalır

#### Scenario: Bildirim gereksizleşir
- **WHEN** kullanıcı indirme sayfasını menüden açar, wirecord'u günceller veya kaldırır
- **THEN** wirecord ekranda kalan bildirimi kapatır

#### Scenario: Kullanıcı bildirime tıklar
- **WHEN** kullanıcı bildirime veya üzerindeki indirme sayfası düğmesine tıklar
- **THEN** varsayılan tarayıcıda wirecord'un indirme sayfası açılır

#### Scenario: Bilgisayar yeniden başlar
- **WHEN** 0.2.0 bildirimi gösterilmiştir ve kullanıcı güncellemeden bilgisayarı yeniden başlatır
- **THEN** 0.2.0 için yeniden bildirim çıkmaz, menüdeki seçenek yine görünür

#### Scenario: Daha yeni bir sürüm çıkar
- **WHEN** 0.2.0 bildirimi gösterilmiştir ve ardından 0.3.0 yayımlanır
- **THEN** 0.3.0 için bir bildirim çıkar ve menüde 0.3.0 yazar

#### Scenario: Kullanıcı bildirimleri kapatmıştır
- **WHEN** Windows ayarları wirecord'un bildirim göstermesine izin vermez
- **THEN** wirecord bunu aşmaya çalışmaz ve yeni sürüm menüde görünür

### Requirement: Kendiliğinden güncelleme yapılmaması
Wirecord yeni sürümü kendisi indirmemeli veya kurmamalıdır (MUST NOT).

#### Scenario: Kullanıcı hiçbir şey yapmaz
- **WHEN** yeni sürüm haber verilir ve kullanıcı tepki vermez
- **THEN** kurulu wirecord değişmez ve çalışmaya devam eder

### Requirement: Kontrolün kişisel bilgi göndermemesi
Sürüm isteği kullanıcıyı, bilgisayarı, WARP hesabını veya kurulu sürümü tanıtan bir bilgi içermemelidir (MUST NOT).

#### Scenario: Sürüm aranır
- **WHEN** wirecord yeni sürüm arar
- **THEN** GitHub yalnızca herkese açık sürüm sayfası için yapılmış, kimlik bilgisi içermeyen bir istek alır

### Requirement: Kaldırınca bildirim kaydının silinmesi
Wirecord, kurulduğu kullanıcı tarafından kaldırıldığında son bildirilen sürümün kaydını da silmelidir (SHALL).

#### Scenario: Wirecord kaldırılır
- **WHEN** wirecord'un kurulduğu kullanıcı kaldırmayı tamamlar
- **THEN** bilgisayarda son bildirilen sürümün kaydı kalmaz
