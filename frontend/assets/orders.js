/* Kartu pesanan dipakai bersama oleh halaman dapur dan halaman kasir. */
"use strict";

const Orders = (() => {
  const { h, jam, noPesanan } = App;

  const STATUS_LABEL = {
    pending: "Menunggu",
    cooking: "Sedang Dimasak",
    done: "Selesai",
    cancelled: "Dibatalkan",
  };

  // card membuat satu kartu pesanan. actions: elemen tombol tambahan (boleh kosong).
  function card(o, actions = [], extra = null) {
    return h("article", { class: "order-card st-" + o.status },
      h("div", { class: "head" },
        h("span", { class: "no num" }, noPesanan(o.queue_number)),
        h("span", { class: "badge badge-" + o.status }, STATUS_LABEL[o.status] || o.status),
        h("span", { class: "time" }, "Masuk " + jam(o.created_at)),
      ),
      o.customer_name ? h("div", { class: "cust" }, o.customer_name) : null,
      h("ul", {}, (o.items || []).map((it) =>
        h("li", {},
          h("span", { class: "item-qty" }, it.quantity + "× "),
          it.menu_name,
          it.variant_name ? h("span", { class: "variant" }, " — " + it.variant_name) : null,
          it.note ? h("span", { class: "note" }, "Catatan: " + it.note) : null,
        ))),
      extra,
      actions.length ? h("div", { class: "actions" }, actions) : null,
    );
  }

  return { card, STATUS_LABEL };
})();
