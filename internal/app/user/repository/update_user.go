package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *UserRepositoryImpl) UpdateUser(user *domain.User) error {
	return r.DB.Model(&domain.User{}).
		Where("id = ?", user.ID).
		Updates(user).Error
}
