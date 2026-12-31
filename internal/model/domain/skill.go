package domain

type Skill struct {
	ID          uint     `gorm:"primaryKey" json:"id"`
	BeastID     uint     `gorm:"index;not null" json:"beast_id"`
	SkillDexID  uint     `gorm:"index;not null" json:"skill_dex_id"`
	SkillDex    SkillDex `gorm:"foreignKey:SkillDexID" json:"skill_dex,omitempty"`
	Name        string   `gorm:"type:varchar(100);not null" json:"name"`
	Description string   `gorm:"type:text" json:"description"`
	Type        string   `gorm:"type:varchar(50)" json:"type"`
	Cost        int      `gorm:"default:0" json:"cost"`
	Power       int      `gorm:"default:0" json:"power"`
	Experience  int      `gorm:"default:0" json:"experience"`
	Level       int      `gorm:"default:1" json:"level"`
}
