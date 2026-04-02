package domain

type Technique struct {
	ID             uint `gorm:"primaryKey" json:"id"`
	Level          int  `gorm:"default:1" json:"level"`
	Experience     int  `gorm:"default:0" json:"experience"`

	UserID         uint         `gorm:"index;not null" json:"user_id"`
	TechniqueDexID uint         `gorm:"index;not null" json:"technique_dex_id"`

	TechniqueDex   TechniqueDex `gorm:"foreignKey:TechniqueDexID" json:"technique_dex"`
}