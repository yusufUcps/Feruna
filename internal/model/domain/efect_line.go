package domain

type EffectLine struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	EffectID uint   `gorm:"index" json:"effect_id"`
	Condition string `gorm:"type:varchar(100)" json:"condition"`
	Line      string `gorm:"type:text" json:"line"`
}