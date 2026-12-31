package domain

type SkillDex struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"type:varchar(100);not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	Type        string `gorm:"type:varchar(50)" json:"type"`

	Cost  int `gorm:"default:0" json:"cost"`
	Power int `gorm:"default:0" json:"power"`

	BeastDexID *uint `gorm:"index" json:"beast_dex_id,omitempty"`

	Attributes []Attribute `gorm:"many2many:skill_dex_atts;" json:"attributes"`
	Effects    []Effect    `gorm:"foreignKey:SkillDexID" json:"effects"`
}
