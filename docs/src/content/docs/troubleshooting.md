---
title: Sorun giderme
description: Discord açılmadığında veya internet kesildiğinde ne yapmalısın?
---

## Discord açılmıyor

Saatin yanındaki ikona sağ tıkla.

- **Yeniden bağlan** görünüyorsa onu seç. Ağın bağlantıyı engelliyorsa wirecord tüneli gizleyen ayarları da dener.
- Görünmüyorsa **Kapat**'ı seç ve wirecord'u Başlat menüsünden yeniden aç. Eski DNS kayıtları da temizlenir.

## Hiçbir site açılmıyor

Bulunduğun ağda Cloudflare WARP'a ulaşılamıyor olabilir. En fazla 3 dakika bekle, wirecord tüneli duraklatır ve diğer programların interneti geri gelir. Beklemek istemezsen ikonun menüsünden **Kapat**'ı seç.

## Yazıcı, modem veya NAS adıyla açılmıyor

Tünel açıkken yerel cihazların adları çalışmayabilir. Cihaza IP adresiyle bağlan ya da wirecord'u geçici olarak kapat.

## WireSock uygulaması yüzünden tünel başlamıyor

Aynı anda yalnızca bir tünel çalışabilir. WireSock uygulamasının bağlantısını kes, ayarlarından otomatik bağlanmayı kapat ve ikonun menüsünden **Yeniden bağlan**'ı seç.

## Hâlâ çalışmıyor

`C:\Program Files\wirecord` klasöründe terminal aç ve sorunu wirecord'a buldur:

```powershell
.\wirecord doctor
```

`SORUN` yazan satırda ne yapman gerektiği de yazar. `ATLANDI`, o kontrolün şu an yapılamadığını gösterir.
