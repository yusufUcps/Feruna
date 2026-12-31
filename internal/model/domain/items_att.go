package domain

type ItemsAtt struct {
	ID          uint `gorm:"primaryKey"`
	ItemDexID   uint `gorm:"index"`
	AttributeID uint `gorm:"index"`
}