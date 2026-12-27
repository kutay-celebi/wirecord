# Tasks

Ön koşul: `add-discord-warp-tunnel` içindeki 7. ve 8. grubun kodu yazılmış ve commit edilmiş olmalı.

## 1. Denemeler

Bu grup geliştirme makinesinde yönetici izni ister, 1.1 geçici bir standart hesap açar, 1.2 ise WireSock uygulamasının bağlantısını keser. Başlamadan önce kullanıcıdan onay al. Sonuçları design.md içindeki "Deneme sonuçları" bölümüne yaz, deneme görevlerini ve hesabını sil.

- [x] 1.1 Hedef kullanıcıya yalnızca okuma ve başlatma hakkı veren, SYSTEM olarak çalışan zararsız bir görevi `schtasks` ve XML ile dene. Doğrulama: standart kullanıcı görevi izin penceresi olmadan başlatıyor, değiştiremiyor ve silemiyor, başka bir standart kullanıcı başlatamıyor, görev pilde çalışıyor. Başarısızsa COM arayüzünü dene, o da olmazsa dur ve izin kararını kullanıcıya getir
- [x] 1.2 `wiresock-connect-cli disconnect` komutunu yönetici izni olmadan dene. Doğrulama: uygulama bağlantıyı bırakıyor ve eski profil yeniden bağlanıyor. Çalışmıyorsa 3. kararı güncelle
- [x] 1.3 `detached` manifestli bir deneme exe'sini çift tıklama, terminal, WSL, pipe ve zamanlanmış görevle aç, yetkili süreçten bir `TaskDialogIndirect` penceresi göster. Doğrulama: her açılış için konsol durumu ve algılama sonucu yazıldı, terminal çıkış kodunu alıyor, yetkili süreçteki pencere öne geliyor

## 2. Bir kez alınan izin

- [x] 2.1 `internal/schedule` paketine hedef kullanıcının başlatabildiği görevleri ve görev başlatmayı ekle. Doğrulama: karşılaştırma testi sabit komutu, erişim kuralını, pil ve süre ayarlarını kapsıyor, koruma görevlerinin tanımı değişmiyor, Windows testinde önceden var olan aynı adlı görev değiştiriliyor
- [x] 2.2 Sonuç dosyasını yazma ve bekleme akışını ekle. Doğrulama: testler eski sonucu yok saymayı, ilerleme mesajını, hatayı, dolu kilidi, zaman aşımını ve iki dilde metni kapsıyor, Windows testinde dosya okunurken yazma başarılı oluyor
- [x] 2.3 `releaseApp` sorusunu `up` komutunun izinsiz kısmına taşı. Doğrulama: testler onay, ret, bilinmeyen durum ve tünel zaten bağlıyken sorulmamasını kapsıyor
- [x] 2.4 `asAdministrator` akışına görev yolunu ekle. Doğrulama: testler yetkili süreci, görevi, görev yokken `runas` yedeğini ve `setup` ile `remove` için her zaman `runas` kullanılmasını kapsıyor
- [x] 2.5 Görevleri `setup` içinde oluştur, `remove` içinde sil ve README'deki izin açıklamasını güncelle. Doğrulama: Windows'ta kurulumdan sonra `down` ve `up` izin penceresi göstermeden çalışıyor, `remove` sonrası `wirecord-` ile başlayan görev kalmıyor

## 3. Başlangıçta açma

- [x] 3.1 `manual_start` alanını ekle ve servis başlangıç türünü ona bağla. Doğrulama: testler alan yokken otomatik başlamayı ve tekrarlanan `setup` sonrası tercihin korunmasını kapsıyor
- [x] 3.2 `autostart-on`, `autostart-off` ve `tray-logon` gizli komutlarını ekle. Doğrulama: testler her iki yönü, yarıda kalan değişikliğin geri alınmasını, seçenek kapalıyken oturum açılınca çalışan ve duraklatılmış tünelin kapatılmasını kapsıyor
- [x] 3.3 `down` çıktısını tercihe göre değiştir ve README'yi güncelle. Doğrulama: iki mesajın testi iki dilde geçiyor

## 4. Tepsi uygulaması

- [x] 4.1 Manifest ve ikonu `go-winres` ile ekle, üretme adımını `mise.toml` içine koy. Doğrulama: README'deki derleme komutu değişmeden çalışıyor, exe kendi ikonunu gösteriyor
- [x] 4.2 Terminal ve çift tıklama ayrımını ekle, açılan tüm konsol programlarını gizli pencereyle başlat. Doğrulama: karar tablosunun testi geçiyor, Windows'ta terminal yardım gösteriyor, çift tıklama tepsi yolunu seçiyor, işlemler sırasında pencere yanıp sönmüyor
- [x] 4.3 Bağlı, bağlantı yok, duraklatıldı, kapalı ve işlem sürüyor durumları için ikonları hazırla. Doğrulama: beşi açık ve koyu görev çubuğunda 16 pikselde renk dışında da ayırt ediliyor
- [x] 4.4 Durum takibini, menüyü ve "Yeniden bağlan" akışını ekle. Doğrulama: testler durum geçişlerini, menü öğelerinin görünürlüğünü, duraklatılan tüneli, terminalden kapatılan tüneli ve WireSock uygulaması sorusunu kapsıyor
- [x] 4.5 "Kapat" ve "Başlangıçta aç" seçeneklerini ekle. Doğrulama: testler durdurulamayan tünelde ikonun kalmasını, değiştirilemeyen tercihte işaretin geri dönmesini ve oturum kapanırken `down` çağrılmamasını kapsıyor
- [x] 4.6 Tek ikon kilidini, yeniden açma ve kapanma olaylarını ekle. Doğrulama: Windows testinde ikinci süreç yeni ikon oluşturmadan çıkıyor, süreç zorla kapatılınca tünel çalışıyor ve yeniden açılan ikon doğru durumu gösteriyor
- [x] 4.7 `setup` ve `remove` akışlarına tepsiyi kapatmayı, kısayolu ve kurulumdan sonra tepsiyi başlatmayı ekle, `wirecord-tray` ve `wirecord-tray-logon` görevlerini kur, README'ye tepsi bölümünü yaz. Doğrulama: tepsi açıkken `setup` kurulu kopyayı değiştirebiliyor, yönetici terminalinden başlatılan tepsi izinsiz çalışıyor, `remove` sonrası ikon ve kısayol kalmıyor

## 5. Pencereli kurulum

- [x] 5.1 Soru ve mesaj gösterimini arayüzün arkasına al, terminal davranışını koru. Doğrulama: mevcut komut testleri aynı çıktıyla geçiyor
- [x] 5.2 `internal/dialog` paketine soru, hata ve ilerleme pencerelerini ekle. Doğrulama: Windows'ta Türkçe karakterler ve bağlantılar çalışıyor, pencereler klavyeyle kullanılabiliyor
- [x] 5.3 Çift tıklamayla kurulumu ekle ve README'deki kurulum adımlarını güncelle. Doğrulama: testler her sorunun reddini ve adım hatasını kapsıyor, Windows'ta kurulum terminal açılmadan bitiyor ve ikon görünüyor
- [x] 5.4 Farklı dosya açıldığında güncelleme sorusunu ekle. Doğrulama: testler aynı dosyayı, onayı ve reddi kapsıyor, güncelleme sonrası WARP hesabı ve "Başlangıçta aç" tercihi duruyor
- [x] 5.5 "Yüklü uygulamalar" kaydını ve pencereli kaldırmayı ekle, kurulumun son penceresine ve README'ye kaldırma yolunu yaz. Doğrulama: testler onayı, soru ve izin reddini, WireSock sorusunu ve yarıda kalan kaldırmada kaydın durmasını kapsıyor, Windows'ta listeden başlatılan kaldırma tepsi açık ve kapalıyken terminal açılmadan bitiyor, ardından listede wirecord kalmıyor

## 6. Bütünleşik doğrulama

- [ ] 6.1 Standart kullanıcı ve ayrı yönetici hesabıyla dene. Doğrulama: tepsi standart kullanıcının oturumunda çalışıyor, açma ve kapama izin istemiyor, üçüncü bir kullanıcı izin penceresi görüyor
- [x] 6.2 DNS engeli olan gerçek ağda tüneli tepsiden art arda kapatıp aç. Doğrulama: Discord her açılıştan sonra bağlanıyor ve tünel kapalıyken alınan yanlış DNS yanıtı bunu engellemiyor
