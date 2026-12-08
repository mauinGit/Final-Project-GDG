/* Ikon SVG buatan sendiri (tanpa emoji, tanpa pustaka luar), dibangun lewat DOM
   agar lolos Content-Security-Policy. Icons.get("dapur") → <svg>. */
"use strict";

const Icons = (() => {
  const NS = "http://www.w3.org/2000/svg";

  // Ikon garis 24×24: daftar atribut "d" untuk <path>.
  const LINE = {
    pos: ["M6 8h12l1 12H5L6 8z", "M9 8a3 3 0 0 1 6 0", "M9.5 13h5"],
    dapur: ["M12 3c1.2 3.2 5 5.2 5 10a5 5 0 0 1-10 0c0-2.2 1-3.8 2.2-4.8.2 2 1 3 2.2 3.2-.4-3.2.2-5.8.6-8.4z"],
    riwayat: ["M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z", "M12 7.5V12l3 2"],
    pengeluaran: ["M4 7.5h15a1 1 0 0 1 1 1V19a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7.5z", "M4 7.5V6a2 2 0 0 1 2-2h10.5", "M16 14h1.5"],
    laporan: ["M4 20h16", "M7 16v-4", "M12 16V8", "M17 16v-6"],
    menu: ["M7 3v6a2 2 0 0 0 4 0V3", "M9 11v10", "M17 21V3c-2.2 1.6-3 4.4-3 8h3"],
    akun: ["M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8z", "M4.5 20.5a7.5 7.5 0 0 1 15 0"],
    keluar: ["M14 4h4a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-4", "M9.5 16.5 5 12l4.5-4.5", "M5 12h10"],
    lainnya: ["M5 12h.01", "M12 12h.01", "M19 12h.01"],
    bell: ["M6 16.5V11a6 6 0 0 1 12 0v5.5l1.5 1.5h-15z", "M10 21h4"],
    search: ["M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14z", "M20 20l-4-4"],
    plus: ["M12 5v14", "M5 12h14"],
    minus: ["M5 12h14"],
    printer: ["M7 9V3.5h10V9", "M7 17H5a2 2 0 0 1-2-2v-4a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v4a2 2 0 0 1-2 2h-2", "M7 14h10v6.5H7z"],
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
    store: ["M4 10v10h16V10", "M3 10l2-6h14l2 6", "M3 10a3 3 0 0 0 6 0 3 3 0 0 0 6 0 3 3 0 0 0 6 0", "M10 20v-5h4v5"],
    grab: ["M5 17a2 2 0 1 0 4 0 2 2 0 0 0-4 0z", "M15 17a2 2 0 1 0 4 0 2 2 0 0 0-4 0z", "M9 17h6", "M19 17v-4l-3-5h-3v9", "M5 17v-5h8"],
    calendar: ["M4 6h16v14H4z", "M4 10h16", "M8 3v4", "M16 3v4"],
  };

  // Ilustrasi berwarna 64×64 untuk menu tanpa foto: [tag, atribut].
  const ART = {
    // Ayam goreng (paha) — untuk kategori makanan.
    makanan: [
      ["path", { d: "M31 35 13.5 52.5", stroke: "#f3ead9", "stroke-width": "6.5", "stroke-linecap": "round" }],
      ["path", { d: "M31 35 13.5 52.5", stroke: "#fffaf1", "stroke-width": "2.5", "stroke-linecap": "round", opacity: ".8" }],
      ["circle", { cx: "9.5", cy: "51", r: "5", fill: "#fbf6ec", stroke: "#d8c6a8", "stroke-width": "1.5" }],
      ["circle", { cx: "15", cy: "56.5", r: "5", fill: "#fbf6ec", stroke: "#d8c6a8", "stroke-width": "1.5" }],
      ["path", { d: "M27.5 40C20.5 34.5 20.5 23.5 27.5 15.5 35 7.5 48 5.5 55 12.5S59 31.5 51 38.5C43.5 44.5 34 45.5 27.5 40z", fill: "#b45309" }],
      ["path", { d: "M29 37.5c-5.5-4.5-5-13 1-19.5 6-6.5 16.5-8.5 22-3.5s3.5 14.5-3 20.5c-6 5.5-14.5 6.5-20 2.5z", fill: "#e07b12" }],
      ["circle", { cx: "26", cy: "22", r: "2.8", fill: "#e07b12" }],
      ["circle", { cx: "34", cy: "12", r: "3", fill: "#e07b12" }],
      ["circle", { cx: "46", cy: "8.5", r: "2.8", fill: "#e07b12" }],
      ["circle", { cx: "56", cy: "17", r: "2.8", fill: "#e07b12" }],
      ["circle", { cx: "55", cy: "30", r: "2.8", fill: "#e07b12" }],
      ["circle", { cx: "45", cy: "40.5", r: "3", fill: "#e07b12" }],
      ["path", { d: "M31 33c-2.5-3.5-2-9 2-13.5s10.5-6.5 14.5-4.5", fill: "none", stroke: "#f6a94a", "stroke-width": "3.5", "stroke-linecap": "round" }],
      ["circle", { cx: "40", cy: "26", r: "1.5", fill: "#9a4408" }],
      ["circle", { cx: "46", cy: "21", r: "1.3", fill: "#9a4408" }],
      ["circle", { cx: "37", cy: "33", r: "1.3", fill: "#9a4408" }],
      ["circle", { cx: "48", cy: "30", r: "1.2", fill: "#9a4408" }],
    ],
    // Botol — untuk kategori minuman.
    minuman: [
      ["rect", { x: "25", y: "4", width: "14", height: "7", rx: "2", fill: "#1e40af" }],
      ["path", { d: "M27 11h10v4.5c0 2.5 9 4.5 9 11.5V55a5 5 0 0 1-5 5H23a5 5 0 0 1-5-5V27c0-7 9-9 9-11.5z", fill: "#bfdbfe" }],
      ["path", { d: "M18 36h28v14H18z", fill: "#2563eb" }],
      ["path", { d: "M18 40h28", stroke: "#93c5fd", "stroke-width": "2" }],
      ["rect", { x: "22.5", y: "25", width: "3.5", height: "28", rx: "1.75", fill: "#ffffff", opacity: ".7" }],
    ],
    // Kentang goreng — untuk kategori snack.
    snack: [
      ["rect", { x: "19", y: "10", width: "5", height: "26", rx: "1.5", fill: "#fbbf24", transform: "rotate(-10 21 23)" }],
      ["rect", { x: "26", y: "6", width: "5", height: "28", rx: "1.5", fill: "#fcd34d" }],
      ["rect", { x: "33", y: "8", width: "5", height: "26", rx: "1.5", fill: "#fbbf24", transform: "rotate(8 35 21)" }],
      ["rect", { x: "40", y: "11", width: "5", height: "24", rx: "1.5", fill: "#fcd34d", transform: "rotate(16 42 23)" }],
      ["path", { d: "M13 28c12 6 26 6 38 0l-5 32H18z", fill: "#ef4444" }],
      ["path", { d: "M13 28c12 6 26 6 38 0", fill: "none", stroke: "#b91c1c", "stroke-width": "2" }],
      ["path", { d: "M27 45l5 5 5-5", fill: "none", stroke: "#ffffff", "stroke-width": "3", "stroke-linecap": "round", "stroke-linejoin": "round" }],
    ],
    // Logo kedai: mangkuk mengepul.
    logo: [
      ["path", { d: "M12 30h40c0 11-9 20-20 20S12 41 12 30z", fill: "#ffffff" }],
      ["path", { d: "M24 54h16", stroke: "#ffffff", "stroke-width": "4", "stroke-linecap": "round" }],
      ["path", { d: "M25 12c-3 3 3 5 0 9", fill: "none", stroke: "#bfdbfe", "stroke-width": "3", "stroke-linecap": "round" }],
      ["path", { d: "M32 9c-3 3 3 6 0 11", fill: "none", stroke: "#ffffff", "stroke-width": "3", "stroke-linecap": "round" }],
      ["path", { d: "M39 12c-3 3 3 5 0 9", fill: "none", stroke: "#bfdbfe", "stroke-width": "3", "stroke-linecap": "round" }],
      ["path", { d: "M18 30c0 6 4 11 10 13", fill: "none", stroke: "#93c5fd", "stroke-width": "2.5", "stroke-linecap": "round" }],
    ],
  };

  function el(tag, attrs) {
    const n = document.createElementNS(NS, tag);
    for (const [k, v] of Object.entries(attrs)) n.setAttribute(k, v);
    return n;
  }

  // get mengembalikan ikon garis (warna mengikuti teks) atau ilustrasi berwarna.
  function get(name, cls = "icon") {
    if (ART[name]) {
      const svg = el("svg", { viewBox: "0 0 64 64", class: cls, "aria-hidden": "true", focusable: "false" });
      for (const [tag, attrs] of ART[name]) svg.append(el(tag, attrs));
      return svg;
    }
    const svg = el("svg", {
      viewBox: "0 0 24 24", class: cls, "aria-hidden": "true", focusable: "false",
      fill: "none", stroke: "currentColor", "stroke-width": name === "lainnya" ? "3" : "2",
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
