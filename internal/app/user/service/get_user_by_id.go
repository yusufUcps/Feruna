package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *UserServiceImpl) GetUserByID(userID uint) (*domain.User, error) {
	return s.UserRepository.GetUserByID(userID)
}
