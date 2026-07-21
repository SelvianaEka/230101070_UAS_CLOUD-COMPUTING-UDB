package controllers

import (
	"main/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ===================================
// Struktur Input JSON
// ===================================
type StrukturGaji struct {
	Id          uint    `json:"id"`
	NamaPegawai string  `json:"nama_pegawai"`
	GajiPokok   float64 `json:"gaji_pokok"`
	JamLembur   int     `json:"jam_lembur"`
}

type StrukturGajiHapus struct {
	Id uint `json:"id" binding:"required"`
}

// ===================================
// GET ALL DATA
// ===================================
func GajiTampil(c *gin.Context) {

	// ambil koneksi database
	db := c.MustGet("db").(*gorm.DB)

	// variabel penampung data
	var data []models.Penggajian

	// ambil semua data
	hasil := db.Find(&data)

	// cek hasil
	if hasil.Error == nil {

		c.JSON(http.StatusOK, gin.H{
			"status": true,
			"pesan":  "Berhasil tampil data",
			"data":   data,
		})

	} else {

		c.JSON(http.StatusOK, gin.H{
			"status": false,
			"pesan":  "Gagal tampil data",
			"error":  hasil.Error.Error(),
		})

	}
}

// ===================================
// TAMBAH DATA
// ===================================
func GajiTambah(c *gin.Context) {

	// ambil koneksi database
	db := c.MustGet("db").(*gorm.DB)

	// menangkap input JSON
	var input StrukturGaji

	if err := c.ShouldBindJSON(&input); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"status": false,
			"pesan":  "Gagal membaca input",
			"error":  err.Error(),
		})

		return
	}

	// hitung uang lembur
	uangLembur := float64(input.JamLembur) * 50000

	// hitung gaji kotor
	gajiKotor := input.GajiPokok + uangLembur

	// hitung pajak
	var pajak float64 = 0

	if gajiKotor > 5000000 {
		pajak = gajiKotor * 0.05
	}

	// hitung gaji bersih
	gajiBersih := gajiKotor - pajak

	// simpan ke model
	data := models.Penggajian{
		NamaPegawai: input.NamaPegawai,
		GajiPokok:   input.GajiPokok,
		JamLembur:   input.JamLembur,
		GajiKotor:   gajiKotor,
		Pajak:       pajak,
		GajiBersih:  gajiBersih,
	}

	// insert database
	hasil := db.Create(&data)

	// cek hasil
	if hasil.Error == nil {

		c.JSON(http.StatusOK, gin.H{
			"status": true,
			"pesan":  "Berhasil tambah data",
			"data":   data,
		})

	} else {

		c.JSON(http.StatusOK, gin.H{
			"status": false,
			"pesan":  "Gagal tambah data",
			"error":  hasil.Error.Error(),
		})

	}
}

// ===================================
// UBAH DATA
// ===================================
func GajiUbah(c *gin.Context) {

	// ambil koneksi database
	db := c.MustGet("db").(*gorm.DB)

	// menangkap input JSON
	var input StrukturGaji

	if err := c.ShouldBindJSON(&input); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"status": false,
			"pesan":  "Gagal membaca input",
			"error":  err.Error(),
		})

		return
	}

	// cari data berdasarkan ID
	var data models.Penggajian

	if err := db.First(&data, input.Id).Error; err != nil {

		c.JSON(http.StatusOK, gin.H{
			"status": false,
			"pesan":  "Data tidak ditemukan",
		})

		return
	}

	// hitung ulang
	uangLembur := float64(input.JamLembur) * 50000

	gajiKotor := input.GajiPokok + uangLembur

	var pajak float64 = 0

	if gajiKotor > 5000000 {
		pajak = gajiKotor * 0.05
	}

	gajiBersih := gajiKotor - pajak

	// update data
	data.NamaPegawai = input.NamaPegawai
	data.GajiPokok = input.GajiPokok
	data.JamLembur = input.JamLembur
	data.GajiKotor = gajiKotor
	data.Pajak = pajak
	data.GajiBersih = gajiBersih

	// simpan perubahan
	hasil := db.Save(&data)

	// cek hasil
	if hasil.Error == nil {

		c.JSON(http.StatusOK, gin.H{
			"status": true,
			"pesan":  "Berhasil ubah data",
			"data":   data,
		})

	} else {

		c.JSON(http.StatusOK, gin.H{
			"status": false,
			"pesan":  "Gagal ubah data",
			"error":  hasil.Error.Error(),
		})

	}
}

// ===================================
// HAPUS DATA (SOFT DELETE)
// ===================================
func GajiHapus(c *gin.Context) {

	// ambil koneksi database
	db := c.MustGet("db").(*gorm.DB)

	// menangkap input JSON
	var input StrukturGajiHapus

	if err := c.ShouldBindJSON(&input); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"status": false,
			"pesan":  "Gagal membaca input",
			"error":  err.Error(),
		})

		return
	}

	// cari data berdasarkan ID
	var data models.Penggajian

	if err := db.First(&data, input.Id).Error; err != nil {

		c.JSON(http.StatusOK, gin.H{
			"status": false,
			"pesan":  "Data tidak ditemukan",
		})

		return
	}

	// soft delete
	hasil := db.Delete(&data)

	// cek hasil
	if hasil.Error == nil {

		c.JSON(http.StatusOK, gin.H{
			"status": true,
			"pesan":  "Berhasil hapus data",
		})

	} else {

		c.JSON(http.StatusOK, gin.H{
			"status": false,
			"pesan":  "Gagal hapus data",
			"error":  hasil.Error.Error(),
		})

	}
}
