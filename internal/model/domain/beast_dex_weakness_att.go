package domain

type BeastDexWeaknessAtt struct {
	ID          uint `gorm:"primaryKey"`
	BeastDexID  uint `gorm:"index"`
	AttributeID uint `gorm:"index"`
}
