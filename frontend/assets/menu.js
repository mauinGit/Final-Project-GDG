"use strict";

document.addEventListener("DOMContentLoaded", () => {
  const { $, h, api, rp, toast, confirm, form, icon, thumb } = App;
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

  const ICON_OPTIONS = [
    { value: "makanan", label: "Makanan (ayam goreng)" },
    { value: "minuman", label: "Minuman (botol)" },
    { value: "snack", label: "Snack (kentang goreng)" },
  ];

  const iconBtn = (ic, label, onclick, opts = {}) =>
    h("button", { type: "button", class: "icon-btn" + (opts.danger ? " danger" : ""), "aria-label": label, title: label, disabled: opts.disabled, onclick }, icon(ic));

  function moveButtons(index, total, onMove, label) {
    return [
      iconBtn("up", "Naikkan " + label, () => onMove(-1), { disabled: index === 0 }),
      iconBtn("down", "Turunkan " + label, () => onMove(1), { disabled: index === total - 1 }),
    ];
  }

  function renderCategory(cat, index) {
    const head = h("div", { class: "cat-head" },
      thumb(null, cat.icon, "thumb thumb-sm"),
      h("h2", {}, cat.name, h("small", {}, cat.menus.length + " menu")),
      h("span", { class: "cat-actions" },
        moveButtons(index, categories.length, (d) => moveCategory(index, d), "kategori " + cat.name),
        iconBtn("edit", "Ubah kategori " + cat.name, () => editCategory(cat)),
        iconBtn("trash", "Hapus kategori " + cat.name, () => deleteCategory(cat), { danger: true })),
    );

    const rows = cat.menus.map((m, mi) => renderMenu(cat, m, mi));

    return h("section", { class: "panel cat-block" },
      head,
      rows.length ? rows : h("p", { class: "muted cat-foot" }, "Belum ada menu di kategori ini."),
      h("div", { class: "cat-foot" },
        h("button", { type: "button", class: "btn-light btn-small", onclick: () => addMenu(cat) }, icon("plus"), "Tambah menu")),
    );
  }

  function toggle(checked, label, onChange) {
    const input = h("input", { type: "checkbox", checked, "aria-label": label });
    input.addEventListener("change", () => onChange(input.checked));
    return h("label", { class: "switch", title: checked ? "Tersedia" : "Habis" },
      input, h("span", { class: "track" }),
      h("span", { class: "state" }, checked ? "Tersedia" : "Habis"));
  }

  function renderMenu(cat, m, index) {
    const variants = m.variants.length
      ? h("ul", { class: "variant-list" }, m.variants.map((v) =>
          h("li", { class: v.is_active ? "" : "inactive" },
            h("span", { class: "vname" }, v.name, " · ", v.price === null ? rp(m.price) : rp(v.price)),
            toggle(v.is_active, "Varian " + v.name + " tersedia", (on) =>
              run(() => api(`/api/variants/${v.id}/active`, { method: "PATCH", body: { is_active: on } }),
                on ? `${m.name} ${v.name} tersedia lagi` : `${m.name} ${v.name} ditandai habis`)),
            iconBtn("edit", "Ubah varian " + v.name, () => editVariant(m, v)),
            iconBtn("trash", "Hapus varian " + v.name, () => deleteVariant(m, v), { danger: true }),
          )))
      : null;

    return h("div", { class: "menu-row" + (m.is_active ? "" : " inactive") },
      h("button", { type: "button", class: "photo-btn", "aria-label": "Foto " + m.name, title: "Ganti foto", onclick: () => photoDialog(m, cat) },
        thumb(m, cat.icon, "thumb thumb-md"), h("span", { class: "cam" }, icon("camera"))),
      h("div", { class: "menu-main" },
        h("div", { class: "menu-name" }, m.name),
        h("div", { class: "menu-price num" }, rp(m.price)),
      ),
      h("div", { class: "row-actions" },
        toggle(m.is_active, m.name + " tersedia", (on) =>
          run(() => api(`/api/menu/${m.id}/active`, { method: "PATCH", body: { is_active: on } }),
            on ? `${m.name} tersedia lagi` : `${m.name} ditandai habis`)),
        moveButtons(index, cat.menus.length, (d) => moveMenu(cat, index, d), m.name),
        h("button", { type: "button", class: "btn-light btn-small", onclick: () => addVariant(m) }, icon("plus"), "Varian"),
        iconBtn("edit", "Ubah " + m.name, () => editMenu(m)),
        iconBtn("trash", "Hapus " + m.name, () => deleteMenu(m), { danger: true }),
      ),
      variants,
    );
  }

  /* ---------------- foto menu (opsional) ---------------- */

  // shrink memperkecil foto di browser (sisi terpanjang 640 px) agar unggah cepat & hemat database.
  async function shrink(file) {
    const bmp = await createImageBitmap(file);
    const scale = Math.min(1, 640 / Math.max(bmp.width, bmp.height));
    const canvas = h("canvas", { width: Math.round(bmp.width * scale), height: Math.round(bmp.height * scale) });
    canvas.getContext("2d").drawImage(bmp, 0, 0, canvas.width, canvas.height);
    const toBlob = (type) => new Promise((res) => canvas.toBlob(res, type, 0.82));
    let blob = await toBlob("image/webp");
    if (!blob || blob.type !== "image/webp") blob = await toBlob("image/jpeg");
    return { blob, preview: canvas.toDataURL("image/jpeg", 0.7) };
  }

  function photoDialog(m, cat) {
    const preview = h("div", { class: "photo-preview" }, thumb(m, cat.icon));
    const err = h("p", { class: "error-text", role: "alert" });
    const picker = h("input", { type: "file", accept: "image/*", class: "hidden" });
    const pickBtn = h("button", { type: "button", onclick: () => picker.click() }, icon("camera"), m.image_url ? "Ganti foto" : "Pilih foto");
    const delBtn = m.image_url
      ? h("button", { type: "button", class: "btn-danger", onclick: removePhoto }, icon("trash"), "Hapus foto")
      : null;

    const dlg = h("dialog", {},
      h("h2", {}, "Foto " + m.name),
      preview,
      h("p", { class: "muted small" }, "Foto tidak wajib. Tanpa foto, menu memakai gambar bawaan kategori. Foto otomatis diperkecil sebelum diunggah."),
      err, picker,
      h("div", { class: "dialog-actions" },
        h("button", { type: "button", class: "btn-ghost", onclick: () => close() }, "Tutup"),
        delBtn, pickBtn),
    );

    picker.addEventListener("change", async () => {
      const file = picker.files[0];
      if (!file) return;
      err.textContent = "";
      pickBtn.disabled = true;
      pickBtn.lastChild.textContent = "Mengunggah…";
      try {
        const { blob, preview: url } = await shrink(file);
        preview.replaceChildren(h("span", { class: "thumb has-photo" }, h("img", { src: url, alt: "" })));
        const fd = new FormData();
        fd.append("image", blob, "menu.jpg");
        await App.upload(`/api/menu/${m.id}/image`, fd);
        toast("Foto " + m.name + " disimpan", "ok");
        close();
        load();
      } catch (e) {
        err.textContent = e.message || "Foto tidak bisa dibaca. Coba foto lain.";
        pickBtn.disabled = false;
        pickBtn.lastChild.textContent = "Pilih foto";
      }
    });

    async function removePhoto() {
      try {
        await api(`/api/menu/${m.id}/image`, { method: "DELETE" });
        toast("Foto dihapus", "ok");
        close();
        load();
      } catch (e) {
        err.textContent = e.message;
      }
    }

    function close() { dlg.close(); dlg.remove(); }
    dlg.addEventListener("cancel", (e) => { e.preventDefault(); close(); });
    document.body.append(dlg);
    dlg.showModal();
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
      fields: [
        { name: "name", label: "Nama kategori", placeholder: "Contoh: Minuman" },
        { name: "icon", label: "Gambar bawaan (untuk menu tanpa foto)", type: "select", value: "", options: [{ value: "", label: "Tebak dari nama kategori" }, ...ICON_OPTIONS] },
      ],
      onSubmit: (v) => api("/api/categories", { method: "POST", body: { name: v.name, icon: v.icon } }),
    });
    if (res) { toast("Kategori ditambahkan", "ok"); load(); }
  });

  async function editCategory(cat) {
    const res = await form({
      title: "Ubah Kategori",
      fields: [
        { name: "name", label: "Nama kategori", value: cat.name },
        { name: "icon", label: "Gambar bawaan (untuk menu tanpa foto)", type: "select", value: cat.icon, options: ICON_OPTIONS },
      ],
      onSubmit: (v) => api(`/api/categories/${cat.id}`, { method: "PATCH", body: { name: v.name, icon: v.icon } }),
    });
    if (res) { toast("Kategori disimpan", "ok"); load(); }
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
