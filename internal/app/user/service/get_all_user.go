package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *UserServiceImpl) GetAllUser() ([]domain.User, error) {
	return s.UserRepository.GetAllUser()
}
