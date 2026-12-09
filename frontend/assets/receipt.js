/* Struk: pratinjau, cetak lewat printer biasa, dan cetak langsung ke printer
   thermal Bluetooth (ESC/POS, kertas 58 mm) memakai Web Bluetooth. */
"use strict";

// Data kedai yang tercetak di struk. Ubah di sini bila alamat atau nomor berubah.
const SHOP = {
  name: "Nasi Goreng Mang Robin",
  address: "Indralaya, Ogan Ilir, Sumatera Selatan",
  phone: "0821 2454 2747",
  thanks: ["Terima kasih sudah berkunjung!", "Lezat dan Nikmat"],
};

const Printer = (() => {
  // Layanan GATT yang umum dipakai printer thermal murah.
  const SERVICES = [
    "000018f0-0000-1000-8000-00805f9b34fb",
    "0000ff00-0000-1000-8000-00805f9b34fb",
    "0000ffe0-0000-1000-8000-00805f9b34fb",
    "e7810a71-73ae-499d-8c15-faa9aef0c3f2",
    "49535343-fe7d-4ae5-8fa9-9fafd205e455",
  ];
  let device = null;
  let charac = null;
  const subs = new Set();
  const notify = () => subs.forEach((fn) => fn());

  const supported = () => !!(navigator.bluetooth && window.isSecureContext);

  async function findWritable(server) {
    const services = await server.getPrimaryServices();
    for (const s of services) {
      let chars = [];
      try { chars = await s.getCharacteristics(); } catch (e) { continue; }
      const c = chars.find((x) => x.properties.writeWithoutResponse || x.properties.write);
      if (c) return c;
    }
    throw new Error("Printer tidak dikenali. Pastikan itu printer thermal Bluetooth.");
  }

  async function attach(dev) {
    device = dev;
    device.addEventListener("gattserverdisconnected", () => { charac = null; notify(); }, { once: true });
    const server = await device.gatt.connect();
    charac = await findWritable(server);
    localStorage.setItem("mr_printer", device.id);
    notify();
  }

  async function connect() {
    if (!supported()) throw new Error("Browser ini belum mendukung Bluetooth. Pakai Google Chrome di Android atau laptop.");
    const dev = await navigator.bluetooth.requestDevice({ acceptAllDevices: true, optionalServices: SERVICES });
    await attach(dev);
    App.toast("Printer " + (dev.name || "") + " terhubung", "ok");
  }

  // reconnect mencoba menyambung lagi ke printer terakhir tanpa memilih ulang (Chrome yang mendukung).
  async function reconnect() {
    if (charac) return true;
    if (device) {
      try { await attach(device); return true; } catch (e) { return false; }
    }
    const last = localStorage.getItem("mr_printer");
    if (!last || !supported() || !navigator.bluetooth.getDevices) return false;
    try {
      const dev = (await navigator.bluetooth.getDevices()).find((d) => d.id === last);
      if (!dev) return false;
      await attach(dev);
      return true;
    } catch (e) {
      return false;
    }
  }

  function disconnect() {
    if (device && device.gatt.connected) device.gatt.disconnect();
    charac = null;
    localStorage.removeItem("mr_printer");
    notify();
  }

  async function write(bytes) {
    if (!charac && !(await reconnect())) await connect();
    // Kirim per potongan kecil: banyak printer hanya menerima ±100 byte sekali kirim.
    for (let i = 0; i < bytes.length; i += 100) {
      const part = bytes.slice(i, i + 100);
      if (charac.properties.writeWithoutResponse) await charac.writeValueWithoutResponse(part);
      else await charac.writeValue(part);
    }
  }

  return {
    supported, connect, disconnect, write,
    status: () => ({ connected: !!charac, name: device ? device.name || "Printer" : "" }),
    onChange: (fn) => subs.add(fn),
  };
})();

const Receipt = (() => {
  const { h, rp, noPesanan, tanggalJam, icon, modal, toast } = App;

  const PAY = { cash: "Tunai", qris: "QRIS", grab: "Grab", non_cash: "Non-tunai" };
  const KIND = { dine_in: "Makan di tempat", takeaway: "Bawa pulang", grab: "Grab (bawa pulang)" };

  // lines mengubah pesanan menjadi daftar baris struk: [kiri, kanan, gaya].
  function lines(o) {
    const out = [];
    const L = (left, right = "", style = "") => out.push([left, right, style]);
    L("No. Pesanan", noPesanan(o.queue_number), "b");
    L("Tanggal", tanggalJam(o.confirmed_at || o.created_at));
    L("Jenis", KIND[o.source] || o.source);
    if (o.table_number) L("Meja", o.table_number, "b");
    if (o.customer_name) L("Pelanggan", o.customer_name);
    if (o.grab_order_id) L("Kode Grab", o.grab_order_id, "b");
    if (o.status === "cancelled") L("*** DIBATALKAN ***", "", "c");
    L("-", "", "hr");
    for (const it of o.items || []) {
      L(it.menu_name + (it.variant_name ? " (" + it.variant_name + ")" : ""), "", "b");
      if (it.without_rice) L("  - Tanpa nasi");
      L("  " + it.quantity + " x " + rp(it.price_at_order), rp(it.quantity * it.price_at_order));
      if (it.note) L("  * " + it.note);
    }
    L("-", "", "hr");
    if (o.total !== o.subtotal) L("Harga menu", rp(o.subtotal));
    L("TOTAL", rp(o.total), "big");
    L("Bayar via", PAY[o.payment_method] || o.payment_method);
    if (o.payment_method === "cash") {
      L("Diterima", rp(o.amount_paid));
      L("Kembalian", rp(o.change_amount));
    }
    return out;
  }

  // view membuat tampilan struk (pratinjau dan cetak printer biasa).
  function view(o) {
    return h("div", { class: "receipt" },
      h("img", { class: "r-logo", src: "/assets/logo.webp", alt: "", width: "72", height: "72" }),
      h("p", { class: "r-shop" }, SHOP.name),
      h("p", { class: "r-center" }, SHOP.address),
      h("p", { class: "r-center" }, "Telp/WA " + SHOP.phone),
      h("hr"),
      lines(o).map(([l, r, s]) => (s === "hr" ? h("hr") : h("div", { class: "r-row" + (s ? " r-" + s : "") }, h("span", {}, l), r ? h("span", {}, r) : null))),
      h("hr"),
      SHOP.thanks.map((t) => h("p", { class: "r-center r-thanks" }, t)),
    );
  }

  /* ---------------- ESC/POS ---------------- */

  const WIDTH = 32; // karakter per baris kertas 58 mm
  const ascii = (s) => String(s).normalize("NFD").replace(/[̀-ͯ]/g, "").replace(/[^\x20-\x7e]/g, "");

  function pair(l, r) {
    l = ascii(l);
    r = ascii(r);
    if (!r) return wrap(l);
    const space = WIDTH - l.length - r.length;
    if (space >= 1) return [l + " ".repeat(space) + r];
    return [...wrap(l), " ".repeat(Math.max(0, WIDTH - r.length)) + r];
  }

  function wrap(s) {
    const out = [];
    for (let i = 0; i < s.length; i += WIDTH) out.push(s.slice(i, i + WIDTH));
    return out.length ? out : [""];
  }

  function escpos(o) {
    const enc = new TextEncoder();
    const bytes = [];
    const raw = (...b) => bytes.push(...b);
    const text = (s) => { bytes.push(...enc.encode(ascii(s) + "\n")); };
    const center = (on) => raw(0x1b, 0x61, on ? 1 : 0);
    const bold = (on) => raw(0x1b, 0x45, on ? 1 : 0);
    const size = (n) => raw(0x1d, 0x21, n); // 0 normal, 0x11 besar

    raw(0x1b, 0x40); // reset
    center(true);
    bold(true); size(0x01); text(SHOP.name); size(0); bold(false);
    wrap(ascii(SHOP.address)).forEach(text);
    text("Telp/WA " + SHOP.phone);
    text("-".repeat(WIDTH));
    center(false);
    for (const [l, r, s] of lines(o)) {
      if (s === "hr") { text("-".repeat(WIDTH)); continue; }
      if (s === "c") { center(true); bold(true); text(l); bold(false); center(false); continue; }
      if (s === "b" || s === "big") bold(true);
      if (s === "big") size(0x01);
      pair(l, r).forEach(text);
      if (s === "big") size(0);
      if (s === "b" || s === "big") bold(false);
    }
    text("-".repeat(WIDTH));
    center(true);
    SHOP.thanks.forEach(text);
    center(false);
    raw(0x1b, 0x64, 4); // maju 4 baris agar mudah disobek
    return new Uint8Array(bytes);
  }

  async function printBluetooth(o, btn) {
    if (btn) btn.disabled = true;
    try {
      await Printer.write(escpos(o));
      toast("Struk " + noPesanan(o.queue_number) + " dicetak", "ok");
    } catch (e) {
      if (e.name !== "NotFoundError") toast(e.message || "Gagal mencetak. Coba hubungkan ulang printer.", "error");
    } finally {
      if (btn) btn.disabled = false;
    }
  }

  // printBrowser membuka halaman struk dan langsung memanggil dialog cetak browser.
  function printBrowser(o) {
    const w = window.open("/struk/" + o.id + "?print=1", "struk", "width=420,height=640");
    if (!w) location.href = "/struk/" + o.id + "?print=1";
  }

  // preview menampilkan struk dalam dialog beserta tombol cetak.
  function preview(o, { title = "Struk Pesanan " + noPesanan(o.queue_number), extra = null } = {}) {
    const dlg = h("dialog", { class: "receipt-dialog" });
    const close = modal(dlg);
    const bt = h("button", { type: "button" }, icon("bluetooth"), "Cetak Bluetooth");
    bt.addEventListener("click", () => printBluetooth(o, bt));
    App.fill(dlg,
      App.dialogHead(title, close),
      extra,
      h("div", { class: "receipt-scroll" }, view(o)),
      h("div", { class: "dialog-actions" },
        h("button", { type: "button", class: "btn-light", onclick: () => printBrowser(o) }, icon("printer"), "Printer biasa"),
        Printer.supported() ? bt : null,
        h("button", { type: "button", class: "btn-ghost", onclick: () => close() }, "Tutup")),
    );
    return close;
  }

  return { view, preview, printBluetooth, printBrowser, PAY, KIND };
})();
