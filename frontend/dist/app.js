/* QRcody — interfaccia italiana, nessuna dipendenza esterna. */

const $ = (sel, root = document) => root.querySelector(sel);
const $$ = (sel, root = document) => Array.from(root.querySelectorAll(sel));

const api = () => window.go && window.go.main && window.go.main.App;

const T = (s) => (window.QRCODY_I18N ? window.QRCODY_I18N.t(s) : s);
const LOCALE = () => (window.QRCODY_I18N ? window.QRCODY_I18N.locale() : "it-IT");
const DEFAULT_NAME = () => (window.QRCODY_I18N ? window.QRCODY_I18N.defaultProjectName() : "Senza titolo");
const TR_DOM = () => { if (window.QRCODY_I18N) window.QRCODY_I18N.translateDOM(); };

async function call(method, ...args) {
  const a = api();
  if (!a) throw new Error("API dell'app non disponibile");
  return a[method](...args);
}

/* ---------------- Stato ---------------- */

const DEFAULT_CONTENT = {
  type: "url",
  url: "",
  text: "",
  wifi: { ssid: "", password: "", security: "WPA", hidden: false },
  card: {
    firstName: "", lastName: "", org: "", title: "", phone: "", mobile: "", email: "",
    website: "", street: "", city: "", region: "", zip: "", country: "", birthday: "", note: "",
  },
  email: { to: "", subject: "", body: "" },
  sms: { number: "", message: "" },
  tel: "",
  geo: { latitude: 41.9028, longitude: 12.4964, query: "" },
  event: { title: "", location: "", description: "", start: "", end: "", allDay: false, url: "" },
  social: { network: "instagram", handle: "" },
  crypto: { coin: "bitcoin", address: "", amount: "", label: "", message: "" },
  whatsapp: { number: "", message: "" },
  payment: { name: "", iban: "", bic: "", amount: "", reference: "", information: "" },
};

const DEFAULT_STYLE = {
  moduleShape: "square",
  moduleGap: 0.08,
  moduleRadius: 0.35,
  moduleScale: 1,
  moduleJitter: 0,
  connected: false,
  eyeFrame: "square",
  eyeBall: "square",
  eyeThickness: 1,
  fg: "#111111",
  bg: "#FFFFFF",
  gradient: { enabled: false, type: "linear", angle: 45, repeat: 1, stops: [{ offset: 0, color: "#111111" }, { offset: 1, color: "#2563EB" }] },
  bgGradient: { enabled: false, type: "linear", angle: 90, repeat: 1, stops: [{ offset: 0, color: "#FFFFFF" }, { offset: 1, color: "#E5E7EB" }] },
  eyeOuter: "#111111",
  eyeInner: "#111111",
  useEyeColors: false,
  quietZone: 4,
  ecc: "M",
  logo: { enabled: false, data: "", scale: 0.2, padding: 0.12, radius: 0.2, shape: "rounded", opacity: 1, background: "#FFFFFF", useBackground: true, ringWidth: 0, ringColor: "#111111" },
  frame: { enabled: false, text: "", subtitle: "", textColor: "#111111", background: "#FFFFFF", height: 2.4, fontScale: 1, letterSpacing: 0, radius: 0.25, uppercase: false, position: "bottom", font: "sans", align: "center" },
  pattern: { type: "none", color: "#E5E7EB", opacity: 0.35, scale: 1 },
  moduleRotation: 0,
  eyeRotation: 0,
  canvasRadius: 0,
  canvasShape: "square",
  border: { enabled: false, width: 0.5, color: "#111111", dashed: false },
  shadow: { enabled: false, color: "#000000", opacity: 0.18, blur: 1.2, offsetY: 0.8 },
  transparent: false,
  dither: false,
  // Chiave storica "pixel": il nome visibile è Motore creativo.
  pixel: {
    enabled: false,
    seed: 1,
    texture: { type: "none", color: "#FFFFFF", opacity: 0.35, scale: 1, blend: "over", data: "" },
    effect: { type: "none", color: "#FFFFFF", strength: 0.5, radius: 0.15, angle: 135 },
    mask: "",
    maskMode: "cut",
    maskScale: 1,
    shapeMix: 0,
    altShapes: ["rounded", "dot", "squircle"],
    colorJitter: 0,
    scaleJitter: 0,
    rotationJitter: 0,
    pixelate: 0,
    contrast: 1,
    brightness: 0,
    safeMode: false,
    overrides: [],
  },
};

const state = {
  name: DEFAULT_NAME(),
  path: "",
  dirty: false,
  content: structuredClone(DEFAULT_CONTENT),
  style: structuredClone(DEFAULT_STYLE),
  exportSize: 1024,
  exportMm: 0,
  exportDpi: 300,
  exportVerify: true,
  verifyLevel: "normal",
  previewZoom: "fit",
  pdf: { perPage: 4, pageSize: "A4", label: true, cropMarks: true, dpi: 600, title: "", vector: true },
  payload: "",
  lastRender: null,
  tab: "style",
};

/* ---------------- Utility ---------------- */

function getPath(obj, path) {
  return path.split(".").reduce((o, k) => (o == null ? undefined : o[k]), obj);
}

function setPath(obj, path, value) {
  const keys = path.split(".");
  let cur = obj;
  for (let i = 0; i < keys.length - 1; i++) {
    const k = keys[i];
    if (cur[k] == null) cur[k] = /^\d+$/.test(keys[i + 1]) ? [] : {};
    cur = cur[k];
  }
  cur[keys[keys.length - 1]] = value;
}

function clone(v) { return JSON.parse(JSON.stringify(v)); }

function escapeHtml(s) {
  return String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}

let toastTimer;
function toast(msg, kind = "") {
  const el = $("#toast");
  el.textContent = msg;
  el.className = "toast show " + kind;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { el.className = "toast " + kind; }, 2600);
}

let autosaveTimer = null;

function markDirty(on = true) {
  state.dirty = on;
  $("#dirtyDot").classList.toggle("on", on);
  if (on) scheduleAutosave();
}

// L'autosalvataggio tiene una bozza nel browser: se l'app si chiude per errore
// il lavoro può essere ripreso al riavvio. Non lascia mai il dispositivo.
function scheduleAutosave() {
  clearTimeout(autosaveTimer);
  autosaveTimer = setTimeout(writeAutosave, 700);
}

function writeAutosave() {
  try {
    if (!state.dirty) return;
    localStorage.setItem("qrcody-draft", JSON.stringify({
      name: state.name,
      path: state.path,
      content: state.content,
      style: state.style,
      exportSize: state.exportSize,
      exportMm: state.exportMm,
      exportDpi: state.exportDpi,
      exportVerify: state.exportVerify,
      pdf: state.pdf,
      savedAt: Date.now(),
    }));
  } catch (_) {}
}

function clearAutosave() {
  clearTimeout(autosaveTimer);
  try { localStorage.removeItem("qrcody-draft"); } catch (_) {}
}

async function restoreDraft() {
  let draft = null;
  try { draft = JSON.parse(localStorage.getItem("qrcody-draft") || "null"); } catch (_) {}
  if (!draft || !draft.content) return;
  const when = draft.savedAt ? new Date(draft.savedAt).toLocaleString(LOCALE()) : "poco fa";
  const ok = await confirmModal(`C'è un lavoro non salvato del ${when}. Vuoi riprenderlo da dove eri rimasto?`, "Riprendi");
  if (!ok) { clearAutosave(); return; }
  state.name = draft.name || DEFAULT_NAME();
  state.path = draft.path || "";
  state.content = Object.assign(clone(DEFAULT_CONTENT), draft.content);
  state.style = mergeStyle(draft.style || {});
  state.exportSize = Number(draft.exportSize) || 1024;
  state.exportMm = Number(draft.exportMm) || 0;
  state.exportDpi = Number(draft.exportDpi) || 300;
  state.exportVerify = draft.exportVerify !== false;
  if (draft.pdf) state.pdf = Object.assign(state.pdf, draft.pdf);
  $("#projectName").value = state.name;
  markDirty(false);
  renderTypeList();
  renderForm();
  renderInspector();
  doRender();
  resetHistory();
  toast("Bozza ripristinata");
}

/* ---------------- Cronologia (annulla / ripeti) ---------------- */

let history = [];
let histIndex = -1;
let histTimer = null;
let histLock = false;

function snapshot() {
  return { name: state.name, content: clone(state.content), style: clone(state.style) };
}

function pushHistory(immediate = false) {
  if (histLock) return;
  clearTimeout(histTimer);
  const commit = () => {
    const snap = snapshot();
    const last = history[histIndex];
    if (last && JSON.stringify(last) === JSON.stringify(snap)) return;
    history = history.slice(0, histIndex + 1);
    history.push(snap);
    if (history.length > 80) history.shift();
    histIndex = history.length - 1;
    updateHistoryButtons();
  };
  if (immediate) commit();
  else histTimer = setTimeout(commit, 600);
}

function applySnapshot(snap) {
  histLock = true;
  state.name = snap.name;
  state.content = clone(snap.content);
  state.style = clone(snap.style);
  $("#projectName").value = state.name;
  renderTypeList();
  renderForm();
  renderInspector();
  markDirty();
  doRender();
  histLock = false;
  updateHistoryButtons();
}

function undo() {
  if (histIndex <= 0) return;
  histIndex--;
  applySnapshot(history[histIndex]);
  toast("Annullato");
}

function redo() {
  if (histIndex >= history.length - 1) return;
  histIndex++;
  applySnapshot(history[histIndex]);
  toast("Ripetuto");
}

function resetHistory() {
  clearTimeout(histTimer);
  history = [];
  histIndex = -1;
  pushHistory(true);
}

function updateHistoryButtons() {
  const u = $("#btnUndo");
  const r = $("#btnRedo");
  if (u) u.disabled = histIndex <= 0;
  if (r) r.disabled = histIndex >= history.length - 1;
}

/* ---------------- Stili rapidi ---------------- */

function applyQuickStyle(index) {
  const q = QUICK_STYLES[index];
  if (!q) return;
  const logo = clone(state.style.logo);
  const frame = clone(state.style.frame);
  const next = clone(DEFAULT_STYLE);
  for (const [key, value] of Object.entries(q.patch)) {
    if (value && typeof value === "object" && !Array.isArray(value)) {
      next[key] = Object.assign(clone(DEFAULT_STYLE[key] || {}), clone(value));
    } else {
      next[key] = value;
    }
  }
  next.logo = logo;
  next.frame = frame;
  state.style = next;
  renderInspector();
  markDirty();
  scheduleRender();
  pushHistory(true);
  toast(`Stile “${q.name}” applicato`);
}

function resetStyle() {
  const logo = clone(state.style.logo);
  const frame = clone(state.style.frame);
  state.style = clone(DEFAULT_STYLE);
  state.style.logo = logo;
  state.style.frame = frame;
  renderInspector();
  markDirty();
  scheduleRender();
  pushHistory(true);
  toast("Stile ripristinato");
}

function swapColors() {
  const s = state.style;
  [s.fg, s.bg] = [s.bg, s.fg];
  [s.eyeOuter, s.eyeInner] = [s.eyeInner, s.eyeOuter];
  [s.frame.textColor, s.frame.background] = [s.frame.background, s.frame.textColor];
  s.logo.background = s.bg;
  renderInspector();
  markDirty();
  scheduleRender();
  pushHistory(true);
  toast("Colori invertiti");
}

function hslHex(h, s, l) {
  h = ((h % 360) + 360) % 360;
  s = Math.max(0, Math.min(1, s));
  l = Math.max(0, Math.min(1, l));
  const c = (1 - Math.abs(2 * l - 1)) * s;
  const x = c * (1 - Math.abs(((h / 60) % 2) - 1));
  const m = l - c / 2;
  let r = 0, g = 0, b = 0;
  if (h < 60) [r, g, b] = [c, x, 0];
  else if (h < 120) [r, g, b] = [x, c, 0];
  else if (h < 180) [r, g, b] = [0, c, x];
  else if (h < 240) [r, g, b] = [0, x, c];
  else if (h < 300) [r, g, b] = [x, 0, c];
  else [r, g, b] = [c, 0, x];
  const to = (v) => Math.round((v + m) * 255).toString(16).padStart(2, "0");
  return "#" + to(r) + to(g) + to(b);
}

function randomStyle() {
  const pick = (arr) => arr[Math.floor(Math.random() * arr.length)];
  const hue = Math.floor(Math.random() * 360);
  const hue2 = hue + 25 + Math.floor(Math.random() * 90);
  const shapes = ["square", "rounded", "dot", "classy", "diamond", "star", "plus", "triangle", "hexagon", "squircle", "cross"];
  const eyes = ["square", "rounded", "circle", "leaf", "shield", "squircle", "cut", "extra"];
  const moduleShape = pick(shapes);
  const fg = hslHex(hue, 0.65 + Math.random() * 0.25, 0.22 + Math.random() * 0.12);
  const bg = hslHex(hue, 0.25 + Math.random() * 0.2, 0.96 + Math.random() * 0.03);
  const accent = hslHex(hue2, 0.7, 0.42);
  const useEyeColors = Math.random() > 0.45;
  const gradient = Math.random() > 0.45;
  const bgGradient = Math.random() > 0.6;
  const pattern = Math.random() > 0.7 ? pick(["dots", "grid", "diagonal"]) : "none";
  const rotate = ["plus", "hexagon", "diamond"].includes(moduleShape) && Math.random() > 0.6
    ? pick([15, 30, 45, 60, 90])
    : 0;
  const next = clone(DEFAULT_STYLE);
  next.moduleShape = moduleShape;
  next.moduleGap = 0.04 + Math.random() * 0.08;
  next.moduleRadius = 0.15 + Math.random() * 0.35;
  next.moduleRotation = rotate;
  next.eyeFrame = pick(eyes);
  next.eyeBall = pick(eyes);
  next.eyeRotation = Math.random() > 0.7 ? pick([90, 180, 270]) : 0;
  next.fg = fg;
  next.bg = bg;
  next.useEyeColors = useEyeColors;
  next.eyeOuter = useEyeColors ? hslHex(hue, 0.7, 0.3) : fg;
  next.eyeInner = useEyeColors ? accent : fg;
  next.gradient = {
    enabled: gradient,
    type: Math.random() > 0.5 ? "linear" : "radial",
    angle: Math.floor(Math.random() * 360),
    stops: gradient
      ? [{ offset: 0, color: fg }, { offset: 1, color: accent }]
      : clone(DEFAULT_STYLE.gradient.stops),
  };
  next.bgGradient = {
    enabled: bgGradient,
    type: Math.random() > 0.5 ? "linear" : "radial",
    angle: Math.floor(Math.random() * 360),
    stops: bgGradient
      ? [{ offset: 0, color: bg }, { offset: 1, color: hslHex(hue, 0.35, 0.9) }]
      : clone(DEFAULT_STYLE.bgGradient.stops),
  };
  next.pattern = {
    type: pattern,
    color: hslHex(hue, 0.35, 0.82),
    opacity: 0.15 + Math.random() * 0.2,
    scale: 0.7 + Math.random() * 1.4,
  };
  next.canvasRadius = Math.random() > 0.65 ? 0.04 + Math.random() * 0.12 : 0;
  next.canvasShape = next.canvasRadius > 0 ? "rounded" : pick(["square", "square", "rounded", "circle", "squircle", "arch", "ticket", "hexagon"]);
  if (next.canvasShape === "rounded" && next.canvasRadius === 0) next.canvasRadius = 0.08;
  next.connected = Math.random() > 0.85;
  next.moduleJitter = Math.random() > 0.9 ? 0.04 + Math.random() * 0.06 : 0;
  next.moduleScale = 0.85 + Math.random() * 0.15;
  next.eyeThickness = pick([1, 1, 1, 0.8, 1.2, 1.4]);
  next.border = { enabled: next.canvasShape !== "square" && Math.random() > 0.55, width: 0.3 + Math.random() * 0.8, color: fg, dashed: Math.random() > 0.8 };
  next.shadow = { enabled: Math.random() > 0.7, color: "#000000", opacity: 0.12 + Math.random() * 0.16, blur: 0.8 + Math.random() * 2, offsetY: 0.5 + Math.random() * 1.2 };
  next.logo = clone(state.style.logo);
  next.frame = clone(state.style.frame);
  state.style = next;
  renderInspector();
  markDirty();
  scheduleRender();
  pushHistory(true);
  toast("Stile casuale applicato");
}

/* ---------------- Icone ---------------- */

const ICONS = {
  url: '<path d="M10 13a5 5 0 0 0 7.5.5l2-2a5 5 0 0 0-7-7l-1.2 1.2"/><path d="M14 11a5 5 0 0 0-7.5-.5l-2 2a5 5 0 0 0 7 7l1.2-1.2"/>',
  text: '<path d="M4 6h16M4 12h16M4 18h10"/>',
  wifi: '<path d="M2.5 8.5a15 15 0 0 1 19 0"/><path d="M6 12a10 10 0 0 1 12 0"/><path d="M9.5 15.5a5 5 0 0 1 5 0"/><circle cx="12" cy="19" r="1"/>',
  vcard: '<circle cx="12" cy="8" r="4"/><path d="M4 21a8 8 0 0 1 16 0"/>',
  email: '<rect x="3" y="5" width="18" height="14" rx="2"/><path d="m3 7 9 6 9-6"/>',
  sms: '<path d="M21 12a8 8 0 0 1-8 8H8l-5 3 1.5-5A8 8 0 1 1 21 12Z"/>',
  tel: '<path d="M5 3h4l2 5-3 2a13 13 0 0 0 6 6l2-3 5 2v4a2 2 0 0 1-2 2A17 17 0 0 1 3 5a2 2 0 0 1 2-2Z"/>',
  geo: '<path d="M20 10c0 6-8 12-8 12S4 16 4 10a8 8 0 1 1 16 0Z"/><circle cx="12" cy="10" r="3"/>',
  event: '<rect x="3" y="5" width="18" height="16" rx="2"/><path d="M16 3v4M8 3v4M3 11h18"/>',
  social: '<circle cx="18" cy="5" r="3"/><circle cx="6" cy="12" r="3"/><circle cx="18" cy="19" r="3"/><path d="m8.6 10.7 6.8-4.2M8.6 13.3l6.8 4.2"/>',
  crypto: '<circle cx="12" cy="12" r="9"/><path d="M9.5 7.5h4a2.5 2.5 0 0 1 0 5h-4zM9.5 12.5h4.5a2.5 2.5 0 0 1 0 5H9.5zM11 6v1.5M11 17.5V19M13.5 6v1.5M13.5 17.5V19"/>',
  whatsapp: '<path d="M21 12a9 9 0 0 1-13.4 7.8L3 21l1.3-4.4A9 9 0 1 1 21 12Z"/><path d="M8.7 9.2c.3 2.4 2 4.1 4.4 4.4l1-1.2 1.9.9v1.3c0 .5-.4.9-.9.9-3.9-.3-7-3.4-7.3-7.3 0-.5.4-.9.9-.9h1.3l.9 1.9-1.2 1Z"/>',
  payment: '<rect x="2.5" y="5" width="19" height="14" rx="2"/><path d="M2.5 9.5h19M6 14h4M6 16.5h2"/>',
};

const TYPES = [
  ["url", "Link / URL"],
  ["text", "Testo"],
  ["wifi", "Wi-Fi"],
  ["vcard", "Contatto"],
  ["email", "Email"],
  ["sms", "SMS"],
  ["tel", "Telefono"],
  ["geo", "Posizione"],
  ["event", "Evento"],
  ["social", "Social"],
  ["crypto", "Cripto"],
  ["whatsapp", "WhatsApp"],
  ["payment", "Pagamento"],
];

/* ---------------- Costruttori di controlli ---------------- */

function seg(path, items, current, scope = "style") {
  const buttons = items.map(([value, label, glyph]) => {
    const active = String(current) === String(value) ? " active" : "";
    const g = glyph ? `<span class="glyph ${glyph}"></span>` : "";
    return `<button type="button" class="${active.trim()}" data-${scope}="${path}" data-value="${value}">${g}${label}</button>`;
  }).join("");
  return `<div class="seg">${buttons}</div>`;
}

function range(path, label, min, max, step, value, unit = "", scope = "style") {
  return `<div class="control">
    <div class="label"><span>${label}</span><span class="value" data-for="${path}">${fmt(value)}${unit}</span></div>
    <input type="range" data-${scope}="${path}" min="${min}" max="${max}" step="${step}" value="${value}">
  </div>`;
}

function color(path, label, value, scope = "style") {
  return `<div class="control">
    <div class="label"><span>${label}</span></div>
    <div class="color-row">
      <input type="color" data-${scope}="${path}" data-role="picker" value="${value}">
      <input type="text" data-${scope}="${path}" data-role="hex" value="${value}" spellcheck="false">
    </div>
  </div>`;
}

function toggle(path, label, checked, scope = "style") {
  return `<div class="toggle">
    <span class="label">${label}</span>
    <label class="switch"><input type="checkbox" data-${scope}="${path}" ${checked ? "checked" : ""}><span></span></label>
  </div>`;
}

function select(path, label, options, value, scope = "style") {
  const opts = options.map(([v, l]) => `<option value="${v}" ${String(value) === String(v) ? "selected" : ""}>${l}</option>`).join("");
  return `<div class="control"><div class="label"><span>${label}</span></div><select data-${scope}="${path}">${opts}</select></div>`;
}

function fmt(v) {
  const n = Number(v);
  if (Number.isInteger(n)) return String(n);
  return String(Math.round(n * 100) / 100);
}

function acc(id, title, body, open) {
  return `<div class="acc ${open ? "open" : ""}" data-acc="${id}">
    <button type="button" class="acc-head">${title}<span class="chev">▶</span></button>
    <div class="acc-body">${body}</div>
  </div>`;
}

/* ---------------- Form contenuto ---------------- */

function field(label, path, opts = {}) {
  const value = getPath(state.content, path) ?? "";
  const type = opts.type || "text";
  const ph = opts.placeholder ? ` placeholder="${escapeHtml(opts.placeholder)}"` : "";
  const hint = opts.hint ? `<span class="hint">${opts.hint}</span>` : "";
  if (type === "textarea") {
    return `<div class="field"><label>${label}</label><textarea data-field="${path}"${ph}>${escapeHtml(value)}</textarea>${hint}</div>`;
  }
  const step = opts.step ? ` step="${opts.step}"` : "";
  const min = opts.min != null ? ` min="${opts.min}"` : "";
  const max = opts.max != null ? ` max="${opts.max}"` : "";
  return `<div class="field"><label>${label}</label>
    <input type="${type}" data-field="${path}" value="${escapeHtml(value)}"${ph}${step}${min}${max}>
    ${hint}</div>`;
}

function formHTML() {
  const t = state.content.type;
  switch (t) {
    case "url":
      return field("Indirizzo web", "url", { type: "url", placeholder: "https://esempio.it/pagina" }) +
        `<div class="note">Se ometti il protocollo viene aggiunto <b>https://</b>.</div>`;
    case "text":
      return field("Testo", "text", { type: "textarea", placeholder: "Qualsiasi testo, anche multilingua" });
    case "wifi":
      return field("Nome rete (SSID)", "wifi.ssid", { placeholder: "Casa" }) +
        field("Password", "wifi.password", { type: "password", placeholder: "••••••••" }) +
        `<div class="field"><label>Sicurezza</label>
          <select data-field="wifi.security">
            <option value="WPA" ${state.content.wifi.security === "WPA" ? "selected" : ""}>WPA / WPA2 / WPA3</option>
            <option value="WEP" ${state.content.wifi.security === "WEP" ? "selected" : ""}>WEP</option>
            <option value="nopass" ${state.content.wifi.security === "nopass" ? "selected" : ""}>Rete aperta</option>
          </select></div>` +
        `<label class="toggle"><span class="label">Rete nascosta</span>
          <span class="switch"><input type="checkbox" data-field="wifi.hidden" ${state.content.wifi.hidden ? "checked" : ""}><span></span></span></label>`;
    case "vcard":
      return `<div class="row">${field("Nome", "card.firstName")}${field("Cognome", "card.lastName")}</div>` +
        field("Organizzazione", "card.org") +
        field("Ruolo", "card.title") +
        field("Telefono", "card.phone", { type: "tel" }) +
        field("Cellulare", "card.mobile", { type: "tel" }) +
        field("Email", "card.email", { type: "email" }) +
        field("Sito web", "card.website", { type: "url" }) +
        field("Via e numero", "card.street") +
        `<div class="row">${field("Città", "card.city")}${field("CAP", "card.zip")}</div>` +
        `<div class="row">${field("Provincia", "card.region")}${field("Paese", "card.country")}</div>` +
        field("Compleanno", "card.birthday", { type: "date" }) +
        field("Note", "card.note", { type: "textarea" });
    case "email":
      return field("Destinatario", "email.to", { type: "email", placeholder: "nome@esempio.it" }) +
        field("Oggetto", "email.subject") +
        field("Messaggio", "email.body", { type: "textarea" });
    case "sms":
      return field("Numero", "sms.number", { type: "tel", placeholder: "+39 333 123 4567" }) +
        field("Messaggio", "sms.message", { type: "textarea" });
    case "tel":
      return field("Numero di telefono", "tel", { type: "tel", placeholder: "+39 333 123 4567" });
    case "geo":
      return `<div class="row">${field("Latitudine", "geo.latitude", { type: "number", step: "any", min: -90, max: 90 })}${field("Longitudine", "geo.longitude", { type: "number", step: "any", min: -180, max: 180 })}</div>` +
        field("Etichetta del luogo (facoltativa)", "geo.query", { placeholder: "Sede di Milano" }) +
        `<div class="note">Suggerimento: coordinate da Google Maps, tasto destro sul punto → “Che cosa c'è qui”.</div>`;
    case "event":
      return field("Titolo", "event.title") +
        field("Luogo", "event.location") +
        `<label class="toggle"><span class="label">Tutto il giorno</span>
          <span class="switch"><input type="checkbox" data-field="event.allDay" ${state.content.event.allDay ? "checked" : ""}><span></span></span></label>` +
        `<div class="field"><label>${state.content.event.allDay ? "Data" : "Inizio"}</label><input type="${state.content.event.allDay ? "date" : "datetime-local"}" data-field="event.start" value="${escapeHtml(state.content.event.start)}"></div>` +
        `<div class="field"><label>${state.content.event.allDay ? "Data finale (facoltativa)" : "Fine"}</label><input type="${state.content.event.allDay ? "date" : "datetime-local"}" data-field="event.end" value="${escapeHtml(state.content.event.end)}"></div>` +
        field("Link (facoltativo)", "event.url", { type: "url", placeholder: "https://…" }) +
        field("Descrizione", "event.description", { type: "textarea" });
    case "social":
      return `<div class="field"><label>Piattaforma</label>
          <select data-field="social.network">
            ${[["instagram", "Instagram"], ["facebook", "Facebook"], ["x", "X / Twitter"], ["tiktok", "TikTok"], ["linkedin", "LinkedIn"], ["youtube", "YouTube"], ["github", "GitHub"], ["telegram", "Telegram"], ["whatsapp", "WhatsApp"], ["threads", "Threads"], ["pinterest", "Pinterest"], ["snapchat", "Snapchat"], ["spotify", "Spotify"], ["twitch", "Twitch"], ["discord", "Discord"], ["behance", "Behance"], ["dribbble", "Dribbble"]]
              .map(([v, l]) => `<option value="${v}" ${state.content.social.network === v ? "selected" : ""}>${l}</option>`).join("")}
          </select></div>` +
        field("Account o link", "social.handle", { placeholder: "@nomeutente oppure https://…" }) +
        `<div class="note">Puoi incollare anche il link completo al profilo: verrà usato così com'è.</div>`;
    case "crypto":
      return `<div class="field"><label>Valuta</label>
          <select data-field="crypto.coin">
            ${[["bitcoin", "Bitcoin (BTC)"], ["ethereum", "Ethereum (ETH)"], ["litecoin", "Litecoin (LTC)"], ["dogecoin", "Dogecoin (DOGE)"], ["monero", "Monero (XMR)"]]
              .map(([v, l]) => `<option value="${v}" ${state.content.crypto.coin === v ? "selected" : ""}>${l}</option>`).join("")}
          </select></div>` +
        field("Indirizzo del portafoglio", "crypto.address", { placeholder: "bc1… oppure 0x…" }) +
        field("Importo (facoltativo)", "crypto.amount", { placeholder: "0.001" }) +
        field("Etichetta (facoltativa)", "crypto.label", { placeholder: "Donazione" }) +
        field("Messaggio (facoltativo)", "crypto.message", { placeholder: "Grazie!" }) +
        `<div class="note">Compatibile con i wallet che leggono gli URI <b>bitcoin:</b>, <b>ethereum:</b> e simili.</div>`;
    case "whatsapp":
      return field("Numero WhatsApp", "whatsapp.number", { type: "tel", placeholder: "+39 333 123 4567" }) +
        field("Messaggio precompilato (facoltativo)", "whatsapp.message", { type: "textarea", placeholder: "Ciao! Vorrei informazioni…" }) +
        `<div class="note">Serve il numero in formato internazionale, senza spazi. Il QR apre la chat su WhatsApp.</div>`;
    case "payment":
      return field("Beneficiario", "payment.name", { placeholder: "Mario Rossi" }) +
        field("IBAN", "payment.iban", { placeholder: "IT60 X054 2811 1010 0000 0123 456" }) +
        field("BIC / SWIFT (facoltativo)", "payment.bic", { placeholder: "UNCRITMM" }) +
        field("Importo in euro (facoltativo)", "payment.amount", { placeholder: "25,00" }) +
        field("Causale (facoltativo)", "payment.reference", { placeholder: "Cena di gruppo" }) +
        field("Informazioni aggiuntive (facoltativo)", "payment.information") +
        `<div class="note">Standard <b>EPC QR</b> (SEPA): leggibile dalle app bancarie europee. Verifica sempre i dati prima di stampare.</div>`;
  }
  return "";
}

function renderTypeList() {
  $("#typeList").innerHTML = TYPES.map(([id, label]) =>
    `<button type="button" class="type-item ${state.content.type === id ? "active" : ""}" data-type="${id}">
      <svg viewBox="0 0 24 24">${ICONS[id] || ""}</svg><span>${label}</span>
    </button>`).join("");
  TR_DOM();
}

function renderForm() {
  $("#form").innerHTML = formHTML();
  TR_DOM();
}

/* ---------------- Inspector ---------------- */

const QUICK_STYLES = [  { name: "Classico", swatch: ["#111111", "#FFFFFF"], patch: { moduleShape: "square", moduleGap: 0.08, moduleRadius: 0.35, eyeFrame: "square", eyeBall: "square", fg: "#111111", bg: "#FFFFFF", useEyeColors: false, transparent: false, gradient: { enabled: false }, bgGradient: { enabled: false } } },
  { name: "Minimal", swatch: ["#000000", "#F8FAFC"], patch: { moduleShape: "square", moduleGap: 0.04, moduleRadius: 0, eyeFrame: "square", eyeBall: "square", fg: "#000000", bg: "#FFFFFF", useEyeColors: false, transparent: false, gradient: { enabled: false }, bgGradient: { enabled: false } } },
  { name: "Morbido", swatch: ["#0F172A", "#A5B4FC"], patch: { moduleShape: "rounded", moduleGap: 0.12, moduleRadius: 0.5, eyeFrame: "rounded", eyeBall: "circle", fg: "#0F172A", bg: "#F8FAFC", useEyeColors: true, eyeOuter: "#1E293B", eyeInner: "#6366F1", transparent: false, gradient: { enabled: false }, bgGradient: { enabled: false } } },
  { name: "Oceano", swatch: ["#0EA5E9", "#1E3A8A"], patch: { moduleShape: "dot", moduleGap: 0.1, eyeFrame: "circle", eyeBall: "circle", fg: "#0369A1", bg: "#F0F9FF", useEyeColors: true, eyeOuter: "#0C4A6E", eyeInner: "#0EA5E9", transparent: false, dither: true, gradient: { enabled: true, type: "linear", angle: 60, stops: [{ offset: 0, color: "#0369A1" }, { offset: 1, color: "#1E3A8A" }] }, bgGradient: { enabled: false } } },
  { name: "Viola", swatch: ["#7C3AED", "#DB2777"], patch: { moduleShape: "classy", moduleGap: 0.06, moduleRadius: 0.4, eyeFrame: "leaf", eyeBall: "rounded", fg: "#6D28D9", bg: "#FAF5FF", useEyeColors: true, eyeOuter: "#4C1D95", eyeInner: "#DB2777", transparent: false, gradient: { enabled: true, type: "linear", angle: 45, stops: [{ offset: 0, color: "#7C3AED" }, { offset: 0.55, color: "#C026D3" }, { offset: 1, color: "#DB2777" }] }, bgGradient: { enabled: false } } },
  { name: "Oro", swatch: ["#B45309", "#FBBF24"], patch: { moduleShape: "diamond", moduleGap: 0.08, eyeFrame: "squircle", eyeBall: "squircle", fg: "#92400E", bg: "#FFFBEB", useEyeColors: true, eyeOuter: "#78350F", eyeInner: "#D97706", transparent: false, gradient: { enabled: true, type: "linear", angle: 55, stops: [{ offset: 0, color: "#78350F" }, { offset: 1, color: "#D97706" }] }, bgGradient: { enabled: true, type: "linear", angle: 90, stops: [{ offset: 0, color: "#FFFBEB" }, { offset: 1, color: "#FEF3C7" }] } } },
  { name: "Menta", swatch: ["#059669", "#34D399"], patch: { moduleShape: "hexagon", moduleGap: 0.06, eyeFrame: "shield", eyeBall: "rounded", fg: "#047857", bg: "#F0FDF4", useEyeColors: true, eyeOuter: "#065F46", eyeInner: "#10B981", transparent: false, gradient: { enabled: true, type: "linear", angle: 40, stops: [{ offset: 0, color: "#047857" }, { offset: 1, color: "#10B981" }] }, bgGradient: { enabled: false } } },
  { name: "Neon", swatch: ["#06B6D4", "#A855F7"], patch: { moduleShape: "star", moduleGap: 0.08, eyeFrame: "circle", eyeBall: "circle", fg: "#0891B2", bg: "#FFFFFF", useEyeColors: true, eyeOuter: "#0E7490", eyeInner: "#7C3AED", transparent: false, dither: true, gradient: { enabled: true, type: "radial", angle: 45, stops: [{ offset: 0, color: "#06B6D4" }, { offset: 1, color: "#A855F7" }] }, bgGradient: { enabled: true, type: "linear", angle: 90, stops: [{ offset: 0, color: "#ECFEFF" }, { offset: 1, color: "#F5F3FF" }] } } },
  { name: "Anelli", swatch: ["#B45309", "#FDE68A"], patch: { moduleShape: "squircle", moduleGap: 0.06, eyeFrame: "squircle", eyeBall: "circle", fg: "#92400E", bg: "#FFFBEB", useEyeColors: true, eyeOuter: "#78350F", eyeInner: "#F59E0B", transparent: false, dither: true, gradient: { enabled: true, type: "repeating-radial", angle: 0, repeat: 3, stops: [{ offset: 0, color: "#B45309" }, { offset: 0.5, color: "#F59E0B" }, { offset: 1, color: "#FDE68A" }] }, bgGradient: { enabled: false } } },
];

const TEMPLATES = [
  {
    id: "biglietto",
    name: "Biglietto da visita",
    hint: "vCard con nome, ruolo e contatti",
    swatch: ["#111827", "#6B7280"],
    content: { type: "vcard", card: { firstName: "Mario", lastName: "Rossi", org: "Studio Rossi", title: "Consulente", phone: "+39 333 123 4567", email: "mario@esempio.it", website: "https://esempio.it", city: "Milano", country: "Italia" } },
    style: { moduleShape: "square", moduleGap: 0.06, fg: "#111827", bg: "#FFFFFF", eyeFrame: "rounded", eyeBall: "rounded", useEyeColors: false },
  },
  {
    id: "wifi",
    name: "Wi-Fi ospiti",
    hint: "Rete e password sempre a portata",
    swatch: ["#0F766E", "#99F6E4"],
    content: { type: "wifi", wifi: { ssid: "Ospiti", password: "benvenuti", security: "WPA", hidden: false } },
    style: { moduleShape: "dot", moduleGap: 0.08, fg: "#0F766E", bg: "#F0FDFA", eyeFrame: "circle", eyeBall: "circle", useEyeColors: true, eyeOuter: "#115E59", eyeInner: "#14B8A6" },
  },
  {
    id: "menu",
    name: "Menu digitale",
    hint: "Link al menu con cornice",
    swatch: ["#9A3412", "#FDBA74"],
    content: { type: "url", url: "https://esempio.it/menu" },
    style: { moduleShape: "classy", moduleGap: 0.06, moduleRadius: 0.4, fg: "#7C2D12", bg: "#FFFBEB", eyeFrame: "leaf", eyeBall: "rounded", frame: { enabled: true, text: "Menu", subtitle: "Inquadra per aprire", background: "#FFFBEB", textColor: "#7C2D12", height: 2.8 } },
  },
  {
    id: "evento",
    name: "Invito evento",
    hint: "Calendario con data e luogo",
    swatch: ["#6D28D9", "#DB2777"],
    content: { type: "event", event: { title: "Serata di lancio", location: "Milano", description: "Ti aspettiamo!", start: "2026-12-12T19:00", end: "2026-12-12T23:00", allDay: false, url: "https://esempio.it/evento" } },
    style: { moduleShape: "diamond", moduleGap: 0.07, fg: "#4C1D95", bg: "#FAF5FF", eyeFrame: "shield", eyeBall: "squircle", useEyeColors: true, eyeOuter: "#5B21B6", eyeInner: "#DB2777", gradient: { enabled: true, type: "linear", angle: 45, stops: [{ offset: 0, color: "#6D28D9" }, { offset: 1, color: "#DB2777" }] } },
  },
  {
    id: "pagamento",
    name: "Paga con QR",
    hint: "Bonifico SEPA con IBAN e importo",
    swatch: ["#047857", "#6EE7B7"],
    content: { type: "payment", payment: { name: "Mario Rossi", iban: "IT60X0542811101000000123456", amount: "25,00", reference: "Pagamento" } },
    style: { moduleShape: "squircle", moduleGap: 0.04, fg: "#065F46", bg: "#ECFDF5", eyeFrame: "squircle", eyeBall: "circle", useEyeColors: true, eyeOuter: "#047857", eyeInner: "#10B981", canvasShape: "rounded", canvasRadius: 0.08, border: { enabled: true, width: 0.4, color: "#6EE7B7" }, frame: { enabled: true, text: "Paga qui", subtitle: "Bonifico istantaneo", background: "#ECFDF5", textColor: "#065F46", height: 2.6 } },
  },
  {
    id: "social",
    name: "Profilo social",
    hint: "Instagram con stile neon",
    swatch: ["#06B6D4", "#A855F7"],
    content: { type: "social", social: { network: "instagram", handle: "qrcody" } },
    style: { moduleShape: "star", moduleGap: 0.08, fg: "#0891B2", bg: "#FFFFFF", eyeFrame: "circle", eyeBall: "circle", useEyeColors: true, eyeOuter: "#0E7490", eyeInner: "#7C3AED", gradient: { enabled: true, type: "radial", angle: 45, stops: [{ offset: 0, color: "#06B6D4" }, { offset: 1, color: "#A855F7" }] } },
  },
  {
    id: "whatsapp",
    name: "Chat WhatsApp",
    hint: "Messaggio precompilato",
    swatch: ["#15803D", "#86EFAC"],
    content: { type: "whatsapp", whatsapp: { number: "+39 333 123 4567", message: "Ciao! Vorrei informazioni." } },
    style: { moduleShape: "rounded", moduleGap: 0.06, moduleRadius: 0.45, fg: "#166534", bg: "#F0FDF4", eyeFrame: "rounded", eyeBall: "circle", useEyeColors: true, eyeOuter: "#15803D", eyeInner: "#22C55E" },
  },
  {
    id: "volantino",
    name: "Volantino",
    hint: "Grande, colorato, con sottotitolo",
    swatch: ["#B91C1C", "#FBBF24"],
    content: { type: "url", url: "https://esempio.it/offerta" },
    style: { moduleShape: "hexagon", moduleGap: 0.05, fg: "#7F1D1D", bg: "#FFFBEB", eyeFrame: "extra", eyeBall: "extra", useEyeColors: true, eyeOuter: "#991B1B", eyeInner: "#D97706", canvasShape: "arch", border: { enabled: true, width: 0.5, color: "#FBBF24" }, frame: { enabled: true, text: "Offerta", subtitle: "Scansiona ora", background: "#FFFBEB", textColor: "#7F1D1D", height: 3, font: "sans", align: "center" } },
  },
];

function mergeContent(patch) {
  const next = clone(DEFAULT_CONTENT);
  for (const [key, value] of Object.entries(patch || {})) {
    if (value && typeof value === "object" && !Array.isArray(value)) {
      next[key] = Object.assign(clone(DEFAULT_CONTENT[key] || {}), clone(value));
    } else {
      next[key] = value;
    }
  }
  return next;
}

function openTemplatesModal() {
  const cards = TEMPLATES.map((t) => `
    <button type="button" class="template-card" data-template="${t.id}">
      <span class="template-swatch" style="background:linear-gradient(135deg, ${t.swatch[0]}, ${t.swatch[1]})"></span>
      <strong>${escapeHtml(t.name)}</strong>
      <span>${escapeHtml(t.hint)}</span>
    </button>`).join("");
  showModal(`<h3>Modelli pronti</h3>
    <p class="sub">Parti da un modello: contenuto e stile vengono compilati, poi puoi modificarli.</p>
    <div class="modal-label">Pronti all'uso</div>
    <div class="template-grid">${cards}</div>
    <div id="industrySection"></div>
    <div class="modal-actions"><button class="btn ghost" data-act="cancel">Chiudi</button></div>`);
  $("#modal [data-act=cancel]").onclick = closeModal;
  $$("#modal [data-template]").forEach((btn) => {
    btn.onclick = () => applyTemplate(btn.dataset.template);
  });
  // I modelli di settore arrivano dal motore: li aggiungiamo appena pronti,
  // senza bloccare l'apertura della finestra.
  (async () => {
    let industry = [];
    try { industry = (await call("IndustryTemplates")) || []; } catch (_) { return; }
    const section = $("#industrySection");
    if (!section || !industry.length) return;
    section.innerHTML = `<div class="modal-label">Per settore</div><div class="template-grid">${industry.map((t) => `
      <button type="button" class="template-card" data-industry="${escapeHtml(t.id)}">
        <span class="template-swatch" style="background:linear-gradient(135deg, ${escapeHtml((t.swatch && t.swatch[0]) || "#111")}, ${escapeHtml((t.swatch && t.swatch[1]) || "#555")})"></span>
        <strong>${escapeHtml(t.name)}</strong>
        <span>${escapeHtml(t.hint)}</span>
      </button>`).join("")}</div>`;
    $$("#industrySection [data-industry]").forEach((btn) => {
      btn.onclick = () => applyIndustryTemplate(industry.find((x) => x.id === btn.dataset.industry));
    });
  })();
}

function applyIndustryTemplate(t) {
  if (!t) return;
  state.content = mergeContent(t.content);
  state.style = mergeStyle(t.style);
  state.name = T(t.name);
  $("#projectName").value = state.name;
  renderTypeList();
  renderForm();
  renderInspector();
  markDirty();
  closeModal();
  doRender();
  pushHistory(true);
  toast(`Modello “${t.name}” applicato`);
}

function applyTemplate(id) {
  const t = TEMPLATES.find((x) => x.id === id);
  if (!t) return;
  state.content = mergeContent(t.content);
  state.style = mergeStyle(t.style);
  state.name = T(t.name);
  $("#projectName").value = state.name;
  renderTypeList();
  renderForm();
  renderInspector();
  markDirty();
  closeModal();
  doRender();
  pushHistory(true);
  toast(`Modello “${t.name}” applicato`);
}

function gradientEditor(prefix) {
  const g = getPath(state.style, prefix);
  const stops = g.stops.map((s, i) => `
    <div class="stop-row">
      <input type="color" data-style="${prefix}.stops.${i}.color" data-role="picker" value="${s.color}" aria-label="Colore ${i + 1}">
      <input type="text" class="stop-hex" data-style="${prefix}.stops.${i}.color" data-role="hex" value="${s.color}" spellcheck="false" aria-label="Colore ${i + 1} esadecimale">
      <input type="range" min="0" max="1" step="0.01" data-style="${prefix}.stops.${i}.offset" value="${s.offset}" title="Posizione ${fmt(s.offset)}">
      <button type="button" class="stop-x" data-grad-remove="${prefix}:${i}" title="Rimuovi questo colore">×</button>
    </div>`).join("");
  return `<div class="stops">${stops}</div>
    <button type="button" class="btn tiny" data-grad-add="${prefix}" ${g.stops.length >= 5 ? "disabled" : ""}>+ Aggiungi colore</button>`;
}

function quickStylesHTML() {
  return `<div class="quick-grid">${QUICK_STYLES.map((q, i) =>
    `<button type="button" class="quick-chip" data-quick="${i}" title="Applica lo stile ${q.name}">
      <span class="quick-dot" style="background:linear-gradient(135deg, ${q.swatch[0]}, ${q.swatch[1]})"></span>${q.name}
    </button>`).join("")}</div>`;
}

function inspectorHTML() {
  const s = state.style;
  const modules =
    `<div class="control"><div class="label"><span>Forma dei moduli</span></div>
      ${seg("moduleShape", [["square", "Quadrato", "square"], ["rounded", "Arrot.", "rounded"], ["dot", "Punti", "dot"], ["classy", "Classy", "classy"], ["diamond", "Diamante", "diamond"], ["star", "Stella", "star"], ["plus", "Più", "plus"], ["triangle", "Triangolo", "triangle"], ["hexagon", "Esagono", "hexagon"], ["squircle", "Squircle", "rounded"], ["cross", "Croce", "plus"], ["octagon", "Ottagono", "hexagon"], ["notch", "Tacca", "square"], ["burst", "Raggio", "star"], ["leaf", "Foglia", "leaf"], ["shield", "Scudo", "shield"], ["cut", "Taglio", "square"], ["extra", "Extra", "rounded"]], s.moduleShape)}
    </div>` +
    range("moduleGap", "Spazio tra i moduli", 0, 0.3, 0.01, s.moduleGap, "") +
    range("moduleRadius", "Arrotondamento", 0, 0.5, 0.01, s.moduleRadius, "") +
    range("moduleScale", "Dimensione dei moduli", 0.55, 1, 0.01, s.moduleScale, "") +
    range("moduleJitter", "Irregolarità artistica", 0, 0.2, 0.01, s.moduleJitter, "") +
    range("moduleRotation", "Rotazione dei moduli", 0, 345, 15, s.moduleRotation, "°") +
    toggle("connected", "Unisci i moduli vicini", s.connected) +
    `<div class="note">La rotazione si applica a <b>più</b>, <b>esagono</b>, <b>croce</b> e <b>diamante</b>. L'irregolarità è deterministica: il QR resta sempre lo stesso.</div>`;

  const eyes =
    `<div class="control"><div class="label"><span>Cornice dell'occhio</span></div>
      ${seg("eyeFrame", [["square", "Quadrato", "square"], ["rounded", "Arrot.", "rounded"], ["circle", "Cerchio", "circle"], ["leaf", "Foglia", "leaf"], ["shield", "Scudo", "shield"], ["squircle", "Squircle", "rounded"], ["cut", "Taglio", "square"], ["extra", "Extra", "rounded"]], s.eyeFrame)}
    </div>
    <div class="control"><div class="label"><span>Pupilla</span></div>
      ${seg("eyeBall", [["square", "Quadrato", "square"], ["rounded", "Arrot.", "rounded"], ["circle", "Cerchio", "circle"], ["leaf", "Foglia", "leaf"], ["shield", "Scudo", "shield"], ["squircle", "Squircle", "rounded"], ["cut", "Taglio", "square"], ["extra", "Extra", "rounded"]], s.eyeBall)}
    </div>` +
    toggle("useEyeColors", "Colori separati per gli occhi", s.useEyeColors) +
    (s.useEyeColors ? color("eyeOuter", "Cornice occhi", s.eyeOuter) + color("eyeInner", "Pupilla occhi", s.eyeInner) : "") +
    range("eyeThickness", "Spessore cornice", 0.9, 1.1, 0.05, s.eyeThickness, " moduli") +
    range("eyeRotation", "Rotazione degli occhi", 0, 270, 90, s.eyeRotation, "°");

  const colors =
    color("fg", "Colore moduli", s.fg) +
    color("bg", "Sfondo", s.bg) +
    `<button type="button" class="btn tiny" data-action="swap-colors">Inverti moduli e sfondo</button>` +
    toggle("transparent", "Sfondo trasparente (PNG/SVG)", s.transparent) +
    toggle("gradient.enabled", "Gradiente dei moduli", s.gradient.enabled) +
    (s.gradient.enabled
      ? select("gradient.type", "Tipo", [["linear", "Lineare"], ["radial", "Radiale"], ["conic", "Conico"], ["repeating-linear", "Lineare ripetuto"], ["repeating-radial", "Radiale ripetuto"]], s.gradient.type) +
        (s.gradient.type === "linear" || s.gradient.type === "conic" ? range("gradient.angle", "Angolo", 0, 360, 1, s.gradient.angle, "°") : "") +
        (s.gradient.type.startsWith("repeating") ? range("gradient.repeat", "Ripetizioni", 1, 16, 1, s.gradient.repeat || 1, "×") : "") +
        gradientEditor("gradient")
      : "") +
    toggle("bgGradient.enabled", "Gradiente di sfondo", s.bgGradient.enabled) +
    (s.bgGradient.enabled
      ? select("bgGradient.type", "Tipo sfondo", [["linear", "Lineare"], ["radial", "Radiale"], ["conic", "Conico"], ["repeating-linear", "Lineare ripetuto"], ["repeating-radial", "Radiale ripetuto"]], s.bgGradient.type) +
        (s.bgGradient.type === "linear" || s.bgGradient.type === "conic" ? range("bgGradient.angle", "Angolo sfondo", 0, 360, 1, s.bgGradient.angle, "°") : "") +
        (s.bgGradient.type.startsWith("repeating") ? range("bgGradient.repeat", "Ripetizioni sfondo", 1, 16, 1, s.bgGradient.repeat || 1, "×") : "") +
        gradientEditor("bgGradient")
      : "") +
    `<div class="control" style="margin-top:6px"><div class="label"><span>Motivo di sfondo</span></div>
      ${seg("pattern.type", [["none", "Nessuno", ""], ["dots", "Punti", "dot"], ["grid", "Griglia", ""], ["diagonal", "Righe", ""], ["waves", "Onde", ""], ["hex", "Esagoni", "hexagon"], ["scanlines", "Linee", ""]], s.pattern.type)}
    </div>` +
    (s.pattern.type !== "none"
      ? color("pattern.color", "Colore motivo", s.pattern.color) +
        range("pattern.opacity", "Opacità motivo", 0.05, 0.8, 0.05, s.pattern.opacity, "") +
        range("pattern.scale", "Densità motivo", 0.5, 3, 0.1, s.pattern.scale, "×")
      : "") +
    `<div class="control" style="margin-top:6px"><div class="label"><span>Forma della scheda</span></div>
      ${seg("canvasShape", [["square", "Rettangolo", ""], ["rounded", "Arrot.", "rounded"], ["circle", "Cerchio", "circle"], ["squircle", "Squircle", "rounded"], ["arch", "Arco", ""], ["ticket", "Biglietto", ""], ["hexagon", "Esagono", "hexagon"]], s.canvasShape)}
    </div>` +
    (s.canvasShape === "rounded" ? range("canvasRadius", "Angoli della scheda", 0.01, 0.5, 0.01, s.canvasRadius, "") : "") +
    (s.canvasShape !== "square"
      ? toggle("border.enabled", "Bordo della scheda", s.border.enabled) +
        (s.border.enabled
          ? range("border.width", "Spessore bordo", 0.1, 3, 0.1, s.border.width, " moduli") +
            color("border.color", "Colore bordo", s.border.color) +
            toggle("border.dashed", "Bordo tratteggiato", s.border.dashed)
          : "")
      : "") +
    toggle("shadow.enabled", "Ombra esterna", s.shadow.enabled) +
    (s.shadow.enabled
      ? color("shadow.color", "Colore ombra", s.shadow.color) +
        range("shadow.opacity", "Opacità ombra", 0, 0.7, 0.01, s.shadow.opacity, "") +
        range("shadow.blur", "Sfocatura", 0, 6, 0.1, s.shadow.blur, "") +
        range("shadow.offsetY", "Scostamento verticale", -4, 4, 0.1, s.shadow.offsetY, "")
      : "");

  const logo =
    `<div class="logo-drop" id="logoDrop">
      ${s.logo.data ? `<img class="logo-thumb" src="${s.logo.data}" alt="Logo">` : `<div class="logo-thumb" style="display:grid;place-items:center;color:var(--faint);font-size:18px">＋</div>`}
      <div class="meta"><strong>${s.logo.data ? "Cambia logo" : "Carica un logo"}</strong><span>PNG, JPG, GIF o WebP · max 2 MB</span></div>
    </div>` +
    (s.logo.data ? `<button type="button" class="btn tiny" data-action="palette-logo" style="margin-bottom:6px">Palette dal logo</button>` : "") +
    (s.logo.data
      ? range("logo.scale", "Dimensione", 0.05, 0.35, 0.01, s.logo.scale, "") +
        range("logo.padding", "Margine", 0, 0.5, 0.01, s.logo.padding, "") +
        `<div class="control"><div class="label"><span>Forma del logo</span></div>
          ${seg("logo.shape", [["square", "Quadrato", "square"], ["rounded", "Arrot.", "rounded"], ["circle", "Cerchio", "circle"]], s.logo.shape)}
        </div>` +
        (s.logo.shape === "rounded" ? range("logo.radius", "Arrotondamento", 0, 0.5, 0.01, s.logo.radius, "") : "") +
        range("logo.opacity", "Opacità", 0.2, 1, 0.01, s.logo.opacity, "") +
        range("logo.ringWidth", "Spessore bordo", 0, 0.25, 0.01, s.logo.ringWidth, "") +
        (s.logo.ringWidth > 0 ? color("logo.ringColor", "Colore bordo", s.logo.ringColor) : "") +
        toggle("logo.useBackground", "Sfondo dietro al logo", s.logo.useBackground) +
        (s.logo.useBackground ? color("logo.background", "Colore sfondo logo", s.logo.background) : "") +
        `<button type="button" class="btn tiny danger" id="btnLogoRemove">Rimuovi logo</button>`
      : "") +
    `<div class="note">Con un logo grande QRcody passa automaticamente alla correzione <b>H</b>.</div>`;

  const creative = toggle("pixel.enabled", "Motore creativo", s.pixel.enabled) +
    `<div class="note">Texture, effetti, maschere e variazioni deterministiche. Con il motore attivo l'anteprima usa il raster: l'SVG incorpora la stessa immagine per garantire parità assoluta.</div>` +
    (s.pixel.enabled ? toggle("pixel.safeMode", "Protezione leggibilità", s.pixel.safeMode) +
      `<div class="note">Limita automaticamente texture, effetti e variazioni ai valori che i lettori reali tollerano meglio.</div>` : "") +
    (s.pixel.enabled
      ? `<div class="control"><div class="label"><span>Texture sui moduli</span></div>
          ${seg("pixel.texture.type", [["none", "Nessuna", ""], ["noise", "Rumore", ""], ["dots", "Punti", "dot"], ["stripes", "Righe", ""], ["checker", "Scacchi", ""], ["grid", "Griglia", ""], ["halftone", "Halftone", "dot"], ["waves", "Onde", ""], ["bricks", "Mattoni", ""], ["scanlines", "Linee", ""], ["speckle", "Puntinato", ""], ["rings", "Anelli", "dot"], ["image", "Immagine", ""]], s.pixel.texture.type)}
        </div>` +
        `<button type="button" class="btn tiny" id="btnTextureGallery" style="margin:0 0 6px">Preset texture…</button>` +
        (s.pixel.texture.type !== "none"
          ? color("pixel.texture.color", "Colore texture", s.pixel.texture.color) +
            range("pixel.texture.opacity", "Opacità texture", 0.02, 1, 0.01, s.pixel.texture.opacity, "") +
            range("pixel.texture.scale", "Scala texture", 0.25, 8, 0.05, s.pixel.texture.scale, "×") +
            select("pixel.texture.blend", "Fusione", [["over", "Normale"], ["multiply", "Moltiplica"], ["screen", "Scherma"], ["overlay", "Sovrapponi"], ["softlight", "Luce soffusa"]], s.pixel.texture.blend) +
            (s.pixel.texture.type === "image"
              ? `<div class="logo-drop" id="pixelTextureDrop">
                  ${s.pixel.texture.data ? `<img class="logo-thumb" src="${s.pixel.texture.data}" alt="Texture">` : `<div class="logo-thumb" style="display:grid;place-items:center;color:var(--faint);font-size:18px">＋</div>`}
                  <div class="meta"><strong>${s.pixel.texture.data ? "Cambia texture" : "Carica una texture"}</strong><span>L'immagine viene mappata sui moduli</span></div>
                </div>`
              : "")
          : "") +
        `<div class="control" style="margin-top:6px"><div class="label"><span>Effetto sui moduli</span></div>
          ${seg("pixel.effect.type", [["none", "Nessuno", ""], ["emboss", "Rilievo", ""], ["engrave", "Incisione", ""], ["bevel", "Smusso", ""], ["gloss", "Riflesso", ""], ["innerGlow", "Bagliore int.", ""], ["outerGlow", "Bagliore est.", ""], ["neon", "Neon", ""], ["innerShadow", "Ombra int.", ""], ["outline", "Contorno", ""], ["shadow", "Ombra", ""]], s.pixel.effect.type)}
        </div>` +
        `<button type="button" class="btn tiny" id="btnEffectGallery" style="margin:0 0 6px">Preset effetti…</button>` +
        (s.pixel.effect.type !== "none"
          ? color("pixel.effect.color", "Colore effetto", s.pixel.effect.color) +
            range("pixel.effect.strength", "Intensità", 0.05, 1, 0.01, s.pixel.effect.strength, "") +
            range("pixel.effect.radius", "Raggio", 0.01, 1, 0.01, s.pixel.effect.radius, "") +
            range("pixel.effect.angle", "Direzione luce", 0, 360, 5, s.pixel.effect.angle, "°")
          : "") +
        `<div class="control" style="margin-top:6px"><div class="label"><span>Forme alternative</span></div>
          <div class="pixel-chips">
            ${[["square", "Quadrato"], ["rounded", "Arrot."], ["dot", "Punti"], ["classy", "Classy"], ["diamond", "Diamante"], ["star", "Stella"], ["plus", "Più"], ["triangle", "Triangolo"], ["hexagon", "Esagono"], ["squircle", "Squircle"], ["cross", "Croce"], ["leaf", "Foglia"], ["shield", "Scudo"], ["cut", "Taglio"], ["extra", "Extra"], ["octagon", "Ottagono"], ["notch", "Tacca"], ["burst", "Raggio"]].map(([v, l]) =>
              `<button type="button" class="pixel-chip ${s.pixel.altShapes.includes(v) ? "active" : ""}" data-alt-shape="${v}">${l}</button>`).join("")}
          </div>
          <span class="hint" style="font-size:10.5px;color:var(--faint)">Le forme vengono assegnate in modo deterministico.</span>
        </div>` +
        range("pixel.shapeMix", "Mix di forme", 0, 1, 0.01, s.pixel.shapeMix, "") +
        range("pixel.colorJitter", "Variazione colore", 0, 1, 0.01, s.pixel.colorJitter, "") +
        range("pixel.scaleJitter", "Variazione dimensione", 0, 0.6, 0.01, s.pixel.scaleJitter, "") +
        range("pixel.rotationJitter", "Variazione rotazione", 0, 180, 1, s.pixel.rotationJitter, "°") +
        range("pixel.pixelate", "Pixelatura", 0, 12, 1, s.pixel.pixelate, " px") +
        range("pixel.contrast", "Contrasto locale", 0.5, 2, 0.01, s.pixel.contrast, "") +
        range("pixel.brightness", "Luminosità locale", -0.5, 0.5, 0.01, s.pixel.brightness, "") +
        `<div class="row" style="align-items:end;margin-top:6px">
          <div class="field" style="margin:0"><label>Seme deterministico</label><input type="number" data-style="pixel.seed" value="${s.pixel.seed}" min="1" step="1"></div>
          <button type="button" class="btn tiny" id="btnPixelSeed" style="margin-bottom:6px">Nuovo seme</button>
        </div>` +
        `<div class="control" style="margin-top:6px"><div class="label"><span>Maschera creativa</span></div>
          <div class="pixel-chips">
            <button type="button" class="btn tiny" id="btnMaskEditor">Apri editor maschera</button>
            <button type="button" class="btn tiny" id="btnMaskGallery">Galleria maschere…</button>
            <button type="button" class="btn tiny" id="pixelMaskDrop">Carica PNG…</button>
            ${s.pixel.mask ? `<button type="button" class="btn tiny danger" id="btnPixelMaskRemove">Rimuovi</button>` : ""}
          </div>
        </div>` +
        (s.pixel.mask
          ? `${seg("pixel.maskMode", [["cut", "Ritaglia", ""], ["paint", "Disegna", ""]], s.pixel.maskMode)}
             <img class="mask-thumb" src="${s.pixel.mask}" alt="Maschera creativa">
             ${range("pixel.maskScale", "Scala maschera", 0.25, 2, 0.01, s.pixel.maskScale, "×")}`
          : `<div class="note">La maschera è un PNG in scala di grigi: le aree scure ritagliano o disegnano i moduli.</div>`) +
        `<div class="control" style="margin-top:6px"><div class="label"><span>Moduli singoli</span></div>
          <div class="pixel-chips">
            <button type="button" class="btn tiny" id="btnModuleEditor">Editor moduli (${s.pixel.overrides.length})</button>
            ${s.pixel.overrides.length ? `<button type="button" class="btn tiny danger" id="btnOverridesClear">Svuota override</button>` : ""}
          </div>
          <span class="hint" style="font-size:10.5px;color:var(--faint)">Cambia forma, colore, scala, rotazione e opacità di ogni singolo modulo.</span>
        </div>`
      : "");

  const frame =
    toggle("frame.enabled", "Aggiungi cornice con testo", s.frame.enabled) +
    (s.frame.enabled
      ? `<div class="field"><label>Testo</label><input type="text" data-style="frame.text" value="${escapeHtml(s.frame.text)}" placeholder="SCANSIONAMI"></div>` +
        `<div class="field"><label>Sottotitolo (facoltativo)</label><input type="text" data-style="frame.subtitle" value="${escapeHtml(s.frame.subtitle)}" placeholder="qrcody.ciuffetto.dev"></div>` +
        select("frame.position", "Posizione", [["bottom", "Sotto il QR"], ["top", "Sopra il QR"]], s.frame.position) +
        select("frame.font", "Carattere", [["sans", "Lineare"], ["mono", "Monospazio"], ["italic", "Corsivo"]], s.frame.font) +
        select("frame.align", "Allineamento", [["left", "Sinistra"], ["center", "Centro"], ["right", "Destra"]], s.frame.align) +
        toggle("frame.uppercase", "Testo maiuscolo", s.frame.uppercase) +
        range("frame.height", "Altezza", 1.2, 6, 0.1, s.frame.height, "") +
        range("frame.fontScale", "Dimensione testo", 0.4, 1.6, 0.05, s.frame.fontScale, "×") +
        range("frame.letterSpacing", "Spaziatura lettere", 0, 0.3, 0.01, s.frame.letterSpacing, "") +
        range("frame.radius", "Angoli superiori", 0, 0.5, 0.01, s.frame.radius, "") +
        color("frame.textColor", "Colore testo", s.frame.textColor) +
        color("frame.background", "Sfondo cornice", s.frame.background)
      : "");

  return `
    <div class="preset-row">
      <select id="presetSelect"><option value="">Preset di stile…</option></select>
      <button class="btn tiny" id="btnPresetSave">Salva</button>
      <button class="btn tiny danger" id="btnPresetDelete">Elimina</button>
    </div>
    ${quickStylesHTML()}
    <div class="preset-row" style="margin-top:2px">
      <button type="button" class="btn tiny" data-action="reset-style">Ripristina stile predefinito</button>
      <button type="button" class="btn tiny" data-action="random-style">Sorprendimi</button>
    </div>
    <div class="preset-row" style="margin-top:2px">
      <button type="button" class="btn tiny" data-action="save-theme">Esporta tema…</button>
      <button type="button" class="btn tiny" data-action="load-theme">Importa tema…</button>
    </div>
    ${acc("modules", "Moduli", modules, true)}
    ${acc("eyes", "Occhi", eyes, false)}
    ${acc("colors", "Colori e gradienti", colors, false)}
    ${acc("pixel", "Motore creativo", creative, false)}
    ${acc("logo", "Logo", logo, false)}
    ${acc("frame", "Cornice", frame, false)}`;
}

function qualityHTML() {
  const s = state.style;
  return `
    <div class="control"><div class="label"><span>Correzione errori</span></div>
      ${seg("ecc", [["L", "L · 7%", ""], ["M", "M · 15%", ""], ["Q", "Q · 25%", ""], ["H", "H · 30%", ""]], s.ecc)}
      <span class="hint" style="font-size:10.5px;color:var(--faint)">Più alta = più resistente a graffi e logo, ma QR più denso.</span>
    </div>
    ${range("quietZone", "Zona di silenzio", 0, 8, 1, s.quietZone, " moduli")}
    ${toggle("transparent", "Sfondo trasparente", s.transparent)}
    ${toggle("dither", "Dithering sui gradienti", s.dither)}
    <div class="control">
      <div class="label"><span>Punteggio di leggibilità</span><span class="value" id="scoreValue">—</span></div>
      <div class="score-bar"><div id="scoreBar" style="width:0%"></div></div>
      <span class="hint" style="font-size:10.5px;color:var(--faint)">Considera contrasto, densità, logo, margini e personalizzazioni.</span>
    </div>
    ${range("exportSize", "Dimensione export PNG", 256, 4096, 64, state.exportSize, " px", "state")}
    <div class="row">
      <div class="field"><label>Larghezza di stampa (mm)</label><input type="number" data-state="exportMm" min="0" max="1000" step="1" value="${state.exportMm}" placeholder="0 = usa px"></div>
      <div class="field"><label>DPI</label><input type="number" data-state="exportDpi" min="72" max="1200" step="1" value="${state.exportDpi}"></div>
    </div>
    <div class="note">Con una larghezza in mm, PNG/JPG/TIFF vengono calcolati a partire dai DPI scelti.</div>
    <div class="control">
      ${toggle("exportVerify", "Verifica fotocamera prima dell'export", state.exportVerify, "state")}
      ${select("verifyLevel", "Severità della verifica", [["relaxed", "Permissiva"], ["normal", "Normale"], ["strict", "Rigorosa"]], state.verifyLevel, "state")}
      <button class="btn" id="btnSelfCheck" style="width:100%">Verifica da fotocamera</button>
      <div id="checkResult"></div>
      <button class="btn" id="btnMargins" style="width:100%;margin-top:6px">Analizza margine di sicurezza</button>
      <div id="marginsResult"></div>
      <button class="btn" id="btnEngineStats" style="width:100%;margin-top:6px">Motore grafico: tempi degli stage</button>
      <div id="engineResult"></div>
      <div class="row" style="margin-top:6px">
        <button class="btn" id="btnCameraSamples" style="flex:1">Cosa vede la fotocamera</button>
        <button class="btn" id="btnAutoFix" style="flex:1">Correggi e riverifica</button>
      </div>
      <button class="btn" id="btnSaveReport" style="width:100%;margin-top:6px">Salva report diagnostico…</button>
      <div id="samplesResult"></div>
      <div id="fixResult"></div>
      <div class="note" style="margin-top:6px">Simula 21 condizioni reali: nitido, smartphone, stampa, distanza, inclinazione, prospettiva, poca luce, movimento, lente sporca, riflessi, JPEG, schermo, luce calda, vignettatura, superficie curva, difetto di stampa, usura, screenshot, flash, rolling shutter e ostruzione. Devono passare i profili essenziali e il punteggio deve superare la soglia della severità scelta (65/100 in modalità normale). Con la verifica attiva, l'export si blocca se il codice non è leggibile.</div>
    </div>
    <div class="control" style="margin-top:4px"><div class="label"><span>PDF di stampa</span></div>
      ${seg("perPage", [["1", "1"], ["2", "2"], ["4", "4"], ["6", "6"], ["9", "9"], ["12", "12"], ["16", "16"], ["24", "24"]], state.pdf.perPage, "pdf")}
      <span class="hint" style="font-size:10.5px;color:var(--faint)">QR per pagina, con crop marks.</span>
    </div>
    ${toggle("vector", "PDF vettoriale quando possibile", state.pdf.vector, "pdf")}
    ${select("pageSize", "Formato pagina", [["A4", "A4"], ["A3", "A3"], ["A5", "A5"], ["Letter", "Letter"], ["Legal", "Legal"]], state.pdf.pageSize, "pdf")}
    ${toggle("label", "Didascalia sotto il QR", state.pdf.label, "pdf")}
    ${toggle("cropMarks", "Segni di taglio", state.pdf.cropMarks, "pdf")}
    <div class="note">Tutto viene calcolato sul tuo computer. Nessun dato lascia il dispositivo.</div>
    <div id="qualityWarnings"></div>`;
}

function renderInspector() {
  const open = new Set($$(".acc.open").map((a) => a.dataset.acc));
  $("#tabStyle").innerHTML = inspectorHTML();
  $("#tabQuality").innerHTML = qualityHTML();
  if (open.size) {
    $$(".acc").forEach((a) => a.classList.toggle("open", open.has(a.dataset.acc)));
  }
  syncInspector();
  loadPresets();
  TR_DOM();
}

/* ---------------- Sync controlli ---------------- */

function syncInspector() {
  $$("[data-style]").forEach((el) => {
    const value = getPath(state.style, el.dataset.style);
    if (value === undefined) return;
    if (el.type === "checkbox") el.checked = !!value;
    else el.value = value;
    if (el.type === "range") updateValueLabel(el.dataset.style, el.value);
  });
  $$("[data-state]").forEach((el) => {
    const v = getPath(state, el.dataset.state);
    if (el.type === "checkbox") el.checked = !!v;
    else el.value = v;
    if (el.type === "range") updateValueLabel(el.dataset.state, el.value);
  });
  $$("[data-pdf]").forEach((el) => {
    const v = getPath(state.pdf, el.dataset.pdf);
    if (el.type === "checkbox") el.checked = !!v;
    else el.value = v;
  });
  $$(".seg [data-value]").forEach((btn) => {
    const path = btn.dataset.style || btn.dataset.state || btn.dataset.pdf;
    const scope = btn.dataset.style ? state.style : btn.dataset.state ? state : state.pdf;
    const v = getPath(scope, path);
    btn.classList.toggle("active", String(v) === btn.dataset.value);
  });
}

function updateValueLabel(path, value) {
  const el = document.querySelector(`[data-for="${path}"]`);
  if (!el) return;
  const unit = el.textContent.replace(/^[\d.,-]+/, "");
  el.textContent = fmt(value) + unit;
}

/* ---------------- Rendering anteprima ---------------- */

let renderTimer = null;
let renderSeq = 0;

function scheduleRender() {
  clearTimeout(renderTimer);
  renderTimer = setTimeout(doRender, 70);
}

function applyZoom() {
  const svg = $("#preview svg");
  if (!svg) return;
  const mode = state.previewZoom || "fit";
  svg.style.width = "";
  svg.style.maxWidth = "";
  if (mode === "1") {
    const w = (state.lastRender && state.lastRender.width) || 1024;
    svg.style.width = w + "px";
    svg.style.maxWidth = "none";
  } else if (mode === "2") {
    const w = ((state.lastRender && state.lastRender.width) || 1024) * 2;
    svg.style.width = w + "px";
    svg.style.maxWidth = "none";
  } else if (mode === "print") {
    const dpi = Number(state.exportDpi) || 300;
    const mm = Number(state.exportMm) || ((Number(state.exportSize) || 1024) / dpi) * 25.4;
    svg.style.width = Math.round((mm / 25.4) * 96) + "px";
    svg.style.maxWidth = "none";
  }
}

async function doRender() {
  const seq = ++renderSeq;
  const t0 = performance.now();
  let res;
  try {
    res = await call("Render", { content: state.content, style: state.style, size: 1024 });
  } catch (e) {
    showRenderError(e.message);
    return;
  }
  if (seq !== renderSeq) return;
  const ms = Math.round(performance.now() - t0);

  if (res.error) {
    if (/vuoto|obbligatori/i.test(res.error)) {
      showEmptyState();
      return;
    }
    showRenderError(res.error);
    return;
  }
  state.lastRender = res;
  state.payload = res.payload;
  $("#preview").innerHTML = res.svg;
  applyZoom();
  $("#payload").textContent = res.payload;
  $("#payload").title = res.payload;
  $("#renderTime").textContent = `${ms} ms · ${res.width}×${res.height}`;

  const warnings = res.warnings || [];
  const hasError = warnings.some((w) => w.level === "error");
  const badges = [
    `<span class="badge">v${res.version} · ${res.modules} moduli</span>`,
    `<span class="badge">ECC ${res.ecc}</span>`,
  ];
  if (hasError) badges.push(`<span class="badge err">Non scansionabile</span>`);
  else if (warnings.length) badges.push(`<span class="badge warn">Attenzione</span>`);
  else badges.push(`<span class="badge ok">Scansionabile ✓</span>`);
  if (typeof res.score === "number") {
    const cls = res.score >= 80 ? "ok" : res.score >= 55 ? "warn" : "err";
    badges.push(`<span class="badge ${cls}">Leggibilità ${res.score}/100</span>`);
  }
  $("#stageBadges").innerHTML = badges.join("");

  const score = typeof res.score === "number" ? res.score : 0;
  const scoreValue = $("#scoreValue");
  if (scoreValue) scoreValue.textContent = score + "/100";
  const scoreBar = $("#scoreBar");
  if (scoreBar) {
    scoreBar.style.width = score + "%";
    scoreBar.style.background = score >= 80 ? "var(--ok, #16A34A)" : score >= 55 ? "var(--warn, #D97706)" : "var(--err, #DC2626)";
  }

  renderWarnings(warnings);
}

function showRenderError(msg) {
  $("#preview").innerHTML = `<div class="preview-empty">${escapeHtml(msg)}</div>`;
  $("#stageBadges").innerHTML = `<span class="badge err">Errore</span>`;
  $("#payload").textContent = "";
  $("#renderTime").textContent = "";
  renderWarnings([{ level: "error", message: msg }]);
}

function showEmptyState() {
  $("#preview").innerHTML = `<div class="preview-empty">Inserisci un contenuto per generare il QR</div>`;
  $("#stageBadges").innerHTML = "";
  $("#payload").textContent = "";
  $("#payload").title = "";
  $("#renderTime").textContent = "";
  state.lastRender = null;
  state.payload = "";
  renderWarnings([]);
}

function renderWarnings(warnings) {
  const box = $("#qualityWarnings");
  if (!box) return;
  if (!warnings || !warnings.length) {
    box.innerHTML = `<div class="note ok" style="margin-top:10px">Nessun problema rilevato.</div>`;
    return;
  }
  box.innerHTML = warnings.map((w) =>
    `<div class="note ${w.level === "error" ? "err" : w.level === "warn" ? "warn" : ""}" style="margin-top:8px">${escapeHtml(w.message)}</div>`
  ).join("");
}

/* ---------------- Toolbar ---------------- */

function bindToolbar() {
  $("#btnNew").onclick = async () => {
    if (state.dirty && !(await confirmModal("Ci sono modifiche non salvate. Creare un nuovo progetto?", "Crea nuovo"))) return;
    resetProject();
    toast("Nuovo progetto");
  };
  $("#btnSave").onclick = saveProject;
  $("#btnTemplates").onclick = openTemplatesModal;
  $("#btnBrand").onclick = openBrandModal;
  $("#btnCompare").onclick = openCompareModal;
  $("#btnUndo").onclick = undo;
  $("#btnRedo").onclick = redo;
  $("#btnOpen").onclick = (e) => { e.stopPropagation(); toggleMenu("#openMenu"); };
  $("#btnExport").onclick = (e) => { e.stopPropagation(); toggleMenu("#exportMenu"); };
  $("#btnBatch").onclick = openBatchModal;
  const zoom = $("#previewZoom");
  if (zoom) {
    zoom.value = state.previewZoom;
    zoom.onchange = () => { state.previewZoom = zoom.value; applyZoom(); };
  }
  const copyImage = $("#btnCopyImage");
  if (copyImage) copyImage.onclick = async () => {
    copyImage.disabled = true;
    try {
      const res = await call("CopyImage", { content: state.content, style: state.style, size: 1024 });
      if (res && res.error) toast(res.error, "err");
      else toast("PNG copiato negli appunti");
    } catch (e) { toast(e.message, "err"); }
    copyImage.disabled = false;
  };
  $("#btnCopyPayload").onclick = () => {
    if (!state.payload) return toast("Nessun contenuto da copiare", "err");
    call("CopyText", state.payload);
    toast("Contenuto copiato");
  };
  $("#btnTheme").onclick = () => {
    document.body.classList.toggle("dark");
    localStorage.setItem("qrcody-theme", document.body.classList.contains("dark") ? "dark" : "light");
  };
  $("#projectName").oninput = (e) => {
    state.name = e.target.value;
    markDirty();
    pushHistory();
  };

  $("#exportMenu").innerHTML = `
    <button class="menu-item" data-format="png">PNG <span class="hint">immagine</span></button>
    <button class="menu-item" data-format="svg">SVG <span class="hint">vettoriale</span></button>
    <button class="menu-item" data-format="jpg">JPEG <span class="hint">foto/stampa</span></button>
    <button class="menu-item" data-format="tiff">TIFF <span class="hint">stampa pro</span></button>
    <div class="menu-sep"></div>
    <button class="menu-item" data-format="pdf">PDF <span class="hint">stampa</span></button>
    <div class="menu-sep"></div>
    <button class="menu-item" id="menuCopySvg">Copia SVG <span class="hint">appunti</span></button>`;
  $$("#exportMenu [data-format]").forEach((btn) => {
    btn.onclick = () => { closeMenus(); exportAs(btn.dataset.format); };
  });
  $("#menuCopySvg").onclick = () => {
    closeMenus();
    if (!state.lastRender) return toast("Nessun QR da copiare", "err");
    call("CopyText", state.lastRender.svg);
    toast("SVG copiato negli appunti");
  };

  document.addEventListener("click", (e) => {
    if (!e.target.closest(".menu-wrap")) closeMenus();
  });

  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") {
      closeMenus();
      const cancel = $("#modal [data-act=cancel]");
      if (cancel) cancel.click();
      return;
    }
    const mod = e.metaKey || e.ctrlKey;
    if (!mod) return;
    const typing = /^(INPUT|TEXTAREA|SELECT)$/.test((document.activeElement && document.activeElement.tagName) || "");
    if (e.key.toLowerCase() === "z" && !typing) {
      e.preventDefault();
      if (e.shiftKey) redo(); else undo();
      return;
    }
    if (e.key.toLowerCase() === "y" && !typing) { e.preventDefault(); redo(); return; }
    if (e.key.toLowerCase() === "k") { e.preventDefault(); openCommandPalette(); return; }
    if (e.key.toLowerCase() === "s") { e.preventDefault(); saveProject(); }
    if (e.key.toLowerCase() === "e") { e.preventDefault(); exportAs("png"); }
    if (e.key.toLowerCase() === "n") { e.preventDefault(); $("#btnNew").click(); }
  });
}

function toggleMenu(sel) {
  const m = $(sel);
  const wasOpen = m.classList.contains("open");
  closeMenus();
  if (!wasOpen) {
    m.classList.add("open");
    if (sel === "#openMenu") loadRecentsMenu();
  }
}
function closeMenus() { $$(".menu").forEach((m) => m.classList.remove("open")); }

async function loadRecentsMenu() {
  const menu = $("#openMenu");
  let recents = [];
  try { recents = (await call("ListRecents")) || []; } catch (_) {}
  menu.innerHTML = `<button class="menu-item" data-action="open">Apri file… <span class="hint">⌘O</span></button>` +
    (recents.length ? `<div class="menu-sep"></div><div class="menu-label">Recenti</div>` +
      recents.slice(0, 8).map((r) => `<button class="menu-item" data-recent="${escapeHtml(r.path)}"><span class="no-i18n">${escapeHtml(r.name)}</span><span class="hint">${escapeHtml(r.path.split(/[\\/]/).pop())}</span></button>`).join("") : "") +
    `<div class="menu-sep"></div>
     <button class="menu-item" data-action="import-pkg">Importa pacchetto… <span class="hint">.qrcodypack</span></button>
     <button class="menu-item" data-action="export-pkg">Esporta pacchetto… <span class="hint">progetto + preset + marchi</span></button>`;
  $("[data-action=open]", menu).onclick = async () => {
    closeMenus();
    await openProject("");
  };
  $("[data-action=export-pkg]", menu).onclick = async () => {
    closeMenus();
    await exportPackage();
  };
  $("[data-action=import-pkg]", menu).onclick = async () => {
    closeMenus();
    await importPackage();
  };
  $$("[data-recent]", menu).forEach((btn) => {
    btn.onclick = async () => {
      closeMenus();
      await openProject(btn.dataset.recent);
    };
  });
}

/* ---------------- Azioni progetto ---------------- */

function resetProject() {
  clearAutosave();
  state.name = DEFAULT_NAME();
  state.path = "";
  state.content = clone(DEFAULT_CONTENT);
  state.style = clone(DEFAULT_STYLE);
  state.exportSize = 1024;
  state.payload = "";
  $("#projectName").value = state.name;
  markDirty(false);
  renderTypeList();
  renderForm();
  renderInspector();
  doRender();
  resetHistory();
}

async function saveProject() {
  try {
    const res = await call("SaveProject", {
      name: state.name,
      content: state.content,
      style: state.style,
      path: state.path,
    });
    if (res.error) return toast(res.error, "err");
    if (!res.path) return;
    state.path = res.path;
    if (res.project) state.name = res.project.name;
    $("#projectName").value = state.name;
    markDirty(false);
    clearAutosave();
    toast("Progetto salvato");
  } catch (e) { toast(e.message, "err"); }
}

async function openProject(path) {
  try {
    const res = await call("OpenProject", path || "");
    if (res.error) return toast(res.error, "err");
    if (!res.project) return;
    state.name = res.project.name || DEFAULT_NAME();
    state.path = res.path;
    state.content = Object.assign(clone(DEFAULT_CONTENT), res.project.content);
    state.style = mergeStyle(res.project.style);
    $("#projectName").value = state.name;
    markDirty(false);
    renderTypeList();
    renderForm();
    renderInspector();
    doRender();
    resetHistory();
    toast("Progetto aperto");
  } catch (e) { toast(e.message, "err"); }
}

async function exportAs(format) {
  try {
    if (!state.exportVerify) {
      const problems = ((state.lastRender && state.lastRender.warnings) || []).filter((w) => w.level === "error");
      if (problems.length) {
        const ok = await confirmModal(
          `Il codice non è scansionabile: ${problems.map((w) => w.message).join("; ")}. Vuoi esportare comunque?`,
          "Esporta comunque"
        );
        if (!ok) return;
      }
    }
    const runExport = (force) => call("Export", {
      content: state.content,
      style: state.style,
      format,
      path: "",
      size: state.exportSize,
      millimeters: Number(state.exportMm) || 0,
      dpi: Number(state.exportDpi) || 300,
      pdf: state.pdf,
      name: state.name,
      verify: !!state.exportVerify,
      verifyLevel: state.verifyLevel,
      force: !!force,
    });
    let res = await runExport(false);
    if (res && res.blocked) {
      const details = [res.summary, ...(res.warnings || [])].filter(Boolean).join(" · ");
      const ok = await confirmModal(
        `Il codice non supera la verifica fotocamera (${res.score}/100${res.grade ? ", grado " + res.grade : ""}). ${details} Vuoi esportare comunque?`,
        "Esporta comunque"
      );
      if (!ok) {
        toast("Export annullato: il codice non è leggibile", "err");
        return;
      }
      res = await runExport(true);
    }
    if (res.error) return toast(res.error, "err");
    if (res.cancelled) return;
    toast(`Esportato: ${res.path.split(/[\\/]/).pop()} (${Math.round(res.bytes / 1024)} KB)`);
    if (res.advice && res.advice.length) {
      setTimeout(() => toast(res.advice[0], "warn"), 2800);
    }
  } catch (e) { toast(e.message, "err"); }
}

/* ---------------- Preset ---------------- */

async function loadPresets() {
  const sel = $("#presetSelect");
  if (!sel) return;
  let list = [];
  try { list = (await call("ListPresets")) || []; } catch (_) {}
  sel.innerHTML = `<option value="">Preset di stile…</option>` +
    list.map((p) => `<option value="${escapeHtml(p.name)}" class="no-i18n">${escapeHtml(p.name)}</option>`).join("");
}

async function savePreset() {
  const name = await promptModal("Salva preset di stile", "Nome del preset", "");
  if (!name) return;
  try {
    await call("SavePreset", name, state.style);
    await loadPresets();
    toast(`Preset “${name}” salvato`);
  } catch (e) { toast(e.message, "err"); }
}

async function applyPreset(name) {
  if (!name) return;
  const list = (await call("ListPresets")) || [];
  const found = list.find((p) => p.name === name);
  if (!found) return;
  state.style = mergeStyle(found.style);
  renderInspector();
  markDirty();
  scheduleRender();
  pushHistory(true);
  toast(`Preset “${name}” applicato`);
}

async function deletePreset() {
  const sel = $("#presetSelect");
  const name = sel.value;
  if (!name) return toast("Seleziona un preset da eliminare", "err");
  if (!(await confirmModal(`Eliminare il preset “${name}”?`, "Elimina"))) return;
  await call("DeletePreset", name);
  await loadPresets();
  toast("Preset eliminato");
}

/* ---------------- Brand kit ---------------- */

const BRAND_MODULE_SHAPES = [["square", "Quadrato"], ["rounded", "Arrotondato"], ["dot", "Punti"], ["classy", "Classy"], ["diamond", "Diamante"], ["hexagon", "Esagono"], ["squircle", "Squircle"], ["leaf", "Foglia"], ["shield", "Scudo"]];
const BRAND_EYE_SHAPES = [["square", "Quadrato"], ["rounded", "Arrotondato"], ["circle", "Cerchio"], ["leaf", "Foglia"], ["shield", "Scudo"], ["squircle", "Squircle"]];
const BRAND_FONTS = [["sans", "Lineare"], ["mono", "Monospazio"], ["italic", "Corsivo"]];

function optionsHTML(pairs, current) {
  return pairs.map(([v, l]) => `<option value="${v}" ${String(current) === String(v) ? "selected" : ""}>${l}</option>`).join("");
}

async function openBrandModal() {
  let kits = [];
  try { kits = (await call("ListBrandKits")) || []; } catch (_) {}
  const list = kits.length
    ? kits.map((k) => `
      <div class="brand-row">
        <span class="brand-swatch" style="background:linear-gradient(135deg, ${escapeHtml(k.primary || "#111827")}, ${escapeHtml(k.secondary || k.primary || "#111827")})"></span>
        <div class="brand-meta"><strong class="no-i18n">${escapeHtml(k.name)}</strong><span>${escapeHtml(k.moduleShape || "square")} · ${escapeHtml(k.font || "sans")}</span></div>
        <div class="brand-actions">
          <button class="btn tiny" data-brand-apply="${escapeHtml(k.name)}">Applica</button>
          <button class="btn tiny danger" data-brand-del="${escapeHtml(k.name)}">Elimina</button>
        </div>
      </div>`).join("")
    : `<p class="sub">Nessun marchio salvato. Creane uno qui sotto o salva lo stile corrente.</p>`;
  const s = state.style;
  const secondary = (s.gradient.stops && s.gradient.stops[1] && s.gradient.stops[1].color) || s.fg;
  showModal(`
    <h3>Brand kit</h3>
    <p class="sub">Salva colori, logo e forme del marchio e riapplicali a qualsiasi codice in un clic.</p>
    <div class="brand-list">${list}</div>
    <div class="divider"></div>
    <div class="field"><label>Nome del marchio</label><input id="brandName" type="text" value="Nuovo marchio" spellcheck="false"></div>
    <div class="row">
      <div class="field"><label>Primario</label><input id="brandPrimary" type="color" value="${s.fg}"></div>
      <div class="field"><label>Secondario</label><input id="brandSecondary" type="color" value="${secondary}"></div>
      <div class="field"><label>Accento</label><input id="brandAccent" type="color" value="${s.eyeInner || s.fg}"></div>
      <div class="field"><label>Sfondo</label><input id="brandBackground" type="color" value="${s.bg}"></div>
    </div>
    <div class="row">
      <div class="field"><label>Forma moduli</label><select id="brandModuleShape">${optionsHTML(BRAND_MODULE_SHAPES, s.moduleShape)}</select></div>
      <div class="field"><label>Cornice occhi</label><select id="brandEyeFrame">${optionsHTML(BRAND_EYE_SHAPES, s.eyeFrame)}</select></div>
      <div class="field"><label>Pupilla</label><select id="brandEyeBall">${optionsHTML(BRAND_EYE_SHAPES, s.eyeBall)}</select></div>
      <div class="field"><label>Carattere</label><select id="brandFont">${optionsHTML(BRAND_FONTS, s.frame && s.frame.font)}</select></div>
    </div>
    <div class="modal-actions">
      <button class="btn ghost" data-act="cancel">Chiudi</button>
      <button class="btn" id="brandUseLogo">Includi logo corrente</button>
      <button class="btn primary" id="brandSave">Salva marchio</button>
    </div>`);
  $("#modal [data-act=cancel]").onclick = closeModal;
  let includeLogo = false;
  const logoBtn = $("#brandUseLogo");
  logoBtn.dataset.on = "0";
  const hasLogo = !!(s.logo && s.logo.data);
  if (!hasLogo) logoBtn.disabled = true;
  logoBtn.onclick = () => {
    includeLogo = !includeLogo;
    logoBtn.dataset.on = includeLogo ? "1" : "0";
    logoBtn.textContent = includeLogo ? "Logo incluso ✓" : "Includi logo corrente";
  };
  $$("#modal [data-brand-apply]").forEach((btn) => {
    btn.onclick = async () => {
      try {
        const style = await call("ApplyBrandKit", btn.dataset.brandApply, state.style);
        if (style) {
          state.style = mergeStyle(style);
          renderInspector();
          markDirty();
          scheduleRender();
          pushHistory(true);
          closeModal();
          toast(`Marchio “${btn.dataset.brandApply}” applicato`);
        }
      } catch (e) { toast(e.message, "err"); }
    };
  });
  $$("#modal [data-brand-del]").forEach((btn) => {
    btn.onclick = async () => {
      if (!(await confirmModal(`Eliminare il marchio “${btn.dataset.brandDel}”?`, "Elimina"))) return;
      try {
        await call("DeleteBrandKit", btn.dataset.brandDel);
        openBrandModal();
        toast("Marchio eliminato");
      } catch (e) { toast(e.message, "err"); }
    };
  });
  $("#brandSave").onclick = async () => {
    const name = ($("#brandName").value || "").trim();
    if (!name) return toast("Dai un nome al marchio", "err");
    const kit = {
      name,
      primary: $("#brandPrimary").value,
      secondary: $("#brandSecondary").value,
      accent: $("#brandAccent").value,
      background: $("#brandBackground").value,
      foreground: s.frame && s.frame.textColor ? s.frame.textColor : s.fg,
      font: $("#brandFont").value,
      logo: includeLogo && s.logo ? s.logo.data : "",
      moduleShape: $("#brandModuleShape").value,
      eyeFrame: $("#brandEyeFrame").value,
      eyeBall: $("#brandEyeBall").value,
      canvasShape: s.canvasShape || "square",
    };
    try {
      await call("SaveBrandKit", kit);
      openBrandModal();
      toast(`Marchio “${name}” salvato`);
    } catch (e) { toast(e.message, "err"); }
  };
}

/* ---------------- Confronto varianti ---------------- */

async function openCompareModal() {
  let presets = [];
  try { presets = (await call("ListPresets")) || []; } catch (_) {}
  const variants = [{ name: "Stile attuale", style: clone(state.style) }]
    .concat(QUICK_STYLES.map((q) => ({ name: q.name, style: mergeStyle(q.patch) })))
    .concat(presets.map((p) => ({ name: p.name, style: mergeStyle(p.style) })));
  window.__compareVariants = variants;
  const rows = variants.map((v, i) => `
    <label class="compare-pick">
      <input type="checkbox" data-cmp="${i}" ${i === 0 ? "checked" : ""}>
      <span>${escapeHtml(v.name)}</span>
    </label>`).join("");
  showModal(`
    <h3>Confronta varianti</h3>
    <p class="sub">Scegli da 1 a 4 varianti: vedrai anteprima, punteggio e verifica fotocamera affiancati.</p>
    <div class="compare-picks">${rows}</div>
    <div class="modal-actions">
      <button class="btn ghost" data-act="cancel">Chiudi</button>
      <button class="btn primary" id="cmpRun">Confronta</button>
    </div>
    <div id="cmpResults" class="compare-grid"></div>`);
  $("#modal [data-act=cancel]").onclick = closeModal;
  $("#cmpRun").onclick = async () => {
    const picked = $$("#modal [data-cmp]:checked").map((el) => Number(el.dataset.cmp)).slice(0, 4);
    if (!picked.length) return toast("Scegli almeno una variante", "err");
    const items = picked.map((i) => ({ name: variants[i].name, style: variants[i].style }));
    const box = $("#cmpResults");
    box.innerHTML = `<p class="sub">Verifica in corso…</p>`;
    try {
      const res = await call("Compare", { content: state.content, items, size: 640, verify: true, verifyLevel: state.verifyLevel });
      const results = (res && res.results) || [];
      box.innerHTML = results.map((r, idx) => {
        if (r.error) return `<div class="compare-card"><div class="compare-head"><strong>${escapeHtml(r.name)}</strong></div><p class="sub">${escapeHtml(r.error)}</p></div>`;
        const badge = r.ok ? `<span class="pill ok">${r.grade || "OK"}</span>` : `<span class="pill err">${r.grade || "!"}</span>`;
        return `<div class="compare-card">
          <div class="compare-head"><strong>${escapeHtml(r.name)}</strong>${badge}</div>
          <div class="compare-canvas">${r.svg || ""}</div>
          <div class="compare-foot"><span>${r.score}/100</span><button class="btn tiny" data-cmp-apply="${picked[idx]}">Usa questa</button></div>
        </div>`;
      }).join("");
      $$("#cmpResults [data-cmp-apply]").forEach((btn) => {
        btn.onclick = () => {
          const v = variants[Number(btn.dataset.cmpApply)];
          state.style = mergeStyle(v.style);
          renderInspector();
          markDirty();
          scheduleRender();
          pushHistory(true);
          closeModal();
          toast(`Variante “${v.name}” applicata`);
        };
      });
    } catch (e) { box.innerHTML = `<p class="sub">${escapeHtml(e.message)}</p>`; }
  };
}

/* ---------------- Pacchetti ---------------- */

async function exportPackage() {
  try {
    const res = await call("ExportPackage", { name: state.name, content: state.content, style: state.style, path: state.path });
    if (res && res.error) return toast(res.error, "err");
    if (!res || !res.path) return;
    toast(`Pacchetto esportato: ${res.path.split(/[\\/]/).pop()} · ${res.presets} preset, ${res.brandKits} marchi`);
  } catch (e) { toast(e.message, "err"); }
}

async function importPackage() {
  try {
    const res = await call("ImportPackage", "");
    if (res && res.error) return toast(res.error, "err");
    if (!res || !res.path) return;
    await loadPresets();
    toast(`Pacchetto importato: ${res.projects} progetti, ${res.presets} preset, ${res.brandKits} marchi`);
  } catch (e) { toast(e.message, "err"); }
}

/* ---------------- Dialoghi interni ---------------- */

function showModal(html) {
  const m = $("#modal");
  m.classList.remove("hidden");
  m.innerHTML = `<div class="modal-card">${html}</div>`;
  TR_DOM();
  return m;
}

function closeModal() {
  const m = $("#modal");
  m.classList.add("hidden");
  m.innerHTML = "";
  m.onclick = null;
}

function confirmModal(message, okLabel = "Conferma") {
  return new Promise((resolve) => {
    showModal(`<h3>${escapeHtml(message)}</h3>
      <div class="modal-actions">
        <button class="btn ghost" data-act="cancel">${escapeHtml("Annulla")}</button>
        <button class="btn primary" data-act="ok">${escapeHtml(okLabel)}</button>
      </div>`);
    const done = (v) => { closeModal(); resolve(v); };
    $("[data-act=cancel]").onclick = () => done(false);
    $("[data-act=ok]").onclick = () => done(true);
    $("#modal").onclick = (e) => { if (e.target.id === "modal") done(false); };
  });
}

function promptModal(title, label, value = "") {
  return new Promise((resolve) => {
    showModal(`<h3>${escapeHtml(title)}</h3>
      <div class="field" style="margin-top:14px"><label>${escapeHtml(label)}</label>
        <input type="text" id="promptInput" value="${escapeHtml(value)}">
      </div>
      <div class="modal-actions">
        <button class="btn ghost" data-act="cancel">${escapeHtml("Annulla")}</button>
        <button class="btn primary" data-act="ok">${escapeHtml("Salva")}</button>
      </div>`);
    const input = $("#promptInput");
    input.focus();
    input.select();
    const done = (v) => { closeModal(); resolve(v); };
    $("[data-act=cancel]").onclick = () => done(null);
    $("[data-act=ok]").onclick = () => done(input.value.trim() || null);
    input.onkeydown = (e) => {
      if (e.key === "Enter") done(input.value.trim() || null);
      if (e.key === "Escape") done(null);
    };
    $("#modal").onclick = (e) => { if (e.target.id === "modal") done(null); };
  });
}

/* ---------------- Tavolozza comandi ---------------- */

function commandList() {
  return [
    { label: "Nuovo progetto", hint: "⌘N", run: () => $("#btnNew").click() },
    { label: "Salva progetto", hint: "⌘S", run: saveProject },
    { label: "Modelli pronti", hint: "template", run: openTemplatesModal },
    { label: "Brand kit", hint: "colori e logo", run: openBrandModal },
    { label: "Confronta varianti", hint: "A/B", run: openCompareModal },
    { label: "Esporta pacchetto", hint: ".qrcodypack", run: exportPackage },
    { label: "Importa pacchetto", hint: ".qrcodypack", run: importPackage },
    { label: "Esporta PNG", hint: "immagine", run: () => exportAs("png") },
    { label: "Esporta SVG", hint: "vettoriale", run: () => exportAs("svg") },
    { label: "Esporta PDF", hint: "stampa", run: () => exportAs("pdf") },
    { label: "Esporta JPEG", hint: "foto", run: () => exportAs("jpg") },
    { label: "Generazione in batch", hint: "CSV", run: openBatchModal },
    { label: "Stile casuale", hint: "sorprendimi", run: randomStyle },
    { label: "Inverti i colori", hint: "moduli/sfondo", run: swapColors },
    { label: "Verifica scansionabilità", hint: "qualità", run: () => { const tab = $('.tab[data-tab="quality"]'); if (tab) tab.click(); selfCheck(); } },
    { label: "Tema chiaro/scuro", hint: "aspetto", run: () => $("#btnTheme").click() },
  ];
}

function openCommandPalette() {
  const commands = commandList();
  showModal(`<h3>Comandi</h3>
    <div class="field" style="margin-top:10px"><input type="text" id="cmdInput" placeholder="Cerca un comando…" autocomplete="off"></div>
    <div class="cmd-list" id="cmdList"></div>
    <div class="modal-actions"><button class="btn ghost" data-act="cancel">Chiudi</button></div>`);
  const input = $("#cmdInput");
  const list = $("#cmdList");
  let filtered = commands;
  const draw = () => {
    const current = filtered;
    list.innerHTML = current.map((c, i) => `<button type="button" class="cmd-item" data-cmd="${i}"><span>${escapeHtml(c.label)}</span><span class="hint">${escapeHtml(c.hint)}</span></button>`).join("") ||
      `<div class="note">Nessun comando trovato.</div>`;
    $$("#cmdList [data-cmd]").forEach((btn) => {
      btn.onclick = () => { closeModal(); current[Number(btn.dataset.cmd)].run(); };
    });
  };
  draw();
  input.focus();
  input.oninput = () => {
    const q = input.value.trim().toLowerCase();
    filtered = commands.filter((c) => c.label.toLowerCase().includes(q) || c.hint.toLowerCase().includes(q));
    draw();
  };
  input.onkeydown = (e) => {
    if (e.key === "Enter" && filtered.length) {
      const cmd = filtered[0];
      closeModal();
      cmd.run();
    }
    if (e.key === "Escape") closeModal();
  };
  $("#modal [data-act=cancel]").onclick = closeModal;
  $("#modal").onclick = (e) => { if (e.target.id === "modal") closeModal(); };
}

/* ---------------- Verifica ---------------- */

async function selfCheck() {
  const btn = $("#btnSelfCheck");
  const box = $("#checkResult");
  btn.disabled = true;
  btn.textContent = "Verifica in corso…";
  try {
    const res = await call("SelfCheck", { content: state.content, style: state.style, size: 640, verifyLevel: state.verifyLevel });
    const cam = res.camera;
    const score = typeof res.score === "number" ? res.score : 0;
    const scoreCls = score >= 80 ? "ok" : score >= 55 ? "warn" : "err";
    const camScore = cam && typeof cam.score === "number" ? cam.score : null;
    const camCls = camScore == null ? "warn" : camScore >= 80 ? "ok" : camScore >= 55 ? "warn" : "err";
    const passCount = cam && Array.isArray(cam.passes) ? cam.passes.filter((p) => p.ok).length : 0;
    const catLabels = { print: "Stampa", camera: "Fotocamera", position: "Inquadratura", environment: "Ambiente", display: "Schermo" };
    let html = `<div class="cam-result">
      <div class="cam-head">
        <span class="badge ${res.ok ? "ok" : "err"}">${res.ok ? "✓ Supera la verifica" : "✗ Verifica non superata"}</span>
        <span class="badge ${scoreCls}">Verifica ${score}/100</span>
        ${camScore == null ? "" : `<span class="badge ${camCls}">Fotocamera ${camScore}/100</span>`}
        ${cam && cam.grade ? `<span class="badge ${camCls}">Grado ${escapeHtml(cam.grade)}</span>` : ""}
        ${cam && Array.isArray(cam.passes) ? `<span class="badge">${passCount}/${cam.passes.length} profili</span>` : ""}
        <span class="kbd">${res.millis} ms</span>
      </div>`;
    if (cam && cam.categories) {
      html += `<div class="cam-passes">${Object.entries(cam.categories).map(([key, val]) =>
        `<span class="cam-pass ${val >= 80 ? "ok" : val >= 55 ? "" : "err"}" title="Punteggio per categoria">${escapeHtml(catLabels[key] || key)} ${val}%</span>`).join("")}</div>`;
    }
    if (cam && Array.isArray(cam.passes)) {
      html += `<div class="cam-passes">${cam.passes.map((p) =>
        `<span class="cam-pass ${p.ok ? "ok" : "err"}" title="${escapeHtml((p.essential ? "Essenziale · " : "") + "difficoltà " + (p.difficulty || 1) + "/5 · " + (p.error || p.text || "") + " · " + (p.millis || 0) + " ms")}">${p.ok ? "✓" : "✗"} ${escapeHtml(p.label)}${p.essential ? " ·" : ""}</span>`).join("")}</div>`;
    }
    if (cam && Array.isArray(cam.warnings) && cam.warnings.length) {
      html += `<ul class="cam-warnings">${cam.warnings.map((w) => `<li>${escapeHtml(w)}</li>`).join("")}</ul>`;
    } else if (!res.ok) {
      html += `<div class="note err">${escapeHtml(res.message || "Verifica fallita")}</div>`;
    } else {
      html += `<div class="note ok">Il codice è stato riletto da tutti i profili fotocamera.</div>`;
    }
    html += `</div>`;
    box.innerHTML = html;
  } catch (e) {
    box.innerHTML = `<div class="note err" style="margin-top:8px">${escapeHtml(e.message)}</div>`;
  } finally {
    btn.disabled = false;
    btn.textContent = "Verifica da fotocamera";
  }
}

async function cameraSamples() {
  const btn = $("#btnCameraSamples");
  const box = $("#samplesResult");
  if (!btn || !box) return;
  btn.disabled = true;
  btn.textContent = "Simulazione in corso…";
  try {
    const res = await call("CameraSamples", { content: state.content, style: state.style, size: 640, verifyLevel: state.verifyLevel });
    if (res.error) {
      box.innerHTML = `<div class="note err" style="margin-top:8px">${escapeHtml(res.error)}</div>`;
      return;
    }
    const samples = res.samples || [];
    const passed = samples.filter((s) => s.ok).length;
    box.innerHTML = `<div class="cam-result" style="margin-top:8px">
      <div class="cam-head">
        <span class="badge ${passed === samples.length ? "ok" : "warn"}">${passed}/${samples.length} profili leggono il codice</span>
        <span class="kbd">immagini simulate</span>
      </div>
      <div class="camera-grid">
        ${samples.map((s) => `<figure class="camera-card ${s.ok ? "ok" : "err"}" title="${escapeHtml((s.essential ? "Essenziale · " : "") + "difficoltà " + (s.difficulty || 1) + "/5 · " + (s.error || "letto con " + s.attempt) + " · " + (s.millis || 0) + " ms")}">
          ${s.dataUrl ? `<img src="${s.dataUrl}" alt="${escapeHtml(s.label)}" loading="lazy">` : ""}
          <figcaption><span>${s.ok ? "✓" : "✗"} ${escapeHtml(s.label)}</span><small>${escapeHtml(s.category || "")}${s.essential ? " · essenziale" : ""}</small></figcaption>
        </figure>`).join("")}
      </div>
      <div class="note">Sono le immagini degradate reali usate dal motore di verifica: aiutano a capire perché un profilo fallisce.</div>
    </div>`;
  } catch (e) {
    box.innerHTML = `<div class="note err" style="margin-top:8px">${escapeHtml(e.message)}</div>`;
  } finally {
    btn.disabled = false;
    btn.textContent = "Cosa vede la fotocamera";
  }
}

async function autoFix() {
  const btn = $("#btnAutoFix");
  const box = $("#fixResult");
  if (!btn || !box) return;
  btn.disabled = true;
  btn.textContent = "Correzione in corso…";
  try {
    const res = await call("AutoFix", { content: state.content, style: state.style, size: 640, verifyLevel: state.verifyLevel });
    if (!res || res.error) {
      box.innerHTML = `<div class="note err" style="margin-top:8px">${escapeHtml((res && res.error) || "Correzione non riuscita")}</div>`;
      return;
    }
    const changes = res.changes || [];
    if (!changes.length) {
      box.innerHTML = `<div class="note ok" style="margin-top:8px">Nessuna correzione necessaria: lo stile supera già la verifica.</div>`;
      return;
    }
    const html = `<div class="note ${res.ok ? "ok" : "err"}" style="margin-top:8px">
      <strong>${res.ok ? "Ora è leggibile" : "Non ancora leggibile"}</strong> · ${res.score}/100${res.grade ? " · grado " + escapeHtml(res.grade) : ""}
      <ul>${changes.map((c) => `<li>${escapeHtml(c)}</li>`).join("")}</ul>
    </div>`;
    pushHistory(true);
    state.style = res.style;
    markDirty();
    renderInspector();
    const target = $("#fixResult");
    if (target) target.innerHTML = html;
    scheduleRender();
    toast(res.ok ? "Stile corretto e riverificato" : "Correzioni applicate, ma il codice resta da rivedere", res.ok ? "" : "err");
  } catch (e) {
    box.innerHTML = `<div class="note err" style="margin-top:8px">${escapeHtml(e.message)}</div>`;
  } finally {
    btn.disabled = false;
    btn.textContent = "Correggi e riverifica";
  }
}

async function saveReport() {
  try {
    const res = await call("SaveDiagnostics", {
      content: state.content,
      style: state.style,
      format: "json",
      path: "",
      size: state.exportSize,
      millimeters: Number(state.exportMm) || 0,
      dpi: Number(state.exportDpi) || 300,
      pdf: state.pdf,
      name: state.name,
      verifyLevel: state.verifyLevel,
    });
    if (res.error) return toast(res.error, "err");
    if (res.cancelled) return;
    toast(`Report salvato: ${res.path.split(/[\\/]/).pop()}`);
  } catch (e) { toast(e.message, "err"); }
}

async function analyzeMargins() {
  const btn = $("#btnMargins");
  const box = $("#marginsResult");
  if (!btn || !box) return;
  btn.disabled = true;
  btn.textContent = "Analisi in corso…";
  try {
    const r = await call("Margins", state.content, state.style);
    if (!r || !r.ok) {
      const notes = (r && Array.isArray(r.notes) && r.notes.length) ? r.notes : ["Il codice non è leggibile con la degradazione di riferimento."];
      box.innerHTML = `<div class="cam-result">
        <div class="cam-head"><span class="badge err">✗ Nessun margine</span></div>
        <ul class="cam-warnings">${notes.map((n) => `<li>${escapeHtml(n)}</li>`).join("")}</ul>
      </div>`;
      return;
    }
    const shrinkCls = r.shrink >= 40 ? "ok" : r.shrink >= 20 ? "" : "err";
    const jpegCls = r.minJpeg >= 55 ? "ok" : r.minJpeg >= 35 ? "" : "err";
    box.innerHTML = `<div class="cam-result">
      <div class="cam-head">
        <span class="badge ok">✓ Margine misurato</span>
        <span class="badge ${shrinkCls}">Riduzione max ${r.shrink}%</span>
        <span class="badge ${jpegCls}">JPEG ≥ ${r.minJpeg}</span>
        <span class="kbd">${r.millis} ms</span>
      </div>
      <div class="cam-passes">
        <span class="cam-pass ok" title="Larghezza minima leggibile">Minimo ${r.minWidth} px · ${fmt(r.minModulePx)} px/modulo</span>
        <span class="cam-pass ok" title="Larghezza consigliata per un uso comodo">Consigliato ${r.comfortWidth} px</span>
        <span class="cam-pass ok" title="Stampa a 300 DPI">${fmt(r.comfortPrintMm)} mm a 300 DPI</span>
      </div>
      <ul class="cam-warnings">${(r.notes || []).map((n) => `<li>${escapeHtml(n)}</li>`).join("")}</ul>
    </div>`;
  } catch (e) {
    box.innerHTML = `<div class="note err" style="margin-top:8px">${escapeHtml(e.message)}</div>`;
  } finally {
    btn.disabled = false;
    btn.textContent = "Analizza margine di sicurezza";
  }
}

/* ---------------- Motore grafico ---------------- */

const ENGINE_STAGE_LABELS = {
  background: "Sfondo",
  pattern: "Motivo",
  modules: "Moduli",
  mask: "Maschera",
  eyes: "Occhi",
  logo: "Logo",
  frame: "Cornice",
  finish: "Finitura",
};

async function showEngineStats() {
  const btn = $("#btnEngineStats");
  const box = $("#engineResult");
  if (!btn || !box) return;
  btn.disabled = true;
  btn.textContent = "Misura in corso…";
  try {
    const size = Math.min(2048, Math.max(384, Number(state.exportSize) || 1024));
    const r = await call("EngineStats", { content: state.content, style: state.style, size });
    if (!r || r.error) {
      box.innerHTML = `<div class="note err" style="margin-top:8px">${escapeHtml((r && r.error) || "Misura non riuscita")}</div>`;
      return;
    }
    const stages = Array.isArray(r.stages) ? r.stages : [];
    const max = Math.max(0.001, ...stages.map((s) => Number(s.millis) || 0));
    const rows = stages.map((s) => {
      const ms = Number(s.millis) || 0;
      const pct = Math.max(2, Math.round((ms / max) * 100));
      const label = ENGINE_STAGE_LABELS[s.name] || s.name;
      return `<tr>
        <td>${escapeHtml(label)}</td>
        <td style="text-align:right;white-space:nowrap">${ms.toFixed(1)} ms</td>
        <td style="width:38%"><div style="height:6px;border-radius:3px;background:var(--accent,#2563eb);width:${pct}%;opacity:.85"></div></td>
      </tr>`;
    }).join("");
    const allocMb = (Number(r.allocBytes) || 0) / (1024 * 1024);
    const cacheTotal = (Number(r.cacheHits) || 0) + (Number(r.cacheMisses) || 0);
    const cacheRate = cacheTotal > 0 ? Math.round((Number(r.cacheHits) / cacheTotal) * 100) : 0;
    const warnings = Array.isArray(r.warnings) ? r.warnings : [];
    const warnHTML = warnings.length
      ? `<div class="note warn" style="margin-top:6px">${warnings.map((w) => escapeHtml(w)).join("<br>")}</div>`
      : "";
    box.innerHTML = `<div class="cam-result">
      <div class="cam-head">
        <span class="badge ok">Motore attivo</span>
        <span class="badge">${r.width}×${r.height} px</span>
        <span class="badge">Supersampling ${r.supersample}×</span>
        <span class="badge">${r.workers} core</span>
        <span class="badge">${r.tiles} tile</span>
        <span class="kbd">${Number(r.totalMillis).toFixed(1)} ms</span>
      </div>
      <table class="report-table"><thead><tr><th>Stage</th><th style="text-align:right">Tempo</th><th>Peso</th></tr></thead><tbody>${rows}</tbody></table>
      <div class="note" style="margin-top:6px">Render su ${r.modules} moduli. ${allocMb.toFixed(1)} MB allocati in ${Number(r.allocations).toLocaleString(LOCALE())} operazioni. Cache ${cacheRate}% (${r.cacheHits} hit, ${r.cacheMisses} miss). Il report è calcolato su richiesta: l'anteprima non viene rallentata.</div>
      ${warnHTML}
    </div>`;
  } catch (e) {
    box.innerHTML = `<div class="note err" style="margin-top:8px">${escapeHtml(e.message)}</div>`;
  } finally {
    btn.disabled = false;
    btn.textContent = "Motore grafico: tempi degli stage";
  }
}

/* ---------------- Galleria creativa ---------------- */

const MASK_PRESETS = [
  { id: "center", name: "Cerchio centrale", hint: "Libera il centro per un logo piccolo", draw: (ctx, n) => { ctx.beginPath(); ctx.arc(n / 2, n / 2, n * 0.13, 0, Math.PI * 2); ctx.fill(); } },
  { id: "diamond", name: "Rombo centrale", hint: "Area libera a diamante", draw: (ctx, n) => { ctx.beginPath(); ctx.moveTo(n / 2, n * 0.35); ctx.lineTo(n * 0.65, n / 2); ctx.lineTo(n / 2, n * 0.65); ctx.lineTo(n * 0.35, n / 2); ctx.closePath(); ctx.fill(); } },
  { id: "plate", name: "Piastrina", hint: "Rettangolo al centro", draw: (ctx, n) => { const s = n * 0.24; ctx.fillRect(n / 2 - s / 2, n / 2 - s / 2, s, s); } },
  { id: "ring", name: "Anello", hint: "Cornice circolare al centro", draw: (ctx, n) => { ctx.lineWidth = n * 0.045; ctx.beginPath(); ctx.arc(n / 2, n / 2, n * 0.2, 0, Math.PI * 2); ctx.stroke(); } },
  { id: "dots", name: "Puntinato", hint: "Micro-punti distribuiti", draw: (ctx, n) => { for (let y = 0; y < 6; y++) for (let x = 0; x < 6; x++) { ctx.beginPath(); ctx.arc(n * (0.28 + x * 0.088), n * (0.28 + y * 0.088), n * 0.012, 0, Math.PI * 2); ctx.fill(); } } },
  { id: "band", name: "Banda diagonale", hint: "Taglio diagonale solo al centro", draw: (ctx, n) => { ctx.save(); ctx.beginPath(); ctx.rect(n * 0.2, n * 0.2, n * 0.6, n * 0.6); ctx.clip(); ctx.translate(n / 2, n / 2); ctx.rotate(-Math.PI / 4); ctx.fillRect(-n, -n * 0.035, n * 2, n * 0.07); ctx.restore(); } },
  { id: "mesh", name: "Griglia sottile", hint: "Linee leggere al centro", draw: (ctx, n) => { ctx.lineWidth = n * 0.014; for (let i = 1; i < 6; i++) { const p = n * (0.2 + i * 0.1); ctx.beginPath(); ctx.moveTo(n * 0.2, p); ctx.lineTo(n * 0.8, p); ctx.moveTo(p, n * 0.2); ctx.lineTo(p, n * 0.8); ctx.stroke(); } } },
];

function maskPresetURL(preset) {
  const n = 128;
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = n;
  const ctx = canvas.getContext("2d");
  ctx.fillStyle = "#FFFFFF";
  ctx.fillRect(0, 0, n, n);
  ctx.fillStyle = "#000000";
  ctx.strokeStyle = "#000000";
  preset.draw(ctx, n);
  return canvas.toDataURL("image/png");
}

const TEXTURE_PRESETS = [
  { id: "none", name: "Nessuna", hint: "Rimuove la texture", patch: { type: "none" }, swatch: "linear-gradient(135deg, #1f2937, #111827)" },
  { id: "soft-dots", name: "Punti morbidi", hint: "Punti chiari, opacità 0.18", patch: { type: "dots", color: "#FFFFFF", opacity: 0.18, scale: 2.2, blend: "over" }, swatch: "radial-gradient(circle at 1px 1px, #e5e7eb 1px, transparent 1.4px) 0 0 / 7px 7px, #111827" },
  { id: "fine-noise", name: "Rumore fine", hint: "Granulosità leggera", patch: { type: "noise", color: "#FFFFFF", opacity: 0.14, scale: 1.2, blend: "over" }, swatch: "repeating-conic-gradient(#1f2937 0% 25%, #374151 0% 50%) 0 0 / 4px 4px" },
  { id: "stripes", name: "Righe diagonali", hint: "Righe sottili, opacità 0.16", patch: { type: "stripes", color: "#FFFFFF", opacity: 0.16, scale: 2.4, blend: "over" }, swatch: "repeating-linear-gradient(45deg, #e5e7eb 0 2px, #111827 2px 8px)" },
  { id: "checker", name: "Scacchi mini", hint: "Scacchiera discreta", patch: { type: "checker", color: "#FFFFFF", opacity: 0.15, scale: 1.8, blend: "over" }, swatch: "repeating-conic-gradient(#e5e7eb 0% 25%, #111827 0% 50%) 0 0 / 10px 10px" },
  { id: "halftone", name: "Halftone", hint: "Retino da stampa", patch: { type: "halftone", color: "#FFFFFF", opacity: 0.2, scale: 1.6, blend: "over" }, swatch: "radial-gradient(circle at 50% 50%, #e5e7eb 1.2px, transparent 1.6px) 0 0 / 5px 5px, #111827" },
  { id: "waves", name: "Onde", hint: "Onde regolari", patch: { type: "waves", color: "#FFFFFF", opacity: 0.16, scale: 1.6, blend: "over" }, swatch: "repeating-radial-gradient(circle at 0 50%, #e5e7eb 0 1px, #111827 1px 7px)" },
  { id: "scanlines", name: "Linee TV", hint: "Scanline sottili", patch: { type: "scanlines", color: "#FFFFFF", opacity: 0.14, scale: 1.4, blend: "over" }, swatch: "repeating-linear-gradient(0deg, #e5e7eb 0 1px, #111827 1px 5px)" },
  { id: "rings", name: "Anelli", hint: "Cerchi concentrici", patch: { type: "rings", color: "#FFFFFF", opacity: 0.14, scale: 1.4, blend: "over" }, swatch: "repeating-radial-gradient(circle at 50% 50%, #e5e7eb 0 1px, #111827 1px 6px)" },
];

const EFFECT_PRESETS = [
  { id: "none", name: "Nessuno", hint: "Rimuove l'effetto", patch: { type: "none" }, swatch: "linear-gradient(135deg, #1f2937, #111827)" },
  { id: "bevel-soft", name: "Smusso morbido", hint: "Rilievo delicato", patch: { type: "bevel", color: "#FFFFFF", strength: 0.32, radius: 0.12, angle: 135 }, swatch: "linear-gradient(135deg, #f8fafc, #94a3b8 45%, #1f2937 55%, #0f172a)" },
  { id: "engrave", name: "Incisione", hint: "Solco netto", patch: { type: "engrave", color: "#0B1220", strength: 0.3, radius: 0.1, angle: 135 }, swatch: "linear-gradient(135deg, #334155, #0f172a 48%, #f8fafc 50%, #1f2937 62%)" },
  { id: "gloss", name: "Riflesso", hint: "Luce speculare", patch: { type: "gloss", color: "#FFFFFF", strength: 0.4, radius: 0.2, angle: 135 }, swatch: "radial-gradient(circle at 32% 28%, #ffffff, #cbd5e1 22%, #1f2937 62%)" },
  { id: "neon", name: "Neon", hint: "Alone luminoso", patch: { type: "neon", color: "#22D3EE", strength: 0.3, radius: 0.18, angle: 135 }, swatch: "radial-gradient(circle at 50% 50%, #a5f3fc, #22d3ee 28%, #0f172a 70%)" },
  { id: "outline", name: "Contorno", hint: "Bordo attorno ai moduli", patch: { type: "outline", color: "#FFFFFF", strength: 0.34, radius: 0.12, angle: 135 }, swatch: "radial-gradient(circle at 50% 50%, #111827 52%, #e5e7eb 55%, #111827 60%)" },
  { id: "inner-glow", name: "Bagliore interno", hint: "Luce dentro i moduli", patch: { type: "innerGlow", color: "#93C5FD", strength: 0.28, radius: 0.16, angle: 135 }, swatch: "radial-gradient(circle at 50% 50%, #111827 30%, #93c5fd 72%, #1f2937)" },
  { id: "shadow-soft", name: "Ombra esterna", hint: "Stacco morbido", patch: { type: "shadow", color: "#000000", strength: 0.28, radius: 0.14, angle: 90 }, swatch: "radial-gradient(circle at 46% 42%, #e5e7eb 30%, #64748b 46%, #0f172a)" },
];

function gallerySwatch(patch) {
  if (!patch || !patch.type || patch.type === "none") return "linear-gradient(135deg, #1f2937, #111827)";
  const color = patch.color || "#FFFFFF";
  const alpha = Math.max(0.12, Math.min(1, patch.opacity || patch.strength || 0.3));
  if (patch.type === "neon" || patch.type === "glow") return `radial-gradient(circle at 50% 50%, ${color}, #0f172a 72%)`;
  return `repeating-linear-gradient(45deg, ${color} 0 2px, #111827 2px 9px)`;
}

const USER_CREATIVE_PRESETS = "qrcody-pixel-presets";

function loadUserCreativePresets() {
  try {
    const data = JSON.parse(localStorage.getItem(USER_CREATIVE_PRESETS) || "{}");
    return { masks: data.masks || [], textures: data.textures || [], effects: data.effects || [] };
  } catch (_) {
    return { masks: [], textures: [], effects: [] };
  }
}

function storeUserCreativePresets(data) {
  try { localStorage.setItem(USER_CREATIVE_PRESETS, JSON.stringify(data)); } catch (_) {}
}

function openCreativeGallery(initial = "masks") {
  let current = initial;
  const tabs = [["masks", "Maschere"], ["textures", "Texture"], ["effects", "Effetti"]];

  const apply = (kind, id) => {
    if (id.startsWith("user:")) {
      const index = Number(id.slice(5));
      const item = loadUserCreativePresets()[kind][index];
      if (!item) return;
      if (kind === "masks") {
        state.style.pixel.mask = item.mask;
        state.style.pixel.maskMode = "cut";
      } else if (kind === "textures") {
        Object.assign(state.style.pixel.texture, item.patch);
      } else {
        Object.assign(state.style.pixel.effect, item.patch);
      }
      state.style.pixel.enabled = true;
      done(`Preset “${item.name}” applicato`);
      return;
    }
    if (kind === "masks") {
      const preset = MASK_PRESETS.find((p) => p.id === id);
      if (!preset) return;
      state.style.pixel.mask = maskPresetURL(preset);
      state.style.pixel.maskMode = "cut";
      state.style.pixel.enabled = true;
      done(`Maschera “${preset.name}” applicata`);
      return;
    }
    const list = kind === "textures" ? TEXTURE_PRESETS : EFFECT_PRESETS;
    const preset = list.find((p) => p.id === id);
    if (!preset) return;
    if (kind === "textures") Object.assign(state.style.pixel.texture, preset.patch);
    else Object.assign(state.style.pixel.effect, preset.patch);
    state.style.pixel.enabled = true;
    done(`${kind === "textures" ? "Texture" : "Effetto"} “${preset.name}” applicato`);
  };

  const saveCurrent = (kind, name) => {
    const clean = (name || "").trim();
    if (!clean) return toast("Dai un nome al preset", "err");
    const data = loadUserCreativePresets();
    const list = data[kind] || [];
    if (kind === "masks") {
      if (!state.style.pixel.mask) return toast("Nessuna maschera da salvare: caricane una o usane una della galleria", "err");
      list.push({ name: clean, mask: state.style.pixel.mask });
    } else if (kind === "textures") {
      list.push({ name: clean, patch: clone(state.style.pixel.texture) });
    } else {
      list.push({ name: clean, patch: clone(state.style.pixel.effect) });
    }
    data[kind] = list.slice(-20);
    storeUserCreativePresets(data);
    toast(`Preset “${clean}” salvato`);
    render();
  };

  const removePreset = (kind, index) => {
    const data = loadUserCreativePresets();
    if (!data[kind] || !data[kind][index]) return;
    const [removed] = data[kind].splice(index, 1);
    storeUserCreativePresets(data);
    toast(`Preset “${removed.name}” eliminato`);
    render();
  };

  const done = (message) => {
    closeModal();
    renderInspector();
    markDirty();
    scheduleRender();
    pushHistory(true);
    toast(message);
  };

  const render = () => {
    let cards = "";
    if (current === "masks") {
      cards = MASK_PRESETS.map((p) => `<button type="button" class="gallery-card" data-gallery-kind="masks" data-gallery-id="${p.id}">
        <img class="gallery-mask" src="${maskPresetURL(p)}" alt="${escapeHtml(p.name)}">
        <strong>${escapeHtml(p.name)}</strong>
        <span>${escapeHtml(p.hint)}</span>
      </button>`).join("");
    } else if (current === "textures") {
      cards = TEXTURE_PRESETS.map((p) => `<button type="button" class="gallery-card" data-gallery-kind="textures" data-gallery-id="${p.id}">
        <span class="gallery-swatch" style="background:${p.swatch}"></span>
        <strong>${escapeHtml(p.name)}</strong>
        <span>${escapeHtml(p.hint)}</span>
      </button>`).join("");
    } else {
      cards = EFFECT_PRESETS.map((p) => `<button type="button" class="gallery-card" data-gallery-kind="effects" data-gallery-id="${p.id}">
        <span class="gallery-swatch" style="background:${p.swatch}"></span>
        <strong>${escapeHtml(p.name)}</strong>
        <span>${escapeHtml(p.hint)}</span>
      </button>`).join("");
    }
    const mine = loadUserCreativePresets()[current] || [];
    const userCards = mine.map((p, i) => `<div class="gallery-card user">
        <button type="button" class="gallery-apply" data-gallery-kind="${current}" data-gallery-id="user:${i}" title="Applica ${escapeHtml(p.name)}">
          ${p.mask ? `<img class="gallery-mask" src="${p.mask}" alt="${escapeHtml(p.name)}">` : `<span class="gallery-swatch" style="background:${gallerySwatch(p.patch)}"></span>`}
          <strong>${escapeHtml(p.name)}</strong>
          <span>Il tuo preset</span>
        </button>
        <button type="button" class="gallery-del" data-gallery-del="${i}" title="Elimina preset" aria-label="Elimina ${escapeHtml(p.name)}">×</button>
      </div>`).join("");
    const label = { masks: "maschera", textures: "texture", effects: "effetto" }[current];
    showModal(`<h3>Galleria creativa</h3>
      <p class="sub">Preset pronti per texture, effetti e maschere. Le maschere ritagliano solo la zona centrale, lontano dai pattern di allineamento.</p>
      <div class="gallery-tabs">${tabs.map(([value, label]) =>
        `<button type="button" class="btn tiny ${value === current ? "primary" : ""}" data-gallery-tab="${value}">${label}</button>`).join("")}</div>
      <div class="gallery-grid">${cards}</div>
      ${mine.length ? `<div class="gallery-label">I tuoi preset</div><div class="gallery-grid">${userCards}</div>` : ""}
      <div class="gallery-save">
        <input id="galleryPresetName" placeholder="Nome del nuovo preset" maxlength="40">
        <button type="button" class="btn tiny primary" id="gallerySave">Salva ${label} attuale</button>
      </div>
      <div class="note">Dopo l'applicazione, controlla sempre il risultato con la verifica da fotocamera.</div>
      <div class="modal-actions"><button class="btn ghost" data-act="cancel">Chiudi</button></div>`);
    $("#modal .modal-card").classList.add("wide");
    $$("[data-gallery-tab]").forEach((b) => { b.onclick = () => { current = b.dataset.galleryTab; render(); }; });
    $$("[data-gallery-kind]").forEach((b) => { b.onclick = () => apply(b.dataset.galleryKind, b.dataset.galleryId); });
    $$("[data-gallery-del]").forEach((b) => { b.onclick = (e) => { e.stopPropagation(); removePreset(current, Number(b.dataset.galleryDel)); }; });
    $("#gallerySave").onclick = () => saveCurrent(current, $("#galleryPresetName").value);
    $("[data-act=cancel]").onclick = closeModal;
    $("#modal").onclick = (e) => { if (e.target.id === "modal") closeModal(); };
  };

  render();
}

/* ---------------- Batch ---------------- */

let batchTimer = null;

function openBatchModal() {
  const modal = $("#modal");
  modal.classList.remove("hidden");
  modal.innerHTML = `<div class="modal-card">
    <h3>Generazione in batch</h3>
    <p class="sub">Carica un CSV: ogni riga diventa un QR. Puoi usare le variabili <b>{{colonna}}</b> nel contenuto e nel nome file.</p>
    <div class="field"><label>File CSV</label>
      <div class="preset-row"><input type="text" id="batchCsv" readonly placeholder="Nessun file selezionato">
      <button class="btn tiny" id="batchPickCsv">Scegli…</button></div>
    </div>
    <div class="field"><label>Destinazione</label>
      <div class="preset-row"><input type="text" id="batchZip" readonly placeholder="Scegli dove salvare">
      <button class="btn tiny" id="batchPickZip">Scegli…</button></div>
    </div>
    <div class="row">
      <div class="field"><label>Formato</label>
        <select id="batchFormat">
          <option value="both">PNG + SVG (ZIP)</option>
          <option value="png">Solo PNG (ZIP)</option>
          <option value="svg">Solo SVG (ZIP)</option>
          <option value="jpg">Solo JPEG (ZIP)</option>
          <option value="pdf">PDF multipagina</option>
        </select>
      </div>
      <div class="field"><label>Lato PNG (px)</label>
        <input type="number" id="batchSize" value="1024" min="256" max="4000" step="64">
      </div>
    </div>
    <div class="row">
      <div class="field"><label>Colonna contenuto</label><input type="text" id="batchColumn" value="content" placeholder="content"></div>
      <div class="field"><label>Nome file (facoltativo)</label><input type="text" id="batchPattern" placeholder="qr-{{nome}}"></div>
    </div>
    <label class="toggle"><span class="label">Riprendi un batch interrotto</span>
      <span class="switch"><input type="checkbox" id="batchResume"><span></span></span></label>
    <label class="toggle"><span class="label">Verifica fotocamera e scarta le righe illeggibili</span>
      <span class="switch"><input type="checkbox" id="batchVerify"><span></span></span></label>
    <div class="note">Colonne riconosciute: <b>content, filename, ecc, fg, bg, size, shape, radius, frame, subtitle, pattern, border, logo</b>. Le righe non valide finiscono in <b>report.csv</b>.</div>
    <div class="progress"><div id="batchBar"></div></div>
    <div id="batchStatus" class="muted">Pronto.</div>
    <div id="batchReport"></div>
    <div class="modal-actions">
      <button class="btn ghost" id="batchValidate">Controlla CSV</button>
      <button class="btn ghost" id="batchClose">Chiudi</button>
      <button class="btn primary" id="batchStart">Genera</button>
    </div>
  </div>`;

  $("#batchPickCsv").onclick = async () => {
    const p = await call("ChooseCSV");
    if (p) $("#batchCsv").value = p;
  };
  $("#batchPickZip").onclick = async () => {
    const p = await call("ChooseBatchOut", $("#batchFormat").value);
    if (p) $("#batchZip").value = p;
  };
  $("#batchFormat").onchange = async () => {
    $("#batchZip").value = "";
    $("#batchStart").textContent = $("#batchFormat").value === "pdf" ? "Genera PDF" : "Genera archivio";
  };
  $("#batchClose").onclick = closeBatch;
  $("#batchValidate").onclick = validateBatch;
  $("#batchStart").onclick = startBatch;
}

function batchOptions() {
  return {
    format: $("#batchFormat").value,
    size: Number($("#batchSize").value) || 1024,
    style: state.style,
    baseDir: "",
    contentColumn: $("#batchColumn").value.trim() || "content",
    filenamePattern: $("#batchPattern").value.trim(),
    resume: $("#batchResume").checked,
    verify: $("#batchVerify").checked,
    pdf: state.pdf,
  };
}

async function validateBatch() {
  const csvPath = $("#batchCsv").value;
  if (!csvPath) return toast("Scegli un file CSV", "err");
  $("#batchStatus").textContent = "Controllo del CSV…";
  try {
    const issues = (await call("ValidateBatch", { csvPath, outPath: "", options: batchOptions() })) || [];
    if (!issues.length) {
      $("#batchStatus").textContent = "CSV valido: nessun problema rilevato.";
      $("#batchReport").innerHTML = `<div class="note ok" style="margin-top:10px">Tutte le righe sembrano corrette.</div>`;
      return;
    }
    $("#batchStatus").textContent = `${issues.length} problemi trovati.`;
    $("#batchReport").innerHTML = `<table class="report-table"><thead><tr><th>Riga</th><th>Colonna</th><th>Problema</th></tr></thead><tbody>` +
      issues.slice(0, 30).map((x) => `<tr><td>${x.row}</td><td>${escapeHtml(x.column)}</td><td class="err">${escapeHtml(x.message)}</td></tr>`).join("") +
      `</tbody></table>`;
  } catch (e) {
    $("#batchStatus").textContent = e.message;
  }
}

function closeBatch() {
  if (batchTimer) { clearInterval(batchTimer); batchTimer = null; }
  closeModal();
}

async function startBatch() {
  const csvPath = $("#batchCsv").value;
  const outPath = $("#batchZip").value;
  if (!csvPath) return toast("Scegli un file CSV", "err");
  if (!outPath) return toast("Scegli dove salvare", "err");
  $("#batchStart").disabled = true;
  $("#batchStatus").textContent = "Avvio…";
  try {
    const st = await call("StartBatch", {
      csvPath,
      outPath,
      options: batchOptions(),
    });
    if (st.error) throw new Error(st.error);
    batchTimer = setInterval(pollBatch, 300);
  } catch (e) {
    $("#batchStart").disabled = false;
    $("#batchStatus").textContent = e.message;
    toast(e.message, "err");
  }
}

async function pollBatch() {
  let st;
  try { st = await call("BatchStatus"); } catch (_) { return; }
  const pct = st.total ? Math.round((st.done / st.total) * 100) : 0;
  $("#batchBar").style.width = pct + "%";
  $("#batchStatus").textContent = st.total ? `${st.done} / ${st.total} QR elaborati` : "Preparazione…";
  if (st.running) return;
  clearInterval(batchTimer);
  batchTimer = null;
  $("#batchStart").disabled = false;
  if (st.error) {
    $("#batchStatus").textContent = "Errore: " + st.error;
    toast(st.error, "err");
    return;
  }
  if (st.report) {
    const r = st.report;
    $("#batchStatus").textContent = `Completato: ${r.succeeded} riusciti, ${r.failed} falliti, ${r.skipped || 0} saltati.`;
    const errors = (r.rows || []).filter((x) => !x.ok).slice(0, 8);
    $("#batchReport").innerHTML = errors.length
      ? `<table class="report-table"><thead><tr><th>Riga</th><th>File</th><th>Punteggio</th><th>Errore</th></tr></thead><tbody>` +
        errors.map((e) => `<tr><td>${e.row}</td><td>${escapeHtml(e.filename)}</td><td>${e.score ? e.score + "/100" + (e.grade ? " · " + escapeHtml(e.grade) : "") : "—"}</td><td class="err">${escapeHtml(e.error)}</td></tr>`).join("") +
        `</tbody></table>`
      : `<div class="note ok" style="margin-top:10px">Tutti i QR sono stati generati correttamente.</div>`;
    toast(`File creato: ${(st.outPath || "").split(/[\\/]/).pop()}`);
  }
}

/* ---------------- Eventi globali ---------------- */

function bindDelegation() {
  document.addEventListener("click", (e) => {
    const typeBtn = e.target.closest("[data-type]");
    if (typeBtn) {
      state.content.type = typeBtn.dataset.type;
      renderTypeList();
      renderForm();
      markDirty();
      scheduleRender();
      pushHistory(true);
      return;
    }
    const accHead = e.target.closest(".acc-head");
    if (accHead) {
      accHead.parentElement.classList.toggle("open");
      return;
    }
    const segBtn = e.target.closest(".seg [data-value]");
    if (segBtn) {
      const scope = segBtn.dataset.style ? state.style : segBtn.dataset.state ? state : state.pdf;
      const path = segBtn.dataset.style || segBtn.dataset.state || segBtn.dataset.pdf;
      let value = segBtn.dataset.value;
      if (path === "quietZone" || path === "perPage") value = Number(value);
      setPath(scope, path, value);
      segBtn.parentElement.querySelectorAll("[data-value]").forEach((b) => b.classList.toggle("active", b === segBtn));
      if (path === "ecc") { state.style.ecc = value; }
      markDirty();
      pushHistory(true);
      if (path === "transparent" || path === "quietZone" || path === "ecc" || path === "moduleShape" || path === "eyeFrame" || path === "eyeBall" || path === "useEyeColors" || path === "logo.shape" || path === "pattern.type" || path === "frame.position" || path === "canvasShape" || path === "connected") {
        renderInspector();
        loadPresets();
      }
      scheduleRender();
      return;
    }
    if (e.target.closest("#logoDrop")) {
      chooseLogo();
      return;
    }
    if (e.target.closest("#btnLogoRemove")) {
      state.style.logo.data = "";
      state.style.logo.enabled = false;
      renderInspector();
      loadPresets();
      markDirty();
      scheduleRender();
      pushHistory(true);
      return;
    }
    if (e.target.closest("#pixelTextureDrop")) { chooseAsset("texture"); return; }
    if (e.target.closest("#pixelMaskDrop")) { chooseAsset("mask"); return; }
    if (e.target.closest("#btnMaskEditor")) { openMaskEditor(); return; }
    if (e.target.closest("#btnModuleEditor")) { openModuleEditor(); return; }
    if (e.target.closest("#btnPixelSeed")) {
      state.style.pixel.seed = 1 + Math.floor(Math.random() * 99999);
      const input = document.querySelector('[data-style="pixel.seed"]');
      if (input) input.value = state.style.pixel.seed;
      markDirty();
      scheduleRender();
      pushHistory(true);
      return;
    }
    if (e.target.closest("#btnOverridesClear")) {
      state.style.pixel.overrides = [];
      renderInspector();
      markDirty();
      scheduleRender();
      pushHistory(true);
      toast("Override dei moduli rimossi");
      return;
    }
    if (e.target.closest("#btnPixelMaskRemove")) {
      state.style.pixel.mask = "";
      renderInspector();
      markDirty();
      scheduleRender();
      pushHistory(true);
      return;
    }
    const altShape = e.target.closest("[data-alt-shape]");
    if (altShape) {
      const v = altShape.dataset.altShape;
      const list = state.style.pixel.altShapes;
      const i = list.indexOf(v);
      if (i >= 0) {
        if (list.length <= 1) { toast("Tieni almeno una forma alternativa", "err"); return; }
        list.splice(i, 1);
      } else {
        list.push(v);
      }
      altShape.classList.toggle("active");
      markDirty();
      scheduleRender();
      pushHistory(true);
      return;
    }
    if (e.target.closest("#btnPresetSave")) { savePreset(); return; }
    if (e.target.closest("#btnPresetDelete")) { deletePreset(); return; }
    if (e.target.closest("#btnSelfCheck")) { selfCheck(); return; }
    if (e.target.closest("#btnCameraSamples")) { cameraSamples(); return; }
    if (e.target.closest("#btnAutoFix")) { autoFix(); return; }
    if (e.target.closest("#btnSaveReport")) { saveReport(); return; }
    if (e.target.closest("#btnMargins")) { analyzeMargins(); return; }
    if (e.target.closest("#btnEngineStats")) { showEngineStats(); return; }
    if (e.target.closest("#btnMaskGallery")) { openCreativeGallery("masks"); return; }
    if (e.target.closest("#btnTextureGallery")) { openCreativeGallery("textures"); return; }
    if (e.target.closest("#btnEffectGallery")) { openCreativeGallery("effects"); return; }
    const quick = e.target.closest("[data-quick]");
    if (quick) { applyQuickStyle(Number(quick.dataset.quick)); return; }
    if (e.target.closest("[data-action=swap-colors]")) { swapColors(); return; }
    if (e.target.closest("[data-action=reset-style]")) { resetStyle(); return; }
    if (e.target.closest("[data-action=random-style]")) { randomStyle(); return; }
    if (e.target.closest("[data-action=save-theme]")) { saveTheme(); return; }
    if (e.target.closest("[data-action=load-theme]")) { loadTheme(); return; }
    if (e.target.closest("[data-action=palette-logo]")) { paletteFromLogo(); return; }
    const gradAdd = e.target.closest("[data-grad-add]");
    if (gradAdd) {
      const path = gradAdd.dataset.gradAdd;
      const g = getPath(state.style, path);
      if (!g || !Array.isArray(g.stops) || g.stops.length >= 5) return;
      const last = g.stops[g.stops.length - 1];
      const prev = g.stops[g.stops.length - 2] || { offset: 0 };
      g.stops.push({ offset: Math.min(1, (prev.offset + last.offset) / 2), color: last.color });
      renderInspector();
      markDirty();
      scheduleRender();
      pushHistory(true);
      return;
    }
    const gradRemove = e.target.closest("[data-grad-remove]");
    if (gradRemove) {
      const [path, rawIndex] = gradRemove.dataset.gradRemove.split(":");
      const g = getPath(state.style, path);
      if (!g || !Array.isArray(g.stops)) return;
      if (g.stops.length <= 2) { toast("Servono almeno due colori", "err"); return; }
      g.stops.splice(Number(rawIndex), 1);
      renderInspector();
      markDirty();
      scheduleRender();
      pushHistory(true);
      return;
    }
    const tab = e.target.closest(".tab");
    if (tab) {
      state.tab = tab.dataset.tab;
      $$(".tab").forEach((t) => t.classList.toggle("active", t === tab));
      $("#tabStyle").classList.toggle("hidden", state.tab !== "style");
      $("#tabQuality").classList.toggle("hidden", state.tab !== "quality");
    }
  });

  document.addEventListener("input", (e) => {
    const el = e.target;

    if (el.dataset.field) {
      let v = el.type === "checkbox" ? el.checked : el.value;
      if (el.type === "number") v = el.value === "" ? 0 : Number(el.value);
      setPath(state.content, el.dataset.field, v);
      markDirty();
      pushHistory();
      scheduleRender();
      return;
    }

    if (el.dataset.style) {
      const path = el.dataset.style;
      let v;
      if (el.type === "checkbox") v = el.checked;
      else if (el.type === "range" || el.type === "number") v = Number(el.value);
      else v = el.value;

      if ((el.dataset.role === "hex") && !/^#([0-9a-f]{3}|[0-9a-f]{6}|[0-9a-f]{8})$/i.test(v)) return;
      setPath(state.style, path, v);

      if (path === "shadow.enabled" && v) {
        if (state.style.canvasShape === "square") state.style.canvasShape = "rounded";
        if (state.style.canvasShape === "rounded" && state.style.canvasRadius <= 0) state.style.canvasRadius = 0.08;
      }

      if (el.dataset.role) {
        el.parentElement.querySelectorAll(`[data-style="${path}"]`).forEach((sib) => {
          if (sib !== el) sib.value = v;
        });
      }
      if (el.type === "range") updateValueLabel(path, v);
      if (path.startsWith("gradient.") && path !== "gradient.enabled") { /* aggiorna solo anteprima */ }
      if (path === "transparent") { renderInspector(); loadPresets(); }
      if (path === "gradient.enabled" || path === "gradient.type" || path === "bgGradient.enabled" || path === "bgGradient.type" || path === "useEyeColors" || path === "logo.useBackground" || path === "frame.enabled" || path === "frame.uppercase" || path === "frame.position" || path === "connected" || path === "border.enabled" || path === "border.dashed" || path === "shadow.enabled" || path === "pixel.enabled" || path === "pixel.texture.type" || path === "pixel.effect.type" || path === "pixel.maskMode") {
        renderInspector();
        loadPresets();
      }
      if (path === "logo.ringWidth") {
        const hasColor = !!document.querySelector('[data-style="logo.ringColor"]');
        if ((Number(v) > 0) !== hasColor) {
          renderInspector();
          loadPresets();
        }
      }
      if (path === "frame.text" || path === "logo.scale") { /* live */ }
      markDirty();
      pushHistory();
      scheduleRender();
      return;
    }

    if (el.dataset.state) {
      const path = el.dataset.state;
      const v = el.type === "checkbox" ? el.checked : el.type === "range" || el.type === "number" ? Number(el.value) : el.value;
      setPath(state, path, v);
      if (el.type === "range") updateValueLabel(path, v);
      markDirty();
      return;
    }

    if (el.dataset.pdf) {
      const path = el.dataset.pdf;
      const v = el.type === "checkbox" ? el.checked : el.value;
      setPath(state.pdf, path, v);
      markDirty();
      return;
    }
  });

  document.addEventListener("change", (e) => {
    const el = e.target;
    if (el.id === "presetSelect") { applyPreset(el.value); return; }
    if (el.dataset.style && el.type === "checkbox") {
      setPath(state.style, el.dataset.style, el.checked);
      markDirty();
      scheduleRender();
    }
  });
}

async function chooseLogo() {
  try {
    const data = await call("ChooseLogo");
    if (!data) return;
    state.style.logo.data = data;
    state.style.logo.enabled = true;
    if (state.style.logo.scale > 0.18) state.style.ecc = "H";
    renderInspector();
    loadPresets();
    markDirty();
    scheduleRender();
    pushHistory(true);
    toast("Logo caricato");
  } catch (e) { toast(e.message, "err"); }
}

async function chooseAsset(kind) {
  try {
    const data = await call("ChooseAsset", kind);
    if (!data) return;
    if (kind === "texture") {
      state.style.pixel.texture.data = data;
      state.style.pixel.texture.type = "image";
    } else if (kind === "mask") {
      state.style.pixel.mask = data;
      state.style.pixel.enabled = true;
    }
    renderInspector();
    markDirty();
    scheduleRender();
    pushHistory(true);
    toast(kind === "texture" ? "Texture caricata" : "Maschera caricata");
  } catch (e) { toast(e.message, "err"); }
}

function openMaskEditor() {
  const N = 32;
  let grid = Array.from({ length: N }, () => new Array(N).fill(false));
  const existing = state.style.pixel.mask;
  const cells = [];
  let painting = false;
  let paintValue = true;

  showModal(`<h3>Editor maschera creativa</h3>
    <p class="sub">Disegna le aree attive. In modalità <b>Ritaglia</b> cancellano i moduli; in <b>Disegna</b> aggiungono colore.</p>
    <div class="mask-editor-wrap">
      <div id="maskGrid" class="mask-grid"></div>
    </div>
    <div class="row" style="margin-top:10px">
      <div class="field"><label>Modalità</label>
        <select id="maskEditorMode">
          <option value="cut" ${state.style.pixel.maskMode !== "paint" ? "selected" : ""}>Ritaglia</option>
          <option value="paint" ${state.style.pixel.maskMode === "paint" ? "selected" : ""}>Disegna</option>
        </select>
      </div>
      <div class="field"><label>Dimensione griglia</label>
        <select id="maskEditorRes">
          <option value="16">16 × 16</option>
          <option value="32" selected>32 × 32</option>
          <option value="48">48 × 48</option>
        </select>
      </div>
    </div>
    <div class="preset-row" style="margin-top:8px">
      <button type="button" class="btn tiny" id="maskClear">Svuota</button>
      <button type="button" class="btn tiny" id="maskInvert">Inverti</button>
      <button type="button" class="btn tiny" id="maskFill">Riempi</button>
    </div>
    <div class="modal-actions">
      <button class="btn ghost" data-act="cancel">Annulla</button>
      <button class="btn primary" data-act="ok">Applica maschera</button>
    </div>`);

  const gridEl = $("#maskGrid");
  let rows = N;
  let cols = N;

  const draw = () => {
    gridEl.style.gridTemplateColumns = `repeat(${cols}, 1fr)`;
    gridEl.innerHTML = "";
    cells.length = 0;
    for (let y = 0; y < rows; y++) {
      for (let x = 0; x < cols; x++) {
        const cell = document.createElement("button");
        cell.type = "button";
        cell.className = "mask-cell" + (grid[y][x] ? " on" : "");
        cell.dataset.x = x;
        cell.dataset.y = y;
        cell.setAttribute("aria-label", `Cella ${x + 1}, ${y + 1}`);
        cell.addEventListener("mousedown", (e) => {
          e.preventDefault();
          painting = true;
          paintValue = !grid[y][x];
          grid[y][x] = paintValue;
          cell.classList.toggle("on", paintValue);
        });
        cell.addEventListener("mouseenter", () => {
          if (!painting) return;
          grid[y][x] = paintValue;
          cell.classList.toggle("on", paintValue);
        });
        cells.push(cell);
        gridEl.appendChild(cell);
      }
    }
  };

  const resize = (size) => {
    const old = grid;
    const oldRows = rows, oldCols = cols;
    rows = cols = size;
    grid = Array.from({ length: size }, (_, y) =>
      Array.from({ length: size }, (_, x) => {
        const oy = Math.min(oldRows - 1, Math.floor((y / size) * oldRows));
        const ox = Math.min(oldCols - 1, Math.floor((x / size) * oldCols));
        return old[oy] && old[oy][ox] ? true : false;
      }));
    draw();
  };

  draw();
  document.addEventListener("mouseup", () => { painting = false; });

  const loadExisting = () => {
    if (!existing) return;
    const img = new Image();
    img.onload = () => {
      const canvas = document.createElement("canvas");
      canvas.width = rows;
      canvas.height = cols;
      const ctx = canvas.getContext("2d", { willReadFrequently: true });
      ctx.drawImage(img, 0, 0, cols, rows);
      const data = ctx.getImageData(0, 0, cols, rows).data;
      for (let y = 0; y < rows; y++) {
        for (let x = 0; x < cols; x++) {
          const i = (y * cols + x) * 4;
          const lum = 0.2126 * data[i] + 0.7152 * data[i + 1] + 0.0722 * data[i + 2];
          grid[y][x] = lum < 128;
        }
      }
      draw();
    };
    img.src = existing;
  };
  loadExisting();

  $("#maskEditorRes").onchange = (e) => resize(Number(e.target.value));
  $("#maskClear").onclick = () => { grid = grid.map((r) => r.map(() => false)); draw(); };
  $("#maskInvert").onclick = () => { grid = grid.map((r) => r.map((v) => !v)); draw(); };
  $("#maskFill").onclick = () => { grid = grid.map((r) => r.map(() => true)); draw(); };
  $("[data-act=cancel]").onclick = closeModal;
  $("[data-act=ok]").onclick = () => {
    const canvas = document.createElement("canvas");
    canvas.width = cols;
    canvas.height = rows;
    const ctx = canvas.getContext("2d");
    ctx.fillStyle = "#FFFFFF";
    ctx.fillRect(0, 0, cols, rows);
    ctx.fillStyle = "#000000";
    for (let y = 0; y < rows; y++) {
      for (let x = 0; x < cols; x++) {
        if (grid[y][x]) ctx.fillRect(x, y, 1, 1);
      }
    }
    state.style.pixel.mask = canvas.toDataURL("image/png");
    state.style.pixel.maskMode = $("#maskEditorMode").value;
    state.style.pixel.enabled = true;
    closeModal();
    renderInspector();
    markDirty();
    scheduleRender();
    pushHistory(true);
  };
  $("#modal").onclick = (e) => { if (e.target.id === "modal") closeModal(); };
}

async function openModuleEditor() {
  let grid;
  try {
    grid = await call("ModuleGrid", { content: state.content, style: state.style, size: 512 });
  } catch (e) { return toast(e.message, "err"); }
  if (!grid || grid.error) return toast((grid && grid.error) || "Griglia non disponibile", "err");
  if (!Array.isArray(state.style.pixel.overrides)) state.style.pixel.overrides = [];
  const overrides = state.style.pixel.overrides;
  const lockedRows = Array.isArray(grid.locked) ? grid.locked : [];
  const N = grid.size;
  let selected = null;
  let lastNote = "";

  const shapes = [["", "Come lo stile"], ["square", "Quadrato"], ["rounded", "Arrotondato"], ["dot", "Punto"], ["classy", "Classy"], ["diamond", "Diamante"], ["star", "Stella"], ["plus", "Più"], ["triangle", "Triangolo"], ["hexagon", "Esagono"], ["squircle", "Squircle"], ["cross", "Croce"], ["leaf", "Foglia"], ["shield", "Scudo"], ["cut", "Taglio"], ["extra", "Extra"], ["octagon", "Ottagono"], ["notch", "Tacca"], ["burst", "Raggio"]];
  const textures = [["", "Come lo stile"], ["none", "Nessuna"], ["noise", "Rumore"], ["dots", "Punti"], ["stripes", "Righe"], ["checker", "Scacchi"], ["grid", "Griglia"], ["halftone", "Halftone"], ["waves", "Onde"], ["bricks", "Mattoni"], ["scanlines", "Linee"], ["speckle", "Puntinato"], ["rings", "Anelli"]];
  const effects = [["", "Come lo stile"], ["none", "Nessuno"], ["emboss", "Rilievo"], ["engrave", "Incisione"], ["bevel", "Smusso"], ["gloss", "Riflesso"], ["innerGlow", "Bagliore interno"], ["outerGlow", "Bagliore esterno"], ["neon", "Neon"], ["innerShadow", "Ombra interna"], ["outline", "Contorno"], ["shadow", "Ombra"]];

  showModal(`<h3>Editor moduli</h3>
    <p class="sub">Clicca un modulo scuro per personalizzarlo. Ogni override resta salvato nello stile e viene riprodotto identico in anteprima ed export.</p>
    <div class="module-editor">
      <div class="module-grid-wrap"><div id="moduleGrid" class="module-grid"></div></div>
      <div class="module-side">
        <div id="modulePanel" class="module-panel"></div>
        <div id="moduleList" class="module-list"></div>
      </div>
    </div>
    <div class="modal-actions"><button class="btn ghost" data-act="cancel">Chiudi</button></div>`);
  $("#modal .modal-card").classList.add("wide");

  const gridEl = $("#moduleGrid");
  const panel = $("#modulePanel");
  const listEl = $("#moduleList");
  const findOv = (x, y) => overrides.find((o) => Number(o.x) === x && Number(o.y) === y);

  const drawGrid = () => {
    gridEl.style.gridTemplateColumns = `repeat(${N}, 1fr)`;
    const frag = document.createDocumentFragment();
    for (let y = 0; y < N; y++) {
      const row = grid.rows[y] || "";
      for (let x = 0; x < N; x++) {
        const dark = row[x] === "1";
        const locked = (lockedRows[y] || "")[x] === "1";
        const ov = dark && !locked ? findOv(x, y) : null;
        const cell = document.createElement("button");
        cell.type = "button";
        cell.className = "module-cell" + (dark ? " dark" : " light") + (ov ? " custom" : "") + (locked ? " locked" : "");
        if (selected && selected.x === x && selected.y === y) cell.classList.add("selected");
        cell.dataset.x = x;
        cell.dataset.y = y;
        cell.setAttribute("aria-label", locked ? `Modulo funzionale ${x}, ${y} protetto` : `Modulo ${x}, ${y}${dark ? "" : " chiaro"}`);
        if (locked) {
          cell.disabled = true;
          cell.title = "Modulo funzionale: finder, timing, allineamento o formato. Non può essere personalizzato.";
        }
        if (ov && ov.color) cell.style.background = ov.color;
        else if (ov) cell.style.background = "#E11D48";
        if (dark && !locked) {
          cell.onclick = () => {
            selected = { x, y };
            lastNote = "";
            drawGrid();
            renderPanel();
          };
        }
        frag.appendChild(cell);
      }
    }
    gridEl.innerHTML = "";
    gridEl.appendChild(frag);
  };

  const renderPanel = () => {
    if (!selected) {
      panel.innerHTML = `<div class="note">${lastNote || "Seleziona un modulo scuro nella griglia per iniziare. I moduli funzionali sono protetti e non si possono modificare."}</div>`;
      return;
    }
    const ov = findOv(selected.x, selected.y);
    const inheritColor = !ov || !ov.color;
    const color = (ov && ov.color) || state.style.fg || "#111111";
    const scale = ov && ov.scale ? ov.scale : 1;
    const rotation = ov ? Number(ov.rotation) || 0 : 0;
    const opacity = ov && ov.opacity ? ov.opacity : 1;
    const offX = ov ? Number(ov.offsetX) || 0 : 0;
    const offY = ov ? Number(ov.offsetY) || 0 : 0;
    panel.innerHTML = `
      <div class="module-panel-head"><strong>Modulo ${selected.x}, ${selected.y}</strong>${ov ? `<span class="badge ok">Personalizzato</span>` : `<span class="badge">Standard</span>`}</div>
      <div class="field"><label>Forma</label>
        <select id="ovShape">${shapes.map(([v, l]) => `<option value="${v}" ${ov && ov.shape === v ? "selected" : ""}>${l}</option>`).join("")}</select>
      </div>
      <div class="field"><label class="check"><input type="checkbox" id="ovColorInherit" ${inheritColor ? "checked" : ""}> Usa il colore dello stile</label></div>
      <div class="field"><label>Colore modulo</label>
        <input type="color" id="ovColor" value="${color}" ${inheritColor ? "disabled" : ""}>
      </div>
      ${ovRange("ovScale", "Scala", 0.4, 1.6, 0.05, scale)}
      ${ovRange("ovRotation", "Rotazione", -180, 180, 1, rotation, "°")}
      ${ovRange("ovOpacity", "Opacità", 0.1, 1, 0.01, opacity)}
      ${ovRange("ovOffsetX", "Scostamento X", -0.2, 0.2, 0.01, offX)}
      ${ovRange("ovOffsetY", "Scostamento Y", -0.2, 0.2, 0.01, offY)}
      <div class="field"><label>Texture</label>
        <select id="ovTexture">${textures.map(([v, l]) => `<option value="${v}" ${ov && ov.texture === v ? "selected" : ""}>${l}</option>`).join("")}</select>
      </div>
      <div class="field"><label>Effetto</label>
        <select id="ovEffect">${effects.map(([v, l]) => `<option value="${v}" ${ov && ov.effect === v ? "selected" : ""}>${l}</option>`).join("")}</select>
      </div>
      <div class="module-actions">
        <button type="button" class="btn tiny" id="ovReset">Azzera</button>
        ${ov ? `<button type="button" class="btn tiny danger" id="ovRemove">Rimuovi</button>` : ""}
        <button type="button" class="btn tiny primary" id="ovApply">Applica</button>
      </div>`;
    const inheritBox = $("#ovColorInherit");
    const colorInput = $("#ovColor");
    inheritBox.onchange = () => { colorInput.disabled = inheritBox.checked; };
    ["ovScale", "ovRotation", "ovOpacity", "ovOffsetX", "ovOffsetY"].forEach((id) => {
      const el = $("#" + id);
      const lab = panel.querySelector(`[data-for="${id}"]`);
      if (!el || !lab) return;
      el.oninput = () => {
        const unit = lab.textContent.replace(/^[\d.,-]+/, "");
        lab.textContent = fmt(Number(el.value)) + unit;
      };
    });
    $("#ovReset").onclick = () => {
      const i = overrides.findIndex((o) => Number(o.x) === selected.x && Number(o.y) === selected.y);
      if (i >= 0) overrides.splice(i, 1);
      commit();
    };
    const removeBtn = $("#ovRemove");
    if (removeBtn) removeBtn.onclick = () => {
      const i = overrides.findIndex((o) => Number(o.x) === selected.x && Number(o.y) === selected.y);
      if (i >= 0) overrides.splice(i, 1);
      commit();
    };
    $("#ovApply").onclick = () => {
      const entry = {
        x: selected.x,
        y: selected.y,
        shape: $("#ovShape").value,
        color: inheritBox.checked ? "" : colorInput.value,
        scale: Number($("#ovScale").value),
        rotation: Number($("#ovRotation").value),
        offsetX: Number($("#ovOffsetX").value),
        offsetY: Number($("#ovOffsetY").value),
        opacity: Number($("#ovOpacity").value),
        texture: $("#ovTexture").value,
        effect: $("#ovEffect").value,
      };
      const i = overrides.findIndex((o) => Number(o.x) === selected.x && Number(o.y) === selected.y);
      if (i >= 0) overrides[i] = entry; else overrides.push(entry);
      commit();
    };
  };

  const commit = () => {
    state.style.pixel.enabled = true;
    const b = $("#btnModuleEditor");
    if (b) b.textContent = `Editor moduli (${overrides.length})`;
    drawGrid();
    renderPanel();
    renderList();
    markDirty();
    scheduleRender();
    pushHistory(true);
  };

  const renderList = () => {
    if (!overrides.length) {
      listEl.innerHTML = `<div class="hint">Nessun modulo personalizzato.</div>`;
      return;
    }
    listEl.innerHTML = `<div class="label" style="margin-bottom:4px"><span>Moduli personalizzati (${overrides.length})</span></div>
      <div class="pixel-chips">${overrides.map((o) => `<button type="button" class="pixel-chip" data-ov="${o.x},${o.y}">${o.x},${o.y}</button>`).join("")}</div>`;
    $$("[data-ov]", listEl).forEach((btn) => {
      btn.onclick = () => {
        const [x, y] = btn.dataset.ov.split(",").map(Number);
        selected = { x, y };
        drawGrid();
        renderPanel();
      };
    });
  };

  renderList();
  renderPanel();
  drawGrid();
  const close = () => { closeModal(); renderInspector(); scheduleRender(); };
  $("[data-act=cancel]").onclick = close;
  $("#modal").onclick = (e) => { if (e.target.id === "modal") close(); };
}

function ovRange(id, label, min, max, step, value, unit = "") {
  return `<div class="field"><label>${label} <span class="hint" data-for="${id}">${fmt(value)}${unit}</span></label>
    <input type="range" id="${id}" min="${min}" max="${max}" step="${step}" value="${value}">
  </div>`;
}

function mergeStyle(raw) {
  const next = Object.assign(clone(DEFAULT_STYLE), raw || {});
  next.gradient = Object.assign(clone(DEFAULT_STYLE.gradient), (raw && raw.gradient) || {});
  next.bgGradient = Object.assign(clone(DEFAULT_STYLE.bgGradient), (raw && raw.bgGradient) || {});
  next.logo = Object.assign(clone(DEFAULT_STYLE.logo), (raw && raw.logo) || {});
  next.frame = Object.assign(clone(DEFAULT_STYLE.frame), (raw && raw.frame) || {});
  next.pattern = Object.assign(clone(DEFAULT_STYLE.pattern), (raw && raw.pattern) || {});
  next.border = Object.assign(clone(DEFAULT_STYLE.border), (raw && raw.border) || {});
  next.shadow = Object.assign(clone(DEFAULT_STYLE.shadow), (raw && raw.shadow) || {});
  next.pixel = Object.assign(clone(DEFAULT_STYLE.pixel), (raw && raw.pixel) || {});
  next.pixel.texture = Object.assign(clone(DEFAULT_STYLE.pixel.texture), (raw && raw.pixel && raw.pixel.texture) || {});
  next.pixel.effect = Object.assign(clone(DEFAULT_STYLE.pixel.effect), (raw && raw.pixel && raw.pixel.effect) || {});
  if (!Array.isArray(next.pixel.altShapes) || !next.pixel.altShapes.length) {
    next.pixel.altShapes = clone(DEFAULT_STYLE.pixel.altShapes);
  }
  if (!Array.isArray(next.pixel.overrides)) next.pixel.overrides = [];
  return next;
}

async function saveTheme() {
  const name = await promptModal("Esporta tema di stile", "Nome del tema", state.name === DEFAULT_NAME() ? "Tema" : state.name);
  if (!name) return;
  try {
    const res = await call("SaveTheme", name, state.style);
    if (res.error) return toast(res.error, "err");
    if (!res.path) return;
    toast("Tema esportato");
  } catch (e) { toast(e.message, "err"); }
}

async function loadTheme() {
  try {
    const res = await call("LoadTheme");
    if (res.error) return toast(res.error, "err");
    if (!res.style) return;
    state.style = mergeStyle(res.style);
    renderInspector();
    markDirty();
    scheduleRender();
    pushHistory(true);
    toast(`Tema “${res.name || "importato"}” applicato`);
  } catch (e) { toast(e.message, "err"); }
}

async function paletteFromLogo() {
  if (!state.style.logo.data) return toast("Carica prima un logo", "err");
  try {
    const colors = (await call("PaletteFromLogo", state.style.logo.data)) || [];
    if (!colors.length) return toast("Non riesco a estrarre colori dal logo", "err");
    const s = state.style;
    s.fg = colors[0];
    s.useEyeColors = colors.length > 1;
    s.eyeOuter = colors[0];
    s.eyeInner = colors[1] || colors[0];
    if (colors.length > 1) {
      s.gradient.enabled = true;
      s.gradient.stops = [{ offset: 0, color: colors[0] }, { offset: 1, color: colors[1] }];
    }
    renderInspector();
    markDirty();
    scheduleRender();
    pushHistory(true);
    toast(`Palette applicata (${colors.join(" · ")})`);
  } catch (e) { toast(e.message, "err"); }
}

/* ---------------- Drag & drop ---------------- */

let fileDropBound = false;

function bindFileDrop() {
  if (fileDropBound) return;
  const rt = window.runtime;
  if (!rt || typeof rt.EventsOn !== "function") return;
  fileDropBound = true;
  rt.EventsOn("wails:file-drop", async (_x, _y, paths) => {
    if (!Array.isArray(paths) || !paths.length) return;
    const path = paths[0];
    const lower = path.toLowerCase();
    if (lower.endsWith(".qrcody")) {
      if (state.dirty && !(await confirmModal("Aprire il progetto trascinato? Le modifiche non salvate andranno perse.", "Apri"))) return;
      await openProject(path);
      return;
    }
    if (/\.(png|jpe?g|gif|webp)$/.test(lower)) {
      const data = await call("LoadLogo", path);
      if (!data) return toast("Immagine non valida o più grande di 2 MB", "err");
      state.style.logo.data = data;
      state.style.logo.enabled = true;
      if (state.style.logo.scale > 0.18) state.style.ecc = "H";
      renderInspector();
      markDirty();
      scheduleRender();
      pushHistory(true);
      toast("Logo caricato");
      return;
    }
    if (lower.endsWith(".csv")) {
      openBatchModal();
      $("#batchCsv").value = path;
      toast("CSV pronto per il batch");
      return;
    }
    toast("Trascina un progetto .qrcody, un'immagine o un CSV", "err");
  });
}

/* ---------------- Avvio ---------------- */

function initTheme() {
  const saved = localStorage.getItem("qrcody-theme");
  if (saved === "dark") document.body.classList.add("dark");
  else if (saved !== "light" && window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches) {
    document.body.classList.add("dark");
  }
}

function waitForAPI(cb) {
  let tries = 0;
  const t = setInterval(() => {
    if (api() || tries++ > 40) {
      clearInterval(t);
      cb(!!api());
    }
  }, 50);
}

function init() {
  if (window.__qrcodyInit) return;
  window.__qrcodyInit = true;
  if (navigator.platform && /Mac/i.test(navigator.platform)) document.body.classList.add("mac");
  initTheme();
  renderTypeList();
  renderForm();
  renderInspector();
  bindToolbar();
  bindDelegation();
  bindFileDrop();
  resetHistory();

  document.addEventListener("dragover", (e) => e.preventDefault());
  document.addEventListener("drop", (e) => e.preventDefault());

  waitForAPI((ready) => {
    if (!ready) {
      showRenderError("Impossibile collegarsi al motore QR. Avvia l'app QRcody.");
      return;
    }
    if (window.QRCODY_I18N) window.QRCODY_I18N.syncBackend();
    loadPresets();
    bindFileDrop();
    doRender();
    restoreDraft();
  });
}

window.addEventListener("qrcody:lang", () => {
  if (state.name === "Senza titolo" || state.name === "Untitled") {
    state.name = DEFAULT_NAME();
    const input = $("#projectName");
    if (input) input.value = state.name;
  }
});

window.addEventListener("beforeunload", writeAutosave);

document.addEventListener("DOMContentLoaded", init);
