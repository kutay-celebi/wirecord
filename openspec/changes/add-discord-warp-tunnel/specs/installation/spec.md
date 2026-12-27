# Spec Delta

## Purpose

Wirecord'un tek komutla kurulmasını ve geri alınmasını sağlar; bilgisayardaki mevcut WireSock ve Discord kurulumlarına kullanıcının haberi olmadan dokunmaz.

## ADDED Requirements

### Requirement: Tek komutla kurulum
`wirecord setup`, tek bir indirilen dosyadan çalışan bir tünele kadar tüm adımları tamamlamalıdır (SHALL). Bağlantı doğrulanmadan kurulumun başarılı olduğunu bildirmemelidir (MUST NOT).

#### Scenario: Temiz bilgisayarda kurulum
- **WHEN** WireSock'un kurulu olmadığı bir bilgisayarda `setup` çalışır ve kullanıcı istenen onayları verir
- **THEN** komut bittiğinde tünel çalışıyor ve bağlantı doğrulanmıştır

#### Scenario: Kurulum tekrarlanır
- **WHEN** kurulu bir bilgisayarda `setup` tekrar çalışır
- **THEN** eksik veya bozuk adımlar onarılır ve ikinci bir servis oluşmaz

### Requirement: DNS etkisinin bildirilmesi
`setup`, tünel açıkken tüm uygulamaların DNS sorgularının WARP üzerinden geçeceğini ve yerel cihaz adlarının çözülemeyebileceğini tüneli başlatmadan önce göstermelidir (SHALL).

#### Scenario: Kullanıcı ilk kez kurulum yapar
- **WHEN** `setup` ilk kez çalışır
- **THEN** DNS etkisi ve yerel cihazlara IP adresiyle ulaşılabileceği, tünel başlamadan önce ekranda yazar

### Requirement: WireSock'un onayla kurulması
WireSock istemcisi yoksa `setup` onu resmi winget paketinden kurmalıdır (SHALL). Kurmadan önce lisans koşulunu göstermeli ve onay almalıdır (SHALL).

#### Scenario: Kullanıcı kurulumu onaylar
- **WHEN** WireSock istemcisi yoktur ve kullanıcı lisans koşulunu onaylar
- **THEN** WireSock resmi winget paketinden kurulur

#### Scenario: Kullanıcı kurulumu reddeder
- **WHEN** kullanıcı lisans koşulunu onaylamaz
- **THEN** WireSock kurulmaz ve `setup` başarısız çıkış koduyla durur

#### Scenario: winget bulunmaz
- **WHEN** bilgisayarda winget yoktur
- **THEN** wirecord resmi indirme sayfasının adresini verir ve kurulumdan sonra `setup` komutunun tekrar çalıştırılmasını söyler

### Requirement: Yönetici izninin istenmesi
Yönetici izni gerektiren bir komut izinsiz çalıştırılırsa wirecord izni Windows üzerinden istemelidir (SHALL).

#### Scenario: Kullanıcı izin verir
- **WHEN** `setup` normal bir terminalde çalışır ve kullanıcı Windows'un izin penceresini onaylar
- **THEN** işlem devam eder ve sonucu kullanıcının kendi terminalinde görünür

#### Scenario: Kullanıcı izin vermez
- **WHEN** kullanıcı izin penceresini reddeder
- **THEN** sistemde değişiklik yapılmaz ve komut başarısız çıkış koduyla biter

### Requirement: Doğru kullanıcının Discord'unun seçilmesi
Tünellenecek Discord klasörleri, izni veren yöneticinin değil komutu çalıştıran kullanıcının klasörleri olmalıdır (SHALL).

#### Scenario: İzin başka bir hesapla verilir
- **WHEN** standart kullanıcı `setup` çalıştırır ve izin penceresine başka bir yönetici hesabı girilir
- **THEN** tünel standart kullanıcının Discord klasörlerini kapsar

#### Scenario: Hedef kullanıcı belirsizdir
- **WHEN** komut, oturumu açık kullanıcıdan farklı bir hesabın yönetici terminalinde çalışır
- **THEN** wirecord seçtiği kullanıcıyı gösterir ve devam etmeden önce onay ister

#### Scenario: Discord henüz kurulu değildir
- **WHEN** hedef kullanıcıda Discord bulunmaz
- **THEN** `setup` bunu uyarı olarak bildirir ve kuruluma devam eder

### Requirement: Bağlı WireSock uygulamasına onaysız dokunulmaması
WireSock uygulaması bağlıysa ya da bağlı olup olmadığı anlaşılamıyorsa `setup` ve `up`, bağlantıyı kesmeden önce kullanıcıya sormalıdır (SHALL).

#### Scenario: Kullanıcı bağlantının kesilmesini kabul eder
- **WHEN** WireSock uygulaması bağlıdır ve kullanıcı kesilmesini onaylar
- **THEN** wirecord bağlantıyı keser ve kendi tünelini başlatır
- **AND** uygulamanın otomatik bağlanma ayarının kapatılması gerektiğini söyler

#### Scenario: Kullanıcı kabul etmez
- **WHEN** kullanıcı bağlantının kesilmesini onaylamaz
- **THEN** uygulamanın bağlantısı açık kalır ve komut başarısız çıkış koduyla durur

### Requirement: Başkasına ait WireSock servisinin korunması
Bilgisayarda wirecord'un kurmadığı bir WireSock istemci servisi varsa `setup`, onu değiştirmeden önce kullanıcıya sormalıdır (SHALL).

#### Scenario: Başka bir araç aynı servisi kurmuştur
- **WHEN** WireSock istemci servisi wirecord'a ait olmayan bir ayar dosyası kullanıyordur
- **THEN** wirecord bu ayar dosyasının yolunu gösterir ve servisi değiştirmek için onay ister

#### Scenario: Kullanıcı değişikliği reddeder
- **WHEN** kullanıcı servisin değiştirilmesini onaylamaz
- **THEN** servis olduğu gibi kalır ve `setup` başarısız çıkış koduyla durur

### Requirement: Otomatik koruma görevinin kurulması
`setup`, WARP'a ulaşılamadığında tüneli duraklatan zamanlanmış görevi kurmalıdır (SHALL). Görev yönetici izniyle çalıştığı için standart kullanıcılar onu veya çalıştırdığı programı değiştirememelidir (MUST NOT).

#### Scenario: Kurulum tekrarlanır
- **WHEN** görev zaten varken `setup` tekrar çalışır
- **THEN** görev güncellenir ve ikinci bir görev oluşmaz

#### Scenario: Standart kullanıcı görevi değiştirmek ister
- **WHEN** yönetici izni olmayan bir kullanıcı görevi veya çalıştırdığı programı değiştirmeye çalışır
- **THEN** Windows erişimi reddeder

### Requirement: Yarım kalan kurulumun açıklanması
`setup` bir adımda başarısız olursa hangi adımda kaldığını bildirmelidir (SHALL). Tekrar çalıştırıldığında tamamlanan adımları yeniden sormadan kullanmalıdır (SHALL).

#### Scenario: WARP kaydı başarısız olur
- **WHEN** WireSock kurulduktan sonra WARP kaydı başarısız olur ve kullanıcı `setup` komutunu tekrar çalıştırır
- **THEN** wirecord WireSock'u yeniden kurmaz ve WARP kaydından devam eder

### Requirement: Kurulumun geri alınması
`wirecord remove` yalnızca wirecord'un eklediği servisi, zamanlanmış görevi, dosyaları ve hesap bilgilerini silmelidir (SHALL).

#### Scenario: Kaldırma tamamlanır
- **WHEN** kullanıcı `wirecord remove` çalıştırır ve onaylar
- **THEN** tünel durur, wirecord'un servisi, zamanlanmış görevi ve bilgisayardaki dosyaları silinir
- **AND** Discord kurulumu ve WireSock uygulamasının profilleri değişmez

#### Scenario: Servis başka bir araca aittir
- **WHEN** WireSock istemci servisi artık wirecord'un ayar dosyasını kullanmıyordur
- **THEN** `remove` servisi silmez ve bunu bildirir

#### Scenario: Cloudflare'daki kayıt
- **WHEN** kaldırma tamamlanır
- **THEN** çıktı, yerel hesap bilgilerinin silindiğini ama Cloudflare'daki cihaz kaydının silinmediğini söyler

### Requirement: WireSock'un kaldırılması
`remove`, WireSock'u yalnızca onu wirecord kurduysa ve kullanıcı ayrıca onaylarsa kaldırmalıdır (SHALL).

#### Scenario: WireSock önceden kuruluydu
- **WHEN** WireSock istemcisi wirecord'dan önce kurulmuştur
- **THEN** `remove` onu kaldırmaz ve kaldırmayı önermez

#### Scenario: WireSock'u wirecord kurmuştu
- **WHEN** WireSock'u wirecord kurmuştur
- **THEN** `remove` kullanıcıya WireSock'un da kaldırılıp kaldırılmayacağını sorar
