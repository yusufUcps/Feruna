package domain

import "time"

type HistoryItems struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	StorageID uint      `gorm:"index" json:"storage_id"`

	Message   string    `gorm:"type:text" json:"message"`
	Action    string    `gorm:"type:varchar(50)" json:"action"`

	Quantity  int       `json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
}