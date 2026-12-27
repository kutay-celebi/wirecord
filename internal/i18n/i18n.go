package i18n

import (
	"fmt"
	"slices"
	"strings"
)

type Lang string

const (
	English Lang = "en"
	Turkish Lang = "tr"
)

// Languages are all languages that have texts.
var Languages = []Lang{English, Turkish}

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
	CommandVersion  Key = "command.version"
	CommandHelp     Key = "command.help"
	ErrorPrefix     Key = "error.prefix"
	YesNo           Key = "question.answers"
	UnknownCommand  Key = "error.unknown_command"
	ExtraArguments  Key = "error.extra_arguments"
	TermsQuestion   Key = "terms.question"
	TermsDeclined   Key = "error.terms_declined"
	WarpRejected    Key = "error.warp_rejected"
	WarpUnexpected  Key = "error.warp_unexpected"
	WarpOffline     Key = "error.warp_offline"
	FolderUntrusted Key = "error.folder_untrusted"
	ProfileComma    Key = "error.profile_comma"

	WiresockQuestion      Key = "wiresock.question"
	WiresockDeclined      Key = "error.wiresock_declined"
	WingetMissing         Key = "error.winget_missing"
	WiresockInstallFailed Key = "error.wiresock_install"
	ServiceQuestion       Key = "service.question"
	ServiceKept           Key = "error.service_kept"
	ServiceBusy           Key = "error.service_busy"
	ServiceStartFailed    Key = "error.service_start"
	AppConnectedQuestion  Key = "app.connected_question"
	AppUnknownQuestion    Key = "app.unknown_question"
	AppAutoConnect        Key = "app.auto_connect"
	AppKept               Key = "error.app_kept"
	AppStillConnected     Key = "error.app_still_connected"

	MaskingPlain  Key = "masking.plain"
	MaskingJunk   Key = "masking.junk"
	MaskingQUIC   Key = "masking.quic"
	MaskingTry    Key = "masking.try"
	MaskingUsed   Key = "masking.used"
	ConnectFailed Key = "error.connect"

	AdminNotice   Key = "admin.notice"
	AdminDeclined Key = "error.admin_declined"
	NotInstalled  Key = "error.not_installed"
	Locked        Key = "error.locked"
	DaemonSilent  Key = "error.daemon_silent"

	DNSNotice           Key = "setup.dns"
	TargetQuestion      Key = "setup.target"
	TargetDeclined      Key = "error.target_declined"
	DiscordMissing      Key = "setup.discord_missing"
	SetupStep           Key = "setup.step"
	StepAdmin           Key = "setup.step_admin"
	StepFiles           Key = "setup.step_files"
	StepWiresock        Key = "setup.step_wiresock"
	StepAccount         Key = "setup.step_account"
	StepService         Key = "setup.step_service"
	StepConnect         Key = "setup.step_connect"
	FilesCopying        Key = "setup.files_copying"
	FilesReady          Key = "setup.files_ready"
	WiresockSearching   Key = "setup.wiresock_searching"
	WiresockDownloading Key = "setup.wiresock_downloading"
	WiresockInstalling  Key = "setup.wiresock_installing"
	WiresockInstalled   Key = "setup.wiresock_installed"
	WiresockFound       Key = "setup.wiresock_found"
	AccountChecking     Key = "setup.account_checking"
	AccountOpening      Key = "setup.account_opening"
	AccountOpened       Key = "setup.account_opened"
	AccountKept         Key = "setup.account_kept"
	ServicesInstalling  Key = "setup.services_installing"
	ServicesReady       Key = "setup.services_ready"
	ConnectWaiting      Key = "setup.connect_waiting"
	SetupStopped        Key = "error.setup_stopped"
	ElevatedEnded       Key = "error.elevated_ended"
	Connected           Key = "tunnel.connected"
	ConnectedManual     Key = "tunnel.connected_manual"
	AlreadyConnected    Key = "tunnel.already_connected"
	DiscordWrongAddress Key = "error.discord_dns"
	DiscordUnreachable  Key = "error.discord_unreachable"
	CheckFailed         Key = "error.check"
	TunnelStopped       Key = "tunnel.stopped"
	TunnelStoppedManual Key = "tunnel.stopped_manual"

	StatusConnected    Key = "status.connected"
	StatusNoConnection Key = "status.no_connection"
	StatusOff          Key = "status.off"
	StatusPaused       Key = "status.paused"
	StatusNotInstalled Key = "status.not_installed"

	DoctorOK           Key = "doctor.ok"
	DoctorProblem      Key = "doctor.problem"
	DoctorInfo         Key = "doctor.info"
	DoctorSkipped      Key = "doctor.skipped"
	CheckWiresock      Key = "doctor.wiresock"
	CheckService       Key = "doctor.service"
	CheckDaemon        Key = "doctor.daemon"
	CheckConfig        Key = "doctor.config"
	CheckFolders       Key = "doctor.folders"
	CheckNetworkDNS    Key = "doctor.network_dns"
	CheckWarp          Key = "doctor.warp"
	CheckDiscord       Key = "doctor.discord"
	DoctorFailed       Key = "doctor.failed"
	DoctorVersion      Key = "doctor.version"
	DoctorNoWiresock   Key = "doctor.no_wiresock"
	DoctorRunning      Key = "doctor.running"
	DoctorNoService    Key = "doctor.no_service"
	DoctorOtherService Key = "doctor.other_service"
	DoctorStopped      Key = "doctor.stopped"
	DoctorPaused       Key = "doctor.paused"
	DoctorAppConflict  Key = "doctor.app_conflict"
	DoctorFound        Key = "doctor.found"
	DoctorNoDaemon     Key = "doctor.no_daemon"
	DoctorNoConfig     Key = "doctor.no_config"
	DoctorNoSetup      Key = "doctor.no_setup"
	DoctorNoDiscord    Key = "doctor.no_discord"
	DoctorDNSCorrect   Key = "doctor.dns_correct"
	DoctorDNSWrong     Key = "doctor.dns_wrong"
	DoctorDNSUnknown   Key = "doctor.dns_unknown"
	DoctorTunnelOn     Key = "doctor.tunnel_on"
	DoctorConnected    Key = "doctor.connected"
	DoctorNoWarp       Key = "doctor.no_warp"
	DoctorNeedsService Key = "doctor.needs_service"
	DoctorNeedsWarp    Key = "doctor.needs_warp"

	RemoveQuestion     Key = "remove.question"
	RemoveDeclined     Key = "error.remove_declined"
	RemoveNothing      Key = "remove.nothing"
	UninstallQuestion  Key = "remove.uninstall"
	UninstallFailed    Key = "error.uninstall"
	RemoveOtherService Key = "remove.other_service"
	RemoveDone         Key = "remove.done"

	TrayConnected    Key = "tray.connected"
	TrayNoConnection Key = "tray.no_connection"
	TrayPaused       Key = "tray.paused"
	TrayOff          Key = "tray.off"
	TrayChecking     Key = "tray.checking"
	TrayConnecting   Key = "tray.connecting"
	TrayClosing      Key = "tray.closing"
	TrayStopping     Key = "tray.stopping"
	TraySaving       Key = "tray.saving"
	TrayReconnect    Key = "tray.reconnect"
	TrayDisconnect   Key = "tray.disconnect"
	TrayAutostart    Key = "tray.autostart"
	TrayClose        Key = "tray.close"
	TrayStillOpen    Key = "error.tray_open"
	OpenFromStart    Key = "tray.open_from_start"
	SetupQuestion    Key = "window.setup"
	SetupFinished    Key = "window.setup_done"
	SetupRetry       Key = "window.setup_retry"
	UpdateQuestion   Key = "window.update"
	SetupRunning     Key = "window.setup_running"
	SetupWaiting     Key = "window.setup_waiting"
	SetupFailed      Key = "window.setup_failed"
	ChoiceYes        Key = "window.yes"
	ChoiceNo         Key = "window.no"
	ChoiceOK         Key = "window.ok"
)

var messages = map[Lang]map[Key]string{
	English: {
		HelpIntro:       "wirecord sends only Discord through WARP.",
		HelpUsage:       "Usage: wirecord <command>",
		HelpCommands:    "Commands:",
		CommandSetup:    "install and start the tunnel",
		CommandUp:       "start the tunnel",
		CommandDown:     "stop the tunnel",
		CommandStatus:   "show whether the tunnel is working",
		CommandDoctor:   "find problems and show how to fix them",
		CommandRemove:   "undo what wirecord installed",
		CommandVersion:  "show the version of wirecord",
		CommandHelp:     "show this help",
		ErrorPrefix:     "Error: %s",
		YesNo:           "[y/N]",
		UnknownCommand:  "There is no command named %q. Choose one of the commands below.",
		ExtraArguments:  "%q takes no arguments. Run: wirecord %[1]s",
		TermsQuestion:   "wirecord will open a free Cloudflare WARP account for this computer.\nCloudflare's terms: %s\nDo you accept these terms?",
		TermsDeclined:   "No WARP account was opened because Cloudflare's terms were not accepted. Run the command again to accept them.",
		WarpRejected:    "Cloudflare rejected the WARP request (code %d). Wait a while, then run the command again.",
		WarpUnexpected:  "Cloudflare sent an answer wirecord does not understand. Wait a while, then run the command again. If it keeps happening, look for a newer version of wirecord.",
		WarpOffline:     "Cloudflare could not be reached. Check your internet connection, then run the command again. Details: %s",
		FolderUntrusted: "wirecord did not use the folder %s because someone other than an administrator may have changed it. Check what is in it, delete it, then run the command again.",
		ProfileComma:    "The user folder %s has a comma in its name, and WireSock cannot tunnel such a folder. Use a Windows account whose folder has no comma.",

		WiresockQuestion:      "wirecord needs the WireSock client and will install it with winget.\nWireSock is free only for personal, educational and non-profit use.\nLicense: %s\nDo you accept the license and want to install WireSock?",
		WiresockDeclined:      "WireSock was not installed because its license was not accepted. wirecord cannot work without it. Run the command again to accept it.",
		WingetMissing:         "winget is not available on this computer, so WireSock could not be installed. Download the WireSock Secure Connect SDK from %s and install it, then run wirecord setup again.",
		WiresockInstallFailed: "WireSock could not be installed (winget code 0x%X). Check your internet connection and run the command again, or install the WireSock Secure Connect SDK yourself from %s.",
		ServiceQuestion:       "Another program already uses the WireSock service with this configuration:\n%s\nIf you continue, that program's tunnel stops working. Replace it?",
		ServiceKept:           "The WireSock service of the other program was left as it is, so wirecord could not be set up. Remove that program or run the command again and choose to replace it.",
		ServiceBusy:           "Another WireSock client is running and holds the connection. Close it, then run the command again.",
		ServiceStartFailed:    "The WireSock service did not start. If the WireSock app is connected, disconnect it, then run the command again. Details: %s",
		AppConnectedQuestion:  "The WireSock app is connected, and only one tunnel can work at a time.\nDisconnect the app?",
		AppUnknownQuestion:    "The WireSock app may be connected, and only one tunnel can work at a time.\nDisconnect the app if it is connected?",
		AppAutoConnect:        "The WireSock app was disconnected. Turn off automatic connection in its settings, otherwise wirecord may not start after the next restart.",
		AppKept:               "The WireSock app was left connected, so wirecord's tunnel was not started. Disconnect the app, or run the command again and choose to disconnect it.",
		AppStillConnected:     "The WireSock app did not disconnect. Open the app and disconnect it, then run the command again.",

		MaskingPlain:  "plain WireGuard",
		MaskingJunk:   "extra packets",
		MaskingQUIC:   "extra packets that look like web traffic",
		MaskingTry:    "The connection did not work with this setting: %s. Trying the next one: %s.",
		MaskingUsed:   "This network blocks plain WireGuard, so wirecord now hides the tunnel with this setting: %s. It is also used after a restart.",
		ConnectFailed: "The tunnel could not connect to WARP, so it was stopped. Settings tried: %s. wirecord tries again by itself when a network is connected, and every 30 minutes. Check your internet connection, or run wirecord doctor to find the cause.",

		AdminNotice:   "Windows will now ask for administrator rights. Choose Yes in its window.",
		AdminDeclined: "Administrator rights were not given, so nothing was changed. Run the command again and choose Yes in the Windows window.",
		NotInstalled:  "wirecord is not set up, or its setup is incomplete. Run wirecord setup.",
		Locked:        "Another wirecord command is still running. Wait until it finishes, then run the command again.",
		DaemonSilent:  "The wirecord service did not answer. Run wirecord status to see the tunnel, or wirecord setup to repair the installation.",

		DNSNotice:           "While the tunnel is on, the unencrypted DNS queries of all programs go through Cloudflare WARP. Names of local devices such as a modem, printer or NAS may stop working. You can still reach them by their IP address.",
		TargetQuestion:      "wirecord was not started by the user who is signed in. wirecord will tunnel the Discord of this user: %s\nContinue?",
		TargetDeclined:      "Nothing was changed. Run wirecord setup in a terminal of the user whose Discord should be tunneled.",
		DiscordMissing:      "The Discord app was not found for this user. Setup continues, and Discord is tunneled once you install it.",
		SetupStep:           "[%d/%d] %s",
		StepAdmin:           "Administrator rights",
		StepFiles:           "Program files",
		StepWiresock:        "WireSock",
		StepAccount:         "WARP account",
		StepService:         "Tunnel service",
		StepConnect:         "Connection",
		FilesCopying:        "Copying wirecord to this computer.",
		FilesReady:          "Copied and added to the Start menu.",
		WiresockSearching:   "Looking for WireSock with winget.",
		WiresockDownloading: "Downloading WireSock.",
		WiresockInstalling:  "Installing WireSock.",
		WiresockInstalled:   "WireSock %s was installed.",
		WiresockFound:       "WireSock %s is already installed.",
		AccountChecking:     "Asking Cloudflare for the connection.",
		AccountOpening:      "Opening a new WARP account.",
		AccountOpened:       "A new WARP account was opened.",
		AccountKept:         "The saved WARP account is used.",
		ServicesInstalling:  "Installing the services that run the tunnel.",
		ServicesReady:       "The tunnel service and the wirecord service were installed.",
		ConnectWaiting:      "Starting the tunnel and waiting for WARP to answer.",
		SetupStopped:        "Setup stopped at this step: %s. %s",
		ElevatedEnded:       "The part of wirecord with administrator rights ended unexpectedly (code %d). Open wirecord again.",
		Connected:           "Discord now goes through Cloudflare WARP. The tunnel also starts with the computer.",
		ConnectedManual:     "Discord now goes through Cloudflare WARP. The tunnel does not start with the computer.",
		AlreadyConnected:    "The tunnel is already on and working.",
		DiscordWrongAddress: "The tunnel is connected, but this computer still gets a wrong address for Discord. Another program probably changes DNS answers. Turn off ad blockers and programs that filter DNS, remove discord.com from the hosts file if it is there, then open wirecord again.",
		DiscordUnreachable:  "The tunnel is connected, but Discord does not answer. Check https://discordstatus.com, then run wirecord doctor after a few minutes.",
		CheckFailed:         "The connection could not be checked. Run wirecord setup to repair the installation. Details: %s",
		TunnelStopped:       "The tunnel is off. It starts again with the computer. To start it now, run wirecord up.",
		TunnelStoppedManual: "The tunnel is off. It stays off until you open wirecord or run wirecord up.",

		StatusConnected:    "Connected: Discord goes through Cloudflare WARP.",
		StatusNoConnection: "Not connected: the tunnel service is running, but WARP does not answer. Run wirecord doctor to find the cause.",
		StatusOff:          "Off: the tunnel is not running. Run wirecord up to start it.",
		StatusPaused:       "Paused: WARP cannot be reached on this network, so the tunnel was stopped to keep other programs online. wirecord tries again by itself when a network is connected, and every 30 minutes. To try now, also with settings that hide the tunnel, run wirecord up.",
		StatusNotInstalled: "Not set up: run wirecord setup.",

		DoctorOK:           "OK",
		DoctorProblem:      "PROBLEM",
		DoctorInfo:         "INFO",
		DoctorSkipped:      "SKIPPED",
		CheckWiresock:      "WireSock",
		CheckService:       "Tunnel service",
		CheckDaemon:        "wirecord service",
		CheckConfig:        "Configuration file",
		CheckFolders:       "Discord folders",
		CheckNetworkDNS:    "DNS of the network",
		CheckWarp:          "WARP connection",
		CheckDiscord:       "Discord through the tunnel",
		DoctorFailed:       "This could not be checked. Details: %s",
		DoctorVersion:      "version %s",
		DoctorNoWiresock:   "WireSock is not installed. Run wirecord setup.",
		DoctorRunning:      "running",
		DoctorNoService:    "The service is not installed. Run wirecord setup.",
		DoctorOtherService: "The service belongs to another program that uses this configuration: %s. To use wirecord instead, run wirecord setup.",
		DoctorStopped:      "The service is not running. Run wirecord up.",
		DoctorPaused:       "WARP cannot be reached on this network, so the tunnel is paused to keep other programs online. Check your internet connection, then run wirecord up.",
		DoctorAppConflict:  "The service is not running. The WireSock app is installed, and the service cannot start while the app is connected. Disconnect the app, turn off automatic connection in its settings, then run wirecord up.",
		DoctorFound:        "found",
		DoctorNoDaemon:     "The service is missing or not running. If WARP cannot be reached, no program can open websites by name. Run wirecord setup.",
		DoctorNoConfig:     "The file is missing. Run wirecord setup.",
		DoctorNoSetup:      "wirecord is not set up",
		DoctorNoDiscord:    "The Discord app was not found. It is tunneled once you install it.",
		DoctorDNSCorrect:   "correct address",
		DoctorDNSWrong:     "The network gives a wrong address for discord.com. The tunnel solves this while it is on.",
		DoctorDNSUnknown:   "The answer could not be compared. Check your internet connection.",
		DoctorTunnelOn:     "a tunnel is on and carries the DNS queries",
		DoctorConnected:    "connected",
		DoctorNoWarp:       "WARP does not answer. Check your internet connection, then run wirecord up. It also tries the settings that hide the tunnel.",
		DoctorNeedsService: "the tunnel service is not running",
		DoctorNeedsWarp:    "there is no WARP connection",

		RemoveQuestion:     "This stops the tunnel and deletes wirecord's service, files and the WARP account on this computer. Discord and the WireSock app stay as they are.\nContinue?",
		RemoveDeclined:     "Nothing was removed.",
		RemoveNothing:      "wirecord is not set up on this computer, so there is nothing to remove.",
		UninstallQuestion:  "wirecord installed the WireSock client. Remove it too? The WireSock app stays.",
		UninstallFailed:    "WireSock could not be removed (winget code 0x%X). Remove the WireSock Secure Connect SDK in the Windows settings, then run wirecord remove again.",
		RemoveOtherService: "The WireSock service was left in place because it now belongs to another program: %s",
		RemoveDone:         "wirecord was removed. The WARP account was deleted from this computer, but Cloudflare keeps the record of this device. You can delete the downloaded wirecord.exe yourself.",

		TrayConnected:    "Connected",
		TrayNoConnection: "No connection",
		TrayPaused:       "Paused: WARP cannot be reached, wirecord tries again by itself",
		TrayOff:          "Off",
		TrayChecking:     "Checking the connection",
		TrayConnecting:   "Connecting",
		TrayClosing:      "Closing",
		TrayStopping:     "Disconnecting",
		TraySaving:       "Saving",
		TrayReconnect:    "Reconnect",
		TrayDisconnect:   "Disconnect",
		TrayAutostart:    "Open at startup",
		TrayClose:        "Close",
		OpenFromStart:    "wirecord is set up, but its icon could not be opened from this account. Open wirecord from the Start menu.",
		TrayStillOpen:    "wirecord's icon could not be closed. Choose Close in its menu, also in the Windows sessions of other users, then try again.",
		SetupQuestion:    "Set up wirecord on this computer?",
		SetupFinished:    "wirecord is ready\nDiscord now goes through Cloudflare WARP. You can close wirecord from its icon next to the clock and open it again from the Start menu.\n\nDeleting the downloaded file does not remove wirecord. To remove it, open the installed apps in the Windows settings.",
		SetupRetry:       "To try again, open wirecord again. Finished steps are not repeated.",
		UpdateQuestion:   "Replace the installed wirecord?\nThis file is different from the wirecord on this computer. Your WARP account and settings stay.",
		SetupRunning:     "Setting up wirecord",
		SetupWaiting:     "Your approval is needed",
		SetupFailed:      "Setup is not finished",
		ChoiceYes:        "Yes",
		ChoiceNo:         "No",
		ChoiceOK:         "OK",
	},
	Turkish: {
		HelpIntro:       "wirecord yalnızca Discord'u Cloudflare WARP üzerinden bağlar.",
		HelpUsage:       "Kullanım: wirecord <komut>",
		HelpCommands:    "Komutlar:",
		CommandSetup:    "tüneli kurar ve başlatır",
		CommandUp:       "tüneli başlatır",
		CommandDown:     "tüneli durdurur",
		CommandStatus:   "tünelin çalışıp çalışmadığını gösterir",
		CommandDoctor:   "sorunları bulur ve çözümünü gösterir",
		CommandRemove:   "wirecord'un kurduklarını geri alır",
		CommandVersion:  "wirecord'un sürümünü gösterir",
		CommandHelp:     "bu yardımı gösterir",
		ErrorPrefix:     "Hata: %s",
		YesNo:           "[e/H]",
		UnknownCommand:  "%q adında bir komut yok. Aşağıdaki komutlardan birini seçin.",
		ExtraArguments:  "%q ek bilgi almaz. Şunu çalıştırın: wirecord %[1]s",
		TermsQuestion:   "wirecord bu bilgisayar için ücretsiz bir Cloudflare WARP hesabı açacak.\nCloudflare'ın şartları: %s\nBu şartları kabul ediyor musunuz?",
		TermsDeclined:   "Cloudflare'ın şartları kabul edilmediği için WARP hesabı açılmadı. Kabul etmek için komutu tekrar çalıştırın.",
		WarpRejected:    "Cloudflare, WARP isteğini reddetti (kod %d). Bir süre bekleyip komutu tekrar çalıştırın.",
		WarpUnexpected:  "Cloudflare, wirecord'un anlamadığı bir yanıt gönderdi. Bir süre bekleyip komutu tekrar çalıştırın. Sorun sürerse wirecord'un yeni bir sürümü olup olmadığına bakın.",
		WarpOffline:     "Cloudflare'a ulaşılamadı. İnternet bağlantınızı kontrol edip komutu tekrar çalıştırın. Ayrıntı: %s",
		FolderUntrusted: "%s klasörünü yönetici olmayan biri değiştirmiş olabilir, bu yüzden wirecord onu kullanmadı. İçindekilere bakıp klasörü silin ve komutu tekrar çalıştırın.",
		ProfileComma:    "%s kullanıcı klasörünün adında virgül var ve WireSock böyle bir klasörü tünelleyemiyor. Klasör adında virgül olmayan bir Windows hesabı kullanın.",

		WiresockQuestion:      "wirecord, WireSock istemcisine ihtiyaç duyuyor ve onu winget ile kuracak.\nWireSock yalnızca kişisel, eğitim ve kâr amacı gütmeyen kullanım için ücretsizdir.\nLisans: %s\nLisansı kabul edip WireSock'u kurmak istiyor musunuz?",
		WiresockDeclined:      "Lisansı kabul edilmediği için WireSock kurulmadı. wirecord onsuz çalışamaz. Kabul etmek için komutu tekrar çalıştırın.",
		WingetMissing:         "Bu bilgisayarda winget olmadığı için WireSock kurulamadı. %s adresinden WireSock Secure Connect SDK'yı indirip kurun, ardından wirecord setup komutunu tekrar çalıştırın.",
		WiresockInstallFailed: "WireSock kurulamadı (winget kodu 0x%X). İnternet bağlantınızı kontrol edip komutu tekrar çalıştırın ya da WireSock Secure Connect SDK'yı %s adresinden kendiniz kurun.",
		ServiceQuestion:       "Başka bir program WireSock servisini şu ayarla kullanıyor:\n%s\nDevam ederseniz o programın tüneli çalışmaz. Servis değiştirilsin mi?",
		ServiceKept:           "Diğer programın WireSock servisi olduğu gibi bırakıldı, bu yüzden wirecord kurulamadı. O programı kaldırın ya da komutu tekrar çalıştırıp servisi değiştirmeyi seçin.",
		ServiceBusy:           "Başka bir WireSock istemcisi çalışıyor ve bağlantıyı tutuyor. Onu kapatıp komutu tekrar çalıştırın.",
		ServiceStartFailed:    "WireSock servisi başlamadı. WireSock uygulaması bağlıysa bağlantısını kesip komutu tekrar çalıştırın. Ayrıntı: %s",
		AppConnectedQuestion:  "WireSock uygulaması bağlı ve aynı anda yalnızca bir tünel çalışabilir.\nUygulamanın bağlantısı kesilsin mi?",
		AppUnknownQuestion:    "WireSock uygulaması bağlı olabilir ve aynı anda yalnızca bir tünel çalışabilir.\nBağlıysa uygulamanın bağlantısı kesilsin mi?",
		AppAutoConnect:        "WireSock uygulamasının bağlantısı kesildi. Uygulamanın ayarlarından otomatik bağlanmayı kapatın, yoksa wirecord bir sonraki açılışta başlamayabilir.",
		AppKept:               "WireSock uygulaması bağlı bırakıldı, bu yüzden wirecord'un tüneli başlatılmadı. Uygulamanın bağlantısını kesin ya da komutu tekrar çalıştırıp kesmeyi seçin.",
		AppStillConnected:     "WireSock uygulamasının bağlantısı kesilemedi. Uygulamayı açıp bağlantıyı kesin, ardından komutu tekrar çalıştırın.",

		MaskingPlain:  "sade WireGuard",
		MaskingJunk:   "ek paketler",
		MaskingQUIC:   "web trafiğine benzeyen ek paketler",
		MaskingTry:    "Şu ayarla bağlantı kurulamadı: %s. Sıradaki deneniyor: %s.",
		MaskingUsed:   "Bu ağ sade WireGuard bağlantısını engellediği için wirecord artık tüneli şu ayarla gizliyor: %s. Bilgisayar yeniden başladığında da bu ayar kullanılır.",
		ConnectFailed: "Tünel WARP'a bağlanamadığı için durduruldu. Denenen ayarlar: %s. wirecord yeni bir ağa bağlanınca ve 30 dakikada bir kendiliğinden yeniden dener. İnternet bağlantınızı kontrol edin ya da nedeni bulmak için wirecord doctor komutunu çalıştırın.",

		AdminNotice:   "Windows şimdi yönetici izni isteyecek. Açılan pencerede Evet'i seçin.",
		AdminDeclined: "Yönetici izni verilmediği için hiçbir şey değiştirilmedi. Komutu tekrar çalıştırıp Windows'un açtığı pencerede Evet'i seçin.",
		NotInstalled:  "wirecord kurulu değil ya da kurulumu eksik. wirecord setup komutunu çalıştırın.",
		Locked:        "Başka bir wirecord komutu hâlâ çalışıyor. Bitmesini bekleyip komutu tekrar çalıştırın.",
		DaemonSilent:  "wirecord servisi yanıt vermedi. Tünelin durumunu görmek için wirecord status, kurulumu onarmak için wirecord setup komutunu çalıştırın.",

		DNSNotice:           "Tünel açıkken tüm programların şifrelenmemiş DNS sorguları Cloudflare WARP üzerinden geçer. Modem, yazıcı veya NAS gibi yerel cihazların adları çalışmayabilir. Bu cihazlara IP adresleriyle ulaşabilirsiniz.",
		TargetQuestion:      "wirecord'u başlatan, oturumu açık olan kullanıcı değil. wirecord şu kullanıcının Discord'unu tünelleyecek: %s\nDevam edilsin mi?",
		TargetDeclined:      "Hiçbir şey değiştirilmedi. wirecord setup komutunu, Discord'u tünellenecek kullanıcının terminalinde çalıştırın.",
		DiscordMissing:      "Bu kullanıcıda Discord uygulaması bulunamadı. Kurulum devam ediyor, Discord'u kurduğunuzda tünellenecek.",
		SetupStep:           "[%d/%d] %s",
		StepAdmin:           "Yönetici izni",
		StepFiles:           "Program dosyaları",
		StepWiresock:        "WireSock",
		StepAccount:         "WARP hesabı",
		StepService:         "Tünel servisi",
		StepConnect:         "Bağlantı",
		FilesCopying:        "wirecord bu bilgisayara kopyalanıyor.",
		FilesReady:          "Kopyalandı ve Başlat menüsüne eklendi.",
		WiresockSearching:   "WireSock winget ile aranıyor.",
		WiresockDownloading: "WireSock indiriliyor.",
		WiresockInstalling:  "WireSock kuruluyor.",
		WiresockInstalled:   "WireSock %s kuruldu.",
		WiresockFound:       "WireSock %s zaten kurulu.",
		AccountChecking:     "Bağlantı bilgileri Cloudflare'dan alınıyor.",
		AccountOpening:      "Yeni WARP hesabı açılıyor.",
		AccountOpened:       "Yeni WARP hesabı açıldı.",
		AccountKept:         "Kayıtlı WARP hesabı kullanılıyor.",
		ServicesInstalling:  "Tüneli çalıştıran servisler kuruluyor.",
		ServicesReady:       "Tünel servisi ve wirecord servisi kuruldu.",
		ConnectWaiting:      "Tünel başlatılıyor ve WARP'ın yanıtı bekleniyor.",
		SetupStopped:        "Kurulum şu adımda durdu: %s. %s",
		ElevatedEnded:       "wirecord'un yönetici izniyle çalışan bölümü beklenmedik şekilde kapandı (kod %d). wirecord'u yeniden açın.",
		Connected:           "Discord artık Cloudflare WARP üzerinden bağlanıyor. Tünel bilgisayarla birlikte de başlar.",
		ConnectedManual:     "Discord artık Cloudflare WARP üzerinden bağlanıyor. Tünel bilgisayarla birlikte başlamaz.",
		AlreadyConnected:    "Tünel zaten açık ve çalışıyor.",
		DiscordWrongAddress: "Tünel bağlı, ama bu bilgisayar Discord için hâlâ yanlış adres alıyor. Büyük olasılıkla başka bir program DNS yanıtlarını değiştiriyor. Reklam engelleyen veya DNS filtreleyen programları kapatın, hosts dosyasında discord.com kaydı varsa silin, sonra wirecord'u yeniden açın.",
		DiscordUnreachable:  "Tünel bağlı, ama Discord yanıt vermiyor. https://discordstatus.com adresine bakın, birkaç dakika sonra wirecord doctor komutunu çalıştırın.",
		CheckFailed:         "Bağlantı kontrol edilemedi. Kurulumu onarmak için wirecord setup komutunu çalıştırın. Ayrıntı: %s",
		TunnelStopped:       "Tünel kapalı. Bilgisayar yeniden açıldığında tekrar başlar. Şimdi başlatmak için wirecord up komutunu çalıştırın.",
		TunnelStoppedManual: "Tünel kapalı. wirecord'u açana ya da wirecord up komutunu çalıştırana kadar kapalı kalır.",

		StatusConnected:    "Bağlı: Discord, Cloudflare WARP üzerinden bağlanıyor.",
		StatusNoConnection: "Bağlantı yok: tünel servisi çalışıyor, ama WARP yanıt vermiyor. Nedeni bulmak için wirecord doctor komutunu çalıştırın.",
		StatusOff:          "Kapalı: tünel çalışmıyor. Başlatmak için wirecord up komutunu çalıştırın.",
		StatusPaused:       "Duraklatıldı: bu ağda WARP'a ulaşılamadığı için, diğer programların interneti kesilmesin diye tünel durduruldu. wirecord yeni bir ağa bağlanınca ve 30 dakikada bir kendiliğinden yeniden dener. Şimdi, tüneli gizleyen ayarlarla da denemek için wirecord up komutunu çalıştırın.",
		StatusNotInstalled: "Kurulu değil: wirecord setup komutunu çalıştırın.",

		DoctorOK:           "TAMAM",
		DoctorProblem:      "SORUN",
		DoctorInfo:         "BİLGİ",
		DoctorSkipped:      "ATLANDI",
		CheckWiresock:      "WireSock",
		CheckService:       "Tünel servisi",
		CheckDaemon:        "wirecord servisi",
		CheckConfig:        "Ayar dosyası",
		CheckFolders:       "Discord klasörleri",
		CheckNetworkDNS:    "Ağın DNS yanıtı",
		CheckWarp:          "WARP bağlantısı",
		CheckDiscord:       "Tünelden Discord'a erişim",
		DoctorFailed:       "Kontrol edilemedi. Ayrıntı: %s",
		DoctorVersion:      "sürüm %s",
		DoctorNoWiresock:   "WireSock kurulu değil. wirecord setup komutunu çalıştırın.",
		DoctorRunning:      "çalışıyor",
		DoctorNoService:    "Servis kurulu değil. wirecord setup komutunu çalıştırın.",
		DoctorOtherService: "Servis, şu ayarı kullanan başka bir programa ait: %s. Yerine wirecord'u kullanmak için wirecord setup komutunu çalıştırın.",
		DoctorStopped:      "Servis çalışmıyor. wirecord up komutunu çalıştırın.",
		DoctorPaused:       "Bu ağda WARP'a ulaşılamadığı için, diğer programların interneti kesilmesin diye tünel duraklatıldı. İnternet bağlantınızı kontrol edin, ardından wirecord up komutunu çalıştırın.",
		DoctorAppConflict:  "Servis çalışmıyor. WireSock uygulaması kurulu ve uygulama bağlıyken servis başlayamaz. Uygulamanın bağlantısını kesin, ayarlarından otomatik bağlanmayı kapatın, ardından wirecord up komutunu çalıştırın.",
		DoctorFound:        "var",
		DoctorNoDaemon:     "Servis eksik veya çalışmıyor. WARP'a ulaşılamazsa hiçbir program siteleri adıyla açamaz. wirecord setup komutunu çalıştırın.",
		DoctorNoConfig:     "Dosya yok. wirecord setup komutunu çalıştırın.",
		DoctorNoSetup:      "wirecord kurulu değil",
		DoctorNoDiscord:    "Discord uygulaması bulunamadı. Kurduğunuzda tünellenecek.",
		DoctorDNSCorrect:   "doğru adres",
		DoctorDNSWrong:     "Ağ, discord.com için yanlış adres veriyor. Tünel açıkken bu sorun olmaz.",
		DoctorDNSUnknown:   "Yanıt karşılaştırılamadı. İnternet bağlantınızı kontrol edin.",
		DoctorTunnelOn:     "bir tünel açık ve DNS sorgularını taşıyor",
		DoctorConnected:    "bağlı",
		DoctorNoWarp:       "WARP yanıt vermiyor. İnternet bağlantınızı kontrol edin, ardından wirecord up komutunu çalıştırın. Bu komut tüneli gizleyen ayarları da dener.",
		DoctorNeedsService: "tünel servisi çalışmıyor",
		DoctorNeedsWarp:    "WARP bağlantısı yok",

		RemoveQuestion:     "Bu işlem tüneli durdurur, wirecord'un servisini, dosyalarını ve bu bilgisayardaki WARP hesabını siler. Discord ve WireSock uygulaması olduğu gibi kalır.\nDevam edilsin mi?",
		RemoveDeclined:     "Hiçbir şey kaldırılmadı.",
		RemoveNothing:      "wirecord bu bilgisayarda kurulu değil, kaldırılacak bir şey yok.",
		UninstallQuestion:  "WireSock istemcisini wirecord kurmuştu. O da kaldırılsın mı? WireSock uygulaması kalır.",
		UninstallFailed:    "WireSock kaldırılamadı (winget kodu 0x%X). WireSock Secure Connect SDK'yı Windows ayarlarından kaldırın, ardından wirecord remove komutunu tekrar çalıştırın.",
		RemoveOtherService: "WireSock servisi artık başka bir programa ait olduğu için bırakıldı: %s",
		RemoveDone:         "wirecord kaldırıldı. WARP hesabı bu bilgisayardan silindi, ama Cloudflare bu cihazın kaydını tutmaya devam eder. İndirdiğiniz wirecord.exe dosyasını kendiniz silebilirsiniz.",

		TrayConnected:    "Bağlı",
		TrayNoConnection: "Bağlantı yok",
		TrayPaused:       "Duraklatıldı: WARP'a ulaşılamıyor, kendiliğinden yeniden denenecek",
		TrayOff:          "Kapalı",
		TrayChecking:     "Bağlantı kontrol ediliyor",
		TrayConnecting:   "Bağlanıyor",
		TrayClosing:      "Kapatılıyor",
		TrayStopping:     "Bağlantı kesiliyor",
		TraySaving:       "Kaydediliyor",
		TrayReconnect:    "Yeniden bağlan",
		TrayDisconnect:   "Bağlantıyı kes",
		TrayAutostart:    "Başlangıçta aç",
		TrayClose:        "Kapat",
		OpenFromStart:    "wirecord kuruldu, ama ikonu bu hesaptan açılamadı. wirecord'u Başlat menüsünden açın.",
		TrayStillOpen:    "wirecord'un ikonu kapatılamadı. İkonun menüsünden Kapat'ı seçin, başka kullanıcıların açık Windows oturumlarına da bakın, sonra yeniden deneyin.",
		SetupQuestion:    "wirecord bu bilgisayara kurulsun mu?",
		SetupFinished:    "wirecord hazır\nDiscord artık Cloudflare WARP üzerinden bağlanıyor. wirecord'u saatin yanındaki ikonundan kapatabilir, Başlat menüsünden yeniden açabilirsiniz.\n\nİndirdiğiniz dosyayı silmek wirecord'u kaldırmaz. Kaldırmak için Windows ayarlarındaki yüklü uygulamalar listesini açın.",
		SetupRetry:       "Yeniden denemek için wirecord'u tekrar açın. Tamamlanan adımlar tekrarlanmaz.",
		UpdateQuestion:   "Kurulu wirecord değiştirilsin mi?\nBu dosya, bilgisayardaki wirecord'dan farklı. WARP hesabınız ve ayarlarınız korunur.",
		SetupRunning:     "wirecord kuruluyor",
		SetupWaiting:     "Onayınız gerekiyor",
		SetupFailed:      "Kurulum tamamlanmadı",
		ChoiceYes:        "Evet",
		ChoiceNo:         "Hayır",
		ChoiceOK:         "Tamam",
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

// Text fills in args. An argument that is itself a Key is translated too.
func (l Lang) Text(key Key, args ...any) string {
	text, ok := messages[l][key]
	if !ok {
		return string(key)
	}
	if len(args) == 0 {
		return text
	}
	args = slices.Clone(args)
	for i, arg := range args {
		if name, ok := arg.(Key); ok {
			args[i] = l.Text(name)
		}
	}
	return fmt.Sprintf(text, args...)
}
