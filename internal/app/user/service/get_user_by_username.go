package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *UserServiceImpl) GetUserByUsername(username string) (*domain.User, error) {
	return s.UserRepository.GetUserByUsername(username)
}
