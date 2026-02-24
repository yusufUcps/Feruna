package domain

type Storage struct {
	ID        uint `gorm:"primaryKey" json:"id"`

	UserID    uint `gorm:"uniqueIndex:idx_user_item" json:"user_id"`
	ItemDexID uint `gorm:"uniqueIndex:idx_user_item" json:"item_dex_id"`

	Quantity  int  `json:"quantity"`

	User      User    `gorm:"foreignKey:UserID" json:"user,omitempty"`
	ItemDex   ItemDex `gorm:"foreignKey:ItemDexID" json:"item_dex,omitempty"`
}

