package tray

import (
	_ "embed"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	//go:embed icons/busy.ico
	busyIcon []byte
	//go:embed icons/connected.ico
	connectedIcon []byte
	//go:embed icons/no-connection.ico
	noConnectionIcon []byte
	//go:embed icons/paused.ico
	pausedIcon []byte
	//go:embed icons/off.ico
	offIcon []byte

	icons = map[State][]byte{
		Busy: busyIcon, Connected: connectedIcon, NoConnection: noConnectionIcon, Paused: pausedIcon, Off: offIcon,
	}

	shell32 = windows.NewLazySystemDLL("shell32.dll")

	shellNotifyIcon          = shell32.NewProc("Shell_NotifyIconW")
	registerWindowMessage    = user32.NewProc("RegisterWindowMessageW")
	createIconFromResourceEx = user32.NewProc("CreateIconFromResourceEx")
	getSystemMetrics         = user32.NewProc("GetSystemMetrics")
)

// What the icon reports with wmIcon.
const (
	iconClicked      = wmLeftUp
	iconRightClicked = 0x0205
)

// notifyIconData is NOTIFYICONDATAW.
type notifyIconData struct {
	size            uint32
	window          uintptr
	id, flags       uint32
	message         uint32
	icon            uintptr
	tip             [128]uint16
	state, mask     uint32
	info            [256]uint16
	version         uint32
	title           [64]uint16
	infoFlags       uint32
	guid            windows.GUID
	notificationPic uintptr
}

// trayIcon is the icon next to the clock. Only the thread of the window that
// gets its messages may use it.
type trayIcon struct {
	window   uintptr
	pictures map[State]uintptr
	data     notifyIconData // As it is shown. Its size is 0 before that.
	removed  bool
}

func (i *trayIcon) call(action uintptr, data *notifyIconData) bool {
	ok, _, _ := shellNotifyIcon.Call(action, uintptr(unsafe.Pointer(data)))
	return ok != 0
}

func (i *trayIcon) show(look Look) {
	const message, icon, tip = 0x1, 0x2, 0x4
	data := notifyIconData{window: i.window, id: 1, flags: message | icon | tip, message: wmIcon, icon: i.picture(look.State)}
	data.size = uint32(unsafe.Sizeof(data))
	fill(data.tip[:], "wirecord: "+look.Status)
	i.data = data
	i.put()
}

// put also brings the icon back after the taskbar has started again.
func (i *trayIcon) put() {
	const add, modify = 0, 1
	if i.removed || i.data.size == 0 {
		return
	}
	if !i.call(modify, &i.data) {
		i.call(add, &i.data)
	}
}

func (i *trayIcon) remove() {
	const remove = 2
	if !i.removed && i.data.size != 0 {
		i.call(remove, &i.data)
	}
	i.removed = true
}

// picture keeps the pictures, because Windows does not free them.
func (i *trayIcon) picture(state State) uintptr {
	if picture, ok := i.pictures[state]; ok {
		return picture
	}
	const smallIconWidth, version = 49, 0x30000
	size, _, _ := getSystemMetrics.Call(smallIconWidth)
	image := icoImage(icons[state], int(size))
	if image == nil {
		return 0
	}
	picture, _, _ := createIconFromResourceEx.Call(uintptr(unsafe.Pointer(&image[0])), uintptr(len(image)), 1, version, size, size, 0)
	if i.pictures == nil {
		i.pictures = map[State]uintptr{}
	}
	i.pictures[state] = picture
	return picture
}

// fill cuts off what does not fit and always ends the text with a zero.
func fill(field []uint16, text string) {
	encoded, err := windows.UTF16FromString(text)
	if err != nil {
		return
	}
	copy(field[:len(field)-1], encoded)
}

func taskbarCreated() uint32 {
	name, err := windows.UTF16PtrFromString("TaskbarCreated")
	if err != nil {
		return 0
	}
	message, _, _ := registerWindowMessage.Call(uintptr(unsafe.Pointer(name)))
	return uint32(message)
}
