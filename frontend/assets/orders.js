/* Kartu pesanan dan dialog yang dipakai bersama halaman antrean dapur dan laporan. */
"use strict";

const Orders = (() => {
  const { h, jam, noPesanan, api, toast, icon, modal, tglSingkat } = App;

  const STATUS_LABEL = {
    pending: "Menunggu",
    cooking: "Dimasak",
    done: "Selesai",
    cancelled: "Dibatalkan",
  };

  // who: siapa pemilik pesanan — "Meja 4", "Budi", atau "Grab GF-123".
  function who(o) {
    if (o.source === "dine_in") return o.table_number ? "Meja " + o.table_number : "Makan di tempat";
    if (o.source === "grab") return "Grab " + o.grab_order_id;
    return o.customer_name || "Bawa pulang";
  }

  function kindBadge(o) {
    if (o.source === "grab") return h("span", { class: "badge badge-grab" }, "Grab");
    if (o.source === "takeaway") return h("span", { class: "badge badge-takeaway" }, "Bawa pulang");
    return h("span", { class: "badge badge-dinein" }, "Makan di tempat");
  }

  const statusBadge = (o) => h("span", { class: "badge badge-" + o.status }, STATUS_LABEL[o.status] || o.status);

  // card membuat satu kartu pesanan. actions: tombol; extra: elemen tambahan di bawah item.
  function card(o, actions = [], extra = null, cls = "") {
    return h("article", { class: "order-card st-" + o.status + (cls ? " " + cls : "") },
      h("div", { class: "oc-head" },
        h("span", { class: "oc-no num" }, noPesanan(o.queue_number)),
        h("span", { class: "oc-who" }, who(o)),
        h("span", { class: "oc-time" }, jam(o.confirmed_at || o.created_at))),
      h("div", { class: "oc-badges" },
        kindBadge(o), statusBadge(o),
        o.source === "grab" && o.customer_name ? h("span", { class: "badge" }, o.customer_name) : null,
        o.is_edited ? h("span", { class: "badge badge-edited" }, "Diubah") : null,
        o.order_date && o.order_date !== App.today() ? h("span", { class: "badge badge-pending" }, tglSingkat(o.order_date)) : null),
      h("ul", { class: "oc-items" }, (o.items || []).map((it) =>
        h("li", {},
          h("span", { class: "oc-qty num" }, it.quantity + "×"),
          h("span", {}, it.menu_name,
            it.variant_name ? h("span", { class: "variant" }, " · " + it.variant_name) : null,
            it.without_rice ? h("span", { class: "badge badge-norice" }, "Tanpa nasi") : null,
            it.note ? h("span", { class: "note" }, it.note) : null)))),
      o.status === "cancelled" && o.cancel_reason ? h("div", { class: "cancel-reason" }, "Alasan batal: " + o.cancel_reason) : null,
      extra,
      actions.length ? h("div", { class: "oc-actions" }, actions) : null,
    );
  }

  // setPickedUp: tandai pesanan Selesai sudah diambil pelanggan (atau urungkan).
  async function setPickedUp(o, picked) {
    try {
      await api(`/api/orders/${o.id}/pickup`, { method: picked ? "POST" : "DELETE" });
      if (!picked) toast(noPesanan(o.queue_number) + " kembali ke Siap diambil", "ok");
    } catch (e) {
      toast(e.message, "error");
    }
    await App.Queue.refresh();
  }

  // pickupBtn: tombol "Sudah diambil" untuk kasir; pesanan hilang dari Siap diambil, bisa diurungkan dari notifikasi.
  function pickupBtn(o, onDone) {
    const b = h("button", { type: "button", class: "btn-green btn-small" }, icon("check"), "Sudah diambil");
    b.addEventListener("click", async () => {
      b.disabled = true;
      try {
        await api(`/api/orders/${o.id}/pickup`, { method: "POST" });
        if (onDone) onDone(o);
        else toast(noPesanan(o.queue_number) + " · " + who(o) + " sudah diambil", "ok", { label: "Urungkan", onClick: () => setPickedUp(o, false) });
      } catch (e) {
        toast(e.message, "error");
        b.disabled = false;
      }
      await App.Queue.refresh();
    });
    return b;
  }

  const receiptBtn = (o) =>
    h("button", { type: "button", class: "btn-light btn-small", onclick: () => Receipt.preview(o) }, icon("receipt"), "Struk");

  const CANCEL_REASONS = ["Pelanggan tidak jadi", "Salah input", "Menu habis"];

  // cancelDialog menanyakan alasan lalu membatalkan pesanan. Mengembalikan true bila berhasil.
  function cancelDialog(o) {
    return new Promise((resolve) => {
      const input = h("input", { id: "cancelReason", maxlength: "200", placeholder: "Tulis alasan singkat", autocomplete: "off" });
      const err = h("p", { class: "error-text", role: "alert" });
      const yes = h("button", { type: "submit", class: "btn-danger" }, "Batalkan Pesanan");
      const dlg = h("dialog", { class: "dialog-sm" });
      const close = modal(dlg, (v) => resolve(!!v));

      const frm = h("form", { method: "dialog" },
        h("h2", {}, "Batalkan pesanan " + noPesanan(o.queue_number) + "?"),
        h("p", { class: "muted" }, "Pesanan hilang dari antrean dapur dan tidak dihitung sebagai pemasukan."),
        h("div", { class: "field" },
          h("label", { for: "cancelReason" }, "Alasan"),
          h("div", { class: "chip-row" }, CANCEL_REASONS.map((r) =>
            h("button", { type: "button", class: "chip", onclick: () => { input.value = r; input.focus(); } }, r))),
          input),
        err,
        h("div", { class: "dialog-actions" },
          h("button", { type: "button", class: "btn-light", onclick: () => close(false) }, "Kembali"),
          yes),
      );
      dlg.append(frm);

      frm.addEventListener("submit", async (e) => {
        e.preventDefault();
        if (!input.value.trim()) { err.textContent = "Tulis alasan pembatalan"; input.focus(); return; }
        yes.disabled = true;
        try {
          await api(`/api/orders/${o.id}/cancel`, { method: "POST", body: { reason: input.value.trim() } });
          toast("Pesanan " + noPesanan(o.queue_number) + " dibatalkan", "ok");
          close(true);
        } catch (ex) {
          err.textContent = ex.message;
          yes.disabled = false;
        }
      });
    });
  }

  return { card, who, kindBadge, statusBadge, receiptBtn, pickupBtn, setPickedUp, cancelDialog, STATUS_LABEL };
})();
