# Değişiklikler

Her sürümde wirecord kullanırken fark edeceğin değişiklikler. Sürüm numaraları [Semantic Versioning](https://semver.org/lang/tr/) kurallarına uyar.

## [Unreleased]

## [0.1.0] - 2026-12-28

- Yalnızca Discord'u Cloudflare WARP üzerinden bağlayan tünel. Tarayıcı, oyun ve diğer programlar normal bağlantını kullanmaya devam eder, yalnızca DNS sorguları tünelden geçer.
- `wirecord.exe` dosyasına çift tıklayarak kurulum ve saatin yanında tünelin durumunu gösteren ikon.
- İkona tıklayınca açılan, tünelin durumunu bir kablo ve fişle gösteren menü. Fişe veya diske tıklayarak ya da fişi çekip takarak bağlantıyı kesip yeniden kurabilirsin, ikon yerinde kalır.
- Kurulumdan sonra yönetici izni istemeden açma ve kapatma, bilgisayarla birlikte başlama seçeneği.
- Bütün kurulumun tek pencerede geçmesi. Hangi adımda olduğunu, neyin indirilip kurulduğunu ve soruları aynı yerde görürsün.
- Bilgisayar aynı anda iki ağa bağlıyken de Discord'un doğru adresi bulması.
- WARP'a ulaşılamayan ağlarda tüneli duraklatıp sonra yeniden deneyen otomatik koruma.
- Yeni bir sürüm çıktığında bir kez gösterilen, sen kapatana kadar ekranda kalan bildirim ve menüye eklenen indirme seçeneği.
- Windows'un yüklü uygulamalar listesinden kaldırma.
- Terminal komutları: `setup`, `up`, `down`, `status`, `doctor`, `remove` ve `version`.
