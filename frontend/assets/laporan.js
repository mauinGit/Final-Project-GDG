"use strict";

document.addEventListener("DOMContentLoaded", () => {
  const { $, h, api, rp, today, tanggal } = App;
  let tab = "daily";

  const CATEGORIES = [["bahan_baku", "Bahan Baku"], ["operasional", "Operasional"], ["lainnya", "Lainnya"]];
  const thisMonth = () => today().slice(0, 7);

  $("#date").value = today();
  $("#date").max = today();
  $("#month").value = thisMonth();
  $("#month").max = thisMonth();

  const stat = (k, v, cls = "") => h("div", { class: "stat " + cls }, h("div", { class: "k" }, k), h("div", { class: "v num" }, v));
  const profitStat = (p) => stat(p < 0 ? "Rugi bersih" : "Laba bersih", rp(Math.abs(p)), p < 0 ? "neg" : "pos");
  const signed = (p) => h("span", { class: p < 0 ? "neg-text" : "pos-text" }, (p < 0 ? "−" : "") + rp(Math.abs(p)));

  function bulan(m) {
    return new Date(m + "-15T12:00:00+07:00").toLocaleDateString("id-ID", { month: "long", year: "numeric", timeZone: "Asia/Jakarta" });
  }

  function setTab(t) {
    tab = t;
    for (const b of document.querySelectorAll(".tabs button")) b.setAttribute("aria-pressed", String(b.dataset.tab === t));
    $("#dateField").classList.toggle("hidden", t !== "daily");
    $("#monthField").classList.toggle("hidden", t !== "monthly");
    $("#daysPanel").classList.toggle("hidden", t !== "monthly");
    load();
  }

  async function load() {
    try {
      if (tab === "daily") {
        const date = $("#date").value || today();
        $("#exportBtn").href = "/api/reports/daily/export?date=" + date;
        const r = await api("/api/reports/daily?date=" + date);
        $("#periodTitle").textContent = tanggal(date + "T12:00:00+07:00");
        render(r, r, r.cancelled_orders, r.expenses_by_category, r.top_items);
      } else {
        const month = $("#month").value || thisMonth();
        $("#exportBtn").href = "/api/reports/monthly/export?month=" + month;
        const r = await api("/api/reports/monthly?month=" + month);
        $("#periodTitle").textContent = bulan(month);
        render(r.total, r.total, r.cancelled_orders, r.expenses_by_category, r.top_items);
        renderDays(r);
      }
    } catch (e) {
      $("#stats").replaceChildren(h("p", { class: "error-text" }, e.message));
    }
  }

  function render(sum, inc, cancelled, byCat, top) {
    $("#stats").replaceChildren(
      stat("Total pemasukan", rp(sum.income)),
      stat("Total pengeluaran", rp(sum.expenses)),
      profitStat(sum.profit),
      stat("Jumlah transaksi", sum.total_orders),
    );

    $("#incomePanel").replaceChildren(
      h("h2", {}, "Pemasukan"),
      h("table", { class: "data" }, h("tbody", {},
        h("tr", {}, h("td", {}, "Di Tempat (" + inc.orders_dine_in + " pesanan)"), h("td", { class: "num" }, rp(inc.income_dine_in))),
        h("tr", {}, h("td", {}, "Grab (" + inc.orders_grab + " pesanan)"), h("td", { class: "num" }, rp(inc.income_grab)))),
        h("tfoot", {}, h("tr", {}, h("td", {}, "Total"), h("td", { class: "num" }, rp(inc.income))))),
      h("p", { class: "muted small" }, cancelled + " pesanan dibatalkan (tidak dihitung)."),
    );

    $("#expensePanel").replaceChildren(
      h("h2", {}, "Pengeluaran"),
      h("table", { class: "data" }, h("tbody", {},
        CATEGORIES.map(([k, label]) => h("tr", {}, h("td", {}, label), h("td", { class: "num" }, rp(byCat[k] || 0))))),
        h("tfoot", {}, h("tr", {}, h("td", {}, "Total"), h("td", { class: "num" }, rp(sum.expenses))))),
      h("a", { href: "/kasir/pengeluaran", class: "btn btn-light btn-small" }, "Catat pengeluaran"),
    );

    $("#topPanel").replaceChildren(
      h("h2", {}, "Menu Terlaris"),
      top.length
        ? h("table", { class: "data" },
          h("thead", {}, h("tr", {}, h("th", {}, "Menu"), h("th", { class: "num" }, "Terjual"), h("th", { class: "num" }, "Nilai"))),
          h("tbody", {}, top.map((t) => h("tr", {},
            h("td", {}, t.menu_name + (t.variant_name ? " — " + t.variant_name : "")),
            h("td", { class: "num" }, t.quantity_sold),
            h("td", { class: "num" }, rp(t.revenue))))))
        : h("p", { class: "muted" }, "Belum ada penjualan."),
    );
  }

  function renderDays(r) {
    const fmtDay = (d) => new Date(d + "T12:00:00+07:00").toLocaleDateString("id-ID", { weekday: "short", day: "numeric", month: "short", timeZone: "Asia/Jakarta" });
    $("#daysTable").replaceChildren(h("table", { class: "data" },
      h("thead", {}, h("tr", {},
        h("th", {}, "Tanggal"), h("th", { class: "num" }, "Pesanan"), h("th", { class: "num" }, "Di Tempat"),
        h("th", { class: "num" }, "Grab"), h("th", { class: "num" }, "Pemasukan"), h("th", { class: "num" }, "Pengeluaran"),
        h("th", { class: "num" }, "Laba/Rugi"))),
      h("tbody", {}, r.days.slice().reverse().map((d) => h("tr", { class: d.total_orders || d.expenses ? null : "zero" },
        h("td", {}, fmtDay(d.date)), h("td", { class: "num" }, d.total_orders), h("td", { class: "num" }, rp(d.income_dine_in)),
        h("td", { class: "num" }, rp(d.income_grab)), h("td", { class: "num" }, rp(d.income)), h("td", { class: "num" }, rp(d.expenses)),
        h("td", { class: "num" }, signed(d.profit))))),
      h("tfoot", {}, h("tr", {},
        h("td", {}, "Total"), h("td", { class: "num" }, r.total.total_orders), h("td", { class: "num" }, rp(r.total.income_dine_in)),
        h("td", { class: "num" }, rp(r.total.income_grab)), h("td", { class: "num" }, rp(r.total.income)),
        h("td", { class: "num" }, rp(r.total.expenses)), h("td", { class: "num" }, signed(r.total.profit)))),
    ));
  }

  document.querySelector(".tabs").addEventListener("click", (e) => {
    const b = e.target.closest("button[data-tab]");
    if (b) setTab(b.dataset.tab);
  });
  // Pastikan sesi masih aktif (diperpanjang otomatis bila perlu) sebelum mengunduh.
  $("#exportBtn").addEventListener("click", async (e) => {
    e.preventDefault();
    try {
      await api("/api/auth/me");
      location.href = $("#exportBtn").href;
    } catch (ex) {
      App.toast(ex.message, "error");
    }
  });
  $("#date").addEventListener("change", load);
  $("#month").addEventListener("change", load);
  load();
});
