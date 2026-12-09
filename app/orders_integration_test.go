//go:build integration

package app

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Feature test Sprint 2–4: pesanan, dapur, Grab, struk, pengeluaran, dan laporan.

type seedMenu struct {
	id       float64
	variants map[string]float64
}

// seededMenus mengembalikan menu hasil seed: nama → id dan varian.
func seededMenus(t *testing.T, kasir *client) map[string]seedMenu {
	t.Helper()
	out := map[string]seedMenu{}
	for _, c := range kasir.do("GET", "/api/menu", nil, false).list {
		for _, m := range c.(map[string]any)["menus"].([]any) {
			mm := m.(map[string]any)
			sm := seedMenu{id: mm["id"].(float64), variants: map[string]float64{}}
			for _, v := range mm["variants"].([]any) {
				vv := v.(map[string]any)
				sm.variants[vv["name"].(string)] = vv["id"].(float64)
			}
			out[mm["name"].(string)] = sm
		}
	}
	return out
}

func item(menuID float64, qty int) map[string]any {
	return map[string]any{"menu_item_id": menuID, "quantity": qty}
}

func path(format string, id any) string {
	return fmt.Sprintf(format, id.(float64))
}

// Skenario UAT 1, 2, dan FR-11/FR-13/FR-14/FR-15/FR-16/FR-23.
func TestPesanan_SkenarioUATKasirKeDapur(t *testing.T) {
	srv := newServer(t)
	kasir := loggedIn(t, srv, "kasir", kasirPass)
	koki := loggedIn(t, srv, "koki", kokiPass)
	m := seededMenus(t, kasir)

	spicy := m["Ayam Spicy"]
	lv2 := item(spicy.id, 1)
	lv2["variant_id"] = spicy.variants["Level 2"]
	lv2["note"] = "tanpa sayur"
	// Ayam Spicy Lv2 15.000 + Kwetiau Goreng 15.000 + Es Teh Manis 4.000 = 34.000; bayar 50.000.
	created := kasir.do("POST", "/api/orders", map[string]any{
		"customer_name": "Meja 3", "table_number": "3", "amount_paid": 50000,
		"items": []any{lv2, item(m["Kwetiau Goreng"].id, 1), item(m["Es Teh Manis"].id, 1)},
	}, true)
	expect(t, created, 201, "konfirmasi pesanan")
	o := created.body
	if o["total"].(float64) != 34000 || o["change_amount"].(float64) != 16000 {
		t.Fatalf("total/kembalian salah: %v / %v", o["total"], o["change_amount"])
	}
	if o["queue_number"].(float64) != 1 || o["status"] != "pending" || o["source"] != "dine_in" {
		t.Errorf("pesanan pertama harus #001 Menunggu Di Tempat: %v", o)
	}
	id := o["id"]

	// Struk: halaman khusus kasir; data pesanan tersedia untuk dicetak ulang.
	expect(t, kasir.do("GET", path("/struk/%.0f", id), nil, false), 200, "halaman struk")

	// Dapur: pesanan muncul tanpa nominal uang (koki tidak berhak melihat keuangan).
	queue := koki.do("GET", "/api/orders?active=1", nil, false)
	expect(t, queue, 200, "antrean dapur")
	first := queue.body["data"].([]any)[0].(map[string]any)
	for _, money := range []string{"total", "subtotal", "amount_paid", "change_amount"} {
		if _, ok := first[money]; ok {
			t.Errorf("koki tidak boleh menerima field %q", money)
		}
	}
	if first["items"].([]any)[0].(map[string]any)["note"] != "tanpa sayur" {
		t.Error("catatan harus sampai ke dapur")
	}
	single := koki.do("GET", path("/api/orders/%.0f", id), nil, false)
	if _, ok := single.body["total"]; ok {
		t.Error("detail pesanan untuk koki tidak boleh memuat total")
	}

	// UAT 2: Mulai Masak → Selesai, terlihat di daftar kasir.
	st := path("/api/orders/%.0f/status", id)
	expect(t, koki.do("PATCH", st, map[string]any{"status": "cooking"}, true), 200, "mulai masak")
	expect(t, koki.do("PATCH", st, map[string]any{"status": "cooking"}, true), 422, "mulai masak dua kali")
	expect(t, koki.do("PATCH", st, map[string]any{"status": "done"}, true), 200, "selesai")
	got := kasir.do("GET", path("/api/orders/%.0f", id), nil, false)
	if got.body["status"] != "done" || got.body["done_at"] == nil || got.body["cooking_at"] == nil {
		t.Errorf("kasir harus melihat status Selesai beserta waktunya: %v", got.body)
	}
	done := kasir.do("GET", "/api/orders?status=done&date="+time.Now().Format("2006-01-02"), nil, false)
	if done.body["meta"].(map[string]any)["total_items"].(float64) != 1 {
		t.Error("pesanan harus masuk daftar Selesai hari ini")
	}
}

func TestPesanan_NamaOpsionalDanNomorBerurut(t *testing.T) {
	srv := newServer(t)
	kasir := loggedIn(t, srv, "kasir", kasirPass)
	m := seededMenus(t, kasir)

	for want := 1; want <= 3; want++ {
		r := kasir.do("POST", "/api/orders", map[string]any{"table_number": "3", "amount_paid": 4000, "items": []any{item(m["Air Mineral"].id, 1)}}, true)
		expect(t, r, 201, "pesanan tanpa nama")
		if r.body["queue_number"].(float64) != float64(want) || r.body["customer_name"] != "" {
			t.Errorf("nomor %d / nama kosong salah: %v", want, r.body)
		}
	}
	r := kasir.do("POST", "/api/orders", map[string]any{"table_number": "3", "amount_paid": 1000, "items": []any{item(m["Air Mineral"].id, 1)}}, true)
	expect(t, r, 422, "uang kurang")
	if !strings.Contains(r.body["error"].(string), "Uang diterima kurang") {
		t.Errorf("pesan uang kurang tidak jelas: %v", r.body["error"])
	}
}

// FR-20 & FR-21 (+ skenario UAT 6).
func TestPesanan_UbahDanBatalHanyaSaatMenunggu(t *testing.T) {
	srv := newServer(t)
	kasir := loggedIn(t, srv, "kasir", kasirPass)
	koki := loggedIn(t, srv, "koki", kokiPass)
	m := seededMenus(t, kasir)

	a := kasir.do("POST", "/api/orders", map[string]any{"table_number": "3", "amount_paid": 20000, "items": []any{item(m["Es Jeruk"].id, 1)}}, true)
	expect(t, a, 201, "pesanan A")
	edit := kasir.do("PUT", path("/api/orders/%.0f", a.body["id"]), map[string]any{
		"customer_name": "Budi", "table_number": "3", "amount_paid": 20000,
		"items": []any{item(m["Es Jeruk"].id, 2), item(m["Air Mineral"].id, 1)},
	}, true)
	expect(t, edit, 200, "ubah pesanan Menunggu")
	if edit.body["is_edited"] != true || edit.body["total"].(float64) != 14000 || edit.body["change_amount"].(float64) != 6000 {
		t.Errorf("hasil ubah salah: %v", edit.body)
	}
	kitchen := koki.do("GET", "/api/orders?active=1", nil, false).body["data"].([]any)[0].(map[string]any)
	if kitchen["is_edited"] != true || len(kitchen["items"].([]any)) != 2 {
		t.Error("dapur harus melihat perubahan dan tanda Diubah")
	}

	// Batal wajib alasan; pesanan batal hilang dari antrean dan tidak dihitung.
	cancel := path("/api/orders/%.0f/cancel", a.body["id"])
	expect(t, kasir.do("POST", cancel, map[string]any{"reason": " "}, true), 422, "batal tanpa alasan")
	c := kasir.do("POST", cancel, map[string]any{"reason": "Pelanggan tidak jadi"}, true)
	expect(t, c, 200, "batal dengan alasan")
	if c.body["cancel_reason"] != "Pelanggan tidak jadi" {
		t.Errorf("alasan tidak tersimpan: %v", c.body)
	}
	if n := koki.do("GET", "/api/orders?active=1", nil, false).body["meta"].(map[string]any)["total_items"].(float64); n != 0 {
		t.Errorf("pesanan batal harus hilang dari antrean dapur, masih %v", n)
	}

	// Pesanan yang sudah dimasak tidak bisa diubah atau dibatalkan.
	b := kasir.do("POST", "/api/orders", map[string]any{"table_number": "3", "amount_paid": 5000, "items": []any{item(m["Es Jeruk"].id, 1)}}, true)
	expect(t, koki.do("PATCH", path("/api/orders/%.0f/status", b.body["id"]), map[string]any{"status": "cooking"}, true), 200, "mulai masak")
	expect(t, kasir.do("PUT", path("/api/orders/%.0f", b.body["id"]), map[string]any{
		"table_number": "3", "amount_paid": 5000, "items": []any{item(m["Es Jeruk"].id, 1)}}, true), 409, "ubah saat dimasak")
	expect(t, kasir.do("POST", path("/api/orders/%.0f/cancel", b.body["id"]), map[string]any{"reason": "x"}, true), 409, "batal saat dimasak")

	rep := kasir.do("GET", "/api/reports/daily", nil, false).body
	if rep["income"].(float64) != 5000 || rep["cancelled_orders"].(float64) != 1 || rep["total_orders"].(float64) != 1 {
		t.Errorf("pesanan batal tidak boleh dihitung sebagai pemasukan: %v", rep)
	}
}

// FR-17: koki bisa membatalkan langkah yang salah tekan.
func TestStatus_BatalkanLangkah(t *testing.T) {
	srv := newServer(t)
	kasir := loggedIn(t, srv, "kasir", kasirPass)
	koki := loggedIn(t, srv, "koki", kokiPass)
	m := seededMenus(t, kasir)

	o := kasir.do("POST", "/api/orders", map[string]any{"table_number": "3", "amount_paid": 5000, "items": []any{item(m["Es Jeruk"].id, 1)}}, true)
	id := o.body["id"]
	expect(t, koki.do("POST", path("/api/orders/%.0f/undo", id), nil, true), 409, "undo saat masih Menunggu")
	expect(t, koki.do("PATCH", path("/api/orders/%.0f/status", id), map[string]any{"status": "cooking"}, true), 200, "mulai masak")
	r := koki.do("POST", path("/api/orders/%.0f/undo", id), nil, true)
	expect(t, r, 200, "batalkan langkah")
	if r.body["status"] != "pending" {
		t.Errorf("harus kembali ke Menunggu: %v", r.body["status"])
	}
}

// Skenario UAT 3 + FR-40–FR-45.
func TestGrab_KodeWajibUnikDanBisaDicari(t *testing.T) {
	srv := newServer(t)
	kasir := loggedIn(t, srv, "kasir", kasirPass)
	koki := loggedIn(t, srv, "koki", kokiPass)
	m := seededMenus(t, kasir)
	grab := func(code string, total any) resp {
		body := map[string]any{"source": "grab", "grab_order_id": code, "items": []any{item(m["Kwetiau Nyemek"].id, 2)}}
		if total != nil {
			body["grab_total"] = total
		}
		return kasir.do("POST", "/api/orders", body, true)
	}

	expect(t, grab("", nil), 422, "kode Grab kosong")
	g := grab("GF-123", 33000)
	expect(t, g, 201, "pesanan Grab")
	if g.body["source"] != "grab" || g.body["payment_method"] != "grab" || g.body["subtotal"].(float64) != 30000 ||
		g.body["total"].(float64) != 33000 || g.body["amount_paid"].(float64) != 0 {
		t.Errorf("pesanan Grab salah: %v", g.body)
	}

	dup := grab("gf-123", nil)
	expect(t, dup, 409, "kode Grab kembar")
	if !strings.Contains(dup.body["error"].(string), "sudah pernah dicatat") {
		t.Errorf("pesan duplikat tidak jelas: %v", dup.body["error"])
	}

	kitchen := koki.do("GET", "/api/orders?active=1", nil, false).body["data"].([]any)[0].(map[string]any)
	if kitchen["source"] != "grab" || kitchen["grab_order_id"] != "GF-123" {
		t.Errorf("dapur harus melihat label GRAB dan kodenya: %v", kitchen)
	}

	kasir.do("POST", "/api/orders", map[string]any{"table_number": "3", "amount_paid": 4000, "items": []any{item(m["Air Mineral"].id, 1)}}, true)
	found := kasir.do("GET", "/api/orders?q=gf-12", nil, false).body
	if found["meta"].(map[string]any)["total_items"].(float64) != 1 {
		t.Errorf("cari kode Grab harus menemukan 1 pesanan: %v", found["meta"])
	}
	onlyGrab := kasir.do("GET", "/api/orders?source=grab", nil, false).body
	if onlyGrab["meta"].(map[string]any)["total_items"].(float64) != 1 {
		t.Error("saring sumber Grab salah")
	}

	rep := kasir.do("GET", "/api/reports/daily", nil, false).body
	if rep["income_grab"].(float64) != 33000 || rep["income_dine_in"].(float64) != 4000 || rep["orders_grab"].(float64) != 1 {
		t.Errorf("rekap harus memisahkan Grab dan Di Tempat: %v", rep)
	}
}

// Skenario UAT 5 + FR-51–FR-56.
func TestLaporan_PengeluaranDanRekap(t *testing.T) {
	srv := newServer(t)
	kasir := loggedIn(t, srv, "kasir", kasirPass)
	m := seededMenus(t, kasir)

	kasir.do("POST", "/api/orders", map[string]any{"table_number": "3", "amount_paid": 50000, "items": []any{item(m["Kwetiau Goreng"].id, 2)}}, true) // 30.000

	exp := kasir.do("POST", "/api/expenses", map[string]any{"category": "bahan_baku", "description": "Beli ayam", "amount": 200000}, true)
	expect(t, exp, 201, "catat pengeluaran")
	expect(t, kasir.do("POST", "/api/expenses", map[string]any{"category": "gaji", "description": "x", "amount": 1}, true), 422, "kategori salah")
	expect(t, kasir.do("POST", "/api/expenses", map[string]any{"category": "lainnya", "description": "x", "amount": 0}, true), 422, "nominal nol")

	rep := kasir.do("GET", "/api/reports/daily", nil, false).body
	if rep["income"].(float64) != 30000 || rep["expenses"].(float64) != 200000 || rep["profit"].(float64) != 30000-200000 {
		t.Fatalf("laba/rugi harus pemasukan − pengeluaran: %v", rep)
	}

	// Ubah lalu hapus pengeluaran langsung memengaruhi rekap.
	eid := exp.body["id"]
	expect(t, kasir.do("PATCH", path("/api/expenses/%.0f", eid), map[string]any{
		"category": "bahan_baku", "description": "Beli ayam", "amount": 150000, "expense_date": time.Now().Format("2006-01-02"),
	}, true), 200, "ubah pengeluaran")
	if kasir.do("GET", "/api/reports/daily", nil, false).body["profit"].(float64) != -120000 {
		t.Error("ubah pengeluaran harus memperbarui laba/rugi")
	}

	month := kasir.do("GET", "/api/reports/monthly", nil, false).body
	total := month["total"].(map[string]any)
	if total["income"].(float64) != 30000 || total["expenses"].(float64) != 150000 {
		t.Errorf("total bulanan salah: %v", total)
	}
	if len(month["days"].([]any)) != time.Now().Day() {
		t.Errorf("rekap bulan berjalan harus berisi tanggal 1 sampai hari ini")
	}

	expect(t, kasir.do("DELETE", path("/api/expenses/%.0f", eid), nil, true), 204, "hapus pengeluaran")
	if kasir.do("GET", "/api/reports/daily", nil, false).body["expenses"].(float64) != 0 {
		t.Error("hapus pengeluaran harus memperbarui rekap")
	}

	// Ekspor CSV.
	for _, p := range []string{"/api/reports/daily/export", "/api/reports/monthly/export"} {
		req, _ := http.NewRequest("GET", kasir.base+p, nil)
		res, err := kasir.http.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 200 || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/csv") ||
			!strings.Contains(res.Header.Get("Content-Disposition"), ".csv") || len(body) < 10 {
			t.Errorf("%s: ekspor CSV gagal (%d %s)", p, res.StatusCode, res.Header.Get("Content-Type"))
		}
	}
}

// Revisi UI: makan di tempat wajib nomor meja, bawa pulang wajib nama, pembayaran QRIS dibayar pas.
func TestPesanan_JenisDanQRIS(t *testing.T) {
	srv := newServer(t)
	kasir := loggedIn(t, srv, "kasir", kasirPass)
	m := seededMenus(t, kasir)
	teh := item(m["Es Teh Manis"].id, 1) // 4.000

	expect(t, kasir.do("POST", "/api/orders", map[string]any{"amount_paid": 4000, "items": []any{teh}}, true), 422, "makan di tempat tanpa meja")
	expect(t, kasir.do("POST", "/api/orders", map[string]any{"source": "takeaway", "amount_paid": 4000, "items": []any{teh}}, true), 422, "bawa pulang tanpa nama")
	expect(t, kasir.do("POST", "/api/orders", map[string]any{"table_number": "1", "payment_method": "emas", "amount_paid": 4000, "items": []any{teh}}, true), 422, "metode bayar tak dikenal")

	dine := kasir.do("POST", "/api/orders", map[string]any{"table_number": "a7", "amount_paid": 5000, "items": []any{teh}}, true)
	expect(t, dine, 201, "makan di tempat")
	if dine.body["table_number"] != "A7" || dine.body["change_amount"].(float64) != 1000 {
		t.Errorf("meja harus huruf besar dan kembalian dihitung: %v", dine.body)
	}

	qris := kasir.do("POST", "/api/orders", map[string]any{
		"source": "takeaway", "customer_name": "Sari", "payment_method": "qris", "items": []any{teh, teh},
	}, true)
	expect(t, qris, 201, "bawa pulang QRIS")
	if qris.body["payment_method"] != "qris" || qris.body["amount_paid"].(float64) != 8000 ||
		qris.body["change_amount"].(float64) != 0 || qris.body["table_number"] != "" {
		t.Errorf("QRIS harus dibayar pas tanpa meja: %v", qris.body)
	}

	found := kasir.do("GET", "/api/orders?q=a7", nil, false).body
	if found["meta"].(map[string]any)["total_items"].(float64) != 1 {
		t.Errorf("cari nomor meja harus menemukan 1 pesanan: %v", found["meta"])
	}

	day := time.Now().Format("2006-01-02")
	rng := kasir.do("GET", "/api/reports/range?from="+day+"&to="+day, nil, false)
	expect(t, rng, 200, "laporan rentang")
	total := rng.body["total"].(map[string]any)
	if total["income_cash"].(float64) != 4000 || total["income_qris"].(float64) != 8000 || total["income"].(float64) != 12000 {
		t.Errorf("rekap per metode bayar salah: %v", total)
	}
	expect(t, kasir.do("GET", "/api/reports/range?from="+day+"&to=2000-01-01", nil, false), 422, "rentang terbalik")
	csv := kasir.do("GET", "/api/reports/range/export?from="+day+"&to="+day, nil, false)
	expect(t, csv, 200, "unduh CSV rentang")
}

// Pencarian memahami "Meja 7", nama pelanggan, dan nama menu; kasir menandai pesanan selesai sudah diambil.
func TestPesanan_CariDanSudahDiambil(t *testing.T) {
	srv := newServer(t)
	kasir := loggedIn(t, srv, "kasir", kasirPass)
	koki := loggedIn(t, srv, "koki", kokiPass)
	m := seededMenus(t, kasir)

	dine := kasir.do("POST", "/api/orders", map[string]any{"table_number": "7", "amount_paid": 5000, "items": []any{item(m["Es Teh Manis"].id, 1)}}, true)
	expect(t, dine, 201, "pesanan meja 7")
	expect(t, kasir.do("POST", "/api/orders", map[string]any{
		"source": "takeaway", "customer_name": "Sari Lestari", "payment_method": "qris", "items": []any{item(m["Kwetiau Goreng"].id, 1)},
	}, true), 201, "pesanan bawa pulang")

	count := func(q string) float64 {
		return kasir.do("GET", "/api/orders?q="+url.QueryEscape(q), nil, false).body["meta"].(map[string]any)["total_items"].(float64)
	}
	for q, want := range map[string]float64{"Meja 7": 1, "meja7": 1, "7": 1, "sari": 1, "LESTARI": 1, "kwetiau": 1, "es teh": 1, "Meja 9": 0, "budi": 0} {
		if got := count(q); got != want {
			t.Errorf("cari %q: mau %v, dapat %v", q, want, got)
		}
	}

	id := dine.body["id"]
	expect(t, kasir.do("POST", path("/api/orders/%.0f/pickup", id), nil, true), 409, "tandai diambil sebelum selesai")
	expect(t, koki.do("PATCH", path("/api/orders/%.0f/status", id), map[string]any{"status": "cooking"}, true), 200, "mulai masak")
	expect(t, koki.do("PATCH", path("/api/orders/%.0f/status", id), map[string]any{"status": "done"}, true), 200, "selesai")

	ready := func() float64 {
		return kasir.do("GET", "/api/orders?ready=1&date="+time.Now().Format("2006-01-02"), nil, false).body["meta"].(map[string]any)["total_items"].(float64)
	}
	if ready() != 1 {
		t.Fatal("pesanan selesai harus muncul di Siap diambil")
	}
	expect(t, koki.do("POST", path("/api/orders/%.0f/pickup", id), nil, true), 403, "koki menandai diambil")
	got := kasir.do("POST", path("/api/orders/%.0f/pickup", id), nil, true)
	expect(t, got, 200, "tandai sudah diambil")
	if got.body["picked_up_at"] == nil || got.body["status"] != "done" {
		t.Errorf("harus tercatat diambil dan tetap Selesai: %v", got.body)
	}
	if ready() != 0 {
		t.Error("pesanan yang sudah diambil harus hilang dari Siap diambil")
	}
	expect(t, kasir.do("DELETE", path("/api/orders/%.0f/pickup", id), nil, true), 200, "urungkan sudah diambil")
	if ready() != 1 {
		t.Error("urungkan harus mengembalikan pesanan ke Siap diambil")
	}

	// Koki membatalkan langkah Selesai: tanda diambil ikut hilang.
	kasir.do("POST", path("/api/orders/%.0f/pickup", id), nil, true)
	undo := koki.do("POST", path("/api/orders/%.0f/undo", id), nil, true)
	expect(t, undo, 200, "koki batalkan langkah")
	if undo.body["picked_up_at"] != nil {
		t.Errorf("batalkan langkah harus menghapus tanda diambil: %v", undo.body)
	}
}
