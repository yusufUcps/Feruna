package domain

type BeastDex struct {
	ID             uint   `gorm:"primaryKey" json:"id"`
	Image          string `gorm:"type:varchar(255)" json:"image"`
	Name           string `gorm:"type:varchar(100);not null" json:"name"`
	Species        string `gorm:"type:varchar(100)" json:"species"`
	Rarity         string `gorm:"type:varchar(50)" json:"rarity"`
	Quality        string `gorm:"type:varchar(50)" json:"quality"`
	Description    string `gorm:"type:text" json:"description"`
	BaseHP         int    `gorm:"default:0" json:"base_hp"`
	BaseEnergy     int    `gorm:"default:0" json:"base_energy"`
	BasePower      int    `gorm:"default:0" json:"base_power"`
	BaseResistance int    `gorm:"default:0" json:"base_resistance"`
	BaseSpeed      int    `gorm:"default:0" json:"base_speed"`
	BaseDefense    int    `gorm:"default:0" json:"base_defense"`

	Attributes         []Attribute `gorm:"many2many:beast_dex_atts;" json:"attributes"`
	WeaknessAttributes []Attribute `gorm:"many2many:beast_dex_weakness_atts;" json:"weakness_attributes"`
	SkillDexes         []SkillDex  `gorm:"foreignKey:BeastDexID" json:"skill_dexes"`
}
