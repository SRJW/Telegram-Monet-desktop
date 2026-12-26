import Foundation

struct ThemeGenerationOptions: Codable, Equatable {
    var isDark: Bool = false
    var isAmoled: Bool = false
    var isGradient: Bool = false
    var isNicknameMonet: Bool = true
    var isAlterOutColor: Bool = false
    var isUseDivider: Bool = false
}

struct ParsedIosThemeEntry: Identifiable, Equatable {
    let id: String
    let path: String
    var value: String
}

enum TgIosThemeGenerator {
    private static let literalKeys: Set<String> = [
        "dark",
        "basedOn",
        "root.keyboard",
        "intro.statusBar",
        "root.statusBar",
        "actionSheet.bgType",
        "notification.expanded.bgType",
        "chat.animateMessageColors",
    ]

    static func generateThemeText(
        themeName: String,
        tokens: [String: UInt32],
        options: ThemeGenerationOptions
    ) -> String {
        let entries = generateEntries(tokens: tokens, options: options)
        return serializeEntriesToTgIos(name: themeName, entries: entries)
    }

    static func generateEntries(
        tokens: [String: UInt32],
        options: ThemeGenerationOptions
    ) -> [ParsedIosThemeEntry] {
        let templateName = options.isDark ? "ios_dark" : "ios_light"
        let orderedPairs = loadOrderedTemplatePairs(resourceName: templateName)
        let roleHexes = buildRoleHexMap(tokens: tokens, options: options)

        var entries: [ParsedIosThemeEntry] = []
        entries.reserveCapacity(orderedPairs.count)

        for (key, roleOrLiteral) in orderedPairs {
            var resolved: String
            if literalKeys.contains(key) {
                resolved = roleOrLiteral.lowercased()
            } else if roleOrLiteral == "transparent_0" {
                resolved = "clear"
            } else {
                resolved = roleHexes[roleOrLiteral] ?? "000000"
            }

            // Apply Telegram Monet overrides matching Android behavior
            resolved = applyMonetOverrides(
                key: key,
                currentValue: resolved,
                tokens: tokens,
                options: options
            )

            entries.append(ParsedIosThemeEntry(id: key, path: key, value: resolved))
        }

        return entries
    }

    private static func applyMonetOverrides(
        key: String,
        currentValue: String,
        tokens: [String: UInt32],
        options: ThemeGenerationOptions
    ) -> String {
        func hex6(_ name: String, fallback: String) -> String {
            if let v = tokens[name] { return MonetColorEngine.hex6(from: v) }
            return fallback
        }

        if key == "chat.defaultWallpaper" {
            if options.isDark {
                if options.isAmoled {
                    return hex6("n1_1000", fallback: "000000")
                }
                if options.isGradient {
                    return "\(hex6("n1_900", fallback: "1c1b1f")) \(hex6("n2_800", fallback: "322f37"))"
                }
                return hex6("n1_900", fallback: "1c1b1f")
            } else {
                if options.isGradient {
                    return "\(hex6("n1_50", fallback: "f4eff4")) \(hex6("a2_100", fallback: "e8def8"))"
                }
                return hex6("a2_50", fallback: "f6edff")
            }
        }

        // Light incoming bubble: crisp surface card (n1_0)
        if !options.isDark && (key == "chat.message.incoming.bubble.withWp.bg" ||
                               key == "chat.message.incoming.bubble.withWp.gradientBg" ||
                               key == "chat.message.incoming.bubble.withoutWp.bg" ||
                               key == "chat.message.incoming.bubble.withoutWp.gradientBg") {
            return hex6("n1_0", fallback: "ffffff")
        }

        // Outgoing gradient stops
        if key == "chat.message.outgoing.bubble.withWp.gradientBg" ||
           key == "chat.message.outgoing.bubble.withoutWp.gradientBg" {
            if options.isDark {
                if options.isAlterOutColor {
                    return options.isGradient ? hex6("a1_600", fallback: "6650a4") : hex6("a1_700", fallback: "4f378b")
                } else {
                    return options.isGradient ? hex6("a1_200", fallback: "d0bcff") : hex6("a1_300", fallback: "b69df8")
                }
            } else {
                if options.isAlterOutColor {
                    return options.isGradient ? hex6("a1_200", fallback: "d0bcff") : hex6("a1_100", fallback: "eaddff")
                } else {
                    return options.isGradient ? hex6("a1_500", fallback: "7f67be") : hex6("a1_600", fallback: "6650a4")
                }
            }
        }

        // Alternative outgoing bubble style
        if options.isAlterOutColor {
            if options.isDark {
                if key == "chat.message.outgoing.bubble.withWp.bg" || key == "chat.message.outgoing.bubble.withoutWp.bg" {
                    return hex6("a1_700", fallback: "4f378b")
                }
                if key == "chat.message.outgoing.bubble.withWp.highlightedBg" || key == "chat.message.outgoing.bubble.withoutWp.highlightedBg" {
                    return hex6("a1_600", fallback: "6650a4")
                }
                if key == "chat.message.outgoing.primaryText" ||
                   key == "chat.message.outgoing.secondaryText" ||
                   key == "chat.message.outgoing.linkText" ||
                   key == "chat.message.outgoing.accentText" ||
                   key == "chat.message.outgoing.accentControl" ||
                   key == "chat.message.outgoing.mediaActiveControl" ||
                   key == "chat.message.outgoing.fileTitle" ||
                   key == "chat.message.outgoing.fileDuration" ||
                   key == "chat.message.outgoing.pendingActivity" {
                    return hex6("n1_50", fallback: "f4eff4")
                }
            } else {
                if key == "chat.message.outgoing.bubble.withWp.bg" || key == "chat.message.outgoing.bubble.withoutWp.bg" {
                    return hex6("a1_100", fallback: "eaddff")
                }
                if key == "chat.message.outgoing.bubble.withWp.highlightedBg" || key == "chat.message.outgoing.bubble.withoutWp.highlightedBg" {
                    return hex6("a1_200", fallback: "d0bcff")
                }
                if key == "chat.message.outgoing.primaryText" ||
                   key == "chat.message.outgoing.secondaryText" ||
                   key == "chat.message.outgoing.linkText" ||
                   key == "chat.message.outgoing.accentText" ||
                   key == "chat.message.outgoing.accentControl" ||
                   key == "chat.message.outgoing.mediaActiveControl" ||
                   key == "chat.message.outgoing.fileTitle" ||
                   key == "chat.message.outgoing.fileDuration" ||
                   key == "chat.message.outgoing.pendingActivity" {
                    return hex6("n1_900", fallback: "1c1b1f")
                }
            }
        }

        // Monet nicknames & peer accents
        if options.isNicknameMonet && key == "chat.message.incoming.accentText" {
            return options.isDark ? hex6("a1_200", fallback: "d0bcff") : hex6("a1_600", fallback: "6650a4")
        }

        // Dividers toggle
        if key == "list.blocksSeparator" || key == "list.plainSeparator" || key == "chatList.itemSeparator" ||
           key == "root.navBar.separator" || key == "root.tabBar.separator" {
            if options.isUseDivider {
                return options.isDark ? hex6("n1_700", fallback: "484649") : hex6("n1_200", fallback: "cac4d0")
            } else {
                return (key == "list.blocksSeparator" || key == "list.plainSeparator") ? "clear" : (options.isDark ? (options.isAmoled ? "000000" : hex6("n1_900", fallback: "1c1b1f")) : hex6("n1_50", fallback: "f4eff4"))
            }
        }

        return currentValue
    }

    private static func buildRoleHexMap(tokens: [String: UInt32], options: ThemeGenerationOptions) -> [String: String] {
        func val(_ k: String, _ fb: UInt32) -> UInt32 {
            tokens[k] ?? fb
        }
        func h6(_ k: String, _ fb: UInt32) -> String {
            MonetColorEngine.hex6(from: val(k, fb))
        }
        func ha(_ k: String, _ fb: UInt32, alpha: UInt8) -> String {
            MonetColorEngine.argbWithAlpha(val(k, fb), alpha: alpha)
        }

        if options.isDark {
            let bgKey = options.isAmoled ? "n1_1000" : "n1_900"
            let bgFallback: UInt32 = options.isAmoled ? 0xFF000000 : 0xFF1C1B1F
            let cardKey = options.isAmoled ? "n1_900" : "n2_800"
            let cardFallback: UInt32 = options.isAmoled ? 0xFF1C1B1F : 0xFF322F37

            return [
                "tt_background": h6(bgKey, bgFallback),
                "tt_onBackground": h6("n1_50", 0xFFF4EFF4),
                "tr_background_9": ha(bgKey, bgFallback, alpha: 0xE5),
                "gray_1": h6(bgKey, bgFallback),
                "gray_2": h6(cardKey, cardFallback),
                "gray_3": h6("n2_700", 0xFF49454F),
                "gray_5": h6("n2_400", 0xFF938F99),
                "gray_8": h6("n2_300", 0xFFAEA9B4),
                "gray_9": h6("n1_100", 0xFFE6E0E9),
                "tr_gray_3": ha("n2_300", 0xFFAEA9B4, alpha: 0x2E),
                "tr_gray_5": ha("n2_200", 0xFFCAC4D0, alpha: 0x1F),
                "accent_1": h6("a1_800", 0xFF381E72),
                "accent_2": h6("a1_700", 0xFF4F378B),
                "accent_3": h6("a1_600", 0xFF6650A4),
                "accent_4": h6("a1_400", 0xFF9A82DB),
                "accent_5": h6("a1_300", 0xFFB69DF8),
                "accent_6": h6("a1_200", 0xFFD0BCFF),
                "accent_7": h6("a1_100", 0xFFEADDFF),
                "tr_accent_5": ha("a1_300", 0xFFB69DF8, alpha: 0x38),
                "tr_accent_7": ha("a1_200", 0xFFD0BCFF, alpha: 0x2E),
                "red_5": h6("monetRedDark", 0xFFF2B8B5),
                "green_5": h6("monetGreenCall", 0xFF4CAF50),
                "blue_5": h6("a1_300", 0xFFB69DF8),
                "yellow_5": h6("a3_300", 0xFFD29DAC),
                "orange_5": h6("a3_400", 0xFFB58392),
                "white": "white",
                "black": "black",
            ]
        } else {
            return [
                "tt_background": h6("n1_50", 0xFFF4EFF4),
                "tt_onBackground": h6("n1_900", 0xFF1C1B1F),
                "tr_background_9": ha("n1_50", 0xFFF4EFF4, alpha: 0xE5),
                "gray_9": h6("n1_100", 0xFFE6E0E9),
                "gray_8": h6("n1_200", 0xFFCAC4D0),
                "gray_5": h6("n1_500", 0xFF79747E),
                "gray_3": h6("n1_600", 0xFF605D62),
                "tr_gray_3": ha("n2_200", 0xFFCAC4D0, alpha: 0x4D),
                "tr_gray_5": ha("n2_400", 0xFF938F99, alpha: 0x28),
                "accent_9": h6("a1_50", 0xFFF6EDFF),
                "accent_7": h6("a1_300", 0xFFB69DF8),
                "accent_6": h6("a1_400", 0xFF9A82DB),
                "accent_5": h6("a1_600", 0xFF6650A4),
                "accent_4": h6("a1_500", 0xFF7F67BE),
                "accent_3": h6("a1_600", 0xFF6650A4),
                "accent_2": h6("a1_700", 0xFF4F378B),
                "tr_accent_5": ha("a1_600", 0xFF6650A4, alpha: 0x38),
                "tr_accent_7": ha("a1_300", 0xFFB69DF8, alpha: 0x33),
                "red_5": h6("monetRedLight", 0xFFB3261E),
                "green_5": h6("monetGreenCall", 0xFF4CAF50),
                "blue_5": h6("a1_500", 0xFF7F67BE),
                "yellow_5": h6("a3_500", 0xFF986977),
                "orange_5": h6("a3_600", 0xFF7D5260),
                "black": "black",
                "white": "white",
            ]
        }
    }

    // Preserves JSON key insertion order using JSONSerialization / regex line scan on the bundled resource
    private static func loadOrderedTemplatePairs(resourceName: String) -> [(String, String)] {
        guard let url = Bundle.main.url(forResource: resourceName, withExtension: "json"),
              let text = try? String(contentsOf: url, encoding: .utf8) else {
            return []
        }
        var pairs: [(String, String)] = []
        let pattern = #"^\s*"([^"]+)"\s*:\s*"([^"]*)"\s*,?\s*$"#
        let regex = try? NSRegularExpression(pattern: pattern)
        for line in text.components(separatedBy: .newlines) {
            let range = NSRange(line.startIndex..<line.endIndex, in: line)
            if let match = regex?.firstMatch(in: line, range: range),
               let r1 = Range(match.range(at: 1), in: line),
               let r2 = Range(match.range(at: 2), in: line) {
                pairs.append((String(line[r1]), String(line[r2])))
            }
        }
        return pairs
    }

    static func serializeEntriesToTgIos(name: String, entries: [ParsedIosThemeEntry]) -> String {
        final class TreeNode {
            var key: String
            var leafValue: String?
            var children: [TreeNode] = []

            init(key: String, leafValue: String? = nil) {
                self.key = key
                self.leafValue = leafValue
            }
        }

        let root = TreeNode(key: "")
        for entry in entries {
            let parts = entry.path.split(separator: ".").map(String.init)
            guard !parts.isEmpty else { continue }
            var cursor = root
            for (idx, part) in parts.enumerated() {
                if let existing = cursor.children.first(where: { $0.key == part }) {
                    cursor = existing
                } else {
                    let node = TreeNode(key: part)
                    cursor.children.append(node)
                    cursor = node
                }
                if idx == parts.count - 1 {
                    cursor.leafValue = entry.value
                }
            }
        }

        var lines: [String] = ["name: \(name)"]
        func dump(_ node: TreeNode, indent: Int) {
            let prefix = String(repeating: "  ", count: indent)
            if let val = node.leafValue, node.children.isEmpty {
                lines.append("\(prefix)\(node.key): \(val)")
            } else {
                lines.append("\(prefix)\(node.key):")
                for child in node.children {
                    dump(child, indent: indent + 1)
                }
            }
        }
        for child in root.children {
            dump(child, indent: 0)
        }
        return lines.joined(separator: "\n") + "\n"
    }

    static func parseTgIosThemeText(_ text: String) -> (name: String, entries: [ParsedIosThemeEntry]) {
        var themeName = "Custom iOS Theme"
        var stack: [String] = []
        var entries: [ParsedIosThemeEntry] = []

        for rawLine in text.components(separatedBy: .newlines) {
            let trimmed = rawLine.trimmingCharacters(in: .whitespaces)
            if trimmed.isEmpty || trimmed.hasPrefix("#") || trimmed.hasPrefix("//") {
                continue
            }
            guard let colonIdx = rawLine.firstIndex(of: ":") else { continue }
            let keyPart = rawLine[..<colonIdx]
            let indentCount = keyPart.prefix(while: { $0 == " " }).count
            let level = indentCount / 2
            let key = keyPart.trimmingCharacters(in: .whitespaces)
            let valStart = rawLine.index(after: colonIdx)
            let value = rawLine[valStart...].trimmingCharacters(in: .whitespaces)

            while stack.count > level {
                stack.removeLast()
            }

            if key == "name" && level == 0 && !value.isEmpty {
                themeName = value
                continue
            }

            if value.isEmpty {
                stack.append(key)
            } else {
                let fullPath = (stack + [key]).joined(separator: ".")
                entries.append(ParsedIosThemeEntry(id: fullPath, path: fullPath, value: value))
            }
        }

        return (themeName, entries)
    }
}
