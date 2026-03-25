package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *UserRepositoryImpl) UpdateLevel(userID uint, level int) error {
	return r.DB.Model(&domain.User{}).
		Where("id = ?", userID).
		Update("level", level).Error
}
