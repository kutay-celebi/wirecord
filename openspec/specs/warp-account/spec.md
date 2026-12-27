# warp-account Specification

## Purpose

Her kullanıcının kendi Cloudflare WARP hesabıyla bağlanmasını sağlar: hesabın onayla açılması, tekrar kullanılması ve gizli bilgilerinin korunması.

## Requirements

### Requirement: Kayıttan önce şartların onaylanması
Wirecord, WARP hesabı açmadan önce Cloudflare'ın hizmet şartlarının bağlantısını göstermeli ve kullanıcının açık onayını almalıdır (SHALL). Onay yoksa kayıt isteği gönderilmemelidir (MUST NOT).

#### Scenario: Kullanıcı şartları onaylar
- **WHEN** kayıtlı hesap yokken `setup` çalışır ve kullanıcı şartları onaylar
- **THEN** wirecord bu kullanıcı için yeni bir WARP hesabı açar

#### Scenario: Kullanıcı şartları reddeder
- **WHEN** kullanıcı şartları onaylamaz
- **THEN** Cloudflare'a kayıt isteği gönderilmez
- **AND** kurulum başarısız çıkış koduyla durur

### Requirement: Hesabın kullanıcıya özel olması
Wirecord her kurulum için ayrı bir hesap ve anahtar üretmelidir (SHALL). Dağıtılan dosya hazır bir hesap veya anahtar içermemelidir (MUST NOT).

#### Scenario: İki ayrı bilgisayarda kurulum
- **WHEN** aynı `wirecord.exe` iki farklı bilgisayarda kurulur
- **THEN** her bilgisayar kendi hesabını ve private key'ini kullanır

### Requirement: Mevcut hesabın yeniden kullanılması
Wirecord'un daha önce açtığı geçerli bir hesap varsa `setup` yeni hesap açmadan onu kullanmalıdır (SHALL).

#### Scenario: Kurulum yeniden çalıştırılır
- **WHEN** geçerli bir hesap kayıtlıyken `setup` tekrar çalışır
- **THEN** yeni kayıt isteği gönderilmez
- **AND** profil mevcut hesapla üretilir

### Requirement: Kayıt hatasının açıklanması
Kayıt başarısız olursa wirecord nedenini ve sonraki adımı bildirmelidir (SHALL). Kaydı kendiliğinden art arda denememelidir (MUST NOT).

#### Scenario: Cloudflare kaydı reddeder
- **WHEN** Cloudflare kayıt isteğine hata döndürür
- **THEN** wirecord isteğin reddedildiğini ve daha sonra yeniden denenmesi gerektiğini söyler
- **AND** eksik bir hesap dosyası bırakmaz

#### Scenario: Kayıt sunucusuna ulaşılamaz
- **WHEN** kayıt sunucusuna bağlantı kurulamaz
- **THEN** wirecord bunun bir ağ sorunu olduğunu, reddedilmiş kayıttan ayrı bir mesajla bildirir

### Requirement: Gizli bilgilerin korunması
Private key veya erişim anahtarı içeren dosyaları yalnızca SYSTEM ve yöneticiler okuyup değiştirebilmelidir (SHALL). Bu bilgiler ekrana ya da günlüklere yazılmamalıdır (MUST NOT).

#### Scenario: Standart kullanıcı dosyayı açmak ister
- **WHEN** yönetici izni olmayan bir işlem gizli bilgi içeren dosyayı okumaya çalışır
- **THEN** Windows erişimi reddeder

#### Scenario: Komut çıktısı paylaşılır
- **WHEN** kullanıcı herhangi bir wirecord komutunun çıktısını kopyalar
- **THEN** çıktıda private key veya erişim anahtarı bulunmaz
