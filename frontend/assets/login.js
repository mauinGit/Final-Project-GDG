"use strict";

document.addEventListener("DOMContentLoaded", () => {
  const { $, api } = App;
  const form = $("#loginForm");
  const btn = $("#loginBtn");
  const err = $("#loginError");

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
    btn.textContent = "Sedang masuk…";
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
    } finally {
      btn.disabled = false;
      btn.textContent = "Masuk";
    }
  });
});
