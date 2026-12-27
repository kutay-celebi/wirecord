# Spec Delta

## RENAMED Requirements

- FROM: `### Requirement: Otomatik koruma görevinin kurulması`
- TO: `### Requirement: Wirecord servisinin kurulması`

## ADDED Requirements

### Requirement: Programın kendini tanıtması
`wirecord.exe` dosyasının Windows'taki özellikleri ürün adını, kısa açıklamasını ve sürümünü göstermelidir (SHALL).

#### Scenario: Dosyanın özelliklerine bakılır
- **WHEN** kullanıcı Dosya Gezgini'nde `wirecord.exe` dosyasının ayrıntılarını açar
- **THEN** ürün adı, açıklama ve sürüm görünür

### Requirement: Arka plan bileşenlerinin görünür olması
Wirecord'un arka planda çalışan ve oturumla başlayan parçaları Windows'un kendi listelerinde wirecord adıyla görünmelidir (SHALL).

#### Scenario: Servislere bakılır
- **WHEN** wirecord kuruluyken kullanıcı Windows'un servis listesini açar
- **THEN** wirecord servisi, ne yaptığını anlatan bir açıklamayla görünür

#### Scenario: Başlangıç uygulamalarına bakılır
- **WHEN** wirecord kuruluyken kullanıcı Görev Yöneticisi'nin başlangıç uygulamaları listesini açar
- **THEN** wirecord listede görünür

## MODIFIED Requirements

### Requirement: Wirecord servisinin kurulması
`setup`, WARP'a ulaşılamadığında tüneli duraklatan ve kurulum yapılan kullanıcının izin istemeyen işlemlerini yürüten wirecord servisini kurmalıdır (SHALL). Servis yönetici yetkisiyle çalıştığı için standart kullanıcılar onu veya çalıştırdığı programı değiştirememelidir (MUST NOT).

#### Scenario: Kurulum tekrarlanır
- **WHEN** servis zaten varken `setup` tekrar çalışır
- **THEN** servis güncellenir ve ikinci bir servis oluşmaz

#### Scenario: Standart kullanıcı servisi değiştirmek ister
- **WHEN** yönetici izni olmayan bir kullanıcı servisi veya çalıştırdığı programı değiştirmeye ya da silmeye çalışır
- **THEN** Windows erişimi reddeder

#### Scenario: Servis beklenmedik şekilde durur
- **WHEN** wirecord servisi hata nedeniyle kapanır
- **THEN** açık olan tünel çalışmaya devam eder
- **AND** Windows servisi kendiliğinden yeniden başlatır

### Requirement: Kurulumun geri alınması
`wirecord remove` yalnızca wirecord'un eklediği servisleri, başlangıç kaydını, kısayolu, "Yüklü uygulamalar" kaydını, dosyaları ve hesap bilgilerini silmelidir (SHALL).

#### Scenario: Kaldırma tamamlanır
- **WHEN** kullanıcı `wirecord remove` çalıştırır ve onaylar
- **THEN** tünel durur, wirecord'un servisleri, başlangıç kaydı ve bilgisayardaki dosyaları silinir
- **AND** Discord kurulumu ve WireSock uygulamasının profilleri değişmez

#### Scenario: Tepsi uygulaması açıktır
- **WHEN** ikon görünürken `wirecord remove` tamamlanır
- **THEN** ikon kaybolur; Başlat menüsü kısayolu, "Yüklü uygulamalar" kaydı, başlangıç kaydı ve wirecord servisi silinir

#### Scenario: Servis başka bir araca aittir
- **WHEN** WireSock istemci servisi artık wirecord'un ayar dosyasını kullanmıyordur
- **THEN** `remove` bu servisi silmez ve bunu bildirir

#### Scenario: Cloudflare'daki kayıt
- **WHEN** kaldırma tamamlanır
- **THEN** çıktı, yerel hesap bilgilerinin silindiğini ama Cloudflare'daki cihaz kaydının silinmediğini söyler
