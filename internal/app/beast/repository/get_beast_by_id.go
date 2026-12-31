package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *BeastRepositoryImpl) GetBeastByID(beastID uint) (*domain.Beast, error) {
	var beast domain.Beast

	if err := preloadBeast(r.DB).First(&beast, beastID).Error; err != nil {
		return nil, err
	}

	return &beast, nil
}
