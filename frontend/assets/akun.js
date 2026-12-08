"use strict";

document.addEventListener("DOMContentLoaded", () => {
  const { $, h, api, toast, form, me } = App;

  me().then((u) => ($("#myUsername").textContent = u.username)).catch(() => {});

  /* ---------------- ganti kata sandi sendiri ---------------- */

  $("#pwForm").addEventListener("submit", async (e) => {
    e.preventDefault();
    const err = $("#pwError");
    err.textContent = "";

    const current = $("#current").value;
    const next = $("#next").value;
    if (!current || !next) {
      err.textContent = "Isi kata sandi lama dan kata sandi baru";
      return;
    }
    if (next !== $("#next2").value) {
      err.textContent = "Kata sandi baru dan ulangannya tidak sama";
      return;
    }

    const btn = $("#pwBtn");
    btn.disabled = true;
    try {
      await api("/api/auth/password", {
        method: "POST",
        body: { current_password: current, new_password: next },
      });
      toast("Kata sandi diganti. Silakan masuk lagi.", "ok");
      setTimeout(() => (location.href = "/login"), 1500);
    } catch (ex) {
      err.textContent = ex.message;
      btn.disabled = false;
    }
  });

  /* ---------------- akun koki ---------------- */

  async function loadKoki() {
    const box = $("#kokiList");
    try {
      const users = await api("/api/users");
      if (!users.length) {
        box.replaceChildren(h("p", { class: "muted" }, "Belum ada akun Koki."));
        return;
      }
      box.replaceChildren(...users.map((u) =>
        h("div", { class: "menu-row" },
          h("div", {}, h("div", { class: "menu-name" }, u.name), h("div", { class: "muted" }, "Username: " + u.username)),
          h("div", { class: "row-actions" },
            h("button", { type: "button", class: "btn-light", onclick: () => reset(u) }, "Atur Ulang Kata Sandi")),
        )));
    } catch (ex) {
      box.replaceChildren(h("p", { class: "error-text" }, ex.message));
    }
  }

  async function reset(u) {
    const res = await form({
      title: "Kata Sandi Baru untuk " + u.name,
      submit: "Simpan",
      fields: [
        { name: "pw", label: "Kata sandi baru", type: "password", autocomplete: "new-password", hint: "Minimal 6 karakter." },
        { name: "pw2", label: "Ulangi kata sandi baru", type: "password", autocomplete: "new-password" },
      ],
      onSubmit: async (v) => {
        if (v.pw !== v.pw2) throw new Error("Kata sandi baru dan ulangannya tidak sama");
        await api(`/api/users/${u.id}/password`, { method: "PUT", body: { new_password: v.pw } });
      },
    });
    if (res) toast("Kata sandi " + u.name + " sudah diganti", "ok");
  }

  loadKoki();
});
