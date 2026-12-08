"use strict";

document.addEventListener("DOMContentLoaded", () => {
  const { $, h, api, rp, today, tanggal } = App;
  let page = 1;

  function resetFilters() {
    $("#q").value = "";
    $("#date").value = today();
    $("#source").value = "";
    $("#status").value = "";
  }

  async function load() {
    const params = new URLSearchParams({ page, limit: 24 });
    for (const k of ["q", "date", "source", "status"]) {
      const v = $("#" + k).value.trim();
      if (v) params.set(k, v);
    }
    const box = $("#results");
    try {
      const res = await api("/api/orders?" + params);
      const orders = res.data || [];
      const date = $("#date").value;
      $("#summary").textContent = res.meta.total_items
        ? `${res.meta.total_items} pesanan` + (date ? " pada " + tanggal(date + "T12:00:00+07:00") : " di semua tanggal")
        : "";
      if (!orders.length) {
        box.replaceChildren(h("p", { class: "empty-state" }, "Tidak ada pesanan yang cocok."));
      } else {
        box.replaceChildren(...orders.map((o) => {
          const actions = [h("button", { type: "button", class: "btn-light btn-small", onclick: () => Orders.printReceipt(o) }, App.icon("printer"), "Cetak Ulang Struk")];
          if (o.status === "pending") {
            actions.push(h("button", { type: "button", class: "btn-danger btn-small", onclick: () => cancel(o) }, App.icon("close"), "Batalkan"));
          }
          return Orders.card(o, actions, h("div", { class: "total-line" },
            h("span", { class: "num" }, "Total " + rp(o.total)),
            o.source === "grab" ? null : h("span", { class: "muted num" }, " · Tunai " + rp(o.amount_paid)),
            date ? null : h("span", { class: "muted" }, " · " + o.order_date)));
        }));
      }
      renderPager(res.meta);
    } catch (e) {
      box.replaceChildren(h("p", { class: "empty-state" }, e.message));
    }
  }

  function renderPager(meta) {
    const pager = $("#pager");
    if (meta.total_pages <= 1) {
      pager.replaceChildren();
      return;
    }
    pager.replaceChildren(
      h("button", { type: "button", class: "btn-light", disabled: page <= 1, onclick: () => { page--; load(); } }, "‹ Sebelumnya"),
      h("span", {}, `Halaman ${meta.page} dari ${meta.total_pages}`),
      h("button", { type: "button", class: "btn-light", disabled: page >= meta.total_pages, onclick: () => { page++; load(); } }, "Berikutnya ›"),
    );
  }

  async function cancel(o) {
    if (await Orders.cancelDialog(o)) load();
  }

  $("#filters").addEventListener("submit", (e) => {
    e.preventDefault();
    page = 1;
    load();
  });
  for (const id of ["#date", "#source", "#status"]) {
    $(id).addEventListener("change", () => { page = 1; load(); });
  }
  $("#resetBtn").addEventListener("click", () => { resetFilters(); page = 1; load(); });

  resetFilters();
  load();
});
