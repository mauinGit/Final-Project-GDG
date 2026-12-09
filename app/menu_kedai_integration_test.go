//go:build integration

package app

import (
	"context"
	"io/fs"
	"testing"

	"FinalProjectBE/migrations"
)

// Migrasi 013 mengganti menu contoh bawaan dengan menu kedai, dan pesanan tanpa nasi memotong harga.
func TestMenuKedai_GantiMenuContohDanTanpaNasi(t *testing.T) {
	srv, pool := newServerPool(t)
	kasir := loggedIn(t, srv, "kasir", kasirPass)
	ctx := context.Background()

	// Database pengujian dimulai kosong, jadi seed mengisi menu contoh. Jalankan ulang
	// migrasi 013 seperti yang terjadi di database produksi yang masih berisi menu contoh.
	sql, err := fs.ReadFile(migrations.FS, "013_menu_kedai.sql")
	if err != nil {
		t.Fatal(err)
	}
	old := seededMenus(t, kasir)
	if _, ok := old["Kwetiau Nyemek"]; !ok {
		t.Fatal("database pengujian harus dimulai dengan menu contoh")
	}
	if _, err := pool.Exec(ctx, string(sql)); err != nil {
		t.Fatalf("migrasi menu kedai gagal: %v", err)
	}

	cats := kasir.do("GET", "/api/menu", nil, false).list
	names := []string{}
	total := 0
	for _, c := range cats {
		cm := c.(map[string]any)
		names = append(names, cm["name"].(string))
		total += len(cm["menus"].([]any))
	}
	if len(cats) != 6 || names[0] != "Nasi Goreng" || names[5] != "Minuman" || total != 57 {
		t.Fatalf("menu kedai salah: %v (%d menu)", names, total)
	}
	m := seededMenus(t, kasir)
	if _, ok := m["Kwetiau Nyemek"]; ok {
		t.Error("menu contoh harus diarsipkan")
	}
	geprek := m["Ayam Geprek"]
	if len(geprek.variants) != 3 {
		t.Fatalf("Ayam Geprek harus punya Level 1–3: %v", geprek.variants)
	}

	// Menjalankan migrasi lagi tidak boleh mengubah menu yang sekarang sudah milik kedai.
	if _, err := pool.Exec(ctx, string(sql)); err != nil {
		t.Fatal(err)
	}
	if again := seededMenus(t, kasir); again["Ayam Geprek"].id != geprek.id {
		t.Error("migrasi ulang tidak boleh mengganti menu kedai")
	}

	// Ayam Geprek Level 2 tanpa nasi: 15.000 - 3.000.
	lv2 := item(geprek.id, 1)
	lv2["variant_id"] = geprek.variants["Level 2"]
	lv2["without_rice"] = true
	o := kasir.do("POST", "/api/orders", map[string]any{
		"table_number": "2", "amount_paid": 20000,
		"items": []any{lv2, item(m["Es Teh Manis"].id, 1)},
	}, true)
	expect(t, o, 201, "pesan tanpa nasi")
	first := o.body["items"].([]any)[0].(map[string]any)
	if first["without_rice"] != true || first["price_at_order"].(float64) != 12000 || o.body["total"].(float64) != 16000 {
		t.Errorf("harga tanpa nasi salah: %v", o.body)
	}

	teh := item(m["Es Teh Manis"].id, 1)
	teh["without_rice"] = true
	expect(t, kasir.do("POST", "/api/orders", map[string]any{"table_number": "2", "amount_paid": 5000, "items": []any{teh}}, true),
		422, "tanpa nasi di menu yang tidak punya pilihan nasi")

	// Kelola Menu: pilihan nasi bisa diatur dan tetap tersimpan saat PATCH tanpa kolom itu.
	detail := kasir.do("GET", path("/api/menu/%.0f", geprek.id), nil, false).body
	expect(t, kasir.do("PATCH", path("/api/menu/%.0f", geprek.id), map[string]any{
		"name": "Ayam Geprek", "price": 16000, "category_id": detail["category_id"],
	}, true), 200, "ubah harga tanpa kolom nasi")
	got := kasir.do("GET", path("/api/menu/%.0f", geprek.id), nil, false).body
	if got["rice_optional"] != true || got["no_rice_discount"].(float64) != 3000 {
		t.Errorf("pilihan nasi harus tetap setelah PATCH tanpa kolom nasi: %v", got)
	}
	expect(t, kasir.do("PATCH", path("/api/menu/%.0f", geprek.id), map[string]any{
		"name": "Ayam Geprek", "price": 15000, "category_id": got["category_id"], "rice_optional": true, "no_rice_discount": 20000,
	}, true), 422, "potongan lebih dari harga")
}
