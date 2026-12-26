//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	comdlg32           = windows.NewLazySystemDLL("comdlg32.dll")
	procGetSaveFile    = comdlg32.NewProc("GetSaveFileNameW")
	procGetOpenFile    = comdlg32.NewProc("GetOpenFileNameW")
	shell32            = windows.NewLazySystemDLL("shell32.dll")
	procShellExecuteW  = shell32.NewProc("ShellExecuteW")
)

type openFileNameW struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	Flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        unsafe.Pointer
	dwReserved        uint32
	FlagsEx           uint32
}

const (
	ofnOverwritePrompt = 0x00000002
	ofnPathMustExist   = 0x00000800
	ofnFileMustExist   = 0x00001000
	ofnNoChangeDir     = 0x00000008
)

func IsNativeWindow() bool {
	return true
}

func GetSystemAccentHex() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\DWM`, registry.QUERY_VALUE)
	if err == nil {
		defer k.Close()
		if val, _, err := k.GetIntegerValue("AccentColor"); err == nil {
			// Registry AccentColor is ABGR
			r := val & 0xff
			g := (val >> 8) & 0xff
			b := (val >> 16) & 0xff
			return fmt.Sprintf("#%02x%02x%02x", r, g, b)
		}
		if val, _, err := k.GetIntegerValue("ColorizationColor"); err == nil {
			// ColorizationColor is ARGB
			r := (val >> 16) & 0xff
			g := (val >> 8) & 0xff
			b := val & 0xff
			return fmt.Sprintf("#%02x%02x%02x", r, g, b)
		}
	}
	return "#6650a4"
}

func GetAppDataDir() string {
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		return filepath.Join(dir, "TelegramMonetDesktop")
	}
	return filepath.Join(".", "TelegramMonetDesktop")
}

func GetDownloadsDir() string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, "Downloads", "TgMonet")
	}
	return filepath.Join(GetAppDataDir(), "Downloads")
}

func DetectTelegramDesktop() string {
	appData := os.Getenv("APPDATA")
	localAppData := os.Getenv("LOCALAPPDATA")
	progFiles := os.Getenv("ProgramFiles")
	progFilesX86 := os.Getenv("ProgramFiles(x86)")
	userProfile := os.Getenv("USERPROFILE")

	candidates := []string{
		filepath.Join(appData, "Telegram Desktop", "Telegram.exe"),
		filepath.Join(localAppData, "Telegram Desktop", "Telegram.exe"),
		filepath.Join(progFiles, "Telegram Desktop", "Telegram.exe"),
		filepath.Join(progFilesX86, "Telegram Desktop", "Telegram.exe"),
		filepath.Join(userProfile, "Desktop", "Telegram Desktop", "Telegram.exe"),
		`C:\Telegram Desktop\Telegram.exe`,
	}
	for _, p := range candidates {
		if p != "" {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}

	// Check registry protocol handler tg://
	for _, regPath := range []string{
		`Software\Classes\tdesktop.theme\shell\open\command`,
		`Software\Classes\tg\shell\open\command`,
	} {
		k, err := registry.OpenKey(registry.CURRENT_USER, regPath, registry.QUERY_VALUE)
		if err == nil {
			val, _, err := k.GetStringValue("")
			k.Close()
			if err == nil {
				val = strings.TrimSpace(val)
				if strings.HasPrefix(val, "\"") {
					if end := strings.Index(val[1:], "\""); end > 0 {
						exe := val[1 : end+1]
						if _, err := os.Stat(exe); err == nil {
							return exe
						}
					}
				}
			}
		}
	}

	return ""
}

func OpenThemeInTelegram(filePath string) error {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		absPath = filePath
	}
	if tgExe := DetectTelegramDesktop(); tgExe != "" {
		cmd := exec.Command(tgExe, absPath)
		if err := cmd.Start(); err == nil {
			return nil
		}
	}
	// Fallback to Windows shell association
	verb, _ := syscall.UTF16PtrFromString("open")
	pathPtr, _ := syscall.UTF16PtrFromString(absPath)
	r, _, _ := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(pathPtr)),
		0,
		0,
		1, // SW_SHOWNORMAL
	)
	if r <= 32 {
		return fmt.Errorf("could not open file with Telegram Desktop (code %d)", r)
	}
	return nil
}

func OpenURLInBrowser(url string) {
	verb, _ := syscall.UTF16PtrFromString("open")
	urlPtr, _ := syscall.UTF16PtrFromString(url)
	procShellExecuteW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(urlPtr)), 0, 0, 1)
}

func OpenFolderInExplorer(dir string) {
	_ = exec.Command("explorer", dir).Start()
}

func buildWinFilter(pairs ...string) *uint16 {
	var raw []uint16
	for _, s := range pairs {
		u, _ := syscall.UTF16FromString(s)
		raw = append(raw, u...)
	}
	raw = append(raw, 0)
	return &raw[0]
}

func ShowSaveThemeDialog(defaultName string) (string, bool) {
	buf := make([]uint16, 1024)
	if def, err := syscall.UTF16FromString(defaultName); err == nil {
		copy(buf, def)
	}
	title, _ := syscall.UTF16PtrFromString("Save Telegram Desktop Theme")
	defExt, _ := syscall.UTF16PtrFromString("tdesktop-theme")
	filter := buildWinFilter(
		"Telegram Desktop Theme (*.tdesktop-theme)", "*.tdesktop-theme",
		"Telegram Palette (*.tdesktop-palette)", "*.tdesktop-palette",
		"All Files (*.*)", "*.*",
	)
	ofn := openFileNameW{
		lStructSize: uint32(unsafe.Sizeof(openFileNameW{})),
		lpstrFilter: filter,
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		lpstrTitle:  title,
		lpstrDefExt: defExt,
		Flags:       ofnOverwritePrompt | ofnPathMustExist | ofnNoChangeDir,
	}
	ret, _, _ := procGetSaveFile.Call(uintptr(unsafe.Pointer(&ofn)))
	if ret == 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

func ShowOpenThemeDialog() (string, bool) {
	buf := make([]uint16, 1024)
	title, _ := syscall.UTF16PtrFromString("Open Telegram Desktop Theme")
	filter := buildWinFilter(
		"Telegram Desktop Themes (*.tdesktop-theme;*.tdesktop-palette)", "*.tdesktop-theme;*.tdesktop-palette",
		"All Files (*.*)", "*.*",
	)
	ofn := openFileNameW{
		lStructSize: uint32(unsafe.Sizeof(openFileNameW{})),
		lpstrFilter: filter,
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		lpstrTitle:  title,
		Flags:       ofnFileMustExist | ofnPathMustExist | ofnNoChangeDir,
	}
	ret, _, _ := procGetOpenFile.Call(uintptr(unsafe.Pointer(&ofn)))
	if ret == 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

func LaunchDesktopWindow(url string) {
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "Telegram Monet Desktop",
			Width:  1240,
			Height: 840,
			Center: true,
		},
	})
	if w == nil {
		// Graceful fallback if Edge WebView2 Runtime is unavailable
		OpenURLInBrowser(url)
		select {}
	}
	defer w.Destroy()
	w.SetSize(1240, 840, webview2.HintNone)
	w.Navigate(url)
	w.Run()
}
