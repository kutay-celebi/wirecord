---
title: Sorun giderme
description: Discord açılmadığında veya internet kesildiğinde ne yapmalısın?
---

Önce bunu çalıştır:

```powershell
.\wirecord doctor
```

`SORUN` yazan satırda ne yapman gerektiği de yazar. `ATLANDI`, o kontrolün şu an yapılamadığını gösterir.

## Discord açılmıyor

`.\wirecord up` çalıştır. Bu komut bağlantıyı yeniden kurar ve eski DNS kayıtlarını temizler. Ağın bağlantıyı engelliyorsa tüneli gizleyen ayarları da dener.

## Hiçbir site açılmıyor

Bulunduğun ağda Cloudflare WARP'a ulaşılamıyor olabilir. En fazla 3 dakika bekle, wirecord tüneli duraklatır ve diğer programların interneti geri gelir. Beklemek istemezsen `.\wirecord down` çalıştır.

## Yazıcı, modem veya NAS adıyla açılmıyor

Tünel açıkken yerel cihazların adları çalışmayabilir. Cihaza IP adresiyle bağlan ya da `.\wirecord down` ile tüneli geçici olarak kapat.

## WireSock uygulaması yüzünden tünel başlamıyor

Aynı anda yalnızca bir tünel çalışabilir. WireSock uygulamasının bağlantısını kes, ayarlarından otomatik bağlanmayı kapat ve `.\wirecord up` çalıştır.

## Hâlâ çalışmıyor

`.\wirecord setup` komutunu tekrar çalıştır. Eksik parçaları onarır, WARP hesabın korunur.
