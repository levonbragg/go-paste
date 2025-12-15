package main

import (
	"log"
	"syscall"
	"time"
	"unsafe"

	"go-paste/pkg/clipboard"
	"go-paste/pkg/config"
	"go-paste/pkg/winapi"
)

var (
	pasterMouseHook   uintptr
	pasterHookChannel = make(chan winapi.POINT, 1)
)

// runPaster executes the paste operation
func runPaster() {
	// Load Settings
	settings, err := config.Load()
	if err != nil {
		log.Println("Failed to load settings:", err)
		return
	}

	// Check Clipboard
	text, err := clipboard.ReadAll()
	if err != nil || text == "" {
		log.Println("Clipboard empty or error:", err)
		winapi.MessageBeep(0xFFFFFFFF)
		return
	}

	log.Println("Clipboard content length:", len(text))

	// Determine Mode
	if settings.Behavior.Mode == config.ModeTarget {
		log.Println("Entering Target Mode...")
		winapi.SetProcessDPIAware()

		pt, err := selectTarget()
		if err != nil {
			log.Println("Target selection failed:", err)
			return
		}

		log.Printf("Selected Target: %d, %d", pt.X, pt.Y)
	} else {
		log.Println("Immediate Mode")
	}

	// Type Text
	typeText(text, settings)
}

// selectTarget enters "Target Mode", changing cursor and waiting for click
func selectTarget() (winapi.POINT, error) {
	crosshair := winapi.LoadCursor(0, uintptr(winapi.IDC_CROSS))
	replaceCursors(crosshair)
	defer restoreCursors()

	var err error
	pasterMouseHook, err = installPasterMouseHook()
	if err != nil {
		return winapi.POINT{}, err
	}
	defer uninstallPasterMouseHook()

	var msg winapi.MSG
	for {
		res := winapi.GetMessage(&msg, 0, 0, 0)
		if res == -1 || res == 0 {
			break
		}

		winapi.TranslateMessage(&msg)
		winapi.DispatchMessage(&msg)
	}

	select {
	case pt := <-pasterHookChannel:
		return pt, nil
	default:
	}

	return winapi.POINT{}, nil
}

func installPasterMouseHook() (uintptr, error) {
	callback := syscall.NewCallback(pasterMouseHookProc)
	hhk, err := winapi.SetWindowsHookEx(winapi.WH_MOUSE_LL, callback, 0, 0)
	return hhk, err
}

func uninstallPasterMouseHook() {
	if pasterMouseHook != 0 {
		winapi.UnhookWindowsHookEx(pasterMouseHook)
		pasterMouseHook = 0
	}
}

func pasterMouseHookProc(nCode int, wParam uintptr, lParam uintptr) uintptr {
	if nCode >= 0 {
		if wParam == winapi.WM_LBUTTONUP {
			// Safe: lParam is a pointer from Windows API, converted in a single expression
			// per unsafe.Pointer rule #3 (uintptr to Pointer conversion in same expression)
			pt := (*winapi.MSLLHOOKSTRUCT)(unsafe.Pointer(lParam)).Pt

			select {
			case pasterHookChannel <- pt:
				winapi.PostQuitMessage(0)
			default:
			}
		}
	}
	return winapi.CallNextHookEx(pasterMouseHook, nCode, wParam, lParam)
}

func replaceCursors(newCursor uintptr) {
	targets := []uint32{winapi.IDC_ARROW, winapi.IDC_IBEAM, winapi.IDC_HAND}
	for _, id := range targets {
		c := winapi.LoadCursor(0, uintptr(winapi.IDC_CROSS))
		winapi.SetSystemCursor(c, id)
	}
}

func restoreCursors() {
	winapi.SystemParametersInfo(winapi.SPI_SETCURSORS, 0, 0, 0)
}

func typeText(text string, settings *config.UserSettings) {
	if settings.Behavior.StartDelayMS > 0 {
		time.Sleep(time.Duration(settings.Behavior.StartDelayMS) * time.Millisecond)
	}

	for _, r := range text {
		inputs := []winapi.INPUT{
			{Type: winapi.INPUT_KEYBOARD, Ki: winapi.KEYBDINPUT{WScan: uint16(r), DwFlags: winapi.KEYEVENTF_UNICODE}},
			{Type: winapi.INPUT_KEYBOARD, Ki: winapi.KEYBDINPUT{WScan: uint16(r), DwFlags: winapi.KEYEVENTF_UNICODE | winapi.KEYEVENTF_KEYUP}},
		}

		winapi.SendInput(inputs)

		if settings.Behavior.KeyDelayMS > 0 {
			time.Sleep(time.Duration(settings.Behavior.KeyDelayMS) * time.Millisecond)
		}
	}
}
