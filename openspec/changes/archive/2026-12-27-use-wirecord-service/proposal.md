# Proposal

## Why

Windows Defender 2026-12-27'de wirecord'u iki kez zararlı sayıp sildi. Birinci uyarı (`Behavior:Win32/Persistence.A!ml`) kurulan zamanlanmış görevleri ve program kopyalarını gösteriyordu. Kurulum bugün sekiz görev ve iki program kopyası ekliyor. Aynı işi tek ve görünür bir Windows servisi yapabilir.

## What Changes

- Sekiz zamanlanmış görevin yerine tek bir `wirecord` Windows servisi kurulur. Servis otomatik korumayı yürütür ve kullanıcının açma, kapatma ve "Başlangıçta aç" isteklerini izin penceresi olmadan yapar.
- İkinci program kopyası (`wirecord-guard.exe`) kaldırılır.
- Tepsi, oturum açılınca Windows'un başlangıç uygulamaları listesinden başlar. Kullanıcı onu Görev Yöneticisi'nde görür.
- `wirecord.exe` ürün adı, açıklama ve sürüm bilgisi taşır.
- Tünel açıkken Discord adları için bir Windows DNS kuralı eklenir. İki ağa birden bağlı bilgisayarda Discord'un sahte adres almasını önler.
- `doctor`, koruma görevleri yerine wirecord servisini kontrol eder.

Kullanıcının gördüğü komutlar, menü, sorular ve izin davranışı değişmez.

Kapsam dışı:

- Defender'ı kapatmak, istisna eklemek veya tespitten kaçmak için dosyayı gizlemek ya da değiştirmek
- Kod imzalama: sertifika kararı ayrıca verilir
- Defender'ın bir daha uyarmayacağına dair garanti
- Eski kurulumları dönüştürmek: yayımlanmış sürüm yok, geliştirme makinesi temizlendi

## Capabilities

### New Capabilities

Yok.

### Modified Capabilities

Bu capability'ler henüz `openspec/specs/` altında değil. Önce `add-discord-warp-tunnel`, sonra `add-tray-app` arşivlenmelidir.

- `installation`: Zamanlanmış görev yerine korunan bir wirecord servisi kurulur ve kaldırılır. Program dosyası kendini tanıtır.
- `discord-tunnel`: Discord, bilgisayar iki ağa birden bağlıyken de doğru adresi alır. "Windows DNS ayarları değişmez" kuralı yalnızca Discord adları için ve tünel açıkken gevşetilir.
- `diagnostics`: `doctor` eksik görev yerine eksik veya durmuş wirecord servisini bildirir.

## Impact

- **Kod:** `internal/schedule` silinir. Servis ve onunla konuşma için yeni bir paket eklenir. `cmd/wirecord` içinde görevle çalıştırma, koruma, kurulum, kaldırma ve `doctor` değişir. `internal/store` içindeki sonuç dosyaları silinir.
- **Kullanıcının sistemi:** Sürekli çalışan küçük bir SYSTEM süreci eklenir. `add-discord-warp-tunnel` bunu bilinçli olarak istememişti, bu değişiklik o kararı geri alır.
- **Diğer değişiklikler:** `add-tray-app` 6.1 ve `add-discord-warp-tunnel` 9.2 görevleri kurulumu ayrı hesaplarla dener. Aynı işi iki kez denememek için bu değişiklikten sonra yapılmaları önerilir.
- **Belgeler:** Belge sitesinin iki dildeki ayrıntı sayfası değişir.
