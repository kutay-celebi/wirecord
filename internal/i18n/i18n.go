package i18n

import (
	"fmt"
	"strings"
)

type Lang string

const (
	English Lang = "en"
	Turkish Lang = "tr"
)

type Key string

const (
	HelpIntro       Key = "help.intro"
	HelpUsage       Key = "help.usage"
	HelpCommands    Key = "help.commands"
	CommandSetup    Key = "command.setup"
	CommandUp       Key = "command.up"
	CommandDown     Key = "command.down"
	CommandStatus   Key = "command.status"
	CommandDoctor   Key = "command.doctor"
	CommandRemove   Key = "command.remove"
	CommandHelp     Key = "command.help"
	ErrorPrefix     Key = "error.prefix"
	UnknownCommand  Key = "error.unknown_command"
	ExtraArguments  Key = "error.extra_arguments"
	NotAvailable    Key = "error.not_available"
	TermsQuestion   Key = "terms.question"
	TermsDeclined   Key = "error.terms_declined"
	WarpRejected    Key = "error.warp_rejected"
	WarpUnexpected  Key = "error.warp_unexpected"
	WarpOffline     Key = "error.warp_offline"
	FolderUntrusted Key = "error.folder_untrusted"
	ProfileComma    Key = "error.profile_comma"
)

var messages = map[Lang]map[Key]string{
	English: {
		HelpIntro:       "wirecord sends only Discord through Cloudflare WARP.",
		HelpUsage:       "Usage: wirecord <command>",
		HelpCommands:    "Commands:",
		CommandSetup:    "install and start the tunnel",
		CommandUp:       "start the tunnel",
		CommandDown:     "stop the tunnel until the next restart",
		CommandStatus:   "show whether the tunnel is working",
		CommandDoctor:   "find problems and show how to fix them",
		CommandRemove:   "undo what wirecord installed",
		CommandHelp:     "show this help",
		ErrorPrefix:     "Error: %s",
		UnknownCommand:  "There is no command named %q. Choose one of the commands below.",
		ExtraArguments:  "%q takes no arguments. Run: wirecord %[1]s",
		NotAvailable:    "%q is not available in this version yet. Nothing was changed. Try again with a newer version.",
		TermsQuestion:   "wirecord will open a free Cloudflare WARP account for this computer.\nCloudflare's terms: %s\nDo you accept these terms? [y/N] ",
		TermsDeclined:   "No WARP account was opened because Cloudflare's terms were not accepted. Run the command again to accept them.",
		WarpRejected:    "Cloudflare rejected the WARP request (code %d). Wait a while, then run the command again.",
		WarpUnexpected:  "Cloudflare sent an answer wirecord does not understand. Wait a while, then run the command again. If it keeps happening, look for a newer version of wirecord.",
		WarpOffline:     "Cloudflare could not be reached. Check your internet connection, then run the command again. Details: %s",
		FolderUntrusted: "wirecord did not use the folder %s because someone other than an administrator may have changed it. Check what is in it, delete it, then run the command again.",
		ProfileComma:    "The user folder %s has a comma in its name, and WireSock cannot tunnel such a folder. Use a Windows account whose folder has no comma.",
	},
	Turkish: {
		HelpIntro:       "wirecord yalnızca Discord'u Cloudflare WARP üzerinden bağlar.",
		HelpUsage:       "Kullanım: wirecord <komut>",
		HelpCommands:    "Komutlar:",
		CommandSetup:    "tüneli kurar ve başlatır",
		CommandUp:       "tüneli başlatır",
		CommandDown:     "tüneli bir sonraki açılışa kadar durdurur",
		CommandStatus:   "tünelin çalışıp çalışmadığını gösterir",
		CommandDoctor:   "sorunları bulur ve çözümünü gösterir",
		CommandRemove:   "wirecord'un kurduklarını geri alır",
		CommandHelp:     "bu yardımı gösterir",
		ErrorPrefix:     "Hata: %s",
		UnknownCommand:  "%q adında bir komut yok. Aşağıdaki komutlardan birini seçin.",
		ExtraArguments:  "%q ek bilgi almaz. Şunu çalıştırın: wirecord %[1]s",
		NotAvailable:    "%q bu sürümde henüz kullanılamıyor. Hiçbir şey değiştirilmedi. Daha yeni bir sürümle tekrar deneyin.",
		TermsQuestion:   "wirecord bu bilgisayar için ücretsiz bir Cloudflare WARP hesabı açacak.\nCloudflare'ın şartları: %s\nBu şartları kabul ediyor musunuz? [e/H] ",
		TermsDeclined:   "Cloudflare'ın şartları kabul edilmediği için WARP hesabı açılmadı. Kabul etmek için komutu tekrar çalıştırın.",
		WarpRejected:    "Cloudflare, WARP isteğini reddetti (kod %d). Bir süre bekleyip komutu tekrar çalıştırın.",
		WarpUnexpected:  "Cloudflare, wirecord'un anlamadığı bir yanıt gönderdi. Bir süre bekleyip komutu tekrar çalıştırın. Sorun sürerse wirecord'un yeni bir sürümü olup olmadığına bakın.",
		WarpOffline:     "Cloudflare'a ulaşılamadı. İnternet bağlantınızı kontrol edip komutu tekrar çalıştırın. Ayrıntı: %s",
		FolderUntrusted: "%s klasörünü yönetici olmayan biri değiştirmiş olabilir, bu yüzden wirecord onu kullanmadı. İçindekilere bakıp klasörü silin ve komutu tekrar çalıştırın.",
		ProfileComma:    "%s kullanıcı klasörünün adında virgül var ve WireSock böyle bir klasörü tünelleyemiyor. Klasör adında virgül olmayan bir Windows hesabı kullanın.",
	},
}

// Match picks the output language for a Windows language name such as "tr-TR".
func Match(name string) Lang {
	primary, _, _ := strings.Cut(name, "-")
	if strings.EqualFold(primary, string(Turkish)) {
		return Turkish
	}
	return English
}

func (l Lang) Text(key Key, args ...any) string {
	text, ok := messages[l][key]
	if !ok {
		return string(key)
	}
	if len(args) == 0 {
		return text
	}
	return fmt.Sprintf(text, args...)
}
