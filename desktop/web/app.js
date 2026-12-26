(() => {
  const {
    COLOR_SCHEMES,
    generateMonetTokens,
    getTonalStrips,
    getSchemePreviewTriple,
    extractColorsFromRgba,
    argbToHex,
    hexToArgb,
  } = window.MonetEngine;

  const I18N = {
    es: {
      appTitle: 'TgMonet Desktop',
      tgFound: 'Telegram Desktop detectado',
      tgNotFound: 'Telegram Desktop: usa Guardar e impórtalo manualmente',
      tabGenerator: 'Generador',
      tabEditor: 'Modificar tema',
      lightTitle: 'Claro',
      lightDesc: 'Crea un tema claro para Telegram Desktop con tonos Monet.',
      darkTitle: 'Oscuro',
      darkDesc: 'Crea un tema oscuro para Telegram Desktop. Ideal para la noche.',
      btnApplyTg: 'Aplicar en Telegram',
      btnSaveAs: 'Guardar .tdesktop-theme',
      btnQuickSave: 'Guardar en Descargas',
      btnEditGenerated: 'Editar',
      paletteCardTitle: 'Paleta personalizada',
      paletteDefault: 'Sistema',
      paletteNew: 'Nueva',
      settingsTitle: 'Ajustes',
      setAmoled: 'Modo Amoled',
      setGradient: 'Habilitar gradiente y acento intenso',
      setAvatarGrad: 'Habilitar degradado para avatares',
      setNickColor: 'Habilitar Monet para apodos',
      setAlterOut: 'Estilo alternativo de mensajes salientes',
      setDivider: 'Habilitar divisores',
      wallpaperLabel: 'Fondo de chat',
      wallAuto: 'Auto Monet',
      wallNone: 'Sin fondo',
      wallCustom: 'Imagen',
      chooseImage: 'Elegir imagen',
      chooseColor: 'Elegir color',
      change: 'Cambiar',
      wallTiled: 'Mosaico (tiled)',
      aboutDesc: 'Generador y editor de temas Material You (Monet) para Telegram Desktop (.tdesktop-theme).',
      btnOpenFolder: 'Abrir carpeta Descargas/TgMonet',
      btnTgChannel: 'Canal de Telegram',
      previewTitle: 'Vista previa en Telegram Desktop',
      previewSub: 'Actualización en tiempo real',
      pvSearch: 'Buscar',
      pvChat1Msg: 'Tema Monet aplicado ✨',
      pvOnline: 'en línea',
      pvToday: 'Hoy',
      pvReplySample: '¿Probaste la nueva paleta?',
      pvInText: 'Mira los colores en',
      pvInText2: '¡Los apodos y avatares cambian en vivo!',
      pvOutText: '¡Funciona perfecto en Telegram Desktop!',
      pvWriteMsg: 'Escribe un mensaje...',
      liveWatchTitle: 'Live Watch (loadcolors)',
      liveLight: 'Actualizar Claro',
      liveDark: 'Actualizar Oscuro',
      editorNoFile: 'Editor de Temas .tdesktop-theme',
      editorSubtitle: 'Abre un tema existente o carga uno generado para modificar sus colores y fondo.',
      btnOpenTheme: 'Abrir .tdesktop-theme',
      btnLoadMonetLight: 'Cargar Monet Claro',
      btnLoadMonetDark: 'Cargar Monet Oscuro',
      batchTools: 'Herramientas Monet:',
      batchAccents: 'Aplicar acentos Monet',
      batchFull: 'Reemplazar con Monet completo',
      batchAmoled: 'Convertir a AMOLED (#000)',
      batchNicks: 'Apodos Monet',
      wallReplace: 'Cambiar fondo',
      wallRemove: 'Quitar fondo',
      wallPresent: 'Con imagen de fondo',
      wallMissing: 'Sin imagen de fondo',
      editorSearchPlaceholder: 'Buscar clave o color (ej. msgOutBg, #ffffff)...',
      btnSaveModified: 'Guardar modificado',
      editorPreviewTitle: 'Vista previa del tema editado',
      newPaletteTitle: 'Nueva paleta',
      editPaletteTitle: 'Editar paleta',
      extractedColors: 'Colores extraídos',
      tonalPalette: 'Paleta tonal',
      colorScheme: 'Esquema de color',
      paletteName: 'Nombre de la paleta',
      paletteNameHint: 'Ej. Mi Tema',
      savePalette: 'Guardar paleta',
      delete: 'Eliminar',
      edit: 'Editar',
      cancel: 'Cancelar',
      apply: 'Aplicar',
      helpTitle: 'Cómo usar en Telegram Desktop',
      helpBody: `
        <p><strong>1. Aplicar en 1 clic:</strong> Pulsa <em>Aplicar en Telegram</em> en la tarjeta Claro u Oscuro. Si Telegram Desktop está instalado, se abrirá la ventana de vista previa; haz clic en <strong>Mantener cambios</strong>.</p>
        <p><strong>2. Importar manualmente:</strong> Guarda el archivo <code>.tdesktop-theme</code>, envíalo a tus <em>Mensajes guardados</em> en Telegram Desktop (o arrástralo al chat) y haz clic sobre él para aplicarlo.</p>
        <p><strong>3. Modo Live Watch (sin reiniciar):</strong> En Telegram Desktop abre <em>Ajustes</em>, escribe <code>loadcolors</code> en el teclado y selecciona el archivo <code>TelegramMonet.tdesktop-palette</code> mostrado en la barra inferior. Luego solo pulsa <em>Actualizar</em> para cambiar colores en vivo.</p>
        <p><strong>4. Modificar temas existentes:</strong> Ve a la pestaña <em>Modificar tema</em> para abrir cualquier archivo <code>.tdesktop-theme</code>, editar colores individuales, aplicar acentos Monet o cambiar su fondo.</p>
      `,
      schemes: {
        TONAL_SPOT: 'Tonal Spot',
        FIDELITY: 'Fidelidad',
        VIBRANT: 'Vibrante',
        NEUTRAL: 'Neutral',
        EXPRESSIVE: 'Expresivo',
        FRUIT_SALAD: 'Ensalada de frutas',
        RAINBOW: 'Arcoíris',
        CONTENT: 'Contenido',
        MONOCHROME: 'Monocromo',
      },
      cats: {
        all: 'Todos',
        window: 'Ventana',
        sidebar: 'Barra lateral',
        dialogs: 'Lista de chats',
        chat: 'Chat y burbujas',
        buttons: 'Botones y menús',
        peers: 'Contactos y perfil',
        boxes: 'Ventanas y ajustes',
        calls_media: 'Llamadas y visor',
        title_tray: 'Título y bandeja',
      },
      toastSaved: 'Guardado:',
      toastApplied: 'Tema enviado a Telegram Desktop',
      toastAppliedWarn: 'Guardado. Ábrelo en Telegram Desktop:',
      toastLiveUpdated: 'Archivo Live Watch actualizado:',
      toastLoaded: 'Tema cargado:',
      keysCount: 'claves de color',
    },
    en: {
      appTitle: 'TgMonet Desktop',
      tgFound: 'Telegram Desktop detected',
      tgNotFound: 'Telegram Desktop: save file and import manually',
      tabGenerator: 'Generator',
      tabEditor: 'Modify Theme',
      lightTitle: 'Light',
      lightDesc: 'Create a light theme for Telegram Desktop using Monet tones.',
      darkTitle: 'Dark',
      darkDesc: 'Create a dark theme for Telegram Desktop. Great for nighttime.',
      btnApplyTg: 'Apply in Telegram',
      btnSaveAs: 'Save .tdesktop-theme',
      btnQuickSave: 'Save to Downloads',
      btnEditGenerated: 'Edit',
      paletteCardTitle: 'Custom palette',
      paletteDefault: 'Default',
      paletteNew: 'New',
      settingsTitle: 'Settings',
      setAmoled: 'Amoled mode',
      setGradient: 'Enable gradient & vivid accent',
      setAvatarGrad: 'Enable gradient for avatars',
      setNickColor: 'Enable Monet for nicknames',
      setAlterOut: 'Use alternative outgoing message style',
      setDivider: 'Enable dividers',
      wallpaperLabel: 'Chat wallpaper',
      wallAuto: 'Auto Monet',
      wallNone: 'None',
      wallCustom: 'Image',
      chooseImage: 'Choose image',
      chooseColor: 'Choose color',
      change: 'Change',
      wallTiled: 'Tiled',
      aboutDesc: 'Material You (Monet) theme generator and editor for Telegram Desktop (.tdesktop-theme).',
      btnOpenFolder: 'Open Downloads/TgMonet folder',
      btnTgChannel: 'Our Telegram channel',
      previewTitle: 'Telegram Desktop Live Preview',
      previewSub: 'Real-time updates',
      pvSearch: 'Search',
      pvChat1Msg: 'Monet theme applied ✨',
      pvOnline: 'online',
      pvToday: 'Today',
      pvReplySample: 'Tried the new palette?',
      pvInText: 'Check out the colors at',
      pvInText2: 'Nicknames and avatars update live!',
      pvOutText: 'Works great on Telegram Desktop!',
      pvWriteMsg: 'Write a message...',
      liveWatchTitle: 'Live Watch (loadcolors)',
      liveLight: 'Update Light',
      liveDark: 'Update Dark',
      editorNoFile: 'Theme Editor .tdesktop-theme',
      editorSubtitle: 'Open an existing theme or load a generated one to modify colors and wallpaper.',
      btnOpenTheme: 'Open .tdesktop-theme',
      btnLoadMonetLight: 'Load Monet Light',
      btnLoadMonetDark: 'Load Monet Dark',
      batchTools: 'Monet tools:',
      batchAccents: 'Apply Monet accents',
      batchFull: 'Replace with full Monet',
      batchAmoled: 'Convert to AMOLED (#000)',
      batchNicks: 'Monet nicknames',
      wallReplace: 'Change wallpaper',
      wallRemove: 'Remove wallpaper',
      wallPresent: 'Wallpaper included',
      wallMissing: 'No wallpaper',
      editorSearchPlaceholder: 'Search key or color (e.g. msgOutBg, #ffffff)...',
      btnSaveModified: 'Save modified',
      editorPreviewTitle: 'Edited Theme Preview',
      newPaletteTitle: 'New palette',
      editPaletteTitle: 'Edit palette',
      extractedColors: 'Extracted colors',
      tonalPalette: 'Tonal palette',
      colorScheme: 'Color scheme',
      paletteName: 'Palette name',
      paletteNameHint: 'e.g. My Theme',
      savePalette: 'Save palette',
      delete: 'Delete',
      edit: 'Edit',
      cancel: 'Cancel',
      apply: 'Apply',
      helpTitle: 'How to use in Telegram Desktop',
      helpBody: `
        <p><strong>1. One-click Apply:</strong> Click <em>Apply in Telegram</em> on the Light or Dark card. If Telegram Desktop is installed, it opens the preview dialog—click <strong>Keep changes</strong>.</p>
        <p><strong>2. Manual Import:</strong> Save the <code>.tdesktop-theme</code> file, drop it into <em>Saved Messages</em> in Telegram Desktop, and click it to apply.</p>
        <p><strong>3. Live Watch Mode:</strong> In Telegram Desktop open <em>Settings</em>, type <code>loadcolors</code> on your keyboard, and pick <code>TelegramMonet.tdesktop-palette</code> shown below. Clicking <em>Update</em> refreshes Telegram live!</p>
        <p><strong>4. Modify Existing Themes:</strong> Switch to the <em>Modify Theme</em> tab to open any <code>.tdesktop-theme</code> file, edit individual keys, recolor with Monet, or swap the wallpaper.</p>
      `,
      schemes: {
        TONAL_SPOT: 'Tonal spot',
        FIDELITY: 'Fidelity',
        VIBRANT: 'Vibrant',
        NEUTRAL: 'Neutral',
        EXPRESSIVE: 'Expressive',
        FRUIT_SALAD: 'Fruit salad',
        RAINBOW: 'Rainbow',
        CONTENT: 'Content',
        MONOCHROME: 'Monochrome',
      },
      cats: {
        all: 'All',
        window: 'Window',
        sidebar: 'Sidebar',
        dialogs: 'Chat List',
        chat: 'Chat & Bubbles',
        buttons: 'Buttons & Menus',
        peers: 'Peers & Profile',
        boxes: 'Dialogs & Settings',
        calls_media: 'Calls & Media',
        title_tray: 'Titlebar & Tray',
      },
      toastSaved: 'Saved:',
      toastApplied: 'Theme opened in Telegram Desktop',
      toastAppliedWarn: 'Saved. Open manually in Telegram:',
      toastLiveUpdated: 'Live Watch file updated:',
      toastLoaded: 'Loaded theme:',
      keysCount: 'color keys',
    },
  };

  const state = {
    systemAccentHex: '#6650a4',
    telegramPath: '',
    downloadsDir: '',
    liveWatchPath: '',
    palettes: [],
    settings: {
      isAmoled: false,
      isGradient: false,
      isAvatarGradient: false,
      isNicknameColorful: true,
      isAlterOutColor: true,
      isUseDivider: false,
      selectedPaletteId: -1,
      language: 'es',
      uiDarkMode: false,
      wallpaperMode: 'auto',
    },
    previewIsDark: true,
    genWallpaper: { base64: '', ext: 'png', tiled: false, name: '' },
    activeTab: 'generator',
    editorTheme: null,
    editorCategory: 'all',
    editorSearch: '',
    previewModalTarget: null,
    paletteEditor: {
      editingId: null,
      seedArgb: null,
      extractedArgs: [],
      scheme: 'TONAL_SPOT',
      hue: 265,
      sat: 0.51,
      val: 0.64,
    },
  };

  const $ = (id) => document.getElementById(id);

  function t(key) {
    const lang = state.settings.language === 'en' ? 'en' : 'es';
    return I18N[lang][key] ?? key;
  }

  function tScheme(name) {
    const lang = state.settings.language === 'en' ? 'en' : 'es';
    return I18N[lang].schemes[name] || name;
  }

  function tCat(name) {
    const lang = state.settings.language === 'en' ? 'en' : 'es';
    return I18N[lang].cats[name] || name;
  }

  let toastTimer = null;
  function showToast(msg) {
    const el = $('toast');
    el.textContent = msg;
    el.classList.remove('hidden');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.classList.add('hidden'), 3400);
  }

  async function api(url, method = 'GET', body = null) {
    const opts = { method, headers: {} };
    if (body !== null) {
      opts.headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(body);
    }
    const res = await fetch(url, opts);
    if (!res.ok) {
      let errMsg = `HTTP ${res.status}`;
      try {
        const j = await res.json();
        if (j && j.error) errMsg = j.error;
      } catch (_) {}
      showToast(errMsg);
      return { error: errMsg };
    }
    return res.json();
  }

  function getActivePaletteMeta() {
    const found = state.palettes.find((p) => p.id === state.settings.selectedPaletteId);
    if (found) {
      const argb = found.argbColor || hexToArgb(found.hexColor) || (0xff6650a4 | 0);
      return {
        isSystem: false,
        id: found.id,
        name: found.name,
        argb,
        scheme: found.scheme || 'TONAL_SPOT',
      };
    }
    const sysArgb = hexToArgb(state.systemAccentHex) || (0xff6650a4 | 0);
    return {
      isSystem: true,
      id: -1,
      name: t('paletteDefault'),
      argb: sysArgb,
      scheme: 'TONAL_SPOT',
    };
  }

  function getActiveTokens() {
    const meta = getActivePaletteMeta();
    return generateMonetTokens(meta.argb, meta.scheme);
  }

  function getThemeGenOptions(isDark) {
    return {
      isDark,
      isAmoled: state.settings.isAmoled,
      isGradient: state.settings.isGradient,
      isAvatarGradient: state.settings.isAvatarGradient,
      isNicknameColorful: state.settings.isNicknameColorful,
      isAlterOutColor: state.settings.isAlterOutColor,
      isUseDivider: state.settings.isUseDivider,
      wallpaperMode: state.settings.wallpaperMode || 'auto',
      wallpaperBase64: state.genWallpaper.base64,
      wallpaperTiled: state.genWallpaper.tiled,
      wallpaperExt: state.genWallpaper.ext,
    };
  }

  function applyAppMonetTheme() {
    const tokens = getActiveTokens();
    const root = document.documentElement.style;
    const dark = state.settings.uiDarkMode;

    if (dark) {
      root.setProperty('--md-bg', tokens.n1_900);
      root.setProperty('--md-surface', tokens.n2_800);
      root.setProperty('--md-surface-card', '#211f26');
      root.setProperty('--md-surface-variant', tokens.n2_700);
      root.setProperty('--md-on-surface', tokens.n1_50);
      root.setProperty('--md-on-surface-variant', tokens.n2_200);
      root.setProperty('--md-primary', tokens.a1_200);
      root.setProperty('--md-on-primary', tokens.n1_900);
      root.setProperty('--md-primary-container', tokens.a1_700);
      root.setProperty('--md-on-primary-container', tokens.a1_100);
      root.setProperty('--md-secondary-container', tokens.a2_700);
      root.setProperty('--md-on-secondary-container', tokens.a2_100);
      root.setProperty('--md-outline', tokens.n2_600);
      root.setProperty('--md-danger', tokens.monetRedDark);
      root.setProperty('--md-shadow', '0 6px 24px rgba(0, 0, 0, 0.35)');
    } else {
      root.setProperty('--md-bg', tokens.n1_50);
      root.setProperty('--md-surface', tokens.n1_10);
      root.setProperty('--md-surface-card', '#ffffff');
      root.setProperty('--md-surface-variant', tokens.n2_100);
      root.setProperty('--md-on-surface', tokens.n1_900);
      root.setProperty('--md-on-surface-variant', tokens.n2_700);
      root.setProperty('--md-primary', tokens.a1_600);
      root.setProperty('--md-on-primary', tokens.n1_0);
      root.setProperty('--md-primary-container', tokens.a1_100);
      root.setProperty('--md-on-primary-container', tokens.a1_900);
      root.setProperty('--md-secondary-container', tokens.a2_100);
      root.setProperty('--md-on-secondary-container', tokens.a2_900);
      root.setProperty('--md-outline', tokens.n2_300);
      root.setProperty('--md-danger', tokens.monetRedLight);
      root.setProperty('--md-shadow', '0 4px 18px rgba(0, 0, 0, 0.06)');
    }
  }

  function createPaletteCircleSvg(c1, c2, c3, size = 48, selected = false) {
    const cls = selected ? 'palette-circle selected' : 'palette-circle';
    return `
      <div class="${cls}" style="width:${size}px;height:${size}px;">
        <svg viewBox="0 0 100 100" width="${size}" height="${size}">
          <path d="M0,50 A50,50 0 0,1 100,50 Z" fill="${c1}"/>
          <path d="M50,50 L50,100 A50,50 0 0,1 0,50 Z" fill="${c2}"/>
          <path d="M50,50 L100,50 A50,50 0 0,1 50,100 Z" fill="${c3}"/>
          <line x1="0" y1="50" x2="100" y2="50" stroke="#ffffff" stroke-width="4"/>
          <line x1="50" y1="50" x2="50" y2="100" stroke="#ffffff" stroke-width="4"/>
        </svg>
        ${selected ? '<div style="position:absolute;inset:0;background:rgba(0,0,0,0.32);display:grid;place-items:center;color:#fff;font-weight:700;font-size:18px;">✓</div>' : ''}
      </div>
    `;
  }

  function renderPaletteRow() {
    const row = $('paletteRow');
    const sysArgb = hexToArgb(state.systemAccentHex) || (0xff6650a4 | 0);
    const [s1, s2, s3] = getSchemePreviewTriple(sysArgb, 'TONAL_SPOT');

    let html = `
      <div class="palette-item" data-palette-id="-1">
        ${createPaletteCircleSvg(s1, s2, s3, 48, state.settings.selectedPaletteId === -1)}
        <span class="palette-label">${t('paletteDefault')}</span>
      </div>
    `;

    for (const p of state.palettes) {
      const argb = p.argbColor || hexToArgb(p.hexColor) || (0xff6650a4 | 0);
      const [c1, c2, c3] = getSchemePreviewTriple(argb, p.scheme || 'TONAL_SPOT');
      html += `
        <div class="palette-item" data-palette-id="${p.id}">
          ${createPaletteCircleSvg(c1, c2, c3, 48, state.settings.selectedPaletteId === p.id)}
          <span class="palette-label">${escapeHtml(p.name)}</span>
        </div>
      `;
    }

    html += `
      <div class="palette-item" id="btnAddPaletteInline">
        <div class="palette-add-btn">+</div>
        <span class="palette-label">${t('paletteNew')}</span>
      </div>
    `;

    row.innerHTML = html;

    row.querySelectorAll('[data-palette-id]').forEach((el) => {
      el.addEventListener('click', () => {
        const id = parseInt(el.dataset.paletteId, 10);
        openPalettePreviewModal(id);
      });
    });

    $('btnAddPaletteInline').addEventListener('click', () => openNewPaletteModal(null));
  }

  function renderTonalStripsInto(container, argb, scheme) {
    const strips = getTonalStrips(argb, scheme);
    container.innerHTML = strips
      .map(
        (s) => `
        <div class="tonal-strip-row">
          <span class="tonal-label">${s.label}</span>
          <div class="tonal-cells">
            ${s.colors.map((c) => `<div class="tonal-cell" style="background:${c.hex}" title="${s.label}_${c.androidTone}: ${c.hex}"></div>`).join('')}
          </div>
        </div>
      `
      )
      .join('');
  }

  function openPalettePreviewModal(paletteId) {
    const isSystem = paletteId === -1;
    const entity = isSystem ? null : state.palettes.find((p) => p.id === paletteId);
    if (!isSystem && !entity) return;

    const argb = isSystem ? (hexToArgb(state.systemAccentHex) || (0xff6650a4 | 0)) : (entity.argbColor || hexToArgb(entity.hexColor));
    const scheme = isSystem ? 'TONAL_SPOT' : (entity.scheme || 'TONAL_SPOT');
    const name = isSystem ? t('paletteDefault') : entity.name;

    state.previewModalTarget = { isSystem, id: paletteId, entity };
    const [c1, c2, c3] = getSchemePreviewTriple(argb, scheme);
    $('previewModalCircle').innerHTML = createPaletteCircleSvg(c1, c2, c3, 58, false);
    $('previewModalName').textContent = name;
    $('previewModalScheme').textContent = isSystem ? '' : tScheme(scheme);
    renderTonalStripsInto($('previewModalStrips'), argb, scheme);

    $('btnPreviewDelete').classList.toggle('hidden', isSystem);
    $('btnPreviewEdit').classList.toggle('hidden', isSystem);
    $('modalPreviewPalette').classList.remove('hidden');
  }

  async function saveSettings() {
    applyAppMonetTheme();
    await api('/api/settings', 'POST', state.settings);
    await updateLivePreview();
  }

  function applyTranslations() {
    document.querySelectorAll('[data-i18n]').forEach((el) => {
      el.textContent = t(el.dataset.i18n);
    });
    document.querySelectorAll('[data-i18n-placeholder]').forEach((el) => {
      el.placeholder = t(el.dataset.i18nPlaceholder);
    });
    $('btnLang').textContent = state.settings.language.toUpperCase();
    $('tgStatusText').textContent = state.telegramPath
      ? `${t('tgFound')}`
      : t('tgNotFound');
    $('helpContent').innerHTML = t('helpBody');
    renderPaletteRow();
    renderEditorCategories();
  }

  function syncSettingsUI() {
    $('chkAmoled').checked = state.settings.isAmoled;
    $('chkGradient').checked = state.settings.isGradient;
    $('chkAvatarGradient').checked = state.settings.isAvatarGradient;
    $('chkNickColor').checked = state.settings.isNicknameColorful;
    $('chkAlterOut').checked = state.settings.isAlterOutColor;
    $('chkDivider').checked = state.settings.isUseDivider;

    document.querySelectorAll('#wallpaperModeGroup .seg-btn').forEach((btn) => {
      btn.classList.toggle('active', btn.dataset.wmode === state.settings.wallpaperMode);
    });
    $('customWallControls').classList.toggle('hidden', state.settings.wallpaperMode !== 'custom');
    $('btnPrevLight').classList.toggle('active', !state.previewIsDark);
    $('btnPrevDark').classList.toggle('active', state.previewIsDark);
  }

  function applyMockupColors(rootEl, colors, wallpaperBase64, wallpaperMode, isDark, isAmoled, isGradient, tokens) {
    const c = (k, fb = '#333333') => colors[k] || fb;
    const q = (sel) => rootEl.querySelector(sel);

    q('#pvTitleBar').style.background = c('titleBg');
    q('#pvTitleBar').style.color = c('titleFgActive');
    q('#pvTitleBar').style.borderBottom = `1px solid ${c('titleShadow')}`;

    q('#pvSideBar').style.background = c('sideBarBg');
    q('#pvSbActive').style.background = c('sideBarBgActive');
    q('#pvSbActive').style.color = c('sideBarIconFgActive');
    q('#pvSbBadge').style.background = c('sideBarBadgeBg');
    q('#pvSbBadge').style.color = c('sideBarBadgeFg');

    q('#pvDialogs').style.background = c('dialogsBg');
    q('#pvDialogs').style.borderRight = `1px solid ${c('menuSeparatorFg')}`;
    q('#pvSearch').style.background = c('filterInputInactiveBg');
    q('#pvSearch').style.color = c('placeholderFg');

    q('#pvDialogActive').style.background = c('dialogsBgActive');
    q('#pvDialogActive').style.color = c('dialogsNameFgActive');
    q('#pvUnreadActive').style.background = c('dialogsUnreadBgActive');
    q('#pvUnreadActive').style.color = c('dialogsUnreadFgActive');

    q('#pvDialog2Name').style.color = c('dialogsNameFg');
    q('#pvDialog2Time').style.color = c('dialogsDateFg');
    q('#pvDialog2Msg').style.color = c('dialogsTextFg');
    q('#pvDialog2Svc').style.color = c('dialogsTextFgService');
    q('#pvUnread2').style.background = c('dialogsUnreadBg');
    q('#pvUnread2').style.color = c('dialogsUnreadFg');

    q('#pvDialog3Name').style.color = c('dialogsNameFg');
    q('#pvDialog3Time').style.color = c('dialogsDateFg');
    q('#pvDialog3Msg').style.color = c('dialogsTextFg');

    // Avatars
    const av1bg = `linear-gradient(135deg, ${c('historyPeer1UserpicBg')}, ${c('historyPeer1UserpicBg2')})`;
    const av2bg = `linear-gradient(135deg, ${c('historyPeer4UserpicBg')}, ${c('historyPeer4UserpicBg2')})`;
    const av3bg = `linear-gradient(135deg, ${c('historyPeer5UserpicBg')}, ${c('historyPeer5UserpicBg2')})`;
    q('#pvAv1').style.background = av1bg;
    q('#pvAv2').style.background = av2bg;
    q('#pvAv3').style.background = av3bg;

    q('#pvTopBar').style.background = c('topBarBg');
    q('#pvTopBar').style.borderBottom = `1px solid ${c('menuSeparatorFg')}`;
    q('#pvChatTitle').style.color = c('windowBoldFg');
    q('#pvChatStatus').style.color = c('windowActiveTextFg');
    q('#pvHeaderIcons').style.color = c('menuIconFg');

    const wallEl = q('#pvWallpaper');
    if (wallpaperBase64) {
      wallEl.style.backgroundImage = `url(${wallpaperBase64.startsWith('data:') ? wallpaperBase64 : 'data:image/png;base64,' + wallpaperBase64})`;
      wallEl.style.backgroundColor = c('windowBg');
    } else if (wallpaperMode === 'none') {
      wallEl.style.backgroundImage = 'none';
      wallEl.style.backgroundColor = c('windowBg');
    } else if (tokens) {
      if (isDark) {
        if (isAmoled) {
          wallEl.style.backgroundImage = 'none';
          wallEl.style.backgroundColor = tokens.n1_1000;
        } else if (isGradient) {
          wallEl.style.backgroundImage = `linear-gradient(135deg, ${tokens.n1_900}, ${tokens.n2_800})`;
        } else {
          wallEl.style.backgroundImage = 'none';
          wallEl.style.backgroundColor = tokens.n1_900;
        }
      } else {
        if (isGradient) {
          wallEl.style.backgroundImage = `linear-gradient(135deg, ${tokens.n1_50}, ${tokens.a2_100})`;
        } else {
          wallEl.style.backgroundImage = 'none';
          wallEl.style.backgroundColor = tokens.a2_50;
        }
      }
    } else {
      wallEl.style.backgroundImage = 'none';
      wallEl.style.backgroundColor = c('windowBg');
    }

    q('#pvServicePill').style.background = c('msgServiceBg');
    q('#pvServicePill').style.color = c('msgServiceFg');

    q('#pvMsgIn').style.background = c('msgInBg');
    q('#pvMsgIn2').style.background = c('msgInBg');
    q('#pvPeer1').style.color = c('historyPeer1NameFg');
    q('#pvPeer2').style.color = c('historyPeer4NameFg');
    q('#pvReplyInBar').style.background = c('msgInReplyBarColor');
    q('#pvReplyInAuthor').style.color = c('msgInServiceFg');
    q('#pvReplyIn').style.color = c('historyTextInFg');
    q('#pvMsgInText').style.color = c('historyTextInFg');
    q('#pvMsgInText2').style.color = c('historyTextInFg');
    q('#pvLinkIn').style.color = c('historyLinkInFg');
    q('#pvMsgInDate').style.color = c('msgInDateFg');
    q('#pvMsgInDate2').style.color = c('msgInDateFg');

    q('#pvMsgOut').style.background = c('msgOutBg');
    q('#pvMsgOutText').style.color = c('historyTextOutFg');
    q('#pvLinkOut').style.color = c('historyLinkOutFg');
    q('#pvMsgOutDate').style.color = c('msgOutDateFg');
    q('#pvOutChecks').style.color = c('historyOutIconFg');

    q('#pvCompose').style.background = c('historyComposeAreaBg');
    q('#pvCompose').style.borderTop = `1px solid ${c('menuSeparatorFg')}`;
    q('#pvAttachIcon').style.color = c('historyComposeIconFg');
    q('#pvComposePlaceholder').style.color = c('placeholderFg');
    q('#pvSendIcon').style.color = c('historySendIconFg');
  }

  async function updateLivePreview() {
    const tokens = getActiveTokens();
    const options = getThemeGenOptions(state.previewIsDark);
    const res = await api('/api/theme/preview-colors', 'POST', { tokens, options });
    if (res && res.colors) {
      const customWall = state.settings.wallpaperMode === 'custom' ? state.genWallpaper.base64 : '';
      applyMockupColors(
        $('tgMockup'),
        res.colors,
        customWall,
        state.settings.wallpaperMode,
        state.previewIsDark,
        state.settings.isAmoled,
        state.settings.isGradient,
        tokens
      );
    }
  }

  function triggerBrowserDownload(fileName, base64Data) {
    const bin = atob(base64Data);
    const arr = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i++) arr[i] = bin.charCodeAt(i);
    const blob = new Blob([arr], { type: 'application/octet-stream' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = fileName;
    a.click();
    setTimeout(() => URL.revokeObjectURL(url), 1500);
  }

  async function generateAndAct(isDark, action) {
    const tokens = getActiveTokens();
    const options = getThemeGenOptions(isDark);
    const res = await api('/api/theme/generate', 'POST', { action, tokens, options });
    if (!res || res.canceled) return;
    if (res.error) {
      showToast(res.error);
      return;
    }
    if (action === 'load_into_editor' && res.theme) {
      loadThemeIntoEditor(res.theme);
      switchTab('editor');
      return;
    }
    if (res.dataBase64) {
      triggerBrowserDownload(res.fileName, res.dataBase64);
      showToast(`${t('toastSaved')} ${res.fileName}`);
      return;
    }
    if (action === 'apply') {
      if (res.telegramLaunched) {
        showToast(t('toastApplied'));
      } else {
        showToast(`${t('toastAppliedWarn')} ${res.savedPath}`);
      }
    } else if (action === 'live_watch') {
      showToast(`${t('toastLiveUpdated')} ${res.fileName}`);
    } else if (res.savedPath) {
      showToast(`${t('toastSaved')} ${res.fileName}`);
    }
  }

  // ---- HSV Color Picker & New Palette Modal ----
  function hsvToRgb(h, s, v) {
    const c = v * s;
    const x = c * (1 - Math.abs(((h / 60) % 2) - 1));
    const m = v - c;
    let r = 0, g = 0, b = 0;
    if (h < 60) { r = c; g = x; }
    else if (h < 120) { r = x; g = c; }
    else if (h < 180) { g = c; b = x; }
    else if (h < 240) { g = x; b = c; }
    else if (h < 300) { r = x; b = c; }
    else { r = c; b = x; }
    return [
      Math.round((r + m) * 255),
      Math.round((g + m) * 255),
      Math.round((b + m) * 255),
    ];
  }

  function rgbToHsv(r, g, b) {
    r /= 255; g /= 255; b /= 255;
    const max = Math.max(r, g, b), min = Math.min(r, g, b);
    const d = max - min;
    let h = 0;
    if (d !== 0) {
      if (max === r) h = 60 * (((g - b) / d) % 6);
      else if (max === g) h = 60 * ((b - r) / d + 2);
      else h = 60 * ((r - g) / d + 4);
    }
    if (h < 0) h += 360;
    const s = max === 0 ? 0 : d / max;
    return [h, s, max];
  }

  function drawSvCanvas() {
    const canvas = $('svCanvas');
    const ctx = canvas.getContext('2d');
    const { hue, sat, val } = state.paletteEditor;
    const w = canvas.width, h = canvas.height;

    const [hr, hg, hb] = hsvToRgb(hue, 1, 1);
    ctx.fillStyle = `rgb(${hr},${hg},${hb})`;
    ctx.fillRect(0, 0, w, h);

    const whiteGrad = ctx.createLinearGradient(0, 0, w, 0);
    whiteGrad.addColorStop(0, 'rgba(255,255,255,1)');
    whiteGrad.addColorStop(1, 'rgba(255,255,255,0)');
    ctx.fillStyle = whiteGrad;
    ctx.fillRect(0, 0, w, h);

    const blackGrad = ctx.createLinearGradient(0, 0, 0, h);
    blackGrad.addColorStop(0, 'rgba(0,0,0,0)');
    blackGrad.addColorStop(1, 'rgba(0,0,0,1)');
    ctx.fillStyle = blackGrad;
    ctx.fillRect(0, 0, w, h);

    const cx = sat * w;
    const cy = (1 - val) * h;
    ctx.beginPath();
    ctx.arc(cx, cy, 7, 0, Math.PI * 2);
    ctx.strokeStyle = '#ffffff';
    ctx.lineWidth = 2.5;
    ctx.stroke();
  }

  function updatePaletteEditorPreview() {
    const { seedArgb, scheme } = state.paletteEditor;
    const hasSeed = seedArgb !== null;
    $('newPaletteDetails').classList.toggle('hidden', !hasSeed);
    $('btnSavePalette').disabled = !hasSeed || $('paletteNameInput').value.trim().length === 0;
    if (!hasSeed) return;

    renderTonalStripsInto($('newPaletteStrips'), seedArgb, scheme);

    const grid = $('schemeSelectorGrid');
    grid.innerHTML = COLOR_SCHEMES.map((sc) => {
      const [c1, c2, c3] = getSchemePreviewTriple(seedArgb, sc);
      return `
        <div class="scheme-item ${sc === scheme ? 'selected' : ''}" data-scheme="${sc}">
          ${createPaletteCircleSvg(c1, c2, c3, 32, sc === scheme)}
          <span>${tScheme(sc)}</span>
        </div>
      `;
    }).join('');

    grid.querySelectorAll('.scheme-item').forEach((el) => {
      el.addEventListener('click', () => {
        state.paletteEditor.scheme = el.dataset.scheme;
        updatePaletteEditorPreview();
      });
    });
  }

  function openNewPaletteModal(editEntity) {
    state.paletteEditor = {
      editingId: editEntity ? editEntity.id : null,
      seedArgb: editEntity ? (editEntity.argbColor || hexToArgb(editEntity.hexColor)) : null,
      extractedArgs: [],
      scheme: editEntity ? (editEntity.scheme || 'TONAL_SPOT') : 'TONAL_SPOT',
      hue: 265,
      sat: 0.51,
      val: 0.64,
    };

    $('newPaletteModalTitle').textContent = editEntity ? t('editPaletteTitle') : t('newPaletteTitle');
    $('paletteNameInput').value = editEntity ? editEntity.name : '';
    $('imageExtractBox').classList.add('hidden');
    $('hsvPickerBox').classList.add('hidden');
    $('btnResetSource').classList.add('hidden');

    if (editEntity) {
      const hex = argbToHex(state.paletteEditor.seedArgb);
      $('hexColorInput').value = hex.toUpperCase();
      $('pickedColorSwatch').style.background = hex;
      const argb = state.paletteEditor.seedArgb;
      const [h, s, v] = rgbToHsv((argb >> 16) & 255, (argb >> 8) & 255, argb & 255);
      state.paletteEditor.hue = h;
      state.paletteEditor.sat = s;
      state.paletteEditor.val = v;
      $('hueSlider').value = Math.round(h);
      $('hsvPickerBox').classList.remove('hidden');
      drawSvCanvas();
    }

    updatePaletteEditorPreview();
    $('modalNewPalette').classList.remove('hidden');
  }

  // ---- Theme Editor / Modifier ----
  function switchTab(tab) {
    state.activeTab = tab;
    $('tabGeneratorBtn').classList.toggle('active', tab === 'generator');
    $('tabEditorBtn').classList.toggle('active', tab === 'editor');
    $('viewGenerator').classList.toggle('hidden', tab !== 'generator');
    $('viewEditor').classList.toggle('hidden', tab !== 'editor');
  }

  function renderEditorCategories() {
    const cats = ['all', 'window', 'sidebar', 'dialogs', 'chat', 'buttons', 'peers', 'boxes', 'calls_media', 'title_tray'];
    $('editorCategories').innerHTML = cats
      .map((c) => `<button class="cat-pill ${state.editorCategory === c ? 'active' : ''}" data-cat="${c}">${tCat(c)}</button>`)
      .join('');
    $('editorCategories').querySelectorAll('.cat-pill').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.editorCategory = btn.dataset.cat;
        renderEditorCategories();
        renderEditorList();
      });
    });
  }

  function loadThemeIntoEditor(parsed) {
    state.editorTheme = parsed;
    $('editorFileName').textContent = parsed.fileName || 'Modified Theme.tdesktop-theme';
    $('editorKeyCount').textContent = `${parsed.entries.length} ${t('keysCount')}`;
    $('editorControls').classList.remove('hidden');
    $('editorWorkspace').classList.remove('hidden');

    $('editorWallStatus').textContent = parsed.hasWallpaper
      ? `${t('wallPresent')} (${parsed.wallpaperName || 'background.png'})`
      : t('wallMissing');
    $('chkEditorWallTiled').checked = !!parsed.wallpaperTiled;

    renderEditorCategories();
    renderEditorList();
    updateEditorPreview();
  }

  function resolveEntryLocal(val, entriesMap, depth = 0) {
    if (depth > 8) return '#888888';
    const trimmed = String(val || '').trim();
    if (/^#[0-9a-fA-F]{6}([0-9a-fA-F]{2})?$/.test(trimmed)) return trimmed.toLowerCase();
    if (entriesMap[trimmed] !== undefined) {
      return resolveEntryLocal(entriesMap[trimmed], entriesMap, depth + 1);
    }
    return '#888888';
  }

  function updateEditorPreview() {
    if (!state.editorTheme) return;
    const host = $('editorMockupHost');
    if (!host.querySelector('#tgMockup')) {
      const clone = $('tgMockup').cloneNode(true);
      host.innerHTML = '';
      host.appendChild(clone);
    }
    const map = {};
    for (const e of state.editorTheme.entries) {
      map[e.key] = e.value;
    }
    const resolved = {};
    for (const e of state.editorTheme.entries) {
      resolved[e.key] = resolveEntryLocal(e.value, map);
    }
    applyMockupColors(
      host.querySelector('#tgMockup'),
      resolved,
      state.editorTheme.hasWallpaper ? state.editorTheme.wallpaperBase64 : '',
      state.editorTheme.hasWallpaper ? 'custom' : 'none',
      state.editorTheme.isDark,
      false,
      false,
      null
    );
  }

  function renderEditorList() {
    if (!state.editorTheme) return;
    const listEl = $('editorColorList');
    const q = state.editorSearch.trim().toLowerCase();
    const cat = state.editorCategory;

    const filtered = state.editorTheme.entries.filter((e) => {
      if (cat !== 'all' && e.category !== cat) return false;
      if (q) {
        return (
          e.key.toLowerCase().includes(q) ||
          e.value.toLowerCase().includes(q) ||
          (e.comment && e.comment.toLowerCase().includes(q))
        );
      }
      return true;
    });

    listEl.innerHTML = filtered
      .map((e) => {
        const hex6 = (e.resolvedHex || '#888888').slice(0, 7);
        const swatchBg = e.resolvedHex || '#888888';
        return `
          <div class="color-entry-row" data-key="${escapeHtml(e.key)}">
            <input type="color" class="swatch-btn" value="${hex6}" style="background:${swatchBg}" title="${escapeHtml(e.key)}" />
            <div class="entry-meta">
              <div class="entry-key">${escapeHtml(e.key)}</div>
              <div class="entry-comment">${escapeHtml((e.comment || '').replace(/^\/\/\s*/, ''))}</div>
            </div>
            <input type="text" class="entry-val-input" value="${escapeHtml(e.value)}" />
          </div>
        `;
      })
      .join('');

    listEl.querySelectorAll('.color-entry-row').forEach((row) => {
      const key = row.dataset.key;
      const colorInp = row.querySelector('input[type="color"]');
      const textInp = row.querySelector('.entry-val-input');

      colorInp.addEventListener('input', () => {
        const entry = state.editorTheme.entries.find((item) => item.key === key);
        if (!entry) return;
        // Preserve existing 2-digit alpha suffix if current value has 8-digit hex
        const prev = entry.value.trim();
        let nextVal = colorInp.value.toLowerCase();
        if (/^#[0-9a-fA-F]{8}$/.test(prev)) {
          nextVal += prev.slice(7).toLowerCase();
        }
        entry.value = nextVal;
        entry.resolvedHex = nextVal;
        textInp.value = nextVal;
        colorInp.style.background = nextVal;
        updateEditorPreview();
      });

      textInp.addEventListener('change', () => {
        const entry = state.editorTheme.entries.find((item) => item.key === key);
        if (!entry) return;
        entry.value = textInp.value.trim();
        const map = {};
        for (const it of state.editorTheme.entries) map[it.key] = it.value;
        const resolved = resolveEntryLocal(entry.value, map);
        entry.resolvedHex = resolved;
        colorInp.value = resolved.slice(0, 7);
        colorInp.style.background = resolved;
        updateEditorPreview();
      });
    });
  }

  async function applyMonetToEditor(mode) {
    if (!state.editorTheme) return;
    const tokens = getActiveTokens();
    const options = getThemeGenOptions(state.editorTheme.isDark);
    const res = await api('/api/theme/apply-monet', 'POST', {
      theme: state.editorTheme,
      tokens,
      options,
      mode,
    });
    if (res && res.theme) {
      loadThemeIntoEditor(res.theme);
      showToast('Monet aplicado al tema');
    }
  }

  async function exportEditorTheme(action) {
    if (!state.editorTheme) return;
    const res = await api('/api/theme/export-modified', 'POST', {
      action,
      theme: state.editorTheme,
    });
    if (!res || res.canceled) return;
    if (res.error) {
      showToast(res.error);
      return;
    }
    if (res.dataBase64) {
      triggerBrowserDownload(res.fileName, res.dataBase64);
      showToast(`${t('toastSaved')} ${res.fileName}`);
      return;
    }
    if (action === 'apply') {
      showToast(res.telegramLaunched ? t('toastApplied') : `${t('toastAppliedWarn')} ${res.savedPath}`);
    } else if (res.savedPath) {
      showToast(`${t('toastSaved')} ${res.fileName}`);
    }
  }

  function escapeHtml(s) {
    return String(s || '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  function wireEvents() {
    $('tabGeneratorBtn').addEventListener('click', () => switchTab('generator'));
    $('tabEditorBtn').addEventListener('click', () => switchTab('editor'));

    $('btnLang').addEventListener('click', async () => {
      state.settings.language = state.settings.language === 'es' ? 'en' : 'es';
      applyTranslations();
      await saveSettings();
    });

    $('btnUiTheme').addEventListener('click', async () => {
      state.settings.uiDarkMode = !state.settings.uiDarkMode;
      await saveSettings();
    });

    $('btnHelp').addEventListener('click', () => $('modalHelp').classList.remove('hidden'));
    $('btnCloseHelp').addEventListener('click', () => $('modalHelp').classList.add('hidden'));
    $('btnOkHelp').addEventListener('click', () => $('modalHelp').classList.add('hidden'));

    // Generator card actions
    $('btnApplyLight').addEventListener('click', () => generateAndAct(false, 'apply'));
    $('btnSaveLight').addEventListener('click', () => generateAndAct(false, 'save_dialog'));
    $('btnQuickSaveLight').addEventListener('click', () => generateAndAct(false, 'save_downloads'));
    $('btnEditLight').addEventListener('click', () => generateAndAct(false, 'load_into_editor'));

    $('btnApplyDark').addEventListener('click', () => generateAndAct(true, 'apply'));
    $('btnSaveDark').addEventListener('click', () => generateAndAct(true, 'save_dialog'));
    $('btnQuickSaveDark').addEventListener('click', () => generateAndAct(true, 'save_downloads'));
    $('btnEditDark').addEventListener('click', () => generateAndAct(true, 'load_into_editor'));

    $('btnLiveUpdateLight').addEventListener('click', () => generateAndAct(false, 'live_watch'));
    $('btnLiveUpdateDark').addEventListener('click', () => generateAndAct(true, 'live_watch'));

    // Preview light/dark toggle
    $('btnPrevLight').addEventListener('click', () => {
      state.previewIsDark = false;
      syncSettingsUI();
      updateLivePreview();
    });
    $('btnPrevDark').addEventListener('click', () => {
      state.previewIsDark = true;
      syncSettingsUI();
      updateLivePreview();
    });

    // Settings switches
    const bindSwitch = (id, field) => {
      $(id).addEventListener('change', async () => {
        state.settings[field] = $(id).checked;
        await saveSettings();
      });
    };
    bindSwitch('chkAmoled', 'isAmoled');
    bindSwitch('chkGradient', 'isGradient');
    bindSwitch('chkAvatarGradient', 'isAvatarGradient');
    bindSwitch('chkNickColor', 'isNicknameColorful');
    bindSwitch('chkAlterOut', 'isAlterOutColor');
    bindSwitch('chkDivider', 'isUseDivider');

    document.querySelectorAll('#wallpaperModeGroup .seg-btn').forEach((btn) => {
      btn.addEventListener('click', async () => {
        state.settings.wallpaperMode = btn.dataset.wmode;
        syncSettingsUI();
        await saveSettings();
      });
    });

    $('btnChooseGenWall').addEventListener('click', () => $('inputGenWallpaper').click());
    $('inputGenWallpaper').addEventListener('change', (ev) => {
      const file = ev.target.files[0];
      if (!file) return;
      const reader = new FileReader();
      reader.onload = () => {
        state.genWallpaper.base64 = reader.result;
        state.genWallpaper.ext = file.name.toLowerCase().endsWith('.png') ? 'png' : 'jpg';
        state.genWallpaper.name = file.name;
        $('genWallName').textContent = file.name;
        updateLivePreview();
      };
      reader.readAsDataURL(file);
    });
    $('chkGenWallTiled').addEventListener('change', () => {
      state.genWallpaper.tiled = $('chkGenWallTiled').checked;
    });

    $('btnOpenDownloads').addEventListener('click', () => api('/api/open-folder', 'POST', {}));
    $('btnTgChannel').addEventListener('click', () => api('/api/open-url', 'POST', { url: 'https://t.me/tgmonet' }));
    $('btnGithub').addEventListener('click', () => api('/api/open-url', 'POST', { url: 'https://github.com/SRJW/Telegram-Monet-desktop' }));

    // Palette Preview Modal
    $('btnPreviewClose').addEventListener('click', () => $('modalPreviewPalette').classList.add('hidden'));
    $('btnPreviewApply').addEventListener('click', async () => {
      if (!state.previewModalTarget) return;
      state.settings.selectedPaletteId = state.previewModalTarget.id;
      $('modalPreviewPalette').classList.add('hidden');
      renderPaletteRow();
      await saveSettings();
    });
    $('btnPreviewDelete').addEventListener('click', async () => {
      if (!state.previewModalTarget || state.previewModalTarget.isSystem) return;
      const res = await api('/api/palettes', 'DELETE', { id: state.previewModalTarget.id });
      state.palettes = res.palettes || [];
      state.settings.selectedPaletteId = res.selectedPaletteId ?? -1;
      $('modalPreviewPalette').classList.add('hidden');
      renderPaletteRow();
      await saveSettings();
    });
    $('btnPreviewEdit').addEventListener('click', () => {
      if (!state.previewModalTarget || state.previewModalTarget.isSystem) return;
      const entity = state.previewModalTarget.entity;
      $('modalPreviewPalette').classList.add('hidden');
      openNewPaletteModal(entity);
    });

    // New/Edit Palette Modal
    const closeNewModal = () => $('modalNewPalette').classList.add('hidden');
    $('btnCloseNewPalette').addEventListener('click', closeNewModal);
    $('btnCancelNewPalette').addEventListener('click', closeNewModal);

    $('btnPickPaletteImage').addEventListener('click', () => $('inputPaletteImage').click());
    $('inputPaletteImage').addEventListener('change', (ev) => {
      const file = ev.target.files[0];
      if (!file) return;
      const reader = new FileReader();
      reader.onload = () => {
        const img = new Image();
        img.onload = () => {
          const canvas = document.createElement('canvas');
          const size = 256;
          canvas.width = size;
          canvas.height = size;
          const ctx = canvas.getContext('2d');
          ctx.drawImage(img, 0, 0, size, size);
          const pixels = ctx.getImageData(0, 0, size, size).data;
          const extracted = extractColorsFromRgba(pixels, 4);
          state.paletteEditor.extractedArgs = extracted;
          state.paletteEditor.seedArgb = extracted[0];

          $('paletteSourcePreview').src = reader.result;
          $('imageExtractBox').classList.remove('hidden');
          $('hsvPickerBox').classList.add('hidden');
          $('btnResetSource').classList.remove('hidden');

          const row = $('extractedColorsRow');
          const renderExtracted = () => {
            row.innerHTML = extracted
              .map((argb) => {
                const hex = argbToHex(argb);
                const sel = argb === state.paletteEditor.seedArgb;
                return `<div class="seed-circle ${sel ? 'selected' : ''}" data-argb="${argb}" style="background:${hex}">${sel ? '✓' : ''}</div>`;
              })
              .join('');
            row.querySelectorAll('.seed-circle').forEach((c) => {
              c.addEventListener('click', () => {
                state.paletteEditor.seedArgb = parseInt(c.dataset.argb, 10);
                renderExtracted();
                updatePaletteEditorPreview();
              });
            });
          };
          renderExtracted();
          updatePaletteEditorPreview();
        };
        img.src = reader.result;
      };
      reader.readAsDataURL(file);
    });

    $('btnToggleColorPicker').addEventListener('click', () => {
      $('imageExtractBox').classList.add('hidden');
      $('hsvPickerBox').classList.remove('hidden');
      $('btnResetSource').classList.remove('hidden');
      const [r, g, b] = hsvToRgb(state.paletteEditor.hue, state.paletteEditor.sat, state.paletteEditor.val);
      const hex = `#${[r, g, b].map((v) => v.toString(16).padStart(2, '0')).join('')}`;
      state.paletteEditor.seedArgb = hexToArgb(hex);
      $('hexColorInput').value = hex.toUpperCase();
      $('pickedColorSwatch').style.background = hex;
      drawSvCanvas();
      updatePaletteEditorPreview();
    });

    $('btnResetSource').addEventListener('click', () => {
      $('imageExtractBox').classList.add('hidden');
      $('hsvPickerBox').classList.add('hidden');
      $('btnResetSource').classList.add('hidden');
      state.paletteEditor.seedArgb = null;
      updatePaletteEditorPreview();
    });

    const handleSvPick = (ev) => {
      const canvas = $('svCanvas');
      const rect = canvas.getBoundingClientRect();
      const x = Math.max(0, Math.min(rect.width, ev.clientX - rect.left));
      const y = Math.max(0, Math.min(rect.height, ev.clientY - rect.top));
      state.paletteEditor.sat = x / rect.width;
      state.paletteEditor.val = 1 - y / rect.height;
      const [r, g, b] = hsvToRgb(state.paletteEditor.hue, state.paletteEditor.sat, state.paletteEditor.val);
      const hex = `#${[r, g, b].map((v) => v.toString(16).padStart(2, '0')).join('')}`;
      state.paletteEditor.seedArgb = hexToArgb(hex);
      $('hexColorInput').value = hex.toUpperCase();
      $('pickedColorSwatch').style.background = hex;
      drawSvCanvas();
      updatePaletteEditorPreview();
    };
    let svDragging = false;
    $('svCanvas').addEventListener('mousedown', (e) => { svDragging = true; handleSvPick(e); });
    window.addEventListener('mousemove', (e) => { if (svDragging) handleSvPick(e); });
    window.addEventListener('mouseup', () => { svDragging = false; });

    $('hueSlider').addEventListener('input', () => {
      state.paletteEditor.hue = parseInt($('hueSlider').value, 10);
      const [r, g, b] = hsvToRgb(state.paletteEditor.hue, state.paletteEditor.sat, state.paletteEditor.val);
      const hex = `#${[r, g, b].map((v) => v.toString(16).padStart(2, '0')).join('')}`;
      state.paletteEditor.seedArgb = hexToArgb(hex);
      $('hexColorInput').value = hex.toUpperCase();
      $('pickedColorSwatch').style.background = hex;
      drawSvCanvas();
      updatePaletteEditorPreview();
    });

    $('hexColorInput').addEventListener('input', () => {
      const argb = hexToArgb($('hexColorInput').value);
      if (argb !== null) {
        state.paletteEditor.seedArgb = argb;
        const hex = argbToHex(argb);
        $('pickedColorSwatch').style.background = hex;
        const [h, s, v] = rgbToHsv((argb >> 16) & 255, (argb >> 8) & 255, argb & 255);
        state.paletteEditor.hue = h;
        state.paletteEditor.sat = s;
        state.paletteEditor.val = v;
        $('hueSlider').value = Math.round(h);
        drawSvCanvas();
        updatePaletteEditorPreview();
      }
    });

    $('paletteNameInput').addEventListener('input', () => {
      $('btnSavePalette').disabled =
        state.paletteEditor.seedArgb === null || $('paletteNameInput').value.trim().length === 0;
    });

    $('btnSavePalette').addEventListener('click', async () => {
      const name = $('paletteNameInput').value.trim();
      if (!name || state.paletteEditor.seedArgb === null) return;
      const item = {
        id: state.paletteEditor.editingId || 0,
        name,
        argbColor: state.paletteEditor.seedArgb,
        hexColor: argbToHex(state.paletteEditor.seedArgb),
        scheme: state.paletteEditor.scheme,
      };
      const res = await api('/api/palettes', 'POST', item);
      if (res && res.palettes) {
        state.palettes = res.palettes;
        if (res.palette && res.palette.id) {
          state.settings.selectedPaletteId = res.palette.id;
        }
        closeNewModal();
        renderPaletteRow();
        await saveSettings();
      }
    });

    // Editor tab controls
    $('btnOpenThemeFile').addEventListener('click', async () => {
      const res = await api('/api/theme/open-dialog', 'POST', {});
      if (res && res.theme) {
        loadThemeIntoEditor(res.theme);
        showToast(`${t('toastLoaded')} ${res.theme.fileName}`);
      } else if (res && res.unsupported) {
        $('inputOpenThemeFile').click();
      }
    });

    const loadDroppedThemeFile = (file) => {
      if (!file) return;
      const reader = new FileReader();
      reader.onload = async () => {
        const res = await api('/api/theme/parse', 'POST', {
          fileName: file.name,
          dataBase64: reader.result,
        });
        if (res && res.theme) {
          loadThemeIntoEditor(res.theme);
          showToast(`${t('toastLoaded')} ${res.theme.fileName}`);
        } else if (res && res.error) {
          showToast(res.error);
        }
      };
      reader.readAsDataURL(file);
    };

    $('viewEditor').addEventListener('dragover', (ev) => {
      ev.preventDefault();
    });
    $('viewEditor').addEventListener('drop', (ev) => {
      ev.preventDefault();
      if (ev.dataTransfer && ev.dataTransfer.files.length > 0) {
        loadDroppedThemeFile(ev.dataTransfer.files[0]);
      }
    });

    $('inputOpenThemeFile').addEventListener('change', (ev) => {
      const file = ev.target.files[0];
      if (!file) return;
      const reader = new FileReader();
      reader.onload = async () => {
        const res = await api('/api/theme/parse', 'POST', {
          fileName: file.name,
          dataBase64: reader.result,
        });
        if (res && res.theme) {
          loadThemeIntoEditor(res.theme);
          showToast(`${t('toastLoaded')} ${res.theme.fileName}`);
        } else if (res && res.error) {
          showToast(res.error);
        }
      };
      reader.readAsDataURL(file);
    });

    $('btnLoadGenLight').addEventListener('click', () => generateAndAct(false, 'load_into_editor'));
    $('btnLoadGenDark').addEventListener('click', () => generateAndAct(true, 'load_into_editor'));

    $('btnBatchAccents').addEventListener('click', () => applyMonetToEditor('accents'));
    $('btnBatchFull').addEventListener('click', () => applyMonetToEditor('full'));
    $('btnBatchAmoled').addEventListener('click', () => applyMonetToEditor('amoled'));
    $('btnBatchNicks').addEventListener('click', () => applyMonetToEditor('nicknames'));

    $('editorSearchInput').addEventListener('input', () => {
      state.editorSearch = $('editorSearchInput').value;
      renderEditorList();
    });

    $('btnEditorPickWall').addEventListener('click', () => $('inputEditorWall').click());
    $('inputEditorWall').addEventListener('change', (ev) => {
      const file = ev.target.files[0];
      if (!file || !state.editorTheme) return;
      const reader = new FileReader();
      reader.onload = () => {
        const ext = file.name.toLowerCase().endsWith('.png') ? 'png' : 'jpg';
        const tiled = $('chkEditorWallTiled').checked;
        state.editorTheme.hasWallpaper = true;
        state.editorTheme.wallpaperTiled = tiled;
        state.editorTheme.wallpaperName = (tiled ? 'tiled.' : 'background.') + ext;
        state.editorTheme.wallpaperBase64 = reader.result;
        $('editorWallStatus').textContent = `${t('wallPresent')} (${state.editorTheme.wallpaperName})`;
        updateEditorPreview();
      };
      reader.readAsDataURL(file);
    });
    $('chkEditorWallTiled').addEventListener('change', () => {
      if (!state.editorTheme) return;
      const tiled = $('chkEditorWallTiled').checked;
      state.editorTheme.wallpaperTiled = tiled;
      if (state.editorTheme.wallpaperName) {
        const ext = state.editorTheme.wallpaperName.split('.').pop() || 'png';
        state.editorTheme.wallpaperName = (tiled ? 'tiled.' : 'background.') + ext;
      }
    });
    $('btnEditorRemoveWall').addEventListener('click', () => {
      if (!state.editorTheme) return;
      state.editorTheme.hasWallpaper = false;
      state.editorTheme.wallpaperBase64 = '';
      state.editorTheme.wallpaperName = '';
      $('editorWallStatus').textContent = t('wallMissing');
      updateEditorPreview();
    });

    $('btnEditorApplyTg').addEventListener('click', () => exportEditorTheme('apply'));
    $('btnEditorSaveAs').addEventListener('click', () => exportEditorTheme('save_dialog'));
  }

  async function init() {
    const data = await api('/api/state');
    state.systemAccentHex = data.systemAccentHex || '#6650a4';
    state.telegramPath = data.telegramPath || '';
    state.downloadsDir = data.downloadsDir || '';
    state.liveWatchPath = data.liveWatchPath || '';
    state.palettes = data.palettes || [];
    state.settings = Object.assign(state.settings, data.settings || {});

    $('liveWatchPathText').textContent = state.liveWatchPath;

    if (data.isNativeWindow === false) {
      $('btnQuit').classList.remove('hidden');
      $('btnQuit').addEventListener('click', async () => {
        await api('/api/quit', 'POST', {});
        showToast('App cerrada / App closed');
        window.close();
      });
    }

    wireEvents();
    applyTranslations();
    syncSettingsUI();
    applyAppMonetTheme();
    await updateLivePreview();
  }

  init();
})();
