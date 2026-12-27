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
	CheckUpdate        Key = "doctor.update"
	DoctorNewVersion   Key = "doctor.new_version"
	DoctorCurrent      Key = "doctor.current"
	DoctorNoAnswer     Key = "doctor.no_answer"
	DoctorLocalBuild   Key = "doctor.local_build"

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
	TrayUpdate       Key = "tray.update"
	UpdateTitle      Key = "tray.update_title"
	UpdateText       Key = "tray.update_text"
	UpdateOpen       Key = "tray.update_open"
	UpdateClose      Key = "tray.update_close"
	PageNotOpened    Key = "error.page_not_opened"
	TrayStillOpen    Key = "error.tray_open"
	OpenFromStart    Key = "tray.open_from_start"
	SetupQuestion    Key = "window.setup"
	SetupFinished    Key = "window.setup_done"
	SetupRetry       Key = "window.setup_retry"
	UpdateQuestion   Key = "window.update"
	NewerQuestion    Key = "window.update_newer"
	OlderQuestion    Key = "window.update_older"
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
		CommandDoctor:   "find problems and tell you how to fix them",
		CommandRemove:   "remove everything wirecord installed",
		CommandVersion:  "show the version",
		CommandHelp:     "show this help",
		ErrorPrefix:     "Error: %s",
		YesNo:           "[y/N]",
		UnknownCommand:  "There is no %q command. These are the ones you can use:",
		ExtraArguments:  "%q doesn't take any arguments. Just run: wirecord %[1]s",
		TermsQuestion:   "wirecord is about to open a free Cloudflare WARP account for this computer.\nCloudflare's terms: %s\nDo you accept them?",
		TermsDeclined:   "You didn't accept Cloudflare's terms, so no WARP account was opened. If you change your mind, try again.",
		WarpRejected:    "Cloudflare turned down the WARP request (code %d). Wait a while and try again.",
		WarpUnexpected:  "Cloudflare sent a reply wirecord can't read. Wait a while and try again. If it keeps happening, check for a newer version of wirecord.",
		WarpOffline:     "Couldn't reach Cloudflare. Check your internet connection and try again. Details: %s",
		FolderUntrusted: "wirecord won't use the folder %s because someone other than an administrator may have changed it. Look at what's inside, delete the folder and try again.",
		ProfileComma:    "There is a comma in the name of the user folder %s, and WireSock can't tunnel a folder like that. You need a Windows account without a comma in its folder name.",

		WiresockQuestion:      "wirecord needs the WireSock client and will install it with winget.\nWireSock is free for personal, educational and non-profit use only.\nLicense: %s\nDo you accept the license and want to install WireSock?",
		WiresockDeclined:      "You didn't accept the WireSock license, so it wasn't installed. wirecord can't work without WireSock. If you change your mind, try again.",
		WingetMissing:         "This computer doesn't have winget, so WireSock couldn't be installed. Download the WireSock Secure Connect SDK from %s, install it, then run wirecord setup again.",
		WiresockInstallFailed: "WireSock couldn't be installed (winget code 0x%X). Check your internet connection and try again, or install the WireSock Secure Connect SDK yourself from %s.",
		ServiceQuestion:       "Another program is already using the WireSock service with this configuration:\n%s\nIf you continue, that program's tunnel will stop working. Replace it?",
		ServiceKept:           "The WireSock service still belongs to the other program, so wirecord couldn't be set up. Remove that program, or try again and choose to replace the service.",
		ServiceBusy:           "Another WireSock client is running and holding the connection. Close it and try again.",
		ServiceStartFailed:    "The WireSock service didn't start. If the WireSock app is connected, disconnect it and try again. Details: %s",
		AppConnectedQuestion:  "The WireSock app is connected, and only one tunnel can run at a time.\nDisconnect the app?",
		AppUnknownQuestion:    "The WireSock app may be connected, and only one tunnel can run at a time.\nDisconnect the app if it is?",
		AppAutoConnect:        "The WireSock app has been disconnected. Turn off automatic connection in its settings, or wirecord may not start after the next restart.",
		AppKept:               "The WireSock app is still connected, so wirecord didn't start its tunnel. Disconnect the app yourself, or try again and let wirecord do it.",
		AppStillConnected:     "The WireSock app wouldn't disconnect. Open it, disconnect it there and try again.",

		MaskingPlain:  "plain WireGuard",
		MaskingJunk:   "extra packets",
		MaskingQUIC:   "extra packets that look like web traffic",
		MaskingTry:    "Couldn't connect with %s. Trying %s.",
		MaskingUsed:   "This network blocks plain WireGuard, so wirecord now hides the tunnel with %s. It will do the same after a restart.",
		ConnectFailed: "The tunnel couldn't connect to WARP, so wirecord stopped it. It tried: %s. It will try again when a network connects, and every 30 minutes. Check your internet connection, or run wirecord doctor to find out why.",

		AdminNotice:   "Windows is about to ask for administrator rights. Choose Yes.",
		AdminDeclined: "wirecord didn't get administrator rights, so nothing was changed. Try again and choose Yes when Windows asks.",
		NotInstalled:  "wirecord isn't set up, or its setup never finished. Run wirecord setup.",
		Locked:        "Another wirecord command is still running. Wait for it to finish and try again.",
		DaemonSilent:  "The wirecord service didn't answer. Run wirecord status to check the tunnel, or wirecord setup to repair the installation.",

		DNSNotice:           "While the tunnel is on, unencrypted DNS queries from every program go through Cloudflare WARP. The names of local devices such as your modem, printer or NAS may stop working. You can still reach them by IP address.",
		TargetQuestion:      "wirecord is running as a different user than the one signed in. It will tunnel Discord for %s.\nContinue?",
		TargetDeclined:      "Nothing was changed. Run wirecord setup in a terminal of the user whose Discord should use the tunnel.",
		DiscordMissing:      "This user doesn't have the Discord app. Setup will carry on, and Discord will use the tunnel once you install it.",
		SetupStep:           "[%d/%d] %s",
		StepAdmin:           "Administrator rights",
		StepFiles:           "Program files",
		StepWiresock:        "WireSock",
		StepAccount:         "WARP account",
		StepService:         "Tunnel service",
		StepConnect:         "Connection",
		FilesCopying:        "Copying wirecord to this computer",
		FilesReady:          "Copied and added to the Start menu",
		WiresockSearching:   "Looking for WireSock with winget",
		WiresockDownloading: "Downloading WireSock",
		WiresockInstalling:  "Installing WireSock",
		WiresockInstalled:   "Installed version %s",
		WiresockFound:       "Version %s was already installed",
		AccountChecking:     "Getting the connection details from Cloudflare",
		AccountOpening:      "Opening a WARP account",
		AccountOpened:       "Opened a new WARP account",
		AccountKept:         "Using your saved WARP account",
		ServicesInstalling:  "Installing the services behind the tunnel",
		ServicesReady:       "Installed the tunnel service and the wirecord service",
		ConnectWaiting:      "Starting the tunnel and waiting for WARP",
		SetupStopped:        "Setup stopped at \"%s\". %s",
		ElevatedEnded:       "The part of wirecord that runs with administrator rights quit unexpectedly (code %d). Open wirecord again.",
		Connected:           "Discord now goes through Cloudflare WARP. The tunnel will also start with your computer.",
		ConnectedManual:     "Discord now goes through Cloudflare WARP. The tunnel won't start with your computer.",
		AlreadyConnected:    "The tunnel is already up and working.",
		DiscordWrongAddress: "The tunnel is connected, but this computer still gets the wrong address for Discord. Another program is probably changing DNS answers. Turn off ad blockers and DNS filters, delete discord.com from the hosts file if it's in there, then open wirecord again.",
		DiscordUnreachable:  "The tunnel is connected, but Discord isn't answering. Check https://discordstatus.com, and run wirecord doctor in a few minutes.",
		CheckFailed:         "Couldn't check the connection. Run wirecord setup to repair the installation. Details: %s",
		TunnelStopped:       "The tunnel is off and will start again with your computer. To start it now, run wirecord up.",
		TunnelStoppedManual: "The tunnel is off and stays off until you open wirecord or run wirecord up.",

		StatusConnected:    "Connected: Discord goes through Cloudflare WARP.",
		StatusNoConnection: "Not connected: the tunnel service is running, but WARP isn't answering. Run wirecord doctor to find out why.",
		StatusOff:          "Off: the tunnel isn't running. Start it with wirecord up.",
		StatusPaused:       "Paused: wirecord can't reach WARP on this network and stopped the tunnel so your other programs stay online. It will try again when a network connects, and every 30 minutes. To try now, including the settings that hide the tunnel, run wirecord up.",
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
		CheckNetworkDNS:    "Network DNS",
		CheckWarp:          "WARP connection",
		CheckDiscord:       "Discord through the tunnel",
		DoctorFailed:       "Couldn't check this. Details: %s",
		DoctorVersion:      "version %s",
		DoctorNoWiresock:   "WireSock isn't installed. Run wirecord setup.",
		DoctorRunning:      "running",
		DoctorNoService:    "The service isn't installed. Run wirecord setup.",
		DoctorOtherService: "The service belongs to another program with this configuration: %s. If you want wirecord to use it instead, run wirecord setup.",
		DoctorStopped:      "The service isn't running. Run wirecord up.",
		DoctorPaused:       "wirecord can't reach WARP on this network and paused the tunnel so your other programs stay online. Check your internet connection, then run wirecord up.",
		DoctorAppConflict:  "The service isn't running. You have the WireSock app, and the service can't start while that app is connected. Disconnect it, turn off automatic connection in its settings, then run wirecord up.",
		DoctorFound:        "found",
		DoctorNoDaemon:     "The service is missing or not running. Without it, no program can open websites by name when WARP is out of reach. Run wirecord setup.",
		DoctorNoConfig:     "The file is missing. Run wirecord setup.",
		DoctorNoSetup:      "wirecord isn't set up",
		DoctorNoDiscord:    "Couldn't find the Discord app. It will use the tunnel once you install it.",
		DoctorDNSCorrect:   "correct address",
		DoctorDNSWrong:     "This network gives the wrong address for discord.com. That doesn't matter while the tunnel is on.",
		DoctorDNSUnknown:   "Couldn't compare the answer. Check your internet connection.",
		DoctorTunnelOn:     "a tunnel is on and handles DNS",
		DoctorConnected:    "connected",
		DoctorNoWarp:       "WARP isn't answering. Check your internet connection, then run wirecord up, which also tries the settings that hide the tunnel.",
		DoctorNeedsService: "the tunnel service isn't running",
		DoctorNeedsWarp:    "no WARP connection",
		CheckUpdate:        "wirecord version",
		DoctorNewVersion:   "Version %s is out and you have %s. Download it from %s",
		DoctorCurrent:      "%s, the latest one",
		DoctorNoAnswer:     "You have %s. Couldn't find out whether there is a newer one.",
		DoctorLocalBuild:   "you built this wirecord yourself, so it has no version number",

		RemoveQuestion:     "This stops the tunnel and deletes wirecord's service, its files and the WARP account on this computer. Discord and the WireSock app stay.\nContinue?",
		RemoveDeclined:     "Nothing was removed.",
		RemoveNothing:      "wirecord isn't set up on this computer, so there's nothing to remove.",
		UninstallQuestion:  "wirecord installed the WireSock client. Remove that too? The WireSock app stays.",
		UninstallFailed:    "WireSock couldn't be removed (winget code 0x%X). Remove the WireSock Secure Connect SDK in Windows settings, then run wirecord remove again.",
		RemoveOtherService: "The WireSock service now belongs to another program, so wirecord left it alone: %s",
		RemoveDone:         "wirecord is gone, and so is the WARP account on this computer. Cloudflare still keeps its record of this device. You can delete the wirecord.exe you downloaded.",

		TrayConnected:    "Connected",
		TrayNoConnection: "No connection",
		TrayPaused:       "Paused: can't reach WARP, wirecord will keep trying",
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
		TrayUpdate:       "Get version %s",
		UpdateTitle:      "wirecord %s is out",
		UpdateText:       "You'll also find the download page in wirecord's menu.",
		UpdateOpen:       "Open download page",
		UpdateClose:      "Close",
		PageNotOpened:    "Couldn't open your browser. You can download the new version from %s",
		OpenFromStart:    "wirecord is set up, but this account couldn't open its icon. Open wirecord from the Start menu.",
		TrayStillOpen:    "Couldn't close wirecord's icon. Choose Close in its menu and try again. If other users are signed in to Windows, check their sessions too.",
		SetupQuestion:    "Set up wirecord on this computer?",
		SetupFinished:    "wirecord is ready\nDiscord now goes through Cloudflare WARP. You can close wirecord from its icon next to the clock and open it again from the Start menu.\n\nDeleting the file you downloaded won't remove wirecord. To do that, go to the installed apps in Windows settings.",
		SetupRetry:       "To try again, reopen wirecord. It won't repeat the steps that are done.",
		NewerQuestion:    "Update wirecord to %s?\nYou have version %s now. You'll keep your WARP account and settings.",
		OlderQuestion:    "Go back to wirecord %s?\nThis file is older than the version on your computer, which is %s. You'll keep your WARP account and settings.",
		UpdateQuestion:   "Replace the installed wirecord?\nThis file is different from the wirecord on your computer. You'll keep your WARP account and settings.",
		SetupRunning:     "Setting up wirecord",
		SetupWaiting:     "wirecord needs your OK",
		SetupFailed:      "Setup didn't finish",
		ChoiceYes:        "Yes",
		ChoiceNo:         "No",
		ChoiceOK:         "OK",
	},
	Turkish: {
		HelpIntro:       "wirecord yalnızca Discord'u Cloudflare WARP'tan geçirir.",
		HelpUsage:       "Kullanım: wirecord <komut>",
		HelpCommands:    "Komutlar:",
		CommandSetup:    "tüneli kurar ve başlatır",
		CommandUp:       "tüneli başlatır",
		CommandDown:     "tüneli durdurur",
		CommandStatus:   "tünelin çalışıp çalışmadığını gösterir",
		CommandDoctor:   "sorunları bulur, nasıl çözeceğinizi söyler",
		CommandRemove:   "wirecord'un kurduğu her şeyi kaldırır",
		CommandVersion:  "sürümü gösterir",
		CommandHelp:     "bu yardımı gösterir",
		ErrorPrefix:     "Hata: %s",
		YesNo:           "[e/H]",
		UnknownCommand:  "%q diye bir komut yok. Kullanabileceğiniz komutlar:",
		ExtraArguments:  "%q komutunun yanına bir şey yazılmaz. Şöyle çalıştırın: wirecord %[1]s",
		TermsQuestion:   "wirecord bu bilgisayar için ücretsiz bir Cloudflare WARP hesabı açacak.\nCloudflare'ın şartları: %s\nŞartları kabul ediyor musunuz?",
		TermsDeclined:   "Cloudflare'ın şartlarını kabul etmediğiniz için WARP hesabı açılmadı. Fikriniz değişirse yeniden deneyin.",
		WarpRejected:    "Cloudflare WARP isteğini geri çevirdi (kod %d). Biraz bekleyip yeniden deneyin.",
		WarpUnexpected:  "Cloudflare'dan wirecord'un çözemediği bir yanıt geldi. Biraz bekleyip yeniden deneyin. Hep aynı şey oluyorsa wirecord'un yeni sürümü çıkmış mı diye bakın.",
		WarpOffline:     "Cloudflare'a ulaşılamadı. İnternetinizi kontrol edip yeniden deneyin. Ayrıntı: %s",
		FolderUntrusted: "wirecord %s klasörünü kullanmadı, çünkü yönetici olmayan biri onu değiştirmiş olabilir. İçinde ne olduğuna bakın, klasörü silin ve yeniden deneyin.",
		ProfileComma:    "%s kullanıcı klasörünün adında virgül var, WireSock böyle klasörleri tünelleyemiyor. Klasör adında virgül olmayan bir Windows hesabı kullanmanız gerekiyor.",

		WiresockQuestion:      "wirecord'un çalışması için WireSock istemcisi gerekiyor, winget ile kurulacak.\nWireSock yalnızca kişisel kullanımda, eğitimde ve kâr amacı gütmeyen işlerde ücretsiz.\nLisans: %s\nLisansı kabul edip WireSock'u kurmak istiyor musunuz?",
		WiresockDeclined:      "Lisansını kabul etmediğiniz için WireSock kurulmadı. wirecord WireSock olmadan çalışmaz. Fikriniz değişirse yeniden deneyin.",
		WingetMissing:         "Bu bilgisayarda winget yok, o yüzden WireSock kurulamadı. WireSock Secure Connect SDK'yı %s adresinden indirip kurun, sonra wirecord setup komutunu yeniden çalıştırın.",
		WiresockInstallFailed: "WireSock kurulamadı (winget kodu 0x%X). İnternetinizi kontrol edip yeniden deneyin ya da WireSock Secure Connect SDK'yı %s adresinden kendiniz kurun.",
		ServiceQuestion:       "WireSock servisini başka bir program kullanıyor, ayarı şu:\n%s\nDevam ederseniz o programın tüneli çalışmaz olur. Servis wirecord'a geçsin mi?",
		ServiceKept:           "WireSock servisi diğer programda kaldı, o yüzden wirecord kurulamadı. O programı kaldırın ya da yeniden deneyip servisin wirecord'a geçmesine izin verin.",
		ServiceBusy:           "Başka bir WireSock istemcisi açık ve bağlantıyı tutuyor. Onu kapatıp yeniden deneyin.",
		ServiceStartFailed:    "WireSock servisi başlamadı. WireSock uygulaması bağlıysa bağlantısını kesip yeniden deneyin. Ayrıntı: %s",
		AppConnectedQuestion:  "WireSock uygulaması bağlı. Aynı anda tek tünel çalışabiliyor.\nUygulamanın bağlantısı kesilsin mi?",
		AppUnknownQuestion:    "WireSock uygulaması bağlı olabilir. Aynı anda tek tünel çalışabiliyor.\nBağlıysa bağlantısı kesilsin mi?",
		AppAutoConnect:        "WireSock uygulamasının bağlantısı kesildi. Uygulamanın ayarlarından otomatik bağlanmayı da kapatın, yoksa bilgisayar yeniden açıldığında wirecord başlamayabilir.",
		AppKept:               "WireSock uygulaması hâlâ bağlı, o yüzden wirecord tüneli başlatmadı. Uygulamanın bağlantısını kendiniz kesin ya da yeniden deneyip wirecord'un kesmesine izin verin.",
		AppStillConnected:     "WireSock uygulamasının bağlantısı kesilemedi. Uygulamayı açıp oradan kesin, sonra yeniden deneyin.",

		MaskingPlain:  "sade WireGuard",
		MaskingJunk:   "ek paketler",
		MaskingQUIC:   "web trafiğine benzeyen ek paketler",
		MaskingTry:    "Bağlantı %s ile kurulamadı, %s deneniyor.",
		MaskingUsed:   "Bu ağ sade WireGuard'ı engelliyor, wirecord da artık tüneli şöyle gizliyor: %s. Bilgisayarı yeniden başlatsanız da böyle devam eder.",
		ConnectFailed: "Tünel WARP'a bağlanamadı ve durduruldu. Denenenler: %s. Yeni bir ağa bağlandığınızda ve 30 dakikada bir wirecord kendisi yeniden dener. İnternetinizi kontrol edin ya da nedenini görmek için wirecord doctor komutunu çalıştırın.",

		AdminNotice:   "Windows birazdan yönetici izni isteyecek, Evet'i seçin.",
		AdminDeclined: "Yönetici izni vermediğiniz için hiçbir şey değişmedi. Yeniden deneyin ve Windows sorduğunda Evet'i seçin.",
		NotInstalled:  "wirecord kurulu değil ya da kurulum yarım kalmış. wirecord setup komutunu çalıştırın.",
		Locked:        "Başka bir wirecord komutu hâlâ çalışıyor. Bitmesini bekleyip yeniden deneyin.",
		DaemonSilent:  "wirecord servisi yanıt vermedi. Tünelin durumuna wirecord status ile bakabilir, kurulumu wirecord setup ile onarabilirsiniz.",

		DNSNotice:           "Tünel açıkken bütün programların şifresiz DNS sorguları Cloudflare WARP'tan geçer. Modem, yazıcı, NAS gibi yerel cihazların adları çalışmayabilir, IP adresleri çalışmaya devam eder.",
		TargetQuestion:      "wirecord, oturumu açık olandan farklı bir kullanıcıyla çalışıyor. Discord'u tünellenecek kullanıcı: %s\nDevam edilsin mi?",
		TargetDeclined:      "Hiçbir şey değişmedi. wirecord setup komutunu, Discord'unu tünellemek istediğiniz kullanıcının terminalinde çalıştırın.",
		DiscordMissing:      "Bu kullanıcıda Discord uygulaması yok. Kurulum devam ediyor, Discord'u ne zaman kurarsanız tüneli kullanmaya başlar.",
		SetupStep:           "[%d/%d] %s",
		StepAdmin:           "Yönetici izni",
		StepFiles:           "Program dosyaları",
		StepWiresock:        "WireSock",
		StepAccount:         "WARP hesabı",
		StepService:         "Tünel servisi",
		StepConnect:         "Bağlantı",
		FilesCopying:        "wirecord bilgisayara kopyalanıyor",
		FilesReady:          "Kopyalandı, Başlat menüsüne eklendi",
		WiresockSearching:   "winget ile aranıyor",
		WiresockDownloading: "İndiriliyor",
		WiresockInstalling:  "Kuruluyor",
		WiresockInstalled:   "%s sürümü kuruldu",
		WiresockFound:       "%s sürümü zaten kuruluydu",
		AccountChecking:     "Bağlantı bilgileri Cloudflare'dan alınıyor",
		AccountOpening:      "Hesap açılıyor",
		AccountOpened:       "Yeni hesap açıldı",
		AccountKept:         "Kayıtlı hesabınız kullanılıyor",
		ServicesInstalling:  "Tünelin servisleri kuruluyor",
		ServicesReady:       "Tünel servisi ve wirecord servisi kuruldu",
		ConnectWaiting:      "Tünel başlatılıyor, WARP'tan yanıt bekleniyor",
		SetupStopped:        "Kurulum \"%s\" adımında durdu. %s",
		ElevatedEnded:       "wirecord'un yönetici izniyle çalışan kısmı beklenmedik şekilde kapandı (kod %d). wirecord'u yeniden açın.",
		Connected:           "Discord artık Cloudflare WARP'tan geçiyor. Bilgisayarı açtığınızda tünel de başlar.",
		ConnectedManual:     "Discord artık Cloudflare WARP'tan geçiyor. Bilgisayarı açtığınızda tünel kendiliğinden başlamaz.",
		AlreadyConnected:    "Tünel zaten açık ve çalışıyor.",
		DiscordWrongAddress: "Tünel bağlı ama bu bilgisayar Discord için hâlâ yanlış adres alıyor. Büyük ihtimalle başka bir program DNS yanıtlarını değiştiriyor. Reklam engelleyicileri ve DNS filtrelerini kapatın, hosts dosyasında discord.com varsa silin, sonra wirecord'u yeniden açın.",
		DiscordUnreachable:  "Tünel bağlı ama Discord yanıt vermiyor. https://discordstatus.com adresine bakın, birkaç dakika sonra da wirecord doctor komutunu çalıştırın.",
		CheckFailed:         "Bağlantı kontrol edilemedi. Kurulumu wirecord setup ile onarın. Ayrıntı: %s",
		TunnelStopped:       "Tünel kapalı. Bilgisayarı yeniden açtığınızda başlar. Hemen başlatmak için wirecord up komutunu çalıştırın.",
		TunnelStoppedManual: "Tünel kapalı. Siz wirecord'u açana ya da wirecord up komutunu çalıştırana kadar da kapalı kalır.",

		StatusConnected:    "Bağlı: Discord, Cloudflare WARP'tan geçiyor.",
		StatusNoConnection: "Bağlantı yok: tünel servisi çalışıyor ama WARP yanıt vermiyor. Nedenini görmek için wirecord doctor komutunu çalıştırın.",
		StatusOff:          "Kapalı: tünel çalışmıyor. Başlatmak için wirecord up komutunu çalıştırın.",
		StatusPaused:       "Duraklatıldı: bu ağda WARP'a ulaşılamıyor. Diğer programlar internetsiz kalmasın diye tünel durduruldu. Yeni bir ağa bağlandığınızda ve 30 dakikada bir wirecord kendisi yeniden dener. Beklemek istemezseniz wirecord up komutunu çalıştırın, tüneli gizleyen ayarları da dener.",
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
		CheckNetworkDNS:    "Ağın DNS'i",
		CheckWarp:          "WARP bağlantısı",
		CheckDiscord:       "Tünelden Discord",
		DoctorFailed:       "Kontrol edilemedi. Ayrıntı: %s",
		DoctorVersion:      "sürüm %s",
		DoctorNoWiresock:   "WireSock kurulu değil. wirecord setup komutunu çalıştırın.",
		DoctorRunning:      "çalışıyor",
		DoctorNoService:    "Servis kurulu değil. wirecord setup komutunu çalıştırın.",
		DoctorOtherService: "Servisi başka bir program kullanıyor, ayarı şu: %s. Servis wirecord'a geçsin istiyorsanız wirecord setup komutunu çalıştırın.",
		DoctorStopped:      "Servis çalışmıyor. wirecord up komutunu çalıştırın.",
		DoctorPaused:       "Bu ağda WARP'a ulaşılamıyor. Diğer programlar internetsiz kalmasın diye tünel duraklatıldı. İnternetinizi kontrol edin, sonra wirecord up komutunu çalıştırın.",
		DoctorAppConflict:  "Servis çalışmıyor. Bilgisayarda WireSock uygulaması var, o bağlıyken servis başlayamaz. Uygulamanın bağlantısını kesin, ayarlarından otomatik bağlanmayı kapatın, sonra wirecord up komutunu çalıştırın.",
		DoctorFound:        "var",
		DoctorNoDaemon:     "Servis yok ya da çalışmıyor. Bu durumda WARP'a ulaşılamazsa hiçbir program siteleri adıyla açamaz. wirecord setup komutunu çalıştırın.",
		DoctorNoConfig:     "Dosya yok. wirecord setup komutunu çalıştırın.",
		DoctorNoSetup:      "wirecord kurulu değil",
		DoctorNoDiscord:    "Discord uygulaması bulunamadı. Kurduğunuzda tüneli kullanmaya başlar.",
		DoctorDNSCorrect:   "doğru adres",
		DoctorDNSWrong:     "Bu ağ discord.com için yanlış adres veriyor. Tünel açıkken sorun olmaz.",
		DoctorDNSUnknown:   "Yanıt karşılaştırılamadı. İnternetinizi kontrol edin.",
		DoctorTunnelOn:     "açık bir tünel var, DNS sorguları ondan geçiyor",
		DoctorConnected:    "bağlı",
		DoctorNoWarp:       "WARP yanıt vermiyor. İnternetinizi kontrol edin, sonra wirecord up komutunu çalıştırın. Bu komut tüneli gizleyen ayarları da dener.",
		DoctorNeedsService: "tünel servisi çalışmıyor",
		DoctorNeedsWarp:    "WARP bağlantısı yok",
		CheckUpdate:        "wirecord sürümü",
		DoctorNewVersion:   "%s sürümü yayımlandı, sizdeki %s. Şu adresten indirebilirsiniz: %s",
		DoctorCurrent:      "%s, en yenisi",
		DoctorNoAnswer:     "Sizdeki sürüm %s. Daha yenisi olup olmadığı öğrenilemedi.",
		DoctorLocalBuild:   "bu wirecord'u kendiniz derlediniz, sürüm numarası yok",

		RemoveQuestion:     "Tünel durdurulacak. wirecord'un servisi, dosyaları ve bu bilgisayardaki WARP hesabı silinecek. Discord'a ve WireSock uygulamasına dokunulmayacak.\nDevam edilsin mi?",
		RemoveDeclined:     "Hiçbir şey kaldırılmadı.",
		RemoveNothing:      "wirecord bu bilgisayarda kurulu değil, kaldıracak bir şey yok.",
		UninstallQuestion:  "WireSock istemcisini de wirecord kurmuştu. O da kaldırılsın mı? WireSock uygulaması kalır.",
		UninstallFailed:    "WireSock kaldırılamadı (winget kodu 0x%X). WireSock Secure Connect SDK'yı Windows ayarlarından kaldırın, sonra wirecord remove komutunu yeniden çalıştırın.",
		RemoveOtherService: "WireSock servisini artık başka bir program kullanıyor, o yüzden dokunulmadı: %s",
		RemoveDone:         "wirecord kaldırıldı, bu bilgisayardaki WARP hesabı da silindi. Cloudflare bu cihazın kaydını tutmaya devam eder. İndirdiğiniz wirecord.exe dosyasını silebilirsiniz.",

		TrayConnected:    "Bağlı",
		TrayNoConnection: "Bağlantı yok",
		TrayPaused:       "Duraklatıldı: WARP'a ulaşılamıyor, wirecord yeniden deneyecek",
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
		TrayUpdate:       "%s sürümünü indir",
		UpdateTitle:      "wirecord %s yayımlandı",
		UpdateText:       "İndirme sayfasına wirecord'un menüsünden de ulaşabilirsiniz.",
		UpdateOpen:       "İndirme sayfasını aç",
		UpdateClose:      "Kapat",
		PageNotOpened:    "Tarayıcınız açılamadı. Yeni sürümü şu adresten indirebilirsiniz: %s",
		OpenFromStart:    "wirecord kuruldu ama ikonu bu hesaptan açılamadı. wirecord'u Başlat menüsünden açın.",
		TrayStillOpen:    "wirecord'un ikonu kapatılamadı. İkonun menüsünden Kapat'ı seçip yeniden deneyin. Windows'ta oturumu açık başka kullanıcılar varsa onlarınkine de bakın.",
		SetupQuestion:    "wirecord bu bilgisayara kurulsun mu?",
		SetupFinished:    "wirecord hazır\nDiscord artık Cloudflare WARP'tan geçiyor. wirecord'u saatin yanındaki ikondan kapatabilir, Başlat menüsünden yeniden açabilirsiniz.\n\nİndirdiğiniz dosyayı silmek wirecord'u kaldırmaz. Kaldırmak isterseniz Windows ayarlarındaki yüklü uygulamalara bakın.",
		SetupRetry:       "Yeniden denemek için wirecord'u tekrar açın. Biten adımlar tekrarlanmaz.",
		NewerQuestion:    "wirecord %s sürümüne güncellensin mi?\nŞu an %s sürümünü kullanıyorsunuz. WARP hesabınız ve ayarlarınız kalır.",
		OlderQuestion:    "wirecord %s sürümüne dönülsün mü?\nBu dosya, bilgisayarınızdaki %s sürümünden daha eski. WARP hesabınız ve ayarlarınız kalır.",
		UpdateQuestion:   "Kurulu wirecord değiştirilsin mi?\nBu dosya bilgisayarınızdaki wirecord'dan farklı. WARP hesabınız ve ayarlarınız kalır.",
		SetupRunning:     "wirecord kuruluyor",
		SetupWaiting:     "Onayınız gerekiyor",
		SetupFailed:      "Kurulum yarım kaldı",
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
