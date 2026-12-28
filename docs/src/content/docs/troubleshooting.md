---
title: "Discord açılmıyor: sorun giderme"
description: "wirecord kullanırken Discord açılmıyorsa, hiçbir site yüklenmiyorsa veya WireSock yüzünden tünel başlamıyorsa ne yapman gerektiğini adım adım gör."
sidebar:
  label: Sorun giderme
---

## Discord açılmıyor

Saatin yanındaki ikona sağ tıkla.

- **Yeniden bağlan** seçeneği varsa ona tıkla. Ağın bağlantıyı engelliyorsa wirecord tüneli gizleyen ayarları da dener.
- Yoksa **Kapat**'ı seç ve wirecord'u Başlat menüsünden yeniden aç. Bu, eski DNS kayıtlarını da temizler.

## Hiçbir site açılmıyor

Bağlandığın ağda Cloudflare WARP'a ulaşılamıyor olabilir. Bu durumda wirecord en fazla 3 dakika içinde tüneli duraklatır, diğer programlarının interneti de geri gelir. Beklemek istemezsen ikonun menüsünden **Kapat**'ı seç.

## Yazıcı, modem veya NAS adıyla açılmıyor

Tünel açıkken evdeki veya iş yerindeki cihazlar adlarıyla bulunamayabilir. Cihaza IP adresiyle bağlan ya da işin bitene kadar wirecord'u kapat.

## WireSock uygulaması yüzünden tünel başlamıyor

Aynı anda yalnızca bir tünel çalışabilir. WireSock uygulamasında bağlantıyı kes ve ayarlardan otomatik bağlanmayı kapat. Sonra wirecord ikonunun menüsünden **Yeniden bağlan**'ı seç.

## Hâlâ çalışmıyor

`C:\Program Files\wirecord` klasöründe terminal aç ve şu komutu çalıştır, sorunu wirecord arasın:

```powershell
.\wirecord doctor
```

`SORUN` ile işaretli satırlarda ne yapman gerektiği de yazar. `ATLANDI` görürsen o kontrol şu an yapılamıyor demektir.
