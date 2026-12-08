"use strict";

document.addEventListener("DOMContentLoaded", () => {
  const { $, h, api, rp, today, toast, confirm, form, icon, tglSingkat } = App;

  const CATEGORIES = [
    { value: "bahan_baku", label: "Bahan Baku" },
    { value: "operasional", label: "Operasional" },
    { value: "lainnya", label: "Lainnya" },
  ];
  const label = (c) => (CATEGORIES.find((x) => x.value === c) || {}).label || c;

  let cat = "";
  let list = [];

  // Bawaan: awal bulan ini sampai hari ini.
  $("#to").value = today();
  $("#from").value = today().slice(0, 8) + "01";
  $("#from").max = today();
  $("#to").max = today();

  const chips = [["", "Semua"], ...CATEGORIES.map((c) => [c.value, c.label])];
  $("#catChips").replaceChildren(...chips.map(([v, l]) =>
    h("button", { type: "button", class: "chip", "aria-pressed": String(v === cat), onclick: () => { cat = v; paintChips(); render(); } }, l)));
  function paintChips() {
    [...$("#catChips").children].forEach((b, i) => b.setAttribute("aria-pressed", String(chips[i][0] === cat)));
  }

  async function load() {
    let f = $("#from").value || today();
    let t = $("#to").value || f;
    if (t < f) [f, t] = [t, f];
    try {
      list = await api(`/api/expenses?from=${f}&to=${t}`);
      render();
    } catch (e) {
      $("#list").replaceChildren(h("p", { class: "empty-state" }, e.message));
    }
    App.ready();
  }

  function render() {
    const shown = cat ? list.filter((e) => e.category === cat) : list;
    $("#total").textContent = rp(shown.reduce((t, e) => t + e.amount, 0));
    $("#count").textContent = shown.length + " transaksi";
    if (!shown.length) {
      $("#list").replaceChildren(h("p", { class: "empty-state" }, icon("pengeluaran"), "Belum ada pengeluaran pada rentang ini."));
      return;
    }
    $("#list").replaceChildren(h("table", { class: "data" },
      h("thead", {}, h("tr", {},
        h("th", {}, "No"), h("th", {}, "Tanggal"), h("th", {}, "Kategori"), h("th", {}, "Deskripsi"),
        h("th", { class: "num" }, "Nominal"), h("th", { class: "num" }, "Aksi"))),
      h("tbody", {}, shown.map((e, i) => h("tr", {},
        h("td", { class: "num" }, i + 1),
        h("td", {}, tglSingkat(e.expense_date)),
        h("td", {}, h("span", { class: "badge badge-pending" }, label(e.category))),
        h("td", {}, e.description),
        h("td", { class: "num money neg" }, rp(e.amount)),
        h("td", {}, h("div", { class: "row-actions" },
          h("button", { type: "button", class: "icon-btn", "aria-label": "Ubah", title: "Ubah", onclick: () => edit(e) }, icon("edit")),
          h("button", { type: "button", class: "icon-btn danger", "aria-label": "Hapus", title: "Hapus", onclick: () => remove(e) }, icon("trash"))))))),
    ));
  }

  function fields(e) {
    return [
      { name: "expense_date", label: "Tanggal", type: "date", value: e ? e.expense_date : today() },
      { name: "category", label: "Kategori", type: "select", options: CATEGORIES, value: e ? e.category : cat || "bahan_baku" },
      { name: "description", label: "Deskripsi", value: e ? e.description : "", placeholder: "Contoh: Beras 10 kg, gas, telur" },
      { name: "amount", label: "Nominal (Rp)", type: "number", value: e ? e.amount : "", placeholder: "0" },
    ];
  }

  const body = (v) => ({ ...v, amount: parseInt(v.amount, 10) || 0 });

  async function add() {
    const saved = await form({
      title: "Tambah Pengeluaran",
      fields: fields(null),
      onSubmit: (v) => api("/api/expenses", { method: "POST", body: body(v) }),
    });
    if (saved) {
      toast("Pengeluaran tersimpan", "ok");
      if (saved.expense_date && saved.expense_date < $("#from").value) $("#from").value = saved.expense_date;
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
  $("#from").addEventListener("change", load);
  $("#to").addEventListener("change", load);
  load();
});
