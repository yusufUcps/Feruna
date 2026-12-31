package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *UserRepositoryImpl) CreateUser(user *domain.User) error {
	return r.DB.Create(user).Error
}
