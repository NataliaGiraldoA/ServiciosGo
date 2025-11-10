package domain

type Category struct {
	CategoryId  int    `gorm:"column:category_id;primaryKey;autoIncrement"`
	Name        string `gorm:"column:category_name;size:255"`
	Description string `gorm:"column:description;size:255"`
}

func (Category) TableName() string { return "categories" }
