# Proposal

## Why

Discord'un DNS ve ağ seviyesinde engellendiği yerlerde uygulama açılmıyor. Bugünkü çözüm, WARP profili üretmeyi, WireSock ayarını ve servis kurulumunu elle yapmayı gerektiriyor. Wirecord bu adımları tek bir komuta indirir ve yalnızca Discord'u tünele alır. Diğer programlar normal internet bağlantısını kullanmaya devam eder, yalnızca DNS sorguları tünelden geçer.

## What Changes

- Windows için tek dosyalık `wirecord.exe` komut satırı aracı eklenir.
- `wirecord setup` gerekirse WireSock'u kurar, kullanıcının kendi WARP hesabını açar, Discord'a özel profili üretir ve tüneli servis olarak başlatır.
- Tünel hep açıktır: bilgisayarla birlikte başlar ve wirecord'un açık kalmasını gerektirmez.
- WARP'a ulaşılamazsa tünel kendiliğinden duraklatılır, böylece diğer programların interneti uzun süre kesilmez. Ağ değişince tünel yeniden denenir.
- `wirecord up` ve `wirecord down` tüneli başlatır ve durdurur.
- `wirecord status` tünelin gerçekten çalışıp çalışmadığını gösterir.
- `wirecord doctor` sorunun nerede olduğunu bulur ve ne yapılacağını söyler.
- `wirecord remove` yalnızca wirecord'un eklediklerini geri alır.
- Çıktılar Türkçe ve İngilizcedir.

Kapsam dışı:

- Tarayıcıda açılan Discord
- Windows'un DNS ayarlarını değiştirmek
- Discord'u kurmak veya onarmak
- Grafik arayüz
- WireSock'un ticari kullanımı

## Capabilities

### New Capabilities

- `warp-account`: Kullanıcının kendi WARP hesabının açılması, yeniden kullanılması ve gizli bilgilerinin korunması.
- `discord-tunnel`: Yalnızca Discord trafiğini taşıyan, hep açık tünelin davranışı; başlatma, durdurma, engellere uyum ve WARP'a ulaşılamadığında otomatik koruma.
- `installation`: Kurulum ve kaldırma; WireSock bağımlılığı, yönetici izni, doğru kullanıcının seçilmesi ve mevcut WireSock kurulumlarıyla çakışma.
- `diagnostics`: `status` ve `doctor` komutlarının neyi, nasıl raporladığı.
- `cli-interface`: Tüm komutlarda ortak olan dil ve çıkış kodu davranışı.

### Modified Capabilities

Yok.

## Impact

- **Kod:** Proje boş, tüm kod yeni yazılacak (Go).
- **Dış bağımlılıklar:** WireSock Secure Connect CLI (winget: `NTKERNEL.WireSockVPNClientCLI`), `github.com/ViRb3/wgcf/v2` (MIT) ve Cloudflare'ın istemci API'si.
- **Kullanıcının sistemi:** Bir ağ sürücüsü, `wiresock-client-service` servisi, bir zamanlanmış görev ve wirecord'a ait iki klasör eklenir. Kurulum yönetici izni ister.
- **DNS:** Tünel açıkken tüm uygulamaların şifrelenmemiş DNS sorguları WARP üzerinden çözülür. Modem veya NAS gibi yerel cihazların adları çözülemeyebilir. WARP'a ulaşılamazsa hiçbir program ad çözemez, otomatik koruma bunu 3 dakika içinde düzeltir.
- **Lisans sınırı:** WireSock'un ücretsiz sürümü yalnızca kişisel, eğitim ve kâr amacı gütmeyen kullanım içindir.
- **Resmi olmayan parça:** WARP kaydı Cloudflare'ın desteklemediği bir yolla yapılır ve Cloudflare tarafındaki bir değişiklikle bozulabilir.
