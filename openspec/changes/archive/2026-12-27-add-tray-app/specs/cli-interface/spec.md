# Spec Delta

## MODIFIED Requirements

### Requirement: Komutsuz çalıştırma
`wirecord` bir terminalde komutsuz çalıştırıldığında sistemde değişiklik yapmadan yardım metnini göstermelidir (SHALL). Terminal dışından, örneğin çift tıklamayla açıldığında tepsi uygulamasını açmalıdır (SHALL).

#### Scenario: Komut verilmez
- **WHEN** kullanıcı terminalde yalnızca `wirecord` yazar
- **THEN** komutlar kısa açıklamalarıyla listelenir

#### Scenario: Dosyaya çift tıklanır
- **WHEN** kullanıcı Dosya Gezgini'nde `wirecord.exe` dosyasına çift tıklar
- **THEN** yardım metni yerine tepsi uygulaması, kurulu değilse kurulum açılır

#### Scenario: Çıktı bir betiğe yönlendirilir
- **WHEN** bir betik `wirecord` komutunu komutsuz çalıştırıp çıktısını okur
- **THEN** yardım metnini alır ve pencere açılmaz
