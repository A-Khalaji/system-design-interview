package model

import "time"

type URL struct {
	ID          int64     `gorm:"primaryKey;autoIncrement:false" json:"id"`
	OriginalURL string    `gorm:"type:text;not null;uniqueIndex" json:"original_url"`
	ShortCode   string    `gorm:"type:varchar(20);not null;uniqueIndex" json:"short_code"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
}