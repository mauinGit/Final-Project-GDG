"use strict";

document.addEventListener("DOMContentLoaded", async () => {
  const { $, h, api, rp, noPesanan, tanggalJam } = App;
  const box = $("#receipt");
  const id = parseInt(location.pathname.split("/").pop(), 10);
  const autoPrint = new URLSearchParams(location.search).get("print") === "1";

  $("#printBtn").addEventListener("click", () => window.print());
  $("#closeBtn").addEventListener("click", () => {
    if (window.opener) window.close();
    else history.length > 1 ? history.back() : (location.href = "/kasir");
  });

  const row = (left, right, cls) => h("div", { class: "row" + (cls ? " " + cls : "") }, h("span", {}, left), h("span", {}, right));

  try {
    const o = await api("/api/orders/" + id);
    const grab = o.source === "grab";
    box.replaceChildren(h("div", {},
      h("p", { class: "center shop" }, "Kedai Mang Robin"),
      h("p", { class: "center" }, "Indralaya"),
      h("hr"),
      h("p", { class: "center big" }, noPesanan(o.queue_number)),
      h("p", { class: "center" }, grab ? h("span", { class: "grab" }, "GRAB " + o.grab_order_id) : "Di Tempat"),
      h("p", { class: "center" }, tanggalJam(o.confirmed_at || o.created_at)),
      o.customer_name ? h("p", { class: "center" }, o.customer_name) : null,
      o.status === "cancelled" ? h("p", { class: "void" }, "DIBATALKAN") : null,
      h("hr"),
      o.items.map((it) => [
        h("p", { class: "item-name" }, it.menu_name + (it.variant_name ? " (" + it.variant_name + ")" : "")),
        row(it.quantity + " x " + rp(it.price_at_order), rp(it.quantity * it.price_at_order)),
        it.note ? h("p", { class: "item-note" }, "* " + it.note) : null,
      ]),
      h("hr"),
      grab && o.total !== o.subtotal ? row("Harga menu", rp(o.subtotal)) : null,
      row("TOTAL", rp(o.total), "total"),
      grab
        ? row("Bayar", "Grab")
        : [row("Tunai", rp(o.amount_paid)), row("Kembalian", rp(o.change_amount))],
      h("hr"),
      h("p", { class: "center" }, "Terima kasih"),
    ));
    document.title = "Struk " + noPesanan(o.queue_number) + " · Kedai Mang Robin";

    if (autoPrint) {
      window.addEventListener("afterprint", () => { if (window.opener) window.close(); });
      setTimeout(() => window.print(), 200);
    }
  } catch (e) {
    box.replaceChildren(h("p", {}, e.message));
  }
});
