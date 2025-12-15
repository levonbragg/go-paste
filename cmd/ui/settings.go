package main

import (
	"fmt"
	"strconv"
	"syscall"
	"unsafe"

	"go-paste/pkg/config"
	"go-paste/pkg/winapi"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	procCreateWindowEx   = user32.NewProc("CreateWindowExW")
	procDefWindowProc    = user32.NewProc("DefWindowProcW")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procGetMessage       = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessage  = user32.NewProc("DispatchMessageW")
	procRegisterClassEx  = user32.NewProc("RegisterClassExW")
	procShowWindow       = user32.NewProc("ShowWindow")
	procUpdateWindow     = user32.NewProc("UpdateWindow")
	procGetDlgItem       = user32.NewProc("GetDlgItem")
	procSetWindowText    = user32.NewProc("SetWindowTextW")
	procGetWindowText    = user32.NewProc("GetWindowTextW")
	procSendMessage      = user32.NewProc("SendMessageW")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procGetModuleHandle  = kernel32.NewProc("GetModuleHandleW")
)

const (
	WS_OVERLAPPEDWINDOW = 0x00CF0000
	WS_VISIBLE          = 0x10000000
	WS_CHILD            = 0x40000000
	WS_TABSTOP          = 0x00010000
	BS_AUTOCHECKBOX     = 0x00000003
	BS_AUTORADIOBUTTON  = 0x00000009
	ES_LEFT             = 0x0000
	ES_NUMBER           = 0x2000
	CBS_DROPDOWNLIST    = 0x0003

	SW_SHOW = 5

	WM_CREATE  = 0x0001
	WM_DESTROY = 0x0002
	WM_COMMAND = 0x0111
	WM_CLOSE   = 0x0010

	BM_SETCHECK  = 0x00F1
	BM_GETCHECK  = 0x00F0
	CB_ADDSTRING = 0x0143
	CB_SETCURSEL = 0x014E
	CB_GETCURSEL = 0x0147

	BST_UNCHECKED = 0
	BST_CHECKED   = 1

	// Control IDs
	ID_CTRL_CHECK  = 1001
	ID_ALT_CHECK   = 1002
	ID_SHIFT_CHECK = 1003
	ID_WIN_CHECK   = 1004
	ID_KEY_COMBO   = 1005

	ID_TARGET_RADIO    = 1010
	ID_IMMEDIATE_RADIO = 1011

	ID_SENDINPUT_RADIO = 1020
	ID_UNICODE_RADIO   = 1021

	ID_START_DELAY = 1030
	ID_KEY_DELAY   = 1031

	ID_SAVE   = 1040
	ID_CANCEL = 1041
)

var (
	currentSettings *config.UserSettings
)

func showSettingsDialog() {
	// Load settings
	var err error
	currentSettings, err = config.Load()
	if err != nil {
		MessageBox(0, "Failed to load settings: "+err.Error(), "Error", 0x10)
		return
	}

	// Create settings window
	createSettingsWindow()
}

func createSettingsWindow() {
	hInstance, _, _ := procGetModuleHandle.Call(0)

	className, _ := syscall.UTF16PtrFromString("GoPasteSettingsClass")
	windowName, _ := syscall.UTF16PtrFromString("GoPaste Settings")

	// Register window class
	var wc WNDCLASSEX
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	wc.LpfnWndProc = syscall.NewCallback(settingsWndProc)
	wc.HInstance = hInstance
	wc.LpszClassName = className
	wc.HbrBackground = 5 // COLOR_WINDOW (standard window background)

	procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	// Get screen dimensions
	procGetSystemMetrics := user32.NewProc("GetSystemMetrics")
	screenWidth, _, _ := procGetSystemMetrics.Call(0)  // SM_CXSCREEN
	screenHeight, _, _ := procGetSystemMetrics.Call(1) // SM_CYSCREEN

	// Window dimensions
	windowWidth := 450
	windowHeight := 620

	// Position in bottom-right, with some margin from edges
	xPos := int(screenWidth) - windowWidth - 50
	yPos := int(screenHeight) - windowHeight - 100

	// Create window
	hwnd, _, _ := procCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(windowName)),
		WS_OVERLAPPEDWINDOW|WS_VISIBLE,
		uintptr(xPos), uintptr(yPos), uintptr(windowWidth), uintptr(windowHeight),
		0, 0, hInstance, 0,
	)

	// Show window
	procShowWindow.Call(hwnd, SW_SHOW)
	procUpdateWindow.Call(hwnd)

	// Message loop
	var msg MSG
	for {
		ret, _, _ := procGetMessage.Call(
			uintptr(unsafe.Pointer(&msg)),
			0, 0, 0,
		)
		if ret == 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func settingsWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_CREATE:
		createControls(hwnd)
		return 0
	case WM_COMMAND:
		cmdID := wParam & 0xFFFF
		if cmdID == ID_SAVE {
			saveSettings(hwnd)
			procDestroyWindow.Call(hwnd)
		} else if cmdID == ID_CANCEL {
			procDestroyWindow.Call(hwnd)
		}
		return 0
	case WM_CLOSE:
		procDestroyWindow.Call(hwnd)
		return 0
	case WM_DESTROY:
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return ret
}

func createControls(hwnd uintptr) {
	hInstance, _, _ := procGetModuleHandle.Call(0)

	y := 25
	leftMargin := 25

	// Title
	createLabel(hwnd, hInstance, "GoPaste Settings", leftMargin, y, 350, 25)
	y += 40

	// Hotkey section
	createGroupBox(hwnd, hInstance, "Global Hotkey", leftMargin, y, 380, 120)
	y += 30

	createLabel(hwnd, hInstance, "Modifiers:", leftMargin+15, y, 100, 20)
	y += 25

	createCheckbox(hwnd, hInstance, "Ctrl", ID_CTRL_CHECK, leftMargin+15, y, 80, 22, (currentSettings.Hotkey.Modifiers&winapi.MOD_CONTROL) != 0)
	createCheckbox(hwnd, hInstance, "Alt", ID_ALT_CHECK, leftMargin+105, y, 80, 22, (currentSettings.Hotkey.Modifiers&winapi.MOD_ALT) != 0)
	createCheckbox(hwnd, hInstance, "Shift", ID_SHIFT_CHECK, leftMargin+195, y, 80, 22, (currentSettings.Hotkey.Modifiers&winapi.MOD_SHIFT) != 0)
	createCheckbox(hwnd, hInstance, "Win", ID_WIN_CHECK, leftMargin+285, y, 80, 22, (currentSettings.Hotkey.Modifiers&winapi.MOD_WIN) != 0)
	y += 35

	createLabel(hwnd, hInstance, "Key:", leftMargin+15, y, 100, 20)
	keyCombo := createComboBox(hwnd, hInstance, ID_KEY_COMBO, leftMargin+125, y-3, 150, 200)
	populateKeyCombo(keyCombo, currentSettings.Hotkey.KeyCode)
	y += 45

	// Mode section
	createGroupBox(hwnd, hInstance, "Paste Mode", leftMargin, y, 380, 85)
	y += 30
	createRadioButton(hwnd, hInstance, "Target Mode (Click to select location)", ID_TARGET_RADIO, leftMargin+15, y, 300, 22, currentSettings.Behavior.Mode == config.ModeTarget)
	y += 28
	createRadioButton(hwnd, hInstance, "Immediate Mode (Paste at cursor)", ID_IMMEDIATE_RADIO, leftMargin+15, y, 300, 22, currentSettings.Behavior.Mode != config.ModeTarget)
	y += 45

	// Method section
	createGroupBox(hwnd, hInstance, "Typing Method", leftMargin, y, 380, 85)
	y += 30
	createRadioButton(hwnd, hInstance, "SendInput (Recommended)", ID_SENDINPUT_RADIO, leftMargin+15, y, 250, 22, currentSettings.Behavior.TypingMethod == config.MethodSendInput)
	y += 28
	createRadioButton(hwnd, hInstance, "Unicode Fallback", ID_UNICODE_RADIO, leftMargin+15, y, 250, 22, currentSettings.Behavior.TypingMethod != config.MethodSendInput)
	y += 45

	// Delays section
	createGroupBox(hwnd, hInstance, "Timing", leftMargin, y, 380, 85)
	y += 30
	createLabel(hwnd, hInstance, "Start Delay (ms):", leftMargin+15, y, 110, 20)
	startDelayEdit := createEdit(hwnd, hInstance, ID_START_DELAY, leftMargin+135, y-3, 80, 22)
	setWindowText(startDelayEdit, fmt.Sprintf("%d", currentSettings.Behavior.StartDelayMS))
	y += 30
	createLabel(hwnd, hInstance, "Key Delay (ms):", leftMargin+15, y, 110, 20)
	keyDelayEdit := createEdit(hwnd, hInstance, ID_KEY_DELAY, leftMargin+135, y-3, 80, 22)
	setWindowText(keyDelayEdit, fmt.Sprintf("%d", currentSettings.Behavior.KeyDelayMS))
	y += 45

	// Buttons
	createButton(hwnd, hInstance, "Save", ID_SAVE, leftMargin+180, y, 100, 32)
	createButton(hwnd, hInstance, "Cancel", ID_CANCEL, leftMargin+290, y, 100, 32)
}

func createGroupBox(parent, hInstance uintptr, text string, x, y, w, h int) uintptr {
	className, _ := syscall.UTF16PtrFromString("BUTTON")
	textPtr, _ := syscall.UTF16PtrFromString(text)
	hwnd, _, _ := procCreateWindowEx.Call(
		0, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(textPtr)),
		WS_CHILD|WS_VISIBLE|0x00000007, // BS_GROUPBOX
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, 0, hInstance, 0,
	)
	return hwnd
}

func createLabel(parent, hInstance uintptr, text string, x, y, w, h int) uintptr {
	className, _ := syscall.UTF16PtrFromString("STATIC")
	textPtr, _ := syscall.UTF16PtrFromString(text)
	hwnd, _, _ := procCreateWindowEx.Call(
		0, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(textPtr)),
		WS_CHILD|WS_VISIBLE,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, 0, hInstance, 0,
	)
	return hwnd
}

func createCheckbox(parent, hInstance uintptr, text string, id, x, y, w, h int, checked bool) uintptr {
	className, _ := syscall.UTF16PtrFromString("BUTTON")
	textPtr, _ := syscall.UTF16PtrFromString(text)
	hwnd, _, _ := procCreateWindowEx.Call(
		0, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(textPtr)),
		WS_CHILD|WS_VISIBLE|BS_AUTOCHECKBOX|WS_TABSTOP,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, uintptr(id), hInstance, 0,
	)
	if checked {
		procSendMessage.Call(hwnd, BM_SETCHECK, BST_CHECKED, 0)
	}
	return hwnd
}

func createRadioButton(parent, hInstance uintptr, text string, id, x, y, w, h int, checked bool) uintptr {
	className, _ := syscall.UTF16PtrFromString("BUTTON")
	textPtr, _ := syscall.UTF16PtrFromString(text)
	hwnd, _, _ := procCreateWindowEx.Call(
		0, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(textPtr)),
		WS_CHILD|WS_VISIBLE|BS_AUTORADIOBUTTON|WS_TABSTOP,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, uintptr(id), hInstance, 0,
	)
	if checked {
		procSendMessage.Call(hwnd, BM_SETCHECK, BST_CHECKED, 0)
	}
	return hwnd
}

func createComboBox(parent, hInstance uintptr, id, x, y, w, h int) uintptr {
	className, _ := syscall.UTF16PtrFromString("COMBOBOX")
	hwnd, _, _ := procCreateWindowEx.Call(
		0, uintptr(unsafe.Pointer(className)),
		0,
		WS_CHILD|WS_VISIBLE|CBS_DROPDOWNLIST|WS_TABSTOP,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, uintptr(id), hInstance, 0,
	)
	return hwnd
}

func createEdit(parent, hInstance uintptr, id, x, y, w, h int) uintptr {
	className, _ := syscall.UTF16PtrFromString("EDIT")
	hwnd, _, _ := procCreateWindowEx.Call(
		0x200, // WS_EX_CLIENTEDGE
		uintptr(unsafe.Pointer(className)),
		0,
		WS_CHILD|WS_VISIBLE|ES_LEFT|ES_NUMBER|WS_TABSTOP,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, uintptr(id), hInstance, 0,
	)
	return hwnd
}

func createButton(parent, hInstance uintptr, text string, id, x, y, w, h int) uintptr {
	className, _ := syscall.UTF16PtrFromString("BUTTON")
	textPtr, _ := syscall.UTF16PtrFromString(text)
	hwnd, _, _ := procCreateWindowEx.Call(
		0, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(textPtr)),
		WS_CHILD|WS_VISIBLE|WS_TABSTOP,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, uintptr(id), hInstance, 0,
	)
	return hwnd
}

func populateKeyCombo(hwnd uintptr, currentKey int) {
	// A-Z
	for i := 65; i <= 90; i++ {
		addComboString(hwnd, string(rune(i)))
	}
	// 0-9
	for i := 48; i <= 57; i++ {
		addComboString(hwnd, string(rune(i)))
	}
	// F1-F12
	for i := 1; i <= 12; i++ {
		addComboString(hwnd, fmt.Sprintf("F%d", i))
	}

	// Set current selection
	idx := getKeyIndex(currentKey)
	procSendMessage.Call(hwnd, CB_SETCURSEL, uintptr(idx), 0)
}

func addComboString(hwnd uintptr, text string) {
	textPtr, _ := syscall.UTF16PtrFromString(text)
	procSendMessage.Call(hwnd, CB_ADDSTRING, 0, uintptr(unsafe.Pointer(textPtr)))
}

func getKeyIndex(keyCode int) int {
	if keyCode >= 65 && keyCode <= 90 {
		return keyCode - 65
	}
	if keyCode >= 48 && keyCode <= 57 {
		return 26 + (keyCode - 48)
	}
	if keyCode >= 112 && keyCode <= 123 {
		return 36 + (keyCode - 112)
	}
	return 0
}

func getKeyCodeFromIndex(idx int) int {
	if idx < 26 {
		return 65 + idx
	}
	if idx < 36 {
		return 48 + (idx - 26)
	}
	return 112 + (idx - 36)
}

func setWindowText(hwnd uintptr, text string) {
	textPtr, _ := syscall.UTF16PtrFromString(text)
	procSetWindowText.Call(hwnd, uintptr(unsafe.Pointer(textPtr)))
}

func getWindowText(hwnd uintptr) string {
	buf := make([]uint16, 256)
	procGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), 256)
	return syscall.UTF16ToString(buf)
}

func getCheckState(hwnd uintptr, id int) bool {
	ctrl, _, _ := procGetDlgItem.Call(hwnd, uintptr(id))
	ret, _, _ := procSendMessage.Call(ctrl, BM_GETCHECK, 0, 0)
	return ret == BST_CHECKED
}

func getComboSelection(hwnd uintptr, id int) int {
	ctrl, _, _ := procGetDlgItem.Call(hwnd, uintptr(id))
	ret, _, _ := procSendMessage.Call(ctrl, CB_GETCURSEL, 0, 0)
	return int(ret)
}

func saveSettings(hwnd uintptr) {
	// Get modifiers
	mods := 0
	if getCheckState(hwnd, ID_CTRL_CHECK) {
		mods |= winapi.MOD_CONTROL
	}
	if getCheckState(hwnd, ID_ALT_CHECK) {
		mods |= winapi.MOD_ALT
	}
	if getCheckState(hwnd, ID_SHIFT_CHECK) {
		mods |= winapi.MOD_SHIFT
	}
	if getCheckState(hwnd, ID_WIN_CHECK) {
		mods |= winapi.MOD_WIN
	}
	currentSettings.Hotkey.Modifiers = mods

	// Get key
	keyIdx := getComboSelection(hwnd, ID_KEY_COMBO)
	currentSettings.Hotkey.KeyCode = getKeyCodeFromIndex(keyIdx)

	// Get mode
	if getCheckState(hwnd, ID_TARGET_RADIO) {
		currentSettings.Behavior.Mode = config.ModeTarget
	} else {
		currentSettings.Behavior.Mode = config.ModeImmediate
	}

	// Get method
	if getCheckState(hwnd, ID_SENDINPUT_RADIO) {
		currentSettings.Behavior.TypingMethod = config.MethodSendInput
	} else {
		currentSettings.Behavior.TypingMethod = config.MethodUnicode
	}

	// Get delays
	startDelayCtrl, _, _ := procGetDlgItem.Call(hwnd, ID_START_DELAY)
	startDelayText := getWindowText(startDelayCtrl)
	if val, err := strconv.Atoi(startDelayText); err == nil {
		currentSettings.Behavior.StartDelayMS = val
	}

	keyDelayCtrl, _, _ := procGetDlgItem.Call(hwnd, ID_KEY_DELAY)
	keyDelayText := getWindowText(keyDelayCtrl)
	if val, err := strconv.Atoi(keyDelayText); err == nil {
		currentSettings.Behavior.KeyDelayMS = val
	}

	// Save to file
	if err := config.Save(currentSettings); err != nil {
		MessageBox(hwnd, "Failed to save: "+err.Error(), "Error", 0x10)
		return
	}

	// Trigger hotkey reload
	select {
	case hotkeyReloadChan <- currentSettings:
		// Successfully sent reload signal
	default:
		// Channel full, but that's okay - settings are still saved
	}
}

func MessageBox(hwnd uintptr, text, caption string, flags uint32) int {
	procMessageBox := user32.NewProc("MessageBoxW")
	textPtr, _ := syscall.UTF16PtrFromString(text)
	captionPtr, _ := syscall.UTF16PtrFromString(caption)
	ret, _, _ := procMessageBox.Call(
		hwnd,
		uintptr(unsafe.Pointer(textPtr)),
		uintptr(unsafe.Pointer(captionPtr)),
		uintptr(flags),
	)
	return int(ret)
}

type WNDCLASSEX struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type MSG struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type POINT struct {
	X int32
	Y int32
}
