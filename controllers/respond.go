package controllers

import (
	"net/http"
	"strconv"
	"unicode"

	"github.com/gin-gonic/gin"
)

// msgBadInput dipakai saat isi permintaan tidak bisa dibaca. Pesan validasi
// bawaan Gin berbahasa Inggris dan teknis, jadi tidak ditampilkan ke pengguna.
const msgBadInput = "Data yang dikirim tidak lengkap atau tidak valid"

func badInput(c *gin.Context) {
	c.JSON(http.StatusBadRequest, gin.H{"error": msgBadInput})
}

func serverError(c *gin.Context, err error) {
	_ = c.Error(err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "Terjadi kesalahan di server. Coba lagi sebentar."})
}

// paramID membaca parameter :id. Mengirim 400 dan mengembalikan false bila tidak valid.
func paramID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return 0, false
	}
	return id, true
}

// sentence mengubah pesan error menjadi kalimat untuk pengguna (huruf awal kapital).
func sentence(err error) string {
	r := []rune(err.Error())
	if len(r) == 0 {
		return ""
	}
	return string(unicode.ToUpper(r[0])) + string(r[1:])
}
