package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *TechniqueRepositoryImpl) GetTechniquesByUserID(userID uint) ([]domain.Technique, error) {
	var techniques []domain.Technique

	if err := preloadTechnique(r.DB).Where("user_id = ?", userID).Find(&techniques).Error; err != nil {
		return nil, err
	}

	return techniques, nil
}
