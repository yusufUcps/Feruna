package web

type CreateBeastDexAttributeRequest struct {
	Name        string `json:"name" validate:"required,max=100"`
	Description string `json:"description" validate:"max=1000"`
}

type CreateBeastDexSkillDexRequest struct {
	Name         string `json:"name" validate:"required,max=100"`
	Description  string `json:"description" validate:"max=2000"`
	Type         string `json:"type" validate:"max=50"`
	Cost         int    `json:"cost" validate:"gte=0"`
	Power        int    `json:"power" validate:"gte=0"`
	AttributeIDs []uint `json:"attribute_ids"`
}

type CreateBeastDexRequest struct {
	Name                         string                           `json:"name" validate:"required,max=100"`
	Species                      string                           `json:"species" validate:"max=100"`
	Rarity                       string                           `json:"rarity" validate:"max=50"`
	Quality                      string                           `json:"quality" validate:"max=50"`
	Description                  string                           `json:"description" validate:"max=2000"`
	BaseHP                       int                              `json:"base_hp"`
	BaseEnergy                   int                              `json:"base_energy"`
	BasePower                    int                              `json:"base_power"`
	BaseResistance               int                              `json:"base_resistance"`
	BaseSpeed                    int                              `json:"base_speed"`
	BaseDefense                  int                              `json:"base_defense"`
	ExistingAttributeIDs         []uint                           `json:"existing_attribute_ids"`
	Attributes                   []CreateBeastDexAttributeRequest `json:"attributes" validate:"omitempty,dive"`
	ExistingWeaknessAttributeIDs []uint                           `json:"existing_weakness_attribute_ids"`
	WeaknessAttributes           []CreateBeastDexAttributeRequest `json:"weakness_attributes" validate:"omitempty,dive"`
	SkillDexes                   []CreateBeastDexSkillDexRequest  `json:"skill_dexes" validate:"omitempty,dive"`
}
