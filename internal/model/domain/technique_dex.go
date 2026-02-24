package domain

type TechniqueDex struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"type:varchar(100);not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	Rank        string `gorm:"type:varchar(50)" json:"rank"`

	Attributes []Attribute `gorm:"many2many:technique_dex_atts;" json:"attributes"`
}