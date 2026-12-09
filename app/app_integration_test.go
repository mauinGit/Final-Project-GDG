//go:build integration

package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"FinalProjectBE/config"
	"FinalProjectBE/database"
	"FinalProjectBE/internal/testdb"
	"FinalProjectBE/migrations"
)

// Feature test alur utama Sprint 1 lewat HTTP, dengan database sungguhan.
// Jalankan: go test -tags=integration ./app/ (lihat package testdb).

const (
	kasirPass = "kasir-rahasia"
	kokiPass  = "koki-rahasia"
)

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv, _ := newServerPool(t)
	return srv
}

// newServerPool seperti newServer, tetapi juga mengembalikan koneksi database untuk menyiapkan data.
func newServerPool(t *testing.T) (*httptest.Server, *pgxpool.Pool) {
	t.Helper()
	if err := config.UseLocalTimezone(); err != nil {
		t.Fatal(err)
	}
	pool := testdb.New(t)
	ctx := context.Background()
	if err := database.Bootstrap(ctx, pool, migrations.FS, database.SeedConfig{
		KasirUsername: "kasir", KasirPassword: kasirPass,
		KokiUsername: "koki", KokiPassword: kokiPass,
	}); err != nil {
		t.Fatalf("bootstrap gagal: %v", err)
	}

	cfg := &config.Config{
		AppEnv:      "development",
		JWTSecret:   "rahasia-test-yang-panjangnya-lebih-dari-32-karakter",
		CORSOrigins: "http://localhost",
	}
	router, err := NewRouter(pool, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)
	return srv, pool
}

// client meniru browser: menyimpan cookie dan tidak mengikuti redirect.
type client struct {
	t    *testing.T
	base string
	http *http.Client
	jar  *cookiejar.Jar
}

func newClient(t *testing.T, srv *httptest.Server) *client {
	jar, _ := cookiejar.New(nil)
	return &client{
		t: t, base: srv.URL, jar: jar,
		http: &http.Client{
			Jar:           jar,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

func (c *client) cookie(name string) string {
	u, _ := url.Parse(c.base)
	for _, ck := range c.jar.Cookies(u) {
		if ck.Name == name {
			return ck.Value
		}
	}
	return ""
}

func (c *client) dropCookie(name string) {
	u, _ := url.Parse(c.base)
	c.jar.SetCookies(u, []*http.Cookie{{Name: name, Value: "", Path: "/", MaxAge: -1}})
}

type resp struct {
	status   int
	location string
	body     map[string]any
	list     []any
}

// do mengirim permintaan. withCSRF=false meniru situs lain yang mencoba CSRF.
func (c *client) do(method, path string, body any, withCSRF bool) resp {
	c.t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.base+path, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if withCSRF {
		req.Header.Set("X-CSRF-Token", c.cookie("of_csrf"))
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)

	out := resp{status: res.StatusCode, location: res.Header.Get("Location")}
	_ = json.Unmarshal(raw, &out.body)
	_ = json.Unmarshal(raw, &out.list)
	return out
}

func (c *client) login(username, password string, remember bool) resp {
	c.t.Helper()
	return c.do("POST", "/api/auth/login", map[string]any{
		"username": username, "password": password, "remember": remember,
	}, true)
}

func loggedIn(t *testing.T, srv *httptest.Server, username, password string) *client {
	t.Helper()
	c := newClient(t, srv)
	if r := c.login(username, password, false); r.status != http.StatusOK {
		t.Fatalf("login %s gagal: %d %v", username, r.status, r.body)
	}
	return c
}

func expect(t *testing.T, r resp, status int, what string) {
	t.Helper()
	if r.status != status {
		t.Fatalf("%s: mau status %d, dapat %d (%v)", what, status, r.status, r.body)
	}
}

// ---------------------------------------------------------------- FR-01, FR-02

func TestLogin_PerPeranDanPesanSalah(t *testing.T) {
	srv := newServer(t)

	kasir := newClient(t, srv)
	r := kasir.login("KASIR", kasirPass, false)
	expect(t, r, 200, "login kasir")
	if r.body["home"] != "/kasir" {
		t.Errorf("kasir harus diarahkan ke /kasir, dapat %v", r.body["home"])
	}
	if kasir.cookie("of_access") == "" || kasir.cookie("of_refresh") == "" || kasir.cookie("of_csrf") == "" {
		t.Error("login harus menulis cookie sesi")
	}
	if _, ok := r.body["token"]; ok {
		t.Error("token tidak boleh dikirim di body (harus HttpOnly cookie)")
	}

	koki := newClient(t, srv)
	r = koki.login("koki", kokiPass, true)
	expect(t, r, 200, "login koki")
	if r.body["home"] != "/dapur" {
		t.Errorf("koki harus diarahkan ke /dapur, dapat %v", r.body["home"])
	}

	salah := newClient(t, srv)
	r = salah.login("kasir", "keliru", false)
	expect(t, r, 401, "login salah")
	if r.body["error"] != "Username atau kata sandi salah" {
		t.Errorf("pesan salah login tidak sesuai AC: %v", r.body["error"])
	}
	r = salah.login("tidakada", "keliru", false)
	if r.body["error"] != "Username atau kata sandi salah" {
		t.Errorf("username tak dikenal harus memberi pesan yang sama: %v", r.body["error"])
	}
}

// ---------------------------------------------------------------- FR-03 (halaman)

func TestHalaman_DialihkanSesuaiPeran(t *testing.T) {
	srv := newServer(t)
	anon := newClient(t, srv)
	kasir := loggedIn(t, srv, "kasir", kasirPass)
	koki := loggedIn(t, srv, "koki", kokiPass)

	cases := []struct {
		who      *client
		name     string
		path     string
		status   int
		location string
	}{
		{anon, "tamu", "/kasir", 302, "/login"},
		{anon, "tamu", "/dapur", 302, "/login"},
		{anon, "tamu", "/", 302, "/login"},
		{anon, "tamu", "/login", 200, ""},
		{kasir, "kasir", "/", 302, "/kasir"},
		{kasir, "kasir", "/login", 302, "/kasir"},
		{kasir, "kasir", "/kasir", 200, ""},
		{kasir, "kasir", "/kasir/menu", 200, ""},
		{kasir, "kasir", "/kasir/akun", 200, ""},
		{kasir, "kasir", "/kasir/dashboard", 200, ""},
		{kasir, "kasir", "/kasir/riwayat", 301, "/kasir/laporan"}, // digabung ke Laporan
		{kasir, "kasir", "/kasir/pengeluaran", 200, ""},
		{kasir, "kasir", "/kasir/laporan", 200, ""},
		{kasir, "kasir", "/struk/1", 200, ""},
		{kasir, "kasir", "/dapur", 200, ""}, // pantau antrean, hanya baca
		{koki, "koki", "/", 302, "/dapur"},
		{koki, "koki", "/dapur", 200, ""},
		{koki, "koki", "/dapur/riwayat", 200, ""},
		{anon, "tamu", "/dapur/riwayat", 302, "/login"},
		{koki, "koki", "/kasir", 302, "/dapur"},
		{koki, "koki", "/kasir/menu", 302, "/dapur"},
		{koki, "koki", "/kasir/akun", 302, "/dapur"},
		{koki, "koki", "/kasir/laporan", 302, "/dapur"}, // skenario UAT 7
		{koki, "koki", "/kasir/pengeluaran", 302, "/dapur"},
		{koki, "koki", "/kasir/dashboard", 302, "/dapur"},
		{koki, "koki", "/kasir/riwayat", 301, "/kasir/laporan"},
		{koki, "koki", "/struk/1", 302, "/dapur"},
		{koki, "koki", "/tidak-ada", 302, "/"}, // alamat tak dikenal
	}
	for _, tc := range cases {
		t.Run(tc.name+tc.path, func(t *testing.T) {
			r := tc.who.do("GET", tc.path, nil, false)
			if r.status != tc.status || r.location != tc.location {
				t.Errorf("mau %d %q, dapat %d %q", tc.status, tc.location, r.status, r.location)
			}
		})
	}
}

// ---------------------------------------------------------------- FR-03, NFR-04 (API)

func TestAPI_PembatasanPeranDiServer(t *testing.T) {
	srv := newServer(t)
	anon := newClient(t, srv)
	kasir := loggedIn(t, srv, "kasir", kasirPass)
	koki := loggedIn(t, srv, "koki", kokiPass)

	expect(t, anon.do("GET", "/api/menu", nil, false), 401, "tamu membaca menu")
	expect(t, anon.do("GET", "/api/orders", nil, false), 401, "tamu membaca pesanan")

	for _, tc := range []struct{ method, path string }{
		{"GET", "/api/menu"},
		{"POST", "/api/categories"},
		{"POST", "/api/menu"},
		{"PATCH", "/api/menu/1/active"},
		{"GET", "/api/reports/daily"},
		{"POST", "/api/orders"},
		{"GET", "/api/users"},
		{"PUT", "/api/users/1/password"},
		{"POST", "/api/auth/password"},
		{"PUT", "/api/orders/1"},
		{"POST", "/api/orders/1/cancel"},
		{"GET", "/api/reports/monthly"},
		{"GET", "/api/reports/daily/export"},
		{"GET", "/api/expenses"},
		{"POST", "/api/expenses"},
		{"PATCH", "/api/expenses/1"},
		{"DELETE", "/api/expenses/1"},
	} {
		r := koki.do(tc.method, tc.path, map[string]any{}, true)
		if r.status != 403 {
			t.Errorf("koki %s %s: mau 403, dapat %d", tc.method, tc.path, r.status)
		}
	}

	expect(t, koki.do("GET", "/api/orders?active=1", nil, false), 200, "koki membaca antrean")
	expect(t, kasir.do("PATCH", "/api/orders/1/status", map[string]any{"status": "cooking"}, true), 403,
		"kasir mengubah status")
	expect(t, kasir.do("POST", "/api/orders/1/undo", nil, true), 403, "kasir membatalkan langkah koki")
}

func TestCSRF_TanpaTokenDitolak(t *testing.T) {
	srv := newServer(t)
	kasir := loggedIn(t, srv, "kasir", kasirPass)

	r := kasir.do("POST", "/api/categories", map[string]any{"name": "Gorengan"}, false)
	expect(t, r, 403, "POST tanpa X-CSRF-Token")
	r = kasir.do("POST", "/api/categories", map[string]any{"name": "Gorengan"}, true)
	expect(t, r, 201, "POST dengan X-CSRF-Token")
}

// ---------------------------------------------------------------- FR-04, FR-05

func TestSesi_LogoutDanPerpanjangOtomatis(t *testing.T) {
	srv := newServer(t)
	koki := loggedIn(t, srv, "koki", kokiPass)

	// Access token habis: halaman memperbarui sesi sendiri lewat refresh cookie.
	koki.dropCookie("of_access")
	r := koki.do("GET", "/dapur", nil, false)
	expect(t, r, 200, "halaman dengan refresh cookie saja")
	if koki.cookie("of_access") == "" {
		t.Error("halaman harus menerbitkan access token baru")
	}

	// API: 401 lalu refresh eksplisit.
	koki.dropCookie("of_access")
	expect(t, koki.do("GET", "/api/auth/me", nil, false), 401, "me tanpa access token")
	expect(t, koki.do("POST", "/api/auth/refresh", nil, true), 200, "refresh")
	me := koki.do("GET", "/api/auth/me", nil, false)
	expect(t, me, 200, "me setelah refresh")
	if me.body["role"] != "koki" {
		t.Errorf("role salah: %v", me.body["role"])
	}

	// Logout mencabut sesi: refresh lama tidak bisa dipakai lagi.
	oldRefresh := koki.cookie("of_refresh")
	expect(t, koki.do("POST", "/api/auth/logout", nil, true), 204, "logout")
	r = koki.do("GET", "/dapur", nil, false)
	expect(t, r, 302, "halaman setelah logout")

	thief := newClient(t, srv)
	u, _ := url.Parse(srv.URL)
	thief.jar.SetCookies(u, []*http.Cookie{{Name: "of_refresh", Value: oldRefresh, Path: "/"}})
	expect(t, thief.do("GET", "/dapur", nil, false), 302, "refresh token yang sudah logout")
}

// ---------------------------------------------------------------- FR-06

func TestKataSandi_GantiSendiriDanAturUlangKoki(t *testing.T) {
	srv := newServer(t)
	kasir := loggedIn(t, srv, "kasir", kasirPass)

	r := kasir.do("POST", "/api/auth/password",
		map[string]any{"current_password": "keliru", "new_password": "baru-123"}, true)
	expect(t, r, 422, "sandi lama salah")
	r = kasir.do("POST", "/api/auth/password",
		map[string]any{"current_password": kasirPass, "new_password": "123"}, true)
	expect(t, r, 422, "sandi baru terlalu pendek")
	r = kasir.do("POST", "/api/auth/password",
		map[string]any{"current_password": kasirPass, "new_password": "baru-123"}, true)
	expect(t, r, 204, "ganti sandi")
	expect(t, kasir.do("GET", "/kasir", nil, false), 302, "sesi berakhir setelah ganti sandi")

	expect(t, newClient(t, srv).login("kasir", kasirPass, false), 401, "sandi lama")
	kasir = loggedIn(t, srv, "kasir", "baru-123")

	// Atur ulang sandi koki.
	users := kasir.do("GET", "/api/users", nil, false)
	expect(t, users, 200, "daftar koki")
	if len(users.list) != 1 {
		t.Fatalf("harusnya 1 akun koki, dapat %d", len(users.list))
	}
	kokiID := int64(users.list[0].(map[string]any)["id"].(float64))
	if _, ok := users.list[0].(map[string]any)["password_hash"]; ok {
		t.Error("hash kata sandi tidak boleh dikirim")
	}

	kokiSession := loggedIn(t, srv, "koki", kokiPass)
	r = kasir.do("PUT", fmt.Sprintf("/api/users/%d/password", kokiID), map[string]any{"new_password": "dapur-baru"}, true)
	expect(t, r, 204, "atur ulang sandi koki")
	expect(t, kokiSession.do("GET", "/dapur", nil, false), 200, "access token lama masih berlaku sebentar")
	kokiSession.dropCookie("of_access")
	expect(t, kokiSession.do("GET", "/dapur", nil, false), 302, "sesi koki lama dicabut")
	expect(t, newClient(t, srv).login("koki", "dapur-baru", false), 200, "koki masuk dengan sandi baru")

	// Kasir tidak bisa mengatur ulang akun kasir lewat jalur ini.
	me := kasir.do("GET", "/api/auth/me", nil, false)
	kasirID := int64(me.body["id"].(float64))
	r = kasir.do("PUT", fmt.Sprintf("/api/users/%d/password", kasirID), map[string]any{"new_password": "apasaja1"}, true)
	expect(t, r, 403, "atur ulang akun kasir")
}

// ---------------------------------------------------------------- FR-30 s.d. FR-34 + seed

func TestMenu_SeedDanKelolaMenuLengkap(t *testing.T) {
	srv := newServer(t)
	kasir := loggedIn(t, srv, "kasir", kasirPass)

	// Seed: contoh menu Kedai Mang Robin.
	seed := kasir.do("GET", "/api/menu", nil, false)
	expect(t, seed, 200, "daftar menu")
	if len(seed.list) != 3 {
		t.Fatalf("seed harus 3 kategori, dapat %d", len(seed.list))
	}
	ayam := seed.list[0].(map[string]any)
	spicy := ayam["menus"].([]any)[0].(map[string]any)
	if spicy["name"] != "Ayam Spicy" || len(spicy["variants"].([]any)) != 3 {
		t.Fatalf("seed Ayam Spicy Level 1-3 tidak ada: %v", spicy)
	}

	// Kategori baru + menu + varian.
	cat := kasir.do("POST", "/api/categories", map[string]any{"name": "Gorengan"}, true)
	expect(t, cat, 201, "tambah kategori")
	catID := cat.body["id"].(float64)
	expect(t, kasir.do("POST", "/api/categories", map[string]any{"name": "gorengan"}, true), 409, "kategori kembar")
	expect(t, kasir.do("POST", "/api/categories", map[string]any{"name": "  "}, true), 422, "kategori kosong")

	menu := kasir.do("POST", "/api/menu", map[string]any{"name": "Tahu Isi", "price": 2000, "category_id": catID}, true)
	expect(t, menu, 201, "tambah menu")
	menuID := menu.body["id"].(float64)
	expect(t, kasir.do("POST", "/api/menu", map[string]any{"name": "Tempe", "category_id": catID}, true), 422, "menu tanpa harga")

	v := kasir.do("POST", fmt.Sprintf("/api/menu/%.0f/variants", menuID), map[string]any{"name": "Pedas", "price": 2500}, true)
	expect(t, v, 201, "tambah varian")
	expect(t, kasir.do("PATCH", fmt.Sprintf("/api/menu/%.0f", menuID),
		map[string]any{"name": "Tahu Isi Sayur", "price": 2500, "category_id": catID}, true), 200, "ubah menu")

	// FR-32: nonaktifkan → tidak tampil dan tidak bisa dipesan.
	expect(t, kasir.do("PATCH", fmt.Sprintf("/api/menu/%.0f/active", menuID), map[string]any{"is_active": false}, true), 204, "nonaktifkan")
	if containsMenu(kasir.do("GET", "/api/menu", nil, false).list, "Tahu Isi Sayur") {
		t.Error("menu nonaktif tidak boleh tampil di halaman pesanan")
	}
	if !containsMenu(kasir.do("GET", "/api/menu?all=1", nil, false).list, "Tahu Isi Sayur") {
		t.Error("menu nonaktif harus tetap tampil di Kelola Menu")
	}
	order := map[string]any{
		"customer_name": "Budi", "table_number": "3", "amount_paid": 10000,
		"items": []map[string]any{{"menu_item_id": menuID, "variant_id": v.body["id"], "quantity": 1}},
	}
	expect(t, kasir.do("POST", "/api/orders", order, true), 422, "pesan menu nonaktif")

	expect(t, kasir.do("PATCH", fmt.Sprintf("/api/menu/%.0f/active", menuID), map[string]any{"is_active": true}, true), 204, "aktifkan")
	created := kasir.do("POST", "/api/orders", order, true)
	expect(t, created, 201, "pesan menu aktif")
	item := created.body["items"].([]any)[0].(map[string]any)
	if item["variant_name"] != "Pedas" || item["price_at_order"].(float64) != 2500 {
		t.Errorf("snapshot varian salah: %v", item)
	}

	// FR-33: hapus menu yang sudah dipesan → riwayat tetap utuh.
	expect(t, kasir.do("DELETE", fmt.Sprintf("/api/categories/%.0f", catID), nil, true), 409, "hapus kategori berisi menu")
	expect(t, kasir.do("DELETE", fmt.Sprintf("/api/menu/%.0f", menuID), nil, true), 204, "hapus menu yang pernah dipesan")
	got := kasir.do("GET", fmt.Sprintf("/api/orders/%.0f", created.body["id"].(float64)), nil, false)
	gotItem := got.body["items"].([]any)[0].(map[string]any)
	if gotItem["menu_name"] != "Tahu Isi Sayur" || gotItem["variant_name"] != "Pedas" {
		t.Errorf("riwayat pesanan berubah setelah menu dihapus: %v", gotItem)
	}
	expect(t, kasir.do("DELETE", fmt.Sprintf("/api/categories/%.0f", catID), nil, true), 204, "hapus kategori kosong")

	// FR-34: ubah urutan kategori.
	all := kasir.do("GET", "/api/menu?all=1", nil, false).list
	ids := []float64{}
	for i := len(all) - 1; i >= 0; i-- {
		ids = append(ids, all[i].(map[string]any)["id"].(float64))
	}
	expect(t, kasir.do("PUT", "/api/categories/order", map[string]any{"ids": ids}, true), 204, "ubah urutan")
	after := kasir.do("GET", "/api/menu?all=1", nil, false).list
	if after[0].(map[string]any)["id"].(float64) != ids[0] {
		t.Error("urutan kategori tidak tersimpan")
	}
}

// Koki tidak boleh membatalkan pesanan; alur status tidak bisa dilompati.
func TestStatus_KokiTidakBisaMembatalkan(t *testing.T) {
	srv := newServer(t)
	kasir := loggedIn(t, srv, "kasir", kasirPass)
	koki := loggedIn(t, srv, "koki", kokiPass)

	menus := kasir.do("GET", "/api/menu", nil, false).list
	kwetiau := menus[1].(map[string]any)["menus"].([]any)[0].(map[string]any)
	created := kasir.do("POST", "/api/orders", map[string]any{
		"customer_name": "Meja 2", "table_number": "3", "amount_paid": 20000,
		"items": []map[string]any{{"menu_item_id": kwetiau["id"], "quantity": 1, "note": "tanpa sayur"}},
	}, true)
	expect(t, created, 201, "buat pesanan")
	id := created.body["id"].(float64)

	path := fmt.Sprintf("/api/orders/%.0f/status", id)
	expect(t, koki.do("PATCH", path, map[string]any{"status": "cancelled"}, true), 422, "koki membatalkan")
	expect(t, koki.do("PATCH", path, map[string]any{"status": "done"}, true), 422, "lompat ke selesai")
	expect(t, koki.do("PATCH", path, map[string]any{"status": "cooking"}, true), 200, "mulai masak")
	expect(t, koki.do("PATCH", path, map[string]any{"status": "done"}, true), 200, "selesai")
}

func containsMenu(cats []any, name string) bool {
	for _, c := range cats {
		for _, m := range c.(map[string]any)["menus"].([]any) {
			if m.(map[string]any)["name"] == name {
				return true
			}
		}
	}
	return false
}
