package model

import "time"

type Audiobook struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	ExternalID    string     `gorm:"index"        json:"externalId,omitempty"`
	Title         string     `gorm:"index"        json:"title"`
	Slug          string     `gorm:"uniqueIndex"  json:"slug"`
	PublisherName string     `json:"publisherName,omitempty"`
	ISBN13        string     `gorm:"index"        json:"isbn13,omitempty"`
	ReleaseDate   *time.Time `json:"releaseDate,omitempty"`
	Description   string     `gorm:"type:text"    json:"description,omitempty"`

	// Media / images
	ImageThumbURL string `json:"imageThumbUrl,omitempty"`
	ImageLargeURL string `json:"imageLargeUrl,omitempty"`
	SampleMP3URL  string `json:"sampleMp3Url,omitempty"`

	// Commerce
	PriceCents     int  `json:"priceCents"`
	SalePriceCents *int `json:"salePriceCents,omitempty"`
	IsOnSale       bool `json:"isOnSale"`
	NumCredits     int  `json:"numCredits"`

	// Metrics
	AvgRating  float32 `json:"avgRating"`
	NumRatings int     `json:"numRatings"`

	// Playback
	DurationSeconds int `json:"durationSeconds"`

	// Relationships
	Authors   []Person `gorm:"many2many:audiobook_authors;"   json:"authors"`
	Narrators []Person `gorm:"many2many:audiobook_narrators;" json:"narrators"`
	Genres    []Genre  `gorm:"many2many:audiobook_genres;"    json:"genres"`

	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

type Person struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"uniqueIndex" json:"name"`
}

type Genre struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Path string `gorm:"uniqueIndex" json:"path"`
}
