package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *UserRepositoryImpl) CheckUsernameAvailable(username string) (bool, error) {
	var count int64

	if err := r.DB.Model(&domain.User{}).
		Where("username = ?", username).
		Count(&count).Error; err != nil {
		return false, err
	}

	return count == 0, nil
}
