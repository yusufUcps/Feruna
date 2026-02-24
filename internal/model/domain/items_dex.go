package domain

type ItemDex struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Image       string `gorm:"type:varchar(255)" json:"image"`
	Name        string `gorm:"type:varchar(100);not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	Type        string `gorm:"type:varchar(50)" json:"type"`
	Rarity      string `gorm:"type:varchar(50)" json:"rarity"`

	Effects     []ItemEffect `gorm:"foreignKey:ItemDexID" json:"effects"`
	Attributes  []Attribute  `gorm:"many2many:items_atts;" json:"attributes"`
}