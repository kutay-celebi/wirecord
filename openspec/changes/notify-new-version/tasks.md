# Tasks

Bu değişiklik ilk sürüm etiketinden (`v0.1.0`) önce bitmelidir. Gerçek Windows'ta yapılan denemeler kurulu wirecord'u değiştirir veya tüneli keser, bu yüzden her birinden önce kullanıcıdan onay al. Defender ayarlarını değiştirme, istisna ekleme.

## 1. Sürüm kontrolü

- [x] 1.1 `releases/latest` yönlendirmesini okuyan ve çalışan sürümle karşılaştıran paketi ekle. Doğrulama: yerel test sunucusuyla yazılan testler yeni, aynı ve eski sürümü, kurulu ön sürümü, `dev` derlemesini, 404 yanıtını, zaman aşımını, başka depoya veya bozuk etikete giden yönlendirmeyi kapsıyor, istekte kurulu sürüm bulunmuyor ve `THIRD_PARTY_NOTICES.txt` yeni bağımlılığı içeriyor
- [x] 1.2 `doctor` çıktısına sürüm satırını ekle ve iki dildeki belgelerde `doctor` ile ayrıntılar sayfasındaki ağ isteklerini güncelle. Doğrulama: testler dört sonucu iki dilde ve çıkış kodunun değişmediğini kapsıyor, belgeler `github.com` isteğini yazıyor

## 2. Tepsi ikonu

- [x] 2.1 `fyne.io/systray` yerine ikonu `internal/tray` içinde ekle, güncelle ve kaldır. Doğrulama: `go.mod` ve `THIRD_PARTY_NOTICES.txt` içinde kütüphane yok, `mise run lint` ve testler geçiyor. Gerçek Windows'ta beş durum ikonu ve ipucu görünüyor, sol ve sağ tık menüyü açıyor, Explorer yeniden başlatılınca ikon geri geliyor, "Kapat" ikonu hemen kaldırıyor

## 3. Haber verme

- [x] 3.1 Menüye yeni sürüm satırını ve indirme sayfasını açan olayı ekle. Doğrulama: panel testleri satırı bütün durumlarda ve işlem sürerken kapsıyor, duraklatılmış durumda panel penceresine sığıyor, Windows menüsünde de aynı seçenek var
- [x] 3.2 Kontrolü tepsi döngüsüne bağla. Doğrulama: testler ilk kontrolü, 24 saatlik ve bir saatlik beklemeyi, uykudan sonra kontrolü, hatanın sessiz kalmasını ve süren kontrolün kapanmayı bekletmemesini kapsıyor
- [x] 3.3 Bildirimi, tıklamasını ve son bildirilen sürümün kaydını ekle, `remove` ile kaydı sil. Doğrulama: testler sürüm başına tek bildirimi, yeniden başlatmayı, sonraki sürümü, yazma hatasını ve kaldırmayı kapsıyor. Gerçek Windows'ta bildirim wirecord adıyla çıkıyor ve tıklayınca sayfa açılıyor
- [x] 3.4 İki dildeki kurulum sayfasında menü tablosunu ve "Güncelleme" bölümünü, `CHANGELOG.md` dosyasını ve `CONTRIBUTING.md` içindeki yayımlama adımını güncelle. Doğrulama: belge sitesi derleniyor, `CONTRIBUTING.md` taslağı yayımlamanın kullanıcılara duyurduğunu söylüyor
- [x] 3.5 Kullanılan sürümü menüde ve Windows menüsünde göster, iki dildeki kurulum sayfasına yaz. Doğrulama: testler sürümün menüye verildiğini, göründüğünü ve ön sürüm numarasıyla da sığdığını kapsıyor

- [x] 3.6 Bildirimi kullanıcı kapatana kadar ekranda tut ve gereksizleşince kapat (design.md, 9. karar). Doğrulama: testler bildirimin içeriğini, menüden açınca ve güncel sürümde kapanmasını kapsıyor. Gerçek Windows'ta bildirim dokunulmadan en az 20 saniye ekranda kalıyor
- [x] 3.7 Menüdeki yeni sürüm satırının başına indirme ikonu koy. Doğrulama: testler ikonu ve yazının sığdığını kapsıyor, görüntüsü seçili ve seçili değilken incelendi

## 4. Güncelleme sorusu

- [x] 4.1 Kurulu exe'nin sürümünü dosya özelliklerinden oku ve soruyu sürümlere göre yaz. Doğrulama: testler daha yeni, daha eski, aynı, okunamayan ve `dev` sürümü iki dilde kapsıyor. Windows testinde `mise run snapshot` çıktısının sürümü doğru okunuyor

## 5. Bütünleşik doğrulama

- [x] 5.1 Düşük sürüm numaralı bir derlemeyi, sürüm sayfası yerine derlemede verilen bir test adresiyle (design.md, 1. karar) gerçek Windows'ta kur ve daha yüksek numaralı derlemeyle güncelle. Doğrulama: bildirim bir kez çıkıyor, tepsi yeniden açılınca tekrarlanmıyor, menü satırı güncellemeden sonra kayboluyor, eski dosya açılınca soru bunu söylüyor, kaldırmadan sonra `HKCU\Software\wirecord` kalmıyor ve Defender kaydı yok

  2026-12-28: Kullanıcının onayıyla kapatıldı. Kayıtlarda 0.1.0 kurulumu, sürüm kontrolü, bildirim ve tepsinin yeniden açılması görüldü, Defender kaydı yok. 0.2.0'a güncellemenin, eski dosya sorusunun ve kaldırmanın gerçek Windows'ta yapıldığına dair kayıt yok, bunlar yalnızca otomatik testlerle doğrulandı.

## Workflow follow-up

- İlk sürüm yayımlanırken depo herkese açılır ve `releases/latest` adresinin girişsiz bir istekte `v0.1.0` etiketine yönlendirdiği kontrol edilir.
