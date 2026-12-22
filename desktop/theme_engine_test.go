package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func sampleTokens() map[string]string {
	return map[string]string{
		"a1_0":           "#ffffff",
		"a1_50":          "#f6edff",
		"a1_100":         "#eaddff",
		"a1_200":         "#d0bcff",
		"a1_300":         "#b69df8",
		"a1_400":         "#9a82db",
		"a1_500":         "#7f67be",
		"a1_600":         "#6650a4",
		"a1_700":         "#4f378b",
		"a1_800":         "#381e72",
		"a1_900":         "#21005d",
		"a1_1000":        "#000000",
		"a2_50":          "#f5eefa",
		"a2_100":         "#e8def8",
		"a2_200":         "#ccc2dc",
		"a2_600":         "#625b71",
		"a2_700":         "#4a4458",
		"a3_200":         "#efb8c8",
		"a3_400":         "#b58392",
		"a3_500":         "#986977",
		"a3_600":         "#7d5260",
		"a3_700":         "#633b48",
		"n1_0":           "#ffffff",
		"n1_10":          "#fffbff",
		"n1_50":          "#f4eff4",
		"n1_100":         "#e6e0e9",
		"n1_200":         "#cac4d0",
		"n1_400":         "#938f99",
		"n1_500":         "#79747e",
		"n1_600":         "#605d62",
		"n1_700":         "#484649",
		"n1_900":         "#1c1b1f",
		"n1_1000":        "#000000",
		"n2_200":         "#cac4d0",
		"n2_300":         "#aea9b4",
		"n2_600":         "#605d72",
		"n2_700":         "#49454f",
		"n2_800":         "#322f37",
		"monetRedLight":  "#b3261e",
		"monetRedDark":   "#f2b8b5",
		"monetGreenCall": "#4caf50",
		"monetRedCall":   "#ef5350",
	}
}

func TestParseBaseEntriesCount(t *testing.T) {
	entries := ParseBaseEntries()
	if len(entries) < 500 {
		t.Fatalf("expected >= 500 official tdesktop base keys, got %d", len(entries))
	}
}

func TestGenerateMonetThemeZipLightAndDarkAmoled(t *testing.T) {
	tokens := sampleTokens()

	// Light theme with Auto wallpaper
	lightZip, lightName, err := BuildMonetThemeZip(tokens, ThemeGenOptions{
		IsDark:             false,
		IsNicknameColorful: true,
		IsAlterOutColor:    false,
		WallpaperMode:      "auto",
	})
	if err != nil {
		t.Fatalf("BuildMonetThemeZip light failed: %v", err)
	}
	if lightName != "Monet Light.tdesktop-theme" {
		t.Fatalf("unexpected light filename: %s", lightName)
	}
	parsedLight, err := ParseThemeBytes(lightName, lightZip)
	if err != nil {
		t.Fatalf("ParseThemeBytes light failed: %v", err)
	}
	if parsedLight.IsDark {
		t.Fatalf("expected light theme to have IsDark=false")
	}
	if !parsedLight.HasWallpaper {
		t.Fatalf("expected auto wallpaper in light theme")
	}
	if len(parsedLight.Entries) < 500 {
		t.Fatalf("expected >= 500 keys in generated theme, got %d", len(parsedLight.Entries))
	}

	// Dark AMOLED theme without wallpaper
	amoledZip, amoledName, err := BuildMonetThemeZip(tokens, ThemeGenOptions{
		IsDark:        true,
		IsAmoled:      true,
		WallpaperMode: "none",
	})
	if err != nil {
		t.Fatalf("BuildMonetThemeZip amoled failed: %v", err)
	}
	if amoledName != "Monet Amoled.tdesktop-theme" {
		t.Fatalf("unexpected amoled filename: %s", amoledName)
	}
	parsedAmoled, err := ParseThemeBytes(amoledName, amoledZip)
	if err != nil {
		t.Fatalf("ParseThemeBytes amoled failed: %v", err)
	}
	if !parsedAmoled.IsDark {
		t.Fatalf("expected amoled theme to have IsDark=true")
	}
	if parsedAmoled.HasWallpaper {
		t.Fatalf("expected no wallpaper when WallpaperMode=none")
	}

	foundBlackWindow := false
	for _, e := range parsedAmoled.Entries {
		if e.Key == "windowBg" && e.ResolvedHex == "#000000" {
			foundBlackWindow = true
		}
	}
	if !foundBlackWindow {
		t.Fatalf("expected windowBg=#000000 in AMOLED mode")
	}
}

func TestSettingsFlagsAffectTheme(t *testing.T) {
	tokens := sampleTokens()

	cNickOn := GenerateMonetThemeColors(tokens, ThemeGenOptions{IsDark: true, IsNicknameColorful: true})
	cNickOff := GenerateMonetThemeColors(tokens, ThemeGenOptions{IsDark: true, IsNicknameColorful: false})
	if cNickOn["historyPeer1NameFg"] != cNickOn["historyPeer2NameFg"] {
		t.Fatalf("expected identical Monet nickname color when IsNicknameColorful=true")
	}
	if cNickOff["historyPeer1NameFg"] == cNickOff["historyPeer2NameFg"] {
		t.Fatalf("expected distinct peer nickname colors when IsNicknameColorful=false")
	}

	cAltOff := GenerateMonetThemeColors(tokens, ThemeGenOptions{IsDark: true, IsAlterOutColor: false})
	cAltOn := GenerateMonetThemeColors(tokens, ThemeGenOptions{IsDark: true, IsAlterOutColor: true})
	if cAltOff["msgOutBg"] == cAltOn["msgOutBg"] {
		t.Fatalf("expected IsAlterOutColor to change msgOutBg")
	}

	cDivOn := GenerateMonetThemeColors(tokens, ThemeGenOptions{IsDark: false, IsUseDivider: true})
	cDivOff := GenerateMonetThemeColors(tokens, ThemeGenOptions{IsDark: false, IsUseDivider: false})
	if cDivOn["menuSeparatorFg"] == cDivOff["menuSeparatorFg"] {
		t.Fatalf("expected IsUseDivider to change menuSeparatorFg")
	}
}

func TestParseAndModifyPlainTextAndZipTheme(t *testing.T) {
	plain := []byte("// Custom theme\nwindowBg: #202020;\nwindowFg: #eeeeee;\nwindowFgOver: windowFg;\nmsgOutBg: #114488;\nhistoryPeer1NameFg: #ff0000;\n")
	parsed, err := ParseThemeBytes("custom.tdesktop-theme", plain)
	if err != nil {
		t.Fatalf("ParseThemeBytes plain failed: %v", err)
	}
	if len(parsed.Entries) != 5 {
		t.Fatalf("expected 5 entries, got %d", len(parsed.Entries))
	}
	if parsed.Entries[2].ResolvedHex != "#eeeeee" {
		t.Fatalf("expected variable windowFgOver to resolve to #eeeeee, got %s", parsed.Entries[2].ResolvedHex)
	}

	// Apply Monet accents while preserving windowBg
	modified := ApplyMonetActionToParsedTheme(parsed, sampleTokens(), ThemeGenOptions{}, "accents")
	var foundBg, foundMsgOut string
	for _, e := range modified.Entries {
		if e.Key == "windowBg" {
			foundBg = e.Value
		}
		if e.Key == "msgOutBg" {
			foundMsgOut = e.Value
		}
	}
	if foundBg != "#202020" {
		t.Fatalf("accents mode should preserve windowBg, got %s", foundBg)
	}
	if foundMsgOut == "#114488" {
		t.Fatalf("accents mode should recolor msgOutBg")
	}

	// Round-trip back to ZIP
	zipBytes, outName, err := BuildZipFromParsedTheme(modified)
	if err != nil {
		t.Fatalf("BuildZipFromParsedTheme failed: %v", err)
	}
	if !strings.HasSuffix(outName, ".tdesktop-theme") {
		t.Fatalf("expected .tdesktop-theme suffix, got %s", outName)
	}
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil || len(zr.File) == 0 {
		t.Fatalf("expected valid zip archive, err=%v", err)
	}
}

func TestHTTPAPIWorkflow(t *testing.T) {
	store := NewAppStore(t.TempDir())
	handler := createServerMux(store)

	// 1. GET /api/state
	req := httptest.NewRequest(http.MethodGet, "/api/state", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/state returned %d", rec.Code)
	}

	// 2. POST /api/palettes
	palBody, _ := json.Marshal(PaletteItem{Name: "Ocean", HexColor: "#0077b6", ArgbColor: -16746570, Scheme: "VIBRANT"})
	req = httptest.NewRequest(http.MethodPost, "/api/palettes", bytes.NewReader(palBody))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/palettes returned %d", rec.Code)
	}

	// 3. POST /api/theme/generate download
	genBody, _ := json.Marshal(map[string]any{
		"action":  "download",
		"tokens":  sampleTokens(),
		"options": ThemeGenOptions{IsDark: true, WallpaperMode: "auto"},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/theme/generate", bytes.NewReader(genBody))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/theme/generate returned %d", rec.Code)
	}
	var genResp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &genResp)
	b64, _ := genResp["dataBase64"].(string)
	rawZip, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || len(rawZip) < 100 {
		t.Fatalf("expected valid base64 zip payload")
	}
}
