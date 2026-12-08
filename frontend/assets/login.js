"use strict";

document.addEventListener("DOMContentLoaded", () => {
  const { $, api, icon, greeting } = App;
  const form = $("#loginForm");
  const btn = $("#loginBtn");
  const err = $("#loginError");

  // Sapaan dan jam (WIB) di halaman masuk.
  function tick() {
    $("#hello").textContent = greeting();
    const day = new Date().toLocaleDateString("id-ID", { weekday: "long", day: "numeric", month: "long", timeZone: "Asia/Jakarta" });
    const time = new Date().toLocaleTimeString("id-ID", { hour: "2-digit", minute: "2-digit", timeZone: "Asia/Jakarta" });
    $("#today").textContent = $("#todayM").textContent = day;
    $("#clock").textContent = $("#clockM").textContent = time;
  }
  tick();
  setInterval(tick, 5000);

  $("#pwToggle").addEventListener("click", () => {
    const pw = $("#password");
    const show = pw.type === "password";
    pw.type = show ? "text" : "password";
    $("#pwToggle").setAttribute("aria-label", show ? "Sembunyikan kata sandi" : "Tampilkan kata sandi");
    pw.focus();
  });

  App.ready();
  $("#username").focus();

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    err.textContent = "";

    const username = $("#username").value.trim();
    const password = $("#password").value;
    if (!username || !password) {
      err.textContent = "Username dan kata sandi wajib diisi";
      return;
    }

    btn.disabled = true;
    btn.replaceChildren("Sedang masuk…");
    try {
      const res = await api("/api/auth/login", {
        method: "POST",
        body: { username, password, remember: $("#remember").checked },
      });
      location.href = res.home;
    } catch (ex) {
      err.textContent = ex.status === 429
        ? "Terlalu banyak percobaan. Tunggu sebentar lalu coba lagi."
        : ex.message;
      $("#password").value = "";
      $("#password").focus();
      btn.disabled = false;
      btn.replaceChildren("Masuk ", icon("arrow"));
    }
  });
});
