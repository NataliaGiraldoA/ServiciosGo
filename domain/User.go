package domain

import "time"

type User struct {
	UserId      int       `gorm:"column:user_id;primaryKey;autoIncrement"`
	Name        string    `gorm:"column:name;size:255"`
	Email       string    `gorm:"column:email;size:255"`
	Password    string    `gorm:"column:password_hash;size:255"`
	PhoneNumber string    `gorm:"column:phone_number;size:255"`
	Address     string    `gorm:"column:address;size:255"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoCreateTime"`
}

func (User) TableName() string { return "users" }
