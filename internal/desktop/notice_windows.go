package desktop

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// appID is how Windows knows whose notification it is. The shortcut in the
// Start menu has it too, and gives the notification its name and icon.
var appID = "wirecord"

var (
	combase                = windows.NewLazySystemDLL("combase.dll")
	roGetActivationFactory = combase.NewProc("RoGetActivationFactory")
	roActivateInstance     = combase.NewProc("RoActivateInstance")
	windowsCreateString    = combase.NewProc("WindowsCreateString")
	windowsDeleteString    = combase.NewProc("WindowsDeleteString")

	toastManagerID  = windows.GUID{Data1: 0x50AC103F, Data2: 0xD235, Data3: 0x4598, Data4: [8]byte{0xBB, 0xEF, 0x98, 0xFE, 0x4D, 0x1A, 0x3A, 0xD4}}
	toastManager2ID = windows.GUID{Data1: 0x7AB93C52, Data2: 0x0E48, Data3: 0x4750, Data4: [8]byte{0xBA, 0x9D, 0x1A, 0x41, 0x13, 0x98, 0x18, 0x47}}
	toastFactoryID  = windows.GUID{Data1: 0x04124B20, Data2: 0x82C6, Data3: 0x4229, Data4: [8]byte{0xB1, 0x09, 0xFD, 0x9E, 0xD4, 0x66, 0x2B, 0x53}}
	xmlDocumentID   = windows.GUID{Data1: 0xF7F3A506, Data2: 0x1E87, Data3: 0x42D6, Data4: [8]byte{0xBC, 0xFB, 0xB8, 0xC8, 0x09, 0xFA, 0x54, 0x94}}
	xmlDocumentIOID = windows.GUID{Data1: 0x6CD0E74E, Data2: 0xEE65, Data3: 0x4489, Data4: [8]byte{0x9E, 0xBF, 0xCA, 0x43, 0xE8, 0x7B, 0xA6, 0x37}}
)

// The positions of the methods in their interfaces.
const (
	createNotifierWithID = 7  // IToastNotificationManagerStatics
	getHistory           = 6  // IToastNotificationManagerStatics2
	clearWithID          = 12 // IToastNotificationHistory
	createNotification   = 6  // IToastNotificationFactory
	showToast            = 6  // IToastNotifier
	loadXML              = 6  // IXmlDocumentIO
)

// Show takes the place of an earlier notice. Windows decides whether the user
// sees it at once, for example while a game fills the screen.
func (n Notice) Show() error {
	CloseNotice()
	return withCOM(func() error {
		document, err := n.document()
		if err != nil {
			return err
		}
		defer document.release()
		manager, err := factory("Windows.UI.Notifications.ToastNotificationManager", &toastManagerID)
		if err != nil {
			return err
		}
		defer manager.release()
		id, err := newText(appID)
		if err != nil {
			return err
		}
		defer id.free()
		var notifier *object
		if err := manager.call(createNotifierWithID, uintptr(id), uintptr(unsafe.Pointer(&notifier))); err != nil {
			return err
		}
		defer notifier.release()
		toasts, err := factory("Windows.UI.Notifications.ToastNotification", &toastFactoryID)
		if err != nil {
			return err
		}
		defer toasts.release()
		var toast *object
		if err := toasts.call(createNotification, uintptr(unsafe.Pointer(document)), uintptr(unsafe.Pointer(&toast))); err != nil {
			return err
		}
		defer toast.release()
		return notifier.call(showToast, uintptr(unsafe.Pointer(toast)))
	})
}

// CloseNotice also takes the notice out of the notification center. Without a
// notice there is nothing to do, so it reports no error.
func CloseNotice() {
	_ = withCOM(func() error {
		manager, err := factory("Windows.UI.Notifications.ToastNotificationManager", &toastManager2ID)
		if err != nil {
			return err
		}
		defer manager.release()
		var history *object
		if err := manager.call(getHistory, uintptr(unsafe.Pointer(&history))); err != nil {
			return err
		}
		defer history.release()
		id, err := newText(appID)
		if err != nil {
			return err
		}
		defer id.free()
		return history.call(clearWithID, uintptr(id))
	})
}

func (n Notice) document() (*object, error) {
	class, err := newText("Windows.Data.Xml.Dom.XmlDocument")
	if err != nil {
		return nil, err
	}
	defer class.free()
	var instance *object
	if result, _, _ := roActivateInstance.Call(uintptr(class), uintptr(unsafe.Pointer(&instance))); int32(result) < 0 {
		return nil, windows.Errno(uint32(result))
	}
	defer instance.release()
	var reader *object
	if err := instance.call(queryInterface, uintptr(unsafe.Pointer(&xmlDocumentIOID)), uintptr(unsafe.Pointer(&reader))); err != nil {
		return nil, err
	}
	defer reader.release()
	content, err := newText(n.toast())
	if err != nil {
		return nil, err
	}
	defer content.free()
	if err := reader.call(loadXML, uintptr(content)); err != nil {
		return nil, err
	}
	var document *object
	err = instance.call(queryInterface, uintptr(unsafe.Pointer(&xmlDocumentID)), uintptr(unsafe.Pointer(&document)))
	return document, err
}

func factory(class string, id *windows.GUID) (*object, error) {
	name, err := newText(class)
	if err != nil {
		return nil, err
	}
	defer name.free()
	var made *object
	if result, _, _ := roGetActivationFactory.Call(uintptr(name), uintptr(unsafe.Pointer(id)), uintptr(unsafe.Pointer(&made))); int32(result) < 0 {
		return nil, windows.Errno(uint32(result))
	}
	return made, nil
}

// text is an HSTRING.
type text uintptr

func newText(s string) (text, error) {
	encoded, err := windows.UTF16FromString(s)
	if err != nil {
		return 0, err
	}
	var made text
	if result, _, _ := windowsCreateString.Call(uintptr(unsafe.Pointer(&encoded[0])), uintptr(len(encoded)-1), uintptr(unsafe.Pointer(&made))); int32(result) < 0 {
		return 0, windows.Errno(uint32(result))
	}
	return made, nil
}

func (t text) free() { _, _, _ = windowsDeleteString.Call(uintptr(t)) }
