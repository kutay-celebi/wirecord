# Spec Delta

## MODIFIED Requirements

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
