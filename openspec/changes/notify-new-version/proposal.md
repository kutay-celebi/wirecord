# Proposal

## Why

Kullanıcılar yeni bir wirecord sürümü çıktığını bugün öğrenemiyor. wirecord kurulup unutulan bir uygulama olduğu için düzeltmeler onlara ulaşmaz. Bu özellik ilk yayımlanan sürümde bulunmalı, yoksa o sürümü kuranlar sonrakilerden haberdar olmaz.

## What Changes

- Tepsi uygulaması günde bir kez GitHub'da yeni bir sürüm yayımlanıp yayımlanmadığına bakar.
- Yeni sürüm varsa menüde bir satır görünür ve her sürüm için bir kez Windows bildirimi çıkar. Bildirim, kullanıcı kapatana kadar ekranda kalır. İkisi de indirme sayfasını açar.
- Menü, kullanılan sürümü her zaman gösterir.
- `doctor` yeni sürümü bilgi olarak gösterir.
- Kurulu olandan farklı bir `wirecord.exe` açılınca çıkan soru, iki sürümü de yazar ve dosya daha eskiyse bunu söyler.
- Belgeler GitHub'a giden isteği ve güncelleme adımlarını anlatır.

Kapsam dışı:

- wirecord'un yeni sürümü kendisinin indirmesi veya kurması. Defender daha önce imzasız derlemeleri işaretlediği için bu, kod imzalama kararından sonra ayrıca ele alınır.
- Kod imzalama ve winget paketi
- Ön sürümlerin duyurulması
- Kontrolü kapatan bir ayar. Bildirimler Windows ayarlarından kapatılabilir.

## Capabilities

### New Capabilities

- `update-notice`: Yayımlanan yeni sürümün bulunması ve kullanıcıya menüde ve bildirimle haber verilmesi.

### Modified Capabilities

- `tray-app`: Farklı bir wirecord dosyası açıldığında sorulan soru sürümleri gösterir ve eski sürüme dönüşü belirtir. Menü kullanılan sürümü gösterir.
- `diagnostics`: `doctor` yeni sürüm olup olmadığını gösterir.

## Impact

- **Ön koşul:** Depo 2026-12-28'de private. Sürüm sayfası girişsiz açılmadığı sürece kontrol hiçbir şey bulamaz ve kullanıcılar dosyayı indiremez. İlk sürümle birlikte depo herkese açılmalıdır.
- **Kod:** Sürüm kontrolü için yeni bir paket eklenir. `internal/tray`, `internal/desktop`, `internal/i18n` ve `cmd/wirecord` içindeki tepsi, `doctor`, `remove` ve güncelleme sorusu değişir.
- **Bağımlılıklar:** `golang.org/x/mod` eklenir. `fyne.io/systray` kaldırılır (design.md, 3. karar).
- **Ağ:** Kullanıcının bilgisayarından `github.com` adresine günde bir istek gider.
- **Sürüm yayımlama:** Yeni bir adım yoktur. Taslağı yayımlamak kullanıcılara duyurmak anlamına gelir.
- **Belgeler:** Belge sitesinin iki dildeki kurulum ve ayrıntılar sayfaları, `CONTRIBUTING.md` ve `CHANGELOG.md`.
