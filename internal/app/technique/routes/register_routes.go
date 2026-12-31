package routes

func (r *TechniqueRoutesImpl) RegisterRoutes() {
	techniqueRoutes := r.Echo.Group("/techniques", r.MiddlewareService.AllUserMiddleware)

	techniqueRoutes.POST("", r.TechniqueHandler.CreateTechnique)
	techniqueRoutes.GET("", r.TechniqueHandler.GetMyTechniques)
	techniqueRoutes.GET("/:id", r.TechniqueHandler.GetTechniqueByID)
	techniqueRoutes.PUT("/:id", r.TechniqueHandler.UpdateTechnique)
	techniqueRoutes.PATCH("/:id/experience", r.TechniqueHandler.UpdateTechniqueExperience)
	techniqueRoutes.PATCH("/:id/level", r.TechniqueHandler.UpdateTechniqueLevel)
	techniqueRoutes.DELETE("/:id", r.TechniqueHandler.DeleteTechnique)
}
