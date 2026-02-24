package domain

type EvolveRecipe struct {
	ID        uint `gorm:"primaryKey" json:"id"`

	Name        string `gorm:"type:varchar(100);not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`

	CreatorID uint `json:"creator_id"`
	BeastID   uint `json:"beast_id"`

	FromDexID uint `json:"from_dex_id"`
	ToDexID   uint `json:"to_dex_id"`

	IsPublic  bool `json:"is_public"`

	Creator   User     `gorm:"foreignKey:CreatorID" json:"creator,omitempty"`
	Beast     Beast    `gorm:"foreignKey:BeastID" json:"beast,omitempty"`
	FromDex   BeastDex `gorm:"foreignKey:FromDexID" json:"from_dex,omitempty"`
	ToDex     BeastDex `gorm:"foreignKey:ToDexID" json:"to_dex,omitempty"`

	Items     []EvolveItem `gorm:"foreignKey:EvolveID" json:"items"`
}