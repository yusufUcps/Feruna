package routes

func (r *BeastDexRoutesImpl) RegisterRoutes() {
	beastDexRoutes := r.Echo.Group("/beast-dexes")

	beastDexRoutes.POST("", r.BeastDexHandler.CreateBeastDex)
	beastDexRoutes.POST("/generate", r.BeastDexHandler.GenerateBeastAndCreate)
}
