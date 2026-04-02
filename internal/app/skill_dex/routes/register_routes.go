package routes

func (r *SkillDexRoutesImpl) RegisterRoutes() {
	skillDexRoutes := r.Echo.Group("/skill-dexes")

	skillDexRoutes.POST("", r.SkillDexHandler.CreateSkillDex)
	skillDexRoutes.GET("", r.SkillDexHandler.GetAllSkillDex)
	skillDexRoutes.GET("/:id", r.SkillDexHandler.GetSkillDexByID)
	skillDexRoutes.PUT("/:id", r.SkillDexHandler.UpdateSkillDex)
	skillDexRoutes.DELETE("/:id", r.SkillDexHandler.DeleteSkillDex)
}
