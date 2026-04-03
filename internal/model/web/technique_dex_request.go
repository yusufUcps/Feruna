package web

type CreateTechniqueDexRequest struct {
	Name         string   `json:"name" validate:"required,max=100"`
	Description  string   `json:"description" validate:"max=2000"`
	Rank         string   `json:"rank" validate:"max=50"`
	Type         string   `json:"type" validate:"max=50"`
	ItemTypes    []string `json:"item_types" validate:"dive,max=50"`
	AttributeIDs []uint   `json:"attribute_ids"`
}

type UpdateTechniqueDexRequest struct {
	Name         *string   `json:"name" validate:"omitempty,max=100"`
	Description  *string   `json:"description" validate:"omitempty,max=2000"`
	Rank         *string   `json:"rank" validate:"omitempty,max=50"`
	Type         *string   `json:"type" validate:"omitempty,max=50"`
	ItemTypes    *[]string `json:"item_types" validate:"omitempty,dive,max=50"`
	AttributeIDs *[]uint   `json:"attribute_ids"`
}
