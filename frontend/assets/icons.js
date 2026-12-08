/* Ikon garis SVG buatan sendiri (tanpa emoji, tanpa pustaka luar), dibangun lewat DOM
   agar lolos Content-Security-Policy. Icons.get("dapur") → <svg>. Warna mengikuti teks. */
"use strict";

const Icons = (() => {
  const NS = "http://www.w3.org/2000/svg";

  // Ikon 24×24: daftar atribut "d" untuk <path>.
  const LINE = {
    pos: ["M4 5h2l2.2 10.2a1 1 0 0 0 1 .8h8.6a1 1 0 0 0 1-.8L20 8H7", "M10 20.5h.01", "M17 20.5h.01"],
    dashboard: ["M4 4h7v7H4z", "M13 4h7v4h-7z", "M13 10h7v10h-7z", "M4 13h7v7H4z"],
    dapur: ["M12 3c1.2 3.2 5 5.2 5 10a5 5 0 0 1-10 0c0-2.2 1-3.8 2.2-4.8.2 2 1 3 2.2 3.2-.4-3.2.2-5.8.6-8.4z"],
    laporan: ["M6 3h9l4 4v14H6z", "M14 3v5h5", "M9 17v-3", "M12 17v-5", "M15 17v-2"],
    pengeluaran: ["M4 7.5h15a1 1 0 0 1 1 1V19a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7.5z", "M4 7.5V6a2 2 0 0 1 2-2h10.5", "M16 14h1.5"],
    menu: ["M7 3v6a2 2 0 0 0 4 0V3", "M9 11v10", "M17 21V3c-2.2 1.6-3 4.4-3 8h3"],
    akun: ["M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8z", "M4.5 20.5a7.5 7.5 0 0 1 15 0"],
    keluar: ["M14 4h4a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-4", "M9.5 16.5 5 12l4.5-4.5", "M5 12h10"],
    lainnya: ["M5 12h.01", "M12 12h.01", "M19 12h.01"],
    bell: ["M6 16.5V11a6 6 0 0 1 12 0v5.5l1.5 1.5h-15z", "M10 21h4"],
    "bell-off": ["M6 16.5V11a6 6 0 0 1 9.5-4.9", "M18 11v5.5l1.5 1.5H8", "M10 21h4", "M4 4l16 16"],
    search: ["M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14z", "M20 20l-4-4"],
    plus: ["M12 5v14", "M5 12h14"],
    minus: ["M5 12h14"],
    printer: ["M7 9V3.5h10V9", "M7 17H5a2 2 0 0 1-2-2v-4a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v4a2 2 0 0 1-2 2h-2", "M7 14h10v6.5H7z"],
    bluetooth: ["M7 7l10 10-5 4V3l5 4L7 17"],
    edit: ["M4 20h4L19 9l-4-4L4 16v4z", "M13.5 6.5l4 4"],
    trash: ["M4 7h16", "M9.5 7V4.5h5V7", "M6.5 7l1 13h9l1-13", "M10 11v5", "M14 11v5"],
    close: ["M6 6l12 12", "M18 6 6 18"],
    undo: ["M9 14 4 9l5-5", "M4 9h10.5a5.5 5.5 0 0 1 0 11H11"],
    check: ["M5 12.5l4.5 4.5L19 7.5"],
    download: ["M12 4v11", "M7 10.5l5 5 5-5", "M5 20h14"],
    up: ["M12 19V5", "M6 11l6-6 6 6"],
    down: ["M12 5v14", "M6 13l6 6 6-6"],
    camera: ["M4 8h3.5L9 5.5h6L16.5 8H20v11H4z", "M12 16.5a3.2 3.2 0 1 0 0-6.4 3.2 3.2 0 0 0 0 6.4z"],
    bag: ["M6 8h12l1 12H5L6 8z", "M9 8a3 3 0 0 1 6 0"],
    table: ["M3 9h18", "M5 9v11", "M19 9v11", "M8 9V5h8v4"],
    grab: ["M5 17a2 2 0 1 0 4 0 2 2 0 0 0-4 0z", "M15 17a2 2 0 1 0 4 0 2 2 0 0 0-4 0z", "M9 17h6", "M19 17v-4l-3-5h-3v9", "M5 17v-5h8"],
    cash: ["M3 7h18v10H3z", "M12 14.5a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5z", "M6 10v4", "M18 10v4"],
    qris: ["M4 4h6v6H4z", "M14 4h6v6h-6z", "M4 14h6v6H4z", "M14 14h2v2h-2z", "M18 18h2v2h-2z", "M18 14h2", "M14 18v2"],
    receipt: ["M6 3h12v18l-3-2-3 2-3-2-3 2z", "M9 8h6", "M9 12h6"],
    eye: ["M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z", "M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z"],
    user: ["M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8z", "M4.5 20.5a7.5 7.5 0 0 1 15 0"],
    lock: ["M6 11h12v9H6z", "M8.5 11V8a3.5 3.5 0 0 1 7 0v3"],
    arrow: ["M5 12h14", "M13 6l6 6-6 6"],
    clock: ["M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z", "M12 7.5V12l3 2"],
    calendar: ["M4 6h16v14H4z", "M4 10h16", "M8 3v4", "M16 3v4"],
    // Jenis menu tanpa foto: ikon garis polos, tidak berwarna-warni.
    makanan: ["M3.5 12h17", "M4.5 12a7.5 7.5 0 0 0 15 0", "M9 20h6", "M9 8.5c0-1.5 1-2 1-3.5", "M13 8.5c0-1.5 1-2 1-3.5"],
    minuman: ["M6.5 7h11l-1.3 13a1 1 0 0 1-1 .9H8.8a1 1 0 0 1-1-.9z", "M6 7h12", "M12.5 7l1.5-4h3", "M7.3 12h9.4"],
    snack: ["M6.5 10h11L16 21H8z", "M8 10l-.8-6", "M10.7 10l-.2-7", "M13.3 10l.2-7", "M16 10l.8-6"],
  };

  function el(tag, attrs) {
    const n = document.createElementNS(NS, tag);
    for (const [k, v] of Object.entries(attrs)) n.setAttribute(k, v);
    return n;
  }

  function get(name, cls = "icon") {
    const svg = el("svg", {
      viewBox: "0 0 24 24", class: cls, "aria-hidden": "true", focusable: "false",
      fill: "none", stroke: "currentColor", "stroke-width": name === "lainnya" ? "3" : "1.8",
      "stroke-linecap": "round", "stroke-linejoin": "round",
    });
    for (const d of LINE[name] || []) svg.append(el("path", { d }));
    return svg;
  }

  // Ganti setiap <i data-icon="nama"> di HTML dengan SVG-nya.
  function hydrate(root = document) {
    for (const i of root.querySelectorAll("i[data-icon]")) i.replaceWith(get(i.dataset.icon, i.className || "icon"));
  }

  return { get, hydrate };
})();
