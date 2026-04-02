package domain

type Beast struct {
	ID         uint `gorm:"primaryKey" json:"id"`
	UserID     uint `gorm:"index" json:"user_id"`

	BeastDexID uint     `gorm:"index;not null" json:"beast_dex_id"`
	BeastDex   BeastDex `gorm:"foreignKey:BeastDexID" json:"beast_dex,omitempty"`
	Rarity        	string `gorm:"type:varchar(50)" json:"rarity"`
	Quality       	string `gorm:"type:varchar(50)" json:"quality"`

	Level      int `gorm:"default:1" json:"level"`
	Experience int `gorm:"default:0" json:"experience"`
	HP         int `gorm:"default:0" json:"hp"`
	Energy     int `gorm:"default:0" json:"energy"`
	Power      int `gorm:"default:0" json:"power"`
	Resistance int `gorm:"default:0" json:"resistance"`
	Speed	   int `gorm:"default:0" json:"speed"`
	Defense    int `gorm:"default:0" json:"defense"`

	Skills []Skill `gorm:"foreignKey:BeastID" json:"skills,omitempty"`
}