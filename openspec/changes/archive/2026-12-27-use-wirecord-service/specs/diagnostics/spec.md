# Spec Delta

## MODIFIED Requirements

### Requirement: Duraklatmanın açıklanması
Tünel duraklatılmışsa `doctor`, nedenin WARP'a ulaşılamaması olduğunu ve kullanıcının yapabileceği adımı göstermelidir (SHALL).

#### Scenario: Tünel duraklatılmışken kontrol yapılır
- **WHEN** tünel duraklatılmışken `doctor` çalışır
- **THEN** tünel servisinin yanında WARP'a ulaşılamadığı için duraklatıldığı yazar ve `wirecord up` önerilir
- **AND** çıkış kodu 0'dan farklı olur

#### Scenario: Wirecord servisi eksiktir veya durmuştur
- **WHEN** wirecord kuruludur ama wirecord servisi yoktur veya çalışmıyordur
- **THEN** `doctor` bunu sorun olarak gösterir ve `wirecord setup` komutunu önerir
