"use strict";

document.addEventListener("DOMContentLoaded", () => {
  const { $, h, api, rp, noPesanan, toast, icon, thumb, modal, dialogHead } = App;

  /* ---------------- ringkasan antrean dapur (di atas keranjang) ---------------- */

  // "Siap diambil" membuka daftar pesanan yang sudah selesai dimasak hari ini,
  // supaya kasir tahu makanan mana yang bisa diserahkan ke pelanggan.
  function readyDialog() {
    const dlg = h("dialog", {});
    let stop = () => {};
    const close = modal(dlg, () => stop());
    const list = h("div", { class: "ready-list" });
    const picked = new Map(); // pesanan yang baru ditandai diambil selama dialog terbuka (bisa diurungkan)
    let last = null;
    const paint = (s) => {
      last = s;
      const done = [...s.doneList, ...[...picked.values()].filter((p) => !s.doneList.some((o) => o.id === p.id))]
        .sort((a, b) => new Date(b.done_at || 0) - new Date(a.done_at || 0));
      if (!done.length) {
        list.replaceChildren(h("p", { class: "empty-state" }, "Tidak ada pesanan yang menunggu diambil."));
        return;
      }
      list.replaceChildren(...done.map((o) => {
        const gone = picked.has(o.id) && !s.doneList.some((x) => x.id === o.id);
        return h("div", { class: "ready-item" + (gone ? " is-picked" : "") },
          h("span", { class: "ri-no num" }, noPesanan(o.queue_number)),
          h("span", { class: "ri-main" },
            h("b", {}, Orders.who(o)),
            h("small", {}, (o.items || []).map((it) => it.quantity + "× " + it.menu_name + (it.without_rice ? " (tanpa nasi)" : "")).join(", ")),
            h("small", {}, gone ? "Sudah diambil" : "Selesai " + App.jam(o.done_at))),
          gone
            ? h("button", { type: "button", class: "btn-light btn-small", onclick: async () => { picked.delete(o.id); await Orders.setPickedUp(o, false); } }, icon("undo"), "Urungkan")
            : [Orders.receiptBtn(o), Orders.pickupBtn(o, (x) => { picked.set(x.id, x); if (last) paint(last); })]);
      }));
    };
    stop = App.Queue.subscribe(paint);
    dlg.append(
      dialogHead("Siap diambil", close),
      h("p", { class: "muted mb-1" }, "Pesanan yang sudah selesai dimasak dan belum diambil, terbaru di atas. Tekan Sudah diambil setelah makanan diserahkan."),
      list,
      h("div", { class: "dialog-actions" },
        h("a", { class: "btn btn-light", href: "/dapur" }, icon("dapur"), "Buka antrean dapur"),
        h("button", { type: "button", onclick: () => close() }, "Tutup")));
  }
  $("#queueSlot").append(App.queueWidget({ onDone: readyDialog }));

  let categories = [];
  let activeCat = null;
  // Baris pesanan: {menuId, variantId, name, variantName, base, riceOptional, riceCut, withoutRice, qty, note}
  // base = harga menu/varian; bila tanpa nasi, harga dipotong riceCut (sama seperti hitungan server).
  let cart = [];
  let type = "dine_in"; // dine_in | takeaway
  let pay = "cash"; // cash | qris (Grab otomatis dibayar lewat Grab)
  let editing = null; // pesanan yang sedang diubah
  let cartVisible = false;

  const isGrab = () => type === "takeaway" && $("#isGrab").checked;
  const source = () => (type === "dine_in" ? "dine_in" : isGrab() ? "grab" : "takeaway");

  /* ---------------- menu ---------------- */

  async function loadMenu() {
    try {
      categories = (await api("/api/menu")).filter((c) => c.menus.length);
      if (!categories.some((c) => c.id === activeCat)) activeCat = categories.length ? categories[0].id : null;
      renderMenu();
    } catch (e) {
      $("#menuGrid").replaceChildren(h("p", { class: "empty-state" }, e.message));
    }
  }

  function qtyOf(menuId) {
    return cart.filter((l) => l.menuId === menuId).reduce((t, l) => t + l.qty, 0);
  }

  function renderMenu() {
    const tabs = $("#catTabs");
    const grid = $("#menuGrid");

    if (!categories.length) {
      tabs.replaceChildren();
      grid.replaceChildren(h("p", { class: "empty-state" }, icon("menu"), "Belum ada menu yang tersedia. Tambahkan di halaman Kelola Menu."));
      return;
    }

    const q = $("#menuSearch").value.trim().toLowerCase();
    tabs.classList.toggle("hidden", !!q);
    tabs.replaceChildren(...categories.map((c) =>
      h("button", {
        type: "button", class: "chip", "aria-pressed": String(c.id === activeCat),
        onclick: () => { activeCat = c.id; renderMenu(); },
      }, icon(c.icon || "makanan"), c.name)));

    // Saat mencari, tampilkan hasil dari semua kategori.
    const cat = categories.find((c) => c.id === activeCat);
    const shown = q
      ? categories.flatMap((c) => c.menus.filter((m) => m.name.toLowerCase().includes(q)).map((m) => [m, c]))
      : cat.menus.map((m) => [m, cat]);
    if (!shown.length) {
      grid.replaceChildren(h("p", { class: "empty-state" }, "Menu “" + q + "” tidak ditemukan."));
      return;
    }
    grid.replaceChildren(...shown.map(([m, c]) => {
      const n = qtyOf(m.id);
      return h("button", { type: "button", class: "menu-card", onclick: () => pickMenu(m), "aria-label": "Tambah " + m.name },
        thumb(m, c.icon),
        n ? h("span", { class: "qty-flag num" }, n) : null,
        h("span", { class: "mc-body" },
          h("span", { class: "mc-name" }, m.name),
          m.variants.length ? h("span", { class: "mc-tag" }, m.variants.length + " pilihan") : null,
          h("span", { class: "mc-price num" }, priceLabel(m))));
    }));
  }

  $("#menuSearch").addEventListener("input", renderMenu);

  function priceLabel(m) {
    if (!m.variants.length) return rp(m.price);
    const prices = m.variants.map((v) => (v.price === null ? m.price : v.price));
    const lo = Math.min(...prices);
    const hi = Math.max(...prices);
    return lo === hi ? rp(lo) : rp(lo) + " – " + rp(hi);
  }

  const findMenu = (id) => {
    for (const c of categories) {
      const m = c.menus.find((x) => x.id === id);
      if (m) return m;
    }
    return null;
  };
  const variantPrice = (m, v) => (v && v.price !== null ? v.price : m.price);
  const priceOf = (l) => Math.max(0, l.base - (l.withoutRice ? l.riceCut : 0));

  // riceBox: centang "Pakai nasi" (bawaan tercentang) untuk menu yang bisa tanpa nasi.
  function riceBox(m, withRice, onChange) {
    const cb = h("input", { type: "checkbox", checked: withRice });
    cb.addEventListener("change", () => onChange(cb.checked));
    return h("label", { class: "rice-check" }, cb,
      h("span", {}, h("b", {}, "Pakai nasi"), h("small", {}, "Hapus centang bila tanpa nasi (−" + rp(m.no_rice_discount) + ")")));
  }

  // pickMenu: menu biasa langsung masuk keranjang (pakai nasi bila ada pilihan nasi).
  // Menu bervarian membuka dialog pilih varian, lengkap dengan centang "Pakai nasi" bila ada.
  function pickMenu(m) {
    if (!m.variants.length) {
      addToCart(m, null, false);
      return;
    }
    let withRice = true;
    const dlg = h("dialog", { class: "dialog-sm" });
    const close = modal(dlg);
    const grid = h("div", { class: "variant-grid" });
    const paint = () => grid.replaceChildren(...m.variants.map((v) => {
      const price = Math.max(0, variantPrice(m, v) - (m.rice_optional && !withRice ? m.no_rice_discount : 0));
      return h("button", { type: "button", onclick: () => { close(); addToCart(m, v, m.rice_optional && !withRice); } },
        h("strong", {}, v.name), h("span", { class: "num" }, rp(price)));
    }));
    paint();
    App.fill(dlg,
      dialogHead("Pilih varian " + m.name, close),
      m.rice_optional ? riceBox(m, withRice, (on) => { withRice = on; paint(); }) : null,
      grid,
    );
  }

  /* ---------------- pesanan ---------------- */

  function addToCart(m, v, withoutRice) {
    const variantId = v ? v.id : null;
    // Gabungkan dengan baris yang sama hanya bila baris itu belum punya catatan,
    // agar 1 "tidak pedas" dan 1 normal tetap dua baris.
    const line = cart.find((l) => l.menuId === m.id && l.variantId === variantId && l.withoutRice === withoutRice && !l.note);
    if (line) line.qty++;
    else cart.push({
      menuId: m.id, variantId, name: m.name, variantName: v ? v.name : "",
      base: variantPrice(m, v), riceOptional: !!m.rice_optional, riceCut: m.no_rice_discount || 0,
      withoutRice, qty: 1, note: "",
    });
    renderCart();
    renderMenu();
  }

  // editLine: ketuk nama item di keranjang untuk mengganti varian atau pilihan nasi.
  function editLine(l) {
    const m = findMenu(l.menuId);
    if (!m) {
      toast("Menu ini sudah tidak tersedia, jadi pilihannya tidak bisa diubah", "error");
      return;
    }
    let variantId = l.variantId;
    let withRice = !l.withoutRice;
    const dlg = h("dialog", { class: "dialog-sm" });
    const close = modal(dlg);
    const grid = h("div", { class: "variant-grid" });
    const priceText = h("b", { class: "num" });
    const paint = () => {
      const v = m.variants.find((x) => x.id === variantId) || null;
      priceText.textContent = rp(Math.max(0, variantPrice(m, v) - (m.rice_optional && !withRice ? m.no_rice_discount : 0)));
      grid.replaceChildren(...m.variants.map((x) =>
        h("button", { type: "button", class: x.id === variantId ? "is-picked" : "", "aria-pressed": String(x.id === variantId), onclick: () => { variantId = x.id; paint(); } },
          h("strong", {}, x.name), h("span", { class: "num" }, rp(variantPrice(m, x))))));
    };
    paint();
    const save = h("button", { type: "button" }, "Simpan");
    save.addEventListener("click", () => {
      const v = m.variants.find((x) => x.id === variantId) || null;
      Object.assign(l, {
        variantId: v ? v.id : null, variantName: v ? v.name : "", base: variantPrice(m, v),
        riceOptional: !!m.rice_optional, riceCut: m.no_rice_discount || 0,
        withoutRice: !!m.rice_optional && !withRice,
      });
      close();
      renderCart();
    });
    App.fill(dlg,
      dialogHead("Ubah " + m.name, close),
      m.variants.length ? h("p", { class: "section-label" }, "Varian") : null,
      m.variants.length ? grid : null,
      m.rice_optional ? riceBox(m, withRice, (on) => { withRice = on; paint(); }) : null,
      !m.variants.length && !m.rice_optional ? h("p", { class: "muted" }, "Menu ini tidak punya pilihan. Ubah jumlah dan catatan langsung di keranjang.") : null,
      h("div", { class: "sum-row edit-price" }, h("span", {}, "Harga per porsi"), priceText),
      h("div", { class: "dialog-actions" }, h("button", { type: "button", class: "btn-light", onclick: () => close() }, "Batal"), save),
    );
  }

  const total = () => cart.reduce((t, l) => t + priceOf(l) * l.qty, 0);

  function renderCart() {
    const box = $("#cartLines");
    if (!cart.length) {
      box.replaceChildren(h("div", { class: "cart-empty" }, icon("pos"), h("b", {}, "Belum ada pesanan"), h("span", { class: "small" }, "Ketuk menu untuk menambahkan")));
    } else {
      box.replaceChildren(...cart.map((l, i) => {
        const note = h("input", { class: "note-input", value: l.note, placeholder: "+ Catatan, misal: tidak pedas", maxlength: "200", "aria-label": "Catatan " + l.name });
        note.addEventListener("input", () => (l.note = note.value));
        let rice = null;
        if (l.riceOptional) {
          const cb = h("input", { type: "checkbox", checked: !l.withoutRice, "aria-label": "Pakai nasi untuk " + l.name });
          cb.addEventListener("change", () => { l.withoutRice = !cb.checked; renderCart(); });
          rice = h("label", { class: "cl-rice" + (l.withoutRice ? " is-off" : "") }, cb, l.withoutRice ? "Tanpa nasi" : "Pakai nasi");
        }
        return h("div", { class: "cart-line" },
          h("div", {},
            h("button", { type: "button", class: "cl-name", title: "Ketuk untuk mengubah pilihan", "aria-label": "Ubah " + l.name + (l.variantName ? " " + l.variantName : ""), onclick: () => editLine(l) },
              l.name, l.variantName ? h("span", { class: "vname" }, " · " + l.variantName) : null, icon("edit", "icon cl-edit")),
            h("div", { class: "cl-each num" }, rp(priceOf(l)))),
          h("span", { class: "stepper" },
            h("button", { type: "button", "aria-label": "Kurangi " + l.name, onclick: () => changeQty(i, -1) }, icon(l.qty === 1 ? "trash" : "minus")),
            h("span", { class: "qty num" }, l.qty),
            h("button", { type: "button", "aria-label": "Tambah " + l.name, onclick: () => changeQty(i, 1) }, icon("plus"))),
          rice,
          note,
          h("div", { class: "cl-sub num" }, rp(priceOf(l) * l.qty)));
      }));
    }
    const count = cart.reduce((t, l) => t + l.qty, 0);
    $("#total").textContent = rp(total());
    $("#payBtn").disabled = !cart.length;
    $("#cartCount").textContent = count;
    $("#fabCount").textContent = count;
    $("#fabTotal").textContent = rp(total());
    $("#cartFab").classList.toggle("show", count > 0 && !cartVisible);
  }

  function changeQty(i, d) {
    cart[i].qty += d;
    if (cart[i].qty < 1) cart.splice(i, 1);
    renderCart();
    renderMenu();
  }

  /* ---------------- jenis pesanan & pembayaran ---------------- */

  function press(group, attr, value) {
    for (const b of document.querySelectorAll(group + " button")) b.setAttribute("aria-pressed", String(b.dataset[attr] === value));
  }

  function setType(t) {
    type = t;
    press("#typeSwitch", "type", t);
    for (const b of document.querySelectorAll("#typeSwitch button")) b.disabled = !!editing && b.dataset.type !== t;
    $(".dine-only").classList.toggle("hidden", t !== "dine_in");
    $(".take-only").classList.toggle("hidden", t !== "takeaway");
    refreshGrab();
  }

  function refreshGrab() {
    const grab = isGrab();
    $(".grab-only").classList.toggle("hidden", !grab);
    $("#paySwitch").classList.toggle("hidden", grab);
    $("#nameReq").classList.toggle("hidden", grab);
    $("#isGrab").disabled = !!editing;
    $("#payBtn").textContent = editing ? "Simpan perubahan" : grab ? "Kirim pesanan Grab" : "Bayar";
  }

  $("#typeSwitch").addEventListener("click", (e) => {
    const b = e.target.closest("button[data-type]");
    if (b && !b.disabled) setType(b.dataset.type);
  });
  $("#isGrab").addEventListener("change", refreshGrab);
  $("#paySwitch").addEventListener("click", (e) => {
    const b = e.target.closest("button[data-pay]");
    if (!b) return;
    pay = b.dataset.pay;
    press("#paySwitch", "pay", pay);
  });

  function clearCart() {
    cart = [];
    editing = null;
    for (const id of ["#customer", "#tableNo", "#grabCode", "#grabTotal"]) $(id).value = "";
    $("#isGrab").checked = false;
    $("#cartError").textContent = "";
    $("#editBanner").classList.add("hidden");
    $("#pageTitle").textContent = "Kasir";
    pay = "cash";
    press("#paySwitch", "pay", pay);
    setType(type);
    renderCart();
    renderMenu();
  }
  $("#clearBtn").addEventListener("click", clearCart);
  $("#cancelEdit").addEventListener("click", () => { clearCart(); history.replaceState(null, "", "/kasir"); });

  // Ubah pesanan yang masih Menunggu: dibuka dari antrean dapur atau laporan (/kasir?edit=ID).
  async function startEdit(id) {
    try {
      const o = await api("/api/orders/" + id);
      if (o.status !== "pending") {
        toast("Pesanan " + noPesanan(o.queue_number) + " sudah mulai dimasak, tidak bisa diubah", "error");
        return;
      }
      editing = o;
      cart = o.items.map((it) => {
        // Pakai harga menu saat ini bila menunya masih ada (server juga menghitung ulang saat disimpan).
        const m = findMenu(it.menu_item_id);
        const v = m ? m.variants.find((x) => x.id === it.variant_id) || null : null;
        return {
          menuId: it.menu_item_id, variantId: it.variant_id, name: it.menu_name, variantName: it.variant_name,
          base: m ? variantPrice(m, v) : it.price_at_order + (it.without_rice && m ? m.no_rice_discount : 0),
          riceOptional: m ? !!m.rice_optional : !!it.without_rice, riceCut: m ? m.no_rice_discount : 0,
          withoutRice: !!it.without_rice, qty: it.quantity, note: it.note,
        };
      });
      $("#tableNo").value = o.table_number || "";
      $("#customer").value = o.customer_name || "";
      $("#grabCode").value = o.grab_order_id || "";
      $("#grabTotal").value = o.source === "grab" && o.total !== o.subtotal ? o.total : "";
      $("#isGrab").checked = o.source === "grab";
      pay = o.payment_method === "qris" ? "qris" : "cash";
      press("#paySwitch", "pay", pay);
      $("#editBanner").classList.remove("hidden");
      $("#editLabel").textContent = "Mengubah pesanan " + noPesanan(o.queue_number);
      $("#pageTitle").textContent = "Ubah Pesanan " + noPesanan(o.queue_number);
      setType(o.source === "dine_in" ? "dine_in" : "takeaway");
      renderCart();
      renderMenu();
    } catch (e) {
      toast(e.message, "error");
    }
  }

  /* ---------------- bayar & kirim ---------------- */

  function payload(amountPaid) {
    const src = source();
    const body = {
      source: src,
      items: cart.map((l) => ({ menu_item_id: l.menuId, variant_id: l.variantId, quantity: l.qty, note: l.note.trim(), without_rice: l.withoutRice })),
    };
    if (src === "dine_in") body.table_number = $("#tableNo").value.trim();
    else body.customer_name = $("#customer").value.trim();
    if (src === "grab") {
      body.grab_order_id = $("#grabCode").value.trim();
      const gt = $("#grabTotal").value.trim();
      if (gt !== "") body.grab_total = parseInt(gt, 10);
    } else {
      body.payment_method = pay;
      body.amount_paid = pay === "cash" ? amountPaid : total();
    }
    return body;
  }

  // validate memeriksa isian wajib sebelum membuka dialog bayar.
  function validate() {
    const src = source();
    if (src === "dine_in" && !$("#tableNo").value.trim()) return ["#tableNo", "Isi nomor meja untuk pesanan makan di tempat"];
    if (src === "takeaway" && !$("#customer").value.trim()) return ["#customer", "Isi nama pelanggan untuk pesanan bawa pulang"];
    if (src === "grab" && !$("#grabCode").value.trim()) return ["#grabCode", "Isi kode pesanan Grab"];
    return null;
  }

  $("#payBtn").addEventListener("click", async () => {
    const err = $("#cartError");
    err.textContent = "";
    const invalid = validate();
    if (invalid) {
      err.textContent = invalid[1];
      $(invalid[0]).focus();
      return;
    }
    const src = source();
    if (src === "grab") return send(payload(0));
    if (pay === "qris") {
      const ok = await App.confirm("Pembayaran QRIS " + rp(total()), "Pastikan dana sudah masuk di aplikasi QRIS sebelum melanjutkan.", { yes: "Sudah dibayar" });
      if (ok) send(payload(total()));
      return;
    }
    const paid = await cashDialog(total());
    if (paid !== null) send(payload(paid));
  });

  // cashDialog meminta jumlah uang tunai yang diterima. Mengembalikan angka atau null.
  function cashDialog(sum) {
    return new Promise((resolve) => {
      const dlg = h("dialog", { class: "dialog-sm" });
      const close = modal(dlg, (v) => resolve(v ?? null));
      const input = h("input", { id: "paid", type: "number", inputmode: "numeric", min: "0", placeholder: "0" });
      const change = h("div", { class: "sum-row" });
      const ok = h("button", { type: "submit", class: "btn-big" }, "Konfirmasi pembayaran");
      const paint = () => {
        const p = parseInt(input.value, 10) || 0;
        const diff = p - sum;
        change.className = "sum-row " + (diff < 0 ? "short" : "change");
        change.replaceChildren(h("span", {}, diff < 0 ? "Uang kurang" : "Kembalian"), h("span", { class: "num" }, rp(Math.abs(diff))));
        ok.disabled = !input.value || diff < 0;
      };
      input.addEventListener("input", paint);
      const quick = (v, label) => h("button", { type: "button", class: "btn-light", onclick: () => { input.value = v; paint(); } }, label);
      const frm = h("form", { method: "dialog" },
        dialogHead("Pembayaran tunai", close),
        h("div", { class: "pay-total" }, h("small", {}, "Total tagihan"), h("b", { class: "num" }, rp(sum))),
        h("div", { class: "field" }, h("label", { for: "paid" }, "Uang diterima"), input),
        h("div", { class: "quick-cash" }, quick(sum, "Uang pas"), quick(20000, "20.000"), quick(50000, "50.000"), quick(100000, "100.000")),
        change, h("div", { class: "dialog-actions" }, ok));
      frm.addEventListener("submit", (e) => { e.preventDefault(); if (!ok.disabled) close(parseInt(input.value, 10)); });
      dlg.append(frm);
      paint();
      input.focus();
    });
  }

  async function send(body) {
    const err = $("#cartError");
    const btn = $("#payBtn");
    btn.disabled = true;
    try {
      const wasEditing = editing;
      const o = wasEditing
        ? await api(`/api/orders/${wasEditing.id}`, { method: "PUT", body })
        : await api("/api/orders", { method: "POST", body });
      clearCart();
      App.Queue.refresh();
      if (wasEditing) {
        history.replaceState(null, "", "/kasir");
        toast(`Perubahan pesanan ${noPesanan(o.queue_number)} terkirim ke dapur`, "ok");
      } else {
        doneDialog(o);
      }
    } catch (e) {
      // Pesanan tidak dikosongkan agar tidak hilang.
      err.textContent = e.message;
      if (/tidak tersedia|tidak ditemukan|varian/i.test(e.message)) loadMenu();
    } finally {
      btn.disabled = !cart.length;
    }
  }

  // doneDialog: pesanan tersimpan; tampilkan struk dan tombol cetak.
  function doneDialog(o) {
    const extra = h("div", { class: "done-hero" },
      h("span", { class: "done-icon" }, icon("check")),
      h("p", {}, "Pesanan ", h("b", {}, noPesanan(o.queue_number) + " · " + Orders_who(o)), " terkirim ke dapur"),
      o.payment_method === "cash" ? h("p", {}, "Kembalian ", h("b", { class: "num" }, rp(o.change_amount))) : null);
    Receipt.preview(o, { title: "Pesanan berhasil", extra });
  }

  function Orders_who(o) {
    if (o.source === "dine_in") return "Meja " + o.table_number;
    if (o.source === "grab") return "Grab " + o.grab_order_id;
    return o.customer_name;
  }

  $("#cartFab").addEventListener("click", () => $("#cart").scrollIntoView({ behavior: "smooth", block: "start" }));
  // Tombol melayang disembunyikan saat panel pesanan sudah terlihat di layar.
  new IntersectionObserver(([e]) => {
    cartVisible = e.isIntersecting;
    $("#cartFab").classList.toggle("show", cart.length > 0 && !cartVisible);
  }, { threshold: 0.05 }).observe($("#cart"));

  setType("dine_in");
  renderCart();
  loadMenu().then(() => {
    App.ready();
    const editId = parseInt(new URLSearchParams(location.search).get("edit"), 10);
    if (editId > 0) startEdit(editId);
  });
});
