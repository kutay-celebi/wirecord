# Tasks

## 1. Denemeler

Bu grup kullanıcının mevcut WireSock bağlantısını keser. Başlamadan önce kullanıcıdan onay al. Mevcut `wgcf-profile` profilini silme veya dışa aktarma; denemelerde ayrı bir WARP hesabı kullan. Sonuçları design.md içindeki "Deneme sonuçları" bölümüne yaz.

- [x] 1.1 WireSock CLI paketini uygulama kuruluyken winget ile kur. Doğrulama: `wiresock-client.exe` konumu ve sürümü yazıldı, uygulama hâlâ açılıyor ve eski profil yeniden bağlanabiliyor
- [x] 1.2 Servisi `AllowedApps` ile kurup Discord'un DNS engeli varken bağlandığını dene. Doğrulama: tünel dışında `discord.com` yanlış çözülürken Discord açılıyor ve paket kaydı DNS sorgularının hangi yoldan gittiğini gösteriyor. Başarısızsa dur ve DNS kararını kullanıcıya getir
- [x] 1.3 `AllowedApps` için klasör yolunu ve yazım biçimini (`#@ws:` ön ekli ve ön eksiz) dene. Doğrulama: alt klasördeki `Discord.exe`, `Update.exe` ve `updater_bootstrap.exe` için ayrı sonuç yazıldı, `DiscordSystemHelper.exe` gerekip gerekmediği belirlendi
- [x] 1.4 Sesli sohbeti dene. Doğrulama: iki kişilik görüşmede ses iki yönde de geliyor ve UDP trafiği WARP adresine gidiyor
- [x] 1.5 Tünel içi kontrol yöntemini `AllowedApps` listesine eklenen bir programla dene. Doğrulama: `cdn-cgi/trace` bu programda `warp=on`, listede olmayan bir programda `warp=off` gösteriyor
- [x] 1.6 Uygulama bağlıyken servisin nasıl davrandığını dene. Doğrulama: servis durumu, hata ve `disconnect` sonrası davranış yazıldı
- [x] 1.7 Maskeleme basamaklarının WARP ile çalıştığını dene ve değerleri seç. Doğrulama: her basamakta `warp=on` görüldü ve seçilen değerler design.md'ye yazıldı
- [x] 1.8 Sonuçları design.md'deki kararlarla karşılaştır, değişenleri düzelt ve makineyi eski hâline getir. Doğrulama: `openspec validate add-discord-warp-tunnel --strict` geçiyor ve eski profil yeniden bağlı

## 2. Proje temeli

- [x] 2.1 Go modülünü, `mise.toml` içindeki Go sürümünü ve design.md'deki klasör düzenini oluştur. Doğrulama: `GOOS=windows GOARCH=amd64 go build ./cmd/wirecord` tek bir exe üretiyor ve exe Windows'ta açılıyor
- [x] 2.2 Komut ayrıştırma, yardım metni ve çıkış kodlarını yaz. Doğrulama: testler komutsuz çalıştırmayı, bilinmeyen komutu ve 0/0 dışı kodları kapsıyor
- [x] 2.3 Türkçe ve İngilizce metin katmanını ve Windows dili tespitini yaz. Doğrulama: testler iki dilde aynı anahtarların bulunduğunu ve diğer dillerin İngilizceye düştüğünü gösteriyor, Türkçe karakterler Windows Terminal ve eski konsolda doğru görünüyor
- [x] 2.4 README'nin ilk hâlini yaz: aracın amacı, derleme, WireSock lisans sınırı ve WARP kaydının resmi olmadığı. Doğrulama: yazılan derleme komutu olduğu gibi çalışıyor

## 3. Dosyalar ve WARP hesabı

- [x] 3.1 Dosya konumlarını, erişim izinlerini ve `state.json` okuma/yazmayı ekle. Doğrulama: Windows testinde standart kullanıcı `private` klasörünü okuyamıyor, `state.json` dosyasını okuyabiliyor ama değiştiremiyor
- [x] 3.2 Önceden var olan `ProgramData\wirecord` klasörünün sahibini ve izinlerini doğrula. Doğrulama: standart kullanıcının önceden açtığı klasörde kurulum yazmadan duruyor
- [x] 3.3 `wgcf` sarmalayıcısını ekle: şart onayı, kayıt, mevcut hesabı kullanma ve cihaz bilgisini alma. Doğrulama: sahte sunucuyla testler onay, ret, API hatası, ağ hatası ve tekrar kullanımı kapsıyor
- [x] 3.4 Gizli bilgilerin çıktıya sızmadığını test et. Doğrulama: test, tüm hata yollarında private key ve erişim anahtarını arıyor ve bulmuyor

## 4. Discord ve profil

- [x] 4.1 Hedef kullanıcıyı ve Discord klasörlerini SID üzerinden bul. Doğrulama: testler üç sürümü, Discord'un kurulu olmamasını, yolda virgülü ve kullanıcı uyuşmazlığını kapsıyor
- [x] 4.2 `.conf` üretimini maskeleme basamaklarıyla birlikte yaz. Doğrulama: her basamak için beklenen dosya karşılaştırma testi geçiyor, dosyada `DNS` satırı var ve `wiresock-client` dosyaları kabul ediyor

## 5. WireSock yönetimi

- [ ] 5.1 WireSock istemcisini ve sürümünü bul, yoksa onayla winget'ten kur. Doğrulama: testler kurulu, onay, ret ve winget yok durumlarını kapsıyor, temiz bir Windows sanal makinesinde gerçek kurulum tamamlanıyor
- [x] 5.2 Servisi kurma, başlatma, durdurma, silme ve hata sonrası yeniden başlatma ayarını ekle. Doğrulama: servis süreci zorla kapatıldığında kendiliğinden geri geliyor, durdurulduktan hemen sonra başlatıldığında hata vermiyor ve tekrarlanan kurulum ikinci servis oluşturmuyor
- [x] 5.3 Servis sahipliği kontrolünü ekle. Doğrulama: testler wirecord'a ait, başka araca ait ve var olmayan servisi kapsıyor
- [x] 5.4 Bağlı WireSock uygulaması için onay ve bağlantı kesme akışını ekle. Doğrulama: testler onay, ret ve durumun anlaşılamadığı hâli kapsıyor, ret hâlinde uygulama bağlı kalıyor

## 6. Bağlantı kontrolü

- [x] 6.1 Tünel içi kontrol komutunu ve Program Files kopyasını ekle. Doğrulama: testler `warp=on`, `warp=plus`, `warp=off`, zaman aşımı ve geçersiz sertifikayı kapsıyor
- [x] 6.2 Tünel kapalıyken ağın DNS engelini tespit et ve DNS önbelleğini temizleme adımını ekle. Doğrulama: yanlış adres, doğru adres ve tünel açıkken atlama testleri geçiyor, geliştirme makinesindeki engel bulunuyor, önceden önbelleğe giren yanlış yanıt temizleniyor
- [x] 6.3 Maskeleme basamaklarını sırayla deneyen ve çalışanı saklayan akışı ekle. Doğrulama: testler ilk basamakta başarı, ikinci basamağa geçiş ve hepsinin başarısız olmasını kapsıyor

## 7. Komutlar

- [ ] 7.1 Yönetici iznini isteme ve sonucu ilk terminale aktarma akışını ekle. Doğrulama: normal terminalde ilerleme aynı pencerede görünüyor ve reddedilen izin değişiklik yapmadan hata döndürüyor
- [ ] 7.2 `setup` komutunu kaldığı yerden devam edecek şekilde yaz, DNS etkisini tünel başlamadan önce göster. Doğrulama: testler DNS uyarısını, her adımda hatayı ve sonrasında devam etmeyi kapsıyor, README'deki kurulum adımları temiz sanal makinede çalışıyor
- [x] 7.3 `up` ve `down` komutlarını yaz. Doğrulama: testler açık, kapalı, kurulmamış ve bağlantı doğrulanamayan durumları kapsıyor, README güncel
- [x] 7.4 `status` komutunu yaz. Doğrulama: dört durumun testi geçiyor ve komut yönetici izni istemiyor
- [x] 7.5 `doctor` komutunu ve README'deki sorun giderme bölümünü yaz. Doğrulama: her kontrol için başarı, hata ve atlanma testleri ile WireSock uygulaması çakışması testi geçiyor
- [x] 7.6 `remove` komutunu yaz. Doğrulama: kaldırma sonrası servis, dosyalar ve kontrol kopyası yok, önceden kurulu WireSock ve uygulama profilleri duruyor, kurulu kopyadan çalıştırıldığında da tamamlanıyor

## 8. Otomatik koruma

- [x] 8.1 Korumanın dayandığı varsayımları dene ve sonuçları design.md'ye yaz: SYSTEM olarak çalışan kontrol kopyasının tünelin içinde görünmesi, ağ değişikliğinin görevi tetiklemesi ve kurulu bağlantı koptuğunda DNS'in kesilmesi. Doğrulama: üç sonuç da kayıtlı ve 13 numaralı kararla uyumlu
- [x] 8.2 Gizli `guard` komutunu ve komutların aynı anda çalışmasını önleyen kilidi yaz. Doğrulama: testler bağlı, internet yok, WARP'a ulaşılamıyor, yeniden deneme zamanı gelmedi, yeniden deneme başarılı, yeniden deneme başarısız, kullanıcı `down` çalıştırmış ve başka komut çalışıyor durumlarını kapsıyor
- [x] 8.3 Zamanlanmış görevi `setup` ile kur, `remove` ile sil. Doğrulama: tekrarlanan `setup` ikinci görev oluşturmuyor, standart kullanıcı görevi değiştiremiyor ve `remove` sonrası görev yok
- [x] 8.4 `up` ve `down` komutlarının duraklatmayı kaldırmasını, `status` ve `doctor` komutlarının duraklatmayı göstermesini ekle. Doğrulama: her komutun duraklatılmış durumdaki testi geçiyor ve README güncel
- [x] 8.5 Korumayı gerçek serviste WARP'ı engelleyerek dene. Doğrulama: diğer programların DNS'i kullanıcı bir şey yapmadan 3 dakika içinde düzeliyor, engel kalkıp ağ yeniden bağlanınca tünel kendiliğinden başlıyor

## 9. Bütünleşik doğrulama

- [ ] 9.1 Temiz Windows sanal makinesinde kurulumdan kaldırmaya tüm akışı dene. Doğrulama: `setup`, yeniden başlatma, `status`, `down`, `up`, `doctor` ve `remove` spec'lerdeki sonuçları veriyor
- [ ] 9.2 Standart kullanıcı ve ayrı yönetici hesabıyla kurulumu dene. Doğrulama: tünel standart kullanıcının Discord'unu kapsıyor
- [ ] 9.3 DNS engeli olan gerçek ağda Discord mesajlaşma, ses ve güncellemeyi dene. Doğrulama: üçü de çalışıyor, tarayıcı kendi IP adresini gösteriyor ve DNS ayarları kurulum öncesiyle aynı
