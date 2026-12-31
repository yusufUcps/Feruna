package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *UserRepositoryImpl) UpdateExperience(userID uint, experience int) error {
	return r.DB.Model(&domain.User{}).
		Where("id = ?", userID).
		Update("experience", experience).Error
}
