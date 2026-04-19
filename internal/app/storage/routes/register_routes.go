package routes

func (r *StorageRoutesImpl) RegisterRoutes() {
	storageRoutes := r.Echo.Group("/storages")

	storageRoutes.POST("", r.StorageHandler.CreateStorage)
	storageRoutes.POST("/:id/use", r.StorageHandler.UseStorage)
	storageRoutes.GET("", r.StorageHandler.GetAllStorage)
	storageRoutes.GET("/:id", r.StorageHandler.GetStorageByID)
	storageRoutes.PUT("/:id", r.StorageHandler.UpdateStorage)
	storageRoutes.PATCH("/:id/quantity", r.StorageHandler.UpdateStorageQuantity)
	storageRoutes.POST("/:id/quantity", r.StorageHandler.UpdateStorageQuantity)
	storageRoutes.PATCH("/:id/add", r.StorageHandler.UpdateStorageQuantity)
	storageRoutes.POST("/:id/add", r.StorageHandler.UpdateStorageQuantity)
	storageRoutes.PATCH("/:id/add-quantity", r.StorageHandler.UpdateStorageQuantity)
	storageRoutes.POST("/:id/add-quantity", r.StorageHandler.UpdateStorageQuantity)
	storageRoutes.DELETE("/:id", r.StorageHandler.DeleteStorage)
}
