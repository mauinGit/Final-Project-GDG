/* Kasir Kedai Mang Robin — fungsi bersama untuk semua halaman. */
"use strict";

const App = (() => {
  /* ---------------- format ---------------- */

  // Format Rupiah sesuai PRD: Rp25.000
  const rp = (n) => "Rp" + Math.round(n || 0).toLocaleString("id-ID");

  const jam = (iso) =>
    new Date(iso).toLocaleTimeString("id-ID", { hour: "2-digit", minute: "2-digit", timeZone: "Asia/Jakarta" });

  const noPesanan = (n) => "#" + String(n).padStart(3, "0");

  // tanggal panjang, misal "Senin, 7 Desember 2026".
  const tanggal = (d) =>
    new Date(d).toLocaleDateString("id-ID", { weekday: "long", day: "numeric", month: "long", year: "numeric", timeZone: "Asia/Jakarta" });

  const tanggalJam = (iso) =>
    new Date(iso).toLocaleString("id-ID", {
      day: "2-digit", month: "2-digit", year: "numeric", hour: "2-digit", minute: "2-digit", timeZone: "Asia/Jakarta",
    });

  // today mengembalikan tanggal hari ini (WIB) dalam format YYYY-MM-DD.
  const today = () => new Date().toLocaleDateString("en-CA", { timeZone: "Asia/Jakarta" });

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

  function toast(message, kind = "") {
    const t = h("div", { class: "toast" + (kind ? " toast-" + kind : "") }, message);
    toastWrap.append(t);
    setTimeout(() => t.remove(), kind === "error" ? 5000 : 3000);
  }

  /* ---------------- dialog ---------------- */

  // confirm menampilkan pertanyaan Ya/Batal. Mengembalikan Promise<boolean>.
  function confirm(title, message, { yes = "Ya", danger = false } = {}) {
    return new Promise((resolve) => {
      const dlg = h("dialog", {},
        h("h2", {}, title),
        message ? h("p", {}, message) : null,
        h("div", { class: "dialog-actions" },
          h("button", { type: "button", class: "btn-light", onclick: () => close(false) }, "Batal"),
          h("button", { type: "button", class: danger ? "btn-danger" : "", onclick: () => close(true) }, yes),
        ),
      );
      function close(v) {
        dlg.close();
        dlg.remove();
        resolve(v);
      }
      dlg.addEventListener("cancel", (e) => { e.preventDefault(); close(false); });
      document.body.append(dlg);
      dlg.showModal();
    });
  }

  // form menampilkan dialog isian. fields: [{name, label, type, value, hint, options, required}].
  // onSubmit(values) boleh melempar error; pesannya ditampilkan di dialog.
  function form({ title, fields, submit = "Simpan", onSubmit }) {
    return new Promise((resolve) => {
      const inputs = {};
      const err = h("p", { class: "error-text", role: "alert" });
      const saveBtn = h("button", { type: "submit" }, submit);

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
        h("h2", {}, title), body, err,
        h("div", { class: "dialog-actions" },
          h("button", { type: "button", class: "btn-light", onclick: () => close(null) }, "Batal"),
          saveBtn,
        ),
      );
      const dlg = h("dialog", {}, frm);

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

      function close(v) {
        dlg.close();
        dlg.remove();
        resolve(v);
      }
      dlg.addEventListener("cancel", (e) => { e.preventDefault(); close(null); });
      document.body.append(dlg);
      dlg.showModal();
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
  }

  /* ---------------- kerangka: sidebar (laptop) & bottom bar (HP) ---------------- */

  // [href, label, ikon, label pendek untuk bottom bar]
  const KASIR_NAV = [
    ["/kasir", "Pesanan Baru", "pos", "Kasir"],
    ["/dapur", "Antrean Dapur", "dapur", "Dapur"],
    ["/kasir/riwayat", "Riwayat", "riwayat", "Riwayat"],
    ["/kasir/laporan", "Laporan", "laporan", "Laporan"],
    ["/kasir/pengeluaran", "Pengeluaran", "pengeluaran", "Pengeluaran"],
    ["/kasir/menu", "Kelola Menu", "menu", "Menu"],
    ["/kasir/akun", "Akun", "akun", "Akun"],
  ];
  const KOKI_NAV = [["/dapur", "Antrean Dapur", "dapur", "Dapur"]];
  const BOTTOM_COUNT = 4; // sisanya masuk "Lainnya"

  const icon = (name, cls) => Icons.get(name, cls);
  const ROLE_LABEL = { kasir: "Kasir", koki: "Koki" };

  function logoMark(cls = "logo") {
    return h("span", { class: cls }, icon("logo", "logo-art"));
  }

  function navLink([href, label, ic], cls) {
    return h("a", { href, class: cls, "aria-current": location.pathname === href ? "page" : null },
      icon(ic), h("span", {}, label));
  }

  function buildShell(role) {
    const items = role === "koki" ? KOKI_NAV : KASIR_NAV;
    const home = items[0][0];

    const avatar = h("span", { class: "avatar", "aria-hidden": "true" }, "?");
    const name = h("span", { class: "user-name" }, "…");
    const logoutBtn = h("button", { type: "button", class: "icon-btn", "aria-label": "Keluar", title: "Keluar", onclick: logout }, icon("keluar"));

    const sidebar = h("aside", { class: "sidebar" },
      h("a", { class: "brand", href: home }, logoMark(),
        h("span", { class: "brand-text" }, h("b", {}, "Mang Robin"), h("small", {}, "Kedai · Indralaya"))),
      h("nav", { class: "side-nav", "aria-label": "Menu utama" }, items.map((it) => navLink(it, "nav-item"))),
      h("div", { class: "side-foot" },
        h("div", { class: "user" }, avatar, h("span", { class: "user-text" }, name, h("small", {}, ROLE_LABEL[role] || ""))),
        logoutBtn),
    );

    // HP: judul di atas, navigasi di bawah agar mudah dijangkau jempol.
    const pageTitle = (document.querySelector("main h1") || {}).textContent || "";
    const mtop = h("header", { class: "mtop" },
      h("a", { class: "brand", href: home, "aria-label": "Beranda" }, logoMark("logo logo-sm")),
      h("span", { class: "mtop-title" }, pageTitle),
      h("button", { type: "button", class: "icon-btn", "aria-label": "Keluar", onclick: logout }, icon("keluar")),
    );

    let bottom = null;
    if (items.length > 1) {
      const main = items.slice(0, BOTTOM_COUNT);
      const rest = items.slice(BOTTOM_COUNT);
      const restActive = rest.some(([href]) => href === location.pathname);
      bottom = h("nav", { class: "bottom-nav", "aria-label": "Menu utama" },
        main.map(([href, , ic, short]) => navLink([href, short, ic], "tab")),
        h("button", { type: "button", class: "tab" + (restActive ? " is-active" : ""), onclick: () => moreSheet(rest) },
          icon("lainnya"), h("span", {}, "Lainnya")));
    }

    document.body.classList.add("has-shell");
    if (bottom) document.body.classList.add("has-bottom");
    document.body.prepend(sidebar, mtop);
    if (bottom) document.body.append(bottom);

    me().then((u) => {
      name.textContent = u.name;
      avatar.textContent = (u.name || "?").trim().charAt(0).toUpperCase();
    }).catch(() => {});
  }

  function moreSheet(rest) {
    const dlg = h("dialog", { class: "sheet" },
      h("div", { class: "sheet-grip", "aria-hidden": "true" }),
      h("nav", { class: "sheet-list", "aria-label": "Menu lainnya" },
        rest.map((it) => navLink(it, "sheet-item")),
        h("button", { type: "button", class: "sheet-item danger", onclick: logout }, icon("keluar"), h("span", {}, "Keluar"))),
    );
    const close = () => { dlg.close(); dlg.remove(); };
    dlg.addEventListener("click", (e) => { if (e.target === dlg) close(); });
    dlg.addEventListener("cancel", (e) => { e.preventDefault(); close(); });
    document.body.append(dlg);
    dlg.showModal();
  }

  // thumb: foto menu bila ada, bila tidak ilustrasi sesuai jenis kategori.
  function thumb(menu, kind, cls = "thumb") {
    if (menu && menu.image_url) {
      return h("span", { class: cls + " has-photo" }, h("img", { src: menu.image_url, alt: "", loading: "lazy" }));
    }
    return h("span", { class: cls + " art-" + (kind || "makanan") }, icon(kind || "makanan", "art"));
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

  return { rp, jam, noPesanan, tanggal, tanggalJam, today, $, h, api, ApiError, toast, confirm, form, logout, me, poll, icon, thumb, upload };
})();
