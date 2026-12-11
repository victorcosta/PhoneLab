"use strict";

/* ------------------------------------------------------------------ idioma
   O português é o original. Em outro idioma, a interface é desenhada em português e
   traduzida na tela (texto, placeholder, title, confirmações), com i18n/<idioma>.json
   no formato {"texto em português": "tradução"}; {0}, {1}… casam com qualquer valor e
   {#0}, {#1}… só com números (ex.: "1,2 GB"), para não traduzir nomes digitados pelo usuário. */
const LANG = (() => { try { const l = localStorage.getItem("phonelab-lang"); if (l) return l; } catch { } return /^pt\b/i.test(navigator.language || "pt") ? "pt" : "en"; })();
const LOCALE = LANG === "pt" ? "pt-BR" : "en-US";
document.documentElement.lang = LOCALE;
let DICT = null;
const PATS = [];
const normKey = s => s.replace(/\s+/g, " ").trim();
function tr(s) {
  if (!DICT || !s) return s;
  const m = /^([\s·—|-]*)([\s\S]*?)([\s·—|-]*)$/.exec(s);
  const key = normKey(m[2]);
  if (!key) return s;
  let out = DICT[key];
  if (out === undefined) {
    for (const [re, tpl] of PATS) {
      const g = re.exec(key);
      if (g) { out = tpl.replace(/\{(\d+)\}/g, (_, i) => tr(g[+i + 1])); break; }
    }
  }
  return out === undefined ? s : m[1] + out + m[3];
}
const trMsg = m => String(m).split("\n\n").map(tr).join("\n\n");
const TR_ATTRS = ["placeholder", "title", "aria-label", "alt"];
function trNode(root) {
  if (!DICT) return;
  if (root.nodeType === 3) {
    const p = root.parentElement;
    if (p && !p.closest("pre,textarea,script,style,.mono,[data-no-tr]")) { const v = tr(root.nodeValue); if (v !== root.nodeValue) root.nodeValue = v; }
    return;
  }
  if (root.nodeType !== 1) return;
  const w = document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT);
  for (let n = root; n; n = w.nextNode()) {
    if (n.nodeType === 3) { trNode(n); continue; }
    for (const a of TR_ATTRS) {
      const v = n.getAttribute(a);
      if (v) { const t = tr(v); if (t !== v) n.setAttribute(a, t); }
    }
  }
}
async function loadLang() {
  if (LANG === "pt") return;
  try {
    const d = await (await fetch(`i18n/${LANG}.json`)).json();
    DICT = {};
    for (const [k, v] of Object.entries(d)) {
      const key = normKey(k);
      if (/\{#?\d+\}/.test(key)) PATS.push([new RegExp("^" + key.replace(/[.*+?^$()|[\]\\]/g, "\\$&").replace(/\{#\d+\}/g, "([\\d.,]+(?: ?[A-Za-z%]+)?)").replace(/\{\d+\}/g, "(.+?)") + "$"), v]);
      else DICT[key] = v;
    }
    PATS.sort((a, b) => b[0].source.length - a[0].source.length); // o padrão mais específico primeiro
    const ask = window.confirm.bind(window), say = window.alert.bind(window), pr = window.prompt.bind(window);
    window.confirm = m => ask(trMsg(m));
    window.alert = m => say(trMsg(m));
    window.prompt = (m, d) => pr(trMsg(m), d);
    trNode(document.body);
    document.title = tr(document.title);
    new MutationObserver(ms => {
      for (const m of ms) {
        if (m.type === "characterData") trNode(m.target);
        else if (m.type === "attributes") { const v = m.target.getAttribute(m.attributeName); if (v) { const t = tr(v); if (t !== v) m.target.setAttribute(m.attributeName, t); } }
        else m.addedNodes.forEach(trNode);
      }
    }).observe(document.body, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: TR_ATTRS });
  } catch { DICT = null; }
}

/* ------------------------------------------------------------------ icons */
const ICONS = {
  home: '<path d="M3 10.5 12 3l9 7.5V20a1 1 0 0 1-1 1h-5v-6h-6v6H4a1 1 0 0 1-1-1z"/>',
  cpu: '<rect x="6" y="6" width="12" height="12" rx="2"/><path d="M9 2v4M15 2v4M9 18v4M15 18v4M2 9h4M2 15h4M18 9h4M18 15h4"/>',
  shield: '<path d="M12 3 4.5 6v5.5c0 4.6 3.2 8.4 7.5 9.5 4.3-1.1 7.5-4.9 7.5-9.5V6z"/><path d="m9 12 2 2 4-4"/>',
  layers: '<path d="m12 3 9 5-9 5-9-5z"/><path d="m3 13 9 5 9-5"/>',
  globe: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/>',
  logout: '<path d="M15 4h3a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-3M10 17l-5-5 5-5M5 12h11"/>',
  x: '<path d="M6 6l12 12M18 6 6 18"/>',
  activity: '<path d="M3 12h4l3-8 4 16 3-8h4"/>',
  thermo: '<path d="M14 14.8V5a2 2 0 0 0-4 0v9.8a4 4 0 1 0 4 0z"/>',
  battery: '<rect x="2.5" y="7" width="17" height="10" rx="2"/><path d="M22 11v2"/>',
  bolt: '<path d="M13 2 4 14h7l-1 8 9-12h-7z"/>',
  memory: '<rect x="3" y="7" width="18" height="10" rx="1.5"/><path d="M7 7v10M11 7v10M15 7v10M3 20h18"/>',
  disk: '<ellipse cx="12" cy="6" rx="8" ry="3"/><path d="M4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3"/>',
  clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
  external: '<path d="M14 4h6v6M20 4l-9 9M18 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h5"/>',
  play: '<path d="M7 4v16l13-8z"/>',
  stop: '<rect x="6" y="6" width="12" height="12" rx="1.5"/>',
  refresh: '<path d="M20 11a8 8 0 1 0-2.3 5.7M20 4v7h-7"/>',
  file: '<path d="M14 3H6a1 1 0 0 0-1 1v16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V8z"/><path d="M14 3v5h5M8 13h8M8 17h6"/>',
  plus: '<path d="M12 5v14M5 12h14"/>',
  check: '<path d="m5 12 5 5L20 7"/>',
  alert: '<path d="M12 3 2 20h20z"/><path d="M12 10v4M12 17.5v.01"/>',
  wifi: '<path d="M2 8.5a15 15 0 0 1 20 0M5 12a10 10 0 0 1 14 0M8.5 15.5a5 5 0 0 1 7 0M12 19h.01"/>',
  trash: '<path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13"/>',
  arrow: '<path d="M5 12h14M13 6l6 6-6 6"/>',
  grid: '<rect x="3.5" y="3.5" width="7" height="7" rx="1.5"/><rect x="13.5" y="3.5" width="7" height="7" rx="1.5"/><rect x="3.5" y="13.5" width="7" height="7" rx="1.5"/><rect x="13.5" y="13.5" width="7" height="7" rx="1.5"/>',
  settings: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>',
  moon: '<path d="M20 14.5A8 8 0 0 1 9.5 4a8 8 0 1 0 10.5 10.5z"/>',
  auto: '<circle cx="12" cy="12" r="9"/><path d="M12 3v18a9 9 0 0 0 0-18z" fill="currentColor"/>',
  folder: '<path d="M3 6.5a1.5 1.5 0 0 1 1.5-1.5h4l2 2h9A1.5 1.5 0 0 1 21 8.5v9a1.5 1.5 0 0 1-1.5 1.5h-15A1.5 1.5 0 0 1 3 17.5z"/>',
  note: '<path d="M5 4h10l4 4v12a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1z"/><path d="M15 4v4h4M8 12h8M8 16h5"/>',
  bell: '<path d="M6 9a6 6 0 1 1 12 0c0 5 2 6.5 2 6.5H4S6 14 6 9zM10 19a2 2 0 0 0 4 0"/>',
  calendar: '<rect x="3.5" y="5" width="17" height="15" rx="2"/><path d="M3.5 10h17M8 3v4M16 3v4"/>',
  music: '<path d="M9 18V5l11-2v13"/><circle cx="6" cy="18" r="3"/><circle cx="17" cy="16" r="3"/>',
  code: '<path d="m8 7-5 5 5 5M16 7l5 5-5 5M14 4l-4 16"/>',
  eyeoff: '<path d="M3 3l18 18M10.6 5.1A9.7 9.7 0 0 1 12 5c6 0 9.5 7 9.5 7a17 17 0 0 1-3 3.8M6.5 6.6C3.9 8.3 2.5 12 2.5 12S6 19 12 19a9 9 0 0 0 4.4-1.1M9.9 9.9a3 3 0 0 0 4.2 4.2"/>',
  ban: '<circle cx="12" cy="12" r="9"/><path d="m5.6 5.6 12.8 12.8"/>',
  ok: '<circle cx="12" cy="12" r="9"/><path d="m8 12 3 3 5-6"/>',
  power: '<path d="M12 3v9M6.3 6.3a8 8 0 1 0 11.4 0"/>',
  download: '<path d="M12 4v11M7 10l5 5 5-5M5 20h14"/>',
  key: '<circle cx="8" cy="15" r="4"/><path d="m11 12 9-9M17 6l3 3"/>',
  search: '<circle cx="11" cy="11" r="7"/><path d="m20 20-4-4"/>',
  edit: '<path d="M4 20h4L19 9l-4-4L4 16z"/>',
};
function icon(name) { return `<i data-icon="${name}"><svg viewBox="0 0 24 24">${ICONS[name] || ""}</svg></i>`; }
function hydrateIcons(root = document) {
  root.querySelectorAll("i[data-icon]:empty").forEach(el => { el.innerHTML = `<svg viewBox="0 0 24 24">${ICONS[el.dataset.icon] || ""}</svg>`; });
}

/* ------------------------------------------------------------------ utils */
const $ = (s, r = document) => r.querySelector(s);
const esc = s => String(s ?? "").replace(/[&<>"']/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const nf = new Intl.NumberFormat(LOCALE);
const nf1 = new Intl.NumberFormat(LOCALE, { maximumFractionDigits: 1 });
function fmtBytes(b) {
  if (!b) return "0 B";
  const u = ["B", "KB", "MB", "GB", "TB"]; let i = 0;
  while (b >= 1024 && i < u.length - 1) { b /= 1024; i++; }
  return nf1.format(b) + " " + u[i];
}
function fmtUptime(s) {
  const d = Math.floor(s / 86400), h = Math.floor(s % 86400 / 3600), m = Math.floor(s % 3600 / 60);
  if (d) return `${d}d ${h}h`;
  if (h) return `${h}h ${m}min`;
  return `${m}min`;
}
function fmtRate(kb) { return kb >= 1024 ? nf1.format(kb / 1024) + " MB/s" : nf1.format(kb) + " KB/s"; }
function fmtTime(t) { return new Date(t * 1000).toLocaleTimeString(LOCALE, { hour: "2-digit", minute: "2-digit" }); }
function since(iso) {
  if (!iso) return "";
  const s = (Date.now() - new Date(iso).getTime()) / 1000;
  return "há " + fmtUptime(Math.max(60, s));
}
function greeting() { const h = new Date().getHours(); return h < 12 ? "Bom dia" : h < 18 ? "Boa tarde" : "Boa noite"; }
function cssVar(n) { return getComputedStyle(document.documentElement).getPropertyValue(n).trim(); }

let toastTimer;
function toast(msg, err = false) {
  const t = $("#toast");
  t.textContent = msg; t.className = "toast show" + (err ? " err" : "");
  clearTimeout(toastTimer); toastTimer = setTimeout(() => t.className = "toast", 3200);
}

function modal(title, html) {
  $("#modal-title").textContent = title;
  $("#modal-body").innerHTML = html;
  $("#modal").classList.remove("hidden");
}
function closeModal() { $("#modal").classList.add("hidden"); }

/* ------------------------------------------------------------------ links (nome ou IP) */
let LINKS = {};
let DOMAIN = "phonelab.lan", SERVER_IP = "", HOST = "servidor", DEVICE = {}, PROTO = "http";
const appURL = h => `${PROTO}://${h}.${DOMAIN}`;
const viaName = () => { const h = location.hostname.toLowerCase(); return h === DOMAIN || h.endsWith("." + DOMAIN); };
async function loadLinks() { try { LINKS = await api("/api/links"); } catch { LINKS = {}; } }
/* Aberto pelo domínio (ex.: phonelab.lan) → mantém o nome. Aberto pelo IP → troca por http://IP:porta. */
function href(url) {
  if (viaName()) return url;
  try {
    const u = new URL(url);
    const port = LINKS[u.hostname.toLowerCase()];
    if (port && u.hostname.toLowerCase() !== location.hostname.toLowerCase()) return `http://${location.hostname}:${port}${u.pathname === "/" ? "" : u.pathname}`;
  } catch { }
  return url;
}

/* ------------------------------------------------------------------ api */
async function api(path, opts = {}) {
  const init = { credentials: "same-origin", headers: {} };
  if (opts.body !== undefined) {
    init.method = "POST"; init.headers["Content-Type"] = "application/json"; init.body = JSON.stringify(opts.body);
  }
  if (opts.method) init.method = opts.method;
  const r = await fetch(path, init);
  if (r.status === 401 && path !== "/api/login") { showLogin(); throw new Error("login necessário"); }
  let data = null;
  try { data = await r.json(); } catch { }
  if (!r.ok) throw new Error((data && data.error) || `erro ${r.status}`);
  return data;
}

/* ------------------------------------------------------------------ charts */
function niceMax(v) {
  if (v <= 0) return 1;
  const p = Math.pow(10, Math.floor(Math.log10(v)));
  for (const m of [1, 1.2, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10]) if (m * p >= v) return m * p;
  return 10 * p;
}

const observers = new WeakMap();
function onResize(el, fn) {
  if (observers.has(el)) observers.get(el).disconnect();
  let w = el.clientWidth;
  const ro = new ResizeObserver(() => { if (el.clientWidth !== w) { w = el.clientWidth; fn(); } });
  ro.observe(el); observers.set(el, ro);
}

/* lineChart: times[] (unix s), series[{name,color,values}] */
function lineChart(el, o) {
  const draw = () => {
    const W = el.clientWidth || 300, H = o.height ? Math.round(o.height * Math.min(1.5, Math.max(1, W / 620))) : Math.round(Math.max(170, Math.min(230, W * .3)));
    const padR = 8, padT = 8, padB = 22;
    const n = o.times.length;
    if (n < 2) { el.innerHTML = `<div class="empty" style="height:${H}px;display:grid;place-items:center">Coletando dados…</div>`; return; }
    const all = o.series.flatMap(s => s.values).filter(v => v != null && v >= 0);
    const yMax = o.yMax ?? niceMax(Math.max(...all, o.yMinMax || 1));
    const yMin = o.yMin ?? 0;
    const fmt = o.fmt || (v => nf1.format(v));
    const padL = 14 + 6.4 * Math.max(...[0, 1, 2, 3, 4].map(k => String(fmt(yMin + (yMax - yMin) * k / 4, true)).length));
    const x = i => padL + (W - padL - padR) * i / (n - 1);
    const y = v => padT + (H - padT - padB) * (1 - (v - yMin) / (yMax - yMin || 1));
    let g = "";
    for (let k = 0; k <= 4; k++) {
      const v = yMin + (yMax - yMin) * k / 4, yy = y(v);
      g += `<line class="gridline" x1="${padL}" x2="${W - padR}" y1="${yy}" y2="${yy}"/>`;
      g += `<text class="axis" x="${padL - 8}" y="${yy + 4}" text-anchor="end">${esc(fmt(v, true))}</text>`;
    }
    const ticks = Math.min(5, n - 1);
    for (let k = 0; k <= ticks; k++) {
      const i = Math.round((n - 1) * k / ticks);
      g += `<text class="axis" x="${x(i)}" y="${H - 4}" text-anchor="${k === 0 ? "start" : k === ticks ? "end" : "middle"}">${fmtTime(o.times[i])}</text>`;
    }
    let defs = "", paths = "";
    o.series.forEach((s, si) => {
      const pts = s.values.map((v, i) => v == null || v < 0 ? null : [x(i), y(Math.min(v, yMax))]);
      let d = "", started = false;
      pts.forEach(p => { if (!p) { started = false; return; } d += (started ? "L" : "M") + p[0].toFixed(1) + " " + p[1].toFixed(1); started = true; });
      const id = "g" + Math.random().toString(36).slice(2);
      if (o.area !== false && o.series.length <= 2) {
        defs += `<linearGradient id="${id}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="${s.color}" stop-opacity=".18"/><stop offset="1" stop-color="${s.color}" stop-opacity="0"/></linearGradient>`;
        const valid = pts.filter(Boolean);
        if (valid.length > 1) paths += `<path d="${d}L${valid[valid.length - 1][0]} ${y(yMin)}L${valid[0][0]} ${y(yMin)}Z" fill="url(#${id})"/>`;
      }
      paths += `<path d="${d}" fill="none" stroke="${s.color}" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"/>`;
    });
    el.innerHTML = `<svg viewBox="0 0 ${W} ${H}" height="${H}"><defs>${defs}</defs>${g}${paths}<g class="hover"></g><rect x="${padL}" y="0" width="${W - padL - padR}" height="${H - padB}" fill="transparent"/></svg><div class="tip hidden"></div>`;
    const svg = el.querySelector("svg"), hov = el.querySelector(".hover"), tip = el.querySelector(".tip");
    const move = ev => {
      const r = svg.getBoundingClientRect();
      const px = (ev.touches ? ev.touches[0].clientX : ev.clientX) - r.left;
      const i = Math.max(0, Math.min(n - 1, Math.round((px - padL) / (W - padL - padR) * (n - 1))));
      let h = `<line class="cross" x1="${x(i)}" x2="${x(i)}" y1="${padT}" y2="${H - padB}"/>`;
      let t = `<div style="opacity:.7;margin-bottom:3px">${fmtTime(o.times[i])}</div>`;
      o.series.forEach(s => {
        const v = s.values[i]; if (v == null || v < 0) return;
        h += `<circle cx="${x(i)}" cy="${y(Math.min(v, yMax))}" r="3.5" fill="${s.color}" stroke="${cssVar("--surface")}" stroke-width="2"/>`;
        t += `<div class="k"><span class="sw" style="background:${s.color}"></span>${esc(s.name)}: <b>${esc(fmt(v))}</b></div>`;
      });
      hov.innerHTML = h; tip.innerHTML = t; tip.classList.remove("hidden");
      tip.style.left = Math.max(70, Math.min(W - 70, x(i))) + "px"; tip.style.top = padT + 8 + "px";
    };
    svg.addEventListener("mousemove", move); svg.addEventListener("touchmove", move, { passive: true });
    svg.addEventListener("mouseleave", () => { hov.innerHTML = ""; tip.classList.add("hidden"); });
  };
  draw(); onResize(el, draw);
}

/* barChart: labels[], series[{name,color,values}] drawn overlapping (2nd on top of 1st) */
function barChart(el, o) {
  const draw = () => {
    const W = el.clientWidth || 300, H = Math.round((o.height || 170) * Math.min(1.5, Math.max(1, W / 700))), padL = 40, padR = 4, padT = 8, padB = 22;
    const n = o.labels.length;
    if (!n) { el.innerHTML = `<div class="empty">Sem dados</div>`; return; }
    const yMax = niceMax(Math.max(...o.series.flatMap(s => s.values), 1));
    const bw = (W - padL - padR) / n, gap = Math.max(1.5, bw * .22);
    const y = v => padT + (H - padT - padB) * (1 - v / yMax);
    let g = "";
    for (let k = 0; k <= 4; k++) {
      const v = yMax * k / 4, yy = y(v);
      g += `<line class="gridline" x1="${padL}" x2="${W - padR}" y1="${yy}" y2="${yy}"/><text class="axis" x="${padL - 8}" y="${yy + 4}" text-anchor="end">${nf.format(Math.round(v))}</text>`;
    }
    const step = Math.ceil(n / 6);
    o.labels.forEach((l, i) => { if (i % step === 0 || i === n - 1) g += `<text class="axis" x="${padL + bw * i + bw / 2}" y="${H - 4}" text-anchor="middle">${esc(l)}</text>`; });
    let bars = "";
    o.series.forEach(s => s.values.forEach((v, i) => {
      const yy = y(v), h = Math.max(0, H - padB - yy);
      bars += `<rect x="${padL + bw * i + gap / 2}" y="${yy}" width="${Math.max(1, bw - gap)}" height="${h}" rx="${Math.min(3, (bw - gap) / 2)}" fill="${s.color}"/>`;
    }));
    el.innerHTML = `<svg viewBox="0 0 ${W} ${H}" height="${H}">${g}${bars}<g class="hover"></g><rect x="${padL}" y="0" width="${W - padL - padR}" height="${H - padB}" fill="transparent"/></svg><div class="tip hidden"></div>`;
    const svg = el.querySelector("svg"), hov = el.querySelector(".hover"), tip = el.querySelector(".tip");
    const move = ev => {
      const r = svg.getBoundingClientRect();
      const px = (ev.touches ? ev.touches[0].clientX : ev.clientX) - r.left;
      const i = Math.max(0, Math.min(n - 1, Math.floor((px - padL) / bw)));
      hov.innerHTML = `<rect x="${padL + bw * i}" y="${padT}" width="${bw}" height="${H - padT - padB}" fill="${cssVar("--text")}" opacity=".05"/>`;
      tip.innerHTML = `<div style="opacity:.7;margin-bottom:3px">${esc(o.labels[i])}</div>` + o.series.map(s => `<div class="k"><span class="sw" style="background:${s.color}"></span>${esc(s.name)}: <b>${nf.format(s.values[i])}</b></div>`).join("");
      tip.classList.remove("hidden");
      tip.style.left = Math.max(70, Math.min(W - 70, padL + bw * i + bw / 2)) + "px"; tip.style.top = padT + 8 + "px";
    };
    svg.addEventListener("mousemove", move); svg.addEventListener("touchmove", move, { passive: true });
    svg.addEventListener("mouseleave", () => { hov.innerHTML = ""; tip.classList.add("hidden"); });
  };
  draw(); onResize(el, draw);
}

function sparkline(el, values, color) {
  const draw = () => {
    const W = el.clientWidth || 200, H = el.clientHeight || 34;
    const v = values.filter(x => x != null && x >= 0);
    if (v.length < 2) { el.innerHTML = ""; return; }
    const hi = Math.max(...v), lo = Math.min(...v), pad = Math.max((hi - lo) * .25, hi * .05, .5);
    const max = hi + pad, min = Math.max(0, lo - pad);
    const x = i => W * i / (v.length - 1), y = val => H - 2 - (H - 4) * (val - min) / (max - min || 1);
    const d = v.map((val, i) => (i ? "L" : "M") + x(i).toFixed(1) + " " + y(val).toFixed(1)).join("");
    const id = "s" + Math.random().toString(36).slice(2);
    el.innerHTML = `<svg viewBox="0 0 ${W} ${H}" height="${H}" preserveAspectRatio="none" style="display:block;width:100%"><defs><linearGradient id="${id}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="${color}" stop-opacity=".2"/><stop offset="1" stop-color="${color}" stop-opacity="0"/></linearGradient></defs><path d="${d}L${W} ${H}L0 ${H}Z" fill="url(#${id})"/><path d="${d}" fill="none" stroke="${color}" stroke-width="1.6"/></svg>`;
  };
  draw(); onResize(el, draw);
}

function donut(pct, color, label) {
  const r = 48, c = 2 * Math.PI * r, p = Math.max(0, Math.min(100, pct || 0));
  return `<div class="donut"><svg viewBox="0 0 116 116">
    <circle cx="58" cy="58" r="${r}" fill="none" stroke="${cssVar("--surface-2")}" stroke-width="11"/>
    <circle cx="58" cy="58" r="${r}" fill="none" stroke="${color}" stroke-width="11" stroke-linecap="round" stroke-dasharray="${c * p / 100} ${c}"/>
  </svg><div class="center"><div><b>${nf1.format(p)}%</b><small>${esc(label)}</small></div></div></div>`;
}

function hourLabels(n) {
  const now = new Date(); now.setMinutes(0, 0, 0);
  return Array.from({ length: n }, (_, i) => {
    const d = new Date(now.getTime() - (n - 1 - i) * 3600e3);
    return String(d.getHours()).padStart(2, "0") + "h";
  });
}

/* ------------------------------------------------------------------ domain helpers */
const SVC_NAMES = {
  adguardhome: "AdGuard Home", caddy: "Caddy", netdata: "Netdata", painel: "Painel",
  carga: "Corrente de carga", nftables: "Firewall", sshd: "SSH", NetworkManager: "Rede (Wi-Fi)", phonelab: "PhoneLab",
  filebrowser: "File Browser", syncthing: "Syncthing", memos: "Memos", ntfy: "ntfy", radicale: "Radicale", navidrome: "Navidrome", forgejo: "Forgejo",
  "phonelab-smb": "Pasta compartilhada (Samba)",
};
const SVC_WARN = {
  adguardhome: "Parar o AdGuard derruba o DNS da casa: nenhum aparelho vai conseguir abrir sites até ele voltar.",
  caddy: "Parar o Caddy derruba os endereços .lan. O painel continua acessível em http://IP:8090.",
  NetworkManager: "Parar a rede tira o servidor do Wi-Fi e você perde o acesso a ele até reiniciar.",
  sshd: "Parar o SSH impede o acesso pelo terminal.",
  painel: "O painel vai fechar e só volta se você iniciá-lo pelo SSH.",
  nftables: "Parar o firewall libera todas as portas do servidor na rede.",
};
function svcBadge(s) {
  if (!s.exists) return `<span class="badge">não instalado</span>`;
  if (s.active === "active") return `<span class="badge good"><span class="dot"></span>rodando</span>`;
  if (s.active === "failed") return `<span class="badge bad"><span class="dot"></span>falhou</span>`;
  if (s.active === "activating" || s.active === "reloading") return `<span class="badge warn"><span class="dot"></span>iniciando</span>`;
  return `<span class="badge"><span class="dot"></span>parado</span>`;
}
const CONDITION_TEXT = {
  normal: "Condição normal: a bateria está boa para ficar na tomada.",
  desgastada: "Desgastada: ela segura menos carga, então numa queda de energia o servidor fica ligado por menos tempo. Fique de olho no inchaço.",
  critico: "Crítica: baterias assim têm mais risco de inchar. Verifique se a tampa ou a tela está levantando e considere trocar.",
};
function condBadge(c) {
  const m = { normal: ["good", "Normal"], desgastada: ["warn", "Desgastada"], critico: ["bad", "Crítico"] }[c];
  return m ? `<span class="badge ${m[0]}">${m[1]}</span>` : "";
}
function batStatus(b) {
  return { Charging: "Carregando", Discharging: "Descarregando", Full: "Cheia", "Not charging": "Sem carregar" }[b.status] || b.status || "—";
}
function tempColor(t) { return t >= 60 ? "var(--bad)" : t >= 48 ? "var(--warn)" : "var(--good)"; }

/* ------------------------------------------------------------------ router */
let timers = [];
function every(ms, fn) { timers.push(setInterval(fn, ms)); }
function clearTimers() { timers.forEach(clearInterval); timers = []; }

const routes = { "": "home", sistema: "sistema", dns: "dns", apps: "apps", servicos: "servicos", caddy: "caddy", ajustes: "ajustes", roteador: "roteador" };
const pages = {};
let caddyDirty = false;

function route() {
  const key = location.hash.replace(/^#\/?/, "").split("/")[0];
  const name = routes[key] || "home";
  if (route.current === "caddy" && name !== "caddy" && caddyDirty && !confirm("Descartar as alterações não aplicadas no Caddyfile?")) {
    history.replaceState(null, "", "#/caddy"); return;
  }
  caddyDirty = false;
  route.current = name;
  clearTimers();
  document.querySelectorAll("#nav a").forEach(a => a.classList.toggle("active", a.dataset.route === name));
  $("#view").innerHTML = `<div class="skeleton">Carregando…</div>`;
  window.scrollTo(0, 0);
  pages[name]().catch(e => { if (e.message !== "login necessário") $("#view").innerHTML = `<div class="notice">${icon("alert")}<div>${esc(e.message)}</div></div>`; });
}

/* ------------------------------------------------------------------ page: home */
pages.home = async function () {
  const [sum, hist] = await Promise.all([api("/api/summary"), api("/api/history?range=1h")]);
  $("#brand-host").textContent = sum.host; $("#brand-ip").textContent = sum.ip || "—";
  const view = $("#view");
  view.innerHTML = `
    <div class="page-head">
      <div><h1>${greeting()}</h1><p>${esc(sum.host)} · ${esc(sum.ip)} · ligado há <span id="h-up">${fmtUptime(sum.uptime)}</span><span id="h-wifi"></span></p></div>
    </div>
    <div class="shortcuts" id="h-short" style="margin-bottom:16px"></div>
    <div class="grid g4 keep2">
      <div class="card stat"><div class="label">${icon("cpu")}CPU</div><div class="value" id="h-cpu"></div><div class="spark" id="h-cpu-sp"></div></div>
      <div class="card stat"><div class="label">${icon("memory")}Memória</div><div class="value" id="h-mem"></div><div class="foot" id="h-mem-f"></div><div class="bar"><span id="h-mem-b"></span></div></div>
      <div class="card stat"><div class="label">${icon("thermo")}Temperatura</div><div class="value" id="h-temp"></div><div class="spark" id="h-temp-sp"></div></div>
      <div class="card stat"><div class="label">${icon("battery")}Bateria</div><div class="value" id="h-bat"></div><div class="foot" id="h-bat-f"></div><div class="bar"><span id="h-bat-b"></span></div></div>
    </div>

    <div class="grid g3 section">
      <div class="card span2">
        <div class="card-head"><h2>Bloqueio de anúncios</h2><div id="h-prot"></div></div>
        <div id="h-dns"></div>
      </div>
      <div class="card">
        <div class="card-head"><h2>Serviços</h2><a class="sub" href="#/servicos">ver todos →</a></div>
        <div id="h-svcs"></div>
      </div>
    </div>


    <div class="grid auto section">
      <div class="card">
        <div class="card-head"><h2>Processador e memória</h2><div class="legend"><span><span class="sw" style="background:var(--c1)"></span>CPU</span><span><span class="sw" style="background:var(--c2)"></span>Memória</span></div></div>
        <div class="chart" id="h-chart"></div>
      </div>
      <div class="card">
        <div class="card-head"><h2>Rede (Wi-Fi)</h2><div class="legend"><span><span class="sw" style="background:var(--c3)"></span>Recebido</span><span><span class="sw" style="background:var(--c4)"></span>Enviado</span></div></div>
        <div class="chart" id="h-net"></div>
      </div>
      <div class="card wide">
        <div class="card-head"><h2>Temperatura e bateria</h2><div class="legend"><span><span class="sw" style="background:var(--warn)"></span>Temperatura (°C)</span><span><span class="sw" style="background:var(--good)"></span>Bateria (%)</span></div></div>
        <div class="chart" id="h-tb"></div>
      </div>
    </div>`;

  const shortcuts = [
    ...(sum.shortcuts || []).map(s => ({ ...s, ext: true })),
    { name: "Serviços", url: "#/servicos", icon: "layers", desc: "Iniciar, parar e ver logs" },
    { name: "Caddy", url: "#/caddy", icon: "globe", desc: "Endereços e proxy" },
  ];
  $("#h-short").innerHTML = shortcuts.map(s => `
    <a class="shortcut" href="${esc(s.ext ? href(s.url) : s.url)}" ${s.ext ? 'target="_blank" rel="noopener"' : ""}>
      <div class="ico">${icon(s.icon || "globe")}</div>
      <div><b>${esc(s.name)}</b><small>${esc(s.desc || href(s.url))}</small></div>
      ${s.ext ? icon("external").replace("<i ", '<i class="ext" ') : ""}
    </a>`).join("");

  const fill = (sum, hist) => {
    const n = sum.now;
    $("#h-up").textContent = fmtUptime(sum.uptime);
    $("#h-wifi").innerHTML = sum.wifi && sum.wifi.ok ? ` · ${wifiBars(sum.wifi.signal)}Wi-Fi ${sum.wifi.signal}%` : "";
    $("#h-cpu").innerHTML = `${nf1.format(n.cpu)}<small>%</small>`;
    sparkline($("#h-cpu-sp"), hist.slice(-60).map(s => s.cpu), cssVar("--c1"));
    const mp = sum.mem.total ? 100 * sum.mem.used / sum.mem.total : 0;
    $("#h-mem").innerHTML = `${nf1.format(mp)}<small>%</small>`;
    $("#h-mem-f").textContent = `${fmtBytes(sum.mem.used)} de ${fmtBytes(sum.mem.total)}`;
    $("#h-mem-b").style.width = mp + "%";
    $("#h-temp").innerHTML = n.temp >= 0 ? `${nf1.format(n.temp)}<small>°C</small>` : `—`;
    $("#h-temp").style.color = n.temp >= 0 ? tempColor(n.temp) : "";
    sparkline($("#h-temp-sp"), hist.slice(-60).map(s => s.temp), cssVar("--c2"));
    const b = sum.battery;
    if (b.present) {
      $("#h-bat").innerHTML = `${b.capacity}<small>%</small>`;
      $("#h-bat-f").innerHTML = (b.charging ? icon("bolt").replace("<i ", '<i style="width:12px;height:12px;vertical-align:-1px;color:var(--good)" ') + " " : "") + esc(b.paused ? "Pausada no limite" : batStatus(b)) + (b.limit < 100 ? ` · limite ${b.limit}%` : "") + (b.temp_c >= 0 ? ` · ${nf1.format(b.temp_c)} °C` : "") + (b.condition && b.condition !== "normal" ? " " + condBadge(b.condition) : "");
      const bb = $("#h-bat-b"); bb.style.width = b.capacity + "%";
      bb.style.background = b.capacity < 20 ? "var(--bad)" : b.charging ? "var(--good)" : "var(--accent)";
    } else { $("#h-bat").textContent = "—"; $("#h-bat-f").textContent = "Sem leitura"; }

    const d = sum.dns;
    if (d.missing) {
      $("#h-prot").innerHTML = `<span class="badge">sem bloqueador</span>`;
      $("#h-dns").innerHTML = `<div class="notice" style="margin:0">${icon("shield")}<div>O bloqueio de anúncios ainda não está instalado. <a href="#/apps" style="text-decoration:underline">Instale o AdGuard Home na Loja</a>: o PhoneLab configura tudo sozinho.</div></div>`;
    } else if (!d.ok) {
      $("#h-prot").innerHTML = `<span class="badge bad">sem conexão</span>`;
      $("#h-dns").innerHTML = `<div class="notice" style="margin:0">${icon("alert")}<div>Não consegui falar com o AdGuard: ${esc(d.error)}</div></div>`;
    } else {
      $("#h-prot").innerHTML = d.protection ? `<span class="badge good"><span class="dot"></span>Proteção ativa</span>` : `<span class="badge warn"><span class="dot"></span>Proteção pausada</span>`;
      $("#h-dns").innerHTML = `
        <div class="donut-wrap">
          ${donut(d.blocked_pct, cssVar("--c1"), "bloqueado")}
          <div class="kv">
            <div><span class="k">Consultas (24h)</span><span class="v">${nf.format(d.queries)}</span></div>
            <div><span class="k">Bloqueadas</span><span class="v">${nf.format(d.blocked)}</span></div>
            <div><span class="k">Tempo médio</span><span class="v">${nf1.format(d.avg_ms)} ms</span></div>
            <div><span class="k">Mais bloqueado</span><span class="v" style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;max-width:60%">${esc(d.top_blocked?.[0]?.name || "—")}</span></div>
          </div>
        </div>
        <div class="chart section" id="h-dns-chart"></div>`;
      barChart($("#h-dns-chart"), {
        height: 120, labels: hourLabels((d.hourly_queries || []).length),
        series: [{ name: "Consultas", color: cssVar("--accent-soft"), values: d.hourly_queries || [] }, { name: "Bloqueadas", color: cssVar("--c1"), values: d.hourly_blocked || [] }],
      });
    }
    $("#h-svcs").innerHTML = sum.services.filter(s => s.exists).map(s => `<div class="svc-mini"><span>${esc(SVC_NAMES[s.name] || s.name)}</span>${svcBadge(s)}</div>`).join("") || `<div class="empty">Nenhum serviço</div>`;

    const times = hist.map(s => s.t);
    lineChart($("#h-chart"), { times, yMax: 100, fmt: v => nf1.format(v) + "%", series: [{ name: "CPU", color: cssVar("--c1"), values: hist.map(s => s.cpu) }, { name: "Memória", color: cssVar("--c2"), values: hist.map(s => s.mem) }] });
    lineChart($("#h-tb"), { times, yMax: 100, series: [{ name: "Temperatura °C", color: cssVar("--warn"), values: hist.map(s => s.temp) }, { name: "Bateria %", color: cssVar("--good"), values: hist.map(s => s.bat) }] });
    lineChart($("#h-net"), { times, fmt: v => fmtRate(v), series: [{ name: "Recebido", color: cssVar("--c3"), values: hist.map(s => s.rx) }, { name: "Enviado", color: cssVar("--c4"), values: hist.map(s => s.tx) }] });
  };
  fill(sum, hist);
  every(10000, async () => {
    try { const [s, h] = await Promise.all([api("/api/summary"), api("/api/history?range=1h")]); if (route.current === "home") fill(s, h); } catch { }
  });
};

/* ------------------------------------------------------------------ page: sistema */
pages.sistema = async function () {
  let range = "1h";
  try { if (localStorage.getItem("phonelab-range") === "24h") range = "24h"; } catch { } // a escolha fica salva neste navegador
  const view = $("#view");
  view.innerHTML = `
    <div class="page-head">
      <div><h1>Sistema</h1><p>Uso do servidor ao longo do tempo</p></div>
      <div class="seg" id="s-range"><button data-r="1h" class="${range === "1h" ? "on" : ""}">1 hora</button><button data-r="24h" class="${range === "24h" ? "on" : ""}">24 horas</button></div>
    </div>
    <div class="grid" style="grid-template-columns:repeat(auto-fit,minmax(min(100%,300px),1fr))">
      <div class="card"><div class="card-head"><h2>${icon("clock")} Informações</h2></div><div class="kv" id="s-info"></div></div>
      <div class="card"><div class="card-head"><h2>Armazenamento</h2></div><div id="s-disk"></div></div>
      <div class="card"><div class="card-head"><h2>Bateria</h2><span id="s-bat-badge"></span></div><div id="s-bat"></div></div>
      <div class="card"><div class="card-head"><h2>${icon("wifi")} Wi-Fi</h2><span id="s-wifi-badge"></span></div><div id="s-wifi"></div></div>
    </div>
    <div class="grid auto section">
      <div class="card"><div class="card-head"><h2>CPU</h2><span class="sub" id="s-cpu-now"></span></div><div class="chart" id="s-cpu"></div></div>
      <div class="card"><div class="card-head"><h2>Memória</h2><span class="sub" id="s-mem-now"></span></div><div class="chart" id="s-mem"></div></div>
      <div class="card"><div class="card-head"><h2>Temperatura</h2><div class="legend"><span><span class="sw" style="background:var(--warn)"></span>CPU</span><span><span class="sw" style="background:var(--c4)"></span>Bateria</span><span class="sub" id="s-temp-now"></span></div></div><div class="chart" id="s-temp"></div></div>
      <div class="card"><div class="card-head"><h2>Nível da bateria</h2><span class="sub" id="s-bat-now"></span></div><div class="chart" id="s-batc"></div></div>
      <div class="card wide wide2"><div class="card-head"><h2>Rede (Wi-Fi)</h2><div class="legend"><span><span class="sw" style="background:var(--c3)"></span>Recebido</span><span><span class="sw" style="background:var(--c4)"></span>Enviado</span></div></div><div class="chart" id="s-net"></div></div>
    </div>`;

  const load = async () => {
    const [sum, hist, ex] = await Promise.all([api("/api/summary"), api("/api/history?range=" + range), api("/api/system/extras").catch(() => null)]);
    if (route.current !== "sistema") return;
    const times = hist.map(s => s.t), n = sum.now, b = sum.battery, pct = v => nf1.format(v) + "%";
    const svcs = sum.services || [], svcOn = svcs.filter(s => s.active === "active").length, svcBad = svcs.filter(s => s.active === "failed").length;
    const ghz = mhz => nf1.format(mhz / 1000) + " GHz";
    const ago = t => { const m = Math.round((Date.now() / 1000 - t) / 60); return m < 60 ? `há ${m} min` : `às ${new Date(t * 1000).toLocaleTimeString(LOCALE, { hour: "2-digit", minute: "2-digit" })}`; };
    $("#s-info").innerHTML = `
      ${ex && ex.model ? `<div><span class="k">Celular</span><span class="v">${esc(ex.model)}</span></div>` : ""}
      <div><span class="k">Nome</span><span class="v">${esc(sum.host)}</span></div>
      <div><span class="k">IP</span><span class="v">${esc(sum.ip)}</span></div>
      <div><span class="k">Ligado há</span><span class="v">${fmtUptime(sum.uptime)}</span></div>
      <div><span class="k">Carga (1/5/15 min)</span><span class="v">${esc((sum.load || []).join(" · "))}</span></div>
      <div><span class="k">Memória</span><span class="v">${fmtBytes(sum.mem.used)} / ${fmtBytes(sum.mem.total)}</span></div>
      ${ex && ex.soc ? `<div><span class="k">Processador</span><span class="v">${esc(ex.soc)}</span></div>` : ""}
      ${ex ? `<div><span class="k">Núcleos</span><span class="v">${esc(ex.core_types || ex.cores + " núcleos")} · ${ex.bits} bits${ex.mhz ? ` · ${ghz(ex.mhz)} agora${ex.max_mhz ? ` (máx. ${ghz(ex.max_mhz)})` : ""}` : ""}</span></div>` : ""}
      ${n && n.temp > 0 ? `<div><span class="k">Temperatura da CPU</span><span class="v" style="color:${tempColor(n.temp)}">${nf1.format(n.temp)} °C</span></div>` : ""}
      ${ex ? `<div><span class="k">Sistema</span><span class="v">${esc(ex.os)}</span></div>
      <div><span class="k">Kernel</span><span class="v mono">${esc(ex.kernel)}</span></div>
      <div><span class="k">PhoneLab</span><span class="v">${esc(ex.version)}</span></div>` : ""}
      <div><span class="k">Última reinicialização</span><span class="v">${new Date(Date.now() - sum.uptime * 1000).toLocaleString(LOCALE, { day: "2-digit", month: "2-digit", hour: "2-digit", minute: "2-digit" })}</span></div>
      <div><span class="k">Serviços</span><span class="v"><a href="#/servicos" style="text-decoration:underline">${svcOn} rodando</a>${svcBad ? ` · <span style="color:var(--bad)">${svcBad} com falha</span>` : ""}</span></div>`;
    const dp = sum.disk.total ? 100 * sum.disk.used / sum.disk.total : 0;
    $("#s-disk").innerHTML = `<div class="stat"><div class="value" style="margin-top:0">${nf1.format(dp)}<small>% usado</small></div><div class="foot">${fmtBytes(sum.disk.used)} de ${fmtBytes(sum.disk.total)} · ${fmtBytes(sum.disk.total - sum.disk.used)} livres</div><div class="bar"><span style="width:${dp}%;background:${dp > 90 ? "var(--bad)" : "var(--accent)"}"></span></div></div>`;
    if (ex && ex.storage) {
      const st = ex.storage, parts = (st.parts || []).filter(p => p.bytes > 0).sort((a, b) => b.bytes - a.bytes), mx = Math.max(1, ...parts.map(p => p.bytes));
      const fc = st.forecast_days > 0
        ? (st.forecast_days > 730 ? "No ritmo atual, leva mais de 2 anos para encher." : `No ritmo atual, enche em ~${st.forecast_days > 60 ? Math.round(st.forecast_days / 30) + " meses" : Math.max(1, Math.round(st.forecast_days)) + " dias"}.`)
        : st.history_hours >= 6 ? "Uso estável nas últimas horas." : "A previsão aparece depois de algumas horas de histórico.";
      $("#s-disk").insertAdjacentHTML("beforeend", `
        <h3 style="margin:16px 0 8px;font-size:13px">O que ocupa espaço</h3>
        <div class="kv">${parts.map(p => `<div><span class="k">${esc(p.name)}</span><span class="v">${fmtBytes(p.bytes)}</span></div><div class="bar" style="margin:-4px 0 6px;height:4px"><span style="width:${100 * p.bytes / mx}%"></span></div>`).join("")}</div>
        <p class="muted-sm" style="margin:10px 0">${fc}</p>
        <button class="btn" id="s-clean">${icon("trash")}Liberar espaço</button>
        <p class="muted-sm" style="margin:6px 0 0">Apaga logs antigos do sistema (fica o último 50 MB) e o cache de pacotes. Não mexe nos apps nem nos dados.</p>`);
      $("#s-clean").onclick = async () => {
        if (!confirm("Liberar espaço?\n\nApaga os logs antigos do sistema e o cache de pacotes. Apps, dados e configurações não são afetados.")) return;
        try { const r = await api("/api/system/cleanup", { body: {} }); await runJob(r.job, "Liberar espaço"); load(); } catch (err) { toast(err.message, true); }
      };
    }
    if (b.present) {
      $("#s-bat-badge").innerHTML = b.paused ? `<span class="badge">${icon("check")}Pausada no limite</span>` : b.charging ? `<span class="badge good">${icon("bolt")}${esc(batStatus(b))}</span>` : `<span class="badge ${b.status === "Discharging" ? "warn" : ""}">${b.status === "Discharging" ? icon("battery") : ""}${esc(batStatus(b))}</span>`;
      $("#s-bat").innerHTML = `
        <div class="kv">
          <div><span class="k">Carga</span><span class="v">${b.capacity}%${b.health_estimated ? ` <span class="muted-sm">(leitura do kernel: ${b.raw}%)</span>` : ""}</span></div>
          <div><span class="k">Tensão</span><span class="v">${nf1.format(b.voltage_v)} V</span></div>
          <div><span class="k">Corrente de entrada</span><span class="v">${nf.format(b.input_ma)} mA</span></div>
          ${b.temp_c >= 0 ? `<div><span class="k">Temperatura <span class="muted-sm">(estimada)</span></span><span class="v" style="color:${b.temp_c >= 45 ? "var(--bad)" : b.temp_c >= 40 ? "var(--warn)" : "inherit"}">${nf1.format(b.temp_c)} °C</span></div>` : ""}
          ${b.device_c >= 0 ? `<div><span class="k">Interior do aparelho</span><span class="v">${nf1.format(b.device_c)} °C</span></div>` : ""}
          ${b.health_pct >= 0 ? `<div><span class="k">Saúde da bateria${b.health_estimated ? ` <span class="muted-sm">(estimada)</span>` : ""}</span><span class="v">${nf1.format(b.health_pct)}%${b.cycles >= 0 ? ` · ${nf.format(b.cycles)} ciclos` : ""} ${condBadge(b.condition)}</span></div>` : ""}
          ${b.thermal ? `<div><span class="k">Estado térmico</span><span class="v">${b.thermal === "normal" ? `<span class="badge good">normal</span>` : `<span class="badge bad">${esc(b.thermal)}</span>`}</span></div>` : ""}
        </div>
        ${b.limit_mode ? `<div style="border-top:1px solid var(--border);padding-top:12px;margin-top:12px">
          <b style="font-weight:600">Limite de carga</b>
          <div class="muted" style="font-size:12px;margin-bottom:10px">${b.measuring ? (b.limit >= 100 ? "Medindo a saúde da bateria: a carga vai até o fim." : `Medindo a saúde da bateria: o limite volta para ${b.limit}% quando a bateria encher.`) : b.limit >= 100 ? "Carrega até 100%." : `Para de carregar em ${b.limit}% e volta em ${b.limit - 5}%. Ligado na tomada o tempo todo, isso preserva a bateria.`}${b.limit_mode === "tensao" ? " (modo aproximado: este kernel não permite pausar a carga)" : ""}</div>
          <div class="seg" id="s-lim">${[60, 70, 80, 90, 100].map(v => `<button data-l="${v}" class="${(b.measuring ? v === 100 : b.limit === v) ? "on" : ""}" ${b.measuring ? "disabled" : ""}>${v === 100 ? "Sem limite" : v + "%"}</button>`).join("")}</div>
        </div>` : ""}
        ${b.limit_mode === "software" || b.health_estimated ? `<div style="border-top:1px solid var(--border);padding-top:12px;margin-top:12px">
          <b style="font-weight:600">Saúde da bateria</b>
          <div class="muted" style="font-size:12px;margin-bottom:10px">${b.measuring
            ? "Medindo: a carga foi liberada até o fim. Quando o carregador avisar que encheu, o painel guarda a medição e volta ao seu limite (até 6 horas)."
            : b.health_estimated
              ? `${CONDITION_TEXT[b.condition] || ""} Carregada até o fim, a bateria chega a ${nf1.format(b.health_pct)}% — esse é o novo 100% do painel, e o limite de carga vale nessa escala. Medida em ${new Date(b.health_at).toLocaleDateString(LOCALE)}. Estimativa: este aparelho calcula a carga pela tensão.`
              : "Carrega a bateria até o fim uma vez para descobrir até onde ela chega. Esse máximo vira o novo 100% do painel, como a saúde da bateria do iPhone."}</div>
          <div class="form-row">
            ${b.measuring ? `<button class="btn" data-m="cancel">Cancelar medição</button>` : b.limit_mode === "software" ? `<button class="btn" data-m="start">${b.health_estimated ? "Medir de novo" : "Medir saúde da bateria"}</button>` : ""}
            ${b.health_estimated && !b.measuring ? `<button class="btn" data-m="reset">Esquecer medições</button>` : ""}
          </div>
        </div>` : ""}`;
      document.querySelectorAll("#s-bat [data-m]").forEach(btn => btn.onclick = async () => {
        const action = btn.dataset.m;
        if (action === "start" && !confirm("Medir a saúde da bateria?\n\nO limite de carga fica desligado até a bateria encher (pode levar algumas horas). Depois o painel volta ao seu limite sozinho.")) return;
        if (action === "reset" && !confirm("Esquecer as medições?\n\nUse quando trocar a bateria. O painel volta a mostrar a leitura do kernel até medir de novo.")) return;
        try { await api("/api/battery/measure", { body: { action } }); toast({ start: "Medição iniciada", cancel: "Medição cancelada", reset: "Medições apagadas" }[action]); load(); }
        catch (err) { toast(err.message, true); }
      });
      if ($("#s-lim")) $("#s-lim").onclick = async e => {
        const l = +e.target.dataset.l; if (!l) return;
        try { await api("/api/battery/limit", { body: { limit: l } }); toast(l >= 100 ? "Carregando até 100%" : `Limite de carga em ${l}%`); load(); }
        catch (err) { toast(err.message, true); }
      };
    } else { $("#s-bat").innerHTML = `<div class="empty">Sem leitura da bateria</div>`; }

    const wf = sum.wifi || {};
    if (wf.ok) {
      const q = wf.signal >= 70 ? ["good", "Ótimo"] : wf.signal >= 50 ? ["good", "Bom"] : wf.signal >= 35 ? ["warn", "Fraco"] : ["bad", "Ruim"];
      $("#s-wifi-badge").innerHTML = `<span class="badge ${q[0]}">${q[1]}</span>`;
      $("#s-wifi").innerHTML = `<div class="stat"><div class="value" style="margin-top:0">${wifiBars(wf.signal)}${wf.signal}<small>% de sinal</small></div></div>
        <div class="kv" style="margin-top:12px">
          <div><span class="k">Rede</span><span class="v">${esc(wf.ssid)}</span></div>
          <div><span class="k">Velocidade do link</span><span class="v">${esc(wf.rate)}</span></div>
          <div><span class="k">Canal</span><span class="v">${esc(wf.chan)}${ex && ex.net.band ? ` · ${ex.net.band}` : ""}</span></div>
          ${ex ? `<div><span class="k">IP do servidor</span><span class="v mono">${esc(ex.net.ip)}</span></div>
          <div><span class="k">Roteador</span><span class="v mono">${esc(ex.net.gateway || "—")}</span></div>
          <div><span class="k">Tráfego desde que ligou</span><span class="v">↓ ${fmtBytes(ex.net.rx)} · ↑ ${fmtBytes(ex.net.tx)}</span></div>
          <div><span class="k">Latência</span><span class="v">${ex.net.checked ? `roteador ${ex.net.gateway_ms >= 0 ? nf1.format(ex.net.gateway_ms) + " ms" : "sem resposta"} · internet ${ex.net.internet_ms >= 0 ? nf1.format(ex.net.internet_ms) + " ms" : "sem resposta"}` : "medindo…"}</span></div>
          <div><span class="k">Velocidade da internet</span><span class="v" id="s-speed">${ex.speed && ex.speed.at ? `↓ ${nf1.format(ex.speed.down_mbps)} Mbps · ↑ ${nf1.format(ex.speed.up_mbps)} Mbps <span class="muted-sm">(${ago(ex.speed.at)})</span>` : `<span class="muted-sm">ainda não testada</span>`}</span></div>
          <div><span class="k">Quedas (24 h)</span><span class="v">${!ex.net.wifi_down.length && !ex.net.internet_down.length ? "nenhuma" : [ex.net.wifi_down.length ? `Wi-Fi ${ex.net.wifi_down.length}×` : "", ex.net.internet_down.length ? `internet ${ex.net.internet_down.length}×` : ""].filter(Boolean).join(" · ") + ` (última ${ago(Math.max(...ex.net.wifi_down, ...ex.net.internet_down))})`}</span></div>` : ""}
        </div>
        <div class="chart section" id="s-sig"></div>`;
      lineChart($("#s-sig"), { times, height: 90, yMax: 100, fmt: pct, series: [{ name: "Sinal", color: cssVar("--c3"), values: hist.map(s => s.sig || null) }] });
      $("#s-wifi").insertAdjacentHTML("beforeend", `<div class="muted-sm" style="margin-top:8px">${wf.signal < 50 ? "Sinal fraco: tente aproximar o servidor do roteador." : "O lugar do servidor está bom para o Wi-Fi."}</div>
        ${ex ? `<button class="btn" id="s-speedtest" style="margin-top:12px">${icon("activity")}Testar velocidade</button>
        <p class="muted-sm" style="margin:6px 0 0">O servidor testa sozinho todo dia às 4h. O teste leva ~25 s e gasta cerca de 35 MB. Num celular antigo, o processador e o Wi-Fi costumam limitar antes da internet.</p>` : ""}`);
      const stBtn = $("#s-speedtest");
      if (stBtn) stBtn.onclick = async () => {
        stBtn.disabled = true; stBtn.innerHTML = `<span class="spinner"></span>Testando… (~25 s)`;
        try { const r = await api("/api/system/speedtest", { body: {} }); toast(`↓ ${nf1.format(r.down_mbps)} Mbps · ↑ ${nf1.format(r.up_mbps)} Mbps`); load(); }
        catch (err) { toast(err.message, true); stBtn.disabled = false; stBtn.innerHTML = `${icon("activity")}Testar velocidade`; }
      };
    } else { $("#s-wifi").innerHTML = `<div class="empty">Sem informações do Wi-Fi</div>`; }
    $("#s-cpu-now").textContent = `agora ${nf1.format(n.cpu)}%`;
    $("#s-mem-now").textContent = `agora ${nf1.format(n.mem)}%`;
    $("#s-temp-now").textContent = n.temp >= 0 ? `agora ${nf1.format(n.temp)} °C` : "sem sensor";
    $("#s-bat-now").textContent = b.present ? `agora ${b.capacity}%` : "";
    lineChart($("#s-cpu"), { times, yMax: 100, fmt: pct, series: [{ name: "CPU", color: cssVar("--c1"), values: hist.map(s => s.cpu) }] });
    lineChart($("#s-mem"), { times, yMax: 100, fmt: pct, series: [{ name: "Memória", color: cssVar("--c2"), values: hist.map(s => s.mem) }] });
    lineChart($("#s-temp"), { times, yMin: 20, yMinMax: 60, fmt: v => nf1.format(v) + "°", series: [{ name: "CPU", color: cssVar("--warn"), values: hist.map(s => s.temp) }, { name: "Bateria", color: cssVar("--c4"), values: hist.map(s => s.batt > 0 ? s.batt : null) }] });
    lineChart($("#s-batc"), { times, yMax: 100, fmt: pct, series: [{ name: "Bateria", color: cssVar("--good"), values: hist.map(s => s.bat) }] });
    lineChart($("#s-net"), { times, fmt: v => fmtRate(v), series: [{ name: "Recebido", color: cssVar("--c3"), values: hist.map(s => s.rx) }, { name: "Enviado", color: cssVar("--c4"), values: hist.map(s => s.tx) }] });
  };
  $("#s-range").onclick = e => {
    const r = e.target.dataset.r; if (!r) return;
    range = r; try { localStorage.setItem("phonelab-range", r); } catch { }
    $("#s-range").querySelectorAll("button").forEach(b => b.classList.toggle("on", b.dataset.r === r)); load();
  };
  await load();
  every(15000, () => load().catch(() => { }));
};

/* ------------------------------------------------------------------ page: dns */
function ruleTag(rules, d) {
  const r = rules && rules[d];
  return r === "block" ? `<span class="tag block">bloqueado por você</span>` : r === "allow" ? `<span class="tag allow">liberado por você</span>` : "";
}
function domainActions(d, rules, { forget = true } = {}) {
  const r = rules && rules[d];
  return `<span class="mini-actions" data-domain="${esc(d)}">
    <button class="mini ${r === "block" ? "on-block" : ""}" data-act="${r === "block" ? "clear" : "block"}" title="${r === "block" ? "Remover bloqueio" : "Bloquear"}">${icon("ban")}</button>
    <button class="mini ${r === "allow" ? "on-allow" : ""}" data-act="${r === "allow" ? "clear" : "allow"}" title="${r === "allow" ? "Remover liberação" : "Liberar (nunca bloquear)"}">${icon("ok")}</button>
    ${forget ? `<button class="mini" data-act="forget" title="Esquecer: apagar os registros deste site">${icon("eyeoff")}</button>` : ""}
  </span>`;
}
// trata cliques nos botões de bloquear/liberar/esquecer; onDone recarrega a tela
async function handleDomainAction(e, onDone) {
  const btn = e.target.closest("button[data-act]"); if (!btn) return false;
  const wrap = btn.closest("[data-domain]"); if (!wrap) return false;
  const d = wrap.dataset.domain, act = btn.dataset.act;
  try {
    if (act === "forget") {
      if (!confirm(`Esquecer ${d}?\n\nOs registros de acesso a este site são apagados do histórico e novos acessos não serão mais registrados. O AdGuard reinicia por ~2 segundos.`)) return true;
      btn.disabled = true;
      const r = await api("/api/dns/forget", { body: { domain: d } });
      toast(r.message || "Registros apagados");
    } else {
      if (act === "block" && !confirm(`Bloquear ${d} para todos os aparelhos da casa?`)) return true;
      await api("/api/dns/rule", { body: { domain: d, action: act } });
      toast({ block: "Bloqueado: ", allow: "Liberado: ", clear: "Regra removida: " }[act] + d);
    }
    onDone && onDone();
  } catch (err) { toast(err.message, true); btn.disabled = false; }
  return true;
}

pages.dns = async function () {
  const sub = location.hash.split("/")[2] || "";
  const view = $("#view");
  const head = `<div class="page-head"><div><h1>DNS</h1><p id="d-sub">AdGuard Home</p></div>
      <a class="btn" href="${esc(href(appURL("adguard")))}" target="_blank" rel="noopener">${icon("external")}Abrir AdGuard</a></div>
    <div class="tabs"><a href="#/dns" class="${sub === "" ? "on" : ""}">Visão geral</a><a href="#/dns/aparelhos" class="${sub === "aparelhos" ? "on" : ""}">Aparelhos</a><a href="#/dns/consultas" class="${sub === "consultas" ? "on" : ""}">Consultas</a><a href="#/dns/regras" class="${sub === "regras" ? "on" : ""}">Regras e privacidade</a><a href="#/dns/desempenho" class="${sub === "desempenho" ? "on" : ""}">Desempenho</a></div>
    <div id="d-body"><div class="skeleton">Carregando…</div></div>`;
  view.innerHTML = head;
  if (sub === "consultas") return dnsLog();
  if (sub === "regras") return dnsRules();
  if (sub === "aparelhos") return dnsDevices();
  if (sub === "desempenho") return dnsPerf();
  return dnsOverview();
};

async function dnsPerf() {
  const body = $("#d-body");
  const d = await api("/api/dns/perf");
  if (route.current !== "dns") return;
  const cur = d.current, presets = d.presets || [];
  const isCustom = d.preset === "custom";
  body.innerHTML = `
    <div class="card" style="margin-bottom:16px">
      <div class="card-head"><h2>${icon("globe")} Servidores de consulta</h2></div>
      <p class="muted-sm" style="margin:0 0 10px">Para onde o AdGuard pergunta os endereços dos sites que não estão bloqueados nem guardados.</p>
      <div id="p-presets">${presets.map(p => `
        <label class="radio-row"><input type="radio" name="preset" value="${esc(p.id)}" ${d.preset === p.id ? "checked" : ""}>
          <span><b>${esc(p.name)}</b><small>${esc(p.desc)}</small></span></label>`).join("")}
        <label class="radio-row"><input type="radio" name="preset" value="custom" ${isCustom ? "checked" : ""}>
          <span><b>Personalizado</b><small>Um endereço por linha (ex.: https://dns.exemplo/dns-query, tls://…, 1.1.1.1).</small></span></label>
      </div>
      <textarea id="p-custom" class="mono" rows="3" style="width:100%;margin-top:6px;${isCustom ? "" : "display:none"}" spellcheck="false">${esc((cur.upstreams || []).join("\n"))}</textarea>
      <p class="muted-sm" style="margin:8px 0 0">Antes de salvar, o painel testa os servidores. Se algum não responder, nada é trocado.</p>
    </div>
    <div class="card" style="margin-bottom:16px">
      <div class="card-head"><h2>${icon("bolt")} Velocidade</h2></div>
      <div class="row">
        <div><b style="font-weight:600">Cache otimista</b><div class="muted-sm">Responde na hora com o que já sabe e atualiza em segundo plano. Sites que você já visitou carregam sem esperar.</div></div>
        <label class="switch"><input type="checkbox" id="p-opt" ${cur.cache_optimistic ? "checked" : ""}><span></span></label>
      </div>
      <div class="row" style="border-top:1px solid var(--border);padding-top:12px;margin-top:12px;align-items:flex-start">
        <div><b style="font-weight:600">Limite de consultas</b><div class="muted-sm">Serve para servidor aberto na internet. Em casa, um limite baixo deixa sites pesados lentos (o padrão do AdGuard é 20 por segundo para a casa toda).</div></div>
        <select id="p-rate" class="select">${[[0, "Sem limite (recomendado)"], [20, "20 por segundo"], [50, "50 por segundo"], [100, "100 por segundo"]].concat([0, 20, 50, 100].includes(cur.ratelimit) ? [] : [[cur.ratelimit, cur.ratelimit + " por segundo"]]).map(([v, t]) => `<option value="${v}" ${cur.ratelimit === v ? "selected" : ""}>${t}</option>`).join("")}</select>
      </div>
      <div class="form-row" style="margin-top:14px"><button class="btn primary" id="p-save">Salvar</button><span id="p-out" class="muted-sm"></span></div>
    </div>
    <div class="card">
      <div class="card-head"><h2>${icon("activity")} Medir e limpar</h2></div>
      <p class="muted-sm" style="margin:0 0 10px">A medição pergunta 8 nomes novos (fora do cache) de sites populares e mostra quanto o DNS demora. Use para comparar antes e depois de mudar.</p>
      <div class="form-row"><button class="btn" id="p-measure">${icon("activity")}Medir agora</button><button class="btn" id="p-clear">${icon("trash")}Limpar cache</button></div>
      <div id="p-result" style="margin-top:10px"></div>
    </div>`;
  hydrateIcons(body);
  body.querySelectorAll("input[name=preset]").forEach(r => r.onchange = () => { $("#p-custom").style.display = r.value === "custom" && r.checked ? "" : "none"; });
  $("#p-save").onclick = async () => {
    const btn = $("#p-save"); btn.disabled = true; $("#p-out").innerHTML = `<span class="spinner"></span>Testando os servidores…`;
    const preset = body.querySelector("input[name=preset]:checked").value;
    try {
      await api("/api/dns/perf", { body: { preset, custom: $("#p-custom").value.split("\n"), ratelimit: +$("#p-rate").value, cache_optimistic: $("#p-opt").checked } });
      toast("DNS atualizado"); dnsPerf();
    } catch (err) { $("#p-out").textContent = ""; toast(err.message, true); btn.disabled = false; }
  };
  $("#p-measure").onclick = async () => {
    const btn = $("#p-measure"); btn.disabled = true; $("#p-result").innerHTML = `<span class="spinner"></span>Medindo…`;
    try {
      const m = await api("/api/dns/perf/measure", { body: {} });
      const q = m.avg_ms < 80 ? ["good", "Rápido"] : m.avg_ms < 200 ? ["warn", "Razoável"] : ["bad", "Lento"];
      $("#p-result").innerHTML = `<span class="badge ${q[0]}">${q[1]}</span> média <b>${nf1.format(m.avg_ms)} ms</b> · pior ${nf1.format(m.max_ms)} ms${m.failed ? ` · <span style="color:var(--bad)">${m.failed} sem resposta</span>` : ""}`;
    } catch (err) { $("#p-result").innerHTML = `<div class="output err">${esc(err.message)}</div>`; }
    btn.disabled = false;
  };
  $("#p-clear").onclick = async () => {
    if (!confirm("Limpar o cache do DNS?\n\nOs próximos acessos a cada site esperam uma consulta nova (só da primeira vez).")) return;
    try { await api("/api/dns/perf/cache-clear", { body: {} }); toast("Cache limpo"); } catch (err) { toast(err.message, true); }
  };
}


async function dnsOverview() {
  const body = $("#d-body");
  const render = d => {
    if (d.missing) {
      body.innerHTML = `<div class="notice">${icon("shield")}<div>O bloqueio de anúncios ainda não está instalado. <a href="#/apps" style="text-decoration:underline">Instale o AdGuard Home na Loja</a>: o PhoneLab configura tudo sozinho.</div></div>`;
      return;
    }
    if (!d.ok) {
      body.innerHTML = `<div class="notice">${icon("alert")}<div><b>Não consegui falar com o AdGuard.</b><br>${esc(d.error)}<br><br>Confira se o serviço está rodando em <a href="#/servicos" style="text-decoration:underline">Serviços</a> e se o usuário e a senha do AdGuard estão certos em <span class="mono">/etc/phonelab/config.json</span>.</div></div>`;
      return;
    }
    $("#d-sub").textContent = `AdGuard Home ${d.version} · últimas 24 horas`;
    const rules = d.rules || {};
    const max = a => Math.max(1, ...(a || []).map(x => x.count));
    const domList = (arr, color) => (arr && arr.length) ? `<div class="toplist">${arr.map(x => `
        <div class="item"><span class="name">${esc(x.name)}${ruleTag(rules, x.name)}</span>${domainActions(x.name, rules)}<span class="count">${nf.format(x.count)}</span>
        <div class="track"><span style="width:${100 * x.count / max(arr)}%;background:${color}"></span></div></div>`).join("")}</div>` : `<div class="empty">Sem dados ainda</div>`;
    const cliList = arr => (arr && arr.length) ? `<div class="toplist">${arr.map(x => `
        <div class="item"><span class="name">${x.label ? `${esc(x.label)}<span class="sub">${esc(x.name)}</span>` : esc(x.name)}</span>
        <span class="mini-actions"><button class="mini" data-rename="${esc(x.name)}" data-label="${esc(x.label || "")}" title="Dar um nome">${icon("edit")}</button></span>
        <span class="count">${nf.format(x.count)}</span>
        <div class="track"><span style="width:${100 * x.count / max(arr)}%;background:${cssVar("--c2")}"></span></div></div>`).join("")}</div>` : `<div class="empty">Sem dados ainda</div>`;
    body.innerHTML = `
      <div class="card">
        <div class="row">
          <div><b style="font-weight:600;font-size:15px">Proteção</b><div class="muted" style="font-size:13px">${d.protection ? "Anúncios e rastreadores estão sendo bloqueados na rede." : "Pausada: nada está sendo bloqueado."}</div></div>
          <label class="switch"><input type="checkbox" id="d-prot" ${d.protection ? "checked" : ""}><span></span></label>
        </div>
      </div>
      <div class="grid g4 keep2 section">
        <div class="card stat"><div class="label">${icon("globe")}Consultas</div><div class="value">${nf.format(d.queries)}</div></div>
        <div class="card stat"><div class="label">${icon("shield")}Bloqueadas</div><div class="value">${nf.format(d.blocked)}</div></div>
        <div class="card stat"><div class="label">${icon("activity")}Taxa de bloqueio</div><div class="value">${nf1.format(d.blocked_pct)}<small>%</small></div></div>
        <div class="card stat"><div class="label">${icon("clock")}Tempo médio</div><div class="value">${nf1.format(d.avg_ms)}<small>ms</small></div></div>
      </div>
      <div class="card section">
        <div class="card-head"><h2>Consultas por hora</h2><div class="legend"><span><span class="sw" style="background:var(--accent-soft);height:8px"></span>Consultas</span><span><span class="sw" style="background:var(--c1);height:8px"></span>Bloqueadas</span></div></div>
        <div class="chart" id="d-chart"></div>
      </div>
      <div class="grid g3 section" id="d-lists">
        <div class="card"><div class="card-head"><h2>Mais bloqueados</h2></div>${domList(d.top_blocked, cssVar("--c1"))}</div>
        <div class="card"><div class="card-head"><h2>Mais acessados</h2></div>${domList(d.top_queried, cssVar("--c3"))}</div>
        <div class="card"><div class="card-head"><h2>Aparelhos</h2><a class="sub" href="#/dns/aparelhos">gerenciar →</a></div>${cliList(d.top_clients)}</div>
      </div>
      <p class="muted-sm" style="margin-top:12px">${icon("ban")} bloquear · ${icon("ok")} liberar · ${icon("eyeoff")} esquecer (apaga os registros do site)</p>`;
    hydrateIcons(body);
    barChart($("#d-chart"), {
      height: 200, labels: hourLabels((d.hourly_queries || []).length),
      series: [{ name: "Consultas", color: cssVar("--accent-soft"), values: d.hourly_queries || [] }, { name: "Bloqueadas", color: cssVar("--c1"), values: d.hourly_blocked || [] }],
    });
    $("#d-prot").onchange = async e => {
      const on = e.target.checked;
      if (!on && !confirm("Pausar a proteção? Os anúncios voltam a aparecer em todos os aparelhos.")) { e.target.checked = true; return; }
      try { render(await api("/api/dns/protection", { body: { enabled: on } })); toast(on ? "Proteção ativada" : "Proteção pausada"); }
      catch (err) { toast(err.message, true); e.target.checked = !on; }
    };
    $("#d-lists").onclick = async e => {
      if (await handleDomainAction(e, reload)) return;
      const rn = e.target.closest("button[data-rename]"); if (!rn) return;
      const name = prompt(`Nome para o aparelho ${rn.dataset.rename}:`, rn.dataset.label || "");
      if (!name) return;
      try { await api("/api/dns/client", { body: { ip: rn.dataset.rename, name } }); toast("Nome salvo no AdGuard"); reload(); }
      catch (err) { toast(err.message, true); }
    };
  };
  const reload = async () => { const d = await api("/api/dns"); if (route.current === "dns") render(d); };
  render(await api("/api/dns"));
  every(30000, () => reload().catch(() => { }));
}

async function dnsDevices() {
  const body = $("#d-body");
  const load = async () => {
    const r = await api("/api/dns/devices");
    if (route.current !== "dns") return;
    const list = r.devices || [];
    const blockedN = list.filter(d => d.blocked).length;
    body.innerHTML = `
      ${r.warning ? `<div class="notice">${icon("alert")}<div>${esc(r.warning)}</div></div>` : ""}
      <div class="card" style="padding-top:6px;padding-bottom:6px" id="dv-list">
        ${list.length ? list.map(d => `
          <div class="svc" data-ip="${esc(d.ip)}" data-name="${esc(d.name || "")}">
            <div class="app-ico" style="width:38px;height:38px;${d.blocked ? "background:var(--bad-soft);color:var(--bad)" : ""}">${icon(d.server ? "cpu" : d.blocked ? "ban" : "wifi")}</div>
            <div class="info">
              <b>${d.name ? esc(d.name) : `<span class="muted">Sem nome</span>`}</b>
              <span class="muted mono" style="font-size:12px;margin-left:6px">${esc(d.ip)}</span>
              ${d.self ? `<span class="tag allow">este aparelho</span>` : ""}${d.server ? `<span class="tag allow">servidor</span>` : ""}
              <small>${d.queries ? nf.format(d.queries) + " consultas em 24h" : "poucas consultas"}${d.last_seen ? " · visto " + since(d.last_seen) : ""}</small>
            </div>
            ${d.blocked ? `<span class="badge bad"><span class="dot"></span>bloqueado</span>` : `<span class="badge good"><span class="dot"></span>liberado</span>`}
            <div class="actions">
              <button class="btn sm" data-a="rename">${icon("edit")}Nome</button>
              ${d.server ? "" : d.blocked
                ? `<button class="btn sm" data-a="unblock">${icon("ok")}Desbloquear</button>`
                : `<button class="btn sm danger" data-a="block">${icon("ban")}Bloquear</button>`}
            </div>
          </div>`).join("") : `<div class="empty" style="padding:16px 0">Nenhum aparelho encontrado ainda.</div>`}
      </div>
      <p class="muted-sm" style="margin-top:12px">${blockedN ? `${blockedN} aparelho${blockedN > 1 ? "s" : ""} bloqueado${blockedN > 1 ? "s" : ""}. ` : ""}Bloquear faz o AdGuard parar de responder àquele aparelho: ele fica sem conseguir abrir sites enquanto estiver no Wi-Fi de casa. Os nomes ficam salvos no AdGuard.</p>`;
    hydrateIcons(body);
  };
  body.onclick = async e => {
    const btn = e.target.closest("button[data-a]"); if (!btn) return;
    const row = btn.closest("[data-ip]"), ip = row.dataset.ip, nm = row.dataset.name || ip, a = btn.dataset.a;
    try {
      if (a === "rename") {
        const name = prompt(`Nome para o aparelho ${ip}:`, row.dataset.name || "");
        if (!name) return;
        await api("/api/dns/client", { body: { ip, name } }); toast("Nome salvo");
      } else {
        const block = a === "block";
        const self = row.querySelector(".tag.allow") && row.textContent.includes("este aparelho");
        if (block && !confirm(self
          ? `Este é o aparelho que você está usando agora!\n\nBloquear ${nm} tira a internet dele, e o endereço ${DOMAIN} também para de abrir. Para desbloquear depois, use http://${SERVER_IP || location.hostname} pelo IP ou outro aparelho. Bloquear mesmo assim?`
          : `Bloquear ${nm}?\n\nEle deixa de conseguir abrir sites enquanto estiver no Wi-Fi de casa.`)) return;
        btn.disabled = true;
        await api("/api/dns/device-block", { body: { ip, blocked: block } });
        toast((block ? "Bloqueado: " : "Desbloqueado: ") + nm);
      }
      await load();
    } catch (err) { toast(err.message, true); btn.disabled = false; }
  };
  await load();
  every(30000, () => load().catch(() => { }));
}

async function dnsLog() {
  const body = $("#d-body");
  let filter = "all", search = "", client = "";
  body.innerHTML = `
    <div class="toolbar">
      <label class="search grow">${icon("search")}<input id="q-search" placeholder="Filtrar por site ou aparelho"></label>
      <select id="q-client" class="select" aria-label="Aparelho"><option value="">Todos os aparelhos</option></select>
      <div class="seg" id="q-filter"><button data-f="all" class="on">Todas</button><button data-f="blocked">Bloqueadas</button></div>
      <button class="btn" id="q-ref">${icon("refresh")}Atualizar</button>
    </div>
    <div class="card" style="padding-top:12px" id="q-card"><div class="skeleton">Carregando…</div></div>
    <p class="muted-sm" style="margin-top:12px">Algum site ou app parou de funcionar? Filtre por <b>Bloqueadas</b>, procure o domínio dele e toque em ${icon("ok")} para liberar.</p>`;
  hydrateIcons(body);
  const load = async () => {
    const qs = new URLSearchParams({ filter }); if (search) qs.set("search", search); if (client) qs.set("client", client);
    const r = await api("/api/dns/log?" + qs);
    if (route.current !== "dns") return;
    const rules = r.rules || {};
    const rows = (r.entries || []);
    $("#q-card").innerHTML = rows.length ? `<table class="qtable"><thead><tr><th>Hora</th><th>Site</th><th>Aparelho</th><th>Status</th><th></th></tr></thead><tbody>${rows.map(e => `
      <tr class="qrow">
        <td class="t">${new Date(e.time).toLocaleTimeString(LOCALE)}</td>
        <td class="dom" title="${esc(e.domain)}">${esc(e.domain)}${ruleTag(rules, e.domain)}</td>
        <td class="cl"><button class="linkish" data-client="${esc(e.client)}" title="Ver só as consultas deste aparelho">${e.client_name ? `${esc(e.client_name)} <span class="muted-sm mono">${esc(e.client)}</span>` : `<span class="mono">${esc(e.client)}</span>`}</button></td>
        <td class="st">${e.blocked ? `<span class="badge bad">bloqueado</span>` : e.allowed ? `<span class="badge good">liberado</span>` : `<span class="badge">ok</span>`}</td>
        <td class="act">${domainActions(e.domain, rules)}</td>
      </tr>`).join("")}</tbody></table>` : `<div class="empty">Nenhuma consulta encontrada</div>`;
  };
  let tmr;
  $("#q-search").oninput = e => { clearTimeout(tmr); tmr = setTimeout(() => { search = e.target.value.trim(); load(); }, 350); };
  $("#q-filter").onclick = e => { const f = e.target.dataset.f; if (!f) return; filter = f; $("#q-filter").querySelectorAll("button").forEach(b => b.classList.toggle("on", b.dataset.f === f)); load(); };
  $("#q-ref").onclick = () => load().then(() => toast("Atualizado"));
  const pickClient = ip => { client = ip; $("#q-client").value = ip; load(); };
  $("#q-client").onchange = e => pickClient(e.target.value);
  $("#q-card").onclick = e => { const c = e.target.closest("[data-client]"); if (c) return pickClient(c.dataset.client); handleDomainAction(e, load); };
  api("/api/dns/devices").then(d => {
    const sel = $("#q-client");
    if (!sel) return;
    for (const dv of d.devices || []) {
      const o = document.createElement("option");
      o.value = dv.ip;
      o.textContent = (dv.name ? `${dv.name} · ${dv.ip}` : dv.ip) + (dv.self ? " (este aparelho)" : dv.server ? " (servidor)" : "");
      sel.appendChild(o);
    }
    if (client) sel.value = client;
  }).catch(() => { });
  await load();
  every(20000, () => { if (!$("#q-search").value) load().catch(() => { }); });
}

async function dnsRules() {
  const body = $("#d-body");
  const load = async () => {
    const r = await api("/api/dns/rules");
    if (route.current !== "dns") return;
    const entries = Object.entries(r.map || {});
    const other = (r.rules || []).filter(x => x.trim() && !/^(@@)?\|\|[^\s^]+\^(\$important)?$/.test(x.trim()));
    body.innerHTML = `
      <div class="grid g2">
        <div class="card">
          <div class="card-head"><h2>Seus bloqueios e liberações</h2></div>
          <form class="form-row" id="r-add" style="margin-bottom:14px">
            <input class="field" id="r-dom" placeholder="exemplo.com" style="flex:1;min-width:160px" required>
            <button class="btn" type="submit" data-a="block">${icon("ban")}Bloquear</button>
            <button class="btn" type="submit" data-a="allow">${icon("ok")}Liberar</button>
          </form>
          ${entries.length ? `<div class="toplist">${entries.map(([d, t]) => `
            <div class="item"><span class="name">${esc(d)}<span class="tag ${t}">${t === "block" ? "bloqueado" : "liberado"}</span></span>
            <span class="mini-actions" data-domain="${esc(d)}"><button class="mini" data-act="clear" title="Remover regra">${icon("trash")}</button></span><span></span></div>`).join("")}</div>` : `<div class="empty">Nenhuma regra sua ainda. Use os botões nas listas da Visão geral ou nas Consultas.</div>`}
          ${other.length ? `<p class="muted-sm" style="margin-top:14px">Outras ${other.length} regras avançadas existem e podem ser editadas no próprio AdGuard.</p>` : ""}
        </div>
        <div class="card">
          <div class="card-head"><h2>Privacidade</h2></div>
          <p class="muted" style="margin:0 0 14px;font-size:13px">Para esconder um site específico, use ${icon("eyeoff")} nas listas: apaga os registros dele e para de registrar. Para apagar tudo:</p>
          <div class="row"><div><b style="font-weight:600">Limpar registro de consultas</b><div class="muted-sm">Apaga o histórico de quais sites cada aparelho acessou</div></div><button class="btn danger" data-reset="log">Limpar</button></div>
          <div class="row"><div><b style="font-weight:600">Zerar estatísticas</b><div class="muted-sm">Zera contadores, gráficos e as listas de mais acessados</div></div><button class="btn danger" data-reset="stats">Zerar</button></div>
        </div>
      </div>`;
    hydrateIcons(body);
    let act = "block";
    body.querySelectorAll("#r-add button").forEach(b => b.onclick = () => act = b.dataset.a);
    $("#r-add").onsubmit = async e => {
      e.preventDefault();
      const d = $("#r-dom").value.trim().toLowerCase().replace(/^https?:\/\//, "").split("/")[0];
      try { await api("/api/dns/rule", { body: { domain: d, action: act } }); toast((act === "block" ? "Bloqueado: " : "Liberado: ") + d); load(); }
      catch (err) { toast(err.message, true); }
    };
    body.onclick = async e => {
      if (await handleDomainAction(e, load)) return;
      const rb = e.target.closest("button[data-reset]"); if (!rb) return;
      const what = rb.dataset.reset;
      if (!confirm(what === "log" ? "Apagar todo o registro de consultas? Não dá para desfazer." : "Zerar todas as estatísticas do AdGuard? Não dá para desfazer.")) return;
      try { await api("/api/dns/reset-stats", { body: { what } }); toast(what === "log" ? "Registro apagado" : "Estatísticas zeradas"); }
      catch (err) { toast(err.message, true); }
    };
  };
  await load();
}

/* ------------------------------------------------------------------ page: serviços */
pages.servicos = async function () {
  const view = $("#view");
  view.innerHTML = `<div class="page-head"><div><h1>Serviços</h1><p>O que está rodando no servidor</p></div>
      <button class="btn" id="v-ref">${icon("refresh")}Atualizar</button></div>
    <div class="card" style="padding-top:4px;padding-bottom:4px" id="v-list"></div>`;
  let showAll = false, last = [];
  const render = all => {
    last = all;
    const hidden = all.filter(s => !s.exists).length, list = showAll ? all : all.filter(s => s.exists);
    $("#v-list").innerHTML = list.map(s => `
      <div class="svc" data-name="${esc(s.name)}">
        <div class="info">
          <b>${esc(SVC_NAMES[s.name] || s.name)}</b> <span class="muted mono" style="font-size:12px">${esc(s.name)}</span>
          <small>${s.exists ? esc(s.desc || "") + (s.active === "active" && s.since ? " · ativo " + since(s.since) : "") + (s.mem_mb ? ` · ${nf1.format(s.mem_mb)} MB de memória` : "") + (s.disk_bytes ? ` · ${fmtBytes(s.disk_bytes)} em disco` : "") : "Serviço não encontrado neste sistema"}</small>
        </div>
        ${svcBadge(s)}
        <div class="actions">${s.exists ? `
          ${s.active === "active"
          ? `<button class="btn sm" data-a="restart">${icon("refresh")}Reiniciar</button><button class="btn sm danger" data-a="stop">${icon("stop")}Parar</button>`
          : `<button class="btn sm" data-a="start">${icon("play")}Iniciar</button>`}
          <button class="btn sm" data-a="logs">${icon("file")}Logs</button>` : ""}
        </div>
      </div>`).join("") + (hidden ? `
      <div class="svc"><button class="btn sm" data-a="toggle">${showAll ? "Esconder os não instalados" : `Mostrar todos (${hidden} não instalado${hidden > 1 ? "s" : ""})`}</button></div>` : "");
  };
  const load = async () => { const l = await api("/api/services"); if (route.current === "servicos") render(l); };
  $("#v-list").onclick = async e => {
    const btn = e.target.closest("button[data-a]"); if (!btn) return;
    if (btn.dataset.a === "toggle") { showAll = !showAll; render(last); return; }
    const name = btn.closest(".svc").dataset.name, a = btn.dataset.a, label = SVC_NAMES[name] || name;
    if (a === "logs") {
      modal("Logs · " + label, `<div class="skeleton">Carregando…</div>`);
      try { const r = await api(`/api/services/${encodeURIComponent(name)}/logs`); $("#modal-body").innerHTML = `<pre class="logs">${esc(r.logs || "(sem logs)")}</pre>`; const p = $("#modal-body pre"); p.scrollTop = p.scrollHeight; $("#modal-body").scrollTop = 1e9; }
      catch (err) { $("#modal-body").innerHTML = `<div class="notice">${esc(err.message)}</div>`; }
      return;
    }
    if (a === "stop" && SVC_WARN[name] && !confirm(SVC_WARN[name] + "\n\nParar mesmo assim?")) return;
    if (a === "restart" && name === "NetworkManager" && !confirm("Reiniciar a rede derruba a conexão por alguns segundos. Continuar?")) return;
    btn.disabled = true;
    try {
      const r = await api(`/api/services/${encodeURIComponent(name)}/${a}`, { body: {} });
      toast({ start: "Iniciado", stop: "Parado", restart: "Reiniciado" }[a] + ": " + label);
      if (r.self) { setTimeout(() => location.reload(), 4000); return; }
      await load();
    } catch (err) { toast(err.message, true); btn.disabled = false; }
  };
  $("#v-ref").onclick = () => load().then(() => toast("Atualizado"));
  await load();
  every(15000, () => load().catch(() => { }));
};

/* ------------------------------------------------------------------ page: caddy */
function removeSiteBlock(content, idx) {
  const lines = content.split("\n");
  let depth = 0, count = -1, start = -1, end = -1;
  for (let i = 0; i < lines.length; i++) {
    const t = lines[i].trim();
    if (!t || t.startsWith("#")) continue;
    if (depth === 0 && /\{\s*$/.test(t) && !t.startsWith("(")) { count++; if (count === idx) start = i; }
    depth += (lines[i].match(/\{/g) || []).length - (lines[i].match(/\}/g) || []).length;
    if (depth <= 0) { depth = 0; if (start >= 0 && end < 0 && i >= start) { end = i; break; } }
  }
  if (start < 0 || end < 0) return null;
  lines.splice(start, end - start + 1);
  return lines.join("\n").replace(/\n{3,}/g, "\n\n").replace(/^\n+/, "");
}

pages.caddy = async function () {
  const data = await api("/api/caddy");
  let saved = data.content;
  const view = $("#view");
  view.innerHTML = `
    <div class="page-head"><div><h1>Caddy</h1><p>Endereços da rede e para onde cada um aponta</p></div></div>
    <div class="grid g2">
      <div class="card">
        <div class="card-head"><h2>Sites</h2><span class="sub mono">${esc(data.path)}</span></div>
        <div id="c-sites"></div>
      </div>
      <div class="card">
        <div class="card-head"><h2>Adicionar endereço</h2></div>
        <p class="muted" style="margin:0 0 12px;font-size:13px">Cria um endereço <b>nome.${DOMAIN}</b> que abre um serviço rodando no servidor. O DNS já reconhece qualquer <span class="mono">*.${DOMAIN}lan</span>, então funciona na hora em todos os aparelhos.</p>
        <form class="form-row" id="c-add">
          <div class="input-group"><span class="addon">http://</span><input id="c-name" placeholder="nome" pattern="[a-z0-9-]+" required><span class="addon">.${esc(DOMAIN)}</span></div>
          <div class="input-group"><span class="addon">porta</span><input id="c-port" type="number" min="1" max="65535" placeholder="3000" style="width:80px" required></div>
          <button class="btn primary" type="submit">${icon("plus")}Adicionar</button>
        </form>
      </div>
    </div>
    <div class="card section">
      <div class="card-head"><h2>Caddyfile</h2>
        <div class="form-row">
          <button class="btn" id="c-reset">Descartar</button>
          <button class="btn" id="c-val">${icon("check")}Validar</button>
          <button class="btn primary" id="c-apply">Aplicar</button>
        </div>
      </div>
      <textarea class="code" id="c-text" spellcheck="false"></textarea>
      <div id="c-out"></div>
    </div>`;
  const ta = $("#c-text"); ta.value = saved;
  const out = (ok, text) => { $("#c-out").innerHTML = text ? `<div class="output ${ok ? "ok" : "err"}">${esc(text)}</div>` : ""; };
  const renderSites = sites => {
    $("#c-sites").innerHTML = sites.length ? `<table class="sites"><thead><tr><th>Endereço</th><th>Destino</th><th></th></tr></thead><tbody>${sites.map((s, i) => `
      <tr><td>${s.hosts.map(h => /^https?:\/\//.test(h) || /^[a-z0-9.-]+$/i.test(h) ? `<a href="${esc(href(h.startsWith("http") ? h : "http://" + h))}" target="_blank" rel="noopener">${esc(h.replace(/^https?:\/\//, ""))}</a>` : esc(h)).join("<br>")}</td>
      <td class="mono" style="font-size:12px">${esc(s.target || "—")}</td>
      <td style="text-align:right"><button class="icon-btn" data-del="${i}" title="Remover">${icon("trash")}</button></td></tr>`).join("")}</tbody></table>` : `<div class="empty">Nenhum site configurado</div>`;
  };
  renderSites(data.sites);

  const apply = async content => {
    out(true, "Aplicando…"); $("#c-out .output").className = "output";
    try {
      const r = await api("/api/caddy/apply", { body: { content } });
      out(r.ok, r.output);
      if (r.ok) { saved = content; ta.value = content; caddyDirty = false; await loadLinks(); renderSites(r.sites || []); toast("Caddy atualizado"); }
      return r.ok;
    } catch (err) { out(false, err.message); return false; }
  };
  ta.addEventListener("input", () => { caddyDirty = ta.value !== saved; });
  ta.addEventListener("keydown", e => {
    if (e.key === "Tab") { e.preventDefault(); const s = ta.selectionStart; ta.setRangeText("\t", s, ta.selectionEnd, "end"); caddyDirty = true; }
  });
  $("#c-reset").onclick = () => { ta.value = saved; caddyDirty = false; out(true, ""); };
  $("#c-val").onclick = async () => {
    try { const r = await api("/api/caddy/validate", { body: { content: ta.value } }); out(r.ok, r.ok ? "Configuração válida." : r.output); }
    catch (err) { out(false, err.message); }
  };
  $("#c-apply").onclick = () => {
    if (!confirm("Aplicar o Caddyfile? Se o Caddy recusar, a versão anterior é restaurada automaticamente.")) return;
    apply(ta.value);
  };
  $("#c-sites").onclick = async e => {
    const b = e.target.closest("button[data-del]"); if (!b) return;
    if (caddyDirty) { toast("Aplique ou descarte as alterações do editor antes.", true); return; }
    const next = removeSiteBlock(saved, +b.dataset.del);
    if (next == null) { toast("Não consegui localizar o bloco; edite pelo Caddyfile.", true); return; }
    if (!confirm("Remover este endereço?")) return;
    apply(next);
  };
  $("#c-add").onsubmit = async e => {
    e.preventDefault();
    if (caddyDirty) { toast("Aplique ou descarte as alterações do editor antes.", true); return; }
    const name = $("#c-name").value.trim().toLowerCase(), port = +$("#c-port").value;
    if (!/^[a-z0-9-]+$/.test(name)) { toast("Use só letras minúsculas, números e hífen.", true); return; }
    if (!(port >= 1 && port <= 65535)) { toast("Porta inválida.", true); return; }
    const host = `http://${name}.${DOMAIN}`;
    if (saved.includes(host + " ") || saved.includes(host + ",") || saved.includes(host + "\n")) { toast("Esse endereço já existe.", true); return; }
    const next = saved.replace(/\s*$/, "") + `\n\n${host} {\n\treverse_proxy 127.0.0.1:${port}\n}\n`;
    if (await apply(next)) { $("#c-name").value = ""; $("#c-port").value = ""; }
  };
};

/* ------------------------------------------------------------------ helpers v2 */
function wifiBars(sig) {
  const n = sig >= 75 ? 4 : sig >= 55 ? 3 : sig >= 35 ? 2 : 1;
  return `<span class="wifi-bars">${[6, 9, 12, 16].map((h, i) => `<span style="height:${h}px" class="${i < n ? "on" : ""}"></span>`).join("")}</span>`;
}

/* tema: automático → claro → escuro */
const THEMES = ["auto", "light", "dark"];
function getTheme() { try { return localStorage.getItem("painel-tema") || "auto"; } catch { return "auto"; } }
function applyTheme(t) {
  if (t === "auto") delete document.documentElement.dataset.theme; else document.documentElement.dataset.theme = t;
  try { localStorage.setItem("painel-tema", t); } catch { }
  const dark = t === "dark" || (t === "auto" && matchMedia("(prefers-color-scheme: dark)").matches);
  $("#meta-theme").setAttribute("content", dark ? "#111315" : "#f6f7f9");
  const b = $("#theme-btn");
  if (b) b.innerHTML = icon({ auto: "auto", light: "sun", dark: "moon" }[t]) + `<span>Tema: ${{ auto: "automático", light: "claro", dark: "escuro" }[t]}</span>`;
  if (route.current) route(); // redesenha os gráficos com as cores novas
}

/* tarefa com saída ao vivo num modal */
function runJob(jobId, title) {
  return new Promise(resolve => {
    modal(title, `<div class="job-status" id="job-st"><span class="spinner"></span>Em andamento…</div><pre class="joblog" id="job-log"></pre>`);
    let from = 0, stopped = false;
    const closeBtn = $("#modal-close");
    const tick = async () => {
      if (stopped) return;
      try {
        const r = await api(`/api/jobs/${jobId}?from=${from}`);
        const pre = $("#job-log");
        if (!pre) { stopped = true; return resolve(false); }
        if (r.lines.length) {
          const atBottom = pre.scrollTop + pre.clientHeight >= pre.scrollHeight - 30;
          pre.textContent += r.lines.join("\n") + "\n";
          if (atBottom) pre.scrollTop = pre.scrollHeight;
        }
        from = r.next;
        if (r.done) {
          $("#job-st").innerHTML = r.ok ? `<span class="badge good">${icon("check")}Concluído</span>` : `<span class="badge bad">${icon("alert")}Falhou</span><span class="muted-sm">veja a saída abaixo</span>`;
          stopped = true; return resolve(r.ok);
        }
      } catch { }
      setTimeout(tick, 800);
    };
    closeBtn.addEventListener("click", () => { if (!stopped) toast("A tarefa continua rodando no servidor"); }, { once: true });
    tick();
  });
}

/* ------------------------------------------------------------------ page: apps */
pages.apps = async function () {
  const view = $("#view");
  const render = data => {
    const mem = data.mem || {}, mp = mem.total ? 100 * mem.used / mem.total : 0;
    const apps = data.apps || [];
    const inst = apps.filter(a => a.installed);
    const usedByApps = inst.reduce((s, a) => s + (a.mem_mb || 0), 0);
    const card = a => {
      const st = !a.installed ? "" : a.state === "active" ? `<span class="badge good"><span class="dot"></span>rodando</span>` : a.state === "failed" ? `<span class="badge bad"><span class="dot"></span>falhou</span>` : `<span class="badge"><span class="dot"></span>parado</span>`;
      return `<div class="card app-card" data-id="${esc(a.id)}">
        <div class="app-top">
          <div class="app-ico">${icon(a.icon)}</div>
          <div style="flex:1;min-width:0"><b>${esc(a.name)}</b><div class="meta">${esc(a.category)} · ~${a.ram_mb} MB${a.installed && a.mem_mb ? ` · usando ${nf1.format(a.mem_mb)} MB` : ""}</div></div>
          ${st}
        </div>
        <p>${esc(a.desc)}</p>
        ${a.installed ? `<div class="tips">${esc(a.tips)}</div>` : ""}
        <div class="app-actions">
          ${a.installed ? `
            <a class="btn primary" href="${esc(href(a.url))}" target="_blank" rel="noopener">${icon("external")}Abrir</a>
            ${a.has_info ? `<button class="btn" data-a="info">${icon("key")}Acesso</button>` : ""}
            <button class="btn" data-a="logs">${icon("file")}Logs</button>
            <button class="btn danger" data-a="uninstall">${icon("trash")}Desinstalar</button>`
          : a.unsupported ? `<button class="btn" disabled>${icon("download")}Instalar</button><span class="muted-sm" style="align-self:center">${esc(a.unsupported)}</span>`
          : `<button class="btn primary" data-a="install">${icon("download")}Instalar</button><span class="muted-sm" style="align-self:center">abre em ${esc(a.host)}.${esc(DOMAIN)}</span>`}
        </div>
      </div>`;
    };
    const cat = data.catalog || {};
    const catWhen = cat.checked ? new Date(cat.checked).toLocaleString(LOCALE, { hour: "2-digit", minute: "2-digit", day: "2-digit", month: "2-digit" }) : "";
    view.innerHTML = `
      <div class="page-head"><div><h1>Apps</h1><p>Instale e remova apps no servidor com um clique</p></div>
        <button class="btn" data-a="catalog">${icon("refresh")}Atualizar catálogo</button></div>
      <p class="muted-sm" style="margin:-6px 0 14px">${cat.total || 0} apps no catálogo · ${catWhen ? `atualizado do GitHub em ${catWhen}` : "usando o catálogo que veio com o painel"}</p>
      ${cat.error ? `<div class="notice" style="margin-bottom:16px">${icon("alert")}<div>${esc(cat.error)}</div></div>` : ""}
      <div class="card" style="margin-bottom:16px">
        <div class="row" style="flex-wrap:wrap">
          <div><b style="font-weight:600">Memória</b><div class="muted-sm">${fmtBytes(mem.used)} de ${fmtBytes(mem.total)} em uso · apps instalados usam ~${nf1.format(usedByApps)} MB</div></div>
          <div style="flex:1;min-width:180px;max-width:420px"><div class="bar" style="margin:0"><span style="width:${mp}%;background:${mp > 85 ? "var(--bad)" : mp > 70 ? "var(--warn)" : "var(--accent)"}"></span></div></div>
        </div>
      </div>
      ${inst.length ? `<h2 style="font-size:14px;margin:6px 0 12px">Instalados</h2><div class="apps-grid">${inst.map(card).join("")}</div>` : ""}
      <h2 style="font-size:14px;margin:22px 0 12px">Disponíveis</h2>
      <div class="apps-grid">${apps.filter(a => !a.installed).map(card).join("") || `<div class="empty">Todos os apps do catálogo já estão instalados.</div>`}</div>`;
  };
  const load = async () => { const d = await api("/api/apps"); if (route.current === "apps") render(d); return d; };
  let data = await load();
  view.onclick = async e => {
    const btn = e.target.closest("button[data-a]"); if (!btn) return;
    if (btn.dataset.a === "catalog") {
      btn.disabled = true;
      try { await api("/api/apps/catalog", { body: {} }); toast("Catálogo atualizado"); }
      catch (err) { toast(err.message, true); }
      data = await load();
      return;
    }
    const id = btn.closest("[data-id]").dataset.id, a = (data.apps || []).find(x => x.id === id), act = btn.dataset.a;
    if (act === "info") {
      try { const r = await api(`/api/apps/${id}/info`); modal("Acesso · " + a.name, `<pre class="secret">${esc(r.info)}</pre><p class="muted-sm">Guarde essas informações num lugar seguro. Elas também ficam no servidor, só para o administrador.</p>`); }
      catch (err) { toast(err.message, true); }
      return;
    }
    if (act === "logs") {
      modal("Logs · " + a.name, `<div class="skeleton">Carregando…</div>`);
      try { const r = await api(`/api/services/${encodeURIComponent(a.service)}/logs`); $("#modal-body").innerHTML = `<pre class="logs">${esc(r.logs || "(sem logs)")}</pre>`; $("#modal-body").scrollTop = 1e9; }
      catch (err) { $("#modal-body").innerHTML = `<div class="notice">${esc(err.message)}</div>`; }
      return;
    }
    if (act === "install") {
      const mem = data.mem || {}, freeMB = (mem.total - mem.used) / 1048576;
      if (freeMB - a.ram_mb < 300 && !confirm(`A memória livre está baixa (${Math.round(freeMB)} MB). Instalar o ${a.name} mesmo assim pode deixar o DNS lento. Continuar?`)) return;
      if (!confirm(`Instalar ${a.name}?\n\nVai baixar o app, criar o serviço e o endereço ${appURL(a.host)}.`)) return;
      try { const r = await api(`/api/apps/${id}/install`, { body: {} }); const ok = await runJob(r.job, "Instalando " + a.name); data = await load(); if (ok) toast(a.name + " instalado"); }
      catch (err) { toast(err.message, true); }
      return;
    }
    if (act === "uninstall") {
      modal("Desinstalar " + a.name, `<p style="margin-top:0">O serviço é parado e o endereço <b>${esc(a.host)}.${esc(DOMAIN)}</b> é removido.</p>
        <label class="row" style="justify-content:flex-start;gap:10px;margin:14px 0"><input type="checkbox" id="u-purge"> <span>Apagar também os dados (configurações, contas, notas…)</span></label>
        <div class="form-row" style="justify-content:flex-end"><button class="btn" id="u-cancel">Cancelar</button><button class="btn primary" id="u-go" style="background:var(--bad);border-color:var(--bad)">Desinstalar</button></div>`);
      $("#u-cancel").onclick = closeModal;
      $("#u-go").onclick = async () => {
        const purge = $("#u-purge").checked;
        if (purge && !confirm("Os dados serão apagados para sempre. Confirmar?")) return;
        try { const r = await api(`/api/apps/${id}/uninstall`, { body: { purge } }); const ok = await runJob(r.job, "Removendo " + a.name); data = await load(); if (ok) toast(a.name + " removido"); }
        catch (err) { toast(err.message, true); }
      };
    }
  };
  every(20000, async () => { if ($("#modal").classList.contains("hidden")) { try { data = await load(); } catch { } } });
};

/* ------------------------------------------------------------------ page: ajustes */
pages.ajustes = async function () {
  const view = $("#view");
  const settings = await api("/api/settings");
  view.innerHTML = `
    <div class="page-head"><div><h1>Ajustes</h1><p>Aparência, segurança e manutenção do servidor</p></div></div>
    <div class="settings-grid">
      <div class="card">
        <div class="card-head"><h2>${icon("sun")} Aparência</h2></div>
        <div class="seg" id="a-theme">${THEMES.map(t => `<button data-t="${t}" class="${getTheme() === t ? "on" : ""}">${{ auto: "Automático", light: "Claro", dark: "Escuro" }[t]}</button>`).join("")}</div>
        <p class="muted-sm" style="margin:12px 0 0">Automático segue o tema do aparelho. A escolha fica salva neste navegador.</p>
        <div class="row" style="border-top:1px solid var(--border);padding-top:12px;margin-top:14px">
          <div><b style="font-weight:600">Idioma</b><div class="muted-sm" data-no-tr>Language</div></div>
          <div class="seg" id="a-lang" data-no-tr><button data-l="pt" class="${LANG === "pt" ? "on" : ""}">Português</button><button data-l="en" class="${LANG === "en" ? "on" : ""}">English</button></div>
        </div>
        <div class="row" style="border-top:1px solid var(--border);padding-top:12px;margin-top:14px">
          <div><b style="font-weight:600">Instalar como app no celular</b><div class="muted-sm"><b>iPhone:</b> no Safari, Compartilhar → <b>Adicionar à Tela de Início</b>. <b>Android:</b> no Chrome, menu ⋮ → <b>Adicionar à tela inicial</b>. O painel abre em tela cheia e funciona quando você está no Wi-Fi de casa.</div></div>
        </div>
      </div>

      <div class="card">
        <div class="card-head"><h2>${icon("wifi")} Roteador</h2></div>
        <p class="muted-sm" style="margin:0 0 12px">Passo a passo para o servidor virar o DNS da casa, com um teste ao vivo.</p>
        <a class="btn" href="#/roteador">Configurar o roteador</a>
      </div>

      <div class="card">
        <div class="card-head"><h2>${icon("globe")} Acesso de fora (WireGuard)</h2><span class="badge" id="wg-badge">…</span></div>
        <div id="wg-body"><div class="skeleton" style="padding:10px 0">Carregando…</div></div>
      </div>

      <div class="card">
        <div class="card-head"><h2>${icon("folder")} Pasta compartilhada (Samba)</h2><span class="badge" id="smb-badge">…</span></div>
        <div id="smb-body"><div class="skeleton" style="padding:10px 0">Carregando…</div></div>
      </div>

      <div class="card">
        <div class="card-head"><h2>${icon("cpu")} Diagnóstico do aparelho</h2></div>
        <p class="muted-sm" style="margin:0 0 12px">Junta os dados de bateria, carregador, sensores e tela num texto pronto para o relato de aparelho no GitHub, com um rascunho de perfil. Ajuda a trazer suporte completo para o seu celular.</p>
        <button class="btn" id="dg-go">${icon("search")}Gerar relato</button>
      </div>

      <div class="card">
        <div class="card-head"><h2>${icon("shield")} HTTPS da casa</h2><span class="badge ${settings.https ? "good" : ""}" id="hs-badge">${settings.https ? "ligado" : "desligado"}</span></div>
        <div class="row">
          <div><b style="font-weight:600">Endereços com https://</b><div class="muted-sm">O servidor cria um certificado próprio da casa. Os endereços http:// continuam funcionando.</div></div>
          <label class="switch"><input type="checkbox" id="hs-on" ${settings.https ? "checked" : ""}><span></span></label>
        </div>
        <p class="muted-sm" style="margin:12px 0">Para o navegador confiar, instale o certificado em cada aparelho (uma vez só). Necessário para o Vaultwarden e para o ntfy no iPhone.</p>
        <div class="form-row">
          <a class="btn" href="/api/https/root.crt" download>${icon("download")}Baixar certificado da casa</a>
          <a class="btn" href="https://github.com/victorcosta/PhoneLab/blob/main/docs/pt-br/10-https.md" target="_blank" rel="noopener">Como instalar</a>
        </div>
      </div>

      <div class="card">
        <div class="card-head"><h2>${icon("download")} Atualizações</h2><span id="u-badge"></span></div>
        <div id="u-body"><div class="skeleton" style="padding:14px 0">Verificando…</div></div>
      </div>

      <div class="card">
        <div class="card-head"><h2>${icon("grid")} Atualizar o painel</h2><span class="badge" id="pv-ver">versão …</span></div>
        <p class="muted-sm" style="margin:0 0 10px">Aparelho: <b>${esc((settings.device || {}).name || "?")}</b> · perfil <span class="mono">${esc((settings.device || {}).id || "?")}</span></p>
        <div id="pv-gh"><div class="skeleton" style="padding:10px 0">Verificando o GitHub…</div></div>
        <div class="row" style="border-top:1px solid var(--border);padding-top:12px;margin-top:14px">
          <div><b style="font-weight:600">Verificar todo dia</b><div class="muted-sm">Avisa pelo ntfy quando sai uma versão nova${settings.ntfy_installed ? "" : " (instale o ntfy na Loja para receber no celular)"}.</div></div>
          <label class="switch"><input type="checkbox" id="pv-daily" ${settings.update_check ? "checked" : ""}><span></span></label>
        </div>
        <h3 style="margin:18px 0 6px;font-size:14px">Ou envie o arquivo manualmente</h3>
        <p class="muted" style="margin:0 0 12px;font-size:13px">Envie o <span class="mono">phonelab-*.tar.gz</span> novo (baixado dos Releases no GitHub). O painel confere o arquivo, testa a versão nova no servidor e só então troca e reinicia. As configurações e as senhas são mantidas.</p>
        <label class="btn" style="position:relative;overflow:hidden">${icon("download")}<span id="pv-label">Escolher arquivo…</span>
          <input type="file" id="pv-file" accept=".gz,.tgz,application/gzip,application/x-gzip,application/octet-stream" style="position:absolute;inset:0;opacity:0;cursor:pointer"></label>
        <button class="btn primary" id="pv-go" disabled>Enviar e atualizar</button>
        <div class="bar hidden" id="pv-bar" style="margin-top:12px"><span style="width:0%"></span></div>
        <div id="pv-out"></div>
        <p class="muted-sm" style="margin:12px 0 0" id="pv-rb-wrap"></p>
      </div>

      <div class="card">
        <div class="card-head"><h2>${icon("bell")} Alertas no celular</h2>${settings.ntfy_installed ? `<span class="badge good">ativos</span>` : `<span class="badge">desligados</span>`}</div>
        ${settings.ntfy_installed ? `
          <p class="muted" style="margin:0 0 10px;font-size:13px">O painel avisa quando a bateria está baixa, a temperatura sobe, a memória enche, o AdGuard para ou o servidor reinicia.</p>
          <div class="kv" style="max-width:none"><div><span class="k">Servidor</span><span class="v mono">${esc(settings.ntfy_server)}</span></div><div><span class="k">Tópico</span><span class="v mono">${esc(settings.ntfy_topic)}</span></div></div>
          <p class="muted-sm">No app <b>ntfy</b> do celular: Configurações → Servidor padrão → <span class="mono">${esc(settings.ntfy_server)}</span>, depois toque em + e assine <span class="mono">${esc(settings.ntfy_topic)}</span>.</p>
          <button class="btn" id="a-test">${icon("bell")}Enviar alerta de teste</button>`
      : `<p class="muted" style="margin:0 0 12px;font-size:13px">Instale o <b>ntfy</b> na página Apps para receber avisos no celular (bateria baixa, temperatura alta, AdGuard parado…).</p><a class="btn" href="#/apps">${icon("grid")}Ir para Apps</a>`}
      </div>

      <div class="card">
        <div class="card-head"><h2>${icon("key")} Senha do painel</h2></div>
        <form class="field-col" id="a-pass">
          <input class="field" type="password" id="p-cur" placeholder="Senha atual" autocomplete="current-password" required>
          <input class="field" type="password" id="p-new" placeholder="Nova senha" autocomplete="new-password" required minlength="4">
          <input class="field" type="password" id="p-new2" placeholder="Repita a nova senha" autocomplete="new-password" required>
          <div><button class="btn primary" type="submit">Trocar senha</button></div>
          <p class="muted-sm" style="margin:0">Os outros aparelhos conectados vão precisar entrar de novo.</p>
        </form>
      </div>

      ${settings.has_screen ? `<div class="card">
        <div class="card-head"><h2>${icon("sun")} Tela do servidor</h2><span class="badge" id="sc-badge"></span></div>
        <div class="row">
          <div><b style="font-weight:600">Manter a tela apagada</b><div class="muted-sm">Economiza bateria e evita marcar a tela. Fica valendo mesmo depois de reiniciar.</div></div>
          <label class="switch"><input type="checkbox" id="sc-off" ${settings.screen_off ? "checked" : ""}><span></span></label>
        </div>
        <div class="row" id="sc-row">
          <div style="flex:1">
            <div style="display:flex;justify-content:space-between;margin-bottom:8px"><b style="font-weight:600">Brilho</b><span class="num" id="sc-val">${settings.screen_level}%</span></div>
            <input type="range" class="range" id="sc-level" min="1" max="100" step="1" value="${settings.screen_level}">
            <div class="form-row" style="margin-top:10px">${[10, 30, 60, 100].map(v => `<button class="btn sm" data-lv="${v}">${v}%</button>`).join("")}</div>
          </div>
        </div>
      </div>` : ""}

      <div class="card danger-zone">
        <div class="card-head"><h2>${icon("power")} Energia</h2></div>
        <p class="muted" style="margin:0 0 14px;font-size:13px">Enquanto o servidor estiver desligado ou reiniciando, <b>a internet da casa para de abrir sites</b>, porque ele é o DNS da rede.</p>
        <div class="form-row">
          <button class="btn" id="a-reboot">${icon("refresh")}Reiniciar</button>
          <button class="btn danger" id="a-off">${icon("power")}Desligar</button>
        </div>
      </div>
    </div>`;

  $("#a-theme").onclick = e => { const t = e.target.dataset.t; if (t) applyTheme(t); };
  $("#a-lang").onclick = e => { const l = e.target.dataset.l; if (l && l !== LANG) { try { localStorage.setItem("phonelab-lang", l); } catch { } location.reload(); } };

  // ---- atualizar o painel
  const waitRestart = async (msg) => {
    modal("Reiniciando o painel", `<div class="job-status"><span class="spinner"></span>${esc(msg)}</div>`);
    await new Promise(r => setTimeout(r, 3500));
    const ping = async () => { try { const r = await fetch("/api/version", { cache: "no-store", credentials: "same-origin" }); if (r.ok || r.status === 401) return location.reload(); } catch { } setTimeout(ping, 1500); };
    ping();
  };
  api("/api/version").then(v => {
    $("#pv-ver").textContent = "versão " + v.version;
    if (v.has_backup) {
      $("#pv-rb-wrap").innerHTML = `Algo deu errado depois de atualizar? <a href="#" id="pv-rb" style="color:var(--accent)">Voltar para a versão anterior</a>`;
      $("#pv-rb").onclick = async e => {
        e.preventDefault();
        if (!confirm("Voltar o painel para a versão anterior?")) return;
        try { await api("/api/panel/rollback", { body: {} }); waitRestart("Voltando para a versão anterior…"); } catch (err) { toast(err.message, true); }
      };
    }
  }).catch(() => { });
  const loadRel = async (refresh) => {
    $("#pv-gh").innerHTML = `<div class="skeleton" style="padding:10px 0">Verificando o GitHub…</div>`;
    let r;
    try { r = await api("/api/panel/latest" + (refresh ? "?refresh=1" : "")); }
    catch (err) {
      if (route.current !== "ajustes") return;
      $("#pv-gh").innerHTML = `<div class="output err">${esc(err.message)}</div><button class="btn" id="pv-gh-check" style="margin-top:10px">${icon("refresh")}Tentar de novo</button>`;
      $("#pv-gh-check").onclick = () => loadRel(true);
      return;
    }
    setUpdateDot(r.newer);
    if (route.current !== "ajustes") return;
    $("#pv-ver").classList.toggle("warn", r.newer);
    const when = new Date(r.checked).toLocaleString(LOCALE, { hour: "2-digit", minute: "2-digit", day: "2-digit", month: "2-digit" });
    $("#pv-gh").innerHTML = `
      <p class="muted" style="margin:0;font-size:13px">${r.newer ? `Nova versão disponível no GitHub: <b>${esc(r.tag)}</b>.` : `O painel está na versão mais nova (${esc(r.tag)}).`} <span class="muted-sm">Verificado ${when}</span></p>
      ${r.newer && r.notes ? `<div class="pkglist" style="white-space:pre-wrap">${esc(r.notes)}</div>` : ""}
      <div class="form-row" style="margin-top:10px">
        ${r.newer ? `<button class="btn primary" id="pv-gh-go">${icon("download")}Atualizar para ${esc(r.tag)}</button>` : ""}
        <button class="btn" id="pv-gh-check">${icon("refresh")}Verificar agora</button>
      </div>
      <div id="pv-gh-out"></div>`;
    $("#pv-gh-check").onclick = () => loadRel(true);
    if (!r.newer) return;
    const go = $("#pv-gh-go");
    go.onclick = async () => {
      if (!confirm(`Atualizar o painel para ${r.tag}?\n\nO painel baixa a versão do GitHub, confere o arquivo e reinicia (alguns segundos). O DNS e os apps não são afetados.`)) return;
      go.disabled = true;
      $("#pv-gh-out").innerHTML = `<div class="job-status" style="margin-top:10px"><span class="spinner"></span>Baixando e conferindo ${esc(r.tag)}…</div>`;
      try {
        const res = await api("/api/panel/update-github", { body: {} });
        $("#pv-gh-out").innerHTML = `<div class="output ok">Versão ${esc(res.old)} → ${esc(res.new)}</div>`;
        if (res.restarting) waitRestart(`Instalando a versão ${res.new}. A página recarrega sozinha.`);
      } catch (err) {
        $("#pv-gh-out").innerHTML = `<div class="output err">${esc(err.message)}</div>`;
        go.disabled = false;
      }
    };
  };
  loadRel(false);
  const loadWG = async () => {
    const g = await api("/api/wireguard");
    if (route.current !== "ajustes") return;
    $("#wg-badge").textContent = g.enabled ? "ligado" : "desligado"; $("#wg-badge").classList.toggle("good", g.enabled);
    const ago = t => { if (!t) return "nunca conectou"; const m = Math.round((Date.now() / 1000 - t) / 60); return m < 3 ? "conectado agora" : m < 120 ? `visto há ${m} min` : `visto há ${Math.round(m / 60)} h`; };
    $("#wg-body").innerHTML = `
      <p class="muted-sm" style="margin:0 0 12px">Use o painel, os apps e o bloqueio de anúncios fora de casa (4G/5G). Precisa liberar a porta UDP ${g.port} no roteador. <a href="https://github.com/victorcosta/PhoneLab/blob/main/docs/pt-br/11-acesso-remoto.md" target="_blank" rel="noopener" style="text-decoration:underline">Passo a passo</a></p>
      <div class="form-row">
        <input id="wg-end" placeholder="IP público ou nome da casa (DDNS)" value="${esc(g.endpoint || "")}" style="flex:1;min-width:200px" autocapitalize="off" spellcheck="false">
        <button class="btn ${g.enabled ? "" : "primary"}" id="wg-toggle">${g.enabled ? "Desligar" : "Ligar"}</button>
      </div>
      ${g.enabled ? `
        <h3 style="margin:16px 0 6px;font-size:14px">Aparelhos</h3>
        ${g.peers.length ? g.peers.map(p => `<div class="row"><div><b style="font-weight:600">${esc(p.name)}</b><div class="muted-sm">${esc(p.ip)} · ${ago(p.last_handshake)}</div></div><button class="btn sm" data-rm="${esc(p.ip)}" data-name="${esc(p.name)}">${icon("trash")}</button></div>`).join("") : `<p class="muted-sm">Nenhum aparelho ainda.</p>`}
        <div class="form-row" style="margin-top:10px"><input id="wg-name" placeholder="Nome do aparelho (ex.: Celular da Ana)" style="flex:1;min-width:200px"><button class="btn" id="wg-add">${icon("plus")}Adicionar</button></div>` : ""}`;
    $("#wg-toggle").onclick = async () => {
      const on = !g.enabled;
      if (!on && !confirm("Desligar o acesso de fora?\n\nOs aparelhos cadastrados param de conectar até você ligar de novo (o cadastro é mantido).")) return;
      $("#wg-toggle").disabled = true;
      try { await api("/api/wireguard", { body: { on, endpoint: $("#wg-end").value, port: g.port } }); toast(on ? "Acesso de fora ligado" : "Acesso de fora desligado"); }
      catch (err) { toast(err.message, true); }
      loadWG().catch(() => { });
    };
    document.querySelectorAll("#wg-body [data-rm]").forEach(b => b.onclick = async () => {
      if (!confirm(`Remover ${b.dataset.name}?\n\nEle deixa de conseguir acessar a casa pelo WireGuard.`)) return;
      try { await api(`/api/wireguard/peers/${encodeURIComponent(b.dataset.rm)}/remove`, { body: {} }); } catch (err) { toast(err.message, true); }
      loadWG().catch(() => { });
    });
    const add = $("#wg-add");
    if (add) add.onclick = async () => {
      add.disabled = true;
      try {
        const r = await api("/api/wireguard/peers", { body: { name: $("#wg-name").value } });
        modal("Novo aparelho no WireGuard", `<p class="muted-sm" style="margin:0 0 10px">No app <b>WireGuard</b> do celular: <b>+</b> → <b>Escanear código QR</b>. Este código <b>só aparece agora</b>: ele contém a chave do aparelho e não fica guardado no servidor.</p>
          ${r.qr ? `<div style="background:#fff;padding:8px;border-radius:10px;max-width:320px;margin:0 auto">${r.qr}</div>` : `<div class="notice">${icon("alert")}<div>Não consegui gerar o QR. Use o texto abaixo.</div></div>`}
          <details style="margin-top:10px"><summary class="muted-sm" style="cursor:pointer">Ver como texto (para o computador)</summary><textarea class="mono" readonly style="width:100%;height:200px;font-size:12px;margin-top:8px">${esc(r.config)}</textarea></details>`);
      } catch (err) { toast(err.message, true); }
      add.disabled = false;
      loadWG().catch(() => { });
    };
  };
  loadWG().catch(err => { $("#wg-body").innerHTML = `<div class="output err">${esc(err.message)}</div>`; });
  const loadSMB = async () => {
    const g = await api("/api/samba");
    if (route.current !== "ajustes") return;
    $("#smb-badge").textContent = g.enabled ? "ligado" : "desligado"; $("#smb-badge").classList.toggle("good", g.enabled);
    $("#smb-body").innerHTML = `
      <p class="muted-sm" style="margin:0 0 12px">Abra uma pasta do servidor direto no Finder, no Explorador do Windows ou no app Arquivos do celular, só aqui na rede de casa. A pasta fica em <span class="mono">/srv/</span><b>nome</b>.</p>
      <div class="form-row">
        <input id="smb-folder" placeholder="Nome da pasta (ex.: arquivos)" value="${esc(g.folder || "")}" style="flex:1;min-width:200px" autocapitalize="off" spellcheck="false" ${g.enabled ? "disabled" : ""}>
        <button class="btn ${g.enabled ? "" : "primary"}" id="smb-toggle">${g.enabled ? "Desligar" : "Ligar"}</button>
      </div>
      ${g.enabled ? `
        <div class="row"><div><b style="font-weight:600">Mac e iPhone</b><div class="muted-sm mono">smb://${esc(g.host)}/${esc(g.folder)}</div></div></div>
        <div class="row"><div><b style="font-weight:600">Windows</b><div class="muted-sm mono">\\\\${esc(g.host)}\\${esc(g.folder)}</div></div></div>
        <div class="row"><div><b style="font-weight:600">Pelo IP</b><div class="muted-sm mono">smb://${esc(g.ip)}/${esc(g.folder)}</div></div></div>
        <div class="row"><div><b style="font-weight:600">Login</b><div class="muted-sm">Usuário <span class="mono">${esc(g.user)}</span> · senha <span class="mono">${esc(g.password || "")}</span></div></div></div>
        <div class="form-row" style="margin-top:10px"><button class="btn" id="smb-qr">QR para o iPhone</button></div>
        <p class="muted-sm" style="margin:10px 0 0">Para trocar de pasta, desligue, mude o nome e ligue de novo. Os arquivos não são apagados.</p>` : ""}`;
    const qrBtn = $("#smb-qr");
    if (qrBtn) qrBtn.onclick = () => modal("Abrir a pasta no iPhone", `<p class="muted-sm" style="margin:0 0 10px">Aponte a <b>câmera</b> do iPhone para o código e toque no link. O app <b>Arquivos</b> abre em <b>Conectar ao Servidor</b>. Escolha <b>Usuário Registrado</b> e digite o login abaixo. O iPhone guarda e não pede de novo.</p>
      ${g.qr ? `<div style="background:#fff;padding:8px;border-radius:10px;max-width:260px;margin:0 auto">${g.qr}</div>` : `<div class="notice">${icon("alert")}<div>Não consegui gerar o QR. No app Arquivos: <b>⋯</b> → <b>Conectar ao Servidor</b> e digite o endereço abaixo.</div></div>`}
      <p class="muted-sm" style="margin:10px 0 0;text-align:center"><span class="mono">${esc(g.url)}</span><br>Usuário <span class="mono">${esc(g.user)}</span> · senha <span class="mono">${esc(g.password || "")}</span></p>`);
    $("#smb-toggle").onclick = async () => {
      const on = !g.enabled;
      if (!on && !confirm("Desligar a pasta compartilhada?\n\nOs aparelhos deixam de acessar a pasta. Os arquivos continuam no servidor.")) return;
      $("#smb-toggle").disabled = true;
      if (on) toast("Ligando… na primeira vez instala o Samba, pode levar um minuto");
      try { await api("/api/samba", { body: { on, folder: $("#smb-folder").value } }); toast(on ? "Pasta compartilhada ligada" : "Pasta compartilhada desligada"); }
      catch (err) { toast(err.message, true); }
      loadSMB().catch(() => { });
    };
  };
  loadSMB().catch(err => { $("#smb-body").innerHTML = `<div class="output err">${esc(err.message)}</div>`; });
  $("#dg-go").onclick = async () => {
    const btn = $("#dg-go"); btn.disabled = true;
    try {
      const d = await api("/api/device/diagnostics");
      const text = "### Diagnóstico\n```\n" + d.report + "```\n\n### Rascunho de perfil\n```json\n" + d.profile + "\n```\n";
      modal("Relato do aparelho", `<p class="muted-sm" style="margin:0 0 10px">Copie e cole no campo <b>Informações do aparelho</b> do relato. Confira antes: o texto não tem senhas, só dados do hardware.</p>
        <textarea id="dg-text" class="mono" readonly style="width:100%;height:320px;font-size:12px">${esc(text)}</textarea>
        <div class="form-row" style="margin-top:10px"><button class="btn primary" id="dg-copy">Copiar</button><a class="btn" href="https://github.com/victorcosta/PhoneLab/issues/new?template=device-report.yml" target="_blank" rel="noopener">Abrir relato no GitHub</a></div>`);
      $("#dg-copy").onclick = async () => {
        const ta = $("#dg-text");
        try { await navigator.clipboard.writeText(ta.value); } catch { ta.select(); document.execCommand("copy"); } // http sem cadeado não tem clipboard API
        toast("Copiado");
      };
    } catch (err) { toast(err.message, true); }
    btn.disabled = false;
  };
  $("#hs-on").onchange = async e => {
    const on = e.target.checked;
    if (!confirm(on ? "Ligar o HTTPS da casa?\n\nO Caddy cria o certificado e todos os endereços ganham também o https://. O http:// continua funcionando." : "Desligar o HTTPS da casa?\n\nOs endereços https:// param de abrir (inclusive o Vaultwarden).")) { e.target.checked = !on; return; }
    e.target.disabled = true;
    try {
      await api("/api/https", { body: { on } });
      PROTO = on ? "https" : "http";
      $("#hs-badge").textContent = on ? "ligado" : "desligado"; $("#hs-badge").classList.toggle("good", on);
      toast(on ? "HTTPS ligado. Agora instale o certificado nos aparelhos." : "HTTPS desligado");
    } catch (err) { e.target.checked = !on; toast(err.message, true); }
    e.target.disabled = false;
  };
  $("#pv-daily").onchange = async e => {
    try { await api("/api/panel/update-check", { body: { on: e.target.checked } }); toast(e.target.checked ? "Verificação diária ligada" : "Verificação diária desligada"); }
    catch (err) { e.target.checked = !e.target.checked; toast(err.message, true); }
  };
  $("#pv-file").onchange = e => {
    const f = e.target.files[0];
    $("#pv-label").textContent = f ? f.name : "Escolher arquivo…";
    $("#pv-go").disabled = !f;
    $("#pv-out").innerHTML = "";
  };
  $("#pv-go").onclick = () => {
    const f = $("#pv-file").files[0]; if (!f) return;
    if (!confirm(`Atualizar o painel com ${f.name}?\n\nO painel reinicia em seguida (alguns segundos). O DNS e os apps não são afetados.`)) return;
    const bar = $("#pv-bar"), fill = bar.querySelector("span");
    bar.classList.remove("hidden"); $("#pv-go").disabled = true;
    const xhr = new XMLHttpRequest();
    xhr.open("POST", "/api/panel/update");
    xhr.withCredentials = true;
    xhr.setRequestHeader("Content-Type", "application/octet-stream");
    xhr.upload.onprogress = ev => { if (ev.lengthComputable) fill.style.width = (100 * ev.loaded / ev.total) + "%"; };
    xhr.onload = () => {
      let r = {}; try { r = JSON.parse(xhr.responseText); } catch { }
      if (xhr.status === 200 && r.ok) {
        $("#pv-out").innerHTML = `<div class="output ok">Versão ${esc(r.old)} → ${esc(r.new)}</div>`;
        if (r.restarting) waitRestart(`Instalando a versão ${r.new}. A página recarrega sozinha.`);
      } else {
        $("#pv-out").innerHTML = `<div class="output err">${esc(r.error || "erro " + xhr.status)}</div>`;
        $("#pv-go").disabled = false; bar.classList.add("hidden");
      }
    };
    xhr.onerror = () => { $("#pv-out").innerHTML = `<div class="output err">Falha na conexão durante o envio</div>`; $("#pv-go").disabled = false; };
    xhr.send(f);
  };

  const loadUpd = async (refresh) => {
    $("#u-body").innerHTML = `<div class="skeleton" style="padding:14px 0">Verificando…</div>`;
    try {
      const u = await api("/api/system/updates" + (refresh ? "?refresh=1" : ""));
      if (route.current !== "ajustes") return;
      const n = (u.packages || []).length;
      $("#u-badge").innerHTML = n ? `<span class="badge warn">${n} pendente${n > 1 ? "s" : ""}</span>` : `<span class="badge good">em dia</span>`;
      $("#u-body").innerHTML = `
        <p class="muted" style="margin:0;font-size:13px">${n ? `${n} pacote${n > 1 ? "s" : ""} com atualização disponível.` : "O sistema está atualizado."} <span class="muted-sm">Verificado ${new Date(u.checked).toLocaleString(LOCALE, { hour: "2-digit", minute: "2-digit", day: "2-digit", month: "2-digit" })}</span></p>
        ${n ? `<div class="pkglist">${u.packages.map(esc).join("<br>")}</div>` : ""}
        <div class="form-row" style="margin-top:10px">
          ${n ? `<button class="btn primary" id="u-go">${icon("download")}Atualizar sistema</button>` : ""}
          <button class="btn" id="u-check">${icon("refresh")}Verificar agora</button>
        </div>`;
      $("#u-check").onclick = () => loadUpd(true);
      if (n) $("#u-go").onclick = async () => {
        if (!confirm("Atualizar o sistema agora? Pode levar alguns minutos. O DNS continua funcionando durante a atualização.")) return;
        try { const r = await api("/api/system/upgrade", { body: {} }); await runJob(r.job, "Atualizando o sistema"); loadUpd(true); }
        catch (err) { toast(err.message, true); }
      };
    } catch (err) { $("#u-body").innerHTML = `<div class="notice">${esc(err.message)}</div>`; }
  };
  loadUpd(false);

  if ($("#a-test")) $("#a-test").onclick = async () => {
    try { await api("/api/alerts/test", { body: {} }); toast("Alerta enviado. Confira o celular."); } catch (err) { toast(err.message, true); }
  };

  $("#a-pass").onsubmit = async e => {
    e.preventDefault();
    if ($("#p-new").value !== $("#p-new2").value) { toast("As senhas novas não batem", true); return; }
    try { await api("/api/password", { body: { current: $("#p-cur").value, new: $("#p-new").value } }); e.target.reset(); toast("Senha trocada"); }
    catch (err) { toast(err.message, true); }
  };

  const power = async (action) => {
    const txt = action === "reboot"
      ? `Reiniciar o ${HOST}?\n\nA internet da casa fica sem DNS por 1–2 minutos até ele voltar.`
      : `Desligar o ${HOST}?\n\nA internet da casa vai parar de abrir sites até alguém ligá-lo de novo pelo botão (ou voltar o DNS do roteador para o automático).`;
    if (!confirm(txt)) return;
    if (action === "poweroff" && prompt('Para confirmar, digite DESLIGAR') !== "DESLIGAR") return;
    try {
      await api("/api/system/power", { body: { action } });
      modal(action === "reboot" ? "Reiniciando…" : "Desligando…", `<div class="job-status"><span class="spinner"></span>${action === "reboot" ? `O ${esc(HOST)} está reiniciando. Esta página tenta reconectar sozinha.` : `O ${esc(HOST)} está desligando. Você já pode fechar esta página.`}</div>`);
      if (action === "reboot") {
        await new Promise(r => setTimeout(r, 20000));
        const wait = async () => { try { await fetch("/api/me", { cache: "no-store" }); location.reload(); } catch { setTimeout(wait, 4000); } };
        wait();
      }
    } catch (err) { toast(err.message, true); }
  };
  // ---- tela
  const scUpdate = (off, now) => {
    $("#sc-row").style.opacity = off ? ".45" : "1";
    $("#sc-level").disabled = off;
    $("#sc-row").querySelectorAll("button").forEach(b => b.disabled = off);
    $("#sc-badge").textContent = off ? "apagada" : now >= 0 ? `acesa · ${now}%` : "acesa";
    $("#sc-badge").className = "badge" + (off ? "" : " good");
  };
  if (settings.has_screen) {
  scUpdate(settings.screen_off, settings.screen_now);
  const scSend = async body => {
    try { const r = await api("/api/screen", { body }); scUpdate(r.screen_off, r.now); return r; }
    catch (err) { toast(err.message, true); }
  };
  $("#sc-off").onchange = async e => { const r = await scSend({ off: e.target.checked }); if (r) toast(r.screen_off ? "Tela apagada" : `Tela acesa em ${r.level}%`); else e.target.checked = !e.target.checked; };
  let scTmr;
  $("#sc-level").oninput = e => {
    $("#sc-val").textContent = e.target.value + "%";
    clearTimeout(scTmr); scTmr = setTimeout(() => scSend({ level: +e.target.value }), 250);
  };
  $("#sc-row").onclick = e => {
    const b = e.target.closest("button[data-lv]"); if (!b) return;
    $("#sc-level").value = b.dataset.lv; $("#sc-val").textContent = b.dataset.lv + "%";
    scSend({ level: +b.dataset.lv });
  };
  }
  $("#a-reboot").onclick = () => power("reboot");
  $("#a-off").onclick = () => power("poweroff");
};

/* ------------------------------------------------------------------ page: roteador */
pages.roteador = async function () {
  const view = $("#view");
  const [apps, sm] = await Promise.all([api("/api/apps").catch(() => ({})), SERVER_IP ? null : api("/api/summary").catch(() => ({}))]);
  if (sm && sm.ip) SERVER_IP = sm.ip;
  const ag = ((apps && apps.apps) || []).find(a => a.id === "adguard");
  const ip = esc(SERVER_IP || "IP do servidor"), dom = esc(DOMAIN);
  const step = (n, html) => `<div class="row" style="align-items:flex-start;gap:12px"><span class="badge">${n}</span><div style="flex:1">${html}</div></div>`;
  const brand = (name, html) => `<details class="r-brand"><summary>${name}</summary><div class="muted-sm">${html}</div></details>`;
  view.innerHTML = `
    <div class="page-head"><div><h1>Configurar o roteador</h1><p>Para o bloqueio de anúncios e os nomes ${dom} valerem em todos os aparelhos da casa</p></div></div>
    ${ag && !ag.installed ? `<div class="notice">${icon("alert")}<div><b>O AdGuard Home não está instalado.</b> <a href="#/apps" style="text-decoration:underline">Instale na Loja</a> antes de mudar o roteador: sem ele, a internet da casa para de abrir sites.</div></div>` : ""}
    <div class="card" style="margin-bottom:16px">
      <div class="card-head"><h2>${icon("wifi")} Teste ao vivo</h2></div>
      <div id="r-status"><span class="badge"><span class="spinner"></span>Testando…</span></div>
      <div id="r-tips"></div>
    </div>
    <div class="card" style="margin-bottom:16px">
      <div class="card-head"><h2>${icon("check")} Passo a passo</h2></div>
      ${step(1, `<b>Reserve o IP ${ip} para este servidor.</b><div class="muted-sm">No roteador, procure por “Reserva de DHCP”, “Reserva de endereço” ou “IP fixo”. Assim o endereço do servidor nunca muda.</div>`)}
      ${step(2, `<b>Coloque ${ip} como DNS primário da rede.</b><div class="muted-sm">Fica nas opções do servidor DHCP (às vezes em “LAN”). Deixe o DNS secundário vazio ou repita ${ip}: com 8.8.8.8 ou o da operadora, parte dos aparelhos foge do bloqueio.</div>`)}
      ${step(3, `<b>Reconecte o Wi-Fi.</b><div class="muted-sm">Desligue e ligue o Wi-Fi deste aparelho (ou espere alguns minutos). O teste acima fica verde quando der certo.</div>`)}
    </div>
    <div class="card">
      <div class="card-head"><h2>${icon("globe")} Onde fica no seu roteador</h2></div>
      <p class="muted-sm" style="margin:0 0 8px">Os nomes dos menus mudam um pouco entre modelos e versões.</p>
      ${brand("TP-Link Deco (app Deco)", `DNS: <b>Mais → Avançado → Servidor DHCP → Endereço DNS</b>, escolha Personalizado e coloque ${ip}.<br>Reserva: <b>Mais → Avançado → Reserva de endereço</b>, escolha este servidor (${esc(HOST)}).`)}
      ${brand("TP-Link (pelo navegador)", `Abra <span class="mono">http://tplinkwifi.net</span> ou <span class="mono">http://192.168.0.1</span>. DNS: <b>Avançado → Rede → Servidor DHCP → DNS primário</b> = ${ip}.<br>Reserva: na mesma tela, <b>Reserva de endereço</b>.`)}
      ${brand("Modem da operadora (Vivo, Claro, TIM, Oi…)", `Abra <span class="mono">http://192.168.15.1</span> (Vivo) ou <span class="mono">http://192.168.0.1</span> / <span class="mono">http://192.168.1.1</span> e procure <b>LAN</b> ou <b>DHCP</b>. Muitos modems de operadora não deixam trocar o DNS. Nesse caso: peça à operadora o modo <b>bridge</b> e use um roteador seu, ou coloque ${ip} como DNS manualmente em cada aparelho.`)}
      ${brand("Outro roteador", `Procure nas configurações por <b>DHCP</b>, <b>LAN</b> ou <b>DNS</b>. A reserva costuma se chamar “IP estático”, “Reserva de DHCP” ou “Address Reservation”.`)}
    </div>`;

  // o navegador tenta carregar uma imagem pelo nome: só abre se o DNS deste aparelho já é o servidor
  const test = () => new Promise(res => {
    const img = new Image(), t = setTimeout(() => { img.src = ""; res(false); }, 4000);
    img.onload = () => { clearTimeout(t); res(true); };
    img.onerror = () => { clearTimeout(t); res(false); };
    img.src = `${location.protocol}//${DOMAIN}/icon-192.png?t=${Date.now()}`; // mesmo protocolo da página: https bloqueia imagem http
  });
  let fails = 0;
  const check = async () => {
    const ok = await test();
    const st = $("#r-status"), tips = $("#r-tips");
    if (route.current !== "roteador" || !st) return;
    fails = ok ? 0 : fails + 1;
    st.innerHTML = ok
      ? `<span class="badge good"><span class="dot"></span>Este aparelho já usa o servidor como DNS</span><p class="muted-sm" style="margin:10px 0 0">Os endereços <b>http://${dom}</b> e <b>http://nome.${dom}</b> funcionam aqui. Para conferir outro aparelho, abra esta página nele.</p>`
      : `<span class="badge warn"><span class="spinner"></span>Ainda não: este aparelho não abre http://${dom}</span><p class="muted-sm" style="margin:10px 0 0">O teste se repete a cada 5 segundos.</p>`;
    tips.innerHTML = !ok && fails >= 3 ? `<div class="muted-sm" style="margin-top:12px;border-top:1px solid var(--border);padding-top:12px"><b>Já mudou o roteador e continua assim?</b> Algo neste aparelho pode estar usando outro DNS:
      <ul style="margin:6px 0 0;padding-left:18px">
        <li><b>Android:</b> Configurações → Rede → <b>DNS privado</b> → Desativado ou Automático.</li>
        <li><b>iPhone/Mac:</b> desligue a <b>Retransmissão Privada do iCloud</b> e, em Ajustes → Wi-Fi → ⓘ, o <b>Limitar rastreamento de endereço IP</b>.</li>
        <li><b>VPN</b> ligada usa o DNS dela: desligue para testar.</li>
        <li><b>Navegador com DNS seguro</b> (Chrome: Privacidade → Usar DNS seguro; Firefox: DNS por HTTPS): desative.</li>
        <li>Reconecte o Wi-Fi: alguns aparelhos guardam o DNS antigo por um tempo.</li>
      </ul></div>` : "";
  };
  check();
  every(5000, check);
};

/* ------------------------------------------------------------------ boot */
function showLogin() {
  clearTimers();
  $("#app").classList.add("hidden");
  $("#login").classList.remove("hidden");
  setTimeout(() => $("#login-pass").focus(), 50);
}
/* ponto no menu Ajustes quando há versão nova do painel (some sozinho depois de atualizar) */
function setUpdateDot(on) {
  const a = $('#nav a[data-route="ajustes"]');
  let dot = a.querySelector(".nav-dot");
  if (on && !dot) { dot = document.createElement("span"); dot.className = "nav-dot"; dot.title = "Nova versão do painel"; a.appendChild(dot); }
  if (!on && dot) dot.remove();
}
function showSetup(s) {
  clearTimers();
  $("#login").classList.add("hidden");
  $("#app").classList.add("hidden");
  $("#setup").classList.remove("hidden");
  const name = $("#s-name"), dom = $("#s-domain");
  name.value = s.name || "";
  dom.value = s.domain === "phonelab.lan" && s.name ? s.name + ".lan" : (s.domain || "");
  let touched = false;
  dom.oninput = () => { touched = true; };
  name.oninput = () => { if (!touched) dom.value = (name.value.trim().toLowerCase() || "phonelab") + ".lan"; };
  if (!s.lan) {
    $("#setup-error").textContent = "Abra esta página num aparelho conectado ao Wi-Fi da casa.";
    $("#setup-go").disabled = true;
  }
  setTimeout(() => $("#s-pass").focus(), 50);
}
$("#setup-form").onsubmit = async e => {
  e.preventDefault();
  const err = $("#setup-error"), btn = $("#setup-go");
  err.textContent = "";
  if ($("#s-pass").value !== $("#s-pass2").value) { err.textContent = "As senhas não batem."; return; }
  const blocker = $("#setup-form input[name=blocker]:checked").value;
  btn.disabled = true;
  try {
    const r = await api("/api/setup", { body: { password: $("#s-pass").value, name: $("#s-name").value, domain: $("#s-domain").value, blocker } });
    $("#setup").classList.add("hidden");
    $("#s-pass").value = $("#s-pass2").value = "";
    history.replaceState(null, "", blocker ? "#/roteador" : "#/");
    await showApp();
    if (r.warning) toast(r.warning, true);
    if (r.job) { await runJob(r.job, "Instalando o AdGuard Home"); if (route.current === "roteador") route(); }
  } catch (x) { err.textContent = x.message; btn.disabled = false; }
};
async function showApp() {
  $("#login").classList.add("hidden");
  $("#app").classList.remove("hidden");
  await Promise.all([loadLinks(), api("/api/settings").then(st => { DOMAIN = st.domain || DOMAIN; DEVICE = st; PROTO = st.https ? "https" : "http"; }).catch(() => { })]);
  api("/api/panel/latest").then(r => setUpdateDot(r.newer)).catch(() => { });
  api("/api/summary").then(sm => { HOST = sm.host; SERVER_IP = sm.ip; $("#brand-host").textContent = sm.host; $("#brand-ip").textContent = sm.ip || "—"; document.title = sm.host + " · PhoneLab"; }).catch(() => { });
  route();
}

$("#login-form").onsubmit = async e => {
  e.preventDefault();
  $("#login-error").textContent = "";
  try { await api("/api/login", { body: { password: $("#login-pass").value } }); $("#login-pass").value = ""; showApp(); }
  catch (err) { $("#login-error").textContent = err.message; }
};
// Safari nem sempre envia o formulário com Enter no campo de senha; garante o envio
$("#login-pass").onkeydown = e => { if (e.key === "Enter" && !e.isComposing) { e.preventDefault(); $("#login-form").requestSubmit(); } };
$("#theme-btn").onclick = () => applyTheme(THEMES[(THEMES.indexOf(getTheme()) + 1) % THEMES.length]);
matchMedia("(prefers-color-scheme: dark)").addEventListener("change", () => { if (getTheme() === "auto") applyTheme("auto"); });
$("#logout").onclick = async () => { await api("/api/logout", { body: {} }).catch(() => { }); showLogin(); };
$("#modal-close").onclick = closeModal;
$("#modal").onclick = e => { if (e.target.id === "modal") closeModal(); };
document.addEventListener("keydown", e => { if (e.key === "Escape") closeModal(); });
window.addEventListener("hashchange", () => { if (!$("#app").classList.contains("hidden")) route(); });
window.addEventListener("beforeunload", e => { if (caddyDirty) { e.preventDefault(); e.returnValue = ""; } });

hydrateIcons();
applyTheme(getTheme());
loadLang().then(() => api("/api/me")).then(showApp).catch(async () => {
  const s = await api("/api/setup").catch(() => ({}));
  if (s.needed) showSetup(s); else showLogin();
});
