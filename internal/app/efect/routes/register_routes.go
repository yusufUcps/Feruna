package routes

func (r *EffectRoutesImpl) RegisterRoutes() {
	effectRoutes := r.Echo.Group("/effects")

	effectRoutes.POST("", r.EffectHandler.CreateEffect)
	effectRoutes.PUT("/:id", r.EffectHandler.UpdateEffect)
}
