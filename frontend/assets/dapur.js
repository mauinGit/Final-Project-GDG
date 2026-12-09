"use strict";

document.addEventListener("DOMContentLoaded", async () => {
  const { $, h, api, toast, me, icon, Sound, Queue } = App;
  const UNDO_MS = 60 * 1000; // sama dengan batas di server
  const HIGHLIGHT_MS = 20 * 1000;

  let role = "";
  try {
    role = (await me()).role;
  } catch (e) {
    /* api() sudah mengarahkan ke /login bila sesi habis */
  }
  const isKoki = role === "koki";
  if (isKoki) {
    // Koki cukup melihat Menunggu dan Sedang dimasak. Pesanan selesai ada di Riwayat,
    // dan kolom "Siap diambil" menjadi urusan kasir.
    $(".lane-done").remove();
    $(".board").classList.add("board-2");
    $("#dapurSub").textContent = "Pesanan masuk otomatis. Tekan Mulai masak, lalu Selesai bila makanan siap diambil.";
  } else {
    $("#dapurSub").textContent = "Status diubah oleh koki. Kolom Siap diambil berisi pesanan yang bisa diserahkan ke pelanggan.";
  }

  // Tombol bunyi: browser butuh satu sentuhan sebelum boleh berbunyi.
  const soundBtn = $("#soundBtn");
  const paintSound = (on) => soundBtn.replaceChildren(icon(on ? "bell" : "bell-off"), on ? "Bunyi aktif" : "Bunyi mati");
  paintSound(Sound.on);
  Sound.onChange(paintSound);
  soundBtn.addEventListener("click", () => Sound.toggle());

  /* ---------------- aksi ---------------- */

  async function act(btn, path, body) {
    btn.disabled = true;
    try {
      await api(path, { method: body ? "PATCH" : "POST", body });
    } catch (e) {
      toast(e.message, "error");
    }
    await Queue.refresh();
  }

  const withinUndo = (iso) => iso && Date.now() - new Date(iso).getTime() < UNDO_MS;

  function undoButton(o) {
    const b = h("button", { type: "button", class: "btn-light btn-small" }, icon("undo"), "Batalkan langkah");
    b.addEventListener("click", () => act(b, `/api/orders/${o.id}/undo`));
    return b;
  }

  function actionsFor(o) {
    const out = [];
    if (isKoki) {
      if (o.status === "pending") {
        const b = h("button", { type: "button", class: "btn-big" }, "Mulai masak");
        b.addEventListener("click", () => act(b, `/api/orders/${o.id}/status`, { status: "cooking" }));
        out.push(b);
      } else if (o.status === "cooking") {
        if (withinUndo(o.cooking_at)) out.push(undoButton(o));
        const b = h("button", { type: "button", class: "btn-big btn-green" }, icon("check"), "Selesai");
        b.addEventListener("click", () => act(b, `/api/orders/${o.id}/status`, { status: "done" }));
        out.push(b);
      } else if (o.status === "done" && withinUndo(o.done_at)) {
        out.push(undoButton(o));
      }
      return out;
    }
    // Kasir: lihat struk; ubah atau batalkan selama masih menunggu; tandai sudah diambil setelah selesai.
    if (o.status === "done") out.push(Orders.pickupBtn(o));
    if (o.status === "pending") {
      out.push(
        h("a", { class: "btn btn-light btn-small", href: "/kasir?edit=" + o.id }, icon("edit"), "Ubah"),
        h("button", { type: "button", class: "btn-light btn-small", onclick: async () => { if (await Orders.cancelDialog(o)) Queue.refresh(); } }, icon("close"), "Batalkan"));
    }
    out.push(Orders.receiptBtn(o));
    return out;
  }

  /* ---------------- papan antrean ---------------- */

  let seen = null;
  const fresh = new Map(); // ID -> kapan mulai disorot
  let lastKey = "";

  function fill(box, countEl, orders, emptyText) {
    countEl.textContent = orders.length;
    if (!orders.length) {
      box.replaceChildren(h("p", { class: "empty-state" }, emptyText));
      return;
    }
    box.replaceChildren(...orders.map((o) =>
      Orders.card(o, actionsFor(o), fresh.has(o.id) ? h("span", { class: "new-flag" }, "BARU") : null, fresh.has(o.id) ? "is-new" : "")));
  }

  function render(s) {
    const now = Date.now();
    if (seen === null) seen = new Set(s.active.map((o) => o.id));
    for (const o of s.active) {
      if (!seen.has(o.id)) { seen.add(o.id); fresh.set(o.id, now); }
    }
    for (const [id, at] of fresh) if (now - at > HIGHLIGHT_MS) fresh.delete(id);

    // Gambar ulang hanya bila ada yang berubah, supaya ketukan tidak hilang di tengah pembaruan.
    const key = JSON.stringify([s.active, s.doneList, [...fresh.keys()],
      [...s.active, ...s.doneList].map((o) => withinUndo(o.cooking_at) + ":" + withinUndo(o.done_at))]);
    if (key === lastKey) return;
    lastKey = key;

    fill($("#lanePending"), $("#nPending"), s.active.filter((o) => o.status === "pending"), "Belum ada pesanan baru.");
    const cooking = s.active.filter((o) => o.status === "cooking");
    if (isKoki) {
      // Pesanan yang baru ditandai selesai tetap tampil 60 detik agar salah tekan bisa dibatalkan.
      const justDone = s.doneList.filter((o) => withinUndo(o.done_at));
      fill($("#laneCooking"), $("#nCooking"), [...cooking, ...justDone], "Tidak ada yang sedang dimasak.");
      $("#nCooking").textContent = cooking.length;
    } else {
      fill($("#laneCooking"), $("#nCooking"), cooking, "Tidak ada yang sedang dimasak.");
      const done = [...s.doneList].sort((a, b) => new Date(b.done_at || 0) - new Date(a.done_at || 0));
      fill($("#laneDone"), $("#nDone"), done, "Belum ada pesanan yang siap diambil.");
    }
    App.ready();
  }

  // Di halaman ini antrean dipantau lebih sering (2 detik).
  Queue.start(2000);
  Queue.subscribe((s) => { if (s.loaded) render(s); });
});
