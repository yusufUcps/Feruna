package domain

type User struct {
	ID             uint    `gorm:"primaryKey;autoIncrement" json:"id"`
	AccountID      uint    `gorm:"not null;uniqueIndex" json:"account_id"`
	Username       string  `gorm:"type:varchar(100);not null;unique" json:"username"`
	CurrencyPaid   int     `gorm:"type:int;default:0" json:"currency_paid"`
	CurrencyIngame int     `gorm:"type:int;default:0" json:"currency_ingame"`
	Level          int     `gorm:"type:int;default:1" json:"level"`
	Experience     int     `gorm:"type:int;default:0" json:"experience"`
	Energy         int     `gorm:"type:int;default:100" json:"energy"`
	UpdatedAt      int64   `gorm:"autoUpdateTime" json:"updated_at"`
	Account        Account `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE;" json:"account"`
}
