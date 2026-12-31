package routes

func (r *EvolveRecipeRoutesImpl) RegisterRoutes() {
	evolveRecipeRoutes := r.Echo.Group("/evolve-recipes")
	authenticatedEvolveRecipeRoutes := r.Echo.Group("/evolve-recipes", r.MiddlewareService.AllUserMiddleware)

	evolveRecipeRoutes.GET("/:id", r.EvolveRecipeHandler.GetEvolveRecipeByID)
	authenticatedEvolveRecipeRoutes.POST("/generate", r.EvolveRecipeHandler.GenerateEvolveRecipe)
}
