package web

type CreateTechniqueRequest struct {
	TechniqueDexID uint `json:"technique_dex_id" validate:"required"`
}

type UpdateTechniqueRequest struct {
	TechniqueDexID *uint     `json:"technique_dex_id"`
	Name           *string   `json:"name" validate:"omitempty,max=100"`
	Description    *string   `json:"description" validate:"omitempty,max=2000"`
	Rank           *string   `json:"rank" validate:"omitempty,max=50"`
	Type           *string   `json:"type" validate:"omitempty,max=50"`
	ItemTypes      *[]string `json:"item_types" validate:"omitempty,dive,max=50"`
}

type UpdateTechniqueExperienceRequest struct {
	Experience int `json:"experience" validate:"required,gte=0"`
}

type UpdateTechniqueLevelRequest struct {
	Level int `json:"level" validate:"required,gte=1"`
}
