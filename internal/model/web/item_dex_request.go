package web

type CreateItemEffectRequest struct {
	Stat       string `json:"stat" validate:"max=50"`
	Bonus      int    `json:"bonus"`
	SkillDexID uint   `json:"skill_dex_id"`
	SkillProb  int    `json:"skill_prob" validate:"gte=0,lte=100"`
}

type CreateItemDexRequest struct {
	Image        string                    `json:"image" validate:"max=255"`
	Name         string                    `json:"name" validate:"required,max=100"`
	Description  string                    `json:"description" validate:"max=2000"`
	Type         string                    `json:"type" validate:"max=50"`
	Rarity       string                    `json:"rarity" validate:"max=50"`
	AttributeIDs []uint                    `json:"attribute_ids"`
	Effects      []CreateItemEffectRequest `json:"effects" validate:"dive"`
}

type UpdateItemDexRequest struct {
	Image        *string                    `json:"image" validate:"omitempty,max=255"`
	Name         *string                    `json:"name" validate:"omitempty,max=100"`
	Description  *string                    `json:"description" validate:"omitempty,max=2000"`
	Type         *string                    `json:"type" validate:"omitempty,max=50"`
	Rarity       *string                    `json:"rarity" validate:"omitempty,max=50"`
	AttributeIDs *[]uint                    `json:"attribute_ids"`
	Effects      *[]CreateItemEffectRequest `json:"effects" validate:"omitempty,dive"`
}
