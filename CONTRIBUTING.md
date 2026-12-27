# Derleme ve geliştirme

Linux veya WSL üzerinde [mise](https://mise.jdx.dev/) gerekir. Doğru Go ve Node sürümlerini mise kurar.

## Uygulama

```sh
mise install
GOOS=windows GOARCH=amd64 mise exec -- go build ./cmd/wirecord
```

Sonuç, proje klasöründeki `wirecord.exe` dosyasıdır. Testler:

```sh
mise exec -- go test ./...
```

Exe'nin ikonu ve manifesti `cmd/wirecord/rsrc_windows_amd64.syso` dosyasındadır. `winres` klasöründe veya `assets/wirecord.ico` dosyasında bir şey değiştirirsen `mise run resources` ile yeniden üret.

Kod kontrolü ve formatlama:

```sh
mise run lint
mise run fmt
```

`mise run lint` hem Linux hem Windows kodunu kontrol eder.

## Kullanıcı belgeleri

Site [Starlight](https://starlight.astro.build/) ile üretilir. Türkçe sayfalar `docs/src/content/docs` klasöründe, İngilizceleri aynı dosya adıyla `en` alt klasöründedir. Bir sayfayı değiştirince iki dili de güncelle. Yerelde görmek için:

```sh
cd docs
mise exec -- npm ci
mise exec -- npm run dev
```

`main` dalında `docs/` değişince GitHub Actions siteyi yayımlar.
