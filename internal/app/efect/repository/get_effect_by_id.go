package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *EffectRepositoryImpl) GetEffectByID(effectID uint) (*domain.Effect, error) {
	var effect domain.Effect

	if err := r.DB.Preload("EffectLines").First(&effect, effectID).Error; err != nil {
		return nil, err
	}

	return &effect, nil
}
