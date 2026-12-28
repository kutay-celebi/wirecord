<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.svg">
    <img src="assets/logo.svg" alt="" width="140">
  </picture>
  <h1>wirecord</h1>
  <p>
    <a href="https://kutay-celebi.github.io/wirecord/setup/"><b>Belgeler</b></a> ·
    <a href="https://kutay-celebi.github.io/wirecord/discord-ban/">Discord yasağı</a> ·
    <a href="https://kutay-celebi.github.io/wirecord/troubleshooting/">Sorun giderme</a> ·
    <a href="CONTRIBUTING.md">Geliştirme</a> ·
    <a href="https://kutay-celebi.github.io/wirecord/en/">English</a>
  </p>
  <p>
    <a href="https://github.com/kutay-celebi/wirecord/releases/latest"><img src="https://img.shields.io/github/v/release/kutay-celebi/wirecord?style=flat-square&amp;labelColor=0B0B0F&amp;color=FF3B47&amp;label=s%C3%BCr%C3%BCm" alt="Son sürüm"></a>
    <a href="https://github.com/kutay-celebi/wirecord/releases"><img src="https://img.shields.io/github/downloads/kutay-celebi/wirecord/total?style=flat-square&amp;labelColor=0B0B0F&amp;color=FF3B47&amp;label=indirme" alt="İndirme sayısı"></a>
    <a href="https://github.com/kutay-celebi/wirecord/releases/latest"><img src="https://img.shields.io/badge/Windows-x64-FF3B47?style=flat-square&amp;labelColor=0B0B0F" alt="Windows x64"></a>
    <br>
    <a href="https://github.com/kutay-celebi/wirecord/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/kutay-celebi/wirecord/ci.yml?branch=main&amp;style=flat-square&amp;labelColor=0B0B0F&amp;label=CI" alt="CI durumu"></a>
    <a href="https://github.com/kutay-celebi/wirecord/actions/workflows/docs.yml"><img src="https://img.shields.io/github/actions/workflow/status/kutay-celebi/wirecord/docs.yml?branch=main&amp;style=flat-square&amp;labelColor=0B0B0F&amp;label=belgeler" alt="Belge sitesinin durumu"></a>
    <br>
    <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/kutay-celebi/wirecord?style=flat-square&amp;labelColor=0B0B0F&amp;color=FF3B47&amp;label=Go" alt="Go sürümü"></a>
    <a href="LICENSE"><img src="https://img.shields.io/github/license/kutay-celebi/wirecord?style=flat-square&amp;labelColor=0B0B0F&amp;color=FF3B47&amp;label=lisans" alt="MIT lisansı"></a>
  </p>
</div>

wirecord, Windows'ta yalnızca Discord'u Cloudflare WARP üzerinden bağlar. Tarayıcın, oyunların ve diğer programların normal bağlantını kullanmaya devam eder.

<p lang="en"><b>English:</b> wirecord routes only Discord through Cloudflare WARP on Windows. Your browser, games and other programs keep using your normal connection. <a href="https://kutay-celebi.github.io/wirecord/en/">Read more in English</a>.</p>

<p align="center">
  <img src="assets/panel.png" alt="wirecord'un menüsü: tünel bağlı. Seçenekler: Bağlantıyı kes, Başlangıçta aç, Kapat." width="340">
</p>

Tek bir exe ile kurulur, sonra saatin yanındaki ikondan açıp kapatırsın. Bağlandığın ağda WARP'a ulaşılamıyorsa tüneli duraklatır ve daha sonra yeniden dener. Kaldırmak istediğinde wirecord'u Windows'un yüklü uygulamalar listesinde bulursun.

## Kurulum

[Son sürümün sayfasından](https://github.com/kutay-celebi/wirecord/releases/latest) `wirecord.exe` dosyasını indir ve çift tıkla. Gerisi [kurulum sayfasında](https://kutay-celebi.github.io/wirecord/setup/) yazıyor.

## Kurmadan önce bil

- Tünel açıkken bütün programların şifrelenmemiş DNS sorguları Cloudflare'dan geçer.
- Tünel [WireSock](https://wiresock.net/) ile çalışır. Bilgisayarında yoksa kurulum onu da kurar. WireSock yalnızca kişisel, eğitim ve kâr amacı gütmeyen kullanım için ücretsiz, koşulları [lisansında](https://wiresock.net/license/wiresock_eula) yazıyor.
- wirecord, WARP hesabını [wgcf](https://github.com/ViRb3/wgcf) projesiyle aynı şekilde, resmi olmayan bir yoldan açar. Cloudflare bunu değiştirirse wirecord çalışmayabilir.

wirecord bağımsız bir proje. Discord, Cloudflare veya WireSock ile bir bağı yok.

## Güvenlik

Güvenlik açığı bulduysan issue açma, [SECURITY.md](SECURITY.md) dosyasındaki yoldan bildir.

## Lisans

wirecord'un lisansı [MIT](LICENSE). `wirecord.exe` içindeki diğer yazılımların ve fontların lisansları [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt) dosyasında.
