package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *UserRepositoryImpl) GetUserByID(userID uint) (*domain.User, error) {
	var user domain.User

	if err := r.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}
