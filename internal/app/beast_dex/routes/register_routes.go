package routes

func (r *BeastDexRoutesImpl) RegisterRoutes() {
	beastDexRoutes := r.Echo.Group("/beast-dexes")

	beastDexRoutes.POST("", r.BeastDexHandler.CreateBeastDex)
	beastDexRoutes.GET("", r.BeastDexHandler.GetAllBeastDex)
	beastDexRoutes.GET("/:id", r.BeastDexHandler.GetBeastDexByID)
	beastDexRoutes.POST("/generate", r.BeastDexHandler.GenerateBeastAndCreate)
}
