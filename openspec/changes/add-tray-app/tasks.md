# Tasks

Ön koşul: `add-discord-warp-tunnel` içindeki 7. grup tamamlanmış olmalı. Başlamadan önce design.md içindeki kod adlarını o günkü kodla karşılaştır.

## 1. Denemeler

Bu grup geliştirme makinesinde yönetici izni ister, 1.2 ise WireSock uygulamasının bağlantısını keser. Başlamadan önce kullanıcıdan onay al. Sonuçları design.md içindeki "Deneme sonuçları" bölümüne yaz ve deneme görevlerini sil.

- [ ] 1.1 Hedef kullanıcıya yalnızca okuma ve başlatma hakkı veren, SYSTEM olarak çalışan zararsız bir görevi `schtasks` ve XML ile dene. Doğrulama: standart kullanıcı görevi izin penceresi olmadan başlatıyor, değiştiremiyor ve silemiyor, başka bir standart kullanıcı başlatamıyor, görev pilde çalışıyor. Başarısızsa COM arayüzünü dene, o da olmazsa dur ve izin kararını kullanıcıya getir
- [ ] 1.2 `wiresock-connect-cli disconnect` komutunu yönetici izni olmadan dene. Doğrulama: uygulama bağlantıyı bırakıyor ve ardından servis başlıyor. Çalışmıyorsa 3. kararı güncelle
- [ ] 1.3 `detached` manifestli bir deneme exe'sini çift tıklama, terminal, WSL, pipe ve zamanlanmış görevle aç, yetkili süreçten bir `TaskDialogIndirect` penceresi göster. Doğrulama: her açılış için konsol durumu ve algılama sonucu yazıldı, terminal çıkış kodunu alıyor, yetkili süreçteki pencere öne geliyor

## 2. Bir kez alınan izin

- [ ] 2.1 `internal/schedule` paketine görev XML'ini, görevleri kaydetme, başlatma ve silmeyi ekle. Doğrulama: karşılaştırma testi sabit komutu, erişim kuralını, pil ve süre ayarlarını kapsıyor, Windows testinde önceden var olan aynı adlı görev değiştiriliyor
- [ ] 2.2 `result.json` yazma ve bekleme akışını, bilgisayar genelindeki işlem kilidini ekle. Doğrulama: testler eski sonucu yok saymayı, ilerleme mesajını, hatayı, zaman aşımını ve iki dilde metni kapsıyor, Windows testinde dosya okunurken yazma başarılı oluyor
- [ ] 2.3 `releaseApp` sorusunu `up` komutunun izinsiz kısmına taşı. Doğrulama: testler onay, ret, bilinmeyen durum ve tünel zaten bağlıyken sorulmamasını kapsıyor
- [ ] 2.4 `asAdministrator` akışına görev yolunu ekle. Doğrulama: testler yetkili süreci, görevi, görev yokken `runas` yedeğini ve `setup` ile `remove` için her zaman `runas` kullanılmasını kapsıyor
- [ ] 2.5 Görevleri `setup` içinde oluştur, `remove` içinde sil ve README'deki izin açıklamasını güncelle. Doğrulama: Windows'ta kurulumdan sonra `down` ve `up` izin penceresi göstermeden çalışıyor, `remove` sonrası `wirecord-` ile başlayan görev kalmıyor

## 3. Başlangıçta açma

- [ ] 3.1 `manual_start` alanını ekle ve servis başlangıç türünü ona bağla. Doğrulama: testler alan yokken otomatik başlamayı ve tekrarlanan `setup` sonrası tercihin korunmasını kapsıyor
- [ ] 3.2 `autostart-on` ve `autostart-off` gizli komutlarını ve `wirecord-tray` görevini ekle. Doğrulama: testler her iki yönü ve yarıda kalan değişikliğin geri alınmasını kapsıyor, Windows'ta tetikleyici kapalıyken görev elle başlatılabiliyor
- [ ] 3.3 `down` çıktısını tercihe göre değiştir ve README'yi güncelle. Doğrulama: iki mesajın testi iki dilde geçiyor

## 4. Tepsi uygulaması

- [ ] 4.1 Manifest ve ikonu `go-winres` ile ekle, üretme adımını `mise.toml` içine koy. Doğrulama: README'deki derleme komutu değişmeden çalışıyor, exe kendi ikonunu gösteriyor
- [ ] 4.2 Terminal ve çift tıklama ayrımını ekle, açılan tüm konsol programlarını gizli pencereyle başlat. Doğrulama: karar tablosunun testi geçiyor, Windows'ta terminal yardım gösteriyor, çift tıklama tepsi yolunu seçiyor, işlemler sırasında pencere yanıp sönmüyor
- [ ] 4.3 Bağlı, bağlantı yok, kapalı ve işlem sürüyor durumları için ikonları hazırla. Doğrulama: dördü açık ve koyu görev çubuğunda 16 pikselde renk dışında da ayırt ediliyor
- [ ] 4.4 Durum takibini, menüyü ve "Yeniden bağlan" akışını ekle. Doğrulama: testler durum geçişlerini, menü öğelerinin görünürlüğünü, terminalden kapatılan tüneli ve WireSock uygulaması sorusunu kapsıyor
- [ ] 4.5 "Kapat" ve "Başlangıçta aç" seçeneklerini ekle. Doğrulama: testler durdurulamayan tünelde ikonun kalmasını, değiştirilemeyen tercihte işaretin geri dönmesini ve oturum kapanırken `down` çağrılmamasını kapsıyor
- [ ] 4.6 Tek ikon kilidini, yeniden açma ve kapanma olaylarını ekle. Doğrulama: Windows testinde ikinci süreç yeni ikon oluşturmadan çıkıyor, süreç zorla kapatılınca tünel çalışıyor ve yeniden açılan ikon doğru durumu gösteriyor
- [ ] 4.7 `setup` ve `remove` akışlarına tepsiyi kapatmayı, kısayolu ve kurulumdan sonra tepsiyi başlatmayı ekle, README'ye tepsi bölümünü yaz. Doğrulama: tepsi açıkken `setup` kurulu kopyayı değiştirebiliyor, yönetici terminalinden başlatılan tepsi izinsiz çalışıyor, `remove` sonrası ikon ve kısayol kalmıyor

## 5. Pencereli kurulum

- [ ] 5.1 Soru ve mesaj gösterimini arayüzün arkasına al, terminal davranışını koru. Doğrulama: mevcut komut testleri aynı çıktıyla geçiyor
- [ ] 5.2 `internal/dialog` paketine soru, hata ve ilerleme pencerelerini ekle. Doğrulama: Windows'ta Türkçe karakterler ve bağlantılar çalışıyor, pencereler klavyeyle kullanılabiliyor
- [ ] 5.3 Çift tıklamayla kurulumu ekle ve README'deki kurulum adımlarını güncelle. Doğrulama: testler her sorunun reddini ve adım hatasını kapsıyor, Windows'ta kurulum terminal açılmadan bitiyor ve ikon görünüyor
- [ ] 5.4 Farklı dosya açıldığında güncelleme sorusunu ekle. Doğrulama: testler aynı dosyayı, onayı ve reddi kapsıyor, güncelleme sonrası WARP hesabı ve "Başlangıçta aç" tercihi duruyor
- [ ] 5.5 "Yüklü uygulamalar" kaydını ve pencereli kaldırmayı ekle, kurulumun son penceresine ve README'ye kaldırma yolunu yaz. Doğrulama: testler onayı, soru ve izin reddini, WireSock sorusunu ve yarıda kalan kaldırmada kaydın durmasını kapsıyor, Windows'ta listeden başlatılan kaldırma tepsi açık ve kapalıyken terminal açılmadan bitiyor, ardından listede wirecord kalmıyor

## 6. Bütünleşik doğrulama

- [ ] 6.1 Temiz Windows sanal makinesinde çift tıklamadan kaldırmaya tüm akışı dene, kaldırmayı bir kez "Yüklü uygulamalar" listesinden, bir kez terminalden yap. Doğrulama: iki yol da aynı şeyleri siliyor, kurulumda izin bir kez isteniyor, "Kapat", yeniden açma ve yeniden başlatma spec'lerdeki sonuçları "Başlangıçta aç" açık ve kapalıyken veriyor
- [ ] 6.2 Standart kullanıcı ve ayrı yönetici hesabıyla dene. Doğrulama: tepsi standart kullanıcının oturumunda çalışıyor, açma ve kapama izin istemiyor, üçüncü bir kullanıcı izin penceresi görüyor
- [ ] 6.3 DNS engeli olan gerçek ağda tüneli tepsiden art arda kapatıp aç. Doğrulama: Discord her açılıştan sonra bağlanıyor ve tünel kapalıyken alınan yanlış DNS yanıtı bunu engellemiyor
