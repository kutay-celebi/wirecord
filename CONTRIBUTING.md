# Derleme ve geliştirme

Linux veya WSL üzerinde [mise](https://mise.jdx.dev/) gerekir. Doğru Go ve Node sürümlerini mise kurar.

## Uygulama

```sh
mise install
mise run build
```

Sonuç, proje klasöründeki `wirecord.exe` dosyasıdır. Testler:

```sh
mise exec -- go test ./...
```

Exe'nin ikonu, manifesti ve dosya özellikleri `cmd/wirecord/rsrc_windows_amd64.syso` dosyasındadır. `winres` klasöründe veya `assets/wirecord.ico` dosyasında bir şey değiştirirsen `mise run resources` ile yeniden üret. Yayımlanan exe'nin özelliklerine sürüm numarasını GoReleaser yazar, yerel derlemede `dev` görünür.

Kod kontrolü ve formatlama:

```sh
mise run lint
mise run fmt
```

`mise run lint` hem Linux hem Windows kodunu kontrol eder.

## Sürüm yayımlama

Kullanıcıyı etkileyen her değişikliği, kodla aynı commit'te [CHANGELOG.md](CHANGELOG.md) dosyasındaki `Unreleased` bölümüne yaz. Sürüm çıkarırken:

1. `CHANGELOG.md` içinde `## [Unreleased]` satırının altına `## [0.1.0] - 2026-12-27` biçiminde yeni bir başlık ekle. Biriken notlar bu başlığın altında kalır.
2. Değişikliği PR ile `main` dalına al, sonra tag'i oluştur ve gönder:

   ```sh
   git tag v0.1.0
   git push origin v0.1.0
   ```

3. GitHub Actions lint ve testleri çalıştırır, `wirecord.exe` ve `checksums.txt` dosyalarıyla taslak bir sürüm açar. Tag'deki sürümün notu yoksa durur.
4. Taslaktaki exe'yi Windows'ta dene, sonra taslağı GitHub'da yayımla.

`v0.1.0-rc.1` gibi bir tag ön sürüm oluşturur ve `CHANGELOG.md` içinde kendi başlığını ister. Yayımlanmış bir sürümün tag'ini değiştirme, düzeltmeyi yeni bir sürümle çıkar.

Dosyaları yayımlamadan `dist` klasöründe üretmek için:

```sh
mise run snapshot
```

## Kullanıcı belgeleri

Site [Starlight](https://starlight.astro.build/) ile üretilir. Türkçe sayfalar `docs/src/content/docs` klasöründe, İngilizceleri aynı dosya adıyla `en` alt klasöründedir. Bir sayfayı değiştirince iki dili de güncelle. Yerelde görmek için:

```sh
cd docs
mise exec -- npm ci
mise exec -- npm run dev
```

`main` dalında `docs/` değişince GitHub Actions siteyi yayımlar.
