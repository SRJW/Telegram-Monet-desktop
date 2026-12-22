package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type ThemeGenOptions struct {
	IsDark             bool   `json:"isDark"`
	IsAmoled           bool   `json:"isAmoled"`
	IsGradient         bool   `json:"isGradient"`
	IsAvatarGradient   bool   `json:"isAvatarGradient"`
	IsNicknameColorful bool   `json:"isNicknameColorful"`
	IsAlterOutColor    bool   `json:"isAlterOutColor"`
	IsUseDivider       bool   `json:"isUseDivider"`
	WallpaperMode      string `json:"wallpaperMode"` // "auto", "none", "custom"
	WallpaperBase64    string `json:"wallpaperBase64,omitempty"`
	WallpaperTiled     bool   `json:"wallpaperTiled,omitempty"`
	WallpaperExt       string `json:"wallpaperExt,omitempty"` // "png" or "jpg"
	ThemeName          string `json:"themeName,omitempty"`
}

type ThemeEntry struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	Comment     string `json:"comment"`
	Category    string `json:"category"`
	ResolvedHex string `json:"resolvedHex"`
}

type ParsedTheme struct {
	FileName        string       `json:"fileName"`
	IsZip           bool         `json:"isZip"`
	IsDark          bool         `json:"isDark"`
	Entries         []ThemeEntry `json:"entries"`
	WallpaperName   string       `json:"wallpaperName,omitempty"`
	WallpaperBase64 string       `json:"wallpaperBase64,omitempty"`
	WallpaperTiled  bool         `json:"wallpaperTiled"`
	HasWallpaper    bool         `json:"hasWallpaper"`
}

var hexColorRegex = regexp.MustCompile(`^#([0-9a-fA-F]{6})([0-9a-fA-F]{2})?$`)
var shortHexRegex = regexp.MustCompile(`^#([0-9a-fA-F]{3,4})$`)

func CategorizeThemeKey(key string) string {
	switch {
	case strings.HasPrefix(key, "historyPeer") || strings.HasPrefix(key, "contacts") || strings.HasPrefix(key, "profile"):
		return "peers"
	case strings.HasPrefix(key, "sideBar") || strings.HasPrefix(key, "mainMenu"):
		return "sidebar"
	case strings.HasPrefix(key, "dialogs") || strings.HasPrefix(key, "searchedBar") || strings.HasPrefix(key, "topBar"):
		return "dialogs"
	case strings.HasPrefix(key, "history") || strings.HasPrefix(key, "msg") || strings.HasPrefix(key, "botKb") ||
		strings.HasPrefix(key, "emoji") || strings.HasPrefix(key, "sticker") || strings.HasPrefix(key, "mediaIn") ||
		strings.HasPrefix(key, "mediaOut") || strings.HasPrefix(key, "youtube") || strings.HasPrefix(key, "video") ||
		strings.HasPrefix(key, "toast") || strings.HasPrefix(key, "reportSpam") || strings.HasPrefix(key, "importantTooltip") ||
		strings.HasPrefix(key, "spellUnderline"):
		return "chat"
	case strings.HasPrefix(key, "activeButton") || strings.HasPrefix(key, "lightButton") || strings.HasPrefix(key, "attentionButton") ||
		strings.HasPrefix(key, "outlineButton") || strings.HasPrefix(key, "activeLine") || strings.HasPrefix(key, "placeholder") ||
		strings.HasPrefix(key, "input") || strings.HasPrefix(key, "filterInput") || strings.HasPrefix(key, "checkbox") ||
		strings.HasPrefix(key, "slider") || strings.HasPrefix(key, "menu") || strings.HasPrefix(key, "cancelIcon"):
		return "buttons"
	case strings.HasPrefix(key, "call") || strings.HasPrefix(key, "groupCall") || strings.HasPrefix(key, "mediaview") ||
		strings.HasPrefix(key, "mediaPlayer") || strings.HasPrefix(key, "songCover"):
		return "calls_media"
	case strings.HasPrefix(key, "title") || strings.HasPrefix(key, "tray") || strings.HasPrefix(key, "wallet") ||
		strings.HasPrefix(key, "outdat"):
		return "title_tray"
	case strings.HasPrefix(key, "box") || strings.HasPrefix(key, "payments") || strings.HasPrefix(key, "members") ||
		strings.HasPrefix(key, "intro") || strings.HasPrefix(key, "notification") || strings.HasPrefix(key, "changePhone") ||
		strings.HasPrefix(key, "overview") || strings.HasPrefix(key, "photo") || strings.HasPrefix(key, "mapPoint"):
		return "boxes"
	default:
		return "window"
	}
}

func NormalizeHexColor(val string) (string, bool) {
	v := strings.TrimSpace(val)
	if hexColorRegex.MatchString(v) {
		return strings.ToLower(v), true
	}
	if m := shortHexRegex.FindStringSubmatch(v); len(m) == 2 {
		s := strings.ToLower(m[1])
		out := "#" + string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
		if len(s) == 4 {
			out += string([]byte{s[3], s[3]})
		}
		return out, true
	}
	return "", false
}

func parseHexRGBA(hex string) color.NRGBA {
	norm, ok := NormalizeHexColor(hex)
	if !ok {
		return color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	}
	h := strings.TrimPrefix(norm, "#")
	r, _ := strconv.ParseUint(h[0:2], 16, 8)
	g, _ := strconv.ParseUint(h[2:4], 16, 8)
	b, _ := strconv.ParseUint(h[4:6], 16, 8)
	a := uint64(255)
	if len(h) == 8 {
		a, _ = strconv.ParseUint(h[6:8], 16, 8)
	}
	return color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: uint8(a)}
}

func resolveColorValue(val string, lookup map[string]string, depth int) string {
	if depth > 10 {
		return "#888888"
	}
	if norm, ok := NormalizeHexColor(val); ok {
		return norm
	}
	key := strings.TrimSpace(val)
	if next, ok := lookup[key]; ok {
		return resolveColorValue(next, lookup, depth+1)
	}
	return "#888888"
}

func isHexDark(hex string) bool {
	c := parseHexRGBA(hex)
	lum := 0.2126*float64(c.R)/255.0 + 0.7152*float64(c.G)/255.0 + 0.0722*float64(c.B)/255.0
	return lum < 0.45
}

func GenerateSolidWallpaperPNG(hex string) ([]byte, error) {
	c := parseHexRGBA(hex)
	c.A = 255
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func GenerateGradientWallpaperPNG(hex1, hex2 string) ([]byte, error) {
	c1 := parseHexRGBA(hex1)
	c2 := parseHexRGBA(hex2)
	const w, h = 256, 256
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := (float64(x)/float64(w-1) + float64(y)/float64(h-1)) * 0.5
			r := uint8(float64(c1.R)*(1-t) + float64(c2.R)*t)
			g := uint8(float64(c1.G)*(1-t) + float64(c2.G)*t)
			b := uint8(float64(c1.B)*(1-t) + float64(c2.B)*t)
			img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func RenderColorsText(colors map[string]string, headerComment string) string {
	var sb strings.Builder
	if headerComment != "" {
		sb.WriteString(headerComment)
		if !strings.HasSuffix(headerComment, "\n") {
			sb.WriteString("\n")
		}
	} else {
		sb.WriteString("// Generated by Telegram Monet Desktop\n")
	}

	baseEntries := ParseBaseEntries()
	seen := make(map[string]bool, len(baseEntries))

	for _, entry := range baseEntries {
		seen[entry.Key] = true
		val, ok := colors[entry.Key]
		if !ok || strings.TrimSpace(val) == "" {
			val = entry.Value
		}
		if entry.Comment != "" {
			sb.WriteString(fmt.Sprintf("%s: %s; %s\n", entry.Key, val, entry.Comment))
		} else {
			sb.WriteString(fmt.Sprintf("%s: %s;\n", entry.Key, val))
		}
	}

	var extras []string
	for k := range colors {
		if !seen[k] {
			extras = append(extras, k)
		}
	}
	sort.Strings(extras)
	if len(extras) > 0 {
		sb.WriteString("\n// Additional custom keys\n")
		for _, k := range extras {
			sb.WriteString(fmt.Sprintf("%s: %s;\n", k, colors[k]))
		}
	}

	return sb.String()
}

func BuildZipArchive(colorsText string, wallpaperBytes []byte, wallpaperFileName string) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	w, err := zw.Create("colors.tdesktop-theme")
	if err != nil {
		return nil, err
	}
	if _, err := w.Write([]byte(colorsText)); err != nil {
		return nil, err
	}

	if len(wallpaperBytes) > 0 && wallpaperFileName != "" {
		ww, err := zw.Create(wallpaperFileName)
		if err != nil {
			return nil, err
		}
		if _, err := ww.Write(wallpaperBytes); err != nil {
			return nil, err
		}
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func DefaultThemeFileName(opts ThemeGenOptions) string {
	if opts.ThemeName != "" {
		clean := strings.TrimSpace(opts.ThemeName)
		if !strings.HasSuffix(strings.ToLower(clean), ".tdesktop-theme") {
			clean += ".tdesktop-theme"
		}
		return clean
	}
	if !opts.IsDark {
		return "Monet Light.tdesktop-theme"
	}
	if opts.IsAmoled {
		return "Monet Amoled.tdesktop-theme"
	}
	return "Monet Dark.tdesktop-theme"
}

func BuildMonetThemeZip(tokens map[string]string, opts ThemeGenOptions) ([]byte, string, error) {
	colors := GenerateMonetThemeColors(tokens, opts)
	modeLabel := "Light"
	if opts.IsDark {
		if opts.IsAmoled {
			modeLabel = "AMOLED Dark"
		} else {
			modeLabel = "Dark"
		}
	}
	header := fmt.Sprintf("// Telegram Monet Desktop (%s)\n// Generated automatically with Material You tokens\n\n", modeLabel)
	colorsText := RenderColorsText(colors, header)

	var wallBytes []byte
	var wallName string

	switch opts.WallpaperMode {
	case "none":
		// Colors only
	case "custom":
		if opts.WallpaperBase64 != "" {
			rawB64 := opts.WallpaperBase64
			if idx := strings.Index(rawB64, ","); idx >= 0 {
				rawB64 = rawB64[idx+1:]
			}
			decoded, err := base64.StdEncoding.DecodeString(rawB64)
			if err == nil && len(decoded) > 0 {
				wallBytes = decoded
				ext := "png"
				if strings.ToLower(opts.WallpaperExt) == "jpg" || strings.ToLower(opts.WallpaperExt) == "jpeg" {
					ext = "jpg"
				}
				if opts.WallpaperTiled {
					wallName = "tiled." + ext
				} else {
					wallName = "background." + ext
				}
			}
		}
	default: // "auto"
		wallName = "background.png"
		if opts.IsDark {
			if opts.IsAmoled {
				wallBytes, _ = GenerateSolidWallpaperPNG(tokens["n1_1000"])
			} else if opts.IsGradient {
				wallBytes, _ = GenerateGradientWallpaperPNG(tokens["n1_900"], tokens["n2_800"])
			} else {
				wallBytes, _ = GenerateSolidWallpaperPNG(tokens["n1_900"])
			}
		} else {
			if opts.IsGradient {
				wallBytes, _ = GenerateGradientWallpaperPNG(tokens["n1_50"], tokens["a2_100"])
			} else {
				wallBytes, _ = GenerateSolidWallpaperPNG(tokens["a2_50"])
			}
		}
	}

	zipBytes, err := BuildZipArchive(colorsText, wallBytes, wallName)
	if err != nil {
		return nil, "", err
	}
	return zipBytes, DefaultThemeFileName(opts), nil
}

func ParseThemeBytes(fileName string, data []byte) (*ParsedTheme, error) {
	result := &ParsedTheme{
		FileName: fileName,
	}

	var colorsContent string

	if len(data) >= 4 && data[0] == 'P' && data[1] == 'K' {
		result.IsZip = true
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, fmt.Errorf("invalid zip theme: %w", err)
		}
		for _, f := range zr.File {
			lower := strings.ToLower(f.Name)
			rc, err := f.Open()
			if err != nil {
				continue
			}
			var buf bytes.Buffer
			_, _ = buf.ReadFrom(rc)
			rc.Close()

			switch {
			case lower == "colors.tdesktop-theme" || lower == "colors.tdesktop-palette":
				colorsContent = buf.String()
			case lower == "background.png" || lower == "background.jpg" || lower == "background.jpeg" ||
				lower == "tiled.png" || lower == "tiled.jpg" || lower == "tiled.jpeg":
				result.HasWallpaper = true
				result.WallpaperName = f.Name
				result.WallpaperTiled = strings.HasPrefix(lower, "tiled.")
				result.WallpaperBase64 = base64.StdEncoding.EncodeToString(buf.Bytes())
			}
		}
		if colorsContent == "" {
			return nil, fmt.Errorf("colors.tdesktop-theme not found inside archive")
		}
	} else {
		colorsContent = string(data)
	}

	lookup := make(map[string]string)
	var rawEntries []ThemeEntry

	for _, line := range strings.Split(colorsContent, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") {
			continue
		}
		m := baseEntryRegex.FindStringSubmatch(trimmed)
		if len(m) == 4 {
			key := strings.TrimSpace(m[1])
			val := strings.TrimSpace(m[2])
			comment := strings.TrimSpace(m[3])
			lookup[key] = val
			rawEntries = append(rawEntries, ThemeEntry{
				Key:      key,
				Value:    val,
				Comment:  comment,
				Category: CategorizeThemeKey(key),
			})
		}
	}

	for i := range rawEntries {
		rawEntries[i].ResolvedHex = resolveColorValue(rawEntries[i].Value, lookup, 0)
	}

	result.Entries = rawEntries
	if bgHex, ok := lookup["windowBg"]; ok {
		resolved := resolveColorValue(bgHex, lookup, 0)
		result.IsDark = isHexDark(resolved)
	}

	return result, nil
}

func ApplyMonetActionToParsedTheme(theme *ParsedTheme, tokens map[string]string, opts ThemeGenOptions, action string) *ParsedTheme {
	out := &ParsedTheme{
		FileName:        theme.FileName,
		IsZip:           true,
		IsDark:          theme.IsDark,
		WallpaperName:   theme.WallpaperName,
		WallpaperBase64: theme.WallpaperBase64,
		WallpaperTiled:  theme.WallpaperTiled,
		HasWallpaper:    theme.HasWallpaper,
	}

	lookup := make(map[string]string, len(theme.Entries))
	for _, e := range theme.Entries {
		lookup[e.Key] = e.Value
	}

	switch action {
	case "full":
		monetColors := GenerateMonetThemeColors(tokens, opts)
		out.IsDark = opts.IsDark
		existing := make(map[string]bool, len(theme.Entries))
		for _, e := range theme.Entries {
			existing[e.Key] = true
			val := e.Value
			if mv, ok := monetColors[e.Key]; ok {
				val = mv
			}
			lookup[e.Key] = val
			out.Entries = append(out.Entries, ThemeEntry{
				Key:      e.Key,
				Value:    val,
				Comment:  e.Comment,
				Category: e.Category,
			})
		}
		for _, base := range ParseBaseEntries() {
			if !existing[base.Key] {
				val := base.Value
				if mv, ok := monetColors[base.Key]; ok {
					val = mv
				}
				lookup[base.Key] = val
				out.Entries = append(out.Entries, ThemeEntry{
					Key:      base.Key,
					Value:    val,
					Comment:  base.Comment,
					Category: CategorizeThemeKey(base.Key),
				})
			}
		}

	case "accents":
		accentOpts := opts
		accentOpts.IsDark = theme.IsDark
		monetColors := GenerateMonetThemeColors(tokens, accentOpts)
		accentKeys := map[string]bool{
			"windowBgActive": true, "windowFgActive": true, "windowActiveTextFg": true,
			"windowBoldFgOver": true, "activeButtonBg": true, "activeButtonBgOver": true,
			"activeButtonBgRipple": true, "activeButtonFg": true, "activeButtonSecondaryFg": true,
			"activeLineFg": true, "lightButtonFg": true, "lightButtonFgOver": true,
			"outlineButtonOutlineFg": true, "menuIconFgOver": true, "filterInputBorderFg": true,
			"sliderBgActive": true, "dialogsBgActive": true, "dialogsNameFgActive": true,
			"dialogsTextFgActive": true, "dialogsDateFgActive": true, "dialogsUnreadBg": true,
			"dialogsUnreadFg": true, "dialogsUnreadBgActive": true, "dialogsUnreadFgActive": true,
			"dialogsVerifiedIconBg": true, "dialogsVerifiedIconFg": true, "dialogsSentIconFg": true,
			"dialogsTextFgService": true, "emojiIconFgActive": true, "historyLinkInFg": true,
			"historyLinkOutFg": true, "historyOutIconFg": true, "historyOutIconFgSelected": true,
			"historySendIconFg": true, "historySendIconFgOver": true, "historyReplyIconFg": true,
			"msgOutBg": true, "msgOutBgSelected": true, "historyTextOutFg": true,
			"msgOutDateFg": true, "msgOutServiceFg": true, "msgOutReplyBarColor": true,
			"msgOutReplyBarSelColor": true, "msgInServiceFg": true, "msgInReplyBarColor": true,
			"msgInReplyBarSelColor": true, "msgFileInBg": true, "msgFileInBgOver": true,
			"msgWaveformInActive": true, "msgWaveformOutActive": true,
			"sideBarBgActive": true, "sideBarTextFgActive": true, "sideBarIconFgActive": true,
			"sideBarBadgeBg": true, "sideBarBadgeFg": true, "trayCounterBg": true,
			"profileVerifiedCheckBg": true, "profileAdminStartFg": true,
			"mediaPlayerActiveFg": true, "mainMenuCoverBg": true, "mainMenuCoverFg": true,
			"callBarBg": true, "callBarFg": true,
		}
		for _, e := range theme.Entries {
			val := e.Value
			if accentKeys[e.Key] {
				if mv, ok := monetColors[e.Key]; ok {
					val = mv
				}
			}
			lookup[e.Key] = val
			out.Entries = append(out.Entries, ThemeEntry{
				Key:      e.Key,
				Value:    val,
				Comment:  e.Comment,
				Category: e.Category,
			})
		}

	case "amoled":
		out.IsDark = true
		amoledBgKeys := map[string]bool{
			"windowBg": true, "dialogsBg": true, "sideBarBg": true, "mainMenuBg": true,
			"boxBg": true, "boxSearchBg": true, "topBarBg": true, "emojiPanBg": true,
			"emojiPanHeaderBg": true, "historyComposeAreaBg": true, "historyPinnedBg": true,
			"historyReplyBg": true, "historyComposeButtonBg": true, "contactsBg": true,
			"menuBg": true, "lightButtonBg": true, "outlineButtonBg": true,
			"titleBg": true, "titleBgActive": true, "titleButtonBg": true,
			"mediaPlayerBg": true, "mediaviewFileBg": true, "notificationBg": true,
			"introBg": true, "searchedBarBg": true,
		}
		amoledElevatedKeys := map[string]bool{
			"windowBgOver": true, "dialogsBgOver": true, "msgInBg": true,
			"emojiPanCategories": true, "historyToDownBg": true, "historyUnreadBarBg": true,
		}
		for _, e := range theme.Entries {
			val := e.Value
			if amoledBgKeys[e.Key] {
				val = "#000000"
			} else if amoledElevatedKeys[e.Key] {
				val = "#111111"
			}
			lookup[e.Key] = val
			out.Entries = append(out.Entries, ThemeEntry{
				Key:      e.Key,
				Value:    val,
				Comment:  e.Comment,
				Category: e.Category,
			})
		}
		if wallPng, err := GenerateSolidWallpaperPNG("#000000"); err == nil {
			out.HasWallpaper = true
			out.WallpaperName = "background.png"
			out.WallpaperTiled = false
			out.WallpaperBase64 = base64.StdEncoding.EncodeToString(wallPng)
		}

	case "nicknames":
		nickColor := tokens["a1_300"]
		if !theme.IsDark {
			nickColor = tokens["a1_600"]
		}
		if nickColor == "" {
			nickColor = "#7f67be"
		}
		for _, e := range theme.Entries {
			val := e.Value
			if strings.HasPrefix(e.Key, "historyPeer") && strings.Contains(e.Key, "NameFg") {
				val = nickColor
			}
			lookup[e.Key] = val
			out.Entries = append(out.Entries, ThemeEntry{
				Key:      e.Key,
				Value:    val,
				Comment:  e.Comment,
				Category: e.Category,
			})
		}
	default:
		out.Entries = append(out.Entries, theme.Entries...)
	}

	for i := range out.Entries {
		out.Entries[i].ResolvedHex = resolveColorValue(out.Entries[i].Value, lookup, 0)
	}

	return out
}

func BuildZipFromParsedTheme(theme *ParsedTheme) ([]byte, string, error) {
	var sb strings.Builder
	sb.WriteString("// Modified with Telegram Monet Desktop\n\n")
	for _, e := range theme.Entries {
		if e.Comment != "" {
			sb.WriteString(fmt.Sprintf("%s: %s; %s\n", e.Key, e.Value, e.Comment))
		} else {
			sb.WriteString(fmt.Sprintf("%s: %s;\n", e.Key, e.Value))
		}
	}

	var wallBytes []byte
	wallName := ""
	if theme.HasWallpaper && theme.WallpaperBase64 != "" {
		rawB64 := theme.WallpaperBase64
		if idx := strings.Index(rawB64, ","); idx >= 0 {
			rawB64 = rawB64[idx+1:]
		}
		if decoded, err := base64.StdEncoding.DecodeString(rawB64); err == nil && len(decoded) > 0 {
			wallBytes = decoded
			wallName = theme.WallpaperName
			if wallName == "" {
				if theme.WallpaperTiled {
					wallName = "tiled.png"
				} else {
					wallName = "background.png"
				}
			}
		}
	}

	zipBytes, err := BuildZipArchive(sb.String(), wallBytes, wallName)
	if err != nil {
		return nil, "", err
	}

	name := strings.TrimSpace(theme.FileName)
	if name == "" {
		name = "Modified Theme.tdesktop-theme"
	}
	if !strings.HasSuffix(strings.ToLower(name), ".tdesktop-theme") {
		name = strings.TrimSuffix(name, ".tdesktop-palette") + ".tdesktop-theme"
	}
	return zipBytes, name, nil
}
