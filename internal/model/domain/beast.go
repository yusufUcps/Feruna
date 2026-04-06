package domain

type Beast struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	UserID   uint   `gorm:"index" json:"user_id"`
	Username string `gorm:"-" json:"username,omitempty"`

	BeastDexID  uint     `gorm:"index;not null" json:"beast_dex_id"`
	BeastDex    BeastDex `gorm:"foreignKey:BeastDexID" json:"beast_dex,omitempty"`
	Name        string   `gorm:"type:varchar(100);not null" json:"name"`
	Image       string   `gorm:"type:varchar(255)" json:"image"`
	Species     string   `gorm:"type:varchar(100)" json:"species"`
	Rarity      string   `gorm:"type:varchar(50)" json:"rarity"`
	Quality     string   `gorm:"type:varchar(50)" json:"quality"`
	Description string   `gorm:"type:text" json:"description"`

	Level      int `gorm:"default:1" json:"level"`
	Experience int `gorm:"default:0" json:"experience"`
	HP         int `gorm:"default:0" json:"hp"`
	Energy     int `gorm:"default:0" json:"energy"`
	Power      int `gorm:"default:0" json:"power"`
	Resistance int `gorm:"default:0" json:"resistance"`
	Speed      int `gorm:"default:0" json:"speed"`
	Defense    int `gorm:"default:0" json:"defense"`

	Skills []Skill `gorm:"foreignKey:BeastID;constraint:OnDelete:CASCADE;" json:"skills,omitempty"`
}
