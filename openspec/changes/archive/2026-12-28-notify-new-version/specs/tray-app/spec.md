# Spec Delta

## ADDED Requirements

### Requirement: Kullanılan sürümün menüde gösterilmesi
Menü, çalışan wirecord'un sürümünü her zaman göstermelidir (SHALL).

#### Scenario: Kullanıcı menüyü açar
- **WHEN** 0.1.0 çalışırken kullanıcı ikona tıklar
- **THEN** menüde wirecord adının yanında 0.1.0 yazar

#### Scenario: Ekran okuyucu kullanılır
- **WHEN** ekran okuyucu veya yüksek karşıtlık açıkken menü açılır
- **THEN** sürüm Windows'un kendi menüsünde de yazar

#### Scenario: Yerel derleme kullanılır
- **WHEN** çalışan wirecord sürüm numarası olmayan yerel bir derlemedir
- **THEN** menüde sürüm yerine `dev` yazar

## MODIFIED Requirements

### Requirement: Farklı bir wirecord dosyasının açılması
Çift tıklanan dosya kurulu wirecord'dan farklıysa wirecord, kurulu olanı değiştirmeden önce sormalıdır (SHALL). İki dosyanın sürümü biliniyor ve farklıysa soru ikisini de yazmalıdır (SHALL).

#### Scenario: Kullanıcı güncellemeyi kabul eder
- **WHEN** kullanıcı yeni indirdiği dosyaya çift tıklar ve güncellemeyi onaylar
- **THEN** kurulum bu dosyayla tekrarlanır, WARP hesabı ve "Başlangıçta aç" tercihi korunur

#### Scenario: Kullanıcı güncellemeyi istemez
- **WHEN** kullanıcı güncellemeyi reddeder
- **THEN** kurulu wirecord açılır ve hiçbir şey değişmez

#### Scenario: Açılan dosya daha yenidir
- **WHEN** 0.1.0 kuruluyken kullanıcı 0.2.0 dosyasına çift tıklar
- **THEN** soru, 0.1.0 sürümünün 0.2.0 ile güncelleneceğini yazar

#### Scenario: Açılan dosya daha eskidir
- **WHEN** 0.2.0 kuruluyken kullanıcı 0.1.0 dosyasına çift tıklar
- **THEN** soru, dosyanın daha eski olduğunu ve 0.2.0 yerine 0.1.0 kurulacağını yazar

#### Scenario: Sürümler karşılaştırılamaz
- **WHEN** dosyalardan biri yerel bir derlemedir, kurulu sürüm okunamaz veya sürümler aynıdır
- **THEN** soru yalnızca dosyanın kurulu wirecord'dan farklı olduğunu söyler
