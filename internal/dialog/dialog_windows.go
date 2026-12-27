package dialog

import (
	"cmp"
	"encoding/binary"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	comctl32 = windows.NewLazySystemDLL("comctl32.dll")
	user32   = windows.NewLazySystemDLL("user32.dll")

	setForegroundWindow      = user32.NewProc("SetForegroundWindow")
	allowSetForegroundWindow = user32.NewProc("AllowSetForegroundWindow")
	setWindowPos             = user32.NewProc("SetWindowPos")
	showWindow               = user32.NewProc("ShowWindow")
	sendMessage              = user32.NewProc("SendMessageW")
)

const (
	title = "wirecord"

	enableHyperlinks = 0x0001
	canBeClosed      = 0x0008
	marquee          = 0x0400
	sizeToContent    = 0x01000000

	yesButton   = 0x02
	noButton    = 0x04
	closeButton = 0x20

	idYes   = 6
	idNo    = 7
	idClose = 8

	warningIcon = 0xFFFF
	infoIcon    = 0xFFFD

	created          = 0
	hyperlinkClicked = 3

	clickButton  = 0x0400 + 102
	setMarquee   = 0x0400 + 107
	setText      = 0x0400 + 108
	enableButton = 0x0400 + 111

	contentText = 0
	headingText = 3
)

// Ask shows a question. No is the default and also what closing the window means.
func Ask(question string) bool {
	return show(window{text: question, buttons: yesButton | noButton, preset: idNo, icon: infoIcon}) == idYes
}

// Info and Fail return when the user has closed the window.
func Info(text string) { show(window{text: text, buttons: closeButton, icon: infoIcon}) }
func Fail(text string) { show(window{text: text, buttons: closeButton, icon: warningIcon}) }

// Progress is a window that shows what is being done. The user cannot close it.
type Progress struct {
	mu     sync.Mutex
	handle uintptr
	ready  chan struct{}
	done   chan struct{}
}

func StartProgress(text string) *Progress {
	p := &Progress{ready: make(chan struct{}), done: make(chan struct{})}
	opened := sync.OnceFunc(func() { close(p.ready) })
	go func() {
		defer close(p.done)
		defer opened() // Also when the window could not be shown.
		show(window{text: text, buttons: closeButton, icon: infoIcon, progress: true, created: func(handle uintptr) {
			p.mu.Lock()
			p.handle = handle
			p.mu.Unlock()
			opened()
		}})
		p.mu.Lock()
		p.handle = 0
		p.mu.Unlock()
	}()
	<-p.ready
	return p
}

func (p *Progress) SetText(text string) {
	var pinner runtime.Pinner
	defer pinner.Unpin()
	heading, content := split(text)
	for part, value := range map[uintptr]string{headingText: heading, contentText: withLinks(content)} {
		p.send(setText, part, address(&pinner, value))
	}
}

func (p *Progress) Close() {
	p.send(enableButton, idClose, 1)
	p.send(clickButton, idClose, 0)
	<-p.done
}

func (p *Progress) send(message, w, l uintptr) {
	p.mu.Lock()
	handle := p.handle
	p.mu.Unlock()
	if handle != 0 {
		_, _, _ = sendMessage.Call(handle, message, w, l)
	}
}

type window struct {
	text     string
	buttons  uint32
	preset   uint32
	icon     uint64
	progress bool
	created  func(handle uintptr)
}

var (
	// Windows can make only a limited number of callbacks, so there is one for
	// all windows. It finds its window by number.
	callback = windows.NewCallback(notify)
	windowMu sync.Mutex
	windowID uintptr
	open     = map[uintptr]window{}
)

// show returns the ID of the button that was clicked.
func show(w window) int32 {
	// The window belongs to the thread that made it.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	windowMu.Lock()
	windowID++
	id := windowID
	open[id] = w
	windowMu.Unlock()
	defer func() {
		windowMu.Lock()
		delete(open, id)
		windowMu.Unlock()
	}()

	heading, content := split(w.text)
	var pinner runtime.Pinner
	defer pinner.Unpin()
	flags := uint32(enableHyperlinks | sizeToContent | canBeClosed)
	if w.progress {
		flags = enableHyperlinks | sizeToContent | marquee
		// Windows crashes when SetText fills a part that the window was opened
		// without.
		heading, content = cmp.Or(heading, " "), cmp.Or(content, " ")
	}
	// TASKDIALOGCONFIG has no padding, so a Go struct cannot describe it.
	var config [160]byte
	put32 := func(offset int, value uint32) { binary.LittleEndian.PutUint32(config[offset:], value) }
	put64 := func(offset int, value uintptr) { binary.LittleEndian.PutUint64(config[offset:], uint64(value)) }
	put32(0, uint32(len(config)))
	put32(20, flags)
	put32(24, w.buttons)
	put64(28, address(&pinner, title))
	put64(36, uintptr(w.icon))
	put64(44, address(&pinner, heading))
	put64(52, address(&pinner, withLinks(content)))
	put32(72, w.preset)
	put64(140, callback)
	put64(148, id)
	var pressed int32
	_, _, _ = comctl32.NewProc("TaskDialogIndirect").Call(uintptr(unsafe.Pointer(&config[0])), uintptr(unsafe.Pointer(&pressed)), 0, 0)
	return pressed
}

// address keeps the text in place until pinner is released, because Go does not
// see that Windows uses it.
func address(pinner *runtime.Pinner, text string) uintptr {
	// A text from outside with a NUL character cannot be shown in full.
	text, _, _ = strings.Cut(text, "\x00")
	pointer, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return 0
	}
	pinner.Pin(pointer)
	return uintptr(unsafe.Pointer(pointer))
}

func notify(handle, notification, _, l, id uintptr) uintptr {
	windowMu.Lock()
	w := open[id]
	windowMu.Unlock()
	switch notification {
	case created:
		bringToFront(handle)
		if w.progress {
			_, _, _ = sendMessage.Call(handle, enableButton, idClose, 0)
			_, _, _ = sendMessage.Call(handle, setMarquee, 1, 0)
		}
		if w.created != nil {
			w.created(handle)
		}
	case hyperlinkClicked:
		OpenLink(windows.UTF16PtrToString(*(**uint16)(unsafe.Pointer(&l))))
	}
	return 0
}

// bringToFront also shows a window whose process was started hidden, like the
// one with administrator rights. Only the second call to ShowWindow ignores how
// the process was started. Being topmost for a moment puts the window above the
// others even when Windows does not let the process take the focus.
func bringToFront(handle uintptr) {
	const (
		normal              = 5
		noMoveSizeActivate  = 0x13
		topmost, notTopmost = ^uintptr(0), ^uintptr(1)
	)
	for range 2 {
		_, _, _ = showWindow.Call(handle, normal)
	}
	_, _, _ = setForegroundWindow.Call(handle)
	// Otherwise the next window of this process would open without the focus,
	// because another program gets it when this window closes.
	_, _, _ = allowSetForegroundWindow.Call(uintptr(windows.GetCurrentProcessId()))
	for _, position := range []uintptr{topmost, notTopmost} {
		_, _, _ = setWindowPos.Call(handle, position, 0, 0, 0, 0, noMoveSizeActivate)
	}
}

// OpenLink lets Explorer open the browser. A browser started from here would
// get the administrator rights of this process.
func OpenLink(address string) {
	if Link.FindString(address) != address {
		return
	}
	if folder, err := windows.GetSystemWindowsDirectory(); err == nil {
		_ = exec.Command(filepath.Join(folder, "explorer.exe"), address).Start()
	}
}
