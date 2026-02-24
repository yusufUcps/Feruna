package domain

import "time"

type DungeonHistory struct {
	ID uint `gorm:"primaryKey" json:"id"`

	UserID    uint `json:"user_id"`
	DungeonID uint `json:"dungeon_id"`

	Ending     string `json:"ending"` // win / lose
	EnergyUsed int    `json:"energy_used"`
	Story      string `gorm:"type:text" json:"story"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	User    User    `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Dungeon Dungeon `gorm:"foreignKey:DungeonID" json:"dungeon,omitempty"`
}