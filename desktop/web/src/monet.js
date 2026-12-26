import {
  Hct,
  QuantizerCelebi,
  Score,
  SchemeContent,
  SchemeExpressive,
  SchemeFidelity,
  SchemeFruitSalad,
  SchemeMonochrome,
  SchemeNeutral,
  SchemeRainbow,
  SchemeTonalSpot,
  SchemeVibrant,
  argbFromRgb,
  hexFromArgb,
} from '@material/material-color-utilities';

export const PALETTE_TONES = [0, 10, 20, 30, 40, 50, 60, 70, 80, 90, 95, 99, 100];

export const COLOR_SCHEMES = [
  'TONAL_SPOT',
  'FIDELITY',
  'VIBRANT',
  'NEUTRAL',
  'EXPRESSIVE',
  'FRUIT_SALAD',
  'RAINBOW',
  'CONTENT',
  'MONOCHROME',
];

const DEFAULT_CONTRAST = 0.0;

export function schemeFor(argb, schemeName = 'TONAL_SPOT', isDark = false) {
  const hct = Hct.fromInt(argb >>> 0);
  switch (schemeName) {
    case 'FIDELITY':
      return new SchemeFidelity(hct, isDark, DEFAULT_CONTRAST);
    case 'VIBRANT':
      return new SchemeVibrant(hct, isDark, DEFAULT_CONTRAST);
    case 'NEUTRAL':
      return new SchemeNeutral(hct, isDark, DEFAULT_CONTRAST);
    case 'EXPRESSIVE':
      return new SchemeExpressive(hct, isDark, DEFAULT_CONTRAST);
    case 'FRUIT_SALAD':
      return new SchemeFruitSalad(hct, isDark, DEFAULT_CONTRAST);
    case 'RAINBOW':
      return new SchemeRainbow(hct, isDark, DEFAULT_CONTRAST);
    case 'CONTENT':
      return new SchemeContent(hct, isDark, DEFAULT_CONTRAST);
    case 'MONOCHROME':
      return new SchemeMonochrome(hct, isDark, DEFAULT_CONTRAST);
    case 'TONAL_SPOT':
    default:
      return new SchemeTonalSpot(hct, isDark, DEFAULT_CONTRAST);
  }
}

export function argbToHex(argb) {
  return hexFromArgb(argb >>> 0).toLowerCase();
}

export function hexToArgb(hex) {
  const clean = String(hex || '').trim().replace(/^#/, '');
  if (clean.length === 6) {
    const v = parseInt(clean, 16);
    if (!Number.isNaN(v)) return (0xff000000 | v) | 0;
  } else if (clean.length === 8) {
    const v = parseInt(clean, 16);
    if (!Number.isNaN(v)) return v | 0;
  }
  return null;
}

export function generateMonetTokens(seedArgb, schemeName = 'TONAL_SPOT') {
  const scheme = schemeFor(seedArgb, schemeName, false);
  const palettes = {
    a1: scheme.primaryPalette,
    a2: scheme.secondaryPalette,
    a3: scheme.tertiaryPalette,
    n1: scheme.neutralPalette,
    n2: scheme.neutralVariantPalette,
  };
  const tokens = {};
  for (const [prefix, palette] of Object.entries(palettes)) {
    for (const hctTone of PALETTE_TONES) {
      const androidTone = 1000 - hctTone * 10;
      const argb = palette.tone(hctTone);
      tokens[`${prefix}_${androidTone}`] = argbToHex(argb);
    }
  }
  tokens.monetRedLight = '#b3261e';
  tokens.monetRedDark = '#f2b8b5';
  tokens.monetGreenCall = '#4caf50';
  tokens.monetRedCall = '#ef5350';
  return tokens;
}

export function getTonalStrips(seedArgb, schemeName = 'TONAL_SPOT') {
  const scheme = schemeFor(seedArgb, schemeName, false);
  const palettes = [
    ['a1', scheme.primaryPalette],
    ['a2', scheme.secondaryPalette],
    ['a3', scheme.tertiaryPalette],
    ['n1', scheme.neutralPalette],
    ['n2', scheme.neutralVariantPalette],
  ];
  return palettes.map(([label, palette]) => ({
    label,
    colors: PALETTE_TONES.map((tone) => ({
      tone,
      androidTone: 1000 - tone * 10,
      hex: argbToHex(palette.tone(tone)),
    })),
  }));
}

export function getSchemePreviewTriple(seedArgb, schemeName = 'TONAL_SPOT') {
  const scheme = schemeFor(seedArgb, schemeName, false);
  return [
    argbToHex(scheme.primaryPalette.tone(40)),
    argbToHex(scheme.secondaryPalette.tone(40)),
    argbToHex(scheme.tertiaryPalette.tone(40)),
  ];
}

export function extractColorsFromRgba(rgbaBytes, desired = 4) {
  const pixels = [];
  for (let i = 0; i + 3 < rgbaBytes.length; i += 4) {
    const a = rgbaBytes[i + 3];
    if (a < 128) continue;
    pixels.push(argbFromRgb(rgbaBytes[i], rgbaBytes[i + 1], rgbaBytes[i + 2]));
  }
  if (pixels.length === 0) return [0xff6650a4 | 0];
  const quantized = QuantizerCelebi.quantize(pixels, 128);
  return Score.score(quantized, { desired });
}
