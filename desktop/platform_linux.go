//go:build !windows && !darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func IsNativeWindow() bool {
	return false
}

func GetSystemAccentHex() string {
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
	for _, p := range []string{
		"/usr/bin/telegram-desktop",
		"/usr/local/bin/telegram-desktop",
		"/snap/bin/telegram-desktop",
	} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func OpenThemeInTelegram(filePath string) error {
	if tg := DetectTelegramDesktop(); tg != "" {
		return exec.Command(tg, filePath).Start()
	}
	return fmt.Errorf("Telegram Desktop not found on PATH; saved at %s", filePath)
}

func OpenURLInBrowser(url string) {
	_ = exec.Command("xdg-open", url).Start()
}

func OpenFolderInExplorer(dir string) {
	_ = exec.Command("xdg-open", dir).Start()
}

func ShowSaveThemeDialog(defaultName string) (string, bool) {
	return "", false
}

func ShowOpenThemeDialog() (string, bool) {
	return "", false
}

func LaunchDesktopWindow(url string) {
	fmt.Printf("Telegram Monet Desktop server running at %s\n", url)
	select {}
}
