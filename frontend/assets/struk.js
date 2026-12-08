"use strict";

// Halaman struk mandiri (/struk/:id). ?print=1 langsung membuka dialog cetak browser.
document.addEventListener("DOMContentLoaded", async () => {
  const { $, api, noPesanan } = App;
  const box = $("#receipt");
  const id = parseInt(location.pathname.split("/").pop(), 10);
  const autoPrint = new URLSearchParams(location.search).get("print") === "1";

  $("#printBtn").addEventListener("click", () => window.print());
  $("#closeBtn").addEventListener("click", () => {
    if (window.opener) window.close();
    else if (history.length > 1) history.back();
    else location.href = "/kasir";
  });

  try {
    const o = await api("/api/orders/" + id);
    box.replaceChildren(Receipt.view(o));
    document.title = "Struk " + noPesanan(o.queue_number) + " · Nasi Goreng Mang Robin";
    if (Printer.supported()) {
      const bt = $("#btBtn");
      bt.classList.remove("hidden");
      bt.addEventListener("click", () => Receipt.printBluetooth(o, bt));
    }
    if (autoPrint) {
      window.addEventListener("afterprint", () => { if (window.opener) window.close(); });
      setTimeout(() => window.print(), 300);
    }
  } catch (e) {
    box.replaceChildren(App.h("p", { class: "receipt-hint" }, e.message));
  }
  App.ready();
});
