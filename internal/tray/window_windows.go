package tray

import (
	"math"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shcore   = windows.NewLazySystemDLL("shcore.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	getModuleHandle = kernel32.NewProc("GetModuleHandleW")

	registerClassEx      = user32.NewProc("RegisterClassExW")
	createWindowEx       = user32.NewProc("CreateWindowExW")
	defWindowProc        = user32.NewProc("DefWindowProcW")
	getMessage           = user32.NewProc("GetMessageW")
	translateMessage     = user32.NewProc("TranslateMessage")
	dispatchMessage      = user32.NewProc("DispatchMessageW")
	postMessage          = user32.NewProc("PostMessageW")
	sendMessage          = user32.NewProc("SendMessageW")
	showWindow           = user32.NewProc("ShowWindow")
	setForegroundWindow  = user32.NewProc("SetForegroundWindow")
	setTimer             = user32.NewProc("SetTimer")
	killTimer            = user32.NewProc("KillTimer")
	setCapture           = user32.NewProc("SetCapture")
	releaseCapture       = user32.NewProc("ReleaseCapture")
	loadIcon             = user32.NewProc("LoadIconW")
	loadCursor           = user32.NewProc("LoadCursorW")
	setCursor            = user32.NewProc("SetCursor")
	getCursorPos         = user32.NewProc("GetCursorPos")
	monitorFromPoint     = user32.NewProc("MonitorFromPoint")
	getMonitorInfo       = user32.NewProc("GetMonitorInfoW")
	trackMouseEvent      = user32.NewProc("TrackMouseEvent")
	systemParametersInfo = user32.NewProc("SystemParametersInfoW")
	createPopupMenu      = user32.NewProc("CreatePopupMenu")
	appendMenu           = user32.NewProc("AppendMenuW")
	trackPopupMenu       = user32.NewProc("TrackPopupMenu")
	destroyMenu          = user32.NewProc("DestroyMenu")

	getDpiForMonitor = shcore.NewProc("GetDpiForMonitor")
)

const (
	wmActivate      = 0x0006
	wmClose         = 0x0010
	wmEndSession    = 0x0016
	wmSetCursor     = 0x0020
	wmKeyDown       = 0x0100
	wmTimer         = 0x0113
	wmMouseMove     = 0x0200
	wmLeftDown      = 0x0201
	wmLeftUp        = 0x0202
	wmCaptureChange = 0x0215
	wmMouseLeave    = 0x02A3

	// Messages from other threads.
	wmLook   = 0x8000 + 1
	wmFinish = 0x8000 + 2
	wmIcon   = 0x8000 + 5 // From the icon.

	// The timer can be as fast as Windows allows, which is about 60 times a
	// second.
	timerMilliseconds = 10

	// reopenTime is how long a click on the icon can take. Pressing the button
	// already closes the panel, and releasing it must not open it again.
	reopenTime = 300 * time.Millisecond
	// finishTime is longer than the panel and the icon need to go.
	finishTime = time.Second
	// gap is the distance to the icon and to the edge of the screen in units of
	// the design.
	gap = 10
)

type (
	pixel struct{ x, y int32 }

	rectangle struct{ left, top, right, bottom int32 }

	message struct {
		window  uintptr
		message uint32
		w, l    uintptr
		time    uint32
		at      pixel
	}
)

// window shows the icon and its panel. Everything about them happens on the
// thread that made the window.
type window struct {
	labels Labels
	events chan<- Event
	handle uintptr
	done   chan struct{} // Closed when the panel and the icon are gone for good.

	mu   sync.Mutex
	look Look

	icon           trayIcon
	taskbarCreated uint32 // The message of a taskbar that has just started.

	panel     *panel
	visible   bool
	finishing bool
	lostFocus time.Time
	stepped   time.Time
	corner    pixel
	surface   surface
}

func openWindow(labels Labels, events chan<- Event) (*window, error) {
	const toolWindow, topmost = 0x80, 0x8
	w := &window{labels: labels, events: events, done: make(chan struct{}), taskbarCreated: taskbarCreated()}
	err := startWindow("wirecord-panel", toolWindow|topmost, 0, w.handleMessage, func(handle uintptr) {
		w.handle, w.icon.window = handle, handle
	})
	return w, err
}

// startWindow makes a hidden window without a frame on a thread of its own and
// runs that thread until the window posts a message to quit. created is called
// on it.
func startWindow(class string, extendedStyle, style uintptr,
	procedure func(handle uintptr, message uint32, w, l uintptr) uintptr, created func(handle uintptr)) error {
	result := make(chan error)
	go func() {
		// The window belongs to the thread that made it.
		runtime.LockOSThread()
		handle, err := createWindow(class, extendedStyle, style, procedure)
		if err == nil {
			created(handle)
		}
		result <- err
		if err != nil {
			return
		}
		var m message
		for {
			if result, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0); int32(result) <= 0 {
				return
			}
			_, _, _ = translateMessage.Call(uintptr(unsafe.Pointer(&m)))
			_, _, _ = dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
	return <-result
}

func createWindow(className string, extendedStyle, style uintptr,
	procedure func(handle uintptr, message uint32, w, l uintptr) uintptr) (uintptr, error) {
	const layered, popup = 0x80000, 0x80000000
	name, err := windows.UTF16PtrFromString(className)
	if err != nil {
		return 0, err
	}
	title, err := windows.UTF16PtrFromString("wirecord")
	if err != nil {
		return 0, err
	}
	instance, _, _ := getModuleHandle.Call(0)
	class := struct {
		size, style                        uint32
		procedure                          uintptr
		classExtra, windowExtra            int32
		instance, icon, cursor, background uintptr
		menu, name                         *uint16
		smallIcon                          uintptr
	}{procedure: windows.NewCallback(procedure), instance: instance, icon: programIcon(), name: name}
	class.size = uint32(unsafe.Sizeof(class))
	if atom, _, err := registerClassEx.Call(uintptr(unsafe.Pointer(&class))); atom == 0 {
		return 0, err
	}
	handle, _, err := createWindowEx.Call(layered|extendedStyle, uintptr(unsafe.Pointer(name)),
		uintptr(unsafe.Pointer(title)), popup|style, 0, 0, 0, 0, 0, 0, instance, 0)
	if handle == 0 {
		return 0, err
	}
	return handle, nil
}

// programIcon is the large icon of wirecord.exe.
func programIcon() uintptr {
	// The name that winres/winres.json gives it.
	name, err := windows.UTF16PtrFromString("APP")
	if err != nil {
		return 0
	}
	instance, _, _ := getModuleHandle.Call(0)
	icon, _, _ := loadIcon.Call(instance, uintptr(unsafe.Pointer(name)))
	return icon
}

// Called from other threads

func (w *window) show(look Look) {
	w.mu.Lock()
	w.look = look
	w.mu.Unlock()
	w.post(wmLook)
}

// finish closes the panel and removes the icon for good, and waits until they
// are gone.
func (w *window) finish() {
	w.post(wmFinish)
	select {
	case <-w.done:
	case <-time.After(finishTime):
	}
}

func (w *window) post(message uintptr) { _, _, _ = postMessage.Call(w.handle, message, 0, 0) }

// Called from the thread of the window

func (w *window) handleMessage(handle uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case w.taskbarCreated:
		w.icon.put()
		return 0
	case wmIcon:
		if lParam == iconClicked || lParam == iconRightClicked {
			w.clicked()
		}
		return 0
	case wmEndSession:
		if wParam != 0 {
			w.end()
		}
		return 0
	case wmLook:
		w.icon.show(w.currentLook())
		if w.panel != nil {
			w.panel.setLook(w.currentLook())
			w.update()
		}
		return 0
	case wmFinish:
		w.finishing = true
		if w.panel != nil {
			w.panel.close()
		}
		w.update()
		return 0
	}
	if message == wmClose && !w.visible {
		// Something outside of wirecord asks the program to end.
		w.end()
		return 0
	}
	if !w.visible {
		result, _, _ := defWindowProc.Call(handle, uintptr(message), wParam, lParam)
		return result
	}
	at := point{float64(int16(lParam)), float64(int16(lParam >> 16))}.times(1 / w.panel.canvas.scale)
	switch message {
	case wmTimer:
	case wmMouseMove:
		watchPointer(w.handle)
		w.panel.move(at)
	case wmMouseLeave:
		w.panel.leave()
	case wmLeftDown:
		w.panel.press(at)
		if w.panel.held {
			_, _, _ = setCapture.Call(handle)
		}
	case wmLeftUp:
		w.panel.release(at)
		_, _, _ = releaseCapture.Call()
	case wmCaptureChange:
		w.panel.letGo()
	case wmSetCursor:
		w.showPointer()
		return 1
	case wmKeyDown:
		if key, ok := keys[wParam]; ok {
			w.panel.typed(key)
		}
	case wmActivate:
		if wParam&0xFFFF == 0 {
			w.lostFocus = time.Now()
			w.panel.close()
		}
	case wmClose:
		w.panel.close()
	default:
		result, _, _ := defWindowProc.Call(handle, uintptr(message), wParam, lParam)
		return result
	}
	w.update()
	return 0
}

var keys = map[uintptr]key{
	0x26: keyUp, 0x28: keyDown, 0x09: keyDown, // Tab
	0x0D: keyChoose, 0x20: keyChoose, // Enter and space
	0x1B: keyClose, // Escape
}

func (w *window) currentLook() Look {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.look
}

func (w *window) clicked() {
	switch {
	case w.finishing:
	case w.visible && !w.panel.closed:
		w.panel.close()
		w.update()
	case time.Since(w.lostFocus) < reopenTime:
	case needsWindowsMenu():
		w.showMenu()
	default:
		w.open()
	}
}

func (w *window) open() {
	cursor, free, scale := screenAtCursor()
	if w.panel == nil {
		w.panel = newPanel(w.labels, scale, w.send)
	} else if w.panel.canvas.scale != scale {
		w.panel.canvas = newCanvas(windowWidth, windowHeight, scale)
	}
	size := w.panel.canvas.image.Rect.Size()
	if !w.surface.prepare(size.X, size.Y) {
		return
	}

	var icon float64
	var below bool
	w.corner, icon, below = place(cursor, free, scale)
	w.panel.setLook(w.currentLook())
	w.panel.open(icon, below, !hasAnimations())
	w.visible, w.stepped = true, time.Now()
	w.paint()
	const withoutFocus = 8
	_, _, _ = showWindow.Call(w.handle, withoutFocus)
	_, _, _ = setForegroundWindow.Call(w.handle)
	if !w.panel.still {
		_, _, _ = setTimer.Call(w.handle, 1, timerMilliseconds, 0)
	}
}

// screenAtCursor returns the part of the screen that the taskbar leaves free and
// the scale that the user has chosen for the screen.
func screenAtCursor() (cursor pixel, free rectangle, scale float64) {
	const nearest = 2
	_, _, _ = getCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
	monitor, _, _ := monitorFromPoint.Call(*(*uintptr)(unsafe.Pointer(&cursor)), nearest)
	info := struct {
		size         uint32
		screen, work rectangle
		flags        uint32
	}{}
	info.size = uint32(unsafe.Sizeof(info))
	_, _, _ = getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info)))
	dpi, dpiY := uint32(96), uint32(96)
	_, _, _ = getDpiForMonitor.Call(monitor, 0, uintptr(unsafe.Pointer(&dpi)), uintptr(unsafe.Pointer(&dpiY)))
	return cursor, info.work, float64(dpi) / 96
}

// place puts the window next to the icon and into the part of the screen that
// the taskbar leaves free. icon is where the icon is in the window.
func place(cursor pixel, free rectangle, scale float64) (corner pixel, icon float64, below bool) {
	units := func(value float64) int32 { return int32(math.Round(value * scale)) }
	x := min(max(cursor.x-units(windowWidth/2), free.left+units(gap-margin)), free.right-units(gap-margin+windowWidth))
	below = cursor.y < (free.top+free.bottom)/2
	y := min(cursor.y, free.bottom) - units(gap-margin+windowHeight)
	if below {
		y = max(cursor.y, free.top) + units(gap-margin)
	}
	return pixel{x, y}, float64(cursor.x-x) / scale, below
}

func (w *window) update() {
	if !w.visible {
		if w.finishing {
			w.end()
		}
		return
	}
	now := time.Now()
	w.panel.step(now.Sub(w.stepped).Seconds())
	w.stepped = now
	if !w.panel.gone() {
		w.paint()
		return
	}
	w.visible = false
	_, _, _ = killTimer.Call(w.handle, 1)
	_, _, _ = showWindow.Call(w.handle, 0)
	if w.finishing {
		w.end()
	}
}

// send must not wait, because the app can wait for this thread.
func (w *window) send(event Event) { go func() { w.events <- event }() }

func (w *window) end() {
	w.icon.remove()
	select {
	case <-w.done:
	default:
		close(w.done)
	}
}

func (w *window) paint() {
	w.panel.draw()
	w.surface.show(w.handle, w.panel.canvas.image, &w.corner, 255)
}

func (w *window) showPointer() { showPointer(w.panel.onSwitch()) }

func showPointer(hand bool) {
	const arrow, link = 32512, 32649
	name := uintptr(arrow)
	if hand {
		name = link
	}
	cursor, _, _ := loadCursor.Call(0, name)
	_, _, _ = setCursor.Call(cursor)
}

// watchPointer asks Windows to tell when the pointer leaves the window.
func watchPointer(window uintptr) {
	const leave = 2
	request := struct {
		size, flags uint32
		window      uintptr
		time        uint32
	}{flags: leave, window: window}
	request.size = uint32(unsafe.Sizeof(request))
	_, _, _ = trackMouseEvent.Call(uintptr(unsafe.Pointer(&request)))
}

func hasAnimations() bool {
	const clientAreaAnimation = 0x1042
	on := int32(1)
	_, _, _ = systemParametersInfo.Call(clientAreaAnimation, 0, uintptr(unsafe.Pointer(&on)), 0)
	return on != 0
}

// needsWindowsMenu reports whether the user has a screen reader, which cannot
// read the panel, or colors that the panel would ignore.
func needsWindowsMenu() bool {
	const screenReader, highContrast, isOn = 0x46, 0x42, 1
	var reader int32
	_, _, _ = systemParametersInfo.Call(screenReader, 0, uintptr(unsafe.Pointer(&reader)), 0)
	contrast := struct {
		size, flags uint32
		scheme      *uint16
	}{}
	contrast.size = uint32(unsafe.Sizeof(contrast))
	_, _, _ = systemParametersInfo.Call(highContrast, uintptr(contrast.size), uintptr(unsafe.Pointer(&contrast)), 0)
	return reader != 0 || contrast.flags&isOn != 0
}

// showMenu shows the panel as a menu of Windows.
func (w *window) showMenu() {
	const (
		disabled, checked, separator = 0x3, 0x8, 0x800
		above, returnChoice          = 0x20, 0x100
	)
	menu, _, _ := createPopupMenu.Call()
	if menu == 0 {
		return
	}
	defer func() { _, _, _ = destroyMenu.Call(menu) }()
	look := w.currentLook()
	add := func(id, flags uintptr, text string) {
		if pointer, err := windows.UTF16PtrFromString(text); err == nil {
			_, _, _ = appendMenu.Call(menu, flags, id, uintptr(unsafe.Pointer(pointer)))
		}
	}
	var flags uintptr
	if look.Locked {
		flags = disabled
	}
	add(0, disabled, "wirecord "+w.labels.Version)
	add(0, disabled, look.Status)
	add(0, separator, "")
	if look.Reconnect {
		add(uintptr(Reconnect)+1, flags, w.labels.Reconnect)
	}
	if look.Disconnect {
		add(uintptr(Disconnect)+1, flags, w.labels.Disconnect)
	}
	if look.Update != "" {
		add(uintptr(Update)+1, flags, look.Update)
	}
	if look.Autostart {
		add(uintptr(ToggleAutostart)+1, flags|checked, w.labels.Autostart)
	} else {
		add(uintptr(ToggleAutostart)+1, flags, w.labels.Autostart)
	}
	add(uintptr(Close)+1, flags, w.labels.Close)

	var cursor pixel
	_, _, _ = getCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
	// Otherwise the menu would stay open after a click somewhere else.
	_, _, _ = setForegroundWindow.Call(w.handle)
	choice, _, _ := trackPopupMenu.Call(menu, above|returnChoice, uintptr(cursor.x), uintptr(cursor.y), 0, w.handle, 0)
	if choice != 0 {
		w.send(Event(choice - 1))
	}
}
