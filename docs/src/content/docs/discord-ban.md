---
title: "Discord yasağı: Türkiye'de Discord'a nasıl girilir?"
description: "Discord Türkiye'de Ekim 2024'ten beri yasak. Windows'ta wirecord kurup yalnızca Discord'u Cloudflare WARP üzerinden bağlayarak girebilirsin."
sidebar:
  label: Discord yasağı
---

Discord, Ekim 2024'ten beri Türkiye'de mahkeme kararıyla engelli. Windows kullanıyorsan wirecord ile yine de girebilirsin. wirecord yalnızca Discord uygulamasını Cloudflare WARP üzerinden bağlar, diğer programların normal bağlantını kullanmaya devam eder.

## Discord'a girmek için

1. [Son sürümün sayfasından](https://github.com/kutay-celebi/wirecord/releases/latest) `wirecord.exe` dosyasını indir ve çift tıkla.
2. Kurulumdaki soruları yanıtla.
3. Saatin yanındaki ikon tünelin bağlı olduğunu gösterince Discord'u aç. Bilgisayarında yoksa onu ayrıca kurman gerekiyor.

Takıldığın bir adım olursa [Kurulum ve kullanım](../setup/) sayfasına, Discord açılmazsa [Sorun giderme](../troubleshooting/) sayfasına bak.

## Discord yasağı her ağda geçilir mi?

Engeli internet sağlayıcın uyguluyor. Discord şifreli tünelden bağlanınca sağlayıcın nereye bağlandığını göremez, bu yüzden engelleyemez.

Bazı ağlar tünelin kendisini de engeller. wirecord orada tüneli gizleyen ayarları dener. Onlar da tutmazsa o ağda Discord'a giremezsin.

## VPN ile farkı

VPN'lerin çoğu ve Cloudflare'ın WARP uygulaması, ayarlarını değiştirmezsen bilgisayarın bütün bağlantısını tünele sokar. wirecord açıkken oyunların ve tarayıcın tünele girmez, siteler de kendi IP adresini görür. Şifrelenmemiş DNS sorguları ise bütün programlar için tünelden gider.

## Tarayıcı ve telefon

wirecord, Windows'taki Discord uygulamasıyla çalışır. PTB ve Canary sürümlerini de tanır. `discord.com` tarayıcıda engelli kalabilir. Telefon, Mac ve Linux desteği yok.

## Discord'un yasak olduğu ülkeler

Aralık 2026'da Discord'un engelli olduğu başlıca ülkeler:

| Ülke    | Ne zamandan beri? | Neden?                                                                                                                                                               |
| ------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Çin     | 2018              | Ülkenin internet filtresi (Great Firewall) engelliyor                                                                                                                |
| Rusya   | Ekim 2024         | İletişim kurumu Roskomnadzor, [yasa dışı saydığı içerikleri](https://www.rferl.org/a/roskomnadzor-blocks-discord-tech-russia-ukraine/33152178.html) gerekçe gösterdi |
| İran    | Ağustos 2024      | Resmi bir açıklama bulamadık, tarih OONI ölçümlerinden                                                                                                               |
| Türkiye | Ekim 2024         | Mahkeme, çocuk istismarı ve müstehcenlik suçlarına dair şüpheyi gerekçe gösterdi                                                                                     |
