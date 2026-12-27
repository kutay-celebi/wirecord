# Derleme ve geliştirme

Projeyi Linux'ta veya WSL'de derleyebilirsin. Önce [mise](https://mise.jdx.dev/) kur, doğru Go ve Node sürümlerini o indirir.

## Uygulama

```sh
mise install
mise run build
```

`wirecord.exe` proje klasöründe oluşur. Testleri çalıştırmak için:

```sh
mise exec -- go test ./...
```

Exe'nin ikonu, manifesti ve dosya özellikleri `cmd/wirecord/rsrc_windows_amd64.syso` dosyasındadır. `winres` klasöründe veya `assets/wirecord.ico` dosyasında bir şey değiştirirsen bu dosyayı `mise run resources` ile yeniden üret. Yayımlanan exe'ye sürüm numarasını GoReleaser yazar, kendi derlediğinde `dev` görürsün.

Exe'nin içindeki yazılımların ve fontların lisansları `THIRD_PARTY_NOTICES.txt` dosyasında. Bir Go bağımlılığını veya fontu değiştirince onu da `mise run notices` ile yenile, dosya eski kalırsa CI hata verir.

Kodu kontrol etmek ve formatlamak için:

```sh
mise run lint
mise run fmt
```

`mise run lint` hem Linux hem Windows kodunu kontrol eder.

## Sürüm yayımlama

Kullanıcının fark edeceği her değişikliği, kodla aynı commit'te [CHANGELOG.md](CHANGELOG.md) dosyasındaki `Unreleased` bölümüne yaz. Sürüm çıkarırken:

1. `CHANGELOG.md` içinde `## [Unreleased]` satırının altına `## [0.1.0] - 2026-12-27` biçiminde yeni bir başlık ekle. Böylece biriken notlar yeni sürümün altına geçer.
2. Değişikliği PR ile `main` dalına al, sonra tag'i oluştur ve gönder:

   ```sh
   git tag v0.1.0
   git push origin v0.1.0
   ```

3. GitHub Actions lint ve testleri çalıştırır, `wirecord.exe`, `checksums.txt` ve lisans dosyalarıyla taslak bir sürüm açar. `CHANGELOG.md` içinde bu sürümün notu yoksa durur.
4. Taslaktaki exe'yi Windows'ta dene, sonra taslağı GitHub'da yayımla. Yayımladığın an sürümü duyurmuş olursun: kurulu wirecord'lar bir gün içinde kullanıcılarına haber verir. Ön sürümler duyurulmaz.

Ön sürüm için `v0.1.0-rc.1` gibi bir tag kullan. Onun da `CHANGELOG.md` içinde kendi başlığı olmalı. Yayımladığın bir sürümün tag'ini sonradan değiştirme, düzeltmeyi yeni bir sürümle çıkar.

Sürüm dosyalarını yayımlamadan görmek istersen şu komut hepsini `dist` klasörüne koyar:

```sh
mise run snapshot
```

## Kullanıcı belgeleri

Belgeler sitesi [Starlight](https://starlight.astro.build/) kullanıyor. Türkçe sayfalar `docs/src/content/docs` klasöründe, İngilizceleri aynı adlarla `en` alt klasöründe. Birini değiştirirsen diğerini de güncelle. Siteyi kendi bilgisayarında açmak için:

```sh
cd docs
mise exec -- npm ci
mise exec -- npm run dev
```

`docs/` içindeki bir değişiklik `main` dalına girince GitHub Actions siteyi yayımlar.
