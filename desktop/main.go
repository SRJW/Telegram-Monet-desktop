package main

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

//go:embed web/index.html web/styles.css web/app.js web/mcu.bundle.js
var webFS embed.FS

type PaletteItem struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	HexColor  string `json:"hexColor"`
	ArgbColor int32  `json:"argbColor"`
	Scheme    string `json:"scheme"`
	CreatedAt int64  `json:"createdAt"`
}

type AppSettings struct {
	IsAmoled           bool   `json:"isAmoled"`
	IsGradient         bool   `json:"isGradient"`
	IsAvatarGradient   bool   `json:"isAvatarGradient"`
	IsNicknameColorful bool   `json:"isNicknameColorful"`
	IsAlterOutColor    bool   `json:"isAlterOutColor"`
	IsUseDivider       bool   `json:"isUseDivider"`
	SelectedPaletteID  int    `json:"selectedPaletteId"`
	Language           string `json:"language"`
	UIDarkMode         bool   `json:"uiDarkMode"`
	WallpaperMode      string `json:"wallpaperMode"`
}

type AppStore struct {
	mu       sync.Mutex
	dir      string
	Palettes []PaletteItem `json:"palettes"`
	Settings AppSettings   `json:"settings"`
	NextID   int           `json:"nextId"`
}

func NewAppStore(dir string) *AppStore {
	s := &AppStore{
		dir:    dir,
		NextID: 1,
		Settings: AppSettings{
			IsAmoled:           false,
			IsGradient:         false,
			IsAvatarGradient:   false,
			IsNicknameColorful: true,
			IsAlterOutColor:    true,
			IsUseDivider:       false,
			SelectedPaletteID:  -1,
			Language:           "es",
			UIDarkMode:         false,
			WallpaperMode:      "auto",
		},
	}
	s.load()
	return s
}

func (s *AppStore) stateFile() string {
	return filepath.Join(s.dir, "state.json")
}

func (s *AppStore) load() {
	data, err := os.ReadFile(s.stateFile())
	if err != nil {
		return
	}
	_ = json.Unmarshal(data, s)
	if s.NextID < 1 {
		s.NextID = 1
	}
	if s.Settings.WallpaperMode == "" {
		s.Settings.WallpaperMode = "auto"
	}
	if s.Settings.Language == "" {
		s.Settings.Language = "es"
	}
}

func (s *AppStore) save() error {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.stateFile(), data, 0o644)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(dst)
}

func createServerMux(store *AppStore) http.Handler {
	mux := http.NewServeMux()

	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatal(err)
	}
	fileServer := http.FileServer(http.FS(sub))

	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		store.mu.Lock()
		defer store.mu.Unlock()
		liveDir := filepath.Join(store.dir, "live")
		writeJSON(w, http.StatusOK, map[string]any{
			"systemAccentHex": GetSystemAccentHex(),
			"telegramPath":    DetectTelegramDesktop(),
			"downloadsDir":    GetDownloadsDir(),
			"liveWatchPath":   filepath.Join(liveDir, "TelegramMonet.tdesktop-palette"),
			"isNativeWindow":  IsNativeWindow(),
			"palettes":        store.Palettes,
			"settings":        store.Settings,
		})
	})

	mux.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var next AppSettings
		if err := decodeJSON(r, &next); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		store.mu.Lock()
		store.Settings = next
		err := store.save()
		store.mu.Unlock()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "settings": next})
	})

	mux.HandleFunc("/api/palettes", func(w http.ResponseWriter, r *http.Request) {
		store.mu.Lock()
		defer store.mu.Unlock()
		switch r.Method {
		case http.MethodPost:
			var item PaletteItem
			if err := decodeJSON(r, &item); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if item.ID <= 0 {
				item.ID = store.NextID
				store.NextID++
				item.CreatedAt = time.Now().UnixMilli()
				store.Palettes = append([]PaletteItem{item}, store.Palettes...)
			} else {
				updated := false
				for i := range store.Palettes {
					if store.Palettes[i].ID == item.ID {
						item.CreatedAt = store.Palettes[i].CreatedAt
						store.Palettes[i] = item
						updated = true
						break
					}
				}
				if !updated {
					store.Palettes = append([]PaletteItem{item}, store.Palettes...)
				}
			}
			_ = store.save()
			writeJSON(w, http.StatusOK, map[string]any{"palette": item, "palettes": store.Palettes})

		case http.MethodDelete:
			var req struct {
				ID int `json:"id"`
			}
			if err := decodeJSON(r, &req); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			filtered := make([]PaletteItem, 0, len(store.Palettes))
			for _, p := range store.Palettes {
				if p.ID != req.ID {
					filtered = append(filtered, p)
				}
			}
			store.Palettes = filtered
			if store.Settings.SelectedPaletteID == req.ID {
				store.Settings.SelectedPaletteID = -1
			}
			_ = store.save()
			writeJSON(w, http.StatusOK, map[string]any{"palettes": store.Palettes, "selectedPaletteId": store.Settings.SelectedPaletteID})
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	})

	mux.HandleFunc("/api/theme/preview-colors", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var req struct {
			Tokens  map[string]string `json:"tokens"`
			Options ThemeGenOptions   `json:"options"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		colors := GenerateMonetThemeColors(req.Tokens, req.Options)
		// Resolve variable references so frontend preview gets raw hexes
		resolved := make(map[string]string, len(colors))
		for k, v := range colors {
			resolved[k] = resolveColorValue(v, colors, 0)
		}
		writeJSON(w, http.StatusOK, map[string]any{"colors": resolved})
	})

	mux.HandleFunc("/api/theme/generate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var req struct {
			Action  string            `json:"action"` // "apply", "save_dialog", "save_downloads", "live_watch", "download", "load_into_editor"
			Tokens  map[string]string `json:"tokens"`
			Options ThemeGenOptions   `json:"options"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		zipBytes, fileName, err := BuildMonetThemeZip(req.Tokens, req.Options)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}

		if req.Action == "load_into_editor" {
			parsed, err := ParseThemeBytes(fileName, zipBytes)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"theme": parsed})
			return
		}

		handleExportAction(w, store, req.Action, fileName, zipBytes)
	})

	mux.HandleFunc("/api/theme/open-dialog", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		if !ShowSaveDialogSupported() {
			writeJSON(w, http.StatusOK, map[string]any{"unsupported": true})
			return
		}
		path, ok := ShowOpenThemeDialog()
		if !ok || path == "" {
			writeJSON(w, http.StatusOK, map[string]any{"canceled": true})
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		parsed, err := ParseThemeBytes(filepath.Base(path), data)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"theme": parsed})
	})

	mux.HandleFunc("/api/theme/parse", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var req struct {
			FileName   string `json:"fileName"`
			DataBase64 string `json:"dataBase64"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		rawB64 := req.DataBase64
		if idx := indexComma(rawB64); idx >= 0 {
			rawB64 = rawB64[idx+1:]
		}
		data, err := base64.StdEncoding.DecodeString(rawB64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		parsed, err := ParseThemeBytes(req.FileName, data)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"theme": parsed})
	})

	mux.HandleFunc("/api/theme/apply-monet", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var req struct {
			Theme  ParsedTheme       `json:"theme"`
			Tokens map[string]string `json:"tokens"`
			Options ThemeGenOptions  `json:"options"`
			Mode   string            `json:"mode"` // "full", "accents", "amoled", "nicknames"
		}
		if err := decodeJSON(r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		updated := ApplyMonetActionToParsedTheme(&req.Theme, req.Tokens, req.Options, req.Mode)
		writeJSON(w, http.StatusOK, map[string]any{"theme": updated})
	})

	mux.HandleFunc("/api/theme/export-modified", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var req struct {
			Action string      `json:"action"`
			Theme  ParsedTheme `json:"theme"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		zipBytes, fileName, err := BuildZipFromParsedTheme(&req.Theme)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		handleExportAction(w, store, req.Action, fileName, zipBytes)
	})

	mux.HandleFunc("/api/open-url", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			URL string `json:"url"`
		}
		if err := decodeJSON(r, &req); err == nil && req.URL != "" {
			OpenURLInBrowser(req.URL)
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/open-folder", func(w http.ResponseWriter, r *http.Request) {
		dir := GetDownloadsDir()
		_ = os.MkdirAll(dir, 0o755)
		OpenFolderInExplorer(dir)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": dir})
	})

	mux.HandleFunc("/api/quit", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		go func() {
			time.Sleep(150 * time.Millisecond)
			os.Exit(0)
		}()
	})

	mux.Handle("/", fileServer)
	return mux
}

func indexComma(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] == ',' {
			return i
		}
	}
	return -1
}

func handleExportAction(w http.ResponseWriter, store *AppStore, action string, fileName string, zipBytes []byte) {
	switch action {
	case "save_dialog":
		if path, ok := ShowSaveThemeDialog(fileName); ok && path != "" {
			if err := os.WriteFile(path, zipBytes, 0o644); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "savedPath": path, "fileName": filepath.Base(path)})
			return
		}
		// If dialog unsupported (e.g. Linux/browser) or canceled, return download payload if unsupported, else canceled
		if ShowSaveDialogSupported() {
			writeJSON(w, http.StatusOK, map[string]any{"canceled": true})
			return
		}
		fallthrough

	case "download":
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":         true,
			"fileName":   fileName,
			"dataBase64": base64.StdEncoding.EncodeToString(zipBytes),
		})

	case "save_downloads":
		dir := GetDownloadsDir()
		if err := os.MkdirAll(dir, 0o755); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		ts := time.Now().Format("20060102_150405")
		base := fileName
		ext := ""
		if dot := lastDot(fileName); dot >= 0 {
			base = fileName[:dot]
			ext = fileName[dot:]
		}
		finalName := fmt.Sprintf("%s_%s%s", base, ts, ext)
		outPath := filepath.Join(dir, finalName)
		if err := os.WriteFile(outPath, zipBytes, 0o644); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "savedPath": outPath, "fileName": finalName})

	case "apply":
		applyDir := filepath.Join(store.dir, "applied")
		_ = os.MkdirAll(applyDir, 0o755)
		outPath := filepath.Join(applyDir, fileName)
		if err := os.WriteFile(outPath, zipBytes, 0o644); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if err := OpenThemeInTelegram(outPath); err != nil {
			writeJSON(w, http.StatusOK, map[string]any{
				"ok":               true,
				"savedPath":        outPath,
				"fileName":         fileName,
				"telegramLaunched": false,
				"warning":          err.Error(),
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":               true,
			"savedPath":        outPath,
			"fileName":         fileName,
			"telegramLaunched": true,
		})

	case "live_watch":
		liveDir := filepath.Join(store.dir, "live")
		_ = os.MkdirAll(liveDir, 0o755)
		outPath := filepath.Join(liveDir, "TelegramMonet.tdesktop-palette")
		if err := os.WriteFile(outPath, zipBytes, 0o644); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":        true,
			"savedPath": outPath,
			"fileName":  "TelegramMonet.tdesktop-palette",
		})

	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown action: " + action})
	}
}

func ShowSaveDialogSupported() bool {
	return runtime.GOOS == "windows" || runtime.GOOS == "darwin"
}

func lastDot(s string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '.' {
			return i
		}
	}
	return -1
}

func main() {
	headlessAddr := flag.String("listen", "", "Run HTTP server only at address (e.g. 127.0.0.1:8787) without opening native window")
	flag.Parse()

	store := NewAppStore(GetAppDataDir())
	handler := createServerMux(store)

	if *headlessAddr != "" {
		log.Printf("Serving Telegram Monet Desktop at http://%s", *headlessAddr)
		log.Fatal(http.ListenAndServe(*headlessAddr, handler))
		return
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	url := fmt.Sprintf("http://%s", ln.Addr().String())

	go func() {
		if err := http.Serve(ln, handler); err != nil {
			log.Printf("HTTP server stopped: %v", err)
		}
	}()

	LaunchDesktopWindow(url)
}
