package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/yusufUcps/Feruna/internal/model/web"
	"github.com/yusufUcps/Feruna/internal/pkg/res"
	"github.com/yusufUcps/Feruna/internal/pkg/validation"
)

func (h *UserHandlerImpl) UpdateExperience(ctx echo.Context) error {
	userID, err := parseUserID(ctx)
	if err != nil {
		return res.StatusBadRequest(ctx, "invalid user id", err)
	}

	request := new(web.UpdateExperienceRequest)
	if err := ctx.Bind(request); err != nil {
		return res.StatusBadRequest(ctx, "invalid request body", err)
	}

	if err := h.Validate.Struct(request); err != nil {
		return validation.ValidationError(ctx, err)
	}

	user, err := h.UserService.UpdateExperience(userID, request)
	if err != nil {
		return handleUserError(ctx, err, "user not found")
	}

	return res.StatusOK(ctx, "success update user experience", user, nil)
}
