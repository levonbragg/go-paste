# 📋 Go-Paste

**A powerful Windows clipboard automation tool with intelligent paste modes and customizable hotkeys.**

Go-Paste is a lightweight system tray application that enhances your clipboard workflow by providing advanced paste functionality with target selection and configurable typing behavior.

---

## ✨ Features

### 🎯 **Dual Paste Modes**
- **Target Mode**: Click-to-select where to paste with a crosshair cursor
- **Immediate Mode**: Instant paste at the current cursor position

### ⌨️ **Customizable Hotkeys**
- Configure your own keyboard shortcuts
- Default: `Ctrl + Shift + V`
- Hotkey changes apply instantly without restart

### ⚙️ **Flexible Typing Behavior**
- Adjustable start delay before typing begins
- Configurable keystroke delay for compatibility
- Unicode-aware text input using Windows SendInput API

### 🖥️ **System Tray Integration**
- Runs quietly in the background
- Quick access to settings and manual paste
- Single-instance protection prevents duplicates

### 💾 **Persistent Settings**
- Settings stored in `%APPDATA%\Go-Paste\settings.json`
- Native Windows settings dialog
- Changes saved automatically

---

## 🚀 Getting Started

### Prerequisites
- Windows 10 or later
- No additional runtime dependencies required

### Installation

1. **Download** the latest release or build from source
2. **Run** `GoPaste.exe`
3. **Configure** your preferences via the system tray icon

### Building from Source

```powershell
# Clone the repository
git clone <repository-url>
cd go-paste

# Build the executable
.\build.ps1
```

The build script will create `GoPaste.exe` with the embedded icon and manifest.

---

## 📖 Usage

### Basic Workflow

1. **Copy text** to your clipboard as usual
2. **Press your hotkey** (default: `Ctrl + Shift + V`)
3. **In Target Mode**: Click where you want to paste
4. **In Immediate Mode**: Text pastes immediately

### System Tray Menu

Right-click the tray icon to access:
- **Settings**: Configure hotkeys and behavior
- **Paste Now**: Manually trigger paste operation
- **Exit**: Close the application

### Configuration Options

| Setting | Description | Default |
|---------|-------------|---------|
| **Hotkey** | Keyboard shortcut to trigger paste | `Ctrl + Shift + V` |
| **Mode** | `target` or `immediate` | `target` |
| **Start Delay** | Milliseconds before typing starts | `200ms` |
| **Key Delay** | Milliseconds between keystrokes | `10ms` |

---

## 🏗️ Project Structure

```
go-paste/
├── cmd/
│   └── ui/
│       ├── main.go        # Application entry point & tray
│       ├── paster.go      # Paste logic & target selection
│       └── settings.go    # Native settings dialog
├── pkg/
│   ├── clipboard/         # Clipboard operations
│   ├── config/            # Settings management
│   └── winapi/            # Windows API bindings
├── resources/
│   ├── icon.ico           # Application icon
│   └── resources.go       # Embedded resources
├── app.manifest           # Windows manifest for DPI awareness
├── build.ps1              # Build script
└── go.mod                 # Go module definition
```

---

## 🔧 Technical Details

### Architecture
- **Language**: Go 1.25+
- **UI Framework**: Native Win32 API
- **Tray**: [getlantern/systray](https://github.com/getlantern/systray)
- **Clipboard**: [atotto/clipboard](https://github.com/atotto/clipboard)

### Key Components

#### Hotkey System
- Global Windows hotkey registration
- Non-blocking message loop
- Dynamic hotkey reloading

#### Target Mode
- Low-level mouse hook (`WH_MOUSE_LL`)
- System cursor replacement
- DPI-aware coordinate handling

#### Text Input
- Unicode-aware using `INPUT_KEYBOARD` with `KEYEVENTF_UNICODE`
- Supports all Unicode characters
- Configurable typing speed

---

## 🛡️ Safety Features

- **Single Instance**: Mutex prevents multiple instances
- **Thread-Safe Settings**: Concurrent access protection
- **Safe Pointer Usage**: Follows Go's `unsafe.Pointer` rules
- **Graceful Cleanup**: Proper resource deallocation

---

## 🐛 Troubleshooting

### Hotkey Not Working
- Check if another application is using the same hotkey
- Try changing the hotkey in settings
- Restart the application

### Paste Not Typing
- Increase the start delay in settings
- Verify clipboard contains text
- Check target application accepts keyboard input

### Settings Not Saving
- Ensure `%APPDATA%\Go-Paste` directory is writable
- Check for file permission issues

---

## 📝 License

This project is provided as-is for personal and commercial use.

---

## 🤝 Contributing

Contributions are welcome! Please feel free to submit issues and pull requests.

### Development Setup

```powershell
# Install dependencies
go mod download

# Run tests
go test ./...

# Build
.\build.ps1
```

---

## 🙏 Acknowledgments

- [getlantern/systray](https://github.com/getlantern/systray) - System tray integration
- [atotto/clipboard](https://github.com/atotto/clipboard) - Cross-platform clipboard access

---

**Made with ❤️ using Go**
