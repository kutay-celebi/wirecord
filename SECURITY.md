# Güvenlik

[English](#security)

Bir güvenlik açığı bulduysan lütfen issue açma, çünkü onu herkes görür. Bunun yerine GitHub'daki [özel bildirim formunu](https://github.com/kutay-celebi/wirecord/security/advisories/new) doldur, yazdıklarını yalnızca proje sahibi görür.

Açığın neye yol açtığını ve nasıl tekrarlanacağını anlat. `.\wirecord version` çıktısını ve Windows sürümünü de ekle.

`C:\ProgramData\wirecord\private` klasöründeki dosyaları gönderme, içlerinde hesabının gizli anahtarı var.

Yalnızca son sürüm için düzeltme çıkar. Açık WireSock'ta veya Cloudflare WARP'taysa oranın geliştiricisine yazman gerekir.

## Security

If you found a vulnerability, please don't open an issue, because everyone can see it. Fill in the [private report form](https://github.com/kutay-celebi/wirecord/security/advisories/new) on GitHub instead. Only the project owner sees what you write there.

Describe what the vulnerability leads to and how to reproduce it. Add the output of `.\wirecord version` and your Windows version.

Don't send the files in `C:\ProgramData\wirecord\private`. Your account's private key is in them.

Only the latest version gets fixes. If the problem is in WireSock or Cloudflare WARP itself, report it to the people who make it.
