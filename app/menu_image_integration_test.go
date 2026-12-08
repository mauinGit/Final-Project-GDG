//go:build integration

package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"testing"
)

// Ikon kategori dan foto menu opsional (redesain UI).

func pngBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	img.Set(1, 1, color.RGBA{200, 100, 0, 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// upload mengirim multipart field "image" seperti browser.
func (c *client) upload(path string, data []byte) int {
	c.t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	fw, _ := w.CreateFormFile("image", "menu.png")
	fw.Write(data)
	w.Close()
	req, _ := http.NewRequest("PUT", c.base+path, &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("X-CSRF-Token", c.cookie("of_csrf"))
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

func TestKategori_IkonBawaan(t *testing.T) {
	srv := newServer(t)
	kasir := loggedIn(t, srv, "kasir", kasirPass)

	icons := map[string]string{}
	for _, c := range kasir.do("GET", "/api/menu", nil, false).list {
		cm := c.(map[string]any)
		icons[cm["name"].(string)] = cm["icon"].(string)
	}
	if icons["Ayam"] != "makanan" || icons["Minuman"] != "minuman" {
		t.Errorf("ikon seed ditebak dari nama: %v", icons)
	}

	r := kasir.do("POST", "/api/categories", map[string]any{"name": "Camilan"}, true)
	expect(t, r, http.StatusCreated, "kategori tanpa ikon")
	if r.body["icon"] != "snack" {
		t.Errorf("Camilan harus ditebak snack, dapat %v", r.body["icon"])
	}
	expect(t, kasir.do("PATCH", path("/api/categories/%v", r.body["id"]), map[string]any{"name": "Camilan", "icon": "minuman"}, true),
		http.StatusOK, "ganti ikon")
	expect(t, kasir.do("POST", "/api/categories", map[string]any{"name": "Lain", "icon": "pizza"}, true),
		http.StatusUnprocessableEntity, "ikon di luar daftar")
}

func TestMenu_FotoOpsional(t *testing.T) {
	srv := newServer(t)
	kasir := loggedIn(t, srv, "kasir", kasirPass)
	koki := loggedIn(t, srv, "koki", kokiPass)
	menu := seededMenus(t, kasir)["Ayam Spicy"]
	imgPath := path("/api/menu/%v/image", menu.id)

	imageURL := func() any {
		for _, c := range kasir.do("GET", "/api/menu", nil, false).list {
			for _, m := range c.(map[string]any)["menus"].([]any) {
				if mm := m.(map[string]any); mm["id"] == menu.id {
					return mm["image_url"]
				}
			}
		}
		return "tidak ketemu"
	}

	if imageURL() != nil {
		t.Fatal("menu baru belum punya foto (image_url null)")
	}
	if st := kasir.upload(imgPath, []byte("bukan gambar")); st != http.StatusUnprocessableEntity {
		t.Errorf("berkas bukan gambar harus 422, dapat %d", st)
	}
	if st := kasir.upload(imgPath, bytes.Repeat([]byte{0x89}, 2<<20)); st != http.StatusUnprocessableEntity {
		t.Errorf("foto > 1 MB harus 422, dapat %d", st)
	}
	if st := koki.upload(imgPath, pngBytes(t)); st != http.StatusForbidden {
		t.Errorf("koki tidak boleh mengunggah foto, dapat %d", st)
	}
	if st := kasir.upload(imgPath, pngBytes(t)); st != http.StatusNoContent {
		t.Fatalf("unggah foto gagal: %d", st)
	}

	u, ok := imageURL().(string)
	if !ok || u == "" {
		t.Fatalf("image_url harus terisi setelah unggah: %v", imageURL())
	}
	res, err := kasir.http.Get(kasir.base + u)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "image/png" || !bytes.Equal(got, pngBytes(t)) {
		t.Errorf("foto tidak tersaji utuh: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}

	expect(t, kasir.do("DELETE", imgPath, nil, true), http.StatusNoContent, "hapus foto")
	if imageURL() != nil {
		t.Error("setelah dihapus, menu kembali tanpa foto")
	}
	expect(t, kasir.do("GET", imgPath, nil, false), http.StatusNotFound, "foto yang sudah dihapus")
	if st := kasir.upload("/api/menu/99999/image", pngBytes(t)); st != http.StatusNotFound {
		t.Errorf("menu tidak ada harus 404, dapat %d", st)
	}
}
