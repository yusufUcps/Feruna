package domain

import (
	"gorm.io/gorm"
)

type Account struct {
	ID       uint           `gorm:"primaryKey" json:"id"`
	Email    string         `gorm:"type:varchar(150);not null;unique" json:"email"`
	Password string         `gorm:"type:varchar(255);not null" json:"-"`
	Type     string         `gorm:"type:enum('admin','user','ban','staff');default:'user'" json:"type"`
	CreatedAt int64         `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt int64         `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}