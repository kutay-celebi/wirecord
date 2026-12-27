# Spec Delta

## ADDED Requirements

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
