"use strict";

/* Riwayat dapur: pesanan per tanggal (tanpa nominal uang). Bisa dibuka koki dan kasir. */
document.addEventListener("DOMContentLoaded", () => {
  const { $, h, api, jam, icon, today, toast } = App;
  const LIMIT = 24;
  const STATUS = [["done", "Selesai"], ["cancelled", "Dibatalkan"], ["", "Semua"]];
  let status = "done";
  let page = 1;
  let timer = null;

  $("#date").value = today();
  $("#date").max = today();

  $("#statusChips").replaceChildren(...STATUS.map(([v, label]) =>
    h("button", { type: "button", class: "chip", "aria-pressed": String(v === status), onclick: () => { status = v; paintChips(); load(); } }, label)));
  const paintChips = () =>
    [...$("#statusChips").children].forEach((b, i) => b.setAttribute("aria-pressed", String(STATUS[i][0] === status)));

  const minutes = (a, b) => Math.max(0, Math.round((new Date(b) - new Date(a)) / 60000));

  // Waktu proses: kapan mulai dimasak, kapan selesai, dan berapa lama.
  function timeline(o) {
    if (o.status === "done" && o.cooking_at && o.done_at) {
      return h("div", { class: "oc-timeline" }, icon("clock"),
        "Masak " + jam(o.cooking_at) + " · Selesai " + jam(o.done_at) + " · " + minutes(o.cooking_at, o.done_at) + " menit" +
        (o.picked_up_at ? " · Diambil " + jam(o.picked_up_at) : ""));
    }
    return null;
  }

  const stat = (cls, ic, k, v, d) =>
    h("div", { class: "stat " + cls }, h("span", { class: "s-icon" }, icon(ic)),
      h("span", { class: "s-text" }, h("div", { class: "k" }, k), h("div", { class: "v num" }, v), d ? h("div", { class: "d" }, d) : null));

  async function loadStats(date) {
    try {
      const done = [];
      for (let p = 1; p <= 5; p++) {
        const r = await api(`/api/orders?status=done&date=${date}&limit=100&page=${p}`);
        done.push(...(r.data || []));
        if (p >= r.meta.total_pages) break;
      }
      const cancelled = await api(`/api/orders?status=cancelled&date=${date}&limit=1`);
      const portions = done.reduce((n, o) => n + (o.items || []).reduce((m, it) => m + it.quantity, 0), 0);
      const times = done.filter((o) => o.cooking_at && o.done_at).map((o) => minutes(o.cooking_at, o.done_at));
      const avg = times.length ? Math.round(times.reduce((a, b) => a + b, 0) / times.length) : 0;
      $("#stats").replaceChildren(
        stat("income", "check", "Selesai dimasak", done.length, "pesanan"),
        stat("profit", "makanan", "Porsi dimasak", portions, "item"),
        stat("", "clock", "Rata-rata masak", times.length ? avg + " menit" : "–", "dari mulai sampai selesai"),
        stat("expense", "close", "Dibatalkan", cancelled.meta.total_items, "pesanan"));
    } catch (e) {
      $("#stats").replaceChildren();
    }
  }

  let seq = 0; // hanya jawaban permintaan terakhir yang dipakai
  async function load(more = false) {
    const my = ++seq;
    page = more ? page + 1 : 1;
    const date = $("#date").value || today();
    const q = $("#q").value.trim();
    const params = new URLSearchParams({ date, page, limit: LIMIT });
    if (status) params.set("status", status);
    if (q) params.set("q", q);
    if (!more) loadStats(date);
    try {
      const r = await api("/api/orders?" + params);
      if (my !== seq) return;
      const cards = (r.data || []).map((o) => Orders.card(o, [], timeline(o)));
      if (!more) {
        $("#list").replaceChildren(...(cards.length ? cards : [h("p", { class: "empty-state" },
          q ? "Tidak ada pesanan yang cocok dengan “" + q + "”." : "Belum ada pesanan di tanggal ini.")]));
      } else {
        $("#list").append(...cards);
      }
      $("#count").textContent = "(" + r.meta.total_items + ")";
      $("#moreBtn").classList.toggle("hidden", r.meta.page >= r.meta.total_pages);
    } catch (e) {
      toast(e.message, "error");
    }
    App.ready();
  }

  $("#date").addEventListener("change", () => load());
  $("#q").addEventListener("input", () => { clearTimeout(timer); timer = setTimeout(load, 300); });
  $("#moreBtn").addEventListener("click", () => load(true));
  load();
});
