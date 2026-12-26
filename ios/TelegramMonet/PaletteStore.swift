import Foundation
import SwiftUI

final class AppViewModel: ObservableObject {
    @Published var customPalettes: [MonetPreset] = []
    @Published var selectedPresetId: String = "a12_purple"

    @Published var isAmoled: Bool = false
    @Published var isGradient: Bool = false
    @Published var isNicknameMonet: Bool = true
    @Published var isAlterOutColor: Bool = false
    @Published var isUseDivider: Bool = false

    @Published var previewIsDark: Bool = true

    // Theme Editor state
    @Published var editorThemeName: String = ""
    @Published var editorEntries: [ParsedIosThemeEntry] = []
    @Published var editorSearch: String = ""
    @Published var editorCategory: String = "all"

    // Share Sheet state
    @Published var shareFileURL: URL?
    @Published var showShareSheet: Bool = false
    @Published var statusMessage: String?

    private let defaults = UserDefaults.standard
    private let palettesKey = "tgmonet_ios_palettes_v1"
    private let settingsKey = "tgmonet_ios_settings_v1"

    struct PersistedSettings: Codable {
        var selectedPresetId: String
        var isAmoled: Bool
        var isGradient: Bool
        var isNicknameMonet: Bool
        var isAlterOutColor: Bool
        var isUseDivider: Bool
    }

    init() {
        load()
    }

    var allPresets: [MonetPreset] {
        MonetColorEngine.builtInPresets + customPalettes
    }

    var activePreset: MonetPreset {
        allPresets.first(where: { $0.id == selectedPresetId }) ?? MonetColorEngine.builtInPresets[0]
    }

    var activeSeedArgb: UInt32 {
        MonetColorEngine.argbFromHex(activePreset.seedHex) ?? 0xFF6650A4
    }

    var activeTokens: [String: UInt32] {
        MonetColorEngine.generateTokens(seedArgb: activeSeedArgb, scheme: activePreset.scheme)
    }

    func selectPreset(_ preset: MonetPreset) {
        selectedPresetId = preset.id
        saveSettings()
    }

    func addOrUpdatePalette(id: String?, name: String, seedArgb: UInt32, scheme: MonetColorSchemeType) {
        let hex = MonetColorEngine.hexWithHash(from: seedArgb)
        if let id = id, let idx = customPalettes.firstIndex(where: { $0.id == id }) {
            customPalettes[idx].name = name
            customPalettes[idx].seedHex = hex
            customPalettes[idx].scheme = scheme
        } else {
            let item = MonetPreset(
                id: UUID().uuidString,
                name: name,
                seedHex: hex,
                scheme: scheme,
                isBuiltIn: false
            )
            customPalettes.insert(item, at: 0)
            selectedPresetId = item.id
        }
        savePalettes()
        saveSettings()
    }

    func deletePalette(_ preset: MonetPreset) {
        customPalettes.removeAll { $0.id == preset.id }
        if selectedPresetId == preset.id {
            selectedPresetId = MonetColorEngine.builtInPresets[0].id
        }
        savePalettes()
        saveSettings()
    }

    func options(isDark: Bool) -> ThemeGenerationOptions {
        ThemeGenerationOptions(
            isDark: isDark,
            isAmoled: isAmoled,
            isGradient: isGradient,
            isNicknameMonet: isNicknameMonet,
            isAlterOutColor: isAlterOutColor,
            isUseDivider: isUseDivider
        )
    }

    func generateAndShare(isDark: Bool) {
        let opts = options(isDark: isDark)
        let themeLabel: String
        let fileName: String
        if !isDark {
            themeLabel = "Monet \(activePreset.name) Light"
            fileName = "Monet Light.tgios-theme"
        } else if isAmoled {
            themeLabel = "Monet \(activePreset.name) AMOLED"
            fileName = "Monet Amoled.tgios-theme"
        } else {
            themeLabel = "Monet \(activePreset.name) Dark"
            fileName = "Monet Dark.tgios-theme"
        }

        let content = TgIosThemeGenerator.generateThemeText(
            themeName: themeLabel,
            tokens: activeTokens,
            options: opts
        )
        exportTextFile(fileName: fileName, content: content)
    }

    func loadGeneratedIntoEditor(isDark: Bool) {
        let opts = options(isDark: isDark)
        editorThemeName = !isDark ? "Monet Light" : (isAmoled ? "Monet AMOLED" : "Monet Dark")
        editorEntries = TgIosThemeGenerator.generateEntries(tokens: activeTokens, options: opts)
    }

    func importTheme(from url: URL) {
        let accessing = url.startAccessingSecurityScopedResource()
        defer { if accessing { url.stopAccessingSecurityScopedResource() } }
        guard let text = try? String(contentsOf: url, encoding: .utf8) else {
            statusMessage = "No se pudo leer el archivo .tgios-theme"
            return
        }
        let parsed = TgIosThemeGenerator.parseTgIosThemeText(text)
        editorThemeName = parsed.name
        editorEntries = parsed.entries
    }

    func applyMonetToEditor(isDark: Bool, accentsOnly: Bool) {
        let opts = options(isDark: isDark)
        let monetEntries = TgIosThemeGenerator.generateEntries(tokens: activeTokens, options: opts)
        let monetMap = Dictionary(uniqueKeysWithValues: monetEntries.map { ($0.path, $0.value) })

        for i in editorEntries.indices {
            let path = editorEntries[i].path
            if !accentsOnly {
                if let mv = monetMap[path] {
                    editorEntries[i].value = mv
                }
            } else {
                let isAccent = path.contains("accent") ||
                    path.contains("outgoing.bubble") ||
                    path.contains("selectedIcon") ||
                    path.contains("selectedText") ||
                    path.contains("unreadBadgeActive") ||
                    path.contains("checkmark") ||
                    path.contains("button")
                if isAccent, let mv = monetMap[path] {
                    editorEntries[i].value = mv
                }
            }
        }
    }

    func convertEditorToAmoled() {
        for i in editorEntries.indices {
            let p = editorEntries[i].path
            if p == "chat.defaultWallpaper" ||
               p == "list.plainBg" ||
               p == "chatList.bg" ||
               p == "chatList.itemBg" ||
               p == "chatList.pinnedItemBg" ||
               p == "chatList.sectionHeaderBg" ||
               p == "root.navBar.opaqueBackground" {
                editorEntries[i].value = "000000"
            } else if p == "root.tabBar.background" || p == "root.navBar.background" {
                editorEntries[i].value = "e5000000"
            }
        }
    }

    func exportEditedTheme() {
        guard !editorEntries.isEmpty else { return }
        let safeName = editorThemeName.trimmingCharacters(in: .whitespacesAndNewlines)
        let finalName = safeName.isEmpty ? "Monet Custom" : safeName
        let content = TgIosThemeGenerator.serializeEntriesToTgIos(name: finalName, entries: editorEntries)
        exportTextFile(fileName: "\(finalName).tgios-theme", content: content)
    }

    private func exportTextFile(fileName: String, content: String) {
        let dir = FileManager.default.temporaryDirectory
        let fileURL = dir.appendingPathComponent(fileName)
        do {
            try content.write(to: fileURL, atomically: true, encoding: .utf8)
            self.shareFileURL = fileURL
            self.showShareSheet = true
        } catch {
            self.statusMessage = error.localizedDescription
        }
    }

    func saveSettings() {
        let s = PersistedSettings(
            selectedPresetId: selectedPresetId,
            isAmoled: isAmoled,
            isGradient: isGradient,
            isNicknameMonet: isNicknameMonet,
            isAlterOutColor: isAlterOutColor,
            isUseDivider: isUseDivider
        )
        if let data = try? JSONEncoder().encode(s) {
            defaults.set(data, forKey: settingsKey)
        }
    }

    private func savePalettes() {
        if let data = try? JSONEncoder().encode(customPalettes) {
            defaults.set(data, forKey: palettesKey)
        }
    }

    private func load() {
        if let data = defaults.data(forKey: palettesKey),
           let decoded = try? JSONDecoder().decode([MonetPreset].self, from: data) {
            customPalettes = decoded
        }
        if let data = defaults.data(forKey: settingsKey),
           let s = try? JSONDecoder().decode(PersistedSettings.self, from: data) {
            selectedPresetId = s.selectedPresetId
            isAmoled = s.isAmoled
            isGradient = s.isGradient
            isNicknameMonet = s.isNicknameMonet
            isAlterOutColor = s.isAlterOutColor
            isUseDivider = s.isUseDivider
        }
    }
}
