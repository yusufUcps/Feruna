package domain

type SkillDexAtt struct {
	ID          uint `gorm:"primaryKey"`
	SkillDexID  uint `gorm:"index"`
	AttributeID uint `gorm:"index"`
}