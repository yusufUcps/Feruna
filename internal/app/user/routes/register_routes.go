package routes

func (r *UserRoutesImpl) RegisterRoutes() {
	userRoutes := r.Echo.Group("/users")

	userRoutes.POST("", r.UserHandler.CreateUser)
	userRoutes.GET("", r.UserHandler.GetAllUser, r.MiddlewareService.AllUserMiddleware)
	userRoutes.GET("/availability", r.UserHandler.CheckUsernameAvailable)
	userRoutes.GET("/username/:username", r.UserHandler.GetUserByUsername, r.MiddlewareService.AllUserMiddleware)
	userRoutes.GET("/:id", r.UserHandler.GetUserByID, r.MiddlewareService.AllUserMiddleware)
	userRoutes.PUT("/:id", r.UserHandler.UpdateUser, r.MiddlewareService.AllUserMiddleware)
	userRoutes.PATCH("/:id/experience", r.UserHandler.UpdateExperience, r.MiddlewareService.AllUserMiddleware)
	userRoutes.PATCH("/:id/level", r.UserHandler.UpdateLevel, r.MiddlewareService.AllUserMiddleware)
}
