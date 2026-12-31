package routes

func (r *ItemRecipeRoutesImpl) RegisterRoutes() {
	itemRecipeRoutes := r.Echo.Group("/item-recipes")
	authenticatedItemRecipeRoutes := r.Echo.Group("/item-recipes", r.MiddlewareService.AllUserMiddleware)

	itemRecipeRoutes.GET("/:id", r.ItemRecipeHandler.GetItemRecipeByID)
	authenticatedItemRecipeRoutes.POST("/generate", r.ItemRecipeHandler.GenerateItemRecipe)
}
