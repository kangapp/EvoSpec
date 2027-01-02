#!/usr/bin/env node
// EvoSpec design-check: zero-dependency read-only DOM/CSS visual & anti-AI-slop linter.
// Requires Node.js 22+ (native WebSocket) and a local Chrome/Chromium/Edge binary.

import { spawn } from "node:child_process";
import fs from "node:fs";
import http from "node:http";
import os from "node:os";
import path from "node:path";

const MIME = {
  ".html": "text/html; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".js": "application/javascript; charset=utf-8",
  ".mjs": "application/javascript; charset=utf-8",
  ".json": "application/json; charset=utf-8",
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".jpg": "image/jpeg",
  ".jpeg": "image/jpeg",
  ".webp": "image/webp",
  ".woff2": "font/woff2",
  ".woff": "font/woff",
  ".ttf": "font/ttf",
};

const USAGE = `EvoSpec design-check · 只读多视口 DOM 与模板味体检脚本

用法:
  node design-lint.mjs <file.html|http-url> [--out <dir>] [--sizes 1280x800,375x812,320x568] [--click <selector>]
  node design-lint.mjs --self-check
  node design-lint.mjs --help

说明:
  - 零 npm 依赖，需 Node.js 22+ 与本机 Chrome/Chromium/Edge（可用 CHROME_PATH 指定）。
  - 仅在 127.0.0.1 启动临时静态服务，不修改被测文件，不外发页面数据。
  - 环境缺少 Node 22+ 或本机浏览器时返回 status="unavailable" 且退出码 0，供调用方降级处理。
`;

function parseArgs(argv) {
  const opts = {
    target: "",
    out: "",
    sizes: ["1280x800", "375x812", "320x568"],
    click: "",
    help: false,
    selfCheck: false,
  };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === "--help" || a === "-h") opts.help = true;
    else if (a === "--self-check") opts.selfCheck = true;
    else if (a === "--out" && argv[i + 1]) opts.out = argv[++i];
    else if (a === "--sizes" && argv[i + 1]) opts.sizes = argv[++i].split(",").filter(Boolean);
    else if (a === "--click" && argv[i + 1]) opts.click = argv[++i];
    else if (!a.startsWith("-") && !opts.target) opts.target = a;
  }
  return opts;
}

function nodeMajor() {
  const m = /^v?(\d+)/.exec(process.versions.node || "");
  return m ? Number(m[1]) : 0;
}

function findChrome() {
  if (process.env.CHROME_PATH !== undefined) {
    const p = process.env.CHROME_PATH.trim();
    return p && fs.existsSync(p) ? p : null;
  }
  const candidates = [
    "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
    "/Applications/Chromium.app/Contents/MacOS/Chromium",
    "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
    "/usr/bin/google-chrome",
    "/usr/bin/google-chrome-stable",
    "/usr/bin/chromium",
    "/usr/bin/chromium-browser",
    "/usr/bin/microsoft-edge",
    "C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe",
    "C:\\Program Files (x86)\\Google\\Chrome\\Application\\chrome.exe",
    "C:\\Program Files\\Microsoft\\Edge\\Application\\msedge.exe",
    "C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe",
  ];
  for (const p of candidates) {
    if (fs.existsSync(p)) return p;
  }
  const pwRoots = [
    path.join(os.homedir(), "Library/Caches/ms-playwright"),
    path.join(os.homedir(), ".cache/ms-playwright"),
    path.join(os.homedir(), "AppData/Local/ms-playwright"),
  ];
  for (const pwDir of pwRoots) {
    if (!fs.existsSync(pwDir)) continue;
    for (const d of fs.readdirSync(pwDir)) {
      const bins = [
        path.join(pwDir, d, "chrome-mac-arm64/Google Chrome for Testing.app/Contents/MacOS/Google Chrome for Testing"),
        path.join(pwDir, d, "chrome-mac/Google Chrome for Testing.app/Contents/MacOS/Google Chrome for Testing"),
        path.join(pwDir, d, "chrome-headless-shell-mac-arm64/chrome-headless-shell"),
        path.join(pwDir, d, "chrome-linux/chrome"),
        path.join(pwDir, d, "chrome-headless-shell-linux64/chrome-headless-shell"),
        path.join(pwDir, d, "chrome-win/chrome.exe"),
      ];
      for (const b of bins) {
        if (fs.existsSync(b)) return b;
      }
    }
  }
  return null;
}

function checkEnvironment() {
  const major = nodeMajor();
  if (major < 22 || typeof globalThis.WebSocket !== "function") {
    return {
      status: "unavailable",
      reason: `Requires Node.js 22+ with native WebSocket (found ${process.version})`,
      node: process.version,
      browser: null,
    };
  }
  const browser = findChrome();
  if (!browser) {
    return {
      status: "unavailable",
      reason: "No local Chrome/Chromium/Edge binary found (set CHROME_PATH to specify one)",
      node: process.version,
      browser: null,
    };
  }
  return { status: "ok", node: process.version, browser };
}

function startStaticServer(filePath) {
  const realFile = fs.realpathSync(filePath);
  const rootDir = path.dirname(realFile);
  const entryName = path.basename(realFile);
  return new Promise((resolve, reject) => {
    const server = http.createServer((req, res) => {
      const cleanUrl = (req.url || "/").split("?")[0];
      let rel;
      try {
        rel = decodeURIComponent(cleanUrl === "/" ? entryName : cleanUrl.replace(/^\/+/, ""));
      } catch {
        res.writeHead(400); res.end("Bad Request"); return;
      }
      const candidate = path.resolve(rootDir, rel);
      if (!candidate.startsWith(rootDir + path.sep) && candidate !== rootDir) {
        res.writeHead(403); res.end("Forbidden"); return;
      }
      if (!fs.existsSync(candidate)) {
        res.writeHead(404); res.end("Not found"); return;
      }
      let realTarget;
      try {
        realTarget = fs.realpathSync(candidate);
      } catch {
        res.writeHead(404); res.end("Not found"); return;
      }
      if (!realTarget.startsWith(rootDir + path.sep) && realTarget !== rootDir) {
        res.writeHead(403); res.end("Forbidden"); return;
      }
      if (fs.statSync(realTarget).isDirectory()) {
        res.writeHead(404); res.end("Not found"); return;
      }
      const ext = path.extname(realTarget).toLowerCase();
      res.writeHead(200, { "Content-Type": MIME[ext] || "application/octet-stream" });
      fs.createReadStream(realTarget).pipe(res);
    });
    server.on("error", reject);
    server.listen(0, "127.0.0.1", () => {
      const { port } = server.address();
      resolve({ server, url: `http://127.0.0.1:${port}/${encodeURIComponent(entryName)}` });
    });
  });
}

function launchChrome(chromePath) {
  const userDataDir = fs.mkdtempSync(path.join(os.tmpdir(), "evospec-design-check-"));
  const proc = spawn(chromePath, [
    "--headless=new",
    "--disable-gpu",
    "--no-first-run",
    "--no-default-browser-check",
    "--remote-debugging-port=0",
    `--user-data-dir=${userDataDir}`,
    "about:blank",
  ], { stdio: ["ignore", "pipe", "pipe"] });

  return new Promise((resolve, reject) => {
    let buf = "";
    const timer = setTimeout(() => {
      proc.kill("SIGKILL");
      reject(new Error("Chrome CDP startup timed out"));
    }, 15000);
    proc.stderr.on("data", (chunk) => {
      buf += chunk.toString("utf8");
      const m = buf.match(/DevTools listening on (ws:\/\/[^\s]+)/);
      if (m) {
        clearTimeout(timer);
        resolve({ proc, wsUrl: m[1], userDataDir });
      }
    });
    proc.on("error", (err) => { clearTimeout(timer); reject(err); });
    proc.on("exit", (code) => {
      clearTimeout(timer);
      reject(new Error(`Chrome exited early (${code}): ${buf.slice(0, 300)}`));
    });
  });
}

class CDPClient {
  constructor(ws) {
    this.ws = ws;
    this.id = 0;
    this.pending = new Map();
    this.listeners = [];
    ws.addEventListener("message", (ev) => {
      const msg = JSON.parse(ev.data.toString());
      if (msg.id && this.pending.has(msg.id)) {
        const { resolve, reject } = this.pending.get(msg.id);
        this.pending.delete(msg.id);
        if (msg.error) reject(new Error(msg.error.message || JSON.stringify(msg.error)));
        else resolve(msg.result);
      } else {
        for (const fn of this.listeners) fn(msg);
      }
    });
  }
  static async connect(wsUrl) {
    const ws = new WebSocket(wsUrl);
    await new Promise((resolve, reject) => {
      ws.addEventListener("open", resolve, { once: true });
      ws.addEventListener("error", reject, { once: true });
    });
    return new CDPClient(ws);
  }
  send(method, params = {}, sessionId = undefined) {
    const id = ++this.id;
    const payload = { id, method, params };
    if (sessionId) payload.sessionId = sessionId;
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject });
      this.ws.send(JSON.stringify(payload));
    });
  }
  onEvent(fn) {
    this.listeners.push(fn);
    return () => { this.listeners = this.listeners.filter((f) => f !== fn); };
  }
  close() { try { this.ws.close(); } catch {} }
}

const AUDIT_SCRIPT = `(() => {
  const errors = [];
  const signals = [];
  const seen = new Set();
  let skippedBgImageText = 0;

  const describe = (el) => {
    if (!el || !el.tagName) return "";
    const tag = el.tagName.toLowerCase();
    const id = el.id ? "#" + el.id : "";
    const cls = typeof el.className === "string" && el.className.trim()
      ? "." + el.className.trim().split(/\\s+/).slice(0, 2).join(".") : "";
    const txt = (el.innerText || "").trim().replace(/\\s+/g, " ").slice(0, 28);
    return tag + id + cls + (txt ? "「" + txt + "」" : "");
  };
  const push = (bucket, rule, el, detail = "") => {
    const target = describe(el);
    const key = rule + "|" + target + "|" + detail;
    if (seen.has(key)) return;
    seen.add(key);
    bucket.push({ rule, target, detail });
  };
  const css = (el) => getComputedStyle(el);
  const shown = (el) => {
    if (!el || el.nodeType !== 1) return false;
    const s = css(el);
    if (s.display === "none" || s.visibility === "hidden" || s.visibility === "collapse") return false;
    const r = el.getBoundingClientRect();
    return r.width > 0.5 && r.height > 0.5;
  };
  const opacity = (el) => {
    let o = 1;
    for (let n = el; n && n.nodeType === 1; n = n.parentElement) o *= parseFloat(css(n).opacity || "1");
    return o;
  };
  const parseRgba = (str) => {
    if (!str || str === "transparent") return { r: 0, g: 0, b: 0, a: 0 };
    const m = str.match(/rgba?\\((\\d+(?:\\.\\d+)?),\\s*(\\d+(?:\\.\\d+)?),\\s*(\\d+(?:\\.\\d+)?)(?:,\\s*(\\d+(?:\\.\\d+)?))?\\)/);
    if (!m) return { r: 0, g: 0, b: 0, a: 0 };
    return { r: +m[1], g: +m[2], b: +m[3], a: m[4] === undefined ? 1 : +m[4] };
  };
  const blend = (fg, bg) => {
    const a = fg.a + bg.a * (1 - fg.a);
    if (a <= 0) return { r: 255, g: 255, b: 255, a: 1 };
    return {
      r: (fg.r * fg.a + bg.r * bg.a * (1 - fg.a)) / a,
      g: (fg.g * fg.a + bg.g * bg.a * (1 - fg.a)) / a,
      b: (fg.b * fg.a + bg.b * bg.a * (1 - fg.a)) / a,
      a,
    };
  };
  const effectiveBg = (el) => {
    const chain = [];
    for (let n = el; n && n.nodeType === 1; n = n.parentElement) chain.push(parseRgba(css(n).backgroundColor));
    let cur = { r: 255, g: 255, b: 255, a: 1 };
    for (let i = chain.length - 1; i >= 0; i--) cur = blend(chain[i], cur);
    return cur;
  };
  const luminance = ({ r, g, b }) => {
    const f = (v) => { v /= 255; return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4; };
    return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b);
  };
  const contrastRatio = (c1, c2) => {
    const l1 = luminance(c1), l2 = luminance(c2);
    return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
  };
  const rgbToHsl = ({ r, g, b }) => {
    r /= 255; g /= 255; b /= 255;
    const max = Math.max(r, g, b), min = Math.min(r, g, b);
    let h = 0, s = 0, l = (max + min) / 2;
    if (max !== min) {
      const d = max - min;
      s = l > 0.5 ? d / (2 - max - min) : d / (max + min);
      if (max === r) h = (g - b) / d + (g < b ? 6 : 0);
      else if (max === g) h = (b - r) / d + 2;
      else h = (r - g) / d + 4;
      h *= 60;
    }
    return { h, s, l };
  };
  const hasBgImageAncestor = (el) => {
    for (let n = el; n && n.nodeType === 1; n = n.parentElement) {
      if (css(n).backgroundImage !== "none") return true;
    }
    return false;
  };
  const ownText = (el) => {
    let out = "";
    for (const n of el.childNodes) if (n.nodeType === 3) out += n.textContent;
    return out.replace(/\\s+/g, " ").trim();
  };
  const isZoomSensitiveInput = (el) => {
    if (el.matches("select,textarea")) return true;
    if (!el.matches("input")) return false;
    const t = (el.getAttribute("type") || "text").toLowerCase();
    return !["checkbox", "radio", "range", "color", "file", "hidden", "button", "submit", "reset", "image"].includes(t);
  };

  // 1. Horizontal overflow & broken images
  const expectedW = __EXPECTED_W__;
  const overflowPx = Math.round(Math.max(document.documentElement.scrollWidth, window.innerWidth) - expectedW);
  if (overflowPx > 1) push(errors, "horizontalOverflow", document.documentElement, overflowPx + "px");
  for (const img of document.querySelectorAll("img")) {
    if (shown(img) && (!img.complete || img.naturalWidth === 0)) push(errors, "brokenImage", img, img.getAttribute("src") || "");
  }

  const all = [...document.querySelectorAll("body *")];
  const texts = all.filter((el) => shown(el) && opacity(el) > 0.05 && ownText(el).length > 0);

  // 2. contrastLow, smallText, inputZoom (calibrated)
  for (const el of texts) {
    const s = css(el);
    const size = parseFloat(s.fontSize) || 14;
    const weight = parseInt(s.fontWeight, 10) || 400;
    if (size < 11 && !el.closest("sup,sub")) push(errors, "smallText", el, size.toFixed(1) + "px");
    if (hasBgImageAncestor(el)) {
      skippedBgImageText++;
    } else {
      const fg = parseRgba(s.color);
      const bg = effectiveBg(el);
      if (fg.a > 0.1) {
        const compFg = blend({ ...fg, a: fg.a * opacity(el) }, bg);
        const cr = contrastRatio(compFg, bg);
        const large = size >= 24 || (size >= 18.66 && weight >= 700);
        const floor = large ? 3.0 : 4.5;
        if (cr < floor && !el.matches(":disabled,[aria-disabled='true']")) {
          push(errors, "contrastLow", el, cr.toFixed(2) + ":1 < " + floor + ":1");
        }
      }
    }
  }
  if (window.innerWidth <= 480) {
    for (const el of document.querySelectorAll("input,select,textarea")) {
      if (!shown(el) || !isZoomSensitiveInput(el)) continue;
      const size = parseFloat(css(el).fontSize) || 14;
      if (size < 16) push(errors, "inputZoom", el, size.toFixed(1) + "px");
    }
  }

  // 3. nonNativeClickable
  const nativeSel = "a[href],button,input,select,textarea,summary,label,[contenteditable='true']";
  for (const el of document.querySelectorAll("div,span")) {
    if (!shown(el) || opacity(el) <= 0.05) continue;
    const explicit = el.matches("[onclick],[role='button']") || typeof el.onclick === "function";
    const pointerOnly = !explicit && el.childElementCount === 0 && ownText(el).length > 0 && css(el).cursor === "pointer"
      && (!el.parentElement || css(el.parentElement).cursor !== "pointer");
    if (!explicit && !pointerOnly) continue;
    if (el.tabIndex >= 0 || el.closest(nativeSel) || el.querySelector(nativeSel)) continue;
    push(errors, "nonNativeClickable", el, explicit ? "role/onclick 无 tabindex" : "pointer 伪按钮");
  }

  // 4. hoverOnly (narrow/touch)
  if (window.innerWidth <= 480) {
    const controls = [...document.querySelectorAll("button,a[href],[role='button'],[onclick]")].filter((el) => !el.matches(":disabled"));
    const hiddenControls = controls.filter((el) => !shown(el) || opacity(el) <= 0.05);
    const visitRules = (rules) => {
      for (const r of rules) {
        if (r instanceof CSSMediaRule && !matchMedia(r.conditionText).matches) continue;
        if (r instanceof CSSGroupingRule) { visitRules(r.cssRules); continue; }
        if (!r.selectorText || !r.selectorText.includes(":hover") || !r.style) continue;
        const st = r.style;
        if (!(st.opacity || st.visibility || st.display)) continue;
        for (const part of r.selectorText.split(",")) {
          if (!part.includes(":hover")) continue;
          const relaxed = part.replaceAll(":hover", "");
          for (const el of hiddenControls) {
            try { if (el.matches(relaxed)) push(errors, "hoverOnly", el, part.trim()); } catch {}
          }
        }
      }
    };
    for (const sheet of document.styleSheets) {
      try { if (sheet.cssRules) visitRules(sheet.cssRules); } catch {}
    }
  }

  // 5. boxedGroups & filledCardWall (signals)
  const isBoxed = (el) => {
    if (!shown(el) || opacity(el) <= 0.05) return false;
    if (el.matches("button,a,input,select,textarea,table,tr,td,th,nav,header,footer")) return false;
    const r = el.getBoundingClientRect();
    if (r.width < 110 || r.height < 48 || r.width > window.innerWidth * 0.96) return false;
    const s = css(el);
    const bw = ["borderTopWidth", "borderRightWidth", "borderBottomWidth", "borderLeftWidth"]
      .filter((k) => parseFloat(s[k]) >= 0.5).length;
    const hasShadow = s.boxShadow && s.boxShadow !== "none";
    const bg = parseRgba(s.backgroundColor);
    const pbg = el.parentElement ? effectiveBg(el.parentElement) : { r: 255, g: 255, b: 255, a: 1 };
    const bgDiff = bg.a >= 0.25 && (Math.abs(bg.r - pbg.r) + Math.abs(bg.g - pbg.g) + Math.abs(bg.b - pbg.b)) >= 14;
    return bw >= 3 || hasShadow || bgDiff;
  };
  const boxed = all.filter(isBoxed);
  const boxedSet = new Set(boxed);
  const nestedCount = new Map();
  for (const el of boxed) {
    for (let p = el.parentElement; p; p = p.parentElement) {
      if (boxedSet.has(p)) { nestedCount.set(p, (nestedCount.get(p) || 0) + 1); break; }
    }
  }
  for (const [card, n] of nestedCount) {
    if (n >= 1) push(signals, "boxedGroups", card, "框内嵌套 " + n + " 个加框子块");
  }
  const firstScreenFilled = boxed.filter((el) => {
    const r = el.getBoundingClientRect();
    const bg = parseRgba(css(el).backgroundColor);
    return r.top < window.innerHeight && r.bottom > 0 && bg.a >= 0.5 && !nestedCount.has(el) && !el.closest("tr,thead");
  });
  if (firstScreenFilled.length >= 4) {
    push(signals, "filledCardWall", firstScreenFilled[0], "首屏 " + firstScreenFilled.length + " 张独立填充卡片");
  }

  // 6. aiStatusSlop (signals)
  const statusPills = [];
  const rowDup = new Set();
  for (const el of texts) {
    const txt = (el.innerText || "").trim().replace(/^[•●·◦]\\s*/, "");
    if (txt.length < 2 || txt.length > 14 || /^\\d/.test(txt)) continue;
    if (el.closest("button,a,input,select,th,h1,h2,h3,nav,[onclick],[role='button']")) continue;
    const s = css(el);
    const bg = parseRgba(s.backgroundColor);
    const br = parseFloat(s.borderTopLeftRadius) || 0;
    const hsl = rgbToHsl(bg);
    const isColorPill = bg.a >= 0.12 && (br >= 4 || s.borderTopLeftRadius.includes("%")) && hsl.s >= 0.18 && hsl.l > 0.08 && hsl.l < 0.96;
    if (isColorPill) {
      statusPills.push({ el, txt });
      const row = el.closest("tr,li,[role='row'],[class*='row'],[class*='item']");
      if (row && !rowDup.has(row)) {
        const other = [...row.querySelectorAll("*")].find((n) => n !== el && !n.contains(el) && !el.contains(n) && shown(n) && ownText(n).includes(txt));
        if (other) { rowDup.add(row); push(signals, "aiStatusSlop", el, "同行重复状态词「" + txt + "」"); }
      }
    }
  }
  if (statusPills.length >= 3) {
    push(signals, "aiStatusSlop", statusPills[0].el, "同页彩色状态胶囊 " + statusPills.length + " 处");
  }

  // 7. decoIconCircles (signals)
  const deco = [];
  for (const el of all) {
    if (!shown(el) || opacity(el) <= 0.05) continue;
    if (el.matches("button,a,[role='button'],[class*='avatar'],.logo,[class*='brand']")) continue;
    if (el.closest("button,a,nav,header .logo") || el.querySelector("img")) continue;
    const r = el.getBoundingClientRect();
    if (r.width < 20 || r.width > 56 || r.height < 20 || r.height > 56) continue;
    if (Math.max(r.width, r.height) / Math.min(r.width, r.height) > 1.35) continue;
    const s = css(el);
    const br = parseFloat(s.borderTopLeftRadius) || 0;
    const bg = parseRgba(s.backgroundColor);
    const hsl = rgbToHsl(bg);
    if ((br >= 8 || s.borderTopLeftRadius.includes("%")) && bg.a >= 0.1 && hsl.s >= 0.18 && hsl.l > 0.05 && hsl.l < 0.97) {
      if ((el.innerText || "").trim().length === 0 && el.querySelector("svg,i")) deco.push(el);
    }
  }
  if (deco.length >= 3) push(signals, "decoIconCircles", deco[0], "同页 " + deco.length + " 处彩底装饰图标壳");

  // 8. heavyWeightOveruse & tabularNums (signals)
  let totalChars = 0, heavyChars = 0, medChars = 0;
  let firstHeavy = null, firstMed = null;
  for (const el of texts) {
    if (el.closest("h1,h2,h3,h4,h5,h6,th,dt,button,a,[role='button'],nav,header .logo")) continue;
    const txt = ownText(el);
    const w = parseInt(css(el).fontWeight, 10) || 400;
    totalChars += txt.length;
    if (w >= 600) { heavyChars += txt.length; firstHeavy ||= el; }
    if (w >= 500) { medChars += txt.length; firstMed ||= el; }
  }
  if (totalChars >= 40) {
    if (heavyChars / totalChars >= 0.35) push(signals, "heavyWeightOveruse", firstHeavy, Math.round((heavyChars / totalChars) * 100) + "% 非标题字重 >=600");
    else if (medChars / totalChars >= 0.75) push(signals, "heavyWeightOveruse", firstMed, Math.round((medChars / totalChars) * 100) + "% 非标题字重 >=500");
  }
  const numRe = /^[+\\-−$¥￥€]?\\s*\\d[\\d,.:\\s]*[%％万亿元]?$/;
  const numericEls = new Set();
  for (const table of document.querySelectorAll("table")) {
    const cols = new Map();
    for (const row of table.rows) for (const cell of row.cells) {
      if (cell.tagName !== "TD" || !shown(cell) || !numRe.test((cell.innerText || "").trim())) continue;
      if (!cols.has(cell.cellIndex)) cols.set(cell.cellIndex, []);
      cols.get(cell.cellIndex).push(cell);
    }
    for (const cells of cols.values()) if (cells.length >= 2) cells.forEach((c) => numericEls.add(c));
  }
  for (const el of document.querySelectorAll(".metric,.stat,.kpi,[data-metric],.amount,.price")) {
    if (shown(el) && numRe.test((el.innerText || "").trim())) numericEls.add(el);
  }
  let missingTnum = 0, firstNoTnum = null;
  for (const el of numericEls) {
    const s = css(el);
    if (!s.fontVariantNumeric.includes("tabular-nums") && !/mono|menlo|consolas|courier/i.test(s.fontFamily)) {
      missingTnum++; firstNoTnum ||= el;
    }
  }
  if (missingTnum > 0) push(signals, "tabularNums", firstNoTnum, missingTnum + " 处并列/表格数字缺 tabular-nums");

  // 9. bilingualLeakage (signals)
  const lang = (document.documentElement.getAttribute("lang") || "").toLowerCase();
  const bodyTxt = document.body.innerText || "";
  const zhCount = (bodyTxt.match(/[\\u4e00-\\u9fff]/g) || []).length;
  const enWords = (bodyTxt.match(/[A-Za-z]+/g) || []).length;
  if ((lang.startsWith("zh") || zhCount > enWords) && zhCount >= 10 && zhCount / (zhCount + enWords) > 0.3) {
    const enSeq = /\\b[A-Za-z]+(?:['’-][A-Za-z]+)?(?:\\s+[A-Za-z]+(?:['’-][A-Za-z]+)?){3,}\\b/;
    const fnWord = /^(?:the|and|of|to|for|with|is|are|your|in|a|an|our|from|that|this|all|can|will)$/i;
    for (const el of document.querySelectorAll("p,blockquote,figcaption,span,div")) {
      if (!shown(el) || el.closest("code,pre,script,style,svg,nav,h1,h2,h3,h4,h5,h6")) continue;
      const t = ownText(el);
      const m = t.match(enSeq);
      if (!m) continue;
      const words = m[0].split(/\\s+/);
      if (words.filter((w) => fnWord.test(w)).length >= 2) {
        push(signals, "bilingualLeakage", el, m[0].slice(0, 36));
      }
    }
  }

  return {
    lang: document.documentElement.getAttribute("lang") || "",
    title: document.title || "",
    viewport: { width: window.innerWidth, height: window.innerHeight, scrollWidth: document.documentElement.scrollWidth },
    skippedBgImageText,
    errors,
    signals,
  };
})()`;

async function main() {
  const opts = parseArgs(process.argv.slice(2));
  if (opts.help) {
    process.stdout.write(USAGE);
    process.exit(0);
  }
  const env = checkEnvironment();
  if (opts.selfCheck) {
    console.log(JSON.stringify(env, null, 2));
    process.exit(0);
  }
  if (!opts.target) {
    process.stderr.write(USAGE);
    process.exit(2);
  }
  if (env.status !== "ok") {
    console.log(JSON.stringify(env, null, 2));
    process.exit(0);
  }

  let server = null;
  let url = opts.target;
  if (!/^https?:\/\//i.test(url)) {
    if (!fs.existsSync(url)) {
      console.error(JSON.stringify({ status: "error", reason: `Target not found: ${url}` }));
      process.exit(1);
    }
    const srv = await startStaticServer(url);
    server = srv.server;
    url = srv.url;
  }

  if (opts.out) fs.mkdirSync(opts.out, { recursive: true });
  let chrome = null;
  let cdp = null;
  try {
    chrome = await launchChrome(env.browser);
    cdp = await CDPClient.connect(chrome.wsUrl);
    const { targetId } = await cdp.send("Target.createTarget", { url: "about:blank" });
    const { sessionId } = await cdp.send("Target.attachToTarget", { targetId, flatten: true });
    await cdp.send("Page.enable", {}, sessionId);
    await cdp.send("Runtime.enable", {}, sessionId);
    await cdp.send("Log.enable", {}, sessionId);

    const results = [];
    for (const sz of opts.sizes) {
      const [w, h] = sz.split("x").map(Number);
      if (!Number.isFinite(w) || !Number.isFinite(h) || w < 100 || h < 100) {
        throw new Error(`Invalid viewport size: ${sz}`);
      }
      const consoleErrors = [];
      const off = cdp.onEvent((msg) => {
        if (msg.sessionId !== sessionId) return;
        if (msg.method === "Runtime.exceptionThrown") {
          consoleErrors.push(msg.params.exceptionDetails?.text || "Runtime exception");
        } else if (msg.method === "Runtime.consoleAPICalled" && msg.params.type === "error") {
          consoleErrors.push((msg.params.args || []).map((a) => a.value || a.description || "").join(" "));
        }
      });

      await cdp.send("Emulation.setDeviceMetricsOverride", {
        width: w, height: h, deviceScaleFactor: 2, mobile: w <= 480,
      }, sessionId);
      const loadWait = new Promise((resolve) => {
        const un = cdp.onEvent((m) => {
          if (m.sessionId === sessionId && m.method === "Page.loadEventFired") { un(); resolve(); }
        });
        setTimeout(() => { un(); resolve(); }, 8000);
      });
      await cdp.send("Page.navigate", { url }, sessionId);
      await loadWait;
      await new Promise((r) => setTimeout(r, 350));

      const evalRes = await cdp.send("Runtime.evaluate", {
        expression: AUDIT_SCRIPT.replace("__EXPECTED_W__", String(w)),
        returnByValue: true,
      }, sessionId);
      const audit = evalRes.result?.value || { skippedBgImageText: 0, errors: [], signals: [] };
      for (const ce of consoleErrors) {
        if (!/favicon\.ico/i.test(ce)) audit.errors.unshift({ rule: "consoleError", target: "window", detail: ce.slice(0, 120) });
      }
      off();

      let screenshot = null;
      if (opts.out) {
        const { data } = await cdp.send("Page.captureScreenshot", { format: "png", captureBeyondViewport: false }, sessionId);
        const fileName = `shot-${w}x${h}.png`;
        fs.writeFileSync(path.join(opts.out, fileName), Buffer.from(data, "base64"));
        screenshot = fileName;
      }
      results.push({ size: sz, screenshot, ...audit });

      if (opts.click && w >= 1000) {
        const clicked = await cdp.send("Runtime.evaluate", {
          expression: `(() => { const el = document.querySelector(${JSON.stringify(opts.click)}); if (!el) return false; el.click(); return true; })()`,
          returnByValue: true,
        }, sessionId);
        if (clicked.result?.value) {
          await new Promise((r) => setTimeout(r, 300));
          const afterRes = await cdp.send("Runtime.evaluate", {
            expression: AUDIT_SCRIPT.replace("__EXPECTED_W__", String(w)),
            returnByValue: true,
          }, sessionId);
          let afterShot = null;
          if (opts.out) {
            const { data } = await cdp.send("Page.captureScreenshot", { format: "png", captureBeyondViewport: false }, sessionId);
            afterShot = `shot-${w}x${h}-after.png`;
            fs.writeFileSync(path.join(opts.out, afterShot), Buffer.from(data, "base64"));
          }
          results.push({ size: `${sz}-after`, screenshot: afterShot, ...(afterRes.result?.value || { skippedBgImageText: 0, errors: [], signals: [] }) });
        }
      }
    }

    const summary = {
      status: "ok",
      target: opts.target,
      totalErrors: results.reduce((n, r) => n + (r.errors?.length || 0), 0),
      totalSignals: results.reduce((n, r) => n + (r.signals?.length || 0), 0),
      viewports: results,
    };
    if (opts.out) fs.writeFileSync(path.join(opts.out, "report.json"), JSON.stringify(summary, null, 2) + "\n");
    console.log(JSON.stringify(summary, null, 2));
  } finally {
    cdp?.close();
    if (chrome) {
      try { chrome.proc.kill("SIGKILL"); } catch {}
      try { fs.rmSync(chrome.userDataDir, { recursive: true, force: true }); } catch {}
    }
    server?.close();
  }
}

main().catch((err) => {
  console.error(JSON.stringify({ status: "error", reason: err.message }));
  process.exit(1);
});
