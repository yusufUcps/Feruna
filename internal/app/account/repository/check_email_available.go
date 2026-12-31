package repository

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (r *AccountRepositoryImpl) CheckEmailAvailable(email string) (bool, error) {
	var count int64

	if err := r.DB.Model(&domain.Account{}).
		Where("email = ?", email).
		Count(&count).Error; err != nil {
		return false, err
	}

	return count == 0, nil
}
