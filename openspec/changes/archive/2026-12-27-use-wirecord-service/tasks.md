# Tasks

Ön koşul: `add-tray-app` kodu commit edilmiş olmalı, çünkü bu değişiklik onun üzerine yazılır.

## 1. Defender denemesi

Bu grup geliştirme makinesinde yönetici izni ister. Başlamadan önce kullanıcıdan onay al. Defender ayarlarını değiştirme, istisna ekleme. Sonuçları design.md dosyasına yaz.

- [x] 1.1 Aynı kalıcı parçaları ekleyen, tünel kurmayan deneme programını üç ayrı derlemeyle kur, 10 dakika beklet ve kaldır. Doğrulama: her turun Defender kayıtları yazıldı, denemeden kalan servis, kayıt ve dosya yok. Uyarı çıkarsa dur ve kararı kullanıcıya getir

## 2. Servis ve istekler

- [x] 2.1 `wirecord` servisini kurma, değiştirme, durdurma ve kaldırmayı ekle, gizli `service` komutunu yaz. Doğrulama: yönetici izinli Windows testinde servis açıklamasıyla kuruluyor, tekrar kurulunca ikincisi oluşmuyor, süreci sonlandırılınca yeniden başlıyor, standart kullanıcı değiştiremiyor
- [x] 2.2 İstek kanalını ve sabit komut listesini ekle. Doğrulama: testler ilerleme mesajını, hatayı, iki dili, bilinmeyen, uzun ve bozuk isteği, zaman aşımını kapsıyor. Windows testinde başka bir kullanıcı bağlanamıyor, adı önceden alınmış kanalda servis ve istemci duruyor
- [x] 2.3 `asAdministrator` akışını görevler yerine kanala bağla, sonuç dosyalarını sil. Doğrulama: `task_test.go` içindeki izin, hata, soru ve `runas` yedeği testleri yeni yolla geçiyor
- [ ] 2.4 Korumayı servise taşı, ikinci kopyayı kaldır. Doğrulama: testler zamanlayıcıyı, ağ değişikliğini, art arda bildirimleri, uykudan uyanmayı, internet varken ve yokken WARP kaybını kapsıyor. Windows'ta WARP'a erişim engellenince diğer programlar 3 dakika içinde ad çözüyor
- [x] 2.5 Discord adları için DNS kuralını tünelle birlikte aç ve kapat. Doğrulama: testler kurulumu, açma, kapatma, duraklatma, internetsiz kalma, yeniden başlatma ve kaldırmayı kapsıyor. İki Wi-Fi bandına bağlı gerçek bilgisayarda `doctor` sorun göstermiyor, tünel kapanınca kural kalmıyor

## 3. Kurulum ve kaldırma

- [x] 3.1 `setup` ve `remove` akışlarını servise geçir, `internal/schedule` paketini sil. Doğrulama: testler her adımdaki hatayı ve tekrarı, tepsi ve servis çalışırken güncellemeyi, yarıda kalan kaldırmayı kapsıyor
- [ ] 3.2 Tepsiyi `Run` kaydıyla başlat. Doğrulama: testler hedef olmayan kullanıcıda sessiz çıkışı ve "Başlangıçta aç" kapalıyken tünelin durmasını kapsıyor, Windows'ta kayıt Görev Yöneticisi'nde görünüyor
- [ ] 3.3 Yetkili süreçten tepsiyi Explorer üzerinden aç. Doğrulama: Windows'ta aynı ve başka bir yönetici hesabının terminalinden yapılan kurulumdan sonra tepsi hedef kullanıcıyla ve yetkisiz çalışıyor. İkincisi olmazsa kullanıcıya wirecord'u Başlat menüsünden açması söyleniyor
- [x] 3.4 `doctor` kontrolünü servise çevir ve belge sitesinin iki dildeki ayrıntı sayfasını güncelle. Doğrulama: testler çalışan, durmuş ve eksik servisi iki dilde kapsıyor, belgelerde zamanlanmış görev ve ikinci kopya geçmiyor

## 4. Exe bilgileri

- [x] 4.1 Ürün adı, açıklama ve sürümü ekle, `mise run build` görevini yaz ve CONTRIBUTING.md içindeki derleme adımını güncelle. Doğrulama: Windows'ta dosya özellikleri üç bilgiyi gösteriyor, exe içinde geliştiricinin klasör yolu geçmiyor

## 5. Bütünleşik doğrulama

Bu grup için de önce kullanıcıdan onay al, çünkü WireSock bağlantısı kesilir ve WARP hesabı açılır.

- [ ] 5.1 Son derlemeyi gerçek Windows'ta çift tıklayarak kur, 30 dakika kullan, güncelle ve iki yolla kaldır. Doğrulama: Defender kaydı yok, `add-tray-app` design.md içindeki "Gerçek kurulum" tablosunun sonuçları aynı, kaldırmadan sonra servis, kayıt ve dosya kalmıyor, servisin bellek kullanımı design.md dosyasına yazıldı
- [ ] 5.2 Bilgisayarı "Başlangıçta aç" açıkken yeniden başlat, bir kez de Hızlı Başlatma ile kapatıp aç. Doğrulama: tünel ve ikon spec'lerdeki gibi başlıyor. Seçenek kapalıyken yeniden başlatma, kullanıcının kararıyla denenmiyor
