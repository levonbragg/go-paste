package winapi

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procRegisterHotKey      = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey    = user32.NewProc("UnregisterHotKey")
	procSetWindowsHookEx    = user32.NewProc("SetWindowsHookExW") // Use W for unicode safe though not critical for hooks
	procUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx      = user32.NewProc("CallNextHookEx")
	procGetMessage          = user32.NewProc("GetMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessage     = user32.NewProc("DispatchMessageW")
	procLoadCursor          = user32.NewProc("LoadCursorW")
	procSetSystemCursor     = user32.NewProc("SetSystemCursor")
	procSendInput           = user32.NewProc("SendInput")
	procSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	procMessageBeep         = user32.NewProc("MessageBeep")

	procCreateMutex          = kernel32.NewProc("CreateMutexW")
	procCloseHandle          = kernel32.NewProc("CloseHandle")
	procGetLastError         = kernel32.NewProc("GetLastError")
	procSystemParametersInfo = user32.NewProc("SystemParametersInfoW")
)

// Constants
const (
	// Modifiers
	MOD_ALT     = 0x0001
	MOD_CONTROL = 0x0002
	MOD_SHIFT   = 0x0004
	MOD_WIN     = 0x0008

	// Keys
	WM_HOTKEY    = 0x0312
	WM_LBUTTONUP = 0x0202
	WH_MOUSE_LL  = 14

	// Cursor
	IDC_ARROW = 32512
	IDC_CROSS = 32515
	IDC_IBEAM = 32513
	IDC_HAND  = 32649

	SPI_SETCURSORS = 0x0057

	// Input
	INPUT_KEYBOARD    = 1
	KEYEVENTF_KEYUP   = 0x0002
	KEYEVENTF_UNICODE = 0x0004
)

type POINT struct {
	X int32
	Y int32
}

type MSG struct {
	Hwnd    syscall.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type MSLLHOOKSTRUCT struct {
	Pt          POINT
	MouseData   uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type KEYBDINPUT struct {
	WVk         uint16
	WScan       uint16
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

type INPUT struct {
	Type    uint32
	Ki      KEYBDINPUT
	Padding [8]byte // Padding to align with C union size if needed
}

// Wrappers

func RegisterHotKey(hwnd syscall.Handle, id int, modifiers int, vk int) error {
	ret, _, err := procRegisterHotKey.Call(
		uintptr(hwnd),
		uintptr(id),
		uintptr(modifiers),
		uintptr(vk),
	)
	if ret == 0 {
		return err
	}
	return nil
}

func UnregisterHotKey(hwnd syscall.Handle, id int) error {
	ret, _, err := procUnregisterHotKey.Call(uintptr(hwnd), uintptr(id))
	if ret == 0 {
		return err
	}
	return nil
}

func SetWindowsHookEx(idHook int, callback uintptr, hMod syscall.Handle, dwThreadId uint32) (uintptr, error) {
	ret, _, err := procSetWindowsHookEx.Call(
		uintptr(idHook),
		callback,
		uintptr(hMod),
		uintptr(dwThreadId),
	)
	if ret == 0 {
		return 0, err
	}
	return ret, nil
}

func UnhookWindowsHookEx(hhk uintptr) bool {
	ret, _, _ := procUnhookWindowsHookEx.Call(hhk)
	return ret != 0
}

func CallNextHookEx(hhk uintptr, nCode int, wParam uintptr, lParam uintptr) uintptr {
	ret, _, _ := procCallNextHookEx.Call(hhk, uintptr(nCode), wParam, lParam)
	return ret
}

func GetMessage(msg *MSG, hwnd syscall.Handle, msgFilterMin uint32, msgFilterMax uint32) int32 {
	ret, _, _ := procGetMessage.Call(
		uintptr(unsafe.Pointer(msg)),
		uintptr(hwnd),
		uintptr(msgFilterMin),
		uintptr(msgFilterMax),
	)
	return int32(ret)
}

func TranslateMessage(msg *MSG) bool {
	ret, _, _ := procTranslateMessage.Call(uintptr(unsafe.Pointer(msg)))
	return ret != 0
}

func DispatchMessage(msg *MSG) uintptr {
	ret, _, _ := procDispatchMessage.Call(uintptr(unsafe.Pointer(msg)))
	return ret
}

func LoadCursor(hInstance syscall.Handle, cursorName uintptr) uintptr {
	ret, _, _ := procLoadCursor.Call(uintptr(hInstance), cursorName)
	return ret
}

func SetSystemCursor(hcur uintptr, id uint32) bool {
	ret, _, _ := procSetSystemCursor.Call(hcur, uintptr(id))
	return ret != 0
}

func SetProcessDPIAware() bool {
	ret, _, _ := procSetProcessDPIAware.Call()
	return ret != 0
}

func CreateMutex(name string) (syscall.Handle, error) {
	lpName, _ := syscall.UTF16PtrFromString(name)
	ret, _, err := procCreateMutex.Call(
		0,
		0,
		uintptr(unsafe.Pointer(lpName)),
	)
	// CreateMutex returns a handle even if it exists (ERROR_ALREADY_EXISTS)
	// We check GetLastError to see if it existed
	if ret == 0 {
		return 0, err
	}
	return syscall.Handle(ret), err
}

func CloseHandle(handle syscall.Handle) {
	procCloseHandle.Call(uintptr(handle))
}

func SendInput(inputs []INPUT) uint32 {
	var pInputs uintptr
	if len(inputs) > 0 {
		pInputs = uintptr(unsafe.Pointer(&inputs[0]))
	}
	ret, _, _ := procSendInput.Call(
		uintptr(len(inputs)),
		pInputs,
		uintptr(unsafe.Sizeof(inputs[0])),
	)
	return uint32(ret)
}

func MessageBeep(typeCode uint) {
	procMessageBeep.Call(uintptr(typeCode))
}

func SystemParametersInfo(uiAction uint32, uiParam uint32, pvParam uintptr, fWinIni uint32) bool {
	ret, _, _ := procSystemParametersInfo.Call(
		uintptr(uiAction),
		uintptr(uiParam),
		pvParam,
		uintptr(fWinIni),
	)
	return ret != 0
}

func PostQuitMessage(exitCode int32) {
	// PostQuitMessage is in User32
	procPostQuitMessage := user32.NewProc("PostQuitMessage")
	procPostQuitMessage.Call(uintptr(exitCode))
}
