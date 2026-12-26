//go:build darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func IsNativeWindow() bool {
	return false
}

func GetSystemAccentHex() string {
	out, err := exec.Command("defaults", "read", "-g", "AppleAccentColor").Output()
	if err == nil {
		switch strings.TrimSpace(string(out)) {
		case "-1":
			return "#8e8e93" // Graphite
		case "0":
			return "#ff3b30" // Red
		case "1":
			return "#ff9500" // Orange
		case "2":
			return "#ffcc00" // Yellow
		case "3":
			return "#34c759" // Green
		case "4":
			return "#007aff" // Blue
		case "5":
			return "#af52de" // Purple
		case "6":
			return "#ff2d55" // Pink
		}
	}
	return "#007aff"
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
	home, _ := os.UserHomeDir()
	candidates := []string{
		"/Applications/Telegram Desktop.app",
		"/Applications/Telegram.app",
		filepath.Join(home, "Applications", "Telegram Desktop.app"),
		filepath.Join(home, "Applications", "Telegram.app"),
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	return ""
}

func OpenThemeInTelegram(filePath string) error {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		absPath = filePath
	}
	if appPath := DetectTelegramDesktop(); appPath != "" {
		if err := exec.Command("open", "-a", appPath, absPath).Start(); err == nil {
			return nil
		}
	}
	if err := exec.Command("open", absPath).Start(); err != nil {
		return fmt.Errorf("could not open file in Telegram Desktop: %w", err)
	}
	return nil
}

func OpenURLInBrowser(url string) {
	_ = exec.Command("open", url).Start()
}

func OpenFolderInExplorer(dir string) {
	_ = exec.Command("open", dir).Start()
}

func ShowSaveThemeDialog(defaultName string) (string, bool) {
	out, err := exec.Command(
		"osascript",
		"-e", "on run argv",
		"-e", `POSIX path of (choose file name with prompt "Save Telegram Desktop Theme" default name (item 1 of argv))`,
		"-e", "end run",
		defaultName,
	).Output()
	if err != nil {
		return "", false
	}
	p := strings.TrimSpace(string(out))
	if p == "" {
		return "", false
	}
	if !strings.HasSuffix(strings.ToLower(p), ".tdesktop-theme") && !strings.HasSuffix(strings.ToLower(p), ".tdesktop-palette") {
		p += ".tdesktop-theme"
	}
	return p, true
}

func ShowOpenThemeDialog() (string, bool) {
	out, err := exec.Command(
		"osascript",
		"-e", `POSIX path of (choose file with prompt "Open Telegram Desktop Theme")`,
	).Output()
	if err != nil {
		return "", false
	}
	p := strings.TrimSpace(string(out))
	if p == "" {
		return "", false
	}
	return p, true
}

func LaunchDesktopWindow(url string) {
	fmt.Printf("Telegram Monet Desktop running at %s\n", url)
	// Open as Chrome/Edge app window if installed, else default macOS browser
	for _, app := range []string{"Google Chrome", "Microsoft Edge", "Brave Browser", "Arc"} {
		if _, err := os.Stat("/Applications/" + app + ".app"); err == nil {
			if err := exec.Command("open", "-na", app, "--args", "--app="+url).Start(); err == nil {
				select {}
			}
		}
	}
	OpenURLInBrowser(url)
	select {}
}
