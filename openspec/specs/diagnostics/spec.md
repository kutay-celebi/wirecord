# diagnostics Specification

## Purpose

Kullanıcının tünelin gerçekten çalışıp çalışmadığını görmesini ve sorun varsa nedenini teknik bilgi gerekmeden bulmasını sağlar.

## Requirements

### Requirement: Durumun gerçek bağlantıya göre gösterilmesi
`wirecord status` şu durumlardan birini göstermelidir (SHALL): kurulu değil, kapalı, duraklatıldı, servis çalışıyor ama bağlantı yok, bağlı. Yalnızca servisin çalışmasına bakarak "bağlı" dememelidir (MUST NOT).

#### Scenario: Tünel çalışıyor
- **WHEN** servis çalışır ve tünel içinden WARP bağlantısı doğrulanır
- **THEN** `status` "bağlı" gösterir ve çıkış kodu 0 olur

#### Scenario: Servis çalışıyor ama bağlantı yok
- **WHEN** servis çalışır ama WARP bağlantısı doğrulanamaz
- **THEN** `status` bağlantının olmadığını gösterir ve çıkış kodu 0'dan farklı olur

#### Scenario: Tünel duraklatılmıştır
- **WHEN** wirecord, WARP'a ulaşılamadığı için tüneli duraklatmıştır
- **THEN** `status` tünelin neden duraklatıldığını ve kendiliğinden yeniden deneneceğini söyler, `wirecord up` komutunu önerir
- **AND** çıkış kodu 0'dan farklı olur

#### Scenario: Wirecord kurulu değil
- **WHEN** `setup` hiç çalıştırılmamıştır
- **THEN** `status` kurulu olmadığını söyler ve `wirecord setup` komutunu önerir

### Requirement: Durum kontrolünün izin istememesi
`status` ve `doctor` yönetici izni olmadan çalışmalı ve sistemde değişiklik yapmamalıdır (SHALL).

#### Scenario: Standart kullanıcı durumu sorgular
- **WHEN** yönetici olmayan bir kullanıcı `status` veya `doctor` çalıştırır
- **THEN** izin penceresi açılmaz ve sonuç gösterilir

### Requirement: Windows dilinden bağımsız durum
Durum bilgisi Windows'un görüntüleme dilinden etkilenmemelidir (MUST NOT).

#### Scenario: Farklı dilde Windows
- **WHEN** aynı durumdaki iki bilgisayardan biri Türkçe, diğeri Almanca Windows kullanır
- **THEN** `status` iki bilgisayarda da aynı durumu ve çıkış kodunu verir

### Requirement: Sorunun adım adım bulunması
`wirecord doctor` şunları ayrı ayrı kontrol etmelidir (SHALL): WireSock kurulumu, tünel servisi, wirecord servisi, ayar dosyası, Discord klasörleri, ağın DNS yanıtı (tünel kapalıyken), WARP bağlantısı ve tünel içinden Discord'a erişim.

#### Scenario: Her şey yolunda
- **WHEN** tüm kontroller başarılıdır
- **THEN** her kontrol başarılı olarak listelenir ve çıkış kodu 0 olur

#### Scenario: Bir kontrol başarısız olur
- **WHEN** en az bir kontrol tünelin çalışmasını engelleyen bir sorun bulur
- **THEN** o kontrolün yanında nedeni ve kullanıcının yapacağı adım yazar
- **AND** çıkış kodu 0'dan farklı olur

#### Scenario: Önceki kontrol başarısız olduğu için devam edilemez
- **WHEN** servis çalışmadığı için bağlantı kontrolleri yapılamaz
- **THEN** bu kontroller başarısız değil "atlandı" olarak gösterilir

### Requirement: Duraklatmanın açıklanması
Tünel duraklatılmışsa `doctor`, nedenin WARP'a ulaşılamaması olduğunu ve kullanıcının yapabileceği adımı göstermelidir (SHALL).

#### Scenario: Tünel duraklatılmışken kontrol yapılır
- **WHEN** tünel duraklatılmışken `doctor` çalışır
- **THEN** tünel servisinin yanında WARP'a ulaşılamadığı için duraklatıldığı yazar ve `wirecord up` önerilir
- **AND** çıkış kodu 0'dan farklı olur

#### Scenario: Wirecord servisi eksiktir veya durmuştur
- **WHEN** wirecord kuruludur ama wirecord servisi yoktur veya çalışmıyordur
- **THEN** `doctor` bunu sorun olarak gösterir ve `wirecord setup` komutunu önerir

### Requirement: WireSock uygulaması çakışmasının bulunması
Tünel servisi, WireSock uygulaması bağlı olduğu için başlayamıyorsa `doctor` bu olasılığı ve çözümünü göstermelidir (SHALL).

#### Scenario: Uygulama servisten önce bağlanmıştır
- **WHEN** WireSock uygulaması kuruludur ve tünel servisi başlayamamıştır
- **THEN** `doctor`, uygulamanın bağlantısının kesilip otomatik bağlanmasının kapatılmasını ve ardından `wirecord up` çalıştırılmasını önerir

### Requirement: DNS engelinin bildirilmesi
Tünel kapalıyken `doctor`, ağın DNS'inin Discord için yanlış adres döndürdüğünü tespit etmeli ve bilgi olarak göstermelidir (SHALL). Tünel açıkken DNS sorguları tünele girdiği için bu kontrol "atlandı" olarak gösterilmelidir (SHALL).

#### Scenario: Tünel kapalı ve DNS engeli var
- **WHEN** tünel kapalıyken ağın DNS'i `discord.com` için yanlış adres döndürür
- **THEN** `doctor` engeli bilgi olarak gösterir ve bunu ayrı bir hata saymaz

#### Scenario: Tünel açık
- **WHEN** tünel açıkken `doctor` çalışır
- **THEN** ağın DNS kontrolü "atlandı" olarak görünür ve çıkış kodunu etkilemez

#### Scenario: DNS engeli tünel içinde de etkili
- **WHEN** tünel içinden yapılan Discord bağlantısı da DNS nedeniyle başarısız olur
- **THEN** `doctor` bunu hata olarak gösterir ve nedenin DNS olduğunu söyler

### Requirement: Yeni sürümün doctor ile gösterilmesi
`doctor`, çalışan wirecord'dan daha yeni bir sürüm yayımlanmışsa bunu ve indirme sayfasının adresini bilgi olarak göstermelidir (SHALL). Bu kontrolün sonucu çıkış kodunu etkilememelidir (MUST NOT).

#### Scenario: Yeni sürüm vardır
- **WHEN** 0.1.0 çalışırken 0.2.0 yayımlanmıştır ve diğer kontroller başarılıdır
- **THEN** `doctor` iki sürümü ve indirme sayfasının adresini gösterir
- **AND** çıkış kodu 0 olur

#### Scenario: Wirecord günceldir
- **WHEN** daha yeni bir sürüm yoktur
- **THEN** `doctor` wirecord'un güncel olduğunu ve sürümünü gösterir

#### Scenario: Yeni sürüm öğrenilemez
- **WHEN** internet yoktur veya GitHub yanıt vermez
- **THEN** `doctor` yeni sürümün öğrenilemediğini bilgi olarak gösterir ve bunu sorun saymaz

#### Scenario: Yerel derleme kullanılır
- **WHEN** çalışan wirecord sürüm numarası olmayan yerel bir derlemedir
- **THEN** kontrol "atlandı" olarak görünür
