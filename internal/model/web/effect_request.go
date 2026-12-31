package web

type CreateEffectLineRequest struct {
	Condition string `json:"condition" validate:"required,max=100"`
	Line      string `json:"line" validate:"required,max=2000"`
}

type CreateEffectRequest struct {
	SkillDexID  uint                      `json:"skill_dex_id" validate:"required"`
	Name        string                    `json:"name" validate:"required,max=100"`
	Description string                    `json:"description" validate:"max=2000"`
	Type        string                    `json:"type" validate:"required,max=50"`
	Stat        string                    `json:"stat" validate:"max=50"`
	Change      int                       `json:"change"`
	Prob        int                       `json:"prob"`
	Time        int                       `json:"time"`
	EffectLines []CreateEffectLineRequest `json:"effect_lines" validate:"required,min=1,dive"`
}

type UpdateEffectLineRequest struct {
	ID        *uint   `json:"id"`
	Condition *string `json:"condition" validate:"omitempty,max=100"`
	Line      *string `json:"line" validate:"omitempty,max=2000"`
}

type UpdateEffectRequest struct {
	SkillDexID  *uint                      `json:"skill_dex_id" validate:"omitempty"`
	Name        *string                    `json:"name" validate:"omitempty,max=100"`
	Description *string                    `json:"description" validate:"omitempty,max=2000"`
	Type        *string                    `json:"type" validate:"omitempty,max=50"`
	Stat        *string                    `json:"stat" validate:"omitempty,max=50"`
	Change      *int                       `json:"change"`
	Prob        *int                       `json:"prob"`
	Time        *int                       `json:"time"`
	EffectLines *[]UpdateEffectLineRequest `json:"effect_lines" validate:"omitempty,dive"`
}
