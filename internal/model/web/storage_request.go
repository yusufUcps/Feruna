package web

type CreateStorageRequest struct {
	UserID    uint `json:"user_id" validate:"required"`
	ItemDexID uint `json:"item_dex_id" validate:"required"`
	Quantity  int  `json:"quantity" validate:"gte=0"`
}

type UpdateStorageRequest struct {
	UserID    *uint `json:"user_id"`
	ItemDexID *uint `json:"item_dex_id"`
	Quantity  *int  `json:"quantity" validate:"omitempty,gte=0"`
}

type UpdateStorageQuantityRequest struct {
	Quantity int `json:"quantity" validate:"required,gt=0"`
}

type UseStorageItemRequest struct {
	Quantity int    `json:"quantity" validate:"required,gt=0"`
	Message  string `json:"message" validate:"max=2000"`
}
