# Spec Delta

## Purpose

Tüm wirecord komutlarının aynı dil, çıkış kodu ve yardım davranışını paylaşmasını sağlar; hem kullanıcılar hem de betikler sonuca güvenebilir.

## ADDED Requirements

### Requirement: Türkçe ve İngilizce çıktı
Wirecord, Windows'un görüntüleme dili Türkçe ise Türkçe, değilse İngilizce çıktı vermelidir (SHALL).

#### Scenario: Türkçe Windows
- **WHEN** Windows'un görüntüleme dili Türkçedir
- **THEN** mesajlar, sorular ve yardım metni Türkçedir
- **AND** Türkçe karakterler terminalde doğru görünür

#### Scenario: Desteklenmeyen dil
- **WHEN** Windows'un görüntüleme dili Türkçe veya İngilizce değildir
- **THEN** çıktı İngilizcedir

### Requirement: Çıkış kodları
Başarılı komutlar 0, başarısız komutlar 0'dan farklı bir çıkış kodu döndürmelidir (SHALL). Aynı sonucun çıkış kodu dile göre değişmemelidir (MUST NOT).

#### Scenario: Komut başarılı olur
- **WHEN** istenen işlem tamamlanır
- **THEN** çıkış kodu 0 olur

#### Scenario: Bilinmeyen komut
- **WHEN** kullanıcı var olmayan bir komut yazar
- **THEN** wirecord kullanılabilir komutları listeler ve 0'dan farklı bir kod döndürür

### Requirement: Anlaşılır hata mesajları
Hata mesajı ne olduğunu ve kullanıcının ne yapabileceğini söylemelidir (SHALL).

#### Scenario: Kurulumdan önce tünel başlatılır
- **WHEN** `setup` yapılmadan `wirecord up` çalışır
- **THEN** mesaj kurulumun eksik olduğunu söyler ve `wirecord setup` komutunu önerir

### Requirement: Komutsuz çalıştırma
`wirecord` komutsuz çalıştırıldığında sistemde değişiklik yapmadan yardım metnini göstermelidir (SHALL).

#### Scenario: Komut verilmez
- **WHEN** kullanıcı yalnızca `wirecord` yazar
- **THEN** komutlar kısa açıklamalarıyla listelenir
