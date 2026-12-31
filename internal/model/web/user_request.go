package web

type CreateUserRequest struct {
	AccountID      uint   `json:"account_id" validate:"required"`
	Username       string `json:"username" validate:"required,alphanum,min=3,max=100"`
	CurrencyPaid   int    `json:"currency_paid"`
	CurrencyIngame int    `json:"currency_ingame"`
	Level          int    `json:"level"`
	Experience     int    `json:"experience"`
	Energy         int    `json:"energy"`
}

type UpdateUserRequest struct {
	Username       *string `json:"username" validate:"omitempty,alphanum,min=3,max=100"`
	CurrencyPaid   *int    `json:"currency_paid" validate:"omitempty,gte=0"`
	CurrencyIngame *int    `json:"currency_ingame" validate:"omitempty,gte=0"`
	Level          *int    `json:"level" validate:"omitempty,gte=1"`
	Experience     *int    `json:"experience" validate:"omitempty,gte=0"`
	Energy         *int    `json:"energy" validate:"omitempty,gte=0"`
}

type UpdateExperienceRequest struct {
	Experience int `json:"experience" validate:"required,gte=0"`
}

type UpdateLevelRequest struct {
	Level int `json:"level" validate:"required,gte=1"`
}
