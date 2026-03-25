package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *UserRepositoryImpl) GetUserByUsername(username string) (*domain.User, error) {
	var user domain.User

	if err := r.DB.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}
