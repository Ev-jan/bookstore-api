package main

import (
	"log"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/gorm"

	"github.com/ev-jan/bookstore-api/internal/model"
	db "github.com/ev-jan/bookstore-api/internal/repository"
)

func main() {
	_ = godotenv.Load() // safe no-op in Docker

	db, err := db.Open()
	if err != nil {
		log.Fatalf("db open: %v", err)
	}

	// Auto-migrate on start (creates tables if not exist)
	if err := migrate(db); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	r := gin.Default()
	r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"ok": true}) })
	r.GET("/audiobooks", listAudiobooks(db))

	port := os.Getenv("API_PORT")
	if port == "" || !strings.HasPrefix(port, ":") {
		port = ":8080"
	}
	log.Printf("listening on %s", port)
	if err := r.Run(port); err != nil {
		log.Fatal(err)
	}
}

func migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.Person{},
		&model.Genre{},
		&model.Audiobook{},
	)
}

func listAudiobooks(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var items []model.Audiobook
		if err := db.Preload("Authors").Preload("Narrators").Preload("Genres").
			Order("id desc").Limit(20).Find(&items).Error; err != nil {
			c.JSON(500, gin.H{"error": "query failed"})
			return
		}
		c.JSON(200, items)
	}
}
