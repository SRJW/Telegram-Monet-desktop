import SwiftUI

struct ContentView: View {
    @StateObject private var vm = AppViewModel()
    @Environment(\.colorScheme) private var systemColorScheme
    @State private var selectedTab: Int = 0
    @State private var showNewPaletteSheet = false
    @State private var editingPalette: MonetPreset? = nil
    @State private var previewingPreset: MonetPreset? = nil
    @State private var showHelpSheet = false

    private var accentColor: Color {
        let key = systemColorScheme == .dark ? "a1_300" : "a1_600"
        return Color(argb: vm.activeTokens[key] ?? 0xFF6650A4)
    }

    var body: some View {
        TabView(selection: $selectedTab) {
            NavigationView {
                GeneratorView(
                    vm: vm,
                    accentColor: accentColor,
                    onTapPreset: { preset in previewingPreset = preset },
                    onAddPalette: {
                        editingPalette = nil
                        showNewPaletteSheet = true
                    },
                    onOpenEditor: { isDark in
                        vm.loadGeneratedIntoEditor(isDark: isDark)
                        selectedTab = 1
                    },
                    onOpenHelp: { showHelpSheet = true }
                )
                .navigationTitle("TgMonet iOS")
            }
            .navigationViewStyle(.stack)
            .tabItem {
                Label("Generador", systemImage: "paintpalette.fill")
            }
            .tag(0)

            NavigationView {
                ThemeEditorView(vm: vm, accentColor: accentColor)
                    .navigationTitle("Modificar tema")
            }
            .navigationViewStyle(.stack)
            .tabItem {
                Label("Editor", systemImage: "slider.horizontal.3")
            }
            .tag(1)
        }
        .accentColor(accentColor)
        .sheet(isPresented: $vm.showShareSheet) {
            if let url = vm.shareFileURL {
                ShareSheetView(activityItems: [url])
            }
        }
        .sheet(item: $previewingPreset) { preset in
            PalettePreviewSheet(
                preset: preset,
                isSelected: vm.selectedPresetId == preset.id,
                accentColor: accentColor,
                onApply: {
                    vm.selectPreset(preset)
                    previewingPreset = nil
                },
                onEdit: {
                    editingPalette = preset
                    previewingPreset = nil
                    showNewPaletteSheet = true
                },
                onDelete: {
                    vm.deletePalette(preset)
                    previewingPreset = nil
                }
            )
        }
        .sheet(isPresented: $showNewPaletteSheet) {
            NewPaletteSheet(
                vm: vm,
                editingPreset: editingPalette,
                accentColor: accentColor
            )
        }
        .sheet(isPresented: $showHelpSheet) {
            HelpSheetView(accentColor: accentColor)
        }
        .alert("Aviso", isPresented: Binding(
            get: { vm.statusMessage != nil },
            set: { if !$0 { vm.statusMessage = nil } }
        )) {
            Button("OK", role: .cancel) { vm.statusMessage = nil }
        } message: {
            Text(vm.statusMessage ?? "")
        }
    }
}

// MARK: - Generator View

struct GeneratorView: View {
    @ObservedObject var vm: AppViewModel
    let accentColor: Color
    var onTapPreset: (MonetPreset) -> Void
    var onAddPalette: () -> Void
    var onOpenEditor: (Bool) -> Void
    var onOpenHelp: () -> Void

    @Environment(\.colorScheme) private var colorScheme

    private var cardBg: Color {
        colorScheme == .dark
            ? Color(argb: vm.activeTokens["n2_800"] ?? 0xFF322F37).opacity(0.6)
            : Color(argb: vm.activeTokens["n1_50"] ?? 0xFFF4EFF4)
    }

    var body: some View {
        ScrollView {
            VStack(spacing: 16) {
                // Live Telegram iOS Preview
                TelegramIosPreviewCard(vm: vm, cardBg: cardBg, accentColor: accentColor)

                // Light & Dark Theme Cards
                HStack(spacing: 12) {
                    ThemeActionCard(
                        title: "Claro",
                        subtitle: "Tema claro Monet (.tgios-theme)",
                        icon: "sun.max.fill",
                        cardBg: cardBg,
                        accentColor: accentColor,
                        onGenerate: { vm.generateAndShare(isDark: false) },
                        onEdit: { onOpenEditor(false) }
                    )

                    ThemeActionCard(
                        title: vm.isAmoled ? "AMOLED" : "Oscuro",
                        subtitle: vm.isAmoled ? "Negro puro + Monet" : "Tema oscuro Monet",
                        icon: "moon.fill",
                        cardBg: cardBg,
                        accentColor: accentColor,
                        onGenerate: { vm.generateAndShare(isDark: true) },
                        onEdit: { onOpenEditor(true) }
                    )
                }

                // Android 12 Monet Palettes Card
                VStack(alignment: .leading, spacing: 12) {
                    HStack {
                        Image(systemName: "paintpalette")
                            .foregroundColor(accentColor)
                        Text("Paleta Monet (Android 12)")
                            .font(.headline)
                        Spacer()
                    }

                    ScrollView(.horizontal, showsIndicators: false) {
                        HStack(spacing: 14) {
                            ForEach(vm.allPresets) { preset in
                                let seed = MonetColorEngine.argbFromHex(preset.seedHex) ?? 0xFF6650A4
                                let (c1, c2, c3) = MonetColorEngine.exampleTriple(seedArgb: seed, scheme: preset.scheme)
                                VStack(spacing: 5) {
                                    PaletteCircleView(
                                        top: c1,
                                        bottomLeft: c2,
                                        bottomRight: c3,
                                        size: 52,
                                        isSelected: vm.selectedPresetId == preset.id
                                    )
                                    Text(preset.name)
                                        .font(.caption2)
                                        .lineLimit(1)
                                        .frame(width: 62)
                                }
                                .onTapGesture {
                                    onTapPreset(preset)
                                }
                            }

                            VStack(spacing: 5) {
                                Button(action: onAddPalette) {
                                    ZStack {
                                        Circle()
                                            .fill(accentColor.opacity(0.18))
                                            .frame(width: 52, height: 52)
                                        Image(systemName: "plus")
                                            .font(.title3.weight(.semibold))
                                            .foregroundColor(accentColor)
                                    }
                                }
                                Text("Nueva")
                                    .font(.caption2)
                                    .foregroundColor(.secondary)
                            }
                        }
                        .padding(.vertical, 4)
                    }
                }
                .padding(16)
                .background(cardBg)
                .cornerRadius(24)

                // Settings Card (matching Android Telegram-Monet)
                VStack(alignment: .leading, spacing: 8) {
                    HStack {
                        Image(systemName: "gearshape.fill")
                            .foregroundColor(accentColor)
                        Text("Ajustes")
                            .font(.headline)
                    }
                    .padding(.bottom, 4)

                    Toggle("Modo AMOLED (#000000)", isOn: $vm.isAmoled)
                        .onChange(of: vm.isAmoled) { _ in vm.saveSettings() }
                    Divider()
                    Toggle("Gradiente y acento intenso", isOn: $vm.isGradient)
                        .onChange(of: vm.isGradient) { _ in vm.saveSettings() }
                    Divider()
                    Toggle("Habilitar Monet para apodos", isOn: $vm.isNicknameMonet)
                        .onChange(of: vm.isNicknameMonet) { _ in vm.saveSettings() }
                    Divider()
                    Toggle("Estilo alternativo saliente", isOn: $vm.isAlterOutColor)
                        .onChange(of: vm.isAlterOutColor) { _ in vm.saveSettings() }
                    Divider()
                    Toggle("Habilitar divisores", isOn: $vm.isUseDivider)
                        .onChange(of: vm.isUseDivider) { _ in vm.saveSettings() }
                }
                .tint(accentColor)
                .padding(16)
                .background(cardBg)
                .cornerRadius(24)

                Button(action: onOpenHelp) {
                    HStack {
                        Image(systemName: "questionmark.circle.fill")
                        Text("¿Cómo aplicar el tema en Telegram iOS?")
                            .fontWeight(.semibold)
                    }
                    .frame(maxWidth: .infinity)
                    .padding(14)
                    .background(accentColor.opacity(0.14))
                    .foregroundColor(accentColor)
                    .cornerRadius(18)
                }
            }
            .padding(16)
        }
    }
}

struct ThemeActionCard: View {
    let title: String
    let subtitle: String
    let icon: String
    let cardBg: Color
    let accentColor: Color
    var onGenerate: () -> Void
    var onEdit: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 8) {
                Image(systemName: icon)
                    .foregroundColor(accentColor)
                Text(title)
                    .font(.headline)
            }
            Text(subtitle)
                .font(.caption)
                .foregroundColor(.secondary)
                .fixedSize(horizontal: false, vertical: true)

            Button(action: onGenerate) {
                Text("Compartir / Aplicar")
                    .font(.caption.weight(.semibold))
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 9)
                    .background(accentColor)
                    .foregroundColor(.white)
                    .cornerRadius(999)
            }

            Button(action: onEdit) {
                Text("Editar en Editor")
                    .font(.caption.weight(.semibold))
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 7)
                    .background(accentColor.opacity(0.15))
                    .foregroundColor(accentColor)
                    .cornerRadius(999)
            }
        }
        .padding(14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(cardBg)
        .cornerRadius(22)
    }
}

struct TelegramIosPreviewCard: View {
    @ObservedObject var vm: AppViewModel
    let cardBg: Color
    let accentColor: Color

    var body: some View {
        let tokens = vm.activeTokens
        let isDark = vm.previewIsDark
        let isAmoled = isDark && vm.isAmoled

        let navBg = isDark
            ? Color(argb: tokens[isAmoled ? "n1_1000" : "n1_900"] ?? 0xFF1C1B1F)
            : Color(argb: tokens["n1_50"] ?? 0xFFF4EFF4)
        let wallColor1 = isDark
            ? Color(argb: tokens[isAmoled ? "n1_1000" : "n1_900"] ?? 0xFF1C1B1F)
            : Color(argb: tokens[vm.isGradient ? "n1_50" : "a2_50"] ?? 0xFFF6EDFF)
        let wallColor2 = isDark
            ? Color(argb: tokens[isAmoled ? "n1_1000" : "n2_800"] ?? 0xFF322F37)
            : Color(argb: tokens["a2_100"] ?? 0xFFE8DEF8)
        let inBg = isDark
            ? Color(argb: tokens[isAmoled ? "n1_900" : "n2_800"] ?? 0xFF322F37)
            : Color(argb: tokens["n1_0"] ?? 0xFFFFFFFF)
        let inText = isDark
            ? Color(argb: tokens["n1_50"] ?? 0xFFF4EFF4)
            : Color(argb: tokens["n1_900"] ?? 0xFF1C1B1F)
        let inAccent = isDark
            ? Color(argb: tokens["a1_200"] ?? 0xFFD0BCFF)
            : Color(argb: tokens["a1_600"] ?? 0xFF6650A4)

        let outBg: Color = {
            if isDark {
                return vm.isAlterOutColor
                    ? Color(argb: tokens["a1_700"] ?? 0xFF4F378B)
                    : Color(argb: tokens["a1_300"] ?? 0xFFB69DF8)
            } else {
                return vm.isAlterOutColor
                    ? Color(argb: tokens["a1_100"] ?? 0xFFEADDFF)
                    : Color(argb: tokens["a1_600"] ?? 0xFF6650A4)
            }
        }()

        let outText: Color = {
            if isDark {
                return vm.isAlterOutColor
                    ? Color(argb: tokens["n1_50"] ?? 0xFFF4EFF4)
                    : Color(argb: tokens["n1_900"] ?? 0xFF1C1B1F)
            } else {
                return vm.isAlterOutColor
                    ? Color(argb: tokens["n1_900"] ?? 0xFF1C1B1F)
                    : Color(argb: tokens["n1_0"] ?? 0xFFFFFFFF)
            }
        }()

        VStack(spacing: 10) {
            HStack {
                Text("Vista previa Telegram iOS")
                    .font(.subheadline.weight(.semibold))
                Spacer()
                Picker("", selection: $vm.previewIsDark) {
                    Text("Claro").tag(false)
                    Text("Oscuro").tag(true)
                }
                .pickerStyle(.segmented)
                .frame(width: 140)
            }

            VStack(spacing: 0) {
                // iOS Nav Bar
                HStack {
                    Image(systemName: "chevron.left")
                        .foregroundColor(inAccent)
                    Spacer()
                    VStack(spacing: 1) {
                        Text("Telegram Monet")
                            .font(.caption.weight(.bold))
                            .foregroundColor(inText)
                        Text("en línea")
                            .font(.system(size: 10))
                            .foregroundColor(inAccent)
                    }
                    Spacer()
                    Circle()
                        .fill(inAccent)
                        .frame(width: 26, height: 26)
                        .overlay(Text("TM").font(.system(size: 10, weight: .bold)).foregroundColor(.white))
                }
                .padding(.horizontal, 12)
                .padding(.vertical, 8)
                .background(navBg)

                if vm.isUseDivider {
                    Divider()
                }

                // Chat area
                VStack(alignment: .leading, spacing: 8) {
                    VStack(alignment: .leading, spacing: 3) {
                        Text("Alex")
                            .font(.system(size: 11, weight: .bold))
                            .foregroundColor(vm.isNicknameMonet ? inAccent : .orange)
                        Text("Colores Monet de Android 12 en iPhone ✨")
                            .font(.caption)
                            .foregroundColor(inText)
                    }
                    .padding(10)
                    .background(inBg)
                    .cornerRadius(14)

                    HStack {
                        Spacer()
                        VStack(alignment: .trailing, spacing: 2) {
                            Text("¡Se ve increíble en Telegram iOS!")
                                .font(.caption)
                                .foregroundColor(outText)
                            Text("12:45 ✓✓")
                                .font(.system(size: 9))
                                .foregroundColor(outText.opacity(0.75))
                        }
                        .padding(10)
                        .background(outBg)
                        .cornerRadius(14)
                    }
                }
                .padding(12)
                .background(
                    vm.isGradient
                        ? AnyView(LinearGradient(colors: [wallColor1, wallColor2], startPoint: .topLeading, endPoint: .bottomTrailing))
                        : AnyView(wallColor1)
                )
            }
            .cornerRadius(18)
            .overlay(RoundedRectangle(cornerRadius: 18).stroke(Color.secondary.opacity(0.25), lineWidth: 1))
        }
        .padding(14)
        .background(cardBg)
        .cornerRadius(24)
    }
}

// MARK: - Palette Components & Sheets

struct PaletteCircleView: View {
    let top: Color
    let bottomLeft: Color
    let bottomRight: Color
    var size: CGFloat = 48
    var isSelected: Bool = false

    var body: some View {
        ZStack {
            Canvas { context, canvasSize in
                let center = CGPoint(x: canvasSize.width / 2, y: canvasSize.height / 2)
                let radius = min(canvasSize.width, canvasSize.height) / 2

                var topArc = Path()
                topArc.move(to: center)
                topArc.addArc(center: center, radius: radius, startAngle: .degrees(180), endAngle: .degrees(360), clockwise: false)
                topArc.closeSubpath()
                context.fill(topArc, with: .color(top))

                var blArc = Path()
                blArc.move(to: center)
                blArc.addArc(center: center, radius: radius, startAngle: .degrees(90), endAngle: .degrees(180), clockwise: false)
                blArc.closeSubpath()
                context.fill(blArc, with: .color(bottomLeft))

                var brArc = Path()
                brArc.move(to: center)
                brArc.addArc(center: center, radius: radius, startAngle: .degrees(0), endAngle: .degrees(90), clockwise: false)
                brArc.closeSubpath()
                context.fill(brArc, with: .color(bottomRight))

                var lines = Path()
                lines.move(to: CGPoint(x: 0, y: center.y))
                lines.addLine(to: CGPoint(x: canvasSize.width, y: center.y))
                lines.move(to: center)
                lines.addLine(to: CGPoint(x: center.x, y: canvasSize.height))
                context.stroke(lines, with: .color(.white), lineWidth: 2)
            }
            .frame(width: size, height: size)
            .clipShape(Circle())

            if isSelected {
                Circle()
                    .fill(Color.black.opacity(0.32))
                    .frame(width: size, height: size)
                Image(systemName: "checkmark")
                    .font(.system(size: size * 0.38, weight: .bold))
                    .foregroundColor(.white)
            }
        }
    }
}

struct TonalStripsView: View {
    let tokens: [String: UInt32]
    private let prefixes = ["a1", "a2", "a3", "n1", "n2"]

    var body: some View {
        VStack(spacing: 5) {
            ForEach(prefixes, id: \.self) { prefix in
                HStack(spacing: 6) {
                    Text(prefix)
                        .font(.caption.monospaced().weight(.semibold))
                        .frame(width: 24, alignment: .leading)
                    HStack(spacing: 0) {
                        ForEach(MonetColorEngine.hctTones, id: \.self) { hctTone in
                            let androidTone = 1000 - hctTone * 10
                            let argb = tokens["\(prefix)_\(androidTone)"] ?? 0xFF888888
                            Rectangle().fill(Color(argb: argb))
                        }
                    }
                    .frame(height: 24)
                    .cornerRadius(6)
                }
            }
        }
    }
}

struct PalettePreviewSheet: View {
    let preset: MonetPreset
    let isSelected: Bool
    let accentColor: Color
    var onApply: () -> Void
    var onEdit: () -> Void
    var onDelete: () -> Void

    @Environment(\.dismiss) private var dismiss

    var body: some View {
        let seed = MonetColorEngine.argbFromHex(preset.seedHex) ?? 0xFF6650A4
        let tokens = MonetColorEngine.generateTokens(seedArgb: seed, scheme: preset.scheme)
        let (c1, c2, c3) = MonetColorEngine.exampleTriple(seedArgb: seed, scheme: preset.scheme)

        NavigationView {
            ScrollView {
                VStack(alignment: .leading, spacing: 18) {
                    HStack(spacing: 14) {
                        PaletteCircleView(top: c1, bottomLeft: c2, bottomRight: c3, size: 62)
                        VStack(alignment: .leading, spacing: 4) {
                            Text(preset.name).font(.title3.weight(.bold))
                            Text("\(preset.seedHex) • \(preset.scheme.displayNameEs)")
                                .font(.caption)
                                .foregroundColor(.secondary)
                        }
                    }

                    TonalStripsView(tokens: tokens)

                    VStack(spacing: 10) {
                        Button(action: onApply) {
                            Text(isSelected ? "Paleta activa" : "Aplicar paleta")
                                .fontWeight(.semibold)
                                .frame(maxWidth: .infinity)
                                .padding(14)
                                .background(accentColor)
                                .foregroundColor(.white)
                                .cornerRadius(999)
                        }

                        if !preset.isBuiltIn {
                            HStack(spacing: 10) {
                                Button(role: .destructive, action: onDelete) {
                                    Text("Eliminar")
                                        .frame(maxWidth: .infinity)
                                        .padding(12)
                                        .background(Color.red.opacity(0.12))
                                        .cornerRadius(999)
                                }
                                Button(action: onEdit) {
                                    Text("Editar")
                                        .frame(maxWidth: .infinity)
                                        .padding(12)
                                        .background(accentColor.opacity(0.14))
                                        .foregroundColor(accentColor)
                                        .cornerRadius(999)
                                }
                            }
                        }
                    }
                }
                .padding(20)
            }
            .navigationTitle("Vista de paleta")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Cerrar") { dismiss() }
                }
            }
        }
        .navigationViewStyle(.stack)
    }
}

struct NewPaletteSheet: View {
    @ObservedObject var vm: AppViewModel
    let editingPreset: MonetPreset?
    let accentColor: Color

    @Environment(\.dismiss) private var dismiss
    @State private var name: String = ""
    @State private var pickedColor: Color = Color(argb: 0xFF6650A4)
    @State private var hexInput: String = "6650A4"
    @State private var selectedScheme: MonetColorSchemeType = .tonalSpot
    @State private var extractedSeeds: [UInt32] = []
    @State private var selectedImage: UIImage? = nil
    @State private var showImagePicker = false

    private var currentSeedArgb: UInt32 {
        MonetColorEngine.argbFromHex(hexInput) ?? pickedColor.toArgb
    }

    var body: some View {
        let tokens = MonetColorEngine.generateTokens(seedArgb: currentSeedArgb, scheme: selectedScheme)

        NavigationView {
            ScrollView {
                VStack(alignment: .leading, spacing: 18) {
                    // Image or Color Picker
                    HStack(spacing: 12) {
                        Button {
                            showImagePicker = true
                        } label: {
                            Label("Desde imagen", systemImage: "photo.fill")
                                .font(.subheadline.weight(.semibold))
                                .frame(maxWidth: .infinity)
                                .padding(12)
                                .background(accentColor.opacity(0.15))
                                .foregroundColor(accentColor)
                                .cornerRadius(14)
                        }

                        ColorPicker("Color", selection: $pickedColor, supportsOpacity: false)
                            .labelsHidden()
                            .padding(8)
                            .background(Color.secondary.opacity(0.12))
                            .cornerRadius(14)
                            .onChange(of: pickedColor) { newCol in
                                hexInput = MonetColorEngine.hex6(from: newCol.toArgb).uppercased()
                            }
                    }

                    if let img = selectedImage {
                        HStack(spacing: 14) {
                            Image(uiImage: img)
                                .resizable()
                                .scaledToFill()
                                .frame(width: 68, height: 68)
                                .clipShape(RoundedRectangle(cornerRadius: 12))

                            VStack(alignment: .leading, spacing: 6) {
                                Text("Colores extraídos").font(.caption.weight(.semibold))
                                HStack(spacing: 10) {
                                    ForEach(extractedSeeds, id: \.self) { argb in
                                        Circle()
                                            .fill(Color(argb: argb))
                                            .frame(width: 36, height: 36)
                                            .overlay(
                                                Circle().stroke(
                                                    currentSeedArgb == argb ? accentColor : Color.clear,
                                                    lineWidth: 3
                                                )
                                            )
                                            .onTapGesture {
                                                pickedColor = Color(argb: argb)
                                                hexInput = MonetColorEngine.hex6(from: argb).uppercased()
                                            }
                                    }
                                }
                            }
                        }
                    }

                    HStack {
                        Text("#").font(.headline.monospaced())
                        TextField("RRGGBB", text: $hexInput)
                            .textInputAutocapitalization(.characters)
                            .disableAutocorrection(true)
                            .font(.body.monospaced())
                            .onChange(of: hexInput) { newVal in
                                let clean = String(newVal.filter { $0.isHexDigit }.prefix(6))
                                if clean != newVal { hexInput = clean }
                                if clean.count == 6, let argb = MonetColorEngine.argbFromHex(clean) {
                                    pickedColor = Color(argb: argb)
                                }
                            }
                    }
                    .padding(12)
                    .background(Color.secondary.opacity(0.1))
                    .cornerRadius(12)

                    VStack(alignment: .leading, spacing: 8) {
                        Text("Paleta tonal Monet").font(.subheadline.weight(.semibold))
                        TonalStripsView(tokens: tokens)
                    }

                    VStack(alignment: .leading, spacing: 8) {
                        Text("Esquema de color").font(.subheadline.weight(.semibold))
                        ForEach(MonetColorSchemeType.allCases) { scheme in
                            let (c1, c2, c3) = MonetColorEngine.exampleTriple(seedArgb: currentSeedArgb, scheme: scheme)
                            HStack(spacing: 12) {
                                PaletteCircleView(
                                    top: c1,
                                    bottomLeft: c2,
                                    bottomRight: c3,
                                    size: 38,
                                    isSelected: selectedScheme == scheme
                                )
                                Text(scheme.displayNameEs)
                                    .font(.subheadline)
                                Spacer()
                            }
                            .contentShape(Rectangle())
                            .onTapGesture {
                                selectedScheme = scheme
                            }
                        }
                    }

                    TextField("Nombre de la paleta", text: $name)
                        .padding(12)
                        .background(Color.secondary.opacity(0.1))
                        .cornerRadius(12)

                    Button {
                        vm.addOrUpdatePalette(
                            id: editingPreset?.id,
                            name: name.trimmingCharacters(in: .whitespacesAndNewlines),
                            seedArgb: currentSeedArgb,
                            scheme: selectedScheme
                        )
                        dismiss()
                    } label: {
                        Text("Guardar paleta")
                            .fontWeight(.semibold)
                            .frame(maxWidth: .infinity)
                            .padding(14)
                            .background(name.trimmingCharacters(in: .whitespaces).isEmpty ? Color.gray : accentColor)
                            .foregroundColor(.white)
                            .cornerRadius(999)
                    }
                    .disabled(name.trimmingCharacters(in: .whitespaces).isEmpty)
                }
                .padding(20)
            }
            .navigationTitle(editingPreset == nil ? "Nueva paleta" : "Editar paleta")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Cancelar") { dismiss() }
                }
            }
            .sheet(isPresented: $showImagePicker) {
                ImagePickerView { img in
                    selectedImage = img
                    let seeds = ImageColorExtractor.extractSeedColors(from: img, count: 4)
                    extractedSeeds = seeds
                    if let first = seeds.first {
                        pickedColor = Color(argb: first)
                        hexInput = MonetColorEngine.hex6(from: first).uppercased()
                    }
                }
            }
            .onAppear {
                if let p = editingPreset {
                    name = p.name
                    selectedScheme = p.scheme
                    if let argb = MonetColorEngine.argbFromHex(p.seedHex) {
                        pickedColor = Color(argb: argb)
                        hexInput = MonetColorEngine.hex6(from: argb).uppercased()
                    }
                }
            }
        }
        .navigationViewStyle(.stack)
    }
}

// MARK: - Theme Editor View

struct ThemeEditorView: View {
    @ObservedObject var vm: AppViewModel
    let accentColor: Color
    @State private var showDocPicker = false

    private var filteredEntries: [Binding<ParsedIosThemeEntry>] {
        let q = vm.editorSearch.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        return $vm.editorEntries.filter { binding in
            let entry = binding.wrappedValue
            if vm.editorCategory != "all" && !entry.path.hasPrefix(vm.editorCategory + ".") {
                return false
            }
            if !q.isEmpty {
                return entry.path.lowercased().contains(q) || entry.value.lowercased().contains(q)
            }
            return true
        }
    }

    var body: some View {
        VStack(spacing: 12) {
            // Top import / load buttons
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 8) {
                    Button {
                        showDocPicker = true
                    } label: {
                        Label("Abrir .tgios-theme", systemImage: "folder")
                            .font(.caption.weight(.semibold))
                            .padding(.horizontal, 12)
                            .padding(.vertical, 8)
                            .background(accentColor)
                            .foregroundColor(.white)
                            .cornerRadius(999)
                    }

                    Button("Cargar Monet Claro") {
                        vm.loadGeneratedIntoEditor(isDark: false)
                    }
                    .font(.caption.weight(.semibold))
                    .padding(.horizontal, 12)
                    .padding(.vertical, 8)
                    .background(accentColor.opacity(0.15))
                    .foregroundColor(accentColor)
                    .cornerRadius(999)

                    Button("Cargar Monet Oscuro") {
                        vm.loadGeneratedIntoEditor(isDark: true)
                    }
                    .font(.caption.weight(.semibold))
                    .padding(.horizontal, 12)
                    .padding(.vertical, 8)
                    .background(accentColor.opacity(0.15))
                    .foregroundColor(accentColor)
                    .cornerRadius(999)
                }
                .padding(.horizontal, 16)
            }

            if vm.editorEntries.isEmpty {
                Spacer()
                VStack(spacing: 12) {
                    Image(systemName: "doc.text.magnifyingglass")
                        .font(.system(size: 46))
                        .foregroundColor(accentColor)
                    Text("Abre un archivo .tgios-theme o carga un tema Monet para editar sus más de 400 claves.")
                        .font(.subheadline)
                        .foregroundColor(.secondary)
                        .multilineTextAlignment(.center)
                        .padding(.horizontal, 32)
                }
                Spacer()
            } else {
                // Batch Monet tools
                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: 8) {
                        Button("Acentos Monet") {
                            vm.applyMonetToEditor(isDark: false, accentsOnly: true)
                        }
                        .buttonStyle(.bordered)

                        Button("Monet Oscuro Completo") {
                            vm.applyMonetToEditor(isDark: true, accentsOnly: false)
                        }
                        .buttonStyle(.bordered)

                        Button("AMOLED (#000)") {
                            vm.convertEditorToAmoled()
                        }
                        .buttonStyle(.bordered)
                    }
                    .font(.caption)
                    .padding(.horizontal, 16)
                }

                // Category chips
                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: 8) {
                        ForEach(["all", "root", "list", "chatList", "chat", "actionSheet", "contextMenu", "notification"], id: \.self) { cat in
                            Button(cat == "all" ? "Todas" : cat) {
                                vm.editorCategory = cat
                            }
                            .font(.caption.weight(.semibold))
                            .padding(.horizontal, 10)
                            .padding(.vertical, 6)
                            .background(vm.editorCategory == cat ? accentColor : Color.secondary.opacity(0.14))
                            .foregroundColor(vm.editorCategory == cat ? .white : .primary)
                            .cornerRadius(999)
                        }
                    }
                    .padding(.horizontal, 16)
                }

                TextField("Buscar clave o hex (ej. outgoing.bubble, chatList)...", text: $vm.editorSearch)
                    .padding(10)
                    .background(Color.secondary.opacity(0.1))
                    .cornerRadius(12)
                    .padding(.horizontal, 16)

                List {
                    ForEach(filteredEntries) { entryBinding in
                        let entry = entryBinding.wrappedValue
                        HStack(spacing: 10) {
                            if let argb = MonetColorEngine.argbFromHex(entry.value) {
                                RoundedRectangle(cornerRadius: 6)
                                    .fill(Color(argb: argb))
                                    .frame(width: 28, height: 28)
                                    .overlay(RoundedRectangle(cornerRadius: 6).stroke(Color.secondary.opacity(0.4), lineWidth: 1))
                            } else {
                                RoundedRectangle(cornerRadius: 6)
                                    .fill(Color.clear)
                                    .frame(width: 28, height: 28)
                                    .overlay(RoundedRectangle(cornerRadius: 6).stroke(Color.secondary.opacity(0.4), lineWidth: 1))
                            }

                            VStack(alignment: .leading, spacing: 2) {
                                Text(entry.path)
                                    .font(.caption.monospaced().weight(.medium))
                                    .lineLimit(2)
                                TextField("Valor", text: entryBinding.value)
                                    .font(.caption.monospaced())
                                    .textInputAutocapitalization(.never)
                                    .disableAutocorrection(true)
                                    .foregroundColor(.secondary)
                            }
                        }
                    }
                }
                .listStyle(.plain)

                Button {
                    vm.exportEditedTheme()
                } label: {
                    Label("Exportar .tgios-theme modificado", systemImage: "square.and.arrow.up")
                        .fontWeight(.semibold)
                        .frame(maxWidth: .infinity)
                        .padding(14)
                        .background(accentColor)
                        .foregroundColor(.white)
                        .cornerRadius(999)
                }
                .padding(.horizontal, 16)
                .padding(.bottom, 10)
            }
        }
        .sheet(isPresented: $showDocPicker) {
            ThemeDocumentPickerView { url in
                vm.importTheme(from: url)
            }
        }
    }
}

struct HelpSheetView: View {
    let accentColor: Color
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationView {
            ScrollView {
                VStack(alignment: .leading, spacing: 14) {
                    Text("Cómo aplicar los temas en Telegram para iOS")
                        .font(.title3.weight(.bold))

                    Text("1. Elige una paleta Android 12 Monet (o crea una desde tu fondo de pantalla o selector de color).")
                    Text("2. Pulsa **Compartir / Aplicar** en Claro u Oscuro/AMOLED.")
                    Text("3. En la hoja de compartir de iOS, elige **Telegram** y envíalo a tus **Mensajes guardados** (o guárdalo en la app **Archivos** y ábrelo en Telegram).")
                    Text("4. Toca el archivo `.tgios-theme` dentro del chat y pulsa **Aplicar** en la vista previa oficial de Telegram.")

                    Text("Nota sobre instalación de este .ipa:")
                        .font(.headline)
                        .padding(.top, 8)
                    Text("Este archivo .ipa está sin firma de Apple Developer. Instálalo en tu iPhone/iPad mediante AltStore, SideStore, Sideloadly, TrollStore o ESign.")
                        .foregroundColor(.secondary)
                }
                .padding(20)
            }
            .navigationTitle("Ayuda")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .confirmationAction) {
                    Button("Listo") { dismiss() }
                        .foregroundColor(accentColor)
                }
            }
        }
        .navigationViewStyle(.stack)
    }
}
