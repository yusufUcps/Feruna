package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *UserRepositoryImpl) GetAllUser() ([]domain.User, error) {
	var users []domain.User

	if err := r.DB.Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}
