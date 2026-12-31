package routes

func (r *BeastRoutesImpl) RegisterRoutes() {
	beastRoutes := r.Echo.Group("/beasts", r.MiddlewareService.AllUserMiddleware)

	beastRoutes.POST("", r.BeastHandler.CreateBeast)
	beastRoutes.GET("", r.BeastHandler.GetMyBeasts)
	beastRoutes.GET("/:id", r.BeastHandler.GetBeastByID)
	beastRoutes.PUT("/:id", r.BeastHandler.UpdateBeast)
	beastRoutes.PATCH("/:id/experience", r.BeastHandler.UpdateBeastExperience)
	beastRoutes.PATCH("/:id/level", r.BeastHandler.UpdateBeastLevel)
	beastRoutes.PUT("/:id/skills/:skillId", r.BeastHandler.UpdateSkill)
	beastRoutes.PATCH("/:id/skills/:skillId/experience", r.BeastHandler.UpdateSkillExperience)
	beastRoutes.PATCH("/:id/skills/:skillId/level", r.BeastHandler.UpdateSkillLevel)
	beastRoutes.DELETE("/:id", r.BeastHandler.DeleteBeast)
}
