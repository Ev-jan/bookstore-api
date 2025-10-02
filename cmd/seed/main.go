package main

import (
	"log"
	"math/rand"
	"time"

	"github.com/brianvoe/gofakeit/v7"

	"github.com/ev-jan/bookstore-api/internal/model"
	db "github.com/ev-jan/bookstore-api/internal/repository"
)

func main() {
	gofakeit.Seed(time.Now().UnixNano())

	db, err := db.Open()
	if err != nil {
		log.Fatalf("db: %v", err)
	}

	// ensure tables exist
	if err := db.AutoMigrate(&model.Person{}, &model.Genre{}, &model.Audiobook{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	// seed authors/narrators
	var people []model.Person
	for i := 0; i < 15; i++ {
		p := model.Person{Name: gofakeit.Name()}
		db.FirstOrCreate(&p, "name = ?", p.Name)
		people = append(people, p)
	}

	// seed genres
	paths := []string{
		"Architecture",
		"Art & Fashion",
		"Biography",
		"Business",
		"Crafts & Hobbies",
		"Drama",
		"Fiction",
		"Food & Drink",
		"Health & Wellbeing",
		"History & Politics",
		"Humor",
		"Poetry",
		"Psychology",
		"Science",
		"Technology",
		"Travel & Maps",
	}
	var genres []model.Genre
	for _, path := range paths {
		g := model.Genre{Path: path}
		db.FirstOrCreate(&g, "path = ?", path)
		genres = append(genres, g)
	}

	// seed audiobooks
	for i := 0; i < 40; i++ {
		title := gofakeit.Sentence(3)
		generatedSlug, err := gofakeit.Generate("{slug} ?????#####")
		if err != nil {
			generatedSlug = title
			log.Println(err)
		}
		a := model.Audiobook{
			ExternalID:      gofakeit.Numerify("########"),
			Title:           title,
			Slug:            generatedSlug,
			PublisherName:   gofakeit.Company(),
			ISBN13:          gofakeit.Numerify("978#########"),
			Description:     gofakeit.Paragraph(1, 3, 12, " "),
			ImageThumbURL:   "https://picsum.photos/seed/" + gofakeit.UUID() + "/120/160",
			ImageLargeURL:   "https://picsum.photos/seed/" + gofakeit.UUID() + "/600/800",
			SampleMP3URL:    "https://example.com/sample.mp3",
			PriceCents:      int(gofakeit.Price(5, 25) * 100),
			IsOnSale:        gofakeit.Bool(),
			NumCredits:      1,
			AvgRating:       float32(gofakeit.Number(0, 50)) / 10.0,
			NumRatings:      gofakeit.Number(0, 5000),
			DurationSeconds: gofakeit.Number(60*60, 12*60*60),
		}

		a.Authors = []model.Person{people[rand.Intn(len(people))]}
		if gofakeit.Bool() {
			a.Narrators = []model.Person{people[rand.Intn(len(people))]}
		}
		a.Genres = []model.Genre{genres[rand.Intn(len(genres))]}
		if gofakeit.Bool() {
			a.Genres = append(a.Genres, genres[rand.Intn(len(genres))])
		}
		if err := db.Create(&a).Error; err != nil {
			log.Fatalf("create: %v", err)
		}
	}
	log.Println("seeded ✔")
}
