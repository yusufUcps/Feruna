package web

type CreateSkillDexRequest struct {
	Name         string `json:"name" validate:"required,max=100"`
	Description  string `json:"description" validate:"max=2000"`
	Type         string `json:"type" validate:"max=50"`
	Cost         int    `json:"cost" validate:"gte=0"`
	Power        int    `json:"power" validate:"gte=0"`
	BeastDexID   uint   `json:"beast_dex_id" validate:"required"`
	AttributeIDs []uint `json:"attribute_ids"`
}

type UpdateSkillDexRequest struct {
	Name         *string `json:"name" validate:"omitempty,max=100"`
	Description  *string `json:"description" validate:"omitempty,max=2000"`
	Type         *string `json:"type" validate:"omitempty,max=50"`
	Cost         *int    `json:"cost" validate:"omitempty,gte=0"`
	Power        *int    `json:"power" validate:"omitempty,gte=0"`
	BeastDexID   *uint   `json:"beast_dex_id"`
	AttributeIDs *[]uint `json:"attribute_ids"`
}
