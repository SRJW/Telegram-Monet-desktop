package main

import (
	_ "embed"
	"fmt"
	"regexp"
	"strings"
)

//go:embed assets/day-custom-base.txt
var dayCustomBaseText string

type BaseThemeEntry struct {
	Key     string
	Value   string
	Comment string
}

var baseEntryRegex = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*:\s*([^;]+);(.*)$`)

func ParseBaseEntries() []BaseThemeEntry {
	lines := strings.Split(dayCustomBaseText, "\n")
	entries := make([]BaseThemeEntry, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		m := baseEntryRegex.FindStringSubmatch(line)
		if len(m) == 4 {
			entries = append(entries, BaseThemeEntry{
				Key:     strings.TrimSpace(m[1]),
				Value:   strings.TrimSpace(m[2]),
				Comment: strings.TrimSpace(m[3]),
			})
		}
	}
	return entries
}

func withAlpha(hex6 string, alphaHex string) string {
	h := strings.TrimPrefix(strings.TrimSpace(hex6), "#")
	if len(h) >= 6 {
		h = h[:6]
	} else {
		h = "000000"
	}
	return "#" + strings.ToLower(h) + strings.ToLower(alphaHex)
}

// GenerateMonetThemeColors produces a complete map of Telegram Desktop theme keys
// from a Monet token map (a1_0..n2_1000, monetRedLight, etc.) and user settings.
func GenerateMonetThemeColors(tokens map[string]string, opts ThemeGenOptions) map[string]string {
	t := func(name string, fallback string) string {
		if v, ok := tokens[name]; ok && v != "" {
			return strings.ToLower(v)
		}
		return fallback
	}

	isDark := opts.IsDark
	isAmoled := isDark && opts.IsAmoled
	isGrad := opts.IsGradient
	isAvatarGrad := opts.IsAvatarGradient
	isNickColor := opts.IsNicknameColorful
	isAlterOut := opts.IsAlterOutColor
	isDivider := opts.IsUseDivider

	colors := make(map[string]string, 560)

	// Surface & foreground foundation
	var (
		bg           string
		bgSurface    string
		bgElevated   string
		bgRipple     string
		chatWallBg   string
		fg           string
		fgOver       string
		fgSub        string
		fgSubOver    string
		fgBold       string
		fgBoldOver   string
		accent       string
		accentOver   string
		accentRipple string
		accentText   string
		onAccent     string
		onAccentSec  string
		activeChatBg string
		activeChatFg string
		activeChatSub string
		dividerCol   string
		shadowCol    string
		msgInBg      string
		msgInBgSel   string
		msgOutBg     string
		msgOutBgSel  string
		msgOutFg     string
		msgOutDate   string
		msgOutSvc    string
		msgOutLink   string
		msgOutIcon   string
		msgOutBar    string
		msgOutMono   string
		msgOutFile   string
		errRed       string
		okGreen      string
	)

	if isDark {
		if isAmoled {
			bg = t("n1_1000", "#000000")
			bgSurface = t("n1_900", "#141218")
			bgElevated = t("n2_800", "#27232e")
			bgRipple = t("n2_700", "#3a3542")
			chatWallBg = t("n1_1000", "#000000")
		} else {
			bg = t("n1_900", "#141218")
			bgSurface = t("n2_800", "#27232e")
			bgElevated = t("n2_700", "#3a3542")
			bgRipple = t("n2_600", "#514c5b")
			chatWallBg = t("n1_900", "#141218")
		}
		fg = t("n1_50", "#f3eff7")
		fgOver = t("n1_10", "#fffbff")
		fgSub = t("n2_300", "#b2abb9")
		fgSubOver = t("n2_200", "#cec7d5")
		fgBold = t("n1_50", "#f3eff7")
		fgBoldOver = t("a1_200", "#d0bcff")

		if isGrad {
			accent = t("a1_400", "#9a82db")
			accentOver = t("a1_300", "#b69df8")
			accentRipple = t("a1_500", "#7f67be")
			onAccent = t("n1_1000", "#000000")
			onAccentSec = t("n1_900", "#1c1b1f")
		} else {
			accent = t("a1_300", "#b69df8")
			accentOver = t("a1_200", "#d0bcff")
			accentRipple = t("a1_400", "#9a82db")
			onAccent = t("n1_900", "#1c1b1f")
			onAccentSec = t("n1_800", "#313033")
		}
		accentText = t("a1_200", "#d0bcff")

		if isGrad {
			activeChatBg = t("a1_700", "#4f378b")
		} else {
			activeChatBg = t("a2_700", "#4a4458")
		}
		activeChatFg = t("n1_50", "#f3eff7")
		activeChatSub = t("n2_200", "#cec7d5")

		if isDivider {
			dividerCol = t("n1_700", "#484649")
			shadowCol = "#00000044"
		} else {
			dividerCol = bg
			shadowCol = "#00000018"
		}

		msgInBg = bgSurface
		msgInBgSel = bgElevated

		if isAlterOut {
			// Alternative dark outgoing: deep rich Monet bubble with light text
			if isGrad {
				msgOutBg = t("a1_700", "#4f378b")
				msgOutBgSel = t("a1_600", "#6650a4")
			} else {
				msgOutBg = t("a1_800", "#381e72")
				msgOutBgSel = t("a1_700", "#4f378b")
			}
			msgOutFg = t("n1_50", "#f3eff7")
			msgOutDate = t("a1_200", "#d0bcff")
			msgOutSvc = t("a1_200", "#d0bcff")
			msgOutLink = t("a1_100", "#eaddff")
			msgOutIcon = t("a1_200", "#d0bcff")
			msgOutBar = t("a1_300", "#b69df8")
			msgOutMono = t("a3_200", "#efb8c8")
			msgOutFile = t("a1_500", "#7f67be")
		} else {
			// Classic Telegram-Monet dark outgoing: pastel Monet bubble with dark text
			if isGrad {
				msgOutBg = t("a1_200", "#d0bcff")
				msgOutBgSel = t("a1_300", "#b69df8")
			} else {
				msgOutBg = t("a1_100", "#eaddff")
				msgOutBgSel = t("a1_200", "#d0bcff")
			}
			msgOutFg = t("n1_900", "#1c1b1f")
			msgOutDate = t("n1_700", "#484649")
			msgOutSvc = t("a1_700", "#4f378b")
			msgOutLink = t("a1_800", "#381e72")
			msgOutIcon = t("a1_700", "#4f378b")
			msgOutBar = t("a1_600", "#6650a4")
			msgOutMono = t("a1_800", "#381e72")
			msgOutFile = t("a1_600", "#6650a4")
		}

		errRed = t("monetRedDark", "#f2b8b5")
		okGreen = t("monetGreenCall", "#4caf50")
	} else {
		// Light theme
		bg = t("n1_50", "#f4eff4")
		bgSurface = t("n1_100", "#e6e0e9")
		bgElevated = t("a2_100", "#e8def8")
		bgRipple = t("a2_200", "#ccc2dc")
		chatWallBg = t("a2_50", "#f5eefa")

		fg = t("n1_900", "#1c1b1f")
		fgOver = t("n1_1000", "#000000")
		fgSub = t("n1_500", "#79747e")
		fgSubOver = t("n1_600", "#605d62")
		fgBold = t("n1_900", "#1c1b1f")
		fgBoldOver = t("a1_700", "#4f378b")

		if isGrad {
			accent = t("a1_500", "#7f67be")
			accentOver = t("a1_600", "#6650a4")
			accentRipple = t("a1_700", "#4f378b")
		} else {
			accent = t("a1_600", "#6650a4")
			accentOver = t("a1_700", "#4f378b")
			accentRipple = t("a1_800", "#381e72")
		}
		onAccent = t("n1_0", "#ffffff")
		onAccentSec = t("a1_100", "#eaddff")
		accentText = t("a1_600", "#6650a4")

		activeChatBg = accent
		activeChatFg = t("n1_0", "#ffffff")
		activeChatSub = t("a1_50", "#f6edff")

		if isDivider {
			dividerCol = t("n1_200", "#cac4d0")
			shadowCol = "#00000024"
		} else {
			dividerCol = bg
			shadowCol = "#00000012"
		}

		msgInBg = t("n1_0", "#ffffff")
		msgInBgSel = t("a2_100", "#e8def8")

		if isAlterOut {
			// Alternative light outgoing: soft Monet pastel bubble with dark text
			if isGrad {
				msgOutBg = t("a1_200", "#d0bcff")
				msgOutBgSel = t("a1_300", "#b69df8")
			} else {
				msgOutBg = t("a1_100", "#eaddff")
				msgOutBgSel = t("a1_200", "#d0bcff")
			}
			msgOutFg = t("n1_900", "#1c1b1f")
			msgOutDate = t("a1_700", "#4f378b")
			msgOutSvc = t("a1_700", "#4f378b")
			msgOutLink = t("a1_700", "#4f378b")
			msgOutIcon = t("a1_600", "#6650a4")
			msgOutBar = t("a1_600", "#6650a4")
			msgOutMono = t("a1_800", "#381e72")
			msgOutFile = t("a1_600", "#6650a4")
		} else {
			// Classic Telegram-Monet light outgoing: vivid Monet primary bubble with white text
			msgOutBg = accent
			msgOutBgSel = accentOver
			msgOutFg = t("n1_0", "#ffffff")
			msgOutDate = t("a1_100", "#eaddff")
			msgOutSvc = t("n1_0", "#ffffff")
			msgOutLink = t("a1_100", "#eaddff")
			msgOutIcon = t("n1_0", "#ffffff")
			msgOutBar = t("n1_0", "#ffffff")
			msgOutMono = t("a1_50", "#f6edff")
			msgOutFile = t("n1_0", "#ffffff")
		}

		errRed = t("monetRedLight", "#b3261e")
		okGreen = t("monetGreenCall", "#4caf50")
	}

	// Basic window & widgets
	colors["windowBg"] = bg
	colors["windowFg"] = fg
	colors["windowBgOver"] = bgSurface
	colors["windowBgRipple"] = bgRipple
	colors["windowFgOver"] = fgOver
	colors["windowSubTextFg"] = fgSub
	colors["windowSubTextFgOver"] = fgSubOver
	colors["windowBoldFg"] = fgBold
	colors["windowBoldFgOver"] = fgBoldOver
	colors["windowBgActive"] = accent
	colors["windowFgActive"] = onAccent
	colors["windowActiveTextFg"] = accentText
	colors["windowShadowFg"] = "#000000"
	colors["windowShadowFgFallback"] = bgSurface
	colors["shadowFg"] = shadowCol
	colors["slideFadeOutBg"] = "#0000003c"
	colors["slideFadeOutShadowFg"] = "windowShadowFg"
	colors["imageBg"] = "#000000"
	colors["imageBgTransparent"] = bg

	colors["activeButtonBg"] = "windowBgActive"
	colors["activeButtonBgOver"] = accentOver
	colors["activeButtonBgRipple"] = accentRipple
	colors["activeButtonFg"] = "windowFgActive"
	colors["activeButtonFgOver"] = "activeButtonFg"
	colors["activeButtonSecondaryFg"] = onAccentSec
	colors["activeButtonSecondaryFgOver"] = "activeButtonSecondaryFg"
	colors["activeLineFg"] = accent
	colors["activeLineFgError"] = errRed

	colors["lightButtonBg"] = bg
	colors["lightButtonBgOver"] = bgSurface
	colors["lightButtonBgRipple"] = bgRipple
	colors["lightButtonFg"] = accentText
	colors["lightButtonFgOver"] = accentText

	colors["attentionButtonFg"] = errRed
	colors["attentionButtonFgOver"] = "#ffffff"
	colors["attentionButtonBgOver"] = "#b3261e"
	colors["attentionButtonBgRipple"] = "#d5333f"

	colors["outlineButtonBg"] = bg
	colors["outlineButtonBgOver"] = bgSurface
	colors["outlineButtonOutlineFg"] = "windowBgActive"
	colors["outlineButtonBgRipple"] = bgRipple

	colors["menuBg"] = bg
	colors["menuBgOver"] = "windowBgOver"
	colors["menuBgRipple"] = "windowBgRipple"
	colors["menuIconFg"] = fgSub
	colors["menuIconFgOver"] = accentText
	colors["menuSubmenuArrowFg"] = fgSub
	colors["menuFgDisabled"] = t("n1_400", "#938f99")
	colors["menuSeparatorFg"] = dividerCol

	colors["scrollBarBg"] = withAlpha(fgSub, "53")
	colors["scrollBarBgOver"] = withAlpha(fgSub, "80")
	colors["scrollBg"] = "#00000000"
	colors["scrollBgOver"] = withAlpha(bgSurface, "40")

	colors["smallCloseIconFg"] = fgSub
	colors["smallCloseIconFgOver"] = fg
	colors["radialFg"] = onAccent
	colors["radialBg"] = "#00000056"
	colors["placeholderFg"] = fgSub
	colors["placeholderFgActive"] = fgSubOver
	colors["inputBorderFg"] = dividerCol
	colors["filterInputBorderFg"] = accent
	colors["filterInputActiveBg"] = bgSurface
	colors["filterInputInactiveBg"] = bgSurface
	colors["checkboxFg"] = fgSub
	colors["sliderBgInactive"] = bgElevated
	colors["sliderBgActive"] = "windowBgActive"
	colors["tooltipBg"] = bgSurface
	colors["tooltipFg"] = fg
	colors["tooltipBorderFg"] = dividerCol

	// Windows / macOS title bar
	colors["titleBg"] = bg
	colors["titleBgActive"] = bg
	colors["titleButtonBg"] = bg
	colors["titleButtonFg"] = fgSub
	colors["titleButtonBgOver"] = bgSurface
	colors["titleButtonFgOver"] = fg
	colors["titleButtonBgActive"] = "titleButtonBg"
	colors["titleButtonFgActive"] = "titleButtonFg"
	colors["titleButtonBgActiveOver"] = "titleButtonBgOver"
	colors["titleButtonFgActiveOver"] = "titleButtonFgOver"
	colors["titleButtonCloseBg"] = "titleButtonBg"
	colors["titleButtonCloseFg"] = "titleButtonFg"
	colors["titleButtonCloseBgOver"] = "#e81123"
	colors["titleButtonCloseFgOver"] = "#ffffff"
	colors["titleButtonCloseBgActive"] = "titleButtonCloseBg"
	colors["titleButtonCloseFgActive"] = "titleButtonCloseFg"
	colors["titleButtonCloseBgActiveOver"] = "titleButtonCloseBgOver"
	colors["titleButtonCloseFgActiveOver"] = "titleButtonCloseFgOver"
	colors["titleFg"] = fgSub
	colors["titleFgActive"] = fgBold
	colors["titleShadow"] = dividerCol

	// Tray
	colors["trayCounterBg"] = accent
	colors["trayCounterBgMute"] = fgSub
	colors["trayCounterFg"] = onAccent
	colors["trayCounterBgMacInvert"] = "#ffffff"
	colors["trayCounterFgMacInvert"] = "#ffffff"

	// Layers & boxes
	colors["layerBg"] = "#0000007f"
	colors["cancelIconFg"] = "menuIconFg"
	colors["cancelIconFgOver"] = "menuIconFgOver"
	colors["boxBg"] = bg
	colors["boxTextFg"] = fg
	colors["boxTextFgGood"] = okGreen
	colors["boxTextFgError"] = errRed
	colors["boxTitleFg"] = fgBold
	colors["boxSearchBg"] = bg
	colors["boxTitleAdditionalFg"] = fgSub
	colors["boxTitleCloseFg"] = "cancelIconFg"
	colors["boxTitleCloseFgOver"] = "cancelIconFgOver"
	colors["paymentsTipActive"] = okGreen
	colors["membersAboutLimitFg"] = "windowSubTextFgOver"

	// Contacts
	colors["contactsBg"] = bg
	colors["contactsBgOver"] = bgSurface
	colors["contactsNameFg"] = fg
	colors["contactsStatusFg"] = fgSub
	colors["contactsStatusFgOver"] = fgSubOver
	colors["contactsStatusFgOnline"] = accentText
	colors["photoCropFadeBg"] = "layerBg"
	colors["photoCropPointFg"] = "#ffffff7f"
	colors["callArrowFg"] = okGreen
	colors["callArrowMissedFg"] = errRed

	// Intro
	colors["introBg"] = bg
	colors["introTitleFg"] = fgBold
	colors["introDescriptionFg"] = fgSub
	colors["introErrorFg"] = errRed
	colors["introCoverTopBg"] = accent
	colors["introCoverBottomBg"] = accentOver
	colors["introCoverIconsFg"] = t("a1_200", "#d0bcff")
	colors["introCoverPlaneTrace"] = withAlpha(accent, "69")
	colors["introCoverPlaneInner"] = t("a1_100", "#eaddff")
	colors["introCoverPlaneOuter"] = t("a1_200", "#d0bcff")
	colors["introCoverPlaneTop"] = "#ffffff"

	// Dialogs / chat list
	colors["dialogsMenuIconFg"] = "menuIconFg"
	colors["dialogsMenuIconFgOver"] = "menuIconFgOver"
	colors["dialogsBg"] = bg
	colors["dialogsNameFg"] = fgBold
	colors["dialogsChatIconFg"] = "dialogsNameFg"
	colors["dialogsDateFg"] = fgSub
	colors["dialogsTextFg"] = fgSub
	colors["dialogsTextFgService"] = accentText
	colors["dialogsDraftFg"] = errRed
	colors["dialogsVerifiedIconBg"] = accent
	colors["dialogsVerifiedIconFg"] = onAccent
	colors["dialogsSendingIconFg"] = fgSub
	colors["dialogsSentIconFg"] = accentText
	colors["dialogsUnreadBg"] = accent
	colors["dialogsUnreadBgMuted"] = fgSub
	colors["dialogsUnreadFg"] = onAccent
	colors["dialogsArchiveFg"] = fgSub
	colors["dialogsOnlineBadgeFg"] = okGreen
	colors["dialogsScamFg"] = "dialogsDraftFg"

	colors["dialogsBgOver"] = bgSurface
	colors["dialogsNameFgOver"] = fgBoldOver
	colors["dialogsChatIconFgOver"] = "dialogsNameFgOver"
	colors["dialogsDateFgOver"] = fgSubOver
	colors["dialogsTextFgOver"] = fgSubOver
	colors["dialogsTextFgServiceOver"] = "dialogsTextFgService"
	colors["dialogsDraftFgOver"] = "dialogsDraftFg"
	colors["dialogsVerifiedIconBgOver"] = "dialogsVerifiedIconBg"
	colors["dialogsVerifiedIconFgOver"] = "dialogsVerifiedIconFg"
	colors["dialogsSendingIconFgOver"] = "dialogsSendingIconFg"
	colors["dialogsSentIconFgOver"] = "dialogsSentIconFg"
	colors["dialogsUnreadBgOver"] = "dialogsUnreadBg"
	colors["dialogsUnreadBgMutedOver"] = "dialogsUnreadBgMuted"
	colors["dialogsUnreadFgOver"] = "dialogsUnreadFg"
	colors["dialogsArchiveFgOver"] = fg
	colors["dialogsScamFgOver"] = "dialogsDraftFgOver"

	colors["dialogsBgActive"] = activeChatBg
	colors["dialogsNameFgActive"] = activeChatFg
	colors["dialogsChatIconFgActive"] = "dialogsNameFgActive"
	colors["dialogsDateFgActive"] = activeChatSub
	colors["dialogsTextFgActive"] = activeChatSub
	colors["dialogsTextFgServiceActive"] = activeChatFg
	colors["dialogsDraftFgActive"] = errRed
	colors["dialogsVerifiedIconBgActive"] = activeChatFg
	colors["dialogsVerifiedIconFgActive"] = activeChatBg
	colors["dialogsSendingIconFgActive"] = withAlpha(activeChatFg, "99")
	colors["dialogsSentIconFgActive"] = activeChatFg
	colors["dialogsUnreadBgActive"] = activeChatFg
	colors["dialogsUnreadBgMutedActive"] = activeChatSub
	colors["dialogsUnreadFgActive"] = activeChatBg
	colors["dialogsOnlineBadgeFgActive"] = activeChatFg
	colors["dialogsScamFgActive"] = "dialogsDraftFgActive"
	colors["dialogsRippleBg"] = bgRipple
	colors["dialogsRippleBgActive"] = accentRipple
	colors["dialogsForwardBg"] = "dialogsBgActive"
	colors["dialogsForwardFg"] = "dialogsNameFgActive"
	colors["searchedBarBg"] = bgSurface
	colors["searchedBarFg"] = fgSubOver

	// Top bar & emoji panel
	colors["topBarBg"] = bg
	colors["emojiPanBg"] = bg
	colors["emojiPanCategories"] = bgSurface
	colors["emojiPanHeaderFg"] = fgSub
	colors["emojiPanHeaderBg"] = withAlpha(bg, "f2")
	colors["emojiIconFg"] = fgSub
	colors["emojiIconFgActive"] = accent
	colors["stickerPanDeleteBg"] = "#000000cc"
	colors["stickerPanDeleteFg"] = "#ffffff"
	colors["stickerPreviewBg"] = withAlpha(bg, "d8")

	// History & message text
	colors["historyTextInFg"] = fg
	colors["historyTextInFgSelected"] = "historyTextInFg"
	colors["historyTextOutFg"] = msgOutFg
	colors["historyTextOutFgSelected"] = "historyTextOutFg"
	colors["historyLinkInFg"] = accentText
	colors["historyLinkInFgSelected"] = "historyLinkInFg"
	colors["historyLinkOutFg"] = msgOutLink
	colors["historyLinkOutFgSelected"] = "historyLinkOutFg"
	colors["historyFileNameInFg"] = "historyTextInFg"
	colors["historyFileNameInFgSelected"] = "historyFileNameInFg"
	colors["historyFileNameOutFg"] = "historyTextOutFg"
	colors["historyFileNameOutFgSelected"] = "historyFileNameOutFg"
	colors["historyOutIconFg"] = msgOutIcon
	colors["historyOutIconFgSelected"] = msgOutIcon
	colors["historyIconFgInverted"] = "#ffffff"
	colors["historySendingOutIconFg"] = msgOutDate
	colors["historySendingInIconFg"] = fgSub
	colors["historySendingInvertedIconFg"] = "#ffffff"
	colors["historyCallArrowInFg"] = "callArrowFg"
	colors["historyCallArrowInFgSelected"] = "callArrowFg"
	colors["historyCallArrowMissedInFg"] = "callArrowMissedFg"
	colors["historyCallArrowMissedInFgSelected"] = "callArrowMissedFg"
	colors["historyCallArrowOutFg"] = msgOutIcon
	colors["historyCallArrowOutFgSelected"] = msgOutIcon
	colors["historyUnreadBarBg"] = bgSurface
	colors["historyUnreadBarBorder"] = dividerCol
	colors["historyUnreadBarFg"] = fg
	colors["historyForwardChooseBg"] = "#00000066"
	colors["historyForwardChooseFg"] = "#ffffff"

	// Peer names & userpic avatars
	if isNickColor {
		nick := accentText
		if !isDark {
			nick = accent
		}
		for i := 1; i <= 8; i++ {
			colors[fmt.Sprintf("historyPeer%dNameFg", i)] = nick
			colors[fmt.Sprintf("historyPeer%dNameFgSelected", i)] = nick
		}
	} else {
		peerNames := []string{
			t("monetRedCall", "#e17076"),
			t("monetGreenCall", "#7bc862"),
			t("a3_400", "#d09306"),
			t("a1_400", "#65aadd"),
			t("a2_400", "#a695e7"),
			t("a3_300", "#ee7aae"),
			t("a1_300", "#6ec9cb"),
			t("a2_300", "#faa774"),
		}
		if !isDark {
			peerNames = []string{
				"#cc4d42",
				"#3b9c28",
				"#b87e00",
				t("a1_600", "#168acd"),
				t("a2_600", "#7c4dff"),
				t("a3_600", "#c2185b"),
				"#00838f",
				"#d85a00",
			}
		}
		for i := 1; i <= 8; i++ {
			colors[fmt.Sprintf("historyPeer%dNameFg", i)] = peerNames[i-1]
			colors[fmt.Sprintf("historyPeer%dNameFgSelected", i)] = peerNames[i-1]
		}
	}

	if isAvatarGrad {
		// Monet-unified avatar backgrounds matching Android Telegram-Monet
		avatar1 := t("a1_600", "#6650a4")
		avatar2 := t("a1_500", "#7f67be")
		if isDark {
			avatar1 = t("n2_700", "#49454f")
			avatar2 = t("a1_700", "#4f378b")
		}
		for i := 1; i <= 8; i++ {
			colors[fmt.Sprintf("historyPeer%dUserpicBg", i)] = avatar1
			colors[fmt.Sprintf("historyPeer%dUserpicBg2", i)] = avatar2
		}
		colors["historyPeerSavedMessagesBg"] = avatar1
		colors["historyPeerSavedMessagesBg2"] = avatar2
	} else {
		var avatarBgs []string
		if isDark {
			avatarBgs = []string{
				t("n2_800", "#322f37"),
				t("n2_800", "#322f37"),
				t("n2_800", "#322f37"),
				t("n2_800", "#322f37"),
				t("n2_800", "#322f37"),
				t("n2_800", "#322f37"),
				t("n2_800", "#322f37"),
				t("n2_800", "#322f37"),
			}
		} else {
			avatarBgs = []string{
				t("a1_600", "#6650a4"),
				t("a2_600", "#625b71"),
				t("a3_600", "#7d5260"),
				t("a1_500", "#7f67be"),
				t("a2_500", "#7a7289"),
				t("a3_500", "#986977"),
				t("a1_700", "#4f378b"),
				t("a3_700", "#633b48"),
			}
		}
		for i := 1; i <= 8; i++ {
			colors[fmt.Sprintf("historyPeer%dUserpicBg", i)] = avatarBgs[i-1]
			colors[fmt.Sprintf("historyPeer%dUserpicBg2", i)] = avatarBgs[i-1]
		}
		colors["historyPeerSavedMessagesBg"] = accent
		colors["historyPeerSavedMessagesBg2"] = accentOver
	}
	colors["historyPeerUserpicFg"] = "#ffffff"
	colors["historyPeerArchiveUserpicBg"] = t("n2_600", "#605d72")

	// History scroll & message bubbles
	colors["historyScrollBarBg"] = withAlpha(accent, "7a")
	colors["historyScrollBarBgOver"] = withAlpha(accent, "bc")
	colors["historyScrollBg"] = withAlpha(bgSurface, "4d")
	colors["historyScrollBgOver"] = withAlpha(bgSurface, "80")

	colors["msgInBg"] = msgInBg
	colors["msgInBgSelected"] = msgInBgSel
	colors["msgOutBg"] = msgOutBg
	colors["msgOutBgSelected"] = msgOutBgSel
	colors["msgSelectOverlay"] = withAlpha(accent, "4c")
	colors["msgStickerOverlay"] = withAlpha(accent, "7f")
	colors["msgInServiceFg"] = accentText
	colors["msgInServiceFgSelected"] = accentText
	colors["msgOutServiceFg"] = msgOutSvc
	colors["msgOutServiceFgSelected"] = msgOutSvc
	colors["msgInShadow"] = "#00000018"
	colors["msgInShadowSelected"] = "#00000028"
	colors["msgOutShadow"] = "#00000020"
	colors["msgOutShadowSelected"] = "#00000030"
	colors["msgInDateFg"] = fgSub
	colors["msgInDateFgSelected"] = accentText
	colors["msgOutDateFg"] = msgOutDate
	colors["msgOutDateFgSelected"] = msgOutDate
	colors["msgServiceFg"] = fg
	colors["msgServiceBg"] = withAlpha(bgSurface, "d8")
	colors["msgServiceBgSelected"] = withAlpha(bgElevated, "e8")
	colors["msgInReplyBarColor"] = accent
	colors["msgInReplyBarSelColor"] = accent
	colors["msgOutReplyBarColor"] = msgOutBar
	colors["msgOutReplyBarSelColor"] = msgOutBar
	colors["msgImgReplyBarColor"] = "msgServiceFg"
	colors["msgInMonoFg"] = t("a3_600", "#7d5260")
	if isDark {
		colors["msgInMonoFg"] = t("a3_200", "#efb8c8")
	}
	colors["msgOutMonoFg"] = msgOutMono
	colors["msgInMonoFgSelected"] = "msgInMonoFg"
	colors["msgOutMonoFgSelected"] = "msgOutMonoFg"

	colors["msgDateImgFg"] = "#ffffff"
	colors["msgDateImgBg"] = "#00000066"
	colors["msgDateImgBgOver"] = "#00000088"
	colors["msgDateImgBgSelected"] = withAlpha(accent, "99")
	colors["msgFileThumbLinkInFg"] = accentText
	colors["msgFileThumbLinkInFgSelected"] = accentText
	colors["msgFileThumbLinkOutFg"] = msgOutLink
	colors["msgFileThumbLinkOutFgSelected"] = msgOutLink
	colors["msgFileInBg"] = accent
	colors["msgFileInBgOver"] = accentOver
	colors["msgFileInBgSelected"] = accentRipple
	colors["msgFileOutBg"] = msgOutFile
	colors["msgFileOutBgOver"] = msgOutFile
	colors["msgFileOutBgSelected"] = msgOutFile

	colors["msgFile1Bg"] = t("a1_500", "#72b1df")
	colors["msgFile1BgDark"] = t("a1_600", "#5c9ece")
	colors["msgFile1BgOver"] = t("a1_700", "#5294c4")
	colors["msgFile1BgSelected"] = t("a1_400", "#5099d0")
	colors["msgFile2Bg"] = t("a2_500", "#5fbe67")
	colors["msgFile2BgDark"] = t("a2_600", "#60b867")
	colors["msgFile2BgOver"] = t("a2_700", "#60b867")
	colors["msgFile2BgSelected"] = t("a2_400", "#60b867")
	colors["msgFile3Bg"] = t("a3_500", "#e47272")
	colors["msgFile3BgDark"] = t("a3_600", "#cd5b5e")
	colors["msgFile3BgOver"] = t("a3_700", "#c35154")
	colors["msgFile3BgSelected"] = t("a3_400", "#9f6a82")
	colors["msgFile4Bg"] = t("a1_400", "#efc274")
	colors["msgFile4BgDark"] = t("a1_500", "#e6a561")
	colors["msgFile4BgOver"] = t("a1_600", "#dc9c5a")
	colors["msgFile4BgSelected"] = t("a1_300", "#b19d84")

	colors["historyFileInIconFg"] = "msgInBg"
	colors["historyFileInIconFgSelected"] = "msgInBgSelected"
	colors["historyFileInRadialFg"] = "historyFileInIconFg"
	colors["historyFileInRadialFgSelected"] = "historyFileInIconFgSelected"
	colors["historyFileOutIconFg"] = "msgOutBg"
	colors["historyFileOutIconFgSelected"] = "msgOutBgSelected"
	colors["historyFileOutRadialFg"] = "historyFileOutIconFg"
	colors["historyFileOutRadialFgSelected"] = "historyFileOutIconFgSelected"
	colors["historyFileThumbIconFg"] = "#ffffff"
	colors["historyFileThumbIconFgSelected"] = "#ffffff"
	colors["historyFileThumbRadialFg"] = "historyFileThumbIconFg"
	colors["historyFileThumbRadialFgSelected"] = "historyFileThumbIconFgSelected"
	colors["historyVideoMessageProgressFg"] = "historyFileThumbIconFg"

	colors["msgWaveformInActive"] = accent
	colors["msgWaveformInActiveSelected"] = accentOver
	colors["msgWaveformInInactive"] = bgElevated
	colors["msgWaveformInInactiveSelected"] = bgRipple
	colors["msgWaveformOutActive"] = msgOutIcon
	colors["msgWaveformOutActiveSelected"] = msgOutIcon
	colors["msgWaveformOutInactive"] = withAlpha(msgOutIcon, "55")
	colors["msgWaveformOutInactiveSelected"] = withAlpha(msgOutIcon, "77")

	colors["msgBotKbOverBgAdd"] = "#ffffff20"
	colors["msgBotKbIconFg"] = "msgServiceFg"
	colors["msgBotKbRippleBg"] = "#00000020"
	colors["botKbBg"] = "msgServiceBg"
	colors["botKbDownBg"] = "msgServiceBgSelected"
	colors["botKbColor"] = "msgServiceFg"

	colors["mediaInFg"] = "msgInDateFg"
	colors["mediaInFgSelected"] = "msgInDateFgSelected"
	colors["mediaOutFg"] = "msgOutDateFg"
	colors["mediaOutFgSelected"] = "msgOutDateFgSelected"
	colors["youtubePlayIconBg"] = "#e83131c8"
	colors["youtubePlayIconFg"] = "#ffffff"
	colors["videoPlayIconBg"] = "#0000007f"
	colors["videoPlayIconFg"] = "#ffffff"
	colors["toastBg"] = "#1c1b1fe5"
	colors["toastFg"] = "#ffffff"
	colors["reportSpamBg"] = "emojiPanHeaderBg"
	colors["reportSpamFg"] = fg

	// Compose & reply bar
	colors["historyToDownBg"] = bgSurface
	colors["historyToDownBgOver"] = bgElevated
	colors["historyToDownBgRipple"] = bgRipple
	colors["historyToDownFg"] = "menuIconFg"
	colors["historyToDownFgOver"] = "menuIconFgOver"
	colors["historyToDownShadow"] = "#00000040"

	colors["historyComposeAreaBg"] = bg
	colors["historyComposeAreaFg"] = fg
	colors["historyComposeAreaFgService"] = fgSub
	colors["historyComposeIconFg"] = "menuIconFg"
	colors["historyComposeIconFgOver"] = "menuIconFgOver"
	colors["historySendIconFg"] = accent
	colors["historySendIconFgOver"] = accentOver
	colors["historyPinnedBg"] = "historyComposeAreaBg"
	colors["historyReplyBg"] = "historyComposeAreaBg"
	colors["historyReplyIconFg"] = accent
	colors["historyReplyCancelFg"] = "cancelIconFg"
	colors["historyReplyCancelFgOver"] = "cancelIconFgOver"
	colors["historyComposeButtonBg"] = "historyComposeAreaBg"
	colors["historyComposeButtonBgOver"] = bgSurface
	colors["historyComposeButtonBgRipple"] = bgRipple

	// Map / Overview / Profile / Settings
	colors["mapPointDrop"] = errRed
	colors["mapPointDot"] = "#ffffff"
	colors["overviewCheckBg"] = "#00000040"
	colors["overviewCheckBgActive"] = accent
	colors["overviewCheckBorder"] = bg
	colors["overviewCheckFg"] = bg
	colors["overviewCheckFgActive"] = onAccent
	colors["overviewPhotoSelectOverlay"] = withAlpha(accent, "33")
	colors["profileStatusFgOver"] = accentText
	colors["profileVerifiedCheckBg"] = accent
	colors["profileVerifiedCheckFg"] = onAccent
	colors["profileAdminStartFg"] = accentText
	colors["profileAdminStarFgOver"] = "profileAdminStartFg"
	colors["profileOtherAdminStarFg"] = fgSub
	colors["profileOtherAdminStarFgOver"] = "profileStatusFgOver"
	colors["notificationsBoxMonitorFg"] = fg
	colors["notificationsBoxScreenBg"] = "dialogsBgActive"
	colors["notificationSampleUserpicFg"] = accent
	colors["notificationSampleCloseFg"] = fgSub
	colors["notificationSampleTextFg"] = fgSub
	colors["notificationSampleNameFg"] = fgSubOver
	colors["changePhoneSimcardFrom"] = "notificationSampleTextFg"
	colors["changePhoneSimcardTo"] = "notificationSampleNameFg"

	// Main menu & media player
	colors["mainMenuBg"] = bg
	colors["mainMenuCoverBg"] = "dialogsBgActive"
	colors["mainMenuCoverFg"] = activeChatFg
	colors["mainMenuCloudFg"] = activeChatFg
	colors["mainMenuCloudBg"] = accentRipple
	colors["mediaPlayerBg"] = bg
	colors["mediaPlayerActiveFg"] = accent
	colors["mediaPlayerInactiveFg"] = bgElevated
	colors["mediaPlayerDisabledFg"] = bgSurface

	// Media Viewer
	colors["mediaviewFileBg"] = bg
	colors["mediaviewFileNameFg"] = fg
	colors["mediaviewFileSizeFg"] = fgSub
	colors["mediaviewFileRedCornerFg"] = "#d55959"
	colors["mediaviewFileYellowCornerFg"] = "#e8a659"
	colors["mediaviewFileGreenCornerFg"] = "#49a957"
	colors["mediaviewFileBlueCornerFg"] = accent
	colors["mediaviewFileExtFg"] = onAccent
	colors["mediaviewMenuBg"] = "#2c2b30"
	colors["mediaviewMenuBgOver"] = "#3e3c44"
	colors["mediaviewMenuBgRipple"] = "#52505a"
	colors["mediaviewMenuFg"] = "#ffffff"
	colors["mediaviewBg"] = "#16151aeb"
	colors["mediaviewVideoBg"] = "#000000"
	colors["mediaviewControlBg"] = "#00000044"
	colors["mediaviewControlFg"] = "#ffffff"
	colors["mediaviewCaptionBg"] = "#11111180"
	colors["mediaviewCaptionFg"] = "#ffffff"
	colors["mediaviewTextLinkFg"] = t("a1_200", "#91d9ff")
	colors["mediaviewSaveMsgBg"] = "toastBg"
	colors["mediaviewSaveMsgFg"] = "toastFg"
	colors["mediaviewPlaybackActive"] = "#c7c7c7"
	colors["mediaviewPlaybackInactive"] = "#252525"
	colors["mediaviewPlaybackActiveOver"] = "#ffffff"
	colors["mediaviewPlaybackInactiveOver"] = "#474747"
	colors["mediaviewPlaybackProgressFg"] = "#ffffffc7"
	colors["mediaviewPlaybackIconFg"] = "mediaviewPlaybackActive"
	colors["mediaviewPlaybackIconFgOver"] = "mediaviewPlaybackActiveOver"
	colors["mediaviewPlaybackIconRipple"] = "#ffffff14"
	colors["mediaviewPipControlsFg"] = "#ffffffd9"
	colors["mediaviewPipControlsFgOver"] = "#ffffff"
	colors["mediaviewPipFade"] = "#00000095"
	colors["mediaviewPipPlaybackActive"] = "#ffffffda"
	colors["mediaviewPipPlaybackInactive"] = "#ffffff26"
	colors["mediaviewTransparentBg"] = "#ffffff"
	colors["mediaviewTransparentFg"] = "#cccccc"
	colors["notificationBg"] = bg

	// Calls & Group Calls
	colors["callBg"] = "#1c1b1ff2"
	colors["callBgOpaque"] = "#1c1b1f"
	colors["callBgButton"] = "#2b29307f"
	colors["callNameFg"] = "#ffffff"
	colors["callStatusFg"] = "#cac4d0"
	colors["callIconBg"] = "#ffffff1f"
	colors["callIconFg"] = "#ffffff"
	colors["callIconBgActive"] = "#ffffffe5"
	colors["callIconFgActive"] = "#1c1b1f"
	colors["callIconActiveRipple"] = "#f1f1f1"
	colors["callAnswerBg"] = okGreen
	colors["callAnswerRipple"] = "#52b149"
	colors["callAnswerBgOuter"] = "#50eb4126"
	colors["callHangupBg"] = t("monetRedCall", "#d75a5a")
	colors["callHangupRipple"] = "#c04646"
	colors["callMuteRipple"] = "#ffffff12"

	colors["groupCallBg"] = t("n1_900", "#1a2026")
	colors["groupCallActiveFg"] = t("a1_200", "#4db8ff")
	colors["groupCallMembersBg"] = t("n2_800", "#2c333d")
	colors["groupCallMembersBgOver"] = t("n2_700", "#323a45")
	colors["groupCallMembersBgRipple"] = t("n2_600", "#39424f")
	colors["groupCallMembersFg"] = "#ffffff"
	colors["groupCallMemberActiveIcon"] = okGreen
	colors["groupCallMemberActiveStatus"] = okGreen
	colors["groupCallMemberInactiveIcon"] = "#84888f"
	colors["groupCallMemberInactiveStatus"] = t("a1_200", "#61c0ff")
	colors["groupCallMemberMutedIcon"] = t("monetRedCall", "#ed7372")
	colors["groupCallMemberNotJoinedStatus"] = "#91979e"
	colors["groupCallIconFg"] = "#ffffff"
	colors["groupCallLive1"] = okGreen
	colors["groupCallLive2"] = t("a1_300", "#0bb6bd")
	colors["groupCallMuted1"] = t("a1_400", "#0992ef")
	colors["groupCallMuted2"] = t("a1_200", "#16ccfb")
	colors["groupCallForceMutedBar1"] = t("a3_400", "#c65493")
	colors["groupCallForceMutedBar2"] = t("a1_400", "#7a6af1")
	colors["groupCallForceMutedBar3"] = t("a2_400", "#5f95e8")
	colors["groupCallForceMuted1"] = t("a1_400", "#4f9cff")
	colors["groupCallForceMuted2"] = t("a3_400", "#9b52e9")
	colors["groupCallForceMuted3"] = t("monetRedCall", "#eb5353")
	colors["groupCallMenuBg"] = t("n2_800", "#292d33")
	colors["groupCallMenuBgOver"] = t("n2_700", "#343940")
	colors["groupCallMenuBgRipple"] = t("n2_600", "#3a4047")
	colors["groupCallLeaveBg"] = "#f75c5c7f"
	colors["groupCallLeaveBgRipple"] = "#f75c5c9e"
	colors["groupCallVideoTextFg"] = "#ffffffe0"
	colors["groupCallVideoSubTextFg"] = "#ffffffc0"
	colors["callBarBg"] = "dialogsBgActive"
	colors["callBarMuteRipple"] = "dialogsRippleBgActive"
	colors["callBarBgMuted"] = fgSub
	colors["callBarUnmuteRipple"] = fgSubOver
	colors["callBarFg"] = "dialogsNameFgActive"

	colors["importantTooltipBg"] = "toastBg"
	colors["importantTooltipFg"] = "toastFg"
	colors["importantTooltipFgLink"] = "mediaviewTextLinkFg"
	colors["outdatedFg"] = "#ffffff"
	colors["outdateSoonBg"] = "#e08543"
	colors["outdatedBg"] = "#e05745"
	colors["spellUnderline"] = withAlpha(errRed, "88")

	// Wallet
	colors["walletTitleBg"] = bg
	colors["walletTitleBgActive"] = "walletTitleBg"
	colors["walletTitleButtonBg"] = "walletTitleBg"
	colors["walletTitleButtonFg"] = fgSub
	colors["walletTitleButtonBgOver"] = bgSurface
	colors["walletTitleButtonFgOver"] = fg
	colors["walletTitleButtonBgActive"] = "walletTitleButtonBg"
	colors["walletTitleButtonFgActive"] = "walletTitleButtonFg"
	colors["walletTitleButtonBgActiveOver"] = "walletTitleButtonBgOver"
	colors["walletTitleButtonFgActiveOver"] = "walletTitleButtonFgOver"
	colors["walletTitleButtonCloseBg"] = "walletTitleButtonBg"
	colors["walletTitleButtonCloseFg"] = "walletTitleButtonFg"
	colors["walletTitleButtonCloseBgOver"] = "titleButtonCloseBgOver"
	colors["walletTitleButtonCloseFgOver"] = "titleButtonCloseFgOver"
	colors["walletTitleButtonCloseBgActive"] = "walletTitleButtonCloseBg"
	colors["walletTitleButtonCloseFgActive"] = "walletTitleButtonCloseFg"
	colors["walletTitleButtonCloseBgActiveOver"] = "walletTitleButtonCloseBgOver"
	colors["walletTitleButtonCloseFgActiveOver"] = "walletTitleButtonCloseFgOver"
	colors["walletTopBg"] = bgSurface
	colors["walletBalanceFg"] = fg
	colors["walletSubBalanceFg"] = fgSub
	colors["walletTopLabelFg"] = fgSub
	colors["walletTopIconFg"] = "walletTopLabelFg"
	colors["walletTopIconRipple"] = bgRipple

	// Filters Sidebar (left folder rail)
	if isDark {
		colors["sideBarBg"] = bgSurface
		if isAmoled {
			colors["sideBarBg"] = bg
			colors["sideBarBgActive"] = bgSurface
		} else {
			colors["sideBarBgActive"] = bg
		}
		colors["sideBarBgRipple"] = bgElevated
		colors["sideBarTextFg"] = fgSub
		colors["sideBarTextFgActive"] = accentText
		colors["sideBarIconFg"] = fgSub
		colors["sideBarIconFgActive"] = accentText
		colors["sideBarBadgeBg"] = accent
		colors["sideBarBadgeBgMuted"] = fgSub
		colors["sideBarBadgeFg"] = onAccent
	} else {
		colors["sideBarBg"] = bgSurface
		colors["sideBarBgActive"] = t("a1_100", "#eaddff")
		colors["sideBarBgRipple"] = bgElevated
		colors["sideBarTextFg"] = fgSub
		colors["sideBarTextFgActive"] = accent
		colors["sideBarIconFg"] = fgSub
		colors["sideBarIconFgActive"] = accent
		colors["sideBarBadgeBg"] = accent
		colors["sideBarBadgeBgMuted"] = fgSub
		colors["sideBarBadgeFg"] = onAccent
	}

	colors["songCoverOverlayFg"] = "#00000066"
	colors["photoEditorBg"] = bg
	colors["photoEditorItemBaseHandleFg"] = accent

	// Wallpaper hint metadata (not written as a tdesktop color key, used by builder)
	_ = chatWallBg

	return colors
}
