package main

import (
	"log"
	"os"
	"syscall"

	"go-paste/pkg/config"
	"go-paste/pkg/winapi"
	"go-paste/resources"

	"github.com/getlantern/systray"
)

const (
	MutexName = "GoPasteUI_Mutex"
	HotkeyID  = 1
)

var (
	// Channel to signal hotkey reload
	hotkeyReloadChan = make(chan *config.UserSettings, 1)
)

func main() {
	// Single Instance Check
	handle, err := winapi.CreateMutex(MutexName)
	if err != nil {
		if errno, ok := err.(syscall.Errno); ok && errno == 183 {
			winapi.MessageBeep(0)
			return
		}
		log.Println("Mutex error:", err)
	}
	defer winapi.CloseHandle(handle)

	// Load Settings
	settings, err := config.Load()
	if err != nil {
		log.Println("Warning: failed to load settings, using defaults")
		settings = config.DefaultSettings()
	}

	// Start Hotkey Listener
	go startHotkeyListener(settings)

	// Start System Tray
	systray.Run(onReady, onExit)
}

func onReady() {
	systray.SetIcon(resources.IconData)
	systray.SetTitle("Go-Paste")
	systray.SetTooltip("Go-Paste: Clipboard automation")

	mSettings := systray.AddMenuItem("Settings", "View settings")
	mPaste := systray.AddMenuItem("Paste Now", "Trigger paste")
	systray.AddSeparator()
	mExit := systray.AddMenuItem("Exit", "Quit")

	go func() {
		for {
			select {
			case <-mSettings.ClickedCh:
				showSettingsDialog()
			case <-mPaste.ClickedCh:
				triggerPaster()
			case <-mExit.ClickedCh:
				systray.Quit()
			}
		}
	}()
}

func onExit() {
	os.Exit(0)
}

func startHotkeyListener(initialSettings *config.UserSettings) {
	register(initialSettings)

	var msg winapi.MSG
	for {
		// Check for hotkey reload requests (non-blocking)
		select {
		case newSettings := <-hotkeyReloadChan:
			log.Println("Reloading hotkey with new settings...")
			register(newSettings)
		default:
		}

		res := winapi.GetMessage(&msg, 0, 0, 0)
		if res == -1 {
			break
		}

		if msg.Message == winapi.WM_HOTKEY {
			go triggerPaster()
		}

		winapi.TranslateMessage(&msg)
		winapi.DispatchMessage(&msg)
	}
}

func register(s *config.UserSettings) {
	winapi.UnregisterHotKey(0, HotkeyID)
	err := winapi.RegisterHotKey(0, HotkeyID, s.Hotkey.Modifiers, s.Hotkey.KeyCode)
	if err != nil {
		log.Println("Failed to register hotkey:", err)
	} else {
		log.Printf("Hotkey registered: Mod %d, Key %d", s.Hotkey.Modifiers, s.Hotkey.KeyCode)
	}
}

func triggerPaster() {
	// Run paster in a goroutine to avoid blocking the tray
	go runPaster()
}
