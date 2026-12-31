package routes

func (r *AccountRoutesImpl) RegisterRoutes() {
	authRoutes := r.Echo.Group("/auth")

	authRoutes.POST("/register", r.AccountHandler.RegisterAccount)
	authRoutes.POST("/login", r.AccountHandler.Login)
	authRoutes.POST("/refresh", r.AccountHandler.RefreshToken)
}
