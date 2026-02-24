package domain

type Skill struct {
	ID         uint `gorm:"primaryKey" json:"id"`
	BeastID    uint     `gorm:"index;not null" json:"beast_id"`
	SkillDexID uint     `gorm:"index;not null" json:"skill_dex_id"`
	SkillDex   SkillDex `gorm:"foreignKey:SkillDexID" json:"skill_dex,omitempty"`
	Level      int `gorm:"default:1" json:"level"`
}