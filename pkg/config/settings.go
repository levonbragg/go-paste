package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// Mode constants
const (
	ModeTarget    = "target"
	ModeImmediate = "immediate"
)

// Method constants
const (
	MethodSendInput = "sendinput"
	MethodUnicode   = "unicode"
)

type HotkeyConfig struct {
	Modifiers int `json:"modifiers"` // WinAPI modifiers
	KeyCode   int `json:"key_code"`  // Virtual Key Code
}

type BehaviorConfig struct {
	Mode         string `json:"mode"`           // "target" or "immediate"
	TypingMethod string `json:"typing_method"`  // "sendinput" or "unicode"
	StartDelayMS int    `json:"start_delay_ms"` // Delay before typing starts
	KeyDelayMS   int    `json:"key_delay_ms"`   // Delay between keystrokes
}

type UserSettings struct {
	Hotkey   HotkeyConfig   `json:"hotkey"`
	Behavior BehaviorConfig `json:"behavior"`
}

var (
	currentSettings *UserSettings
	settingsMutex   sync.RWMutex
)

// DefaultSettings returns the default configuration
func DefaultSettings() *UserSettings {
	return &UserSettings{
		Hotkey: HotkeyConfig{
			Modifiers: 2 | 4, // Ctrl + Shift (Example default, configurable)
			KeyCode:   86,    // 'V'
		},
		Behavior: BehaviorConfig{
			Mode:         ModeTarget,
			TypingMethod: MethodSendInput,
			StartDelayMS: 200,
			KeyDelayMS:   10,
		},
	}
}

// GetSettingsPath returns the path to the settings.json file in AppData
func GetSettingsPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	appDir := filepath.Join(configDir, "Go-Paste")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(appDir, "settings.json"), nil
}

// Load reads settings from disk or creates defaults if missing
func Load() (*UserSettings, error) {
	settingsMutex.Lock()
	defer settingsMutex.Unlock()

	path, err := GetSettingsPath()
	if err != nil {
		return nil, err
	}

	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		defaults := DefaultSettings()
		if err := saveInternal(path, defaults); err != nil {
			return nil, err
		}
		currentSettings = defaults
		return defaults, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var settings UserSettings
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, err
	}

	currentSettings = &settings
	return &settings, nil
}

// Save writes the current settings to disk
func Save(settings *UserSettings) error {
	settingsMutex.Lock()
	defer settingsMutex.Unlock()
	
	path, err := GetSettingsPath()
	if err != nil {
		return err
	}
	
	currentSettings = settings
	return saveInternal(path, settings)
}

func saveInternal(path string, settings *UserSettings) error {
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// GetCopy returns a safe copy of the current settings
func GetCopy() *UserSettings {
	settingsMutex.RLock()
	defer settingsMutex.RUnlock()
	if currentSettings == nil {
		return DefaultSettings()
	}
	// Deep copy if needed, but structs are value types so this is a shallow copy of the struct
	// which is fine since it contains no pointers/maps/slices
	copy := *currentSettings
	return &copy
}
