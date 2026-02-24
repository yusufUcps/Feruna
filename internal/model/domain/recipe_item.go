package domain

type ItemRecipe struct {
	ID          uint `gorm:"primaryKey" json:"id"`

	Name        string `gorm:"type:varchar(100);not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`

	ItemDexID   uint `json:"item_dex_id"`
	TechniqueID uint `json:"technique_id"`
	CreatorID   uint `json:"creator_id"`

	IsPublic    bool `json:"is_public"`

	ItemDex     ItemDex   `gorm:"foreignKey:ItemDexID" json:"item_dex,omitempty"`
	Technique   Technique `gorm:"foreignKey:TechniqueID" json:"technique,omitempty"`
	Creator     User      `gorm:"foreignKey:CreatorID" json:"creator,omitempty"`

	Ingredients []ItemIngredient `gorm:"foreignKey:RecipeID" json:"ingredients"`
}