package domain

import "time"

type Record struct {
	RecordId    int       `gorm:"column:record_id;primaryKey;autoIncrement"`
	Title       string    `gorm:"column:title;size:255"`
	Artist      string    `gorm:"column:artist;size:255"`
	Genre       string    `gorm:"column:genre;size:255"`
	ReleaseYear string    `gorm:"column:release_year;size:255"`
	Price       float64   `gorm:"column:price;size:100"`
	Stock       int       `gorm:"column:stock_quantity;size:100"`
	Image       string    `gorm:"column:image;size:255"`
	CategoryId  int       `gorm:"column:category_id;not null"`
	Category    *Category `gorm:"foreignKey:CategoryId;references:CategoryId"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoCreateTime"`
}

func (Record) TableName() string { return "records" }
