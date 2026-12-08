"use strict";

document.addEventListener("DOMContentLoaded", () => {
  const { $, h, api, rp, today, toast, confirm, form } = App;

  const CATEGORIES = [
    { value: "bahan_baku", label: "Bahan Baku" },
    { value: "operasional", label: "Operasional" },
    { value: "lainnya", label: "Lainnya" },
  ];
  const label = (c) => (CATEGORIES.find((x) => x.value === c) || {}).label || c;

  $("#date").value = today();
  $("#date").max = today();

  async function load() {
    const date = $("#date").value || today();
    try {
      const [list, rep] = await Promise.all([
        api("/api/expenses?date=" + date),
        api("/api/reports/daily?date=" + date),
      ]);
      renderSummary(rep);
      renderList(list);
    } catch (e) {
      $("#list").replaceChildren(h("p", { class: "empty-state" }, e.message));
    }
  }

  function renderSummary(r) {
    $("#summary").replaceChildren(
      ...CATEGORIES.map((c) => stat(c.label, rp(r.expenses_by_category[c.value] || 0))),
      stat("Total pengeluaran", rp(r.expenses)),
      stat("Pemasukan", rp(r.income)),
      stat(r.profit < 0 ? "Rugi" : "Laba", rp(Math.abs(r.profit)), r.profit < 0 ? "neg" : "pos"),
    );
  }

  const stat = (k, v, cls = "") => h("div", { class: "stat " + cls }, h("div", { class: "k" }, k), h("div", { class: "v num" }, v));

  function renderList(list) {
    if (!list.length) {
      $("#list").replaceChildren(h("p", { class: "empty-state" }, "Belum ada pengeluaran pada tanggal ini."));
      return;
    }
    const total = list.reduce((t, e) => t + e.amount, 0);
    $("#list").replaceChildren(h("table", { class: "data" },
      h("thead", {}, h("tr", {},
        h("th", {}, "Kategori"), h("th", {}, "Keterangan"), h("th", { class: "num" }, "Nominal"), h("th", {}, ""))),
      h("tbody", {}, list.map((e) => h("tr", {},
        h("td", {}, h("span", { class: "cat-chip" }, label(e.category))),
        h("td", {}, e.description),
        h("td", { class: "num" }, rp(e.amount)),
        h("td", {}, h("div", { class: "row-actions" },
          h("button", { type: "button", class: "icon-btn", "aria-label": "Ubah", title: "Ubah", onclick: () => edit(e) }, App.icon("edit")),
          h("button", { type: "button", class: "icon-btn danger", "aria-label": "Hapus", title: "Hapus", onclick: () => remove(e) }, App.icon("trash"))))))),
      h("tfoot", {}, h("tr", {}, h("td", { colspan: "2" }, "Total"), h("td", { class: "num" }, rp(total)), h("td", {}))),
    ));
  }

  function fields(e) {
    return [
      { name: "expense_date", label: "Tanggal", type: "date", value: e ? e.expense_date : $("#date").value || today() },
      { name: "category", label: "Kategori", type: "select", options: CATEGORIES, value: e ? e.category : "bahan_baku" },
      { name: "description", label: "Keterangan", value: e ? e.description : "", placeholder: "Contoh: Beli ayam 5 kg, gas, listrik" },
      { name: "amount", label: "Nominal (Rp)", type: "number", value: e ? e.amount : "", placeholder: "0" },
    ];
  }

  const body = (v) => ({ ...v, amount: parseInt(v.amount, 10) || 0 });

  async function add() {
    const saved = await form({
      title: "Catat Pengeluaran",
      fields: fields(null),
      onSubmit: (v) => api("/api/expenses", { method: "POST", body: body(v) }),
    });
    if (saved) {
      toast("Pengeluaran tersimpan", "ok");
      if (saved.expense_date) $("#date").value = saved.expense_date;
      load();
    }
  }

  async function edit(e) {
    const saved = await form({
      title: "Ubah Pengeluaran",
      fields: fields(e),
      onSubmit: (v) => api("/api/expenses/" + e.id, { method: "PATCH", body: body(v) }),
    });
    if (saved) {
      toast("Pengeluaran diperbarui", "ok");
      load();
    }
  }

  async function remove(e) {
    const ok = await confirm("Hapus pengeluaran ini?", `${label(e.category)} · ${e.description} · ${rp(e.amount)}`, { yes: "Hapus", danger: true });
    if (!ok) return;
    try {
      await api("/api/expenses/" + e.id, { method: "DELETE" });
      toast("Pengeluaran dihapus", "ok");
    } catch (ex) {
      toast(ex.message, "error");
    }
    load();
  }

  $("#addBtn").addEventListener("click", add);
  $("#date").addEventListener("change", load);
  $("#todayBtn").addEventListener("click", () => { $("#date").value = today(); load(); });
  load();
});
