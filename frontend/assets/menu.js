"use strict";

document.addEventListener("DOMContentLoaded", () => {
  const { $, h, api, rp, toast, confirm, form, icon, thumb, modal, dialogHead } = App;
  let categories = [];
  let filter = 0; // 0 = semua kategori

  async function load() {
    try {
      categories = await api("/api/menu?all=1");
      render();
    } catch (e) {
      $("#menuGrid").replaceChildren(h("p", { class: "empty-state" }, e.message));
    }
    App.ready();
  }

  const parsePrice = (s, { optional = false } = {}) => {
    const clean = String(s).replace(/[^\d]/g, "");
    if (clean === "") {
      if (optional) return null;
      throw new Error("Harga wajib diisi");
    }
    return parseInt(clean, 10);
  };

  /* ---------------- daftar ---------------- */

  function render() {
    if (!categories.some((c) => c.id === filter)) filter = 0;
    $("#catChips").replaceChildren(
      h("button", { type: "button", class: "chip", "aria-pressed": String(filter === 0), onclick: () => { filter = 0; render(); } }, "Semua"),
      ...categories.map((c) => h("button", { type: "button", class: "chip", "aria-pressed": String(filter === c.id), onclick: () => { filter = c.id; render(); } },
        icon(c.icon || "makanan"), c.name)));

    if (!categories.length) {
      $("#menuGrid").replaceChildren(h("p", { class: "empty-state" }, icon("menu"), "Belum ada kategori. Tekan “Kategori” untuk menambahkan, lalu tambah menu."));
      return;
    }
    const q = $("#q").value.trim().toLowerCase();
    const shown = categories
      .filter((c) => !filter || c.id === filter)
      .flatMap((c) => c.menus.map((m) => [m, c]))
      .filter(([m]) => !q || m.name.toLowerCase().includes(q));
    if (!shown.length) {
      $("#menuGrid").replaceChildren(h("p", { class: "empty-state" }, q ? "Menu “" + q + "” tidak ditemukan." : "Belum ada menu di kategori ini."));
      return;
    }
    $("#menuGrid").replaceChildren(...shown.map(([m, c]) => card(m, c)));
  }

  function card(m, c) {
    const avail = h("button", {
      type: "button", class: "badge avail " + (m.is_active ? "badge-on" : "badge-off"),
      title: m.is_active ? "Tandai habis" : "Tandai tersedia",
      onclick: () => setActive(m, !m.is_active),
    }, icon(m.is_active ? "check" : "close"), m.is_active ? "Tersedia" : "Habis");
    return h("article", { class: "mm-card" + (m.is_active ? "" : " off") },
      h("div", { class: "mm-media" }, thumb(m, c.icon), avail),
      h("div", { class: "mm-body" },
        h("span", { class: "mm-cat" }, c.name),
        h("span", { class: "mm-name" }, m.name),
        h("span", { class: "mm-price num" }, rp(m.price)),
        m.variants.length ? h("span", { class: "mm-var" }, m.variants.length + " varian: " + m.variants.map((v) => v.name).join(", ")) : null,
        m.rice_optional ? h("span", { class: "mm-var" }, "Bisa tanpa nasi (−" + rp(m.no_rice_discount) + ")") : null,
        h("div", { class: "mm-actions" },
          h("button", { type: "button", class: "btn-light btn-small", onclick: () => menuDialog(m, c) }, icon("edit"), h("span", {}, "Edit")),
          h("button", { type: "button", class: "icon-btn danger", "aria-label": "Hapus " + m.name, title: "Hapus", onclick: () => deleteMenu(m) }, icon("trash")))));
  }

  async function setActive(m, on) {
    try {
      await api(`/api/menu/${m.id}/active`, { method: "PATCH", body: { is_active: on } });
      toast(on ? `${m.name} tersedia lagi` : `${m.name} ditandai habis`, "ok");
    } catch (e) {
      toast(e.message, "error");
    }
    load();
  }

  async function deleteMenu(m) {
    const ok = await confirm(`Hapus menu “${m.name}”?`,
      "Menu tidak muncul lagi di kasir. Riwayat pesanan lama tetap aman. Jika hanya habis sementara, tandai “Habis” saja.",
      { yes: "Hapus", danger: true });
    if (!ok) return;
    try {
      await api(`/api/menu/${m.id}`, { method: "DELETE" });
      toast("Menu dihapus", "ok");
    } catch (e) {
      toast(e.message, "error");
    }
    load();
  }

  /* ---------------- foto ---------------- */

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

  /* ---------------- tambah / ubah menu ---------------- */

  function menuDialog(m, cat) {
    if (!categories.length) {
      toast("Tambahkan kategori dulu lewat tombol “Kategori”.", "error");
      return;
    }
    const isNew = !m;
    let photo = null; // {blob, preview} | "remove" | null
    const err = h("p", { class: "error-text", role: "alert" });
    const name = h("input", { id: "m_name", value: m ? m.name : "", placeholder: "Contoh: Nasi Goreng Spesial", autocomplete: "off" });
    const price = h("input", { id: "m_price", type: "number", inputmode: "numeric", min: "0", value: m ? m.price : "", placeholder: "15000" });
    const catSel = h("select", { id: "m_cat" }, categories.map((c) =>
      h("option", { value: c.id, selected: c.id === (cat ? cat.id : filter || categories[0].id) }, c.name)));
    const active = h("input", { type: "checkbox", checked: m ? m.is_active : true });
    // Pilihan tanpa nasi: kasir bisa menghapus centang "Pakai nasi"; harga dipotong sebesar potongan.
    const riceOpt = h("input", { type: "checkbox", checked: m ? m.rice_optional : false });
    const riceCut = h("input", { id: "m_ricecut", type: "number", inputmode: "numeric", min: "0", value: m && m.rice_optional ? m.no_rice_discount : 3000, placeholder: "3000" });
    const riceField = h("div", { class: "field rice-cut" + (riceOpt.checked ? "" : " hidden") },
      h("label", { for: "m_ricecut" }, "Potongan harga bila tanpa nasi (Rp)"), riceCut);
    riceOpt.addEventListener("change", () => riceField.classList.toggle("hidden", !riceOpt.checked));

    const kind = () => (categories.find((c) => c.id === parseInt(catSel.value, 10)) || {}).icon;
    const preview = h("span", {});
    function paintPhoto() {
      if (photo && photo !== "remove") preview.replaceChildren(h("span", { class: "thumb has-photo" }, h("img", { src: photo.preview, alt: "" })));
      else preview.replaceChildren(thumb(photo === "remove" ? null : m, kind()));
    }
    catSel.addEventListener("change", paintPhoto);
    const removeBtn = h("button", { type: "button", class: "btn-ghost btn-small" + (m && m.image_url ? "" : " hidden") }, icon("trash"), "Hapus foto");
    removeBtn.addEventListener("click", () => { photo = "remove"; paintPhoto(); removeBtn.classList.add("hidden"); });
    const picker = h("input", { type: "file", accept: "image/*", class: "hidden" });
    picker.addEventListener("change", async () => {
      const file = picker.files[0];
      if (!file) return;
      try {
        photo = await shrink(file);
        paintPhoto();
        removeBtn.classList.remove("hidden");
      } catch (e) {
        err.textContent = "Foto tidak bisa dibaca. Coba foto lain.";
      }
    });

    // Varian: baris yang bisa diubah langsung. Harga kosong = sama dengan harga menu.
    const varRows = h("div", { class: "var-rows" });
    const removed = [];
    function addVarRow(v) {
      const vn = h("input", { value: v ? v.name : "", placeholder: "Nama varian, mis. Pedas", "aria-label": "Nama varian" });
      const vp = h("input", { type: "number", inputmode: "numeric", min: "0", value: v && v.price !== null ? v.price : "", placeholder: "Harga (opsional)", "aria-label": "Harga varian" });
      const row = h("div", { class: "var-row" }, vn, vp,
        h("button", { type: "button", class: "icon-btn danger", "aria-label": "Hapus varian", onclick: () => { if (v) removed.push(v); row.remove(); } }, icon("close")));
      row._v = { orig: v, vn, vp };
      varRows.append(row);
    }
    (m ? m.variants : []).forEach(addVarRow);

    const save = h("button", { type: "submit" }, isNew ? "Tambah menu" : "Simpan");
    const dlg = h("dialog", { class: "dialog-lg" });
    const close = modal(dlg);
    const frm = h("form", { method: "dialog" },
      dialogHead(isNew ? "Tambah Menu" : "Edit Menu", close),
      h("div", { class: "photo-pick" }, preview,
        h("div", { class: "pp-side" },
          h("span", { class: "label" }, "Foto menu ", h("span", { class: "muted" }, "(opsional)")),
          h("span", { class: "hint" }, "JPG, PNG, atau WEBP. Otomatis diperkecil. Tanpa foto, menu memakai ikon kategori."),
          h("span", {}, h("button", { type: "button", class: "btn-light btn-small", onclick: () => picker.click() }, icon("camera"), "Pilih foto"), " ", removeBtn)),
        picker),
      h("div", { class: "form-grid" },
        h("div", { class: "field" }, h("label", { for: "m_name" }, "Nama menu ", h("span", { class: "req" }, "*")), name),
        h("div", { class: "field" }, h("label", { for: "m_price" }, "Harga (Rp) ", h("span", { class: "req" }, "*")), price)),
      h("div", { class: "field" }, h("label", { for: "m_cat" }, "Kategori ", h("span", { class: "req" }, "*")), catSel),
      h("label", { class: "switch-line" }, h("span", {}, h("b", {}, "Tersedia"), h("span", { class: "hint" }, " — matikan bila menu sedang habis")), active),
      h("label", { class: "switch-line" }, h("span", {}, h("b", {}, "Bisa tanpa nasi"), h("span", { class: "hint" }, " — kasir bisa menghapus centang “Pakai nasi”")), riceOpt),
      riceField,
      h("div", { class: "section-label" }, h("span", {}, "Varian ", h("span", { class: "muted small" }, "(opsional, mis. level pedas)")),
        h("button", { type: "button", class: "btn-light btn-small", onclick: () => addVarRow(null) }, icon("plus"), "Tambah varian")),
      varRows,
      err,
      h("div", { class: "dialog-actions" }, h("button", { type: "button", class: "btn-light", onclick: () => close() }, "Batal"), save));
    dlg.append(frm);
    paintPhoto();
    name.focus();

    frm.addEventListener("submit", async (e) => {
      e.preventDefault();
      err.textContent = "";
      save.disabled = true;
      try {
        const body = {
          name: name.value.trim(), price: parsePrice(price.value), category_id: parseInt(catSel.value, 10),
          rice_optional: riceOpt.checked, no_rice_discount: riceOpt.checked ? parsePrice(riceCut.value) : 0,
        };
        if (!body.name) throw new Error("Nama menu wajib diisi");
        const saved = isNew
          ? await api("/api/menu", { method: "POST", body })
          : await api(`/api/menu/${m.id}`, { method: "PATCH", body });
        const id = saved && saved.id ? saved.id : m.id;
        if ((m ? m.is_active : true) !== active.checked) {
          await api(`/api/menu/${id}/active`, { method: "PATCH", body: { is_active: active.checked } });
        }
        for (const v of removed) await api(`/api/variants/${v.id}`, { method: "DELETE" });
        for (const row of varRows.children) {
          const { orig, vn, vp } = row._v;
          const vb = { name: vn.value.trim(), price: parsePrice(vp.value, { optional: true }) };
          if (!vb.name) continue;
          if (!orig) await api(`/api/menu/${id}/variants`, { method: "POST", body: vb });
          else if (orig.name !== vb.name || orig.price !== vb.price) await api(`/api/variants/${orig.id}`, { method: "PATCH", body: vb });
        }
        if (photo === "remove" && m && m.image_url) await api(`/api/menu/${id}/image`, { method: "DELETE" });
        else if (photo && photo !== "remove") {
          const fd = new FormData();
          fd.append("image", photo.blob, "menu.jpg");
          await App.upload(`/api/menu/${id}/image`, fd);
        }
        toast(isNew ? "Menu ditambahkan" : "Menu disimpan", "ok");
        close();
        load();
      } catch (ex) {
        err.textContent = ex.message;
        save.disabled = false;
      }
    });
  }

  /* ---------------- kategori ---------------- */

  const ICON_OPTIONS = [
    { value: "makanan", label: "Makanan" },
    { value: "minuman", label: "Minuman" },
    { value: "snack", label: "Snack" },
  ];

  function categoryDialog() {
    const dlg = h("dialog", {});
    const close = modal(dlg, () => load());
    const listBox = h("div", { class: "cat-list" });

    function paint() {
      if (!categories.length) {
        listBox.replaceChildren(h("p", { class: "muted" }, "Belum ada kategori."));
        return;
      }
      listBox.replaceChildren(...categories.map((c, i) => h("div", { class: "cat-item" },
        h("span", { class: "thumb thumb-sm" }, icon(c.icon || "makanan", "thumb-icon")),
        h("span", { class: "ci-name" }, c.name, h("small", {}, c.menus.length + " menu")),
        h("button", { type: "button", class: "icon-btn", "aria-label": "Naikkan " + c.name, disabled: i === 0, onclick: () => move(i, -1) }, icon("up")),
        h("button", { type: "button", class: "icon-btn", "aria-label": "Turunkan " + c.name, disabled: i === categories.length - 1, onclick: () => move(i, 1) }, icon("down")),
        h("button", { type: "button", class: "icon-btn", "aria-label": "Ubah " + c.name, onclick: () => edit(c) }, icon("edit")),
        h("button", { type: "button", class: "icon-btn danger", "aria-label": "Hapus " + c.name, onclick: () => remove(c) }, icon("trash")))));
    }

    async function refresh() {
      categories = await api("/api/menu?all=1");
      paint();
    }

    async function move(i, d) {
      const ids = categories.map((x) => x.id);
      [ids[i], ids[i + d]] = [ids[i + d], ids[i]];
      try { await api("/api/categories/order", { method: "PUT", body: { ids } }); } catch (e) { toast(e.message, "error"); }
      refresh();
    }

    async function edit(c) {
      const res = await form({
        title: c ? "Ubah Kategori" : "Tambah Kategori",
        fields: [
          { name: "name", label: "Nama kategori", value: c ? c.name : "", placeholder: "Contoh: Minuman" },
          { name: "icon", label: "Ikon untuk menu tanpa foto", type: "select", value: c ? c.icon : "", options: c ? ICON_OPTIONS : [{ value: "", label: "Tebak dari nama" }, ...ICON_OPTIONS] },
        ],
        onSubmit: (v) => c
          ? api(`/api/categories/${c.id}`, { method: "PATCH", body: { name: v.name, icon: v.icon } })
          : api("/api/categories", { method: "POST", body: { name: v.name, icon: v.icon } }),
      });
      if (res) { toast("Kategori disimpan", "ok"); refresh(); }
    }

    async function remove(c) {
      if (c.menus.length) {
        toast("Kategori masih berisi menu. Pindahkan atau hapus menunya dulu.", "error");
        return;
      }
      if (!(await confirm(`Hapus kategori “${c.name}”?`, null, { yes: "Hapus", danger: true }))) return;
      try { await api(`/api/categories/${c.id}`, { method: "DELETE" }); toast("Kategori dihapus", "ok"); } catch (e) { toast(e.message, "error"); }
      refresh();
    }

    dlg.append(
      dialogHead("Kategori Menu", close),
      listBox,
      h("div", { class: "dialog-actions" },
        h("button", { type: "button", class: "btn-light", onclick: () => close() }, "Selesai"),
        h("button", { type: "button", onclick: () => edit(null) }, icon("plus"), "Tambah kategori")));
    paint();
  }

  $("#addBtn").addEventListener("click", () => menuDialog(null, null));
  $("#catBtn").addEventListener("click", categoryDialog);
  $("#q").addEventListener("input", render);
  load();
});
