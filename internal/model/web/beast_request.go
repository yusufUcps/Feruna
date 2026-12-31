package web

type CreateBeastRequest struct {
	BeastDexID  uint   `json:"beast_dex_id" validate:"required"`
	SkillDexIDs []uint `json:"skill_dex_ids"`
}

type UpdateBeastRequest struct {
	Name        *string `json:"name" validate:"omitempty,max=100"`
	Image       *string `json:"image" validate:"omitempty,max=255"`
	Species     *string `json:"species" validate:"omitempty,max=100"`
	Rarity      *string `json:"rarity" validate:"omitempty,max=50"`
	Quality     *string `json:"quality" validate:"omitempty,max=50"`
	Description *string `json:"description" validate:"omitempty,max=2000"`
	Level       *int    `json:"level" validate:"omitempty,gte=1"`
	Experience  *int    `json:"experience" validate:"omitempty,gte=0"`
	HP          *int    `json:"hp" validate:"omitempty,gte=0"`
	Energy      *int    `json:"energy" validate:"omitempty,gte=0"`
	Power       *int    `json:"power" validate:"omitempty,gte=0"`
	Resistance  *int    `json:"resistance" validate:"omitempty,gte=0"`
	Speed       *int    `json:"speed" validate:"omitempty,gte=0"`
	Defense     *int    `json:"defense" validate:"omitempty,gte=0"`
}

type UpdateOwnedSkillRequest struct {
	SkillDexID  *uint   `json:"skill_dex_id"`
	Name        *string `json:"name" validate:"omitempty,max=100"`
	Description *string `json:"description" validate:"omitempty,max=2000"`
	Type        *string `json:"type" validate:"omitempty,max=50"`
	Cost        *int    `json:"cost" validate:"omitempty,gte=0"`
	Power       *int    `json:"power" validate:"omitempty,gte=0"`
	Experience  *int    `json:"experience" validate:"omitempty,gte=0"`
	Level       *int    `json:"level" validate:"omitempty,gte=1"`
}

type UpdateBeastExperienceRequest struct {
	Experience int `json:"experience" validate:"required,gte=0"`
}

type UpdateBeastLevelRequest struct {
	Level int `json:"level" validate:"required,gte=1"`
}

type UpdateSkillExperienceRequest struct {
	Experience int `json:"experience" validate:"required,gte=0"`
}

type UpdateSkillLevelRequest struct {
	Level int `json:"level" validate:"required,gte=1"`
}
