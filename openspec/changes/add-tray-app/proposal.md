# Proposal

## Why

Wirecord bugün yalnızca terminalden kullanılıyor ve tüneli her açıp kapatmak yönetici izni istiyor. Terminal bilmeyen bir kullanıcı, indirdiği dosyaya çift tıklayarak kurulum yapabilmeli ve tüneli sistem tepsisinden kapatıp tekrar açabilmeli.

## What Changes

- `wirecord.exe` tek dosya olarak kalır. Terminalde bugünkü komutlar çalışır, çift tıklanınca tepsi uygulaması açılır.
- Kurulum tamamlanınca wirecord sistem tepsisinde görünür. İkon tünelin durumunu gösterir.
- Menüdeki "Kapat" tüneli durdurur ve ikonu kaldırır. Wirecord yeniden açılınca tünel de açılır.
- Menüdeki "Başlangıçta aç" seçeneği tünelin ve ikonun bilgisayarla birlikte başlayıp başlamayacağını belirler. Varsayılan olarak açıktır.
- Wirecord kurulu değilken çift tıklanırsa kurulum soruları Windows pencerelerinde sorulur. Terminalden çalışan `setup` soruları terminalde sormaya devam eder.
- Yönetici izni kurulumda bir kez istenir. Sonraki açma, kapama ve "Başlangıçta aç" değişiklikleri izin penceresi göstermez. Bu, terminaldeki `up` ve `down` komutları için de geçerlidir.
- Kurulum, Başlat menüsüne bir wirecord kısayolu ekler.
- Wirecord, Windows'un "Yüklü uygulamalar" listesinde görünür ve oradan terminal kullanmadan kaldırılabilir. Terminaldeki `remove` komutu da çalışmaya devam eder.

Kapsam dışı:

- wirecord için ayrı bir kurulum programı
- Bilgisayarda iz bırakmadan çalışma: tünel bir sürücü, servis ve ayar dosyaları gerektirir
- Tepsi menüsünden kaldırma: wirecord "Yüklü uygulamalar" listesinden veya terminalden kaldırılır
- Pencereli sorun giderme: `doctor` terminalde kalır
- "Başlangıçta aç" için bir terminal komutu
- Kendiliğinden güncelleme

## Capabilities

### New Capabilities

- `tray-app`: Sistem tepsisindeki ikon ve menü, çift tıklamayla açılma, pencereli kurulum ve "Başlangıçta aç" seçeneği.

### Modified Capabilities

Bu üç capability henüz `openspec/specs/` altında değil, `add-discord-warp-tunnel` değişikliğinde tanımlı. Bu yüzden o değişiklik önce arşivlenmelidir.

- `discord-tunnel`: Tünelin açılışta başlaması "Başlangıçta aç" seçeneğine bağlanır. `down` çıktısı bu seçeneğe göre değişir.
- `installation`: Kurulumdan sonra açma ve kapama izin istemez. Wirecord "Yüklü uygulamalar" listesinden kaldırılabilir. `remove` yeni eklenen görevleri, kısayolu ve liste kaydını da siler.
- `cli-interface`: Yardım metni yalnızca terminalde komutsuz çalıştırıldığında gösterilir.

## Impact

- **Ön koşul:** `add-discord-warp-tunnel` içindeki komutlar (7. grup) ve otomatik koruma (8. grup) tamamlanmış olmalıdır.
- **Kod:** `cmd/wirecord` komut akışları, `internal/store`, `internal/schedule` ve `internal/wiresock` değişir. Tepsi ve pencereler için yeni paketler eklenir.
- **Bağımlılıklar:** `fyne.io/systray` (Apache 2.0) ve derleme aracı olarak `go-winres` eklenir.
- **Kullanıcının sistemi:** Korumanın görevlerine ek olarak altı zamanlanmış görev, bir Başlat menüsü kısayolu ve bir "Yüklü uygulamalar" kaydı eklenir. Tepsi açıkken oturumda bir wirecord süreci çalışır, ama tünel ona bağlı değildir.
- **Güvenlik:** Kurulum yapan kullanıcının hesabında çalışan başka programlar da tüneli izin istemeden açıp kapatabilir. Ayar dosyasına ve gizli anahtara erişemezler. Kullanıcı bunu 2026-12-27'de kabul etti.
