package main

import (
	"log"
	"os"
	"time"

	"main/ai"
	"main/controllers"
	"main/fungsi"
	"main/helpers"
	"main/models"
	"main/wa"

	jwtV3 "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

func main() {

	//membaca file .env
	godotenv.Load()
	r := gin.Default()

	key_jwt := os.Getenv("KEY_JWT")
	authMiddleware, err := jwtV3.New(&jwtV3.GinJWTMiddleware{
		Realm:       "pcc",
		Key:         []byte(key_jwt),
		Timeout:     time.Hour,
		MaxRefresh:  time.Hour,
		IdentityKey: "id",

		PayloadFunc: func(data any) jwt.MapClaims {
			value, ok := data.(*models.User)
			if ok {
				return jwt.MapClaims{
					"id":   value.ID,
					"nama": value.Nama,
				}
			}
			return jwt.MapClaims{}
		},

		Authenticator: controllers.UserLogin,
	})

	if err != nil {
		log.Fatal("Failed to create JWT middleware")
	}

	errInit := authMiddleware.MiddlewareInit()
	if errInit != nil {
		log.Fatal("authMiddleware.MiddlewareInit() Error:" + errInit.Error())
	}

	//jika route tidak ada
	r.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"status": false,
			"pesan":  "Route tidak ditemukan",
		})
	})

	//panggil koneksi
	db := koneksi()

	//membuat variabel db untuk membawa koneksi
	r.Use(func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	})

	//auto migrate model ke database
	db.AutoMigrate(&models.Suhu{}, &models.Informasi{}, &models.User{}, &models.Penggajian{}, &models.Dokumen{}, &models.Pesan{})

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": true,
			"pesan":  "Berhasil tampil",
		})
	})

	r.POST("/telegram", func(c *gin.Context) {
		var input struct {
			Pesan string `json:"pesan" binding:"required"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(400, gin.H{
				"status": false,
				"pesan":  "Pesan wajib diisi",
			})
			return
		}

		helpers.SendTelegram(input.Pesan)

		c.JSON(200, gin.H{
			"status": true,
			"pesan":  "Pesan berhasil dikirim ke Telegram",
		})
	})

	r.POST("/programstudi", fungsi.BacaDataProdi)
	r.POST("/login", authMiddleware.LoginHandler)

	auth := r.Group("/backend/", authMiddleware.MiddlewareFunc())

	auth.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": true,
			"pesan":  "Berhasil tampil",
		})
	})

	auth.GET("/pesan", controllers.PesanTampil)
	auth.POST("/pesan", controllers.PesanTambah)
	auth.PUT("/pesan", controllers.PesanUbah)
	auth.DELETE("/pesan", controllers.PesanHapus)

	//METHOD DRIVE
	auth.POST("/drive", controllers.DriveUpload)
	auth.GET("/drive", controllers.DriveTampil)
	auth.GET("/drive/:id", controllers.DriveUnduh)

	//route user
	auth.GET("/user", controllers.UserTampil)
	auth.POST("/user", controllers.UserTambah)
	auth.PUT("/user", controllers.UserUbah)
	auth.DELETE("/user", controllers.UserHapus)

	//route suhu (dipindah ke backend)
	auth.GET("/suhu", controllers.Tampil1)
	auth.POST("/suhu", controllers.Tambah1)
	auth.PUT("/suhu", controllers.Ubah1)
	auth.DELETE("/suhu", controllers.Hapus1)

	//route informasi
	r.GET("/informasi", controllers.Tampil)
	r.POST("/informasi", controllers.Tambah)
	r.PUT("/informasi", controllers.Ubah)
	r.DELETE("/informasi", controllers.Hapus)

	gaji := auth.Group("/gaji")
	{
		gaji.GET("/", controllers.GajiTampil)
		gaji.POST("/", controllers.GajiTambah)
		gaji.PUT("/", controllers.GajiUbah)
		gaji.DELETE("/", controllers.GajiHapus)
	}

	//MEMBACA nilai port dari .env
	port := os.Getenv("PORT")
	go r.Run(":" + port)
	//ai.MulaiChatAi()
	ai.InitAi()
	wa.KoneksiWa(db)
}
