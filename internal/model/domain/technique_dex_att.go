package domain

type TechniqueDexAtt struct {
	ID              uint `gorm:"primaryKey"`
	TechniqueDexID  uint `gorm:"index"`
	AttributeID     uint `gorm:"index"`
}