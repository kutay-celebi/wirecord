# Spec Delta

## ADDED Requirements

### Requirement: Kurulumdan sonra izin istenmemesi
Kurulum yapılan kullanıcı tüneli açarken, kapatırken veya "Başlangıçta aç" seçeneğini değiştirirken Windows'un izin penceresi çıkmamalıdır (MUST NOT). Bu yetki yalnızca bu işlemlerle sınırlı olmalıdır (SHALL).

#### Scenario: Standart kullanıcı tüneli kapatıp açar
- **WHEN** wirecord'un kurulduğu standart kullanıcı `wirecord down` ve ardından `wirecord up` çalıştırır
- **THEN** izin penceresi çıkmaz ve sonuç kullanıcının kendi terminalinde görünür

#### Scenario: Bilgisayardaki başka bir kullanıcı
- **WHEN** wirecord'un kurulmadığı bir standart kullanıcı `wirecord down` çalıştırır
- **THEN** işlem ancak Windows'un izin penceresi onaylanırsa yapılır

#### Scenario: Kullanıcı yetkili işlemi değiştirmeye çalışır
- **WHEN** standart kullanıcı bu yetkiyle başka bir program veya farklı bir ayar çalıştırmayı dener
- **THEN** Windows buna izin vermez

### Requirement: Başlat menüsü kısayolu
Kurulum, Başlat menüsüne kurulu wirecord'u açan bir kısayol eklemelidir (SHALL).

#### Scenario: İndirilen dosya silinmiştir
- **WHEN** kullanıcı kurulumdan sonra indirdiği dosyayı siler ve Başlat menüsünden wirecord'u açar
- **THEN** wirecord açılır ve tünel başlar

### Requirement: Yüklü uygulamalardan kaldırma
Kurulu wirecord, Windows'un "Yüklü uygulamalar" listesinde görünmelidir (SHALL). Oradan başlatılan kaldırma, soruları ve sonucu Windows pencerelerinde göstermeli ve terminaldeki `remove` ile aynı şeyleri silmelidir (SHALL).

#### Scenario: Kullanıcı wirecord'u kaldırır
- **WHEN** kullanıcı listede wirecord için "Kaldır" seçeneğine tıklar, soruyu ve Windows'un izin penceresini onaylar
- **THEN** wirecord terminal gerekmeden kaldırılır ve listeden kaybolur
- **AND** son pencere, indirilen dosyanın elle silinebileceğini ve Cloudflare'daki cihaz kaydının silinmediğini söyler

#### Scenario: Kullanıcı vazgeçer
- **WHEN** kullanıcı kaldırma sorusunu veya izin penceresini reddeder
- **THEN** hiçbir şey silinmez ve tünel çalışmaya devam eder

#### Scenario: Tepsi uygulaması kapalıdır
- **WHEN** ikon görünmüyorken kullanıcı kaldırmayı listeden başlatır
- **THEN** kaldırma aynı şekilde tamamlanır

#### Scenario: Kaldırma yarıda kalır
- **WHEN** kaldırma bir hata nedeniyle tamamlanamaz
- **THEN** pencere nedeni yazar
- **AND** wirecord listede kalır ve kaldırma yeniden denenebilir

### Requirement: Kaldırma yolunun söylenmesi
Pencereli kurulum bittiğinde wirecord'un "Yüklü uygulamalar" listesinden kaldırılabileceğini söylemelidir (SHALL).

#### Scenario: Kurulum biter
- **WHEN** pencereli kurulum başarıyla tamamlanır
- **THEN** son pencere, indirilen dosyayı silmenin wirecord'u kaldırmadığını ve nereden kaldırılacağını yazar

## MODIFIED Requirements

### Requirement: Kurulumun geri alınması
`wirecord remove` yalnızca wirecord'un eklediği servisi, zamanlanmış görevleri, kısayolu, "Yüklü uygulamalar" kaydını, dosyaları ve hesap bilgilerini silmelidir (SHALL).

#### Scenario: Kaldırma tamamlanır
- **WHEN** kullanıcı `wirecord remove` çalıştırır ve onaylar
- **THEN** tünel durur, wirecord'un servisi, zamanlanmış görevleri ve bilgisayardaki dosyaları silinir
- **AND** Discord kurulumu ve WireSock uygulamasının profilleri değişmez

#### Scenario: Tepsi uygulaması açıktır
- **WHEN** ikon görünürken `wirecord remove` tamamlanır
- **THEN** ikon kaybolur; Başlat menüsü kısayolu, "Yüklü uygulamalar" kaydı ve wirecord'un zamanlanmış görevleri silinir

#### Scenario: Servis başka bir araca aittir
- **WHEN** WireSock istemci servisi artık wirecord'un ayar dosyasını kullanmıyordur
- **THEN** `remove` servisi silmez ve bunu bildirir

#### Scenario: Cloudflare'daki kayıt
- **WHEN** kaldırma tamamlanır
- **THEN** çıktı, yerel hesap bilgilerinin silindiğini ama Cloudflare'daki cihaz kaydının silinmediğini söyler
