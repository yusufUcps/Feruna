package domain

type ItemEffect struct {
	ID         uint `gorm:"primaryKey" json:"id"`

	ItemDexID  uint `gorm:"index;not null" json:"item_dex_id"`

	Stat       string `gorm:"type:varchar(50)" json:"stat"`
	Bonus      int    `gorm:"default:0" json:"bonus"`

	SkillDexID uint `gorm:"index" json:"skill_dex_id"`
	SkillProb  int  `gorm:"default:0" json:"skill_prob"`
}