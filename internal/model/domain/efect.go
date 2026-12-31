package domain

type Effect struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	SkillDexID uint   `gorm:"index" json:"skill_dex_id"`

	Name        string `gorm:"type:varchar(100)" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	Type        string `gorm:"type:varchar(50)" json:"type"`

	Stat   string `gorm:"type:varchar(50)" json:"stat"`
	Change int    `gorm:"default:0" json:"change"`
	Prob   int    `gorm:"default:0" json:"prob"`
	Time   int    `gorm:"default:0" json:"time"`

	EffectLines []EffectLine `gorm:"foreignKey:EffectID" json:"effect_lines,omitempty"`
}