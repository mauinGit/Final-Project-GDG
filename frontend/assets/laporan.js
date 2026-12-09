"use strict";

/* Laporan: riwayat transaksi + rekap pemasukan per metode pembayaran (Tunai, QRIS, Grab). */
document.addEventListener("DOMContentLoaded", () => {
  const { $, h, api, rp, icon, today, noPesanan, tglSingkat, jam, toast } = App;
  const PAGE = 30;
  const STATUS = [["", "Semua"], ["done", "Selesai"], ["pending", "Menunggu"], ["cooking", "Dimasak"], ["cancelled", "Dibatalkan"]];

  let status = "";
  let page = 1;
  let rows = [];

  $("#from").value = today();
  $("#to").value = today();
  $("#from").max = today();
  $("#to").max = today();

  $("#statusChips").replaceChildren(...STATUS.map(([v, label]) =>
    h("button", { type: "button", class: "chip", "aria-pressed": String(v === status), onclick: () => { status = v; paintChips(); loadTx(true); } }, label)));
  function paintChips() {
    [...$("#statusChips").children].forEach((b, i) => b.setAttribute("aria-pressed", String(STATUS[i][0] === status)));
  }

  const range = () => {
    let f = $("#from").value || today();
    let t = $("#to").value || f;
    if (t < f) [f, t] = [t, f];
    return [f, t];
  };

  const stat = (cls, ic, k, v) =>
    h("div", { class: "stat " + cls }, h("span", { class: "s-icon" }, icon(ic)),
      h("div", { class: "s-text" }, h("div", { class: "k" }, k), h("div", { class: "v num" }, v)));

  async function loadSummary() {
    const [f, t] = range();
    $("#exportBtn").href = `/api/reports/range/export?from=${f}&to=${t}`;
    try {
      const r = await api(`/api/reports/range?from=${f}&to=${t}`);
      const s = r.total;
      $("#stats").replaceChildren(
        stat("income", "cash", "Total pemasukan", rp(s.income)),
        stat("expense", "pengeluaran", "Total pengeluaran", rp(s.expenses)),
        stat(s.profit < 0 ? "profit loss" : "profit", "laporan", s.profit < 0 ? "Rugi" : "Laba", rp(Math.abs(s.profit))),
      );
      $("#payStats").replaceChildren(
        stat("cash", "cash", "Tunai", rp(s.income_cash)),
        stat("qris", "qris", "QRIS", rp(s.income_qris)),
        stat("grab", "grab", "Grab", rp(s.income_grab)),
      );
    } catch (e) {
      toast(e.message, "error");
    }
  }

  const PAY_BADGE = { cash: ["badge-cash", "Tunai"], qris: ["badge-qris", "QRIS"], grab: ["badge-grab", "Grab"], non_cash: ["", "Non-tunai"] };

  let seq = 0; // hanya jawaban permintaan terakhir yang dipakai (ketikan cepat tidak saling menimpa)
  async function loadTx(reset) {
    const my = ++seq;
    if (reset) page = 1;
    const [f, t] = range();
    const q = $("#q").value.trim();
    const params = new URLSearchParams({ from: f, to: t, page, limit: PAGE });
    if (status) params.set("status", status);
    if (q) params.set("q", q);
    try {
      const res = await api("/api/orders?" + params);
      if (my !== seq) return;
      rows = reset ? (res.data || []) : rows.concat(res.data || []);
      $("#txCount").textContent = "(" + res.meta.total_items + ")";
      $("#moreBtn").classList.toggle("hidden", page >= res.meta.total_pages);
      renderTx();
    } catch (e) {
      $("#txTable").replaceChildren(h("p", { class: "empty-state" }, e.message));
    }
  }

  function renderTx() {
    if (!rows.length) {
      const q = $("#q").value.trim();
      $("#txTable").replaceChildren(h("p", { class: "empty-state" }, icon("receipt"), q
        ? "Tidak ada transaksi yang cocok dengan “" + q + "” pada rentang ini. Coba nomor pesanan, nomor meja (mis. 7 atau Meja 7), nama pelanggan, kode Grab, atau nama menu."
        : "Belum ada transaksi pada rentang ini."));
      return;
    }
    const multiDay = range()[0] !== range()[1];
    $("#txTable").replaceChildren(h("table", { class: "data" },
      h("thead", {}, h("tr", {},
        h("th", {}, "No"), h("th", {}, "Waktu"), h("th", {}, "Pelanggan"), h("th", {}, "Bayar"),
        h("th", {}, "Status"), h("th", { class: "num" }, "Total"), h("th", { class: "num" }, "Aksi"))),
      h("tbody", {}, rows.map((o) => {
        const [cls, label] = PAY_BADGE[o.payment_method] || ["", o.payment_method];
        const actions = [h("button", { type: "button", class: "icon-btn", title: "Lihat struk", "aria-label": "Struk " + noPesanan(o.queue_number), onclick: () => Receipt.preview(o) }, icon("receipt"))];
        if (o.status === "pending") {
          actions.unshift(
            h("a", { class: "btn icon-btn", href: "/kasir?edit=" + o.id, title: "Ubah", "aria-label": "Ubah " + noPesanan(o.queue_number) }, icon("edit")),
            h("button", { type: "button", class: "icon-btn", title: "Batalkan", "aria-label": "Batalkan " + noPesanan(o.queue_number), onclick: async () => { if (await Orders.cancelDialog(o)) { loadTx(true); loadSummary(); } } }, icon("close")));
        }
        return h("tr", {},
          h("td", { class: "strong num" }, noPesanan(o.queue_number)),
          h("td", {}, jam(o.confirmed_at || o.created_at), multiDay ? h("span", { class: "sub" }, tglSingkat(o.order_date)) : null),
          h("td", {}, h("span", { class: "strong" }, Orders.who(o)), h("span", { class: "sub" }, (o.items || []).map((it) => it.quantity + "× " + it.menu_name).join(", "))),
          h("td", {}, h("span", { class: "badge " + cls }, label)),
          h("td", {}, Orders.statusBadge(o)),
          h("td", { class: "num money" + (o.status === "cancelled" ? " neg" : "") }, rp(o.total)),
          h("td", {}, h("div", { class: "row-actions" }, actions)));
      })),
    ));
  }

  function reload() {
    loadSummary();
    loadTx(true);
  }

  $("#filterForm").addEventListener("submit", (e) => { e.preventDefault(); reload(); });
  $("#moreBtn").addEventListener("click", () => { page++; loadTx(false); });
  let timer = null;
  $("#q").addEventListener("input", () => { clearTimeout(timer); timer = setTimeout(() => loadTx(true), 300); });

  Promise.all([loadSummary(), loadTx(true)]).finally(App.ready);
});
