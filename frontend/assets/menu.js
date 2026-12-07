"use strict";

document.addEventListener("DOMContentLoaded", () => {
  const { $, h, api, rp, toast, confirm, form } = App;
  const list = $("#menuList");
  let categories = [];

  async function load() {
    try {
      categories = await api("/api/menu?all=1");
      render();
    } catch (e) {
      list.replaceChildren(h("p", { class: "empty-state" }, e.message));
    }
  }

  // run menjalankan aksi, menampilkan pesan, lalu memuat ulang daftar.
  async function run(action, okMessage) {
    try {
      await action();
      if (okMessage) toast(okMessage, "ok");
    } catch (e) {
      toast(e.message, "error");
    }
    await load();
  }

  const priceText = (n) => (n === null || n === undefined ? "" : String(n));
  const parsePrice = (s, { optional = false } = {}) => {
    const clean = String(s).replace(/[^\d]/g, "");
    if (clean === "") {
      if (optional) return null;
      throw new Error("Harga wajib diisi");
    }
    return parseInt(clean, 10);
  };

  /* ---------------- tampilan ---------------- */

  function render() {
    if (!categories.length) {
      list.replaceChildren(h("div", { class: "panel empty-state" },
        "Belum ada kategori. Tekan “+ Tambah Kategori” untuk memulai."));
      return;
    }
    list.replaceChildren(...categories.map((cat, i) => renderCategory(cat, i)));
  }

  function moveButtons(index, total, onMove, label) {
    return [
      h("button", {
        type: "button", class: "btn-light btn-small", disabled: index === 0,
        "aria-label": "Naikkan " + label, title: "Naikkan", onclick: () => onMove(-1),
      }, "▲ Naik"),
      h("button", {
        type: "button", class: "btn-light btn-small", disabled: index === total - 1,
        "aria-label": "Turunkan " + label, title: "Turunkan", onclick: () => onMove(1),
      }, "▼ Turun"),
    ];
  }

  function renderCategory(cat, index) {
    const head = h("div", { class: "cat-head" },
      h("h2", {}, cat.name),
      moveButtons(index, categories.length, (d) => moveCategory(index, d), "kategori " + cat.name),
      h("button", { type: "button", class: "btn-light btn-small", onclick: () => editCategory(cat) }, "Ubah nama"),
      h("button", { type: "button", class: "btn-danger btn-small", onclick: () => deleteCategory(cat) }, "Hapus"),
    );

    const rows = cat.menus.map((m, mi) => renderMenu(cat, m, mi));

    return h("section", { class: "panel cat-block" },
      head,
      rows.length ? rows : h("p", { class: "muted" }, "Belum ada menu di kategori ini."),
      h("button", { type: "button", class: "btn-light", onclick: () => addMenu(cat) }, "+ Tambah Menu di " + cat.name),
    );
  }

  function toggle(checked, label, onChange) {
    const input = h("input", { type: "checkbox", checked, "aria-label": label });
    input.addEventListener("change", () => onChange(input.checked));
    return h("label", { class: "switch" },
      input, h("span", { class: "track" }),
      h("span", { class: "state" }, checked ? "Tersedia" : "Habis"));
  }

  function renderMenu(cat, m, index) {
    const variants = m.variants.length
      ? h("ul", { class: "variant-list" }, m.variants.map((v) =>
          h("li", { class: v.is_active ? "" : "inactive" },
            h("span", { class: "vname" }, v.name, " · ", v.price === null ? rp(m.price) + " (ikut menu)" : rp(v.price)),
            toggle(v.is_active, "Varian " + v.name + " tersedia", (on) =>
              run(() => api(`/api/variants/${v.id}/active`, { method: "PATCH", body: { is_active: on } }),
                on ? `${m.name} ${v.name} tersedia lagi` : `${m.name} ${v.name} ditandai habis`)),
            h("button", { type: "button", class: "btn-light btn-small", onclick: () => editVariant(m, v) }, "Ubah"),
            h("button", { type: "button", class: "btn-danger btn-small", onclick: () => deleteVariant(m, v) }, "Hapus"),
          )))
      : null;

    return h("div", { class: "menu-row" + (m.is_active ? "" : " inactive") },
      h("div", {},
        h("div", { class: "menu-name" }, m.name),
        h("div", { class: "num" }, rp(m.price)),
        variants,
      ),
      h("div", { class: "row-actions" },
        toggle(m.is_active, m.name + " tersedia", (on) =>
          run(() => api(`/api/menu/${m.id}/active`, { method: "PATCH", body: { is_active: on } }),
            on ? `${m.name} tersedia lagi` : `${m.name} ditandai habis`)),
        moveButtons(index, cat.menus.length, (d) => moveMenu(cat, index, d), m.name),
        h("button", { type: "button", class: "btn-light btn-small", onclick: () => addVariant(m) }, "+ Varian"),
        h("button", { type: "button", class: "btn-light btn-small", onclick: () => editMenu(m) }, "Ubah"),
        h("button", { type: "button", class: "btn-danger btn-small", onclick: () => deleteMenu(m) }, "Hapus"),
      ),
    );
  }

  /* ---------------- urutan ---------------- */

  function swapped(arr, i, d) {
    const ids = arr.map((x) => x.id);
    [ids[i], ids[i + d]] = [ids[i + d], ids[i]];
    return ids;
  }

  function moveCategory(i, d) {
    run(() => api("/api/categories/order", { method: "PUT", body: { ids: swapped(categories, i, d) } }));
  }

  function moveMenu(cat, i, d) {
    run(() => api("/api/menu/order", { method: "PUT", body: { category_id: cat.id, ids: swapped(cat.menus, i, d) } }));
  }

  /* ---------------- kategori ---------------- */

  $("#addCategory").addEventListener("click", async () => {
    const res = await form({
      title: "Tambah Kategori",
      fields: [{ name: "name", label: "Nama kategori", placeholder: "Contoh: Minuman" }],
      onSubmit: (v) => api("/api/categories", { method: "POST", body: { name: v.name } }),
    });
    if (res) { toast("Kategori ditambahkan", "ok"); load(); }
  });

  async function editCategory(cat) {
    const res = await form({
      title: "Ubah Nama Kategori",
      fields: [{ name: "name", label: "Nama kategori", value: cat.name }],
      onSubmit: (v) => api(`/api/categories/${cat.id}`, { method: "PATCH", body: { name: v.name } }),
    });
    if (res) { toast("Nama kategori disimpan", "ok"); load(); }
  }

  async function deleteCategory(cat) {
    if (cat.menus.length) {
      toast("Kategori masih berisi menu. Pindahkan atau hapus menunya dulu.", "error");
      return;
    }
    if (await confirm(`Hapus kategori “${cat.name}”?`, null, { yes: "Hapus", danger: true })) {
      run(() => api(`/api/categories/${cat.id}`, { method: "DELETE" }), "Kategori dihapus");
    }
  }

  /* ---------------- menu ---------------- */

  function menuFields(m, categoryId) {
    return [
      { name: "name", label: "Nama menu", value: m ? m.name : "", placeholder: "Contoh: Kwetiau Goreng" },
      { name: "price", label: "Harga (Rp)", type: "number", value: m ? priceText(m.price) : "", placeholder: "15000" },
      {
        name: "category_id", label: "Kategori", type: "select", value: categoryId,
        options: categories.map((c) => ({ value: c.id, label: c.name })),
      },
    ];
  }

  async function addMenu(cat) {
    const res = await form({
      title: "Tambah Menu",
      fields: menuFields(null, cat.id),
      onSubmit: (v) => api("/api/menu", {
        method: "POST",
        body: { name: v.name, price: parsePrice(v.price), category_id: parseInt(v.category_id, 10) },
      }),
    });
    if (res) { toast("Menu ditambahkan", "ok"); load(); }
  }

  async function editMenu(m) {
    const res = await form({
      title: "Ubah Menu",
      fields: menuFields(m, m.category_id),
      onSubmit: (v) => api(`/api/menu/${m.id}`, {
        method: "PATCH",
        body: { name: v.name, price: parsePrice(v.price), category_id: parseInt(v.category_id, 10) },
      }),
    });
    if (res) { toast("Menu disimpan", "ok"); load(); }
  }

  async function deleteMenu(m) {
    const ok = await confirm(`Hapus menu “${m.name}”?`,
      "Menu tidak akan muncul lagi di halaman pesanan. Riwayat pesanan lama tetap aman. " +
      "Jika hanya habis sementara, matikan sakelarnya saja.",
      { yes: "Hapus", danger: true });
    if (ok) run(() => api(`/api/menu/${m.id}`, { method: "DELETE" }), "Menu dihapus");
  }

  /* ---------------- varian ---------------- */

  function variantFields(m, v) {
    return [
      { name: "name", label: "Nama varian", value: v ? v.name : "", placeholder: "Contoh: Level 2" },
      {
        name: "price", label: "Harga varian (Rp)", type: "number", value: v ? priceText(v.price) : "",
        hint: `Kosongkan jika harganya sama dengan menu (${rp(m.price)}).`,
      },
    ];
  }

  async function addVariant(m) {
    const res = await form({
      title: "Tambah Varian " + m.name,
      fields: variantFields(m, null),
      onSubmit: (v) => api(`/api/menu/${m.id}/variants`, {
        method: "POST", body: { name: v.name, price: parsePrice(v.price, { optional: true }) },
      }),
    });
    if (res) { toast("Varian ditambahkan", "ok"); load(); }
  }

  async function editVariant(m, variant) {
    const res = await form({
      title: "Ubah Varian " + m.name,
      fields: variantFields(m, variant),
      onSubmit: (v) => api(`/api/variants/${variant.id}`, {
        method: "PATCH", body: { name: v.name, price: parsePrice(v.price, { optional: true }) },
      }),
    });
    if (res) { toast("Varian disimpan", "ok"); load(); }
  }

  async function deleteVariant(m, v) {
    if (await confirm(`Hapus varian “${m.name} ${v.name}”?`, null, { yes: "Hapus", danger: true })) {
      run(() => api(`/api/variants/${v.id}`, { method: "DELETE" }), "Varian dihapus");
    }
  }

  load();
});
