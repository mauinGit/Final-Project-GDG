"use strict";

document.addEventListener("DOMContentLoaded", async () => {
  const { $, h, api, toast, me, poll } = App;
  const box = $("#queue");

  let role = "";
  try {
    role = (await me()).role;
  } catch (e) {
    /* api() sudah mengarahkan ke /login bila sesi habis */
  }
  const isKoki = role === "koki";
  if (!isKoki) {
    $("#kasirNav").classList.remove("hidden");
    $("#readOnlyNote").classList.remove("hidden");
  }

  async function setStatus(o, status, btn) {
    btn.disabled = true;
    try {
      await api(`/api/orders/${o.id}/status`, { method: "PATCH", body: { status } });
    } catch (e) {
      toast(e.message, "error");
    }
    await load();
  }

  function actionsFor(o) {
    if (!isKoki) return [];
    if (o.status === "pending") {
      const b = h("button", { type: "button", class: "btn-big" }, "Mulai Masak");
      b.addEventListener("click", () => setStatus(o, "cooking", b));
      return [b];
    }
    if (o.status === "cooking") {
      const b = h("button", { type: "button", class: "btn-big" }, "Selesai");
      b.addEventListener("click", () => setStatus(o, "done", b));
      return [b];
    }
    return [];
  }

  async function load() {
    try {
      // active=1: hanya Menunggu & Sedang Dimasak, urut dari yang paling lama (FIFO).
      const res = await api("/api/orders?active=1&limit=100");
      const orders = res.data || [];
      $("#queueInfo").textContent = orders.length ? orders.length + " pesanan" : "";
      if (!orders.length) {
        box.replaceChildren(h("p", { class: "empty-state" }, "Belum ada pesanan. Pesanan baru akan muncul otomatis."));
        return;
      }
      box.replaceChildren(...orders.map((o) => Orders.card(o, actionsFor(o))));
    } catch (e) {
      // Pesan koneksi sudah tampil di banner; kartu yang ada dibiarkan.
    }
  }

  poll(load, 2000);
});
