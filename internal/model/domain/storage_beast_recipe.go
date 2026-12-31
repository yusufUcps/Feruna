package domain

type StorageBeastRecipe struct {
	ID             uint `gorm:"primaryKey" json:"id"`

	UserID         uint `gorm:"uniqueIndex:idx_user_beast_recipe" json:"user_id"`
	EvolveRecipeID uint `gorm:"uniqueIndex:idx_user_beast_recipe" json:"evolve_recipe_id"`

	Quantity       int  `json:"quantity"`

	User           User         `gorm:"foreignKey:UserID" json:"-"`
	EvolveRecipe   EvolveRecipe `gorm:"foreignKey:EvolveRecipeID" json:"evolve_recipe,omitempty"`
}