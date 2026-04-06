package domain

type Technique struct {
	ID          uint     `gorm:"primaryKey" json:"id"`
	Name        string   `gorm:"type:varchar(100);not null" json:"name"`
	Description string   `gorm:"type:text" json:"description"`
	Rank        string   `gorm:"type:varchar(50)" json:"rank"`
	Type        string   `gorm:"type:varchar(50)" json:"type"`
	ItemTypes   []string `gorm:"serializer:json;type:json" json:"item_types"`
	Level       int      `gorm:"default:1" json:"level"`
	Experience  int      `gorm:"default:0" json:"experience"`

	UserID         uint `gorm:"index;not null" json:"user_id"`
	TechniqueDexID uint `gorm:"index;not null" json:"technique_dex_id"`

	TechniqueDex TechniqueDex `gorm:"foreignKey:TechniqueDexID" json:"technique_dex,omitempty"`
}
