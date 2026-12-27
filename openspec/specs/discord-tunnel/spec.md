# discord-tunnel Specification

## Purpose

Discord masaüstü uygulamasının trafiğini WARP üzerinden taşıyan, hep açık bir tünel sağlar ve bilgisayardaki diğer trafiğe dokunmaz.

## Requirements

### Requirement: Yalnızca Discord'un tünellenmesi
Tünel, Discord masaüstü uygulamasının trafiğini taşımalıdır (SHALL). Wirecord'un kendi bağlantı kontrolü ve DNS sorguları dışında başka hiçbir uygulamanın trafiğini taşımamalıdır (MUST NOT).

#### Scenario: Discord bağlanır
- **WHEN** tünel açıkken Discord masaüstü uygulaması çalışır
- **THEN** mesajlaşma ve sesli sohbet trafiği WARP üzerinden gider

#### Scenario: Başka bir uygulama bağlanır
- **WHEN** tünel açıkken tarayıcı bir IP kontrol sitesini açar
- **THEN** site kullanıcının kendi internet sağlayıcısındaki IP adresini görür

### Requirement: Discord sürümlerinin kapsanması
Tünel, hedef kullanıcının Stable, PTB ve Canary sürümlerini ve bunların güncelleyicilerini kapsamalıdır (SHALL).

#### Scenario: Discord kendini günceller
- **WHEN** Discord güncellenir ve yeni sürümün klasörü oluşur
- **THEN** yeni sürüm `setup` tekrar çalıştırılmadan tünellenir

#### Scenario: Sonradan başka sürüm kurulur
- **WHEN** kullanıcı `setup` sonrasında Discord PTB veya Canary kurar
- **THEN** o sürüm de `setup` tekrar çalıştırılmadan tünellenir

### Requirement: DNS engelinde çalışma
Tünel açıkken Discord, kullanıcının ağı Discord alan adlarını yanlış adrese çözse bile bağlanabilmelidir (SHALL). Bu, bilgisayar aynı anda birden fazla ağa bağlıyken de kullanıcı bir şey yapmadan sağlanmalıdır (SHALL).

#### Scenario: Ağ, discord.com için yanlış adres döndürür
- **WHEN** tünel dışındaki DNS sorgusu `discord.com` için engel sayfasının adresini döndürür
- **THEN** tünel içindeki Discord gerçek sunucuya bağlanır

#### Scenario: Yanlış adres önceden önbelleğe girmiştir
- **WHEN** Windows, `discord.com` için yanlış adresi tünel açılmadan önce önbelleğe almıştır ve kullanıcı `setup` veya `up` çalıştırır
- **THEN** Discord, yanlış yanıtın süresinin dolması beklenmeden gerçek sunucuya bağlanır

#### Scenario: Bilgisayar iki bağlantı kullanır
- **WHEN** bilgisayar aynı anda iki Wi-Fi bandına veya hem Wi-Fi'a hem kabloya bağlıdır ve ağ `discord.com` için yanlış adres döndürür
- **THEN** tünel açıkken Discord gerçek sunucuya bağlanır

### Requirement: DNS sorgularının tünelden geçmesi
Tünel açıkken bilgisayardaki tüm uygulamaların şifrelenmemiş DNS sorguları, bilgisayarın ana ağ bağlantısında WARP üzerinden çözülmelidir (SHALL). Discord adlarının sorguları her bağlantıda tünelden geçmelidir (SHALL). Bu durum diğer uygulamaların asıl trafiğini tünele sokmamalıdır (MUST NOT).

#### Scenario: Başka bir uygulama ad çözer
- **WHEN** tünel açıkken tarayıcı bir siteyi açar
- **THEN** sitenin adı WARP üzerinden çözülebilir
- **AND** siteye yapılan bağlantı kullanıcının kendi internet sağlayıcısından gider

#### Scenario: Yerel cihaza IP ile bağlanılır
- **WHEN** tünel açıkken kullanıcı yerel ağdaki bir cihaza IP adresiyle bağlanır
- **THEN** bağlantı tünelden etkilenmez

### Requirement: Sistem DNS ayarlarının korunması
Wirecord, ağ bağdaştırıcılarının DNS ayarlarını değiştirmemelidir (MUST NOT). Yalnızca Discord adları için ve yalnızca tünel açıkken bir Windows DNS kuralı ekleyebilir (MAY). Tünel kapanınca, duraklatılınca veya wirecord kaldırılınca bu kural silinmelidir (SHALL).

#### Scenario: Kurulum öncesi ve sonrası karşılaştırılır
- **WHEN** `setup` tamamlanır
- **THEN** tüm ağ bağdaştırıcılarının DNS ayarları kurulumdan önceki hâliyle aynıdır

#### Scenario: Tünel kapatılır
- **WHEN** kullanıcı tüneli kapatır veya wirecord'u kaldırır
- **THEN** Windows, Discord adlarını yeniden ağın kendi DNS'iyle çözer

#### Scenario: Bilgisayar tünel açıkken kapanmıştır
- **WHEN** bilgisayar yeniden açılır ve tünel başlamaz
- **THEN** wirecord servisi önceki oturumdan kalan kuralı siler

### Requirement: Tünelin hep açık olması
"Başlangıçta aç" seçeneği açıkken tünel bilgisayarla birlikte kendiliğinden başlamalıdır (SHALL). Bunun için oturumda çalışan bir wirecord işlemi gerekmemelidir (MUST NOT). Seçenek kapalıyken tünel kendiliğinden başlamamalıdır (MUST NOT).

#### Scenario: Bilgisayar yeniden başlatılır
- **WHEN** `setup` yapılmış ve "Başlangıçta aç" seçeneği açık olan bir bilgisayar yeniden başlatılır ve kullanıcı oturum açar
- **THEN** Discord, kullanıcı hiçbir komut çalıştırmadan tünelden bağlanır

#### Scenario: Başlangıçta açma kapalıdır
- **WHEN** seçenek kapalıyken bilgisayar yeniden başlatılır
- **THEN** kullanıcı oturum açtıktan sonra tünel, kullanıcı wirecord'u açana veya `wirecord up` çalıştırana kadar kapalı kalır

#### Scenario: Duraklatılmış tünel ve kapalı seçenek
- **WHEN** seçenek kapalıdır, tünel WARP'a ulaşılamadığı için duraklatılmıştır ve bilgisayar yeniden başlatılır
- **THEN** kullanıcı oturum açtıktan sonra duraklatma silinir ve otomatik koruma tüneli başlatmaz

#### Scenario: Tünel servisi beklenmedik şekilde durur
- **WHEN** tünel servisi hata nedeniyle kapanır
- **THEN** Windows servisi kendiliğinden yeniden başlatır

### Requirement: Tünelin başlatılması
`wirecord up` tüneli başlatmalı ve bağlantıyı doğrulamadan başarı bildirmemelidir (SHALL).

#### Scenario: Kapalı tünel başlatılır
- **WHEN** tünel kapalıyken `wirecord up` çalışır ve bağlantı doğrulanır
- **THEN** wirecord tünelin çalıştığını bildirir

#### Scenario: Tünel zaten açıktır
- **WHEN** tünel açıkken `wirecord up` çalışır
- **THEN** mevcut bağlantı kesilmez ve komut başarılı biter

#### Scenario: Servis başlar ama bağlantı kurulmaz
- **WHEN** servis çalışır ama WARP bağlantısı doğrulanamaz
- **THEN** komut başarısız çıkış koduyla biter ve `wirecord doctor` komutunu önerir

### Requirement: Tünelin geçici olarak durdurulması
`wirecord down` tüneli durdurmalıdır (SHALL). Çıktı, tünelin sonraki bilgisayar açılışında yeniden başlayıp başlamayacağını "Başlangıçta aç" seçeneğine göre söylemelidir (SHALL).

#### Scenario: Tünel durdurulur
- **WHEN** tünel açıkken `wirecord down` çalışır
- **THEN** Discord trafiği artık WARP üzerinden gitmez
- **AND** seçenek açıksa çıktı tünelin sonraki açılışta yeniden başlayacağını söyler

#### Scenario: Başlangıçta açma kapalıyken durdurulur
- **WHEN** seçenek kapalıyken `wirecord down` çalışır
- **THEN** çıktı tünelin `wirecord up` çalıştırılana veya wirecord açılana kadar kapalı kalacağını söyler

#### Scenario: Tünel zaten kapalıdır
- **WHEN** tünel kapalıyken `wirecord down` çalışır
- **THEN** komut başarılı biter

### Requirement: İnternet erişiminin tünele bağlanmaması
Tünel durduğunda diğer uygulamaların internet erişimi etkilenmemelidir (MUST NOT). İnternet varken WARP'a ulaşılamazsa wirecord tüneli duraklatmalı ve diğer uygulamaların internet erişimi, kullanıcı bir şey yapmadan 3 dakika içinde düzelmelidir (SHALL).

#### Scenario: Tünel durur
- **WHEN** tünel servisi durur
- **THEN** tarayıcı ve diğer uygulamalar internete bağlanmaya devam eder

#### Scenario: WARP'a ulaşılamaz
- **WHEN** tünel açıkken internet vardır ama WARP'a ulaşılamaz
- **THEN** wirecord tüneli duraklatır
- **AND** diğer uygulamalar en geç 3 dakika içinde yeniden ad çözebilir

#### Scenario: İnternet tamamen kesilir
- **WHEN** tünel açıkken internet bağlantısı da yoktur
- **THEN** tünel duraklatılmaz ve internet geri gelince kendiliğinden bağlanır

### Requirement: Duraklatılan tünelin yeniden denenmesi
Wirecord, duraklattığı tüneli ağ yeniden bağlandığında ve en geç 30 dakikada bir kendiliğinden yeniden denemelidir (SHALL). Deneme başarısız olursa tünel yeniden duraklatılmalıdır (SHALL). Kullanıcının `wirecord down` ile kapattığı tünel bu yolla başlatılmamalıdır (MUST NOT).

#### Scenario: WARP'a izin veren ağa geçilir
- **WHEN** tünel duraklatılmışken bilgisayar WARP'a ulaşılabilen bir ağa bağlanır
- **THEN** tünel, kullanıcı hiçbir komut çalıştırmadan yeniden başlar

#### Scenario: WARP'a hâlâ ulaşılamaz
- **WHEN** duraklatılmış tünel yeniden denenir ve WARP 15 saniye içinde yanıt vermez
- **THEN** tünel yeniden duraklatılır

#### Scenario: Tüneli kullanıcı kapatmıştır
- **WHEN** kullanıcı `wirecord down` çalıştırmıştır ve bilgisayar başka bir ağa bağlanır
- **THEN** tünel sonraki bilgisayar açılışına kadar kapalı kalır

### Requirement: Engellenen bağlantıda maskelemeye geçiş
`setup` ve `up` önce sade WireGuard bağlantısını denemelidir (SHALL). Bağlantı doğrulanamazsa trafik maskeleme ayarlarını denemeli ve çalışan ayarı sonraki açılışlar için saklamalıdır (SHALL).

#### Scenario: Sade bağlantı çalışır
- **WHEN** sade WireGuard bağlantısı doğrulanır
- **THEN** maskeleme kullanılmaz

#### Scenario: Ağ WireGuard'ı engeller
- **WHEN** sade bağlantı doğrulanamaz ama maskelenmiş bağlantı doğrulanır
- **THEN** wirecord maskelemeye geçtiğini bildirir
- **AND** bilgisayar yeniden başladığında maskelenmiş ayar kullanılır

#### Scenario: Hiçbir ayar çalışmaz
- **WHEN** denenen ayarların hiçbiri doğrulanamaz
- **THEN** komut başarısız çıkış koduyla biter ve denenen ayarları listeler
