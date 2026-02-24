package domain

type EvolveItem struct {
	ID        uint `gorm:"primaryKey" json:"id"`

	EvolveID  uint `json:"evolve_id"`
	ItemDexID uint `json:"item_dex_id"`
	Quantity  int  `json:"quantity"`

	ItemDex   ItemDex      `gorm:"foreignKey:ItemDexID" json:"item_dex,omitempty"`
}