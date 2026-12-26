# Telegram Monet (Windows `.exe`, macOS `.app`, iOS `.ipa`) & Android

Versión multiplataforma para **Windows** (`.exe`), **macOS** (`.app`) e **iOS** (`.ipa`) de **Telegram Monet** para **generar y modificar temas de Telegram** (`.tdesktop-theme` y `.tgios-theme`) con los colores dinámicos **Monet de Android 12**, manteniendo intacta la app original de Android.

## Descarga (GitHub Releases)

Descarga la última versión compilada desde [Releases](https://github.com/SRJW/Telegram-Monet-desktop/releases):
- **iOS (`.ipa` sin firma):** `Telegram-Monet-iOS.ipa` (instalar con AltStore, SideStore, Sideloadly, TrollStore o ESign)
- **Windows (x64):** `Telegram-Monet-Desktop.exe` o `Telegram-Monet-Desktop-win64.zip`
- **macOS (Apple Silicon M1–M4):** `Telegram-Monet-Desktop-macOS-arm64.zip`
- **macOS (Intel):** `Telegram-Monet-Desktop-macOS-amd64.zip`

> **Nota en macOS:** Al ser una app sin firma de Apple Developer, si macOS bloquea la apertura la primera vez, ejecuta en Terminal:
> ```bash
> xattr -cr "/ruta/a/Telegram Monet Desktop.app"
> ```

## Compilar desde código fuente
```bash
cd desktop
./build_releases.sh
```

### Funciones incluidas para Telegram Desktop
- **Generación de temas `.tdesktop-theme` (Claro, Oscuro y AMOLED)** con las más de 546 claves oficiales de Telegram Desktop y fondo incluido (`background.png`).
- **Color de acento del sistema automático** (Windows DWM Registry / macOS `AppleAccentColor`) + **paletas personalizadas** guardadas localmente.
- **Extractor de paletas desde imagen** (`QuantizerCelebi` + `Score` de Material Color Utilities) y **selector de color HSV/HEX** con los **9 esquemas Material You** (`Tonal Spot`, `Fidelity`, `Vibrant`, `Neutral`, `Expressive`, `Fruit Salad`, `Rainbow`, `Content`, `Monochrome`).
- **Todos los ajustes clásicos de Telegram Monet**: modo AMOLED, gradiente/acento intenso, degradado en avatares, Monet para apodos, estilo alternativo de mensajes salientes, divisores y selector de fondo de chat (Auto Monet, sin fondo o imagen personalizada / mosaico).
- **Vista previa interactiva en tiempo real** de Telegram Desktop antes de exportar.
- **Editor / Modificador de temas existentes**: abre cualquier archivo `.tdesktop-theme` o `.tdesktop-palette`, busca y edita colores por categoría, aplica recoloración Monet por lotes (acentos, completo, AMOLED, apodos), cambia o quita el fondo y guarda o aplica directamente en Telegram Desktop.
- **Aplicación directa y Live Watch (`loadcolors`)** compatible con Telegram Desktop en Windows y macOS.

---

# Telegram Monet (Android 8 or above)

<p>
    <a href="https://github.com/c3r5b8/Telegram-Monet/stargazers"><img src="https://img.shields.io/github/stars/c3r5b8/Telegram-Monet?colorA=1e1e28&colorB=c9cbff&style=for-the-badge&logo=starship style=for-the-badge"></a>
    <a href="https://github.com/c3r5b8/Telegram-Monet/issues"><img src="https://img.shields.io/github/issues/c3r5b8/Telegram-Monet?colorA=1e1e28&colorB=f7be95&style=for-the-badge"></a>
    <a href="https://github.com/c3r5b8/Telegram-Monet/contributors"><img src="https://img.shields.io/github/contributors/c3r5b8/Telegram-Monet?colorA=1e1e28&colorB=b1e1a6&style=for-the-badge"></a>
</p>

<img src=screen.gif alt=drawing height=772 />


### Developers and testers:
- [8055](https://t.me/the8055u)
- [TIDI](https://t.me/TIDI286)
- [R4IN80W](https://t.me/TierOhneNation)
- [DPROSAN](https://t.me/dprosan)
- [G_Alex](https://t.me/Mi_G_alex)


[If you find bug, please create issues](https://github.com/c3r5b8/Telegram-Monet/issues/new)


### Translators
- [Arabic](https://t.me/MMETMA2)
- [Bengali India](https://t.me/pubglover0_01)
- [German](https://t.me/lelehier)
- [Spanish](https://t.me/yoshijulas)
- [Persian](https://t.me/ItsEeleeya_uwu)
- [Filipino](https://t.me/znarfm)
- French - Pierre
- [Hindi](https://t.me/ShivanshVerma)
- [Croatian](https://t.me/Haxyme)
- Indonesian [1](https://t.me/DarmaCahyadi) & [2](https://t.me/ravaeru)
- [Italian](https://t.me/thetruejake)
- [Hebrew](https://t.me/MeniViner)
- [Kabyle](https://t.me/mld9401)
- [Dutch](https://t.me/TheTruePrism)
- [Polish](https://t.me/Lambada10)
- [Europe Portuguese](https://github.com/ReduxFlakes)
- [Brazilian portuguese](https://t.me/Bygrilinho)
- [Romanian](https://t.me/igram96)
- [Tagalog](https://t.me/quantumpi6)
- [Turkish](https://t.me/Teaqaria)
- [Ukrainian](https://t.me/the_dise)
- [Uzbek](https://t.me/FerNikoMF)
- [Vietnamese](https://t.me/masarou)
- [Japanese](https://t.me/ot_inc)
