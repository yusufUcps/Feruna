package routes

func (r *TechniqueDexRoutesImpl) RegisterRoutes() {
	techniqueDexRoutes := r.Echo.Group("/technique-dexes")

	techniqueDexRoutes.POST("", r.TechniqueDexHandler.CreateTechniqueDex)
	techniqueDexRoutes.POST("/generate", r.TechniqueDexHandler.GenerateTechniqueAndCreate)
	techniqueDexRoutes.GET("", r.TechniqueDexHandler.GetAllTechniqueDex)
	techniqueDexRoutes.GET("/:id", r.TechniqueDexHandler.GetTechniqueDexByID)
	techniqueDexRoutes.PUT("/:id", r.TechniqueDexHandler.UpdateTechniqueDex)
	techniqueDexRoutes.DELETE("/:id", r.TechniqueDexHandler.DeleteTechniqueDex)
}
