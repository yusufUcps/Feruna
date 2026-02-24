package domain

type DropItem struct {
	ID        uint `gorm:"primaryKey" json:"id"`

	DungeonID uint `json:"dungeon_id"`
	ItemDexID uint `json:"item_dex_id"`

	DropLine  int  `json:"drop_line"`

	Dungeon   Dungeon `gorm:"foreignKey:DungeonID" json:"-"`
	ItemDex   ItemDex `gorm:"foreignKey:ItemDexID" json:"item_dex,omitempty"`
}