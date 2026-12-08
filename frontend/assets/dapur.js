"use strict";

document.addEventListener("DOMContentLoaded", async () => {
  const { $, h, api, toast, me, poll, today } = App;
  const queueBox = $("#queue");
  const doneBox = $("#doneList");
  const UNDO_MS = 60 * 1000; // sama dengan batas di server (FR-17)
  const HIGHLIGHT_MS = 20 * 1000;

  let role = "";
  try {
    role = (await me()).role;
  } catch (e) {
    /* api() sudah mengarahkan ke /login bila sesi habis */
  }
  const isKoki = role === "koki";
  if (!isKoki) {
    $("#readOnlyNote").classList.remove("hidden");
  }

  /* ---------------- bunyi pesanan baru (FR-19) ---------------- */

  // Browser hanya mengizinkan suara setelah layar disentuh sekali.
  let audio = null;
  const soundBtn = $("#soundBtn");

  function enableSound() {
    try {
      audio = audio || new (window.AudioContext || window.webkitAudioContext)();
      audio.resume();
    } catch (e) {
      audio = null;
    }
    refreshSoundBtn();
  }

  function refreshSoundBtn() {
    soundBtn.classList.toggle("hidden", !!audio && audio.state === "running");
  }

  function beep() {
    if (!audio || audio.state !== "running") return;
    const t = audio.currentTime;
    // Dua nada pendek "ding-dong" yang jelas terdengar di dapur.
    [[880, 0], [660, 0.28]].forEach(([freq, at]) => {
      const osc = audio.createOscillator();
      const gain = audio.createGain();
      osc.type = "sine";
      osc.frequency.value = freq;
      gain.gain.setValueAtTime(0.0001, t + at);
      gain.gain.exponentialRampToValueAtTime(0.6, t + at + 0.02);
      gain.gain.exponentialRampToValueAtTime(0.0001, t + at + 0.25);
      osc.connect(gain).connect(audio.destination);
      osc.start(t + at);
      osc.stop(t + at + 0.26);
    });
  }

  if (isKoki) {
    soundBtn.classList.remove("hidden");
    soundBtn.addEventListener("click", () => { enableSound(); beep(); toast("Bunyi pesanan baru menyala", "ok"); });
    document.addEventListener("pointerdown", enableSound, { once: true });
  }

  /* ---------------- antrean ---------------- */

  // seen: ID pesanan yang sudah pernah tampil; fresh: ID -> kapan mulai disorot.
  let seen = null;
  const fresh = new Map();

  async function act(btn, path, body) {
    btn.disabled = true;
    try {
      await api(path, { method: body ? "PATCH" : "POST", body });
    } catch (e) {
      toast(e.message, "error");
    }
    await load();
  }

  const withinUndo = (iso) => iso && Date.now() - new Date(iso).getTime() < UNDO_MS;

  function undoButton(o) {
    const b = h("button", { type: "button", class: "btn-light btn-small" }, App.icon("undo"), "Batalkan langkah");
    b.addEventListener("click", () => act(b, `/api/orders/${o.id}/undo`));
    return b;
  }

  function actionsFor(o) {
    if (!isKoki) return [];
    const out = [];
    if (o.status === "pending") {
      const b = h("button", { type: "button", class: "btn-big" }, "Mulai Masak");
      b.addEventListener("click", () => act(b, `/api/orders/${o.id}/status`, { status: "cooking" }));
      out.push(b);
    } else if (o.status === "cooking") {
      if (withinUndo(o.cooking_at)) out.push(undoButton(o));
      const b = h("button", { type: "button", class: "btn-big btn-done" }, "Selesai");
      b.addEventListener("click", () => act(b, `/api/orders/${o.id}/status`, { status: "done" }));
      out.push(b);
    } else if (o.status === "done" && withinUndo(o.done_at)) {
      out.push(undoButton(o));
    }
    return out;
  }

  let lastKey = "";
  async function load() {
    try {
      // active=1: hanya Menunggu & Sedang Dimasak, urut dari yang paling lama (FIFO).
      const [active, done] = await Promise.all([
        api("/api/orders?active=1&limit=100"),
        api(`/api/orders?status=done&date=${today()}&limit=30`),
      ]);
      const orders = active.data || [];

      const now = Date.now();
      let hasNew = false;
      if (seen === null) {
        seen = new Set(orders.map((o) => o.id));
      } else {
        for (const o of orders) {
          if (!seen.has(o.id)) {
            seen.add(o.id);
            fresh.set(o.id, now);
            hasNew = true;
          }
        }
      }
      for (const [id, at] of fresh) if (now - at > HIGHLIGHT_MS) fresh.delete(id);
      if (hasNew) beep();

      const doneOrders = done.data || [];
      // Render ulang hanya bila ada yang berubah, supaya ketukan koki tidak hilang
      // di tengah polling dan animasi "BARU" tidak berulang.
      const key = JSON.stringify([orders, doneOrders, [...fresh.keys()],
        [...orders, ...doneOrders].map((o) => withinUndo(o.cooking_at) + ":" + withinUndo(o.done_at))]);
      if (key === lastKey) return;
      lastKey = key;

      $("#queueInfo").textContent = orders.length + " pesanan";
      $("#queueInfo").classList.toggle("hidden", !orders.length);
      if (!orders.length) {
        queueBox.replaceChildren(h("p", { class: "empty-state" }, "Belum ada pesanan. Pesanan baru akan muncul otomatis."));
      } else {
        queueBox.replaceChildren(...orders.map((o) =>
          Orders.card(o, actionsFor(o), fresh.has(o.id) ? h("div", { class: "new-flag" }, "BARU") : null, fresh.has(o.id) ? "is-new" : "")));
      }

      doneBox.replaceChildren(...(doneOrders.length
        ? doneOrders.map((o) => Orders.card(o, actionsFor(o)))
        : [h("p", { class: "muted" }, "Belum ada pesanan selesai hari ini.")]));
    } catch (e) {
      // Pesan koneksi sudah tampil di banner; kartu yang ada dibiarkan.
    }
  }

  poll(load, 2000);
});
