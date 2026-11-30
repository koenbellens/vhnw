"use strict";
/* VHNW Mining-OS bureaublad. Geen externe bronnen; alle tekst van buiten (netwerknamen, schijfmodellen)
   wordt met textContent getoond, nooit als HTML. Met ?mock=1 draait de pagina met voorbeeldgegevens (voor ontwerpen). */
(function () {
  const $ = (id) => document.getElementById(id);
  const MOCK = new URLSearchParams(location.search).has("mock");
  const MOCK_LOWRAM = new URLSearchParams(location.search).has("lowram");
  const MOCK_DESKTOP = new URLSearchParams(location.search).get("edition") === "desktop";

  /* ---------- hulpjes ---------- */
  function el(tag, props, ...kids) {
    const e = document.createElement(tag);
    for (const [k, v] of Object.entries(props || {})) {
      if (k === "class") e.className = v;
      else if (k === "text") e.textContent = v;
      else if (k.startsWith("on")) e.addEventListener(k.slice(2), v);
      else if (v === true) e.setAttribute(k, "");
      else if (v !== false && v != null) e.setAttribute(k, v);
    }
    for (const kid of kids.flat()) if (kid != null) e.append(kid);
    return e;
  }
  function svg(path, cls) {
    const w = document.createElement("span");
    w.innerHTML = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" ${cls ? `class="${cls}"` : ""}>${path}</svg>`;
    return w.firstChild;
  }
  const ICON = {
    mining: '<path d="M4 20h16M6 20V9l6-5 6 5v11M10 20v-6h4v6"/>',
    settings: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.9l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.9-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.9.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.9 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.9l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.9.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.9-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.9V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>',
    wifi: '<path d="M5 12.5a10 10 0 0 1 14 0M8.5 16a5 5 0 0 1 7 0M12 20h.01M2 9a15 15 0 0 1 20 0"/>',
    disk: '<rect x="3" y="14" width="18" height="6" rx="2"/><path d="M5 14l2-9h10l2 9M7 17h.01"/>',
    info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/>',
    battery: '<rect x="2" y="8" width="17" height="9" rx="2"/><path d="M21 11v3M5 11v3"/>',
    sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>',
    screens: '<rect x="2" y="4" width="13" height="9" rx="1"/><rect x="9" y="10" width="13" height="9" rx="1"/>',
    power: '<path d="M12 3v9M6.4 6.6a8 8 0 1 0 11.2 0"/>',
    restart: '<path d="M3 12a9 9 0 1 0 3-6.7L3 8M3 3v5h5"/>',
    lock: '<rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>',
    folder: '<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>',
    download: '<path d="M12 4v10M8 10l4 4 4-4M5 20h14"/>',
    doc: '<path d="M6 3h8l4 4v14H6z"/><path d="M14 3v4h4M9 12h6M9 16h6"/>',
    sheet: '<rect x="4" y="4" width="16" height="16" rx="2"/><path d="M4 10h16M4 15h16M10 4v16"/>',
    ethernet: '<rect x="4" y="5" width="16" height="9" rx="2"/><path d="M8 14v5M12 14v5M16 14v5M8 9h.01M12 9h.01M16 9h.01"/>',
    handel: '<path d="M3 3v18h18"/><path d="M7 15l4-5 3 3 5-7"/>',
    forum: '<path d="M21 12a8 8 0 0 1-11.5 7.2L4 20l1.1-4.3A8 8 0 1 1 21 12z"/>',
    globe: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/>',
    compass: '<circle cx="12" cy="12" r="9"/><path d="M15.5 8.5l-2 5-5 2 2-5z"/>',
    nonet: '<path d="M2 9a15 15 0 0 1 8-3.7M5 12.5a10 10 0 0 1 3.5-2M8.5 16a5 5 0 0 1 3.5-1.4M12 20h.01M3 3l18 18"/>',
    vol: '<path d="M11 5L6 9H3v6h3l5 4z"/><path d="M15.5 8.5a5 5 0 0 1 0 7M18.5 5.5a9 9 0 0 1 0 13"/>',
    mute: '<path d="M11 5L6 9H3v6h3l5 4z"/><path d="M22 9l-6 6M16 9l6 6"/>',
  };
  const fmtHr = (v) => (!v || v <= 0 ? { n: "0", u: "H/s" } : v >= 1000 ? { n: (v / 1000).toFixed(2), u: "kH/s" } : { n: v.toFixed(1), u: "H/s" });
  const fmtUptime = (s) => { const d = Math.floor(s / 86400), h = Math.floor((s % 86400) / 3600), m = Math.floor((s % 3600) / 60); return d > 0 ? `${d}d ${h}u` : h > 0 ? `${h}u ${m}m` : `${m}m`; };

  /* ---------- API (met voorbeeldgegevens bij ?mock=1) ---------- */
  const mockState = { desired: true, settings: { pool: "hash.vbnw.nl:3333", tls: false, wallet: "431o1Hr1AKCGBafx3AL4xwGeuB5XntzQE2DkPSYGTzaNb7pcvUSVUhtSSZ9vuNorPMSGWW4jSRUbqhr55iNfoqr26RJZtgv", worker: "vhnw-miner", threads: 0, auto_start: true, community_enabled: true, device_name: "vhnw-miner", owner: "Koen" } };
  async function mock(path, body) {
    await new Promise((r) => setTimeout(r, 150));
    if (path === "/api/status") return { miner: { state: mockState.desired ? "actief" : "gestopt", desired: mockState.desired, running_secs: 5400, restart_count: 0, paused_memory: new URLSearchParams(location.search).has("paused") }, system: { hostname: "vhnw-miner", temp_c: 46.5 }, summary: mockState.desired ? { hashrate_now: 1035.2, shares_good: 14, pool: "hash.vbnw.nl:3333", version: "6.26.0" } : null };
    if (path === "/api/cellular") {
      const c = mockState.cell || (mockState.cell = { available: true, state: "registered", operator: "Odido", tech: "lte", signal: 62, locked: false, no_sim: false, connected: false, ip: "", apn: "internet" });
      if (body && body.enable !== undefined) { c.connected = !!body.enable; c.ip = c.connected ? "10.110.163.42" : ""; }
      if (body && body.apn) c.apn = body.apn;
      if (body && body.user !== undefined) c.user = body.user;
      if (body && body.password) c.has_pass = true;
      if (!new URLSearchParams(location.search).has("cell")) return { available: false, signal: 0, apn: "internet" };
      return c;
    }
    if (path === "/api/net") return { kind: "wifi", ssid: "Ziggo1996874", signal: 72, ip: "192.168.50.131", wifi_device: true, ethernet: false };
    if (path === "/api/updates") {
      const q = new URLSearchParams(location.search), st = mockState.upd || (mockState.upd = { mode: q.get("edition") === "desktop" ? "melden" : "auto", state: "rustig", live: q.has("live"), last_check: q.has("updates") ? new Date(Date.now() - 3 * 3600e3).toISOString() : "", total: q.has("updates") ? 6 : 0, security: q.has("updates") ? 3 : 0, removals: 0, reboot_needed: q.has("reboot"), error: "", lines: [],
        packages: q.has("updates") ? [{ name: "chromium", new: "156.0.8078.130", security: true }, { name: "chromium-l10n", new: "156.0.8078.130", security: true }, { name: "libc6", new: "2.36-9+deb12u15", security: true }, { name: "linux-image-amd64", new: "6.12.99", security: false }, { name: "tzdata", new: "2025c", security: false }, { name: "fonts-liberation2", new: "2.1.5", security: false }] : [] });
      if (body && body.mode) st.mode = body.mode;
      if (body && body.action === "check") { st.last_check = new Date().toISOString(); st.lines = ["Controleren op updates ...", "Klaar."]; }
      if (body && body.action === "install") { st.total = 0; st.security = 0; st.packages = []; st.lines = ["Updates geïnstalleerd."]; st.reboot_needed = true; }
      return st;
    }
    if (path === "/api/battery" || path === "/api/brightness") {
      const q = new URLSearchParams(location.search);
      if (body && body.percent != null) mockState.light = body.percent;
      return { present: q.has("bat"), percent: 78, status: "discharging", ac: false, minutes: 245, has_light: q.has("bat"), light: mockState.light == null ? 60 : mockState.light };
    }
    if (path === "/api/screens") {
      const q = new URLSearchParams(location.search);
      const st = mockState.scr || (mockState.scr = { position: "left", mode: "1440x900" });
      if (body && body.position) st.position = body.position;
      if (body && body.mode) st.mode = body.mode;
      const outs = [{ name: "eDP-1", connected: true, primary: true, active: true, internal: true, modes: ["1366x768"], current: "1366x768", preferred: "1366x768" }];
      if (q.has("ext")) outs.push({ name: "DP-1-1", connected: true, active: true, internal: false, modes: ["1680x1050", "1440x900", "1280x1024", "1024x768"], current: st.mode, preferred: "1680x1050" });
      return { available: true, position: st.position, outputs: outs, saved_modes: {} };
    }
    if (path === "/api/audio") { if (body) { if (body.volume != null) mockState.vol = body.volume; if (body.mute != null) mockState.muted = body.mute; } if (body && body.sink != null) mockState.sink = body.sink; const sk = mockState.sink == null ? 1 : mockState.sink; return { available: true, volume: mockState.vol == null ? 60 : mockState.vol, muted: !!mockState.muted, sinks: new URLSearchParams(location.search).has("ext") ? [{ id: 1, name: "Ingebouwde speakers", default: sk === 1 }, { id: 2, name: "USB-adapter (LQ-AUDIO)", default: sk === 2 }, { id: 3, name: "Koptelefoonaansluiting", default: sk === 3 }] : [] }; }
    if (path === "/api/system") return { hostname: "vhnw-miner", os: "Debian GNU/Linux 12 (bookworm)", kernel: "6.12.95+deb12-amd64", live: true, cpus: 4, mem_mb: MOCK_LOWRAM ? 3596 : 15800, edition: MOCK_DESKTOP ? "desktop" : "miner", edition_label: MOCK_DESKTOP ? "VBNW Desktop" : "VHNW Mining-OS", can_lock: new URLSearchParams(location.search).has("canlock") };
    if (path === "/api/apps/open") { mockState.apps = (mockState.apps || []).concat([{ id: "0x" + (100 + (mockState.apps || []).length), title: ({ handel: "Handelen · VBNW", forum: "Forum · VBNW", vbnw: "VBNW", hub: "Mining-hub", internet: "DuckDuckGo", bestanden: "vhnw", tekst: "Naamloos 1 - LibreOffice Writer", rekenblad: "Naamloos 1 - LibreOffice Calc" })[body.app] || body.app, kind: body.app === "bestanden" ? "files" : "", active: true }]); return { status: "gestart" }; }
    if (path === "/api/windows") return { windows: mockState.apps || [], available: true };
    if (path === "/api/windows/action") { if (body.id === "all") { mockState.apps = (mockState.apps || []).map((w) => ({ ...w, active: false })); return { status: "ok" }; } if (body.action === "close") mockState.apps = (mockState.apps || []).filter((w) => w.id !== body.id); return { status: "ok" }; }
    if (path === "/api/settings") return body ? { status: "opgeslagen", agent_restart: false } : mockState.settings;
    if (path === "/api/wifi/scan") return { networks: [{ ssid: "Ziggo1996874", signal: 72, security: "WPA2", in_use: true }, { ssid: "Buren-5G", signal: 55, security: "WPA2" }, { ssid: "CafeGast", signal: 38, security: "" }, { ssid: "<b>x</b>", signal: 20, security: "WPA3" }] };
    if (path === "/api/wifi/connect") return { status: "verbonden" };
    if (path === "/api/install/disks") return { live: true, disks: [{ path: "/dev/mmcblk0", size: "58.2G", model: "" }, { path: "/dev/sda", size: "238.5G", model: "KINGSTON SA400" }] };
    if (path === "/api/install/status") return { state: "bezig", lines: ["Partitioneren /dev/mmcblk0 ...", "Formatteren ...", "Systeem kopieren (rsync) ..."] };
    if (path === "/api/start") { mockState.desired = true; return { status: "gestart" }; }
    if (path === "/api/stop") { mockState.desired = false; return { status: "gestopt" }; }
    return { status: "ok" };
  }
  async function api(path, body) {
    if (MOCK) return mock(path, body);
    const opt = body === undefined ? { cache: "no-store" } : { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) };
    const r = await fetch(path, opt);
    let j = {};
    try { j = await r.json(); } catch (e) { /* geen JSON */ }
    if (!r.ok) throw new Error(j.error || `fout ${r.status}`);
    return j;
  }

  /* ---------- dashboard ---------- */
  let miningWanted = true, polls = 0, lastNet = null, sysInfo = { live: false };
  function renderStatus(s) {
    const m = s.miner || {}, sum = s.summary, sys = s.system || {};
    miningWanted = !!m.desired;
    let cls = "dot";
    if (m.state === "actief") cls = "dot run"; else if (m.state === "fout") cls = "dot err"; else if (m.state === "herstarten" || m.state === "bezig met starten") cls = "dot wait";
    $("dot").className = cls; $("state").textContent = m.state || "onbekend";
    const paused = !!m.paused_memory;   // geheugenwacht heeft het mijnen gepauzeerd
    $("tray-dot").className = paused ? "dot wait" : cls;
    const hr = fmtHr(sum ? sum.hashrate_now : 0);
    $("hr").textContent = hr.n; $("hrunit").textContent = hr.u;
    $("tray-hr").textContent = paused ? "Gepauzeerd: weinig geheugen" : `${hr.n} ${hr.u}`;
    $("tray-miner").title = paused ? "Mijnen is gepauzeerd omdat er te weinig werkgeheugen over was. Het gaat vanzelf verder als er weer ruimte is." : "Mijnen";
    $("shares").textContent = sum ? sum.shares_good : 0;
    $("restarts").textContent = m.restart_count || 0;
    $("uptime").textContent = m.running_secs ? fmtUptime(m.running_secs) : "—";
    $("host").textContent = sys.hostname || "—";
    $("pool").textContent = sum && sum.pool ? sum.pool : "—";
    $("ver").textContent = sum && sum.version ? sum.version : "—";
    const t = sys.temp_c, tEl = $("temp");
    if (t) { tEl.textContent = t.toFixed(1) + "°"; tEl.className = "v" + (t >= 85 ? " hot" : t >= 75 ? " warm" : ""); } else { tEl.textContent = "—"; tEl.className = "v"; }
    const tg = document.querySelector(".sm-toggle"); if (tg) tg.classList.toggle("on", miningWanted);
  }
  async function pollStatus() {
    try { renderStatus(await api("/api/status")); } catch (e) { $("state").textContent = "geen verbinding"; $("dot").className = "dot err"; }
  }

  /* ---------- netwerk ---------- */
  function bars(sig) { const n = sig >= 75 ? 4 : sig >= 50 ? 3 : sig >= 25 ? 2 : sig > 0 ? 1 : 0; return el("span", { class: "bars" }, [1, 2, 3, 4].map((i) => el("i", { class: i <= n ? "on" : "" }))); }
  async function pollNet() {
    try {
      const n = await api("/api/net"); lastNet = n; polls++;
      const b = $("tray-net"); b.textContent = "";
      b.append(svg(n.kind === "ethernet" ? ICON.ethernet : n.kind === "wifi" || n.kind === "cellular" ? ICON.wifi : ICON.nonet));
      b.title = n.kind === "cellular" ? `Mobiel internet (4G)${n.ip ? " · " + n.ip : ""}` : n.kind === "wifi" ? `WiFi: ${n.ssid} (${n.signal || "?"}%)${n.ip ? " · " + n.ip : ""}` : n.kind === "ethernet" ? `Netwerkkabel${n.ip ? " · " + n.ip : ""}` : "Geen netwerk";
      const bn = $("banner");
      if (n.kind === "none" && polls > 1) {
        $("banner-text").textContent = n.wifi_device ? "Geen netwerk: stel WiFi in om te kunnen mijnen." : "Geen netwerk: sluit een netwerkkabel aan.";
        const btn = $("banner-btn"); btn.textContent = n.wifi_device ? "WiFi instellen" : ""; btn.hidden = !n.wifi_device;
        bn.hidden = false;
      } else bn.hidden = true;
    } catch (e) { /* tijdelijk geen antwoord */ }
  }

  /* ---------- geluid ---------- */
  let audio = { available: false, volume: 0, muted: false };
  function paintVol() {
    const b = $("tray-vol");
    b.hidden = !audio.available;   // geen geluidskaart/PipeWire -> geen icoon
    if (!audio.available) return;
    b.textContent = ""; b.append(svg(audio.muted || audio.volume === 0 ? ICON.mute : ICON.vol));
    b.title = audio.muted ? "Geluid uit" : `Volume ${audio.volume}%`;
  }
  async function pollAudio() { try { audio = await api("/api/audio"); } catch (e) { audio = { available: false, volume: 0, muted: false }; } paintVol(); }
  function buildAudio(body) {
    const msg = el("div"), val = el("b", { text: "" });
    const slider = el("input", { type: "range", min: "0", max: "100", step: "1", "aria-label": "Volume", class: "vol-slider" });
    const mute = el("button", { class: "btn", type: "button" });
    const paint = () => { slider.value = audio.volume; val.textContent = audio.muted ? "uit" : audio.volume + "%"; mute.textContent = audio.muted ? "Geluid aanzetten" : "Dempen"; };
    let t = null;
    slider.addEventListener("input", () => { val.textContent = slider.value + "%"; clearTimeout(t); t = setTimeout(async () => { try { audio = await api("/api/audio", { volume: Number(slider.value), mute: false }); paintVol(); paint(); } catch (e) { setMsg(msg, "err", e.message); } }, 120); });
    mute.addEventListener("click", async () => { try { audio = await api("/api/audio", { mute: !audio.muted }); paintVol(); paint(); setMsg(msg, "", ""); } catch (e) { setMsg(msg, "err", e.message); } });
    // Uitvoerapparaat kiezen (alleen als er meer dan een is, bijv. de ingebouwde speakers en een USB-adapter of koptelefoon).
    const outRow = el("div", { class: "field" });
    const paintSinks = () => {
      const sinks = audio.sinks || [];
      outRow.hidden = sinks.length < 2;
      outRow.textContent = "";
      if (sinks.length < 2) return;
      const sel = el("select", { class: "input", "aria-label": "Geluid afspelen via" });
      for (const k of sinks) sel.append(el("option", { value: String(k.id), text: k.name, selected: k.default ? "selected" : null }));
      sel.addEventListener("change", async () => { try { audio = await api("/api/audio", { sink: Number(sel.value) }); paintVol(); paint(); paintSinks(); setMsg(msg, "ok", "Geluid speelt nu via dit apparaat. Deze keuze blijft bewaard."); } catch (e) { setMsg(msg, "err", e.message); } });
      outRow.append(el("label", { text: "Geluid afspelen via" }), sel);
    };
    body.append(el("div", { class: "vol-row" }, svg(ICON.vol), slider, val), el("div", { class: "row" }, mute), outRow, msg);
    pollAudio().then(() => { paint(); paintSinks(); });
  }

  /* ---------- batterij en helderheid ---------- */
  let bat = { present: false, has_light: false };
  const STATUS_NL = { charging: "Aan het laden", discharging: "Op de accu", full: "Vol", unknown: "" };
  const minText = (m) => (m > 0 ? `${Math.floor(m / 60)} u ${String(m % 60).padStart(2, "0")} min` : "");
  function paintBat() {
    const b = $("tray-bat");
    b.hidden = !bat.present;   // geen accu (desktop-pc) -> geen icoon
    if (!bat.present) return;
    b.textContent = "";
    b.append(svg(ICON.battery), el("span", { text: bat.percent + "%" }));
    const t = minText(bat.minutes);
    b.title = `Batterij ${bat.percent}%` + (STATUS_NL[bat.status] ? " · " + STATUS_NL[bat.status] : "") + (t ? " · nog " + t : "");
    b.classList.toggle("low", bat.status === "discharging" && bat.percent <= 15);
  }
  async function pollBat() { try { bat = await api("/api/battery"); } catch (e) { bat = { present: false, has_light: false }; } paintBat(); }
  function buildEnergy(body) {
    const msg = el("div"), info = el("p", { class: "hint" }), val = el("b", { text: "" });
    const slider = el("input", { type: "range", min: "5", max: "100", step: "1", "aria-label": "Helderheid van het scherm", class: "vol-slider" });
    const lightRow = el("div", { class: "vol-row" }, svg(ICON.sun), slider, val);
    const paint = () => {
      lightRow.hidden = !bat.has_light;
      const t = minText(bat.minutes);
      info.textContent = bat.present ? `Batterij ${bat.percent}%` + (bat.ac ? " · netstroom aangesloten" : "") + (STATUS_NL[bat.status] ? " · " + STATUS_NL[bat.status] : "") + (t ? ` · ${bat.status === "charging" ? "vol over" : "nog"} ${t}` : "") : "Geen batterij gevonden.";
      slider.value = bat.light; val.textContent = bat.light + "%";
    };
    let t = null;
    slider.addEventListener("input", () => { val.textContent = slider.value + "%"; clearTimeout(t); t = setTimeout(async () => { try { bat = await api("/api/brightness", { percent: Number(slider.value) }); paintBat(); paint(); } catch (e) { setMsg(msg, "err", e.message); } }, 120); });
    body.append(info, lightRow, msg);
    pollBat().then(paint);
  }

  /* ---------- schermen ---------- */
  // Het bureaublad met de taakbalk staat op het hoofdscherm (het ingebouwde scherm). Extra schermen gaan vanzelf aan; hier kies je de plaats en de stand.
  let screens = { available: false, outputs: [] };
  const extScreens = () => (screens.outputs || []).filter((o) => !o.internal);
  async function pollScreens() { try { screens = await api("/api/screens"); } catch (e) { screens = { available: false, outputs: [] }; } }
  function buildScreens(body) {
    const msg = el("div"), box = el("div");
    const POS = [["left", "Links van de laptop"], ["right", "Rechts van de laptop"], ["mirror", "Spiegelen (zelfde beeld)"], ["off", "Extra scherm uit"]];
    let revert = null;
    const apply = async (payload, keepMsg) => {
      try { screens = await api("/api/screens", payload); if (!keepMsg) setMsg(msg, "", ""); paint(); } catch (e) { setMsg(msg, "err", e.message); }
    };
    const paint = () => {
      box.textContent = "";
      const ext = extScreens();
      if (!screens.available) { box.append(el("p", { class: "hint", text: "Schermen zijn op dit apparaat niet beschikbaar." })); return; }
      if (!ext.length) { box.append(el("p", { class: "hint", text: "Er is geen extra scherm aangesloten. Sluit er een aan; hij gaat vanzelf aan." })); return; }
      const pos = el("div", { class: "upd-modes", role: "radiogroup", "aria-label": "Plaats van het extra scherm" });
      for (const [v, label] of POS) {
        const on = screens.position === v;
        pos.append(el("button", { class: "upd-mode" + (on ? " on" : ""), type: "button", role: "radio", "aria-checked": on ? "true" : "false", onclick: () => apply({ position: v }) }, el("b", { text: label })));
      }
      box.append(el("p", { text: "Het bureaublad met de taakbalk blijft op het scherm van de laptop. Op het extra scherm kun je vensters neerzetten." }), pos);
      for (const o of ext) {
        const sel = el("select", { class: "input", "aria-label": "Stand van " + o.name });
        for (const m of o.modes) sel.append(el("option", { value: m, text: m + (m === o.preferred ? " (aanbevolen)" : ""), selected: m === o.current ? "selected" : null }));
        sel.addEventListener("change", async () => {
          const prev = o.current;
          await apply({ output: o.name, mode: sel.value }, true);
          // Blijft het scherm zwart, dan is dit een stand die het niet aankan: na 10 seconden zetten we de vorige stand terug.
          let left = 10;
          const ask = el("div", { class: "msg" }, el("span", { text: "Zie je beeld op het extra scherm? " }), el("b", { class: "cnt", text: left + "" }),
            el("button", { class: "btn", type: "button", text: "Ja, behouden", onclick: () => { clearInterval(revert); setMsg(msg, "ok", "Stand bewaard."); } }));
          msg.textContent = ""; msg.append(ask);
          clearInterval(revert);
          revert = setInterval(async () => {
            left -= 1; ask.querySelector(".cnt").textContent = left + "";
            if (left <= 0) { clearInterval(revert); if (prev) await apply({ output: o.name, mode: prev }, true); setMsg(msg, "err", "Geen bevestiging: vorige stand teruggezet."); }
          }, 1000);
        });
        box.append(el("div", { class: "field" }, el("label", { text: "Stand van extra scherm (" + o.name + ")" }), sel));
      }
    };
    body.append(box, msg);
    pollScreens().then(paint);
  }

  /* ---------- updates (Debian) ---------- */
  // De agent draait als beheerder en haalt updates uitsluitend van Debian (apt controleert de handtekeningen).
  // Een controle stuurt geen apparaat-ID of andere gegevens mee. Stand "uit": er gaat niets over het netwerk.
  let upd = null;   // laatste status van /api/updates (null = niet beschikbaar op dit apparaat)
  function ago(iso) {
    if (!iso) return "nog nooit";
    const s = Math.max(0, (Date.now() - new Date(iso).getTime()) / 1000);
    return s < 90 ? "zojuist" : s < 5400 ? `${Math.round(s / 60)} minuten geleden` : s < 129600 ? `${Math.round(s / 3600)} uur geleden` : `${Math.round(s / 86400)} dagen geleden`;
  }
  function paintUpd() {
    const b = $("tray-upd");
    const need = upd && upd.mode !== "uit" && !upd.live && (upd.total > 0 || upd.reboot_needed);
    b.hidden = !need;
    if (!need) return;
    b.textContent = ""; b.append(svg(ICON.download), el("span", { class: "badge" }));
    b.title = upd.reboot_needed && !upd.total ? "Herstart nodig om een update af te maken" : `${upd.total} updates beschikbaar${upd.security ? `, waarvan ${upd.security} voor de beveiliging` : ""}`;
  }
  async function pollUpd() { try { upd = await api("/api/updates"); } catch (e) { upd = null; } paintUpd(); }
  function buildUpdates(body) {
    const stat = el("p", { class: "upd-stat" }), list = el("ul", { class: "upd-list" }), log = el("pre", { class: "log", hidden: true });
    const btnCheck = el("button", { class: "btn", type: "button", text: "Nu controleren" }), btnInst = el("button", { class: "btn primary", type: "button", text: "Installeren" });
    const btnBoot = el("button", { class: "btn", type: "button", text: "Nu herstarten", hidden: true, onclick: () => confirmModal("Opnieuw opstarten?", "Het apparaat start opnieuw op om de updates af te maken.", "Herstarten", () => power("reboot")) });
    const msg = el("div"), modes = el("div", { class: "upd-modes", role: "radiogroup", "aria-label": "Updates" });
    const MODES = [["auto", "Automatisch", "Beveiligingsupdates worden 's nachts vanzelf geïnstalleerd. Past bij een apparaat dat onbeheerd draait."],
      ["melden", "Melden", "Het apparaat controleert dagelijks en laat in de taakbalk zien dat er updates zijn. Jij kiest wanneer je ze installeert."],
      ["uit", "Uit, geen melding", "Er gaat niets over het netwerk. Alleen de knop “Nu controleren” doet iets."]];
    const radios = MODES.map(([val, label, desc]) => {
      const r = el("input", { type: "radio", name: "updmode", value: val });
      r.addEventListener("change", async () => { try { upd = await api("/api/updates", { mode: val }); paint(); paintUpd(); setMsg(msg, "ok", "Bewaard."); } catch (e) { setMsg(msg, "err", e.message); paint(); } });
      modes.append(el("label", { class: "upd-mode" }, r, el("span", {}, el("b", { text: label }), el("small", { text: desc }))));
      return r;
    });
    async function act(action) { try { await api("/api/updates", { action }); setMsg(msg, "", ""); } catch (e) { setMsg(msg, "err", e.message); } await refresh(); }
    btnCheck.addEventListener("click", () => act("check"));
    btnInst.addEventListener("click", () => act("install"));
    function paint() {
      if (!upd) { stat.textContent = "Updates zijn op dit apparaat niet beschikbaar."; return; }
      const busy = upd.state !== "rustig";
      radios.forEach((r) => { r.checked = r.value === upd.mode; r.disabled = busy; });
      let t;
      if (upd.live) t = "Dit systeem draait van de USB-stick. Updates werken pas nadat je het op de schijf hebt geïnstalleerd.";
      else if (upd.state === "controleren") t = "Bezig met controleren …";
      else if (upd.state === "installeren") t = "Bezig met installeren. Schakel het apparaat niet uit.";
      else t = `Laatste controle: ${ago(upd.last_check)}. ` + (!upd.last_check ? "Druk op “Nu controleren”." : upd.total ? `${upd.total} updates beschikbaar${upd.security ? `, waarvan ${upd.security} voor de beveiliging` : ""}.` : "Alles is bijgewerkt.");
      stat.textContent = t;
      btnCheck.disabled = busy || upd.live; btnInst.disabled = busy || upd.live || !upd.total || upd.removals > 0; btnBoot.hidden = !upd.reboot_needed;
      list.textContent = "";
      for (const p of (upd.packages || []).slice(0, 14)) list.append(el("li", {}, el("span", { text: p.name }), el("span", { class: p.security ? "sec" : "", text: p.security ? "beveiliging" : (p.new || "") })));
      if ((upd.packages || []).length > 14) list.append(el("li", {}, el("span", { text: `en nog ${upd.packages.length - 14} meer` })));
      list.hidden = !(upd.packages || []).length;
      if (upd.removals > 0) setMsg(msg, "info", "Deze updates zouden pakketten verwijderen. Dat doen we niet vanzelf.");
      if (upd.error) setMsg(msg, "err", upd.error);
      log.hidden = !(upd.lines || []).length || upd.state === "rustig" && !upd.error; log.textContent = (upd.lines || []).slice(-40).join("\n"); log.scrollTop = log.scrollHeight;
    }
    async function refresh() { await pollUpd(); paint(); }
    body.append(stat, el("div", { class: "row" }, btnCheck, btnInst, btnBoot), list, msg, log, el("h3", { text: "Wanneer controleren?" }), modes,
      el("p", { class: "upd-priv", text: "Een controle is een gewoon downloadverzoek aan de Debian-servers. Er wordt geen apparaat-ID, naam of mining-gegevens meegestuurd." }));
    refresh();
    const timer = setInterval(refresh, 2500);
    return () => clearInterval(timer);
  }

  /* ---------- klok ---------- */
  function tickClock() {
    const d = new Date();
    $("clock-time").textContent = d.toLocaleTimeString("nl-NL", { hour: "2-digit", minute: "2-digit" });
    $("clock-date").textContent = d.toLocaleDateString("nl-NL", { day: "numeric", month: "short" });
    $("clock").title = d.toLocaleDateString("nl-NL", { weekday: "long", day: "numeric", month: "long", year: "numeric" });
  }

  /* ---------- vensters ---------- */
  const wins = {}; let zTop = 10, cascade = 0;
  function focusWin(id) {
    for (const [k, w] of Object.entries(wins)) { w.el.classList.toggle("active", k === id); w.task.classList.toggle("active", k === id); }
    if (wins[id]) wins[id].el.style.zIndex = ++zTop;
  }
  function closeWin(id) {
    const w = wins[id]; if (!w) return;
    if (w.cleanup) w.cleanup();
    w.el.remove(); w.task.remove(); delete wins[id];
  }
  function openWin(id, title, build, width) {
    closeStart();
    hideApps();
    if (wins[id]) { focusWin(id); return wins[id]; }
    const body = el("div", { class: "win-body" });
    const closeBtn = el("button", { class: "win-close", type: "button", "aria-label": "Sluiten", text: "×", onclick: () => closeWin(id) });
    const bar = el("div", { class: "win-title" }, el("span", { text: title }), closeBtn);
    const win = el("div", { class: "win", role: "dialog", "aria-label": title, style: `width:${width || 460}px` }, bar, body);
    const desk = $("desk"), off = (cascade++ % 5) * 28;
    win.style.left = Math.max(10, (desk.clientWidth - (width || 460)) / 2 - 60 + off) + "px";
    win.style.top = Math.max(10, 60 + off) + "px";
    $("windows").append(win);
    const task = el("button", { class: "task", type: "button", text: title, onclick: () => focusWin(id) });
    $("tasks").append(task);
    const rec = { el: win, task, cleanup: null };
    wins[id] = rec;
    win.addEventListener("pointerdown", () => focusWin(id));
    // slepen aan de titelbalk
    bar.addEventListener("pointerdown", (ev) => {
      if (ev.target === closeBtn) return;
      const sx = ev.clientX, sy = ev.clientY, ox = win.offsetLeft, oy = win.offsetTop;
      bar.setPointerCapture(ev.pointerId);
      const move = (e) => {
        win.style.left = Math.min(Math.max(-win.offsetWidth + 80, ox + e.clientX - sx), desk.clientWidth - 80) + "px";
        win.style.top = Math.min(Math.max(0, oy + e.clientY - sy), desk.clientHeight - 40) + "px";
      };
      const up = () => { bar.removeEventListener("pointermove", move); bar.removeEventListener("pointerup", up); };
      bar.addEventListener("pointermove", move); bar.addEventListener("pointerup", up);
    });
    rec.cleanup = build(body, rec) || null;
    focusWin(id);
    return rec;
  }
  function msgBox(kind, text) { return el("p", { class: "msg " + kind, role: "status", text }); }
  function setMsg(holder, kind, text) { holder.textContent = ""; if (text) holder.append(msgBox(kind, text)); }
  function confirmModal(title, text, okLabel, onOk, danger) {
    const m = $("modal"); m.textContent = ""; m.hidden = false;
    const done = () => { m.hidden = true; m.textContent = ""; };
    m.append(el("div", { class: "box", role: "alertdialog", "aria-label": title }, el("h3", { text: title }), el("p", { text }),
      el("div", { class: "row" }, el("button", { class: "btn", type: "button", text: "Annuleren", onclick: done }),
        el("button", { class: "btn " + (danger ? "danger" : "primary"), type: "button", text: okLabel, onclick: () => { done(); onOk(); } }))));
  }

  function toast(text, kind) {
    const old = document.querySelector(".toast"); if (old) old.remove();
    const t = el("div", { class: "toast " + (kind || ""), role: "status", text }); document.body.append(t);
    setTimeout(() => t.remove(), 3200);
  }

  /* ---------- apps (losse browservensters) ---------- */
  const APPS = [["handel", "Handelen", "handel"], ["forum", "Forum", "forum"], ["vbnw", "VBNW", "globe"], ["hub", "Mining-hub", "mining"], ["internet", "Internet", "compass"]];
  async function openApp(key) {
    closeStart();
    // de bestandsbeheerder herkennen we aan zijn soort (zijn venstertitel is de mapnaam), de browser-apps aan hun titel
    // kantoor: elke keer een nieuw document (de knoppen in de taakbalk wisselen tussen open documenten)
    const m = APP_TITLE[key], have = (key === "tekst" || key === "rekenblad") ? null : key === "bestanden" ? extWins.find((w) => w.kind === "files") : (m && extWins.find((w) => m.test(w.title || "")));
    if (have) { try { await api("/api/windows/action", { id: have.id, action: "focus" }); } catch (e) { toast(e.message, "err"); } setTimeout(pollWindows, 300); return; }
    try { await api("/api/apps/open", { app: key }); toast("Openen…"); setTimeout(pollWindows, 1500); setTimeout(pollWindows, 4000); }
    catch (e) { toast(e.message, "err"); }
  }
  let extWins = [];
  // Het startmenu en de instellingenvensters horen bij het bureaublad, dat onder de app-vensters ligt.
  // Daarom gaan open apps naar de taakbalk zodra het bureaublad iets toont; een klik op hun knop haalt ze terug.
  async function hideApps() {
    if (!extWins.some((w) => w.active)) { /* niets zichtbaar om te verbergen */ }
    try { await api("/api/windows/action", { id: "all", action: "minimize" }); } catch (e) { /* geen apps */ }
    setTimeout(pollWindows, 300);
  }
  const APP_TITLE = { handel: /handelen/i, forum: /forum/i, hub: /mining|hash/i };
  async function pollWindows() {
    try {
      const r = await api("/api/windows"); extWins = r.windows || [];
      for (const b of document.querySelectorAll(".task.ext")) b.remove();
      for (const w of extWins) {
        const b = el("button", { class: "task ext" + (w.active ? " active" : ""), type: "button", title: w.title, onclick: async (ev) => {
          if (ev.target.classList.contains("task-x")) return;
          try { await api("/api/windows/action", { id: w.id, action: w.active ? "minimize" : "focus" }); } catch (e) { toast(e.message, "err"); }
          setTimeout(pollWindows, 300);
        } }, el("span", { class: "task-t", text: w.title || "Venster" }),
          el("span", { class: "task-x", role: "button", "aria-label": "Sluiten", text: "×", onclick: async () => { try { await api("/api/windows/action", { id: w.id, action: "close" }); } catch (e) { /* al weg */ } setTimeout(pollWindows, 400); } }));
        $("tasks").append(b);
      }
    } catch (e) { /* tijdelijk geen antwoord */ }
  }

  /* ---------- venster: instellingen ---------- */
  function buildSettings(body) {
    const holder = el("div"); body.append(holder);
    holder.append(el("p", { class: "msg info", text: "Instellingen laden…" }));
    let tab = "mijnen"; let data = null;
    const msg = el("div");
    function render() {
      holder.textContent = "";
      const tabs = el("div", { class: "tabs", role: "tablist" },
        el("button", { class: "tab", type: "button", role: "tab", "aria-selected": String(tab === "mijnen"), text: "Mijnen", onclick: () => { grab(); tab = "mijnen"; render(); } }),
        el("button", { class: "tab", type: "button", role: "tab", "aria-selected": String(tab === "apparaat"), text: "Apparaat", onclick: () => { grab(); tab = "apparaat"; render(); } }));
      holder.append(tabs);
      if (tab === "mijnen") {
        holder.append(
          el("label", { class: "field" }, el("span", { text: "Pool (adres:poort)" }), el("input", { type: "text", id: "s-pool", value: data.pool, spellcheck: "false", autocomplete: "off" }),
            el("small", { text: "Standaard de VBNW P2Pool: hash.vbnw.nl:3333" })),
          el("label", { class: "field" }, el("span", { text: "Wallet-adres" }), el("input", { type: "text", id: "s-wallet", value: data.wallet, spellcheck: "false", autocomplete: "off" }),
            el("small", { text: "Hier komt je uitbetaling terecht. Controleer dit goed." })),
          el("label", { class: "field" }, el("span", { text: "Worker-naam" }), el("input", { type: "text", id: "s-worker", value: data.worker, spellcheck: "false", autocomplete: "off" })),
          el("label", { class: "field" }, el("span", { text: "Prestaties" }), perfSelect(),
            el("small", { text: "Minder kernen voor het mijnen laat meer ruimte voor handelen en browsen." })),
          el("label", { class: "check" }, el("input", { type: "checkbox", id: "s-auto", checked: data.auto_start }), el("span", { text: "Mijnen starten zodra het apparaat aanstaat" })),
          // weinig werkgeheugen: mijnen (RandomX) legt ruim 2 GB vast; dan hapert al het andere
          ...((sysInfo.mem_mb > 0 && sysInfo.mem_mb < 5000) ? [msgBox("info", `Dit apparaat heeft weinig werkgeheugen (${(sysInfo.mem_mb / 1024).toFixed(1)} GB). Mijnen legt ruim 2 GB vast, dus browsen en video worden dan traag. Daarom start het mijnen hier niet vanzelf. Zet het alleen aan als je het apparaat vooral als miner gebruikt.`)] : []));
      } else {
        holder.append(
          el("label", { class: "field" }, el("span", { text: "Naam van dit apparaat" }), el("input", { type: "text", id: "s-name", value: data.device_name, maxlength: "40", autocomplete: "off" })),
          el("label", { class: "field" }, el("span", { text: "Eigenaar" }), el("input", { type: "text", id: "s-owner", value: data.owner, maxlength: "40", autocomplete: "off" }),
            el("small", { text: "Naam en eigenaar zijn publiek zichtbaar op hash.vbnw.nl als je meldt aan de community." })),
          el("label", { class: "check" }, el("input", { type: "checkbox", id: "s-comm", checked: data.community_enabled }), el("span", { text: "Dit apparaat tonen op hash.vbnw.nl" })));
      }
      holder.append(el("div", { class: "row" }, el("button", { class: "btn primary", type: "button", id: "s-save", text: "Opslaan", onclick: save })), msg);
    }
    function perfSelect() {
      const n = Math.max(1, sysInfo.cpus || 1);
      const sel = el("select", { id: "s-threads" });
      sel.append(el("option", { value: "0", text: "Alle kernen (automatisch, snelst)" }));
      for (let i = n - 1; i >= 1; i--) sel.append(el("option", { value: String(i), text: i === 1 ? "1 kern (zuinig)" : `${i} van de ${n} kernen` }));
      if (data.threads >= n) sel.append(el("option", { value: String(data.threads), text: `${data.threads} threads (aangepast)` }));
      sel.value = String(data.threads || 0);
      return sel;
    }
    function grab() {
      const v = (id) => { const e = document.getElementById(id); return e ? e : null; };
      if (v("s-pool")) { data.pool = v("s-pool").value; data.wallet = v("s-wallet").value; data.worker = v("s-worker").value; data.threads = parseInt(v("s-threads").value || "0", 10) || 0; data.auto_start = v("s-auto").checked; }
      if (v("s-name")) { data.device_name = v("s-name").value; data.owner = v("s-owner").value; data.community_enabled = v("s-comm").checked; }
    }
    async function save() {
      grab(); const btn = document.getElementById("s-save"); btn.disabled = true; setMsg(msg, "info", "Opslaan…");
      try {
        const r = await api("/api/settings", data);
        if (r.agent_restart) {
          setMsg(msg, "info", "Opgeslagen. De agent start opnieuw op, een ogenblik…");
          await new Promise((res) => setTimeout(res, 3000));
          for (let i = 0; i < 40; i++) { try { await api("/api/status"); break; } catch (e) { await new Promise((res) => setTimeout(res, 1500)); } }
          setMsg(msg, "ok", "Klaar. De nieuwe instellingen zijn actief.");
        } else setMsg(msg, "ok", "Opgeslagen. De miner start opnieuw met de nieuwe instellingen.");
      } catch (e) { setMsg(msg, "err", e.message); }
      btn.disabled = false;
    }
    api("/api/settings").then((d) => { data = d; render(); }).catch((e) => { holder.textContent = ""; holder.append(msgBox("err", e.message)); });
  }

  /* ---------- venster: wifi ---------- */
  function buildWifi(body) {
    const current = el("p", { class: "msg info", text: "Netwerk controleren…" });
    const list = el("ul", { class: "nets", "aria-label": "Netwerken in de buurt" });
    const form = el("div"); const msg = el("div");
    const rescan = el("button", { class: "btn", type: "button", text: "Opnieuw zoeken", onclick: scan });
    const cell = el("div"); // 4G: alleen zichtbaar als er een modem is
    body.append(current, el("h3", { text: "Netwerken in de buurt" }), list, el("div", { class: "row", style: "margin-top:10px" }, rescan), form, msg, cell);
    let selected = null;
    async function showCell(c) {
      try { if (!c) c = await api("/api/cellular"); } catch (e) { c = null; }
      cell.textContent = "";
      if (!c || !c.available) return;
      const st = c.no_sim ? "Geen simkaart" : c.locked ? "De simkaart heeft een pincode (wordt nog niet ondersteund)" : c.connected ? `Verbonden${c.ip ? " (" + c.ip + ")" : ""}` : c.state === "registered" ? "Klaar, staat uit" : c.state === "searching" ? "Zoekt bereik…" : "Status: " + c.state;
      const sub = [c.operator, c.tech ? c.tech.toUpperCase() : "", c.signal ? c.signal + "% signaal" : ""].filter(Boolean).join(" · ");
      const cmsg = el("div");
      const toggle = el("button", { class: "btn" + (c.connected ? "" : " primary"), type: "button", text: c.connected ? "4G uitzetten" : "4G aanzetten", disabled: c.no_sim || c.locked, onclick: async () => {
        toggle.disabled = true; setMsg(cmsg, "info", c.connected ? "Uitzetten…" : "Verbinden via 4G… (kan een halve minuut duren)");
        try { const r = await api("/api/cellular", { enable: !c.connected }); await pollNet(); showCurrent(); showCell(r); }
        catch (e) { setMsg(cmsg, "err", e.message); toggle.disabled = false; }
      } });
      cell.append(el("h3", { style: "margin-top:18px", text: "Mobiel internet (4G)" }), el("p", { class: "msg " + (c.connected ? "ok" : "info"), text: st + (sub ? " · " + sub : "") }),
        el("div", { class: "row" }, toggle), cmsg, el("p", { class: "hint", text: "Mobiele data kost data van je abonnement. Wifi en netwerkkabel gaan altijd voor." }));
      // provider-instellingen: bij sommige simkaarten nodig om internet te krijgen
      const apn = el("input", { type: "text", id: "c-apn", autocomplete: "off", maxlength: "63", value: c.apn || "" });
      const usr = el("input", { type: "text", id: "c-user", autocomplete: "off", maxlength: "64", value: c.user || "" });
      const pwd = el("input", { type: "password", id: "c-pass", autocomplete: "off", maxlength: "64", placeholder: c.has_pass ? "(opgeslagen, leeg laten = ongewijzigd)" : "" });
      const smsg = el("div");
      const save = el("button", { class: "btn", type: "button", text: "Provider-instellingen opslaan", onclick: async () => {
        save.disabled = true; setMsg(smsg, "info", "Opslaan…");
        try {
          const b = { apn: apn.value.trim(), user: usr.value };
          if (pwd.value !== "") b.password = pwd.value;
          let r = await api("/api/cellular", b);
          if (c.connected) { setMsg(smsg, "info", "Opnieuw verbinden…"); r = await api("/api/cellular", { enable: true }); }
          await pollNet(); showCurrent(); showCell(r);
        } catch (e) { setMsg(smsg, "err", e.message); save.disabled = false; }
      } });
      cell.append(el("h3", { style: "margin-top:14px", text: "Provider-instellingen" }),
        el("label", { class: "field" }, el("span", { text: "APN" }), apn),
        el("label", { class: "field" }, el("span", { text: "Gebruikersnaam (indien nodig)" }), usr),
        el("label", { class: "field" }, el("span", { text: "Wachtwoord (indien nodig)" }), pwd),
        el("div", { class: "row" }, save), smsg);
    }
    showCell();
    function showCurrent() {
      const n = lastNet;
      current.className = "msg " + (n && n.kind !== "none" ? "ok" : "info");
      current.textContent = !n ? "Netwerk controleren…" : n.kind === "wifi" ? `Verbonden met ${n.ssid}${n.ip ? " (" + n.ip + ")" : ""}` : n.kind === "cellular" ? `Verbonden via mobiel internet (4G)${n.ip ? " (" + n.ip + ")" : ""}` : n.kind === "ethernet" ? `Verbonden via netwerkkabel${n.ip ? " (" + n.ip + ")" : ""}` : "Niet verbonden met een netwerk";
    }
    function chooseForm(net) {
      selected = net; form.textContent = "";
      if (!net) return;
      const pw = el("input", { type: "password", id: "w-pw", autocomplete: "off", placeholder: net.security ? "Wachtwoord" : "Open netwerk, geen wachtwoord nodig", disabled: !net.security });
      const go = async () => {
        const btn = document.getElementById("w-go"); btn.disabled = true; setMsg(msg, "info", `Verbinden met ${net.ssid}…`);
        try { await api("/api/wifi/connect", { ssid: net.ssid, password: net.security ? pw.value : "" }); setMsg(msg, "ok", `Verbonden met ${net.ssid}.`); pw.value = ""; await pollNet(); showCurrent(); await scan(); }
        catch (e) { setMsg(msg, "err", e.message); }
        btn.disabled = false;
      };
      pw.addEventListener("keydown", (e) => { if (e.key === "Enter") go(); });
      form.append(el("h3", { style: "margin-top:14px", text: net.ssid }), el("label", { class: "field" }, el("span", { text: net.security ? "Wachtwoord" : "Open netwerk" }), pw),
        el("div", { class: "row" }, el("button", { class: "btn primary", type: "button", id: "w-go", text: "Verbinden", onclick: go })));
      if (net.security) setTimeout(() => pw.focus(), 50);
    }
    function hiddenRow() {
      return el("li", {}, el("button", { class: "net", type: "button", onclick: () => {
        selected = null; form.textContent = "";
        const ssid = el("input", { type: "text", id: "w-ssid", autocomplete: "off", maxlength: "32", placeholder: "Netwerknaam" });
        form.append(el("h3", { style: "margin-top:14px", text: "Verborgen netwerk" }), el("label", { class: "field" }, el("span", { text: "Netwerknaam (SSID)" }), ssid),
          el("div", { class: "row" }, el("button", { class: "btn", type: "button", text: "Doorgaan", onclick: () => { if (ssid.value.trim()) chooseForm({ ssid: ssid.value.trim(), security: "WPA2" }); } })));
        ssid.focus();
      } }, el("span", { class: "name", text: "Ander netwerk…" })));
    }
    async function scan() {
      rescan.disabled = true; list.textContent = ""; list.append(el("li", { style: "padding:12px 14px;color:var(--muted)", text: "Zoeken…" }));
      try {
        const r = await api("/api/wifi/scan"); list.textContent = "";
        for (const n of r.networks || []) {
          list.append(el("li", {}, el("button", { class: "net" + (selected && selected.ssid === n.ssid ? " sel" : ""), type: "button", onclick: () => chooseForm(n) },
            bars(n.signal), el("span", { class: "name", text: n.ssid }), n.in_use ? el("span", { class: "tag", text: "verbonden" }) : null, n.security ? svg('<rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>') : null)));
        }
        if (!(r.networks || []).length) list.append(el("li", { style: "padding:12px 14px;color:var(--muted)", text: r.error || "Geen netwerken gevonden." }));
        list.append(hiddenRow());
      } catch (e) { list.textContent = ""; setMsg(msg, "err", e.message); }
      rescan.disabled = false;
    }
    showCurrent(); pollNet().then(showCurrent); scan();
  }

  /* ---------- venster: installeren op schijf ---------- */
  function buildInstall(body) {
    const holder = el("div"); body.append(holder);
    let timer = null;
    holder.append(msgBox("info", "Schijven zoeken…"));
    api("/api/install/disks").then((r) => {
      holder.textContent = "";
      if (!r.live) { holder.append(msgBox("ok", "Dit apparaat draait al vanaf zijn eigen schijf. Installeren is niet meer nodig.")); return; }
      if (!r.disks || !r.disks.length) { holder.append(msgBox("err", "Geen interne schijf gevonden. Een USB-stick telt niet mee.")); return; }
      let chosen = r.disks[0].path;
      const list = el("div", { class: "disks", role: "radiogroup", "aria-label": "Doelschijf" }, r.disks.map((d, i) =>
        el("label", { class: "disk" }, el("input", { type: "radio", name: "disk", value: d.path, checked: i === 0, onchange: () => { chosen = d.path; } }),
          el("span", { text: `${d.path}  ·  ${d.size}${d.model ? "  ·  " + d.model : ""}` }))));
      const conf = el("input", { type: "text", id: "i-conf", autocomplete: "off", placeholder: "Typ WISSEN" });
      const go = el("button", { class: "btn danger", type: "button", text: "Installeren", disabled: true });
      const log = el("pre", { class: "log", hidden: true, "aria-live": "polite" }); const msg = el("div");
      // Desktop: een wachtwoord voor deze machine (nodig om bij het opstarten in te loggen)
      const isDesk = sysInfo.edition === "desktop";
      const pw1 = el("input", { type: "password", id: "i-pw1", autocomplete: "new-password", placeholder: "Minstens 8 tekens" });
      const pw2 = el("input", { type: "password", id: "i-pw2", autocomplete: "new-password", placeholder: "Herhaal het wachtwoord" });
      const pwMsg = el("div");
      const ready = () => {
        let pwOk = true;
        if (isDesk) {
          pwOk = pw1.value.length >= 8 && pw1.value === pw2.value;
          setMsg(pwMsg, "", "");
          if (pw1.value.length > 0 && pw1.value.length < 8) setMsg(pwMsg, "info", "Het wachtwoord moet minstens 8 tekens zijn.");
          else if (pw2.value.length > 0 && pw1.value !== pw2.value) setMsg(pwMsg, "info", "De twee wachtwoorden zijn niet gelijk.");
        }
        go.disabled = !(conf.value === "WISSEN" && pwOk);
      };
      conf.addEventListener("input", ready); pw1.addEventListener("input", ready); pw2.addEventListener("input", ready);
      go.addEventListener("click", async () => {
        go.disabled = true; conf.disabled = true; pw1.disabled = true; pw2.disabled = true; setMsg(msg, "info", "Installatie gestart. Dit duurt enkele minuten, schakel het apparaat niet uit.");
        const payload = { disk: chosen, confirm: "WISSEN" };
        if (isDesk) payload.password = pw1.value;
        try { await api("/api/install/start", payload); } catch (e) { setMsg(msg, "err", e.message); conf.disabled = false; pw1.disabled = false; pw2.disabled = false; ready(); return; }
        pw1.value = ""; pw2.value = "";   // het wachtwoord hoeft niet langer in de pagina te staan
        log.hidden = false;
        timer = setInterval(async () => {
          try {
            const s = await api("/api/install/status"); log.textContent = (s.lines || []).join("\n"); log.scrollTop = log.scrollHeight;
            if (s.state === "klaar") { clearInterval(timer); timer = null; setMsg(msg, "ok", "Klaar. Haal de USB-stick eruit en start het apparaat opnieuw op."); msg.append(el("div", { class: "row", style: "margin-top:10px" }, el("button", { class: "btn primary", type: "button", text: "Nu herstarten", onclick: () => power("reboot") }))); }
            if (s.state === "fout") { clearInterval(timer); timer = null; setMsg(msg, "err", "De installatie is niet gelukt. Bekijk het logboek hieronder."); }
          } catch (e) { /* even geen antwoord */ }
        }, 2000);
      });
      holder.append(el("p", { class: "msg err", text: "Let op: ALLES op de gekozen schijf wordt gewist." }), el("h3", { style: "margin-top:12px", text: "Kies de doelschijf" }), list,
        ...(isDesk ? [el("h3", { style: "margin-top:12px", text: "Kies een wachtwoord" }),
          el("p", { class: "msg info", text: "Hiermee log je in als je het apparaat opstart of het scherm is vergrendeld. Bewaar het goed: het kan niet worden hersteld." }),
          el("label", { class: "field" }, el("span", { text: "Wachtwoord" }), pw1), el("label", { class: "field" }, el("span", { text: "Wachtwoord nog een keer" }), pw2), pwMsg] : []),
        el("label", { class: "field" }, el("span", { text: "Typ WISSEN om te bevestigen" }), conf), el("div", { class: "row" }, go), msg, log);
    }).catch((e) => { holder.textContent = ""; holder.append(msgBox("err", e.message)); });
    return () => { if (timer) clearInterval(timer); };
  }

  /* ---------- venster: over ---------- */
  function buildAbout(body) {
    const dl = el("dl", { class: "about" }); body.append(el("p", { class: "msg info", text: `${sysInfo.edition_label || "VHNW Mining-OS"}, onderdeel van VBNW. Een community voor traders, beleggers en miners.` }), dl);
    Promise.all([api("/api/system"), api("/api/status"), api("/api/net").catch(() => null)]).then(([sys, st, net]) => {
      const rows = [["Apparaat", sys.hostname], ["Systeem", sys.os], ["Kernel", sys.kernel], ["Netwerk", net ? (net.kind === "wifi" ? `WiFi ${net.ssid}` : net.kind === "ethernet" ? "Kabel" : net.kind === "cellular" ? "4G" : "Geen") : "—"], ["IP-adres", net && net.ip ? net.ip : "—"],
        ["Pool", st.summary && st.summary.pool ? st.summary.pool : "—"], ["XMRig", st.summary && st.summary.version ? st.summary.version : "—"], ["Website", "vbnw.nl"]];
      for (const [k, v] of rows) dl.append(el("dt", { text: k }), el("dd", { text: v || "—" }));
    }).catch((e) => body.append(msgBox("err", e.message)));
  }

  /* ---------- stroom ---------- */
  function power(action) {
    const m = $("modal"); m.textContent = ""; m.hidden = false;
    m.append(el("div", { class: "box" }, el("h3", { text: action === "reboot" ? "Opnieuw opstarten…" : "Afsluiten…" }), el("p", { text: "Een ogenblik." })));
    api("/api/power", { action }).catch((e) => { m.hidden = true; confirmModal("Niet gelukt", e.message, "OK", () => {}); });
  }

  /* ---------- startmenu ---------- */
  const sm = $("startmenu");
  function closeStart() { sm.hidden = true; $("startbtn").setAttribute("aria-expanded", "false"); }
  function item(icon, label, onclick, extra, cls) { return el("button", { class: "sm-item " + (cls || ""), type: "button", role: "menuitem", onclick }, svg(ICON[icon]), el("span", { text: label }), extra || null); }
  function buildStart() {
    sm.textContent = "";
    sm.append(el("div", { class: "sm-head" }, el("img", { src: "/icon.png", alt: "" }), el("div", {}, el("b", { text: sysInfo.edition === "desktop" ? "VBNW" : "VHNW" }), el("small", { text: sysInfo.edition === "desktop" ? "Desktop" : "Mining-OS" }))));
    const toggle = el("span", { class: "sm-toggle" + (miningWanted ? " on" : "") });
    sm.append(item("mining", "Mijnen", async () => { try { await api(miningWanted ? "/api/stop" : "/api/start", {}); await pollStatus(); } catch (e) { confirmModal("Niet gelukt", e.message, "OK", () => {}); } }, toggle));
    sm.append(el("div", { class: "sm-sep" }));
    for (const [key, label, icon] of APPS.concat(sysInfo.edition === "desktop" ? [["bestanden", "Bestanden", "folder"], ["tekst", "Tekstverwerker", "doc"], ["rekenblad", "Spreadsheet", "sheet"]] : [])) sm.append(item(icon, label, () => openApp(key)));
    sm.append(el("div", { class: "sm-sep" }));
    sm.append(item("settings", "Instellingen", () => openWin("settings", "Instellingen", buildSettings, 480)));
    sm.append(item("wifi", "WiFi", () => openWin("wifi", "WiFi", buildWifi, 460)));
    if (extScreens().length) sm.append(item("screens", "Schermen", () => openWin("screens", "Schermen", buildScreens, 480)));
    if (upd) sm.append(item("download", "Updates", () => openWin("updates", "Updates", buildUpdates, 520)));
    if (sysInfo.live) sm.append(item("disk", "Installeren op schijf", () => openWin("install", "Installeren op schijf", buildInstall, 500)));
    sm.append(item("info", "Over VHNW", () => openWin("about", "Over VHNW", buildAbout, 440)));
    sm.append(el("div", { class: "sm-sep" }));
    if (sysInfo.can_lock) sm.append(item("lock", "Vergrendelen", async () => { closeStart(); try { await api("/api/power", { action: "lock" }); } catch (e) { confirmModal("Niet gelukt", e.message, "OK", () => {}); } }));
    sm.append(item("restart", "Opnieuw opstarten", () => { closeStart(); confirmModal("Opnieuw opstarten?", "Het apparaat start opnieuw op en mijnt daarna vanzelf verder.", "Herstarten", () => power("reboot")); }));
    sm.append(item("power", "Uitzetten", () => { closeStart(); confirmModal("Uitzetten?", "Het apparaat wordt afgesloten. Het mijnen stopt tot je hem weer aanzet.", "Uitzetten", () => power("poweroff"), true); }, null, "danger"));
  }
  $("startbtn").addEventListener("click", (e) => {
    e.stopPropagation();
    if (sm.hidden) { hideApps(); buildStart(); sm.hidden = false; $("startbtn").setAttribute("aria-expanded", "true"); sm.querySelector(".sm-item").focus(); } else closeStart();
  });
  document.addEventListener("pointerdown", (e) => { if (!sm.hidden && !sm.contains(e.target) && !$("startbtn").contains(e.target)) closeStart(); });
  document.addEventListener("keydown", (e) => { if (e.key === "Escape") { closeStart(); const m = $("modal"); if (!m.hidden && m.querySelector(".btn")) m.hidden = true; } });
  $("tray-net").addEventListener("click", () => openWin("wifi", "WiFi", buildWifi, 460));
  $("tray-bat").addEventListener("click", () => openWin("energy", "Batterij en scherm", buildEnergy, 380));
  $("tray-vol").addEventListener("click", () => openWin("audio", "Geluid", buildAudio, 360));
  $("tray-upd").addEventListener("click", () => openWin("updates", "Updates", buildUpdates, 520));
  $("tray-miner").addEventListener("click", () => openWin("settings", "Instellingen", buildSettings, 480));
  $("banner-btn").addEventListener("click", () => openWin("wifi", "WiFi", buildWifi, 460));

  /* ---------- start ---------- */
  api("/api/system").then((s) => { sysInfo = s; if (s.edition_label) document.title = s.edition_label; document.body.classList.toggle("edition-desktop", s.edition === "desktop"); if (s.edition === "desktop") { const br = document.querySelector(".brand"); if (br && br.firstChild) br.firstChild.nodeValue = "VBNW"; const sm = br && br.querySelector("small"); if (sm) sm.textContent = "Mining · Trading · Growth"; } }).catch(() => {});
  tickClock(); setInterval(tickClock, 1000);
  pollStatus(); setInterval(pollStatus, 2000);
  pollNet(); setInterval(pollNet, 8000);
  pollAudio(); setInterval(pollAudio, 10000);
  pollBat(); setInterval(pollBat, 15000);
  pollScreens(); setInterval(pollScreens, 5000);
  pollUpd(); setInterval(pollUpd, 60000);
  pollWindows(); setInterval(pollWindows, 3000);
  if (MOCK && new URLSearchParams(location.search).get("open")) { for (const id of new URLSearchParams(location.search).get("open").split(",")) {
    ({ settings: () => openWin("settings", "Instellingen", buildSettings, 480), wifi: () => openWin("wifi", "WiFi", buildWifi, 460), install: () => openWin("install", "Installeren op schijf", buildInstall, 500), about: () => openWin("about", "Over VHNW", buildAbout, 440), start: () => { buildStart(); sm.hidden = false; } })[id]?.();
  } }
})();
