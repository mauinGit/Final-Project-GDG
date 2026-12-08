/* Kartu pesanan dan dialog yang dipakai bersama halaman kasir, riwayat, dan dapur. */
"use strict";

const Orders = (() => {
  const { h, jam, noPesanan, api, toast } = App;

  const STATUS_LABEL = {
    pending: "Menunggu",
    cooking: "Sedang Dimasak",
    done: "Selesai",
    cancelled: "Dibatalkan",
  };

  const SOURCE_LABEL = { dine_in: "Di Tempat", grab: "Grab" };

  // tglPendek: "7 Des" — penanda pesanan dari hari sebelumnya yang belum selesai.
  const tglPendek = (d) => new Date(d + "T12:00:00+07:00").toLocaleDateString("id-ID", { day: "numeric", month: "short", timeZone: "Asia/Jakarta" });

  function sourceBadge(o) {
    return o.source === "grab"
      ? h("span", { class: "badge badge-grab" }, "GRAB")
      : h("span", { class: "badge badge-dinein" }, "Di Tempat");
  }

  // card membuat satu kartu pesanan. actions: tombol tambahan; extra: elemen tambahan di bawah item.
  function card(o, actions = [], extra = null, cls = "") {
    return h("article", { class: "order-card st-" + o.status + (o.source === "grab" ? " is-grab" : "") + (cls ? " " + cls : "") },
      h("div", { class: "head" },
        h("span", { class: "no num" }, noPesanan(o.queue_number)),
        sourceBadge(o),
        h("span", { class: "badge badge-" + o.status }, STATUS_LABEL[o.status] || o.status),
        o.is_edited ? h("span", { class: "badge badge-edited" }, "Diubah") : null,
      ),
      h("div", { class: "meta" },
        h("span", { class: "time" }, "Masuk " + jam(o.confirmed_at || o.created_at)),
        o.order_date && o.order_date !== App.today()
          ? h("span", { class: "badge badge-pending" }, "Pesanan " + tglPendek(o.order_date))
          : null,
        o.grab_order_id ? h("span", { class: "grab-code" }, o.grab_order_id) : null,
      ),
      o.customer_name ? h("div", { class: "cust" }, o.customer_name) : null,
      h("ul", {}, (o.items || []).map((it) =>
        h("li", {},
          h("span", { class: "item-qty" }, it.quantity + "× "),
          it.menu_name,
          it.variant_name ? h("span", { class: "variant" }, " — " + it.variant_name) : null,
          it.note ? h("span", { class: "note" }, "Catatan: " + it.note) : null,
        ))),
      o.status === "cancelled" && o.cancel_reason ? h("div", { class: "cancel-reason" }, "Alasan batal: " + o.cancel_reason) : null,
      extra,
      actions.length ? h("div", { class: "actions" }, actions) : null,
    );
  }

  // printReceipt membuka struk di jendela baru dan langsung mencetaknya.
  function printReceipt(o) {
    const w = window.open("/struk/" + o.id + "?print=1", "struk", "width=420,height=640");
    if (!w) location.href = "/struk/" + o.id + "?print=1";
  }

  const CANCEL_REASONS = ["Pelanggan tidak jadi", "Salah input", "Menu habis"];

  // cancelDialog menanyakan alasan lalu membatalkan pesanan. Mengembalikan true bila berhasil.
  function cancelDialog(o) {
    return new Promise((resolve) => {
      const input = h("input", { id: "cancelReason", maxlength: "200", placeholder: "Tulis alasan singkat", autocomplete: "off" });
      const err = h("p", { class: "error-text", role: "alert" });
      const yes = h("button", { type: "submit", class: "btn-danger" }, "Batalkan Pesanan");

      const frm = h("form", { method: "dialog" },
        h("h2", {}, "Batalkan pesanan " + noPesanan(o.queue_number) + "?"),
        h("p", {}, "Pesanan akan hilang dari antrean dapur dan tidak dihitung sebagai pemasukan."),
        h("div", { class: "field" },
          h("label", { for: "cancelReason" }, "Alasan"),
          h("div", { class: "chip-row" }, CANCEL_REASONS.map((r) =>
            h("button", { type: "button", class: "btn-light btn-small", onclick: () => { input.value = r; input.focus(); } }, r))),
          input),
        err,
        h("div", { class: "dialog-actions" },
          h("button", { type: "button", class: "btn-light", onclick: () => close(false) }, "Kembali"),
          yes),
      );
      const dlg = h("dialog", {}, frm);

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

      function close(v) { dlg.close(); dlg.remove(); resolve(v); }
      dlg.addEventListener("cancel", (e) => { e.preventDefault(); close(false); });
      document.body.append(dlg);
      dlg.showModal();
    });
  }

  return { card, sourceBadge, printReceipt, cancelDialog, STATUS_LABEL, SOURCE_LABEL };
})();
