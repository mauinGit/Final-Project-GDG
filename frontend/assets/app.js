/* Kasir Nasi Goreng Mang Robin — fungsi bersama untuk semua halaman. */
"use strict";

const App = (() => {
  /* ---------------- format ---------------- */

  // Format Rupiah: Rp 25.000
  const rp = (n) => "Rp " + Math.round(n || 0).toLocaleString("id-ID");

  const jam = (iso) =>
    new Date(iso).toLocaleTimeString("id-ID", { hour: "2-digit", minute: "2-digit", timeZone: "Asia/Jakarta" });

  const noPesanan = (n) => "#" + String(n).padStart(3, "0");

  // tanggal panjang, misal "Senin, 7 Desember 2026".
  const tanggal = (d) =>
    new Date(d).toLocaleDateString("id-ID", { weekday: "long", day: "numeric", month: "long", year: "numeric", timeZone: "Asia/Jakarta" });

  // "7 Des 2026"
  const tglSingkat = (ymd) =>
    new Date(ymd + "T12:00:00+07:00").toLocaleDateString("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "Asia/Jakarta" });

  const tanggalJam = (iso) =>
    new Date(iso).toLocaleString("id-ID", {
      day: "2-digit", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit", timeZone: "Asia/Jakarta",
    });

  // today mengembalikan tanggal hari ini (WIB) dalam format YYYY-MM-DD.
  const today = () => new Date().toLocaleDateString("en-CA", { timeZone: "Asia/Jakarta" });

  // addDays menggeser tanggal YYYY-MM-DD sebanyak n hari.
  function addDays(ymd, n) {
    const d = new Date(ymd + "T12:00:00Z");
    d.setUTCDate(d.getUTCDate() + n);
    return d.toISOString().slice(0, 10);
  }

  // Sapaan sesuai jam WIB.
  function greeting() {
    const hr = parseInt(new Date().toLocaleString("en-US", { hour: "numeric", hour12: false, timeZone: "Asia/Jakarta" }), 10) % 24;
    if (hr >= 4 && hr < 11) return "Selamat pagi";
    if (hr >= 11 && hr < 15) return "Selamat siang";
    if (hr >= 15 && hr < 18) return "Selamat sore";
    return "Selamat malam";
  }

  /* ---------------- DOM ---------------- */

  const $ = (sel, root = document) => root.querySelector(sel);

  // h("button", {class: "x", onclick: fn}, "teks", anak...) — membangun elemen tanpa innerHTML.
  function h(tag, attrs, ...children) {
    const node = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs || {})) {
      if (v === null || v === undefined || v === false) continue;
      if (k.startsWith("on") && typeof v === "function") node.addEventListener(k.slice(2), v);
      else if (k === "class") node.className = v;
      else if (k === "dataset") Object.assign(node.dataset, v);
      else if (v === true) node.setAttribute(k, "");
      else node.setAttribute(k, v);
    }
    for (const c of children.flat(Infinity)) {
      if (c === null || c === undefined || c === false) continue;
      node.append(c instanceof Node ? c : document.createTextNode(String(c)));
    }
    return node;
  }

  // fill menambahkan anak ke elemen yang sudah ada, melewati null/false (append bawaan menulisnya sebagai teks).
  function fill(node, ...children) {
    for (const c of children.flat(Infinity)) {
      if (c === null || c === undefined || c === false) continue;
      node.append(c instanceof Node ? c : document.createTextNode(String(c)));
    }
    return node;
  }

  const icon = (name, cls) => Icons.get(name, cls);

  /* ---------------- layar pembuka (logo) ---------------- */

  // Halaman memanggil App.ready() setelah data pertamanya tampil. Paling lama 4 detik.
  let splashGone = false;
  function ready() {
    if (splashGone) return;
    splashGone = true;
    const s = document.getElementById("splash");
    if (!s) return;
    s.classList.add("is-done");
    setTimeout(() => s.remove(), 350);
  }
  setTimeout(ready, 4000);

  /* ---------------- koneksi ---------------- */

  const banner = h("div", { class: "banner banner-offline hidden", role: "alert" },
    "Koneksi internet terputus. Data belum bisa dikirim. Periksa Wi-Fi atau hotspot.");

  function setOnline(online) {
    banner.classList.toggle("hidden", online);
  }

  window.addEventListener("online", () => setOnline(true));
  window.addEventListener("offline", () => setOnline(false));

  function csrfToken() {
    const m = document.cookie.match(/(?:^|;\s*)of_csrf=([^;]+)/);
    return m ? decodeURIComponent(m[1]) : "";
  }

  // Hanya satu permintaan perpanjang sesi berjalan pada satu waktu.
  let refreshing = null;
  function refreshSession() {
    if (!refreshing) {
      refreshing = fetch("/api/auth/refresh", {
        method: "POST",
        headers: { "X-CSRF-Token": csrfToken() },
        credentials: "same-origin",
      })
        .then((r) => r.ok)
        .catch(() => false)
        .finally(() => setTimeout(() => (refreshing = null), 0));
    }
    return refreshing;
  }

  class ApiError extends Error {
    constructor(message, status) {
      super(message);
      this.status = status;
    }
  }

  // api memanggil endpoint JSON. Melempar ApiError berisi pesan yang siap ditampilkan.
  async function api(path, { method = "GET", body } = {}, retried = false) {
    const headers = {};
    if (body !== undefined) headers["Content-Type"] = "application/json";
    if (method !== "GET") headers["X-CSRF-Token"] = csrfToken();

    let res;
    try {
      res = await fetch(path, {
        method,
        headers,
        credentials: "same-origin",
        body: body !== undefined ? JSON.stringify(body) : undefined,
      });
    } catch (e) {
      setOnline(false);
      throw new ApiError("Koneksi terputus. Periksa internet lalu coba lagi.", 0);
    }
    setOnline(true);

    if (res.status === 401 && !retried && path !== "/api/auth/login") {
      await refreshSession();
      // Coba sekali lagi: cookie mungkin sudah diperbarui oleh permintaan ini atau tab lain.
      try {
        return await api(path, { method, body }, true);
      } catch (e) {
        if (e.status === 401) location.href = "/login";
        throw e;
      }
    }

    if (res.status === 204) return null;
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      throw new ApiError(data.error || "Terjadi kesalahan. Coba lagi.", res.status);
    }
    return data;
  }

  // upload mengirim FormData (mis. foto menu). Pola sesi & pesan galat sama dengan api().
  async function upload(path, formData, method = "PUT", retried = false) {
    let res;
    try {
      res = await fetch(path, { method, body: formData, credentials: "same-origin", headers: { "X-CSRF-Token": csrfToken() } });
    } catch (e) {
      setOnline(false);
      throw new ApiError("Koneksi terputus. Periksa internet lalu coba lagi.", 0);
    }
    if (res.status === 401 && !retried) {
      await refreshSession();
      return upload(path, formData, method, true);
    }
    if (res.status === 204) return null;
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw new ApiError(data.error || "Gagal mengunggah. Coba lagi.", res.status);
    return data;
  }

  /* ---------------- pesan singkat ---------------- */

  const toastWrap = h("div", { class: "toast-wrap", "aria-live": "polite" });

  // toast menampilkan pesan singkat. action {label, onClick} menambahkan tombol, mis. "Urungkan".
  function toast(message, kind = "", action = null) {
    const t = h("div", { class: "toast" + (kind ? " toast-" + kind : "") + (action ? " has-action" : "") },
      h("span", {}, message),
      action ? h("button", { type: "button", class: "toast-action", onclick: () => { t.remove(); action.onClick(); } }, action.label) : null);
    toastWrap.append(t);
    setTimeout(() => t.remove(), action ? 7000 : kind === "error" ? 5000 : 3000);
  }

  /* ---------------- dialog ---------------- */

  // modal membuka <dialog> dan mengembalikan fungsi penutupnya.
  function modal(dlg, onClose) {
    let closed = false;
    function close(v) {
      if (closed) return;
      closed = true;
      dlg.close();
      dlg.remove();
      if (onClose) onClose(v);
    }
    dlg.addEventListener("cancel", (e) => { e.preventDefault(); close(null); });
    document.body.append(dlg);
    dlg.showModal();
    return close;
  }

  const dialogHead = (title, close) =>
    h("div", { class: "dialog-head" }, h("h2", {}, title),
      h("button", { type: "button", class: "icon-btn", "aria-label": "Tutup", onclick: () => close(null) }, icon("close")));

  // confirm menampilkan pertanyaan Ya/Batal. Mengembalikan Promise<boolean>.
  function confirm(title, message, { yes = "Ya", danger = false } = {}) {
    return new Promise((resolve) => {
      const dlg = h("dialog", { class: "dialog-sm" });
      const close = modal(dlg, (v) => resolve(!!v));
      fill(dlg,
        h("h2", {}, title),
        message ? h("p", { class: "muted" }, message) : null,
        h("div", { class: "dialog-actions" },
          h("button", { type: "button", class: "btn-light", onclick: () => close(false) }, "Batal"),
          h("button", { type: "button", class: danger ? "btn-danger" : "", onclick: () => close(true) }, yes),
        ),
      );
    });
  }

  // form menampilkan dialog isian. fields: [{name, label, type, value, hint, options, placeholder}].
  // onSubmit(values) boleh melempar error; pesannya ditampilkan di dialog.
  function form({ title, fields, submit = "Simpan", onSubmit }) {
    return new Promise((resolve) => {
      const inputs = {};
      const err = h("p", { class: "error-text", role: "alert" });
      const saveBtn = h("button", { type: "submit" }, submit);
      const dlg = h("dialog", {});
      const close = modal(dlg, resolve);

      const body = fields.map((f) => {
        const id = "f_" + f.name;
        let input;
        if (f.type === "select") {
          input = h("select", { id, name: f.name },
            f.options.map((o) => h("option", { value: o.value, selected: String(o.value) === String(f.value) }, o.label)));
        } else {
          input = h("input", {
            id, name: f.name, type: f.type || "text",
            value: f.value ?? "", placeholder: f.placeholder || null,
            inputmode: f.type === "number" ? "numeric" : null,
            autocomplete: f.autocomplete || "off", min: f.type === "number" ? "0" : null,
          });
        }
        inputs[f.name] = input;
        return h("div", { class: "field" },
          h("label", { for: id }, f.label), input, f.hint ? h("div", { class: "hint" }, f.hint) : null);
      });

      const frm = h("form", { method: "dialog" },
        dialogHead(title, close), body, err,
        h("div", { class: "dialog-actions" },
          h("button", { type: "button", class: "btn-light", onclick: () => close(null) }, "Batal"),
          saveBtn,
        ),
      );
      dlg.append(frm);

      frm.addEventListener("submit", async (e) => {
        e.preventDefault();
        const values = {};
        for (const [k, el] of Object.entries(inputs)) {
          values[k] = el.type === "password" ? el.value : el.value.trim();
        }
        err.textContent = "";
        saveBtn.disabled = true;
        try {
          const result = onSubmit ? await onSubmit(values) : values;
          close(result == null ? values : result);
        } catch (ex) {
          err.textContent = ex.message;
        } finally {
          saveBtn.disabled = false;
        }
      });

      const first = fields.find((f) => f.type !== "select");
      if (first) inputs[first.name].focus();
    });
  }

  /* ---------------- sesi ---------------- */

  async function logout() {
    try {
      await api("/api/auth/logout", { method: "POST" });
    } catch (e) {
      /* tetap keluar dari halaman */
    }
    location.href = "/login";
  }

  let mePromise = null;
  function me() {
    if (!mePromise) mePromise = api("/api/auth/me");
    return mePromise;
  }

  // poll menjalankan fn setiap ms milidetik, hanya saat halaman terlihat.
  function poll(fn, ms) {
    let timer = null;
    let running = false;
    async function tick() {
      if (running) return;
      running = true;
      try { await fn(); } catch (e) { /* galat ditangani di fn */ }
      running = false;
    }
    function start() {
      if (!timer) timer = setInterval(tick, ms);
    }
    function stop() {
      clearInterval(timer);
      timer = null;
    }
    document.addEventListener("visibilitychange", () => {
      if (document.hidden) stop();
      else { tick(); start(); }
    });
    window.addEventListener("online", tick);
    tick();
    start();
    return tick;
  }

  /* ---------------- bunyi: pesanan baru & pesanan selesai ---------------- */

  const Sound = (() => {
    let ctx = null;
    let on = localStorage.getItem("mr_sound") !== "0";
    const listeners = new Set();

    // Browser hanya mengizinkan suara setelah layar disentuh sekali.
    function unlock() {
      try {
        ctx = ctx || new (window.AudioContext || window.webkitAudioContext)();
        if (ctx.state !== "running") ctx.resume();
      } catch (e) {
        ctx = null;
      }
    }
    document.addEventListener("pointerdown", unlock, { capture: true });
    document.addEventListener("keydown", unlock, { capture: true });

    function tones(list) {
      if (!on || !ctx || ctx.state !== "running") return;
      const t = ctx.currentTime;
      for (const [freq, at, len] of list) {
        const osc = ctx.createOscillator();
        const gain = ctx.createGain();
        osc.type = "sine";
        osc.frequency.value = freq;
        gain.gain.setValueAtTime(0.0001, t + at);
        gain.gain.exponentialRampToValueAtTime(0.5, t + at + 0.02);
        gain.gain.exponentialRampToValueAtTime(0.0001, t + at + len);
        osc.connect(gain).connect(ctx.destination);
        osc.start(t + at);
        osc.stop(t + at + len + 0.02);
      }
    }

    return {
      // Pesanan baru: "ding-dong".
      newOrder: () => tones([[880, 0, 0.25], [660, 0.28, 0.3]]),
      // Pesanan selesai dimasak: tiga nada naik.
      orderDone: () => tones([[660, 0, 0.18], [880, 0.18, 0.18], [1175, 0.36, 0.35]]),
      get on() { return on; },
      toggle() {
        on = !on;
        localStorage.setItem("mr_sound", on ? "1" : "0");
        unlock();
        if (on) tones([[880, 0, 0.2]]);
        listeners.forEach((fn) => fn(on));
        return on;
      },
      onChange: (fn) => listeners.add(fn),
    };
  })();

  /* ---------------- pantauan antrean dapur (sidebar + bunyi) ---------------- */

  // Queue memantau antrean untuk semua halaman: angka di sidebar dan bunyi.
  const Queue = (() => {
    const subs = new Set();
    let seenActive = null;
    let seenDone = null;
    let state = { loaded: false, pending: 0, cooking: 0, done: 0, active: [], doneList: [] };

    async function refresh() {
      const [active, done] = await Promise.all([
        api("/api/orders?active=1&limit=100"),
        api(`/api/orders?ready=1&date=${today()}&limit=100`), // selesai & belum diambil
      ]);
      const a = active.data || [];
      const d = done.data || [];
      const aIds = new Set(a.map((o) => o.id));
      const dIds = new Set(d.map((o) => o.id));
      if (seenActive !== null) {
        if ([...aIds].some((id) => !seenActive.has(id) && !seenDone.has(id))) Sound.newOrder();
        if ([...dIds].some((id) => !seenDone.has(id))) Sound.orderDone();
      }
      seenActive = aIds;
      // Gabungkan agar pesanan yang diurungkan dari "Sudah diambil" tidak berbunyi lagi.
      seenDone = seenDone ? new Set([...seenDone, ...dIds]) : dIds;
      state = {
        loaded: true,
        pending: a.filter((o) => o.status === "pending").length,
        cooking: a.filter((o) => o.status === "cooking").length,
        done: d.length, active: a, doneList: d,
      };
      subs.forEach((fn) => fn(state));
    }

    let tick = null;
    return {
      start(ms = 4000) { if (!tick) tick = poll(refresh, ms); },
      refresh: () => (tick ? tick() : refresh()),
      subscribe(fn) { subs.add(fn); fn(state); return () => subs.delete(fn); },
    };
  })();

  /* ---------------- kerangka: sidebar (tablet/laptop) & bottom bar (HP) ---------------- */

  // [href, label, ikon, label pendek bottom bar]
  const KASIR_NAV = [
    ["Utama", [
      ["/kasir", "Kasir", "pos", "Kasir"],
      ["/kasir/dashboard", "Dashboard", "dashboard", "Dashboard"],
    ]],
    ["Operasional", [
      ["/dapur", "Antrean Dapur", "dapur", "Dapur"],
      ["/kasir/menu", "Kelola Menu", "menu", "Menu"],
    ]],
    ["Keuangan", [
      ["/kasir/laporan", "Laporan", "laporan", "Laporan"],
      ["/kasir/pengeluaran", "Pengeluaran", "pengeluaran", "Pengeluaran"],
    ]],
    ["Lainnya", [
      ["/kasir/akun", "Akun", "akun", "Akun"],
    ]],
  ];
  const KOKI_NAV = [["Dapur", [
    ["/dapur", "Antrean Dapur", "dapur", "Antrean"],
    ["/dapur/riwayat", "Riwayat", "clock", "Riwayat"],
  ]]];
  const BOTTOM = ["/kasir", "/dapur", "/dapur/riwayat", "/kasir/laporan", "/kasir/menu"]; // sisanya masuk "Lainnya"
  const ROLE_LABEL = { kasir: "Kasir", koki: "Koki" };

  const logoImg = (cls = "logo") => h("img", { class: cls, src: "/assets/logo.webp", alt: "Logo Nasi Goreng Mang Robin", width: "64", height: "64" });

  function navLink([href, label, ic], cls) {
    return h("a", { href, class: cls, title: label, "aria-current": location.pathname === href ? "page" : null },
      icon(ic), h("span", {}, label));
  }

  /* ---------------- jam (WIB) ---------------- */

  const TZ = "Asia/Jakarta";
  const clockSubs = new Set();
  function clockTick() {
    const now = new Date();
    const day = now.toLocaleDateString("id-ID", { weekday: "long", day: "numeric", month: "short", timeZone: TZ });
    const time = now.toLocaleTimeString("id-ID", { hour: "2-digit", minute: "2-digit", timeZone: TZ });
    clockSubs.forEach((fn) => fn(day, time));
  }
  setInterval(clockTick, 5000);

  // clock membuat jam kecil yang diperbarui otomatis; withDay menampilkan hari dan tanggal.
  function clock(cls, withDay = true) {
    const day = h("span", { class: "ck-day" });
    const time = h("b", { class: "ck-time num" });
    const el = h("span", { class: cls, role: "timer", "aria-live": "off" }, icon("clock"), withDay ? [day, h("span", { class: "ck-sep" }, "·")] : null, time);
    clockSubs.add((d, t) => { day.textContent = d; time.textContent = t; });
    clockTick();
    return el;
  }

  // queueWidget: ringkasan antrean dapur (Menunggu, Dimasak, Selesai) + sakelar bunyi.
  // onDone dipanggil saat angka "Selesai" diketuk; tanpa onDone semua angka membuka /dapur.
  function queueWidget({ onDone } = {}) {
    const num = (k) => h("b", { class: "num", dataset: { q: k } }, "–");
    const tile = (k, label, click) => click
      ? h("button", { type: "button", class: "qw-item st-" + k, onclick: click }, num(k), h("span", {}, label))
      : h("a", { class: "qw-item st-" + k, href: "/dapur" }, num(k), h("span", {}, label));
    const soundBtn = h("button", { type: "button", class: "icon-btn qw-sound", onclick: () => Sound.toggle() });
    const paintSound = (on) => {
      soundBtn.replaceChildren(icon(on ? "bell" : "bell-off"));
      soundBtn.setAttribute("aria-label", on ? "Bunyi aktif, ketuk untuk mematikan" : "Bunyi mati, ketuk untuk menyalakan");
      soundBtn.title = on ? "Bunyi aktif" : "Bunyi mati";
      soundBtn.classList.toggle("is-off", !on);
    };
    paintSound(Sound.on);
    Sound.onChange(paintSound);

    const box = h("div", { class: "qw" },
      h("a", { class: "qw-title", href: "/dapur" }, icon("dapur"), h("span", {}, "Antrean dapur")),
      h("div", { class: "qw-row" },
        tile("pending", "Menunggu"),
        tile("cooking", "Dimasak"),
        tile("done", "Siap diambil", onDone)),
      soundBtn);
    Queue.subscribe((s) => {
      for (const k of ["pending", "cooking", "done"]) box.querySelector(`[data-q="${k}"]`).textContent = s.loaded ? s[k] : "–";
    });
    Queue.start();
    return box;
  }

  // Kotak printer struk Bluetooth di sidebar.
  function printerBox() {
    if (typeof Printer === "undefined") return null;
    const status = h("small", {});
    const btn = h("button", { type: "button", class: "btn-accent btn-small" });
    function paint() {
      const st = Printer.status();
      status.textContent = st.connected ? st.name : (Printer.supported() ? "Belum terhubung" : "Browser tidak mendukung Bluetooth");
      btn.textContent = st.connected ? "Putuskan" : "Hubungkan printer";
      btn.disabled = !Printer.supported();
    }
    btn.addEventListener("click", async () => {
      try {
        if (Printer.status().connected) Printer.disconnect();
        else await Printer.connect();
      } catch (e) {
        if (e.name !== "NotFoundError") toast(e.message, "error");
      }
    });
    Printer.onChange(paint);
    paint();
    return h("div", { class: "side-card printer-card" },
      h("div", { class: "pc-head" }, h("span", { class: "pc-icon" }, icon("printer")),
        h("span", {}, h("b", {}, "Printer struk"), status)),
      btn);
  }

  function buildShell(role) {
    const groups = role === "koki" ? KOKI_NAV : KASIR_NAV;
    const flat = groups.flatMap(([, items]) => items);
    const home = flat[0][0];

    const avatar = h("span", { class: "avatar", "aria-hidden": "true" }, "?");
    const name = h("span", { class: "user-name" }, "…");

    // Logo di sidebar membuka/menutup sidebar. Saat tertutup hanya logo dan ikon yang tampil.
    const brand = h("button", { type: "button", class: "brand" },
      logoImg(),
      h("span", { class: "brand-text" }, h("b", {}, "Nasi Goreng"), h("b", {}, "Mang Robin"),
        h("small", {}, role === "koki" ? "Panel Dapur" : "Panel Kasir")));
    const setMini = (mini) => {
      document.body.classList.toggle("side-mini", mini);
      brand.setAttribute("aria-expanded", String(!mini));
      brand.setAttribute("aria-label", mini ? "Buka sidebar" : "Tutup sidebar");
      brand.title = mini ? "Buka sidebar" : "Tutup sidebar";
      try { localStorage.setItem("mr_side", mini ? "mini" : "full"); } catch (e) { /* abaikan */ }
    };
    let mini = false;
    try { mini = localStorage.getItem("mr_side") === "mini"; } catch (e) { /* abaikan */ }
    setMini(mini);
    brand.addEventListener("click", () => setMini(!document.body.classList.contains("side-mini")));

    const sidebar = h("aside", { class: "sidebar" },
      brand,
      clock("side-clock"),
      h("nav", { class: "side-nav", "aria-label": "Menu utama" },
        groups.map(([title, items]) => [
          groups.length > 1 ? h("span", { class: "nav-group" }, title) : null,
          items.map((it) => navLink(it, "nav-item")),
        ])),
      h("div", { class: "side-extra" }, role === "kasir" ? printerBox() : null),
      h("div", { class: "side-foot" },
        h("div", { class: "user" }, avatar, h("span", { class: "user-text" }, name, h("small", {}, ROLE_LABEL[role] || ""))),
        h("button", { type: "button", class: "icon-btn", "aria-label": "Keluar", title: "Keluar", onclick: logout }, icon("keluar"))),
    );
    document.body.classList.add("has-sidebar");

    // HP: judul di atas, navigasi di bawah agar mudah dijangkau jempol.
    const pageTitle = (document.querySelector("main h1") || {}).textContent || "";
    const qPill = h("a", { class: "m-queue", href: "/dapur", "aria-label": "Antrean dapur" }, icon("dapur"), h("span", { class: "num" }, "0"));
    Queue.subscribe((s) => { qPill.lastChild.textContent = s.pending + s.cooking; });
    const mtop = h("header", { class: "mtop" },
      h("a", { class: "brand", href: home, "aria-label": "Beranda" }, logoImg("logo logo-sm")),
      h("span", { class: "mtop-title" }, pageTitle),
      clock("m-clock", false),
      qPill,
      h("button", { type: "button", class: "icon-btn", "aria-label": "Keluar", onclick: logout }, icon("keluar")),
    );

    let bottom = null;
    if (flat.length > 1) {
      const main = BOTTOM.map((href) => flat.find((it) => it[0] === href)).filter(Boolean);
      const rest = flat.filter((it) => !BOTTOM.includes(it[0]));
      const restActive = rest.some(([href]) => href === location.pathname);
      bottom = h("nav", { class: "bottom-nav", "aria-label": "Menu utama" },
        main.map(([href, , ic, short]) => navLink([href, short, ic], "tab")),
        h("button", { type: "button", class: "tab" + (restActive ? " is-active" : ""), onclick: () => moreSheet(rest) },
          icon("lainnya"), h("span", {}, "Lainnya")));
      bottom.style.gridTemplateColumns = `repeat(${main.length + 1}, minmax(0, 1fr))`;
    }

    document.body.classList.add("has-shell");
    if (bottom) document.body.classList.add("has-bottom");
    document.body.prepend(sidebar, mtop);
    if (bottom) document.body.append(bottom);

    me().then((u) => {
      name.textContent = u.name;
      avatar.textContent = (u.name || "?").trim().charAt(0).toUpperCase();
    }).catch(() => {});
    Queue.start();
  }

  function moreSheet(rest) {
    const dlg = h("dialog", { class: "sheet" });
    const close = modal(dlg);
    dlg.append(
      h("div", { class: "sheet-grip", "aria-hidden": "true" }),
      h("nav", { class: "sheet-list", "aria-label": "Menu lainnya" },
        rest.map((it) => navLink(it, "sheet-item")),
        h("button", { type: "button", class: "sheet-item", onclick: () => Sound.toggle() }, icon("bell"), h("span", {}, "Nyalakan/matikan bunyi")),
        typeof Printer !== "undefined" ? h("button", { type: "button", class: "sheet-item", onclick: () => Printer.connect().catch((e) => e.name !== "NotFoundError" && toast(e.message, "error")) }, icon("bluetooth"), h("span", {}, "Hubungkan printer Bluetooth")) : null,
        h("button", { type: "button", class: "sheet-item danger", onclick: logout }, icon("keluar"), h("span", {}, "Keluar"))),
    );
    dlg.addEventListener("click", (e) => { if (e.target === dlg) close(); });
  }

  // thumb: foto menu bila ada; bila tidak, ikon garis sesuai jenis kategori.
  function thumb(menu, kind, cls = "thumb") {
    if (menu && menu.image_url) {
      return h("span", { class: cls + " has-photo" }, h("img", { src: menu.image_url, alt: "", loading: "lazy" }));
    }
    return h("span", { class: cls }, icon(kind || "makanan", "thumb-icon"));
  }

  document.addEventListener("DOMContentLoaded", () => {
    const role = document.body.dataset.role;
    if (role === "kasir") buildShell("kasir");
    else if (role === "auto") me().then((u) => buildShell(u.role)).catch(() => {});

    Icons.hydrate();
    document.body.prepend(banner);
    document.body.append(toastWrap);
    setOnline(navigator.onLine);
  });

  return {
    rp, jam, noPesanan, tanggal, tglSingkat, tanggalJam, today, addDays, greeting,
    $, h, fill, icon, api, ApiError, upload, toast, modal, dialogHead, confirm, form, logout, me, poll, thumb,
    ready, Sound, Queue, queueWidget, clock,
  };
})();
