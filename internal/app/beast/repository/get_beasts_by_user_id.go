package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *BeastRepositoryImpl) GetBeastsByUserID(userID uint) ([]domain.Beast, error) {
	var beasts []domain.Beast

	if err := preloadBeast(r.DB).Where("user_id = ?", userID).Find(&beasts).Error; err != nil {
		return nil, err
	}

	return beasts, nil
}
