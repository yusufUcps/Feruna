package domain

type Attribute struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"type:varchar(100);not null;unique" json:"name"`
	Description string `gorm:"type:text" json:"description"`

	BeastDexes     []BeastDex     `gorm:"many2many:beast_dex_atts;" json:"beast_dex,omitempty"`
	SkillDexes     []SkillDex     `gorm:"many2many:skill_dex_atts;" json:"skill_dex,omitempty"`
	TechniqueDexes []TechniqueDex `gorm:"many2many:technique_dex_atts;" json:"technique_dex,omitempty"`
	ItemDexes      []ItemDex      `gorm:"many2many:items_atts;" json:"item_dex,omitempty"`
}