# installation Specification

## Purpose

Wirecord'un tek komutla kurulmasını ve geri alınmasını sağlar; bilgisayardaki mevcut WireSock ve Discord kurulumlarına kullanıcının haberi olmadan dokunmaz.

## Requirements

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

### Requirement: Yarım kalan kurulumun açıklanması
`setup` bir adımda başarısız olursa hangi adımda kaldığını bildirmelidir (SHALL). Tekrar çalıştırıldığında tamamlanan adımları yeniden sormadan kullanmalıdır (SHALL).

#### Scenario: WARP kaydı başarısız olur
- **WHEN** WireSock kurulduktan sonra WARP kaydı başarısız olur ve kullanıcı `setup` komutunu tekrar çalıştırır
- **THEN** wirecord WireSock'u yeniden kurmaz ve WARP kaydından devam eder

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

### Requirement: WireSock'un kaldırılması
`remove`, WireSock'u yalnızca onu wirecord kurduysa ve kullanıcı ayrıca onaylarsa kaldırmalıdır (SHALL).

#### Scenario: WireSock önceden kuruluydu
- **WHEN** WireSock istemcisi wirecord'dan önce kurulmuştur
- **THEN** `remove` onu kaldırmaz ve kaldırmayı önermez

#### Scenario: WireSock'u wirecord kurmuştu
- **WHEN** WireSock'u wirecord kurmuştur
- **THEN** `remove` kullanıcıya WireSock'un da kaldırılıp kaldırılmayacağını sorar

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
