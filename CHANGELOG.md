# Değişiklikler

wirecord'un her sürümünde kullanıcıyı etkileyen değişiklikler. Sürüm numaraları [Semantic Versioning](https://semver.org/lang/tr/) kurallarına uyar.

## [Unreleased]

- Yalnızca Discord'u Cloudflare WARP üzerinden bağlayan tünel. Tarayıcı, oyun ve diğer programlar normal bağlantını kullanmaya devam eder, yalnızca DNS sorguları tünelden geçer.
- `wirecord.exe` dosyasına çift tıklayarak kurulum ve saatin yanında tünelin durumunu gösteren ikon.
- İkona tıklayınca açılan, tünelin durumunu bir kablo ve fişle gösteren menü. Fişe veya diske tek tıkla ya da fişi çekip takarak bağlantı kesilir ve yeniden kurulur, ikon yerinde kalır.
- Kurulumdan sonra yönetici izni istemeden açma ve kapatma, bilgisayarla birlikte başlama seçeneği.
- Kurulumun bütün adımlarını tek pencerede gösteren kurulum ekranı: hangi adımın sürdüğü, ne indirildiği, ne kurulduğu ve sorular aynı yerde görünür.
- Bilgisayar aynı anda iki ağa bağlıyken de Discord'un doğru adresi bulması.
- WARP'a ulaşılamayan ağlarda tüneli duraklatıp sonra yeniden deneyen otomatik koruma.
- Windows'un yüklü uygulamalar listesinden kaldırma.
- Terminal komutları: `setup`, `up`, `down`, `status`, `doctor`, `remove` ve `version`.
