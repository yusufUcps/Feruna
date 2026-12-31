package domain

type BeastDexAtt struct {
	ID          uint `gorm:"primaryKey"`
	BeastDexID  uint `gorm:"index"`
	AttributeID uint `gorm:"index"`
}