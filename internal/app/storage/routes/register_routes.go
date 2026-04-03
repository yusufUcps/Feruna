package routes

func (r *StorageRoutesImpl) RegisterRoutes() {
	storageRoutes := r.Echo.Group("/storages")

	storageRoutes.POST("", r.StorageHandler.CreateStorage)
	storageRoutes.GET("", r.StorageHandler.GetAllStorage)
	storageRoutes.GET("/:id", r.StorageHandler.GetStorageByID)
	storageRoutes.PUT("/:id", r.StorageHandler.UpdateStorage)
	storageRoutes.DELETE("/:id", r.StorageHandler.DeleteStorage)
}
