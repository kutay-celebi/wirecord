# Design

## Context

Gerekçe için bkz. proposal.md, "Why". Kod adları 2026-12-27'deki çalışma kopyasına göredir (`92e1d53` ve üzerindeki commit edilmemiş `add-tray-app` kodu).

Defender hakkında bilinenler:

| Saat | Dosya | Sonuç |
|---|---|---|
| 18:49 - 19:01 | Asıl derlemeler, birkaç kurulum ve kaldırma | Uyarı yok |
| 20:21 | Hedef hesabı elle veren deneme derlemesi | `Behavior:Win32/Persistence.A!ml`, görevler ve kopyalar silindi |
| 20:25 | Asıl derleme, kullanıcının çift tıklamayla kurulumu | `Trojan:Win32/Bearfoos.A!ml`, kurulum yarıda kaldı |

Sonradan yalnızca tarama yapıldı (`MpCmdRun -Scan -ScanType 3 -DisableRemediation`). 20:25'te silinen dosya, çalıştırılmadan da işaretlendi. Aynı kodun `-trimpath` ile derlenmişi, 18:57'de kurulan yakın sürüm, tepsiden önceki CLI ve boş bir Go programı temiz çıktı. Buradan çıkanlar:

- Dosya tespiti kodun genel yapısına değil o dosyaya bağlı. **Yeni bir derlemenin taramada temiz çıkması sorunun çözüldüğünü göstermez.**
- Muhtemel sıra, davranışın şüpheli bulunması ve dosyanın buna göre işaretlenmesidir. Defender nedenini yazmadığı için bu bir çıkarımdır.
- Sonuç aynı davranışta bile değişiyor. Tek başarılı kurulum kanıt sayılmaz.

## Goals / Non-Goals

**Goals:**

- Kurulumun sisteme eklediği kalıcı parça sayısını en aza indirmek
- Var olan komut akışlarını (`upPrivileged`, `downPrivileged`, `setAutostart`, `guard`) değiştirmeden yeni taşıyıcıya bağlamak
- Yaklaşımın Defender'da işe yaradığını, asıl kod yeniden yazılmadan önce denemek

**Non-Goals:**

- Tespitten kaçma: paketleme, gizleme veya yalnızca imza değiştirmeye yarayan düzenleme yapılmaz

## Genel yapı

```
 kullanıcı oturumu (izinsiz)                    SYSTEM
+---------------------------+          +-----------------------------+
| tepsi       terminal      |  pipe    | wirecord servisi            |
|   +---- up/down ----+     |--------->|   up, down, autostart-*     |
|         - WireSock        |  istek   |   koruma: 2 dakikada bir    |
|           uygulamasını    |<---------|   ve ağ değişince           |
|           sorar           |  sonuç   +--------------+--------------+
+---------------------------+                         | başlatır/durdurur
                                                      v
                                          wiresock-client-service
```

## Decisions

### 1. Tek servis

`setup`, `%ProgramFiles%\wirecord\wirecord.exe` kopyasını gizli `service` komutuyla çalıştıran, otomatik başlayan bir `wirecord` servisi kurar. Servis hata ile kapanırsa Windows onu yeniden başlatır. Servisin adı ve açıklaması ne yaptığını söyler.

Tünelin kendisi `wiresock-client-service` olarak kalır ve başlangıç türü bugünkü gibi "Başlangıçta aç" tercihine bağlıdır. Böylece wirecord servisi çökse bile tünel çalışır.

- **Alternatif, görevleri azaltmak:** Sabit komutlu görevler parametre alamadığı için her işlem ayrı görev ister. Koruma ve oturum açılışıyla birlikte altıdan az göreve inmez.
- **Alternatif, izin penceresine dönmek:** Arka plan bileşeni en aza iner, ama kullanıcının "izin bir kez istensin" kararını bozar ve koruma yine bir görev ister.

### 2. İstekler named pipe ile

Servis `\\.\pipe\wirecord` kanalını açar. İstek; komut adı ve dilden oluşur. Yanıt satır satır mesajlar ve çıkış kodudur. Kabul edilen komutlar sabittir: `up`, `down`, `autostart-on`, `autostart-off`. Bilinmeyen, uzun veya bozuk istek reddedilir. Program yolu, ayar veya başka bir değer alınmaz.

- **Kim bağlanabilir:** Kanalın erişim kuralı yalnızca hedef kullanıcıya, Administrators ve SYSTEM'e izin verir. Ağdan bağlantı reddedilir. Hedef kullanıcı servis başlarken `state.json` dosyasından okunur, `setup` servisi yeniden başlatır.
- **Sahte kanal:** Bir program adı önceden alabilir. Servis kanalı ilk açan olmayı şart koşar, olamazsa hata ile durur. İstemci de bağlandığı sürecin wirecord servisinin süreci olduğunu Windows'tan doğrular ve servise kendi kimliğini kullanma hakkı vermez.
- **Sıra:** `store.Lock` kalır, çünkü `setup` ve `remove` ayrı süreçlerde çalışır.
- **Durdurma:** Servis durdurulurken süren isteği beklemez. `setup` ve `remove` o sırada kilidi tuttuğu için hiçbir istek değişiklik yapıyor olamaz.
- **Yanıt vermeyen istemci:** İstek 5 saniyede ve 256 baytta sınırlıdır. Yanıtları okumayan bir istemci işlemi ve kilidi bekletemez.
- **Bekleme:** İstemci en fazla beş dakika bekler. Bağlantı koparsa işlem yarıda kesilmez, servis bitirir.

`asAdministrator` sırası aynı kalır: süreç yetkiliyse doğrudan, kanala bağlanabiliyorsa servisle, olmazsa `runas`. `task.go` içindeki sonuç dosyaları ve iki dilli mesaj kaydı kalkar, çünkü dil istekle gelir.

`add-tray-app` kararı 1 ve 2, bu yolu "kalıcı yetkili süreç ve kendi iletişim protokolümüz gerekir" diye elemişti. Bedel hâlâ geçerli, ama görevlerin bedeli artık biliniyor.

### 3. Korumanın servise taşınması

`guard` akışı servis içinde 2 dakikada bir ve Windows bir ağa bağlanıldığını bildirince çalışır. Bildirimler kısa aralıklarla gelebildiği için 3 saniye beklenip tek kontrole indirilir. Bilgisayar uykudan uyanınca da kontrol yapılır.

Bildirim, eski görevin kullandığı 10000 numaralı Windows olayıdır. Servis onu `EvtSubscribe` ile dinler. Bu olay gerçek denemelerde her bağlantıda bir kez geldi. Adres değişikliği bildirimi (`NotifyUnicastIpAddressChange`) sanal ağ kartlarında ve geçici IPv6 adreslerinde de geldiği için duraklatılmış tüneli gereksiz yere denetirdi.

Servis, tünelin listesindeki kopyadan çalışır. WARP kontrolünü kendi içinde yapabilir, ama internet kontrolü de tünele girer. İkinci kopya bunun için vardı. Yerine sıra değişir:

| Durum | Davranış |
|---|---|
| WARP 15 saniye yanıt vermez | Tünel durdurulur, sonra internet doğrudan kontrol edilir |
| İnternet var | Tünel duraklatılmış kalır |
| İnternet yok | Tünel yeniden başlatılır, iki dakika sonra aynı kontrol yapılır |

İnternet zaten yokken tünelin kısa süre durması kimseyi etkilemez. Spec'teki "internet yokken duraklatılmaz" sonucu korunur.

Kontrol ağ değişmese de tekrarlanır. Modemin interneti adres değişmeden geri gelebilir ve o sırada WARP engelliyse diğer programlar 3 dakika içinde düzelmelidir. Bilgisayar hiçbir ağa bağlı değilse tünele dokunulmaz.

- **Alternatif, internet kontrolünü Windows'a sormak:** Windows'un kendi kontrolü ad çözmeye dayanıyor. DNS ölü tünele gittiği için yanlış yanıt verebilir.
- **Alternatif, ikinci kopyayı tutmak:** En az değişiklik, ama uyarıda geçen parçalardan biri kalır.

### 4. Tepsinin oturumla başlaması

`setup`, `HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run` altına `wirecord.exe tray-logon` yazar. Kayıt her kullanıcıda çalıştığı için `tray-logon`, oturum açan kişi hedef kullanıcı değilse hemen çıkar. Hedef kullanıcıda bugünkü davranış aynen sürer. Oturum açılırken servis yanıt vermezse izin penceresi açılmaz, çünkü kullanıcı bir şey istememiştir.

Yönetici terminalinden kurulumda tepsiyi izinsiz açmak için kısayol `explorer.exe` üzerinden açılır. Bu yol çift tıklama denemelerinde ve yetkili pencereden bağlantı açarken doğrulandı. Terminal başka bir hesapla açılmışsa Explorer o hesapla çalışacağı için ikon açılmaz, kullanıcıya wirecord'u Başlat menüsünden açması söylenir.

- **Alternatif, servisin tepsiyi oturumda başlatması:** Bir servisin kullanıcı oturumunda süreç açması tam da şüpheli görünen davranışlardandır.
- **Alternatif, hedef kullanıcının `HKCU` anahtarı:** İzin başka bir yönetici hesabıyla verilince yanlış kullanıcıya yazılır.

2026-12-27 22:53'te "Başlangıçta aç" açıkken gerçek bilgisayar yeniden başlatıldı. İki servis 15 saniye, tepsi 25 saniye sonra çalışıyordu ve Discord tünelden bağlandı. Seçenek kapalıyken yeniden başlatma, kullanıcının kararıyla denenmedi. Bu durumu yalnızca otomatik testler kapsıyor.

### 5. Exe bilgileri ve derleme

`winres.json` ürün adı ve açıklamayı taşır. Sürüm numarasını, yayımlanan dosyayı derleyen GoReleaser yazar, yerel derlemede `dev` görünür. Yerel derleme `mise run build` ile yapılır. İkisi de `-trimpath` kullanır, çünkü eski yerel derleme geliştiricinin klasör adlarını içeriyordu. Amaç gizliliktir, Defender'a karşı bir önlem sayılmaz.

### 6. Defender denemesi ve durma kuralı

Asıl kod yazılmadan önce, tünel kurmayan küçük bir deneme programı aynı kalıcı parçaları ekler: kopya, servis, `Run` kaydı, kısayol ve kaldırma kaydı. Üç ayrı derlemeyle kurulur, 10 dakika bekletilir ve kaldırılır.

- **Üçünde de uyarı yoksa** 2. gruba geçilir. Bu olumlu bir işarettir, kanıt değildir.
- **Herhangi birinde uyarı çıkarsa** durulur. Sonuç bu dosyaya yazılır ve karar kullanıcıya döner: Microsoft'a yanlış tespit bildirimi, kod imzalama veya bu değişiklikten vazgeçmek.

Aynı kural son doğrulamada da geçerlidir. Bu makinede wirecord geçmişi olduğu için sonuç başka bilgisayarlarda farklı olabilir.

**Sonuç (2026-12-27, 21:52 - 22:24):** Üç derleme de temiz geçti. Deneme programı 4,4 MB'tı ve gerçek kurulumun kopyalama, kısayol, kaldırma kaydı ve izin kodunu kullandı.

| Tur | Kurulum | Kaldırma | Denemeye ait Defender kaydı | Kaldırınca kalan |
|---|---|---|---|---|
| 0.0.1 | 21:52:05 | 22:02:19 | Yok | Yok |
| 0.0.2 | 22:03:12 | 22:13:16 | Yok | Yok |
| 0.0.3 | 22:13:39 | 22:23:44 | Yok | Yok |

- Her turdan sonra yapılan dosya taraması da temiz çıktı. İmza sürümü 1.467.199.0, gerçek zamanlı koruma ve bulut koruması açıktı.
- 22:02:31'de bir uyarı geldi, ama denemeye ait değildi. Windows Gezgini, 20:25'te işaretlenen eski derlemenin WSL'deki kopyasına erişti ve Defender o dosyayı karantinaya aldı. Betik durduğu için kalan iki tur elle başlatıldı.
- Deneme gerçek programın dosyasını, tepsi ikonunu ve WireSock kurulumunu içermedi. "Yüklü uygulamalar" listesinden kaldırma da denenmedi. Bunlar 5.1'de görülecek.

### 7. Discord adları için DNS kuralı

Kullanıcının 2026-12-27 22:35'teki kurulumunda tünel bağlandı, ama Discord yanlış adres aldı. Bilgisayar aynı modeme iki Wi-Fi bandıyla bağlıydı. Tünel açıkken her bağlantıdan `discord.com` soruldu:

| Bağlantı ve sunucu | Yanıt | Süre |
|---|---|---|
| Wi-Fi, `fe80::1` | Doğru | 61 ms |
| Wi-Fi, `1.1.1.1` | Doğru | 64 ms |
| Wi-Fi 2, `1.1.1.1` | Doğru | 62 ms |
| Wi-Fi 2, `fe80::1` | `195.175.254.2` (engel) | 8 ms |

WireSock DNS sorgularını yalnızca ana bağlantıda tünele alıyor. Windows ise adı bütün bağlantılardan soruyor ve ilk yanıtı kullanıyor. Önbelleği temizlemek bu yüzden işe yaramadı. Önceki başarılı denemelerde tek Wi-Fi açıktı.

Tünel başlarken Windows'un ad çözme kuralları tablosuna (NRPT) Discord'un alan adları için `1.1.1.1` ve `1.0.0.1` yazılır. Windows bu adları başka sunucuya sormaz. Kural tünel durunca, duraklatılınca ve kaldırınca silinir. Bilgisayar tünel açıkken kapandıysa servis açılışta eskisini temizler. Kural eklendikten sonra Discord yanlış adres almaya devam ederse önbellek dört kez daha, birer saniye arayla temizlenir.

Yeni sürüm aynı bilgisayarda 2026-12-27 22:45'te denendi. İki Wi-Fi da açıktı ve ikincisi hâlâ engel adresini veriyordu. Windows Discord için doğru adresi kullandı, `doctor` sorun göstermedi. Tepsiden "Kapat" seçilince kural silindi, bağdaştırıcıların DNS ayarları değişmedi.

Kullanıcı "Windows DNS ayarları değişmez" kuralının bu kadar gevşetilmesini 2026-12-27'de onayladı.

- **Alternatif, ikinci bağlantıda DNS'i güvenlik duvarıyla engellemek:** Bütün adları kapsardı, ama bağlantılar değiştikçe izlenmesi gerekir ve hatası bilgisayarın bütün DNS'ini keser.
- **Alternatif, WireSock ayarı:** Komutun yardım metninde ve SDK belgesinde ikinci bağlantıyı kapsayan bir ayar bulunamadı.
- **Alternatif, hosts dosyası:** Discord'un adresleri değişir ve güvenlik programları bu dosyayı izler.

## Risks / Trade-offs

- [İkinci bağlantıda diğer sitelerin DNS sorguları tünel dışına çıkabilir] → Discord'u etkilemez. Kullanıcı bunu kabul etti.
- [Şirket bilgisayarında grup ilkesi kendi DNS kurallarını koymuşsa Windows wirecord'un kuralını yok sayabilir] → Tek bağlantıda tünel yine çalışır, `doctor` yanlış adresi bildirir.
- [Discord yeni bir alan adı kullanmaya başlayabilir] → Liste koddadır, yeni sürümle güncellenir.

- [Defender yine uyarabilir] → 1. gruptaki deneme bunu yeniden yazmadan önce gösterir. İmzasız her derleme yeni bir dosya olduğu için kalıcı çözüm imza veya bildirim gerektirebilir.
- [Sürekli çalışan SYSTEM süreci yeni bir saldırı yüzeyidir] → Dört sabit komut, sınırlı erişim kuralı, boyutu sınırlı istek ve bozuk girdi testleri.
- [Kullanıcının hesabındaki her program tüneli açıp kapatabilir] → Görevlerle de böyleydi, kullanıcı 2026-12-27'de kabul etti.
- [Servis bellek kullanır] → 2026-12-27'de gerçek bilgisayarda yaklaşık 18 MB ölçüldü. Tepsi yaklaşık 38 MB, WireSock 25 MB kullanıyordu.
- [Servis çalışırken kopya değiştirilemez] → `setup` önce tepsiyi ve servisi durdurur, bitince başlatır.
- [Kullanıcı wirecord'u Görev Yöneticisi'nde başlangıçtan kapatabilir] → Tepsi açılmaz, tünel "Başlangıçta aç" tercihine göre davranır.
