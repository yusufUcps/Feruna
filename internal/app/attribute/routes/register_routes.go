package routes

func (r *AttributeRoutesImpl) RegisterRoutes() {
	attributeRoutes := r.Echo.Group("/attributes")

	attributeRoutes.POST("", r.AttributeHandler.CreateAttribute)
	attributeRoutes.GET("", r.AttributeHandler.GetAllAttribute)
	attributeRoutes.GET("/:id", r.AttributeHandler.GetAttributeByID)
	attributeRoutes.PUT("/:id", r.AttributeHandler.UpdateAttribute)
	attributeRoutes.DELETE("/:id", r.AttributeHandler.DeleteAttribute)
}
