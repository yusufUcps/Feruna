package domain

type StorageItemRecipe struct {
	ID           uint `gorm:"primaryKey" json:"id"`

	UserID       uint `gorm:"uniqueIndex:idx_user_item_recipe" json:"user_id"`
	ItemRecipeID uint `gorm:"uniqueIndex:idx_user_item_recipe" json:"item_recipe_id"`

	Quantity     int  `json:"quantity"`

	User         User       `gorm:"foreignKey:UserID" json:"-"`
	ItemRecipe   ItemRecipe `gorm:"foreignKey:ItemRecipeID" json:"item_recipe,omitempty"`
}