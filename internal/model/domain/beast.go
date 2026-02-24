package domain

type Beast struct {
	ID         uint `gorm:"primaryKey" json:"id"`
	UserID     uint `gorm:"index" json:"user_id"`

	BeastDexID uint     `gorm:"index;not null" json:"beast_dex_id"`
	BeastDex   BeastDex `gorm:"foreignKey:BeastDexID"`

	Level      int `gorm:"default:1" json:"level"`
	HP         int `gorm:"default:0" json:"hp"`
	Energy     int `gorm:"default:0" json:"energy"`
	Power      int `gorm:"default:0" json:"power"`
	Resistance int `gorm:"default:0" json:"resistance"`

	Skills []Skill `gorm:"foreignKey:BeastID" json:"skills"`
}