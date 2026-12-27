package tray

import (
	"math"
	"sync"
	"time"
	"unsafe"

	"wirecord/internal/dialog"
)

var (
	destroyWindow       = user32.NewProc("DestroyWindow")
	postQuitMessage     = user32.NewProc("PostQuitMessage")
	setWindowPos        = user32.NewProc("SetWindowPos")
	getForegroundWindow = user32.NewProc("GetForegroundWindow")
	flashWindowEx       = user32.NewProc("FlashWindowEx")
	isIconic            = user32.NewProc("IsIconic")
	screenToClient      = user32.NewProc("ScreenToClient")
)

const (
	wmDestroy    = 0x0002
	wmHitTest    = 0x0084
	wmDpiChanged = 0x02E0

	wmAsk = 0x8000 + 4 // From another thread.

	// A window without animations still counts the seconds of a step.
	stillMilliseconds = 500
	// closeTime is longer than the window needs to close.
	closeTime = time.Second
)

// Setup is the window that shows the setup from the first question to the
// result.
type Setup struct {
	handle  uintptr
	choices chan int
	done    chan struct{} // Closed when the window is gone.

	mu   sync.Mutex
	look SetupLook

	// Only for the thread of the window.
	panel   *setupPanel
	surface surface
	stepped time.Time
	timer   uintptr // In milliseconds, or 0 when it is off.
}

// OpenSetup returns nil when the setup has to use the dialogs of Windows: a
// screen reader cannot read this window, and it ignores high contrast.
func OpenSetup(look SetupLook) *Setup {
	const appWindow, systemMenu, minimizeButton = 0x40000, 0x80000, 0x20000
	if needsWindowsMenu() {
		return nil
	}
	s := &Setup{choices: make(chan int, 1), done: make(chan struct{}), look: look}
	opened := false
	err := startWindow("wirecord-setup", appWindow, systemMenu|minimizeButton, s.handleMessage, func(handle uintptr) {
		s.handle = handle
		opened = s.open()
	})
	if err != nil {
		return nil
	}
	if !opened {
		return nil
	}
	return s
}

// Show changes what the window shows.
func (s *Setup) Show(look SetupLook) { s.set(look, wmLook) }

// Ask shows look and waits for one of its choices.
func (s *Setup) Ask(look SetupLook) int {
	s.set(look, wmAsk)
	select {
	case choice := <-s.choices:
		return choice
	case <-s.done:
		return len(look.Choices) - 1
	}
}

func (s *Setup) Close() {
	s.post(wmFinish)
	select {
	case <-s.done:
	case <-time.After(closeTime):
	}
}

func (s *Setup) set(look SetupLook, message uintptr) {
	s.mu.Lock()
	s.look = look
	s.mu.Unlock()
	s.post(message)
}

func (s *Setup) post(message uintptr) { _, _, _ = postMessage.Call(s.handle, message, 0, 0) }

// Called from the thread of the window

func (s *Setup) currentLook() SetupLook {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.look
}

// open shows the window in the middle of the screen that the user works on.
func (s *Setup) open() bool {
	_, free, scale := screenAtCursor()
	width, height := float64(free.right-free.left), float64(free.bottom-free.top)
	// All of the window has to fit, also on a small screen.
	scale = min(scale, height/setupMaxHeight)
	s.panel = newSetupPanel(scale, func(choice int) { s.choices <- choice }, dialog.OpenLink)
	s.panel.still = !hasAnimations()
	s.panel.setLook(s.currentLook())
	size := s.panel.canvas.image.Rect.Size()
	if !s.surface.prepare(size.X, size.Y) {
		_, _, _ = destroyWindow.Call(s.handle)
		return false
	}
	s.stepped = time.Now()
	s.paint(&pixel{
		free.left + int32(math.Round((width-float64(size.X))/2)),
		free.top + int32(math.Round((height-float64(size.Y))/2)),
	})
	// Windows can ignore the first call and use how the process was started.
	const normal = 5
	for range 2 {
		_, _, _ = showWindow.Call(s.handle, normal)
	}
	s.bringToFront()
	s.keepTime()
	return true
}

func (s *Setup) paint(corner *pixel) {
	s.panel.draw()
	s.surface.show(s.handle, s.panel.canvas.image, corner, uint8(255*easeOut(s.panel.reveal)))
}

// keepTime runs the timer only while something moves.
func (s *Setup) keepTime() {
	wanted := uintptr(0)
	if s.panel.moving() {
		wanted = timerMilliseconds
		if s.panel.still {
			wanted = stillMilliseconds
		}
	}
	if wanted == s.timer {
		return
	}
	s.timer = wanted
	if wanted == 0 {
		_, _, _ = killTimer.Call(s.handle, 1)
		return
	}
	s.stepped = time.Now()
	_, _, _ = setTimer.Call(s.handle, 1, wanted, 0)
}

func (s *Setup) handleMessage(handle uintptr, message uint32, wParam, lParam uintptr) uintptr {
	if s.panel == nil {
		result, _, _ := defWindowProc.Call(handle, uintptr(message), wParam, lParam)
		return result
	}
	at := point{float64(int16(lParam)), float64(int16(lParam >> 16))}.times(1 / s.panel.canvas.scale)
	switch message {
	case wmTimer:
	case wmLook:
		s.panel.setLook(s.currentLook())
	case wmAsk:
		s.panel.setLook(s.currentLook())
		s.bringToFront()
	case wmFinish:
		s.panel.close()
	case wmMouseMove:
		watchPointer(handle)
		s.panel.move(at)
	case wmMouseLeave:
		s.panel.leave()
	case wmLeftDown:
		s.panel.press(at)
	case wmLeftUp:
		s.panel.release(at)
	case wmKeyDown:
		if key, ok := setupKeys[wParam]; ok {
			s.panel.typed(key)
		}
	case wmClose:
		s.panel.dismiss()
	case wmHitTest:
		return s.hitTest(lParam)
	case wmSetCursor:
		// The low part is where the pointer is.
		if lParam&0xFFFF == hitClient {
			showPointer(true)
			return 1
		}
		result, _, _ := defWindowProc.Call(handle, uintptr(message), wParam, lParam)
		return result
	case wmDpiChanged:
		s.rescale(float64(wParam&0xFFFF)/96, lParam)
		return 0
	case wmDestroy:
		s.panel = nil
		close(s.done)
		_, _, _ = postQuitMessage.Call(0)
		return 0
	default:
		result, _, _ := defWindowProc.Call(handle, uintptr(message), wParam, lParam)
		return result
	}
	s.update()
	return 0
}

var setupKeys = map[uintptr]key{
	0x26: keyUp, 0x28: keyDown, 0x09: keyDown, // Up, down and tab
	0x25: keyDown, 0x27: keyUp, // Left and right: the first choice is on the right.
	0x0D: keyChoose, 0x20: keyChoose, // Enter and space
	0x1B: keyClose, // Escape
}

func (s *Setup) update() {
	now := time.Now()
	s.panel.step(now.Sub(s.stepped).Seconds())
	s.stepped = now
	if s.panel.gone() {
		_, _, _ = destroyWindow.Call(s.handle)
		return
	}
	s.paint(nil)
	s.keepTime()
}

const (
	hitClient  = 1
	hitCaption = 2
)

// hitTest lets the user move the window with everything that is not a button or
// a link.
func (s *Setup) hitTest(position uintptr) uintptr {
	at := pixel{int32(int16(position)), int32(int16(position >> 16))}
	_, _, _ = screenToClient.Call(s.handle, uintptr(unsafe.Pointer(&at)))
	if s.panel.active(point{float64(at.x), float64(at.y)}.times(1 / s.panel.canvas.scale)) {
		return hitClient
	}
	return hitCaption
}

// rescale is for a window that was moved to a screen with another scale.
func (s *Setup) rescale(scale float64, suggested uintptr) {
	corner := **(**pixel)(unsafe.Pointer(&suggested))
	s.panel.canvas = newCanvas(setupWindowWidth, setupWindowHeight, scale)
	size := s.panel.canvas.image.Rect.Size()
	if s.surface.prepare(size.X, size.Y) {
		s.paint(&corner)
	}
}

// bringToFront is for everything that needs the user. Being topmost for a moment
// puts the window above the others even when Windows does not let it take the
// focus. Then its button in the taskbar flashes too.
func (s *Setup) bringToFront() {
	const (
		noMoveSizeActivate = 0x13
		restore            = 9
		untilFocused       = 0x3 | 0xC
	)
	if minimized, _, _ := isIconic.Call(s.handle); minimized != 0 {
		_, _, _ = showWindow.Call(s.handle, restore)
	}
	_, _, _ = setForegroundWindow.Call(s.handle)
	for _, position := range []uintptr{^uintptr(0), ^uintptr(1)} { // Topmost and not topmost.
		_, _, _ = setWindowPos.Call(s.handle, position, 0, 0, 0, 0, noMoveSizeActivate)
	}
	if front, _, _ := getForegroundWindow.Call(); front == s.handle {
		return
	}
	flash := struct {
		size   uint32
		window uintptr
		flags  uint32
		count  uint32
		time   uint32
	}{window: s.handle, flags: untilFocused}
	flash.size = uint32(unsafe.Sizeof(flash))
	_, _, _ = flashWindowEx.Call(uintptr(unsafe.Pointer(&flash)))
}
