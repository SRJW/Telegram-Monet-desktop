import Foundation
import UIKit
import SwiftUI

enum MonetColorSchemeType: String, CaseIterable, Codable, Identifiable {
    case tonalSpot = "TONAL_SPOT"
    case fidelity = "FIDELITY"
    case vibrant = "VIBRANT"
    case neutral = "NEUTRAL"
    case expressive = "EXPRESSIVE"
    case fruitSalad = "FRUIT_SALAD"
    case rainbow = "RAINBOW"
    case content = "CONTENT"
    case monochrome = "MONOCHROME"

    var id: String { rawValue }

    var displayNameEs: String {
        switch self {
        case .tonalSpot: return "Tonal Spot (Android 12)"
        case .fidelity: return "Fidelidad"
        case .vibrant: return "Vibrante"
        case .neutral: return "Neutral"
        case .expressive: return "Expresivo"
        case .fruitSalad: return "Ensalada de frutas"
        case .rainbow: return "Arcoíris"
        case .content: return "Contenido"
        case .monochrome: return "Monocromo"
        }
    }

    var displayNameEn: String {
        switch self {
        case .tonalSpot: return "Tonal Spot (Android 12)"
        case .fidelity: return "Fidelity"
        case .vibrant: return "Vibrant"
        case .neutral: return "Neutral"
        case .expressive: return "Expressive"
        case .fruitSalad: return "Fruit Salad"
        case .rainbow: return "Rainbow"
        case .content: return "Content"
        case .monochrome: return "Monochrome"
        }
    }
}

struct MonetPreset: Identifiable, Codable, Equatable {
    let id: String
    var name: String
    var seedHex: String
    var scheme: MonetColorSchemeType
    var isBuiltIn: Bool
}

struct MonetColorEngine {
    static let hctTones: [Int] = [0, 10, 20, 30, 40, 50, 60, 70, 80, 90, 95, 99, 100]

    static let builtInPresets: [MonetPreset] = [
        MonetPreset(id: "a12_purple", name: "Android 12", seedHex: "#6650A4", scheme: .tonalSpot, isBuiltIn: true),
        MonetPreset(id: "pixel_blue", name: "Pixel Blue", seedHex: "#1B6EF3", scheme: .tonalSpot, isBuiltIn: true),
        MonetPreset(id: "pixel_sage", name: "Pixel Sage", seedHex: "#386A20", scheme: .tonalSpot, isBuiltIn: true),
        MonetPreset(id: "pixel_sand", name: "Warm Sand", seedHex: "#8F4E00", scheme: .tonalSpot, isBuiltIn: true),
        MonetPreset(id: "pixel_rose", name: "Coral Rose", seedHex: "#9C4146", scheme: .vibrant, isBuiltIn: true),
        MonetPreset(id: "pixel_teal", name: "Ocean Teal", seedHex: "#006A60", scheme: .tonalSpot, isBuiltIn: true),
    ]

    // Exact Android 12 baseline monet_colors.xml table for the default Material 3 Purple
    static let android12BaselineTokens: [String: UInt32] = [
        "n1_0": 0xFFFFFFFF, "n1_10": 0xFFFFFBFF, "n1_50": 0xFFF4EFF4, "n1_100": 0xFFE6E0E9,
        "n1_200": 0xFFCAC4D0, "n1_300": 0xFFAEA9B4, "n1_400": 0xFF938F99, "n1_500": 0xFF79747E,
        "n1_600": 0xFF605D62, "n1_700": 0xFF484649, "n1_800": 0xFF313033, "n1_900": 0xFF1C1B1F,
        "n1_1000": 0xFF000000,
        "n2_0": 0xFFFFFFFF, "n2_10": 0xFFFFFBFF, "n2_50": 0xFFF5EEFA, "n2_100": 0xFFE7E0EC,
        "n2_200": 0xFFCAC4D0, "n2_300": 0xFFAEA9B4, "n2_400": 0xFF938F99, "n2_500": 0xFF79747E,
        "n2_600": 0xFF605D72, "n2_700": 0xFF49454F, "n2_800": 0xFF322F37, "n2_900": 0xFF1D1A22,
        "n2_1000": 0xFF000000,
        "a1_0": 0xFFFFFFFF, "a1_10": 0xFFFFF8FF, "a1_50": 0xFFF6EDFF, "a1_100": 0xFFEADDFF,
        "a1_200": 0xFFD0BCFF, "a1_300": 0xFFB69DF8, "a1_400": 0xFF9A82DB, "a1_500": 0xFF7F67BE,
        "a1_600": 0xFF6650A4, "a1_700": 0xFF4F378B, "a1_800": 0xFF381E72, "a1_900": 0xFF21005D,
        "a1_1000": 0xFF000000,
        "a2_0": 0xFFFFFFFF, "a2_10": 0xFFFFF8FF, "a2_50": 0xFFF6EDFF, "a2_100": 0xFFE8DEF8,
        "a2_200": 0xFFCCC2DC, "a2_300": 0xFFB0A7C0, "a2_400": 0xFF958DA5, "a2_500": 0xFF7A7289,
        "a2_600": 0xFF625B71, "a2_700": 0xFF4A4458, "a2_800": 0xFF332D41, "a2_900": 0xFF1D192B,
        "a2_1000": 0xFF000000,
        "a3_0": 0xFFFFFFFF, "a3_10": 0xFFFFF8FF, "a3_50": 0xFFFFECF0, "a3_100": 0xFFFFD8E4,
        "a3_200": 0xFFEFB8C8, "a3_300": 0xFFD29DAC, "a3_400": 0xFFB58392, "a3_500": 0xFF986977,
        "a3_600": 0xFF7D5260, "a3_700": 0xFF633B48, "a3_800": 0xFF4A2532, "a3_900": 0xFF31111D,
        "a3_1000": 0xFF000000,
        "monetRedLight": 0xFFB3261E,
        "monetRedDark": 0xFFF2B8B5,
        "monetGreenCall": 0xFF4CAF50,
        "monetRedCall": 0xFFEF5350,
    ]

    static func generateTokens(seedArgb: UInt32, scheme: MonetColorSchemeType) -> [String: UInt32] {
        // Use exact Android 12 monet_colors.xml table if default baseline seed + tonalSpot
        if (seedArgb & 0x00FFFFFF) == 0x6650A4 && scheme == .tonalSpot {
            return android12BaselineTokens
        }

        let hct = HctColor.fromArgb(seedArgb)
        let hue = hct.hue
        let chroma = hct.chroma

        let (pHue, pChroma, sHue, sChroma, tHue, tChroma, nHue, nChroma, nvChroma):
            (Double, Double, Double, Double, Double, Double, Double, Double, Double)

        switch scheme {
        case .tonalSpot:
            pHue = hue; pChroma = max(36.0, chroma)
            sHue = hue; sChroma = 16.0
            tHue = sanitizeDegrees(hue + 60.0); tChroma = 24.0
            nHue = hue; nChroma = 6.0; nvChroma = 8.0

        case .fidelity, .content:
            pHue = hue; pChroma = chroma
            sHue = hue; sChroma = max(chroma - 32.0, chroma * 0.5)
            tHue = sanitizeDegrees(hue + 60.0); tChroma = max(24.0, chroma * 0.7)
            nHue = hue; nChroma = chroma / 8.0; nvChroma = (chroma / 8.0) + 4.0

        case .vibrant:
            pHue = hue; pChroma = 200.0
            sHue = rotateHue(hue, offsets: [0, 41, 61, 101, 131, 181, 251, 301, 360], rotations: [18, 15, 10, 12, 15, 18, 15, 12])
            sChroma = 24.0
            tHue = rotateHue(hue, offsets: [0, 41, 61, 101, 131, 181, 251, 301, 360], rotations: [35, 30, 20, 25, 30, 35, 30, 25])
            tChroma = 32.0
            nHue = hue; nChroma = 10.0; nvChroma = 12.0

        case .neutral:
            pHue = hue; pChroma = 12.0
            sHue = hue; sChroma = 8.0
            tHue = hue; tChroma = 16.0
            nHue = hue; nChroma = 2.0; nvChroma = 2.0

        case .expressive:
            pHue = sanitizeDegrees(hue + 240.0); pChroma = 40.0
            sHue = rotateHue(hue, offsets: [0, 21, 51, 121, 151, 191, 271, 321, 360], rotations: [45, 95, 45, 20, 45, 90, 45, 45])
            sChroma = 24.0
            tHue = rotateHue(hue, offsets: [0, 21, 51, 121, 151, 191, 271, 321, 360], rotations: [120, 120, 20, 45, 20, 15, 20, 120])
            tChroma = 32.0
            nHue = sanitizeDegrees(hue + 15.0); nChroma = 8.0; nvChroma = 12.0

        case .fruitSalad:
            pHue = sanitizeDegrees(hue - 50.0); pChroma = 48.0
            sHue = sanitizeDegrees(hue - 50.0); sChroma = 36.0
            tHue = hue; tChroma = 36.0
            nHue = hue; nChroma = 10.0; nvChroma = 16.0

        case .rainbow:
            pHue = hue; pChroma = 48.0
            sHue = hue; sChroma = 16.0
            tHue = sanitizeDegrees(hue + 60.0); tChroma = 24.0
            nHue = hue; nChroma = 0.0; nvChroma = 0.0

        case .monochrome:
            pHue = hue; pChroma = 0.0
            sHue = hue; sChroma = 0.0
            tHue = hue; tChroma = 0.0
            nHue = hue; nChroma = 0.0; nvChroma = 0.0
        }

        let palettes: [(String, Double, Double)] = [
            ("a1", pHue, pChroma),
            ("a2", sHue, sChroma),
            ("a3", tHue, tChroma),
            ("n1", nHue, nChroma),
            ("n2", nHue, nvChroma),
        ]

        var result: [String: UInt32] = [
            "monetRedLight": 0xFFB3261E,
            "monetRedDark": 0xFFF2B8B5,
            "monetGreenCall": 0xFF4CAF50,
            "monetRedCall": 0xFFEF5350,
        ]

        for (prefix, ph, pc) in palettes {
            for hctTone in hctTones {
                let androidTone = 1000 - hctTone * 10
                let argb = HctColor.solveToArgb(hue: ph, chroma: pc, tone: Double(hctTone))
                result["\(prefix)_\(androidTone)"] = argb
            }
        }
        return result
    }

    static func exampleTriple(seedArgb: UInt32, scheme: MonetColorSchemeType) -> (Color, Color, Color) {
        let tokens = generateTokens(seedArgb: seedArgb, scheme: scheme)
        return (
            Color(argb: tokens["a1_600"] ?? 0xFF6650A4),
            Color(argb: tokens["a2_600"] ?? 0xFF625B71),
            Color(argb: tokens["a3_600"] ?? 0xFF7D5260)
        )
    }

    static func argbFromHex(_ hex: String) -> UInt32? {
        let clean = hex.trimmingCharacters(in: .whitespacesAndNewlines)
            .replacingOccurrences(of: "#", with: "")
        if clean.count == 6, let val = UInt32(clean, radix: 16) {
            return 0xFF000000 | val
        }
        if clean.count == 8, let val = UInt32(clean, radix: 16) {
            return val
        }
        return nil
    }

    static func hex6(from argb: UInt32) -> String {
        String(format: "%06x", argb & 0x00FFFFFF)
    }

    static func hexWithHash(from argb: UInt32) -> String {
        String(format: "#%06X", argb & 0x00FFFFFF)
    }

    static func argbWithAlpha(_ argb: UInt32, alpha: UInt8) -> String {
        let combined = (UInt32(alpha) << 24) | (argb & 0x00FFFFFF)
        return String(format: "%08x", combined)
    }

    private static func sanitizeDegrees(_ deg: Double) -> Double {
        let m = deg.truncatingRemainder(dividingBy: 360.0)
        return m < 0 ? m + 360.0 : m
    }

    private static func rotateHue(_ sourceHue: Double, offsets: [Double], rotations: [Double]) -> Double {
        let h = sanitizeDegrees(sourceHue)
        for i in 0..<(offsets.count - 1) {
            if h >= offsets[i] && h < offsets[i + 1] {
                return sanitizeDegrees(h + rotations[i])
            }
        }
        return h
    }
}

// MARK: - Material Color Utilities CAM16 / HCT Math in Swift

struct HctColor {
    let hue: Double
    let chroma: Double
    let tone: Double

    static func fromArgb(_ argb: UInt32) -> HctColor {
        let (r, g, b) = srgbComponents(argb)
        let lr = linearized(r)
        let lg = linearized(g)
        let lb = linearized(b)
        let x = 0.41233895 * lr + 0.35762064 * lg + 0.18051042 * lb
        let y = 0.2126 * lr + 0.7152 * lg + 0.0722 * lb
        let z = 0.01932141 * lr + 0.11916382 * lg + 0.95034478 * lb
        let (h, c) = xyzToCam16HueChroma(x: x * 100.0, y: y * 100.0, z: z * 100.0)
        let t = lstarFromY(y * 100.0)
        return HctColor(hue: h, chroma: c, tone: t)
    }

    static func solveToArgb(hue: Double, chroma: Double, tone: Double) -> UInt32 {
        if tone < 0.0001 { return 0xFF000000 }
        if tone > 99.9999 { return 0xFFFFFFFF }
        if chroma < 0.5 {
            let gray = delinearized(yFromLstar(tone))
            return argb(r: gray, g: gray, b: gray)
        }

        // Binary search chroma from target down to 0 until valid in-gamut RGB exists at target tone
        var lowC = 0.0
        var highC = chroma
        var bestArgb = solveAtToneAndChroma(hue: hue, chroma: 0.0, tone: tone) ?? 0xFF808080

        if let direct = solveAtToneAndChroma(hue: hue, chroma: chroma, tone: tone) {
            return direct
        }

        for _ in 0..<14 {
            let midC = (lowC + highC) * 0.5
            if let candidate = solveAtToneAndChroma(hue: hue, chroma: midC, tone: tone) {
                bestArgb = candidate
                lowC = midC
            } else {
                highC = midC
            }
        }
        return bestArgb
    }

    private static func solveAtToneAndChroma(hue: Double, chroma: Double, tone: Double) -> UInt32? {
        // Binary search CAM16 J in [0, 100] so resulting luminance Y matches target L* tone
        let targetY = yFromLstar(tone)
        var lowJ = 0.0
        var highJ = 100.0

        for _ in 0..<18 {
            let midJ = (lowJ + highJ) * 0.5
            let (r, g, b, y) = cam16JchToLinearRgb(J: midJ, C: chroma, h: hue)
            if y < targetY {
                lowJ = midJ
            } else {
                highJ = midJ
            }
            if abs(y - targetY) < 0.02 {
                if r >= -0.002 && r <= 100.002 && g >= -0.002 && g <= 100.002 && b >= -0.002 && b <= 100.002 {
                    return argb(r: delinearized(r), g: delinearized(g), b: delinearized(b))
                }
                return nil
            }
        }
        let (r, g, b, y) = cam16JchToLinearRgb(J: (lowJ + highJ) * 0.5, C: chroma, h: hue)
        if abs(y - targetY) < 0.5 && r >= -0.01 && r <= 100.01 && g >= -0.01 && g <= 100.01 && b >= -0.01 && b <= 100.01 {
            return argb(r: delinearized(r), g: delinearized(g), b: delinearized(b))
        }
        return nil
    }

    // Standard sRGB ViewingConditions constants (Material Color Utilities defaults: Yb=18, adaptingLuminance=11.725)
    private static let fl = 0.3884814537800353
    private static let nbb = 0.725
    private static let nc = 1.0
    private static let c = 0.69
    private static let n = 0.18418651851244416
    private static let z = 1.909169568483652
    private static let aw = 29.980997194447333
    private static let rgbD: (Double, Double, Double) = (1.02117770275752, 0.9863077294280124, 0.9339605082802299)
    private static let flRoot = 0.7894960452383705

    private static func xyzToCam16HueChroma(x: Double, y: Double, z: Double) -> (Double, Double) {
        let rC = 0.401288 * x + 0.650173 * y - 0.051461 * z
        let gC = -0.250268 * x + 1.204414 * y + 0.045854 * z
        let bC = -0.002079 * x + 0.048952 * y + 0.953127 * z

        let rD = rgbD.0 * rC
        let gD = rgbD.1 * gC
        let bD = rgbD.2 * bC

        let rAF = pow(fl * abs(rD) / 100.0, 0.42)
        let gAF = pow(fl * abs(gD) / 100.0, 0.42)
        let bAF = pow(fl * abs(bD) / 100.0, 0.42)

        let rA = (rD < 0 ? -1.0 : 1.0) * 400.0 * rAF / (rAF + 27.13)
        let gA = (gD < 0 ? -1.0 : 1.0) * 400.0 * gAF / (gAF + 27.13)
        let bA = (bD < 0 ? -1.0 : 1.0) * 400.0 * bAF / (bAF + 27.13)

        let a = (11.0 * rA - 12.0 * gA + bA) / 11.0
        let b = (rA + gA - 2.0 * bA) / 9.0
        let u = (20.0 * rA + 20.0 * gA + 21.0 * bA) / 20.0
        let p2 = (40.0 * rA + 20.0 * gA + bA) / 20.0

        let radians = atan2(b, a)
        var degrees = radians * 180.0 / .pi
        if degrees < 0 { degrees += 360.0 }
        let hue = degrees

        let j = 100.0 * pow((p2 * nbb) / aw, c * self.z)
        let eHue = 0.25 * (cos((hue < 20.14 ? hue + 360.0 : hue) * .pi / 180.0 + 2.0) + 3.8)
        let p1 = 50000.0 / 13.0 * nc * nbb * eHue
        let t = (p1 * hypot(a, b)) / (u + 0.305)
        let alpha = pow(1.64 - pow(0.29, n), 0.73) * pow(t, 0.9)
        let chroma = alpha * sqrt(max(0.0, j) / 100.0)
        return (hue, chroma)
    }

    private static func cam16JchToLinearRgb(J: Double, C: Double, h: Double) -> (Double, Double, Double, Double) {
        let alpha = (C == 0 || J == 0) ? 0.0 : C / sqrt(J / 100.0)
        let t = pow(alpha / pow(1.64 - pow(0.29, n), 0.73), 1.0 / 0.9)
        let hRad = h * .pi / 180.0
        let eHue = 0.25 * (cos(hRad + 2.0) + 3.8)
        let ac = aw * pow(J / 100.0, 1.0 / c / z)
        let p1 = eHue * (50000.0 / 13.0) * nc * nbb
        let p2 = ac / nbb
        let gamma = 23.0 * (p2 + 0.305) * t / (23.0 * p1 + 11.0 * t * cos(hRad) + 108.0 * t * sin(hRad))
        let a = gamma * cos(hRad)
        let b = gamma * sin(hRad)

        let rA = (460.0 * p2 + 451.0 * a + 288.0 * b) / 1403.0
        let gA = (460.0 * p2 - 891.0 * a - 261.0 * b) / 1403.0
        let bA = (460.0 * p2 - 220.0 * a - 6300.0 * b) / 1403.0

        func inv(_ v: Double) -> Double {
            let base = max(0.0, (27.13 * abs(v)) / max(1e-6, 400.0 - abs(v)))
            return (v < 0 ? -1.0 : 1.0) * (100.0 / fl) * pow(base, 1.0 / 0.42)
        }

        let rT = inv(rA) / rgbD.0
        let gT = inv(gA) / rgbD.1
        let bT = inv(bA) / rgbD.2

        let x = 1.86206786 * rT - 1.01125463 * gT + 0.14918677 * bT
        let y = 0.38752654 * rT + 0.62144744 * gT - 0.00897398 * bT
        let z = -0.01584150 * rT - 0.03412294 * gT + 1.04996444 * bT

        let lr = 3.2413774792388685 * x - 1.5376652402851851 * y - 0.49885366846268053 * z
        let lg = -0.9691452513005321 * x + 1.8758853451067872 * y + 0.04156585616912061 * z
        let lb = 0.05562093689691305 * x - 0.20395524564742123 * y + 1.0571799111220335 * z
        return (lr, lg, lb, y)
    }

    private static func srgbComponents(_ argb: UInt32) -> (Int, Int, Int) {
        (Int((argb >> 16) & 0xFF), Int((argb >> 8) & 0xFF), Int(argb & 0xFF))
    }

    private static func linearized(_ component: Int) -> Double {
        let normalized = Double(component) / 255.0
        if normalized <= 0.040449936 {
            return normalized / 12.92
        }
        return pow((normalized + 0.055) / 1.055, 2.4)
    }

    private static func delinearized(_ rgbComponent: Double) -> Int {
        let normalized = max(0.0, min(1.0, rgbComponent / 100.0))
        let srgb = normalized <= 0.0031308
            ? normalized * 12.92
            : 1.055 * pow(normalized, 1.0 / 2.4) - 0.055
        return max(0, min(255, Int((srgb * 255.0).rounded())))
    }

    private static func argb(r: Int, g: Int, b: Int) -> UInt32 {
        0xFF000000 | (UInt32(r & 0xFF) << 16) | (UInt32(g & 0xFF) << 8) | UInt32(b & 0xFF)
    }

    private static func yFromLstar(_ lstar: Double) -> Double {
        100.0 * labInvf((lstar + 16.0) / 116.0)
    }

    private static func lstarFromY(_ y: Double) -> Double {
        116.0 * labF(y / 100.0) - 16.0
    }

    private static func labF(_ t: Double) -> Double {
        let e = 216.0 / 24389.0
        let kappa = 24389.0 / 27.0
        return t > e ? pow(t, 1.0 / 3.0) : (kappa * t + 16.0) / 116.0
    }

    private static func labInvf(_ ft: Double) -> Double {
        let e = 216.0 / 24389.0
        let kappa = 24389.0 / 27.0
        let ft3 = ft * ft * ft
        return ft3 > e ? ft3 : (116.0 * ft - 16.0) / kappa
    }
}

// MARK: - Image Seed Extraction (Quantizer + Material Score)

enum ImageColorExtractor {
    static func extractSeedColors(from image: UIImage, count: Int = 4) -> [UInt32] {
        let size = 96
        let colorSpace = CGColorSpaceCreateDeviceRGB()
        var rawBytes = [UInt8](repeating: 0, count: size * size * 4)

        guard let ctx = CGContext(
            data: &rawBytes,
            width: size,
            height: size,
            bitsPerComponent: 8,
            bytesPerRow: size * 4,
            space: colorSpace,
            bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue | CGBitmapInfo.byteOrder32Big.rawValue
        ), let cgImage = image.cgImage else {
            return [0xFF6650A4]
        }

        ctx.draw(cgImage, in: CGRect(x: 0, y: 0, width: size, height: size))

        // Histogram in 5-bit quantized RGB buckets (32x32x32)
        var bucketCounts: [Int: Int] = [:]
        var bucketR: [Int: Int] = [:]
        var bucketG: [Int: Int] = [:]
        var bucketB: [Int: Int] = [:]

        for i in stride(from: 0, to: rawBytes.count, by: 4) {
            let a = rawBytes[i + 3]
            if a < 128 { continue }
            let r = Int(rawBytes[i])
            let g = Int(rawBytes[i + 1])
            let b = Int(rawBytes[i + 2])
            let key = ((r >> 3) << 10) | ((g >> 3) << 5) | (b >> 3)
            bucketCounts[key, default: 0] += 1
            bucketR[key, default: 0] += r
            bucketG[key, default: 0] += g
            bucketB[key, default: 0] += b
        }

        // Score buckets by chroma suitability + population (similar to Material Score)
        var scored: [(argb: UInt32, hue: Double, score: Double)] = []
        let totalPixels = Double(max(1, size * size))

        for (key, pop) in bucketCounts where pop > 3 {
            let r = bucketR[key]! / pop
            let g = bucketG[key]! / pop
            let b = bucketB[key]! / pop
            let argb: UInt32 = 0xFF000000 | (UInt32(r) << 16) | (UInt32(g) << 8) | UInt32(b)
            let hct = HctColor.fromArgb(argb)
            if hct.chroma < 12.0 || hct.tone < 12.0 || hct.tone > 92.0 { continue }
            let proportionScore = (Double(pop) / totalPixels) * 100.0 * 0.7
            let chromaScore = (hct.chroma - 48.0) * (hct.chroma < 48.0 ? 0.1 : 0.3)
            scored.append((argb, hct.hue, proportionScore + chromaScore + hct.chroma * 0.4))
        }

        scored.sort { $0.score > $1.score }

        var chosen: [(argb: UInt32, hue: Double)] = []
        for item in scored {
            let tooClose = chosen.contains { existing in
                let diff = abs(existing.hue - item.hue)
                return min(diff, 360.0 - diff) < 20.0
            }
            if !tooClose {
                chosen.append((item.argb, item.hue))
                if chosen.count >= count { break }
            }
        }

        if chosen.isEmpty {
            return [0xFF6650A4]
        }
        return chosen.map { $0.argb }
    }
}

extension Color {
    init(argb: UInt32) {
        let a = Double((argb >> 24) & 0xFF) / 255.0
        let r = Double((argb >> 16) & 0xFF) / 255.0
        let g = Double((argb >> 8) & 0xFF) / 255.0
        let b = Double(argb & 0xFF) / 255.0
        self.init(.sRGB, red: r, green: g, blue: b, opacity: a)
    }

    var toArgb: UInt32 {
        let ui = UIColor(self)
        var r: CGFloat = 0, g: CGFloat = 0, b: CGFloat = 0, a: CGFloat = 1
        ui.getRed(&r, green: &g, blue: &b, alpha: &a)
        let ai = UInt32(max(0, min(255, Int((a * 255).rounded()))))
        let ri = UInt32(max(0, min(255, Int((r * 255).rounded()))))
        let gi = UInt32(max(0, min(255, Int((g * 255).rounded()))))
        let bi = UInt32(max(0, min(255, Int((b * 255).rounded()))))
        return (ai << 24) | (ri << 16) | (gi << 8) | bi
    }
}
