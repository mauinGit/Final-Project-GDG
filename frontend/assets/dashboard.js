"use strict";

document.addEventListener("DOMContentLoaded", () => {
  const { $, h, api, rp, icon, today, addDays, tanggal } = App;
  const NS = "http://www.w3.org/2000/svg";
  const DAYS = 14;

  const stat = (cls, ic, k, v, d) =>
    h("div", { class: "stat " + cls },
      h("span", { class: "s-icon" }, icon(ic)),
      h("div", { class: "s-text" }, h("div", { class: "k" }, k), h("div", { class: "v num" }, v), d ? h("div", { class: "d" }, d) : null));

  function compare(now, before) {
    if (!before) return now ? "Belum ada data kemarin" : "";
    const pct = Math.round(((now - before) / before) * 100);
    return (pct >= 0 ? "Naik " : "Turun ") + Math.abs(pct) + "% dari kemarin";
  }

  async function load() {
    try {
      const t = today();
      const [range, daily] = await Promise.all([
        api(`/api/reports/range?from=${addDays(t, -(DAYS - 1))}&to=${t}`),
        api("/api/reports/daily?date=" + t),
      ]);
      const days = range.days;
      const d = days[days.length - 1] || daily;
      const y = days[days.length - 2];
      $("#dashSub").textContent = "Ringkasan " + tanggal(t + "T12:00:00+07:00");

      $("#stats").replaceChildren(
        stat("income", "cash", "Pemasukan hari ini", rp(d.income), compare(d.income, y && y.income)),
        stat("expense", "pengeluaran", "Pengeluaran hari ini", rp(d.expenses)),
        stat(d.profit < 0 ? "profit loss" : "profit", "laporan", d.profit < 0 ? "Rugi hari ini" : "Laba hari ini", rp(Math.abs(d.profit))),
        stat("orders", "receipt", "Jumlah pesanan", d.total_orders, compare(d.total_orders, y && y.total_orders)),
      );
      $("#payStats").replaceChildren(
        stat("cash", "cash", "Tunai", rp(d.income_cash)),
        stat("qris", "qris", "QRIS", rp(d.income_qris)),
        stat("grab", "grab", "Grab", rp(d.income_grab)),
      );
      $("#chart").replaceChildren(chart(days));
      renderTop(daily.top_items || []);
    } catch (e) {
      $("#stats").replaceChildren(h("p", { class: "empty-state" }, e.message));
    }
    App.ready();
  }

  function svg(tag, attrs, ...kids) {
    const n = document.createElementNS(NS, tag);
    for (const [k, v] of Object.entries(attrs)) n.setAttribute(k, v);
    kids.forEach((k) => n.append(k));
    return n;
  }

  const short = (n) => (n >= 1e6 ? (n / 1e6).toLocaleString("id-ID", { maximumFractionDigits: 1 }) + " jt" : n >= 1e3 ? Math.round(n / 1e3) + " rb" : String(n));

  // chart: garis pemasukan dan pengeluaran 14 hari terakhir.
  function chart(days) {
    const W = 640, H = 240, L = 48, R = 10, T = 10, B = 28;
    const max = Math.max(1, ...days.map((d) => Math.max(d.income, d.expenses)));
    const step = Math.pow(10, Math.floor(Math.log10(max)));
    const top = Math.ceil(max / step) * step;
    const x = (i) => L + (i * (W - L - R)) / Math.max(1, days.length - 1);
    const yv = (v) => T + (H - T - B) * (1 - v / top);
    const g = svg("svg", { viewBox: `0 0 ${W} ${H}`, class: "chart", role: "img", "aria-label": "Grafik pemasukan dan pengeluaran 14 hari terakhir" });
    for (let i = 0; i <= 4; i++) {
      const v = (top * i) / 4;
      g.append(svg("line", { x1: L, x2: W - R, y1: yv(v), y2: yv(v), class: "grid-line" }));
      const t = svg("text", { x: L - 8, y: yv(v) + 4, "text-anchor": "end", class: "axis" });
      t.textContent = short(v);
      g.append(t);
    }
    days.forEach((d, i) => {
      if (i % 2 && i !== days.length - 1) return;
      const t = svg("text", { x: x(i), y: H - 8, "text-anchor": "middle", class: "axis" });
      t.textContent = d.date.slice(8, 10) + "/" + d.date.slice(5, 7);
      g.append(t);
    });
    const path = (key) => days.map((d, i) => (i ? "L" : "M") + x(i).toFixed(1) + " " + yv(d[key]).toFixed(1)).join(" ");
    g.append(svg("path", { d: path("expenses"), class: "l-expense" }), svg("path", { d: path("income"), class: "l-income" }));
    return g;
  }

  function renderTop(items) {
    if (!items.length) {
      $("#topList").replaceChildren(h("p", { class: "empty-state" }, "Belum ada penjualan hari ini."));
      return;
    }
    $("#topList").replaceChildren(h("ol", { class: "top-list" }, items.map((it, i) =>
      h("li", {},
        h("span", { class: "rank num" }, i + 1),
        h("span", { class: "tl-name" }, it.menu_name, it.variant_name ? h("span", { class: "muted" }, " · " + it.variant_name) : null),
        h("span", { class: "tl-qty num" }, it.quantity_sold + " porsi")))));
  }

  load();
  setInterval(() => { if (!document.hidden) load(); }, 60000);
});
