"use strict";

document.addEventListener("DOMContentLoaded", () => {
  const { $, h, api, rp, noPesanan, toast, confirm, poll } = App;

  let categories = [];
  let activeCat = null;
  // Baris keranjang: {key, menuId, variantId, name, variantName, price, qty, note}
  let cart = [];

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

    tabs.replaceChildren(...categories.map((c) =>
      h("button", {
        type: "button", "aria-pressed": String(c.id === activeCat),
        onclick: () => { activeCat = c.id; renderMenu(); },
      }, c.name)));

    const cat = categories.find((c) => c.id === activeCat);
    grid.replaceChildren(...cat.menus.map((m) =>
      h("button", { type: "button", class: "menu-card", onclick: () => pickMenu(m) },
        h("span", { class: "name" }, m.name),
        m.variants.length
          ? h("span", { class: "tag" }, m.variants.length + " pilihan")
          : null,
        h("span", { class: "price num" }, priceLabel(m)),
      )));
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
      h("h2", {}, "Pilih " + m.name),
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
    const key = m.id + ":" + (v ? v.id : 0);
    const line = cart.find((l) => l.key === key && !l.note);
    if (line) line.qty++;
    else cart.push({
      key, menuId: m.id, variantId: v ? v.id : null, name: m.name,
      variantName: v ? v.name : "", price: v && v.price !== null ? v.price : m.price, qty: 1, note: "",
    });
    renderCart();
  }

  const total = () => cart.reduce((t, l) => t + l.price * l.qty, 0);

  function renderCart() {
    const box = $("#cartLines");
    if (!cart.length) {
      box.replaceChildren(h("p", { class: "cart-empty" }, "Pilih menu di sebelah kiri."));
    } else {
      box.replaceChildren(...cart.map((l, i) => {
        const note = h("input", { value: l.note, placeholder: "Catatan, misal: tanpa sayur", maxlength: "200", "aria-label": "Catatan " + l.name });
        note.addEventListener("input", () => (l.note = note.value));
        return h("div", { class: "cart-line" },
          h("div", { class: "row1" },
            h("span", {}, l.name, l.variantName ? " — " + l.variantName : ""),
            h("span", { class: "num" }, rp(l.price * l.qty))),
          h("div", { class: "row2" },
            h("button", { type: "button", class: "qty-btn", "aria-label": "Kurangi " + l.name, onclick: () => changeQty(i, -1) }, "−"),
            h("span", { class: "qty num" }, l.qty),
            h("button", { type: "button", class: "qty-btn", "aria-label": "Tambah " + l.name, onclick: () => changeQty(i, 1) }, "+"),
            h("span", { class: "muted num" }, "@ " + rp(l.price))),
          note);
      }));
    }
    $("#total").textContent = rp(total());
    $("#confirmBtn").disabled = !cart.length;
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

  function clearCart() {
    cart = [];
    $("#customer").value = "";
    $("#paid").value = "";
    $("#cartError").textContent = "";
    renderCart();
  }
  $("#clearBtn").addEventListener("click", clearCart);

  $("#confirmBtn").addEventListener("click", async () => {
    const err = $("#cartError");
    err.textContent = "";
    const customer = $("#customer").value.trim();
    const paid = parseInt($("#paid").value, 10) || 0;

    if (!customer) { err.textContent = "Isi nama pelanggan atau nomor meja"; $("#customer").focus(); return; }
    if (paid < total()) { err.textContent = "Uang diterima kurang dari total"; $("#paid").focus(); return; }

    const btn = $("#confirmBtn");
    btn.disabled = true;
    try {
      const o = await api("/api/orders", {
        method: "POST",
        body: {
          customer_name: customer,
          payment_method: "cash",
          amount_paid: paid,
          items: cart.map((l) => ({
            menu_item_id: l.menuId, variant_id: l.variantId, quantity: l.qty, note: l.note.trim(),
          })),
        },
      });
      toast(`Pesanan ${noPesanan(o.queue_number)} terkirim ke dapur. Kembalian ${rp(o.change_amount)}`, "ok");
      clearCart();
      loadOrders();
      loadStats();
    } catch (e) {
      // Keranjang tidak dikosongkan agar pesanan tidak hilang (NFR-03).
      err.textContent = e.message;
      if (/tidak tersedia|tidak ditemukan|varian/i.test(e.message)) loadMenu();
    } finally {
      btn.disabled = !cart.length;
    }
  });

  /* ---------------- pesanan aktif & ringkasan ---------------- */

  async function cancelOrder(o) {
    const ok = await confirm(`Batalkan pesanan ${noPesanan(o.queue_number)}?`,
      "Pesanan akan hilang dari antrean dapur dan tidak dihitung sebagai pemasukan.",
      { yes: "Batalkan Pesanan", danger: true });
    if (!ok) return;
    try {
      await api(`/api/orders/${o.id}`, { method: "DELETE" });
      toast("Pesanan dibatalkan", "ok");
    } catch (e) {
      toast(e.message, "error");
    }
    loadOrders();
    loadStats();
  }

  async function loadOrders() {
    try {
      const res = await api("/api/orders?active=1&limit=100");
      const box = $("#activeOrders");
      const orders = res.data || [];
      if (!orders.length) {
        box.replaceChildren(h("p", { class: "muted" }, "Tidak ada pesanan yang sedang menunggu atau dimasak."));
        return;
      }
      box.replaceChildren(...orders.map((o) => {
        const actions = o.status === "pending"
          ? [h("button", { type: "button", class: "btn-danger", onclick: () => cancelOrder(o) }, "Batalkan")]
          : [];
        return Orders.card(o, actions, h("div", { class: "num" }, "Total " + rp(o.total)));
      }));
    } catch (e) {
      /* banner koneksi sudah menjelaskan */
    }
  }

  async function loadStats() {
    try {
      const r = await api("/api/reports/daily");
      $("#stats").replaceChildren(...[
        ["Jumlah pesanan", r.total_orders - r.cancelled_orders],
        ["Pemasukan", rp(r.net_revenue)],
        ["Dibatalkan", r.cancelled_orders],
      ].map(([k, v]) => h("div", { class: "stat" }, h("div", { class: "k" }, k), h("div", { class: "v num" }, v))));
    } catch (e) {
      /* abaikan */
    }
  }

  renderCart();
  loadMenu();
  loadStats();
  poll(loadOrders, 3000);
});
