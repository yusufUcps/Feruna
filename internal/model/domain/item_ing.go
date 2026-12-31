package domain

type ItemIngredient struct {
	ID        uint `gorm:"primaryKey" json:"id"`

	RecipeID  uint `json:"recipe_id"`
	ItemDexID uint `json:"item_dex_id"`
	Quantity  int  `json:"quantity"`

	Recipe    ItemRecipe `gorm:"foreignKey:RecipeID" json:"-"`
	ItemDex   ItemDex    `gorm:"foreignKey:ItemDexID" json:"item_dex,omitempty"`
}