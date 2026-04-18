package model

import "time"

type ExhibitorProduct struct {
	ID          int64  `gorm:"primaryKey"` // data-id from pharmasources
	ExhibitorID int64  `gorm:"index"`
	Name        string
	CrawledAt   time.Time
	CreatedAt   time.Time
}
