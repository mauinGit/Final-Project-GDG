"use strict";

document.addEventListener("DOMContentLoaded", () => {
  const { $, h, api, rp, noPesanan, toast, poll, today, icon, thumb } = App;

  let categories = [];
  let activeCat = null;
  // Baris keranjang: {menuId, variantId, name, variantName, price, qty, note}
  let cart = [];
  let mode = "dine_in"; // dine_in | grab
  let editing = null; // pesanan yang sedang diubah (FR-20)
  let cartVisible = false;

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

  function renderMenu() {
    const tabs = $("#catTabs");
    const grid = $("#menuGrid");

    if (!categories.length) {
      tabs.replaceChildren();
      grid.replaceChildren(h("p", { class: "empty-state" },
        "Belum ada menu yang tersedia. Tambahkan di halaman Kelola Menu."));
      return;
    }

    const q = $("#menuSearch").value.trim().toLowerCase();
    tabs.classList.toggle("hidden", !!q);
    tabs.replaceChildren(...categories.map((c) =>
      h("button", {
        type: "button", "aria-pressed": String(c.id === activeCat),
        onclick: () => { activeCat = c.id; renderMenu(); },
      }, h("span", { class: "chip-art" }, icon(c.icon || "makanan", "art")), c.name)));

    // Saat mencari, tampilkan hasil dari semua kategori.
    const shown = q
      ? categories.flatMap((c) => c.menus.filter((m) => m.name.toLowerCase().includes(q)).map((m) => [m, c]))
      : categories.find((c) => c.id === activeCat).menus.map((m) => [m, categories.find((c) => c.id === activeCat)]);
    if (!shown.length) {
      grid.replaceChildren(h("p", { class: "empty-state" }, "Menu “" + q + "” tidak ditemukan."));
      return;
    }
    grid.replaceChildren(...shown.map(([m, c]) =>
      h("button", { type: "button", class: "menu-card", onclick: () => pickMenu(m), "aria-label": "Tambah " + m.name },
        thumb(m, c.icon),
        h("span", { class: "info" },
          h("span", { class: "name" }, m.name),
          m.variants.length ? h("span", { class: "tag" }, m.variants.length + " pilihan") : null,
          h("span", { class: "price num" }, priceLabel(m))),
        h("span", { class: "add", "aria-hidden": "true" }, icon("plus")),
      )));
  }

  $("#menuSearch").addEventListener("input", renderMenu);

  // menuInfo mencari foto & jenis kategori sebuah menu (untuk gambar kecil di keranjang).
  function menuInfo(menuId) {
    for (const c of categories) {
      const m = c.menus.find((x) => x.id === menuId);
      if (m) return { menu: m, kind: c.icon };
    }
    return { menu: null, kind: "makanan" };
  }

  function priceLabel(m) {
    if (!m.variants.length) return rp(m.price);
    const prices = m.variants.map((v) => (v.price === null ? m.price : v.price));
    const lo = Math.min(...prices);
    const hi = Math.max(...prices);
    return lo === hi ? rp(lo) : rp(lo) + " – " + rp(hi);
  }

  function pickMenu(m) {
    if (!m.variants.length) {
      addToCart(m, null);
      return;
    }
    const dlg = h("dialog", {},
      h("h2", {}, "Pilih varian " + m.name),
      h("div", { class: "variant-grid" }, m.variants.map((v) =>
        h("button", { type: "button", onclick: () => { close(); addToCart(m, v); } },
          h("strong", {}, v.name),
          h("span", { class: "num" }, rp(v.price === null ? m.price : v.price))))),
      h("div", { class: "dialog-actions" },
        h("button", { type: "button", class: "btn-light", onclick: () => close() }, "Batal")),
    );
    function close() { dlg.close(); dlg.remove(); }
    dlg.addEventListener("cancel", (e) => { e.preventDefault(); close(); });
    document.body.append(dlg);
    dlg.showModal();
  }

  /* ---------------- keranjang ---------------- */

  function addToCart(m, v) {
    const variantId = v ? v.id : null;
    // Gabungkan dengan baris yang sama hanya bila baris itu belum punya catatan,
    // agar 1 "tanpa sayur" dan 1 normal tetap dua baris.
    const line = cart.find((l) => l.menuId === m.id && l.variantId === variantId && !l.note);
    if (line) line.qty++;
    else cart.push({
      menuId: m.id, variantId, name: m.name, variantName: v ? v.name : "",
      price: v && v.price !== null ? v.price : m.price, qty: 1, note: "",
    });
    renderCart();
  }

  const total = () => cart.reduce((t, l) => t + l.price * l.qty, 0);

  function renderCart() {
    const box = $("#cartLines");
    if (!cart.length) {
      box.replaceChildren(h("div", { class: "cart-empty" }, icon("bag"), "Belum ada menu. Ketuk menu untuk menambahkan."));
    } else {
      box.replaceChildren(...cart.map((l, i) => {
        const note = h("input", { class: "note-input", value: l.note, placeholder: "+ Catatan, misal: tanpa sayur", maxlength: "200", "aria-label": "Catatan " + l.name });
        note.addEventListener("input", () => (l.note = note.value));
        const info = menuInfo(l.menuId);
        return h("div", { class: "cart-line" },
          thumb(info.menu, info.kind, "thumb thumb-sm"),
          h("div", { class: "row1" },
            h("span", {}, l.name, l.variantName ? h("span", { class: "vname" }, " · " + l.variantName) : null),
            h("span", { class: "num" }, rp(l.price * l.qty))),
          h("div", { class: "row2" },
            h("span", { class: "stepper" },
              h("button", { type: "button", class: "qty-btn", "aria-label": "Kurangi " + l.name, onclick: () => changeQty(i, -1) }, icon(l.qty === 1 ? "trash" : "minus")),
              h("span", { class: "qty num" }, l.qty),
              h("button", { type: "button", class: "qty-btn", "aria-label": "Tambah " + l.name, onclick: () => changeQty(i, 1) }, icon("plus"))),
            h("span", { class: "each num" }, "@ " + rp(l.price))),
          note);
      }));
    }
    $("#total").textContent = rp(total());
    $("#confirmBtn").disabled = !cart.length;
    const count = cart.reduce((t, l) => t + l.qty, 0);
    $("#cartCount").textContent = count;
    $("#fabCount").textContent = count;
    $("#fabTotal").textContent = rp(total());
    $("#cartFab").classList.toggle("show", count > 0 && !cartVisible);
    renderChange();
  }

  function changeQty(i, d) {
    cart[i].qty += d;
    if (cart[i].qty < 1) cart.splice(i, 1);
    renderCart();
  }

  function renderChange() {
    const row = $("#changeRow");
    const paid = parseInt($("#paid").value, 10) || 0;
    if (!cart.length || !$("#paid").value) {
      row.className = "sum-row";
      row.replaceChildren();
      return;
    }
    const diff = paid - total();
    row.className = "sum-row " + (diff < 0 ? "short" : "change");
    row.replaceChildren(h("span", {}, diff < 0 ? "Uang kurang" : "Kembalian"), h("span", { class: "num" }, rp(Math.abs(diff))));
  }

  $("#paid").addEventListener("input", renderChange);
  $("#quickCash").addEventListener("click", (e) => {
    const b = e.target.closest("button[data-cash]");
    if (!b) return;
    $("#paid").value = b.dataset.cash === "exact" ? total() : b.dataset.cash;
    renderChange();
  });

  /* ---------------- mode: Di Tempat / Grab / Ubah ---------------- */

  function setMode(m) {
    mode = m;
    for (const b of document.querySelectorAll("#modeSwitch button")) {
      b.setAttribute("aria-pressed", String(b.dataset.mode === m));
      b.disabled = !!editing && b.dataset.mode !== m;
    }
    for (const el of document.querySelectorAll(".grab-only")) el.classList.toggle("hidden", m !== "grab");
    for (const el of document.querySelectorAll(".cash-only")) el.classList.toggle("hidden", m === "grab");
    $(".cart").classList.toggle("is-grab", m === "grab");
    updateLabels();
  }

  function updateLabels() {
    const btn = $("#confirmBtn");
    if (editing) btn.textContent = "Simpan Perubahan";
    else btn.textContent = mode === "grab" ? "Konfirmasi Pesanan Grab" : "Konfirmasi Pesanan";
    $("#pageTitle").textContent = editing ? "Ubah Pesanan " + noPesanan(editing.queue_number) : "Pesanan Baru";
    $("#editBanner").classList.toggle("hidden", !editing);
    if (editing) $("#editLabel").textContent = "Mengubah pesanan " + noPesanan(editing.queue_number);
  }

  $("#modeSwitch").addEventListener("click", (e) => {
    const b = e.target.closest("button[data-mode]");
    if (b && !b.disabled) setMode(b.dataset.mode);
  });

  function clearCart() {
    cart = [];
    editing = null;
    for (const id of ["#customer", "#paid", "#grabCode", "#grabTotal"]) $(id).value = "";
    $("#cartError").textContent = "";
    setMode(mode);
    renderCart();
  }
  $("#clearBtn").addEventListener("click", clearCart);
  $("#cancelEdit").addEventListener("click", clearCart);

  function startEdit(o) {
    editing = o;
    cart = o.items.map((it) => ({
      menuId: it.menu_item_id, variantId: it.variant_id, name: it.menu_name, variantName: it.variant_name,
      price: it.price_at_order, qty: it.quantity, note: it.note,
    }));
    $("#customer").value = o.customer_name || "";
    $("#grabCode").value = o.grab_order_id || "";
    $("#grabTotal").value = o.source === "grab" && o.total !== o.subtotal ? o.total : "";
    $("#paid").value = o.source === "grab" ? "" : o.amount_paid;
    $("#cartError").textContent = "";
    setMode(o.source);
    renderCart();
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  /* ---------------- konfirmasi ---------------- */

  function payload() {
    const body = {
      source: mode,
      customer_name: $("#customer").value.trim(),
      items: cart.map((l) => ({ menu_item_id: l.menuId, variant_id: l.variantId, quantity: l.qty, note: l.note.trim() })),
    };
    if (mode === "grab") {
      body.grab_order_id = $("#grabCode").value.trim();
      const gt = $("#grabTotal").value.trim();
      if (gt !== "") body.grab_total = parseInt(gt, 10);
    } else {
      body.amount_paid = parseInt($("#paid").value, 10) || 0;
    }
    return body;
  }

  function validate(body) {
    if (mode === "grab") {
      if (!body.grab_order_id) return ["#grabCode", "Isi Kode Pesanan Grab"];
      if ("grab_total" in body && (isNaN(body.grab_total) || body.grab_total < 0)) return ["#grabTotal", "Total Grab tidak valid"];
    } else if (body.amount_paid < total()) {
      return ["#paid", "Uang diterima kurang dari total"];
    }
    return null;
  }

  $("#confirmBtn").addEventListener("click", async () => {
    const err = $("#cartError");
    err.textContent = "";
    const body = payload();
    const invalid = validate(body);
    if (invalid) {
      err.textContent = invalid[1];
      $(invalid[0]).focus();
      return;
    }

    const btn = $("#confirmBtn");
    btn.disabled = true;
    try {
      const wasEditing = editing;
      const o = wasEditing
        ? await api(`/api/orders/${wasEditing.id}`, { method: "PUT", body })
        : await api("/api/orders", { method: "POST", body });
      clearCart();
      loadOrders();
      loadStats();
      if (wasEditing) toast(`Perubahan pesanan ${noPesanan(o.queue_number)} terkirim ke dapur`, "ok");
      else doneDialog(o);
    } catch (e) {
      // Keranjang tidak dikosongkan agar pesanan tidak hilang (NFR-03).
      err.textContent = e.message;
      if (/tidak tersedia|tidak ditemukan|varian/i.test(e.message)) loadMenu();
    } finally {
      btn.disabled = !cart.length;
    }
  });

  // doneDialog: pesanan tersimpan. Satu klik lagi untuk mencetak struk (FR-23).
  function doneDialog(o) {
    const printBtn = h("button", { type: "button" }, icon("printer"), "Cetak Struk");
    const dlg = h("dialog", { class: "done-dialog" },
      h("div", { class: "done-icon" }, icon("check")),
      h("h2", {}, "Pesanan " + noPesanan(o.queue_number) + " terkirim ke dapur"),
      o.source === "grab"
        ? h("p", { class: "big-line" }, "Grab ", h("strong", {}, o.grab_order_id), " · Total ", h("strong", { class: "num" }, rp(o.total)))
        : h("p", { class: "big-line" }, "Kembalian ", h("strong", { class: "num" }, rp(o.change_amount))),
      h("div", { class: "dialog-actions" },
        h("button", { type: "button", class: "btn-light", onclick: () => close() }, "Tutup"),
        printBtn),
    );
    printBtn.addEventListener("click", () => { Orders.printReceipt(o); close(); });
    function close() { dlg.close(); dlg.remove(); }
    dlg.addEventListener("cancel", (e) => { e.preventDefault(); close(); });
    document.body.append(dlg);
    dlg.showModal();
    printBtn.focus();
  }

  /* ---------------- pesanan aktif & ringkasan ---------------- */

  async function loadOrders() {
    try {
      const [active, done] = await Promise.all([
        api("/api/orders?active=1&limit=100"),
        api(`/api/orders?status=done&date=${today()}&limit=12`),
      ]);
      renderList($("#activeOrders"), active.data || [], "Tidak ada pesanan yang sedang menunggu atau dimasak.");
      renderList($("#doneOrders"), done.data || [], "Belum ada pesanan selesai hari ini.");
    } catch (e) {
      /* banner koneksi sudah menjelaskan */
    }
  }

  function renderList(box, orders, emptyText) {
    // Lewati render bila data sama, supaya tombol tidak berganti saat sedang diketuk.
    const key = JSON.stringify(orders);
    if (box.dataset.key === key) return;
    box.dataset.key = key;
    if (!orders.length) {
      box.replaceChildren(h("p", { class: "muted" }, emptyText));
      return;
    }
    box.replaceChildren(...orders.map((o) => {
      const actions = [h("button", { type: "button", class: "btn-light btn-small", onclick: () => Orders.printReceipt(o) }, icon("printer"), "Struk")];
      if (o.status === "pending") {
        actions.unshift(
          h("button", { type: "button", class: "btn-light btn-small", onclick: () => startEdit(o) }, icon("edit"), "Ubah"),
          h("button", { type: "button", class: "btn-danger btn-small", onclick: () => cancel(o) }, icon("close"), "Batalkan"));
      }
      return Orders.card(o, actions, h("div", { class: "num total-line" }, "Total " + rp(o.total)));
    }));
  }

  async function cancel(o) {
    if (await Orders.cancelDialog(o)) {
      if (editing && editing.id === o.id) clearCart();
      loadOrders();
      loadStats();
    }
  }

  async function loadStats() {
    try {
      const r = await api("/api/reports/daily");
      $("#stats").replaceChildren(...[
        ["Pemasukan hari ini", rp(r.income), ""],
        ["Pengeluaran hari ini", rp(r.expenses), ""],
        [r.profit < 0 ? "Rugi hari ini" : "Laba hari ini", rp(Math.abs(r.profit)), r.profit < 0 ? "neg" : "pos"],
        ["Jumlah pesanan", r.total_orders, ""],
      ].map(([k, v, cls]) => h("div", { class: "stat " + cls }, h("div", { class: "k" }, k), h("div", { class: "v num" }, v))));
    } catch (e) {
      /* abaikan */
    }
  }

  $("#cartFab").addEventListener("click", () => $("#cart").scrollIntoView({ behavior: "smooth", block: "start" }));
  // Tombol melayang disembunyikan saat keranjang sudah terlihat di layar.
  new IntersectionObserver(([e]) => {
    cartVisible = e.isIntersecting;
    $("#cartFab").classList.toggle("show", cart.length > 0 && !cartVisible);
  }, { threshold: 0.05 }).observe($("#cart"));

  setMode("dine_in");
  renderCart();
  loadMenu();
  loadStats();
  poll(loadOrders, 3000);
  setInterval(() => { if (!document.hidden) loadStats(); }, 30000);
});
