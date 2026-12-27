# Spec Delta

## MODIFIED Requirements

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
