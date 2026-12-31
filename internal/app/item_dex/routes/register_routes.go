package routes

func (r *ItemDexRoutesImpl) RegisterRoutes() {
	itemDexRoutes := r.Echo.Group("/item-dexes")

	itemDexRoutes.POST("", r.ItemDexHandler.CreateItemDex)
	itemDexRoutes.POST("/generate", r.ItemDexHandler.GenerateItemAndCreate)
	itemDexRoutes.GET("", r.ItemDexHandler.GetAllItemDex)
	itemDexRoutes.GET("/:id", r.ItemDexHandler.GetItemDexByID)
	itemDexRoutes.PUT("/:id", r.ItemDexHandler.UpdateItemDex)
	itemDexRoutes.DELETE("/:id", r.ItemDexHandler.DeleteItemDex)
}
