package service

import (
	"github.com/yusufUcps/Feruna/internal/app/efect/repository"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

type EffectService interface {
	CreateEffect(request *web.CreateEffectRequest) (*domain.Effect, error)
	UpdateEffect(effectID uint, request *web.UpdateEffectRequest) (*domain.Effect, error)
}

type EffectServiceImpl struct {
	EffectRepository repository.EffectRepository
}

func NewEffectService(effectRepository repository.EffectRepository) EffectService {
	return &EffectServiceImpl{
		EffectRepository: effectRepository,
	}
}
